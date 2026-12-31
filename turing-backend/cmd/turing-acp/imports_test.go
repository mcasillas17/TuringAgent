package main

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"testing"
)

// TestTuringACPImportsNoSQLitePackage enforces the ACP-001 boundary that the
// local editor adapter talks exclusively to Turing's authenticated public gRPC
// API and never opens SQLite directly.
func TestTuringACPImportsNoSQLitePackage(t *testing.T) {
	for name, args := range map[string][]string{
		"without build tags": {"list", "-deps", "."},
		"with sqlite_fts5":   {"list", "-deps", "-tags", "sqlite_fts5", "."},
	} {
		t.Run(name, func(t *testing.T) {
			output, err := exec.CommandContext(t.Context(), "go", args...).Output()
			var exit *exec.ExitError
			if errors.As(err, &exit) {
				t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, strings.TrimSpace(string(exit.Stderr)))
			}
			if err != nil {
				t.Fatalf("go %s: %v", strings.Join(args, " "), err)
			}
			packages := strings.Fields(string(output))
			if len(packages) == 0 {
				t.Fatalf("go %s listed no packages", strings.Join(args, " "))
			}
			for _, pkg := range packages {
				if strings.Contains(strings.ToLower(pkg), "sqlite") || pkg == "database/sql" {
					t.Errorf("turing-acp depends on %q; it must never open SQLite directly", pkg)
				}
			}
		})
	}
}

func TestValidateLoopbackAddrRejectsNonLoopback(t *testing.T) {
	for _, good := range []struct{ in, want string }{
		{"127.0.0.1:3000", "127.0.0.1:3000"},
		{"localhost:3000", "127.0.0.1:3000"},
		{"[::1]:3000", "[::1]:3000"},
	} {
		got, err := validateLoopbackAddr(good.in)
		if err != nil || got != good.want {
			t.Errorf("validateLoopbackAddr(%q) = (%q, %v), want (%q, nil)", good.in, got, err, good.want)
		}
	}
	for _, bad := range []string{
		"0.0.0.0:3000",
		"[::]:3000",
		"192.168.1.25:3000",
		"example.com:3000",
		"127.0.0.1:0",
		"127.0.0.1:99999",
		"127.0.0.1",
	} {
		if got, err := validateLoopbackAddr(bad); err == nil {
			t.Errorf("validateLoopbackAddr(%q) = %q, want error", bad, got)
		}
	}
}

func TestResolveTokenPriorityAndRefusal(t *testing.T) {
	dir := t.TempDir()
	tokenPath := fmt.Sprintf("%s/token", dir)
	if err := writeTestFile(tokenPath, "dev_token_from_file\n"); err != nil {
		t.Fatal(err)
	}
	got, err := resolveToken(func(string) string { return "env_token" }, tokenPath, nil)
	if err != nil || got != "dev_token_from_file" {
		t.Fatalf("token-file priority = (%q, %v)", got, err)
	}
	got, err = resolveToken(func(k string) string {
		if k == "TURING_ACP_TOKEN" {
			return "scoped_device_token"
		}
		if k == "TURING_CLIENT_API_KEY" {
			return "client_key"
		}
		return ""
	}, "", nil)
	if err != nil || got != "scoped_device_token" {
		t.Fatalf("TURING_ACP_TOKEN priority = (%q, %v)", got, err)
	}
	got, err = resolveToken(func(string) string { return "" }, "", map[string]string{"TURING_CLIENT_API_KEY": "from_dotenv"})
	if err != nil || got != "from_dotenv" {
		t.Fatalf("dotenv fallback = (%q, %v)", got, err)
	}
	if _, err := resolveToken(func(string) string { return "" }, "", nil); err == nil {
		t.Fatal("expected error when no token is configured")
	}
}
