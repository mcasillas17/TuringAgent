package machine

import (
	"strings"
	"testing"
)

// gibibytes is a memory size in GiB that need not be whole, as the class
// boundaries are tested at 43.9, 57.9 and 87.9.
func gibibytes(n float64) uint64 { return uint64(n * float64(gib)) }

func TestRecommendFollowsTheTableOneRowAtATime(t *testing.T) {
	tests := []struct {
		name  string
		facts Facts
		want  Recommendation
	}{
		{
			name:  "Apple Silicon under the 48 GB class, the 24 GB Mac mini",
			facts: Facts{OS: "darwin", Arch: "arm64", AppleSilicon: true, MemoryBytes: 24 * gib},
			want:  Recommendation{Engine: "ollama", Label: "Ollama", Backend: "", ModelHint: "qwen2.5:7b", PreferredModel: "qwen2.5:7b"},
		},
		{
			name:  "Apple Silicon in the 48 GB class",
			facts: Facts{OS: "darwin", Arch: "arm64", AppleSilicon: true, MemoryBytes: 48 * gib},
			want:  Recommendation{Engine: "openai", Label: "ds4", Backend: "Metal", ModelHint: "Qwen4 35B Q4 (23.56 GiB weights); Mistral 5 Nano streams from SSD", PreferredModel: "deepseek-chat"},
		},
		{
			name:  "Apple Silicon in the 64 GB class",
			facts: Facts{OS: "darwin", Arch: "arm64", AppleSilicon: true, MemoryBytes: 64 * gib},
			want:  Recommendation{Engine: "openai", Label: "ds4", Backend: "Metal", ModelHint: "Mistral 5 Nano balanced (45.66 GiB) or Qwen4 35B Q4 (23.56 GiB weights)", PreferredModel: "deepseek-chat"},
		},
		{
			name:  "Apple Silicon in the 96-128 GB class",
			facts: Facts{OS: "darwin", Arch: "arm64", AppleSilicon: true, MemoryBytes: 128 * gib},
			want:  Recommendation{Engine: "openai", Label: "ds4", Backend: "Metal", ModelHint: "DeepSeek V4 Flash Q2 (at 128 GB also Mistral 5 Nano best or GLM 5.3 Flash Q2; Qwen4 35B Q4 fits all)", PreferredModel: "deepseek-chat"},
		},
		{
			name:  "AMD Strix Halo in the 96 GB+ class, the Framework Desktop",
			facts: Facts{OS: "linux", Arch: "amd64", StrixHalo: true, GPUs: []string{"amd"}, MemoryBytes: 127 * gib},
			want:  Recommendation{Engine: "openai", Label: "ds4", Backend: "ROCm", ModelHint: "DeepSeek V4 Flash Q2 or Mistral 5 Nano best (GLM 5.3 Flash Q2 streams from SSD; Qwen4 35B Q4 also runs on ROCm)", PreferredModel: "deepseek-chat"},
		},
		{
			name:  "Linux with an NVIDIA GPU in the 96 GB+ class",
			facts: Facts{OS: "linux", Arch: "amd64", GPUs: []string{"nvidia"}, MemoryBytes: 128 * gib},
			want:  Recommendation{Engine: "openai", Label: "ds4", Backend: "CUDA", ModelHint: "DeepSeek V4 Flash Q2 or Mistral 5 Nano best; at 128 GB also GLM 5.3 Flash Q2 (unified memory such as DGX Spark, or 96 GB+ total VRAM)", PreferredModel: "deepseek-chat"},
		},
		{
			name:  "an Intel Mac, even with 128 GiB",
			facts: Facts{OS: "darwin", Arch: "x86_64", MemoryBytes: 128 * gib},
			want:  Recommendation{Engine: "ollama", Label: "Ollama", ModelHint: "qwen2.5:7b", PreferredModel: "qwen2.5:7b"},
		},
		{
			name:  "Linux with no GPU and 128 GiB",
			facts: Facts{OS: "linux", Arch: "amd64", MemoryBytes: 128 * gib},
			want:  Recommendation{Engine: "ollama", Label: "Ollama", ModelHint: "qwen2.5:7b", PreferredModel: "qwen2.5:7b"},
		},
		{
			name:  "a Strix Halo below the 96 GB+ class",
			facts: Facts{OS: "linux", Arch: "amd64", StrixHalo: true, GPUs: []string{"amd"}, MemoryBytes: 64 * gib},
			want:  Recommendation{Engine: "ollama", Label: "Ollama", ModelHint: "qwen2.5:7b", PreferredModel: "qwen2.5:7b"},
		},
		{
			name:  "an NVIDIA box below the 96 GB+ class",
			facts: Facts{OS: "linux", Arch: "amd64", GPUs: []string{"nvidia"}, MemoryBytes: 24 * gib},
			want:  Recommendation{Engine: "ollama", Label: "Ollama", ModelHint: "qwen2.5:7b", PreferredModel: "qwen2.5:7b"},
		},
		{
			name:  "AMD without Strix Halo, an ordinary Radeon",
			facts: Facts{OS: "linux", Arch: "amd64", GPUs: []string{"amd"}, MemoryBytes: 128 * gib},
			want:  Recommendation{Engine: "ollama", Label: "Ollama", ModelHint: "qwen2.5:7b", PreferredModel: "qwen2.5:7b"},
		},
		{
			name:  "a Strix Halo that also has an NVIDIA GPU is a Strix Halo",
			facts: Facts{OS: "linux", Arch: "amd64", StrixHalo: true, GPUs: []string{"amd", "nvidia"}, MemoryBytes: 128 * gib},
			want:  Recommendation{Engine: "openai", Label: "ds4", Backend: "ROCm", ModelHint: "DeepSeek V4 Flash Q2 or Mistral 5 Nano best (GLM 5.3 Flash Q2 streams from SSD; Qwen4 35B Q4 also runs on ROCm)", PreferredModel: "deepseek-chat"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Recommend(tt.facts)

			if got.Reason == "" {
				t.Fatal("the recommendation gives no reason")
			}
			got.Reason = ""
			if got != tt.want {
				t.Fatalf("Recommend(%+v) =\n  %+v\nwant\n  %+v", tt.facts, got, tt.want)
			}
		})
	}
}

