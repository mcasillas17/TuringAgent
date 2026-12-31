package sessions_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	eventsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	sessionsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/sessions"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func newDeleteMessageHarness(t *testing.T) (*sessionsvc.Server, *repository.Repository, *memoryfiles.Vault, *db.DB) {
	t.Helper()
	ctx := context.Background()
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	vault, err := memoryfiles.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo := repository.New(database)
	repo.SetMemoryVault(vault)
	bus := eventsvc.NewBus(32)
	server := sessionsvc.New(repo, config.Config{}, nil, bus)
	server.SetMemoryReconcileCompletion(sessionsvc.NewMemoryReconcileCompletion(repo))
	return server, repo, vault, database
}

func TestDeleteMessageCascadesTurnFTSCandidatesProvenanceAndTitle(t *testing.T) {
	ctx := context.Background()
	server, repo, vault, database := newDeleteMessageHarness(t)

	sess, err := repo.CreateSession(ctx, "")
	if err != nil {
		t.Fatal(err)
	}

	// Turn 1: will be forgotten.
	turn1, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: sess.SessionID, Content: "Remember my private token zephyr4242.",
		ContentType: "text", AgentID: "general_assistant", ModelProvider: "ollama", Model: "qwen2.5:7b",
	})
	if err != nil {
		t.Fatal(err)
	}
	// Refused while run is still active (queued).
	if _, err := server.DeleteMessage(ctx, &turingv1.DeleteMessageRequest{
		SessionId: sess.SessionID,
		MessageId: turn1.UserMessageID,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("DeleteMessage while run queued = %v, want FailedPrecondition", err)
	}

	// Complete turn 1.
	if err := repo.MarkRunRunning(ctx, turn1.RunID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID: turn1.RunID, AssistantMessageID: turn1.AssistantMessageID,
		Content: "Understood, noted zephyr4242.", ExpectedStateVersion: 2,
	}); err != nil {
		t.Fatal(err)
	}

	// Create two derived candidates linked to turn1.UserMessageID: one stays
	// pending in inbox/, one is promoted into beliefs/.
	pendingCand, err := repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sess.SessionID, SourceMessageID: turn1.UserMessageID,
		Origin: repository.MemoryCandidateOriginAutoExtract,
		Kind:   repository.MemoryCandidateKindBelief, Title: "Pending zephyr", Body: "Pending zephyr4242.",
	})
	if err != nil {
		t.Fatal(err)
	}
	promotedCand, err := repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sess.SessionID, SourceMessageID: turn1.UserMessageID,
		Origin: repository.MemoryCandidateOriginTool,
		Kind:   repository.MemoryCandidateKindBelief, Title: "Promoted zephyr", Body: "Promoted zephyr4242.",
	})
	if err != nil {
		t.Fatal(err)
	}
	promotedNote, err := repo.PromoteMemoryCandidate(ctx, repository.MemoryCandidateDecision{
		CandidateID: promotedCand.CandidateID, ExpectedCandidateHash: promotedCand.ContentHash,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Turn 2: stays in the session and should become the new derived title.
	turn2, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: sess.SessionID, Content: "Let's plan next week's architecture.",
		ContentType: "text", AgentID: "general_assistant", ModelProvider: "ollama", Model: "qwen2.5:7b",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.MarkRunRunning(ctx, turn2.RunID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID: turn2.RunID, AssistantMessageID: turn2.AssistantMessageID,
		Content: "Sounds good.", ExpectedStateVersion: 2,
	}); err != nil {
		t.Fatal(err)
	}

	// Delete turn 1's user message.
	resp, err := server.DeleteMessage(ctx, &turingv1.DeleteMessageRequest{
		SessionId: sess.SessionID,
		MessageId: turn1.UserMessageID,
	})
	if err != nil {
		t.Fatalf("DeleteMessage: %v", err)
	}
	if len(resp.GetDeletedMessageIds()) != 2 {
		t.Fatalf("DeletedMessageIds = %v, want user+assistant pair (2)", resp.GetDeletedMessageIds())
	}
	if resp.GetDeletedCandidateCount() != 1 || resp.GetWithdrawnNoteCount() != 1 {
		t.Fatalf("counts = candidates:%d withdrawn:%d, want 1 and 1",
			resp.GetDeletedCandidateCount(), resp.GetWithdrawnNoteCount())
	}

	// FTS search must not return deleted message text.
	searchResp, err := server.SearchMessages(ctx, &turingv1.SearchMessagesRequest{Query: "zephyr4242"})
	if err != nil {
		t.Fatal(err)
	}
	if len(searchResp.GetMessages()) != 0 {
		t.Fatalf("SearchMessages still matched deleted text: %+v", searchResp.GetMessages())
	}

	// Frozen job payload must be gone too (cannot return after restart).
	var jobCount int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM jobs WHERE run_id = ?`, turn1.RunID).Scan(&jobCount); err != nil {
		t.Fatal(err)
	}
	if jobCount != 0 {
		t.Fatalf("jobs remaining for deleted turn = %d, want 0", jobCount)
	}

	// Pending candidate inbox file must be removed from disk.
	if _, err := os.Stat(filepath.Join(vault.Root(), pendingCand.InboxPath)); !os.IsNotExist(err) {
		t.Fatalf("derived pending candidate file still exists: %v", err)
	}

	// Promoted belief lost its only evidence and must be withdrawn in DB + vault frontmatter.
	noteAfter, err := repo.MemoryNoteByID(ctx, promotedNote.NoteID)
	if err != nil {
		t.Fatal(err)
	}
	if noteAfter.Status != repository.MemoryNoteStatusWithdrawn {
		t.Fatalf("note status = %q, want withdrawn", noteAfter.Status)
	}
	fileBytes, err := os.ReadFile(filepath.Join(vault.Root(), noteAfter.Path))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(fileBytes), "withdrawn") {
		t.Fatalf("vault belief frontmatter not rewritten to withdrawn: %s", string(fileBytes))
	}

	// Derived session title must no longer contain deleted turn 1 text, AND no
	// persisted event payload in the session may retain the deleted token!
	sessAfter, err := repo.GetSession(ctx, sess.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(sessAfter.Title.String, "zephyr4242") {
		t.Fatalf("session title still leaks deleted message: %q", sessAfter.Title.String)
	}
	if !strings.Contains(sessAfter.Title.String, "architecture") {
		t.Fatalf("session title = %q, want re-derived from turn 2", sessAfter.Title.String)
	}
	var leakedEvents int
	if err := database.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM events WHERE session_id = ? AND payload_json LIKE '%zephyr4242%'
	`, sess.SessionID).Scan(&leakedEvents); err != nil {
		t.Fatal(err)
	}
	if leakedEvents != 0 {
		t.Fatalf("persisted events still leak deleted message token: %d rows", leakedEvents)
	}
	var updatedEventPayload string
	if err := database.QueryRowContext(ctx, `
		SELECT payload_json FROM events
		WHERE session_id = ? AND type = 'session.updated'
		ORDER BY sequence DESC LIMIT 1
	`, sess.SessionID).Scan(&updatedEventPayload); err != nil {
		t.Fatalf("missing canonical session.updated event after title re-derivation: %v", err)
	}
	if !strings.Contains(updatedEventPayload, `"updatedAt"`) || !strings.Contains(updatedEventPayload, "architecture") {
		t.Fatalf("session.updated payload = %q, want updatedAt and new title", updatedEventPayload)
	}

	// Turn 2's messages remain intact.
	msgs, err := server.ListMessages(ctx, &turingv1.ListMessagesRequest{SessionId: sess.SessionID, Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs.GetMessages()) != 2 {
		t.Fatalf("remaining messages = %d, want 2 (turn 2 only)", len(msgs.GetMessages()))
	}
}

