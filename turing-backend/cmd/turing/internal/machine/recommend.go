package machine

import (
	"fmt"
	"slices"
)

// Recommendation is the engine suited to a machine, from the table in
// docs/architecture/local-engines.md.
type Recommendation struct {
	// Engine is the TURING_LOCAL_ENGINE value: "ollama" or "openai".
	Engine string
	// Label is what the owner is told to run: "Ollama" or "ds4".
	Label string
	// Backend is the GPU API ds4 runs on: "Metal", "ROCm" or "CUDA". Ollama
	// has none to name.
	Backend string
	// ModelHint is the model the table names for this machine.
	ModelHint string
	// PreferredModel is the name Turing would serve it under: Ollama's
	// default, or the non-thinking alias ds4 serves.
	PreferredModel string
	// Reason names the table row in words.
	Reason string
}

// The memory classes, in GiB. The tolerance below the nominal 48, 64 and 96 GB
// covers what firmware and the kernel keep for themselves.
const (
	gib             = uint64(1) << 30
	class48Floor    = 44 * gib
	class64Floor    = 58 * gib
	class96Floor    = 88 * gib
	ollamaModel     = "qwen2.5:7b"
	ds4ServedModel  = "deepseek-chat"
	ollamaLabel     = "Ollama"
	ds4Label        = "ds4"
	engineOllama    = "ollama"
	engineOpenAI    = "openai"
	reasonNoRowFits = "no larger-model row of the table fits this machine, so Ollama with its default model is the safe choice"
)

func ollama(reason string) Recommendation {
	return Recommendation{Engine: engineOllama, Label: ollamaLabel, ModelHint: ollamaModel, PreferredModel: PreferredModel(ollamaLabel), Reason: reason}
}

func ds4(backend, modelHint, reason string) Recommendation {
	return Recommendation{Engine: engineOpenAI, Label: ds4Label, Backend: backend, ModelHint: modelHint, PreferredModel: PreferredModel(ds4Label), Reason: reason}
}

// PreferredModel is the model to ask the engine a label names for when it
// lists it: Ollama's default, or the non-thinking alias ds4 serves. Any other
// engine has none.
func PreferredModel(label string) string {
	switch label {
	case ollamaLabel:
		return ollamaModel
	case ds4Label:
		return ds4ServedModel
	default:
		return ""
	}
}

// Recommend picks the engine for the machine. Memory it could not read is 0,
// which recommends Ollama: the table is about large-memory machines, and a
// wrong guess toward ds4 costs more than a wrong guess toward Ollama.
func Recommend(f Facts) Recommendation {
	if f.MemoryBytes == 0 {
		return ollama("this machine's memory could not be read, so Turing recommends Ollama, which fits any machine")
	}
	switch {
	case f.AppleSilicon && f.MemoryBytes < class48Floor:
		return ollama(fmt.Sprintf("Apple Silicon with less memory than the 48 GB class (under %d GiB)", class48Floor/gib))
	case f.AppleSilicon && f.MemoryBytes < class64Floor:
		return ds4("Metal", "Qwen4 35B Q4 (23.56 GiB weights); Mistral 5 Nano streams from SSD",
			fmt.Sprintf("Apple Silicon in the 48 GB class (%d to under %d GiB)", class48Floor/gib, class64Floor/gib))
	case f.AppleSilicon && f.MemoryBytes < class96Floor:
		return ds4("Metal", "Mistral 5 Nano balanced (45.66 GiB) or Qwen4 35B Q4 (23.56 GiB weights)",
			fmt.Sprintf("Apple Silicon in the 64 GB class (%d to under %d GiB)", class64Floor/gib, class96Floor/gib))
	case f.AppleSilicon:
		return ds4("Metal", "DeepSeek V4 Flash Q2 (at 128 GB also Mistral 5 Nano best or GLM 5.3 Flash Q2; Qwen4 35B Q4 fits all)",
			fmt.Sprintf("Apple Silicon in the 96-128 GB class (%d GiB or more)", class96Floor/gib))
	case f.StrixHalo && f.MemoryBytes >= class96Floor:
		return ds4("ROCm", "DeepSeek V4 Flash Q2 or Mistral 5 Nano best (GLM 5.3 Flash Q2 streams from SSD; Qwen4 35B Q4 also runs on ROCm)",
			fmt.Sprintf("an AMD Strix Halo in the 96 GB+ class (%d GiB or more, counting the memory the GPU reserves)", class96Floor/gib))
	case slices.Contains(f.GPUs, "nvidia") && f.MemoryBytes >= class96Floor:
		return ds4("CUDA", "DeepSeek V4 Flash Q2 or Mistral 5 Nano best; at 128 GB also GLM 5.3 Flash Q2 (unified memory such as DGX Spark, or 96 GB+ total VRAM)",
			fmt.Sprintf("Linux with an NVIDIA GPU in the 96 GB+ class (%d GiB or more)", class96Floor/gib))
	default:
		return ollama(reasonNoRowFits)
	}
}