func TestRecommendClassBoundariesOnAppleSilicon(t *testing.T) {
	tests := []struct {
		gib         float64
		wantEngine  string
		wantBackend string
		wantHint    string
	}{
		{43.9, "ollama", "", "qwen2.5:7b"},
		{44, "openai", "Metal", "Qwen4 35B Q4 (23.56 GiB weights); Mistral 5 Nano streams from SSD"},
		{57.9, "openai", "Metal", "Qwen4 35B Q4 (23.56 GiB weights); Mistral 5 Nano streams from SSD"},
		{58, "openai", "Metal", "Mistral 5 Nano balanced (45.66 GiB) or Qwen4 35B Q4 (23.56 GiB weights)"},
		{87.9, "openai", "Metal", "Mistral 5 Nano balanced (45.66 GiB) or Qwen4 35B Q4 (23.56 GiB weights)"},
		{88, "openai", "Metal", "DeepSeek V4 Flash Q2 (at 128 GB also Mistral 5 Nano best or GLM 5.3 Flash Q2; Qwen4 35B Q4 fits all)"},
	}
	for _, tt := range tests {
		got := Recommend(Facts{OS: "darwin", Arch: "arm64", AppleSilicon: true, MemoryBytes: gibibytes(tt.gib)})

		if got.Engine != tt.wantEngine || got.Backend != tt.wantBackend || got.ModelHint != tt.wantHint {
			t.Errorf("%v GiB: %+v, want %s %q %q", tt.gib, got, tt.wantEngine, tt.wantBackend, tt.wantHint)
		}
	}
}

