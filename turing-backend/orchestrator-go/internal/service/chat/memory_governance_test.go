package chat

import (
	"context"
	"slices"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

func boolPtr(v bool) *bool { return &v }

func TestRemoteEgressHonorsPerTierPerSessionAndPerTurnMemoryControls(t *testing.T) {
	h := newHarness(t)
	root := attachChatVault(t, h)
	writeChatPin(t, root, memoryfiles.PersonaFileName, "Speak plainly.")
	writeChatPin(t, root, memoryfiles.ProfileFileName, "The user keeps chickens.")

	caps := defaultChatWorkerCapabilities(false)
	caps.TeamProtocolVersion = 1
	caps.Tools = append(caps.Tools, &turingv1.DiscoveredTool{
		ServerName: "memory", ToolName: "memory.search", Schema: &structpb.Struct{},
	})
	worker := connectChatTestWorker(t, h, caps)
	defer func() { _ = worker.CloseSend() }()

	sessionID := h.createSession(t)
	ctx := context.Background()

	// Disable profile globally: only persona and memory.search beliefs are disclosed.
	if _, err := h.repo.SetMemoryTierEnabled(ctx, repository.MemoryTierProfile, false); err != nil {
		t.Fatal(err)
	}
	req := memoryChatSend(sessionID, "tier toggle", "mem_tier_1")
	disclosure := prepareMemoryDisclosure(t, h, req)
	for _, note := range disclosure.GetMemoryNotes() {
		if note.GetTier() == turingv1.MemoryTier_MEMORY_TIER_PROFILE {
			t.Fatalf("disabled profile tier appeared in disclosure: %+v", disclosure.GetMemoryNotes())
		}
	}

	// Per-turn disable of all memory omits memory_profile, cross_session_recall,
	// and memory/memory.search from selected tools.
	turnOff := memoryChatSend(sessionID, "incognito turn", "mem_turn_off_1")
	turnOff.MemoryControl = &turingv1.MemoryControl{Enabled: boolPtr(false)}
	offDisclosure := prepareMemoryDisclosure(t, h, turnOff)
	if hasMemoryCategory(offDisclosure) || offDisclosure.GetMemoryProfileMayBeSent() || len(offDisclosure.GetMemoryNotes()) != 0 {
		t.Fatalf("incognito turn disclosed memory: %+v", offDisclosure)
	}
	if slices.Contains(offDisclosure.GetDataCategories(), turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL) {
		t.Fatalf("incognito turn disclosed cross-session recall: %v", offDisclosure.GetDataCategories())
	}
	if slices.Contains(offDisclosure.GetSelectedTools(), "memory/memory.search") {
		t.Fatalf("incognito turn kept memory.search in selected tools: %v", offDisclosure.GetSelectedTools())
	}

	// Challenge signed for incognito turn cannot be replayed without MemoryControl.
	mismatchSend := memoryChatSend(sessionID, "incognito turn", "mem_turn_off_1")
	mismatchSend.RemoteEgressConsent = &turingv1.RemoteEgressConsent{
		Challenge:                  offDisclosure.GetChallenge(),
		AcknowledgedDataCategories: offDisclosure.GetDataCategories(),
		Acknowledged:               true,
	}
	stream, err := h.chatClient.SendMessage(h.clientContext(), mismatchSend)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := stream.Recv(); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("mismatched memory_control send = %v, want FailedPrecondition", err)
	}
}

func TestRemoteEgressExcludesLocalOnlyPinnedMemoryUnlessExplicitlyOverridden(t *testing.T) {
	h := newHarness(t)
	root := attachChatVault(t, h)
	writeChatPin(t, root, memoryfiles.PersonaFileName, "---\nsensitivity: local_only\n---\n\nStrictly local persona.\n")
	writeChatPin(t, root, memoryfiles.ProfileFileName, "Remote-safe profile.")

	worker := connectChatTestWorker(t, h, defaultChatWorkerCapabilities(false))
	defer func() { _ = worker.CloseSend() }()

	sessionID := h.createSession(t)
	req := memoryChatSend(sessionID, "sensitivity check", "mem_sens_1")
	disclosure := prepareMemoryDisclosure(t, h, req)

	// Persona is local_only -> excluded from disclosure; profile is remote_ok -> included.
	if len(disclosure.GetMemoryNotes()) != 1 || disclosure.GetMemoryNotes()[0].GetTier() != turingv1.MemoryTier_MEMORY_TIER_PROFILE {
		t.Fatalf("disclosed memory notes = %+v, want only remote_ok profile", disclosure.GetMemoryNotes())
	}

	// Explicit override for api.openai.com (or the test endpoint host) admits persona.
	if _, err := h.repo.SetMemorySensitivityOverride(context.Background(),
		repository.MemorySensitivityTargetPersona, memoryfiles.PersonaFileName,
		backendegress.DestinationRemoteModel, disclosure.GetEndpointHost(), true,
	); err != nil {
		t.Fatal(err)
	}

	// Sending with the old disclosure prepared before the override must fail
	// with memory drift because the snapshot fingerprint moved!
	staleSend := memoryChatSend(sessionID, "sensitivity check", "mem_sens_1")
	staleSend.RemoteEgressConsent = &turingv1.RemoteEgressConsent{
		Challenge:                  disclosure.GetChallenge(),
		AcknowledgedDataCategories: disclosure.GetDataCategories(),
		Acknowledged:               true,
	}
	stream, err := h.chatClient.SendMessage(h.clientContext(), staleSend)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := stream.Recv(); status.Code(err) != codes.FailedPrecondition || !strings.Contains(err.Error(), "memory") {
		t.Fatalf("send after override drift = %v, want FailedPrecondition naming memory drift", err)
	}

	// Re-preparing now discloses BOTH persona and profile.
	freshDisclosure := prepareMemoryDisclosure(t, h, memoryChatSend(sessionID, "sensitivity check", "mem_sens_2"))
	if len(freshDisclosure.GetMemoryNotes()) != 2 {
		t.Fatalf("overridden disclosure notes = %+v, want both persona and profile", freshDisclosure.GetMemoryNotes())
	}
}

