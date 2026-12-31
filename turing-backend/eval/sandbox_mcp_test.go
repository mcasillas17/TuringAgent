package eval

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/approvalpreview"
	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// localSystemMCP serves the canonical mcp-system tools/list fixture verified
// byte-for-byte by the mcp-system module's own ratchet test, with fixed UTC
// time so eval reports stay byte-deterministic.
type localSystemMCP struct {
	server    *httptest.Server
	toolsJSON json.RawMessage
	mu        sync.Mutex
	calls     []string
}

func loadCanonicalToolsFixture(t testing.TB, relPath string) json.RawMessage {
	t.Helper()
	data, err := os.ReadFile(relPath)
	if err != nil {
		t.Fatalf("read canonical MCP tools fixture %s: %v", relPath, err)
	}
	var parsed []map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil || len(parsed) == 0 {
		t.Fatalf("invalid canonical MCP tools fixture %s: %v", relPath, err)
	}
	compact, err := json.Marshal(parsed)
	if err != nil {
		t.Fatalf("marshal canonical MCP tools fixture %s: %v", relPath, err)
	}
	return compact
}

func newLocalSystemMCP(t testing.TB) *localSystemMCP {
	t.Helper()
	s := &localSystemMCP{
		toolsJSON: loadCanonicalToolsFixture(t, filepath.Join("..", "mcp-system", "cmd", "server", "testdata", "tools_list.v1.json")),
	}
	s.server = httptest.NewServer(http.HandlerFunc(s.handle))
	t.Cleanup(s.server.Close)
	return s
}

func (s *localSystemMCP) URL() string { return s.server.URL + "/mcp" }

func (s *localSystemMCP) Calls() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.calls...)
}

