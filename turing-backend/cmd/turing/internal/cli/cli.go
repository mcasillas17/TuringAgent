// Package cli is the turing command: the commands an owner runs in a terminal
// on the server, and the environment they run against. Everything outside this
// process — files, Docker, the orchestrator, the terminal — reaches a command
// through Env, so tests run the real commands against fakes.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/cmd/turing/internal/envfile"
	"github.com/mcasillas17/TuringAgent/turing-backend/cmd/turing/internal/host"
	"github.com/mcasillas17/TuringAgent/turing-backend/cmd/turing/internal/machine"
	"golang.org/x/term"
)

// Usage is the text `help` prints.
const Usage = `Usage: ./turing <command> [options]

Commands:
  setup [--yes] [--engine ollama|ds4|openai] [--url URL] [--model M] [--label L]
        [--remote-url URL] [--remote-model M] [--remote-key-stdin] [--team on|off]
                             set Turing up, or go through its main choices again: provision with
                             ./scripts/init.sh (no secret is ever regenerated), build the images, choose the
                             local engine and model from what answers on this machine and what Turing
                             recommends for it, optionally a remote model and the agent team (experimental),
                             check and save the choices, start Turing, prove the engine and show how the
                             app connects. At a terminal it asks; --yes asks nothing: the flags win, a rerun
                             keeps every current choice, and a first run takes the recommended engine only
                             when it is the one engine answering. --url, --model and --label go with --engine,
                             as for engine use. The remote model's key is never taken on the command line:
                             --remote-key-stdin reads it, with typing hidden at a terminal
  start [--build]            start Turing and wait until it is healthy
                             (--build rebuilds the images first; run it after pulling a new version)
  stop                       stop Turing; it stays stopped after a reboot
  restart [--build] [--yes]  stop, then start; this ends a reply in progress, so it asks first
  logs [service] [-f]        show a service's recent log; -f follows it
                             (service: orchestrator, runtime, files or system; default: all)
  status                     one-screen health report; exits 1 when a check fails
  doctor                     first-run local-readiness preflight (Docker/Colima, Compose v2, .env,
                             bind-source directories, local engine and model pull); prints exact fix
                             commands and exits 1 when action is needed
  connect [--rotate-key] [--yes]
                             show how the app connects; --rotate-key makes a new app key
                             and, when you agree, applies it by restarting the orchestrator
  config                     change settings in a menu (at a terminal)
  config show                list the settings you can change; a secret shows only as set or not set
  config get KEY             print one setting; a secret is never printed
  config set KEY [VALUE] [--stdin] [--yes] [--no-apply]
                             check a new value with the services, save it in .env, then apply it
                             (a secret is never taken on the command line: it is asked for with
                             typing hidden, or read from standard input with --stdin;
                             --no-apply saves without restarting; KEY may be TURING_AGENT_API_KEYS.<name>;
                             a change to the local engine is then proved with engine check)
  config unset KEY [--yes] [--no-apply]
                             clear a setting the same way; TURING_AGENT_API_KEYS.<name> removes one agent
  help                       show this text
  engine detect [--url URL]  show this machine's memory and GPU, the local model engines that answer on it,
                             and the one Turing recommends; it changes nothing
                             (--url also asks that address; localhost and 127.0.0.1 become host.docker.internal,
                             which is how the containers name this machine)
  engine use <ollama|ds4|openai> [--url URL] [--model M] [--context N] [--label L]
             [--api-key-stdin] [--yes] [--no-apply]
                             point Turing at a local model engine, saved and applied as config set does,
                             then run engine check; openai needs --url and --model, while ollama and ds4
                             without them use the runtime's defaults (localhost and 127.0.0.1 in --url become
                             host.docker.internal; --label names the engine in the app, ds4 by default
                             for ds4 or openai on port 8000; --context sets the context window in tokens; the
                             engine's API key is never taken on the command line: --api-key-stdin reads
                             it from standard input, or asks with typing hidden at a terminal)
  engine check [--engine ollama|ds4|openai|all]
                             prove a configured local engine works for Turing from inside the runtime:
                             it answers, lists the model, streams a reply and calls a tool
                             (--engine selects one configured engine or all configured engines;
                             default is the primary local engine)
  harness detect [--json]    discover installed external agent harness CLIs (claude, codex, copilot,
                             antigravity) on this machine without executing them and print example
                             TURING_HARNESS_PROFILES_JSON configuration
  harness status             show external agent harness routing state, validate configured profiles
                             and MCP bridge settings without printing secrets, and cross-reference
                             installed host CLIs on PATH
  export --out PATH [--session ID] [--no-sessions] [--no-memory] [--include-inbox] [--key-stdin]
                             stream allowlisted chat sessions and memory vault files to an open
                             JSONL file (mode 0600) with no secrets, tokens, or approval IDs
                             (--key-stdin reads a 64-hex database DEK from stdin for encrypted databases)
  backup [create [--key-stdin]|list|verify [BACKUP] [--key-stdin]]
                             take a WAL-aware verified backup under data/backups/, list managed
                             backups, or verify an existing backup read-only
  restore <BACKUP> [--yes] [--key-stdin]
                             verify a managed backup and atomically restore data/turing.db
                             while Turing is stopped (the current database is saved aside first)
  rehearse [--backup PATH] [--image IMAGE] [--key-stdin]
                             rehearse migrations and database invariants on a restored backup copy
                             inside a network-less, isolated one-off orchestrator container
                             (--key-stdin streams a 64-hex database DEK over stdin for encrypted backups)
  eval [--deterministic] [--live] [--concurrency-kv]
       [--model M] [--vision-model M] [--engine ollama|openai] [--url URL]
       [--levels 1,2,4] [--out PATH]
                             run Turing's EVAL-001 / AGT-000 graduation suites via go test without
                             opening the live database: --deterministic runs the CI scenario and
                             model-surface suites (default when no suite flag is given), --live
                             exercises tool calling, delegation fidelity, abstention, and optional
                             vision modality against your local engine, and --concurrency-kv
                             benchmarks parallel multi-slot KV-cache throughput & p50/p95 latency
                             (concurrency 1 vs 2 vs 4). --out writes a new 0600 JSON (.json) or
                             Markdown (.md) graduation report stating whether default-on delegation
                             and concurrency > 1 gates passed
`

