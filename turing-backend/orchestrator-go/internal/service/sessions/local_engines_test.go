package sessions

import (
	"context"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type localEngineCapStub struct {
	*sessionCapabilitySource
	localEngines         []*turingv1.LocalEngineDescriptor
	defaultLocalEngineID string
}

func (s *localEngineCapStub) LocalEngines() []*turingv1.LocalEngineDescriptor {
	return s.localEngines
}

func (s *localEngineCapStub) DefaultLocalEngineID() string {
	return s.defaultLocalEngineID
}

func TestGetConfigAndSessionLocalEngineRPCs(t *testing.T) {
	h := newSessionHarness(t)
	stub := &localEngineCapStub{
		sessionCapabilitySource: h.capabilities,
		defaultLocalEngineID:    "ollama",
		localEngines: []*turingv1.LocalEngineDescriptor{
			{
				EngineId:         "ollama",
				Kind:             turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_OLLAMA,
				DisplayName:      "Ollama",
				Model:            "qwen2.5:7b",
				Available:        true,
				IsDefault:        true,
				MaxContextTokens: 32768,
			},
			{
				EngineId:         "ds4",
				Kind:             turingv1.LocalEngineKind_LOCAL_ENGINE_KIND_DS4,
				DisplayName:      "DS4",
				Model:            "deepseek-chat",
				Available:        true,
				IsDefault:        false,
				MaxContextTokens: 65536,
			},
		},
	}
	h.service.capabilities = stub

	client := turingv1.NewSessionServiceClient(h.conn)
	ctx := context.Background()

	cfgResp, err := client.GetConfig(ctx, &turingv1.GetConfigRequest{})
	if err != nil {
		t.Fatalf("GetConfig: %v", err)
	}
	if cfgResp.GetDefaultLocalEngineId() != "ollama" || len(cfgResp.GetLocalEngines()) != 2 {
		t.Fatalf("GetConfig local engines = %+v default=%q", cfgResp.GetLocalEngines(), cfgResp.GetDefaultLocalEngineId())
	}

	created, err := client.CreateSession(ctx, &turingv1.CreateSessionRequest{Title: "Local engine switch"})
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	// Default session inherits default_local_engine_id.
	got, err := client.GetSessionLocalEngine(ctx, &turingv1.GetSessionLocalEngineRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSessionLocalEngine: %v", err)
	}
	if got.GetLocalEngineId() != "" || got.GetEffectiveLocalEngineId() != "ollama" || got.GetEngine().GetEngineId() != "ollama" {
		t.Fatalf("initial GetSessionLocalEngine = %+v", got)
	}

	// Route to an external agent, then SetSessionLocalEngine("ds4") clears it.
	extAgent, err := h.repo.CreateExternalAgent(ctx, repository.ExternalAgentInput{
		DisplayName: "Claude", Provider: "anthropic", BaseURL: "https://api.anthropic.com/v1",
		Model: "claude-sonnet-4-5", CredentialRef: "claude",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.repo.SetSessionAgent(ctx, created.GetSessionId(), extAgent.AgentID); err != nil {
		t.Fatal(err)
	}

	setResp, err := client.SetSessionLocalEngine(ctx, &turingv1.SetSessionLocalEngineRequest{
		SessionId:     created.GetSessionId(),
		LocalEngineId: "ds4",
	})
	if err != nil {
		t.Fatalf("SetSessionLocalEngine(ds4): %v", err)
	}
	if setResp.GetLocalEngineId() != "ds4" || setResp.GetEffectiveLocalEngineId() != "ds4" || setResp.GetEngine().GetDisplayName() != "DS4" {
		t.Fatalf("SetSessionLocalEngine response = %+v", setResp)
	}
	if _, routed, err := h.repo.GetSessionAgent(ctx, created.GetSessionId()); err != nil || routed {
		t.Fatalf("external agent still routed after SetSessionLocalEngine: routed=%v err=%v", routed, err)
	}

	// Invalid local_engine_id returns InvalidArgument.
	if _, err := client.SetSessionLocalEngine(ctx, &turingv1.SetSessionLocalEngineRequest{
		SessionId:     created.GetSessionId(),
		LocalEngineId: "INVALID ENGINE",
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("invalid engine error = %v, want InvalidArgument", err)
	}

	// ClearSessionLocalEngine resets to default ("ollama").
	clearResp, err := client.ClearSessionLocalEngine(ctx, &turingv1.ClearSessionLocalEngineRequest{
		SessionId: created.GetSessionId(),
	})
	if err != nil {
		t.Fatalf("ClearSessionLocalEngine: %v", err)
	}
	if clearResp.GetLocalEngineId() != "" || clearResp.GetEffectiveLocalEngineId() != "ollama" {
		t.Fatalf("ClearSessionLocalEngine response = %+v", clearResp)
	}

	// Missing session returns NotFound.
	if _, err := client.SetSessionLocalEngine(ctx, &turingv1.SetSessionLocalEngineRequest{
		SessionId: "sess_missing", LocalEngineId: "ds4",
	}); status.Code(err) != codes.NotFound {
		t.Fatalf("missing session SetSessionLocalEngine = %v, want NotFound", err)
	}
	if _, err := client.ClearSessionLocalEngine(ctx, &turingv1.ClearSessionLocalEngineRequest{
		SessionId: "sess_missing",
	}); status.Code(err) != codes.NotFound {
		t.Fatalf("missing session ClearSessionLocalEngine = %v, want NotFound", err)
	}

	// Delegation session refuses Set/ClearSessionLocalEngine with FailedPrecondition.
	if _, err := h.database.ExecContext(ctx, `
		INSERT INTO sessions (id, kind, parent_session_id, title, title_origin, created_at, updated_at)
		VALUES ('sess_dlg_child', 'delegation', ?, 'Specialist', 'explicit', '2027-01-01T00:00:00.000000000Z', '2027-01-01T00:00:00.000000000Z')
	`, created.GetSessionId()); err != nil {
		t.Fatal(err)
	}
	if _, err := client.SetSessionLocalEngine(ctx, &turingv1.SetSessionLocalEngineRequest{
		SessionId: "sess_dlg_child", LocalEngineId: "ds4",
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("delegation SetSessionLocalEngine = %v, want FailedPrecondition", err)
	}
	if _, err := client.ClearSessionLocalEngine(ctx, &turingv1.ClearSessionLocalEngineRequest{
		SessionId: "sess_dlg_child",
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("delegation ClearSessionLocalEngine = %v, want FailedPrecondition", err)
	}

	// Deleting session refuses Set/ClearSessionLocalEngine with FailedPrecondition.
	if _, err := h.database.ExecContext(ctx, `UPDATE sessions SET deletion_state = 'deleting' WHERE id = ?`, created.GetSessionId()); err != nil {
		t.Fatal(err)
	}
	if _, err := client.SetSessionLocalEngine(ctx, &turingv1.SetSessionLocalEngineRequest{
		SessionId: created.GetSessionId(), LocalEngineId: "ds4",
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("deleting SetSessionLocalEngine = %v, want FailedPrecondition", err)
	}
	if _, err := client.ClearSessionLocalEngine(ctx, &turingv1.ClearSessionLocalEngineRequest{
		SessionId: created.GetSessionId(),
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("deleting ClearSessionLocalEngine = %v, want FailedPrecondition", err)
	}
}
