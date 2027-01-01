package testkit

import (
	"context"
	"errors"
	"net"
	"net/http"
	"slices"
	"sync/atomic"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/approvalpreview"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/safejson"
	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/app"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	approvalsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/approvals"
	automationsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/automations"
	telegramadapter "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/channels/telegram"
	"google.golang.org/grpc"
)

type Config struct {
	ClientAPIKey                    string
	RuntimeToken                    string
	ApprovalConsumerToken           string
	ChannelGatewayToken             string
	ApprovalJWTSecret               string
	EgressSigningSecret             string
	IntegrationKey                  string
	DatabasePath                    string
	SkillsRoot                      string
	MemoryRoot                      string
	MemoryDisplayRoot               string
	ToolEvidenceAllowlist           []string
	ToolEvidenceMaxBytes            int
	LocalModel                      string
	LocalContextWindowTokens        int
	LocalEmbeddingsEnabled          bool
	LocalEmbeddingsEngine           string
	LocalEmbeddingsURL              string
	LocalEmbeddingsModel            string
	LocalEmbeddingsTimeoutMS        int
	OpenAIBaseURL                   string
	OpenAIModel                     string
	OpenAIEnabled                   bool
	OpenAIContextWindowTokens       int
	SessionSummariesEnabled         bool
	AgentCredentialNames            []string
	FilesMCPEnabled                 bool
	MCPFilesBaseURL                 string
	MCPFilesCleanupToken            string
	MCPClientEra                    mcpwire.ClientEra
	MCPTasksEnabled                 bool
	MCPDeferredResultsEnabled       bool
	MCPDeferredTimeoutMS            int
	MCPElicitationEnabled           bool
	MCPURLElicitationEnabled        bool
	TeamRoot                        string
	AgentTeamEnabled                bool
	AgentHarnessEnabled             bool
	ProactiveAutoEnabled            bool
	MaxDelegationsPerRun            int
	DelegationResultMaxBytes        int
	QueueMaxWaitMS                  int
	JobTimeoutMS                    int
	JobMaxAttempts                  int
	JobReaperIntervalMS             int
	AutomationTickMS                int
	MaxConcurrentRunsGeneral        int
	AttendedReserveSlots            int
	MaxToolCallsPerRun              int
	ApprovalTTLMS                   int
	WebEnabled                      bool
	WebSearchProvider               string
	WebSearchEndpoint               string
	WebSearchAPIKey                 string
	WebAllowedDomains               []string
	WebDeniedDomains                []string
	WebMaxResponseBytes             int
	WebTimeoutMS                    int
	MCPServerEnabled                bool
	MCPServerAllowedOrigins         []string
	MCPServerPublicURL              string
	MCPOAuthEnabled                 bool
	MCPOAuthDCREnabled              bool
	MCPOAuthAllowedRedirectURIs     []string
	InboundA2AEnabled               bool
	InboundA2APublicURL             string
	InboundA2AAllowedOrigins        []string
	BlindRelayEnabled               bool
	BlindRelayURL                   string
	BlindRelayHubKeyFile            string
	BlindRelayPeersFile             string
	BlindRelayPollIntervalMS        int
	BlindRelayRequestTimeoutMS      int
	BlindRelayEnvelopeTTLMS         int
	BlindRelayMaxPayloadBytes       int
	BlindRelayAllowInsecureLoopback bool
	PublicTLSCertFile               string
	PublicTLSKeyFile                string
	PublicTLSClientCAFile           string
}

type App struct {
	PublicServer   *grpc.Server
	InternalServer *grpc.Server
	Repository     *Repository
	localModel     string
	inner          *app.App
}

type Repository struct{ inner *repository.Repository }

type Run struct {
	Status             string
	ExecutionActive    bool
	AssistantContent   string
	OutcomeReason      string
	CancellationReason string
}

