package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/attachmentstore"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/auth"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/embeddings"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/health"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/maintenance"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/secretbox"
	a2asvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/a2a"
	agentsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/agents"
	approvalsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/approvals"
	attachmentsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/attachments"
	attentionsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/attention"
	auditsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/audit"
	automationsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/automations"
	channelsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/channels"
	slackadapter "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/channels/slack"
	telegramadapter "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/channels/telegram"
	chatsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/chat"
	devicesvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/devices"
	eventsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	healthsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/health"
	inbounda2asvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/inbounda2a"
	inboundmcpsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/inboundmcp"
	integrationsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/integrations"
	mcpregistrysvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/mcpregistry"
	memorysvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/memory"
	relaybridgesvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/relaybridge"
	runtimesvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/runtime"
	sessionsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/sessions"
	settingssvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/settings"
	skillsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/skills"
	teamsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/team"
	telemetrysvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/telemetry"
	watchesvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/watches"
	websvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/web"
	webhooksvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/webhooks"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/skillfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/teamfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/voice"
	"golang.org/x/sys/unix"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

const maxGRPCMessageSize = 4 * 1024 * 1024
const gracefulStopTimeout = 5 * time.Second
const defaultDeletionReconcileInterval = time.Minute

// maintenanceTicks is the maintenance goroutine's clock: a ticker at
// interval and the function that stops it. A test replaces it to tick without
// waiting out a minute.
var maintenanceTicks = func(interval time.Duration) (<-chan time.Time, func()) {
	ticker := time.NewTicker(interval)
	return ticker.C, ticker.Stop
}

// telegramAdapterOptions builds Options for the Telegram long-polling adapter.
// Tests override this hook to inject an httptest server instead of dialing the
// public Telegram Bot API.
var telegramAdapterOptions = func() telegramadapter.Options {
	return telegramadapter.Options{}
}

// blindRelayOptions builds test-overridable Options overrides (HTTPClient,
// backoff/poll timing, clock) for the blind-relay hub bridge. Production code
// uses the default empty options (strict HTTPS + NoRedirectClient).
var blindRelayOptions = func() relaybridgesvc.Options {
	return relaybridgesvc.Options{}
}

// legacyEventScrubMaxRows is the per-pass bound for TUR-023's legacy event
// scrub at startup and on maintenance continuation ticks. Tests may lower it
// to exercise multi-pass maintenance continuation without seeding thousands
// of rows.
var legacyEventScrubMaxRows = repository.DefaultLegacyEventScrubMaxRows

type App struct {
	PublicServer   *grpc.Server
	InternalServer *grpc.Server

	Repository         *repository.Repository
	EventBus           *eventsvc.Bus
	RuntimeService     *runtimesvc.Server
	IntegrationService *integrationsvc.Server
	WebhookService     *webhooksvc.Server
	InboundMCPService  *inboundmcpsvc.Server
	InboundA2AService  *inbounda2asvc.Server
	ChannelService     *channelsvc.Server
	SlackAdapter       *slackadapter.Adapter
	TelegramAdapter    *telegramadapter.Adapter
	RelayBridge        *relaybridgesvc.Bridge
	A2AService         *a2asvc.Server
	SessionService     *sessionsvc.Server
	EventService       *eventsvc.Server
	ChatService        *chatsvc.Server
	AttachmentService  *attachmentsvc.Server
	ApprovalService    *approvalsvc.Server
	AuditService       *auditsvc.Server
	DeviceService      *devicesvc.Server
	MCPRegistryService *mcpregistrysvc.Server
	MemoryService      *memorysvc.Server
	SettingsService    *settingssvc.Server
	WatchService       *watchesvc.Server
	WebService         *websvc.Server
	HealthService      *healthsvc.Server
	HealthTracker      *health.Tracker
	// InternalIdentityNames is the exact set of least-privilege identity
	// names wired into InternalServer's authorization interceptors — names
	// only, never the bearer tokens or the live, mutable allowlists those
	// identities carry. Exposed so tests can assert against the real
	// configuration — e.g. that every identity name here is a value the
	// audit_logs.actor_type CHECK constraint accepts — rather than a
	// hardcoded copy that can silently drift from it.
	InternalIdentityNames []string

	database        *db.DB
	attachmentStore *attachmentstore.Store
	stopOnce        sync.Once
	reaperCancel    context.CancelFunc
	reaperDone      chan struct{}
	// The scheduler gets its own cancel/done pair rather than sharing the
	// reaper's: they stop independently, and a shutdown that waited on one
	// while the other was still firing runs would be a shutdown that queues
	// work on its way out.
	schedulerCancel         context.CancelFunc
	schedulerDone           chan struct{}
	deletionReconcileCancel context.CancelFunc
	deletionReconcileDone   chan struct{}
	// The maintenance goroutine runs every background duty the reaper must
	// not carry: it runs with the reaper off and never delays its recovery.
	maintenanceCancel context.CancelFunc
	maintenanceDone   chan struct{}
	authFailures      *auth.AsyncFailureRecorder
	localEmbedder     embeddings.Embedder
}

// SyncLocalEmbeddings runs one bounded local semantic embedding sync pass.
func (a *App) SyncLocalEmbeddings(ctx context.Context) (int, error) {
	if a == nil || a.Repository == nil || a.localEmbedder == nil {
		return 0, nil
	}
	return a.Repository.SyncPendingEmbeddings(ctx, a.localEmbedder, repository.DefaultEmbeddingSyncBatchLimit)
}

