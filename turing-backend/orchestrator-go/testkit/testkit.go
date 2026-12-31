package testkit

import (
	"context"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/approvalpreview"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/safejson"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/app"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	approvalsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/approvals"
	"google.golang.org/grpc"
)

type Config struct {
	ClientAPIKey             string
	RuntimeToken             string
	ApprovalConsumerToken    string
	ApprovalJWTSecret        string
	EgressSigningSecret      string
	DatabasePath             string
	LocalModel               string
	OpenAIBaseURL            string
	OpenAIModel              string
	OpenAIEnabled            bool
	FilesMCPEnabled          bool
	MCPFilesBaseURL          string
	MCPFilesCleanupToken     string
	TeamRoot                 string
	AgentTeamEnabled         bool
	MaxDelegationsPerRun     int
	QueueMaxWaitMS           int
	JobReaperIntervalMS      int
	MaxConcurrentRunsGeneral int
	AttendedReserveSlots     int
	MaxToolCallsPerRun       int
	ApprovalTTLMS            int
	PublicTLSCertFile        string
	PublicTLSKeyFile         string
	PublicTLSClientCAFile    string
}

type App struct {
	PublicServer   *grpc.Server
	InternalServer *grpc.Server
	Repository     *Repository
	inner          *app.App
}

type Repository struct{ inner *repository.Repository }

type Run struct {
	Status          string
	ExecutionActive bool
}

func (r *Repository) RegisterLocalMCPServer(ctx context.Context, name string) error {
	registration, err := r.inner.RegisterMCPServer(ctx, repository.ImportedMCPServer{
		Name: name, URL: "http://" + name + ":9000/mcp", Tier: repository.MCPServerTierLocalContainer,
	})
	if err != nil {
		return err
	}
	server := registration.Server
	if err := r.inner.SetMCPServerEnabled(ctx, server.ID, true); err != nil {
		return err
	}
	return r.inner.ReplaceMCPServerTools(ctx, server.ID, []repository.MCPServerTool{{
		Name: name + ".inspect", Policy: "approval_required", SchemaJSON: `{"type":"object"}`,
	}})
}

func NewApp(cfg Config) (*App, error) {
	inner, err := app.New(config.Config{
		ClientAPIKey:             cfg.ClientAPIKey,
		RuntimeToken:             cfg.RuntimeToken,
		ApprovalConsumerToken:    cfg.ApprovalConsumerToken,
		ApprovalJWTSecret:        cfg.ApprovalJWTSecret,
		EgressSigningSecret:      cfg.EgressSigningSecret,
		DatabasePath:             cfg.DatabasePath,
		LocalModel:               cfg.LocalModel,
		OpenAIBaseURL:            cfg.OpenAIBaseURL,
		OpenAIModel:              cfg.OpenAIModel,
		OpenAIEnabled:            cfg.OpenAIEnabled,
		FilesMCPEnabled:          cfg.FilesMCPEnabled,
		MCPFilesBaseURL:          cfg.MCPFilesBaseURL,
		MCPFilesCleanupToken:     cfg.MCPFilesCleanupToken,
		TeamRoot:                 cfg.TeamRoot,
		AgentTeamEnabled:         cfg.AgentTeamEnabled,
		MaxDelegationsPerRun:     cfg.MaxDelegationsPerRun,
		QueueMaxWaitMS:           cfg.QueueMaxWaitMS,
		JobReaperIntervalMS:      cfg.JobReaperIntervalMS,
		MaxConcurrentRunsGeneral: cfg.MaxConcurrentRunsGeneral,
		AttendedReserveSlots:     cfg.AttendedReserveSlots,
		MaxToolCallsPerRun:       cfg.MaxToolCallsPerRun,
		ApprovalTTLMS:            cfg.ApprovalTTLMS,
		PublicTLSCertFile:        cfg.PublicTLSCertFile,
		PublicTLSKeyFile:         cfg.PublicTLSKeyFile,
		PublicTLSClientCAFile:    cfg.PublicTLSClientCAFile,
	})
	if err != nil {
		return nil, err
	}
	return &App{PublicServer: inner.PublicServer, InternalServer: inner.InternalServer, Repository: &Repository{inner: inner.Repository}, inner: inner}, nil
}

func (a *App) Stop() {
	if a != nil && a.inner != nil {
		a.inner.Stop()
	}

}

func (a *App) SetPreviewEndpoint(endpoint string) {
	a.inner.ApprovalService.SetPreviewEndpoint(endpoint)
}

func (a *App) SetDeviceTokenTTL(ttl time.Duration) {
	a.inner.DeviceService.SetTokenTTL(ttl)
}

func (a *App) SetDeviceClock(now func() time.Time) {
	a.inner.DeviceService.SetClock(now)
}

type FileApproval struct {
	ApprovalID      string
	ProvenanceToken string
	SessionID       string
	RunID           string
	ArgsHash        string
}