type RoutingRequirements struct {
	AgentID                    string
	ModelProvider              string
	Model                      string
	RequestedTools             []string
	RemoteEgressDecision       bool
	MinimumTeamProtocolVersion int
	ExternalAgentCredentialRef string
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
		ClientAPIKey:                    cfg.ClientAPIKey,
		RuntimeToken:                    cfg.RuntimeToken,
		ApprovalConsumerToken:           cfg.ApprovalConsumerToken,
		ChannelGatewayToken:             cfg.ChannelGatewayToken,
		ApprovalJWTSecret:               cfg.ApprovalJWTSecret,
		EgressSigningSecret:             cfg.EgressSigningSecret,
		IntegrationKey:                  cfg.IntegrationKey,
		DatabasePath:                    cfg.DatabasePath,
		SkillsRoot:                      cfg.SkillsRoot,
		MemoryRoot:                      cfg.MemoryRoot,
		MemoryDisplayRoot:               cfg.MemoryDisplayRoot,
		ToolEvidenceAllowlist:           cfg.ToolEvidenceAllowlist,
		ToolEvidenceMaxBytes:            cfg.ToolEvidenceMaxBytes,
		LocalModel:                      cfg.LocalModel,
		LocalContextWindowTokens:        cfg.LocalContextWindowTokens,
		LocalEmbeddingsEnabled:          cfg.LocalEmbeddingsEnabled,
		LocalEmbeddingsEngine:           cfg.LocalEmbeddingsEngine,
		LocalEmbeddingsURL:              cfg.LocalEmbeddingsURL,
		LocalEmbeddingsModel:            cfg.LocalEmbeddingsModel,
		LocalEmbeddingsTimeoutMS:        cfg.LocalEmbeddingsTimeoutMS,
		OpenAIBaseURL:                   cfg.OpenAIBaseURL,
		OpenAIModel:                     cfg.OpenAIModel,
		OpenAIEnabled:                   cfg.OpenAIEnabled,
		OpenAIContextWindowTokens:       cfg.OpenAIContextWindowTokens,
		SessionSummariesEnabled:         cfg.SessionSummariesEnabled,
		AgentCredentialNames:            cfg.AgentCredentialNames,
		FilesMCPEnabled:                 cfg.FilesMCPEnabled,
		MCPFilesBaseURL:                 cfg.MCPFilesBaseURL,
		MCPFilesCleanupToken:            cfg.MCPFilesCleanupToken,
		MCPClientEra:                    cfg.MCPClientEra,
		MCPTasksEnabled:                 cfg.MCPTasksEnabled,
		MCPDeferredResultsEnabled:       cfg.MCPDeferredResultsEnabled,
		MCPDeferredTimeoutMS:            cfg.MCPDeferredTimeoutMS,
		MCPElicitationEnabled:           cfg.MCPElicitationEnabled,
		MCPURLElicitationEnabled:        cfg.MCPURLElicitationEnabled,
		TeamRoot:                        cfg.TeamRoot,
		AgentTeamEnabled:                cfg.AgentTeamEnabled,
		AgentHarnessEnabled:             cfg.AgentHarnessEnabled,
		ProactiveAutoEnabled:            cfg.ProactiveAutoEnabled,
		MaxDelegationsPerRun:            cfg.MaxDelegationsPerRun,
		DelegationResultMaxBytes:        cfg.DelegationResultMaxBytes,
		QueueMaxWaitMS:                  cfg.QueueMaxWaitMS,
		JobTimeoutMS:                    cfg.JobTimeoutMS,
		JobMaxAttempts:                  cfg.JobMaxAttempts,
		JobReaperIntervalMS:             cfg.JobReaperIntervalMS,
		AutomationTickMS:                cfg.AutomationTickMS,
		MaxConcurrentRunsGeneral:        cfg.MaxConcurrentRunsGeneral,
		AttendedReserveSlots:            cfg.AttendedReserveSlots,
		MaxToolCallsPerRun:              cfg.MaxToolCallsPerRun,
		ApprovalTTLMS:                   cfg.ApprovalTTLMS,
		WebEnabled:                      cfg.WebEnabled,
		WebSearchProvider:               cfg.WebSearchProvider,
		WebSearchEndpoint:               cfg.WebSearchEndpoint,
		WebSearchAPIKey:                 cfg.WebSearchAPIKey,
		WebAllowedDomains:               cfg.WebAllowedDomains,
		WebDeniedDomains:                cfg.WebDeniedDomains,
		WebMaxResponseBytes:             cfg.WebMaxResponseBytes,
		WebTimeoutMS:                    cfg.WebTimeoutMS,
		MCPServerEnabled:                cfg.MCPServerEnabled,
		MCPServerAllowedOrigins:         cfg.MCPServerAllowedOrigins,
		MCPServerPublicURL:              cfg.MCPServerPublicURL,
		MCPOAuthEnabled:                 cfg.MCPOAuthEnabled,
		MCPOAuthDCREnabled:              cfg.MCPOAuthDCREnabled,
		MCPOAuthAllowedRedirectURIs:     cfg.MCPOAuthAllowedRedirectURIs,
		InboundA2AEnabled:               cfg.InboundA2AEnabled,
		InboundA2APublicURL:             cfg.InboundA2APublicURL,
		InboundA2AAllowedOrigins:        cfg.InboundA2AAllowedOrigins,
		BlindRelayEnabled:               cfg.BlindRelayEnabled,
		BlindRelayURL:                   cfg.BlindRelayURL,
		BlindRelayHubKeyFile:            cfg.BlindRelayHubKeyFile,
		BlindRelayPeersFile:             cfg.BlindRelayPeersFile,
		BlindRelayPollIntervalMS:        cfg.BlindRelayPollIntervalMS,
		BlindRelayRequestTimeoutMS:      cfg.BlindRelayRequestTimeoutMS,
		BlindRelayEnvelopeTTLMS:         cfg.BlindRelayEnvelopeTTLMS,
		BlindRelayMaxPayloadBytes:       cfg.BlindRelayMaxPayloadBytes,
		BlindRelayAllowInsecureLoopback: cfg.BlindRelayAllowInsecureLoopback,
		PublicTLSCertFile:               cfg.PublicTLSCertFile,
		PublicTLSKeyFile:                cfg.PublicTLSKeyFile,
		PublicTLSClientCAFile:           cfg.PublicTLSClientCAFile,
	})
	if err != nil {
		return nil, err
	}
	return &App{
		PublicServer:   inner.PublicServer,
		InternalServer: inner.InternalServer,
		Repository:     &Repository{inner: inner.Repository},
		localModel:     cfg.LocalModel,
		inner:          inner,
	}, nil
}

