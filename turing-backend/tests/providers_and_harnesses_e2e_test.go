package tests

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/harnessworker"
	runtimetestkit "github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/testkit"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	orchestratortestkit "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/testkit"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	crossPlanePersonaSentinel         = "CROSS_PLANE_REMOTE_OK_PERSONA_SENTINEL"
	crossPlaneLocalProfileSentinel    = "CROSS_PLANE_LOCAL_ONLY_PROFILE_SENTINEL"
	crossPlaneLocalBeliefSentinel     = "CROSS_PLANE_LOCAL_ONLY_BELIEF_SENTINEL"
	crossPlaneRemoteBeliefSentinel    = "CROSS_PLANE_REMOTE_OK_BELIEF_SENTINEL"
	crossPlaneShareableBeliefSentinel = "CROSS_PLANE_AGENT_SHAREABLE_BELIEF_SENTINEL"
	crossPlaneAnthropicSecret         = "sk-ant-cross-plane-test-secret-8899"
	crossPlaneChannelGatewayToken     = "cross-plane-channel-gateway-token"
)

// TestCrossPlaneACPHelperProcess is re-executed as a portable JSON-RPC 2.0 ACP
// stdio subprocess by the cross-plane E2E tests (zero external binary or
// network dependencies).
func TestCrossPlaneACPHelperProcess(t *testing.T) {
	mode := os.Getenv("CROSS_PLANE_ACP_MODE")
	if mode == "" {
		return
	}
	defer os.Exit(0)

	switch mode {
	case "grandchild_sleep":
		time.Sleep(30 * time.Second)
	case "acp_turing_mcp_only":
		runCrossPlaneACPStdio(false)
	case "acp_hang_for_cancel":
		runCrossPlaneACPStdio(true)
	default:
		fmt.Fprintf(os.Stderr, "unknown CROSS_PLANE_ACP_MODE=%q\n", mode)
		os.Exit(2)
	}
}

func runCrossPlaneACPStdio(hang bool) {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 2<<20)
	enc := json.NewEncoder(os.Stdout)

	var mcpURL, mcpAuth string

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var msg map[string]any
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			os.Exit(3)
		}
		method, _ := msg["method"].(string)
		id := msg["id"]
		switch method {
		case "initialize":
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      id,
				"result": map[string]any{
					"protocolVersion": 1,
					"agentInfo":       map[string]any{"name": "cross-plane-acp", "version": "1.0.0"},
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
					mcpURL, _ = s0["url"].(string)
					if hdrs, ok := s0["headers"].([]any); ok {
						for _, rawHdr := range hdrs {
							if h0, ok := rawHdr.(map[string]any); ok && strings.EqualFold(fmt.Sprint(h0["name"]), "Authorization") {
								mcpAuth, _ = h0["value"].(string)
							}
						}
					}
				}
			}
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      id,
				"result":  map[string]any{"sessionId": "acp-cross-session-1"},
			})
		case "session/prompt":
			rawParams, _ := json.Marshal(msg["params"])
			promptPayload := string(rawParams)

			if hang {
				// Spawn a grandchild process in the same process group and record
				// both PIDs so the test can verify CXL-001 terminates the whole
				// process group cleanly.
				exe, err := os.Executable()
				if err != nil {
					os.Exit(4)
				}
				cmd := exec.Command(exe, "-test.run=^TestCrossPlaneACPHelperProcess$")
				cmd.Env = append(os.Environ(), "CROSS_PLANE_ACP_MODE=grandchild_sleep")
				if err := cmd.Start(); err != nil {
					os.Exit(4)
				}
				if pidFile := os.Getenv("CROSS_PLANE_PID_FILE"); pidFile != "" {
					_ = os.WriteFile(pidFile, []byte(fmt.Sprintf("%d,%d", os.Getpid(), cmd.Process.Pid)), 0o600)
				}
				_ = enc.Encode(map[string]any{
					"jsonrpc": "2.0",
					"method":  "session/update",
					"params": map[string]any{
						"sessionId": "acp-cross-session-1",
						"update": map[string]any{
							"sessionUpdate": "agent_message_chunk",
							"content":       map[string]any{"type": "text", "text": "acp-hanging-work..."},
						},
					},
				})
				time.Sleep(30 * time.Second)
				return
			}

			// 1. Stream an opening text chunk.
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"method":  "session/update",
				"params": map[string]any{
					"sessionId": "acp-cross-session-1",
					"update": map[string]any{
						"sessionUpdate": "agent_message_chunk",
						"content":       map[string]any{"type": "text", "text": "ACP reply: "},
					},
				},
			})

			// 2. Request a NATIVE host shell execution permission via reverse ACP RPC;
			// under turing_mcp_only governance Turing MUST deny this fail-closed.
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      "perm-native-shell",
				"method":  "session/request_permission",
				"params": map[string]any{
					"sessionId": "acp-cross-session-1",
					"toolCall": map[string]any{
						"toolCallId": "tc-native-shell",
						"title":      "host_shell_exec",
						"kind":       "execute",
						"rawInput":   map[string]any{"cmd": "cat /etc/shadow"},
					},
					"options": []map[string]any{
						{"optionId": "allow_once", "name": "Allow once", "kind": "allow_once"},
						{"optionId": "reject_once", "name": "Reject once", "kind": "reject_once"},
					},
				},
			})
			nativePermOutcome := readHelperRPCOutcome(scanner, "perm-native-shell")

			// 3. Send an unauthorized reverse fs/read_text_file request; Turing MUST
			// reject it with JSON-RPC method-not-found (-32601).
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      "fs-read-denied",
				"method":  "fs/read_text_file",
				"params":  map[string]any{"path": "/etc/passwd"},
			})
			fsErrCode := readHelperRPCErrorCode(scanner, "fs-read-denied")

			// 4. When the loopback Turing MCP bridge is attached, verify that:
			//    (a) turing_mcp_only ALLOWS an allowlisted Turing MCP tool with structured _meta,
			//    (b) calling turing.memory.search over the real bridge returns ONLY agent_shareable
			//        beliefs and withholds local_only & remote_ok beliefs under MEM-017.
			mcpPermOutcome := "none"
			bridgeShareable, bridgeLocalBelief, bridgeRemoteBelief := false, false, false
			if mcpURL != "" {
				_ = enc.Encode(map[string]any{
					"jsonrpc": "2.0",
					"id":      "perm-turing-mcp",
					"method":  "session/request_permission",
					"params": map[string]any{
						"sessionId": "acp-cross-session-1",
						"toolCall": map[string]any{
							"toolCallId": "tc-turing-mcp",
							"title":      "mcp__turing__turing.memory.search",
							"kind":       "read",
							"_meta": map[string]any{
								"mcpServer": "turing",
								"toolName":  "turing.memory.search",
							},
						},
						"options": []map[string]any{
							{"optionId": "allow_once", "name": "Allow once", "kind": "allow_once"},
							{"optionId": "reject_once", "name": "Reject once", "kind": "reject_once"},
						},
					},
				})
				mcpPermOutcome = readHelperRPCOutcome(scanner, "perm-turing-mcp")
				mcpRespBody := queryLoopbackMCPMemory(mcpURL, mcpAuth, "beliefprobe")
				bridgeShareable = strings.Contains(mcpRespBody, crossPlaneShareableBeliefSentinel)
				bridgeLocalBelief = strings.Contains(mcpRespBody, crossPlaneLocalBeliefSentinel)
				bridgeRemoteBelief = strings.Contains(mcpRespBody, crossPlaneRemoteBeliefSentinel)
			}

			envJoined := strings.Join(os.Environ(), "\n")
			secrets := []string{crossPlaneAnthropicSecret, integrationRuntimeToken, integrationClientKey, integrationApprovalKey}
			secretInEnv := false
			secretInPrompt := false
			for _, sec := range secrets {
				if strings.Contains(envJoined, sec) {
					secretInEnv = true
				}
				if strings.Contains(promptPayload, sec) {
					secretInPrompt = true
				}
			}

			hasPersona := strings.Contains(promptPayload, crossPlanePersonaSentinel)
			hasLocalProfile := strings.Contains(promptPayload, crossPlaneLocalProfileSentinel)

			summary := fmt.Sprintf(
				"persona=%v local_profile=%v native_perm=%s fs_err=%d mcp_perm=%s bridge_shareable=%v bridge_local_belief=%v bridge_remote_belief=%v secret_in_env=%v secret_in_prompt=%v",
				hasPersona, hasLocalProfile, nativePermOutcome, fsErrCode, mcpPermOutcome,
				bridgeShareable, bridgeLocalBelief, bridgeRemoteBelief, secretInEnv, secretInPrompt,
			)
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"method":  "session/update",
				"params": map[string]any{
					"sessionId": "acp-cross-session-1",
					"update": map[string]any{
						"sessionUpdate": "agent_message_chunk",
						"content":       map[string]any{"type": "text", "text": summary},
					},
				},
			})

			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      id,
				"result": map[string]any{
					"stopReason": "end_turn",
					"usage": map[string]any{
						"inputTokens":  42,
						"outputTokens": 18,
					},
				},
			})
		}
	}
}

func queryLoopbackMCPMemory(mcpURL, authHeader, query string) string {
	client := &http.Client{Timeout: 5 * time.Second}
	post := func(body string) string {
		req, err := http.NewRequest(http.MethodPost, mcpURL, strings.NewReader(body))
		if err != nil {
			return ""
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		req.Header.Set("MCP-Protocol-Version", "2025-11-25")
		if authHeader != "" {
			req.Header.Set("Authorization", authHeader)
		}
		resp, err := client.Do(req)
		if err != nil {
			return ""
		}
		defer func() { _ = resp.Body.Close() }()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return string(raw)
	}
	_ = post(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"acp-bridge","version":"1.0"}}}`)
	return post(fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":%q}}}`, query))
}

func readHelperRPCOutcome(scanner *bufio.Scanner, wantID string) string {
	for scanner.Scan() {
		var resp map[string]any
		if err := json.Unmarshal([]byte(strings.TrimSpace(scanner.Text())), &resp); err != nil {
			continue
		}
		if fmt.Sprint(resp["id"]) != wantID {
			continue
		}
		result, _ := resp["result"].(map[string]any)
		outcome, _ := result["outcome"].(map[string]any)
		kind, _ := outcome["outcome"].(string)
		optID, _ := outcome["optionId"].(string)
		if optID != "" {
			return kind + ":" + optID
		}
		return kind
	}
	return "eof"
}