// CreateFileApproval records the same immutable call/args used by the runtime,
// enabling cross-module protected-file tests without exporting storage internals.
func (a *App) CreateFileApproval(ctx context.Context, tool string, args map[string]any) (FileApproval, error) {
	session, err := a.inner.Repository.CreateSession(ctx, "file preview integration")
	if err != nil {
		return FileApproval{}, err
	}
	run, err := a.inner.Repository.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{SessionID: session.SessionID, Content: "review a file", AgentID: "general_assistant", ModelProvider: "ollama", Model: "test"})
	if err != nil {
		return FileApproval{}, err
	}
	if err := a.inner.Repository.MarkRunRunning(ctx, run.RunID); err != nil {
		return FileApproval{}, err
	}
	raw, err := safejson.MarshalCanonical(args)
	if err != nil {
		return FileApproval{}, err
	}
	hash := approvalpreview.Hash(string(raw))
	callID := ids.New("call")
	if err := a.inner.Repository.RecordToolCallBefore(ctx, repository.ToolCallRecord{ToolCallID: callID, RunID: run.RunID}, "general_assistant", "files", tool, string(raw), hash); err != nil {
		return FileApproval{}, err
	}
	id, err := a.inner.ApprovalService.CreateApprovalForTool(ctx, run.RunID, callID, "general_assistant", tool, args)
	if err != nil {
		return FileApproval{}, err
	}
	logical, _ := args["path"].(string)
	token, err := a.inner.ApprovalService.IssueToolProvenance(ctx, approvalsvc.ProvenanceRequest{SessionID: session.SessionID, RunID: run.RunID, AgentID: "general_assistant", ToolName: tool, ArgsHash: hash, LogicalPath: logical})
	return FileApproval{ApprovalID: id, ProvenanceToken: token, SessionID: session.SessionID, RunID: run.RunID, ArgsHash: hash}, err
}

// CreateFileApprovalForRun records a mutating file tool call and approval for
// an already-running session/run so cross-module tests can drive real mcp-files
// creates/updates inside an existing conversation or delegation run.
func (a *App) CreateFileApprovalForRun(ctx context.Context, sessionID, runID, tool string, args map[string]any) (FileApproval, error) {
	raw, err := safejson.MarshalCanonical(args)
	if err != nil {
		return FileApproval{}, err
	}
	hash := approvalpreview.Hash(string(raw))
	callID := ids.New("call")
	if err := a.inner.Repository.RecordToolCallBefore(ctx, repository.ToolCallRecord{ToolCallID: callID, RunID: runID}, "general_assistant", "files", tool, string(raw), hash); err != nil {
		return FileApproval{}, err
	}
	id, err := a.inner.ApprovalService.CreateApprovalForTool(ctx, runID, callID, "general_assistant", tool, args)
	if err != nil {
		return FileApproval{}, err
	}
	logical, _ := args["path"].(string)
	token, err := a.inner.ApprovalService.IssueToolProvenance(ctx, approvalsvc.ProvenanceRequest{
		SessionID: sessionID, RunID: runID, AgentID: "general_assistant", ToolName: tool, ArgsHash: hash, LogicalPath: logical,
	})
	return FileApproval{ApprovalID: id, ProvenanceToken: token, SessionID: sessionID, RunID: runID, ArgsHash: hash}, err
}

// IssueFileProvenance mints a signed read/write provenance capability for an
// existing run's mcp-files call.
func (a *App) IssueFileProvenance(ctx context.Context, sessionID, runID, tool string, args map[string]any) (string, error) {
	raw, err := safejson.MarshalCanonical(args)
	if err != nil {
		return "", err
	}
	logical, _ := args["path"].(string)
	return a.inner.ApprovalService.IssueToolProvenance(ctx, approvalsvc.ProvenanceRequest{
		SessionID: sessionID, RunID: runID, AgentID: "general_assistant", ToolName: tool,
		ArgsHash: approvalpreview.Hash(string(raw)), LogicalPath: logical,
	})
}

// SandboxArtifactCount reports how many manifest rows remain for sessionID.
func (a *App) SandboxArtifactCount(ctx context.Context, sessionID string) (int, error) {
	artifacts, err := a.inner.Repository.SessionSandboxArtifacts(ctx, sessionID)
	return len(artifacts), err
}

// RunStateVersion returns the current durable state_version for runID.
func (a *App) RunStateVersion(ctx context.Context, runID string) (int64, error) {
	state, err := a.inner.Repository.GetRunState(ctx, runID)
	return state.StateVersion, err
}

func (a *App) WaitForSessionEventSubscriber(ctx context.Context, sessionID string) error {
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for {
		if a != nil && a.inner != nil && a.inner.EventBus.SessionSubscriberCount(sessionID) > 0 {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (a *App) ValidateRuntimeRoute(ctx context.Context, agentID, provider, model string) error {
	return a.inner.RuntimeService.ValidateRouting(ctx, repository.RoutingRequirements{
		AgentID:       agentID,
		ModelProvider: provider,
		Model:         model,
	})
}

func (r *Repository) GetRun(ctx context.Context, runID string) (Run, error) {
	run, err := r.inner.GetRun(ctx, runID)
	if err != nil {
		return Run{}, err
	}
	return Run{Status: run.Status, ExecutionActive: run.ExecutionActive}, nil
}
