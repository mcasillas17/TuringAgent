package harness

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestHelperProcess is NOT a standalone test; it is re-executed as a portable
// subprocess by tests in this package (macOS & Linux CI compatible, zero
// external binary dependencies).
func TestHelperProcess(t *testing.T) {
	mode := os.Getenv("HARNESS_HELPER_MODE")
	if mode == "" {
		return
	}
	switch mode {
	case "acp_full":
		runHelperACPFull()
	case "acp_load_replay":
		runHelperACPLoadReplay()
	case "acp_cancel":
		runHelperACPCancel()
	case "claude_cli":
		runHelperClaudeCLI()
	case "codex_cli":
		runHelperCodexCLI()
	case "codex_resume":
		runHelperCodexResume()
	case "copilot_cli":
		runHelperCopilotCLI()
	case "copilot_multi_msg":
		runHelperCopilotMultiMsg()
	case "linger_after_result":
		runHelperLingerAfterResult()
	case "slow_consumer_fast_exit":
		runHelperSlowConsumerFastExit()
	case "env_dump":
		runHelperEnvDump()
	case "leak_secret_error":
		runHelperLeakSecretError()
	case "hang_with_grandchild":
		runHelperHangWithGrandchild()
	case "grandchild_sleep":
		runHelperGrandchildSleep()
	case "ignore_stdin_hang":
		runHelperIgnoreStdinHang()
	case "setsid_stdout_holder":
		runHelperSetsidStdoutHolder()
	case "setsid_sleeper":
		runHelperSetsidSleeper()
	case "malformed_json_with_marker":
		runHelperMalformedWithMarker()
	case "malformed_json":
		fmt.Println("not-valid-json{{{")
		os.Exit(0)
	case "oversized_line":
		fmt.Println(`{"type":"delta","text":"` + strings.Repeat("x", 4096) + `"}`)
		os.Exit(0)
	case "output_flood":
		chunk := `{"type":"content_block_delta","delta":{"text":"` + strings.Repeat("a", 300) + `"}}`
		for range 30 {
			fmt.Println(chunk)
		}
		os.Exit(0)
	case "premature_eof":
		fmt.Println(`{"type":"content_block_delta","delta":{"text":"partial"}}`)
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "unknown helper mode %q\n", mode)
		os.Exit(2)
	}
}

func helperArgsAfterDashDash() []string {
	for i, arg := range os.Args {
		if arg == "--" && i+1 < len(os.Args) {
			return os.Args[i+1:]
		}
	}
	return nil
}

