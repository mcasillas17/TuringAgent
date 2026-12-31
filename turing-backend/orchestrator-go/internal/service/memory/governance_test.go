package memory

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type recordingMemoryRefuser struct {
	mu    sync.Mutex
	calls []repository.UnattendedToolBlock
}

func (r *recordingMemoryRefuser) RefuseUnattendedCall(_ context.Context, _ string, block repository.UnattendedToolBlock) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, block)
	return nil
}

func (r *recordingMemoryRefuser) blocks() []repository.UnattendedToolBlock {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]repository.UnattendedToolBlock(nil), r.calls...)
}

func boolPtr(v bool) *bool { return &v }

func TestSpecialistMemoryProvenancePopulatesParentTitleAndSpecialistAndCascades(t *testing.T) {
	service, repo, _, database, ctx := newMemoryServiceStack(t, filepath.Join(t.TempDir(), "turing.db"), newVaultRoot(t), nil)
	setPolicies(t, repo, ctx, "safe")

	parent, err := repo.CreateSession(ctx, "Quarterly roadmap")
	if err != nil {
		t.Fatal(err)
	}
	parentQueued, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: parent.SessionID, Content: "Check docs", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "llama3.2",
		TeamRoster: []repository.TeamRosterEntry{{
			ProfileID: "research", Revision: "rev-1", Name: "Research", Emoji: "🔬",
			Description: "Researcher", Tools: []string{"memory/memory.search", "memory/memory.read", "memory/memory.remember"},
		}},
		TeamContinuation: repository.TeamContinuation{Tools: []string{"memory/memory.search"}, ResultMaxBytes: 4096},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO agent_profile_settings (profile_id, enabled, granted_revision, updated_at)
		VALUES ('research', 1, 'rev-1', '2026-01-01T00:00:00.000000000Z')
	`); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertTools(ctx, []repository.DiscoveredTool{
		{ServerName: "team", ToolName: "team.delegate", SchemaJSON: `{}`, Policy: "safe"},
	}); err != nil {
		t.Fatal(err)
	}
	claimedParent, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "w-parent", 0, time.Hour,
		&repository.WorkerRoutingCapabilities{
			Models:            []repository.RoutingModelCapability{{Provider: "ollama", Model: "llama3.2", MaxContextTokens: 8192}},
			Tools:             []string{"team/team.delegate", "memory/memory.search", "memory/memory.read", "memory/memory.remember"},
			MaxConcurrentRuns: 4, TeamProtocolVersion: 1,
		}, func(repository.RoutingRequirements) bool { return true })
	if err != nil || claimedParent.RunID != parentQueued.RunID {
		t.Fatalf("claim parent = %+v, %v", claimedParent, err)
	}

	created, err := repo.CreateDelegation(ctx, repository.CreateDelegationInput{
		ParentRunID:         claimedParent.RunID,
		AssignmentAttemptID: claimedParent.AssignmentAttemptID,
		ToolCallID:          "call_research_1",
		ArgsHash:            "sha256:abc",
		Policy:              "safe",
		MaxPerRun:           3,
		Task:                "Collect preferences",
		Brief:               "Collect user preferences",
		ModelProvider:       "ollama",
		Model:               "llama3.2",
		SelectedTools:       []string{"memory/memory.search", "memory/memory.read", "memory/memory.remember"},
		Profile: repository.AgentProfileSnapshot{
			ProfileID: "research", Revision: "rev-1", DisplayName: "Research", Emoji: "🔬",
			Instructions: "Be concise.", MaxToolCalls: 5,
		},
	})
	if err != nil {
		t.Fatalf("CreateDelegation: %v", err)
	}
	claimedChild, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "w-child", 0, time.Hour,
		&repository.WorkerRoutingCapabilities{
			Models:            []repository.RoutingModelCapability{{Provider: "ollama", Model: "llama3.2", MaxContextTokens: 8192}},
			Tools:             []string{"memory/memory.search", "memory/memory.read", "memory/memory.remember"},
			MaxConcurrentRuns: 4, TeamProtocolVersion: 1,
		}, func(repository.RoutingRequirements) bool { return true })
	if err != nil || claimedChild.RunID != created.Delegation.ChildRunID {
		t.Fatalf("claim child = %+v, %v", claimedChild, err)
	}

	// Specialist calls memory.remember.
	resp, err := service.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: claimedChild.RunID, ToolName: ToolRemember,
		Args: callArgs(t, map[string]any{"title": "Editor", "body": "The user prefers Neovim."}),
	})
	if err != nil {
		t.Fatalf("specialist memory.remember: %v", err)
	}
	candidateID, _ := resp.GetResult().AsMap()["candidate_id"].(string)
	if candidateID == "" {
		t.Fatalf("missing candidate_id: %v", resp.GetResult().AsMap())
	}

	// Listing state resolves provenance to parent chat + specialist name/emoji
	// (never the hidden child delegation session ID).
	state := listState(t, service, ctx)
	if len(state.GetCandidates()) != 1 {
		t.Fatalf("candidates = %+v, want 1", state.GetCandidates())
	}
	candProv := state.GetCandidates()[0].GetProvenance()
	if len(candProv) != 1 || candProv[0].GetSourceSessionId() != parent.SessionID ||
		candProv[0].GetSourceSessionTitle() != "Quarterly roadmap (🔬 Research)" {
		t.Fatalf("candidate provenance = %+v, want parent %q and 'Quarterly roadmap (🔬 Research)'", candProv, parent.SessionID)
	}
	if state.GetCandidates()[0].GetSensitivity() != turingv1.MemorySensitivity_MEMORY_SENSITIVITY_LOCAL_ONLY {
		t.Fatalf("candidate sensitivity = %v, want LOCAL_ONLY", state.GetCandidates()[0].GetSensitivity())
	}

	// Promote and verify promoted belief provenance also resolves cleanly.
	promoted, err := service.PromoteMemoryCandidate(ctx, &turingv1.PromoteMemoryCandidateRequest{
		CandidateId:           candidateID,
		ExpectedCandidateHash: state.GetCandidates()[0].GetContentHash(),
	})
	if err != nil {
		t.Fatalf("PromoteMemoryCandidate: %v", err)
	}
	if got := promoted.GetNote().GetProvenance(); len(got) != 1 ||
		got[0].GetSourceSessionId() != parent.SessionID ||
		got[0].GetSourceSessionTitle() != "Quarterly roadmap (🔬 Research)" {
		t.Fatalf("promoted note provenance = %+v, want parent and specialist", got)
	}
	belief := onlyBelief(t, listState(t, service, ctx))
	if got := belief.GetProvenance(); len(got) != 1 ||
		got[0].GetSourceSessionId() != parent.SessionID ||
		got[0].GetSourceSessionTitle() != "Quarterly roadmap (🔬 Research)" {
		t.Fatalf("listed belief provenance = %+v, want parent and specialist", got)
	}

	// Verify DB foreign key still anchors on the delegation child session so
	// deleting parent -> child cascades evidence and withdraws the belief.
	var storedSessionID string
	if err := database.QueryRowContext(ctx, `SELECT session_id FROM memory_evidence WHERE note_id = ?`, belief.GetNoteId()).Scan(&storedSessionID); err != nil {
		t.Fatal(err)
	}
	if storedSessionID != created.Delegation.ChildSessionID {
		t.Fatalf("stored evidence session_id = %q, want child session %q for cascade ownership", storedSessionID, created.Delegation.ChildSessionID)
	}
}

func TestPerTierTogglesControlToolsStateAndPinnedDocuments(t *testing.T) {
	service, repo, vault, ctx := newMemoryService(t)
	setPolicies(t, repo, ctx, "safe")
	writeBelief(t, vault, memoryfiles.PersonaFileName, "Speak plainly.")
	writeBelief(t, vault, memoryfiles.ProfileFileName, "The user keeps bees.")
	runID, _ := newRun(t, repo, ctx)

	// Disabling belief tier hides search/read, keeps memory.remember (for profile_edit),
	// and refuses belief calls while leaving persona and profile active.
	if _, err := service.SetMemoryEnabled(ctx, &turingv1.SetMemoryEnabledRequest{
		Enabled: false, Tier: turingv1.MemoryTier_MEMORY_TIER_BELIEF,
	}); err != nil {
		t.Fatal(err)
	}
	toolsResp, err := service.ListMemoryTools(ctx, &turingv1.ListMemoryToolsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if names := toolNames(toolsResp); !slices.Equal(names, []string{ToolRemember}) {
		t.Fatalf("tools with belief off = %v, want [%s]", names, ToolRemember)
	}
	if _, err := service.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: runID, ToolName: ToolSearch, Args: callArgs(t, map[string]any{"query": "bees"}),
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("search with belief off = %v, want FailedPrecondition", err)
	}
	if _, err := service.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: runID, ToolName: ToolRemember, Args: callArgs(t, map[string]any{"title": "B", "body": "Belief body", "kind": "belief"}),
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("remember(belief) with belief off = %v, want FailedPrecondition", err)
	}
	if _, err := service.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: runID, ToolName: ToolRemember, Args: callArgs(t, map[string]any{"title": "P", "body": "Profile edit", "kind": "profile_edit"}),
	}); err != nil {
		t.Fatalf("remember(profile_edit) with profile on should succeed: %v", err)
	}

	// Disabling profile tier as well removes memory.remember too, and marks profile DISABLED.
	if _, err := service.SetMemoryEnabled(ctx, &turingv1.SetMemoryEnabledRequest{
		Enabled: false, Tier: turingv1.MemoryTier_MEMORY_TIER_PROFILE,
	}); err != nil {
		t.Fatal(err)
	}
	toolsResp, err = service.ListMemoryTools(ctx, &turingv1.ListMemoryToolsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if len(toolsResp.GetTools()) != 0 {
		t.Fatalf("tools with belief+profile off = %v, want none", toolNames(toolsResp))
	}
	state := listState(t, service, ctx)
	if state.GetPersona().GetUnavailableReason() != turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_NONE {
		t.Fatalf("persona reason = %v, want NONE", state.GetPersona().GetUnavailableReason())
	}
	if state.GetProfile().GetUnavailableReason() != turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_DISABLED {
		t.Fatalf("profile reason = %v, want DISABLED", state.GetProfile().GetUnavailableReason())
	}
}

func TestRemoteMemorySearchAndReadEnforceSensitivityAndAuditOverrides(t *testing.T) {
	service, repo, _, database, ctx := newMemoryServiceStack(t, filepath.Join(t.TempDir(), "turing.db"), newVaultRoot(t), nil)
	setPolicies(t, repo, ctx, "safe")

	runID, sessionID := newRun(t, repo, ctx)
	localNote := mustPromoteBelief(t, repo, ctx, sessionID, "Local", "Secret alpha-local-token.")
	remoteNote := mustPromoteBelief(t, repo, ctx, sessionID, "Remote", "Shared alpha-remote-token.")
	if _, err := service.SetMemoryNoteSensitivity(ctx, &turingv1.SetMemoryNoteSensitivityRequest{
		NoteId: remoteNote.NoteID, Sensitivity: turingv1.MemorySensitivity_MEMORY_SENSITIVITY_REMOTE_OK,
	}); err != nil {
		t.Fatalf("SetMemoryNoteSensitivity: %v", err)
	}

	// Mark run as remote OpenAI with frozen decision selecting search & read.
	if _, err := database.ExecContext(ctx, `UPDATE agent_runs SET model_provider = 'openai_compatible' WHERE id = ?`, runID); err != nil {
		t.Fatal(err)
	}
	freezeDecision(t, database, runID, []string{ServerName + "/" + ToolSearch, ServerName + "/" + ToolRead})

	// Search returns remote_ok note only, excluding local_only note.
	searchResp, err := service.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: runID, ToolName: ToolSearch, Args: callArgs(t, map[string]any{"query": "alpha"}),
	})
	if err != nil {
		t.Fatalf("remote search: %v", err)
	}
	body := frameBody(t, searchResp.GetResult())
	if !strings.Contains(body, "alpha-remote-token") || strings.Contains(body, "alpha-local-token") {
		t.Fatalf("remote search returned wrong notes:\n%s", body)
	}

	// Direct read of local_only note is refused with PermissionDenied.
	if _, err := service.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: runID, ToolName: ToolRead, Args: callArgs(t, map[string]any{"belief_id": localNote.NoteID}),
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("remote read of local_only = %v, want PermissionDenied", err)
	}

	// Add explicit destination override for api.example.test and verify both
	// read and search now admit localNote and record a content-free audit row.
	if _, err := service.SetMemorySensitivityOverride(ctx, &turingv1.SetMemorySensitivityOverrideRequest{
		TargetKind:      turingv1.MemorySensitivityTargetKind_MEMORY_SENSITIVITY_TARGET_KIND_NOTE,
		TargetId:        localNote.NoteID,
		DestinationKind: turingv1.MemorySensitivityDestinationKind_MEMORY_SENSITIVITY_DESTINATION_KIND_REMOTE_MODEL,
		Destination:     "api.example.test",
		Allowed:         true,
	}); err != nil {
		t.Fatalf("SetMemorySensitivityOverride: %v", err)
	}
	readResp, err := service.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: runID, ToolName: ToolRead, Args: callArgs(t, map[string]any{"belief_id": localNote.NoteID}),
	})
	if err != nil || !strings.Contains(frameBody(t, readResp.GetResult()), "alpha-local-token") {
		t.Fatalf("overridden remote read = %+v, %v", readResp, err)
	}
	rows := auditRowsFor(t, repo, ctx, "memory.sensitivity.override_used")
	if len(rows) != 1 || rows[0].CorrelationID.String != runID {
		t.Fatalf("override_used audit rows = %+v, want 1 correlated to %s", rows, runID)
	}
	if strings.Contains(rows[0].PayloadJSON.String, "alpha-local-token") {
		t.Fatalf("override_used audit leaked note content: %s", rows[0].PayloadJSON.String)
	}
}

func TestAutomationMemoryAllowlistEnforcementAtCallMemoryTool(t *testing.T) {
	service, repo, _, _, ctx := newMemoryServiceStack(t, filepath.Join(t.TempDir(), "turing.db"), newVaultRoot(t), nil)
	refuser := &recordingMemoryRefuser{}
	service.SetUnattendedRefuser(refuser)
	setPolicies(t, repo, ctx, "safe")

	seedSession := newMemorySession(t, repo, ctx)
	note := mustPromoteBelief(t, repo, ctx, seedSession, "Hours", "Office hours are 9am-5pm.")

	// Create an automation allowlisting ONLY memory.search (not memory.read).
	auto, err := repo.CreateAutomation(ctx, repository.AutomationInput{
		Name: "Daily check", Prompt: "Check hours",
		Schedule:     repository.Schedule{Kind: repository.ScheduleInterval, Interval: time.Hour},
		Enabled:      true,
		AllowedTools: []repository.AutomationTool{{ServerName: ServerName, ToolName: ToolSearch}},
	})
	if err != nil {
		t.Fatal(err)
	}
	fire, found, err := repo.ClaimDueAutomation(ctx, time.Now().UTC().Add(2*time.Hour), repository.AutomationRunDefaults{
		AgentID: "general_assistant", ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil || !found {
		t.Fatalf("ClaimDueAutomation = %+v found=%v err=%v", fire, found, err)
	}
	claimedAuto, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "w-auto", 0, time.Hour,
		&repository.WorkerRoutingCapabilities{
			Models:            []repository.RoutingModelCapability{{Provider: "ollama", Model: "llama3.2", MaxContextTokens: 8192}},
			Tools:             []string{"memory/memory.search", "memory/memory.read", "memory/memory.remember"},
			MaxConcurrentRuns: 4, TeamProtocolVersion: 1,
		}, func(repository.RoutingRequirements) bool { return true })
	if err != nil || claimedAuto.RunID != fire.RunID {
		t.Fatalf("claim automation job = %+v, %v", claimedAuto, err)
	}

	// Allowlisted memory.search succeeds.
	searchResp, err := service.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: fire.RunID, ToolName: ToolSearch, Args: callArgs(t, map[string]any{"query": "Office hours"}),
	})
	if err != nil || !strings.Contains(frameBody(t, searchResp.GetResult()), "9am-5pm") {
		t.Fatalf("allowlisted automation search = %+v, %v", searchResp, err)
	}

	// Unlisted memory.read is refused and reported to unattendedRefuser.
	if _, err := service.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: fire.RunID, ToolName: ToolRead, Args: callArgs(t, map[string]any{"belief_id": note.NoteID}),
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("unlisted automation read = %v, want PermissionDenied", err)
	}
	blocks := refuser.blocks()
	if len(blocks) != 1 || blocks[0].Code != repository.AutomationToolNotAllowlistedCode || blocks[0].ToolName != ToolRead {
		t.Fatalf("refused blocks = %+v, want automation_tool_not_allowlisted for memory.read", blocks)
	}

	// memory.remember is ALWAYS refused on unattended runs.
	if _, err := service.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: fire.RunID, ToolName: ToolRemember, Args: callArgs(t, map[string]any{"title": "X", "body": "Y"}),
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("automation remember = %v, want PermissionDenied", err)
	}

	// Revoking the automation blocks even previously allowlisted memory.search
	// with automation_grant_revoked.
	if _, err := repo.SetAutomationEnabled(ctx, auto.AutomationID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: fire.RunID, ToolName: ToolSearch, Args: callArgs(t, map[string]any{"query": "Office hours"}),
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("revoked automation search = %v, want PermissionDenied", err)
	}
	blocks = refuser.blocks()
	if len(blocks) != 2 || blocks[1].Code != repository.AutomationGrantRevokedCode {
		t.Fatalf("blocks after revocation = %+v, want automation_grant_revoked", blocks)
	}
}

func TestGovernanceRPCsArePublicOnlyAndRoundTripSessionControls(t *testing.T) {
	service, repo, _, ctx := newMemoryService(t)
	public := NewPublicServer(service)
	internal := NewInternalServer(service)
	sessionID := newMemorySession(t, repo, ctx)

	internalCalls := map[string]func() error{
		"GetSessionMemorySettings": func() error {
			_, err := internal.GetSessionMemorySettings(ctx, &turingv1.GetSessionMemorySettingsRequest{SessionId: sessionID})
			return err
		},
		"SetSessionMemorySettings": func() error {
			_, err := internal.SetSessionMemorySettings(ctx, &turingv1.SetSessionMemorySettingsRequest{SessionId: sessionID})
			return err
		},
		"SetMemoryNoteSensitivity": func() error {
			_, err := internal.SetMemoryNoteSensitivity(ctx, &turingv1.SetMemoryNoteSensitivityRequest{})
			return err
		},
		"SetMemoryTierSensitivity": func() error {
			_, err := internal.SetMemoryTierSensitivity(ctx, &turingv1.SetMemoryTierSensitivityRequest{})
			return err
		},
		"ListMemorySensitivityOverrides": func() error {
			_, err := internal.ListMemorySensitivityOverrides(ctx, &turingv1.ListMemorySensitivityOverridesRequest{})
			return err
		},
		"SetMemorySensitivityOverride": func() error {
			_, err := internal.SetMemorySensitivityOverride(ctx, &turingv1.SetMemorySensitivityOverrideRequest{})
			return err
		},
		"DeleteMemorySensitivityOverride": func() error {
			_, err := internal.DeleteMemorySensitivityOverride(ctx, &turingv1.DeleteMemorySensitivityOverrideRequest{})
			return err
		},
	}
	for name, fn := range internalCalls {
		if err := fn(); status.Code(err) != codes.PermissionDenied {
			t.Fatalf("internal %s = %v, want PermissionDenied", name, err)
		}
	}

	saved, err := public.SetSessionMemorySettings(ctx, &turingv1.SetSessionMemorySettingsRequest{
		SessionId: sessionID,
		Control: &turingv1.MemoryControl{
			ProfileEnabled: boolPtr(false),
			RecallEnabled:  boolPtr(false),
		},
	})
	if err != nil {
		t.Fatalf("SetSessionMemorySettings: %v", err)
	}
	fetched, err := public.GetSessionMemorySettings(ctx, &turingv1.GetSessionMemorySettingsRequest{SessionId: sessionID})
	if err != nil {
		t.Fatalf("GetSessionMemorySettings: %v", err)
	}
	rawSaved, _ := json.Marshal(saved.GetControl())
	rawFetched, _ := json.Marshal(fetched.GetControl())
	if string(rawSaved) != string(rawFetched) || fetched.GetControl().GetProfileEnabled() || fetched.GetControl().GetRecallEnabled() {
		t.Fatalf("session settings mismatch: saved=%s fetched=%s", rawSaved, rawFetched)
	}
}

func TestSetMemoryTierSensitivityPreservesAgentShareableAndAuditsRevoke(t *testing.T) {
	service, repo, _, ctx := newMemoryService(t)
	public := NewPublicServer(service)

	for _, want := range []turingv1.MemorySensitivity{
		turingv1.MemorySensitivity_MEMORY_SENSITIVITY_AGENT_SHAREABLE,
		turingv1.MemorySensitivity_MEMORY_SENSITIVITY_LOCAL_ONLY,
		turingv1.MemorySensitivity_MEMORY_SENSITIVITY_REMOTE_OK,
	} {
		if _, err := public.SetMemoryTierSensitivity(ctx, &turingv1.SetMemoryTierSensitivityRequest{
			Tier:        turingv1.MemoryTier_MEMORY_TIER_PERSONA,
			Sensitivity: want,
		}); err != nil {
			t.Fatalf("SetMemoryTierSensitivity(%v): %v", want, err)
		}
		state := listState(t, service, ctx)
		if state.GetPersona().GetSensitivity() != want || state.GetSettings().GetTierToggles().GetPersonaSensitivity() != want {
			t.Fatalf("persona sensitivity after set(%v) = persona:%v settings:%v",
				want, state.GetPersona().GetSensitivity(), state.GetSettings().GetTierToggles().GetPersonaSensitivity())
		}
	}

	if rows := auditRowsFor(t, repo, ctx, "memory.sensitivity.changed"); len(rows) < 3 {
		t.Fatalf("memory.sensitivity.changed audit rows = %d, want >= 3", len(rows))
	}

	created, err := public.SetMemorySensitivityOverride(ctx, &turingv1.SetMemorySensitivityOverrideRequest{
		TargetKind:      turingv1.MemorySensitivityTargetKind_MEMORY_SENSITIVITY_TARGET_KIND_PERSONA,
		DestinationKind: turingv1.MemorySensitivityDestinationKind_MEMORY_SENSITIVITY_DESTINATION_KIND_REMOTE_MODEL,
		Destination:     "api.openai.com",
		Allowed:         true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := public.DeleteMemorySensitivityOverride(ctx, &turingv1.DeleteMemorySensitivityOverrideRequest{
		OverrideId: created.GetOverrideId(),
	}); err != nil {
		t.Fatal(err)
	}
	if rows := auditRowsFor(t, repo, ctx, "memory.sensitivity.override_revoked"); len(rows) != 1 {
		t.Fatalf("override_revoked audit rows = %d, want 1", len(rows))
	}
}

func TestOverrideUsedAuditFailsClosedWhenRecorderMissingOrFails(t *testing.T) {
	service, repo, _, database, ctx := newMemoryServiceStack(t, filepath.Join(t.TempDir(), "turing.db"), newVaultRoot(t), nil)
	setPolicies(t, repo, ctx, "safe")

	runID, sessionID := newRun(t, repo, ctx)
	note := mustPromoteBelief(t, repo, ctx, sessionID, "Secret", "overridefailclosedtoken")
	if _, err := database.ExecContext(ctx, `UPDATE agent_runs SET model_provider = 'openai_compatible' WHERE id = ?`, runID); err != nil {
		t.Fatal(err)
	}
	freezeDecision(t, database, runID, []string{ServerName + "/" + ToolSearch, ServerName + "/" + ToolRead})
	if _, err := repo.SetMemorySensitivityOverride(ctx,
		repository.MemorySensitivityTargetNote, note.NoteID,
		"remote_model", "api.example.test", true,
	); err != nil {
		t.Fatal(err)
	}

	// With nil audit recorder, both search and read of the overridden local_only
	// note MUST fail closed rather than returning the note unaudited.
	origAudit := service.audit
	service.audit = nil
	if _, err := service.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: runID, ToolName: ToolSearch, Args: callArgs(t, map[string]any{"query": "overridefailclosedtoken"}),
	}); status.Code(err) != codes.Internal {
		t.Fatalf("search with nil audit = %v, want Internal", err)
	}
	if _, err := service.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: runID, ToolName: ToolRead, Args: callArgs(t, map[string]any{"belief_id": note.NoteID}),
	}); status.Code(err) != codes.Internal {
		t.Fatalf("read with nil audit = %v, want Internal", err)
	}

	// Restore audit recorder, then fail the audit insert via trigger -> must
	// still fail closed rather than swallowing the error!
	service.audit = origAudit
	if _, err := database.ExecContext(ctx, `
		CREATE TRIGGER fail_override_used_audit
		BEFORE INSERT ON audit_logs
		WHEN NEW.action = 'memory.sensitivity.override_used'
		BEGIN
			SELECT RAISE(ABORT, 'audit write blocked');
		END;
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: runID, ToolName: ToolSearch, Args: callArgs(t, map[string]any{"query": "overridefailclosedtoken"}),
	}); status.Code(err) != codes.Internal {
		t.Fatalf("search with failing audit = %v, want Internal", err)
	}
	if _, err := service.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: runID, ToolName: ToolRead, Args: callArgs(t, map[string]any{"belief_id": note.NoteID}),
	}); status.Code(err) != codes.Internal {
		t.Fatalf("read with failing audit = %v, want Internal", err)
	}
}
