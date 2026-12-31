package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInternalArtifactCopyHappyPath(t *testing.T) {
	sandbox := t.TempDir()
	srcRel := "sessions/sess_parent/runs/run_p1/files/notes/draft.md"
	srcFull := filepath.Join(sandbox, filepath.FromSlash(srcRel))
	if err := os.MkdirAll(filepath.Dir(srcFull), 0o700); err != nil {
		t.Fatal(err)
	}
	content := "# Draft\n\nHandoff body.\n"
	if err := os.WriteFile(srcFull, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	handler := newHandler(serverConfig{
		filesToken:            "files-token",
		approvalJwtSecret:     "jwt-secret",
		approvalConsumerToken: "approval-consumer-token",
		cleanupToken:          "cleanup-token",
		sandboxRoot:           sandbox,
	})

	body := `{"sourceSessionId":"sess_parent","targetSessionId":"sess_child","targetRunId":"run_c1","files":[{"logicalPath":"notes/draft.md","targetLogicalPath":"inputs/draft.md","sourcePhysicalPath":"sessions/sess_parent/runs/run_p1/files/notes/draft.md"}]}`
	req := httptest.NewRequest(http.MethodPost, "/internal/artifact-copy", strings.NewReader(body))
	req.Header.Set("authorization", "Bearer cleanup-token")
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", res.Code, res.Body.String())
	}
	if ct := res.Header().Get("content-type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("content-type = %q, want application/json", ct)
	}

	var decoded struct {
		Copied []struct {
			LogicalPath       string `json:"logicalPath"`
			TargetLogicalPath string `json:"targetLogicalPath"`
			PhysicalPath      string `json:"physicalPath"`
			SHA256            string `json:"sha256"`
			Bytes             int    `json:"bytes"`
		} `json:"copied"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &decoded); err != nil {
		t.Fatalf("unmarshal response: %v; raw=%s", err, res.Body.String())
	}
	if len(decoded.Copied) != 1 {
		t.Fatalf("copied len = %d, want 1", len(decoded.Copied))
	}
	got := decoded.Copied[0]
	wantPhysical := "sessions/sess_child/runs/run_c1/files/inputs/draft.md"
	if got.LogicalPath != "notes/draft.md" ||
		got.TargetLogicalPath != "inputs/draft.md" ||
		got.PhysicalPath != wantPhysical ||
		!strings.HasPrefix(got.SHA256, "sha256:") ||
		len(got.SHA256) != len("sha256:")+64 ||
		got.Bytes != len(content) {
		t.Fatalf("copied[0] = %+v", got)
	}

	dstFull := filepath.Join(sandbox, filepath.FromSlash(wantPhysical))
	info, err := os.Lstat(dstFull)
	if err != nil {
		t.Fatalf("lstat destination: %v", err)
	}
	if info.Mode().Perm() != 0o400 {
		t.Fatalf("destination mode = %04o, want 0400", info.Mode().Perm())
	}
	dstBytes, err := os.ReadFile(dstFull)
	if err != nil || string(dstBytes) != content {
		t.Fatalf("destination content = %q (err=%v), want %q", dstBytes, err, content)
	}
}

func TestInternalArtifactCopyAuthAndMethodChecks(t *testing.T) {
	cfg := serverConfig{
		filesToken:            "files-token",
		approvalJwtSecret:     "jwt-secret",
		approvalConsumerToken: "approval-consumer-token",
		cleanupToken:          "cleanup-token",
		sandboxRoot:           t.TempDir(),
	}
	handler := newHandler(cfg)
	validBody := `{"sourceSessionId":"sess_parent","targetSessionId":"sess_child","targetRunId":"run_c1","files":[{"logicalPath":"a.md","sourcePhysicalPath":"sessions/sess_parent/runs/run_p1/files/a.md"}]}`

	t.Run("rejects non-POST methods", func(t *testing.T) {
		for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
			req := httptest.NewRequest(method, "/internal/artifact-copy", strings.NewReader(validBody))
			req.Header.Set("authorization", "Bearer cleanup-token")
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s status = %d, want 405", method, res.Code)
			}
		}
	})

	t.Run("rejects missing, wrong, MCP, and approval-consumer tokens", func(t *testing.T) {
		headers := map[string]string{
			"missing":           "",
			"wrong token":       "Bearer wrong-token",
			"mcp files token":   "Bearer files-token",
			"approval consumer": "Bearer approval-consumer-token",
			"non-bearer scheme": "Basic cleanup-token",
		}
		for name, header := range headers {
			t.Run(name, func(t *testing.T) {
				req := httptest.NewRequest(http.MethodPost, "/internal/artifact-copy", strings.NewReader(validBody))
				if header != "" {
					req.Header.Set("authorization", header)
				}
				res := httptest.NewRecorder()
				handler.ServeHTTP(res, req)
				if res.Code != http.StatusUnauthorized {
					t.Fatalf("status = %d, want 401", res.Code)
				}
			})
		}
	})

	t.Run("fails closed when cleanupToken is unset", func(t *testing.T) {
		emptyCfg := cfg
		emptyCfg.cleanupToken = ""
		emptyHandler := newHandler(emptyCfg)
		req := httptest.NewRequest(http.MethodPost, "/internal/artifact-copy", strings.NewReader(validBody))
		req.Header.Set("authorization", "Bearer ")
		res := httptest.NewRecorder()
		emptyHandler.ServeHTTP(res, req)
		if res.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", res.Code)
		}
	})
}

func TestInternalArtifactCopyStatusCodesAndNoLeakage(t *testing.T) {
	sandbox := t.TempDir()
	binFull := filepath.Join(sandbox, "sessions/sess_parent/runs/run_p1/files/secret.bin")
	if err := os.MkdirAll(filepath.Dir(binFull), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(binFull, []byte{0xff, 0xfe, 'S', 'E', 'C', 'R', 'E', 'T'}, 0o600); err != nil {
		t.Fatal(err)
	}

	handler := newHandler(serverConfig{
		filesToken:            "files-token",
		approvalJwtSecret:     "jwt-secret",
		approvalConsumerToken: "approval-consumer-token",
		cleanupToken:          "cleanup-token",
		sandboxRoot:           sandbox,
	})

	post := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/internal/artifact-copy", strings.NewReader(body))
		req.Header.Set("authorization", "Bearer cleanup-token")
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}

	t.Run("invalid params returns 400", func(t *testing.T) {
		for name, body := range map[string]string{
			"malformed json":     `{bad`,
			"null json":          `null`,
			"trailing json":      `{"sourceSessionId":"a"}{"extra":1}`,
			"unknown key":        `{"sourceSessionId":"sess_p","targetSessionId":"sess_c","targetRunId":"run_1","files":[{"logicalPath":"a.md","sourcePhysicalPath":"sessions/sess_p/runs/run_1/files/a.md"}],"extra":true}`,
			"cross-session path": `{"sourceSessionId":"sess_p","targetSessionId":"sess_c","targetRunId":"run_1","files":[{"logicalPath":"a.md","sourcePhysicalPath":"sessions/sess_other/runs/run_1/files/a.md"}]}`,
		} {
			t.Run(name, func(t *testing.T) {
				res := post(body)
				if res.Code != http.StatusBadRequest {
					t.Fatalf("status = %d, want 400; body=%s", res.Code, res.Body.String())
				}
				if strings.Contains(res.Body.String(), sandbox) {
					t.Fatalf("400 response leaked host sandbox path: %s", res.Body.String())
				}
			})
		}
	})

	t.Run("oversized body returns 413", func(t *testing.T) {
		oversized := `{"sourceSessionId":"sess_p","pad":"` + strings.Repeat("a", 65*1024) + `"}`
		res := post(oversized)
		if res.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d, want 413; body=%s", res.Code, res.Body.String())
		}
	})

	t.Run("missing source returns 404 without leaking paths", func(t *testing.T) {
		res := post(`{"sourceSessionId":"sess_parent","targetSessionId":"sess_child","targetRunId":"run_c1","files":[{"logicalPath":"missing.md","sourcePhysicalPath":"sessions/sess_parent/runs/run_p1/files/missing.md"}]}`)
		if res.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404; body=%s", res.Code, res.Body.String())
		}
		if strings.Contains(res.Body.String(), sandbox) || strings.Contains(res.Body.String(), "missing.md") {
			t.Fatalf("404 response leaked path details: %s", res.Body.String())
		}
	})

	t.Run("non-UTF-8 source returns 500 without leaking paths or content", func(t *testing.T) {
		res := post(`{"sourceSessionId":"sess_parent","targetSessionId":"sess_child","targetRunId":"run_c1","files":[{"logicalPath":"secret.bin","sourcePhysicalPath":"sessions/sess_parent/runs/run_p1/files/secret.bin"}]}`)
		if res.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500; body=%s", res.Code, res.Body.String())
		}
		if strings.Contains(res.Body.String(), sandbox) ||
			strings.Contains(res.Body.String(), "secret.bin") ||
			strings.Contains(res.Body.String(), "SECRET") {
			t.Fatalf("500 response leaked details: %s", res.Body.String())
		}
	})
}

func TestMCPRouteDoesNotListOrDispatchArtifactCopy(t *testing.T) {
	handler := newHandler(serverConfig{
		filesToken:            "files-token",
		approvalJwtSecret:     "jwt-secret",
		approvalConsumerToken: "approval-consumer-token",
		cleanupToken:          "cleanup-token",
		sandboxRoot:           t.TempDir(),
	})

	status, body := callFilesMCP(t, handler, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	if status != http.StatusOK {
		t.Fatalf("tools/list status = %d", status)
	}
	if bytes.Contains(body, []byte("artifact")) || bytes.Contains(body, []byte("copy")) {
		t.Fatalf("tools/list unexpectedly advertised artifact copy: %s", body)
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/mcp",
		strings.NewReader(provenanceCallBody(t, "files.artifact_copy", map[string]any{}, "")),
	)
	req.Header.Set("Authorization", "Bearer files-token")
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "unknown tool") {
		t.Fatalf("tools/call files.artifact_copy = status=%d body=%s, want unknown tool", res.Code, res.Body.String())
	}
}
