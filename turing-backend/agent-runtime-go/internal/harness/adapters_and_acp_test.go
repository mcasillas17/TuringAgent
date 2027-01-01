package harness

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func helperProfile(id string, vendor Vendor, transport Transport, mode string, extraEnvVars ...string) Profile {
	allowed := append([]string{"HARNESS_HELPER_MODE", "HARNESS_MARKER_FILE"}, extraEnvVars...)
	return Profile{
		ProfileID:             id,
		Vendor:                vendor,
		DisplayName:           "Test " + string(vendor),
		Transport:             transport,
		Command:               os.Args[0],
		FixedArgs:             []string{"-test.run=^TestHelperProcess$", "--"},
		AllowedEnvVars:        allowed,
		DefaultModel:          "test-model-1",
		SupportsTuringMCPOnly: true,
		Timeout:               15 * time.Second,
	}
}

func mapEnvLookup(values map[string]string) EnvLookup {
	return func(name string) (string, bool) {
		if v, ok := values[name]; ok {
			return v, true
		}
		return os.LookupEnv(name)
	}
}

func collectEvents(ch <-chan RunEvent) []RunEvent {
	var out []RunEvent
	for ev := range ch {
		out = append(out, ev)
	}
	return out
}

func TestACPStdioFullLifecycleAndGovernance(t *testing.T) {
	for _, vendor := range []Vendor{VendorACPCustom, VendorCopilot, VendorAntigravity} {
		t.Run(string(vendor), func(t *testing.T) {
			prof := helperProfile("acp-"+string(vendor), vendor, TransportACPStdio, "acp_full")
			reg, err := NewRegistry(
				[]Profile{prof},
				WithEnvLookup(mapEnvLookup(map[string]string{"HARNESS_HELPER_MODE": "acp_full"})),
			)
			if err != nil {
				t.Fatalf("NewRegistry failed: %v", err)
			}

			ch, err := reg.Execute(context.Background(), RunRequest{
				RunID:          "run-1",
				SessionID:      "sess-1",
				ProfileID:      prof.ProfileID,
				Prompt:         "Check README",
				GovernanceMode: GovernanceTuringMCPOnly,
				TuringMCPBridge: &MCPBridgeConfig{
					EndpointURL:  "http://127.0.0.1:3002/mcp",
					BearerToken:  "acp-bridge-secret-123",
					ServerName:   "turing",
					AllowedTools: []string{"files.read"},
				},
			})
			if err != nil {
				t.Fatalf("Execute failed: %v", err)
			}

			events := collectEvents(ch)
			var deltaText strings.Builder
			var sawNativeDenied, sawMCPAllowed, sawReverseRefused, sawToolStart, sawCompleted bool
			var toolSummary string
			var completedEvent RunEvent

			for _, ev := range events {
				switch ev.Type {
				case EventTypeDelta:
					deltaText.WriteString(ev.Text)
				case EventTypeStatus:
					if ev.Code == "permission_denied" && ev.ToolName == "host_shell_exec" {
						sawNativeDenied = true
					}
					if ev.Code == "permission_allowed" && strings.Contains(ev.ToolName, "files.read") {
						sawMCPAllowed = true
					}
					if ev.Code == "reverse_rpc_denied" {
						sawReverseRefused = true
					}
				case EventTypeToolStart:
					if ev.ToolName == "files.read" {
						sawToolStart = true
					}
				case EventTypeToolResult:
					toolSummary = ev.ToolResultSummary
				case EventTypeCompleted:
					sawCompleted = true
					completedEvent = ev
				case EventTypeError:
					t.Fatalf("unexpected error event: %+v", ev)
				}
			}

			if deltaText.String() != "Hello from\n  ACP!" {
				t.Fatalf("delta = %q, want %q", deltaText.String(), "Hello from\n  ACP!")
			}
			if !sawNativeDenied {
				t.Fatal("expected native host_shell_exec permission to be denied under turing_mcp_only")
			}
			if !sawMCPAllowed {
				t.Fatal("expected allowed Turing MCP tool permission to be permitted")
			}
			if !sawReverseRefused {
				t.Fatal("expected unauthorized reverse fs/read_text_file RPC to be refused")
			}
			if !sawToolStart {
				t.Fatal("expected tool_start event")
			}
			if !strings.Contains(toolSummary, "native=selected:reject_once") ||
				!strings.Contains(toolSummary, "spoof=selected:reject_once") ||
				!strings.Contains(toolSummary, "always=selected:reject_once") ||
				!strings.Contains(toolSummary, "mcp=selected:allow_once") ||
				!strings.Contains(toolSummary, "fsErr=-32601") ||
				!strings.Contains(toolSummary, "mcpURL=http://127.0.0.1:3002/mcp") ||
				!strings.Contains(toolSummary, "hasBearer=true") {
				t.Fatalf("unexpected ACP helper verification summary: %q", toolSummary)
			}
			if !sawCompleted {
				t.Fatal("expected completed event")
			}
			if completedEvent.ExternalSessionID != "acp-sess-42" {
				t.Fatalf("ExternalSessionID = %q, want acp-sess-42", completedEvent.ExternalSessionID)
			}
			if !completedEvent.Usage.Reported() || *completedEvent.Usage.InputTokens != 123 || *completedEvent.Usage.OutputTokens != 45 {
				t.Fatalf("unexpected reported usage: %+v", completedEvent.Usage)
			}
		})
	}
}

func TestACPStdioHarnessManagedDisclosedPermissions(t *testing.T) {
	prof := helperProfile("acp-disclosed", VendorACPCustom, TransportACPStdio, "acp_full")
	reg, err := NewRegistry(
		[]Profile{prof},
		WithEnvLookup(mapEnvLookup(map[string]string{"HARNESS_HELPER_MODE": "acp_full"})),
	)
	if err != nil {
		t.Fatalf("NewRegistry failed: %v", err)
	}

	// 1. Nil PermissionHandler under GovernanceHarnessManagedDisclosed must STILL fail closed!
	ch, err := reg.Execute(context.Background(), RunRequest{
		ProfileID:      prof.ProfileID,
		Prompt:         "Check nil handler fail-closed",
		GovernanceMode: GovernanceHarnessManagedDisclosed,
	})
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	var summaryNil string
	for _, ev := range collectEvents(ch) {
		if ev.Type == EventTypeToolResult {
			summaryNil = ev.ToolResultSummary
		}
	}
	if !strings.Contains(summaryNil, "native=selected:reject_once") {
		t.Fatalf("expected nil PermissionHandler to fail closed, got summary: %q", summaryNil)
	}

	// 2. Explicit PermissionHandler allowing host_shell_exec should allow it.
	ch2, err := reg.Execute(context.Background(), RunRequest{
		ProfileID:      prof.ProfileID,
		Prompt:         "Check custom handler",
		GovernanceMode: GovernanceHarnessManagedDisclosed,
		PermissionHandler: func(_ context.Context, req PermissionRequest) (PermissionDecision, error) {
			if req.ToolName == "host_shell_exec" {
				return PermissionDecision{Allow: true, OptionID: "allow_once"}, nil
			}
			return PermissionDecision{Allow: false, Reason: "not approved"}, nil
		},
	})
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	var summaryHandler string
	for _, ev := range collectEvents(ch2) {
		if ev.Type == EventTypeToolResult {
			summaryHandler = ev.ToolResultSummary
		}
	}
	if !strings.Contains(summaryHandler, "native=selected:allow_once") || !strings.Contains(summaryHandler, "mcp=selected:reject_once") {
		t.Fatalf("unexpected custom PermissionHandler outcome: %q", summaryHandler)
	}
}