func TestRecommendClassBoundariesForTheLargeClassEngines(t *testing.T) {
	for name, facts := range map[string]Facts{
		"strix halo": {OS: "linux", StrixHalo: true, GPUs: []string{"amd"}},
		"nvidia":     {OS: "linux", GPUs: []string{"nvidia"}},
	} {
		for _, tt := range []struct {
			gib    float64
			ollama bool
		}{{43.9, true}, {44, true}, {57.9, true}, {58, true}, {87.9, true}, {88, false}} {
			facts.MemoryBytes = gibibytes(tt.gib)

			got := Recommend(facts)

			if (got.Engine == "ollama") != tt.ollama {
				t.Errorf("%s at %v GiB: %+v, want Ollama=%v", name, tt.gib, got, tt.ollama)
			}
		}
	}
}

func TestRecommendWithNoMemoryReadRecommendsOllamaAndSaysWhy(t *testing.T) {
	for _, facts := range []Facts{
		{OS: "darwin", Arch: "arm64", AppleSilicon: true},
		{OS: "linux", StrixHalo: true, GPUs: []string{"amd"}},
		{OS: "linux", GPUs: []string{"nvidia"}},
		{},
	} {
		got := Recommend(facts)

		if got.Engine != "ollama" || got.Label != "Ollama" || got.PreferredModel != "qwen2.5:7b" {
			t.Errorf("Recommend(%+v) = %+v, want Ollama", facts, got)
		}
		if !strings.Contains(got.Reason, "memory") {
			t.Errorf("Recommend(%+v).Reason = %q, want it to say the memory was not read", facts, got.Reason)
		}
	}
}

func TestEveryRecommendationNamesItsTableRow(t *testing.T) {
	seen := make(map[string]bool)
	for _, facts := range []Facts{
		{AppleSilicon: true, MemoryBytes: 24 * gib},
		{AppleSilicon: true, MemoryBytes: 48 * gib},
		{AppleSilicon: true, MemoryBytes: 64 * gib},
		{AppleSilicon: true, MemoryBytes: 128 * gib},
		{StrixHalo: true, MemoryBytes: 128 * gib},
		{GPUs: []string{"nvidia"}, MemoryBytes: 128 * gib},
		{MemoryBytes: 128 * gib},
		{},
	} {
		reason := Recommend(facts).Reason
		if seen[reason] {
			t.Errorf("reason %q is shared by two table rows", reason)
		}
		seen[reason] = true
	}
}

func TestPreferredModelIsWhatEachLabelServesTuringBest(t *testing.T) {
	for label, want := range map[string]string{"ds4": "deepseek-chat", "Ollama": "qwen2.5:7b", "OpenAI-compatible": "", "": ""} {
		if got := PreferredModel(label); got != want {
			t.Errorf("PreferredModel(%q) = %q, want %q", label, got, want)
		}
	}
	for _, facts := range []Facts{{AppleSilicon: true, MemoryBytes: 24 * gib}, {AppleSilicon: true, MemoryBytes: 128 * gib}, {StrixHalo: true, MemoryBytes: 128 * gib}} {
		if got := Recommend(facts); got.PreferredModel != PreferredModel(got.Label) {
			t.Errorf("Recommend(%+v).PreferredModel = %q, want PreferredModel(%q)", facts, got.PreferredModel, got.Label)
		}
	}
}

