package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mcasillas17/TuringAgent/turing-backend/cmd/turing/internal/host"
)

type doctorHarness struct {
	*harness
	docker  fakeReply
	compose fakeReply
	colima  fakeReply
}

var composeVersionArgs = []string{"compose", "version", "--short"}

func colimaCall(args ...string) func(host.Command) bool {
	return func(cmd host.Command) bool {
		return cmd.Name == "colima" && strings.Join(cmd.Args, " ") == strings.Join(args, " ")
	}
}

func newDoctorHarness(t *testing.T) *doctorHarness {
	t.Helper()
	h := newHarness(t)
	h.GOOS = "darwin"
	h.Geteuid = os.Geteuid
	h.Environ = []string{"PATH=/usr/bin:/bin"}

	// Provision valid 0700 bind-source directories.
	for _, name := range doctorBindDirs {
		dir := filepath.Join(h.BackendDir, name)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}

	memRoot := filepath.Join(h.BackendDir, "memory")
	h.writeEnv(fullEnv("MEMORY_DISPLAY_ROOT='" + memRoot + "'"))
	h.engine.serve("127.0.0.1:11434", 200, ollamaTags)

	return &doctorHarness{
		harness: h,
		docker:  fakeReply{stdout: "27.4.0\n"},
		compose: fakeReply{stdout: "2.32.1\n"},
		colima:  fakeReply{stdout: "colima version 0.8.1\n"},
	}
}

func (d *doctorHarness) doctor(args ...string) int {
	d.t.Helper()
	d.runner.on(dockerCall(dockerInfoArgs...), d.docker)
	d.runner.on(dockerCall(composeVersionArgs...), d.compose)
	d.runner.on(colimaCall("version"), d.colima)
	return d.run(append([]string{"doctor"}, args...)...)
}

func TestDoctorHealthyHostExitsZeroAndPrintsNoSecrets(t *testing.T) {
	d := newDoctorHarness(t)

	if code := d.doctor(); code != 0 {
		t.Fatalf("exit = %d, want 0\nstdout:\n%s\nstderr:\n%s", code, d.out, d.errOut)
	}
	out := d.out.String()
	for _, want := range []string{
		"[OK]   Docker",
		"[OK]   Compose",
		"[OK]   Env file",
		"[OK]   Bind dirs",
		"[OK]   Engine",
		"[OK]   Model",
		"Ready:",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in doctor output:\n%s", want, out)
		}
	}
	for _, secret := range []string{testKey, canaryOpenAI, canaryGen} {
		if strings.Contains(out, secret) {
			t.Errorf("doctor output leaked secret %q", secret)
		}
	}
}

func TestDoctorDockerDownSuggestsColimaStartOnMacOS(t *testing.T) {
	d := newDoctorHarness(t)
	d.docker = fakeReply{stderr: "Cannot connect to the Docker daemon", code: 1}

	if code := d.doctor(); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	out := d.out.String()
	if !strings.Contains(out, "[FAIL] Docker") || !strings.Contains(out, "Fix: colima start") {
		t.Fatalf("expected colima start fix, got:\n%s", out)
	}
}

func TestDoctorDockerDownWithoutColimaSuggestsDockerDesktopOrColima(t *testing.T) {
	d := newDoctorHarness(t)
	d.docker = fakeReply{stderr: "Cannot connect to the Docker daemon", code: 1}
	d.colima = fakeReply{code: 127, err: os.ErrNotExist}

	if code := d.doctor(); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	out := d.out.String()
	if !strings.Contains(out, "open -a Docker") || !strings.Contains(out, "colima start") {
		t.Fatalf("expected Docker Desktop / colima hint, got:\n%s", out)
	}
}

func TestDoctorComposeMissingOrV1FailsWithFix(t *testing.T) {
	for name, reply := range map[string]fakeReply{
		"missing": {code: 1, stderr: "unknown shorthand"},
		"v1":      {stdout: "1.29.2\n"},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDoctorHarness(t)
			d.compose = reply
			if code := d.doctor(); code != 1 {
				t.Fatalf("exit = %d, want 1", code)
			}
			out := d.out.String()
			if !strings.Contains(out, "[FAIL] Compose") || !strings.Contains(out, "brew install docker-compose") {
				t.Fatalf("unexpected Compose failure output:\n%s", out)
			}
		})
	}
}

