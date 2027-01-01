package repository

import (
	"errors"
	"testing"
	"time"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

func TestAgentHarnessCRUDAndValidation(t *testing.T) {
	repo, ctx := newTitleTestRepo(t)

	// Invalid vendor / transport / antigravity+cli_exec / profile_id / model_override.
	for _, tc := range []struct {
		name  string
		input AgentHarnessInput
		want  error
	}{
		{
			name:  "empty display name",
			input: AgentHarnessInput{Vendor: "claude", Transport: "cli_exec", ProfileID: "claude-local", GovernanceMode: "turing_mcp_only"},
			want:  ErrAgentHarnessNameEmpty,
		},
		{
			name:  "invalid vendor",
			input: AgentHarnessInput{DisplayName: "Bad", Vendor: "unknown", Transport: "cli_exec", ProfileID: "p1", GovernanceMode: "turing_mcp_only"},
			want:  ErrAgentHarnessVendorInvalid,
		},
		{
			name:  "antigravity cli_exec forbidden",
			input: AgentHarnessInput{DisplayName: "AG", Vendor: "antigravity", Transport: "cli_exec", ProfileID: "ag-local", GovernanceMode: "turing_mcp_only"},
			want:  ErrAgentHarnessVendorTransportInvalid,
		},
		{
			name:  "acp_custom cli_exec forbidden",
			input: AgentHarnessInput{DisplayName: "Custom", Vendor: "acp_custom", Transport: "cli_exec", ProfileID: "c1", GovernanceMode: "turing_mcp_only"},
			want:  ErrAgentHarnessVendorTransportInvalid,
		},
		{
			name:  "profile_id with spaces/shell chars rejected",
			input: AgentHarnessInput{DisplayName: "Shell", Vendor: "claude", Transport: "cli_exec", ProfileID: "sh -c id", GovernanceMode: "turing_mcp_only"},
			want:  ErrAgentHarnessProfileIDInvalid,
		},
		{
			name:  "model_override with leading dash rejected",
			input: AgentHarnessInput{DisplayName: "Flag", Vendor: "claude", Transport: "cli_exec", ProfileID: "claude-local", ModelOverride: "--danger", GovernanceMode: "turing_mcp_only"},
			want:  ErrAgentHarnessModelOverrideInvalid,
		},
		{
			name:  "invalid governance mode",
			input: AgentHarnessInput{DisplayName: "Gov", Vendor: "claude", Transport: "cli_exec", ProfileID: "claude-local", GovernanceMode: "unrestricted"},
			want:  ErrAgentHarnessGovernanceModeInvalid,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := repo.CreateAgentHarness(ctx, tc.input); !errors.Is(err, tc.want) {
				t.Fatalf("CreateAgentHarness(%s) err = %v, want %v", tc.name, err, tc.want)
			}
		})
	}

	created, err := repo.CreateAgentHarness(ctx, AgentHarnessInput{
		DisplayName:            "Claude Code",
		Vendor:                 backendegress.HarnessVendorClaude,
		Transport:              backendegress.HarnessTransportCLIExec,
		ProfileID:              "claude-local",
		ModelOverride:          "claude-sonnet-4-5",
		GovernanceMode:         backendegress.HarnessGovernanceTuringMCPOnly,
		TuringMCPBridgeEnabled: true,
		EphemeralSessionMode:   true,
		Enabled:                true,
	})
	if err != nil {
		t.Fatalf("CreateAgentHarness: %v", err)
	}
	if created.HarnessID == "" || !created.Enabled || !created.EphemeralSessionMode || !created.TuringMCPBridgeEnabled {
		t.Fatalf("unexpected created harness: %+v", created)
	}

	// Case-insensitive duplicate name refused.
	if _, err := repo.CreateAgentHarness(ctx, AgentHarnessInput{
		DisplayName:    "claude code",
		Vendor:         backendegress.HarnessVendorClaude,
		Transport:      backendegress.HarnessTransportCLIExec,
		ProfileID:      "claude-alt",
		GovernanceMode: backendegress.HarnessGovernanceTuringMCPOnly,
		Enabled:        true,
	}); !errors.Is(err, ErrAgentHarnessNameTaken) {
		t.Fatalf("duplicate CreateAgentHarness err = %v, want %v", err, ErrAgentHarnessNameTaken)
	}

	updated, err := repo.UpdateAgentHarness(ctx, created.HarnessID, AgentHarnessInput{
		DisplayName:            "Claude Code Pro",
		Vendor:                 backendegress.HarnessVendorClaude,
		Transport:              backendegress.HarnessTransportCLIExec,
		ProfileID:              "claude-local",
		ModelOverride:          "claude-opus-4-5",
		GovernanceMode:         backendegress.HarnessGovernanceHarnessManagedDisclosed,
		TuringMCPBridgeEnabled: false,
		EphemeralSessionMode:   false,
		Enabled:                true,
	})
	if err != nil {
		t.Fatalf("UpdateAgentHarness: %v", err)
	}
	if updated.DisplayName != "Claude Code Pro" || updated.GovernanceMode != backendegress.HarnessGovernanceHarnessManagedDisclosed {
		t.Fatalf("unexpected updated harness: %+v", updated)
	}

	list, err := repo.ListAgentHarnesses(ctx)
	if err != nil || len(list) != 1 || list[0].HarnessID != created.HarnessID {
		t.Fatalf("ListAgentHarnesses = %+v, err=%v", list, err)
	}

	if err := repo.DeleteAgentHarness(ctx, created.HarnessID); err != nil {
		t.Fatalf("DeleteAgentHarness: %v", err)
	}
	if _, err := repo.GetAgentHarness(ctx, created.HarnessID); !errors.Is(err, ErrAgentHarnessNotFound) {
		t.Fatalf("GetAgentHarness after delete = %v, want ErrAgentHarnessNotFound", err)
	}
}