func (s *localSystemMCP) handle(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID     json.RawMessage `json:"id"`
		Method string          `json:"method"`
		Params struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		} `json:"params"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if len(req.ID) == 0 {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	var result any
	switch req.Method {
	case "initialize":
		result = map[string]any{
			"protocolVersion": mcpwire.ProtocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "turing-mcp-system", "version": "1.0.0"},
		}
	case "tools/list":
		result = map[string]any{"tools": s.toolsJSON}
	case "tools/call":
		s.mu.Lock()
		s.calls = append(s.calls, req.Params.Name)
		s.mu.Unlock()
		switch req.Params.Name {
		case "system.time":
			result = map[string]any{"iso": "2026-12-31T12:00:00Z", "unixMs": int64(1798718400000), "timezone": "UTC"}
		case "system.health":
			result = map[string]any{"ok": true, "service": "turing-mcp-system"}
		case "system.echo":
			text, _ := req.Params.Arguments["text"].(string)
			result = map[string]any{"text": text}
		case "system.info":
			result = map[string]any{"os": "eval", "arch": "eval", "runtime": "go1.26"}
		default:
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"error":   map[string]any{"code": -32602, "message": "unknown tool"},
			})
			return
		}
	default:
		result = map[string]any{}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
}

// localFilesMCP serves a deterministic temp-dir-backed mcp-files implementation
// supporting /mcp, /internal/approval-preview, /internal/artifact-copy, and
// /internal/session-cleanup, and consuming approvals + finalizing sandbox
// artifacts through the real orchestrator ApprovalService.
type localFilesMCP struct {
	server                *httptest.Server
	root                  string
	cleanupToken          string
	approvalConsumerToken string
	toolsJSON             json.RawMessage
	approvals             turingv1.ApprovalServiceClient

	mu        sync.Mutex
	calls     []string
	copyCount int
}

func newLocalFilesMCP(t testing.TB, cleanupToken, approvalConsumerToken string) *localFilesMCP {
	t.Helper()
	f := &localFilesMCP{
		root:                  t.TempDir(),
		cleanupToken:          cleanupToken,
		approvalConsumerToken: approvalConsumerToken,
		toolsJSON:             loadCanonicalToolsFixture(t, filepath.Join("..", "mcp-files", "cmd", "server", "testdata", "tools_list.v1.json")),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/mcp", f.handleMCP)
	mux.HandleFunc("/internal/approval-preview", f.handlePreview)
	mux.HandleFunc("/internal/artifact-copy", f.handleArtifactCopy)
	mux.HandleFunc("/internal/session-cleanup", f.handleSessionCleanup)
	f.server = httptest.NewServer(mux)
	t.Cleanup(f.server.Close)
	return f
}

func (f *localFilesMCP) AttachInternalConn(conn *grpc.ClientConn) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.approvals = turingv1.NewApprovalServiceClient(conn)
}

func (f *localFilesMCP) BaseURL() string { return f.server.URL }
func (f *localFilesMCP) MCPURL() string  { return f.server.URL + "/mcp" }

func (f *localFilesMCP) Calls() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}

func (f *localFilesMCP) CopyCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.copyCount
}

func (f *localFilesMCP) WritePhysical(physicalRel, content string) error {
	target, err := f.safeJoin(physicalRel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return err
	}
	return os.WriteFile(target, []byte(content), 0o600)
}

func (f *localFilesMCP) safeJoin(rel string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(rel))
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", errors.New("path escapes sandbox")
	}
	return filepath.Join(f.root, clean), nil
}

type provenanceClaims struct {
	SID string `json:"sid"`
	RID string `json:"rid"`
}

func parseUnverifiedProvenance(token string) (provenanceClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return provenanceClaims{}, errors.New("invalid provenance token")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return provenanceClaims{}, err
	}
	var claims provenanceClaims
	if err := json.Unmarshal(raw, &claims); err != nil {
		return provenanceClaims{}, err
	}
	return claims, nil
}

func (f *localFilesMCP) resolveLogicalRead(claims provenanceClaims, logical string) (string, error) {
	clean := path.Clean(logical)
	if clean == "." || strings.HasPrefix(clean, "/") || strings.HasPrefix(clean, "..") {
		return "", errors.New("invalid logical path")
	}
	// Check this session's runs (newest first) then root fallback.
	if claims.SID != "" {
		runsDir := filepath.Join(f.root, "sessions", claims.SID, "runs")
		if entries, err := os.ReadDir(runsDir); err == nil {
			names := make([]string, 0, len(entries))
			for _, e := range entries {
				if e.IsDir() {
					names = append(names, e.Name())
				}
			}
			sort.Sort(sort.Reverse(sort.StringSlice(names)))
			if claims.RID != "" {
				names = append([]string{claims.RID}, names...)
			}
			for _, rid := range names {
				candidate := filepath.Join(runsDir, rid, "files", filepath.FromSlash(clean))
				if _, err := os.Stat(candidate); err == nil {
					return candidate, nil
				}
			}
		}
	}
	fallback, err := f.safeJoin(clean)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(fallback); err != nil {
		return "", err
	}
	return fallback, nil
}

func (f *localFilesMCP) handleMCP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID     json.RawMessage `json:"id"`
		Method string          `json:"method"`
		Params struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
			Meta      map[string]any `json:"_meta"`
		} `json:"params"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if len(req.ID) == 0 {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	var result any
	switch req.Method {
	case "initialize":
		result = map[string]any{
			"protocolVersion": mcpwire.ProtocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "turing-mcp-files", "version": "1.0.0"},
		}
	case "tools/list":
		result = map[string]any{"tools": f.toolsJSON}
	case "tools/call":
		f.mu.Lock()
		f.calls = append(f.calls, req.Params.Name)
		approvals := f.approvals
		f.mu.Unlock()

		var claims provenanceClaims
		if prov, _ := req.Params.Meta["provenanceToken"].(string); prov != "" {
			claims, _ = parseUnverifiedProvenance(prov)
		}
		var callErr error
		switch req.Params.Name {
		case "files.read":
			logical, _ := req.Params.Arguments["path"].(string)
			full, err := f.resolveLogicalRead(claims, logical)
			if err != nil {
				callErr = err
			} else if data, err := os.ReadFile(full); err != nil {
				callErr = err
			} else {
				result = map[string]any{"path": logical, "content": string(data), "truncated": false, "bytesRead": len(data)}
			}
		case "files.list":
			entries := f.listLogicalEntries(claims)
			result = map[string]any{"path": ".", "entries": entries, "truncated": false}
		case "files.search":
			query, _ := req.Params.Arguments["query"].(string)
			result = map[string]any{"query": query, "matches": []any{}, "truncated": false}
		case "files.create", "files.update":
			logical, _ := req.Params.Arguments["path"].(string)
			content, _ := req.Params.Arguments["content"].(string)
			approvalToken, _ := req.Params.Meta["approvalToken"].(string)
			provToken, _ := req.Params.Meta["provenanceToken"].(string)
			if approvalToken == "" || provToken == "" || approvals == nil {
				callErr = errors.New("approval and provenance tokens required for file mutation")
			} else {
				consumerCtx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
				consumerCtx = metadata.AppendToOutgoingContext(consumerCtx, "authorization", "Bearer "+f.approvalConsumerToken)
				approvalID, err := parseApprovalIDFromJWT(approvalToken)
				if err != nil {
					cancel()
					callErr = err
				} else {
					physical := path.Join("sessions", claims.SID, "runs", claims.RID, "files", path.Clean(logical))
					consumed, err := approvals.ConsumeApproval(consumerCtx, &turingv1.ConsumeApprovalRequest{
						ApprovalId:      approvalID,
						ProvenanceToken: provToken,
						PhysicalPath:    physical,
					})
					if err != nil || consumed.GetStatus() != turingv1.ApprovalStatus_APPROVAL_STATUS_CONSUMED {
						cancel()
						callErr = fmt.Errorf("consume approval failed: %v (%v)", err, consumed)
					} else {
						targetPhysical := physical
						if res := consumed.GetReservation(); res != nil && res.GetPhysicalPath() != "" {
							targetPhysical = res.GetPhysicalPath()
						}
						if err := f.WritePhysical(targetPhysical, content); err != nil {
							cancel()
							callErr = err
						} else {
							var finErr error
							if res := consumed.GetReservation(); res != nil && res.GetArtifactId() != "" {
								_, finErr = approvals.FinalizeSandboxArtifact(consumerCtx, &turingv1.FinalizeSandboxArtifactRequest{
									ArtifactId:      res.GetArtifactId(),
									ProvenanceToken: provToken,
									Committed:       true,
								})
							}
							cancel()
							if finErr != nil {
								callErr = finErr
							} else {
								result = map[string]any{"path": logical, "bytesWritten": len(content), "hash": approvalpreview.Hash(content)}
							}
						}
					}
				}
			}
		default:
			callErr = errors.New("unknown tool")
		}
		if callErr != nil {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"error":   map[string]any{"code": -32000, "message": callErr.Error()},
			})
			return
		}
	default:
		result = map[string]any{}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
}