func TestDoctorDetectsMissingAndInsecureDotEnv(t *testing.T) {
	t.Run("missing .env suggests ./turing setup", func(t *testing.T) {
		d := newDoctorHarness(t)
		if err := os.Remove(filepath.Join(d.BackendDir, ".env")); err != nil {
			t.Fatal(err)
		}
		if code := d.doctor(); code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		out := d.out.String()
		if !strings.Contains(out, "[FAIL] Env file") ||
			!strings.Contains(out, "cd '"+d.BackendDir+"' && ./turing setup") {
			t.Fatalf("unexpected output:\n%s", out)
		}
		// Engine and default model still probed even before .env exists!
		if !strings.Contains(out, "[OK]   Engine") || !strings.Contains(out, "[OK]   Model") {
			t.Fatalf("expected default engine/model probe without .env:\n%s", out)
		}
	})

	t.Run("world-readable .env suggests chmod 600 .env", func(t *testing.T) {
		d := newDoctorHarness(t)
		if err := os.Chmod(filepath.Join(d.BackendDir, ".env"), 0o644); err != nil {
			t.Fatal(err)
		}
		if code := d.doctor(); code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		out := d.out.String()
		if !strings.Contains(out, "mode 0644") || !strings.Contains(out, "chmod 600 .env") {
			t.Fatalf("unexpected output:\n%s", out)
		}
	})

	t.Run("malformed .env suggests moving aside rather than plain setup", func(t *testing.T) {
		d := newDoctorHarness(t)
		d.writeEnv("TURING_CLIENT_API_KEY=bad\x00value\n")
		if code := d.doctor(); code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		out := d.out.String()
		if !strings.Contains(out, "mv .env .env.broken && ./turing setup") {
			t.Fatalf("expected mv .env.broken fix:\n%s", out)
		}
	})

	t.Run("symlinked .env refused with backend-anchored removal", func(t *testing.T) {
		d := newDoctorHarness(t)
		envPath := filepath.Join(d.BackendDir, ".env")
		_ = os.Remove(envPath)
		target := filepath.Join(t.TempDir(), "real.env")
		if err := os.WriteFile(target, []byte("A=1\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, envPath); err != nil {
			t.Fatal(err)
		}
		if code := d.doctor(); code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		out := d.out.String()
		if !strings.Contains(out, "not a symlink") || !strings.Contains(out, "cd '"+d.BackendDir+"' && rm .env && ./turing setup") {
			t.Fatalf("unexpected symlink .env output:\n%s", out)
		}
	})

	t.Run("missing generated keys and invalid MEMORY_DISPLAY_ROOT detected", func(t *testing.T) {
		d := newDoctorHarness(t)
		d.writeEnv("MEMORY_DISPLAY_ROOT=$HOME/memory\n")
		if code := d.doctor(); code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		out := d.out.String()
		if !strings.Contains(out, "missing generated key") || !strings.Contains(out, "MEMORY_DISPLAY_ROOT") {
			t.Fatalf("unexpected env validation output:\n%s", out)
		}
	})
}

func TestDoctorDetectsBindDirAndDatabaseFileHygieneIssues(t *testing.T) {
	t.Run("wrong mode and missing dir", func(t *testing.T) {
		d := newDoctorHarness(t)
		if err := os.Chmod(filepath.Join(d.BackendDir, "memory"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.RemoveAll(filepath.Join(d.BackendDir, "team")); err != nil {
			t.Fatal(err)
		}
		if code := d.doctor(); code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		out := d.out.String()
		if !strings.Contains(out, "memory/ has mode 0755") ||
			!strings.Contains(out, "team/ is missing") ||
			!strings.Contains(out, "chmod 700 memory") ||
			!strings.Contains(out, "./scripts/init.sh") {
			t.Fatalf("unexpected bind-dir failure output:\n%s", out)
		}
	})

	t.Run("symlinked sandbox and missing team orders rm before init.sh", func(t *testing.T) {
		d := newDoctorHarness(t)
		sandbox := filepath.Join(d.BackendDir, "sandbox")
		if err := os.RemoveAll(sandbox); err != nil {
			t.Fatal(err)
		}
		if err := os.RemoveAll(filepath.Join(d.BackendDir, "team")); err != nil {
			t.Fatal(err)
		}
		target := t.TempDir()
		if err := os.Symlink(target, sandbox); err != nil {
			t.Fatal(err)
		}
		if code := d.doctor(); code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		out := d.out.String()
		rmIdx := strings.Index(out, "rm sandbox")
		initIdx := strings.Index(out, "./scripts/init.sh")
		if rmIdx < 0 || initIdx < 0 || rmIdx > initIdx {
			t.Fatalf("rm sandbox must appear before ./scripts/init.sh:\n%s", out)
		}
	})

	t.Run("wrong ownership suggests sudo chown and bad mcp.json mode suggests chmod 600", func(t *testing.T) {
		d := newDoctorHarness(t)
		d.Geteuid = func() int { return os.Geteuid() + 1 }
		mcpFile := filepath.Join(d.BackendDir, "mcp", "mcp.json")
		if err := os.WriteFile(mcpFile, []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(mcpFile, 0o644); err != nil {
			t.Fatal(err)
		}
		if code := d.doctor(); code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		out := d.out.String()
		if !strings.Contains(out, "sudo chown -R") || !strings.Contains(out, "chmod 600 mcp/mcp.json") {
			t.Fatalf("expected sudo chown and mcp.json chmod 600:\n%s", out)
		}
	})

	t.Run("database file with mode 0644 refused", func(t *testing.T) {
		d := newDoctorHarness(t)
		dbFile := filepath.Join(d.BackendDir, "data", "turing.db")
		if err := os.WriteFile(dbFile, []byte("placeholder"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(dbFile, 0o644); err != nil {
			t.Fatal(err)
		}
		if code := d.doctor(); code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		out := d.out.String()
		if !strings.Contains(out, "data/turing.db has mode 0644") || !strings.Contains(out, "chmod 600 data/turing.db") {
			t.Fatalf("unexpected db file output:\n%s", out)
		}
	})
}

func TestDoctorDetectsMissingModelAndPrintsOllamaPullCommand(t *testing.T) {
	d := newDoctorHarness(t)
	d.engine.serve("127.0.0.1:11434", 200, `{"models":[{"name":"llama3.2:latest"}]}`)

	if code := d.doctor(); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	out := d.out.String()
	if !strings.Contains(out, "[OK]   Engine") {
		t.Fatalf("expected Engine OK:\n%s", out)
	}
	if !strings.Contains(out, "[FAIL] Model") ||
		!strings.Contains(out, "Fix: ollama pull qwen2.5:7b") ||
		!strings.Contains(out, "./turing engine use ollama --model llama3.2:latest") {
		t.Fatalf("expected ollama pull fix command:\n%s", out)
	}
}

func TestDoctorDetectsUnreachableLocalEngine(t *testing.T) {
	d := newDoctorHarness(t)
	d.engine.routes = nil // nothing listening on 127.0.0.1:11434

	if code := d.doctor(); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	out := d.out.String()
	if !strings.Contains(out, "[FAIL] Engine") || !strings.Contains(out, "Fix: ollama serve") || !strings.Contains(out, "[FAIL] Model") {
		t.Fatalf("expected engine & model failure:\n%s", out)
	}
}

func TestDoctorEngineMisconfigurationsAndLinuxPaths(t *testing.T) {
	t.Run("localhost engine URL suggests config set not ollama serve", func(t *testing.T) {
		d := newDoctorHarness(t)
		memRoot := filepath.Join(d.BackendDir, "memory")
		d.writeEnv(fullEnv("MEMORY_DISPLAY_ROOT='"+memRoot+"'", "TURING_LOCAL_ENGINE_URL=http://localhost:11434"))
		if code := d.doctor(); code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		out := d.out.String()
		if strings.Contains(out, "ollama serve") || !strings.Contains(out, "./turing config set TURING_LOCAL_ENGINE_URL http://host.docker.internal:11434") {
			t.Fatalf("unexpected localhost URL fix:\n%s", out)
		}
	})

	t.Run("invalid TURING_LOCAL_ENGINE never prints empty ollama pull", func(t *testing.T) {
		d := newDoctorHarness(t)
		memRoot := filepath.Join(d.BackendDir, "memory")
		d.writeEnv(fullEnv("MEMORY_DISPLAY_ROOT='"+memRoot+"'", "TURING_LOCAL_ENGINE=bogus"))
		if code := d.doctor(); code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		out := d.out.String()
		if strings.Contains(out, "ollama pull") || !strings.Contains(out, "./turing engine use ollama") {
			t.Fatalf("unexpected invalid engine output:\n%s", out)
		}
	})

	t.Run("openai-compatible missing model suggests engine use openai", func(t *testing.T) {
		d := newDoctorHarness(t)
		memRoot := filepath.Join(d.BackendDir, "memory")
		d.writeEnv(fullEnv(
			"MEMORY_DISPLAY_ROOT='"+memRoot+"'",
			"TURING_LOCAL_ENGINE=openai",
			"TURING_LOCAL_ENGINE_URL=http://host.docker.internal:8000/v1",
			"TURING_LOCAL_MODEL=missing-model",
		))
		d.engine.serve("127.0.0.1:8000", 200, `{"data":[{"id":"qwen3-32b"}]}`)
		if code := d.doctor(); code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		out := d.out.String()
		if !strings.Contains(out, "[OK]   Engine") || !strings.Contains(out, "./turing engine use openai --url http://host.docker.internal:8000/v1 --model qwen3-32b") {
			t.Fatalf("unexpected openai output:\n%s", out)
		}
	})

	t.Run("linux paths suggest systemctl, compose-plugin, and bridge bind fix", func(t *testing.T) {
		d := newDoctorHarness(t)
		d.GOOS = "linux"
		d.gateway = "172.17.0.1"
		d.docker = fakeReply{code: 1}
		d.compose = fakeReply{code: 1}
		// Engine answers only on 127.0.0.1, not on Linux bridge 172.17.0.1.
		d.engine.routes = nil
		d.engine.serve("127.0.0.1:11434", 200, ollamaTags)
		if code := d.doctor(); code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		out := d.out.String()
		if !strings.Contains(out, "sudo systemctl start docker") ||
			!strings.Contains(out, "docker-compose-plugin") ||
			!strings.Contains(out, "OLLAMA_HOST=172.17.0.1") ||
			strings.Contains(out, "Fix: ollama serve") {
			t.Fatalf("unexpected linux doctor output:\n%s", out)
		}
	})
}
