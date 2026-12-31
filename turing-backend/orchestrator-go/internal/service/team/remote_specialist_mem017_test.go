package team

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/audit"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/memory"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/types/known/structpb"
)

func (h *harness) attachVault(t *testing.T) *memoryfiles.Vault {
	t.Helper()
	root := filepath.Join(t.TempDir(), "memory")
	if err := os.MkdirAll(filepath.Join(root, memoryfiles.InboxDirName), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, memoryfiles.BeliefsDirName), 0o700); err != nil {
		t.Fatal(err)
	}
	vault, err := memoryfiles.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	h.repo.SetMemoryVault(vault)
	return vault
}

func (h *harness) promoteBelief(t *testing.T, sessionID, title, body, sensitivity string) repository.MemoryNote {
	t.Helper()
	ctx := context.Background()
	cand, err := h.repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sessionID,
		Kind:      repository.MemoryCandidateKindBelief,
		Title:     title,
		Body:      body,
	})
	if err != nil {
		t.Fatal(err)
	}
	promoted, err := h.repo.PromoteMemoryCandidate(ctx, repository.MemoryCandidateDecision{
		CandidateID:           cand.CandidateID,
		ExpectedCandidateHash: cand.ContentHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	if sensitivity != "" && sensitivity != backendegress.SensitivityLocalOnly {
		promoted, err = h.repo.SetMemoryNoteSensitivity(ctx, promoted.NoteID, sensitivity)
		if err != nil {
			t.Fatal(err)
		}
	}
	return promoted
}

func TestRemoteSpecialistDisclosesSensitivityAndBindsNoteOverrideDrift(t *testing.T) {
	h := newHarness(t)
	h.attachVault(t)
	h.createClaudeAgent(t)
	h.routes.externalCredentialRefs = []string{"ANTHROPIC_KEY"}
	h.routes.tools["claude-sonnet-4-5"] = builtinTools
	h.server.SetEgressSigningSecret(testEgressSecret)
	ctx := context.Background()

	d := h.delegatingRunAs(t, "safe", remoteSpecialistFrontmatter)
	sessionID, err := h.repo.ParentSessionForRun(ctx, d.runID)
	if err != nil {
		t.Fatal(err)
	}
	note1 := h.promoteBelief(t, sessionID, "Secret One", "alpha-secret-one", backendegress.SensitivityLocalOnly)
	note2 := h.promoteBelief(t, sessionID, "Secret Two", "alpha-secret-two", backendegress.SensitivityLocalOnly)

	resp, err := h.delegate(d, "call_mem017_1", "", map[string]any{
		"agent": "research", "task": "Analyze notes",
	})
	if err != nil {
		t.Fatal(err)
	}
	delegationID, _ := resp.GetResult().AsMap()["delegation_id"].(string)

	// 1. Without any note override, beliefs/ disclosure explicitly reports REMOTE_OK.
	baseDisclosure := h.prepare(t, delegationID)
	if len(baseDisclosure.GetMemoryNotes()) != 1 ||
		baseDisclosure.GetMemoryNotes()[0].GetSensitivity() != turingv1.MemorySensitivity_MEMORY_SENSITIVITY_REMOTE_OK ||
		strings.Contains(baseDisclosure.GetMemoryNotes()[0].GetTitle(), "override") {
		t.Fatalf("base remote specialist memory disclosure = %+v, want REMOTE_OK without override", baseDisclosure.GetMemoryNotes())
	}

	// 2. Adding a local_only override for api.anthropic.com invalidates baseDisclosure.
	if _, err := h.repo.SetMemorySensitivityOverride(ctx,
		repository.MemorySensitivityTargetNote, note1.NoteID,
		backendegress.DestinationRemoteModel, "api.anthropic.com", true,
	); err != nil {
		t.Fatal(err)
	}
	_, err = h.decide(delegationID, allow(baseDisclosure))
	wantCode(t, err, codes.FailedPrecondition)

	// 3. Re-preparing discloses LOCAL_ONLY and override title.
	overrideDisclosure := h.prepare(t, delegationID)
	if len(overrideDisclosure.GetMemoryNotes()) != 1 ||
		overrideDisclosure.GetMemoryNotes()[0].GetSensitivity() != turingv1.MemorySensitivity_MEMORY_SENSITIVITY_LOCAL_ONLY ||
		!strings.Contains(overrideDisclosure.GetMemoryNotes()[0].GetTitle(), "override") {
		t.Fatalf("overridden remote specialist memory disclosure = %+v, want LOCAL_ONLY with override", overrideDisclosure.GetMemoryNotes())
	}

	// 4. Adding a SECOND note override while one already exists STILL invalidates
	// overrideDisclosure (exact override-set fingerprint binding, not just a bool).
	if _, err := h.repo.SetMemorySensitivityOverride(ctx,
		repository.MemorySensitivityTargetNote, note2.NoteID,
		backendegress.DestinationRemoteModel, "api.anthropic.com", true,
	); err != nil {
		t.Fatal(err)
	}
	_, err = h.decide(delegationID, allow(overrideDisclosure))
	wantCode(t, err, codes.FailedPrecondition)

	// 5. Re-prepare and grant consent over {note1, note2} succeeds.
	finalDisclosure := h.prepare(t, delegationID)
	granted, err := h.decide(delegationID, allow(finalDisclosure))
	if err != nil {
		t.Fatalf("DecideDelegationEgress after re-prepare: %v", err)
	}
	if granted.GetEgressConsent() != "granted" || granted.GetState() != "queued" {
		t.Fatalf("granted delegation = %+v", granted)
	}
}

func TestRemoteSpecialistMemoryCallEnforcesSensitivityAndFrozenOverrideBinding(t *testing.T) {
	h := newHarness(t)
	vault := h.attachVault(t)
	h.createClaudeAgent(t)
	h.routes.externalCredentialRefs = []string{"ANTHROPIC_KEY"}
	h.routes.tools["claude-sonnet-4-5"] = append(slices.Clone(builtinTools), "memory/memory.read")
	h.server.SetEgressSigningSecret(testEgressSecret)
	ctx := context.Background()

	// Ensure memory.search and memory.read are safe pseudo-tools.
	h.addTool(t, repository.DiscoveredTool{ServerName: "memory", ToolName: "memory.search", SchemaJSON: `{}`, Policy: "safe"})
	h.addTool(t, repository.DiscoveredTool{ServerName: "memory", ToolName: "memory.read", SchemaJSON: `{}`, Policy: "safe"})
	memSvc := memory.New(h.repo, vault, audit.New(h.repo))

	fm := strings.Replace(remoteSpecialistFrontmatter, "memory.search]", "memory.search, memory.read]", 1)
	d := h.delegatingRunAs(t, "safe", fm)
	sessionID, err := h.repo.ParentSessionForRun(ctx, d.runID)
	if err != nil {
		t.Fatal(err)
	}
	localBefore := h.promoteBelief(t, sessionID, "Consented Local", "gamma-consented-local", backendegress.SensitivityLocalOnly)
	localAfter := h.promoteBelief(t, sessionID, "Late Override Local", "gamma-late-local", backendegress.SensitivityLocalOnly)
	remoteNote := h.promoteBelief(t, sessionID, "Remote Safe", "gamma-remote-safe", backendegress.SensitivityRemoteOK)

	// Override ONLY localBefore prior to consent.
	ovBefore, err := h.repo.SetMemorySensitivityOverride(ctx,
		repository.MemorySensitivityTargetNote, localBefore.NoteID,
		backendegress.DestinationRemoteModel, "api.anthropic.com", true,
	)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := h.delegate(d, "call_mem017_exec", "", map[string]any{
		"agent": "research", "task": "Read relevant memories",
	})
	if err != nil {
		t.Fatal(err)
	}
	delegationID, _ := resp.GetResult().AsMap()["delegation_id"].(string)
	disclosure := h.prepare(t, delegationID)
	granted, err := h.decide(delegationID, allow(disclosure))
	if err != nil {
		t.Fatal(err)
	}

	// Claim the remote specialist run so it is actively running.
	workerCaps := &repository.WorkerRoutingCapabilities{
		Tools:                       append(slices.Clone(builtinTools), "memory/memory.read"),
		MaxConcurrentRuns:           1,
		ExternalAgentCredentialRefs: []string{"ANTHROPIC_KEY"},
		RemoteEgressDecisionVersion: repository.RunEgressDecisionVersion,
		TeamProtocolVersion:         1,
	}
	claimed, err := h.repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "w-remote", 0, time.Hour, workerCaps, nil)
	if err != nil || claimed.RunID != granted.GetChildRunId() {
		t.Fatalf("claim remote child = %+v, err=%v", claimed, err)
	}

	// Add an override for localAfter AFTER consent was already granted.
	if _, err := h.repo.SetMemorySensitivityOverride(ctx,
		repository.MemorySensitivityTargetNote, localAfter.NoteID,
		backendegress.DestinationRemoteModel, "api.anthropic.com", true,
	); err != nil {
		t.Fatal(err)
	}

	// Search must return remoteNote AND localBefore (consented override),
	// and MUST EXCLUDE localAfter (override added after consent!).
	searchArgs, err := structpb.NewStruct(map[string]any{"query": "gamma"})
	if err != nil {
		t.Fatal(err)
	}
	searchResp, err := memSvc.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: granted.GetChildRunId(), ToolName: "memory.search", Args: searchArgs,
	})
	if err != nil {
		t.Fatalf("remote specialist memory.search: %v", err)
	}
	searchContent, _ := searchResp.GetResult().AsMap()["content"].(string)
	if !strings.Contains(searchContent, "gamma-remote-safe") || !strings.Contains(searchContent, "gamma-consented-local") {
		t.Fatalf("search missed permitted notes:\n%s", searchContent)
	}
	if strings.Contains(searchContent, "gamma-late-local") {
		t.Fatalf("search leaked post-consent override note:\n%s", searchContent)
	}

	// Direct read of localAfter is refused with PermissionDenied (not bound to consent).
	readLateArgs, _ := structpb.NewStruct(map[string]any{"belief_id": localAfter.NoteID})
	if _, err := memSvc.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: granted.GetChildRunId(), ToolName: "memory.read", Args: readLateArgs,
	}); err == nil {
		t.Fatal("expected PermissionDenied for post-consent override read")
	} else {
		wantCode(t, err, codes.PermissionDenied)
	}

	// Direct read of remoteNote and localBefore succeeds and audits override_used.
	readRemoteArgs, _ := structpb.NewStruct(map[string]any{"belief_id": remoteNote.NoteID})
	if _, err := memSvc.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: granted.GetChildRunId(), ToolName: "memory.read", Args: readRemoteArgs,
	}); err != nil {
		t.Fatalf("read remote_ok note: %v", err)
	}
	readBeforeArgs, _ := structpb.NewStruct(map[string]any{"belief_id": localBefore.NoteID})
	if _, err := memSvc.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: granted.GetChildRunId(), ToolName: "memory.read", Args: readBeforeArgs,
	}); err != nil {
		t.Fatalf("read consented override note: %v", err)
	}

	// Revoking localBefore's override takes effect immediately (narrow-only!).
	if _, err := h.repo.DeleteMemorySensitivityOverride(ctx, ovBefore.OverrideID); err != nil {
		t.Fatal(err)
	}
	if _, err := memSvc.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: granted.GetChildRunId(), ToolName: "memory.read", Args: readBeforeArgs,
	}); err == nil {
		t.Fatal("expected PermissionDenied after revoking override")
	} else {
		wantCode(t, err, codes.PermissionDenied)
	}
}