func (f *localFilesMCP) listLogicalEntries(claims provenanceClaims) []map[string]any {
	seen := map[string]bool{}
	var out []map[string]any
	addTree := func(base string) {
		_ = filepath.WalkDir(base, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			rel, err := filepath.Rel(base, p)
			if err != nil {
				return nil
			}
			slash := filepath.ToSlash(rel)
			if !seen[slash] {
				seen[slash] = true
				out = append(out, map[string]any{"path": slash, "type": "file"})
			}
			return nil
		})
	}
	if claims.SID != "" {
		runsDir := filepath.Join(f.root, "sessions", claims.SID, "runs")
		if entries, err := os.ReadDir(runsDir); err == nil {
			for _, e := range entries {
				if e.IsDir() {
					addTree(filepath.Join(runsDir, e.Name(), "files"))
				}
			}
		}
	}
	return out
}

func (f *localFilesMCP) handlePreview(w http.ResponseWriter, r *http.Request) {
	var req approvalpreview.Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid preview request", http.StatusBadRequest)
		return
	}
	claims, err := parseUnverifiedProvenance(req.ProvenanceToken)
	if err != nil {
		http.Error(w, "invalid provenance", http.StatusBadRequest)
		return
	}
	logical, _ := req.Args["path"].(string)
	after, _ := req.Args["content"].(string)
	safe, state := approvalpreview.SanitizeArguments(req.Args)
	snap := approvalpreview.Snapshot{State: state, ArgumentsJSON: safe}
	if state == turingv1.ApprovalPreviewState_APPROVAL_PREVIEW_STATE_READY {
		physical := path.Join("sessions", claims.SID, "runs", claims.RID, "files", path.Clean(logical))
		file := &turingv1.FileMutationPreview{
			LogicalPath:  logical,
			PhysicalPath: physical,
			Operation:    strings.TrimPrefix(req.Tool, "files."),
			AfterHash:    approvalpreview.Hash(after),
			AfterText:    after,
		}
		if beforePath, err := f.resolveLogicalRead(claims, logical); err == nil {
			if data, err := os.ReadFile(beforePath); err == nil {
				file.BeforeExists = true
				file.BeforeText = string(data)
				file.BeforeHash = approvalpreview.Hash(file.BeforeText)
			}
		}
		file.UnifiedDiff = approvalpreview.Diff(file.BeforeText, after)
		snap.File = file
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(snap)
}