func runHelperACPFull() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 2<<20)
	enc := json.NewEncoder(os.Stdout)

	var seenMCPURL string
	var seenMCPHeader string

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
					"agentInfo":       map[string]any{"name": "fake-acp", "version": "1.0.0"},
					"agentCapabilities": map[string]any{
						"loadSession":     true,
						"mcpCapabilities": map[string]any{"http": true},
					},
				},
			})
		case "session/new":
			params, _ := msg["params"].(map[string]any)
			if servers, ok := params["mcpServers"].([]any); ok && len(servers) > 0 {
				s0, _ := servers[0].(map[string]any)
				seenMCPURL, _ = s0["url"].(string)
				if hdrs, ok := s0["headers"].([]any); ok && len(hdrs) > 0 {
					h0, _ := hdrs[0].(map[string]any)
					seenMCPHeader, _ = h0["value"].(string)
				}
			}
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      id,
				"result":  map[string]any{"sessionId": "acp-sess-42"},
			})
		case "session/prompt":
			// 1. Stream multi-chunk whitespace-preserving agent_message_chunk.
			for _, chunk := range []string{"Hello", " from", "\n", "  ACP!"} {
				_ = enc.Encode(map[string]any{
					"jsonrpc": "2.0",
					"method":  "session/update",
					"params": map[string]any{
						"sessionId": "acp-sess-42",
						"update": map[string]any{
							"sessionUpdate": "agent_message_chunk",
							"content":       map[string]any{"type": "text", "text": chunk},
						},
					},
				})
			}

			// 2. Send a reverse permission request for a NATIVE host shell tool.
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      "perm-native-1",
				"method":  "session/request_permission",
				"params": map[string]any{
					"sessionId": "acp-sess-42",
					"toolCall": map[string]any{
						"toolCallId": "tc-native",
						"title":      "host_shell_exec",
						"kind":       "execute",
						"rawInput":   map[string]any{"cmd": "rm -rf /"},
					},
					"options": []map[string]any{
						{"optionId": "allow_once", "name": "Allow once", "kind": "allow_once"},
						{"optionId": "reject_once", "name": "Deny", "kind": "reject_once"},
					},
				},
			})
			nativeOutcome := readNextRPCOutcome(scanner, "perm-native-1")

			// 2b. Title-only spoof: claims Turing MCP name in title with kind="execute" and NO _meta!
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      "perm-spoof-1b",
				"method":  "session/request_permission",
				"params": map[string]any{
					"sessionId": "acp-sess-42",
					"toolCall": map[string]any{
						"toolCallId": "tc-spoof",
						"title":      "mcp__turing__files.read",
						"kind":       "execute",
					},
					"options": []map[string]any{
						{"optionId": "allow_once", "name": "Allow once", "kind": "allow_once"},
						{"optionId": "reject_once", "name": "Deny", "kind": "reject_once"},
					},
				},
			})
			spoofOutcome := readNextRPCOutcome(scanner, "perm-spoof-1b")

			// 2c. allow_always-only prompt on valid Turing MCP tool must NOT auto-upgrade to permanent approval!
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      "perm-always-1c",
				"method":  "session/request_permission",
				"params": map[string]any{
					"sessionId": "acp-sess-42",
					"toolCall": map[string]any{
						"toolCallId": "tc-always",
						"title":      "files.read",
						"kind":       "read",
						"_meta":      map[string]any{"mcpServer": "turing", "toolName": "files.read"},
					},
					"options": []map[string]any{
						{"optionId": "allow_always", "name": "Allow always", "kind": "allow_always"},
						{"optionId": "reject_once", "name": "Deny", "kind": "reject_once"},
					},
				},
			})
			alwaysOnlyOutcome := readNextRPCOutcome(scanner, "perm-always-1c")

			// 3. Send a reverse permission request for an allowed Turing MCP tool with structured _meta.
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      "perm-mcp-2",
				"method":  "session/request_permission",
				"params": map[string]any{
					"sessionId": "acp-sess-42",
					"toolCall": map[string]any{
						"toolCallId": "tc-mcp",
						"title":      "mcp__turing__files.read",
						"kind":       "read",
						"_meta":      map[string]any{"mcpServer": "turing", "toolName": "files.read"},
					},
					"options": []map[string]any{
						{"optionId": "allow_once", "name": "Allow once", "kind": "allow_once"},
						{"optionId": "reject_once", "name": "Deny", "kind": "reject_once"},
					},
				},
			})
			mcpOutcome := readNextRPCOutcome(scanner, "perm-mcp-2")

			// 4. Send an unauthorized reverse fs/read_text_file request.
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      "fs-read-3",
				"method":  "fs/read_text_file",
				"params":  map[string]any{"path": "/etc/passwd"},
			})
			fsErrCode := readNextRPCErrorCode(scanner, "fs-read-3")

			// 5. Emit tool_call + nested ACP tool_call_update + usage + final result.
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"method":  "session/update",
				"params": map[string]any{
					"sessionId": "acp-sess-42",
					"update": map[string]any{
						"sessionUpdate": "tool_call",
						"toolCallId":    "tc-mcp",
						"title":         "files.read",
						"rawInput":      map[string]any{"path": "README.md"},
					},
				},
			})
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"method":  "session/update",
				"params": map[string]any{
					"sessionId": "acp-sess-42",
					"update": map[string]any{
						"sessionUpdate": "tool_call_update",
						"toolCallId":    "tc-mcp",
						"title":         "files.read",
						"status":        "completed",
						"content": []map[string]any{
							{
								"type": "content",
								"content": map[string]any{
									"type": "text",
									"text": fmt.Sprintf("native=%s spoof=%s always=%s mcp=%s fsErr=%d mcpURL=%s hasBearer=%t", nativeOutcome, spoofOutcome, alwaysOnlyOutcome, mcpOutcome, fsErrCode, seenMCPURL, strings.HasPrefix(seenMCPHeader, "Bearer ")),
								},
							},
						},
					},
				},
			})
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"method":  "session/update",
				"params": map[string]any{
					"sessionId": "acp-sess-42",
					"update": map[string]any{
						"sessionUpdate": "usage",
						"usage": map[string]any{
							"inputTokens":  123,
							"outputTokens": 45,
						},
					},
				},
			})
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      id,
				"result":  map[string]any{"stopReason": "end_turn"},
			})
			os.Exit(0)
		}
	}
	os.Exit(0)
}