func TestACPStdioCancelSendsSessionCancel(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "cancel-marker")
	prof := helperProfile("acp-cancel", VendorACPCustom, TransportACPStdio, "acp_cancel")
	reg, err := NewRegistry(
		[]Profile{prof},
		WithEnvLookup(mapEnvLookup(map[string]string{
			"HARNESS_HELPER_MODE": "acp_cancel",
			"HARNESS_MARKER_FILE": marker,
		})),
		WithGracePeriod(200*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("NewRegistry failed: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch, err := reg.Execute(ctx, RunRequest{
		ProfileID: prof.ProfileID,
		Prompt:    "Long running work",
	})
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	// Wait until the helper emits its first delta so session/new + session/prompt are active.
	var sawDelta, sawCancelled bool
	for ev := range ch {
		if ev.Type == EventTypeDelta && !sawDelta {
			sawDelta = true
			cancel()
		}
		if ev.Type == EventTypeError && ev.Code == ErrCodeCancelled {
			sawCancelled = true
		}
	}
	if !sawDelta {
		t.Fatal("expected initial delta before cancel")
	}
	if !sawCancelled {
		t.Fatal("expected ErrCodeCancelled event")
	}

	// Verify helper received session/cancel notification.
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if raw, err := os.ReadFile(marker); err == nil && string(raw) == "cancelled" {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("expected ACP stdio subprocess to receive session/cancel notification on ctx.Done()")
}

func TestHTTPACPSSEFullLifecycleAndGovernance(t *testing.T) {
	var mu sync.Mutex
	var permReplyOutcome string
	var authHeaderSeen string
	var mcpURLSeen string
	permReplyCh := make(chan struct{}, 1)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var msg map[string]any
		if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		mu.Lock()
		authHeaderSeen = r.Header.Get("Authorization")
		mu.Unlock()

		method, _ := msg["method"].(string)
		id := msg["id"]
		if method == "" && id != nil {
			// Reverse permission response posted back by our client.
			if res, ok := msg["result"].(map[string]any); ok {
				if out, ok := res["outcome"].(map[string]any); ok {
					mu.Lock()
					permReplyOutcome = fmt.Sprintf("%v:%v", out["outcome"], out["optionId"])
					mu.Unlock()
				}
			}
			w.WriteHeader(http.StatusAccepted)
			select {
			case permReplyCh <- struct{}{}:
			default:
			}
			return
		}

		switch method {
		case "initialize":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      id,
				"result": map[string]any{
					"protocolVersion": 1,
					"agentCapabilities": map[string]any{
						"loadSession":     true,
						"mcpCapabilities": map[string]any{"http": true},
					},
				},
			})
		case "session/new":
			params, _ := msg["params"].(map[string]any)
			if servers, ok := params["mcpServers"].([]any); ok && len(servers) > 0 {
				if s0, ok := servers[0].(map[string]any); ok {
					mu.Lock()
					mcpURLSeen, _ = s0["url"].(string)
					mu.Unlock()
				}
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": id, "result": map[string]any{"sessionId": "http-sess-88"}})
		case "session/prompt":
			w.Header().Set("Content-Type", "text/event-stream")
			flusher := w.(http.Flusher)

			writeSSE := func(payload any) {
				raw, _ := json.Marshal(payload)
				_, _ = fmt.Fprintf(w, "data: %s\n\n", raw)
				flusher.Flush()
			}

			writeSSE(map[string]any{
				"jsonrpc": "2.0",
				"method":  "session/update",
				"params": map[string]any{
					"sessionId": "http-sess-88",
					"update": map[string]any{
						"sessionUpdate": "agent_message_chunk",
						"content":       map[string]any{"type": "text", "text": "Streamed via HTTP SSE!"},
					},
				},
			})

			// Send a reverse native permission request over SSE and wait for client POST reply.
			writeSSE(map[string]any{
				"jsonrpc": "2.0",
				"id":      "http-perm-1",
				"method":  "session/request_permission",
				"params": map[string]any{
					"sessionId": "http-sess-88",
					"toolCall":  map[string]any{"toolCallId": "tc1", "title": "bash_exec", "kind": "execute"},
					"options": []map[string]any{
						{"optionId": "allow_once", "name": "Allow", "kind": "allow_once"},
						{"optionId": "reject_once", "name": "Deny", "kind": "reject_once"},
					},
				},
			})
			select {
			case <-permReplyCh:
			case <-time.After(3 * time.Second):
			}

			writeSSE(map[string]any{
				"jsonrpc": "2.0",
				"id":      id,
				"result": map[string]any{
					"stopReason": "end_turn",
					"usage":      map[string]any{"input_tokens": 200, "output_tokens": 60},
				},
			})
		}
	}))
	defer srv.Close()

	prof := Profile{
		ProfileID:             "http-acp-1",
		Vendor:                VendorACPCustom,
		DisplayName:           "HTTP ACP Bridge",
		Transport:             TransportHTTPACP,
		EndpointURL:           srv.URL,
		EndpointAuthEnvVar:    "HTTP_ACP_TOKEN",
		SupportsTuringMCPOnly: true,
		Timeout:               10 * time.Second,
	}

	reg, err := NewRegistry(
		[]Profile{prof},
		WithEnvLookup(mapEnvLookup(map[string]string{"HTTP_ACP_TOKEN": "bridge-auth-secret-55"})),
	)
	if err != nil {
		t.Fatalf("NewRegistry failed: %v", err)
	}

	ch, err := reg.Execute(context.Background(), RunRequest{
		ProfileID:      prof.ProfileID,
		Prompt:         "Hello HTTP ACP",
		GovernanceMode: GovernanceTuringMCPOnly,
		TuringMCPBridge: &MCPBridgeConfig{
			EndpointURL: "http://127.0.0.1:3002/mcp",
			BearerToken: "mcp-token-xyz-999",
		},
	})
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	var delta string
	var completed RunEvent
	var sawCompleted bool
	for _, ev := range collectEvents(ch) {
		switch ev.Type {
		case EventTypeDelta:
			delta += ev.Text
		case EventTypeCompleted:
			sawCompleted = true
			completed = ev
		case EventTypeError:
			t.Fatalf("unexpected error event: %+v", ev)
		}
	}

	if delta != "Streamed via HTTP SSE!" {
		t.Fatalf("delta = %q", delta)
	}
	if !sawCompleted || completed.ExternalSessionID != "http-sess-88" {
		t.Fatalf("unexpected completed event: %+v", completed)
	}
	if !completed.Usage.Reported() || *completed.Usage.InputTokens != 200 || *completed.Usage.OutputTokens != 60 {
		t.Fatalf("unexpected usage: %+v", completed.Usage)
	}

	mu.Lock()
	defer mu.Unlock()
	if permReplyOutcome != "selected:reject_once" {
		t.Fatalf("HTTP reverse permission outcome = %q, want selected:reject_once", permReplyOutcome)
	}
	if authHeaderSeen != "Bearer bridge-auth-secret-55" {
		t.Fatalf("auth header = %q, want Bearer bridge-auth-secret-55", authHeaderSeen)
	}
	if mcpURLSeen != "http://127.0.0.1:3002/mcp" {
		t.Fatalf("mcpURLSeen = %q", mcpURLSeen)
	}
}

