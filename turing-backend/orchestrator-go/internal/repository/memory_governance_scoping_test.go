package repository

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
)

func boolPtr(v bool) *bool { return &v }

func TestResolveMemoryProvenanceSessionsResolvesChatsAndDelegationSpecialists(t *testing.T) {
	f := newDelegationFixture(t)
	created, err := f.repo.CreateDelegation(f.ctx, f.input("call_prov"))
	if err != nil {
		t.Fatalf("CreateDelegation: %v", err)
	}
	if _, err := f.repo.RenameSession(f.ctx, f.parent.SessionID, "Trip planning"); err != nil {
		t.Fatalf("RenameSession: %v", err)
	}
	untitled, err := f.repo.CreateSession(f.ctx, "")
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	resolved, err := f.repo.ResolveMemoryProvenanceSessions(f.ctx, []string{
		f.parent.SessionID,
		created.Delegation.ChildSessionID,
		untitled.SessionID,
		"sess_missing",
	})
	if err != nil {
		t.Fatalf("ResolveMemoryProvenanceSessions: %v", err)
	}
	if got := resolved[f.parent.SessionID]; got.DisplaySessionID != f.parent.SessionID || got.DisplayTitle != "Trip planning" {
		t.Fatalf("parent provenance = %+v, want parent id and Trip planning", got)
	}
	if got := resolved[created.Delegation.ChildSessionID]; got.DisplaySessionID != f.parent.SessionID || got.DisplayTitle != "Trip planning (🔬 Research)" {
		t.Fatalf("delegation provenance = %+v, want parent id and 'Trip planning (🔬 Research)'", got)
	}
	if got := resolved[untitled.SessionID]; got.DisplaySessionID != untitled.SessionID || got.DisplayTitle != "" {
		t.Fatalf("untitled provenance = %+v, want empty title", got)
	}
	if _, found := resolved["sess_missing"]; found {
		t.Fatalf("missing session should not appear in resolved map")
	}

	// Starting deletion on the parent conversation immediately blocks
	// requireActiveSessionTx on its delegation child too.
	if _, err := f.repo.BeginSessionDeletion(f.ctx, f.parent.SessionID); err != nil {
		t.Fatalf("BeginSessionDeletion: %v", err)
	}
	if err := requireActiveSessionTx(f.ctx, f.repo.db, created.Delegation.ChildSessionID); !errors.Is(err, ErrSessionDeleting) {
		t.Fatalf("child requireActiveSessionTx while parent deleting = %v, want ErrSessionDeleting", err)
	}
}

