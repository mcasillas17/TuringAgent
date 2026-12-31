package attachments_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/attachmentstore"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	attachmentsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/attachments"
	eventsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	sessionsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/sessions"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/voice"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func samplePNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(1, 1, color.RGBA{R: 12, G: 34, B: 56, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func sampleWAV() []byte {
	b := make([]byte, 48)
	copy(b[0:4], "RIFF")
	binary.LittleEndian.PutUint32(b[4:8], 40)
	copy(b[8:12], "WAVE")
	copy(b[12:16], "fmt ")
	binary.LittleEndian.PutUint32(b[16:20], 16)
	binary.LittleEndian.PutUint16(b[20:22], 1)
	binary.LittleEndian.PutUint16(b[22:24], 1)
	binary.LittleEndian.PutUint32(b[24:28], 16000)
	copy(b[36:40], "data")
	binary.LittleEndian.PutUint32(b[40:44], 4)
	return b
}

func newFixtureWithDB(t *testing.T, opts attachmentsvc.Options) (*db.DB, *repository.Repository, string, *attachmentsvc.Server, *sessionsvc.Server) {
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
	attDir := filepath.Join(t.TempDir(), "attachments")
	store, err := attachmentstore.Open(attDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	repo := repository.New(database)
	repo.SetAttachmentStore(store)
	svc := attachmentsvc.New(repo, store, nil, opts)
	sessSvc := sessionsvc.New(repo, config.Config{}, nil, eventsvc.NewBus(16))
	sessSvc.RegisterArtifactCleaners(sessionsvc.NewAttachmentArtifactCleaner(repo))
	return database, repo, attDir, svc, sessSvc
}

func newFixture(t *testing.T, opts attachmentsvc.Options) (*repository.Repository, string, *attachmentsvc.Server, *sessionsvc.Server) {
	_, repo, attDir, svc, sessSvc := newFixtureWithDB(t, opts)
	return repo, attDir, svc, sessSvc
}

func TestAttachmentLifecycleSessionDeletionAndMessageDeletionLeaveZeroArtifacts(t *testing.T) {
	ctx := context.Background()
	repo, attDir, svc, sessSvc := newFixture(t, attachmentsvc.Options{})
	publicFacet := attachmentsvc.NewPublicServer(svc)
	internalFacet := attachmentsvc.NewInternalServer(svc)

	// Split-facet isolation: public refuses FetchAttachmentForRuntime, internal refuses UploadAttachment.
	if _, err := publicFacet.FetchAttachmentForRuntime(ctx, &turingv1.FetchAttachmentForRuntimeRequest{}); status.Code(err) != codes.Unimplemented {
		t.Fatalf("public FetchAttachmentForRuntime code = %v, want Unimplemented", status.Code(err))
	}
	if _, err := internalFacet.UploadAttachment(ctx, &turingv1.UploadAttachmentRequest{}); status.Code(err) != codes.Unimplemented {
		t.Fatalf("internal UploadAttachment code = %v, want Unimplemented", status.Code(err))
	}

	sess, err := repo.CreateSession(ctx, "Modalities")
	if err != nil {
		t.Fatal(err)
	}

	up, err := publicFacet.UploadAttachment(ctx, &turingv1.UploadAttachmentRequest{
		SessionId:        sess.SessionID,
		DisplayName:      "/Users/owner/Desktop/diagram.png",
		DeclaredMimeType: "image/png",
		Content:          samplePNG(t),
	})
	if err != nil {
		t.Fatalf("UploadAttachment: %v", err)
	}
	att := up.GetAttachment()
	if att.GetDisplayName() != "diagram.png" || att.GetKind() != turingv1.AttachmentKind_ATTACHMENT_KIND_IMAGE {
		t.Fatalf("unexpected attachment metadata: %+v", att)
	}

	// File exists on disk inside attDir.
	blobPath := filepath.Join(attDir, att.GetAttachmentId()+".bin")
	if _, err := os.Stat(blobPath); err != nil {
		t.Fatalf("expected blob on disk at %s: %v", blobPath, err)
	}

	// Bind to a message via EnqueueUserMessage, verify ListMessages hydrates summary.
	enqueued, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID:     sess.SessionID,
		Content:       "Inspect this image",
		AgentID:       "general_assistant",
		ModelProvider: "ollama",
		Model:         "llava",
		AttachmentIDs: []string{att.GetAttachmentId()},
	})
	if err != nil {
		t.Fatalf("EnqueueUserMessage: %v", err)
	}
	listed, err := sessSvc.ListMessages(ctx, &turingv1.ListMessagesRequest{SessionId: sess.SessionID, Limit: 20})
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	if len(listed.GetMessages()) < 1 || len(listed.GetMessages()[0].GetAttachments()) != 1 {
		t.Fatalf("expected user message to carry 1 hydrated attachment summary, got %+v", listed.GetMessages())
	}

	// Deleting attachment while anchored to an active (queued) run is refused.
	if _, err := publicFacet.DeleteAttachment(ctx, &turingv1.DeleteAttachmentRequest{
		SessionId:    sess.SessionID,
		AttachmentId: att.GetAttachmentId(),
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("DeleteAttachment while active run = %v, want FailedPrecondition", err)
	}

	// Runtime fetch succeeds for the claiming worker's exact attempt and fails for wrong attempts.
	claimed, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "w1", 1, time.Minute, nil, nil)
	if err != nil || claimed.RunID != enqueued.RunID {
		t.Fatalf("claim = (%+v, %v)", claimed, err)
	}
	if _, err := internalFacet.FetchAttachmentForRuntime(ctx, &turingv1.FetchAttachmentForRuntimeRequest{
		RunId:               enqueued.RunID,
		AssignmentAttemptId: "wrong-attempt",
		AttachmentId:        att.GetAttachmentId(),
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("fenced FetchAttachmentForRuntime = %v, want PermissionDenied", err)
	}
	fetched, err := internalFacet.FetchAttachmentForRuntime(ctx, &turingv1.FetchAttachmentForRuntimeRequest{
		RunId:               enqueued.RunID,
		AssignmentAttemptId: claimed.AssignmentAttemptID,
		AttachmentId:        att.GetAttachmentId(),
	})
	if err != nil || len(fetched.GetContent()) == 0 {
		t.Fatalf("FetchAttachmentForRuntime = (%+v, %v)", fetched, err)
	}

	// Complete the run so we can test DeleteMessage removes the blob from disk.
	if _, err := repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID:                enqueued.RunID,
		AssistantMessageID:   enqueued.AssistantMessageID,
		Content:              "Done",
		ExpectedStateVersion: claimed.ExpectedStateVersion,
	}); err != nil {
		t.Fatalf("CompleteRunCanonical: %v", err)
	}
	if _, err := sessSvc.DeleteMessage(ctx, &turingv1.DeleteMessageRequest{
		SessionId: sess.SessionID,
		MessageId: enqueued.UserMessageID,
	}); err != nil {
		t.Fatalf("DeleteMessage: %v", err)
	}
	if _, err := os.Stat(blobPath); !os.IsNotExist(err) {
		t.Fatalf("blob still exists after DeleteMessage: err=%v", err)
	}

	// Stage another attachment + delete the entire session: verify AttachmentArtifactCleaner purges disk & DB cleanly.
	up2, err := publicFacet.UploadAttachment(ctx, &turingv1.UploadAttachmentRequest{
		SessionId:        sess.SessionID,
		DisplayName:      "notes.txt",
		DeclaredMimeType: "text/plain",
		Content:          []byte("confidential note"),
	})
	if err != nil {
		t.Fatal(err)
	}
	blob2 := filepath.Join(attDir, up2.GetAttachment().GetAttachmentId()+".bin")
	if _, err := os.Stat(blob2); err != nil {
		t.Fatalf("expected second blob on disk: %v", err)
	}
	delResp, err := sessSvc.DeleteSession(ctx, &turingv1.DeleteSessionRequest{SessionId: sess.SessionID})
	if err != nil {
		t.Fatalf("DeleteSession: %v", err)
	}
	if delResp.GetDeletion().GetState() != turingv1.SessionDeletionState_SESSION_DELETION_STATE_COMPLETED {
		t.Fatalf("deletion state = %v, want COMPLETED", delResp.GetDeletion().GetState())
	}
	if _, err := os.Stat(blob2); !os.IsNotExist(err) {
		t.Fatalf("second blob survived DeleteSession: err=%v", err)
	}
	entries, err := os.ReadDir(attDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected 0 surviving files in attachments dir, got %d", len(entries))
	}
}