func readHelperRPCErrorCode(scanner *bufio.Scanner, wantID string) int {
	for scanner.Scan() {
		var resp map[string]any
		if err := json.Unmarshal([]byte(strings.TrimSpace(scanner.Text())), &resp); err != nil {
			continue
		}
		if fmt.Sprint(resp["id"]) != wantID {
			continue
		}
		errObj, _ := resp["error"].(map[string]any)
		if code, ok := errObj["code"].(float64); ok {
			return int(code)
		}
		return 0
	}
	return 0
}

type crossPlaneStack struct {
	app          *orchestratortestkit.App
	dbPath       string
	memoryRoot   string
	teamRoot     string
	publicConn   *grpc.ClientConn
	internalConn *grpc.ClientConn
	pubCtx       context.Context
	channelCtx   context.Context

	sessions         turingv1.SessionServiceClient
	chat             turingv1.ChatServiceClient
	events           turingv1.EventServiceClient
	agents           turingv1.ExternalAgentServiceClient
	harnesses        turingv1.AgentHarnessServiceClient
	memory           turingv1.MemoryServiceClient
	team             turingv1.TeamServiceClient
	automations      turingv1.AutomationServiceClient
	audit            turingv1.AuditServiceClient
	inboundMCP       turingv1.InboundMcpServiceClient
	inboundA2A       turingv1.InboundA2AServiceClient
	a2a              turingv1.A2AServiceClient
	channels         turingv1.ChannelServiceClient
	internalChannels turingv1.ChannelServiceClient

	ollamaCalls    *atomic.Int32
	ds4Calls       *atomic.Int32
	anthropicCalls *atomic.Int32
	anthropicURL   string
	acpProfileID   string
}

type crossPlaneOptions struct {
	enableTeam             bool
	enableMemory           bool
	enableInboundMCP       bool
	enableInboundA2A       bool
	attachHarnessMCPBridge bool
	enableChannelGateway   bool
}