func TestPerTierSessionAndTurnMemoryControlsEnforceGlobalCeiling(t *testing.T) {
	repo, vault, _ := newMemoryTestRepo(t)
	ctx := context.Background()
	writePin(t, vault, memoryfiles.PersonaFileName, "Speak plainly.")
	writePin(t, vault, memoryfiles.ProfileFileName, "The user keeps chickens.")

	session, err := repo.CreateSession(ctx, "Scoped")
	if err != nil {
		t.Fatal(err)
	}

	// Turning off profile globally leaves persona and belief active.
	changed, err := repo.SetMemoryTierEnabled(ctx, MemoryTierProfile, false)
	if err != nil || !changed {
		t.Fatalf("SetMemoryTierEnabled(profile, false) = %v, %v", changed, err)
	}
	settings, err := repo.MemorySettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !settings.Enabled || !settings.PersonaActive() || settings.ProfileActive() || !settings.BeliefActive() {
		t.Fatalf("settings = %+v, want only profile disabled", settings)
	}

	// Session override disabling recall and trying to re-enable profile:
	// global profile disable remains a hard ceiling.
	saved, err := repo.SetSessionMemorySettings(ctx, session.SessionID, MemoryControl{
		ProfileEnabled: boolPtr(true),
		RecallEnabled:  boolPtr(false),
	})
	if err != nil {
		t.Fatal(err)
	}
	if saved.Control.RecallEnabled == nil || *saved.Control.RecallEnabled {
		t.Fatalf("saved control = %+v", saved.Control)
	}

	policy, err := repo.ResolveSessionMemoryPolicy(ctx, session.SessionID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !policy.Persona || policy.Profile || !policy.Belief || policy.Recall {
		t.Fatalf("policy = %+v, want persona=true profile=false belief=true recall=false", policy)
	}

	// Per-turn incognito (enabled=false) turns off all channels for that turn.
	turnOff := &MemoryControl{Enabled: boolPtr(false)}
	turnPolicy, err := repo.ResolveSessionMemoryPolicy(ctx, session.SessionID, turnOff)
	if err != nil {
		t.Fatal(err)
	}
	if turnPolicy.Persona || turnPolicy.Profile || turnPolicy.Belief || turnPolicy.Recall {
		t.Fatalf("turnPolicy = %+v, want all channels disabled", turnPolicy)
	}

	// Enqueue with recall disabled sets skipAutomaticRecall and requires
	// team protocol version 1.
	enqueued, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: "hello", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatalf("EnqueueUserMessage: %v", err)
	}
	frozenPolicy, found, err := repo.RunMemoryPolicy(ctx, enqueued.RunID)
	if err != nil || !found || frozenPolicy != policy {
		t.Fatalf("RunMemoryPolicy = %+v found=%v err=%v, want %+v", frozenPolicy, found, err, policy)
	}
	worker := localWorkerAt(1)
	job, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "w1", 0, time.Hour, worker, func(RoutingRequirements) bool { return true })
	if err != nil || job.RunID != enqueued.RunID {
		t.Fatalf("claim = %+v, %v", job, err)
	}
	if !job.SkipAutomaticRecall || job.MinimumTeamProtocolVersion != 1 {
		t.Fatalf("job skipRecall=%v minProto=%d, want true and 1", job.SkipAutomaticRecall, job.MinimumTeamProtocolVersion)
	}
	if job.PinnedPersona == nil || job.PinnedPersona.Withheld || job.PinnedPersona.Body != "Speak plainly." {
		t.Fatalf("pinned persona = %+v, want active persona", job.PinnedPersona)
	}
	if job.PinnedProfile == nil || !job.PinnedProfile.Withheld || job.PinnedProfile.Body != "" {
		t.Fatalf("pinned profile = %+v, want withheld profile", job.PinnedProfile)
	}

	// Request fingerprint distinguishes different MemoryControl values.
	fpA, err := EnqueueRequestFingerprint(EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: "same", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "llama3.2",
	})
	if err != nil {
		t.Fatal(err)
	}
	fpB, err := EnqueueRequestFingerprint(EnqueueUserMessageInput{
		SessionID: session.SessionID, Content: "same", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "llama3.2", MemoryControl: turnOff,
	})
	if err != nil {
		t.Fatal(err)
	}
	if fpA == fpB {
		t.Fatal("EnqueueRequestFingerprint ignored MemoryControl")
	}
}

