package llm

import (
	"strings"
	"testing"
)

func TestEstimateWireTokensEmptyIsZero(t *testing.T) {
	if got := EstimateWireTokens(nil); got != 0 {
		t.Fatalf("EstimateWireTokens(nil) = %d, want 0", got)
	}
	if got := EstimateWireTokens([]byte{}); got != 0 {
		t.Fatalf("EstimateWireTokens(empty) = %d, want 0", got)
	}
}

func TestEstimateWireTokensAvoidsFourXPenaltyOnEnglishAndJSON(t *testing.T) {
	english := []byte(strings.Repeat("The quick brown fox jumps over the lazy dog in a quiet garden. ", 40))
	est := EstimateWireTokens(english)
	// Real BPE is ~0.22-0.25 tokens/byte (~560-630 tokens for 2520 bytes).
	// Conservative calibrated estimate should stay safely above real BPE while
	// cutting the old 1:1 byte penalty by >2.5x.
	if est <= len(english)/4 {
		t.Fatalf("English estimate %d underestimated below len/4 (%d)", est, len(english)/4)
	}
	if est >= len(english)/2 {
		t.Fatalf("English estimate %d still overestimates >= len/2 (%d)", est, len(english)/2)
	}

	jsonPayload := []byte(`{"model":"claude-sonnet-4-5","messages":[{"role":"user","content":"` +
		strings.Repeat("Summarize the quarterly engineering roadmap and highlight schedule risks. ", 30) +
		`"}],"tools":[{"name":"files_read","description":"Read a sandboxed file","parameters":{"type":"object","properties":{"path":{"type":"string"}}}}]}`)
	jsonEst := EstimateWireTokens(jsonPayload)
	if jsonEst <= len(jsonPayload)/4 {
		t.Fatalf("JSON estimate %d underestimated below len/4 (%d)", jsonEst, len(jsonPayload)/4)
	}
	if jsonEst >= (len(jsonPayload)*6)/10 {
		t.Fatalf("JSON estimate %d too close to 1:1 bytes (%d)", jsonEst, len(jsonPayload))
	}
}

func TestEstimateWireTokensIsUTF8AndCJKSafe(t *testing.T) {
	// 100 CJK runes = 300 UTF-8 bytes. Real BPE is ~100-140 tokens; conservative
	// estimate must be >= 150 tokens (1.5/rune) so CJK never overflows a window.
	cjk := []byte(strings.Repeat("東京", 50))
	cjkEst := EstimateWireTokens(cjk)
	if cjkEst < 150 {
		t.Fatalf("CJK estimate = %d for 100 runes (300 bytes), want >= 150", cjkEst)
	}
	if cjkEst > len(cjk)+tokenEstimateRequestOverhead {
		t.Fatalf("CJK estimate = %d exceeded upper bound %d", cjkEst, len(cjk)+tokenEstimateRequestOverhead)
	}

	// 20 4-byte emoji = 80 bytes. Must be >= 40 tokens (2/rune).
	emoji := []byte(strings.Repeat("🚀", 20))
	emojiEst := EstimateWireTokens(emoji)
	if emojiEst < 40 {
		t.Fatalf("emoji estimate = %d for 20 runes, want >= 40", emojiEst)
	}

	// Invalid UTF-8 bytes count conservatively as 1 token/byte.
	invalid := []byte{0xff, 0xfe, 0x80, 0xc0, 0xff, 0xfe}
	invalidEst := EstimateWireTokens(invalid)
	if invalidEst != len(invalid)+tokenEstimateRequestOverhead {
		t.Fatalf("invalid UTF-8 estimate = %d, want %d", invalidEst, len(invalid)+tokenEstimateRequestOverhead)
	}

	// Non-CJK 3-byte scripts (e.g. Ethiopic/Amharic) frequently hit UTF-8 byte
	// fallback in BPE; 40 runes = 120 bytes must estimate >= 100 tokens.
	amharic := []byte(strings.Repeat("ሰላምዓለም", 7)) // 42 runes = 126 bytes
	amharicEst := EstimateWireTokens(amharic)
	if amharicEst < 105 {
		t.Fatalf("Amharic estimate = %d for 42 runes (126 bytes), want >= 105", amharicEst)
	}
}

func TestEstimateWireTokensRemainsConservativeOnDenseContent(t *testing.T) {
	// Dense non-word payloads (base64, SHA-256 hex, UUIDs, numeric CSV) split
	// tightly in BPE (~0.55-0.65 tokens/char). Estimates must stay safely >= 0.65/byte.
	cases := []struct {
		name    string
		payload string
		minRate float64
	}{
		{
			name:    "base64 hashes",
			payload: strings.Repeat("h1:AbCdEf1234567890GhIjKlMnOpQrStUvWxYz+1/2345= ", 20),
			minRate: 0.65,
		},
		{
			name:    "sha256 hex list",
			payload: strings.Repeat("e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855\n", 15),
			minRate: 0.68,
		},
		{
			name:    "uuids",
			payload: strings.Repeat("550e8400-e29b-41d4-a716-446655440000\n", 20),
			minRate: 0.62,
		},
		{
			name:    "digit csv",
			payload: strings.Repeat("12345,67890,98765,43210\n", 30),
			minRate: 0.65,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			est := EstimateWireTokens([]byte(tc.payload))
			rate := float64(est) / float64(len(tc.payload))
			if rate < tc.minRate {
				t.Fatalf("%s estimate = %d for %d bytes (rate %.2f), want >= %.2f",
					tc.name, est, len(tc.payload), rate, tc.minRate)
			}
			if est > len(tc.payload)+tokenEstimateRequestOverhead {
				t.Fatalf("%s estimate = %d exceeded upper bound %d", tc.name, est, len(tc.payload)+tokenEstimateRequestOverhead)
			}
		})
	}
}

func TestEstimateWireTokensIsDeterministicAndMonotonic(t *testing.T) {
	provider := NewOpenAICompatible("https://api.openai.com/v1", "key", nil)
	base := ChatRequest{
		Model: "gpt-6",
		Messages: []ChatMessage{
			{Role: "system", Content: "You are a concise assistant."},
			{Role: "user", Content: "Hello"},
		},
	}
	prev, err := provider.EstimateRequestTokens(base)
	if err != nil {
		t.Fatal(err)
	}
	// Identical call must be deterministic.
	again, err := provider.EstimateRequestTokens(base)
	if err != nil || again != prev {
		t.Fatalf("non-deterministic estimate: %d vs %d (err=%v)", prev, again, err)
	}
	for i := 1; i <= 10; i++ {
		base.Messages = append(base.Messages, ChatMessage{
			Role:    "user",
			Content: strings.Repeat("additional turn text ", i),
		})
		cur, err := provider.EstimateRequestTokens(base)
		if err != nil {
			t.Fatal(err)
		}
		if cur < prev {
			t.Fatalf("estimate decreased from %d to %d after appending message %d", prev, cur, i)
		}
		prev = cur
	}
}
