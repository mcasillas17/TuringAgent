// Command turing-acp is an opt-in local stdio JSON-RPC 2.0 editor adapter
// (ACP-001) for TuringAgent. It bridges compatible editors (VS Code, Zed,
// Neovim) onto Turing's authenticated loopback gRPC API without modifying
// Turing's internal protocol, without importing SQLite, and without ever
// bypassing approvals, remote egress disclosure, or tool/sandbox policies.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"
)

const (
	defaultPort        = 3000
	maxConfigFileBytes = 64 << 10
)

type cliConfig struct {
	addr      string
	tokenFile string
	envFile   string
}

func main() {
	os.Exit(runCLI(os.Args[1:], os.Getenv, os.Stdin, os.Stdout, os.Stderr))
}

func runCLI(args []string, getenv func(string) string, stdin io.Reader, stdout, stderr io.Writer) int {
	cfg, code, ok := parseArgs(args, stderr)
	if !ok {
		return code
	}

	addr := cfg.addr
	var envMap map[string]string
	if cfg.envFile != "" {
		parsed, err := readEnvFile(cfg.envFile)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "turing-acp: %v\n", err)
			return 1
		}
		envMap = parsed
		if addr == "" {
			if rawPort := envMap["ORCHESTRATOR_PUBLIC_PORT"]; rawPort != "" {
				addr = net.JoinHostPort("127.0.0.1", rawPort)
			}
		}
	}
	if addr == "" {
		if rawPort := strings.TrimSpace(getenv("ORCHESTRATOR_PUBLIC_PORT")); rawPort != "" {
			addr = net.JoinHostPort("127.0.0.1", rawPort)
		} else {
			addr = net.JoinHostPort("127.0.0.1", strconv.Itoa(defaultPort))
		}
	}

	canonicalAddr, err := validateLoopbackAddr(addr)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-acp: %v\n", err)
		return 2
	}

	token, err := resolveToken(getenv, cfg.tokenFile, envMap)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-acp: %v\n", err)
		return 1
	}

	backend, err := NewGRPCBackend(canonicalAddr, token)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-acp: connect %s: %v\n", canonicalAddr, err)
		return 1
	}
	defer func() { _ = backend.Close() }()

	adapter := NewAdapter(backend, stdin, stdout)
	if err := adapter.Serve(context.Background()); err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-acp: %v\n", err)
		return 1
	}
	return 0
}

func parseArgs(args []string, stderr io.Writer) (cliConfig, int, bool) {
	var cfg cliConfig
	fs := flag.NewFlagSet("turing-acp", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&cfg.addr, "addr", "", "loopback gRPC address of turing-orchestrator (default 127.0.0.1:3000)")
	fs.StringVar(&cfg.tokenFile, "token-file", "", "path to a regular file containing a Turing client key or scoped device token")
	fs.StringVar(&cfg.envFile, "env-file", "", "path to turing-backend/.env to read ORCHESTRATOR_PUBLIC_PORT and TURING_CLIENT_API_KEY")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return cliConfig{}, 0, false
		}
		return cliConfig{}, 2, false
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "turing-acp: unexpected positional arguments")
		return cliConfig{}, 2, false
	}
	return cfg, 0, true
}

// validateLoopbackAddr enforces that turing-acp connects strictly to a local
// loopback address (127.0.0.1, ::1, or localhost) with a valid port.
func validateLoopbackAddr(raw string) (string, error) {
	host, portText, err := net.SplitHostPort(strings.TrimSpace(raw))
	if err != nil {
		return "", fmt.Errorf("invalid --addr %q: expected host:port on loopback", raw)
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return "", fmt.Errorf("invalid --addr port %q: expected 1..65535", portText)
	}
	lowerHost := strings.ToLower(strings.TrimSpace(host))
	if lowerHost == "localhost" {
		return net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), nil
	}
	ip, err := netip.ParseAddr(lowerHost)
	if err != nil || !ip.Unmap().IsLoopback() {
		return "", fmt.Errorf("refusing non-loopback --addr %q: turing-acp only connects to loopback (127.0.0.1, ::1, or localhost)", raw)
	}
	return net.JoinHostPort(ip.Unmap().String(), strconv.Itoa(port)), nil
}

// resolveToken loads the owner API key or SEC-001 scoped device token without
// ever accepting secrets on the command line.
func resolveToken(getenv func(string) string, tokenFile string, envMap map[string]string) (string, error) {
	if tokenFile != "" {
		data, err := readRegularFile(tokenFile)
		if err != nil {
			return "", fmt.Errorf("read --token-file: %w", err)
		}
		token := strings.TrimSpace(string(data))
		if token == "" {
			return "", errors.New("--token-file is empty")
		}
		return token, nil
	}
	if token := strings.TrimSpace(getenv("TURING_ACP_TOKEN")); token != "" {
		return token, nil
	}
	if token := strings.TrimSpace(getenv("TURING_CLIENT_API_KEY")); token != "" {
		return token, nil
	}
	if envMap != nil {
		if token := strings.TrimSpace(envMap["TURING_CLIENT_API_KEY"]); token != "" {
			return token, nil
		}
	}
	return "", errors.New("no bearer token configured; set TURING_ACP_TOKEN or TURING_CLIENT_API_KEY, or pass --token-file / --env-file")
}

func readRegularFile(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s must be a regular file, not a symlink or directory", path)
	}
	if info.Size() > maxConfigFileBytes {
		return nil, fmt.Errorf("%s exceeds %d-byte limit", path, maxConfigFileBytes)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	return io.ReadAll(io.LimitReader(file, maxConfigFileBytes+1))
}

func readEnvFile(path string) (map[string]string, error) {
	data, err := readRegularFile(path)
	if err != nil {
		return nil, fmt.Errorf("read --env-file: %w", err)
	}
	values := make(map[string]string)
	for _, rawLine := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		if len(val) >= 2 && ((val[0] == '\'' && val[len(val)-1] == '\'') || (val[0] == '"' && val[len(val)-1] == '"')) {
			val = val[1 : len(val)-1]
		}
		if key != "" {
			values[key] = val
		}
	}
	return values, nil
}
