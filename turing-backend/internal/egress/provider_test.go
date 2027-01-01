package egress

import (
	"strings"
	"testing"
)

// An engine label is shown to the user verbatim and never routed on, so it is
// short, printable text: no control, format or line-separator characters that
// could break a line or reorder what is shown around it.
func TestValidateEngineLabel(t *testing.T) {
	for _, label := range []string{"ds4", "llama.cpp", "LM Studio", "Ollama · Metal", strings.Repeat("a", 64)} {
		if err := ValidateEngineLabel(label); err != nil {
			t.Fatalf("%q: %v", label, err)
		}
	}
	for name, label := range map[string]string{
		"empty": "", "newline": "a\nb", "65 bytes": strings.Repeat("a", 65), "invalid UTF-8": "\xff",
		"escape": "a\x1b[31m", "line separator": "a\u2028b", "paragraph separator": "a\u2029b",
		"bidi override": "a\u202eb", "zero-width space": "a\u200bb",
	} {
		if err := ValidateEngineLabel(label); err == nil {
			t.Fatalf("%s: accepted %q", name, label)
		}
	}
}

func TestValidateLocalEngineID(t *testing.T) {
	for _, valid := range []string{"ollama", "ds4", "openai", "local-vllm_1", "a", strings.Repeat("a", 64)} {
		if err := ValidateLocalEngineID(valid); err != nil {
			t.Fatalf("ValidateLocalEngineID(%q) = %v, want nil", valid, err)
		}
	}
	for name, invalid := range map[string]string{
		"empty":            "",
		"uppercase":        "DS4",
		"leading hyphen":   "-ds4",
		"leading under":    "_ds4",
		"space":            "ds 4",
		"slash":            "ds4/v1",
		"too long":         strings.Repeat("a", 65),
		"control char":     "ds4\n",
		"trailing spaces":  "ds4 ",
		"non-ascii letter": "ds4é",
	} {
		if err := ValidateLocalEngineID(invalid); err == nil {
			t.Fatalf("%s: ValidateLocalEngineID(%q) = nil, want error", name, invalid)
		}
	}
}
