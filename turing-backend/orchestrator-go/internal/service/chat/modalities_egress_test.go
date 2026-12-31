package chat

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"path/filepath"
	"slices"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/attachmentstore"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func testPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 200, G: 100, B: 50, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func testWAV() []byte {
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

func stageMedia(t *testing.T, repo *repository.Repository, sessionID, name, mime string, raw []byte) repository.Attachment {
	t.Helper()
	validated, err := attachmentstore.ValidateAndSanitize(name, mime, raw)
	if err != nil {
		t.Fatalf("ValidateAndSanitize(%s): %v", name, err)
	}
	att, err := repo.CreateAttachment(context.Background(), repository.CreateAttachmentInput{
		SessionID:        sessionID,
		Kind:             validated.Kind,
		MIMEType:         validated.MIMEType,
		DisplayName:      validated.DisplayName,
		Content:          validated.Content,
		SHA256:           validated.SHA256,
		Width:            validated.Width,
		Height:           validated.Height,
		MetadataStripped: validated.MetadataStripped,
	})
	if err != nil {
		t.Fatalf("CreateAttachment(%s): %v", name, err)
	}
	return att
}

func TestVisionRoutingRefusesNonVisionRouteBeforeEnqueueAndDisclosesAttachmentCategories(t *testing.T) {
	h := newHarness(t)
	store, err := attachmentstore.Open(filepath.Join(t.TempDir(), "attachments"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	h.repo.SetAttachmentStore(store)

	// Connect a worker advertising attachments support, local model WITHOUT vision,
	// and remote OpenAI model WITH vision.
	worker := connectChatTestWorker(t, h, &turingv1.WorkerCapabilities{
		Models: []*turingv1.ModelCapability{
			{Provider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA, Model: "qwen2.5:7b", MaxContextTokens: 32768, SupportsVision: false},
			{Provider: turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE, Model: "gpt-4o", MaxContextTokens: 32768, SupportsVision: true},
		},
		AgentIds:                    []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
		MaxConcurrentRuns:           2,
		RemoteEgressDecisionVersion: 5,
		TeamProtocolVersion:         1,
		SupportsAttachments:         true,
	})
	defer func() { _ = worker.CloseSend() }()

	sessionID := h.createSession(t)
	img := stageMedia(t, h.repo, sessionID, "photo.png", "image/png", testPNG(t))
	aud := stageMedia(t, h.repo, sessionID, "voice.wav", "audio/wav", testWAV())
	doc := stageMedia(t, h.repo, sessionID, "spec.txt", "text/plain", []byte("hello spec"))

	// 1. Non-vision local model refuses image attachment BEFORE enqueue (zero messages created).
	stream, err := h.chatClient.SendMessage(h.clientContext(), &turingv1.SendMessageRequest{
		SessionId:     sessionID,
		Content:       "Look at this",
		ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:         "qwen2.5:7b",
		AttachmentIds: []string{img.AttachmentID},
	})
	if err == nil {
		_, err = stream.Recv()
	}
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("non-vision SendMessage err = %v, want FailedPrecondition", err)
	}
	foundVisionDetail := false
	for _, detail := range status.Convert(err).Details() {
		if rd, ok := detail.(*turingv1.RoutingUnavailableDetail); ok && rd.GetKind() == turingv1.RoutingRequirementKind_ROUTING_REQUIREMENT_KIND_VISION {
			foundVisionDetail = true
		}
	}
	if !foundVisionDetail {
		t.Fatalf("expected ROUTING_REQUIREMENT_KIND_VISION detail on error: %v", err)
	}
	msgs, err := h.repo.ListMessages(context.Background(), sessionID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 0 {
		t.Fatalf("expected 0 messages persisted after pre-enqueue vision refusal, got %d", len(msgs))
	}

	// 2. Remote vision model explicitly discloses ATTACHMENTS + IMAGES + AUDIO + FILES and counts.
	prep, err := h.chatClient.PrepareRemoteEgress(h.clientContext(), &turingv1.PrepareRemoteEgressRequest{
		SessionId:      sessionID,
		Content:        "Analyze all three",
		ModelProvider:  turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
		Model:          "gpt-4o",
		IdempotencyKey: "vision-key-1",
		AttachmentIds:  []string{img.AttachmentID, aud.AttachmentID, doc.AttachmentID},
	})
	if err != nil {
		t.Fatalf("PrepareRemoteEgress: %v", err)
	}
	disc := prep.GetDisclosure()
	if disc == nil || disc.GetAttachments() == nil {
		t.Fatalf("expected attachment egress disclosure, got %+v", disc)
	}
	for _, wantCat := range []turingv1.EgressDataCategory{
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_ATTACHMENTS,
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_IMAGES,
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_AUDIO,
		turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_FILES,
	} {
		if !slices.Contains(disc.GetDataCategories(), wantCat) {
			t.Fatalf("disclosure missing %v in %v", wantCat, disc.GetDataCategories())
		}
	}
	if disc.GetAttachments().GetImageCount() != 1 ||
		disc.GetAttachments().GetAudioCount() != 1 ||
		disc.GetAttachments().GetFileCount() != 1 {
		t.Fatalf("unexpected attachment disclosure counts: %+v", disc.GetAttachments())
	}

	// 3. SendMessage without consent is refused; with consent omitting IMAGES is refused; with full consent enqueues & binds attachments!
	noConsentStream, err := h.chatClient.SendMessage(h.clientContext(), &turingv1.SendMessageRequest{
		SessionId:      sessionID,
		Content:        "Analyze all three",
		ModelProvider:  turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
		Model:          "gpt-4o",
		IdempotencyKey: "vision-key-1",
		AttachmentIds:  []string{img.AttachmentID, aud.AttachmentID, doc.AttachmentID},
	})
	if err == nil {
		_, err = noConsentStream.Recv()
	}
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("unconsented remote media send = %v, want FailedPrecondition", err)
	}

	partialCategories := make([]turingv1.EgressDataCategory, 0, len(disc.GetDataCategories()))
	for _, c := range disc.GetDataCategories() {
		if c != turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_IMAGES {
			partialCategories = append(partialCategories, c)
		}
	}
	partialStream, err := h.chatClient.SendMessage(h.clientContext(), &turingv1.SendMessageRequest{
		SessionId:      sessionID,
		Content:        "Analyze all three",
		ModelProvider:  turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
		Model:          "gpt-4o",
		IdempotencyKey: "vision-key-1",
		AttachmentIds:  []string{img.AttachmentID, aud.AttachmentID, doc.AttachmentID},
		RemoteEgressConsent: &turingv1.RemoteEgressConsent{
			Challenge:                  disc.GetChallenge(),
			Acknowledged:               true,
			AcknowledgedDataCategories: partialCategories,
		},
	})
	if err == nil {
		_, err = partialStream.Recv()
	}
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("remote send omitting IMAGES ack = %v, want FailedPrecondition", err)
	}

	okStream, err := h.chatClient.SendMessage(h.clientContext(), &turingv1.SendMessageRequest{
		SessionId:      sessionID,
		Content:        "Analyze all three",
		ModelProvider:  turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
		Model:          "gpt-4o",
		IdempotencyKey: "vision-key-1",
		AttachmentIds:  []string{img.AttachmentID, aud.AttachmentID, doc.AttachmentID},
		RemoteEgressConsent: &turingv1.RemoteEgressConsent{
			Challenge:                  disc.GetChallenge(),
			Acknowledged:               true,
			AcknowledgedDataCategories: disc.GetDataCategories(),
		},
	})
	if err != nil {
		t.Fatalf("consented SendMessage: %v", err)
	}
	ev, err := okStream.Recv()
	if err != nil || ev.GetRunQueued() == nil {
		t.Fatalf("expected RunQueued, got (%+v, %v)", ev, err)
	}
	runID := ev.GetRunQueued().GetRunId()
	storedDecision, err := h.repo.GetRunEgressDecision(context.Background(), runID)
	if err != nil {
		t.Fatalf("GetRunEgressDecision: %v", err)
	}
	if storedDecision.AttachmentSnapshotFingerprint == "" ||
		storedDecision.ImageAttachmentCount != 1 ||
		storedDecision.AudioAttachmentCount != 1 ||
		storedDecision.FileAttachmentCount != 1 {
		t.Fatalf("unexpected persisted attachment egress decision: %+v", storedDecision)
	}
}