func TestSensitivityScopingOverridesAndAuditAreFailClosed(t *testing.T) {
	repo, vault, _ := newMemoryTestRepo(t)
	ctx := context.Background()
	session, err := repo.CreateSession(ctx, "Sensitivity")
	if err != nil {
		t.Fatal(err)
	}

	createAndPromote := func(title, body string) MemoryNote {
		t.Helper()
		cand, err := repo.CreateMemoryCandidate(ctx, CreateMemoryCandidateInput{
			SessionID: session.SessionID, Kind: MemoryCandidateKindBelief, Title: title, Body: body,
		})
		if err != nil {
			t.Fatal(err)
		}
		note, err := repo.PromoteMemoryCandidate(ctx, MemoryCandidateDecision{
			CandidateID: cand.CandidateID, ExpectedCandidateHash: cand.ContentHash,
		})
		if err != nil {
			t.Fatal(err)
		}
		return note
	}

	localNote := createAndPromote("SSN", "Private localonlytoken secret.")
	remoteNote := createAndPromote("Timezone", "User lives in remoteoktoken PST.")
	shareNote := createAndPromote("Language", "User writes agentsharetoken Go.")

	if localNote.Sensitivity != backendegress.SensitivityLocalOnly {
		t.Fatalf("default promoted sensitivity = %q, want local_only", localNote.Sensitivity)
	}
	if _, err := repo.SetMemoryNoteSensitivity(ctx, remoteNote.NoteID, backendegress.SensitivityRemoteOK); err != nil {
		t.Fatalf("SetMemoryNoteSensitivity(remote_ok): %v", err)
	}
	if _, err := repo.SetMemoryNoteSensitivity(ctx, shareNote.NoteID, backendegress.SensitivityAgentShareable); err != nil {
		t.Fatalf("SetMemoryNoteSensitivity(agent_shareable): %v", err)
	}

	// Local search sees local_only; remote_model search excludes local_only;
	// mcp_export and a2a see only agent_shareable.
	localHits, err := repo.SearchMemoryNotesScoped(ctx, "localonlytoken", 10, MemorySearchScope{DestinationKind: backendegress.DestinationLocal})
	if err != nil || len(localHits) != 1 {
		t.Fatalf("local search = %d err=%v, want 1", len(localHits), err)
	}
	remoteLocalHits, err := repo.SearchMemoryNotesScoped(ctx, "localonlytoken", 10, MemorySearchScope{
		DestinationKind: backendegress.DestinationRemoteModel, Destination: "api.openai.com",
	})
	if err != nil || len(remoteLocalHits) != 0 {
		t.Fatalf("remote search for local_only = %d err=%v, want 0", len(remoteLocalHits), err)
	}
	if _, _, err := repo.ReadMemoryBeliefScoped(ctx, localNote.NoteID, MemorySearchScope{
		DestinationKind: backendegress.DestinationRemoteModel, Destination: "api.openai.com",
	}); !errors.Is(err, ErrMemorySensitivityBlocked) {
		t.Fatalf("remote read of local_only = %v, want ErrMemorySensitivityBlocked", err)
	}
	remoteOKHits, err := repo.SearchMemoryNotesScoped(ctx, "remoteoktoken", 10, MemorySearchScope{
		DestinationKind: backendegress.DestinationRemoteModel, Destination: "api.openai.com",
	})
	if err != nil || len(remoteOKHits) != 1 || remoteOKHits[0].OverrideUsed {
		t.Fatalf("remote search for remote_ok = %+v err=%v", remoteOKHits, err)
	}
	mcpRemoteOKHits, err := repo.SearchMemoryNotesScoped(ctx, "remoteoktoken", 10, MemorySearchScope{
		DestinationKind: backendegress.DestinationMCPExport, Destination: "mcp-host-1",
	})
	if err != nil || len(mcpRemoteOKHits) != 0 {
		t.Fatalf("mcp_export search for remote_ok = %d err=%v, want 0", len(mcpRemoteOKHits), err)
	}
	a2aShareHits, err := repo.SearchMemoryNotesScoped(ctx, "agentsharetoken", 10, MemorySearchScope{
		DestinationKind: backendegress.DestinationA2A, Destination: "peer-agent-1",
	})
	if err != nil || len(a2aShareHits) != 1 {
		t.Fatalf("a2a search for agent_shareable = %d err=%v, want 1", len(a2aShareHits), err)
	}

	// Destination-specific override admits local_only ONLY to api.openai.com
	// and never to api.other.example.
	override, err := repo.SetMemorySensitivityOverride(ctx,
		MemorySensitivityTargetNote, localNote.NoteID,
		backendegress.DestinationRemoteModel, "API.OpenAI.com", true,
	)
	if err != nil {
		t.Fatalf("SetMemorySensitivityOverride: %v", err)
	}
	overriddenHits, err := repo.SearchMemoryNotesScoped(ctx, "localonlytoken", 10, MemorySearchScope{
		DestinationKind: backendegress.DestinationRemoteModel, Destination: "api.openai.com",
	})
	if err != nil || len(overriddenHits) != 1 || !overriddenHits[0].OverrideUsed {
		t.Fatalf("overridden remote search = %+v err=%v, want 1 hit with OverrideUsed=true", overriddenHits, err)
	}
	otherDestHits, err := repo.SearchMemoryNotesScoped(ctx, "localonlytoken", 10, MemorySearchScope{
		DestinationKind: backendegress.DestinationRemoteModel, Destination: "api.other.example",
	})
	if err != nil || len(otherDestHits) != 0 {
		t.Fatalf("other destination search = %d err=%v, want 0", len(otherDestHits), err)
	}
	doc, overrideUsed, err := repo.ReadMemoryBeliefScoped(ctx, localNote.NoteID, MemorySearchScope{
		DestinationKind: backendegress.DestinationRemoteModel, Destination: "api.openai.com",
	})
	if err != nil || !overrideUsed || !strings.Contains(doc.Content, "localonlytoken") {
		t.Fatalf("overridden read = %+v overrideUsed=%v err=%v", doc, overrideUsed, err)
	}

	// Audit rows are content-free (never contain note prose).
	var auditPayload string
	if err := repo.db.QueryRowContext(ctx, `
		SELECT payload_json FROM audit_logs WHERE action = 'memory.sensitivity.override_set' AND target = ?
	`, override.OverrideID).Scan(&auditPayload); err != nil {
		t.Fatalf("override audit row: %v", err)
	}
	if strings.Contains(auditPayload, "localonlytoken") {
		t.Fatalf("override audit leaked content: %s", auditPayload)
	}

	// Pinned document marked local_only is withheld on remote egress snapshot
	// unless explicitly overridden for that host.
	writePin(t, vault, memoryfiles.ProfileFileName, "---\nsensitivity: local_only\n---\n\nMedical note.\n")
	remoteSnap, err := repo.EgressMemorySnapshotForRun(ctx, MemoryEgressOptions{
		Policy:      EffectiveMemoryPolicy{Persona: true, Profile: true, Belief: true, Recall: true},
		Remote:      true,
		Destination: "api.openai.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	if remoteSnap.Profile.Available || remoteSnap.Profile.Content != "" {
		t.Fatalf("local_only profile was not withheld on remote snapshot: %+v", remoteSnap.Profile)
	}
	if _, err := repo.SetMemorySensitivityOverride(ctx,
		MemorySensitivityTargetProfile, memoryfiles.ProfileFileName,
		backendegress.DestinationRemoteModel, "api.openai.com", true,
	); err != nil {
		t.Fatal(err)
	}
	overriddenSnap, err := repo.EgressMemorySnapshotForRun(ctx, MemoryEgressOptions{
		Policy:      EffectiveMemoryPolicy{Persona: true, Profile: true, Belief: true, Recall: true},
		Remote:      true,
		Destination: "api.openai.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !overriddenSnap.Profile.Available || !overriddenSnap.Profile.SensitivityOverride {
		t.Fatalf("overridden profile snapshot = %+v, want Available + SensitivityOverride", overriddenSnap.Profile)
	}

	// Revoking override blocks again; vanishing a note deletes its overrides.
	if deleted, err := repo.DeleteMemorySensitivityOverride(ctx, override.OverrideID); err != nil || !deleted {
		t.Fatalf("DeleteMemorySensitivityOverride = %v, %v", deleted, err)
	}
	if _, err := repo.SetMemorySensitivityOverride(ctx,
		MemorySensitivityTargetNote, localNote.NoteID,
		backendegress.DestinationRemoteModel, "api.openai.com", true,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(vault.Root(), filepath.FromSlash(localNote.Path))); err != nil {
		t.Fatal(err)
	}
	repo.memoryReconcileScanAnchor = FormatTimestamp(time.Now().UTC().Add(time.Minute))
	if _, err := repo.RefreshMemoryIndex(ctx); err != nil {
		t.Fatal(err)
	}
	remaining, err := repo.ListMemorySensitivityOverrides(ctx, MemorySensitivityOverrideFilter{
		TargetKind: MemorySensitivityTargetNote, TargetID: localNote.NoteID,
	})
	if err != nil || len(remaining) != 0 {
		t.Fatalf("remaining overrides after note vanished = %+v err=%v, want none", remaining, err)
	}
}

func mustPromoteTestNote(t *testing.T, repo *Repository, ctx context.Context, sessionID, title, body string) MemoryNote {
	t.Helper()
	cand, err := repo.CreateMemoryCandidate(ctx, CreateMemoryCandidateInput{
		SessionID: sessionID, Kind: MemoryCandidateKindBelief, Title: title, Body: body,
	})
	if err != nil {
		t.Fatal(err)
	}
	note, err := repo.PromoteMemoryCandidate(ctx, MemoryCandidateDecision{
		CandidateID: cand.CandidateID, ExpectedCandidateHash: cand.ContentHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	return note
}

func TestRunMemoryPolicyReturnsErrorOnDatabaseFailure(t *testing.T) {
	repo, _, database := newMemoryTestRepo(t)
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := repo.RunMemoryPolicy(context.Background(), "run_missing"); err == nil {
		t.Fatal("RunMemoryPolicy on closed DB returned nil error, want error (fail closed)")
	}
}

func TestResolveEffectiveMemoryPolicyMasterOffAndDenyOverride(t *testing.T) {
	repo, _, _ := newMemoryTestRepo(t)
	ctx := context.Background()
	session, err := repo.CreateSession(ctx, "Policy matrix")
	if err != nil {
		t.Fatal(err)
	}

	// Enabled=false with individual channel=true must stay disabled everywhere.
	policy, err := repo.ResolveSessionMemoryPolicy(ctx, session.SessionID, &MemoryControl{
		Enabled:        boolPtr(false),
		PersonaEnabled: boolPtr(true),
		ProfileEnabled: boolPtr(true),
		BeliefEnabled:  boolPtr(true),
		RecallEnabled:  boolPtr(true),
	})
	if err != nil {
		t.Fatal(err)
	}
	if policy.Persona || policy.Profile || policy.Belief || policy.Recall {
		t.Fatalf("Enabled=false with channel=true = %+v, want all false", policy)
	}

	// Session disabled + turn explicitly re-enabling persona still respects
	// global ceiling while honoring explicit turn override.
	if _, err := repo.SetSessionMemorySettings(ctx, session.SessionID, MemoryControl{
		Enabled: boolPtr(false),
	}); err != nil {
		t.Fatal(err)
	}
	reEnabled, err := repo.ResolveSessionMemoryPolicy(ctx, session.SessionID, &MemoryControl{
		Enabled:        boolPtr(true),
		PersonaEnabled: boolPtr(true),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reEnabled.Persona {
		t.Fatalf("turn re-enable with global on = %+v, want Persona=true", reEnabled)
	}

	// Global persona off remains an unoverridable ceiling even with turn=true.
	if _, err := repo.SetMemoryTierEnabled(ctx, MemoryTierPersona, false); err != nil {
		t.Fatal(err)
	}
	ceiling, err := repo.ResolveSessionMemoryPolicy(ctx, session.SessionID, &MemoryControl{
		Enabled:        boolPtr(true),
		PersonaEnabled: boolPtr(true),
	})
	if err != nil {
		t.Fatal(err)
	}
	if ceiling.Persona {
		t.Fatalf("global persona off ceiling violated: %+v", ceiling)
	}

	// Explicit deny override (allowed=false) blocks a remote_ok belief for that
	// destination while leaving other destinations unaffected.
	note := mustPromoteTestNote(t, repo, ctx, session.SessionID, "RemoteDeny", "remotedenytoken")
	if _, err := repo.SetMemoryNoteSensitivity(ctx, note.NoteID, backendegress.SensitivityRemoteOK); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetMemorySensitivityOverride(ctx,
		MemorySensitivityTargetNote, note.NoteID,
		backendegress.DestinationRemoteModel, "api.blocked.example", false,
	); err != nil {
		t.Fatal(err)
	}
	blockedHits, err := repo.SearchMemoryNotesScoped(ctx, "remotedenytoken", 10, MemorySearchScope{
		DestinationKind: backendegress.DestinationRemoteModel, Destination: "api.blocked.example",
	})
	if err != nil || len(blockedHits) != 0 {
		t.Fatalf("blocked host hits = %+v err=%v, want 0", blockedHits, err)
	}
	if _, _, err := repo.ReadMemoryBeliefScoped(ctx, note.NoteID, MemorySearchScope{
		DestinationKind: backendegress.DestinationRemoteModel, Destination: "api.blocked.example",
	}); !errors.Is(err, ErrMemorySensitivityBlocked) {
		t.Fatalf("blocked host read = %v, want ErrMemorySensitivityBlocked", err)
	}
	otherHits, err := repo.SearchMemoryNotesScoped(ctx, "remotedenytoken", 10, MemorySearchScope{
		DestinationKind: backendegress.DestinationRemoteModel, Destination: "api.other.example",
	})
	if err != nil || len(otherHits) != 1 {
		t.Fatalf("other host hits = %+v err=%v, want 1", otherHits, err)
	}
}

func TestReconcileDowngradesInvalidSensitivityFrontmatterToLocalOnly(t *testing.T) {
	repo, vault, _ := newMemoryTestRepo(t)
	ctx := context.Background()
	session, err := repo.CreateSession(ctx, "Corrupt sensitivity")
	if err != nil {
		t.Fatal(err)
	}
	note := mustPromoteTestNote(t, repo, ctx, session.SessionID, "Shared", "corruptsenstoken")
	if _, err := repo.SetMemoryNoteSensitivity(ctx, note.NoteID, backendegress.SensitivityRemoteOK); err != nil {
		t.Fatal(err)
	}
	// Manually corrupt the vault file's sensitivity frontmatter to an invalid value.
	fullPath := filepath.Join(vault.Root(), filepath.FromSlash(note.Path))
	raw, err := os.ReadFile(fullPath)
	if err != nil {
		t.Fatal(err)
	}
	corrupted := strings.Replace(string(raw), `sensitivity: "remote_ok"`, `sensitivity: "totally_invalid"`, 1)
	if corrupted == string(raw) {
		t.Fatalf("expected sensitivity line in %q", string(raw))
	}
	if err := os.WriteFile(fullPath, []byte(corrupted), 0o600); err != nil {
		t.Fatal(err)
	}
	repo.memoryReconcileScanAnchor = FormatTimestamp(time.Now().UTC().Add(time.Minute))
	report, err := repo.RefreshMemoryIndex(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Errors) == 0 {
		t.Fatalf("expected parse error for invalid sensitivity, got report=%+v", report)
	}
	// The existing indexed row must fail closed to local_only so remote search
	// can no longer see it.
	reloaded, err := repo.MemoryNoteByID(ctx, note.NoteID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Sensitivity != backendegress.SensitivityLocalOnly {
		t.Fatalf("sensitivity after corrupt frontmatter = %q, want local_only", reloaded.Sensitivity)
	}
	remoteHits, err := repo.SearchMemoryNotesScoped(ctx, "corruptsenstoken", 10, MemorySearchScope{
		DestinationKind: backendegress.DestinationRemoteModel, Destination: "api.openai.com",
	})
	if err != nil || len(remoteHits) != 0 {
		t.Fatalf("remote search on corrupt sensitivity = %+v err=%v, want 0", remoteHits, err)
	}
}

func TestSetMemoryNoteSensitivityRollsBackFileOnAuditFailure(t *testing.T) {
	repo, vault, _ := newMemoryTestRepo(t)
	ctx := context.Background()
	session, err := repo.CreateSession(ctx, "Rollback")
	if err != nil {
		t.Fatal(err)
	}
	note := mustPromoteTestNote(t, repo, ctx, session.SessionID, "Private", "rollbacktoken")
	fullPath := filepath.Join(vault.Root(), filepath.FromSlash(note.Path))

	// Install a temporary trigger that aborts the memory.sensitivity.changed
	// audit write so SetMemoryNoteSensitivity must fail AND restore the file.
	if _, err := repo.db.ExecContext(ctx, `
		CREATE TRIGGER fail_sensitivity_audit
		BEFORE INSERT ON audit_logs
		WHEN NEW.action = 'memory.sensitivity.changed'
		BEGIN
			SELECT RAISE(ABORT, 'simulated audit failure');
		END;
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetMemoryNoteSensitivity(ctx, note.NoteID, backendegress.SensitivityRemoteOK); err == nil {
		t.Fatal("SetMemoryNoteSensitivity succeeded despite audit trigger abort")
	}
	afterRaw, err := os.ReadFile(fullPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(afterRaw), "remote_ok") {
		t.Fatalf("vault file kept widened sensitivity after failed commit:\n%s", string(afterRaw))
	}
	reloaded, err := repo.MemoryNoteByID(ctx, note.NoteID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Sensitivity != backendegress.SensitivityLocalOnly {
		t.Fatalf("DB sensitivity = %q, want local_only", reloaded.Sensitivity)
	}
}

func TestCreateDelegationAndContinuationInheritParentMemoryPolicy(t *testing.T) {
	f := newDelegationFixture(t)
	if _, err := f.repo.SetSessionMemorySettings(f.ctx, f.parent.SessionID, MemoryControl{
		Enabled: boolPtr(false),
	}); err != nil {
		t.Fatal(err)
	}
	parentPolicy, err := f.repo.ResolveSessionMemoryPolicy(f.ctx, f.parent.SessionID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.db.ExecContext(f.ctx, `
		UPDATE jobs
		SET payload_json = json_set(payload_json, '$.memoryPolicy', json(?))
		WHERE run_id = ?
	`, `{"persona":false,"profile":false,"belief":false,"recall":false}`, f.parent.RunID); err != nil {
		t.Fatal(err)
	}
	if parentPolicy.Belief {
		t.Fatalf("expected disabled parent policy, got %+v", parentPolicy)
	}

	in := f.input("call_inherit_policy")
	in.SelectedTools = []string{"files/files.read", "memory/memory.search", "memory/memory.remember"}
	created, err := f.repo.CreateDelegation(f.ctx, in)
	if err != nil {
		t.Fatalf("CreateDelegation: %v", err)
	}
	childPolicy, hasChildPolicy, err := f.repo.RunMemoryPolicy(f.ctx, created.Delegation.ChildRunID)
	if err != nil || !hasChildPolicy {
		t.Fatalf("RunMemoryPolicy(child) = %+v, has=%v, err=%v", childPolicy, hasChildPolicy, err)
	}
	if childPolicy.Belief || childPolicy.Persona || childPolicy.Profile || childPolicy.Recall {
		t.Fatalf("child inherited policy = %+v, want all false", childPolicy)
	}
	childSel, err := f.repo.RunToolSelection(f.ctx, created.Delegation.ChildRunID)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(childSel.Tools, "memory/memory.search") || slices.Contains(childSel.Tools, "memory/memory.remember") {
		t.Fatalf("child SelectedTools still kept memory tools despite disabled parent policy: %v", childSel.Tools)
	}
	if !slices.Contains(childSel.Tools, "files/files.read") {
		t.Fatalf("child SelectedTools dropped non-memory tool: %v", childSel.Tools)
	}

	// Complete parent and child so maybeJoinTx queues a continuation, and verify
	// the continuation also inherits parent's disabled memoryPolicy.
	f.complete(t, f.parent.RunID, "Delegated.")
	claimedChild, err := f.repo.ClaimNextCompatibleJobWithLimit(f.ctx, "general_assistant", "w-child", 0, time.Hour,
		&WorkerRoutingCapabilities{
			Models:            []RoutingModelCapability{{Provider: "ollama", Model: "llama3.2", MaxContextTokens: 8192}},
			Tools:             []string{"files/files.read"},
			MaxConcurrentRuns: 4, TeamProtocolVersion: 1,
		}, func(RoutingRequirements) bool { return true })
	if err != nil || claimedChild.RunID != created.Delegation.ChildRunID {
		t.Fatalf("claim child = %+v err=%v", claimedChild, err)
	}
	completedChild := f.complete(t, created.Delegation.ChildRunID, "Found it.")
	if completedChild.ContinuationRunID == "" {
		t.Fatal("expected continuation run to be queued on join")
	}
	contPolicy, hasContPolicy, err := f.repo.RunMemoryPolicy(f.ctx, completedChild.ContinuationRunID)
	if err != nil || !hasContPolicy {
		t.Fatalf("RunMemoryPolicy(continuation) = %+v, has=%v, err=%v", contPolicy, hasContPolicy, err)
	}
	if contPolicy.Belief || contPolicy.Persona || contPolicy.Profile || contPolicy.Recall {
		t.Fatalf("continuation inherited policy = %+v, want all false", contPolicy)
	}
}

func TestDeletingParentChatWithdrawsSpecialistProposedBelief(t *testing.T) {
	f := newDelegationFixture(t)
	vault, err := memoryfiles.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f.repo.SetMemoryVault(vault)

	created, err := f.repo.CreateDelegation(f.ctx, f.input("call_del_cascade"))
	if err != nil {
		t.Fatalf("CreateDelegation: %v", err)
	}
	note := mustPromoteTestNote(t, f.repo, f.ctx, created.Delegation.ChildSessionID, "SpecialistFact", "specialistcascadetoken")
	if note.Status != MemoryNoteStatusManaged {
		t.Fatalf("promoted status = %q, want managed", note.Status)
	}

	// Delete the child session (as SessionService.withdrawSessionTree does before
	// finalizing the parent), then refresh the memory index: evidence must
	// cascade and the belief must become withdrawn.
	if _, err := f.repo.db.ExecContext(f.ctx, `DELETE FROM sessions WHERE id = ?`, created.Delegation.ChildSessionID); err != nil {
		t.Fatal(err)
	}
	f.repo.memoryReconcileScanAnchor = FormatTimestamp(time.Now().UTC().Add(time.Minute))
	if _, err := f.repo.RefreshMemoryIndex(f.ctx); err != nil {
		t.Fatal(err)
	}
	after, err := f.repo.MemoryNoteByID(f.ctx, note.NoteID)
	if err != nil {
		t.Fatal(err)
	}
	if after.Status != MemoryNoteStatusWithdrawn {
		t.Fatalf("status after child delegation deletion = %q, want withdrawn", after.Status)
	}
}