func TestRemoteEgressDisclosesLocalOnlyNoteOverrideAndRejectsDrift(t *testing.T) {
	h := newHarness(t)
	root := attachChatVault(t, h)
	writeChatPin(t, root, memoryfiles.PersonaFileName, "Speak plainly.")

	caps := defaultChatWorkerCapabilities(false)
	caps.TeamProtocolVersion = 1
	caps.Tools = append(caps.Tools, &turingv1.DiscoveredTool{
		ServerName: "memory", ToolName: "memory.search", Schema: &structpb.Struct{},
	})
	worker := connectChatTestWorker(t, h, caps)
	defer func() { _ = worker.CloseSend() }()

	sessionID := h.createSession(t)
	ctx := context.Background()
	cand, err := h.repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		Kind: repository.MemoryCandidateKindBelief, Title: "Private", Body: "Private detail.",
		SessionID: sessionID,
	})
	if err != nil {
		t.Fatal(err)
	}
	promoted, err := h.repo.PromoteMemoryCandidate(ctx, repository.MemoryCandidateDecision{
		CandidateID: cand.CandidateID, ExpectedCandidateHash: cand.ContentHash,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Without a note override, the beliefs/ disclosure is REMOTE_OK.
	baseReq := memoryChatSend(sessionID, "check beliefs", "mem_note_ovr_1")
	baseDisclosure := prepareMemoryDisclosure(t, h, baseReq)
	var baseBelief *turingv1.MemoryEgressDisclosure
	for _, row := range baseDisclosure.GetMemoryNotes() {
		if row.GetTier() == turingv1.MemoryTier_MEMORY_TIER_BELIEF {
			baseBelief = row
		}
	}
	if baseBelief == nil || baseBelief.GetSensitivity() != turingv1.MemorySensitivity_MEMORY_SENSITIVITY_REMOTE_OK {
		t.Fatalf("base belief disclosure = %+v, want REMOTE_OK", baseBelief)
	}

	// Adding a remote_model override on the local_only belief invalidates the
	// prior challenge and labels the fresh disclosure as LOCAL_ONLY override!
	if _, err := h.repo.SetMemorySensitivityOverride(ctx,
		repository.MemorySensitivityTargetNote, promoted.NoteID,
		backendegress.DestinationRemoteModel, baseDisclosure.GetEndpointHost(), true,
	); err != nil {
		t.Fatal(err)
	}
	staleSend := memoryChatSend(sessionID, "check beliefs", "mem_note_ovr_1")
	staleSend.RemoteEgressConsent = &turingv1.RemoteEgressConsent{
		Challenge:                  baseDisclosure.GetChallenge(),
		AcknowledgedDataCategories: baseDisclosure.GetDataCategories(),
		Acknowledged:               true,
	}
	stream, err := h.chatClient.SendMessage(h.clientContext(), staleSend)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := stream.Recv(); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("send after note override drift = %v, want FailedPrecondition", err)
	}

	freshDisclosure := prepareMemoryDisclosure(t, h, memoryChatSend(sessionID, "check beliefs", "mem_note_ovr_2"))
	var freshBelief *turingv1.MemoryEgressDisclosure
	for _, row := range freshDisclosure.GetMemoryNotes() {
		if row.GetTier() == turingv1.MemoryTier_MEMORY_TIER_BELIEF {
			freshBelief = row
		}
	}
	if freshBelief == nil ||
		freshBelief.GetSensitivity() != turingv1.MemorySensitivity_MEMORY_SENSITIVITY_LOCAL_ONLY ||
		!strings.Contains(freshBelief.GetTitle(), "override") {
		t.Fatalf("overridden belief disclosure = %+v, want LOCAL_ONLY with override title", freshBelief)
	}
}