func TestRecommendReasonsQuoteTheMemoryClassFloors(t *testing.T) {
	tests := []struct {
		facts Facts
		wants []string
	}{
		{Facts{AppleSilicon: true, MemoryBytes: 24 * gib}, []string{"48 GB class", "under 44 GiB"}},
		{Facts{AppleSilicon: true, MemoryBytes: 48 * gib}, []string{"48 GB class", "44 to under 58 GiB"}},
		{Facts{AppleSilicon: true, MemoryBytes: 64 * gib}, []string{"64 GB class", "58 to under 88 GiB"}},
		{Facts{AppleSilicon: true, MemoryBytes: 128 * gib}, []string{"96-128 GB class", "88 GiB or more"}},
		{Facts{StrixHalo: true, MemoryBytes: 128 * gib}, []string{"96 GB+ class", "88 GiB or more"}},
		{Facts{GPUs: []string{"nvidia"}, MemoryBytes: 128 * gib}, []string{"96 GB+ class", "88 GiB or more"}},
	}
	for _, tt := range tests {
		reason := Recommend(tt.facts).Reason
		for _, want := range tt.wants {
			if !strings.Contains(reason, want) {
				t.Errorf("Recommend(%+v).Reason = %q, want it to contain %q", tt.facts, reason, want)
			}
		}
	}
}

func TestPreferredModelForSelectsDirectAliasesForAllDS4Families(t *testing.T) {
	tests := []struct {
		name      string
		label     string
		models    []string
		wantModel string
		wantAlias bool
	}{
		{"ollama default", "Ollama", []string{"qwen2.5:7b", "llama3:latest"}, "qwen2.5:7b", false},
		{"ollama without default model listed", "Ollama", []string{"llama3:latest"}, "", false},
		{"ds4 with deepseek-chat listed", "ds4", []string{"deepseek-chat", "deepseek-reasoner"}, "deepseek-chat", false},
		{"ds4 deepseek v4 flash listing", "ds4", []string{"deepseek-v4-flash", "deepseek-v4-pro"}, "deepseek-chat", true},
		{"ds4 deepseek v4.1 flash listing", "ds4", []string{"deepseek-v4.1-flash"}, "deepseek-chat", true},
		{"ds4 qwen4 35b listing", "ds4", []string{"qwen4-35b-a3b", "qwen4-35b-a3b-chat", "qwen4-35b-a3b-reasoner"}, "qwen4-35b-a3b-chat", false},
		{"ds4 mistral 5 nano listing", "ds4", []string{"mistral-5-nano", "mistral-5-nano-chat", "mistral-5-nano-reasoner"}, "mistral-5-nano-chat", false},
		{"ds4 mistral 5 flash listing", "ds4", []string{"mistral-5-flash", "mistral-5-flash-chat", "mistral-5-flash-reasoner"}, "mistral-5-flash-chat", false},
		{"ds4 glm 5.3 flash listing", "ds4", []string{"glm-5.3-flash", "glm-5.3-flash-chat", "glm-5.3-flash-reasoner"}, "glm-5.3-flash-chat", false},
		{"ds4 duplicate single chat alias", "ds4", []string{"qwen4-35b-a3b-chat", "qwen4-35b-a3b-chat"}, "qwen4-35b-a3b-chat", false},
		{"ds4 ambiguous multiple chat aliases", "ds4", []string{"alpha-chat", "beta-chat"}, "", false},
		{"ds4 bare -chat ignored", "ds4", []string{"-chat"}, "", false},
		{"ds4 mixed deepseek and custom model does not guess", "ds4", []string{"deepseek-v4-flash", "custom-model"}, "", false},
		{"ds4 unknown multi-model listing does not guess", "ds4", []string{"glm-5.3-q2", "qwen3-coder"}, "", false},
		{"ds4 empty listing", "ds4", nil, "", false},
		{"generic openai-compatible has no preferred alias", "OpenAI-compatible", []string{"qwen4-35b-a3b-chat"}, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotModel, gotAlias := PreferredModelFor(tt.label, tt.models)
			if gotModel != tt.wantModel || gotAlias != tt.wantAlias {
				t.Fatalf("PreferredModelFor(%q, %q) = (%q, %v), want (%q, %v)",
					tt.label, tt.models, gotModel, gotAlias, tt.wantModel, tt.wantAlias)
			}
		})
	}
}