func TestLocalVoiceUnconfiguredFallbackAndEphemeralRetentionPurge(t *testing.T) {
	ctx := context.Background()
	repo, _, unconfiguredSvc, _ := newFixture(t, attachmentsvc.Options{})
	sess, err := repo.CreateSession(ctx, "Voice")
	if err != nil {
		t.Fatal(err)
	}
	caps, err := unconfiguredSvc.GetVoiceCapabilities(ctx, &turingv1.GetVoiceCapabilitiesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if caps.GetSttAvailable() || caps.GetTtsAvailable() || !caps.GetLocalOnly() {
		t.Fatalf("unexpected unconfigured voice caps: %+v", caps)
	}
	if _, err := unconfiguredSvc.TranscribeAudio(ctx, &turingv1.TranscribeAudioRequest{
		SessionId:    sess.SessionID,
		AudioContent: sampleWAV(),
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("unconfigured TranscribeAudio = %v, want FailedPrecondition", err)
	}
	if _, err := unconfiguredSvc.SynthesizeSpeech(ctx, &turingv1.SynthesizeSpeechRequest{
		SessionId: sess.SessionID,
		Text:      "hi",
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("unconfigured SynthesizeSpeech = %v, want FailedPrecondition", err)
	}

	// Configured local voice server + ephemeral 1-second TTL purge.
	voiceServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/audio/transcriptions":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"text":"remember to buy milk","language":"en"}`))
		case "/v1/audio/speech":
			w.Header().Set("Content-Type", "audio/wav")
			_, _ = w.Write(sampleWAV())
		default:
			http.NotFound(w, r)
		}
	}))
	defer voiceServer.Close()

	stt, err := voice.NewLocalSTT(voice.LocalSTTConfig{BaseURL: voiceServer.URL + "/v1"}, voiceServer.Client())
	if err != nil {
		t.Fatal(err)
	}
	tts, err := voice.NewLocalTTS(voice.LocalTTSConfig{BaseURL: voiceServer.URL + "/v1"}, voiceServer.Client())
	if err != nil {
		t.Fatal(err)
	}
	repo2, attDir2, voiceSvc, _ := newFixture(t, attachmentsvc.Options{
		STT:               stt,
		TTS:               tts,
		EphemeralAudioTTL: 20 * time.Millisecond,
	})
	sess2, err := repo2.CreateSession(ctx, "Voice2")
	if err != nil {
		t.Fatal(err)
	}
	tr, err := voiceSvc.TranscribeAudio(ctx, &turingv1.TranscribeAudioRequest{
		SessionId:        sess2.SessionID,
		DisplayName:      "ptt.wav",
		DeclaredMimeType: "audio/wav",
		AudioContent:     sampleWAV(),
		StageAttachment:  true,
		Retention:        turingv1.AttachmentRetention_ATTACHMENT_RETENTION_EPHEMERAL,
	})
	if err != nil {
		t.Fatalf("TranscribeAudio: %v", err)
	}
	if tr.GetTranscript() != "remember to buy milk" || tr.GetAttachment() == nil {
		t.Fatalf("unexpected transcribe response: %+v", tr)
	}
	if tr.GetAttachment().GetTranscript() != "remember to buy milk" {
		t.Fatalf("expected derived transcript on staged attachment")
	}

	// Synthesize speech returns valid wav bytes without persisting to disk.
	sp, err := voiceSvc.SynthesizeSpeech(ctx, &turingv1.SynthesizeSpeechRequest{
		SessionId: sess2.SessionID,
		Text:      "Milk added.",
		Format:    "wav",
	})
	if err != nil || sp.GetMimeType() != "audio/wav" || len(sp.GetAudioContent()) == 0 {
		t.Fatalf("SynthesizeSpeech = (%+v, %v)", sp, err)
	}

	// Wait past ephemeral TTL and run maintenance purge: both blob AND derived transcript row must vanish.
	time.Sleep(40 * time.Millisecond)
	if err := voiceSvc.PurgeExpiredAttachments(ctx); err != nil {
		t.Fatalf("PurgeExpiredAttachments: %v", err)
	}
	remaining, err := repo2.ListAttachments(ctx, sess2.SessionID, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(remaining) != 0 {
		t.Fatalf("expected 0 attachments after ephemeral expiry purge, got %d", len(remaining))
	}
	entries, err := os.ReadDir(attDir2)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected 0 blob files on disk after ephemeral purge, got %d", len(entries))
	}
}

