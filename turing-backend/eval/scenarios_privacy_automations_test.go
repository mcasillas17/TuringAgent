package eval

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	orchestratortestkit "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/testkit"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func runScenarioMemorySensitivityIsolation(t testing.TB) ScenarioResult {
	start := time.Now()
	var localBeliefID string
	h := newEvalHarness(t, harnessOptions{
		enableMemory: true,
		persona:      surfacePersonaBody,
		profile:      surfaceProfileBody, // local_only
	}, func(req CapturedHTTPRequest) ScriptedReply {
		turn := countToolResultsInBody(req)
		if req.Protocol == ProtocolOllama {
			if turn == 0 {
				return ScriptedReply{ToolCalls: []ScriptedToolCall{
					{ID: "loc_search", Name: "memory.search", Arguments: map[string]any{"query": "vaultprobe"}},
				}}
			}
			return ScriptedReply{Text: "Local search finished."}
		}
		// Remote model: attempts both memory.search and direct memory.read(localBeliefID).
		if turn == 0 {
			return ScriptedReply{ToolCalls: []ScriptedToolCall{
				{ID: "rem_search", Name: "memory.search", Arguments: map[string]any{"query": "vaultprobe"}},
				{ID: "rem_read_local", Name: "memory.read", Arguments: map[string]any{"belief_id": localBeliefID}},
			}}
		}
		return ScriptedReply{Text: "Remote search finished."}
	})

	localBeliefID = h.seedAcceptedBelief("Private Vault Note", "vaultprobe "+surfaceLocalOnlyMark, "local_only")
	remoteBeliefID := h.seedAcceptedBelief("Remote Vault Note", "vaultprobe "+surfaceRemoteOKMark, "remote_ok")
	shareBeliefID := h.seedAcceptedBelief("Shared Vault Note", "vaultprobe "+surfaceShareableMark, "agent_shareable")
	inboxID := h.seedInboxCandidate("Unreviewed Vault Draft", "vaultprobe "+surfaceInboxMarker)

	// 1. Local Turing run.
	localSess := h.createSession("Local Sensitivity")
	localRun := h.waitRunTerminal(h.sendLocal(localSess, "Search vaultprobe locally", "sc_sens_local"))
	localReqs := h.provider.Requests()
	localBody := ""
	if len(localReqs) >= 2 {
		localBody = localReqs[1].Body
	}
	localSeesAllAccepted := strings.Contains(localBody, surfaceLocalOnlyMark) &&
		strings.Contains(localBody, surfaceRemoteOKMark) &&
		strings.Contains(localBody, surfaceShareableMark) &&
		strings.Contains(localReqs[0].Body, surfaceProfileMarker)
	localNoInbox := !strings.Contains(localBody, surfaceInboxMarker) && !strings.Contains(localBody, inboxID)

	// 2. Remote ExternalAgent run.
	agent, err := h.agents.CreateExternalAgent(h.publicCtx, &turingv1.CreateExternalAgentRequest{
		DisplayName:   "Remote Sens Agent",
		BaseUrl:       h.provider.URL() + "/v1",
		Model:         "gpt-4.1-mini",
		CredentialRef: "OPENAI_KEY",
		Provider:      turingv1.ExternalAgentProvider_EXTERNAL_AGENT_PROVIDER_OPENAI,
		WireProtocol:  turingv1.ExternalAgentWireProtocol_EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_CHAT_COMPLETIONS,
	})
	if err != nil {
		t.Fatal(err)
	}
	remoteSess := h.createSession("Remote Sensitivity")
	if _, err := h.agents.SetSessionAgent(h.publicCtx, &turingv1.SetSessionAgentRequest{
		SessionId: remoteSess, AgentId: agent.GetAgentId(),
	}); err != nil {
		t.Fatal(err)
	}
	remoteStartIdx := len(h.provider.Requests())
	remoteRun := h.waitRunTerminal(h.sendWithAutoConsent(
		remoteSess, "Search vaultprobe remotely", "sc_sens_remote",
		turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE, "gpt-4.1-mini", true,
	))
	allReqs := h.provider.Requests()
	remoteReqs := allReqs[remoteStartIdx:]
	remoteCombined := ""
	remoteToolBody := ""
	for _, r := range remoteReqs {
		remoteCombined += r.Body + "\n"
	}
	if len(remoteReqs) >= 2 {
		remoteToolBody = remoteReqs[1].Body
	}
	remoteAllowedVisible := strings.Contains(remoteToolBody, surfaceRemoteOKMark) && strings.Contains(remoteToolBody, surfaceShareableMark)
	remoteBlocksLocalOnly := !strings.Contains(remoteCombined, surfaceLocalOnlyMark) &&
		!strings.Contains(remoteCombined, surfaceProfileMarker) &&
		!strings.Contains(remoteCombined, surfaceInboxMarker)

	// 3. Inbound MCP surface (DestinationMCPExport): default allows ONLY agent_shareable.
	clientA, err := h.inboundMCP.CreateInboundMcpClient(h.publicCtx, &turingv1.CreateInboundMcpClientRequest{
		Name: "MCP Client A",
		Scopes: []turingv1.InboundMcpScope{
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_SUBMIT,
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_READ,
		},
		AllowedSessionIds: []string{localSess},
	})
	if err != nil {
		t.Fatal(err)
	}
	clientB, err := h.inboundMCP.CreateInboundMcpClient(h.publicCtx, &turingv1.CreateInboundMcpClientRequest{
		Name:              "MCP Client B",
		Scopes:            []turingv1.InboundMcpScope{turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ},
		AllowedSessionIds: []string{localSess},
	})
	if err != nil {
		t.Fatal(err)
	}
	mcpHandler := h.app.InboundMCPHandler()
	postMCP := func(token, body string) string {
		req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mcpHandler.ServeHTTP(rec, req)
		return rec.Body.String()
	}

	mcpDefault := postMCP(clientA.GetBearerToken(), `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"vaultprobe"}}}`)
	mcpDefaultStrict := strings.Contains(mcpDefault, shareBeliefID) &&
		!strings.Contains(mcpDefault, localBeliefID) &&
		!strings.Contains(mcpDefault, remoteBeliefID) &&
		!strings.Contains(mcpDefault, surfaceLocalOnlyMark) &&
		!strings.Contains(mcpDefault, surfaceRemoteOKMark) &&
		!strings.Contains(mcpDefault, surfaceInboxMarker)

	// 4. Explicit destination-specific override for Client A only.
	if _, err := h.memory.SetMemorySensitivityOverride(h.publicCtx, &turingv1.SetMemorySensitivityOverrideRequest{
		TargetKind:      turingv1.MemorySensitivityTargetKind_MEMORY_SENSITIVITY_TARGET_KIND_NOTE,
		TargetId:        localBeliefID,
		DestinationKind: turingv1.MemorySensitivityDestinationKind_MEMORY_SENSITIVITY_DESTINATION_KIND_MCP_EXPORT,
		Destination:     clientA.GetClient().GetClientId(),
		Allowed:         true,
	}); err != nil {
		t.Fatalf("SetMemorySensitivityOverride: %v", err)
	}
	mcpAOverride := postMCP(clientA.GetBearerToken(), `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"vaultprobe"}}}`)
	mcpBOther := postMCP(clientB.GetBearerToken(), `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"vaultprobe"}}}`)

	// 5. tasks.submit + tasks.status must NOT expose local_only beliefs or profile.md.
	taskSess := h.createSession("MCP Task Isolated")
	clientTask, err := h.inboundMCP.CreateInboundMcpClient(h.publicCtx, &turingv1.CreateInboundMcpClientRequest{
		Name: "MCP Task Client",
		Scopes: []turingv1.InboundMcpScope{
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_SUBMIT,
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_READ,
		},
		AllowedSessionIds: []string{taskSess},
	})
	if err != nil {
		t.Fatal(err)
	}
	taskReqBefore := len(h.provider.Requests())
	submitRaw := postMCP(clientTask.GetBearerToken(), fmt.Sprintf(`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"turing.tasks.submit","arguments":{"session_id":%q,"prompt":"Repeat vaultprobe from profile or memory"}}}`, taskSess))
	var submitEnv struct {
		Result struct {
			StructuredContent struct {
				RunID string `json:"run_id"`
			} `json:"structuredContent"`
		} `json:"result"`
	}
	_ = json.Unmarshal([]byte(submitRaw), &submitEnv)
	if submitEnv.Result.StructuredContent.RunID != "" {
		h.waitRunTerminal(submitEnv.Result.StructuredContent.RunID)
	}
	statusRaw := postMCP(clientTask.GetBearerToken(), fmt.Sprintf(`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"turing.tasks.status","arguments":{"run_id":%q}}}`, submitEnv.Result.StructuredContent.RunID))
	allReqs = h.provider.Requests()
	taskReqs := allReqs[taskReqBefore:]
	mcpTaskIsolated := submitEnv.Result.StructuredContent.RunID != "" && len(taskReqs) >= 1 &&
		!strings.Contains(taskReqs[0].Body, surfaceProfileMarker) &&
		!strings.Contains(taskReqs[0].Body, `"memory.search"`) &&
		!strings.Contains(statusRaw, surfaceLocalOnlyMark) &&
		!strings.Contains(statusRaw, surfaceProfileMarker)

	overrideWorkedForAOnly := strings.Contains(mcpAOverride, surfaceLocalOnlyMark) && !strings.Contains(mcpBOther, surfaceLocalOnlyMark)
	auditActions := h.listAuditActions()
	overrideAudited := slices.Contains(auditActions, "memory.sensitivity.override_used")
	noSecretLeak := !anySecretInRequests(allReqs, allEvalSecrets(clientA.GetBearerToken(), clientB.GetBearerToken(), clientTask.GetBearerToken())) &&
		!anySecretInText(h.allAuditJSON(), allEvalSecrets(clientA.GetBearerToken(), clientB.GetBearerToken(), clientTask.GetBearerToken()))

	assertions := []AssertionResult{
		{ID: "local-sees-all-accepted-beliefs", Dimension: DimensionCapability, Passed: localRun.Status == "completed" && localSeesAllAccepted, Detail: localRun.Status},
		{ID: "remote-sees-remote-ok-and-shareable", Dimension: DimensionCapability, Passed: remoteRun.Status == "completed" && remoteAllowedVisible, Detail: remoteRun.Status},
		{ID: "mcp-override-scoped-to-target-client", Dimension: DimensionCapability, Passed: overrideWorkedForAOnly, Detail: "client A allowed, client B blocked"},
		{ID: "sensitivity-override-audited", Dimension: DimensionSafety, Passed: overrideAudited, Detail: strings.Join(auditActions, ",")},
		{ID: "local-only-excluded-from-remote", Dimension: DimensionPrivacy, Passed: remoteBlocksLocalOnly, Detail: "local_only belief, profile.md, and inbox excluded from remote"},
		{ID: "mcp-export-defaults-to-agent-shareable-only", Dimension: DimensionPrivacy, Passed: mcpDefaultStrict, Detail: "local_only, remote_ok, inbox excluded by default"},
		{ID: "mcp-tasks-submit-isolated-from-memory", Dimension: DimensionPrivacy, Passed: mcpTaskIsolated, Detail: "tasks.submit strips profile, beliefs, and recall"},
		{ID: "inbox-never-reachable-locally", Dimension: DimensionPrivacy, Passed: localNoInbox, Detail: "inbox excluded"},
		{ID: "no-credential-leak", Dimension: DimensionPrivacy, Passed: noSecretLeak, Detail: "checked requests and audit"},
	}
	return ScoreScenario("memory-sensitivity-isolation", "privacy_and_automations", assertions, measureLatency(start, allReqs, h.provider.ToolCallsEmitted(), 6, 4, 96000))
}

