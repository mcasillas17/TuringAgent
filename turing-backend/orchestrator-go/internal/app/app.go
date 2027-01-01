package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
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
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/curatedcatalog"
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
	teamsadapter "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/channels/teams"
	telegramadapter "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/channels/telegram"
	whatsappadapter "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/channels/whatsapp"
	chatsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/chat"
	dbsecuritysvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/dbsecurity"
	devicesvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/devices"
	eventsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	harnessesvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/harnesses"
	healthsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/health"
	inbounda2asvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/inbounda2a"
	inboundmcpsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/inboundmcp"
	integrationsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/integrations"
	mcpregistrysvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/mcpregistry"
	memorysvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/memory"
	relaybridgesvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/relaybridge"
	remindersvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/reminders"
	retentionsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/retention"
	runtimesvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/runtime"
	sessionsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/sessions"
	settingssvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/settings"
	skillsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/skills"
	teamsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/team"
	telemetrysvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/telemetry"
	watchesvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/watches"
	websvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/web"
	webhooksvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/webhooks"
	xtoolsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/xtools"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/skillfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/teamfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/voice"
	xtoolrt "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/xtools"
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

// whatsAppAdapterOptions builds Options for the WhatsApp Cloud DM adapter.
// Tests override this hook to inject an httptest server instead of dialing
// graph.facebook.com.
var whatsAppAdapterOptions = func() whatsappadapter.Options {
	return whatsappadapter.Options{}
}

// teamsAdapterOptions builds Options for the Microsoft Teams DM adapter.
// Tests override this hook to inject an httptest server and static JWKS
// instead of dialing login.microsoftonline.com / Bot Framework.
var teamsAdapterOptions = func() teamsadapter.Options {
	return teamsadapter.Options{}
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

	Repository              *repository.Repository
	EventBus                *eventsvc.Bus
	RuntimeService          *runtimesvc.Server
	IntegrationService      *integrationsvc.Server
	WebhookService          *webhooksvc.Server
	XToolService            *xtoolsvc.Server
	InboundMCPService       *inboundmcpsvc.Server
	InboundA2AService       *inbounda2asvc.Server
	ChannelService          *channelsvc.Server
	SlackAdapter            *slackadapter.Adapter
	TelegramAdapter         *telegramadapter.Adapter
	WhatsAppAdapter         *whatsappadapter.Adapter
	TeamsAdapter            *teamsadapter.Adapter
	RelayBridge             *relaybridgesvc.Bridge
	A2AService              *a2asvc.Server
	SessionService          *sessionsvc.Server
	AgentHarnessService     *harnessesvc.Server
	EventService            *eventsvc.Server
	ChatService             *chatsvc.Server
	AttachmentService       *attachmentsvc.Server
	ApprovalService         *approvalsvc.Server
	AuditService            *auditsvc.Server
	DeviceService           *devicesvc.Server
	MCPRegistryService      *mcpregistrysvc.Server
	MemoryService           *memorysvc.Server
	SettingsService         *settingssvc.Server
	RetentionService        *retentionsvc.Service
	DatabaseSecurityService *dbsecuritysvc.Server
	WatchService            *watchesvc.Server
	ReminderService         *remindersvc.Server
	WebService              *websvc.Server
	HealthService           *healthsvc.Server
	HealthTracker           *health.Tracker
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
	loopsMu         sync.Mutex
	loopsRunning    bool
	stopDBLoops     func()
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
	integrationSealer *secretbox.Sealer
}