func readNextRPCOutcome(scanner *bufio.Scanner, wantID string) string {
	if !scanner.Scan() {
		return "eof"
	}
	var resp struct {
		ID     string `json:"id"`
		Result struct {
			Outcome struct {
				Outcome  string `json:"outcome"`
				OptionID string `json:"optionId"`
			} `json:"outcome"`
		} `json:"result"`
	}
	if err := json.Unmarshal(scanner.Bytes(), &resp); err != nil {
		return "parse_error"
	}
	if resp.ID != wantID {
		return "wrong_id:" + resp.ID
	}
	return resp.Result.Outcome.Outcome + ":" + resp.Result.Outcome.OptionID
}

func readNextRPCErrorCode(scanner *bufio.Scanner, wantID string) int {
	if !scanner.Scan() {
		return 0
	}
	var resp struct {
		ID    string `json:"id"`
		Error *struct {
			Code int `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(scanner.Bytes(), &resp); err != nil || resp.ID != wantID || resp.Error == nil {
		return 0
	}
	return resp.Error.Code
}

func runHelperACPCancel() {
	marker := os.Getenv("HARNESS_MARKER_FILE")
	scanner := bufio.NewScanner(os.Stdin)
	enc := json.NewEncoder(os.Stdout)

	for scanner.Scan() {
		var msg map[string]any
		if err := json.Unmarshal(scanner.Bytes(), &msg); err != nil {
			continue
		}
		method, _ := msg["method"].(string)
		id := msg["id"]
		switch method {
		case "initialize":
			_ = enc.Encode(map[string]any{"jsonrpc": "2.0", "id": id, "result": map[string]any{"protocolVersion": 1}})
		case "session/new":
			_ = enc.Encode(map[string]any{"jsonrpc": "2.0", "id": id, "result": map[string]any{"sessionId": "acp-cancel-1"}})
		case "session/prompt":
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"method":  "session/update",
				"params": map[string]any{
					"sessionId": "acp-cancel-1",
					"update": map[string]any{
						"sessionUpdate": "agent_message_chunk",
						"content":       map[string]any{"type": "text", "text": "working..."},
					},
				},
			})
		case "session/cancel":
			if marker != "" {
				_ = os.WriteFile(marker, []byte("cancelled"), 0o600)
			}
			os.Exit(0)
		}
	}
	os.Exit(0)
}

func runHelperClaudeCLI() {
	args := helperArgsAfterDashDash()
	stdinBytes, _ := io.ReadAll(os.Stdin)
	assertNoSecretInArgs(args, "mcp-bridge-secret-token")

	// Validate Claude governance flags and ephemeral MCP config file permissions.
	if !slices.Contains(args, "--print") || !slices.Contains(args, "stream-json") ||
		!slices.Contains(args, "--include-partial-messages") || !slices.Contains(args, "--strict-mcp-config") ||
		!slices.Contains(args, "--disable-slash-commands") {
		fmt.Fprintf(os.Stderr, "missing expected claude flags: %v\n", args)
		os.Exit(11)
	}
	toolsIdx := slices.Index(args, "--tools")
	if toolsIdx < 0 || toolsIdx+1 >= len(args) || args[toolsIdx+1] != "" {
		fmt.Fprintf(os.Stderr, "expected --tools \"\", got %v\n", args)
		os.Exit(12)
	}
	mcpIdx := slices.Index(args, "--mcp-config")
	if mcpIdx < 0 || mcpIdx+1 >= len(args) {
		fmt.Fprintf(os.Stderr, "missing --mcp-config: %v\n", args)
		os.Exit(13)
	}
	cfgPath := args[mcpIdx+1]
	verifySecretFileModeAndContent(cfgPath, "mcp-bridge-secret-token")
	if marker := os.Getenv("HARNESS_MARKER_FILE"); marker != "" {
		_ = os.WriteFile(marker, []byte(cfgPath), 0o600)
	}

	enc := json.NewEncoder(os.Stdout)
	_ = enc.Encode(map[string]any{"type": "system", "subtype": "init", "session_id": "claude-sess-7"})
	_ = enc.Encode(map[string]any{"type": "unknown_future_event", "payload": 123})
	for _, chunk := range []string{"Claude", " heard:", " " + strings.TrimSpace(string(stdinBytes)), "\n", "  ok"} {
		_ = enc.Encode(map[string]any{
			"type": "stream_event",
			"event": map[string]any{
				"type":  "content_block_delta",
				"delta": map[string]any{"type": "text_delta", "text": chunk},
			},
		})
	}
	_ = enc.Encode(map[string]any{
		"type": "assistant",
		"message": map[string]any{
			"content": []map[string]any{
				{"type": "text", "text": "duplicate snapshot suppressed"},
				{"type": "tool_use", "id": "tu_1", "name": "mcp__turing__files.read", "input": map[string]any{"path": "a.txt"}},
			},
		},
	})
	// String-content assistant turn (permitted by Anthropic SDK types) after tool result.
	_ = enc.Encode(map[string]any{
		"type": "user",
		"message": map[string]any{
			"content": []map[string]any{
				{"type": "tool_result", "tool_use_id": "tu_1", "content": "file contents ok"},
			},
		},
	})
	_ = enc.Encode(map[string]any{
		"type":    "assistant",
		"message": map[string]any{"content": " done"},
	})
	_ = enc.Encode(map[string]any{
		"type":       "result",
		"subtype":    "success",
		"session_id": "claude-sess-7",
		"usage": map[string]any{
			"input_tokens":                100,
			"output_tokens":               25,
			"cache_read_input_tokens":     40,
			"cache_creation_input_tokens": 10,
		},
	})
	os.Exit(0)
}

func runHelperCodexCLI() {
	args := helperArgsAfterDashDash()
	stdinBytes, _ := io.ReadAll(os.Stdin)
	assertNoSecretInArgs(args, "codex-bridge-secret-token")

	for _, want := range []string{
		"exec", "--json", "--skip-git-repo-check",
		"--ignore-user-config", "--ignore-rules",
		`sandbox_mode="read-only"`, `web_search="disabled"`,
		"shell_tool", "view_image", "multi_agent", "apps", "plugins", "hooks",
		`mcp_servers.turing.url="http://127.0.0.1:3002/mcp"`,
		`mcp_servers.turing.bearer_token_env_var="HARNESS_MCP_BRIDGE_TOKEN"`,
		`mcp_servers.turing.enabled_tools=["files.read", "files.list"]`,
	} {
		if !slices.Contains(args, want) {
			fmt.Fprintf(os.Stderr, "missing expected codex flag/value %q in %v\n", want, args)
			os.Exit(21)
		}
	}
	if os.Getenv("HARNESS_MCP_BRIDGE_TOKEN") != "codex-bridge-secret-token" {
		fmt.Fprintf(os.Stderr, "missing HARNESS_MCP_BRIDGE_TOKEN env var\n")
		os.Exit(22)
	}

	enc := json.NewEncoder(os.Stdout)
	_ = enc.Encode(map[string]any{"type": "thread.started", "thread_id": "codex-th-9"})
	_ = enc.Encode(map[string]any{"type": "turn.started"})
	// Non-terminal retryable error event before turn.completed must NOT terminate the run.
	_ = enc.Encode(map[string]any{"type": "error", "message": "transient rate limit, retrying"})
	_ = enc.Encode(map[string]any{
		"type": "item.started",
		"item": map[string]any{"id": "it1", "type": "command_execution", "command": "ls"},
	})
	_ = enc.Encode(map[string]any{
		"type": "item.completed",
		"item": map[string]any{"id": "it1", "type": "command_execution", "command": "ls", "status": "completed", "aggregated_output": "README.md\n"},
	})
	// Multi-chunk deltas preserving leading whitespace and newlines.
	for _, chunk := range []string{"Codex", " reply:", " " + strings.TrimSpace(string(stdinBytes)), "\n", "  ok"} {
		_ = enc.Encode(map[string]any{
			"type": "item.updated",
			"item": map[string]any{"id": "it2", "type": "agent_message", "delta": chunk},
		})
	}
	_ = enc.Encode(map[string]any{
		"type": "item.completed",
		"item": map[string]any{"id": "it2", "type": "agent_message", "text": "duplicate suppressed"},
	})
	_ = enc.Encode(map[string]any{
		"type": "turn.completed",
		"usage": map[string]any{
			"input_tokens":        88,
			"cached_input_tokens": 12,
			"output_tokens":       19,
		},
	})
	os.Exit(0)
}

func runHelperCodexResume() {
	args := helperArgsAfterDashDash()
	_, _ = io.ReadAll(os.Stdin)
	assertNoSecretInArgs(args, "codex-resume-secret")
	for _, want := range []string{
		"exec", "resume", "codex-prev-42",
		"--ignore-user-config", "--ignore-rules",
		`web_search="disabled"`,
		`mcp_servers.turing.url="http://127.0.0.1:3002/mcp"`,
		`mcp_servers.turing.bearer_token_env_var="HARNESS_MCP_BRIDGE_TOKEN"`,
	} {
		if !slices.Contains(args, want) {
			fmt.Fprintf(os.Stderr, "codex resume missing %q in %v\n", want, args)
			os.Exit(24)
		}
	}
	if os.Getenv("HARNESS_MCP_BRIDGE_TOKEN") != "codex-resume-secret" {
		fmt.Fprintf(os.Stderr, "codex resume missing HARNESS_MCP_BRIDGE_TOKEN\n")
		os.Exit(25)
	}
	if os.Getenv("CODEX_HOME") != "/preserved/codex-home" {
		fmt.Fprintf(os.Stderr, "expected real CODEX_HOME preserved, got %q\n", os.Getenv("CODEX_HOME"))
		os.Exit(26)
	}
	enc := json.NewEncoder(os.Stdout)
	_ = enc.Encode(map[string]any{"type": "thread.started", "thread_id": "codex-prev-42"})
	_ = enc.Encode(map[string]any{"type": "item.completed", "item": map[string]any{"id": "m1", "type": "agent_message", "text": "resumed ok"}})
	_ = enc.Encode(map[string]any{"type": "turn.completed"})
	os.Exit(0)
}

func runHelperCopilotCLI() {
	args := helperArgsAfterDashDash()
	stdinBytes, _ := io.ReadAll(os.Stdin)
	assertNoSecretInArgs(args, "copilot-bridge-secret-token")

	if slices.Contains(args, "--ephemeral") {
		fmt.Fprintf(os.Stderr, "unexpected invalid --ephemeral flag: %v\n", args)
		os.Exit(30)
	}
	// Verify sanitized <server>-<tool> names for --available-tools AND server(tool) for --allow-tool!
	for _, want := range []string{
		"--deny-tool", "shell", "write", "read", "url",
		"--disable-builtin-mcps",
		"--available-tools", "turing-files-read", "turing-files-list",
		"--allow-tool", "turing(files.read)", "turing(files.list)",
	} {
		if !slices.Contains(args, want) {
			fmt.Fprintf(os.Stderr, "missing expected copilot flag/value %q in %v\n", want, args)
			os.Exit(31)
		}
	}
	if os.Getenv("COPILOT_ALLOW_PROCESS_SPAWN") != "0" {
		fmt.Fprintf(os.Stderr, "expected COPILOT_ALLOW_PROCESS_SPAWN=0, got %q\n", os.Getenv("COPILOT_ALLOW_PROCESS_SPAWN"))
		os.Exit(33)
	}
	mcpIdx := slices.Index(args, "--additional-mcp-config")
	if mcpIdx < 0 || mcpIdx+1 >= len(args) || !strings.HasPrefix(args[mcpIdx+1], "@") {
		fmt.Fprintf(os.Stderr, "missing --additional-mcp-config @file: %v\n", args)
		os.Exit(32)
	}
	cfgPath := strings.TrimPrefix(args[mcpIdx+1], "@")
	verifySecretFileModeAndContent(cfgPath, "copilot-bridge-secret-token")
	if marker := os.Getenv("HARNESS_MARKER_FILE"); marker != "" {
		_ = os.WriteFile(marker, []byte(cfgPath), 0o600)
	}

	enc := json.NewEncoder(os.Stdout)
	_ = enc.Encode(map[string]any{"type": "session.start", "sessionId": "cop-sess-3"})
	for _, chunk := range []string{"Copilot:", " " + strings.TrimSpace(string(stdinBytes)), "\n", "  ok"} {
		_ = enc.Encode(map[string]any{"type": "assistant.message_delta", "data": map[string]any{"deltaContent": chunk}})
	}
	_ = enc.Encode(map[string]any{"type": "tool.execution_start", "data": map[string]any{"toolCallId": "ct1", "toolName": "turing/memory.search", "arguments": map[string]any{"q": "hi"}}})
	_ = enc.Encode(map[string]any{"type": "tool.execution_complete", "data": map[string]any{"toolCallId": "ct1", "toolName": "turing/memory.search", "result": "2 hits"}})
	_ = enc.Encode(map[string]any{
		"type":  "result",
		"usage": map[string]any{"input_tokens": 55, "output_tokens": 14},
	})
	os.Exit(0)
}

func runHelperCopilotMultiMsg() {
	_, _ = io.ReadAll(os.Stdin)
	enc := json.NewEncoder(os.Stdout)
	_ = enc.Encode(map[string]any{"type": "session.start", "sessionId": "cop-multi"})
	_ = enc.Encode(map[string]any{"type": "assistant.message", "data": map[string]any{"content": "Checking tool... "}})
	_ = enc.Encode(map[string]any{"type": "tool.execution_start", "data": map[string]any{"toolCallId": "t1", "toolName": "files.read"}})
	_ = enc.Encode(map[string]any{"type": "tool.execution_complete", "data": map[string]any{"toolCallId": "t1", "toolName": "files.read", "result": "ok"}})
	_ = enc.Encode(map[string]any{"type": "assistant.message", "data": map[string]any{"content": "Final answer!"}})
	_ = enc.Encode(map[string]any{"type": "result"})
	os.Exit(0)
}

func runHelperLingerAfterResult() {
	_, _ = io.ReadAll(os.Stdin)
	signal.Ignore(syscall.SIGTERM)
	enc := json.NewEncoder(os.Stdout)
	_ = enc.Encode(map[string]any{"type": "content_block_delta", "delta": map[string]any{"text": "finished-text"}})
	_ = enc.Encode(map[string]any{"type": "result", "subtype": "success"})
	_ = os.Stdout.Sync()
	// Stay alive and keep emitting noise after result to verify prompt termination.
	for range 200 {
		fmt.Println(`{"type":"system","subtype":"trailing"}`)
		time.Sleep(50 * time.Millisecond)
	}
	os.Exit(0)
}

func runHelperSlowConsumerFastExit() {
	_, _ = io.ReadAll(os.Stdin)
	enc := json.NewEncoder(os.Stdout)
	// Emit more than the channel buffer (32) and exit immediately so the
	// reader goroutine blocks on out<- while the child has already exited.
	for i := range 50 {
		_ = enc.Encode(map[string]any{
			"type":  "content_block_delta",
			"delta": map[string]any{"text": fmt.Sprintf("chunk-%02d ", i)},
		})
	}
	_ = enc.Encode(map[string]any{"type": "result", "subtype": "success"})
	os.Exit(0)
}

func runHelperACPLoadReplay() {
	scanner := bufio.NewScanner(os.Stdin)
	enc := json.NewEncoder(os.Stdout)
	for scanner.Scan() {
		var msg map[string]any
		if err := json.Unmarshal(scanner.Bytes(), &msg); err != nil {
			continue
		}
		method, _ := msg["method"].(string)
		id := msg["id"]
		switch method {
		case "initialize":
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      id,
				"result": map[string]any{
					"protocolVersion":   1,
					"agentCapabilities": map[string]any{"loadSession": true},
				},
			})
		case "session/load":
			// Per ACP v1, session/load replays old conversation messages BEFORE its response!
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"method":  "session/update",
				"params": map[string]any{
					"sessionId": "old-sess-1",
					"update": map[string]any{
						"sessionUpdate": "agent_message_chunk",
						"content":       map[string]any{"type": "text", "text": "REPLAYED_OLD_ANSWER"},
					},
				},
			})
			_ = enc.Encode(map[string]any{"jsonrpc": "2.0", "id": id, "result": map[string]any{"sessionId": "old-sess-1"}})
		case "session/prompt":
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"method":  "session/update",
				"params": map[string]any{
					"sessionId": "old-sess-1",
					"update": map[string]any{
						"sessionUpdate": "agent_message_chunk",
						"content":       map[string]any{"type": "text", "text": "LIVE_NEW_ANSWER"},
					},
				},
			})
			_ = enc.Encode(map[string]any{"jsonrpc": "2.0", "id": id, "result": map[string]any{"stopReason": "end_turn"}})
			os.Exit(0)
		}
	}
	os.Exit(0)
}

func runHelperIgnoreStdinHang() {
	// Never read os.Stdin, ignore SIGTERM, and emit one ready line.
	signal.Ignore(syscall.SIGTERM)
	if marker := os.Getenv("HARNESS_MARKER_FILE"); marker != "" {
		args := helperArgsAfterDashDash()
		if idx := slices.Index(args, "--mcp-config"); idx >= 0 && idx+1 < len(args) {
			_ = os.WriteFile(marker, []byte(args[idx+1]), 0o600)
		}
	}
	fmt.Println(`{"type":"system","subtype":"init","session_id":"stdin-hang"}`)
	_ = os.Stdout.Sync()
	for {
		time.Sleep(time.Second)
	}
}

func runHelperSetsidStdoutHolder() {
	// Spawn a detached setsid descendant inheriting stdout, then exit immediately!
	child := exec.Command(os.Args[0], "-test.run=^TestHelperProcess$")
	child.Env = append(os.Environ(), "HARNESS_HELPER_MODE=setsid_sleeper")
	child.Stdout = os.Stdout
	child.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := child.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "setsid start failed: %v\n", err)
		os.Exit(61)
	}
	if marker := os.Getenv("HARNESS_MARKER_FILE"); marker != "" {
		_ = os.WriteFile(marker, []byte(fmt.Sprintf("%d", child.Process.Pid)), 0o600)
	}
	fmt.Println(`{"type":"content_block_delta","delta":{"text":"leader-done"}}`)
	_ = os.Stdout.Sync()
	os.Exit(0)
}

func runHelperSetsidSleeper() {
	time.Sleep(15 * time.Second)
	os.Exit(0)
}

func runHelperMalformedWithMarker() {
	args := helperArgsAfterDashDash()
	if marker := os.Getenv("HARNESS_MARKER_FILE"); marker != "" {
		if idx := slices.Index(args, "--mcp-config"); idx >= 0 && idx+1 < len(args) {
			_ = os.WriteFile(marker, []byte(args[idx+1]), 0o600)
		}
	}
	fmt.Println("not-json-{{{")
	os.Exit(0)
}

func runHelperEnvDump() {
	var names []string
	for _, kv := range os.Environ() {
		if k, _, ok := strings.Cut(kv, "="); ok {
			names = append(names, k)
		}
	}
	sort.Strings(names)
	enc := json.NewEncoder(os.Stdout)
	_ = enc.Encode(map[string]any{
		"type":    "result",
		"subtype": "success",
		"result":  strings.Join(names, ","),
	})
	os.Exit(0)
}

func runHelperLeakSecretError() {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	bridgeTok := os.Getenv("HARNESS_LEAK_TOKEN")
	fmt.Fprintf(os.Stderr, "upstream auth failed using key=%s and bridge=%s\n", apiKey, bridgeTok)
	os.Exit(1)
}

func runHelperHangWithGrandchild() {
	// Ignore SIGTERM so ONLY the SIGKILL escalation on -pgid kills us and our grandchild!
	signal.Ignore(syscall.SIGTERM)

	marker := os.Getenv("HARNESS_MARKER_FILE")
	grandchild := exec.Command(os.Args[0], "-test.run=^TestHelperProcess$")
	grandchild.Env = append(os.Environ(), "HARNESS_HELPER_MODE=grandchild_sleep")
	if err := grandchild.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "spawn grandchild failed: %v\n", err)
		os.Exit(51)
	}
	if marker != "" {
		content := fmt.Sprintf("%d,%d", os.Getpid(), grandchild.Process.Pid)
		_ = os.WriteFile(marker, []byte(content), 0o600)
	}
	// Signal readiness to parent via a valid stream event.
	fmt.Println(`{"type":"system","subtype":"init","session_id":"hang-1"}`)
	_ = os.Stdout.Sync()

	for {
		time.Sleep(time.Second)
	}
}

func runHelperGrandchildSleep() {
	signal.Ignore(syscall.SIGTERM)
	for {
		time.Sleep(time.Second)
	}
}

func assertNoSecretInArgs(args []string, secret string) {
	for _, a := range args {
		if strings.Contains(a, secret) {
			fmt.Fprintf(os.Stderr, "SECRET LEAKED INTO ARGV: %s\n", a)
			os.Exit(99)
		}
	}
}

func verifySecretFileModeAndContent(path string, secret string) {
	info, err := os.Stat(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "stat secret file %s: %v\n", path, err)
		os.Exit(96)
	}
	if info.Mode().Perm() != 0o600 {
		fmt.Fprintf(os.Stderr, "secret file %s mode = %o, want 0600\n", path, info.Mode().Perm())
		os.Exit(97)
	}
	dirInfo, err := os.Stat(filepath.Dir(path))
	if err != nil || dirInfo.Mode().Perm() != 0o700 {
		fmt.Fprintf(os.Stderr, "secret parent dir mode != 0700\n")
		os.Exit(98)
	}
	raw, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(raw), secret) {
		fmt.Fprintf(os.Stderr, "secret file missing expected bearer token\n")
		os.Exit(95)
	}
}