func TestSessionRouteMutualExclusionBetweenHarnessExternalAgentAndLocalEngine(t *testing.T) {
	repo, ctx := newTitleTestRepo(t)

	sess, err := repo.CreateSession(ctx, "Routing Test")
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	extAgent, err := repo.CreateExternalAgent(ctx, ExternalAgentInput{
		DisplayName:   "Anthropic API",
		Provider:      "anthropic",
		BaseURL:       "https://api.anthropic.com",
		Model:         "claude-sonnet-4-5",
		CredentialRef: "anthropic_key",
	})
	if err != nil {
		t.Fatalf("CreateExternalAgent: %v", err)
	}
	enabledHarness, err := repo.CreateAgentHarness(ctx, AgentHarnessInput{
		DisplayName:          "Copilot ACP",
		Vendor:               backendegress.HarnessVendorCopilot,
		Transport:            backendegress.HarnessTransportACPStdio,
		ProfileID:            "copilot-local",
		GovernanceMode:       backendegress.HarnessGovernanceTuringMCPOnly,
		EphemeralSessionMode: true,
		Enabled:              true,
	})
	if err != nil {
		t.Fatalf("CreateAgentHarness enabled: %v", err)
	}
	disabledHarness, err := repo.CreateAgentHarness(ctx, AgentHarnessInput{
		DisplayName:    "Disabled Codex",
		Vendor:         backendegress.HarnessVendorCodex,
		Transport:      backendegress.HarnessTransportCLIExec,
		ProfileID:      "codex-local",
		GovernanceMode: backendegress.HarnessGovernanceTuringMCPOnly,
		Enabled:        false,
	})
	if err != nil {
		t.Fatalf("CreateAgentHarness disabled: %v", err)
	}

	// Refuses routing to disabled harness.
	if _, err := repo.SetSessionAgentHarness(ctx, sess.SessionID, disabledHarness.HarnessID); !errors.Is(err, ErrAgentHarnessDisabled) {
		t.Fatalf("SetSessionAgentHarness disabled err = %v, want ErrAgentHarnessDisabled", err)
	}

	// 1) Local engine -> SetSessionAgentHarness clears local engine.
	if err := repo.SetSessionLocalEngine(ctx, sess.SessionID, "ds4"); err != nil {
		t.Fatalf("SetSessionLocalEngine: %v", err)
	}
	if _, err := repo.SetSessionAgentHarness(ctx, sess.SessionID, enabledHarness.HarnessID); err != nil {
		t.Fatalf("SetSessionAgentHarness: %v", err)
	}
	if eng, err := repo.GetSessionLocalEngine(ctx, sess.SessionID); err != nil || eng != "" {
		t.Fatalf("local engine after SetSessionAgentHarness = (%q, %v), want empty", eng, err)
	}
	if h, ok, err := repo.GetSessionAgentHarness(ctx, sess.SessionID); err != nil || !ok || h.HarnessID != enabledHarness.HarnessID {
		t.Fatalf("GetSessionAgentHarness = (%+v, %v, %v), want %s", h, ok, err, enabledHarness.HarnessID)
	}

	// 2) SetSessionAgent clears session_agent_harnesses.
	if _, err := repo.SetSessionAgent(ctx, sess.SessionID, extAgent.AgentID); err != nil {
		t.Fatalf("SetSessionAgent: %v", err)
	}
	if _, ok, err := repo.GetSessionAgentHarness(ctx, sess.SessionID); err != nil || ok {
		t.Fatalf("harness still routed after SetSessionAgent: ok=%v err=%v", ok, err)
	}

	// 3) SetSessionAgentHarness clears session_external_agent.
	if _, err := repo.SetSessionAgentHarness(ctx, sess.SessionID, enabledHarness.HarnessID); err != nil {
		t.Fatalf("SetSessionAgentHarness over external agent: %v", err)
	}
	if _, ok, err := repo.GetSessionAgent(ctx, sess.SessionID); err != nil || ok {
		t.Fatalf("external agent still routed after SetSessionAgentHarness: ok=%v err=%v", ok, err)
	}

	// 4) SetSessionLocalEngine clears session_agent_harnesses.
	if err := repo.SetSessionLocalEngine(ctx, sess.SessionID, "ollama"); err != nil {
		t.Fatalf("SetSessionLocalEngine over harness: %v", err)
	}
	if _, ok, err := repo.GetSessionAgentHarness(ctx, sess.SessionID); err != nil || ok {
		t.Fatalf("harness still routed after SetSessionLocalEngine: ok=%v err=%v", ok, err)
	}

	// 5) Delegation session is refused.
	if _, err := repo.db.ExecContext(ctx, `
		INSERT INTO sessions (id, title, title_origin, status, kind, parent_session_id, created_at, updated_at)
		VALUES ('sess_del_1', 'Child', 'explicit', 'active', 'delegation', ?, ?, ?)`,
		sess.SessionID, now(), now(),
	); err != nil {
		t.Fatalf("seed delegation session: %v", err)
	}
	if _, err := repo.SetSessionAgentHarness(ctx, "sess_del_1", enabledHarness.HarnessID); !errors.Is(err, ErrDelegationSessionReadOnly) {
		t.Fatalf("SetSessionAgentHarness on delegation session = %v, want ErrDelegationSessionReadOnly", err)
	}
}