func (a *App) Stop() {
	if a != nil && a.inner != nil {
		a.inner.Stop()
	}
}

func (a *App) SetMCPHTTPClient(client *http.Client) {
	if a != nil && a.inner != nil && a.inner.MCPRegistryService != nil {
		a.inner.MCPRegistryService.SetHTTPClient(client)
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

func (a *App) ValidateRouting(ctx context.Context, req RoutingRequirements) error {
	return a.inner.RuntimeService.ValidateRouting(ctx, repository.RoutingRequirements{
		AgentID:                    req.AgentID,
		ModelProvider:              req.ModelProvider,
		Model:                      req.Model,
		RequestedTools:             req.RequestedTools,
		RemoteEgressDecision:       req.RemoteEgressDecision,
		MinimumTeamProtocolVersion: req.MinimumTeamProtocolVersion,
		ExternalAgentCredentialRef: req.ExternalAgentCredentialRef,
	})
}

func (a *App) ToolsRecorded(ctx context.Context, qualified ...string) bool {
	catalog, err := a.inner.Repository.ListToolCatalog(ctx)
	if err != nil {
		return false
	}
	for _, name := range qualified {
		if !slices.ContainsFunc(catalog, func(entry repository.ToolCatalogEntry) bool {
			return entry.ServerName+"/"+entry.ToolName == name
		}) {
			return false
		}
	}
	return true
}

func (a *App) SetIntegrationHTTPClient(client *http.Client) {
	a.inner.IntegrationService.SetHTTPClient(client)
}

func (a *App) SetGmailEndpoints(apiBaseURL, tokenURL string) {
	a.inner.IntegrationService.SetGmailEndpoints(apiBaseURL, tokenURL)
}

func (a *App) SetIMAPDialer(dialer func(ctx context.Context, hostPort, serverName string) (net.Conn, error)) {
	a.inner.IntegrationService.SetIMAPDialer(dialer)
}

func (a *App) SetWebhookHTTPClient(client *http.Client) {
	a.inner.WebhookService.SetHTTPClient(client)
}

func (a *App) SetA2AHTTPClient(client *http.Client) {
	a.inner.A2AService.SetHTTPClient(client)
}

func (a *App) SetWebHTTPClient(client *http.Client) {
	a.inner.WebService.SetHTTPClient(client)
}

func (a *App) SetWatchHTTPClient(client *http.Client) {
	a.inner.WatchService.SetHTTPClient(client)
}

func (a *App) DisableWatchPacer() {
	a.inner.WatchService.DisablePacer()
}

func (a *App) SetWatchClock(now func() time.Time) {
	a.inner.WatchService.SetClock(now)
}

func (a *App) PollWatch(ctx context.Context, watchID string) error {
	return a.inner.WatchService.PollWatch(ctx, watchID)
}

func (a *App) SetMCPElicitationWaitTTL(ttl time.Duration) {
	a.inner.MCPRegistryService.SetElicitationWaitTTL(ttl)
}

func (a *App) SetMCPElicitationURLLookupIP(lookup backendegress.LookupIP) {
	a.inner.MCPRegistryService.SetElicitationURLLookupIP(lookup)
}

func (a *App) ExpirePendingElicitations(ctx context.Context) error {
	return a.inner.MCPRegistryService.ExpirePendingElicitations(ctx)
}

// PollTelegramBindingOnce runs one deterministic offline Telegram getUpdates
// poll against apiBaseURL using client and returns the advanced offset.
func (a *App) PollTelegramBindingOnce(
	ctx context.Context,
	apiBaseURL string,
	client *http.Client,
	bindingID string,
	offset int64,
) (int64, error) {
	adapter := a.inner.NewTelegramAdapter(telegramadapter.Options{
		APIBaseURL:      apiBaseURL,
		HTTPClient:      client,
		LongPollTimeout: 1,
	})
	return adapter.PollBindingOnce(ctx, bindingID, offset)
}

// DeliverTelegramOnce drains pending outbound Telegram deliveries once against
// apiBaseURL using client.
func (a *App) DeliverTelegramOnce(ctx context.Context, apiBaseURL string, client *http.Client) error {
	adapter := a.inner.NewTelegramAdapter(telegramadapter.Options{
		APIBaseURL:      apiBaseURL,
		HTTPClient:      client,
		LongPollTimeout: 1,
	})
	return adapter.DeliverPendingOnce(ctx)
}

func (a *App) InboundMCPHandler() http.Handler {
	return a.inner.InboundMCPService.Handler()
}

func (a *App) InboundA2AHandler() http.Handler {
	return a.inner.InboundA2AService.Handler()
}

func (a *App) RevokeBlindRelayPeer(ctx context.Context, peerID string) (int, error) {
	if a == nil || a.inner == nil || a.inner.RelayBridge == nil {
		return 0, errors.New("blind relay bridge is not enabled")
	}
	return a.inner.RelayBridge.RevokePeer(ctx, peerID)
}

func (a *App) ExtractMemoryForRun(ctx context.Context, runID string) (int, error) {
	return a.inner.MemoryService.ExtractRunSync(ctx, runID)
}

func (a *App) SyncLocalEmbeddings(ctx context.Context) (int, error) {
	return a.inner.SyncLocalEmbeddings(ctx)
}

func (a *App) KickDeferredPoller(ctx context.Context) error {
	return a.inner.MCPRegistryService.KickOrPollDeferredOperations(ctx)
}

func (a *App) TryEnqueueChannelDeliverable(
	ctx context.Context,
	bindingID, runID, deliveryKey, subjectID, reason string,
	stateVersion int64,
	text string,
) (string, bool, error) {
	binding, err := a.inner.Repository.GetChannelBinding(ctx, bindingID)
	if err != nil {
		return "", false, err
	}
	delivery, err := a.inner.ChannelService.EnqueueDeliverable(ctx, binding, runID, deliveryKey, subjectID, reason, stateVersion, text)
	if err != nil {
		return "", false, err
	}
	return delivery.Status, delivery.IsPointerOnly, nil
}

// TickAutomationsAt runs one scheduler tick at the supplied simulated time so
// deterministic tests can fire due automations without sleeping through real
// intervals.
func (a *App) TickAutomationsAt(ctx context.Context, at time.Time) error {
	scheduler := automationsvc.NewScheduler(a.inner.Repository, a.inner.EventBus, a.inner.RuntimeService, repository.AutomationRunDefaults{
		AgentID:         "general_assistant",
		ModelProvider:   "ollama",
		Model:           a.localModel,
		ValidateRouting: a.inner.RuntimeService.ValidateRouting,
	})
	scheduler.SetClock(func() time.Time { return at })
	return scheduler.Tick(ctx)
}

func (r *Repository) GetRun(ctx context.Context, runID string) (Run, error) {
	run, err := r.inner.GetRun(ctx, runID)
	if err != nil {
		return Run{}, err
	}
	return Run{
		Status:             run.Status,
		ExecutionActive:    run.ExecutionActive,
		AssistantContent:   run.AssistantContent,
		OutcomeReason:      run.OutcomeReason,
		CancellationReason: run.CancellationReason,
	}, nil
}

func (r *Repository) MessageDerivedIndexCounts(ctx context.Context, messageID string) (int, int, error) {
	return r.inner.MessageDerivedIndexCounts(ctx, messageID)
}

func (r *Repository) MemoryNoteDerivedIndexCounts(ctx context.Context, noteID string) (int, int, error) {
	return r.inner.MemoryNoteDerivedIndexCounts(ctx, noteID)
}

func (r *Repository) ChannelInboundEventCount(ctx context.Context) (int, error) {
	return r.inner.ChannelInboundEventCount(ctx)
}

func (r *Repository) ToolEvidenceCounts(ctx context.Context, token string) (int, int, error) {
	return r.inner.ToolEvidenceCounts(ctx, token)
}

func (r *Repository) EffectiveRunFlowTaints(ctx context.Context, runID string) ([]string, error) {
	return r.inner.EffectiveRunFlowTaints(ctx, runID)
}

func (r *Repository) RunTeamRosterCount(ctx context.Context, runID string) (int, error) {
	roster, err := r.inner.RunTeamRoster(ctx, runID)
	if err != nil {
		return 0, err
	}
	return len(roster), nil
}

func (r *Repository) MCPElicitationSealedCount(ctx context.Context) (int, error) {
	return r.inner.MCPElicitationSealedCount(ctx)
}

func (r *Repository) MCPElicitationPlaintextLeakCount(ctx context.Context, sentinel string) (int, error) {
	return r.inner.MCPElicitationPlaintextLeakCount(ctx, sentinel)
}

type IntegrationWrite struct {
	ID          string
	RunID       string
	SessionID   string
	Repository  string
	IssueNumber int
	CommentID   int64
	BodySHA256  string
	State       string
}

func (r *Repository) ListIntegrationWritesForRun(ctx context.Context, runID string) ([]IntegrationWrite, error) {
	rows, err := r.inner.ListIntegrationWritesForRun(ctx, runID)
	if err != nil {
		return nil, err
	}
	out := make([]IntegrationWrite, 0, len(rows))
	for _, row := range rows {
		var cid int64
		if row.CommentID.Valid {
			cid = row.CommentID.Int64
		}
		out = append(out, IntegrationWrite{
			ID:          row.ID,
			RunID:       row.RunID,
			SessionID:   row.SessionID,
			Repository:  row.Repository,
			IssueNumber: row.IssueNumber,
			CommentID:   cid,
			BodySHA256:  row.BodySHA256,
			State:       row.State,
		})
	}
	return out, nil
}

// RegisterLocalMCPServerWithTools registers and enables a local-container MCP
// server with the supplied tool names (safe policy, empty object schema) so
// evaluation fixtures can model local tool profiles (such as Inbox's gmail.*).
func (r *Repository) RegisterLocalMCPServerWithTools(ctx context.Context, name, endpoint string, tools []string) error {
	registration, err := r.inner.RegisterMCPServer(ctx, repository.ImportedMCPServer{
		Name: name, URL: endpoint, Tier: repository.MCPServerTierLocalContainer,
	})
	if err != nil {
		return err
	}
	server := registration.Server
	if err := r.inner.SetMCPServerEnabled(ctx, server.ID, true); err != nil {
		return err
	}
	defs := make([]repository.MCPServerTool, len(tools))
	for i, toolName := range tools {
		defs[i] = repository.MCPServerTool{
			Name:       toolName,
			Policy:     "safe",
			SchemaJSON: `{"type":"object","properties":{},"additionalProperties":false}`,
		}
	}
	return r.inner.ReplaceMCPServerTools(ctx, server.ID, defs)
}

type dropOnceApprovalNotifier struct {
	dropped atomic.Bool
	inner   approvalsvc.Notifier
}

func (n *dropOnceApprovalNotifier) NotifyApprovalUpdated(ctx context.Context, runID, approvalID, statusStr, approvalToken string) error {
	if !n.dropped.Swap(true) {
		return errors.New("simulated lost post-commit approval notification")
	}
	return n.inner.NotifyApprovalUpdated(ctx, runID, approvalID, statusStr, approvalToken)
}

// DropNextApprovalNotification intercepts the next post-commit approval
// notification and drops it so end-to-end tests can verify TUR-024 durable
// ledger recovery. Returns a function reporting whether the drop fired.
func (a *App) DropNextApprovalNotification() func() bool {
	dropper := &dropOnceApprovalNotifier{inner: a.inner.RuntimeService}
	a.inner.ApprovalService.SetNotifier(dropper)
	return dropper.dropped.Load
}

// DeliverPendingApprovalDecisions triggers one TUR-024 durable approval
// delivery recovery sweep.
func (a *App) DeliverPendingApprovalDecisions(ctx context.Context) error {
	return a.inner.RuntimeService.DeliverPendingApprovalDecisions(ctx)
}

// NotifyApprovalUpdated sends a direct approval notification through the
// runtime service (for duplicate-delivery end-to-end tests).
func (a *App) NotifyApprovalUpdated(ctx context.Context, runID, approvalID, statusStr, approvalToken string) error {
	return a.inner.RuntimeService.NotifyApprovalUpdated(ctx, runID, approvalID, statusStr, approvalToken)
}

// GetApprovalDeliveryStatus returns the durable delivery_status and live token
// for approvalID from approval_deliveries.
func (a *App) GetApprovalDeliveryStatus(ctx context.Context, approvalID string) (string, string, error) {
	rec, err := a.inner.Repository.GetApprovalDelivery(ctx, approvalID)
	if err != nil {
		return "", "", err
	}
	return rec.DeliveryStatus, rec.ApprovalToken, nil
}