func (f *localFilesMCP) handleArtifactCopy(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer "+f.cleanupToken {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req struct {
		SourceSessionID string `json:"sourceSessionId"`
		TargetSessionID string `json:"targetSessionId"`
		TargetRunID     string `json:"targetRunId"`
		Files           []struct {
			LogicalPath        string `json:"logicalPath"`
			TargetLogicalPath  string `json:"targetLogicalPath"`
			SourcePhysicalPath string `json:"sourcePhysicalPath"`
		} `json:"files"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	copied := make([]map[string]any, 0, len(req.Files))
	for _, file := range req.Files {
		src, err := f.safeJoin(file.SourcePhysicalPath)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		data, err := os.ReadFile(src)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		targetLogical := file.TargetLogicalPath
		if targetLogical == "" {
			targetLogical = file.LogicalPath
		}
		dstRel := path.Join("sessions", req.TargetSessionID, "runs", req.TargetRunID, "files", path.Clean(targetLogical))
		if err := f.WritePhysical(dstRel, string(data)); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		copied = append(copied, map[string]any{
			"logicalPath":        targetLogical,
			"targetPhysicalPath": dstRel,
			"bytes":              len(data),
		})
	}
	f.mu.Lock()
	f.copyCount += len(copied)
	f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"copied": copied})
}

func (f *localFilesMCP) handleSessionCleanup(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer "+f.cleanupToken {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req struct {
		SessionID string `json:"sessionId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if req.SessionID != "" {
		if target, err := f.safeJoin(path.Join("sessions", req.SessionID)); err == nil {
			_ = os.RemoveAll(target)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
}

func parseApprovalIDFromJWT(token string) (string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", errors.New("malformed approval JWT")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", err
	}
	var claims struct {
		JTI        string `json:"jti"`
		ApprovalID string `json:"approval_id"`
	}
	if err := json.Unmarshal(raw, &claims); err != nil {
		return "", err
	}
	if claims.ApprovalID != "" {
		return claims.ApprovalID, nil
	}
	if claims.JTI != "" {
		return claims.JTI, nil
	}
	return "", errors.New("approval JWT missing id")
}

// localStubMCP serves arbitrary synthetic local-container MCP tools (such as
// gmail.* for testing the Inbox specialist profile template offline).
type localStubMCP struct {
	server *httptest.Server
	tools  []string
}

func newLocalStubMCP(t testing.TB, serverName string, tools []string) *localStubMCP {
	t.Helper()
	s := &localStubMCP{tools: append([]string(nil), tools...)}
	s.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params struct {
				Name string `json:"name"`
			} `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if len(req.ID) == 0 {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		var result any
		switch req.Method {
		case "initialize":
			result = map[string]any{
				"protocolVersion": mcpwire.ProtocolVersion,
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo":      map[string]any{"name": serverName, "version": "1.0.0"},
			}
		case "tools/list":
			list := make([]map[string]any, 0, len(s.tools))
			for _, name := range s.tools {
				list = append(list, map[string]any{
					"name":        name,
					"description": "Synthetic local tool " + name + ".",
					"policy":      "safe",
					"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false},
				})
			}
			result = map[string]any{"tools": list}
		case "tools/call":
			result = map[string]any{"ok": true, "tool": req.Params.Name}
		default:
			result = map[string]any{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
	}))
	t.Cleanup(s.server.Close)
	return s
}

func (s *localStubMCP) URL() string { return s.server.URL + "/mcp" }
