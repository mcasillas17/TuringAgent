package cli

import (
	"strings"
	"testing"
)

func TestEngineUseDS4ShorthandAndResolution(t *testing.T) {
	t.Run("engine use ds4 needs no url or model", func(t *testing.T) {
		h := newConfigHarness(t)
		h.writeEnv(fullEnv("TURING_LOCAL_ENGINE=ollama", "TURING_LOCAL_ENGINE_URL=http://host.docker.internal:11434"))

		if code := h.runEngine("use", "ds4", "--no-apply", "--yes"); code != 0 {
			t.Fatalf("exit %d\nstdout: %s\nstderr: %s", code, h.out.String(), h.errOut.String())
		}
		h.wantEnv(t, map[string]string{
			"TURING_LOCAL_ENGINE":       "ds4",
			"TURING_LOCAL_ENGINE_URL":   "",
			"TURING_LOCAL_MODEL":        "deepseek-chat",
			"TURING_LOCAL_ENGINE_LABEL": "",
		})
	})

	t.Run("engine use ds4 clears previous API key when TURING_DS4_URL points to another server", func(t *testing.T) {
		h := newConfigHarness(t)
		h.writeEnv(fullEnv(
			"TURING_LOCAL_ENGINE=openai",
			"TURING_LOCAL_ENGINE_URL=http://host.docker.internal:8000/v1",
			"TURING_LOCAL_ENGINE_API_KEY=sk-OLD-SERVER-CANARY",
			"TURING_DS4_URL=http://host.docker.internal:8001/v1",
		))

		if code := h.runEngine("use", "ds4", "--no-apply", "--yes"); code != 0 {
			t.Fatalf("exit %d\nstdout: %s\nstderr: %s", code, h.out.String(), h.errOut.String())
		}
		h.wantEnv(t, map[string]string{
			"TURING_LOCAL_ENGINE":         "ds4",
			"TURING_LOCAL_ENGINE_API_KEY": "",
		})
		if !strings.Contains(h.out.String(), engineKeyRemoved) {
			t.Fatalf("stdout missing removed key notice:\n%s", h.out.String())
		}
	})

	t.Run("doctor engineProblemFix preserves ds4 instead of switching to ollama", func(t *testing.T) {
		h := newHarness(t)
		fix := h.engineProblemFix(engineResult{
			Engine:  engineDS4,
			URL:     ds4EngineURL,
			Problem: "the engine did not answer",
		})
		if strings.Contains(fix, "engine use ollama") || !strings.Contains(fix, "engine detect") {
			t.Fatalf("doctor fix for stopped ds4 = %q, want engine detect (not engine use ollama)", fix)
		}
	})

	t.Run("engine use ds4 with custom url, model, and api key", func(t *testing.T) {
		h := newConfigHarness(t)
		h.writeEnv(fullEnv("TURING_LOCAL_ENGINE=ollama"))
		h.Stdin = strings.NewReader("ds4-secret-key\n")

		if code := h.runEngine("use", "ds4",
			"--url", "http://127.0.0.1:8088/v1",
			"--model", "deepseek-v4-flash",
			"--api-key-stdin",
			"--no-apply", "--yes",
		); code != 0 {
			t.Fatalf("exit %d\nstdout: %s\nstderr: %s", code, h.out.String(), h.errOut.String())
		}
		h.wantEnv(t, map[string]string{
			"TURING_LOCAL_ENGINE":         "ds4",
			"TURING_LOCAL_ENGINE_URL":     "http://host.docker.internal:8088/v1",
			"TURING_LOCAL_MODEL":          "deepseek-v4-flash",
			"TURING_LOCAL_ENGINE_API_KEY": "ds4-secret-key",
		})
	})

	t.Run("resolveEngine resolves ds4 defaults and sidecar keys", func(t *testing.T) {
		got, err := resolveEngine(dotEnv(t, "TURING_LOCAL_ENGINE=ds4\n"))
		if err != nil {
			t.Fatalf("resolveEngine(ds4 defaults): %v", err)
		}
		if got.engine != "ds4" || got.url != ds4EngineURL || got.model != "deepseek-chat" {
			t.Fatalf("resolveEngine(ds4 defaults) = %+v", got)
		}

		got, err = resolveEngine(dotEnv(t, "TURING_LOCAL_ENGINE=ds4\nTURING_DS4_URL=http://host.docker.internal:8100/v1\nTURING_DS4_MODEL=deepseek-v4-pro\nTURING_DS4_API_KEY=k\n"))
		if err != nil {
			t.Fatalf("resolveEngine(ds4 overrides): %v", err)
		}
		if got.url != "http://host.docker.internal:8100/v1" || got.model != "deepseek-v4-pro" || got.apiKey != "k" {
			t.Fatalf("resolveEngine(ds4 overrides) = %+v", got)
		}
	})
}