func TestZeroAudioTTLAndJobPayloadScrubAndTranscriptImmutability(t *testing.T) {
	ctx := context.Background()
	voiceServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"text":"secret spoken note","language":"en"}`))
	}))
	defer voiceServer.Close()

	stt, err := voice.NewLocalSTT(voice.LocalSTTConfig{BaseURL: voiceServer.URL + "/v1"}, voiceServer.Client())
	if err != nil {
		t.Fatal(err)
	}

	// 1. TURING_VOICE_AUDIO_TTL_SECONDS = 0 refuses staging ephemeral audio on upload
	//    and leaves zero staged audio files after TranscribeAudio.
	repo0, attDir0, svc0, _ := newFixture(t, attachmentsvc.Options{
		STT:                     stt,
		EphemeralAudioTTL:       0,
		EphemeralAudioTTLZeroOK: true,
	})
	sess0, err := repo0.CreateSession(ctx, "ZeroTTL")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc0.UploadAttachment(ctx, &turingv1.UploadAttachmentRequest{
		SessionId:        sess0.SessionID,
		DisplayName:      "ephem.wav",
		DeclaredMimeType: "audio/wav",
		Content:          sampleWAV(),
		Retention:        turingv1.AttachmentRetention_ATTACHMENT_RETENTION_EPHEMERAL,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("UploadAttachment ephemeral audio with TTL=0: got %v, want FailedPrecondition", err)
	}
	tr0, err := svc0.TranscribeAudio(ctx, &turingv1.TranscribeAudioRequest{
		SessionId:        sess0.SessionID,
		DisplayName:      "ephem.wav",
		DeclaredMimeType: "audio/wav",
		AudioContent:     sampleWAV(),
		StageAttachment:  true,
		Retention:        turingv1.AttachmentRetention_ATTACHMENT_RETENTION_EPHEMERAL,
	})
	if err != nil || tr0.GetTranscript() != "secret spoken note" || tr0.GetAttachment() != nil {
		t.Fatalf("TranscribeAudio with TTL=0: got (%+v, %v), want transcript with nil attachment", tr0, err)
	}
	if entries, _ := os.ReadDir(attDir0); len(entries) != 0 {
		t.Fatalf("expected 0 blobs with TTL=0, got %d", len(entries))
	}

	// 2. Attachment-only enqueue derives generic "Attachment" title, stores NO raw
	//    transcript in jobs.payload_json, refuses post-enqueue transcript mutation,
	//    and scrubs displayName on DeleteAttachment!
	database, repo, _, svc, _ := newFixtureWithDB(t, attachmentsvc.Options{
		STT:               stt,
		EphemeralAudioTTL: 5 * time.Minute,
	})
	sess, err := repo.CreateSession(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	tr, err := svc.TranscribeAudio(ctx, &turingv1.TranscribeAudioRequest{
		SessionId:        sess.SessionID,
		DisplayName:      "confidential-payroll-memo.wav",
		DeclaredMimeType: "audio/wav",
		AudioContent:     sampleWAV(),
		StageAttachment:  true,
		Retention:        turingv1.AttachmentRetention_ATTACHMENT_RETENTION_SESSION,
	})
	if err != nil || tr.GetAttachment() == nil {
		t.Fatalf("TranscribeAudio: (%+v, %v)", tr, err)
	}
	attID := tr.GetAttachment().GetAttachmentId()

	enq, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID:     sess.SessionID,
		Content:       "",
		AgentID:       "general_assistant",
		ModelProvider: "ollama",
		Model:         "qwen2.5:7b",
		AttachmentIDs: []string{attID},
	})
	if err != nil {
		t.Fatalf("EnqueueUserMessage attachment-only: %v", err)
	}

	// Session title must be generic "Attachment", never filename or transcript.
	gotSess, err := repo.GetSession(ctx, sess.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if !gotSess.Title.Valid || gotSess.Title.String != "Attachment" {
		t.Fatalf("attachment-only session title = %+v, want %q", gotSess.Title, "Attachment")
	}

	// Transcript cannot be mutated once bound to a message/run.
	if _, err := repo.UpdateAttachmentTranscript(ctx, sess.SessionID, attID, "tampered"); err == nil {
		t.Fatal("expected UpdateAttachmentTranscript on bound attachment to fail")
	}

	// Complete the run and delete the attachment; verify payload_json holds neither
	// raw transcript nor displayName!
	claimed, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "w1", 1, time.Minute, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CompleteRunCanonical(ctx, repository.CompleteRunInput{
		RunID:                enq.RunID,
		AssistantMessageID:   enq.AssistantMessageID,
		Content:              "Noted",
		ExpectedStateVersion: claimed.ExpectedStateVersion,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.DeleteAttachment(ctx, &turingv1.DeleteAttachmentRequest{
		SessionId:    sess.SessionID,
		AttachmentId: attID,
	}); err != nil {
		t.Fatalf("DeleteAttachment: %v", err)
	}
	var payloadJSON string
	if err := database.QueryRowContext(ctx, `SELECT payload_json FROM jobs WHERE id = ?`, enq.JobID).Scan(&payloadJSON); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains([]byte(payloadJSON), []byte("secret spoken note")) {
		t.Fatalf("raw transcript leaked in jobs.payload_json: %s", payloadJSON)
	}
	if bytes.Contains([]byte(payloadJSON), []byte("confidential-payroll-memo.wav")) {
		t.Fatalf("deleted attachment displayName survived in jobs.payload_json: %s", payloadJSON)
	}
}