// serviceNames pairs each service's friendly name with its Compose name, in
// the order a problem is reported.
var serviceNames = []struct{ Friendly, Compose string }{
	{"orchestrator", "turing-orchestrator"},
	{"runtime", "turing-agent-runtime-general"},
	{"files", "turing-mcp-files"},
	{"system", "turing-mcp-system"},
}

const (
	portKey      = "ORCHESTRATOR_PUBLIC_PORT"
	clientKey    = "TURING_CLIENT_API_KEY"
	defaultPort  = 3000
	logTailLines = "200"
)

// Env is everything a command touches outside its own variables.
type Env struct {
	BackendDir string
	Stdin      io.Reader
	Stdout     io.Writer
	Stderr     io.Writer
	// Environ is the process environment, as os.Environ returns it.
	Environ []string
	Getenv  func(string) string
	Geteuid func() int
	Getegid func() int
	GOOS    string
	Runner  host.Runner
	// Health asks the orchestrator on 127.0.0.1:port whether it is healthy.
	Health func(ctx context.Context, port int, key string) error
	// HealthReport, when set, fetches the full structured readiness and queue
	// pressure report for ./turing status. When nil, status falls back to Health.
	HealthReport func(ctx context.Context, port int, key string) (host.HealthReport, error)
	// IsTerminal is true when a person can be asked: stdin and stdout are both
	// terminals.
	IsTerminal bool
	// ReadSecret prompts and reads a line with echo off.
	ReadSecret func(prompt string) (string, error)
	// HealthTimeout and PollInterval bound waitHealthy.
	HealthTimeout, PollInterval time.Duration
	// RehearseLockTimeout bounds how long `./turing rehearse` waits for an
	// active orphan sweep lock before refusing as busy (default 10s).
	RehearseLockTimeout time.Duration
	// AvailableSpace returns available bytes on the filesystem containing dir.
	// When nil, defaults to unix.Statfs.
	AvailableSpace func(dir string) (uint64, error)
	// EngineClient fetches the local engine's model list from this machine. Its
	// Timeout bounds one request, and it must not follow redirects.
	EngineClient *http.Client
	// BridgeGateway returns the address of Docker's default bridge, which is
	// where host.docker.internal leads on Linux.
	BridgeGateway func(ctx context.Context) (string, error)
	// Machine reads this computer's operating system, memory and GPUs.
	Machine machine.Reader
	// LookPath optionally overrides exec.LookPath for deterministic CLI tests.
	LookPath func(string) (string, error)
}