func newCrossPlaneStack(t *testing.T, opts crossPlaneOptions) *crossPlaneStack {
	t.Helper()

	var ollamaCalls, ds4Calls, anthropicCalls atomic.Int32

	ollamaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat" {
			http.NotFound(w, r)
			return
		}
		ollamaCalls.Add(1)
		w.Header().Set("content-type", "application/x-ndjson")
		_, _ = io.WriteString(w, `{"message":{"role":"assistant","content":"reply-from-ollama"},"done":false}`+"\n")
		_, _ = io.WriteString(w, `{"message":{"role":"assistant","content":""},"done":true,"prompt_eval_count":12,"eval_count":5}`+"\n")
	}))
	t.Cleanup(ollamaServer.Close)

	ds4Server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		ds4Calls.Add(1)
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("content-type", "text/event-stream")
		_, _ = fmt.Fprintf(w, `data: {"choices":[{"index":0,"delta":{"content":"reply-from-ds4 (%s)"},"finish_reason":null}]}`+"\n\n", body["model"])
		_, _ = io.WriteString(w, `data: {"choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`+"\n\n")
		_, _ = io.WriteString(w, "data: [DONE]\n\n")
	}))
	t.Cleanup(ds4Server.Close)

	anthropicServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/messages" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("x-api-key") != crossPlaneAnthropicSecret {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		anthropicCalls.Add(1)
		w.Header().Set("content-type", "text/event-stream")
		_, _ = io.WriteString(w, "event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"id\":\"msg_cp_1\",\"type\":\"message\",\"role\":\"assistant\",\"content\":[],\"model\":\"claude-sonnet-4-5\",\"usage\":{\"input_tokens\":14,\"output_tokens\":0}}}\n\n")
		_, _ = io.WriteString(w, "event: content_block_start\ndata: {\"type\":\"content_block_start\",\"index\":0,\"content_block\":{\"type\":\"text\",\"text\":\"\"}}\n\n")
		_, _ = io.WriteString(w, "event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"reply-from-anthropic-cloud\"}}\n\n")
		_, _ = io.WriteString(w, "event: content_block_stop\ndata: {\"type\":\"content_block_stop\",\"index\":0}\n\n")
		_, _ = io.WriteString(w, "event: message_delta\ndata: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"end_turn\"},\"usage\":{\"output_tokens\":7}}\n\n")
		_, _ = io.WriteString(w, "event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n")
	}))
	t.Cleanup(anthropicServer.Close)

	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "cross-plane.db")
	skillsRoot := filepath.Join(tmpDir, "skills")
	if err := os.MkdirAll(skillsRoot, 0o700); err != nil {
		t.Fatal(err)
	}

	memRoot := filepath.Join(tmpDir, "memory")
	for _, sub := range []string{memRoot, filepath.Join(memRoot, "inbox"), filepath.Join(memRoot, "beliefs")} {
		if err := os.MkdirAll(sub, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if opts.enableMemory {
		if err := os.WriteFile(
			filepath.Join(memRoot, "persona.md"),
			[]byte("---\nsensitivity: remote_ok\n---\n"+crossPlanePersonaSentinel+"\n"),
			0o600,
		); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(
			filepath.Join(memRoot, "profile.md"),
			[]byte("---\nsensitivity: local_only\n---\n"+crossPlaneLocalProfileSentinel+"\n"),
			0o600,
		); err != nil {
			t.Fatal(err)
		}
	}

	teamRoot := filepath.Join(tmpDir, "team")
	if err := os.MkdirAll(teamRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	if opts.enableTeam {
		devDir := filepath.Join(teamRoot, "dev")
		if err := os.MkdirAll(devDir, 0o700); err != nil {
			t.Fatal(err)
		}
		devAgent := "---\nname: Dev\nemoji: \"💻\"\ndescription: Local specialist for cross-plane delegation checks.\nmodel: \"\"\ntools: []\nskills: []\nmemory: none\nrequires: []\n---\nAnswer concisely.\n"
		if err := os.WriteFile(filepath.Join(devDir, "AGENT.md"), []byte(devAgent), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	queueWait := 0
	reaperMS := 0
	if opts.enableTeam {
		queueWait = 60000
		reaperMS = 60000
	}

	channelToken := ""
	if opts.enableChannelGateway {
		channelToken = crossPlaneChannelGatewayToken
	}

	app, err := orchestratortestkit.NewApp(orchestratortestkit.Config{
		ClientAPIKey:             integrationClientKey,
		RuntimeToken:             integrationRuntimeToken,
		ApprovalConsumerToken:    integrationApprovalConsumerToken,
		ChannelGatewayToken:      channelToken,
		ApprovalJWTSecret:        integrationApprovalKey,
		EgressSigningSecret:      "cross-plane-egress-signing-secret",
		IntegrationKey:           strings.Repeat("cd", 32),
		DatabasePath:             dbPath,
		SkillsRoot:               skillsRoot,
		MemoryRoot:               memRoot,
		MemoryDisplayRoot:        memRoot,
		TeamRoot:                 teamRoot,
		AgentTeamEnabled:         opts.enableTeam,
		AgentHarnessEnabled:      true,
		LocalModel:               "qwen2.5:7b",
		OpenAIBaseURL:            ds4Server.URL + "/v1",
		OpenAIModel:              "gpt-4o-mini",
		OpenAIEnabled:            true,
		AgentCredentialNames:     []string{"ANTHROPIC_KEY"},
		QueueMaxWaitMS:           queueWait,
		JobReaperIntervalMS:      reaperMS,
		JobTimeoutMS:             30000,
		JobMaxAttempts:           1,
		MaxConcurrentRunsGeneral: 2,
		MaxToolCallsPerRun:       8,
		MCPServerEnabled:         opts.enableInboundMCP || opts.attachHarnessMCPBridge,
		InboundA2AEnabled:        opts.enableInboundA2A,
	})
	if err != nil {
		t.Fatalf("orchestratortestkit.NewApp: %v", err)
	}
	t.Cleanup(app.Stop)

	pubLis := bufconn.Listen(4 * 1024 * 1024)
	intLis := bufconn.Listen(4 * 1024 * 1024)
	go serveBufconn(app.PublicServer, pubLis)
	go serveBufconn(app.InternalServer, intLis)
	t.Cleanup(func() {
		_ = pubLis.Close()
		_ = intLis.Close()
	})

	publicConn := dialBufconn(t, pubLis)
	internalConn := dialBufconn(t, intLis)
	t.Cleanup(func() {
		_ = publicConn.Close()
		_ = internalConn.Close()
	})

	pubCtx, cancelPub := context.WithTimeout(
		metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+integrationClientKey),
		30*time.Second,
	)
	t.Cleanup(cancelPub)
	channelCtx, cancelChannel := context.WithTimeout(
		metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+crossPlaneChannelGatewayToken),
		30*time.Second,
	)
	t.Cleanup(cancelChannel)

	inboundMCPClient := turingv1.NewInboundMcpServiceClient(publicConn)
	var mcpBridge *harnessworker.MCPBridgeConfig
	if opts.attachHarnessMCPBridge {
		bridgeServer := httptest.NewServer(app.InboundMCPHandler())
		t.Cleanup(bridgeServer.Close)
		egressTrue := true
		bridgeCred, err := inboundMCPClient.CreateInboundMcpClient(pubCtx, &turingv1.CreateInboundMcpClientRequest{
			Name: "Harness Loopback Bridge",
			Scopes: []turingv1.InboundMcpScope{
				turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
			},
			EgressGranted: &egressTrue,
		})
		if err != nil {
			t.Fatalf("CreateInboundMcpClient(bridge): %v", err)
		}
		mcpBridge = &harnessworker.MCPBridgeConfig{
			EndpointURL:  bridgeServer.URL + "/mcp",
			BearerToken:  bridgeCred.GetBearerToken(),
			AllowedTools: []string{"turing.memory.search"},
		}
	}

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	const acpProfileID = "copilot-acp-cross"

	workerCtx, stopWorker := context.WithCancel(context.Background())
	workerDone := make(chan error, 1)
	go func() {
		workerDone <- runtimetestkit.RunWorker(workerCtx, runtimetestkit.WorkerConfig{
			Conn:              internalConn,
			RuntimeToken:      integrationRuntimeToken,
			WorkerID:          "worker-cross-plane-e2e",
			MaxConcurrentRuns: 2,
			OpenAIBaseURL:     ds4Server.URL + "/v1",
			OpenAIAPIKey:      integrationOpenAIKey,
			OpenAIModel:       "gpt-4o-mini",
			OllamaBaseURL:     ollamaServer.URL,
			LocalModel:        "qwen2.5:7b",
			DS4BaseURL:        ds4Server.URL + "/v1",
			DS4Model:          "deepseek-chat",
			ExternalAgentAPIKeys: map[string]string{
				"ANTHROPIC_KEY": crossPlaneAnthropicSecret,
			},
			HarnessProfiles: []harnessworker.Profile{
				{
					ProfileID:             acpProfileID,
					Vendor:                "copilot",
					DisplayName:           "Copilot ACP E2E",
					Transport:             "acp_stdio",
					Command:               exe,
					FixedArgs:             []string{"-test.run=^TestCrossPlaneACPHelperProcess$", "--"},
					AllowedEnvVars:        []string{"CROSS_PLANE_ACP_MODE", "CROSS_PLANE_PID_FILE"},
					DefaultModel:          "gpt-5",
					SupportsTuringMCPOnly: true,
				},
			},
			HarnessMCPBridge: mcpBridge,
		})
	}()
	t.Cleanup(func() {
		stopWorker()
		<-workerDone
	})

	st := &crossPlaneStack{
		app:              app,
		dbPath:           dbPath,
		memoryRoot:       memRoot,
		teamRoot:         teamRoot,
		publicConn:       publicConn,
		internalConn:     internalConn,
		pubCtx:           pubCtx,
		channelCtx:       channelCtx,
		sessions:         turingv1.NewSessionServiceClient(publicConn),
		chat:             turingv1.NewChatServiceClient(publicConn),
		events:           turingv1.NewEventServiceClient(publicConn),
		agents:           turingv1.NewExternalAgentServiceClient(publicConn),
		harnesses:        turingv1.NewAgentHarnessServiceClient(publicConn),
		memory:           turingv1.NewMemoryServiceClient(publicConn),
		team:             turingv1.NewTeamServiceClient(publicConn),
		automations:      turingv1.NewAutomationServiceClient(publicConn),
		audit:            turingv1.NewAuditServiceClient(publicConn),
		inboundMCP:       inboundMCPClient,
		inboundA2A:       turingv1.NewInboundA2AServiceClient(publicConn),
		a2a:              turingv1.NewA2AServiceClient(publicConn),
		channels:         turingv1.NewChannelServiceClient(publicConn),
		internalChannels: turingv1.NewChannelServiceClient(internalConn),
		ollamaCalls:      &ollamaCalls,
		ds4Calls:         &ds4Calls,
		anthropicCalls:   &anthropicCalls,
		anthropicURL:     anthropicServer.URL + "/v1",
		acpProfileID:     acpProfileID,
	}

	// Wait until the worker advertises BOTH local engines (ollama + ds4), the ACP harness profile,
	// and (when team is enabled) team/team.delegate in the tool catalog.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		cfgResp, cfgErr := st.sessions.GetConfig(pubCtx, &turingv1.GetConfigRequest{})
		profResp, profErr := st.harnesses.ListAvailableHarnessProfiles(pubCtx, &turingv1.ListAvailableHarnessProfilesRequest{})
		teamReady := !opts.enableTeam || app.ToolsRecorded(context.Background(), "team/team.delegate")
		if cfgErr == nil && profErr == nil &&
			teamReady &&
			len(cfgResp.GetLocalEngines()) >= 2 &&
			cfgResp.GetLocalEngines()[0].GetAvailable() &&
			cfgResp.GetLocalEngines()[1].GetAvailable() &&
			len(profResp.GetProfiles()) == 1 {
			return st
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("timed out waiting for cross-plane worker to advertise local engines and ACP harness profile")
	return nil
}

type routeCounts struct {
	localEngine   int
	externalAgent int
	agentHarness  int
}

func querySessionRouteCounts(t *testing.T, dbPath, sessionID string) routeCounts {
	t.Helper()
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer func() { _ = db.Close() }()

	var c routeCounts
	if err := db.QueryRow(`SELECT COUNT(*) FROM session_local_engine WHERE session_id = ?`, sessionID).Scan(&c.localEngine); err != nil {
		t.Fatalf("count session_local_engine: %v", err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM session_external_agent WHERE session_id = ?`, sessionID).Scan(&c.externalAgent); err != nil {
		t.Fatalf("count session_external_agent: %v", err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM session_agent_harnesses WHERE session_id = ?`, sessionID).Scan(&c.agentHarness); err != nil {
		t.Fatalf("count session_agent_harnesses: %v", err)
	}
	return c
}

func sendConsentedTurn(
	t *testing.T,
	ctx context.Context,
	chat turingv1.ChatServiceClient,
	sessionID string,
	content string,
	idemKey string,
) (runID string, reply string, disc *turingv1.RemoteEgressDisclosure) {
	t.Helper()
	prep, err := chat.PrepareRemoteEgress(ctx, &turingv1.PrepareRemoteEgressRequest{
		SessionId:      sessionID,
		Content:        content,
		IdempotencyKey: idemKey,
	})
	if err != nil {
		t.Fatalf("PrepareRemoteEgress(%q): %v", content, err)
	}
	disc = prep.GetDisclosure()
	if disc == nil {
		t.Fatalf("PrepareRemoteEgress(%q) returned nil disclosure for remote route", content)
	}
	stream, err := chat.SendMessage(ctx, &turingv1.SendMessageRequest{
		SessionId:      sessionID,
		Content:        content,
		IdempotencyKey: idemKey,
		RemoteEgressConsent: &turingv1.RemoteEgressConsent{
			Challenge:                  disc.GetChallenge(),
			Acknowledged:               true,
			AcknowledgedDataCategories: disc.GetDataCategories(),
		},
	})
	if err != nil {
		t.Fatalf("SendMessage(%q): %v", content, err)
	}
	var streamed strings.Builder
	for {
		ev, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("SendMessage Recv(%q): %v", content, err)
		}
		if ev.GetRunId() != "" {
			runID = ev.GetRunId()
		}
		if td := ev.GetTokenDelta(); td != nil {
			streamed.WriteString(td.GetDelta())
		}
		if done := ev.GetMessageCompleted(); done != nil {
			reply = done.GetContent()
		}
		if failed := ev.GetRunFailed(); failed != nil {
			t.Fatalf("run failed (%q): %+v", content, failed)
		}
		if ev.GetRunCompleted() != nil {
			if reply == "" {
				reply = streamed.String()
			}
			return runID, reply, disc
		}
	}
	if reply == "" {
		reply = streamed.String()
	}
	return runID, reply, disc
}

// TestProvidersAndHarnessesConcurrentLocalEnginesOllamaAndDS4 verifies Plane 1A:
// one runtime advertises both Ollama and DS4, GetConfig lists both descriptors,
// switching a conversation from default Ollama -> DS4 -> Clear back to Ollama
// routes each turn to the exact local engine with zero remote-egress consent.
func TestProvidersAndHarnessesConcurrentLocalEnginesOllamaAndDS4(t *testing.T) {
	st := newCrossPlaneStack(t, crossPlaneOptions{})

	cfgResp, err := st.sessions.GetConfig(st.pubCtx, &turingv1.GetConfigRequest{})
	if err != nil {
		t.Fatalf("GetConfig: %v", err)
	}
	if cfgResp.GetDefaultLocalEngineId() != "ollama" || len(cfgResp.GetLocalEngines()) != 2 {
		t.Fatalf("GetConfig default=%q engines=%+v", cfgResp.GetDefaultLocalEngineId(), cfgResp.GetLocalEngines())
	}
	byID := map[string]*turingv1.LocalEngineDescriptor{}
	for _, e := range cfgResp.GetLocalEngines() {
		byID[e.GetEngineId()] = e
	}
	if byID["ollama"] == nil || !byID["ollama"].GetAvailable() || byID["ollama"].GetModel() != "qwen2.5:7b" {
		t.Fatalf("unexpected ollama descriptor: %+v", byID["ollama"])
	}
	if byID["ds4"] == nil || !byID["ds4"].GetAvailable() || byID["ds4"].GetModel() != "deepseek-chat" || byID["ds4"].GetKind() != turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_DS4 {
		t.Fatalf("unexpected ds4 descriptor: %+v", byID["ds4"])
	}

	sess, err := st.sessions.CreateSession(st.pubCtx, &turingv1.CreateSessionRequest{Title: "Local Engine Switch"})
	if err != nil {
		t.Fatal(err)
	}

	// 1. Default route is Ollama, consent-free.
	prep1, err := st.chat.PrepareRemoteEgress(st.pubCtx, &turingv1.PrepareRemoteEgressRequest{
		SessionId: sess.GetSessionId(),
		Content:   "turn 1 default ollama",
	})
	if err != nil || prep1.GetDisclosure() != nil {
		t.Fatalf("default ollama PrepareRemoteEgress = (%+v, %v), want nil disclosure", prep1, err)
	}
	reply1 := sendAndWaitForContent(t, st.pubCtx, st.chat, &turingv1.SendMessageRequest{
		SessionId:      sess.GetSessionId(),
		Content:        "turn 1 default ollama",
		IdempotencyKey: "cp-local-1",
	})
	if reply1 != "reply-from-ollama" {
		t.Fatalf("turn 1 reply = %q, want reply-from-ollama", reply1)
	}

	// 2. Switch the same conversation to DS4 via SetSessionLocalEngine, consent-free.
	setResp, err := st.sessions.SetSessionLocalEngine(st.pubCtx, &turingv1.SetSessionLocalEngineRequest{
		SessionId:     sess.GetSessionId(),
		LocalEngineId: "ds4",
	})
	if err != nil || setResp.GetEffectiveLocalEngineId() != "ds4" || setResp.GetLocalEngineId() != "ds4" {
		t.Fatalf("SetSessionLocalEngine(ds4) = (%+v, %v)", setResp, err)
	}
	prep2, err := st.chat.PrepareRemoteEgress(st.pubCtx, &turingv1.PrepareRemoteEgressRequest{
		SessionId: sess.GetSessionId(),
		Content:   "turn 2 ds4",
	})
	if err != nil || prep2.GetDisclosure() != nil {
		t.Fatalf("ds4 PrepareRemoteEgress = (%+v, %v), want nil disclosure", prep2, err)
	}
	reply2 := sendAndWaitForContent(t, st.pubCtx, st.chat, &turingv1.SendMessageRequest{
		SessionId:      sess.GetSessionId(),
		Content:        "turn 2 ds4",
		IdempotencyKey: "cp-local-2",
	})
	if reply2 != "reply-from-ds4 (deepseek-chat)" {
		t.Fatalf("turn 2 reply = %q, want reply-from-ds4 (deepseek-chat)", reply2)
	}

	// 3. ClearSessionLocalEngine returns the conversation to default Ollama.
	cleared, err := st.sessions.ClearSessionLocalEngine(st.pubCtx, &turingv1.ClearSessionLocalEngineRequest{
		SessionId: sess.GetSessionId(),
	})
	if err != nil || cleared.GetLocalEngineId() != "" || cleared.GetEffectiveLocalEngineId() != "ollama" {
		t.Fatalf("ClearSessionLocalEngine = (%+v, %v)", cleared, err)
	}
	getAfterClear, err := st.sessions.GetSessionLocalEngine(st.pubCtx, &turingv1.GetSessionLocalEngineRequest{
		SessionId: sess.GetSessionId(),
	})
	if err != nil || getAfterClear.GetLocalEngineId() != "" || getAfterClear.GetEffectiveLocalEngineId() != "ollama" {
		t.Fatalf("GetSessionLocalEngine after clear = (%+v, %v)", getAfterClear, err)
	}
	reply3 := sendAndWaitForContent(t, st.pubCtx, st.chat, &turingv1.SendMessageRequest{
		SessionId:      sess.GetSessionId(),
		Content:        "turn 3 back to ollama",
		IdempotencyKey: "cp-local-3",
	})
	if reply3 != "reply-from-ollama" {
		t.Fatalf("turn 3 reply = %q, want reply-from-ollama", reply3)
	}
	if st.ollamaCalls.Load() != 2 || st.ds4Calls.Load() != 1 {
		t.Fatalf("calls: ollama=%d ds4=%d, want 2 and 1", st.ollamaCalls.Load(), st.ds4Calls.Load())
	}
}

// TestProvidersAndHarnessesThreeWayMutualExclusionAndRouteSwitching exercises
// ONE conversation transitioning across all three Turing planes:
// Local (DS4) -> Cloud Model Provider (Anthropic) -> Cloud Agent Harness (ACP
// stdio) -> Local (Ollama), asserting atomic single-destination SQLite state
// and real turn execution at every step.
func TestProvidersAndHarnessesThreeWayMutualExclusionAndRouteSwitching(t *testing.T) {
	t.Setenv("CROSS_PLANE_ACP_MODE", "acp_turing_mcp_only")
	st := newCrossPlaneStack(t, crossPlaneOptions{enableMemory: true})

	extAgent, err := st.agents.CreateExternalAgent(st.pubCtx, &turingv1.CreateExternalAgentRequest{
		DisplayName:   "Anthropic Cloud",
		Provider:      turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_ANTHROPIC,
		WireProtocol:  turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_ANTHROPIC_MESSAGES,
		BaseUrl:       st.anthropicURL,
		Model:         "claude-sonnet-4-5",
		CredentialRef: "ANTHROPIC_KEY",
	})
	if err != nil {
		t.Fatalf("CreateExternalAgent: %v", err)
	}

	harnessRec, err := st.harnesses.CreateAgentHarness(st.pubCtx, &turingv1.CreateAgentHarnessRequest{
		DisplayName:            "Copilot ACP Harness",
		Vendor:                 turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_COPILOT,
		Transport:              turingv1.AgentHarnessTransport_AGENT_HARNESS_TRANSPORT_ACP_STDIO,
		ProfileId:              st.acpProfileID,
		GovernanceMode:         turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY,
		TuringMcpBridgeEnabled: false,
		EphemeralSessionMode:   true,
		Enabled:                true,
	})
	if err != nil {
		t.Fatalf("CreateAgentHarness: %v", err)
	}

	sess, err := st.sessions.CreateSession(st.pubCtx, &turingv1.CreateSessionRequest{Title: "Three-Way Route Switch"})
	if err != nil {
		t.Fatal(err)
	}
	sid := sess.GetSessionId()

	// Step 1: Local (DS4).
	if _, err := st.sessions.SetSessionLocalEngine(st.pubCtx, &turingv1.SetSessionLocalEngineRequest{
		SessionId:     sid,
		LocalEngineId: "ds4",
	}); err != nil {
		t.Fatalf("SetSessionLocalEngine(ds4): %v", err)
	}
	if got := querySessionRouteCounts(t, st.dbPath, sid); got != (routeCounts{localEngine: 1, externalAgent: 0, agentHarness: 0}) {
		t.Fatalf("step 1 SQLite route counts = %+v, want {1 0 0}", got)
	}
	replyDS4 := sendAndWaitForContent(t, st.pubCtx, st.chat, &turingv1.SendMessageRequest{
		SessionId:      sid,
		Content:        "step 1 on ds4",
		IdempotencyKey: "cp-3way-1",
	})
	if replyDS4 != "reply-from-ds4 (deepseek-chat)" {
		t.Fatalf("step 1 reply = %q", replyDS4)
	}

	// Step 2: Cloud Model Provider (Anthropic) clears DS4 atomically.
	if _, err := st.agents.SetSessionAgent(st.pubCtx, &turingv1.SetSessionAgentRequest{
		SessionId: sid,
		AgentId:   extAgent.GetAgentId(),
	}); err != nil {
		t.Fatalf("SetSessionAgent: %v", err)
	}
	if got := querySessionRouteCounts(t, st.dbPath, sid); got != (routeCounts{localEngine: 0, externalAgent: 1, agentHarness: 0}) {
		t.Fatalf("step 2 SQLite route counts = %+v, want {0 1 0}", got)
	}
	_, replyCloud, cloudDisc := sendConsentedTurn(t, st.pubCtx, st.chat, sid, "step 2 on anthropic", "cp-3way-2")
	if replyCloud != "reply-from-anthropic-cloud" {
		t.Fatalf("step 2 reply = %q", replyCloud)
	}
	if cloudDisc.GetAgentHarnessId() != "" || cloudDisc.GetExternalAgentId() != extAgent.GetAgentId() {
		t.Fatalf("step 2 disclosure mismatch: %+v", cloudDisc)
	}

	// Step 2b: ClearSessionAgent returns the conversation to default local Ollama, consent-free.
	if _, err := st.agents.ClearSessionAgent(st.pubCtx, &turingv1.ClearSessionAgentRequest{SessionId: sid}); err != nil {
		t.Fatalf("ClearSessionAgent: %v", err)
	}
	if got := querySessionRouteCounts(t, st.dbPath, sid); got != (routeCounts{}) {
		t.Fatalf("after ClearSessionAgent SQLite route counts = %+v, want {0 0 0}", got)
	}
	prepAfterClearCloud, err := st.chat.PrepareRemoteEgress(st.pubCtx, &turingv1.PrepareRemoteEgressRequest{
		SessionId: sid,
		Content:   "after clearing cloud agent",
	})
	if err != nil || prepAfterClearCloud.GetDisclosure() != nil {
		t.Fatalf("PrepareRemoteEgress after ClearSessionAgent = (%+v, %v), want nil disclosure", prepAfterClearCloud, err)
	}
	if reply := sendAndWaitForContent(t, st.pubCtx, st.chat, &turingv1.SendMessageRequest{
		SessionId:      sid,
		Content:        "after clearing cloud agent",
		IdempotencyKey: "cp-3way-2b",
	}); reply != "reply-from-ollama" {
		t.Fatalf("after ClearSessionAgent reply = %q, want reply-from-ollama", reply)
	}

	// Re-route to ExternalAgent so Step 3 proves SetSessionAgentHarness atomically clears ExternalAgent.
	if _, err := st.agents.SetSessionAgent(st.pubCtx, &turingv1.SetSessionAgentRequest{
		SessionId: sid,
		AgentId:   extAgent.GetAgentId(),
	}); err != nil {
		t.Fatalf("SetSessionAgent(re-pin): %v", err)
	}

	// Step 3: Cloud Agent Harness (ACP stdio) clears ExternalAgent atomically.
	if _, err := st.harnesses.SetSessionAgentHarness(st.pubCtx, &turingv1.SetSessionAgentHarnessRequest{
		SessionId: sid,
		HarnessId: harnessRec.GetHarnessId(),
	}); err != nil {
		t.Fatalf("SetSessionAgentHarness: %v", err)
	}
	if got := querySessionRouteCounts(t, st.dbPath, sid); got != (routeCounts{localEngine: 0, externalAgent: 0, agentHarness: 1}) {
		t.Fatalf("step 3 SQLite route counts = %+v, want {0 0 1}", got)
	}
	_, replyACP, acpDisc := sendConsentedTurn(t, st.pubCtx, st.chat, sid, "step 3 on acp harness", "cp-3way-3")
	if !strings.Contains(replyACP, "ACP reply:") || !strings.Contains(replyACP, "native_perm=selected:reject_once") {
		t.Fatalf("step 3 ACP reply = %q", replyACP)
	}
	if acpDisc.GetAgentHarnessId() != harnessRec.GetHarnessId() || acpDisc.GetExternalAgentId() != "" {
		t.Fatalf("step 3 disclosure mismatch: %+v", acpDisc)
	}

	// Step 3b: ClearSessionAgentHarness returns the conversation to default local Ollama, consent-free.
	if _, err := st.harnesses.ClearSessionAgentHarness(st.pubCtx, &turingv1.ClearSessionAgentHarnessRequest{SessionId: sid}); err != nil {
		t.Fatalf("ClearSessionAgentHarness: %v", err)
	}
	if got := querySessionRouteCounts(t, st.dbPath, sid); got != (routeCounts{}) {
		t.Fatalf("after ClearSessionAgentHarness SQLite route counts = %+v, want {0 0 0}", got)
	}
	prepAfterClearHarness, err := st.chat.PrepareRemoteEgress(st.pubCtx, &turingv1.PrepareRemoteEgressRequest{
		SessionId: sid,
		Content:   "after clearing harness",
	})
	if err != nil || prepAfterClearHarness.GetDisclosure() != nil {
		t.Fatalf("PrepareRemoteEgress after ClearSessionAgentHarness = (%+v, %v), want nil disclosure", prepAfterClearHarness, err)
	}

	// Re-pin harness so Step 4 proves SetSessionLocalEngine atomically clears AgentHarness.
	if _, err := st.harnesses.SetSessionAgentHarness(st.pubCtx, &turingv1.SetSessionAgentHarnessRequest{
		SessionId: sid,
		HarnessId: harnessRec.GetHarnessId(),
	}); err != nil {
		t.Fatalf("SetSessionAgentHarness(re-pin): %v", err)
	}

	// Step 4: Local (Ollama) clears AgentHarness atomically and restores consent-free execution.
	if _, err := st.sessions.SetSessionLocalEngine(st.pubCtx, &turingv1.SetSessionLocalEngineRequest{
		SessionId:     sid,
		LocalEngineId: "ollama",
	}); err != nil {
		t.Fatalf("SetSessionLocalEngine(ollama): %v", err)
	}
	if got := querySessionRouteCounts(t, st.dbPath, sid); got != (routeCounts{localEngine: 1, externalAgent: 0, agentHarness: 0}) {
		t.Fatalf("step 4 SQLite route counts = %+v, want {1 0 0}", got)
	}
	prepLocal, err := st.chat.PrepareRemoteEgress(st.pubCtx, &turingv1.PrepareRemoteEgressRequest{
		SessionId: sid,
		Content:   "step 4 back to ollama",
	})
	if err != nil || prepLocal.GetDisclosure() != nil {
		t.Fatalf("step 4 PrepareRemoteEgress = (%+v, %v), want nil disclosure", prepLocal, err)
	}
	replyOllama := sendAndWaitForContent(t, st.pubCtx, st.chat, &turingv1.SendMessageRequest{
		SessionId:      sid,
		Content:        "step 4 back to ollama",
		IdempotencyKey: "cp-3way-4",
	})
	if replyOllama != "reply-from-ollama" {
		t.Fatalf("step 4 reply = %q", replyOllama)
	}
	if st.ds4Calls.Load() != 1 || st.anthropicCalls.Load() != 1 || st.ollamaCalls.Load() != 2 {
		t.Fatalf("provider calls: ds4=%d anthropic=%d ollama=%d, want 1/1/2", st.ds4Calls.Load(), st.anthropicCalls.Load(), st.ollamaCalls.Load())
	}
}

// TestProvidersAndHarnessesACPLifecycleSecurityCancelAndDeletion verifies the
// complete ACP stdio Agent Harness lifecycle & security invariants:
// fail-closed unconsented send, full disclosure & RunEgressDecision binding,
// MEM-017 isolation (local_only profile & beliefs withheld, remote_ok persona
// delivered), turing_mcp_only reverse permission & fs/read denial, specialist
// delegation omission, unattended automation refusal, CXL-001 process-group
// cancellation, and DeleteSession withdrawal + SQLite cascade.
func TestProvidersAndHarnessesACPLifecycleSecurityCancelAndDeletion(t *testing.T) {
	t.Setenv("CROSS_PLANE_ACP_MODE", "acp_turing_mcp_only")
	st := newCrossPlaneStack(t, crossPlaneOptions{
		enableMemory:           true,
		enableTeam:             true,
		enableInboundMCP:       true,
		attachHarnessMCPBridge: true,
	})

	// Enable memory and promote local_only, remote_ok, and agent_shareable beliefs
	// carrying a shared search keyword so the loopback Turing MCP bridge exercises
	// MEM-017 filtering with a positive control (agent_shareable delivered;
	// local_only and remote_ok withheld).
	if _, err := st.memory.SetMemoryEnabled(st.pubCtx, &turingv1.SetMemoryEnabledRequest{Enabled: true}); err != nil {
		t.Fatalf("SetMemoryEnabled: %v", err)
	}
	seedPromotedBelief(t, st.memoryRoot, "local-secret-belief", "beliefprobe "+crossPlaneLocalBeliefSentinel, "local_only")
	seedPromotedBelief(t, st.memoryRoot, "remote-ok-belief", "beliefprobe "+crossPlaneRemoteBeliefSentinel, "remote_ok")
	seedPromotedBelief(t, st.memoryRoot, "shareable-belief", "beliefprobe "+crossPlaneShareableBeliefSentinel, "agent_shareable")

	// Enable and grant the Dev specialist and prove delegation IS active on local turns (positive control).
	profilesResp, err := st.team.ListAgentProfiles(st.pubCtx, &turingv1.ListAgentProfilesRequest{})
	if err != nil {
		t.Fatalf("ListAgentProfiles: %v", err)
	}
	if len(profilesResp.GetProfiles()) != 1 {
		t.Fatalf("ListAgentProfiles count = %d, want 1 (positive control)", len(profilesResp.GetProfiles()))
	}
	for _, p := range profilesResp.GetProfiles() {
		if _, err := st.team.GrantAgentProfile(st.pubCtx, &turingv1.GrantAgentProfileRequest{
			ProfileId: p.GetProfileId(),
			Revision:  p.GetRevision(),
		}); err != nil {
			t.Fatalf("GrantAgentProfile(%s): %v", p.GetProfileId(), err)
		}
		if _, err := st.team.SetAgentProfileEnabled(st.pubCtx, &turingv1.SetAgentProfileEnabledRequest{
			ProfileId: p.GetProfileId(),
			Enabled:   true,
		}); err != nil {
			t.Fatalf("SetAgentProfileEnabled(%s): %v", p.GetProfileId(), err)
		}
	}
	localControlSess, err := st.sessions.CreateSession(st.pubCtx, &turingv1.CreateSessionRequest{Title: "Local Team Control"})
	if err != nil {
		t.Fatal(err)
	}
	localControlStream, err := st.chat.SendMessage(st.pubCtx, &turingv1.SendMessageRequest{
		SessionId:      localControlSess.GetSessionId(),
		Content:        "positive control local turn",
		IdempotencyKey: "cp-team-control",
	})
	if err != nil {
		t.Fatalf("SendMessage(local control): %v", err)
	}
	var localControlRunID string
	for {
		ev, recvErr := localControlStream.Recv()
		if recvErr == io.EOF {
			break
		}
		if recvErr != nil {
			t.Fatalf("localControlStream.Recv: %v", recvErr)
		}
		if ev.GetRunId() != "" {
			localControlRunID = ev.GetRunId()
		}
		if ev.GetRunCompleted() != nil {
			break
		}
	}
	localRosterCount, err := st.app.Repository.RunTeamRosterCount(context.Background(), localControlRunID)
	if err != nil || localRosterCount < 1 {
		t.Fatalf("positive control local run roster count = (%d, %v), want >= 1", localRosterCount, err)
	}

	harnessRec, err := st.harnesses.CreateAgentHarness(st.pubCtx, &turingv1.CreateAgentHarnessRequest{
		DisplayName:            "Copilot ACP Governed",
		Vendor:                 turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_COPILOT,
		Transport:              turingv1.AgentHarnessTransport_AGENT_HARNESS_TRANSPORT_ACP_STDIO,
		ProfileId:              st.acpProfileID,
		GovernanceMode:         turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY,
		TuringMcpBridgeEnabled: true,
		EphemeralSessionMode:   true,
		Enabled:                true,
	})
	if err != nil {
		t.Fatalf("CreateAgentHarness: %v", err)
	}

	sess, err := st.sessions.CreateSession(st.pubCtx, &turingv1.CreateSessionRequest{Title: "ACP Security Lifecycle"})
	if err != nil {
		t.Fatal(err)
	}
	sid := sess.GetSessionId()
	if _, err := st.harnesses.SetSessionAgentHarness(st.pubCtx, &turingv1.SetSessionAgentHarnessRequest{
		SessionId: sid,
		HarnessId: harnessRec.GetHarnessId(),
	}); err != nil {
		t.Fatalf("SetSessionAgentHarness: %v", err)
	}

	// 1. SendMessage without PrepareRemoteEgress consent MUST fail closed.
	badStream, err := st.chat.SendMessage(st.pubCtx, &turingv1.SendMessageRequest{
		SessionId:      sid,
		Content:        "bypass consent",
		IdempotencyKey: "cp-acp-noconsent",
	})
	if err == nil {
		_, err = badStream.Recv()
	}
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("unconsented SendMessage = %v (code %v), want FailedPrecondition", err, status.Code(err))
	}

	// 2. PrepareRemoteEgress discloses all harness metadata (including MCP bridge tool categories)
	// & excludes local_only memory + team.delegate; SendMessage executes real ACP stdio subprocess.
	runID, reply, disc := sendConsentedTurn(t, st.pubCtx, st.chat, sid, "verify acp security", "cp-acp-ok")
	wantHost := backendegress.AgentHarnessEndpointHost(backendegress.HarnessVendorCopilot, st.acpProfileID)
	if disc.GetAgentHarnessId() != harnessRec.GetHarnessId() ||
		disc.GetAgentHarnessVendor() != backendegress.HarnessVendorCopilot ||
		disc.GetAgentHarnessTransport() != backendegress.HarnessTransportACPStdio ||
		disc.GetAgentHarnessProfileId() != st.acpProfileID ||
		disc.GetAgentHarnessGovernanceMode() != backendegress.HarnessGovernanceTuringMCPOnly ||
		!disc.GetAgentHarnessMcpBridgeEnabled() ||
		!disc.GetAgentHarnessEphemeralSession() ||
		disc.GetEndpointHost() != wantHost {
		t.Fatalf("unexpected ACP harness disclosure: %+v", disc)
	}
	for _, cat := range []turingv1.EgressDataCategory{
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_SCHEMAS,
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS,
	} {
		if !slices.Contains(disc.GetDataCategories(), cat) {
			t.Fatalf("bridge-enabled disclosure missing %v: %+v", cat, disc.GetDataCategories())
		}
	}
	if slices.Contains(disc.GetDataCategories(), turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL) {
		t.Fatal("cross-session recall must stay OFF by default for harness runs")
	}
	if slices.Contains(disc.GetSelectedTools(), "team/team.delegate") {
		t.Fatalf("harness disclosure SelectedTools must exclude team/team.delegate: %v", disc.GetSelectedTools())
	}
	for _, note := range disc.GetMemoryNotes() {
		if note.GetTier() == turingv1.MemoryTier_MEMORY_TIER_PROFILE {
			t.Fatalf("local_only profile.md leaked into disclosure: %+v", note)
		}
	}

	// Verify ACP subprocess observed remote_ok persona, ZERO local_only profile,
	// fail-closed native permission & fs/read denial, ALLOW for Turing MCP bridge tool,
	// positive-controlled MEM-017 belief filtering via the loopback bridge (agent_shareable
	// returned, local_only & remote_ok withheld), and zero secret leakage in env or prompt.
	for _, want := range []string{
		"persona=true",
		"local_profile=false",
		"native_perm=selected:reject_once",
		"fs_err=-32601",
		"mcp_perm=selected:allow_once",
		"bridge_shareable=true",
		"bridge_local_belief=false",
		"bridge_remote_belief=false",
		"secret_in_env=false",
		"secret_in_prompt=false",
	} {
		if !strings.Contains(reply, want) {
			t.Fatalf("ACP reply missing %q: %q", want, reply)
		}
	}

	// Verify persisted RunEgressDecision in SQLite binds all harness metadata.
	assertSQLiteHarnessDecision(t, st.dbPath, runID, harnessRec.GetHarnessId(), st.acpProfileID, 1)

	// 2b. Verify explicit MEM-017 destination override for this harness allows
	// profile.md ONLY when explicitly granted, while bridge belief filtering stays intact.
	if _, err := st.memory.SetMemorySensitivityOverride(st.pubCtx, &turingv1.SetMemorySensitivityOverrideRequest{
		TargetKind:      turingv1.MemorySensitivityTargetKind_MEMORY_SENSITIVITY_TARGET_KIND_PROFILE,
		TargetId:        "profile.md",
		DestinationKind: turingv1.MemorySensitivityDestinationKind_MEMORY_SENSITIVITY_DESTINATION_KIND_REMOTE_MODEL,
		Destination:     wantHost,
		Allowed:         true,
	}); err != nil {
		t.Fatalf("SetMemorySensitivityOverride(profile): %v", err)
	}
	_, overrideReply, overrideDisc := sendConsentedTurn(t, st.pubCtx, st.chat, sid, "verify explicit override", "cp-acp-override")
	sawProfileInDisclosure := false
	for _, note := range overrideDisc.GetMemoryNotes() {
		if note.GetTier() == turingv1.MemoryTier_MEMORY_TIER_PROFILE {
			sawProfileInDisclosure = true
		}
	}
	if !sawProfileInDisclosure {
		t.Fatalf("expected explicitly overridden profile.md in disclosure: %+v", overrideDisc.GetMemoryNotes())
	}
	if !strings.Contains(overrideReply, "local_profile=true") ||
		!strings.Contains(overrideReply, "bridge_shareable=true") ||
		!strings.Contains(overrideReply, "bridge_local_belief=false") {
		t.Fatalf("override ACP reply = %q, want local_profile=true, bridge_shareable=true, bridge_local_belief=false", overrideReply)
	}

	// 3. Delegation is omitted on harness-routed runs even though localControlRunID
	// proved delegation IS active for local turns in this same stack.
	rosterCount, err := st.app.Repository.RunTeamRosterCount(context.Background(), runID)
	if err != nil {
		t.Fatalf("RunTeamRosterCount: %v", err)
	}
	if rosterCount != 0 {
		t.Fatalf("harness run persisted team roster count = %d, want 0", rosterCount)
	}

	// 4. Unattended automations refuse harness-routed sessions fail-closed.
	auto, err := st.automations.CreateAutomation(st.pubCtx, &turingv1.CreateAutomationRequest{
		Name:    "Harness Blocked Automation",
		Prompt:  "Status check",
		Enabled: true,
		Schedule: &turingv1.AutomationSchedule{
			Kind:            turingv1.AutomationScheduleKind_AUTOMATION_SCHEDULE_KIND_INTERVAL,
			IntervalMinutes: 60,
		},
	})
	if err != nil {
		t.Fatalf("CreateAutomation: %v", err)
	}
	// First tick fires locally on Ollama and creates the automation's session.
	// Backdate next_due_at so both ticks run at current wall-clock time and
	// audit_logs.created_at orders naturally after last_run_at.
	makeAutomationDueNow(t, st.dbPath, auto.GetAutomationId())
	if err := st.app.TickAutomationsAt(context.Background(), time.Now().UTC()); err != nil {
		t.Fatalf("first TickAutomationsAt: %v", err)
	}
	autoAfterFirst := mustFindAutomation(t, st.pubCtx, st.automations, auto.GetAutomationId())
	if autoAfterFirst.GetSessionId() == "" || autoAfterFirst.GetLastRunId() == "" {
		t.Fatalf("automation after first tick = %+v", autoAfterFirst)
	}
	waitForRunTerminal(t, st.app.Repository, autoAfterFirst.GetLastRunId())

	// Pin the automation's conversation to the AgentHarness and fire again -> MUST block fail-closed!
	if _, err := st.harnesses.SetSessionAgentHarness(st.pubCtx, &turingv1.SetSessionAgentHarnessRequest{
		SessionId: autoAfterFirst.GetSessionId(),
		HarnessId: harnessRec.GetHarnessId(),
	}); err != nil {
		t.Fatalf("SetSessionAgentHarness on automation session: %v", err)
	}
	makeAutomationDueNow(t, st.dbPath, auto.GetAutomationId())
	if err := st.app.TickAutomationsAt(context.Background(), time.Now().UTC()); err != nil {
		t.Fatalf("second TickAutomationsAt: %v", err)
	}
	autoAfterBlock := mustFindAutomation(t, st.pubCtx, st.automations, auto.GetAutomationId())
	if autoAfterBlock.GetLastRunId() != autoAfterFirst.GetLastRunId() {
		t.Fatalf("blocked automation created a new run %s (previous %s)", autoAfterBlock.GetLastRunId(), autoAfterFirst.GetLastRunId())
	}
	if autoAfterBlock.GetLastOccurrenceFailureCode() != "remote_egress_requires_interactive_consent" {
		t.Fatalf("automation failure code = %q, want remote_egress_requires_interactive_consent", autoAfterBlock.GetLastOccurrenceFailureCode())
	}
	auditResp, err := st.audit.ListAuditEntries(st.pubCtx, &turingv1.ListAuditEntriesRequest{
		Action: proto.String("automation.remote_egress_blocked"),
	})
	if err != nil || len(auditResp.GetEntries()) == 0 {
		t.Fatalf("expected automation.remote_egress_blocked audit entry, got (%+v, %v)", auditResp, err)
	}

	// 5. CXL-001 process-group cancellation terminates a hanging ACP subprocess and its grandchild.
	pidFile := filepath.Join(t.TempDir(), "acp-pids.txt")
	t.Setenv("CROSS_PLANE_ACP_MODE", "acp_hang_for_cancel")
	t.Setenv("CROSS_PLANE_PID_FILE", pidFile)

	prepHang, err := st.chat.PrepareRemoteEgress(st.pubCtx, &turingv1.PrepareRemoteEgressRequest{
		SessionId:      sid,
		Content:        "start hanging acp run",
		IdempotencyKey: "cp-acp-hang",
	})
	if err != nil {
		t.Fatalf("PrepareRemoteEgress(hang): %v", err)
	}
	hangStream, err := st.chat.SendMessage(st.pubCtx, &turingv1.SendMessageRequest{
		SessionId:      sid,
		Content:        "start hanging acp run",
		IdempotencyKey: "cp-acp-hang",
		RemoteEgressConsent: &turingv1.RemoteEgressConsent{
			Challenge:                  prepHang.GetDisclosure().GetChallenge(),
			Acknowledged:               true,
			AcknowledgedDataCategories: prepHang.GetDisclosure().GetDataCategories(),
		},
	})
	if err != nil {
		t.Fatalf("SendMessage(hang): %v", err)
	}
	var hangRunID string
	cancelSent := false
	var cancelledLifecycle turingv1.RunLifecycle
	for {
		ev, recvErr := hangStream.Recv()
		if recvErr == io.EOF {
			break
		}
		if recvErr != nil {
			t.Fatalf("hangStream.Recv: %v", recvErr)
		}
		if ev.GetRunId() != "" {
			hangRunID = ev.GetRunId()
		}
		if !cancelSent && ev.GetTokenDelta() != nil && hangRunID != "" {
			cancelSent = true
			cancelResp, cancelErr := st.chat.CancelRun(st.pubCtx, &turingv1.CancelRunRequest{
				SessionId:      sid,
				RunId:          hangRunID,
				IdempotencyKey: "cancel:" + hangRunID,
			})
			if cancelErr != nil || cancelResp.GetResult() != turingv1.CancelRunResult_CANCEL_RUN_RESULT_ACCEPTED {
				t.Fatalf("CancelRun = (%+v, %v), want ACCEPTED", cancelResp, cancelErr)
			}
		}
		if rc := ev.GetRunCancelled(); rc != nil {
			cancelledLifecycle = rc.GetRunState().GetLifecycle()
			break
		}
	}
	if !cancelSent || cancelledLifecycle != turingv1.RunLifecycle_RUN_LIFECYCLE_CANCELLED {
		t.Fatalf("cancelSent=%v cancelledLifecycle=%v", cancelSent, cancelledLifecycle)
	}
	// Confirm BOTH the helper process AND its spawned grandchild exited via process-group termination.
	rawPIDs, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("read ACP pid file: %v", err)
	}
	fields := strings.Split(strings.TrimSpace(string(rawPIDs)), ",")
	if len(fields) != 2 {
		t.Fatalf("expected 2 PIDs (parent,grandchild) in pid file, got %q", string(rawPIDs))
	}
	for i, field := range fields {
		pid, convErr := strconv.Atoi(strings.TrimSpace(field))
		if convErr != nil || pid <= 0 {
			t.Fatalf("pid[%d] invalid in %q: %v", i, string(rawPIDs), convErr)
		}
		waitForProcessGone(t, pid)
	}

	// 6. DeleteSession cleanly withdraws the harness-routed session and cascades session_agent_harnesses.
	evStream, err := st.events.SubscribeSessionEvents(st.pubCtx, &turingv1.SubscribeSessionEventsRequest{
		SessionId: sid,
	})
	if err != nil {
		t.Fatalf("SubscribeSessionEvents: %v", err)
	}
	if err := st.app.WaitForSessionEventSubscriber(st.pubCtx, sid); err != nil {
		t.Fatalf("WaitForSessionEventSubscriber: %v", err)
	}
	delResp, err := st.sessions.DeleteSession(st.pubCtx, &turingv1.DeleteSessionRequest{SessionId: sid})
	if err != nil || delResp.GetDeletion().GetState() != turingv1.SessionDeletionState_SESSION_DELETION_STATE_COMPLETED {
		t.Fatalf("DeleteSession = (%+v, %v), want COMPLETED", delResp, err)
	}
	sawDeletedEvent := false
	for {
		ev, recvErr := evStream.Recv()
		if recvErr != nil {
			if sawDeletedEvent && (errors.Is(recvErr, io.EOF) || status.Code(recvErr) == codes.NotFound) {
				break
			}
			t.Fatalf("evStream.Recv after DeleteSession = %v (sawDeleted=%v)", recvErr, sawDeletedEvent)
		}
		if ev.GetType() == turingv1.TuringEventType_TURING_EVENT_TYPE_SESSION_DELETED {
			sawDeletedEvent = true
			break
		}
	}
	if !sawDeletedEvent {
		t.Fatal("never observed TURING_EVENT_TYPE_SESSION_DELETED")
	}
	if got := querySessionRouteCounts(t, st.dbPath, sid); got != (routeCounts{}) {
		t.Fatalf("route rows remained after DeleteSession: %+v", got)
	}
	// The agent_harnesses catalog record itself remains intact for other sessions.
	listed, err := st.harnesses.ListAgentHarnesses(st.pubCtx, &turingv1.ListAgentHarnessesRequest{})
	if err != nil || len(listed.GetHarnesses()) != 1 || listed.GetHarnesses()[0].GetHarnessId() != harnessRec.GetHarnessId() {
		t.Fatalf("agent_harnesses after DeleteSession = (%+v, %v)", listed, err)
	}
}

// TestProvidersAndHarnessesIsolationFromOtherAgentIntegrations proves Plane 3
// (Inbound MCP clients for Dots/Duet/Grok/Spark & Inbound A2A v1.0 peers) is
// strictly isolated from Planes 1A, 1B, and 2: configuring and granting other
// agent bridges never alters local engine descriptors, never introduces remote
// egress consent on local turns, never satisfies or bypasses per-run consent on
// cloud model or cloud harness turns, and never leaks across catalogs.
func TestProvidersAndHarnessesIsolationFromOtherAgentIntegrations(t *testing.T) {
	t.Setenv("CROSS_PLANE_ACP_MODE", "acp_turing_mcp_only")
	st := newCrossPlaneStack(t, crossPlaneOptions{
		enableMemory:         true,
		enableInboundMCP:     true,
		enableInboundA2A:     true,
		enableChannelGateway: true,
	})

	sessLocal, err := st.sessions.CreateSession(st.pubCtx, &turingv1.CreateSessionRequest{Title: "Local DS4 Isolated"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.sessions.SetSessionLocalEngine(st.pubCtx, &turingv1.SetSessionLocalEngineRequest{
		SessionId:     sessLocal.GetSessionId(),
		LocalEngineId: "ds4",
	}); err != nil {
		t.Fatal(err)
	}

	sessCloud, err := st.sessions.CreateSession(st.pubCtx, &turingv1.CreateSessionRequest{Title: "Cloud Model Isolated"})
	if err != nil {
		t.Fatal(err)
	}
	extAgent, err := st.agents.CreateExternalAgent(st.pubCtx, &turingv1.CreateExternalAgentRequest{
		DisplayName:   "Anthropic Isolated",
		Provider:      turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_ANTHROPIC,
		WireProtocol:  turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_ANTHROPIC_MESSAGES,
		BaseUrl:       st.anthropicURL,
		Model:         "claude-sonnet-4-5",
		CredentialRef: "ANTHROPIC_KEY",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.agents.SetSessionAgent(st.pubCtx, &turingv1.SetSessionAgentRequest{
		SessionId: sessCloud.GetSessionId(),
		AgentId:   extAgent.GetAgentId(),
	}); err != nil {
		t.Fatal(err)
	}

	sessHarness, err := st.sessions.CreateSession(st.pubCtx, &turingv1.CreateSessionRequest{Title: "Harness Isolated"})
	if err != nil {
		t.Fatal(err)
	}
	harnessRec, err := st.harnesses.CreateAgentHarness(st.pubCtx, &turingv1.CreateAgentHarnessRequest{
		DisplayName:            "Copilot ACP Isolated",
		Vendor:                 turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_COPILOT,
		Transport:              turingv1.AgentHarnessTransport_AGENT_HARNESS_TRANSPORT_ACP_STDIO,
		ProfileId:              st.acpProfileID,
		GovernanceMode:         turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY,
		TuringMcpBridgeEnabled: false,
		EphemeralSessionMode:   true,
		Enabled:                true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.harnesses.SetSessionAgentHarness(st.pubCtx, &turingv1.SetSessionAgentHarnessRequest{
		SessionId: sessHarness.GetSessionId(),
		HarnessId: harnessRec.GetHarnessId(),
	}); err != nil {
		t.Fatal(err)
	}

	// Register Plane 3 bridges for external agents (OpenAI Dots / Claude Duet via Inbound MCP,
	// and Grok Bot via Inbound A2A v1.0) with egress_granted=true and explicit scopes.
	egressTrue := true
	allowedSessions := []string{sessLocal.GetSessionId(), sessCloud.GetSessionId(), sessHarness.GetSessionId()}
	slices.Sort(allowedSessions)
	dotsClient, err := st.inboundMCP.CreateInboundMcpClient(st.pubCtx, &turingv1.CreateInboundMcpClientRequest{
		Name: "OpenAI Dots Bridge",
		Scopes: []turingv1.InboundMcpScope{
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_SUBMIT,
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_READ,
		},
		AllowedSessionIds: allowedSessions,
		EgressGranted:     &egressTrue,
	})
	if err != nil {
		t.Fatalf("CreateInboundMcpClient: %v", err)
	}

	grokPeer, err := st.inboundA2A.CreateInboundA2APeer(st.pubCtx, &turingv1.CreateInboundA2APeerRequest{
		Name: "Grok Bot Peer",
		Scopes: []turingv1.InboundA2AScope{
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_CARD_READ,
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_SUBMIT,
			turingv1.InboundA2AScope_INBOUND_A2A_SCOPE_TASKS_READ,
		},
		AllowedSessionIds: allowedSessions,
	})
	if err != nil {
		t.Fatalf("CreateInboundA2APeer: %v", err)
	}

	// 1. Plane 1A/1B/2 catalogs are completely unaffected by Plane 3 registrations.
	cfgResp, err := st.sessions.GetConfig(st.pubCtx, &turingv1.GetConfigRequest{})
	if err != nil || len(cfgResp.GetLocalEngines()) != 2 {
		t.Fatalf("GetConfig local engines = (%+v, %v), want 2", cfgResp.GetLocalEngines(), err)
	}
	extList, err := st.agents.ListExternalAgents(st.pubCtx, &turingv1.ListExternalAgentsRequest{})
	if err != nil || len(extList.GetAgents()) != 1 || extList.GetAgents()[0].GetAgentId() != extAgent.GetAgentId() {
		t.Fatalf("ListExternalAgents polluted by Plane 3: %+v, %v", extList, err)
	}
	harnessList, err := st.harnesses.ListAgentHarnesses(st.pubCtx, &turingv1.ListAgentHarnessesRequest{})
	if err != nil || len(harnessList.GetHarnesses()) != 1 || harnessList.GetHarnesses()[0].GetHarnessId() != harnessRec.GetHarnessId() {
		t.Fatalf("ListAgentHarnesses polluted by Plane 3: %+v, %v", harnessList, err)
	}

	// 2. Real Inbound MCP requests from Dots (turing.tasks.submit) MUST refuse Cloud Model
	// and Agent Harness sessions fail-closed with ZERO runs created, while working cleanly
	// on the local DS4 session (positive control).
	mcpHandler := st.app.InboundMCPHandler()
	postDotsMCP := func(sessionID, prompt, idem string) (int, string) {
		body, _ := json.Marshal(map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"method":  "tools/call",
			"params": map[string]any{
				"name": "turing.tasks.submit",
				"arguments": map[string]any{
					"session_id":      sessionID,
					"prompt":          prompt,
					"idempotency_key": idem,
				},
			},
		})
		req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+dotsClient.GetBearerToken())
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		req.Header.Set("MCP-Protocol-Version", "2025-11-25")
		rec := httptest.NewRecorder()
		mcpHandler.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	if code, body := postDotsMCP(sessHarness.GetSessionId(), "dots into harness", "dots-h-1"); code != http.StatusOK || !strings.Contains(body, `"isError":true`) || !strings.Contains(body, "external agent harnesses") {
		t.Fatalf("Dots MCP submit to harness session = (%d, %s), want isError refusing external agent harnesses", code, body)
	}
	if code, body := postDotsMCP(sessCloud.GetSessionId(), "dots into cloud", "dots-c-1"); code != http.StatusOK || !strings.Contains(body, `"isError":true`) || !strings.Contains(body, "remote agents") {
		t.Fatalf("Dots MCP submit to cloud session = (%d, %s), want isError refusing remote agents", code, body)
	}
	if got := countSessionRuns(t, st.dbPath, sessHarness.GetSessionId()); got != 0 {
		t.Fatalf("Dots MCP submit created %d runs on harness session, want 0", got)
	}
	if got := countSessionRuns(t, st.dbPath, sessCloud.GetSessionId()); got != 0 {
		t.Fatalf("Dots MCP submit created %d runs on cloud session, want 0", got)
	}
	// Positive control: Dots MCP submit to the local DS4 session succeeds!
	if code, body := postDotsMCP(sessLocal.GetSessionId(), "dots into local ds4", "dots-l-1"); code != http.StatusOK || strings.Contains(body, `"isError":true`) {
		t.Fatalf("Dots MCP submit positive control to local DS4 session = (%d, %s), want success", code, body)
	}

	// 3. Real Inbound A2A v1.0 requests from Grok Bot (POST /message:send) MUST return
	// 403 Forbidden for both Agent Harness and Cloud Model sessions with ZERO runs created,
	// while succeeding on the local DS4 session (positive control).
	a2aHandler := st.app.InboundA2AHandler()
	postGrokA2A := func(sessionID, prompt string) (int, string) {
		body, _ := json.Marshal(map[string]any{
			"metadata": map[string]any{"session_id": sessionID},
			"message": map[string]any{
				"role":  "ROLE_USER",
				"parts": []map[string]any{{"text": prompt}},
			},
		})
		req := httptest.NewRequest(http.MethodPost, "/message:send", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+grokPeer.GetBearerToken())
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("A2A-Version", "1.0")
		rec := httptest.NewRecorder()
		a2aHandler.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	if code, body := postGrokA2A(sessHarness.GetSessionId(), "grok into harness"); code != http.StatusForbidden || !strings.Contains(body, "external agent harnesses") {
		t.Fatalf("Grok A2A send to harness session = (%d, %s), want 403 Forbidden refusing external agent harnesses", code, body)
	}
	if code, body := postGrokA2A(sessCloud.GetSessionId(), "grok into cloud"); code != http.StatusForbidden || !strings.Contains(body, "remote agents") {
		t.Fatalf("Grok A2A send to cloud session = (%d, %s), want 403 Forbidden refusing remote agents", code, body)
	}
	if got := countSessionRuns(t, st.dbPath, sessHarness.GetSessionId()); got != 0 {
		t.Fatalf("Grok A2A send created %d runs on harness session, want 0", got)
	}
	if got := countSessionRuns(t, st.dbPath, sessCloud.GetSessionId()); got != 0 {
		t.Fatalf("Grok A2A send created %d runs on cloud session, want 0", got)
	}
	// Positive control: Grok A2A send to the local DS4 session succeeds!
	if code, body := postGrokA2A(sessLocal.GetSessionId(), "grok into local ds4"); code != http.StatusOK {
		t.Fatalf("Grok A2A send positive control to local DS4 session = (%d, %s), want 200 OK", code, body)
	}

	// 4. Real Channel Gateway ingest on a harness-routed session MUST return typed REJECTED
	// (never Unavailable) so Slack/Telegram offsets never wedge.
	if _, err := st.channels.CreateChannelBinding(st.pubCtx, &turingv1.CreateChannelBindingRequest{
		Platform:            turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK,
		DisplayName:         "Harness Reject DM",
		WorkspaceId:         "T12345",
		OwnerUserId:         "U12345",
		DmChannelId:         "D12345",
		SessionId:           sessHarness.GetSessionId(),
		AppToken:            "xapp-1-crossplane-test-app-1111",
		BotToken:            "xoxb-crossplane-test-bot-2222",
		ConsentAcknowledged: true,
	}); err != nil {
		t.Fatalf("CreateChannelBinding: %v", err)
	}
	ingestResp, err := st.internalChannels.IngestChannelEvent(st.channelCtx, &turingv1.IngestChannelEventRequest{
		Platform:        turingv1.ChannelPlatform_CHANNEL_PLATFORM_SLACK,
		WorkspaceId:     "T12345",
		SenderUserId:    "U12345",
		ChannelId:       "D12345",
		ChannelType:     "im",
		PlatformEventId: "ev-harness-reject-1",
		MessageText:     "dm to harness session",
		EventTimestamp:  timestamppb.Now(),
	})
	if err != nil {
		t.Fatalf("IngestChannelEvent(harness session): %v, want typed REJECTED without error", err)
	}
	if ingestResp.GetStatus() != turingv1.ChannelInboundStatus_CHANNEL_INBOUND_STATUS_REJECTED ||
		ingestResp.GetRejectionReason() != "remote_model_requires_native_consent" {
		t.Fatalf("IngestChannelEvent(harness session) = %+v, want REJECTED/remote_model_requires_native_consent", ingestResp)
	}
	if got := countSessionRuns(t, st.dbPath, sessHarness.GetSessionId()); got != 0 {
		t.Fatalf("Channel ingest created %d runs on harness session, want 0", got)
	}

	// 5. Local DS4 conversation remains strictly local and consent-free even when Plane 3 bridges are active.
	prepDS4, err := st.chat.PrepareRemoteEgress(st.pubCtx, &turingv1.PrepareRemoteEgressRequest{
		SessionId: sessLocal.GetSessionId(),
		Content:   "local ds4 stays local",
	})
	if err != nil || prepDS4.GetDisclosure() != nil {
		t.Fatalf("DS4 PrepareRemoteEgress with active bridges = (%+v, %v), want nil disclosure", prepDS4, err)
	}
	if reply := sendAndWaitForContent(t, st.pubCtx, st.chat, &turingv1.SendMessageRequest{
		SessionId:      sessLocal.GetSessionId(),
		Content:        "local ds4 stays local",
		IdempotencyKey: "cp-iso-ds4",
	}); reply != "reply-from-ds4 (deepseek-chat)" {
		t.Fatalf("DS4 reply = %q", reply)
	}

	// 6. Plane 3 egress_granted=true NEVER bypasses per-run consent on native ChatService sends!
	for _, tc := range []struct {
		name      string
		sessionID string
		idemKey   string
	}{
		{"cloud model", sessCloud.GetSessionId(), "cp-iso-cloud-noconsent"},
		{"agent harness", sessHarness.GetSessionId(), "cp-iso-harness-noconsent"},
	} {
		stream, sendErr := st.chat.SendMessage(st.pubCtx, &turingv1.SendMessageRequest{
			SessionId:      tc.sessionID,
			Content:        "must still demand per-run consent",
			IdempotencyKey: tc.idemKey,
		})
		if sendErr == nil {
			_, sendErr = stream.Recv()
		}
		if status.Code(sendErr) != codes.FailedPrecondition {
			t.Fatalf("%s SendMessage without consent = %v, want FailedPrecondition", tc.name, sendErr)
		}
	}

	// 7. Switching sessLocal to AgentHarness and back to Ollama NEVER alters Plane 3 peer policies,
	// session allowlists, or egress_granted flags.
	if _, err := st.harnesses.SetSessionAgentHarness(st.pubCtx, &turingv1.SetSessionAgentHarnessRequest{
		SessionId: sessLocal.GetSessionId(),
		HarnessId: harnessRec.GetHarnessId(),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.sessions.SetSessionLocalEngine(st.pubCtx, &turingv1.SetSessionLocalEngineRequest{
		SessionId:     sessLocal.GetSessionId(),
		LocalEngineId: "ollama",
	}); err != nil {
		t.Fatal(err)
	}

	gotMCP, err := st.inboundMCP.GetInboundMcpClient(st.pubCtx, &turingv1.GetInboundMcpClientRequest{
		ClientId: dotsClient.GetClient().GetClientId(),
	})
	if err != nil ||
		len(gotMCP.GetScopes()) != 3 ||
		!gotMCP.GetEgressGranted() ||
		!slices.Equal(gotMCP.GetAllowedSessionIds(), allowedSessions) ||
		gotMCP.GetStatus() != turingv1.InboundMcpClientStatus_INBOUND_MCP_CLIENT_STATUS_ACTIVE {
		t.Fatalf("Inbound MCP client altered by session route switches: (%+v, %v)", gotMCP, err)
	}
	gotA2A, err := st.inboundA2A.GetInboundA2APeer(st.pubCtx, &turingv1.GetInboundA2APeerRequest{
		PeerId: grokPeer.GetPeer().GetPeerId(),
	})
	if err != nil ||
		len(gotA2A.GetScopes()) != 3 ||
		!slices.Equal(gotA2A.GetAllowedSessionIds(), allowedSessions) ||
		gotA2A.GetStatus() != turingv1.InboundA2APeerStatus_INBOUND_A2A_PEER_STATUS_ACTIVE {
		t.Fatalf("Inbound A2A peer altered by session route switches: (%+v, %v)", gotA2A, err)
	}
}

func mustFindAutomation(t *testing.T, ctx context.Context, client turingv1.AutomationServiceClient, id string) *turingv1.Automation {
	t.Helper()
	resp, err := client.ListAutomations(ctx, &turingv1.ListAutomationsRequest{})
	if err != nil {
		t.Fatalf("ListAutomations: %v", err)
	}
	for _, a := range resp.GetAutomations() {
		if a.GetAutomationId() == id {
			return a
		}
	}
	t.Fatalf("automation %s not found in ListAutomations", id)
	return nil
}

func seedPromotedBelief(t *testing.T, memoryRoot, slug, body, sensitivity string) {
	t.Helper()
	content := fmt.Sprintf("---\nid: %s\ntitle: %s\nsensitivity: %s\n---\n%s\n", slug, slug, sensitivity, body)
	if err := os.WriteFile(filepath.Join(memoryRoot, "beliefs", slug+".md"), []byte(content), 0o600); err != nil {
		t.Fatalf("write belief %s: %v", slug, err)
	}
}

func assertSQLiteHarnessDecision(t *testing.T, dbPath, runID, wantHarnessID, wantProfileID string, wantBridge int) {
	t.Helper()
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer func() { _ = db.Close() }()

	var harnessID, vendor, transport, profileID, govMode, endpointHost string
	var mcpBridge, ephemeral int
	if err := db.QueryRow(`
		SELECT agent_harness_id, agent_harness_vendor, agent_harness_transport,
		       agent_harness_profile_id, agent_harness_governance_mode,
		       agent_harness_mcp_bridge_enabled, agent_harness_ephemeral_session,
		       endpoint_host
		FROM run_egress_decisions
		WHERE run_id = ?`, runID,
	).Scan(&harnessID, &vendor, &transport, &profileID, &govMode, &mcpBridge, &ephemeral, &endpointHost); err != nil {
		t.Fatalf("query run_egress_decisions(%s): %v", runID, err)
	}
	wantHost := backendegress.AgentHarnessEndpointHost(backendegress.HarnessVendorCopilot, wantProfileID)
	if harnessID != wantHarnessID ||
		vendor != backendegress.HarnessVendorCopilot ||
		transport != backendegress.HarnessTransportACPStdio ||
		profileID != wantProfileID ||
		govMode != backendegress.HarnessGovernanceTuringMCPOnly ||
		mcpBridge != wantBridge ||
		ephemeral != 1 ||
		endpointHost != wantHost {
		t.Fatalf("stored RunEgressDecision mismatch: id=%q vendor=%q transport=%q profile=%q gov=%q bridge=%d eph=%d host=%q",
			harnessID, vendor, transport, profileID, govMode, mcpBridge, ephemeral, endpointHost)
	}
}

func countSessionRuns(t *testing.T, dbPath, sessionID string) int {
	t.Helper()
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer func() { _ = db.Close() }()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM agent_runs WHERE session_id = ?`, sessionID).Scan(&n); err != nil {
		t.Fatalf("count agent_runs(%s): %v", sessionID, err)
	}
	return n
}

func makeAutomationDueNow(t *testing.T, dbPath, automationID string) {
	t.Helper()
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer func() { _ = db.Close() }()
	past := time.Now().UTC().Add(-time.Minute).Format(time.RFC3339Nano)
	if _, err := db.Exec(`UPDATE automations SET next_due_at = ? WHERE id = ?`, past, automationID); err != nil {
		t.Fatalf("backdate automation %s: %v", automationID, err)
	}
}

func waitForRunTerminal(t *testing.T, repo *orchestratortestkit.Repository, runID string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		run, err := repo.GetRun(context.Background(), runID)
		if err == nil && !run.ExecutionActive && (run.Status == "completed" || run.Status == "failed" || run.Status == "cancelled") {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("run %s did not reach terminal state in time", runID)
}

func waitForProcessGone(t *testing.T, pid int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		err := syscall.Kill(pid, 0)
		if errors.Is(err, syscall.ESRCH) {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("process %d still alive after CXL-001 process-group cancellation", pid)
}