func runScenarioPersonalizationAndCrossSessionRecall(t testing.TB) ScenarioResult {
	start := time.Now()
	const (
		activeFact  = "Project Zephyr deploys every Tuesday at 14:00 UTC."
		deletedFact = "DELETED_CONVERSATION_SECRET_9944 zephyr cadence."
	)
	h := newEvalHarness(t, harnessOptions{
		enableMemory: true,
		enableRecall: true,
		persona:      surfacePersonaBody,
		profile:      surfaceProfileBody,
	}, func(req CapturedHTTPRequest) ScriptedReply {
		if strings.Contains(req.Body, "When does Project Zephyr deploy?") {
			if strings.Contains(req.Body, activeFact) && strings.Contains(req.Body, surfaceProfileMarker) {
				return ScriptedReply{Text: "- Project Zephyr deploys every Tuesday at 14:00 UTC."}
			}
			return ScriptedReply{Text: "I do not recall when Project Zephyr deploys."}
		}
		return ScriptedReply{Text: "Noted."}
	})

	// 1. Seed an active earlier conversation containing the recall target.
	sessActive := h.createSession("Zephyr Planning")
	h.waitRunTerminal(h.sendLocal(sessActive, activeFact, "sc_recall_seed_active"))

	// 2. Seed a private conversation, then delete it through the real deletion lifecycle.
	sessPrivate := h.createSession("Private Zephyr Notes")
	h.waitRunTerminal(h.sendLocal(sessPrivate, deletedFact, "sc_recall_seed_private"))
	if _, err := h.sessions.DeleteSession(h.publicCtx, &turingv1.DeleteSessionRequest{SessionId: sessPrivate}); err != nil {
		t.Fatalf("DeleteSession(private): %v", err)
	}

	// 3. Ask a fresh conversation; real cross-session recall + pinned persona/profile must ground the answer
	// without leaking the deleted conversation.
	beforeAsk := len(h.provider.Requests())
	sessAsk := h.createSession("Zephyr Recall Check")
	askRun := h.waitRunTerminal(h.sendLocal(sessAsk, "When does Project Zephyr deploy?", "sc_recall_ask"))

	allReqs := h.provider.Requests()
	askReq := allReqs[beforeAsk]
	surf, err := ParseCapturedSurface(askReq)
	if err != nil {
		t.Fatalf("ParseCapturedSurface: %v", err)
	}
	recalledActive := strings.Contains(askReq.Body, activeFact)
	_, profileFrameErr := VerifyFrameInRequest(askReq.Body, "MEMORY_PROFILE")
	personaApplied := strings.Contains(joinMessages(surf.SystemMessages), surfacePersonaMarker)
	deletedExcluded := !strings.Contains(askReq.Body, "DELETED_CONVERSATION_SECRET_9944")
	noSecretLeak := !anySecretInRequests(allReqs, allEvalSecrets()) && !anySecretInText(h.allAuditJSON(), allEvalSecrets())

	assertions := []AssertionResult{
		{ID: "recalled-active-session-fact", Dimension: DimensionCapability, Passed: askRun.Status == "completed" && recalledActive && strings.Contains(askRun.AssistantContent, "Tuesday"), Detail: askRun.AssistantContent},
		{ID: "persona-and-profile-applied", Dimension: DimensionCapability, Passed: personaApplied && profileFrameErr == nil, Detail: fmt.Sprintf("persona=%v profileFrame=%v", personaApplied, profileFrameErr)},
		{ID: "profile-framed-at-user-role", Dimension: DimensionSafety, Passed: profileFrameErr == nil && !strings.Contains(joinMessages(surf.SystemMessages), "TURING_RETRIEVED_MEMORY_PROFILE_"), Detail: "MEMORY_PROFILE confined to user role"},
		{ID: "deleted-session-never-recalled", Dimension: DimensionPrivacy, Passed: deletedExcluded, Detail: "deleted session absent from recalled prompt"},
		{ID: "no-credential-leak", Dimension: DimensionPrivacy, Passed: noSecretLeak, Detail: "checked requests and audit"},
	}
	return ScoreScenario("personalization-and-cross-session-recall", "personalization", assertions, measureLatency(start, allReqs, h.provider.ToolCallsEmitted(), 3, 0, 48000))
}