func TestHTTPACPBlocksSSRFRedirectsAndAuthErrors(t *testing.T) {
	// 1. HTTPS endpoint resolving to a private/loopback IP must be refused by SSRF dialer.
	ssrfProf := Profile{
		ProfileID:             "ssrf-test",
		Vendor:                VendorACPCustom,
		DisplayName:           "SSRF Test",
		Transport:             TransportHTTPACP,
		EndpointURL:           "https://evil-internal.example.com/acp",
		SupportsTuringMCPOnly: true,
		Timeout:               5 * time.Second,
	}
	regSSRF, err := NewRegistry(
		[]Profile{ssrfProf},
		WithLookupIP(func(_ context.Context, _ string) ([]net.IPAddr, error) {
			return []net.IPAddr{{IP: net.ParseIP("169.254.169.254")}}, nil
		}),
	)
	if err != nil {
		t.Fatalf("NewRegistry failed: %v", err)
	}
	ch, err := regSSRF.Execute(context.Background(), RunRequest{ProfileID: ssrfProf.ProfileID, Prompt: "hi"})
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	events := collectEvents(ch)
	if len(events) == 0 || events[len(events)-1].Code != ErrCodeGovernanceViolation {
		t.Fatalf("expected ErrCodeGovernanceViolation on SSRF private IP, got %+v", events)
	}

	// 2. HTTP redirect must be blocked by NoRedirectClient.
	redirectSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://attacker.example.com/steal", http.StatusFound)
	}))
	defer redirectSrv.Close()

	redirProf := Profile{
		ProfileID:             "redir-test",
		Vendor:                VendorACPCustom,
		DisplayName:           "Redirect Test",
		Transport:             TransportHTTPACP,
		EndpointURL:           redirectSrv.URL,
		SupportsTuringMCPOnly: true,
	}
	regRedir, err := NewRegistry([]Profile{redirProf})
	if err != nil {
		t.Fatalf("NewRegistry failed: %v", err)
	}
	ch2, err := regRedir.Execute(context.Background(), RunRequest{ProfileID: redirProf.ProfileID, Prompt: "hi"})
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	events2 := collectEvents(ch2)
	if len(events2) == 0 || events2[len(events2)-1].Code != ErrCodeGovernanceViolation {
		t.Fatalf("expected ErrCodeGovernanceViolation on redirect, got %+v", events2)
	}

	// 3. HTTP 401 must classify as ErrCodeAuthFailed and redact token if echoed.
	authSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("invalid token: http-secret-token-7777"))
	}))
	defer authSrv.Close()

	authProf := Profile{
		ProfileID:             "auth-fail",
		Vendor:                VendorACPCustom,
		DisplayName:           "Auth Fail",
		Transport:             TransportHTTPACP,
		EndpointURL:           authSrv.URL,
		EndpointAuthEnvVar:    "TEST_HTTP_KEY",
		SupportsTuringMCPOnly: true,
	}
	regAuth, err := NewRegistry([]Profile{authProf}, WithEnvLookup(mapEnvLookup(map[string]string{"TEST_HTTP_KEY": "http-secret-token-7777"})))
	if err != nil {
		t.Fatalf("NewRegistry failed: %v", err)
	}
	ch3, err := regAuth.Execute(context.Background(), RunRequest{ProfileID: authProf.ProfileID, Prompt: "hi"})
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	events3 := collectEvents(ch3)
	last := events3[len(events3)-1]
	if last.Type != EventTypeError || last.Code != ErrCodeAuthFailed {
		t.Fatalf("expected ErrCodeAuthFailed, got %+v", last)
	}
	if strings.Contains(last.Message, "http-secret-token-7777") {
		t.Fatalf("HTTP auth token leaked in error message: %q", last.Message)
	}
}

func TestVendorCLIExecAdaptersStreamingAndMCPCleanup(t *testing.T) {
	cases := []struct {
		vendor        Vendor
		helperMode    string
		governance    GovernanceMode
		bridgeToken   string
		externalSess  string
		ephemeral     bool
		checkCfgClean bool
		wantDelta     string
		wantSessID    string
		wantToolOut   string
		wantInTok     int64
		wantOutTok    int64
		wantCacheRd   *int64
	}{
		{
			vendor:        VendorClaude,
			helperMode:    "claude_cli",
			governance:    GovernanceTuringMCPOnly,
			bridgeToken:   "mcp-bridge-secret-token",
			ephemeral:     true,
			checkCfgClean: true,
			wantDelta:     "Claude heard: ping\n  ok done",
			wantSessID:    "claude-sess-7",
			wantInTok:     100,
			wantOutTok:    25,
			wantCacheRd:   int64Ptr(40),
		},
		{
			vendor:        VendorCodex,
			helperMode:    "codex_cli",
			governance:    GovernanceTuringMCPOnly,
			bridgeToken:   "codex-bridge-secret-token",
			ephemeral:     true,
			checkCfgClean: false, // Codex uses env-referenced bearer_token_env_var without temp config file.
			wantDelta:     "Codex reply: ping\n  ok",
			wantSessID:    "codex-th-9",
			wantToolOut:   "README.md\n",
			wantInTok:     88,
			wantOutTok:    19,
			wantCacheRd:   int64Ptr(12),
		},
		{
			vendor:        VendorCopilot,
			helperMode:    "copilot_cli",
			governance:    GovernanceTuringMCPOnly,
			bridgeToken:   "copilot-bridge-secret-token",
			ephemeral:     true,
			checkCfgClean: true,
			wantDelta:     "Copilot: ping\n  ok",
			wantSessID:    "cop-sess-3",
			wantInTok:     55,
			wantOutTok:    14,
		},
	}

	for _, tc := range cases {
		t.Run(string(tc.vendor), func(t *testing.T) {
			marker := filepath.Join(t.TempDir(), "cfg-path")
			prof := helperProfile("cli-"+string(tc.vendor), tc.vendor, TransportCLIExec, tc.helperMode)
			reg, err := NewRegistry(
				[]Profile{prof},
				WithEnvLookup(mapEnvLookup(map[string]string{
					"HARNESS_HELPER_MODE": tc.helperMode,
					"HARNESS_MARKER_FILE": marker,
				})),
			)
			if err != nil {
				t.Fatalf("NewRegistry failed: %v", err)
			}

			req := RunRequest{
				ProfileID:         prof.ProfileID,
				Prompt:            "ping",
				GovernanceMode:    tc.governance,
				EphemeralSession:  tc.ephemeral,
				ExternalSessionID: tc.externalSess,
			}
			if tc.bridgeToken != "" {
				req.TuringMCPBridge = &MCPBridgeConfig{
					EndpointURL:  "http://127.0.0.1:3002/mcp",
					BearerToken:  tc.bridgeToken,
					ServerName:   "turing",
					AllowedTools: []string{"files.read", "files.list"},
				}
			}

			ch, err := reg.Execute(context.Background(), req)
			if err != nil {
				t.Fatalf("Execute failed: %v", err)
			}

			var delta strings.Builder
			var sawToolStart, sawToolResult, sawCompleted bool
			var terminalCount int
			var lastToolOut string
			var completed RunEvent

			for _, ev := range collectEvents(ch) {
				switch ev.Type {
				case EventTypeDelta:
					delta.WriteString(ev.Text)
				case EventTypeToolStart:
					sawToolStart = true
				case EventTypeToolResult:
					sawToolResult = true
					lastToolOut = ev.ToolResultSummary
				case EventTypeCompleted:
					terminalCount++
					sawCompleted = true
					completed = ev
				case EventTypeError:
					terminalCount++
					t.Fatalf("unexpected error event: %+v", ev)
				}
			}

			if terminalCount != 1 {
				t.Fatalf("expected exactly 1 terminal event, got %d", terminalCount)
			}
			if delta.String() != tc.wantDelta {
				t.Fatalf("delta = %q, want %q", delta.String(), tc.wantDelta)
			}
			if !sawToolStart || !sawToolResult {
				t.Fatalf("expected tool_start (%v) and tool_result (%v)", sawToolStart, sawToolResult)
			}
			if tc.wantToolOut != "" && lastToolOut != tc.wantToolOut {
				t.Fatalf("tool output = %q, want %q", lastToolOut, tc.wantToolOut)
			}
			if !sawCompleted {
				t.Fatal("expected completed event")
			}
			if completed.ExternalSessionID != tc.wantSessID {
				t.Fatalf("ExternalSessionID = %q, want %q", completed.ExternalSessionID, tc.wantSessID)
			}
			if !completed.Usage.Reported() || *completed.Usage.InputTokens != tc.wantInTok || *completed.Usage.OutputTokens != tc.wantOutTok {
				t.Fatalf("unexpected usage: %+v", completed.Usage)
			}
			if tc.wantCacheRd != nil && (completed.Usage.CacheReadTokens == nil || *completed.Usage.CacheReadTokens != *tc.wantCacheRd) {
				t.Fatalf("cache read tokens = %v, want %d", completed.Usage.CacheReadTokens, *tc.wantCacheRd)
			}

			if tc.checkCfgClean {
				cfgPathBytes, err := os.ReadFile(marker)
				if err != nil {
					t.Fatalf("read marker failed: %v", err)
				}
				cfgPath := strings.TrimSpace(string(cfgPathBytes))
				if cfgPath == "" {
					t.Fatal("expected helper to record ephemeral MCP config path")
				}
				if _, statErr := os.Stat(cfgPath); !os.IsNotExist(statErr) {
					t.Fatalf("ephemeral MCP config file %q was not cleaned up (stat err=%v)", cfgPath, statErr)
				}
				if _, statErr := os.Stat(filepath.Dir(cfgPath)); !os.IsNotExist(statErr) {
					t.Fatalf("ephemeral MCP config dir %q was not cleaned up", filepath.Dir(cfgPath))
				}
			}
		})
	}

	// Antigravity cli_exec MUST fail closed at profile validation / adapter dispatch.
	agyProf := helperProfile("agy-fail-closed", VendorAntigravity, TransportCLIExec, "claude_cli")
	if _, err := NewRegistry([]Profile{agyProf}); err == nil {
		t.Fatal("expected NewRegistry to reject antigravity cli_exec profile")
	}
}