func TestAutomationRefusesHarnessRoutedSessionFailClosed(t *testing.T) {
	repo, ctx := newTitleTestRepo(t)

	sess, err := repo.CreateSession(ctx, "Auto Harness Session")
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	h, err := repo.CreateAgentHarness(ctx, AgentHarnessInput{
		DisplayName:          "Codex Harness",
		Vendor:               backendegress.HarnessVendorCodex,
		Transport:            backendegress.HarnessTransportCLIExec,
		ProfileID:            "codex-local",
		GovernanceMode:       backendegress.HarnessGovernanceTuringMCPOnly,
		EphemeralSessionMode: true,
		Enabled:              true,
	})
	if err != nil {
		t.Fatalf("CreateAgentHarness: %v", err)
	}
	if _, err := repo.SetSessionAgentHarness(ctx, sess.SessionID, h.HarnessID); err != nil {
		t.Fatalf("SetSessionAgentHarness: %v", err)
	}

	auto, err := repo.CreateAutomation(ctx, AutomationInput{
		Name:     "Morning Summary",
		Prompt:   "Summarize status",
		Schedule: Schedule{Kind: ScheduleInterval, Interval: time.Hour},
		Enabled:  true,
	})
	if err != nil {
		t.Fatalf("CreateAutomation: %v", err)
	}
	dueAt := FormatTimestamp(time.Now().UTC().Add(-time.Minute))
	if _, err := repo.db.ExecContext(ctx, `UPDATE automations SET session_id = ?, next_due_at = ? WHERE id = ?`, sess.SessionID, dueAt, auto.AutomationID); err != nil {
		t.Fatalf("bind automation session: %v", err)
	}

	fire, found, err := repo.ClaimDueAutomation(ctx, time.Now().UTC(), AutomationRunDefaults{
		AgentID:       "general_assistant",
		ModelProvider: backendegress.LocalProvider,
		Model:         "qwen2.5:7b",
	})
	if err != nil {
		t.Fatalf("ClaimDueAutomation: %v", err)
	}
	if !found || !fire.Failed || fire.FailureCode != AutomationFailureRemoteEgressRequiresInteractiveConsent {
		t.Fatalf("fire = %+v (found=%v), want Failed with %s", fire, found, AutomationFailureRemoteEgressRequiresInteractiveConsent)
	}
}