func New(cfg config.Config) (*App, error) {
	skillsRoot := cfg.SkillsRoot
	if skillsRoot == "" {
		skillsRoot = "/skills"
	}
	for _, deprecated := range cfg.DeprecatedKeys {
		log.Print(deprecated)
	}
	database, err := db.Open(cfg.DatabasePath)
	if err != nil {
		return nil, err
	}
	if err := db.ApplyMigrationsWithSkillsRoot(context.Background(), database, skillsRoot); err != nil {
		_ = database.Close()
		return nil, err
	}
	schemaVersion, err := db.LatestSchemaVersion()
	if err != nil {
		_ = database.Close()
		return nil, errors.New("initialize schema version")
	}

	repo := repository.New(database)
	repo.SetSkillStore(skillfiles.New(skillsRoot))
	teamRoot := cfg.TeamRoot
	if teamRoot == "" {
		teamRoot = "/team"
	}
	repo.SetTeamStore(teamfiles.New(teamRoot))
	if err := repo.ReconcileSkills(context.Background()); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("reconcile skills: %w", err)
	}
	// Conversations created before naming moved to the backend are all called
	// "New chat". Naming only happens as a message is enqueued, so without a
	// pass at startup a conversation the user never writes to again would keep
	// that placeholder forever.
	if _, err := repo.BackfillSessionTitles(context.Background()); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("backfill session titles: %w", err)
	}
	// F20: transition any GitHub comment write-ahead row left pending by a
	// crash to uncertain and write its content-free issue-link notice while
	// its session is still active.
	if _, err := repo.ReconcilePendingIntegrationWritesAtStartup(context.Background()); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("reconcile pending integration writes: %w", err)
	}
	repo.SetProactiveAutoEnabled(cfg.ProactiveAutoEnabled)
	if !cfg.ProactiveAutoEnabled {
		if err := repo.ClearWatchPendingFires(context.Background()); err != nil {
			_ = database.Close()
			return nil, fmt.Errorf("clear watch pending fires: %w", err)
		}
	}
	// Bounded, idempotent scrub of legacy system, error, and unknown event
	// payloads at rest (TUR-023). The public read boundary also enforces strict
	// per-type allowlists, so even rows still draining across maintenance ticks
	// can never surface sensitive data.
	legacyScrubResult, err := repo.ScrubLegacyEventPayloadsWithBounds(
		context.Background(),
		repository.DefaultLegacyEventScrubBatchSize,
		legacyEventScrubMaxRows,
	)
	if err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("scrub legacy event payloads: %w", err)
	}
	var legacyScrubPending atomic.Bool
	legacyScrubPending.Store(legacyScrubResult.HasMore)
	// Compute effective orchestrator settings once at startup (combining `.env`
	// defaults with any persisted OPS-002 settings groups) BEFORE running
	// startup safety checks, crash recovery, or constructing services (Issue 6).
	settingsDefaults := settingssvc.DefaultsFromConfig(cfg)
	effectiveSettings, err := settingssvc.LoadEffectiveSettings(context.Background(), repo, settingsDefaults)
	if err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("load effective server settings: %w", err)
	}
	// A task held for the user's consent outlives a restart, even one that
	// turns the team off, and only the queue bound the recovery loop applies
	// ends one nobody answers.
	if effectiveSettings.Queue.QueueMaxWaitMS == 0 || cfg.JobReaperIntervalMS == 0 {
		waiting, err := repo.DelegationsWaitingForConsent(context.Background())
		if err != nil {
			_ = database.Close()
			return nil, fmt.Errorf("count tasks waiting for consent: %w", err)
		}
		if waiting > 0 {
			_ = database.Close()
			return nil, fmt.Errorf("%d delegated task(s) wait for your consent, so TURING_QUEUE_MAX_WAIT_MS and "+
				"TURING_JOB_REAPER_INTERVAL_MS must be above 0 until they are decided", waiting)
		}
	}
	eventBus := eventsvc.NewBus(128)
	recoveredEvents, err := repo.RecoverAllActiveAssignmentsWithLimit(context.Background(), effectiveSettings.Queue.JobMaxAttempts)
	if err != nil {
		_ = database.Close()
		return nil, err
	}
	approvalService := approvalsvc.New(repo, eventBus, cfg.ApprovalJWTSecret, time.Duration(effectiveSettings.Approvals.ApprovalTimeoutMS)*time.Millisecond)
	approvalService.SetPreviewEndpoint(cfg.MCPFilesBaseURL)
	maxConcurrentRuns := cfg.MaxConcurrentRunsGeneral
	if maxConcurrentRuns <= 0 {
		maxConcurrentRuns = 1
	}
	if cfg.AttendedReserveSlots < 0 || cfg.AttendedReserveSlots >= maxConcurrentRuns {
		_ = database.Close()
		if maxConcurrentRuns == 1 {
			return nil, errors.New("TURING_ATTENDED_RESERVE_SLOTS must be 0 when TURING_MAX_CONCURRENT_RUNS_GENERAL is 1")
		}
		return nil, fmt.Errorf("TURING_ATTENDED_RESERVE_SLOTS must be between 0 and %d (less than TURING_MAX_CONCURRENT_RUNS_GENERAL)", maxConcurrentRuns-1)
	}
	legacyModels := []*turingv1.ModelCapability{{
		Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:            cfg.LocalModel,
		MaxContextTokens: int32(cfg.LocalContextWindowTokens),
		SupportsVision:   cfg.LocalVisionEnabled,
	}}
	if cfg.OpenAIEnabled {
		legacyModels = append(legacyModels, &turingv1.ModelCapability{
			Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE,
			Model:            cfg.OpenAIModel,
			MaxContextTokens: int32(cfg.OpenAIContextWindowTokens),
			SupportsVision:   cfg.OpenAIVisionEnabled,
		})
	}
	runtimeService := runtimesvc.NewWithConfig(repo, eventBus, runtimesvc.DispatchConfig{
		MaxConcurrentRuns:    maxConcurrentRuns,
		AttendedReserveSlots: cfg.AttendedReserveSlots,
		LeaseDuration:        time.Duration(cfg.JobTimeoutMS) * time.Millisecond,
		MaxAttempts:          effectiveSettings.Queue.JobMaxAttempts,
		QueueWait: runtimesvc.QueueWaitPolicy{
			MaxWait:         time.Duration(effectiveSettings.Queue.QueueMaxWaitMS) * time.Millisecond,
			NoWorkerTimeout: time.Duration(effectiveSettings.Queue.QueueNoWorkerTimeoutMS) * time.Millisecond,
			Policy:          runoutcome.QueueTimeoutPolicy(effectiveSettings.Queue.QueueTimeoutPolicy),
		},
		DeltaBatch: runtimesvc.DeltaBatchConfig{
			FlushInterval: time.Duration(effectiveSettings.Streaming.DeltaFlushIntervalMS) * time.Millisecond,
			MaxBytes:      effectiveSettings.Streaming.DeltaFlushMaxBytes,
		},
		LegacyCapabilities: &runtimesvc.LegacyCapabilityProfile{
			Models:                      legacyModels,
			AgentIds:                    []turingv1.AgentId{turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT},
			Tools:                       runtimesvc.LegacyPolicyToolCapabilities(),
			ExternalAgentCredentialRefs: append([]string(nil), cfg.AgentCredentialNames...),
			SupportsExternalAgents:      len(cfg.AgentCredentialNames) > 0,
		},
	}, approvalService)
	sessionService := sessionsvc.New(repo, cfg, runtimeService, eventBus)
	// A vault that is not there is not a reason to refuse to start. Memory
	// reports itself unavailable, offers no tools and refuses every dispatch,
	// which is a state the surface already has to describe — whereas failing
	// here would take the whole app down over a folder the user has not made.
	//
	// It is opened here, before anything that touches the vault runs, and not
	// beside the memory service further down. Resuming an interrupted deletion
	// means removing the notes that session left in the user's vault, and a
	// cleaner asked to do that with no vault attached reports the withdrawal
	// as failed and files one audit row per file — telling the user their notes
	// are still on disk when nothing had gone wrong.
	var memoryVault *memoryfiles.Vault
	if cfg.MemoryRoot != "" {
		memoryVault, err = memoryfiles.Open(cfg.MemoryRoot)
		if err != nil {
			log.Printf("memory vault at %s is unavailable: %v", cfg.MemoryRoot, err)
			memoryVault = nil
		}
	}
	repo.SetMemoryVault(memoryVault)
	// One writing pass over the vault, before the deletion resume and after the
	// vault is attached.
	//
	// The order is the point. A promotion that moved a file and then died
	// leaves a belief with no row and a reservation for an inbox entry that is
	// gone; healing that first means the deletion resume acts on a manifest
	// that matches the disk. Running it afterwards would have the withdrawal
	// decide about rows the heal was about to correct.
	//
	// A vault that is absent or unreadable owes nothing here: memory is already
	// reporting itself unavailable, and refusing to start over a folder the
	// user has not made is exactly what the paragraph above rules out. Any
	// other failure is a vault that is there and could not be reconciled, which
	// is not a state to start serving memory on top of.
	if err := reconcileMemoryVaultAtStartup(repo); err != nil {
		_ = database.Close()
		return nil, err
	}
	var attStore *attachmentstore.Store
	if strings.TrimSpace(cfg.DatabasePath) == "" || cfg.DatabasePath == ":memory:" || strings.HasPrefix(cfg.DatabasePath, "file::memory:") {
		attStore, err = attachmentstore.OpenEphemeral()
	} else {
		absDBPath, absErr := filepath.Abs(cfg.DatabasePath)
		if absErr != nil {
			_ = database.Close()
			return nil, fmt.Errorf("resolve attachment store path: %w", absErr)
		}
		attStore, err = attachmentstore.Open(filepath.Join(filepath.Dir(absDBPath), "attachments"))
	}
	if err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("open attachment store: %w", err)
	}
	started := false
	defer func() {
		if !started {
			_ = attStore.Close()
		}
	}()
	closeResources := func() {
		_ = attStore.Close()
		_ = database.Close()
	}
	repo.SetAttachmentStore(attStore)
	if swept, sweepErr := repo.SweepOrphanAttachmentBlobs(context.Background()); sweepErr != nil {
		log.Printf("sweep orphan attachment blobs at startup: %v", sweepErr)
	} else if swept > 0 {
		log.Printf("swept %d orphan attachment blob(s) at startup", swept)
	}
	// Three scopes, three cleaners, one list. Each owns its own manifest end to
	// end, so one failing store cannot strand another store's files.
	sessionService.RegisterArtifactCleaners(
		sessionsvc.NewMCPArtifactCleaner(
			repo,
			cfg.MCPFilesBaseURL,
			cfg.MCPFilesCleanupToken,
			nil,
		),
		sessionsvc.NewVaultArtifactCleaner(repo),
		sessionsvc.NewAttachmentArtifactCleaner(repo),
	)
	// A withdrawal is not finished while a belief the user kept still cites the
	// conversation it just removed. The rewrite happens as part of the
	// deletion, not on the next restart.
	sessionService.SetMemoryReconcileCompletion(sessionsvc.NewMemoryReconcileCompletion(repo))
	if err := sessionService.ResumePendingDeletions(context.Background()); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("resume pending session deletions: %w", err)
	}
	skillService := skillsvc.New(repo)
	agentService := agentsvc.New(repo, cfg.AgentCredentialNames)
	automationService := automationsvc.New(repo)
	automationService.SetAttentionHints(eventBus)
	automationService.SetEventPublisher(eventBus)
	automationService.SetDispatcher(runtimeService)
	eventService := eventsvc.NewServer(repo, eventBus)
	chatService := chatsvc.NewWithEgressConfig(repo, eventBus, runtimeService, cfg.LocalModel, cfg.OpenAIModel, chatsvc.EgressConfig{
		OpenAIBaseURL: cfg.OpenAIBaseURL,
		SigningSecret: cfg.EgressSigningSecret,
	})
	// Passing the server-side approval signing secret means the cursor MAC key
	// is derived deterministically (auditsvc.New domain-separates it), so a
	// cursor minted before a restart is still accepted after one — as long as
	// this install's approval secret has not changed. The secret is server-side
	// and shared with approval-verifying components, never public clients; only
	// the orchestrator derives this cursor subkey. A public bearer holder cannot
	// forge a cursor MAC, and rotating that bearer alone leaves cursors valid.
	// auditsvc.New never returns or logs the derived key.
	auditService := auditsvc.New(repo, cfg.ApprovalJWTSecret)
	telemetryService := telemetrysvc.New(repo)
	telemetryService.SetQueueCapacity(runtimeService)
	// A missing key is not fatal: everything else still works, and the
	// integrations service says so on its catalogue and refuses to connect an
	// account, rather than storing a credential in the clear. A malformed key
	// never reaches here — config rejects it.
	var integrationSealer *secretbox.Sealer
	if cfg.IntegrationKey != "" {
		integrationSealer, err = secretbox.FromHexKey(cfg.IntegrationKey)
		if err != nil {
			_ = database.Close()
			return nil, fmt.Errorf("initialize integration key: %w", err)
		}
	}
	integrationService := integrationsvc.New(repo, integrationSealer, auditService)
	integrationService.SetApprovalEnforcer(approvalService)
	integrationService.SetRegistryChangeNotifier(runtimeService)
	webhookService := webhooksvc.New(repo, integrationSealer, auditService)
	webhookService.SetApprovalEnforcer(approvalService)
	webhookService.SetRegistryChangeNotifier(runtimeService)
	inboundMCPService := inboundmcpsvc.New(repo, memoryVault, eventBus, runtimeService, integrationSealer, auditService, inboundmcpsvc.Options{
		LocalModel:               cfg.LocalModel,
		AllowedOrigins:           cfg.MCPServerAllowedOrigins,
		PublicURL:                cfg.MCPServerPublicURL,
		OAuthEnabled:             cfg.MCPOAuthEnabled,
		OAuthDCREnabled:          cfg.MCPOAuthDCREnabled,
		OAuthAllowedRedirectURIs: cfg.MCPOAuthAllowedRedirectURIs,
	})
	inboundA2APublicURL := cfg.InboundA2APublicURL
	if inboundA2APublicURL == "" {
		port := cfg.InboundA2APort
		if port <= 0 {
			port = 3003
		}
		inboundA2APublicURL = fmt.Sprintf("http://127.0.0.1:%d", port)
	}
	inboundA2AService := inbounda2asvc.New(repo, eventBus, runtimeService, auditService, inbounda2asvc.Options{
		LocalModel:     cfg.LocalModel,
		PublicURL:      inboundA2APublicURL,
		AllowedOrigins: cfg.InboundA2AAllowedOrigins,
	})
	channelService := channelsvc.New(repo, integrationSealer, eventBus, runtimeService, auditService, channelsvc.Options{
		LocalModel: cfg.LocalModel,
	})
	if err := channelService.RecoverExpiredDeliveries(context.Background()); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("recover expired channel deliveries: %w", err)
	}
	if err := channelService.ReconcileCompletedChannelRuns(context.Background()); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("reconcile completed channel runs: %w", err)
	}
	a2aService := a2asvc.New(repo, integrationSealer, auditService)
	a2aService.SetApprovalEnforcer(approvalService)
	a2aService.SetRegistryChangeNotifier(runtimeService)
	if cfg.ToolEvidenceAllowlist != nil || cfg.ToolEvidenceMaxBytes > 0 {
		allowlist := cfg.ToolEvidenceAllowlist
		if allowlist == nil {
			allowlist = backendegress.DefaultToolEvidenceAllowlist()
		}
		repo.SetToolEvidencePolicy(allowlist, cfg.ToolEvidenceMaxBytes)
	}
	memoryService := memorysvc.New(repo, memoryVault, auditService)
	memoryService.SetCursorHMACKey(cfg.CursorHMACKey)
	memoryService.SetMemoryDisplayRoot(cfg.MemoryDisplayRoot)
	memoryService.SetApprovalEnforcer(approvalService)
	memoryService.SetUnattendedRefuser(runtimeService)
	memoryService.SetRegistryChangeNotifier(runtimeService)
	memoryService.StartPostRunExtractor()
	runtimeService.SetPostRunMemoryExtractor(memoryService)
	var localEmbedder embeddings.Embedder
	if cfg.LocalEmbeddingsEnabled {
		embedClient, embedErr := embeddings.NewLocalClient(embeddings.LocalConfig{
			Engine:  cfg.LocalEmbeddingsEngine,
			BaseURL: cfg.LocalEmbeddingsURL,
			Model:   cfg.LocalEmbeddingsModel,
			Timeout: time.Duration(cfg.LocalEmbeddingsTimeoutMS) * time.Millisecond,
		}, nil)
		if embedErr != nil {
			_ = database.Close()
			return nil, fmt.Errorf("initialize local embeddings client: %w", embedErr)
		}
		localEmbedder = embedClient
		sessionService.SetEmbedder(localEmbedder)
		memoryService.SetEmbedder(localEmbedder)
	}
	webSearchProvider, err := websvc.NewSearchProvider(cfg.WebSearchProvider, cfg.WebSearchEndpoint, cfg.WebSearchAPIKey)
	if err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("initialize web search provider: %w", err)
	}
	webService := websvc.New(repo, websvc.Options{
		Enabled:          cfg.WebEnabled,
		SearchProvider:   webSearchProvider,
		AllowedDomains:   cfg.WebAllowedDomains,
		DeniedDomains:    cfg.WebDeniedDomains,
		MaxResponseBytes: cfg.WebMaxResponseBytes,
		Timeout:          time.Duration(cfg.WebTimeoutMS) * time.Millisecond,
	})
	webService.SetApprovalEnforcer(approvalService)
	chatService.SetWebEgressResolver(webService.WebDestinationsForTools)
	mcpRegistryService := mcpregistrysvc.New(repo, integrationSealer, nil)
	mcpRegistryService.SetAuditRecorder(auditService)
	mcpRegistryService.SetMCPConfigRoot(cfg.MCPConfigRoot)
	mcpRegistryService.SetClientEra(cfg.MCPClientEra)
	mcpRegistryService.SetTasksEnabled(cfg.MCPTasksEnabled)
	mcpRegistryService.SetDeferredResultsEnabled(cfg.MCPDeferredResultsEnabled)
	mcpRegistryService.SetDeferredTimeout(time.Duration(cfg.MCPDeferredTimeoutMS) * time.Millisecond)
	mcpRegistryService.SetElicitationEnabled(cfg.MCPElicitationEnabled)
	mcpRegistryService.SetEventPublisher(eventBus)
	mcpRegistryService.SetDispatcher(runtimeService)
	mcpRegistryService.SetApprovalEnforcer(approvalService)
	// A registered-MCP call an unattended run may not make is failed and
	// published by the runtime, which owns the event bus.
	mcpRegistryService.SetUnattendedRefuser(runtimeService)
	mcpRegistryService.SetRegistryChangeNotifier(runtimeService)
	if cfg.MCPConfigRoot != "" {
		// ReimportConfiguredJSON is the same path the public ReimportMcpJson
		// RPC uses on demand: an absent mcp.json clears any stale issues and
		// starts clean; a malformed document, or a fatal error ImportJSON
		// itself cannot attribute to a single entry (see ImportJSON's own
		// doc comment), is recorded as a bounded "_document" issue —
		// alongside, not instead of, every entry that already committed
		// earlier in the same run — and startup still proceeds. Startup
		// only aborts when the file itself cannot be read, or when even
		// that "_document" bookkeeping write also fails (see
		// recordDocumentRefusal) — both genuine, unrecoverable problems
		// with the config file or the database itself, not a merely
		// interrupted reimport. The error returned here never includes the
		// file's contents or path, but ReimportConfiguredJSON's own local
		// log line for that failure may still name the path
		// (openRegularMCPConfigFile's unix.Open, and the subsequent
		// read/close, can each return an error naming it), which is
		// acceptable for an operator reading their own install's log but
		// must never leave this process as a returned error, an RPC
		// response, or an audit record.
		report, err := mcpRegistryService.ReimportConfiguredJSON(context.Background())
		if err != nil {
			_ = database.Close()
			return nil, fmt.Errorf("import mcp.json: %w", err)
		}
		if len(report.Unsupported) > 0 {
			// A count is the one diagnostic an operator needs at startup —
			// something in mcp.json was refused — without this line
			// becoming a second, unaudited channel for the names, reasons,
			// headers, or tokens that a refusal's details can carry. This
			// count is honest even for a partial run: report.Unsupported
			// (and therefore this count) already reflects any "_document"
			// entry recordDocumentRefusal folded in, on top of every
			// per-entry refusal ImportJSON itself recorded.
			log.Printf("mcp.json import refused %d entries", len(report.Unsupported))
		}
	}
	publicTLSConfig, err := cfg.PublicTLSConfig()
	if err != nil {
		_ = database.Close()
		return nil, err
	}
	blindRelayBundle, err := cfg.ValidateAndLoadBlindRelay()
	if err != nil {
		_ = database.Close()
		return nil, err
	}
	healthTracker := health.NewTracker()
	if err := repo.ClaimDatabaseHealth(healthTracker); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("claim database health: %w", err)
	}
	if err := repo.ProbeDatabaseHealth(context.Background()); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("initial database health probe: %w", err)
	}
	if err := runtimeService.AttachHealth(healthTracker); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("claim runtime health: %w", err)
	}
	if err := mcpRegistryService.AttachHealth(healthTracker, cfg.FilesMCPEnabled); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("claim mcp registry health: %w", err)
	}
	runtimeService.SetBundledMCPHealthObserver(mcpRegistryService)
	scheduler := automationsvc.NewScheduler(repo, eventBus, runtimeService, repository.AutomationRunDefaults{
		AgentID:         "general_assistant",
		ModelProvider:   backendegress.LocalProvider,
		Model:           cfg.LocalModel,
		ValidateRouting: runtimeService.ValidateRouting,
	})
	if err := scheduler.AttachHealth(context.Background(), healthTracker, cfg.AutomationTickMS > 0); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("claim scheduler health: %w", err)
	}
	automationService.SetQuietHealthNotifier(scheduler.RefreshQuietHealth)
	maintenanceLoop := maintenance.New()
	if err := maintenanceLoop.AttachHealth(healthTracker); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("claim maintenance health: %w", err)
	}
	healthService := healthsvc.New(healthTracker, repo, runtimeService, schemaVersion)
	persistAuthFailure := func(ctx context.Context, failure auth.Failure) error {
		payload := map[string]any{
			"method":    failure.Method,
			"requestId": failure.RequestID,
			"userAgent": failure.UserAgent,
			"peer":      failure.Peer,
		}
		if failure.DeviceID != "" {
			payload["deviceId"] = failure.DeviceID
		}
		if failure.Reason != "" {
			payload["reason"] = failure.Reason
		}
		return auditService.Record(ctx, failure.RequestID, failure.ActorType, failure.Peer, "auth.failed", failure.Method, payload)
	}
	authFailures := auth.NewAsyncFailureRecorder(persistAuthFailure)
	deviceService := devicesvc.New(repo, authFailures.Record)
	publicAuth := auth.InterceptorOptions{
		ActorType:                   "client",
		FailureRecorder:             authFailures.Record,
		DeviceAuthenticator:         deviceService.AuthenticateBearer,
		TrackDeviceStream:           deviceService.TrackStream,
		RestrictClientKeyToLoopback: publicTLSConfig != nil,
		UnauthenticatedMethods:      devicesvc.UnauthenticatedMethods(),
	}
	internalAuth := auth.InterceptorOptions{FailureRecorder: authFailures.Record}
	// Two least-privilege internal identities share the internal gRPC port:
	// the runtime claims jobs and reads session history for context and
	// recall; the approval consumer (bundled mcp-files only) may call ConsumeApproval,
	// FinalizeSandboxArtifact, and CheckSessionCapability. Neither token
	// grants the other's methods, so a compromised mcp-files cannot claim a
	// job or read conversation history, and a compromised runtime cannot be
	// swapped in as the approval consumer for a different tool server.
	configuredIdentities := []auth.ServiceIdentity{
		auth.NewServiceIdentity("runtime", cfg.RuntimeToken,
			turingv1.RuntimeService_ConnectWorker_FullMethodName,
			turingv1.SessionService_ListMessages_FullMethodName,
			turingv1.SessionService_SearchMessages_FullMethodName,
			turingv1.SessionService_RecallMessages_FullMethodName,
			turingv1.ApprovalService_GetApprovalForRuntime_FullMethodName,
			turingv1.ApprovalService_ConsumeApproval_FullMethodName,
			turingv1.McpRegistryService_ListMcpServers_FullMethodName,
			turingv1.McpRegistryService_CallRegisteredMcpTool_FullMethodName,
			turingv1.IntegrationService_ListIntegrationTools_FullMethodName,
			turingv1.IntegrationService_CallIntegrationTool_FullMethodName,
			turingv1.WebhookService_ListWebhookTools_FullMethodName,
			turingv1.WebhookService_CallWebhookTool_FullMethodName,
			turingv1.MemoryService_ListMemoryTools_FullMethodName,
			turingv1.MemoryService_CallMemoryTool_FullMethodName,
			turingv1.MemoryService_RecordMemoryTraces_FullMethodName,
			turingv1.MemoryService_RecordToolEvidence_FullMethodName,
			turingv1.TeamService_ListTeamTools_FullMethodName,
			turingv1.TeamService_CallTeamTool_FullMethodName,
			turingv1.WebService_ListWebTools_FullMethodName,
			turingv1.WebService_CallWebTool_FullMethodName,
			turingv1.A2AService_ListA2ATools_FullMethodName,
			turingv1.A2AService_CallA2ATool_FullMethodName,
			turingv1.AttachmentService_FetchAttachmentForRuntime_FullMethodName,
		),
		auth.NewServiceIdentity("approval-consumer", cfg.ApprovalConsumerToken,
			turingv1.ApprovalService_ConsumeApproval_FullMethodName,
			turingv1.ApprovalService_FinalizeSandboxArtifact_FullMethodName,
			turingv1.ApprovalService_CheckSessionCapability_FullMethodName,
		),
	}
	if cfg.ChannelGatewayToken != "" {
		// Service-scoped channel gateway identity (CHN-001): may invoke only
		// the three narrow internal ChannelService RPCs and can never
		// impersonate runtime, approval-consumer, or desktop client.
		configuredIdentities = append(configuredIdentities, auth.NewServiceIdentity("channel-gateway", cfg.ChannelGatewayToken,
			turingv1.ChannelService_IngestChannelEvent_FullMethodName,
			turingv1.ChannelService_PollOutboundDeliveries_FullMethodName,
			turingv1.ChannelService_ReportDeliveryOutcome_FullMethodName,
		))
	}
	internalIdentities, err := auth.NewInternalIdentities(configuredIdentities)
	if err != nil {
		_ = database.Close()
		return nil, err
	}
	internalIdentityNames := make([]string, len(internalIdentities))
	for i, identity := range internalIdentities {
		internalIdentityNames[i] = identity.Name
	}
	for _, event := range recoveredEvents {
		eventBus.Publish(eventsvc.Event{
			EventID: event.EventID, SessionID: event.SessionID, RunID: event.RunID.String,
			TraceID: event.TraceID, Sequence: event.Sequence, Type: event.Type, CreatedAt: event.CreatedAt, PayloadJSON: event.PayloadJSON,
		})
	}

	publicServerOpts := []grpc.ServerOption{
		grpc.UnaryInterceptor(auth.UnaryInterceptor(cfg.ClientAPIKey, publicAuth)),
		grpc.StreamInterceptor(auth.StreamInterceptor(cfg.ClientAPIKey, publicAuth)),
		grpc.MaxRecvMsgSize(maxGRPCMessageSize),
		grpc.MaxSendMsgSize(maxGRPCMessageSize),
	}
	if publicTLSConfig != nil {
		publicServerOpts = append(publicServerOpts, grpc.Creds(credentials.NewTLS(publicTLSConfig)))
	}
	publicServer := grpc.NewServer(publicServerOpts...)
	internalServer := grpc.NewServer(
		grpc.UnaryInterceptor(auth.UnaryIdentityInterceptor(internalIdentities, internalAuth)),
		grpc.StreamInterceptor(auth.StreamIdentityInterceptor(internalIdentities, internalAuth)),
		grpc.MaxRecvMsgSize(maxGRPCMessageSize),
		grpc.MaxSendMsgSize(maxGRPCMessageSize),
	)

	turingv1.RegisterHealthServiceServer(publicServer, healthService)
	turingv1.RegisterSessionServiceServer(publicServer, sessionService)
	// Public only: the runtime never reads skills over gRPC, it receives the
	// snapshot on the job it claims.
	turingv1.RegisterSkillServiceServer(publicServer, skillService)
	// Public only, for the same reason: the runtime is handed the destination
	// on the job it claims and never asks for it.
	turingv1.RegisterExternalAgentServiceServer(publicServer, agentService)
	// Split like memory: enabling and granting a specialist are the user's
	// decisions, while the team tool a run is offered is the runtime's to
	// read. Neither facet can do the other's half.
	teamService := teamsvc.New(repo, runtimeService, cfg.LocalModel, effectiveSettings.Delegation.AgentTeamEnabled)
	teamService.SetApprovalEnforcer(approvalService)
	teamService.SetEventPublisher(eventBus)
	teamService.SetAuditRecorder(auditService)
	teamService.SetMaxDelegationsPerRun(effectiveSettings.Delegation.MaxDelegationsPerRun)
	teamService.SetDelegationResultMaxBytes(effectiveSettings.Delegation.DelegationResultMaxBytes)
	teamService.SetEgressSigningSecret(cfg.EgressSigningSecret)
	teamService.SetWebEgressResolver(webService.WebDestinationsForTools)
	if cfg.MCPFilesBaseURL != "" && cfg.MCPFilesCleanupToken != "" {
		teamService.SetArtifactCopier(teamsvc.NewMCPArtifactCopier(cfg.MCPFilesBaseURL, cfg.MCPFilesCleanupToken, nil))
	}
	// A task's profile file is authority too: the runtime resolves it through
	// the team's resolver between a task's claim and its send.
	runtimeService.SetDelegationAuthority(teamService)
	runtimeService.SetContinuationArtifactPreparer(teamService)
	if err := teamService.FailStalePendingHandoffs(context.Background()); err != nil {
		log.Printf("fail stale pending delegation handoffs at startup: %v", err)
	}
	chatService.SetDeferredMCPResultsEnabled(cfg.MCPDeferredResultsEnabled)
	// Always wire teamService so live OPS-002 updates to agent_team_enabled
	// take effect on the very next turn without a restart, and MCPP-005 can
	// freeze local-model continuations whenever deferred results are enabled.
	chatService.SetTeamRoster(teamService)
	settingsService := settingssvc.New(
		repo,
		settingsDefaults,
		teamService,
		approvalService,
		runtimeService,
	)
	settingsService.SeedAppliedRevisions(effectiveSettings)
	// Public only: orchestrator settings are the owner's to change and must
	// never be reachable by internal worker or tool-server identities (OPS-002).
	turingv1.RegisterSettingsServiceServer(publicServer, settingsService)
	turingv1.RegisterTeamServiceServer(publicServer, teamsvc.NewPublicServer(teamService))
	// The public facet manages connections; the internal facet can only list
	// and dispatch tools. Neither facet ever returns a sealed credential.
	turingv1.RegisterIntegrationServiceServer(publicServer, integrationsvc.NewPublicServer(integrationService))
	turingv1.RegisterWebhookServiceServer(publicServer, webhooksvc.NewPublicServer(webhookService))
	// Public only: pairing, scoping, rotating, and revoking external inbound
	// MCP clients, OAuth requests, event subscriptions, and inbound A2A peers
	// are owner actions.
	turingv1.RegisterInboundMcpServiceServer(publicServer, inboundMCPService)
	turingv1.RegisterInboundA2AServiceServer(publicServer, inboundA2AService)
	// Split public/internal facets for CHN-001: owner manages channel bindings
	// and reads delivery state on publicServer; only `channel-gateway` invokes
	// ingest/poll/report on internalServer.
	turingv1.RegisterChannelServiceServer(publicServer, channelsvc.NewPublicServer(channelService))
	turingv1.RegisterA2AServiceServer(publicServer, a2asvc.NewPublicServer(a2aService))
	turingv1.RegisterMcpRegistryServiceServer(publicServer, mcpregistrysvc.NewPublicServer(mcpRegistryService))
	// Split the same way, and for the same reason: reading the vault and
	// deciding a proposal are the user's, while discovering and running a
	// memory tool is the runtime's. Neither facet can do the other's half.
	turingv1.RegisterMemoryServiceServer(publicServer, memorysvc.NewPublicServer(memoryService))
	// Public only: nothing outside the orchestrator schedules a run, and the
	// runtime has no reason to read the automation library. The owner's quiet
	// switch lives here too, so no internal identity can set it.
	turingv1.RegisterAutomationServiceServer(publicServer, automationService)
	// Public only, and read-only. The runtime has nothing to ask it, and there
	// is no internal registration because nothing off this process should be
	// able to read a usage report either.
	turingv1.RegisterTelemetryServiceServer(publicServer, telemetryService)
	turingv1.RegisterEventServiceServer(publicServer, eventService)
	turingv1.RegisterChatServiceServer(publicServer, chatService)
	turingv1.RegisterApprovalServiceServer(publicServer, approvalsvc.NewPublicServer(approvalService))
	// Public only: this is the user reading what was recorded about their own
	// install. The runtime has nothing to ask it and holding the internal
	// token should never be enough to read every client's audit trail.
	turingv1.RegisterAuditServiceServer(publicServer, auditService)
	// Public only, for the same reason: the Needs-you queue is what waits on
	// the owner, and no internal identity has anything to ask it.
	attentionService := attentionsvc.New(repo, eventBus)
	turingv1.RegisterAttentionServiceServer(publicServer, attentionService)
	// Public only: per-device pairing, rotation, and revocation belong to
	// remote clients and the owner, never to internal workers or tool servers.
	turingv1.RegisterDeviceServiceServer(publicServer, deviceService)
	// Public only: proactive GitHub watches and proposal decisions belong
	// strictly to the owner; no worker or internal identity may read or mutate them.
	watchService := watchesvc.New(repo, integrationSealer, watchesvc.Options{
		LocalModel:           cfg.LocalModel,
		ProactiveAutoEnabled: cfg.ProactiveAutoEnabled,
		ValidateRouting:      runtimeService.ValidateRouting,
	})
	watchService.SetAttentionHints(eventBus)
	watchService.SetEventPublisher(eventBus)
	watchService.SetDispatcher(runtimeService)
	watchService.SetSessionWithdrawer(sessionService.BeginWatchThreadWithdrawal)
	automationService.SetQuietActivatedHook(watchService.CancelAllPolls)
	var sttProvider voice.STTProvider
	if cfg.VoiceSTTURL != "" {
		sttProvider, err = voice.NewLocalSTT(voice.LocalSTTConfig{
			BaseURL: cfg.VoiceSTTURL,
			Model:   cfg.VoiceSTTModel,
			Timeout: time.Duration(cfg.VoiceTimeoutMS) * time.Millisecond,
		}, nil)
		if err != nil {
			closeResources()
			return nil, fmt.Errorf("initialize local voice STT provider: %w", err)
		}
	}
	var ttsProvider voice.TTSProvider
	if cfg.VoiceTTSURL != "" {
		ttsProvider, err = voice.NewLocalTTS(voice.LocalTTSConfig{
			BaseURL: cfg.VoiceTTSURL,
			Model:   cfg.VoiceTTSModel,
			Voice:   cfg.VoiceTTSVoice,
			Timeout: time.Duration(cfg.VoiceTimeoutMS) * time.Millisecond,
		}, nil)
		if err != nil {
			closeResources()
			return nil, fmt.Errorf("initialize local voice TTS provider: %w", err)
		}
	}
	attachmentService := attachmentsvc.New(repo, attStore, auditService, attachmentsvc.Options{
		STT:                     sttProvider,
		TTS:                     ttsProvider,
		EphemeralAudioTTL:       time.Duration(cfg.VoiceAudioTTLSeconds) * time.Second,
		EphemeralAudioTTLZeroOK: cfg.VoiceAudioTTLSet,
	})
	turingv1.RegisterAttachmentServiceServer(publicServer, attachmentsvc.NewPublicServer(attachmentService))
	turingv1.RegisterWatchServiceServer(publicServer, watchService)

	var relayBridge *relaybridgesvc.Bridge
	if cfg.BlindRelayEnabled {
		// Dedicated in-process public gRPC server for SEC-001 paired devices
		// arriving via the blind relay: requiredToken is empty so
		// TURING_CLIENT_API_KEY can never authenticate over the relay, and
		// every connection carries a synthetic non-loopback peer address.
		relayPublicAuth := auth.InterceptorOptions{
			ActorType:                   "device",
			FailureRecorder:             authFailures.Record,
			DeviceAuthenticator:         deviceService.AuthenticateBearer,
			RestrictClientKeyToLoopback: true,
			UnauthenticatedMethods:      devicesvc.UnauthenticatedMethods(),
		}
		relayPublicServer := grpc.NewServer(
			grpc.UnaryInterceptor(auth.UnaryInterceptor("", relayPublicAuth)),
			grpc.MaxRecvMsgSize(maxGRPCMessageSize),
			grpc.MaxSendMsgSize(maxGRPCMessageSize),
		)
		turingv1.RegisterHealthServiceServer(relayPublicServer, healthService)
		turingv1.RegisterSessionServiceServer(relayPublicServer, sessionService)
		turingv1.RegisterSkillServiceServer(relayPublicServer, skillService)
		turingv1.RegisterExternalAgentServiceServer(relayPublicServer, agentService)
		turingv1.RegisterSettingsServiceServer(relayPublicServer, settingsService)
		turingv1.RegisterTeamServiceServer(relayPublicServer, teamsvc.NewPublicServer(teamService))
		turingv1.RegisterIntegrationServiceServer(relayPublicServer, integrationsvc.NewPublicServer(integrationService))
		turingv1.RegisterWebhookServiceServer(relayPublicServer, webhooksvc.NewPublicServer(webhookService))
		turingv1.RegisterInboundMcpServiceServer(relayPublicServer, inboundMCPService)
		turingv1.RegisterInboundA2AServiceServer(relayPublicServer, inboundA2AService)
		turingv1.RegisterChannelServiceServer(relayPublicServer, channelsvc.NewPublicServer(channelService))
		turingv1.RegisterA2AServiceServer(relayPublicServer, a2asvc.NewPublicServer(a2aService))
		turingv1.RegisterMcpRegistryServiceServer(relayPublicServer, mcpregistrysvc.NewPublicServer(mcpRegistryService))
		turingv1.RegisterMemoryServiceServer(relayPublicServer, memorysvc.NewPublicServer(memoryService))
		turingv1.RegisterAutomationServiceServer(relayPublicServer, automationService)
		turingv1.RegisterTelemetryServiceServer(relayPublicServer, telemetryService)
		turingv1.RegisterEventServiceServer(relayPublicServer, eventService)
		turingv1.RegisterChatServiceServer(relayPublicServer, chatService)
		turingv1.RegisterApprovalServiceServer(relayPublicServer, approvalsvc.NewPublicServer(approvalService))
		turingv1.RegisterAuditServiceServer(relayPublicServer, auditService)
		turingv1.RegisterAttentionServiceServer(relayPublicServer, attentionService)
		turingv1.RegisterDeviceServiceServer(relayPublicServer, deviceService)
		turingv1.RegisterAttachmentServiceServer(relayPublicServer, attachmentsvc.NewPublicServer(attachmentService))
		turingv1.RegisterWatchServiceServer(relayPublicServer, watchService)

		grpcDispatcher, err := relaybridgesvc.NewUnaryGRPCDispatcher(relayPublicServer, cfg.BlindRelayMaxPayloadBytes)
		if err != nil {
			_ = database.Close()
			return nil, fmt.Errorf("initialize blind relay gRPC dispatcher: %w", err)
		}
		bridgeOpts := blindRelayOptions()
		bridgeOpts.RelayURL = cfg.BlindRelayURL
		bridgeOpts.HubIdentity = blindRelayBundle.HubIdentity
		bridgeOpts.Peers = blindRelayBundle.Peers
		bridgeOpts.PeersFile = cfg.BlindRelayPeersFile
		bridgeOpts.GRPCDispatcher = grpcDispatcher
		bridgeOpts.Audit = auditService
		bridgeOpts.AllowInsecureLoopback = cfg.BlindRelayAllowInsecureLoopback
		if cfg.MCPServerEnabled {
			bridgeOpts.MCPHandler = inboundMCPService.Handler()
		}
		if cfg.InboundA2AEnabled {
			bridgeOpts.A2AHandler = inboundA2AService.Handler()
		}
		if bridgeOpts.PollInterval <= 0 && cfg.BlindRelayPollIntervalMS > 0 {
			bridgeOpts.PollInterval = time.Duration(cfg.BlindRelayPollIntervalMS) * time.Millisecond
		}
		if bridgeOpts.RequestTimeout <= 0 && cfg.BlindRelayRequestTimeoutMS > 0 {
			bridgeOpts.RequestTimeout = time.Duration(cfg.BlindRelayRequestTimeoutMS) * time.Millisecond
		}
		if bridgeOpts.EnvelopeTTL <= 0 && cfg.BlindRelayEnvelopeTTLMS > 0 {
			bridgeOpts.EnvelopeTTL = time.Duration(cfg.BlindRelayEnvelopeTTLMS) * time.Millisecond
		}
		if bridgeOpts.MaxPayloadBytes <= 0 && cfg.BlindRelayMaxPayloadBytes > 0 {
			bridgeOpts.MaxPayloadBytes = cfg.BlindRelayMaxPayloadBytes
		}
		relayBridge, err = relaybridgesvc.New(bridgeOpts)
		if err != nil {
			grpcDispatcher.Close()
			_ = database.Close()
			return nil, fmt.Errorf("initialize blind relay bridge: %w", err)
		}
		if err := relayBridge.AttachHealth(healthTracker); err != nil {
			relayBridge.Stop()
			_ = database.Close()
			return nil, fmt.Errorf("claim blind relay health: %w", err)
		}
	}
	turingv1.RegisterSessionServiceServer(internalServer, sessionService)
	turingv1.RegisterApprovalServiceServer(internalServer, approvalsvc.NewInternalServer(approvalService))
	turingv1.RegisterRuntimeServiceServer(internalServer, runtimeService)
	turingv1.RegisterMcpRegistryServiceServer(internalServer, mcpregistrysvc.NewInternalServer(mcpRegistryService))
	turingv1.RegisterIntegrationServiceServer(internalServer, integrationsvc.NewInternalServer(integrationService))
	turingv1.RegisterWebhookServiceServer(internalServer, webhooksvc.NewInternalServer(webhookService))
	turingv1.RegisterChannelServiceServer(internalServer, channelsvc.NewInternalServer(channelService))
	turingv1.RegisterA2AServiceServer(internalServer, a2asvc.NewInternalServer(a2aService))
	turingv1.RegisterMemoryServiceServer(internalServer, memorysvc.NewInternalServer(memoryService))
	turingv1.RegisterTeamServiceServer(internalServer, teamsvc.NewInternalServer(teamService))
	turingv1.RegisterWebServiceServer(internalServer, webService)
	turingv1.RegisterAttachmentServiceServer(internalServer, attachmentsvc.NewInternalServer(attachmentService))

	application := &App{
		PublicServer:          publicServer,
		InternalServer:        internalServer,
		Repository:            repo,
		EventBus:              eventBus,
		RuntimeService:        runtimeService,
		IntegrationService:    integrationService,
		WebhookService:        webhookService,
		InboundMCPService:     inboundMCPService,
		InboundA2AService:     inboundA2AService,
		ChannelService:        channelService,
		RelayBridge:           relayBridge,
		A2AService:            a2aService,
		SessionService:        sessionService,
		EventService:          eventService,
		ChatService:           chatService,
		AttachmentService:     attachmentService,
		ApprovalService:       approvalService,
		AuditService:          auditService,
		DeviceService:         deviceService,
		MCPRegistryService:    mcpRegistryService,
		MemoryService:         memoryService,
		SettingsService:       settingsService,
		WatchService:          watchService,
		WebService:            webService,
		HealthService:         healthService,
		HealthTracker:         healthTracker,
		InternalIdentityNames: internalIdentityNames,
		database:              database,
		attachmentStore:       attStore,
		authFailures:          authFailures,
		localEmbedder:         localEmbedder,
		reaperDone:            make(chan struct{}),
		schedulerDone:         make(chan struct{}),
		deletionReconcileDone: make(chan struct{}),
		maintenanceDone:       make(chan struct{}),
	}
	reaperCtx, reaperCancel := context.WithCancel(context.Background())
	application.reaperCancel = reaperCancel
	if cfg.JobReaperIntervalMS > 0 {
		go func() {
			defer close(application.reaperDone)
			runtimeService.RunRecoveryLoop(reaperCtx, time.Duration(cfg.JobReaperIntervalMS)*time.Millisecond)
		}()
	} else {
		reaperCancel()
		close(application.reaperDone)
	}
	schedulerCtx, schedulerCancel := context.WithCancel(context.Background())
	application.schedulerCancel = schedulerCancel
	if cfg.AutomationTickMS > 0 {
		go func() {
			defer close(application.schedulerDone)
			scheduler.Run(schedulerCtx, time.Duration(cfg.AutomationTickMS)*time.Millisecond)
		}()
	} else {
		schedulerCancel()
		close(application.schedulerDone)
	}
	deletionReconcileCtx, deletionReconcileCancel := context.WithCancel(context.Background())
	application.deletionReconcileCancel = deletionReconcileCancel
	deletionReconcileInterval := defaultDeletionReconcileInterval
	if cfg.JobReaperIntervalMS > 0 {
		deletionReconcileInterval = time.Duration(cfg.JobReaperIntervalMS) * time.Millisecond
	}
	go func() {
		defer close(application.deletionReconcileDone)
		ticker := time.NewTicker(deletionReconcileInterval)
		defer ticker.Stop()
		for {
			select {
			case <-deletionReconcileCtx.Done():
				return
			case <-ticker.C:
				if err := sessionService.ResumePendingDeletions(deletionReconcileCtx); err != nil {
					// A durable receipt remains retryable; this loop must not
					// die because one external cleanup endpoint is offline.
					fmt.Printf("resume pending session deletions: %v\n", err)
				}
			}
		}
	}()
	// One goroutine for every background duty, at the reaper's interval or a
	// minute, whichever is shorter, and a minute with the reaper off. Later
	// duties register here rather than starting a loop of their own.
	maintenanceLoop.Register("probe database health", repo.ProbeDatabaseHealth)
	maintenanceLoop.Register("withdraw tasks of revoked specialists", teamService.CancelRevokedDelegations)
	maintenanceLoop.Register("fail stale pending delegation handoffs", teamService.FailStalePendingHandoffs)
	// The owner's quiet switch: turning it on kicks the loop so its drain
	// starts at once, and a drain a crash cut short resumes on the next tick.
	maintenanceLoop.Register("drain unattended work after quiet", automationService.DrainUnattendedQuiet)
	// Bound expired/consumed pairing challenges and expired/revoked tokens.
	maintenanceLoop.Register("purge expired device auth state", deviceService.PurgeExpired)
	// Expire past-deadline approvals and redeliver any lost/deferred approval
	// decisions from the durable approval_deliveries ledger (TUR-024 / TUR-012).
	maintenanceLoop.Register("expire due approvals", approvalService.ExpireDueApprovals)
	maintenanceLoop.Register("deliver pending approval decisions", runtimeService.DeliverPendingApprovalDecisions)
	// Drain any remaining legacy system/error/unknown event rows if startup hit
	// its per-pass scrub bound; a single atomic check once clean.
	maintenanceLoop.Register("scrub legacy event payloads", func(ctx context.Context) error {
		if !legacyScrubPending.Load() {
			return nil
		}
		res, err := repo.ScrubLegacyEventPayloadsWithBounds(
			ctx,
			repository.DefaultLegacyEventScrubBatchSize,
			legacyEventScrubMaxRows,
		)
		if err != nil {
			return err
		}
		if !res.HasMore {
			legacyScrubPending.Store(false)
		}
		return nil
	})
	// Bound expired OAuth 2.1 auth requests/codes/tokens and inbound MCP/A2A task handles.
	maintenanceLoop.Register("purge expired inbound bridge state", inboundMCPService.PurgeExpired)
	// Enforce the documented 30-day retention ceiling on unreviewed locally
	// auto-extracted memory inbox proposals (MEM-009).
	maintenanceLoop.Register("purge expired auto-extracted memory candidates", memoryService.PurgeExpiredAutoExtractedCandidates)
	// Safety-net tick for durable MCPP-005 deferred remote MCP operations
	// (non-blocking kick when the dedicated poller loop is running), and
	// MCPP-007 pending form elicitation expiration.
	if err := mcpRegistryService.PurgeOrphanedInlineElicitations(context.Background()); err != nil {
		log.Printf("purge orphaned inline MCP elicitations: %v", err)
	}
	maintenanceLoop.Register("poll deferred MCP operations", mcpRegistryService.KickOrPollDeferredOperations)
	maintenanceLoop.Register("expire pending MCP elicitations", mcpRegistryService.ExpirePendingElicitations)
	if localEmbedder != nil {
		maintenanceLoop.Register("sync local semantic embeddings", func(ctx context.Context) error {
			_, err := repo.SyncPendingEmbeddings(ctx, localEmbedder, repository.DefaultEmbeddingSyncBatchLimit)
			return err
		})
	}
	// CHN-000/CHN-002: recover expired in-flight deliveries as uncertain, reconcile completed runs, and prune bounded retention.
	maintenanceLoop.Register("recover expired channel deliveries", channelService.RecoverExpiredDeliveries)
	maintenanceLoop.Register("reconcile completed channel runs", channelService.ReconcileCompletedChannelRuns)
	maintenanceLoop.Register("prune expired channel records", channelService.PruneExpiredRecords)
	// PRO-001: bounded retention sweep (F20 write-ahead hashes, 24h watch
	// receipts, 30d excerpts & copies, F17 dismissed excerpts, deleting watches)
	// and due GitHub watch polling on the maintenance goroutine (never the job reaper).
	maintenanceLoop.Register("sweep proactive watch and integration retention", watchService.SweepRetentionDuty)
	maintenanceLoop.Register("poll due GitHub watches", watchService.PollDueWatchesDuty)
	// MOD-001 / MOD-003: purge expired ephemeral voice audio and abandoned staged attachments.
	maintenanceLoop.Register("purge expired attachments", attachmentService.PurgeExpiredAttachments)
	automationService.SetQuietDrainTrigger(maintenanceLoop.Kick)
	maintenanceCtx, maintenanceCancel := context.WithCancel(context.Background())
	application.maintenanceCancel = maintenanceCancel
	ticks, stopTicks := maintenanceTicks(maintenance.Interval(time.Duration(cfg.JobReaperIntervalMS) * time.Millisecond))
	go func() {
		defer close(application.maintenanceDone)
		defer stopTicks()
		maintenanceLoop.Run(maintenanceCtx, ticks)
	}()
	startDeferredPoller := cfg.MCPDeferredResultsEnabled
	if !startDeferredPoller {
		if activeOps, countErr := repo.CountActiveMCPDeferredOperations(context.Background()); countErr == nil && activeOps > 0 {
			startDeferredPoller = true
		}
	}
	if startDeferredPoller {
		mcpRegistryService.StartDeferredPoller(context.Background())
	}
	channelService.StartWatcher()
	if cfg.SlackSocketModeEnabled {
		slackAdapter := slackadapter.NewAdapter(repo, integrationSealer, channelsvc.NewInternalServer(channelService), slackadapter.Options{})
		channelService.AddOnBindingChanged(slackAdapter.Refresh)
		channelService.AddOnDeliveryEnqueued(slackAdapter.Refresh)
		application.SlackAdapter = slackAdapter
		slackAdapter.Start(context.Background())
	}
	if cfg.TelegramPollingEnabled {
		tgAdapter := telegramadapter.NewAdapter(repo, integrationSealer, channelsvc.NewInternalServer(channelService), telegramAdapterOptions())
		channelService.AddOnBindingChanged(tgAdapter.Refresh)
		channelService.AddOnDeliveryEnqueued(tgAdapter.Refresh)
		application.TelegramAdapter = tgAdapter
		tgAdapter.Start(context.Background())
	}
	if cfg.MCPServerEnabled {
		inboundMCPService.StartPublisher(context.Background())
	}
	if relayBridge != nil {
		relayBridge.Start(context.Background())
	}
	started = true
	return application, nil
}