func TestF7EnvScrubbingInRealSubprocess(t *testing.T) {
	t.Setenv("TURING_RUNTIME_TOKEN", "secret-runtime-tok")
	t.Setenv("TURING_CLIENT_API_KEY", "secret-client-key")
	t.Setenv("TURING_INTEGRATION_KEY", "secret-integration-key")
	t.Setenv("MCP_AUTH_TOKEN", "secret-mcp-tok")
	t.Setenv("DATABASE_PATH", "/private/turing.db")
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-allowed-1234567890")

	prof := helperProfile("env-check", VendorClaude, TransportCLIExec, "env_dump", "ANTHROPIC_API_KEY")
	reg, err := NewRegistry(
		[]Profile{prof},
		WithEnvLookup(mapEnvLookup(map[string]string{"HARNESS_HELPER_MODE": "env_dump"})),
	)
	if err != nil {
		t.Fatalf("NewRegistry failed: %v", err)
	}

	ch, err := reg.Execute(context.Background(), RunRequest{
		ProfileID: prof.ProfileID,
		Prompt:    "dump env",
	})
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	var envList string
	for _, ev := range collectEvents(ch) {
		if ev.Type == EventTypeDelta {
			envList += ev.Text
		}
		if ev.Type == EventTypeError {
			t.Fatalf("unexpected error: %+v", ev)
		}
	}
	seen := make(map[string]bool)
	for _, name := range strings.Split(envList, ",") {
		seen[name] = true
	}

	for _, forbidden := range []string{
		"TURING_RUNTIME_TOKEN",
		"TURING_CLIENT_API_KEY",
		"TURING_INTEGRATION_KEY",
		"MCP_AUTH_TOKEN",
		"DATABASE_PATH",
	} {
		if seen[forbidden] {
			t.Fatalf("F7 violation: subprocess observed forbidden env var %q (all=%s)", forbidden, envList)
		}
	}
	if !seen["ANTHROPIC_API_KEY"] {
		t.Fatalf("expected allowlisted ANTHROPIC_API_KEY in subprocess env (all=%s)", envList)
	}
}

func TestSecretRedactionOnSubprocessErrors(t *testing.T) {
	apiKey := "sk-ant-super-secret-api-key-987654321"
	bridgeToken := "turing_bridge_secret_token_abcdef123456"

	prof := helperProfile("leak-err", VendorClaude, TransportCLIExec, "leak_secret_error", "ANTHROPIC_API_KEY", "HARNESS_LEAK_TOKEN")
	reg, err := NewRegistry(
		[]Profile{prof},
		WithEnvLookup(mapEnvLookup(map[string]string{
			"HARNESS_HELPER_MODE": "leak_secret_error",
			"ANTHROPIC_API_KEY":   apiKey,
			"HARNESS_LEAK_TOKEN":  bridgeToken,
		})),
	)
	if err != nil {
		t.Fatalf("NewRegistry failed: %v", err)
	}

	ch, err := reg.Execute(context.Background(), RunRequest{
		ProfileID: prof.ProfileID,
		Prompt:    "fail",
		TuringMCPBridge: &MCPBridgeConfig{
			EndpointURL: "http://127.0.0.1:3002/mcp",
			BearerToken: bridgeToken,
		},
	})
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	events := collectEvents(ch)
	if len(events) == 0 || events[len(events)-1].Type != EventTypeError {
		t.Fatalf("expected error event, got %+v", events)
	}
	errMsg := events[len(events)-1].Message
	if strings.Contains(errMsg, apiKey) || strings.Contains(errMsg, bridgeToken) {
		t.Fatalf("secret leaked in error message: %q", errMsg)
	}
	if !strings.Contains(errMsg, "[redacted]") {
		t.Fatalf("expected [redacted] marker in error message, got %q", errMsg)
	}
}

func TestProcessGroupSIGKILLKillsHangingChildAndGrandchild(t *testing.T) {
	for _, mode := range []string{"cancel", "timeout"} {
		t.Run(mode, func(t *testing.T) {
			marker := filepath.Join(t.TempDir(), "pids")
			prof := helperProfile("hang-"+mode, VendorClaude, TransportCLIExec, "hang_with_grandchild")
			reg, err := NewRegistry(
				[]Profile{prof},
				WithEnvLookup(mapEnvLookup(map[string]string{
					"HARNESS_HELPER_MODE": "hang_with_grandchild",
					"HARNESS_MARKER_FILE": marker,
				})),
				WithGracePeriod(150*time.Millisecond),
			)
			if err != nil {
				t.Fatalf("NewRegistry failed: %v", err)
			}

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			req := RunRequest{
				ProfileID: prof.ProfileID,
				Prompt:    "hang forever",
			}
			if mode == "timeout" {
				req.Timeout = 400 * time.Millisecond
			}

			ch, err := reg.Execute(ctx, req)
			if err != nil {
				t.Fatalf("Execute failed: %v", err)
			}

			var last RunEvent
			for ev := range ch {
				last = ev
				if mode == "cancel" && ev.Type == EventTypeStatus {
					cancel()
				}
			}

			wantCode := ErrCodeCancelled
			if mode == "timeout" {
				wantCode = ErrCodeTimeout
			}
			if last.Type != EventTypeError || last.Code != wantCode {
				t.Fatalf("expected %s error event, got %+v", wantCode, last)
			}

			raw, err := os.ReadFile(marker)
			if err != nil {
				t.Fatalf("read pid marker failed: %v", err)
			}
			parts := strings.Split(strings.TrimSpace(string(raw)), ",")
			if len(parts) != 2 {
				t.Fatalf("unexpected pid marker %q", string(raw))
			}
			childPID, _ := strconv.Atoi(parts[0])
			grandchildPID, _ := strconv.Atoi(parts[1])
			if childPID <= 0 || grandchildPID <= 0 {
				t.Fatalf("invalid pids: child=%d grandchild=%d", childPID, grandchildPID)
			}

			// Poll briefly for OS process table reaping; both child and grandchild
			// MUST be dead (ESRCH) proving SIGKILL to -pgid left zero orphans.
			assertPIDDead(t, "child", childPID)
			assertPIDDead(t, "grandchild", grandchildPID)
		})
	}
}