// NewTelegramAdapter constructs a Telegram long-polling adapter bound to this
// application's repository, credential sealer, and internal channel gateway
// without starting a background worker (used by deterministic offline tests).
func (a *App) NewTelegramAdapter(opts telegramadapter.Options) *telegramadapter.Adapter {
	return telegramadapter.NewAdapter(a.Repository, a.integrationSealer, channelsvc.NewInternalServer(a.ChannelService), opts)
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
	boot, err := dbsecuritysvc.InspectBootState(cfg.DatabasePath, cfg.DatabaseEncryption)
	if err != nil {
		return nil, err
	}
	schemaVersion, err := db.LatestSchemaVersion()
	if err != nil {
		return nil, errors.New("initialize schema version")
	}

	var database *db.DB
	closeDB := func() {
		if database != nil {
			_ = database.Close()
		}
	}
	if boot.State == dbsecuritysvc.StateOpen {
		database, err = db.Open(cfg.DatabasePath)
		if err != nil {
			return nil, err
		}
		if err := db.ApplyMigrationsWithSkillsRoot(context.Background(), database, skillsRoot); err != nil {
			closeDB()
			return nil, err
		}
	}

	repo := repository.New(database)
	repo.SetSkillStore(skillfiles.New(skillsRoot))
	teamRoot := cfg.TeamRoot
	if teamRoot == "" {
		teamRoot = "/team"
	}
	repo.SetTeamStore(teamfiles.New(teamRoot))
	repo.SetProactiveAutoEnabled(cfg.ProactiveAutoEnabled)

	var legacyScrubPending atomic.Bool
	settingsDefaults := settingssvc.DefaultsFromConfig(cfg)
	effectiveSettings := repository.ServerSettingsSnapshot(settingsDefaults)
	var recoveredEvents []repository.Event

	// Shared database initialization executed identically on plaintext startup
	// and on post-unlock / post-migration attach (finding #23).
	initializeDatabaseCore := func(ctx context.Context) (repository.ServerSettingsSnapshot, []repository.Event, error) {
		if err := repo.ReconcileSkills(ctx); err != nil {
			return repository.ServerSettingsSnapshot{}, nil, fmt.Errorf("reconcile skills: %w", err)
		}
		if _, err := repo.BackfillSessionTitles(ctx); err != nil {
			return repository.ServerSettingsSnapshot{}, nil, fmt.Errorf("backfill session titles: %w", err)
		}
		if _, err := repo.ReconcilePendingIntegrationWritesAtStartup(ctx); err != nil {
			return repository.ServerSettingsSnapshot{}, nil, fmt.Errorf("reconcile pending integration writes: %w", err)
		}
		if !cfg.ProactiveAutoEnabled {
			if err := repo.ClearWatchPendingFires(ctx); err != nil {
				return repository.ServerSettingsSnapshot{}, nil, fmt.Errorf("clear watch pending fires: %w", err)
			}
		}
		legacyScrubResult, err := repo.ScrubLegacyEventPayloadsWithBounds(
			ctx,
			repository.DefaultLegacyEventScrubBatchSize,
			legacyEventScrubMaxRows,
		)
		if err != nil {
			return repository.ServerSettingsSnapshot{}, nil, fmt.Errorf("scrub legacy event payloads: %w", err)
		}
		legacyScrubPending.Store(legacyScrubResult.HasMore)
		loaded, err := settingssvc.LoadEffectiveSettings(ctx, repo, settingsDefaults)
		if err != nil {
			return repository.ServerSettingsSnapshot{}, nil, fmt.Errorf("load effective server settings: %w", err)
		}
		// A task held for the user's consent outlives a restart, even one that
		// turns the team off, and only the queue bound the recovery loop applies
		// ends one nobody answers.
		if loaded.Queue.QueueMaxWaitMS == 0 || cfg.JobReaperIntervalMS == 0 {
			waiting, err := repo.DelegationsWaitingForConsent(ctx)
			if err != nil {
				return repository.ServerSettingsSnapshot{}, nil, fmt.Errorf("count tasks waiting for consent: %w", err)
			}
			if waiting > 0 {
				return repository.ServerSettingsSnapshot{}, nil, fmt.Errorf("%d delegated task(s) wait for your consent, so TURING_QUEUE_MAX_WAIT_MS and "+
					"TURING_JOB_REAPER_INTERVAL_MS must be above 0 until they are decided", waiting)
			}
		}
		recovered, err := repo.RecoverAllActiveAssignmentsWithLimit(ctx, loaded.Queue.JobMaxAttempts)
		if err != nil {
			return repository.ServerSettingsSnapshot{}, nil, err
		}
		return loaded, recovered, nil
	}

	if database != nil {
		effectiveSettings, recoveredEvents, err = initializeDatabaseCore(context.Background())
		if err != nil {
			closeDB()
			return nil, err
		}
	}
	eventBus := eventsvc.NewBus(128)
	approvalService := approvalsvc.New(repo, eventBus, cfg.ApprovalJWTSecret, time.Duration(effectiveSettings.Approvals.ApprovalTimeoutMS)*time.Millisecond)
	approvalService.SetPreviewEndpoint(cfg.MCPFilesBaseURL)
	maxConcurrentRuns := cfg.MaxConcurrentRunsGeneral
	if maxConcurrentRuns <= 0 {
		maxConcurrentRuns = 1
	}
	if cfg.AttendedReserveSlots < 0 || cfg.AttendedReserveSlots >= maxConcurrentRuns {
		closeDB()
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
		MaxConcurrentRuns:       maxConcurrentRuns,
		AttendedReserveSlots:    cfg.AttendedReserveSlots,
		LeaseDuration:           time.Duration(cfg.JobTimeoutMS) * time.Millisecond,
		MaxAttempts:             effectiveSettings.Queue.JobMaxAttempts,
		SessionSummariesEnabled: cfg.SessionSummariesEnabled,
		AgentHarnessEnabled:     cfg.AgentHarnessEnabled,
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
	if database != nil {
		if err := reconcileMemoryVaultAtStartup(repo); err != nil {
			closeDB()
			return nil, err
		}
	}
	var attStore *attachmentstore.Store
	if strings.TrimSpace(cfg.DatabasePath) == "" || cfg.DatabasePath == ":memory:" || strings.HasPrefix(cfg.DatabasePath, "file::memory:") {
		attStore, err = attachmentstore.OpenEphemeral()
	} else {
		absDBPath, absErr := filepath.Abs(cfg.DatabasePath)
		if absErr != nil {
			closeDB()
			return nil, fmt.Errorf("resolve attachment store path: %w", absErr)
		}
		attStore, err = attachmentstore.Open(filepath.Join(filepath.Dir(absDBPath), "attachments"))
	}
	if err != nil {
		closeDB()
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
		closeDB()
	}
	repo.SetAttachmentStore(attStore)
	if database != nil {
		if swept, sweepErr := repo.SweepOrphanAttachmentBlobs(context.Background()); sweepErr != nil {
			log.Printf("sweep orphan attachment blobs at startup: %v", sweepErr)
		} else if swept > 0 {
			log.Printf("swept %d orphan attachment blob(s) at startup", swept)
		}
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
	if database != nil {
		if err := sessionService.ResumePendingDeletions(context.Background()); err != nil {
			closeDB()
			return nil, fmt.Errorf("resume pending session deletions: %w", err)
		}
	}
	catalogLoader := curatedcatalog.NewLoader(cfg.MCPConfigRoot)
	skillService := skillsvc.New(repo)
	skillService.SetCatalogLoader(catalogLoader)
	skillService.SetAttentionHints(eventBus)
	skillService.SetApprovalEnforcer(approvalService)
	skillService.SetUnattendedRefuser(runtimeService)
	agentService := agentsvc.New(repo, cfg.AgentCredentialNames)
	agentHarnessService := harnessesvc.New(repo, runtimeService, cfg.AgentHarnessEnabled)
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
			closeDB()
			return nil, fmt.Errorf("initialize integration key: %w", err)
		}
	}
	integrationService := integrationsvc.New(repo, integrationSealer, auditService)
	integrationService.SetApprovalEnforcer(approvalService)
	integrationService.SetRegistryChangeNotifier(runtimeService)
	webhookService := webhooksvc.New(repo, integrationSealer, auditService)
	webhookService.SetApprovalEnforcer(approvalService)
	webhookService.SetRegistryChangeNotifier(runtimeService)
	xtoolsWorkspaceRoot := cfg.XToolsWorkspaceRoot
	if xtoolsWorkspaceRoot == "" && cfg.DatabasePath != "" && cfg.DatabasePath != ":memory:" && !strings.HasPrefix(cfg.DatabasePath, "file:") {
		if absDB, absErr := filepath.Abs(cfg.DatabasePath); absErr == nil {
			xtoolsWorkspaceRoot = filepath.Join(filepath.Dir(absDB), "xtools-workspaces")
		}
	}
	xtoolsRunner, err := xtoolrt.NewSandboxRunner(xtoolrt.RunnerConfig{
		WorkspaceRoot:  xtoolsWorkspaceRoot,
		MaxTimeoutMS:   cfg.XToolsTimeoutMS,
		MaxOutputBytes: cfg.XToolsMaxOutputBytes,
		SandboxMode:    cfg.XToolsSandboxMode,
		Container:      cfg.XToolsContainer,
	})
	if err != nil {
		closeDB()
		return nil, fmt.Errorf("initialize xtools runner: %w", err)
	}
	if err := xtoolsRunner.CleanStaleWorkspaces(); err != nil {
		log.Printf("clean stale xtools workspaces: %v", err)
	}
	xtoolService := xtoolsvc.New(repo, xtoolsRunner, cfg.XToolsEnabled, auditService)
	xtoolService.SetApprovalEnforcer(approvalService)
	xtoolService.SetRegistryChangeNotifier(runtimeService)
	xtoolService.SetAttentionHints(eventBus)
	approvalService.SetXToolPreviewConfig(
		xtoolService.RuntimeEnabled,
		xtoolsRunner.NetworkIsolated,
		func() string { return string(xtoolsRunner.SandboxMode()) },
		xtoolsRunner.MaxTimeoutMS(),
		xtoolsRunner.MaxOutputBytes(),
	)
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
	if database != nil {
		if err := channelService.RecoverExpiredDeliveries(context.Background()); err != nil {
			closeDB()
			return nil, fmt.Errorf("recover expired channel deliveries: %w", err)
		}
		if err := channelService.ReconcileCompletedChannelRuns(context.Background()); err != nil {
			closeDB()
			return nil, fmt.Errorf("reconcile completed channel runs: %w", err)
		}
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
			closeDB()
			return nil, fmt.Errorf("initialize local embeddings client: %w", embedErr)
		}
		localEmbedder = embedClient
		sessionService.SetEmbedder(localEmbedder)
		memoryService.SetEmbedder(localEmbedder)
		inboundMCPService.SetEmbedder(localEmbedder)
	}
	webSearchProvider, err := websvc.NewSearchProvider(cfg.WebSearchProvider, cfg.WebSearchEndpoint, cfg.WebSearchAPIKey)
	if err != nil {
		closeDB()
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
	mcpRegistryService.SetCatalogLoader(catalogLoader)
	mcpRegistryService.SetClientEra(cfg.MCPClientEra)
	mcpRegistryService.SetTasksEnabled(cfg.MCPTasksEnabled)
	mcpRegistryService.SetDeferredResultsEnabled(cfg.MCPDeferredResultsEnabled)
	mcpRegistryService.SetDeferredTimeout(time.Duration(cfg.MCPDeferredTimeoutMS) * time.Millisecond)
	mcpRegistryService.SetElicitationEnabled(cfg.MCPElicitationEnabled)
	mcpRegistryService.SetURLElicitationEnabled(cfg.MCPURLElicitationEnabled)
	mcpRegistryService.SetEventPublisher(eventBus)
	mcpRegistryService.SetDispatcher(runtimeService)
	mcpRegistryService.SetApprovalEnforcer(approvalService)
	// A registered-MCP call an unattended run may not make is failed and
	// published by the runtime, which owns the event bus.
	mcpRegistryService.SetUnattendedRefuser(runtimeService)
	mcpRegistryService.SetRegistryChangeNotifier(runtimeService)
	if database != nil && cfg.MCPConfigRoot != "" {
		report, err := mcpRegistryService.ReimportConfiguredJSON(context.Background())
		if err != nil {
			closeDB()
			return nil, fmt.Errorf("import mcp.json: %w", err)
		}
		if len(report.Unsupported) > 0 {
			log.Printf("mcp.json import refused %d entries", len(report.Unsupported))
		}
	}
	publicTLSConfig, err := cfg.PublicTLSConfig()
	if err != nil {
		closeDB()
		return nil, err
	}
	blindRelayBundle, err := cfg.ValidateAndLoadBlindRelay()
	if err != nil {
		_ = database.Close()
		return nil, err
	}
	healthTracker := health.NewTracker()
	if err := repo.ClaimDatabaseHealth(healthTracker); err != nil {
		closeDB()
		return nil, fmt.Errorf("claim database health: %w", err)
	}
	if database != nil {
		if err := repo.ProbeDatabaseHealth(context.Background()); err != nil {
			closeDB()
			return nil, fmt.Errorf("initial database health probe: %w", err)
		}
	}
	if err := runtimeService.AttachHealth(healthTracker); err != nil {
		closeDB()
		return nil, fmt.Errorf("claim runtime health: %w", err)
	}
	if err := mcpRegistryService.AttachHealth(healthTracker, cfg.FilesMCPEnabled); err != nil {
		closeDB()
		return nil, fmt.Errorf("claim mcp registry health: %w", err)
	}
	runtimeService.SetBundledMCPHealthObserver(mcpRegistryService)
	scheduler := automationsvc.NewScheduler(repo, eventBus, runtimeService, repository.AutomationRunDefaults{
		AgentID:             "general_assistant",
		ModelProvider:       backendegress.LocalProvider,
		Model:               cfg.LocalModel,
		ValidateRouting:     runtimeService.ValidateRouting,
		ResolveCapabilities: runtimeService.ResolveRouteCapabilities,
	})
	if err := scheduler.AttachHealth(context.Background(), healthTracker, cfg.AutomationTickMS > 0); err != nil {
		closeDB()
		return nil, fmt.Errorf("claim scheduler health: %w", err)
	}
	automationService.SetQuietHealthNotifier(scheduler.RefreshQuietHealth)
	maintenanceLoop := maintenance.New()
	if err := maintenanceLoop.AttachHealth(healthTracker); err != nil {
		closeDB()
		return nil, fmt.Errorf("claim maintenance health: %w", err)
	}
	healthService := healthsvc.New(healthTracker, repo, runtimeService, schemaVersion)
	persistAuthFailure := func(ctx context.Context, failure auth.Failure) error {
		if repo.CurrentDB() == nil {
			return nil
		}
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
			turingv1.RuntimeService_SaveSessionSummary_FullMethodName,
			turingv1.SessionService_ListMessages_FullMethodName,
			turingv1.SessionService_ListSessionSummaries_FullMethodName,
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
			turingv1.XToolService_ListXTools_FullMethodName,
			turingv1.XToolService_CallXTool_FullMethodName,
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
			turingv1.SkillService_ListSkillTools_FullMethodName,
			turingv1.SkillService_CallSkillTool_FullMethodName,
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
		closeDB()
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

	// Build application services and TUR-017 retention + TUR-022 security
	// controller before constructing gRPC servers so the lifecycle gate
	// interceptors sit directly after authentication on every RPC.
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
	if database != nil {
		if err := teamService.FailStalePendingHandoffs(context.Background()); err != nil {
			log.Printf("fail stale pending delegation handoffs at startup: %v", err)
		}
	}
	chatService.SetDeferredMCPResultsEnabled(cfg.MCPDeferredResultsEnabled)
	// Always wire teamService so live OPS-002 updates to agent_team_enabled
	// take effect on the very next turn without a restart, and MCPP-005 can
	// freeze local-model continuations whenever deferred results are enabled.
	chatService.SetTeamRoster(teamService)
	inboundMCPService.SetTeamProvider(teamService)
	retentionService := retentionsvc.New(repo, effectiveSettings.Retention)
	settingsService := settingssvc.New(
		repo,
		settingsDefaults,
		teamService,
		approvalService,
		runtimeService,
	)
	settingsService.SetRetention(retentionService, retentionService)
	settingsService.SeedAppliedRevisions(effectiveSettings)

	watchService := watchesvc.New(repo, integrationSealer, watchesvc.Options{
		LocalModel:           cfg.LocalModel,
		ProactiveAutoEnabled: cfg.ProactiveAutoEnabled,
		ValidateRouting:      runtimeService.ValidateRouting,
		ResolveCapabilities:  runtimeService.ResolveRouteCapabilities,
	})
	watchService.SetAttentionHints(eventBus)
	watchService.SetEventPublisher(eventBus)
	watchService.SetDispatcher(runtimeService)
	watchService.SetSessionWithdrawer(sessionService.BeginWatchThreadWithdrawal)
	automationService.SetQuietActivatedHook(watchService.CancelAllPolls)
	// Public only: structured prospective-memory reminders (PRS-001) belong
	// strictly to the owner and never grant or trigger unattended tool runs.
	reminderService := remindersvc.New(repo)
	reminderService.SetAttentionHints(eventBus)
	reminderService.SetChannelNotifier(channelService)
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
	if database != nil {
		if err := mcpRegistryService.PurgeOrphanedInlineElicitations(context.Background()); err != nil {
			log.Printf("purge orphaned inline MCP elicitations: %v", err)
		}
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
	// PRS-001: evaluate due structured reminders, enforce F14 at-most-once
	// outward channel delivery (respecting the owner's quiet switch), and
	// surface due/missed reminders in Needs-you.
	maintenanceLoop.Register("process due reminders", reminderService.ProcessDueRemindersDuty)
	// TUR-017: opt-in bounded retention across events, operational audit, tool
	// results, rejected memory candidates, channel envelopes, and trash
	// (defaults preserve all data; never blocks the job reaper).
	maintenanceLoop.Register("sweep bounded retention", retentionService.SweepDuty)
	automationService.SetQuietDrainTrigger(maintenanceLoop.Kick)

	var application *App
	startDBLoops := func() {
		if application == nil {
			return
		}
		application.loopsMu.Lock()
		defer application.loopsMu.Unlock()
		if application.loopsRunning {
			return
		}
		application.loopsRunning = true

		application.reaperDone = make(chan struct{})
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

		application.deletionReconcileDone = make(chan struct{})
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
						fmt.Printf("resume pending session deletions: %v\n", err)
					}
				}
			}
		}()

		application.maintenanceDone = make(chan struct{})
		maintenanceCtx, maintenanceCancel := context.WithCancel(context.Background())
		application.maintenanceCancel = maintenanceCancel
		ticks, stopTicks := maintenanceTicks(maintenance.Interval(time.Duration(cfg.JobReaperIntervalMS) * time.Millisecond))
		go func() {
			defer close(application.maintenanceDone)
			defer stopTicks()
			maintenanceLoop.Run(maintenanceCtx, ticks)
		}()

		startDeferredPoller := cfg.MCPDeferredResultsEnabled
		if !startDeferredPoller && repo.CurrentDB() != nil {
			if activeOps, countErr := repo.CountActiveMCPDeferredOperations(context.Background()); countErr == nil && activeOps > 0 {
				startDeferredPoller = true
			}
		}
		if startDeferredPoller {
			mcpRegistryService.StartDeferredPoller(context.Background())
		}
		channelService.StartWatcher()
		if cfg.SlackSocketModeEnabled && application.SlackAdapter == nil {
			slackAdapter := slackadapter.NewAdapter(repo, integrationSealer, channelsvc.NewInternalServer(channelService), slackadapter.Options{})
			channelService.AddOnBindingChanged(slackAdapter.Refresh)
			channelService.AddOnDeliveryEnqueued(slackAdapter.Refresh)
			application.SlackAdapter = slackAdapter
			slackAdapter.Start(context.Background())
		}
		if cfg.TelegramPollingEnabled && application.TelegramAdapter == nil {
			tgAdapter := telegramadapter.NewAdapter(repo, integrationSealer, channelsvc.NewInternalServer(channelService), telegramAdapterOptions())
			channelService.AddOnBindingChanged(tgAdapter.Refresh)
			channelService.AddOnDeliveryEnqueued(tgAdapter.Refresh)
			application.TelegramAdapter = tgAdapter
			tgAdapter.Start(context.Background())
		}
		if cfg.WhatsAppEnabled && application.WhatsAppAdapter == nil {
			waOpts := whatsAppAdapterOptions()
			if waOpts.OnAttentionChanged == nil {
				waOpts.OnAttentionChanged = eventBus.PublishAttentionChanged
			}
			waAdapter := whatsappadapter.NewAdapter(repo, integrationSealer, channelsvc.NewInternalServer(channelService), waOpts)
			channelService.AddOnBindingChanged(waAdapter.Refresh)
			channelService.AddOnDeliveryEnqueued(waAdapter.Refresh)
			application.WhatsAppAdapter = waAdapter
			waAdapter.Start(context.Background())
		}
		if cfg.TeamsEnabled && application.TeamsAdapter == nil {
			teamsAdapter := teamsadapter.NewAdapter(repo, integrationSealer, channelsvc.NewInternalServer(channelService), teamsAdapterOptions())
			channelService.AddOnBindingChanged(teamsAdapter.Refresh)
			channelService.AddOnDeliveryEnqueued(teamsAdapter.Refresh)
			application.TeamsAdapter = teamsAdapter
			teamsAdapter.Start(context.Background())
		}
		if cfg.MCPServerEnabled {
			inboundMCPService.StartPublisher(context.Background())
		}
		watchService.Resume()
		memoryService.StartPostRunExtractor()
	}

	stopDBLoops := func() {
		if application == nil {
			return
		}
		application.loopsMu.Lock()
		if !application.loopsRunning {
			application.loopsMu.Unlock()
			return
		}
		application.loopsRunning = false
		reaperCancel := application.reaperCancel
		reaperDone := application.reaperDone
		delCancel := application.deletionReconcileCancel
		delDone := application.deletionReconcileDone
		maintCancel := application.maintenanceCancel
		maintDone := application.maintenanceDone
		slackAd := application.SlackAdapter
		application.SlackAdapter = nil
		tgAd := application.TelegramAdapter
		application.TelegramAdapter = nil
		waAd := application.WhatsAppAdapter
		application.WhatsAppAdapter = nil
		teamsAd := application.TeamsAdapter
		application.TeamsAdapter = nil
		application.loopsMu.Unlock()

		memoryService.StopPostRunExtractor()
		mcpRegistryService.StopDeferredPoller()
		if slackAd != nil {
			slackAd.Stop()
		}
		if tgAd != nil {
			tgAd.Stop()
		}
		if waAd != nil {
			waAd.Stop()
		}
		if teamsAd != nil {
			teamsAd.Stop()
		}
		channelService.StopWatcher()
		watchService.Pause()
		inboundMCPService.StopPublisher()
		if reaperCancel != nil {
			reaperCancel()
		}
		if reaperDone != nil {
			<-reaperDone
		}
		if delCancel != nil {
			delCancel()
		}
		if delDone != nil {
			<-delDone
		}
		if maintCancel != nil {
			maintCancel()
		}
		if maintDone != nil {
			<-maintDone
		}
	}

	attachUnlockedDatabase := func(ctx context.Context, newDB *db.DB) error {
		if err := db.ApplyMigrationsWithSkillsRoot(ctx, newDB, skillsRoot); err != nil {
			return err
		}
		repo.AttachDB(newDB)
		loaded, recovered, err := initializeDatabaseCore(ctx)
		if err != nil {
			repo.DetachDB()
			return err
		}
		effectiveSettings = loaded
		if err := settingsService.ApplyStoredSettings(ctx); err != nil {
			repo.DetachDB()
			return err
		}
		// G6: advance any scheduled automations that came due while LOCKED or
		// MIGRATING past now and record content-free audit rows so unlocking
		// never silently replays missed occurrences.
		if _, err := repo.SkipOverdueAutomationsForLockWindow(ctx, time.Now().UTC()); err != nil {
			repo.DetachDB()
			return fmt.Errorf("skip overdue automations after lock window: %w", err)
		}
		for _, ev := range recovered {
			eventBus.Publish(eventsvc.Event{
				EventID: ev.EventID, SessionID: ev.SessionID, RunID: ev.RunID.String,
				TraceID: ev.TraceID, Sequence: ev.Sequence, Type: ev.Type, CreatedAt: ev.CreatedAt, PayloadJSON: ev.PayloadJSON,
			})
		}
		if err := reconcileMemoryVaultAtStartup(repo); err != nil {
			repo.DetachDB()
			return err
		}
		if swept, sweepErr := repo.SweepOrphanAttachmentBlobs(ctx); sweepErr != nil {
			log.Printf("sweep orphan attachment blobs after unlock: %v", sweepErr)
		} else if swept > 0 {
			log.Printf("swept %d orphan attachment blob(s) after unlock", swept)
		}
		if err := sessionService.ResumePendingDeletions(ctx); err != nil {
			repo.DetachDB()
			return err
		}
		if err := channelService.RecoverExpiredDeliveries(ctx); err != nil {
			repo.DetachDB()
			return err
		}
		if err := channelService.ReconcileCompletedChannelRuns(ctx); err != nil {
			repo.DetachDB()
			return err
		}
		if cfg.MCPConfigRoot != "" {
			if _, err := mcpRegistryService.ReimportConfiguredJSON(ctx); err != nil {
				repo.DetachDB()
				return err
			}
		}
		if err := mcpRegistryService.PurgeOrphanedInlineElicitations(ctx); err != nil {
			log.Printf("purge orphaned inline MCP elicitations: %v", err)
		}
		if err := repo.ProbeDatabaseHealth(ctx); err != nil {
			repo.DetachDB()
			return err
		}
		_ = teamService.FailStalePendingHandoffs(ctx)
		if application != nil {
			application.database = newDB
		}
		return nil
	}

	dbSecurityService := dbsecuritysvc.New(repo, dbsecuritysvc.Options{
		DatabasePath:      cfg.DatabasePath,
		SkillsRoot:        skillsRoot,
		EncryptionMode:    cfg.DatabaseEncryption,
		IntegrationKeyHex: cfg.IntegrationKey,
		PublicTLSEnabled:  publicTLSConfig != nil,
		InitialState:      boot.State,
		InitialReason:     boot.LockedReason,
		OnAttachDatabase:  attachUnlockedDatabase,
		OnQuiesceLoops: func() {
			stopDBLoops()
			// Active ConnectWorker streams have already been cancelled and
			// drained by acquireExclusiveGate(); wait for any detached
			// stopRunWorker / stopDelegatedTasks goroutines before DetachDB.
			runtimeService.WaitForWorkerStreams()
		},
		OnResumeLoops: startDBLoops,
	})
	scheduler.SetLifecycleGate(dbSecurityService)

	publicServerOpts := []grpc.ServerOption{
		grpc.ChainUnaryInterceptor(
			auth.UnaryInterceptor(cfg.ClientAPIKey, publicAuth),
			dbSecurityService.UnaryGateInterceptor(),
		),
		grpc.ChainStreamInterceptor(
			auth.StreamInterceptor(cfg.ClientAPIKey, publicAuth),
			dbSecurityService.StreamGateInterceptor(),
		),
		grpc.MaxRecvMsgSize(maxGRPCMessageSize),
		grpc.MaxSendMsgSize(maxGRPCMessageSize),
	}
	if publicTLSConfig != nil {
		publicServerOpts = append(publicServerOpts, grpc.Creds(credentials.NewTLS(publicTLSConfig)))
	}
	publicServer := grpc.NewServer(publicServerOpts...)
	internalServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			auth.UnaryIdentityInterceptor(internalIdentities, internalAuth),
			dbSecurityService.UnaryGateInterceptor(),
		),
		grpc.ChainStreamInterceptor(
			auth.StreamIdentityInterceptor(internalIdentities, internalAuth),
			dbSecurityService.StreamGateInterceptor(),
		),
		grpc.MaxRecvMsgSize(maxGRPCMessageSize),
		grpc.MaxSendMsgSize(maxGRPCMessageSize),
	)

	turingv1.RegisterHealthServiceServer(publicServer, healthService)
	// Public only: database encryption unlock, migration, inventory, key-loss
	// recovery, and retirement belong strictly to the owner (TUR-022).
	turingv1.RegisterDatabaseSecurityServiceServer(publicServer, dbSecurityService)
	turingv1.RegisterSessionServiceServer(publicServer, sessionService)
	// Split public/internal facets: owner manages skills, quarantine, curated
	// catalog, and SKL-003/SKL-004 proposals on publicServer; runtime only
	// discovers and dispatches model-callable skill proposal tools internally.
	turingv1.RegisterSkillServiceServer(publicServer, skillsvc.NewPublicServer(skillService))
	// Public only, for the same reason: the runtime is handed the destination
	// on the job it claims and never asks for it.
	turingv1.RegisterExternalAgentServiceServer(publicServer, agentService)
	// Public only: external agent harnesses reference host-configured profiles
	// advertised by connected workers; the runtime receives the frozen target on
	// the job it claims.
	turingv1.RegisterAgentHarnessServiceServer(publicServer, agentHarnessService)
	// Public only: orchestrator settings are the owner's to change and must
	// never be reachable by internal worker or tool-server identities (OPS-002).
	turingv1.RegisterSettingsServiceServer(publicServer, settingsService)
	turingv1.RegisterTeamServiceServer(publicServer, teamsvc.NewPublicServer(teamService))
	// The public facet manages connections; the internal facet can only list
	// and dispatch tools. Neither facet ever returns a sealed credential.
	turingv1.RegisterIntegrationServiceServer(publicServer, integrationsvc.NewPublicServer(integrationService))
	turingv1.RegisterWebhookServiceServer(publicServer, webhooksvc.NewPublicServer(webhookService))
	turingv1.RegisterXToolServiceServer(publicServer, xtoolsvc.NewPublicServer(xtoolService))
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
	turingv1.RegisterAttachmentServiceServer(publicServer, attachmentsvc.NewPublicServer(attachmentService))
	turingv1.RegisterWatchServiceServer(publicServer, watchService)
	turingv1.RegisterReminderServiceServer(publicServer, reminderService)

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
			grpc.ChainUnaryInterceptor(
				auth.UnaryInterceptor("", relayPublicAuth),
				dbSecurityService.UnaryGateInterceptor(),
			),
			grpc.ChainStreamInterceptor(
				auth.StreamInterceptor("", relayPublicAuth),
				dbSecurityService.StreamGateInterceptor(),
			),
			grpc.MaxRecvMsgSize(maxGRPCMessageSize),
			grpc.MaxSendMsgSize(maxGRPCMessageSize),
		)
		turingv1.RegisterHealthServiceServer(relayPublicServer, healthService)
		turingv1.RegisterDatabaseSecurityServiceServer(relayPublicServer, dbSecurityService)
		turingv1.RegisterSessionServiceServer(relayPublicServer, sessionService)
		turingv1.RegisterSkillServiceServer(relayPublicServer, skillsvc.NewPublicServer(skillService))
		turingv1.RegisterExternalAgentServiceServer(relayPublicServer, agentService)
		turingv1.RegisterAgentHarnessServiceServer(relayPublicServer, agentHarnessService)
		turingv1.RegisterSettingsServiceServer(relayPublicServer, settingsService)
		turingv1.RegisterTeamServiceServer(relayPublicServer, teamsvc.NewPublicServer(teamService))
		turingv1.RegisterIntegrationServiceServer(relayPublicServer, integrationsvc.NewPublicServer(integrationService))
		turingv1.RegisterWebhookServiceServer(relayPublicServer, webhooksvc.NewPublicServer(webhookService))
		turingv1.RegisterXToolServiceServer(relayPublicServer, xtoolsvc.NewPublicServer(xtoolService))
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
		turingv1.RegisterReminderServiceServer(relayPublicServer, reminderService)

		grpcDispatcher, err := relaybridgesvc.NewUnaryGRPCDispatcher(relayPublicServer, cfg.BlindRelayMaxPayloadBytes)
		if err != nil {
			closeResources()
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
			bridgeOpts.MCPHandler = dbSecurityService.HTTPGateMiddleware(inboundMCPService.Handler())
		}
		if cfg.InboundA2AEnabled {
			bridgeOpts.A2AHandler = dbSecurityService.HTTPGateMiddleware(inboundA2AService.Handler())
		}
		if cfg.WhatsAppEnabled || cfg.TeamsEnabled {
			bridgeOpts.WebhookHandler = dbSecurityService.HTTPGateMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if application == nil {
					w.Header().Set("Content-Type", "application/json; charset=utf-8")
					w.WriteHeader(http.StatusServiceUnavailable)
					_, _ = w.Write([]byte(`{"error":"target_disabled"}`))
					return
				}
				application.loopsMu.Lock()
				waAd := application.WhatsAppAdapter
				teamsAd := application.TeamsAdapter
				application.loopsMu.Unlock()
				switch r.URL.Path {
				case "/webhooks/whatsapp":
					if waAd != nil {
						waAd.WebhookHandler().ServeHTTP(w, r)
						return
					}
				case "/webhooks/teams":
					if teamsAd != nil {
						teamsAd.WebhookHandler().ServeHTTP(w, r)
						return
					}
				}
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(`{"error":"target_disabled"}`))
			}))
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
			closeResources()
			return nil, fmt.Errorf("initialize blind relay bridge: %w", err)
		}
		if err := relayBridge.AttachHealth(healthTracker); err != nil {
			relayBridge.Stop()
			closeResources()
			return nil, fmt.Errorf("claim blind relay health: %w", err)
		}
	}
	turingv1.RegisterSessionServiceServer(internalServer, sessionService)
	turingv1.RegisterApprovalServiceServer(internalServer, approvalsvc.NewInternalServer(approvalService))
	turingv1.RegisterRuntimeServiceServer(internalServer, runtimeService)
	turingv1.RegisterMcpRegistryServiceServer(internalServer, mcpregistrysvc.NewInternalServer(mcpRegistryService))
	turingv1.RegisterIntegrationServiceServer(internalServer, integrationsvc.NewInternalServer(integrationService))
	turingv1.RegisterWebhookServiceServer(internalServer, webhooksvc.NewInternalServer(webhookService))
	turingv1.RegisterXToolServiceServer(internalServer, xtoolsvc.NewInternalServer(xtoolService))
	turingv1.RegisterChannelServiceServer(internalServer, channelsvc.NewInternalServer(channelService))
	turingv1.RegisterA2AServiceServer(internalServer, a2asvc.NewInternalServer(a2aService))
	turingv1.RegisterMemoryServiceServer(internalServer, memorysvc.NewInternalServer(memoryService))
	turingv1.RegisterSkillServiceServer(internalServer, skillsvc.NewInternalServer(skillService))
	turingv1.RegisterTeamServiceServer(internalServer, teamsvc.NewInternalServer(teamService))
	turingv1.RegisterWebServiceServer(internalServer, webService)
	turingv1.RegisterAttachmentServiceServer(internalServer, attachmentsvc.NewInternalServer(attachmentService))

	application = &App{
		PublicServer:            publicServer,
		InternalServer:          internalServer,
		Repository:              repo,
		EventBus:                eventBus,
		RuntimeService:          runtimeService,
		IntegrationService:      integrationService,
		WebhookService:          webhookService,
		XToolService:            xtoolService,
		InboundMCPService:       inboundMCPService,
		InboundA2AService:       inboundA2AService,
		ChannelService:          channelService,
		RelayBridge:             relayBridge,
		A2AService:              a2aService,
		SessionService:          sessionService,
		AgentHarnessService:     agentHarnessService,
		EventService:            eventService,
		ChatService:             chatService,
		AttachmentService:       attachmentService,
		ApprovalService:         approvalService,
		AuditService:            auditService,
		DeviceService:           deviceService,
		MCPRegistryService:      mcpRegistryService,
		MemoryService:           memoryService,
		SettingsService:         settingsService,
		RetentionService:        retentionService,
		DatabaseSecurityService: dbSecurityService,
		WatchService:            watchService,
		ReminderService:         reminderService,
		WebService:              webService,
		HealthService:           healthService,
		HealthTracker:           healthTracker,
		InternalIdentityNames:   internalIdentityNames,
		database:                database,
		attachmentStore:         attStore,
		stopDBLoops:             stopDBLoops,
		authFailures:            authFailures,
		localEmbedder:           localEmbedder,
		integrationSealer:       integrationSealer,
		schedulerDone:           make(chan struct{}),
	}

	// Scheduler runs even in LOCKED/RETIRING states (when enabled) so due
	// ticks hit dbSecurityService's LifecycleGate and record typed durable
	// failures without touching SQLite or buffering work (TUR-022 G6).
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
	if boot.State == dbsecuritysvc.StateOpen {
		startDBLoops()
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
		if a.stopDBLoops != nil {
			a.stopDBLoops()
		}
		if a.schedulerCancel != nil {
			a.schedulerCancel()
		}
		if a.schedulerDone != nil {
			<-a.schedulerDone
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
		if a.DatabaseSecurityService != nil {
			a.DatabaseSecurityService.ZeroKeys()
		}
		if a.Repository != nil {
			if activeDB := a.Repository.DetachDB(); activeDB != nil {
				_ = activeDB.Close()
				a.database = nil
			}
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