// OSEnv is the Env for this process.
func OSEnv(backendDir string) Env {
	terminal := term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
	return Env{
		BackendDir:   backendDir,
		Stdin:        os.Stdin,
		Stdout:       os.Stdout,
		Stderr:       os.Stderr,
		Environ:      os.Environ(),
		Getenv:       os.Getenv,
		Geteuid:      os.Geteuid,
		Getegid:      os.Getegid,
		GOOS:         runtime.GOOS,
		Runner:       host.ExecRunner{},
		Health:       host.CheckOrchestratorReachable,
		HealthReport: host.FetchHealth,
		IsTerminal:   terminal,
		ReadSecret: func(prompt string) (string, error) {
			if !terminal {
				return "", errors.New("a secret can be typed only at a terminal")
			}
			_, _ = fmt.Fprint(os.Stderr, prompt)
			secret, err := term.ReadPassword(int(os.Stdin.Fd()))
			_, _ = fmt.Fprintln(os.Stderr)
			return string(secret), err
		},
		HealthTimeout: 120 * time.Second,
		PollInterval:  2 * time.Second,
		EngineClient: &http.Client{
			Transport: directTransport(),
			Timeout:   engineTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		BridgeGateway: dockerBridgeGateway(host.ExecRunner{}, backendDir, os.Environ()),
		Machine:       machine.OSReader(),
	}
}

// directTransport never uses a proxy. The default transport honours
// HTTP_PROXY for any address but loopback, Docker's bridge gateway included,
// and the engine's request can carry its key.
func directTransport() *http.Transport {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	return transport
}

// Main runs one command and returns the process exit code: 0 for success, 1
// for a failure or a refusal, 2 for a usage error.
func Main(args []string, env Env) int {
	// Before anything is read, written or run: init.sh and Compose take the
	// owner of every file from the invoking user, and root is not one.
	if env.Geteuid() == 0 {
		return env.fail("turing refuses to run as root, because the files it manages belong to the user who ran ./scripts/init.sh; run it again as that user")
	}
	ctx := context.Background()
	// TUR-016c: sweep any leftover rehearsal directories from a killed run on
	// every ./turing invocation before any other work, printing a notice for
	// every copy whose container Docker cannot confirm absent.
	announcedOrphans := env.sweepRehearseOrphans(ctx)
	if len(args) == 0 {
		_, _ = io.WriteString(env.Stderr, Usage)
		return 2
	}
	command, rest := args[0], args[1:]
	switch command {
	case "start":
		return env.start(ctx, rest)
	case "stop":
		return env.stop(ctx, rest)
	case "restart":
		return env.restart(ctx, rest)
	case "logs":
		return env.logs(ctx, rest)
	case "status":
		return env.status(ctx, rest)
	case "doctor":
		return env.doctor(ctx, rest)
	case "connect":
		return env.connect(ctx, rest)
	case "config":
		return env.config(ctx, rest)
	case "help", "-h", "--help":
		_, _ = io.WriteString(env.Stdout, Usage)
		return 0
	case "engine":
		return env.engine(ctx, rest)
	case "harness":
		return env.harness(ctx, rest)
	case "setup":
		return env.setup(ctx, rest)
	case "export":
		return env.exportCommand(ctx, rest)
	case "backup":
		return env.backupCommand(ctx, rest)
	case "restore":
		return env.restoreCommand(ctx, rest)
	case "rehearse":
		return env.rehearseCommand(ctx, rest, announcedOrphans)
	case "eval":
		return env.evalCommand(ctx, rest)
	default:
		// Not repeated, in case it is a secret typed in the wrong place.
		return env.usageError("unknown command; run ./turing help")
	}
}

// fail prints one failure sentence and returns exit code 1.
func (e Env) fail(format string, args ...any) int {
	_, _ = fmt.Fprintf(e.Stderr, format+"\n", args...)
	return 1
}

// usageError prints one sentence about how the command was used and returns
// exit code 2.
func (e Env) usageError(format string, args ...any) int {
	_, _ = fmt.Fprintf(e.Stderr, format+"\n", args...)
	return 2
}

func (e Env) compose() host.Compose {
	return host.Compose{Runner: e.Runner, BackendDir: e.BackendDir, Environ: e.Environ}
}

var errNoDotEnv = errors.New("there is no .env file; run ./turing setup first")

// readDotEnv reads and parses .env, which must be a regular file.
func (e Env) readDotEnv() (*envfile.File, error) {
	_, file, err := e.readDotEnvBytes()
	return file, err
}

// readDotEnvBytes reads .env, which must be a regular file, and returns its
// bytes with their parse.
func (e Env) readDotEnvBytes() ([]byte, *envfile.File, error) {
	data, err := envfile.ReadRegular(filepath.Join(e.BackendDir, ".env"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, errNoDotEnv
	}
	if err != nil {
		return nil, nil, fmt.Errorf("cannot read .env: %w; make it a regular file (./scripts/init.sh creates one) and try again", err)
	}
	file, err := envfile.Parse(data)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot parse .env: %w; fix it and try again", err)
	}
	return data, file, nil
}

// publicPort is the port the orchestrator is published on, which is 3000 unless
// .env says otherwise.
func publicPort(file *envfile.File) (int, error) {
	value, _ := file.Get(portKey)
	if value == "" {
		return defaultPort, nil
	}
	port, err := strconv.Atoi(value)
	if err != nil || port < 1 || port > 65535 {
		return 0, fmt.Errorf("%s in .env is not a port number from 1 to 65535; correct it in .env and try again", portKey)
	}
	return port, nil
}

// appEndpoint returns where the orchestrator listens on this machine and the
// key the app presents, as .env names them.
func appEndpoint(file *envfile.File) (port int, key string, err error) {
	port, err = publicPort(file)
	if err != nil {
		return 0, "", err
	}
	key, _ = file.Get(clientKey)
	if key == "" {
		return 0, "", fmt.Errorf("%s is missing from .env; run ./turing setup first", clientKey)
	}
	return port, key, nil
}

// readLine reads one line from Stdin a byte at a time, so a prompt never
// consumes input that belongs to the next one.
func (e Env) readLine() (string, error) {
	var line []byte
	one := make([]byte, 1)
	for {
		n, err := e.Stdin.Read(one)
		if n == 1 {
			if one[0] == '\n' {
				return strings.TrimRight(string(line), "\r"), nil
			}
			line = append(line, one[0])
		}
		if err != nil {
			return string(line), err
		}
	}
}

// confirm asks a yes or no question. yes answers it without asking. Off a
// terminal nobody can answer, so it declines and says how to say yes.
func (e Env) confirm(question string, defaultYes, yes bool) bool {
	if yes {
		return true
	}
	choices := "[y/N]"
	if defaultYes {
		choices = "[Y/n]"
	}
	if !e.IsTerminal {
		_, _ = fmt.Fprintf(e.Stdout, "%s %s no (not a terminal; pass --yes to confirm)\n", question, choices)
		return false
	}
	_, _ = fmt.Fprintf(e.Stdout, "%s %s ", question, choices)
	line, err := e.readLine()
	if err != nil && line == "" {
		_, _ = fmt.Fprintln(e.Stdout)
		return false
	}
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "":
		return defaultYes
	case "y", "yes":
		return true
	default:
		return false
	}
}