func TestDeleteAssistantMessageAloneKeepsUserPrompt(t *testing.T) {
	ctx := context.Background()
	server, repo, _, _ := newDeleteMessageHarness(t)
	sess, err := repo.CreateSession(ctx, "Keep user")
	if err != nil {
		t.Fatal(err)
	}
	turn, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: sess.SessionID, Content: "Keep this user question.",
		ContentType: "text", AgentID: "general_assistant", ModelProvider: "ollama", Model: "qwen2.5:7b",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.MarkRunRunning(ctx, turn.RunID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID: turn.RunID, AssistantMessageID: turn.AssistantMessageID,
		Content: "Remove this badreply8899.", ExpectedStateVersion: 2,
	}); err != nil {
		t.Fatal(err)
	}

	resp, err := server.DeleteMessage(ctx, &turingv1.DeleteMessageRequest{
		SessionId: sess.SessionID,
		MessageId: turn.AssistantMessageID,
	})
	if err != nil {
		t.Fatalf("DeleteMessage(assistant): %v", err)
	}
	if len(resp.GetDeletedMessageIds()) != 1 || resp.GetDeletedMessageIds()[0] != turn.AssistantMessageID {
		t.Fatalf("DeletedMessageIds = %v, want only assistant message", resp.GetDeletedMessageIds())
	}

	msgs, err := server.ListMessages(ctx, &turingv1.ListMessagesRequest{SessionId: sess.SessionID, Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs.GetMessages()) != 1 || msgs.GetMessages()[0].GetMessageId() != turn.UserMessageID {
		t.Fatalf("remaining messages = %+v, want only user message", msgs.GetMessages())
	}
	hits, err := server.SearchMessages(ctx, &turingv1.SearchMessagesRequest{Query: "badreply8899"})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits.GetMessages()) != 0 {
		t.Fatalf("deleted assistant text still searchable: %+v", hits.GetMessages())
	}
}