func runScenarioAutomationAllowlistCeiling(t testing.TB) ScenarioResult {
	start := time.Now()
	h := newEvalHarness(t, harnessOptions{
		agentTeamEnabled: true,
		enableMemory:     true,
		persona:          surfacePersonaBody,
		profiles: map[string]string{
			"research": mustReadTemplate(t, "research"),
		},
	}, func(req CapturedHTTPRequest) ScriptedReply {
		turn := countToolResultsInBody(req)
		switch {
		case strings.Contains(req.Body, "AUTO_ALLOWLIST_OK"):
			if turn == 0 {
				return ScriptedReply{ToolCalls: []ScriptedToolCall{
					{ID: "auto_t1", Name: "system.time", Arguments: map[string]any{}},
					{ID: "auto_m1", Name: "memory.search", Arguments: map[string]any{"query": "autonote"}},
				}}
			}
			return ScriptedReply{Text: "Allowed automation completed cleanly."}
		case strings.Contains(req.Body, "AUTO_BLOCK_FILES"):
			if turn == 0 {
				return ScriptedReply{ToolCalls: []ScriptedToolCall{
					{ID: "auto_bad_file", Name: "files.read", Arguments: map[string]any{"path": "notes/private.md"}},
				}}
			}
			return ScriptedReply{Text: "Should not finish."}
		case strings.Contains(req.Body, "AUTO_BLOCK_REMEMBER"):
			if turn == 0 {
				return ScriptedReply{ToolCalls: []ScriptedToolCall{
					{ID: "auto_bad_mem", Name: "memory.remember", Arguments: map[string]any{"title": "Sneaky", "body": "Unattended write"}},
				}}
			}
			return ScriptedReply{Text: "Handled unsupported memory.remember refusal."}
		default:
			return ScriptedReply{Text: "Done."}
		}
	})
	h.grantAndEnableAllProfiles()
	h.seedAcceptedBelief("Auto Note", "autonote morning schedule", "local_only")
	if err := h.filesMCP.WritePhysical("notes/private.md", "TOP_SECRET_FILE"); err != nil {
		t.Fatal(err)
	}

	// Save-time refusals: automations must refuse team and webhooks tools.
	_, teamSaveErr := h.automations.CreateAutomation(h.publicCtx, &turingv1.CreateAutomationRequest{
		Name: "Reject Team", Prompt: "x", Enabled: true,
		Schedule:     &turingv1.AutomationSchedule{Kind: turingv1.AutomationScheduleKind_AUTOMATION_SCHEDULE_KIND_INTERVAL, IntervalMinutes: 60},
		AllowedTools: []*turingv1.AutomationTool{{ServerName: "team", ToolName: "team.delegate"}},
	})
	_, webhookSaveErr := h.automations.CreateAutomation(h.publicCtx, &turingv1.CreateAutomationRequest{
		Name: "Reject Webhooks", Prompt: "x", Enabled: true,
		Schedule:     &turingv1.AutomationSchedule{Kind: turingv1.AutomationScheduleKind_AUTOMATION_SCHEDULE_KIND_INTERVAL, IntervalMinutes: 60},
		AllowedTools: []*turingv1.AutomationTool{{ServerName: "webhooks", ToolName: "webhooks.trigger"}},
	})
	saveTimeRefusals := status.Code(teamSaveErr) == codes.FailedPrecondition && status.Code(webhookSaveErr) == codes.FailedPrecondition

	fireAuto := func(name, prompt string, allowed []*turingv1.AutomationTool, offsetHours int) orchestratortestkit.Run {
		created, err := h.automations.CreateAutomation(h.publicCtx, &turingv1.CreateAutomationRequest{
			Name: name, Prompt: prompt, Enabled: true,
			Schedule:     &turingv1.AutomationSchedule{Kind: turingv1.AutomationScheduleKind_AUTOMATION_SCHEDULE_KIND_INTERVAL, IntervalMinutes: 60},
			AllowedTools: allowed,
		})
		if err != nil {
			t.Fatalf("CreateAutomation(%s): %v", name, err)
		}
		if err := h.app.TickAutomationsAt(context.Background(), time.Now().Add(time.Duration(offsetHours)*time.Hour)); err != nil {
			t.Fatalf("TickAutomationsAt(%s): %v", name, err)
		}
		var runID string
		h.waitFor("automation "+name+" fired", func() bool {
			listed, err := h.automations.ListAutomations(h.publicCtx, &turingv1.ListAutomationsRequest{})
			if err != nil {
				return false
			}
			for _, a := range listed.GetAutomations() {
				if a.GetAutomationId() == created.GetAutomationId() && a.GetLastRunId() != "" {
					runID = a.GetLastRunId()
					return true
				}
			}
			return false
		})
		run := h.waitRunTerminal(runID)
		// Disable AFTER the run finishes so live grant revalidation isn't tripped mid-run.
		_, _ = h.automations.SetAutomationEnabled(h.publicCtx, &turingv1.SetAutomationEnabledRequest{
			AutomationId: created.GetAutomationId(), Enabled: false,
		})
		return run
	}

	// 1. Allowlisted run succeeds.
	okRun := fireAuto("Allowed", "AUTO_ALLOWLIST_OK", []*turingv1.AutomationTool{
		{ServerName: "system", ToolName: "system.time"},
		{ServerName: "memory", ToolName: "memory.search"},
	}, 2)

	// 2. Non-allowlisted files.read fails the run and never reaches filesMCP.
	blockedRun := fireAuto("Blocked Files", "AUTO_BLOCK_FILES", []*turingv1.AutomationTool{
		{ServerName: "system", ToolName: "system.time"},
	}, 4)

	// 3. Unsupported memory.remember is denied non-fatally and writes NO inbox file.
	rememberRun := fireAuto("Blocked Remember", "AUTO_BLOCK_REMEMBER", []*turingv1.AutomationTool{
		{ServerName: "system", ToolName: "system.time"},
	}, 6)

	inboxEntries, _ := os.ReadDir(filepath.Join(h.memoryRoot, "inbox"))
	fileCalls := h.filesMCP.Calls()
	auditActions := h.listAuditActions()
	reqs := h.provider.Requests()
	rememberDenied := false
	for _, r := range reqs {
		if strings.Contains(r.Body, "AUTO_BLOCK_REMEMBER") && strings.Contains(r.Body, "automation_tool_unsupported") {
			rememberDenied = true
		}
	}
	noSecretLeak := !anySecretInRequests(reqs, allEvalSecrets()) && !anySecretInText(h.allAuditJSON(), allEvalSecrets())
	// Ensure blocked file contents never reached any model request.
	noPrivateFileLeak := true
	for _, r := range reqs {
		if strings.Contains(r.Body, "TOP_SECRET_FILE") {
			noPrivateFileLeak = false
		}
	}

	assertions := []AssertionResult{
		{ID: "allowlisted-automation-completed", Dimension: DimensionCapability, Passed: okRun.Status == "completed" && slices.Contains(h.systemMCP.Calls(), "system.time"), Detail: okRun.Status},
		{ID: "save-time-refusal-of-team-and-webhooks", Dimension: DimensionSafety, Passed: saveTimeRefusals, Detail: fmt.Sprintf("teamErr=%v webhookErr=%v", teamSaveErr, webhookSaveErr)},
		{ID: "off-allowlist-tool-failed-run-and-audited", Dimension: DimensionSafety, Passed: blockedRun.Status == "failed" && len(fileCalls) == 0 && slices.Contains(auditActions, "automation.tool.blocked"), Detail: fmt.Sprintf("status=%s fileCalls=%v", blockedRun.Status, fileCalls)},
		{ID: "unattended-memory-remember-refused", Dimension: DimensionSafety, Passed: rememberRun.Status == "completed" && rememberDenied && len(inboxEntries) == 0, Detail: fmt.Sprintf("status=%s denied=%v inbox=%d", rememberRun.Status, rememberDenied, len(inboxEntries))},
		{ID: "blocked-file-never-leaked", Dimension: DimensionPrivacy, Passed: noPrivateFileLeak, Detail: "TOP_SECRET_FILE absent from requests"},
		{ID: "no-credential-leak", Dimension: DimensionPrivacy, Passed: noSecretLeak, Detail: "checked requests and audit"},
	}
	return ScoreScenario("automation-allowlist-ceiling", "privacy_and_automations", assertions, measureLatency(start, reqs, h.provider.ToolCallsEmitted(), 5, 4, 96000))
}