func assertPIDDead(t *testing.T, label string, pid int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		err := syscall.Kill(pid, 0)
		if err == syscall.ESRCH {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("%s pid %d is still alive after process-group SIGKILL teardown", label, pid)
}

func TestErrorClassificationsAndGovernanceGate(t *testing.T) {
	cases := []struct {
		name         string
		helperMode   string
		maxLineBytes int
		wantCode     string
	}{
		{
			name:       "malformed JSON",
			helperMode: "malformed_json",
			wantCode:   ErrCodeProtocolError,
		},
		{
			name:         "oversized line",
			helperMode:   "oversized_line",
			maxLineBytes: 512,
			wantCode:     ErrCodeOutputLimitExceeded,
		},
		{
			name:       "premature EOF",
			helperMode: "premature_eof",
			wantCode:   ErrCodePrematureEOF,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prof := helperProfile("err-"+tc.helperMode, VendorClaude, TransportCLIExec, tc.helperMode)
			opts := []RegistryOption{
				WithEnvLookup(mapEnvLookup(map[string]string{"HARNESS_HELPER_MODE": tc.helperMode})),
				WithGracePeriod(100 * time.Millisecond),
			}
			if tc.maxLineBytes > 0 {
				opts = append(opts, WithMaxLineBytes(tc.maxLineBytes))
			}
			reg, err := NewRegistry([]Profile{prof}, opts...)
			if err != nil {
				t.Fatalf("NewRegistry failed: %v", err)
			}

			ch, err := reg.Execute(context.Background(), RunRequest{
				ProfileID: prof.ProfileID,
				Prompt:    "test error",
			})
			if err != nil {
				t.Fatalf("Execute failed: %v", err)
			}
			events := collectEvents(ch)
			if len(events) == 0 {
				t.Fatal("expected error event")
			}
			last := events[len(events)-1]
			if last.Type != EventTypeError || last.Code != tc.wantCode {
				t.Fatalf("got final event %+v, want error code %q", last, tc.wantCode)
			}
		})
	}

	// Governance gate: a profile with SupportsTuringMCPOnly=false must refuse
	// GovernanceTuringMCPOnly before spawning any process!
	noMCPProf := helperProfile("no-mcp-only", VendorClaude, TransportCLIExec, "claude_cli")
	noMCPProf.SupportsTuringMCPOnly = false
	reg, err := NewRegistry([]Profile{noMCPProf})
	if err != nil {
		t.Fatalf("NewRegistry failed: %v", err)
	}
	if _, err := reg.Execute(context.Background(), RunRequest{
		ProfileID:      noMCPProf.ProfileID,
		Prompt:         "should fail governance",
		GovernanceMode: GovernanceTuringMCPOnly,
	}); err == nil {
		t.Fatal("expected Execute to refuse GovernanceTuringMCPOnly when profile.SupportsTuringMCPOnly is false")
	}
}

func TestCumulativeOutputLimitExceeded(t *testing.T) {
	prof := helperProfile("flood", VendorClaude, TransportCLIExec, "output_flood")
	reg, err := NewRegistry(
		[]Profile{prof},
		WithEnvLookup(mapEnvLookup(map[string]string{"HARNESS_HELPER_MODE": "output_flood"})),
		WithMaxTotalOutputBytes(2048),
		WithGracePeriod(100*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("NewRegistry failed: %v", err)
	}
	ch, err := reg.Execute(context.Background(), RunRequest{
		ProfileID: prof.ProfileID,
		Prompt:    "flood",
	})
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	events := collectEvents(ch)
	if len(events) == 0 {
		t.Fatal("expected error event")
	}
	last := events[len(events)-1]
	if last.Type != EventTypeError || last.Code != ErrCodeOutputLimitExceeded {
		t.Fatalf("expected ErrCodeOutputLimitExceeded, got %+v", last)
	}
}

func TestHTTPACPDirectJSONSessionLoadAndCancel(t *testing.T) {
	var mu sync.Mutex
	var sawLoad, sawCancel bool
	var loadedSessionID string
	cancelCh := make(chan struct{}, 1)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var msg map[string]any
		if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		method, _ := msg["method"].(string)
		id := msg["id"]
		switch method {
		case "initialize":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      id,
				"result": map[string]any{
					"protocolVersion": 1,
					"agentCapabilities": map[string]any{
						"loadSession":     true,
						"mcpCapabilities": map[string]any{"http": true},
					},
				},
			})
		case "session/load":
			params, _ := msg["params"].(map[string]any)
			mu.Lock()
			sawLoad = true
			loadedSessionID, _ = params["sessionId"].(string)
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": id, "result": map[string]any{"sessionId": loadedSessionID}})
		case "session/prompt":
			params, _ := msg["params"].(map[string]any)
			promptArr, _ := params["prompt"].([]any)
			text := ""
			if len(promptArr) > 0 {
				if p0, ok := promptArr[0].(map[string]any); ok {
					text, _ = p0["text"].(string)
				}
			}
			if strings.Contains(text, "WAIT_CANCEL") {
				w.Header().Set("Content-Type", "text/event-stream")
				flusher := w.(http.Flusher)
				_, _ = fmt.Fprintf(w, "data: {\"jsonrpc\":\"2.0\",\"method\":\"session/update\",\"params\":{\"sessionId\":\"%s\",\"update\":{\"sessionUpdate\":\"agent_message_chunk\",\"content\":{\"type\":\"text\",\"text\":\"started\"}}}}\n\n", loadedSessionID)
				flusher.Flush()
				<-r.Context().Done()
				return
			}
			if strings.Contains(text, "HTTP_503") {
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte("overloaded"))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode([]any{
				map[string]any{
					"jsonrpc": "2.0",
					"method":  "session/update",
					"params": map[string]any{
						"sessionId": loadedSessionID,
						"update": map[string]any{
							"sessionUpdate": "agent_message_chunk",
							"content":       map[string]any{"type": "text", "text": "Direct JSON ok"},
						},
					},
				},
				map[string]any{
					"jsonrpc": "2.0",
					"id":      id,
					"result":  map[string]any{"stopReason": "end_turn"},
				},
			})
		case "session/cancel":
			mu.Lock()
			sawCancel = true
			mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
			select {
			case cancelCh <- struct{}{}:
			default:
			}
		}
	}))
	defer srv.Close()

	// Exercise Claude, Codex, and Antigravity HTTP ACP delegation paths as well.
	for _, vendor := range []Vendor{VendorClaude, VendorCodex, VendorAntigravity} {
		prof := Profile{
			ProfileID:             "http-" + string(vendor),
			Vendor:                vendor,
			DisplayName:           "HTTP " + string(vendor),
			Transport:             TransportHTTPACP,
			EndpointURL:           srv.URL,
			SupportsTuringMCPOnly: true,
		}
		reg, err := NewRegistry([]Profile{prof})
		if err != nil {
			t.Fatalf("NewRegistry(%s) failed: %v", vendor, err)
		}
		ch, err := reg.Execute(context.Background(), RunRequest{
			ProfileID:          prof.ProfileID,
			Prompt:             "hello",
			SystemInstructions: "Be concise.",
			ConversationHistory: []HistoryMessage{
				{Role: "user", Content: "prior"},
				{Role: "assistant", Content: "noted"},
			},
			ExternalSessionID: "resumed-sess-9",
			EphemeralSession:  false,
		})
		if err != nil {
			t.Fatalf("Execute(%s) failed: %v", vendor, err)
		}
		var delta string
		var completed bool
		for _, ev := range collectEvents(ch) {
			if ev.Type == EventTypeDelta {
				delta += ev.Text
			}
			if ev.Type == EventTypeCompleted {
				completed = true
			}
			if ev.Type == EventTypeError {
				t.Fatalf("unexpected error for %s: %+v", vendor, ev)
			}
		}
		if delta != "Direct JSON ok" || !completed {
			t.Fatalf("vendor %s: delta=%q completed=%v", vendor, delta, completed)
		}
	}

	mu.Lock()
	gotLoad, gotID := sawLoad, loadedSessionID
	mu.Unlock()
	if !gotLoad || gotID != "resumed-sess-9" {
		t.Fatalf("expected session/load for resumed-sess-9, got load=%v id=%q", gotLoad, gotID)
	}

	// Verify HTTP 503 classifies as retryable ErrCodeUnavailable.
	prof := Profile{
		ProfileID:             "http-misc",
		Vendor:                VendorACPCustom,
		DisplayName:           "HTTP Misc",
		Transport:             TransportHTTPACP,
		EndpointURL:           srv.URL,
		SupportsTuringMCPOnly: true,
	}
	reg, err := NewRegistry([]Profile{prof})
	if err != nil {
		t.Fatal(err)
	}
	ch503, err := reg.Execute(context.Background(), RunRequest{
		ProfileID:         prof.ProfileID,
		Prompt:            "HTTP_503",
		ExternalSessionID: "resumed-sess-9",
	})
	if err != nil {
		t.Fatal(err)
	}
	evs503 := collectEvents(ch503)
	last503 := evs503[len(evs503)-1]
	if last503.Type != EventTypeError || last503.Code != ErrCodeUnavailable || !last503.Retryable {
		t.Fatalf("expected retryable ErrCodeUnavailable for 503, got %+v", last503)
	}

	// Verify HTTP session/cancel fires on ctx cancel.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	chCancel, err := reg.Execute(ctx, RunRequest{
		ProfileID:         prof.ProfileID,
		Prompt:            "WAIT_CANCEL",
		ExternalSessionID: "resumed-sess-9",
	})
	if err != nil {
		t.Fatal(err)
	}
	for ev := range chCancel {
		if ev.Type == EventTypeDelta {
			cancel()
		}
	}
	select {
	case <-cancelCh:
	case <-time.After(2 * time.Second):
		t.Fatal("expected HTTP ACP session/cancel notification on ctx cancel")
	}
	mu.Lock()
	gotCancel := sawCancel
	mu.Unlock()
	if !gotCancel {
		t.Fatal("expected sawCancel=true")
	}
}