func TestDeleteMessageRespectsSameSessionEvidenceRevisionsEditedVaultFilesAndSandboxArtifacts(t *testing.T) {
	ctx := context.Background()
	server, repo, vault, database := newDeleteMessageHarness(t)
	sess, err := repo.CreateSession(ctx, "Hardening")
	if err != nil {
		t.Fatal(err)
	}

	// Turn 1 (M1) and Turn 2 (M2) in the SAME session both support one belief
	// via promote (M1) + supersede (M2).
	m1, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: sess.SessionID, Content: "M1 secret alpha1111.", ContentType: "text",
		AgentID: "general_assistant", ModelProvider: "ollama", Model: "qwen2.5:7b",
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = repo.MarkRunRunning(ctx, m1.RunID)
	_, _ = repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID: m1.RunID, AssistantMessageID: m1.AssistantMessageID, Content: "ok", ExpectedStateVersion: 2,
	})
	m2, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: sess.SessionID, Content: "M2 update beta2222.", ContentType: "text",
		AgentID: "general_assistant", ModelProvider: "ollama", Model: "qwen2.5:7b",
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = repo.MarkRunRunning(ctx, m2.RunID)
	_, _ = repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID: m2.RunID, AssistantMessageID: m2.AssistantMessageID, Content: "ok", ExpectedStateVersion: 2,
	})

	cand1, err := repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sess.SessionID, SourceMessageID: m1.UserMessageID,
		Kind: repository.MemoryCandidateKindBelief, Title: "Fact", Body: "Claim from alpha1111.",
	})
	if err != nil {
		t.Fatal(err)
	}
	note, err := repo.PromoteMemoryCandidate(ctx, repository.MemoryCandidateDecision{
		CandidateID: cand1.CandidateID, ExpectedCandidateHash: cand1.ContentHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	cand2, err := repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sess.SessionID, SourceMessageID: m2.UserMessageID,
		Kind: repository.MemoryCandidateKindBelief, Title: "Fact v2", Body: "Claim from beta2222.",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := repo.SupersedeMemoryNote(ctx, repository.SupersedeMemoryNoteInput{
		NoteID: note.NoteID, ExpectedContentHash: note.ContentHash,
		CandidateID: cand2.CandidateID, ExpectedCandidateHash: cand2.ContentHash,
	}); err != nil {
		t.Fatal(err)
	}

	// Deleting M1 must keep the belief active (M2 still supports it) AND purge
	// M1's non-current revision snapshot so alpha1111 cannot be listed or reverted.
	resp1, err := server.DeleteMessage(ctx, &turingv1.DeleteMessageRequest{
		SessionId: sess.SessionID, MessageId: m1.UserMessageID,
	})
	if err != nil {
		t.Fatalf("DeleteMessage(M1): %v", err)
	}
	if resp1.GetWithdrawnNoteCount() != 0 {
		t.Fatalf("M1 delete withdrew note even though M2 still supports it: %+v", resp1)
	}
	revs, _, err := repo.ListMemoryNoteRevisions(ctx, note.NoteID, 20)
	if err != nil {
		t.Fatal(err)
	}
	for _, rev := range revs {
		if strings.Contains(rev.Content, "alpha1111") {
			t.Fatalf("non-current revision citing deleted M1 survived: %+v", rev)
		}
	}

	// Deleting M2 now removes the last surviving evidence and withdraws the belief.
	resp2, err := server.DeleteMessage(ctx, &turingv1.DeleteMessageRequest{
		SessionId: sess.SessionID, MessageId: m2.UserMessageID,
	})
	if err != nil {
		t.Fatalf("DeleteMessage(M2): %v", err)
	}
	if resp2.GetWithdrawnNoteCount() != 1 {
		t.Fatalf("M2 delete withdrawnNoteCount = %d, want 1", resp2.GetWithdrawnNoteCount())
	}

	// Externally edited derived inbox file must NOT be deleted (manifest hash mismatch).
	m3, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: sess.SessionID, Content: "M3 edited file.", ContentType: "text",
		AgentID: "general_assistant", ModelProvider: "ollama", Model: "qwen2.5:7b",
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = repo.MarkRunRunning(ctx, m3.RunID)
	_, _ = repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID: m3.RunID, AssistantMessageID: m3.AssistantMessageID, Content: "ok", ExpectedStateVersion: 2,
	})
	cand3, err := repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
		SessionID: sess.SessionID, SourceMessageID: m3.UserMessageID,
		Kind: repository.MemoryCandidateKindBelief, Title: "User edited", Body: "Original.",
	})
	if err != nil {
		t.Fatal(err)
	}
	abs3 := filepath.Join(vault.Root(), cand3.InboxPath)
	raw3, _ := os.ReadFile(abs3)
	if err := os.WriteFile(abs3, append(raw3, []byte("\nUser hand edit.\n")...), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := server.DeleteMessage(ctx, &turingv1.DeleteMessageRequest{
		SessionId: sess.SessionID, MessageId: m3.UserMessageID,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("DeleteMessage on externally edited proposal = %v, want FailedPrecondition", err)
	}
	if _, err := os.Stat(abs3); err != nil {
		t.Fatalf("user-edited inbox file was deleted: %v", err)
	}

	// Unavailable vault with derived candidate must fail closed.
	repo.SetMemoryVault(nil)
	if _, err := server.DeleteMessage(ctx, &turingv1.DeleteMessageRequest{
		SessionId: sess.SessionID, MessageId: m3.UserMessageID,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("DeleteMessage with nil vault = %v, want FailedPrecondition", err)
	}
	repo.SetMemoryVault(vault)

	// Run owning a sandbox_artifacts row must refuse single-message delete so
	// sandbox files are never orphaned on disk.
	m4, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: sess.SessionID, Content: "M4 sandbox write.", ContentType: "text",
		AgentID: "general_assistant", ModelProvider: "ollama", Model: "qwen2.5:7b",
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = repo.MarkRunRunning(ctx, m4.RunID)
	_, _ = repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID: m4.RunID, AssistantMessageID: m4.AssistantMessageID, Content: "ok", ExpectedStateVersion: 2,
	})
	if _, err := database.ExecContext(ctx, `
		INSERT INTO sandbox_artifacts (id, session_id, run_id, logical_path_hash, physical_path, state, policy, deletion_generation, created_at)
		VALUES ('sbox_1', ?, ?, 'hash1', 'sessions/x/runs/y/files/a.txt', 'ready', 'delete_on_session_delete', 0, datetime('now'))
	`, sess.SessionID, m4.RunID); err != nil {
		t.Fatal(err)
	}
	if _, err := server.DeleteMessage(ctx, &turingv1.DeleteMessageRequest{
		SessionId: sess.SessionID, MessageId: m4.UserMessageID,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("DeleteMessage with sandbox artifact = %v, want FailedPrecondition", err)
	}
}