func TestClaimNextCompatibleJobMatchesExactAgentHarnessProfileOnly(t *testing.T) {
	repo, ctx := newTitleTestRepo(t)

	sess, err := repo.CreateSession(ctx, "Harness Claim Session")
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	h, err := repo.CreateAgentHarness(ctx, AgentHarnessInput{
		DisplayName:            "Claude Local",
		Vendor:                 backendegress.HarnessVendorClaude,
		Transport:              backendegress.HarnessTransportCLIExec,
		ProfileID:              "claude-local",
		ModelOverride:          "claude-sonnet-4-5",
		GovernanceMode:         backendegress.HarnessGovernanceTuringMCPOnly,
		TuringMCPBridgeEnabled: true,
		EphemeralSessionMode:   true,
		Enabled:                true,
	})
	if err != nil {
		t.Fatalf("CreateAgentHarness: %v", err)
	}
	if _, err := repo.SetSessionAgentHarness(ctx, sess.SessionID, h.HarnessID); err != nil {
		t.Fatalf("SetSessionAgentHarness: %v", err)
	}

	skillFP, _, err := repo.EgressSkillSnapshotFingerprint(ctx)
	if err != nil {
		t.Fatalf("skill fp: %v", err)
	}
	memFP, _, err := repo.EgressMemorySnapshotFingerprintForRun(ctx, nil, MemoryEgressOptions{
		Policy:      EffectiveMemoryPolicy{Persona: true, Profile: true, Belief: true, Recall: true},
		Remote:      true,
		Destination: backendegress.AgentHarnessEndpointHost(h.Vendor, h.ProfileID),
	})
	if err != nil {
		t.Fatalf("memory fp: %v", err)
	}

	enqueued, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID:     sess.SessionID,
		Content:       "Run via harness",
		AgentID:       "general_assistant",
		ModelProvider: backendegress.LocalProvider,
		Model:         "qwen2.5:7b",
		EgressDecision: &PendingEgressDecision{
			Version:              RunEgressDecisionVersion,
			ChallengeNonce:       "nonce-harness-claim",
			ChallengeFingerprint: "fp-harness-claim",
			RequestDigest:        "digest-harness-claim",
			Provider:             "openai_compatible",
			Model:                "claude-sonnet-4-5",
			Endpoint:             "",
			EndpointHost:         backendegress.AgentHarnessEndpointHost(h.Vendor, h.ProfileID),
			DataCategories: []string{
				"EGRESS_DATA_CATEGORY_CURRENT_MESSAGE",
				"EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY",
				"EGRESS_DATA_CATEGORY_TOOL_SCHEMAS",
				"EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS",
				"EGRESS_DATA_CATEGORY_TOOL_RESULTS",
			},
			SkillSnapshotFingerprint:     skillFP,
			MemorySnapshotFingerprint:    memFP,
			ConsentGrantedAt:             now(),
			AgentHarnessID:               h.HarnessID,
			AgentHarnessVendor:           h.Vendor,
			AgentHarnessTransport:        h.Transport,
			AgentHarnessProfileID:        h.ProfileID,
			AgentHarnessGovernanceMode:   h.GovernanceMode,
			AgentHarnessMCPBridgeEnabled: h.TuringMCPBridgeEnabled,
			AgentHarnessEphemeralSession: h.EphemeralSessionMode,
		},
	})
	if err != nil {
		t.Fatalf("EnqueueUserMessage: %v", err)
	}

	// 1) Plain local LLM worker MUST NOT claim a harness job.
	plainJob, err := repo.ClaimNextCompatibleJobWithReserve(ctx, "general_assistant", "worker-local", 2, 0, time.Minute, &WorkerRoutingCapabilities{
		Models:                      []RoutingModelCapability{{Provider: backendegress.LocalProvider, EngineID: "ollama", Model: "qwen2.5:7b", MaxContextTokens: 8192}},
		MaxConcurrentRuns:           2,
		RemoteEgressDecisionVersion: RunEgressDecisionVersion,
		TeamProtocolVersion:         1,
		AgentHarnessEnabled:         true,
	}, nil)
	if err != nil || plainJob.JobID != "" {
		t.Fatalf("plain worker claimed %+v (err=%v), want none", plainJob, err)
	}

	// 2) Harness worker with mismatched vendor or transport MUST NOT claim even when profile_id matches.
	mismatchVendorJob, err := repo.ClaimNextCompatibleJobWithReserve(ctx, "general_assistant", "worker-wrong-vendor", 2, 0, time.Minute, &WorkerRoutingCapabilities{
		MaxConcurrentRuns:           2,
		RemoteEgressDecisionVersion: RunEgressDecisionVersion,
		TeamProtocolVersion:         1,
		SupportsAgentHarnesses:      true,
		AgentHarnessEnabled:         true,
		AdvertisedHarnessProfiles: []AdvertisedHarnessProfile{{
			ProfileID:             "claude-local",
			Vendor:                backendegress.HarnessVendorCodex,
			Transport:             backendegress.HarnessTransportCLIExec,
			DisplayName:           "Mismatched Vendor",
			SupportsTuringMCPOnly: true,
		}},
	}, nil)
	if err != nil || mismatchVendorJob.JobID != "" {
		t.Fatalf("worker with mismatched vendor claimed %+v (err=%v), want none", mismatchVendorJob, err)
	}

	// 3) Harness worker with SupportsTuringMCPOnly=false MUST NOT claim a turing_mcp_only job.
	weakGovJob, err := repo.ClaimNextCompatibleJobWithReserve(ctx, "general_assistant", "worker-weak-gov", 2, 0, time.Minute, &WorkerRoutingCapabilities{
		MaxConcurrentRuns:           2,
		RemoteEgressDecisionVersion: RunEgressDecisionVersion,
		TeamProtocolVersion:         1,
		SupportsAgentHarnesses:      true,
		AgentHarnessEnabled:         true,
		AdvertisedHarnessProfiles: []AdvertisedHarnessProfile{{
			ProfileID:             "claude-local",
			Vendor:                backendegress.HarnessVendorClaude,
			Transport:             backendegress.HarnessTransportCLIExec,
			DisplayName:           "Claude",
			SupportsTuringMCPOnly: false,
		}},
	}, nil)
	if err != nil || weakGovJob.JobID != "" {
		t.Fatalf("worker without SupportsTuringMCPOnly claimed %+v (err=%v), want none", weakGovJob, err)
	}

	// 3b) Harness worker with SupportsMCPBridge=false MUST NOT claim a
	// turing_mcp_bridge_enabled=true job.
	noBridgeJob, err := repo.ClaimNextCompatibleJobWithReserve(ctx, "general_assistant", "worker-no-bridge", 2, 0, time.Minute, &WorkerRoutingCapabilities{
		MaxConcurrentRuns:           2,
		RemoteEgressDecisionVersion: RunEgressDecisionVersion,
		TeamProtocolVersion:         1,
		SupportsAgentHarnesses:      true,
		AgentHarnessEnabled:         true,
		AdvertisedHarnessProfiles: []AdvertisedHarnessProfile{{
			ProfileID:             "claude-local",
			Vendor:                backendegress.HarnessVendorClaude,
			Transport:             backendegress.HarnessTransportCLIExec,
			DisplayName:           "Claude",
			SupportsTuringMCPOnly: true,
			SupportsMCPBridge:     false,
		}},
	}, nil)
	if err != nil || noBridgeJob.JobID != "" {
		t.Fatalf("worker without SupportsMCPBridge claimed %+v (err=%v), want none", noBridgeJob, err)
	}

	// 4) Harness worker when AgentHarnessEnabled=false MUST NOT claim.
	disabledFlagJob, err := repo.ClaimNextCompatibleJobWithReserve(ctx, "general_assistant", "worker-flag-off", 2, 0, time.Minute, &WorkerRoutingCapabilities{
		MaxConcurrentRuns:           2,
		RemoteEgressDecisionVersion: RunEgressDecisionVersion,
		TeamProtocolVersion:         1,
		SupportsAgentHarnesses:      true,
		AgentHarnessEnabled:         false,
		AdvertisedHarnessProfiles: []AdvertisedHarnessProfile{{
			ProfileID:             "claude-local",
			Vendor:                backendegress.HarnessVendorClaude,
			Transport:             backendegress.HarnessTransportCLIExec,
			DisplayName:           "Claude",
			SupportsTuringMCPOnly: true,
			SupportsMCPBridge:     true,
		}},
	}, nil)
	if err != nil || disabledFlagJob.JobID != "" {
		t.Fatalf("worker with flag off claimed %+v (err=%v), want none", disabledFlagJob, err)
	}

	// 5) Matching harness worker advertising SupportsMCPBridge=true claims cleanly and preserves AgentHarness target.
	claimed, err := repo.ClaimNextCompatibleJobWithReserve(ctx, "general_assistant", "worker-harness", 2, 0, time.Minute, &WorkerRoutingCapabilities{
		MaxConcurrentRuns:           2,
		RemoteEgressDecisionVersion: RunEgressDecisionVersion,
		TeamProtocolVersion:         1,
		SupportsAgentHarnesses:      true,
		AgentHarnessEnabled:         true,
		AdvertisedHarnessProfiles: []AdvertisedHarnessProfile{{
			ProfileID:             "claude-local",
			Vendor:                backendegress.HarnessVendorClaude,
			Transport:             backendegress.HarnessTransportCLIExec,
			DisplayName:           "Claude",
			SupportsTuringMCPOnly: true,
			SupportsMCPBridge:     true,
		}},
	}, nil)
	if err != nil {
		t.Fatalf("matching harness worker claim failed: %v", err)
	}
	if claimed.JobID != enqueued.JobID || claimed.AgentHarness == nil || claimed.AgentHarness.ProfileID != "claude-local" {
		t.Fatalf("claimed = %+v, want job %s with profile claude-local", claimed, enqueued.JobID)
	}
}