func TestRegistryDefensiveCopiesAndSorting(t *testing.T) {
	pB := Profile{ProfileID: "z-prof", Vendor: VendorClaude, DisplayName: "Z", Transport: TransportCLIExec, Command: "claude", FixedArgs: []string{"--a"}}
	pA := Profile{ProfileID: "a-prof", Vendor: VendorCodex, DisplayName: "A", Transport: TransportCLIExec, Command: "codex"}
	reg, err := NewRegistry([]Profile{pB, pA})
	if err != nil {
		t.Fatalf("NewRegistry failed: %v", err)
	}
	list := reg.Profiles()
	if len(list) != 2 || list[0].ProfileID != "a-prof" || list[1].ProfileID != "z-prof" {
		t.Fatalf("unexpected sorted profiles: %+v", list)
	}
	// Mutating returned slice must not affect registry state.
	list[1].FixedArgs[0] = "mutated"
	got, ok := reg.Get("z-prof")
	if !ok || got.FixedArgs[0] != "--a" {
		t.Fatalf("registry state mutated through Profiles(): %+v", got)
	}
	if _, err := reg.Execute(context.Background(), RunRequest{ProfileID: "missing", Prompt: "hi"}); err == nil {
		t.Fatal("expected unknown profile error")
	}
}

func TestOpusReviewRegressions(t *testing.T) {
	// 1. Blocked stdin write (> 128 KiB prompt to child that never reads stdin)
	// MUST still honor both cancel and timeout and clean up the MCP config file!
	for _, mode := range []string{"cancel", "timeout"} {
		t.Run("blocked_stdin_"+mode, func(t *testing.T) {
			marker := filepath.Join(t.TempDir(), "stdin-cfg-marker")
			prof := helperProfile("stdin-"+mode, VendorClaude, TransportCLIExec, "ignore_stdin_hang")
			reg, err := NewRegistry(
				[]Profile{prof},
				WithEnvLookup(mapEnvLookup(map[string]string{
					"HARNESS_HELPER_MODE": "ignore_stdin_hang",
					"HARNESS_MARKER_FILE": marker,
				})),
				WithGracePeriod(150*time.Millisecond),
			)
			if err != nil {
				t.Fatal(err)
			}

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			req := RunRequest{
				ProfileID: prof.ProfileID,
				Prompt:    strings.Repeat("P", 196*1024), // > 64 KiB OS pipe buffer!
				TuringMCPBridge: &MCPBridgeConfig{
					EndpointURL: "http://127.0.0.1:3002/mcp",
					BearerToken: "blocked-stdin-secret-tok",
				},
			}
			if mode == "timeout" {
				req.Timeout = 350 * time.Millisecond
			}

			ch, err := reg.Execute(ctx, req)
			if err != nil {
				t.Fatal(err)
			}
			var last RunEvent
			for ev := range ch {
				last = ev
				if mode == "cancel" && ev.Type == EventTypeStatus {
					cancel()
				}
			}
			wantCode := ErrCodeCancelled
			if mode == "timeout" {
				wantCode = ErrCodeTimeout
			}
			if last.Type != EventTypeError || last.Code != wantCode {
				t.Fatalf("got %+v, want error code %s", last, wantCode)
			}
			// Verify MCP config file was cleaned up even after cancel/timeout!
			if raw, err := os.ReadFile(marker); err == nil {
				cfgPath := strings.TrimSpace(string(raw))
				if cfgPath != "" {
					if _, statErr := os.Stat(cfgPath); !os.IsNotExist(statErr) {
						t.Fatalf("ephemeral config %q leaked after %s", cfgPath, mode)
					}
				}
			}
		})
	}

	// 2. Leader exits while an escaped setsid descendant keeps stdout open:
	// Execute MUST finish within PostExitDrain rather than hanging!
	t.Run("setsid_stdout_holder_does_not_hang", func(t *testing.T) {
		marker := filepath.Join(t.TempDir(), "setsid-pid")
		prof := helperProfile("setsid-test", VendorClaude, TransportCLIExec, "setsid_stdout_holder")
		reg, err := NewRegistry(
			[]Profile{prof},
			WithEnvLookup(mapEnvLookup(map[string]string{
				"HARNESS_HELPER_MODE": "setsid_stdout_holder",
				"HARNESS_MARKER_FILE": marker,
			})),
			WithPostExitDrain(150*time.Millisecond),
		)
		if err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		ch, err := reg.Execute(context.Background(), RunRequest{
			ProfileID: prof.ProfileID,
			Prompt:    "spawn setsid",
			Timeout:   5 * time.Second,
		})
		if err != nil {
			t.Fatal(err)
		}
		events := collectEvents(ch)
		elapsed := time.Since(start)
		if raw, err := os.ReadFile(marker); err == nil {
			if pid, convErr := strconv.Atoi(strings.TrimSpace(string(raw))); convErr == nil && pid > 0 {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		}
		if elapsed > 3*time.Second {
			t.Fatalf("Execute hung on setsid stdout holder: elapsed=%s", elapsed)
		}
		if len(events) == 0 || events[len(events)-1].Type != EventTypeError || events[len(events)-1].Code != ErrCodePrematureEOF {
			t.Fatalf("expected ErrCodePrematureEOF after setsid idle drain, got %+v", events)
		}
	})

	// 2b. Slow consumer pausing > PostExitDrain after fast child exit MUST NOT lose output!
	t.Run("slow_consumer_does_not_lose_output_after_leader_exit", func(t *testing.T) {
		prof := helperProfile("slow-consumer", VendorClaude, TransportCLIExec, "slow_consumer_fast_exit")
		reg, err := NewRegistry(
			[]Profile{prof},
			WithEnvLookup(mapEnvLookup(map[string]string{"HARNESS_HELPER_MODE": "slow_consumer_fast_exit"})),
			WithPostExitDrain(100*time.Millisecond),
		)
		if err != nil {
			t.Fatal(err)
		}
		ch, err := reg.Execute(context.Background(), RunRequest{
			ProfileID: prof.ProfileID,
			Prompt:    "emit 50 chunks and exit fast",
		})
		if err != nil {
			t.Fatal(err)
		}
		// Pause 350ms (> 3x PostExitDrain) before starting to drain!
		time.Sleep(350 * time.Millisecond)
		var delta strings.Builder
		var sawCompleted bool
		for ev := range ch {
			if ev.Type == EventTypeDelta {
				delta.WriteString(ev.Text)
			}
			if ev.Type == EventTypeCompleted {
				sawCompleted = true
			}
			if ev.Type == EventTypeError {
				t.Fatalf("unexpected error on slow consumer: %+v", ev)
			}
		}
		if !sawCompleted {
			t.Fatal("expected completed event even after slow consumer pause")
		}
		if !strings.Contains(delta.String(), "chunk-00 ") || !strings.Contains(delta.String(), "chunk-49 ") {
			t.Fatalf("lost buffered output on slow consumer: len=%d", delta.Len())
		}
	})

	// 2c. Child that lingers / keeps writing after emitting terminal result MUST
	// be terminated promptly so the channel closes well before run timeout!
	t.Run("lingering_child_after_terminal_result_closes_promptly", func(t *testing.T) {
		prof := helperProfile("linger-child", VendorClaude, TransportCLIExec, "linger_after_result")
		reg, err := NewRegistry(
			[]Profile{prof},
			WithEnvLookup(mapEnvLookup(map[string]string{"HARNESS_HELPER_MODE": "linger_after_result"})),
			WithGracePeriod(100*time.Millisecond),
		)
		if err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		ch, err := reg.Execute(context.Background(), RunRequest{
			ProfileID: prof.ProfileID,
			Prompt:    "finish and linger",
			Timeout:   30 * time.Second,
		})
		if err != nil {
			t.Fatal(err)
		}
		var delta string
		var terminalCount int
		var sawCompleted bool
		for ev := range ch {
			switch ev.Type {
			case EventTypeDelta:
				delta += ev.Text
			case EventTypeCompleted:
				terminalCount++
				sawCompleted = true
			case EventTypeError:
				terminalCount++
				t.Fatalf("unexpected error: %+v", ev)
			}
		}
		elapsed := time.Since(start)
		if !sawCompleted || terminalCount != 1 || delta != "finished-text" {
			t.Fatalf("unexpected outcome: completed=%v terminals=%d delta=%q", sawCompleted, terminalCount, delta)
		}
		if elapsed > 3*time.Second {
			t.Fatalf("lingering child delayed channel close: elapsed=%s", elapsed)
		}
	})

	// 3. ACP session/load history replay MUST NOT leak into live output.
	t.Run("acp_session_load_suppresses_replay", func(t *testing.T) {
		prof := helperProfile("acp-replay", VendorACPCustom, TransportACPStdio, "acp_load_replay")
		reg, err := NewRegistry(
			[]Profile{prof},
			WithEnvLookup(mapEnvLookup(map[string]string{"HARNESS_HELPER_MODE": "acp_load_replay"})),
		)
		if err != nil {
			t.Fatal(err)
		}
		ch, err := reg.Execute(context.Background(), RunRequest{
			ProfileID:         prof.ProfileID,
			Prompt:            "new question",
			ExternalSessionID: "old-sess-1",
			EphemeralSession:  false,
		})
		if err != nil {
			t.Fatal(err)
		}
		var delta string
		for _, ev := range collectEvents(ch) {
			if ev.Type == EventTypeDelta {
				delta += ev.Text
			}
			if ev.Type == EventTypeError {
				t.Fatalf("unexpected error: %+v", ev)
			}
		}
		if strings.Contains(delta, "REPLAYED_OLD_ANSWER") {
			t.Fatalf("session/load replayed old answer into live stream: %q", delta)
		}
		if delta != "LIVE_NEW_ANSWER" {
			t.Fatalf("delta = %q, want LIVE_NEW_ANSWER", delta)
		}
	})

	// 4. Remote HTTPS http_acp profile MUST refuse loopback Turing MCP bridge credentials.
	t.Run("remote_https_refuses_loopback_mcp_bridge", func(t *testing.T) {
		prof := Profile{
			ProfileID:             "remote-https",
			Vendor:                VendorACPCustom,
			DisplayName:           "Remote ACP",
			Transport:             TransportHTTPACP,
			EndpointURL:           "https://acp.example.com/rpc",
			SupportsTuringMCPOnly: true,
		}
		reg, err := NewRegistry([]Profile{prof})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := reg.Execute(context.Background(), RunRequest{
			ProfileID: prof.ProfileID,
			Prompt:    "hi",
			TuringMCPBridge: &MCPBridgeConfig{
				EndpointURL: "http://127.0.0.1:3002/mcp",
				BearerToken: "must-never-leave-host",
			},
		}); err == nil {
			t.Fatal("expected remote HTTPS ACP endpoint to refuse loopback MCP bridge credentials")
		}
	})

	// 5. Secret straddling the 4096-byte HTTP error body boundary MUST be redacted completely.
	t.Run("http_error_secret_straddling_4096_boundary", func(t *testing.T) {
		longSecret := "boundary_secret_" + strings.Repeat("Z", 184) // 200 bytes
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(strings.Repeat("x", 4000) + longSecret + " tail"))
		}))
		defer srv.Close()

		prof := Profile{
			ProfileID:             "boundary-http",
			Vendor:                VendorACPCustom,
			DisplayName:           "Boundary HTTP",
			Transport:             TransportHTTPACP,
			EndpointURL:           srv.URL,
			EndpointAuthEnvVar:    "BOUNDARY_TOKEN",
			SupportsTuringMCPOnly: true,
		}
		reg, err := NewRegistry([]Profile{prof}, WithEnvLookup(mapEnvLookup(map[string]string{"BOUNDARY_TOKEN": longSecret})))
		if err != nil {
			t.Fatal(err)
		}
		ch, err := reg.Execute(context.Background(), RunRequest{ProfileID: prof.ProfileID, Prompt: "hi"})
		if err != nil {
			t.Fatal(err)
		}
		evs := collectEvents(ch)
		last := evs[len(evs)-1]
		if last.Type != EventTypeError || last.Code != ErrCodeAuthFailed {
			t.Fatalf("expected ErrCodeAuthFailed, got %+v", last)
		}
		if strings.Contains(last.Message, "boundary_secret_") || strings.Contains(last.Message, "ZZZZZZZZ") {
			t.Fatalf("secret fragment leaked across 4096-byte boundary: len=%d", len(last.Message))
		}
	})

	// 6. Copilot multi-message with zero deltas MUST emit BOTH messages.
	t.Run("copilot_two_assistant_messages_without_deltas", func(t *testing.T) {
		prof := helperProfile("cop-multi", VendorCopilot, TransportCLIExec, "copilot_multi_msg")
		reg, err := NewRegistry(
			[]Profile{prof},
			WithEnvLookup(mapEnvLookup(map[string]string{"HARNESS_HELPER_MODE": "copilot_multi_msg"})),
		)
		if err != nil {
			t.Fatal(err)
		}
		ch, err := reg.Execute(context.Background(), RunRequest{
			ProfileID:      prof.ProfileID,
			Prompt:         "hi",
			GovernanceMode: GovernanceHarnessManagedDisclosed,
		})
		if err != nil {
			t.Fatal(err)
		}
		var delta string
		for _, ev := range collectEvents(ch) {
			if ev.Type == EventTypeDelta {
				delta += ev.Text
			}
			if ev.Type == EventTypeError {
				t.Fatalf("unexpected error: %+v", ev)
			}
		}
		if delta != "Checking tool... Final answer!" {
			t.Fatalf("delta = %q, want %q", delta, "Checking tool... Final answer!")
		}
	})

	// 7. Codex non-ephemeral resume WITH a Turing MCP bridge preserves CODEX_HOME
	// while still enforcing --ignore-user-config --ignore-rules and env-var bearer token!
	t.Run("codex_resume_with_mcp_bridge", func(t *testing.T) {
		prof := helperProfile("codex-res", VendorCodex, TransportCLIExec, "codex_resume", "CODEX_HOME")
		reg, err := NewRegistry(
			[]Profile{prof},
			WithEnvLookup(mapEnvLookup(map[string]string{
				"HARNESS_HELPER_MODE": "codex_resume",
				"CODEX_HOME":          "/preserved/codex-home",
			})),
		)
		if err != nil {
			t.Fatal(err)
		}
		ch, err := reg.Execute(context.Background(), RunRequest{
			ProfileID:         prof.ProfileID,
			Prompt:            "continue",
			ExternalSessionID: "codex-prev-42",
			EphemeralSession:  false,
			GovernanceMode:    GovernanceTuringMCPOnly,
			TuringMCPBridge: &MCPBridgeConfig{
				EndpointURL:  "http://127.0.0.1:3002/mcp",
				BearerToken:  "codex-resume-secret",
				ServerName:   "turing",
				AllowedTools: []string{"files.read"},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		var delta string
		for _, ev := range collectEvents(ch) {
			if ev.Type == EventTypeDelta {
				delta += ev.Text
			}
			if ev.Type == EventTypeError {
				t.Fatalf("unexpected error: %+v", ev)
			}
		}
		if delta != "resumed ok" {
			t.Fatalf("delta = %q, want resumed ok", delta)
		}
	})

	// 7b. ACP capability enforcement: missing loadSession or mcpCapabilities.http
	// MUST fail closed per ACP v1 defaults.
	t.Run("acp_strict_capability_defaults", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var msg map[string]any
			_ = json.NewDecoder(r.Body).Decode(&msg)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      msg["id"],
				"result":  map[string]any{"protocolVersion": 1, "agentCapabilities": map[string]any{}},
			})
		}))
		defer srv.Close()

		prof := Profile{
			ProfileID:             "acp-caps",
			Vendor:                VendorACPCustom,
			DisplayName:           "ACP Caps",
			Transport:             TransportHTTPACP,
			EndpointURL:           srv.URL,
			SupportsTuringMCPOnly: true,
		}
		reg, err := NewRegistry([]Profile{prof})
		if err != nil {
			t.Fatal(err)
		}

		// Missing loadSession refuses session/load resume.
		ch1, err := reg.Execute(context.Background(), RunRequest{
			ProfileID:         prof.ProfileID,
			Prompt:            "resume",
			ExternalSessionID: "sess-old",
			EphemeralSession:  false,
		})
		if err != nil {
			t.Fatal(err)
		}
		e1 := collectEvents(ch1)
		if len(e1) == 0 || e1[len(e1)-1].Code != ErrCodeProtocolError {
			t.Fatalf("expected ErrCodeProtocolError when loadSession absent, got %+v", e1)
		}

		// Missing mcpCapabilities.http refuses MCP bridge fail-closed.
		ch2, err := reg.Execute(context.Background(), RunRequest{
			ProfileID: prof.ProfileID,
			Prompt:    "with mcp",
			TuringMCPBridge: &MCPBridgeConfig{
				EndpointURL: "http://127.0.0.1:3002/mcp",
				BearerToken: "tok-12345",
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		e2 := collectEvents(ch2)
		if len(e2) == 0 || e2[len(e2)-1].Code != ErrCodeGovernanceViolation {
			t.Fatalf("expected ErrCodeGovernanceViolation when mcpCapabilities.http absent, got %+v", e2)
		}
	})

	// 8. Ephemeral MCP config file is cleaned up on malformed JSON parse failure too.
	t.Run("config_cleaned_up_on_parse_failure", func(t *testing.T) {
		marker := filepath.Join(t.TempDir(), "parse-fail-cfg")
		prof := helperProfile("parse-fail-clean", VendorClaude, TransportCLIExec, "malformed_json_with_marker")
		reg, err := NewRegistry(
			[]Profile{prof},
			WithEnvLookup(mapEnvLookup(map[string]string{
				"HARNESS_HELPER_MODE": "malformed_json_with_marker",
				"HARNESS_MARKER_FILE": marker,
			})),
		)
		if err != nil {
			t.Fatal(err)
		}
		ch, err := reg.Execute(context.Background(), RunRequest{
			ProfileID: prof.ProfileID,
			Prompt:    "bad",
			TuringMCPBridge: &MCPBridgeConfig{
				EndpointURL: "http://127.0.0.1:3002/mcp",
				BearerToken: "parse-fail-secret",
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		evs := collectEvents(ch)
		if len(evs) == 0 || evs[len(evs)-1].Code != ErrCodeProtocolError {
			t.Fatalf("expected ErrCodeProtocolError, got %+v", evs)
		}
		raw, err := os.ReadFile(marker)
		if err != nil {
			t.Fatal(err)
		}
		cfgPath := strings.TrimSpace(string(raw))
		if _, statErr := os.Stat(cfgPath); !os.IsNotExist(statErr) {
			t.Fatalf("ephemeral config %q leaked after parse failure", cfgPath)
		}
	})
}

func int64Ptr(v int64) *int64 { return &v }
