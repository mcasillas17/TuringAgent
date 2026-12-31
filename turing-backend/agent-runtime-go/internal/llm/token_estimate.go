package llm

import "unicode/utf8"

// Calibrated, conservative, deterministic token estimation for serialized
// provider request payloads (MEM-014 foundation).
//
// Real BPE tokenizers (OpenAI cl100k/o200k, Anthropic Claude, Google Gemini,
// Llama/Qwen) average ~4.0-4.5 bytes/token on English prose and ~3.0-3.6
// bytes/token on JSON/source code, while dense non-word sequences (base64,
// hex hashes, UUIDs, numeric tables) split into ~1.1-1.8 chars/token and
// non-CJK 3-byte scripts (Ethiopic, Georgian, Thai, Devanagari, etc.) often
// fall back to 2-3 UTF-8 byte tokens per rune.
//
// This estimator uses fixed-point integer weights (scale 12 = 1 token) in a
// single UTF-8 pass with zero heap allocations:
//   - ASCII space & normal word letter (run <= 12, no digit/mixed-case): 4/12 token/byte
//   - ASCII punctuation / control:                                       6/12 token/byte
//   - ASCII digit or letter inside a dense/long run (>12, digit, camel): 9/12 token/byte
//   - 2-byte UTF-8 rune:                                                16/12 token/rune
//   - 3-byte CJK / fullwidth rune:                                      18/12 token/rune
//   - 3-byte non-CJK UTF-8 rune (Ethiopic, Devanagari, Thai, etc.):     30/12 token/rune
//   - 4-byte UTF-8 rune (emoji, supplementary plane):                   36/12 token/rune
//   - Invalid UTF-8 byte:                                               12/12 token/byte
//
// Every JSON message/tool boundary resets the alphanumeric run on punctuation,
// and every rune adds strictly positive weight, preserving monotonicity for
// binary-search context budgeting while keeping conservative headroom above
// real BPE across English, JSON, code, base64, hex/UUIDs, CJK, non-CJK
// scripts, and emoji payloads.
const (
	tokenEstimateScale           = 12
	tokenWeightASCIIWord         = 4  // 1/3 token per normal ASCII word letter or space
	tokenWeightASCIISymbol       = 6  // 1/2 token per ASCII punctuation or control byte
	tokenWeightASCIIDense        = 9  // 3/4 token per digit or letter in a dense/long run
	tokenWeightUTF82Byte         = 16 // 1.33 tokens per 2-byte rune
	tokenWeightUTF8CJK           = 18 // 1.50 tokens per 3-byte CJK/fullwidth rune
	tokenWeightUTF83ByteOther    = 30 // 2.50 tokens per 3-byte non-CJK rune (byte-fallback safe)
	tokenWeightUTF84Byte         = 36 // 3.00 tokens per 4-byte rune (emoji-safe)
	tokenWeightInvalidByte       = 12 // 1.00 token per invalid UTF-8 byte
	tokenEstimateNormalWordMax   = 12 // unbroken alnum run length before dense weighting applies
	tokenEstimateRequestOverhead = 8  // fixed request-framing margin
)

// EstimateWireTokens returns a conservative, deterministic token estimate for
// an already-serialized provider wire request body.
func EstimateWireTokens(body []byte) int {
	if len(body) == 0 {
		return 0
	}
	var units int64
	alnumRun := 0
	runDense := false
	prevLower := false
	for i := 0; i < len(body); {
		b := body[i]
		if b < utf8.RuneSelf {
			switch {
			case b >= 'a' && b <= 'z':
				alnumRun++
				if runDense || alnumRun > tokenEstimateNormalWordMax {
					units += tokenWeightASCIIDense
				} else {
					units += tokenWeightASCIIWord
				}
				prevLower = true
			case b >= 'A' && b <= 'Z':
				alnumRun++
				if prevLower {
					// Internal uppercase inside a run (base64, camelCase,
					// random tokens) splits more tightly in BPE.
					runDense = true
				}
				if runDense || alnumRun > tokenEstimateNormalWordMax {
					units += tokenWeightASCIIDense
				} else {
					units += tokenWeightASCIIWord
				}
				prevLower = false
			case b >= '0' && b <= '9':
				alnumRun++
				runDense = true
				units += tokenWeightASCIIDense
				prevLower = false
			case b == ' ':
				alnumRun = 0
				runDense = false
				prevLower = false
				units += tokenWeightASCIIWord
			default:
				alnumRun = 0
				runDense = false
				prevLower = false
				units += tokenWeightASCIISymbol
			}
			i++
			continue
		}
		alnumRun = 0
		runDense = false
		prevLower = false
		r, size := utf8.DecodeRune(body[i:])
		if r == utf8.RuneError && size == 1 {
			units += tokenWeightInvalidByte
			i++
			continue
		}
		switch size {
		case 2:
			units += tokenWeightUTF82Byte
		case 3:
			if isCJKOrFullwidth(r) {
				units += tokenWeightUTF8CJK
			} else {
				units += tokenWeightUTF83ByteOther
			}
		case 4:
			units += tokenWeightUTF84Byte
		default:
			units += tokenWeightInvalidByte
		}
		i += size
	}
	estimated := (units + tokenEstimateScale - 1) / tokenEstimateScale
	return int(estimated) + tokenEstimateRequestOverhead
}

func isCJKOrFullwidth(r rune) bool {
	return (r >= 0x3000 && r <= 0x30FF) || // CJK symbols, Hiragana, Katakana
		(r >= 0x3400 && r <= 0x4DBF) || // CJK Unified Ideographs Ext A
		(r >= 0x4E00 && r <= 0x9FFF) || // CJK Unified Ideographs
		(r >= 0xAC00 && r <= 0xD7AF) || // Hangul Syllables
		(r >= 0xF900 && r <= 0xFAFF) || // CJK Compatibility Ideographs
		(r >= 0xFF00 && r <= 0xFFEF) // Halfwidth and Fullwidth Forms
}