// dockerRunning reports whether the Docker daemon answers.
func (e Env) dockerRunning(ctx context.Context) bool {
	_, ok := e.dockerVersion(ctx)
	return ok
}

// dockerVersion asks the Docker daemon for its version, and reports whether it
// answered.
func (e Env) dockerVersion(ctx context.Context) (version string, ok bool) {
	var out strings.Builder
	code, err := e.Runner.Run(ctx, host.Command{
		Dir:    e.BackendDir,
		Name:   "docker",
		Args:   []string{"info", "--format", "{{.ServerVersion}}"},
		Env:    e.Environ,
		Stdout: &out,
		Stderr: io.Discard,
	})
	if err != nil || code != 0 {
		return "", false
	}
	return strings.TrimSpace(out.String()), true
}

// composeFailed explains a compose.sh call that did not succeed, after its own
// output has already reached the terminal, and returns exit code 1. retry is
// the command that tries again. Compose is given the terminal itself, so its
// progress display works; Docker is asked afterwards why it failed.
func (e Env) composeFailed(ctx context.Context, code int, err error, retry string) int {
	switch {
	case err != nil:
		return e.fail("could not run ./scripts/compose.sh: %v; check that Docker is installed and this checkout is intact, then run %s", err, retry)
	case !e.dockerRunning(ctx):
		return e.fail("Docker is not running; %s, then run %s", e.startDockerHint(), retry)
	default:
		return e.fail("Compose failed (exit status %d); its output is above, and ./turing logs %s shows what a service itself printed",
			code, strings.Join(friendlyNames(), "|"))
	}
}

func (e Env) startDockerHint() string {
	if e.GOOS == "darwin" {
		return "open Docker Desktop and wait for it to finish starting"
	}
	return "start it with sudo systemctl start docker"
}

func friendlyNames() []string {
	names := make([]string, len(serviceNames))
	for i, service := range serviceNames {
		names[i] = service.Friendly
	}
	return names
}