func (a *App) Stop() {
	if a == nil {
		return
	}
	a.stopOnce.Do(func() {
		if a.RelayBridge != nil {
			a.RelayBridge.Stop()
		}
		if a.MCPRegistryService != nil {
			a.MCPRegistryService.StopDeferredPoller()
		}
		if a.SlackAdapter != nil {
			a.SlackAdapter.Stop()
		}
		if a.TelegramAdapter != nil {
			a.TelegramAdapter.Stop()
		}
		if a.ChannelService != nil {
			a.ChannelService.StopWatcher()
		}
		if a.WatchService != nil {
			a.WatchService.Stop()
		}
		if a.InboundMCPService != nil {
			a.InboundMCPService.StopPublisher()
		}
		if a.reaperCancel != nil {
			a.reaperCancel()
		}
		if a.reaperDone != nil {
			<-a.reaperDone
		}
		if a.schedulerCancel != nil {
			a.schedulerCancel()
		}
		if a.schedulerDone != nil {
			<-a.schedulerDone
		}
		if a.deletionReconcileCancel != nil {
			a.deletionReconcileCancel()
		}
		if a.deletionReconcileDone != nil {
			<-a.deletionReconcileDone
		}
		if a.maintenanceCancel != nil {
			a.maintenanceCancel()
		}
		if a.maintenanceDone != nil {
			<-a.maintenanceDone
		}
		var wg sync.WaitGroup
		if a.PublicServer != nil {
			wg.Add(1)
			go func() {
				defer wg.Done()
				stopGRPCServer(a.PublicServer)
			}()
		}
		if a.InternalServer != nil {
			wg.Add(1)
			go func() {
				defer wg.Done()
				stopGRPCServer(a.InternalServer)
			}()
		}
		wg.Wait()
		if a.RuntimeService != nil {
			a.RuntimeService.WaitForWorkerStreams()
		}
		if a.MemoryService != nil {
			a.MemoryService.StopPostRunExtractor()
		}
		if a.authFailures != nil {
			closeCtx, cancel := context.WithTimeout(context.Background(), gracefulStopTimeout)
			_ = a.authFailures.Close(closeCtx)
			cancel()
		}
		if a.attachmentStore != nil {
			_ = a.attachmentStore.Close()
		}
		if a.database != nil {
			_ = a.database.Close()
		}
	})
}

// reconcileMemoryVaultAtStartup runs the one writing pass over the vault that
// startup owes, and decides what a failure of it means.
//
// An install with no vault attached, or one whose folder is not there, owes
// nothing: memory already reports itself unavailable through the whole surface,
// and refusing to start over a folder the user has not created would take the
// app down for a feature they are not using.
//
// A vault past the scan bound is the same kind of answer and is tolerated for
// the same reason. The bound exists so a very large vault cannot stall the app;
// making it stop the app from starting at all would be the exact outcome it was
// put there to prevent. What it costs is real and confined: indexing and search
// are degraded until the vault is smaller, the pass says so every time it runs,
// and the two pinned documents — opened by name, with no walk behind them — are
// untouched, so persona, profile and every conversation still work.
//
// Every other failure is a vault that exists and a database that could not be
// brought into line with it. Starting on top of that would serve an index the
// pass had already decided was wrong, so it is fatal and legible.
func reconcileMemoryVaultAtStartup(repo *repository.Repository) error {
	_, err := repo.ReconcileMemoryVault(context.Background())
	switch {
	case err == nil:
		return nil
	case errors.Is(err, repository.ErrMemoryVaultUnavailable),
		errors.Is(err, memoryfiles.ErrVaultTooLarge),
		errors.Is(err, os.ErrNotExist),
		errors.Is(err, unix.ENOENT):
		log.Printf("memory vault reconcile skipped: %v", err)
		return nil
	default:
		return fmt.Errorf("reconcile memory vault: %w", err)
	}
}

func stopGRPCServer(server *grpc.Server) {
	done := make(chan struct{})
	go func() {
		server.GracefulStop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(gracefulStopTimeout):
		server.Stop()
		<-done
	}
}
