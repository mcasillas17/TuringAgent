package agent

import (
	"context"
	"crypto/sha256"
	"encoding/base32"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"strings"
	"sync"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/harness"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/mcp"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/memory"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/tools"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/safejson"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

type MessageClient interface {
	FetchMessages(ctx context.Context, sessionID string, beforeMessageID string) ([]llm.ChatMessage, error)
}

// ContextRecaller supplies material from the user's earlier sessions. Kept as an
// interface here so the agent does not depend on the memory package's concrete
// type and a test can substitute a fake. Optional: a nil recaller simply means
// no recall.
type ContextRecaller interface {
	PrepareRecall(
		ctx context.Context,
		sessionID string,
		userText string,
	) func(context.Context, []llm.ChatMessage) (llm.ChatMessage, bool)
}

// ContextualRecaller is optionally implemented by recallers (such as
// *memory.Recaller) that accept run context for MEM-012 attribution and
// MEM-015 tool-evidence egress gating and report the exact admitted excerpts.
type ContextualRecaller interface {
	PrepareRecallWithRun(
		ctx context.Context,
		sessionID string,
		userText string,
		opts memory.RecallRunOptions,
	) func(context.Context, []llm.ChatMessage) (llm.ChatMessage, []memory.Excerpt, bool)
}

// MemoryTraceReporter sends best-effort content-free prompt injection and
// context-budget omission traces to the orchestrator's internal MemoryService.
type MemoryTraceReporter interface {
	RecordMemoryTraces(context.Context, *turingv1.RecordMemoryTracesRequest) (*turingv1.RecordMemoryTracesResponse, error)
}

// ToolEvidenceReporter sends allowlisted read-only out-of-process MCP tool
// outputs (for example files.read) to the orchestrator's internal MemoryService.
type ToolEvidenceReporter interface {
	RecordToolEvidence(context.Context, *turingv1.RecordToolEvidenceRequest) (*turingv1.RecordToolEvidenceResponse, error)
}

type GeneralAssistantTools struct {
	SystemMCP            ToolLister
	FilesMCP             ToolLister
	Runner               *tools.Runner
	Recall               ContextRecaller
	MaxToolCallsPerRun   int
	MaxToolIterations    int
	ModelTimeout         time.Duration
	ToolTimeout          time.Duration
	TotalToolTimeout     time.Duration
	RegisteredMCPServers func(context.Context) (map[string]ToolLister, error)
	IntegrationTools     func(context.Context) (ToolLister, error)
	WebhookTools         func(context.Context) (ToolLister, error)
	XToolTools           func(context.Context) (ToolLister, error)
	A2ATools             func(context.Context) (ToolLister, error)
	// MemoryTools is discovered per registry build rather than held as a fixed
	// client, so the memory toggle reaches a connected worker: the orchestrator
	// answers with an empty list when memory is off, and the registry rebuild it
	// publishes takes the tools away without a restart.
	MemoryTools func(context.Context) (ToolLister, error)
	// SkillTools discovers orchestrator-owned SKL-003/SKL-004 skill proposal
	// tools per registry build when SKILLS_ROOT is writable.
	SkillTools func(context.Context) (ToolLister, error)
	// WebTools discovers orchestrator-owned web.search and web.fetch tools
	// per registry build so policy changes take effect on registry refresh.
	WebTools func(context.Context) (ToolLister, error)
	// Team is the orchestrator's internal team facet. A run is offered the
	// team tool it was given when it was enqueued, asked for per run and never
	// cached, and a team.delegate call is dispatched through it. Nil means
	// this worker cannot delegate and advertises no team tool.
	Team mcp.TeamRPC
	// MemoryTraces reports content-free prompt-assembly traces (MEM-012).
	MemoryTraces MemoryTraceReporter
	// ToolEvidence reports allowlisted read-only MCP tool outputs (MEM-015).
	ToolEvidence ToolEvidenceReporter
	// Attachments fetches verified bytes for a run's frozen attachment
	// snapshot (MOD-001 / MOD-002 / MOD-003).
	Attachments AttachmentClient
	// SessionSummariesEnabled opts into strictly local token-aware source-linked
	// session summaries (MEM-014, default false).
	SessionSummariesEnabled bool
	// LocalModel names the configured local inference model used for strictly
	// local session summarization even when the active chat turn runs remotely.
	LocalModel string
	// SessionSummaryTimeout optionally overrides the local summarization timeout
	// (test seam; zero uses default sessionSummaryGenerateTimeout).
	SessionSummaryTimeout time.Duration
}

const (
	DefaultMaxToolIterations  = 5
	DefaultMaxToolCallsPerRun = 10

	maxToolIterations         = DefaultMaxToolIterations
	defaultMaxToolCallsPerRun = DefaultMaxToolCallsPerRun
	maxRuntimeMessageBytes    = 4 * 1024 * 1024
	runtimeUpdateHeadroom     = 64 * 1024
	maxModelOutputBytes       = maxRuntimeMessageBytes - runtimeUpdateHeadroom
	maxToolResultBytes        = 4 * 1024 * 1024
	// maxUnknownToolListing caps how many tool names an unknown-tool error echoes
	// back to the model. A small model only needs a handful of candidates to
	// correct itself, and the registry could grow large; an unbounded list would
	// eat into the tool-result byte budget. When more tools exist than this, the
	// payload lists the first maxUnknownToolListing, flags the truncation, and
	// reports the true total so the truncation is never silent.
	maxUnknownToolListing = 32
	// Recall itself has a two-second default timeout. Convergence shares one
	// deadline across a small pass budget, then uses one broad fallback query so
	// an oscillating suffix cannot occupy a worker for minutes.
	maxRecallConvergencePasses = 3
	recallConvergenceTimeout   = 2 * time.Second
)

// joinedDiscoveryHook is set only by tests; see the call site in discoverTools.
var joinedDiscoveryHook func()

var errRunTerminalized = errors.New("run already terminalized")

type terminalizedRunExitError struct{}

func (terminalizedRunExitError) Error() string     { return errRunTerminalized.Error() }
func (terminalizedRunExitError) RunTerminal() bool { return true }

// ErrLocalEngineUnavailable is returned when a job names a local_engine_id
// that this worker does not serve.
var ErrLocalEngineUnavailable = errors.New("requested local engine is not configured on this worker")

type GeneralAssistant struct {
	providers            map[turingv1.ModelProvider]llm.Provider
	localProviders       map[string]llm.Provider
	defaultLocalEngineID string
	externalAgents       ExternalAgentProviderFunc
	harnesses            *harness.Registry
	harnessMCPBridge     *harness.MCPBridgeConfig
	messages             MessageClient
	tools                *GeneralAssistantTools
	recall               ContextRecaller
	maxToolCallsPerRun   int
	maxToolIterations    int
	now                  func() time.Time

	registryMu         sync.Mutex
	registry           *ToolRegistry
	discovery          *toolDiscovery
	registryGeneration uint64

	summaryBackoffMu sync.Mutex
	summaryBackoff   map[string]time.Time
}

type toolDiscovery struct {
	done                   chan struct{}
	registry               *ToolRegistry
	err                    error
	retryAfterLeaderCancel bool
	generation             uint64
}

func NewGeneralAssistant(providers map[turingv1.ModelProvider]llm.Provider, messages MessageClient, toolset *GeneralAssistantTools) *GeneralAssistant {
	maxToolCallsPerRun := defaultMaxToolCallsPerRun
	maxIterations := DefaultMaxToolIterations
	if toolset != nil && toolset.MaxToolCallsPerRun > 0 {
		maxToolCallsPerRun = toolset.MaxToolCallsPerRun
	}
	if toolset != nil && toolset.MaxToolIterations > 0 {
		maxIterations = toolset.MaxToolIterations
	}
	var recall ContextRecaller
	if toolset != nil {
		recall = toolset.Recall
	}
	return &GeneralAssistant{
		providers:          providers,
		messages:           messages,
		tools:              toolset,
		recall:             recall,
		maxToolCallsPerRun: maxToolCallsPerRun,
		maxToolIterations:  maxIterations,
		now:                time.Now,
	}
}

func (a *GeneralAssistant) currentTime() time.Time {
	if a != nil && a.now != nil {
		return a.now()
	}
	return time.Now()
}

// MaxToolCallsPerRun returns the worker's configured per-run tool-call ceiling.
func (a *GeneralAssistant) MaxToolCallsPerRun() int {
	return a.maxToolCallsPerRun
}

// MaxToolIterations returns the worker's configured per-run tool-iteration ceiling.
func (a *GeneralAssistant) MaxToolIterations() int {
	return a.maxToolIterations
}

// SetExternalAgentProvider supplies the resolver for runs routed off this
// machine. Left unset, a routed job fails with a message saying so rather than
// being answered locally under another assistant's name.
func (a *GeneralAssistant) SetExternalAgentProvider(resolve ExternalAgentProviderFunc) {
	a.externalAgents = resolve
}

// SetLocalProviders installs named local inference engine providers (such as
// "ollama", "ds4", and "openai") and the worker's default local engine ID.
func (a *GeneralAssistant) SetLocalProviders(defaultEngineID string, localProviders map[string]llm.Provider) {
	a.defaultLocalEngineID = strings.TrimSpace(defaultEngineID)
	if len(localProviders) == 0 {
		a.localProviders = nil
		return
	}
	copied := make(map[string]llm.Provider, len(localProviders))
	for id, provider := range localProviders {
		copied[id] = provider
	}
	a.localProviders = copied
}

// providerFor picks where this run's model request goes. The routed case is
// checked first and is exclusive: a conversation addressed to an external
// agent is never answered by the local provider map, whatever the job's
// model_provider says. When a local job names a specific local_engine_id,
// routing fails closed with ErrLocalEngineUnavailable if that engine is not
// registered on this worker. A nil provider with a nil error means the local
// map has no entry for the requested provider, which the caller words for
// itself.
func (a *GeneralAssistant) providerFor(job *turingv1.AgentJob) (llm.Provider, error) {
	if target := job.GetExternalAgent(); target != nil {
		if a.externalAgents == nil {
			return nil, ErrExternalAgentRoutingUnavailable
		}
		return a.externalAgents(target)
	}
	if job.GetModelProvider() == turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA {
		if engineID := strings.TrimSpace(job.GetLocalEngineId()); engineID != "" {
			provider, ok := a.localProviders[engineID]
			if !ok || llm.ProviderIsNil(provider) {
				return nil, ErrLocalEngineUnavailable
			}
			return provider, nil
		}
		if a.defaultLocalEngineID != "" {
			if provider := a.localProviders[a.defaultLocalEngineID]; !llm.ProviderIsNil(provider) {
				return provider, nil
			}
		}
	}
	return a.providers[job.GetModelProvider()], nil
}

func (a *GeneralAssistant) SetToolBeaconPoster(post func(context.Context, *turingv1.ToolCallBeacon) (*turingv1.ToolPolicyDecision, error)) {
	if a.tools == nil || a.tools.Runner == nil {
		return
	}

	a.tools.Runner.PostBeacon = post
}

// SetApprovalResumer installs the lifecycle handshake the runner must complete
// between an approved decision and the call it authorizes. It is set on the
// same terms as the beacon poster: the worker owns the stream, the runner owns
// the call, and neither knows the other's half.
func (a *GeneralAssistant) SetApprovalResumer(resume func(context.Context, tools.ApprovalResume) error) {
	if a.tools == nil || a.tools.Runner == nil {
		return
	}
	a.tools.Runner.ResumeApproved = resume
}

// SetApprovalWaiter installs the worker's push-first approval waiter so
// committed approval decisions wake the exact waiter immediately without
// ordinary 1-second polling while keeping WaitApproval as the fallback poller
// (TUR-012).
func (a *GeneralAssistant) SetApprovalWaiter(wait func(context.Context, string, func(context.Context, string) (string, error)) (string, error)) {
	if a.tools == nil || a.tools.Runner == nil {
		return
	}
	a.tools.Runner.WaitApprovalPush = wait
}

func (a *GeneralAssistant) InvalidateToolRegistry() {
	a.registryMu.Lock()
	a.registryGeneration++
	a.registry = nil
	a.registryMu.Unlock()
}

// DiscoveredTools is the snapshot the worker reports on connect. It reuses the
// same discovery Execute serves from, so what the orchestrator registers and
// what the agent will actually run can never diverge — reporting one tool set
// and executing against another would let a tool run under a policy that was
// never registered for it. The registry is cached, so a reconnect does not
// re-list every MCP server.
func (a *GeneralAssistant) DiscoveredTools(ctx context.Context) ([]DiscoveredTool, error) {
	registry, err := a.discoverTools(ctx)
	if err != nil {
		return nil, err
	}
	return registry.Discovered(), nil
}

func (a *GeneralAssistant) AdvertisedTools(ctx context.Context) ([]*turingv1.DiscoveredTool, error) {
	discovered, err := a.DiscoveredTools(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*turingv1.DiscoveredTool, 0, len(discovered)+2)
	if a.tools != nil && a.tools.Team != nil {
		teamTools, err := advertisedTeamTools()
		if err != nil {
			return nil, err
		}
		out = append(out, teamTools...)
	}
	for _, tool := range discovered {
		schema, err := structpb.NewStruct(tool.Schema)
		if err != nil {
			return nil, fmt.Errorf("encode schema for %s/%s: %w", tool.ServerName, tool.ToolName, err)
		}
		out = append(out, &turingv1.DiscoveredTool{
			ServerName: tool.ServerName,
			ToolName:   tool.ToolName,
			Schema:     schema,
		})
	}
	return out, nil
}

// toolCallLimit is the runtime's per-run cap, lowered — never raised — by a
// specialist profile's own max_tool_calls.
func (a *GeneralAssistant) toolCallLimit(job *turingv1.AgentJob) int {
	limit := a.maxToolCallsPerRun
	if profileLimit := int(job.GetAgentProfile().GetMaxToolCalls()); profileLimit > 0 && profileLimit < limit {
		limit = profileLimit
	}
	return limit
}

// toolIterationLimit is the runtime's per-run tool-iteration cap, lowered —
// never raised — by a specialist profile's own max_tool_iterations.
func (a *GeneralAssistant) toolIterationLimit(job *turingv1.AgentJob) int {
	limit := a.maxToolIterations
	if profileLimit := int(job.GetAgentProfile().GetMaxToolIterations()); profileLimit > 0 && profileLimit < limit {
		limit = profileLimit
	}
	return limit
}

// toolDefinitionsForJob offers the frozen set to a job that has one — a job
// carrying an egress decision, or one that enforces its set — and the whole
// registry otherwise. A frozen empty set offers nothing. Dispatch refuses any
// call to a tool not offered here before a beacon is posted. The team tool is
// not the registry's; teamDefinition offers it.
func toolDefinitionsForJob(registry *ToolRegistry, job *turingv1.AgentJob) ([]llm.ToolDefinition, error) {
	var definitions []llm.ToolDefinition
	var err error
	if job.GetEgressDecision() != nil || job.GetEnforceSelectedTools() {
		definitions, err = registry.DefinitionsFor(withoutTeamTool(job.GetSelectedTools()))
	} else {
		definitions = registry.Definitions()
	}
	if err != nil {
		return nil, err
	}
	return filterDefinitionsByMemoryPolicy(definitions, job.GetMemoryPolicy()), nil
}

func filterDefinitionsByMemoryPolicy(definitions []llm.ToolDefinition, policy *turingv1.RunMemoryPolicy) []llm.ToolDefinition {
	if policy == nil {
		return definitions
	}
	filtered := make([]llm.ToolDefinition, 0, len(definitions))
	for _, def := range definitions {
		switch def.Name {
		case "memory.search", "memory.read":
			if !policy.GetBeliefEnabled() {
				continue
			}
		case "memory.remember":
			if !policy.GetBeliefEnabled() && !policy.GetProfileEnabled() {
				continue
			}
		}
		filtered = append(filtered, def)
	}
	return filtered
}

func (a *GeneralAssistant) Execute(ctx context.Context, job *turingv1.AgentJob, emit func(*turingv1.RuntimeUpdate) error) error {
	if job == nil {
		return fmt.Errorf("job is required")
	}
	if err := validateEgressDecisionShape(job); err != nil {
		return emitRunFailed(emit, job, "egress_decision_invalid", turingv1.FailureOrigin_FAILURE_ORIGIN_TOOL_POLICY, retryClass(false))
	}
	messages, err := a.messages.FetchMessages(
		ctx,
		job.GetSessionId(),
		job.GetUserMessageId(),
	)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return emitRunFailed(emit, job, "message_fetch_failed", turingv1.FailureOrigin_FAILURE_ORIGIN_CONTEXT_ASSEMBLY, retryClass(retryableMessageFetchError(err)))
	}
	if err := emit(messageEvent(job, turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_STARTED, map[string]any{"messageId": job.GetAssistantMessageId(), "role": "assistant"})); err != nil {
		return err
	}
	if job.GetAgentHarness() != nil {
		return a.executeAgentHarness(ctx, job, messages, emit)
	}
	trimmed := strings.TrimSpace(job.GetUserText())
	if handled, err := a.tryDebugTool(ctx, job, trimmed, emit); handled || err != nil {
		return err
	}
	provider, err := a.providerFor(job)
	if err != nil {
		if errors.Is(err, ErrLocalEngineUnavailable) {
			return emitRunFailed(emit, job, "model_provider_unavailable", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_CONFIGURATION, retryClass(false))
		}
		// Not retryable: a missing key or an unconfigured runtime is fixed by
		// a person editing .env, not by another attempt in thirty seconds.
		return emitRunFailed(emit, job, "external_agent_unavailable", turingv1.FailureOrigin_FAILURE_ORIGIN_EXTERNAL_PROVIDER, retryClass(false))
	}
	if llm.ProviderIsNil(provider) {
		return emitRunFailed(emit, job, "model_provider_unavailable", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_CONFIGURATION, retryClass(false))
	}
	if err := validateEgressProvider(job, provider); err != nil {
		return emitRunFailed(emit, job, "egress_decision_invalid", turingv1.FailureOrigin_FAILURE_ORIGIN_TOOL_POLICY, retryClass(false))
	}
	provider = applyFrozenCapabilities(provider, job.GetFrozenCapabilities())
	registry, err := a.discoverTools(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return emitRunFailed(emit, job, "tool_discovery_failed", turingv1.FailureOrigin_FAILURE_ORIGIN_TOOL_INFRASTRUCTURE, retryClass(ToolDiscoveryRetryable(err)))
	}
	hydrated, err := a.hydrateJobAttachments(ctx, job, provider)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return emitRunFailed(emit, job, "attachment_fetch_failed", turingv1.FailureOrigin_FAILURE_ORIGIN_CONTEXT_ASSEMBLY, retryClass(retryableMessageFetchError(err)))
	}
	rawHistoryMessages := append([]llm.ChatMessage{}, messages...)
	activeSummary, historyMessages, summaryGapMessages := a.loadSessionSummary(ctx, job, rawHistoryMessages)
	compactionAttempted := false
	liveMessages := []llm.ChatMessage{{
		MessageID: job.GetUserMessageId(),
		Role:      "user",
		Content:   hydrated.UserText,
		Images:    hydrated.Images,
	}}
	// Filesystem skills contribute a bounded metadata index. Bodies arrive only
	// through skill_view or an exact $path/id invocation. Legacy queued jobs
	// retain their old full-body snapshot behavior until they drain.
	toolDefinitions, err := toolDefinitionsForJob(registry, job)
	if err != nil {
		return emitRunFailed(emit, job, "egress_decision_invalid", turingv1.FailureOrigin_FAILURE_ORIGIN_TOOL_POLICY, retryClass(false))
	}
	if teamTools := a.teamDefinitions(ctx, job, registry); len(teamTools) > 0 {
		toolDefinitions = append(toolDefinitions, teamTools...)
	}
	if frozen := job.GetFrozenCapabilities(); frozen != nil && frozen.GetVersion() > 0 && !frozen.GetSupportsTools() {
		toolDefinitions = nil
	}
	recallForContext := a.prepareRecallForRun(ctx, job)
	// A specialist's instructions and an enforcing job's tools are mandatory,
	// so the optional skill index is sized against them, never ahead of them.
	mandatoryMessages := agentProfileMessages(job)
	mandatoryToolNames := withEnforcedToolNames(job, toolDefinitions, nil)
	var content strings.Builder
	var tokens runTokenAccumulator
	var timing runTimingAccumulator
	toolCallCount := 0
	successfulToolSideEffect := false
	usedModelToolCallIDs := make(map[string]struct{})
	toolResultBytes := 0
	var lastOmissions contextOmissions
	omissionNoticeEmitted := false
	recallNoticeEmitted := false
	pinnedTracesReported := false
	recallTracesReported := false
	memoryOmissionTraceReported := false
	recallOmissionTraceReported := false
	summaryInjectedTraceReported := false
	summaryOmissionTraceReported := false
	var omittedSummary *turingv1.SessionSummary
	for toolIteration := 0; ; {
		if err := ctx.Err(); err != nil {
			return err
		}

		skillMessages, skillIndexIncluded, skillIndexOmitted, err := buildSkillMessagesWithinContext(
			provider,
			job.GetModel(),
			job.GetSkills(),
			job.GetUserText(),
			liveMessages,
			toolDefinitions,
			mandatoryMessages,
			mandatoryToolNames,
		)
		if err != nil {
			return emitRunFailed(emit, job, "context_budget_exceeded", turingv1.FailureOrigin_FAILURE_ORIGIN_CONTEXT_ASSEMBLY, retryClass(false))
		}
		requiredToolNames := withEnforcedToolNames(job, toolDefinitions, requiredSkillToolNames(skillIndexIncluded))
		memoryMessages, memoryOmitted, err := buildMemoryMessagesWithinContext(
			provider,
			job.GetModel(),
			job,
			skillMessages,
			liveMessages,
			toolDefinitions,
			requiredToolNames,
		)
		if err != nil {
			return emitRunFailed(emit, job, "context_budget_exceeded", turingv1.FailureOrigin_FAILURE_ORIGIN_CONTEXT_ASSEMBLY, retryClass(false))
		}
		var summaryMsg *llm.ChatMessage
		if activeSummary != nil {
			cp := activeSummary.framed
			summaryMsg = &cp
		}
		budgeted, recallMessage, recallExcerpts, err := a.buildBudgetedContextWithRecall(
			ctx,
			provider,
			job,
			skillMessages,
			skillIndexOmitted,
			memoryMessages,
			memoryOmitted,
			summaryMsg,
			requiredToolNames,
			excludedOptionalSkillToolNames(skillIndexIncluded, skillIndexOmitted),
			historyMessages,
			liveMessages,
			toolDefinitions,
			recallForContext,
		)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return err
			}
			return emitRunFailed(emit, job, "context_budget_exceeded", turingv1.FailureOrigin_FAILURE_ORIGIN_CONTEXT_ASSEMBLY, retryClass(false))
		}
		// MEM-014 fallback: if a previously stored summary did not fit this
		// model's context budget, restore the full verbatim raw history so the
		// covered turns are neither silently vanished nor omitted without notice.
		if activeSummary != nil && !budgeted.SummaryUsed {
			omittedSummary = activeSummary.stored
			activeSummary = nil
			summaryGapMessages = 0
			historyMessages = rawHistoryMessages
			budgeted, recallMessage, recallExcerpts, err = a.buildBudgetedContextWithRecall(
				ctx,
				provider,
				job,
				skillMessages,
				skillIndexOmitted,
				memoryMessages,
				memoryOmitted,
				nil,
				requiredToolNames,
				excludedOptionalSkillToolNames(skillIndexIncluded, skillIndexOmitted),
				historyMessages,
				liveMessages,
				toolDefinitions,
				recallForContext,
			)
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
					return err
				}
				return emitRunFailed(emit, job, "context_budget_exceeded", turingv1.FailureOrigin_FAILURE_ORIGIN_CONTEXT_ASSEMBLY, retryClass(false))
			}
			// Preserve the omitted-summary signal on the restored context so
			// both Notice() and context_budget event payloads report it.
			budgeted.Omissions.SessionSummaryOmitted = true
		}
		if summaryGapMessages > 0 {
			budgeted.Omissions.HistoryMessages += summaryGapMessages
		}
		// MEM-014: when older complete protocol units exceed the model's
		// PROV-002 budget on the initial turn (and there is neither an
		// unfetched gap nor an oversized stored summary whose wider coverage
		// must not be overwritten), attempt strictly local token-aware
		// compaction. Any failure falls back safely to the bounded
		// sliding-window context already assembled above without failing the run.
		if toolIteration == 0 && !compactionAttempted && omittedSummary == nil && summaryGapMessages == 0 && len(budgeted.OmittedHistoryUnits) > 0 {
			compactionAttempted = true
			compactionStart := a.currentTime()
			compacted := a.compactOmittedHistory(
				ctx,
				job,
				activeSummary,
				budgeted.OmittedHistoryUnits,
				budgeted.KeptHistoryUnits,
				func(candidateSummary *llm.ChatMessage, candidateRemaining []llm.ChatMessage) bool {
					probe, _, _, probeErr := a.buildBudgetedContextWithRecall(
						ctx,
						provider,
						job,
						skillMessages,
						skillIndexOmitted,
						memoryMessages,
						memoryOmitted,
						candidateSummary,
						requiredToolNames,
						excludedOptionalSkillToolNames(skillIndexIncluded, skillIndexOmitted),
						candidateRemaining,
						liveMessages,
						toolDefinitions,
						recallForContext,
					)
					return probeErr == nil && probe.SummaryUsed
				},
			)
			// Only attribute local summarizer tokens/timing to the run's model
			// totals when the run itself is on the local model (never bill local
			// Ollama summarization tokens onto a remote provider's usage).
			if compacted.usage != nil && job.GetModelProvider() == turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA && job.GetExternalAgent() == nil {
				tokens.add(compacted.usage)
				timing.recordTurnCompleted(compactionStart, a.currentTime())
			}
			if compacted.ok {
				nextSummaryMsg := compacted.summary.framed
				rebudgeted, nextRecall, nextExcerpts, rebudgetErr := a.buildBudgetedContextWithRecall(
					ctx,
					provider,
					job,
					skillMessages,
					skillIndexOmitted,
					memoryMessages,
					memoryOmitted,
					&nextSummaryMsg,
					requiredToolNames,
					excludedOptionalSkillToolNames(skillIndexIncluded, skillIndexOmitted),
					compacted.remainingHistory,
					liveMessages,
					toolDefinitions,
					recallForContext,
				)
				if rebudgetErr == nil && rebudgeted.SummaryUsed {
					activeSummary = compacted.summary
					historyMessages = compacted.remainingHistory
					budgeted = rebudgeted
					recallMessage = nextRecall
					recallExcerpts = nextExcerpts
					if err := emit(messageEvent(job, turingv1.TuringEventType_TURING_EVENT_TYPE_AGENT_RUN_STEP, map[string]any{
						"note":               fmt.Sprintf("Compacted %d older conversation messages into a durable session summary.", compacted.summarizedCount),
						"reason":             "context_compacted",
						"summarizedMessages": compacted.summarizedCount,
					})); err != nil {
						return err
					}
				}
			}
		}
		var activeSummaryStored *turingv1.SessionSummary
		if activeSummary != nil {
			activeSummaryStored = activeSummary.stored
		}
		a.reportPromptMemoryTraces(
			ctx,
			job,
			budgeted,
			recallExcerpts,
			activeSummaryStored,
			omittedSummary,
			&pinnedTracesReported,
			&recallTracesReported,
			&memoryOmissionTraceReported,
			&recallOmissionTraceReported,
			&summaryInjectedTraceReported,
			&summaryOmissionTraceReported,
		)
		if notice := budgeted.Omissions.Notice(); notice != "" &&
			(!omissionNoticeEmitted || budgeted.Omissions != lastOmissions) {
			payload := budgeted.Omissions.EventPayload()
			payload["note"] = notice
			payload["reason"] = "context_budget"
			if err := emit(messageEvent(job, turingv1.TuringEventType_TURING_EVENT_TYPE_AGENT_RUN_STEP, payload)); err != nil {
				return err
			}
			lastOmissions = budgeted.Omissions
			omissionNoticeEmitted = true
		}
		if budgeted.RecallUsed && !recallNoticeEmitted {
			// The block tells the model where the material came from; without this
			// the user gets no such hint, and an answer drawn from a conversation
			// weeks ago reads as confabulation. Emit only after admission so an
			// omitted block is never described as used.
			if err := emit(messageEvent(job, turingv1.TuringEventType_TURING_EVENT_TYPE_AGENT_RUN_STEP, map[string]any{
				"note": "Using material recalled from earlier conversations",
			})); err != nil {
				return err
			}
			recallNoticeEmitted = true
		}
		modelCtx, cancelModel := boundedContext(ctx, a.modelTimeout())
		turnStart := a.currentTime()
		events, err := provider.StreamChat(modelCtx, budgeted.Request)
		if err != nil {
			modelErr := modelCtx.Err()
			cancelModel()
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if errors.Is(modelErr, context.DeadlineExceeded) {
				return emitRunFailed(emit, job, "model_timeout", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_TRANSPORT, retryClass(!successfulToolSideEffect))
			}
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return err
			}
			return emitRunFailed(emit, job, "model_stream_failed", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_TRANSPORT, retryClass(retryableProviderStartError(err) && !successfulToolSideEffect))
		}
		var turnText strings.Builder
		var calls []llm.ToolCall
		finishReason := ""
		// Only a "completed" event says the model finished this turn. A stream
		// that simply closes has said nothing: whatever text arrived is an
		// unfinished fragment and whatever tool calls arrived may be truncated.
		// Tracked separately from finishReason because a provider may finish
		// with an empty reason, and an empty reason must not be mistaken for
		// the absence of a finish.
		explicitlyFinished := false
	stream:
		for {
			var event llm.StreamEvent
			var ok bool
			select {
			case <-modelCtx.Done():
				cancelModel()
				if ctx.Err() != nil {
					return ctx.Err()
				}
				return emitRunFailed(emit, job, "model_timeout", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_TRANSPORT, retryClass(!successfulToolSideEffect))
			case event, ok = <-events:
				if !ok {
					break stream
				}
			}
			switch event.Type {
			case "delta":
				timing.recordFirstToken(turnStart, a.currentTime())
				if len(event.Text) > maxModelOutputBytes-content.Len() {
					cancelModel()
					return emitRunFailed(emit, job, "model_output_limit_exceeded", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_OUTPUT_GUARD, retryClass(false))
				}
				turnText.WriteString(event.Text)
				content.WriteString(event.Text)
				if err := emit(messageEvent(job, turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_DELTA, map[string]any{"messageId": job.GetAssistantMessageId(), "delta": event.Text})); err != nil {
					cancelModel()
					return err
				}
			case "tool_call":
				timing.recordFirstToken(turnStart, a.currentTime())
				calls = append(calls, event.ToolCalls...)
			case "completed":
				completedAt := a.currentTime()
				timing.recordFirstToken(turnStart, completedAt)
				timing.recordTurnCompleted(turnStart, completedAt)
				explicitlyFinished = true
				finishReason = event.FinishReason
				// A run can make several model turns — one per tool round — and
				// what the user is charged, in time or in money, is their sum.
				// Accumulated here rather than at the end because only this
				// point sees every turn.
				tokens.add(event.Usage)
			case "error":
				code, origin := streamErrorFailure(event)
				cancelModel()
				return emitRunFailed(emit, job, code, origin, retryClass(retryableModelError(code) && !successfulToolSideEffect))
			}
		}
		modelErr := modelCtx.Err()
		cancelModel()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if errors.Is(modelErr, context.DeadlineExceeded) {
			return emitRunFailed(emit, job, "model_timeout", turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_TRANSPORT, retryClass(!successfulToolSideEffect))
		}
		// Only an explicit completion validates this turn, and it validates the
		// whole turn — its text and its tool calls alike. A channel that simply
		// closed has said nothing: the text is a truncated fragment, and the
		// tool calls may be truncated too, or may be ones the model was still
		// revising. Completing on that would persist a fragment as the
		// assistant's finished words; executing on it would commit a side
		// effect nobody asked for, which no later correction can take back. So
		// the check comes before both, and the ownership fence takes it from
		// there.
		if !explicitlyFinished {
			return emitRunFailed(
				emit,
				job,
				"model_stream_error",
				turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_TRANSPORT,
				retryClass(!successfulToolSideEffect),
			)
		}
		if finishReason == "length" {
			setting := maxOutputTokensSetting(provider, job)
			if err := emit(messageEvent(job, turingv1.TuringEventType_TURING_EVENT_TYPE_AGENT_RUN_STEP, map[string]any{
				"note": fmt.Sprintf(
					"Model stopped after reaching the configured %d-token output limit. Increase %s if the selected model supports a longer answer.",
					provider.MaxOutputTokens(),
					setting,
				),
				"reason":          "model_output_limit",
				"maxOutputTokens": provider.MaxOutputTokens(),
				"setting":         setting,
			})); err != nil {
				return err
			}
		}
		if len(calls) == 0 {
			// An empty answer is still an answer the model explicitly finished,
			// so it is reported as the empty success it is. Replacing it with
			// apologetic filler used to make a completion that produced nothing
			// indistinguishable from one that produced a sentence, and the
			// filler was then persisted as the assistant's own words.
			return completeRun(emit, job, content.String(), tokens.reported(), timing.reported())
		}
		if job.GetModelProvider() == turingv1.ModelProvider_MODEL_PROVIDER_OPENAI_COMPATIBLE &&
			len(job.GetSelectedTools()) == 0 {
			return emitRunFailed(
				emit,
				job,
				"egress_decision_invalid",
				turingv1.FailureOrigin_FAILURE_ORIGIN_TOOL_POLICY,
				retryClass(false),
			)
		}
		if toolCallCount+len(calls) > a.toolCallLimit(job) {
			return emitRunFailed(emit, job, "tool_call_limit_exceeded", turingv1.FailureOrigin_FAILURE_ORIGIN_TOOL_GUARD, retryClass(false))
		}
		toolCallCount += len(calls)
		normalizeToolCallIDs(calls, job.GetRunId(), toolIteration, usedModelToolCallIDs)
		liveMessages = append(liveMessages, llm.ChatMessage{
			Role:      "assistant",
			Content:   turnText.String(),
			ToolCalls: calls,
		})
		prospectiveLive := cloneChatMessages(liveMessages)
		minimalToolResults := make(map[int]struct{}, len(calls))
		for _, call := range calls {
			minimalIndex := len(prospectiveLive)
			prospectiveLive = append(prospectiveLive, llm.ChatMessage{
				Role:       "tool",
				Name:       call.Name,
				ToolCallID: call.ID,
				Content:    compactedToolResultForBytes(maxToolResultBytes),
			})
			minimalToolResults[minimalIndex] = struct{}{}
		}
		prospectiveSkillMessages, prospectiveSkillIndexIncluded, prospectiveSkillIndexOmitted, err :=
			buildSkillMessagesWithinContext(
				provider,
				job.GetModel(),
				job.GetSkills(),
				job.GetUserText(),
				prospectiveLive,
				toolDefinitions,
				mandatoryMessages,
				mandatoryToolNames,
			)
		if err != nil {
			return emitRunFailed(emit, job, "context_budget_exceeded", turingv1.FailureOrigin_FAILURE_ORIGIN_CONTEXT_ASSEMBLY, retryClass(false))
		}
		prospectiveRequiredToolNames := withEnforcedToolNames(job, toolDefinitions, requiredSkillToolNames(prospectiveSkillIndexIncluded))
		prospectiveMemoryMessages, prospectiveMemoryOmitted, err := buildMemoryMessagesWithinContext(
			provider,
			job.GetModel(),
			job,
			prospectiveSkillMessages,
			prospectiveLive,
			toolDefinitions,
			prospectiveRequiredToolNames,
		)
		if err != nil {
			return emitRunFailed(emit, job, "context_budget_exceeded", turingv1.FailureOrigin_FAILURE_ORIGIN_CONTEXT_ASSEMBLY, retryClass(false))
		}
		var prospectiveSummary *llm.ChatMessage
		if activeSummary != nil {
			cp := activeSummary.framed
			prospectiveSummary = &cp
		}
		if _, err := buildBudgetedContext(provider, job.GetModel(), contextInput{
			memory:            prospectiveMemoryMessages,
			skills:            prospectiveSkillMessages,
			summary:           prospectiveSummary,
			history:           historyMessages,
			recall:            recallMessage,
			live:              prospectiveLive,
			requiredToolNames: prospectiveRequiredToolNames,
			excludedOptionalToolNames: excludedOptionalSkillToolNames(
				prospectiveSkillIndexIncluded,
				prospectiveSkillIndexOmitted,
			),
			skillIndexOmitted:  prospectiveSkillIndexOmitted,
			memoryOmitted:      prospectiveMemoryOmitted,
			minimalToolResults: minimalToolResults,
			reasoningEffort:    jobReasoningEffort(job),
		}, toolDefinitions); err != nil {
			return emitRunFailed(emit, job, "context_budget_exceeded", turingv1.FailureOrigin_FAILURE_ORIGIN_CONTEXT_ASSEMBLY, retryClass(false))
		}
		for _, call := range calls {
			outcome, err := a.executeToolCall(ctx, job, emit, registry, toolDefinitions, call)
			successfulToolSideEffect = successfulToolSideEffect || outcome.SuccessfulSideEffect
			if err != nil {
				if errors.Is(err, errRunTerminalized) {
					return terminalizedRunExitError{}
				}
				return err
			}
			if outcome.ResultMessage != nil {
				if outcome.AppendedBytes > maxToolResultBytes-toolResultBytes {
					return emitRunFailed(emit, job, "tool_result_limit_exceeded", turingv1.FailureOrigin_FAILURE_ORIGIN_TOOL_GUARD, retryClass(false))
				}
				liveMessages = append(liveMessages, *outcome.ResultMessage)
				toolResultBytes += outcome.AppendedBytes
			}
		}
		toolIteration++
		if iterationLimit := a.toolIterationLimit(job); toolIteration >= iterationLimit {
			if err := emit(messageEvent(job, turingv1.TuringEventType_TURING_EVENT_TYPE_AGENT_RUN_STEP, map[string]any{
				"note":              "Stopped after reaching the tool iteration limit",
				"maxToolIterations": iterationLimit,
			})); err != nil {
				return err
			}
			// The guard decides to stop, and it can only be reached on a turn
			// whose stream explicitly finished — the EOF check above fences
			// every unfinished one before a single tool runs. So the text this
			// turn produced is the model's own finished words, not a fragment.
			//
			// The step notice above already says the run stopped at the tool
			// iteration limit. Whatever text the model produced before that is
			// the answer; if it produced none, the completion says so honestly
			// rather than putting the limit's explanation in the assistant's
			// mouth.
			return completeRun(emit, job, content.String(), tokens.reported(), timing.reported())
		}
	}
}

func buildSkillMessagesWithinContext(
	provider llm.Provider,
	model string,
	skills []*turingv1.SkillSnapshot,
	userText string,
	liveMessages []llm.ChatMessage,
	toolDefinitions []llm.ToolDefinition,
	mandatoryMessages []llm.ChatMessage,
	mandatoryToolNames map[string]struct{},
) ([]llm.ChatMessage, bool, bool, error) {
	var required []llm.ChatMessage
	if legacy, ok := legacySkillsMessage(skills); ok {
		required = append(required, legacy)
	}
	required = append(required, explicitlyInvokedSkillMessages(skills, userText)...)

	indexAtLimit := func(maxContentBytes int) ([]llm.ChatMessage, bool, bool) {
		index, metadataOmitted := skillIndexMessagesWithinBytes(skills, maxContentBytes)
		messages := make([]llm.ChatMessage, 0, len(index)+len(required))
		messages = append(messages, index...)
		messages = append(messages, required...)
		return messages, len(index) > 0, metadataOmitted
	}
	liveRequiredToolNames := liveToolNames(liveMessages)
	fits := func(messages []llm.ChatMessage, indexIncluded bool) (bool, error) {
		requestMessages := make([]llm.ChatMessage, 0, len(mandatoryMessages)+len(messages)+len(liveMessages))
		requestMessages = append(requestMessages, mandatoryMessages...)
		requestMessages = append(requestMessages, messages...)
		requestMessages = append(requestMessages, liveMessages...)
		requiredTools := make([]llm.ToolDefinition, 0, len(liveRequiredToolNames)+len(mandatoryToolNames)+2)
		for _, definition := range toolDefinitions {
			_, liveRequired := liveRequiredToolNames[definition.Name]
			_, mandatory := mandatoryToolNames[definition.Name]
			skillRequired := indexIncluded &&
				(definition.Name == skillsListToolName || definition.Name == skillViewToolName)
			if liveRequired || mandatory || skillRequired {
				requiredTools = append(requiredTools, definition)
			}
		}
		estimate, err := llm.EstimateRequestTokens(provider, llm.ChatRequest{
			Model:     model,
			Messages:  requestMessages,
			MaxTokens: provider.MaxOutputTokens(),
			Tools:     requiredTools,
		})
		if err != nil {
			return false, fmt.Errorf("estimate model context with skill index: %w", err)
		}
		return estimate <= provider.ContextWindowTokens()-provider.MaxOutputTokens(), nil
	}

	full, fullIncludesIndex, fullMetadataOmitted := indexAtLimit(maxInjectedSkillIndexBytes)
	requiredFits, err := fits(required, false)
	if err != nil {
		return nil, false, false, err
	}
	if !requiredFits {
		return required, false, fullIncludesIndex, nil
	}
	fullFits, err := fits(full, fullIncludesIndex)
	if err != nil {
		return nil, false, false, err
	}
	if fullFits {
		return full, fullIncludesIndex, fullMetadataOmitted, nil
	}

	best := required
	bestIncludesIndex := false
	bestMetadataOmitted := fullIncludesIndex
	for low, high := 0, maxInjectedSkillIndexBytes; low <= high; {
		middle := low + (high-low)/2
		candidate, candidateIncludesIndex, candidateMetadataOmitted := indexAtLimit(middle)
		candidateFits, err := fits(candidate, candidateIncludesIndex)
		if err != nil {
			return nil, false, false, err
		}
		if candidateFits {
			best = candidate
			bestIncludesIndex = candidateIncludesIndex
			bestMetadataOmitted = candidateMetadataOmitted || (fullIncludesIndex && !candidateIncludesIndex)
			low = middle + 1
		} else {
			high = middle - 1
		}
	}
	return best, bestIncludesIndex, bestMetadataOmitted, nil
}

func requiredSkillToolNames(skillIndexIncluded bool) map[string]struct{} {
	if !skillIndexIncluded {
		return nil
	}
	return map[string]struct{}{
		skillsListToolName: {},
		skillViewToolName:  {},
	}
}

// withEnforcedToolNames makes every offered definition of an enforcing job
// mandatory for the context budget, so its frozen set is offered whole or the
// run fails on the budget — never quietly narrowed to the tools that fit.
func withEnforcedToolNames(job *turingv1.AgentJob, definitions []llm.ToolDefinition, required map[string]struct{}) map[string]struct{} {
	if !job.GetEnforceSelectedTools() || len(definitions) == 0 {
		return required
	}
	merged := make(map[string]struct{}, len(required)+len(definitions))
	for name := range required {
		merged[name] = struct{}{}
	}
	for _, definition := range definitions {
		merged[definition.Name] = struct{}{}
	}
	return merged
}

func excludedOptionalSkillToolNames(skillIndexIncluded bool, skillIndexOmitted bool) map[string]struct{} {
	if skillIndexIncluded || !skillIndexOmitted {
		return nil
	}
	return map[string]struct{}{
		skillsListToolName: {},
		skillViewToolName:  {},
	}
}

func (a *GeneralAssistant) buildBudgetedContextWithRecall(
	ctx context.Context,
	provider llm.Provider,
	job *turingv1.AgentJob,
	skillMessages []llm.ChatMessage,
	skillIndexOmitted bool,
	memoryMessages []llm.ChatMessage,
	memoryOmitted bool,
	summaryMessage *llm.ChatMessage,
	requiredToolNames map[string]struct{},
	excludedOptionalToolNames map[string]struct{},
	historyMessages []llm.ChatMessage,
	liveMessages []llm.ChatMessage,
	toolDefinitions []llm.ToolDefinition,
	recallForContext func(context.Context, []llm.ChatMessage) (llm.ChatMessage, []memory.Excerpt, bool),
) (budgetedContext, *llm.ChatMessage, []memory.Excerpt, error) {
	baseInput := contextInput{
		memory:                    memoryMessages,
		skills:                    skillMessages,
		summary:                   summaryMessage,
		history:                   historyMessages,
		live:                      liveMessages,
		requiredToolNames:         requiredToolNames,
		excludedOptionalToolNames: excludedOptionalToolNames,
		skillIndexOmitted:         skillIndexOmitted,
		memoryOmitted:             memoryOmitted,
		reasoningEffort:           jobReasoningEffort(job),
	}
	budgeted, err := buildBudgetedContext(provider, job.GetModel(), baseInput, toolDefinitions)
	if err != nil || recallForContext == nil {
		return budgeted, nil, nil, err
	}

	// Recall must dedupe against what the model will actually see, not the
	// pre-budget fetch window. Rebuild until the admitted contiguous history
	// suffix is stable; this lets newly omitted current-session turns become
	// recallable instead of disappearing from both paths.
	convergenceCtx, cancelConvergence := context.WithTimeout(ctx, recallConvergenceTimeout)
	defer cancelConvergence()
	for range maxRecallConvergencePasses {
		var recallMessage *llm.ChatMessage
		var selected []memory.Excerpt
		if block, excerpts, ok := recallForContext(
			convergenceCtx,
			budgeted.Request.Messages,
		); ok {
			recallMessage = &block
			selected = excerpts
		}
		if convergenceCtx.Err() != nil {
			break
		}
		nextInput := baseInput
		nextInput.recall = recallMessage
		next, nextErr := buildBudgetedContext(provider, job.GetModel(), nextInput, toolDefinitions)
		if nextErr != nil {
			return budgetedContext{}, nil, nil, nextErr
		}
		if next.Omissions.HistoryMessages == budgeted.Omissions.HistoryMessages {
			if !next.RecallUsed {
				recallMessage = nil
				selected = nil
			}
			return next, recallMessage, selected, nil
		}
		budgeted = next
	}

	// A pathological oscillation must still prefer a possible duplicate over
	// silently losing a fetched turn. Recall against live context only, then let
	// the normal budget either admit that block or emit a recall-omission notice.
	if err := ctx.Err(); err != nil {
		return budgetedContext{}, nil, nil, err
	}
	broadInput := contextInput{
		memory:                    memoryMessages,
		skills:                    skillMessages,
		live:                      liveMessages,
		requiredToolNames:         requiredToolNames,
		excludedOptionalToolNames: excludedOptionalToolNames,
		skillIndexOmitted:         skillIndexOmitted,
		memoryOmitted:             memoryOmitted,
		reasoningEffort:           jobReasoningEffort(job),
	}
	broad, err := buildBudgetedContext(provider, job.GetModel(), broadInput, toolDefinitions)
	if err != nil {
		return budgetedContext{}, nil, nil, err
	}
	var recallMessage *llm.ChatMessage
	var selected []memory.Excerpt
	if block, excerpts, ok := recallForContext(
		ctx,
		broad.Request.Messages,
	); ok {
		recallMessage = &block
		selected = excerpts
	}
	baseInput.recall = recallMessage
	final, err := buildBudgetedContext(provider, job.GetModel(), baseInput, toolDefinitions)
	if err == nil && !final.RecallUsed {
		recallMessage = nil
		selected = nil
	}
	return final, recallMessage, selected, err
}

// prepareRecallForRun returns nil for a job that must not recall: a
// specialist's or continuation's (which skip it because recall searches every
// conversation the user has), and any external-agent job unless the user
// explicitly opted into cross-session recall AND acknowledged it in the run's
// frozen egress decision. A specialist never recalls even if its job omits the
// flag, the same way it never gets the persona.
func (a *GeneralAssistant) prepareRecallForRun(
	ctx context.Context,
	job *turingv1.AgentJob,
) func(context.Context, []llm.ChatMessage) (llm.ChatMessage, []memory.Excerpt, bool) {
	if a.recall == nil || job.GetSkipAutomaticRecall() || job.GetAgentProfile() != nil {
		return nil
	}
	if job.GetExternalAgent() != nil {
		if !job.GetAllowExternalAgentRecall() || job.GetEgressDecision() == nil || !job.GetEgressDecision().GetRecallApplicable() {
			return nil
		}
	}
	if contextual, ok := a.recall.(ContextualRecaller); ok {
		return contextual.PrepareRecallWithRun(ctx, job.GetSessionId(), job.GetUserText(), memory.RecallRunOptions{
			RunID:             job.GetRunId(),
			AllowToolEvidence: allowToolEvidenceRecall(job),
		})
	}
	legacy := a.recall.PrepareRecall(ctx, job.GetSessionId(), job.GetUserText())
	return func(rankCtx context.Context, inContext []llm.ChatMessage) (llm.ChatMessage, []memory.Excerpt, bool) {
		block, ok := legacy(rankCtx, inContext)
		return block, nil, ok
	}
}

func allowToolEvidenceRecall(job *turingv1.AgentJob) bool {
	if job == nil {
		return false
	}
	// Local model runs without an external agent may recall local attributed
	// tool evidence. Remote provider and external-agent runs strictly exclude
	// tool evidence unless explicitly permitted by the run's signed egress
	// decision.
	if job.GetModelProvider() == turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA && job.GetExternalAgent() == nil {
		return true
	}
	decision := job.GetEgressDecision()
	if decision == nil {
		return false
	}
	categories := make([]string, 0, len(decision.GetDataCategories()))
	for _, cat := range decision.GetDataCategories() {
		categories = append(categories, cat.String())
	}
	return backendegress.AllowsToolEvidenceRemoteEgress(categories)
}

func (a *GeneralAssistant) reportPromptMemoryTraces(
	ctx context.Context,
	job *turingv1.AgentJob,
	budgeted budgetedContext,
	recallExcerpts []memory.Excerpt,
	activeSummary *turingv1.SessionSummary,
	omittedSummary *turingv1.SessionSummary,
	pinnedTracesReported *bool,
	recallTracesReported *bool,
	memoryOmissionTraceReported *bool,
	recallOmissionTraceReported *bool,
	summaryInjectedTraceReported *bool,
	summaryOmissionTraceReported *bool,
) {
	if a.tools == nil || a.tools.MemoryTraces == nil || job.GetRunId() == "" {
		return
	}
	traces := make([]*turingv1.MemoryTraceInput, 0, len(recallExcerpts)+4)
	if job.GetAgentProfile() == nil {
		policy := job.GetMemoryPolicy()
		hasPersona := job.GetPinnedPersona() != nil &&
			!job.GetPinnedPersona().GetWithheld() &&
			(policy == nil || policy.GetPersonaEnabled()) &&
			strings.TrimSpace(job.GetPinnedPersona().GetBody()) != ""
		hasProfile := job.GetPinnedProfile() != nil &&
			!job.GetPinnedProfile().GetWithheld() &&
			(policy == nil || policy.GetProfileEnabled()) &&
			strings.TrimSpace(job.GetPinnedProfile().GetBody()) != ""
		if budgeted.Omissions.MemoryOmitted {
			if !*memoryOmissionTraceReported {
				*memoryOmissionTraceReported = true
				if hasPersona {
					traces = append(traces, &turingv1.MemoryTraceInput{
						EventKind:  turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_SUPPRESSED,
						SourceKind: turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_PINNED,
						Reason:     "context_budget_omitted",
						TargetTier: "persona",
					})
				}
				if hasProfile {
					traces = append(traces, &turingv1.MemoryTraceInput{
						EventKind:  turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_SUPPRESSED,
						SourceKind: turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_PINNED,
						Reason:     "context_budget_omitted",
						TargetTier: "profile",
					})
				}
			}
		} else if !*pinnedTracesReported {
			*pinnedTracesReported = true
			if hasPersona {
				traces = append(traces, &turingv1.MemoryTraceInput{
					EventKind:   turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_INJECTED,
					SourceKind:  turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_PINNED,
					Reason:      "pinned_persona",
					ScoreBucket: turingv1.MemoryTraceScoreBucket_MEMORY_TRACE_SCORE_BUCKET_PINNED,
					TargetTier:  "persona",
				})
			}
			if hasProfile {
				traces = append(traces, &turingv1.MemoryTraceInput{
					EventKind:   turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_INJECTED,
					SourceKind:  turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_PINNED,
					Reason:      "pinned_profile",
					ScoreBucket: turingv1.MemoryTraceScoreBucket_MEMORY_TRACE_SCORE_BUCKET_PINNED,
					TargetTier:  "profile",
				})
			}
		}
	}
	if budgeted.RecallUsed && !*recallTracesReported && len(recallExcerpts) > 0 {
		*recallTracesReported = true
		for i, excerpt := range recallExcerpts {
			rank := int32(i + 1)
			if excerpt.IsToolEvidence() {
				traces = append(traces, &turingv1.MemoryTraceInput{
					EventKind:      turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_INJECTED,
					SourceKind:     turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_TOOL_EVIDENCE,
					Reason:         "tool_evidence_recall",
					ScoreBucket:    runtimeTraceScoreBucket("tool_evidence", excerpt.Score, int(rank)),
					Rank:           rank,
					ToolEvidenceId: excerpt.ToolEvidence.EvidenceID,
					TargetTier:     "tool_evidence",
				})
				continue
			}
			sourceKind, sourceName := runtimeRecallSourceKind(excerpt.PrimarySource)
			traces = append(traces, &turingv1.MemoryTraceInput{
				EventKind:   turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_INJECTED,
				SourceKind:  sourceKind,
				Reason:      "conversation_recall",
				ScoreBucket: runtimeTraceScoreBucket(sourceName, excerpt.Score, int(rank)),
				Rank:        rank,
				MessageId:   excerpt.MessageID,
				TargetTier:  "recall",
			})
		}
	}
	if budgeted.Omissions.RecallOmitted && !*recallOmissionTraceReported {
		*recallOmissionTraceReported = true
		traces = append(traces, &turingv1.MemoryTraceInput{
			EventKind:  turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_SUPPRESSED,
			SourceKind: turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_LEXICAL,
			Reason:     "context_budget_omitted",
			TargetTier: "recall",
		})
	}
	if budgeted.SummaryUsed && activeSummary != nil && !*summaryInjectedTraceReported {
		*summaryInjectedTraceReported = true
		traces = append(traces, &turingv1.MemoryTraceInput{
			EventKind:  turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_INJECTED,
			SourceKind: turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_UNSPECIFIED,
			Reason:     "session_summary",
			MessageId:  activeSummary.GetUpToMessageId(),
			TargetTier: "recall",
		})
	}
	if (budgeted.Omissions.SessionSummaryOmitted || omittedSummary != nil) && !*summaryOmissionTraceReported {
		*summaryOmissionTraceReported = true
		msgID := ""
		if omittedSummary != nil {
			msgID = omittedSummary.GetUpToMessageId()
		} else if activeSummary != nil {
			msgID = activeSummary.GetUpToMessageId()
		}
		traces = append(traces, &turingv1.MemoryTraceInput{
			EventKind:  turingv1.MemoryTraceEventKind_MEMORY_TRACE_EVENT_KIND_SUPPRESSED,
			SourceKind: turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_UNSPECIFIED,
			Reason:     "session_summary_omitted",
			MessageId:  msgID,
			TargetTier: "recall",
		})
	}
	if len(traces) == 0 {
		return
	}
	reportCtx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()
	_, _ = a.tools.MemoryTraces.RecordMemoryTraces(reportCtx, &turingv1.RecordMemoryTracesRequest{
		RunId:  job.GetRunId(),
		Traces: traces,
	})
}

func runtimeRecallSourceKind(primary string) (turingv1.MemoryTraceSourceKind, string) {
	switch primary {
	case "cjk":
		return turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_CJK, "cjk"
	case "semantic":
		return turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_SEMANTIC, "semantic"
	case "tool_evidence":
		return turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_TOOL_EVIDENCE, "tool_evidence"
	default:
		return turingv1.MemoryTraceSourceKind_MEMORY_TRACE_SOURCE_KIND_LEXICAL, "lexical"
	}
}

func runtimeTraceScoreBucket(sourceKind string, score float64, rank int) turingv1.MemoryTraceScoreBucket {
	switch backendegress.MemoryTraceScoreBucket(sourceKind, score, rank) {
	case "high":
		return turingv1.MemoryTraceScoreBucket_MEMORY_TRACE_SCORE_BUCKET_HIGH
	case "medium":
		return turingv1.MemoryTraceScoreBucket_MEMORY_TRACE_SCORE_BUCKET_MEDIUM
	case "low":
		return turingv1.MemoryTraceScoreBucket_MEMORY_TRACE_SCORE_BUCKET_LOW
	case "pinned":
		return turingv1.MemoryTraceScoreBucket_MEMORY_TRACE_SCORE_BUCKET_PINNED
	default:
		return turingv1.MemoryTraceScoreBucket_MEMORY_TRACE_SCORE_BUCKET_UNSPECIFIED
	}
}

func maxOutputTokensSetting(provider llm.Provider, job *turingv1.AgentJob) string {
	if job.GetExternalAgent() != nil && job.GetExternalAgent().GetMaxOutputTokens() > 0 {
		return "the agent's max_output_tokens setting"
	}
	switch provider.ID() {
	case backendegress.LocalProvider:
		return "TURING_LOCAL_MAX_OUTPUT_TOKENS"
	case "openai_compatible", "openai_responses", "anthropic", "gemini":
		return "OPENAI_MAX_OUTPUT_TOKENS"
	default:
		return "the provider max-output setting"
	}
}

func (a *GeneralAssistant) discoverTools(ctx context.Context) (*ToolRegistry, error) {
	parentCtx := ctx
	ctx, cancel := boundedContext(ctx, a.toolTimeout())
	defer cancel()
discoveryLoop:
	for {
		a.registryMu.Lock()
		if a.registry != nil {
			registry := a.registry
			a.registryMu.Unlock()
			return registry, nil
		}
		if a.discovery != nil {
			discovery := a.discovery
			a.registryMu.Unlock()
			// Observation point for tests that need to know a caller has actually
			// parked on an in-flight discovery. Entering discoverTools is not the
			// same thing: boundedContext calls parent.Done() on the way in, so a
			// context-based signal fires before the join and lets a test race
			// ahead of it. nil in production.
			if joinedDiscoveryHook != nil {
				joinedDiscoveryHook()
			}
			select {
			case <-discovery.done:
				if err := ctx.Err(); err != nil {
					return nil, err
				}
				if discovery.retryAfterLeaderCancel {
					continue
				}
				if discovery.err == nil {
					return discovery.registry, nil
				}
				return nil, discovery.err
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		discovery := &toolDiscovery{
			done:       make(chan struct{}),
			generation: a.registryGeneration,
		}
		a.discovery = discovery
		a.registryMu.Unlock()

		var skillProposalClient ToolLister
		if a.tools != nil && a.tools.SkillTools != nil {
			loaded, loadErr := a.tools.SkillTools(ctx)
			if loadErr != nil {
				a.registryMu.Lock()
				discovery.err = loadErr
				discovery.retryAfterLeaderCancel = discovery.generation != a.registryGeneration || parentCtx.Err() != nil
				a.discovery = nil
				close(discovery.done)
				a.registryMu.Unlock()
				return nil, loadErr
			}
			skillProposalClient = loaded
		}
		servers := map[string]ToolLister{"skills": newSkillToolListerWithProposals(skillProposalClient)}
		if a.tools != nil {
			if !isNilToolLister(a.tools.SystemMCP) {
				servers["system"] = a.tools.SystemMCP
			}
			if !isNilToolLister(a.tools.FilesMCP) {
				servers["files"] = a.tools.FilesMCP
			}
			if a.tools.RegisteredMCPServers != nil {
				registered, loadErr := a.tools.RegisteredMCPServers(ctx)
				if loadErr != nil {
					a.registryMu.Lock()
					stale := discovery.generation != a.registryGeneration
					discovery.err = loadErr
					discovery.retryAfterLeaderCancel = stale || parentCtx.Err() != nil
					a.discovery = nil
					close(discovery.done)
					a.registryMu.Unlock()
					if stale {
						continue discoveryLoop
					}
					return nil, loadErr
				}
				for serverName, client := range registered {
					if _, exists := servers[serverName]; exists {
						a.registryMu.Lock()
						stale := discovery.generation != a.registryGeneration
						discovery.err = fmt.Errorf("registered MCP server %q shadows a bundled server", serverName)
						discovery.retryAfterLeaderCancel = stale
						a.discovery = nil
						close(discovery.done)
						a.registryMu.Unlock()
						if stale {
							continue discoveryLoop
						}
						return nil, discovery.err
					}
					servers[serverName] = client
				}
			}
			if a.tools.IntegrationTools != nil {
				integrationClient, loadErr := a.tools.IntegrationTools(ctx)
				if loadErr != nil {
					a.registryMu.Lock()
					discovery.err = loadErr
					discovery.retryAfterLeaderCancel = discovery.generation != a.registryGeneration || parentCtx.Err() != nil
					a.discovery = nil
					close(discovery.done)
					a.registryMu.Unlock()
					return nil, loadErr
				}
				servers["integrations"] = integrationClient
			}
			if a.tools.WebhookTools != nil {
				hasRegisteredWebhooks := false
				for existing := range servers {
					if strings.EqualFold(existing, "webhooks") {
						hasRegisteredWebhooks = true
						break
					}
				}
				if !hasRegisteredWebhooks {
					webhookClient, loadErr := a.tools.WebhookTools(ctx)
					if loadErr != nil {
						a.registryMu.Lock()
						discovery.err = loadErr
						discovery.retryAfterLeaderCancel = discovery.generation != a.registryGeneration || parentCtx.Err() != nil
						a.discovery = nil
						close(discovery.done)
						a.registryMu.Unlock()
						return nil, loadErr
					}
					servers["webhooks"] = webhookClient
				}
			}
			if a.tools.XToolTools != nil {
				hasRegisteredXTools := false
				for existing := range servers {
					if strings.EqualFold(existing, "xtools") {
						hasRegisteredXTools = true
						break
					}
				}
				if !hasRegisteredXTools {
					xtoolClient, loadErr := a.tools.XToolTools(ctx)
					if loadErr != nil {
						a.registryMu.Lock()
						discovery.err = loadErr
						discovery.retryAfterLeaderCancel = discovery.generation != a.registryGeneration || parentCtx.Err() != nil
						a.discovery = nil
						close(discovery.done)
						a.registryMu.Unlock()
						return nil, loadErr
					}
					servers["xtools"] = xtoolClient
				}
			}
			if a.tools.A2ATools != nil {
				hasRegisteredA2A := false
				for existing := range servers {
					if strings.EqualFold(existing, "a2a") {
						hasRegisteredA2A = true
						break
					}
				}
				if !hasRegisteredA2A {
					a2aClient, loadErr := a.tools.A2ATools(ctx)
					if loadErr != nil {
						a.registryMu.Lock()
						discovery.err = loadErr
						discovery.retryAfterLeaderCancel = discovery.generation != a.registryGeneration || parentCtx.Err() != nil
						a.discovery = nil
						close(discovery.done)
						a.registryMu.Unlock()
						return nil, loadErr
					}
					servers["a2a"] = a2aClient
				}
			}
			if a.tools.MemoryTools != nil {
				memoryClient, loadErr := a.tools.MemoryTools(ctx)
				if loadErr != nil {
					a.registryMu.Lock()
					discovery.err = loadErr
					discovery.retryAfterLeaderCancel = discovery.generation != a.registryGeneration || parentCtx.Err() != nil
					a.discovery = nil
					close(discovery.done)
					a.registryMu.Unlock()
					return nil, loadErr
				}
				servers[backendegress.MemoryServerName] = memoryClient
			}
			if a.tools.WebTools != nil {
				// Never overwrite a pre-upgrade registered MCP server named "web":
				// the orchestrator withholds built-in web tools under a collision so
				// an existing user server stays intact when upgrading.
				if _, exists := servers[backendegress.WebServerName]; !exists {
					webClient, loadErr := a.tools.WebTools(ctx)
					if loadErr != nil {
						a.registryMu.Lock()
						discovery.err = loadErr
						discovery.retryAfterLeaderCancel = discovery.generation != a.registryGeneration || parentCtx.Err() != nil
						a.discovery = nil
						close(discovery.done)
						a.registryMu.Unlock()
						return nil, loadErr
					}
					servers[backendegress.WebServerName] = webClient
				}
			}
		}
		registry, err := BuildToolRegistry(ctx, servers)

		a.registryMu.Lock()
		stale := discovery.generation != a.registryGeneration
		discovery.registry = registry
		discovery.err = err
		discovery.retryAfterLeaderCancel = stale ||
			(err != nil && parentCtx.Err() != nil && errors.Is(err, parentCtx.Err()))
		if err == nil && !stale {
			a.registry = registry
		}
		a.discovery = nil
		close(discovery.done)
		a.registryMu.Unlock()
		if stale {
			continue
		}
		return registry, err
	}
}

func (a *GeneralAssistant) executeToolCall(
	ctx context.Context,
	job *turingv1.AgentJob,
	emit func(*turingv1.RuntimeUpdate) error,
	registry *ToolRegistry,
	availableDefinitions []llm.ToolDefinition,
	call llm.ToolCall,
) (toolCallOutcome, error) {
	if err := ctx.Err(); err != nil {
		return toolCallOutcome{}, err
	}
	entry, found := registry.Lookup(call.Name)
	if !found && isTeamToolName(call.Name) && a.tools != nil && a.tools.Team != nil {
		// Only a run whose own definitions include the team tool gets past
		// the check below; every other team.delegate or team.ask is an unknown
		// tool.
		entry, found = ToolEntry{
			ServerName: teamServerName,
			Client:     mcp.NewTeamCallClient(a.tools.Team, job.GetAssignmentAttemptId(), call.ID),
		}, true
	}
	if !found || !toolDefinitionAvailable(availableDefinitions, call.Name) {
		if err := emitAssistantToolCallFailed(emit, job, call); err != nil {
			return toolCallOutcome{}, err
		}
		return unknownToolOutcome(call, availableDefinitions)
	}
	if a.tools == nil || a.tools.Runner == nil {
		if err := emitAssistantToolCallFailed(emit, job, call); err != nil {
			return toolCallOutcome{}, err
		}
		return toolErrorOutcome(call, "tool_runner_unavailable")
	}
	client := entry.Client
	switch entry.ServerName {
	case "skills":
		if call.Name == skillsListToolName || call.Name == skillViewToolName {
			client = newSkillSnapshotClient(job.GetSkills())
		} else if lister, ok := entry.Client.(skillToolLister); ok && lister.proposal != nil {
			if skillClient, ok := lister.proposal.(*mcp.SkillClient); ok {
				client = mcp.NewSkillCallClient(skillClient.RPC(), job.GetAssignmentAttemptId(), call.ID)
			} else {
				client = lister.proposal
			}
		}
	case "a2a":
		if a2aClient, ok := entry.Client.(*mcp.A2AClient); ok {
			client = mcp.NewA2ACallClient(a2aClient.RPC(), job.GetAssignmentAttemptId(), call.ID)
		}
	default:
		if regClient, ok := entry.Client.(*mcp.RegistryClient); ok {
			client = regClient.WithCallContext(job.GetAssignmentAttemptId(), call.ID)
		}
	}
	runOutcome, err := a.tools.Runner.RunWithOutcome(ctx, tools.RunInput{
		AgentID:         turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		RunID:           job.GetRunId(),
		TraceID:         job.GetTraceId(),
		ModelToolCallID: call.ID,
		ServerName:      entry.ServerName,
		ToolName:        call.Name,
		Args:            call.Arguments,
		MCPClient:       client,
		Timeout:         a.toolTimeout(),
		TotalTimeout:    a.totalToolTimeout(),
	})
	outcome := toolCallOutcome{SuccessfulSideEffect: runOutcome.SideEffecting}
	if ctxErr := ctx.Err(); ctxErr != nil && !tools.ReportingFailed(err) {
		return toolCallOutcome{}, ctxErr
	}
	if err != nil {
		if tools.RunWasTerminalized(err) {
			return toolCallOutcome{}, errRunTerminalized
		}
		if tools.SideEffectWasCommitted(err) || tools.SideEffectWasUncertain(err) ||
			tools.ApprovalWaitFailed(err) || tools.ReportingFailed(err) {
			return toolCallOutcome{}, err
		}
		if !tools.BeaconWasPosted(err) {
			// The event is durable and public; the tool-role result below is
			// neither. So the error's own words go back to the model, which
			// asked for this call and can act on them, and the event carries
			// only the identity and the category.
			if emitErr := emitAssistantToolCallFailed(emit, job, call); emitErr != nil {
				return toolCallOutcome{}, emitErr
			}
		}
		return toolErrorOutcome(call, err.Error())
	}
	data, err := json.Marshal(runOutcome.Result)
	if err != nil {
		return outcome, ToolResultReportingError{ToolCallID: call.ID, err: err}
	}
	a.recordMCPToolEvidenceBestEffort(ctx, job, runOutcome.ToolCallID, entry.ServerName, call.Name, call.Arguments, runOutcome.Result)
	message := toolResultMessage(call, data)
	outcome.ResultMessage = &message
	outcome.AppendedBytes = len(data)
	return outcome, nil
}

// recordMCPToolEvidenceBestEffort submits allowlisted read-only out-of-process
// MCP tool outputs (such as files.read from mcp-files) to the orchestrator's
// internal MemoryService.RecordToolEvidence RPC. Orchestrator-owned tools
// (web, integrations) already record directly inside the orchestrator.
func (a *GeneralAssistant) recordMCPToolEvidenceBestEffort(
	ctx context.Context,
	job *turingv1.AgentJob,
	toolCallID string,
	serverName string,
	toolName string,
	args map[string]any,
	result map[string]any,
) {
	if a.tools == nil || a.tools.ToolEvidence == nil || job.GetRunId() == "" || toolCallID == "" {
		return
	}
	if serverName == "web" || serverName == "integrations" {
		return
	}
	if !backendegress.IsEligibleToolEvidenceTool(serverName, toolName) {
		return
	}
	sourceLabel := backendegress.ToolEvidenceSourceLabel(serverName, toolName, args)
	if serverName == "files" && backendegress.IsSensitiveToolEvidencePath(sourceLabel) {
		return
	}
	text := extractToolEvidenceText(result)
	if strings.TrimSpace(text) == "" {
		return
	}
	reportCtx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()
	_, _ = a.tools.ToolEvidence.RecordToolEvidence(reportCtx, &turingv1.RecordToolEvidenceRequest{
		RunId:       job.GetRunId(),
		ToolCallId:  toolCallID,
		ServerName:  serverName,
		ToolName:    toolName,
		SourceLabel: sourceLabel,
		Content:     text,
	})
}

func extractToolEvidenceText(result map[string]any) string {
	if len(result) == 0 {
		return ""
	}
	if content, ok := result["content"]; ok {
		switch v := content.(type) {
		case string:
			return v
		case []any:
			var parts []string
			for _, item := range v {
				if obj, ok := item.(map[string]any); ok {
					if t, ok := obj["text"].(string); ok && strings.TrimSpace(t) != "" {
						parts = append(parts, t)
					}
				}
			}
			if len(parts) > 0 {
				return strings.Join(parts, "\n")
			}
		}
	}
	if text, ok := result["text"].(string); ok && strings.TrimSpace(text) != "" {
		return text
	}
	raw, err := json.Marshal(result)
	if err != nil {
		return ""
	}
	return string(raw)
}

type toolCallOutcome struct {
	SuccessfulSideEffect bool
	ResultMessage        *llm.ChatMessage
	AppendedBytes        int
}

type ToolResultReportingError struct {
	ToolCallID string
	err        error
}

func (e ToolResultReportingError) Error() string {
	return fmt.Sprintf("report tool result %s: %v", e.ToolCallID, e.err)
}

func (e ToolResultReportingError) Unwrap() error {
	return e.err
}

// toolFailureCategory is the only category a tool.call.failed event may carry.
//
// It is the same word the orchestrator's own writer puts on that event —
// runoutcome.ToolCallFailureCategory("tool.call.failed"), which is
// runoutcome.ReasonToolFailure — spelled out here rather than imported, because
// orchestrator-go's internal packages are not reachable from this module
// directory. It is a copy of one vocabulary, deliberately not a second one, and
// runoutcome's producer-pair scan reads this constant back out of the source to
// keep the two spellings identical.
const toolFailureCategory = "tool_failure"

func emitAssistantToolCallFailed(emit func(*turingv1.RuntimeUpdate) error, job *turingv1.AgentJob, call llm.ToolCall) error {
	if err := emit(messageEvent(job, turingv1.TuringEventType_TURING_EVENT_TYPE_TOOL_CALL_STARTED, map[string]any{
		"toolName": call.Name, "toolCallId": call.ID,
	})); err != nil {
		return err
	}
	return emitToolCallFailed(emit, job, call)
}

// emitToolCallFailed writes the run's public record that this tool call ended
// badly.
//
// RuntimeService persists a generic runtime event's payload verbatim and
// returns it to clients, so this payload is a durable public payload and is
// held to the same rule as the orchestrator's own tool.call.failed writer: the
// identity the client was already promised, plus one allowlisted category. No
// error, no message, no result, no reason. What actually went wrong is a Go
// error the caller still holds, and a developer reads it there.
func emitToolCallFailed(emit func(*turingv1.RuntimeUpdate) error, job *turingv1.AgentJob, call llm.ToolCall) error {
	return emit(messageEvent(job, turingv1.TuringEventType_TURING_EVENT_TYPE_TOOL_CALL_FAILED, map[string]any{
		"toolName": call.Name, "toolCallId": call.ID, "category": toolFailureCategory,
	}))
}

func toolResultMessage(call llm.ToolCall, content []byte) llm.ChatMessage {
	return llm.ChatMessage{Role: "tool", Name: call.Name, ToolCallID: call.ID, Content: string(content)}
}

// unknownToolPayload is the tool-role content returned when the model names a
// tool the registry does not hold. Unlike the flat {"error": ...} of a failed
// call, it says the name is unknown, echoes WHICH name was rejected, and lists
// the tools that actually exist so a small model has something concrete to
// correct toward instead of re-emitting the same wrong name every iteration.
type unknownToolPayload struct {
	Error          string   `json:"error"`
	RejectedTool   string   `json:"rejectedTool"`
	AvailableTools []string `json:"availableTools"`
	// Truncated and TotalAvailable are only present when the list was capped, so
	// the model can tell a short list from a truncated one.
	Truncated      bool `json:"availableToolsTruncated,omitempty"`
	TotalAvailable int  `json:"totalAvailableTools,omitempty"`
}

// unknownToolOutcome builds the recoverable error for an unknown tool name. Same
// outcome shape as toolErrorOutcome — a tool-role result threaded back to the
// model — but with actionable content.
func unknownToolOutcome(call llm.ToolCall, definitions []llm.ToolDefinition) (toolCallOutcome, error) {
	available := make([]string, 0, len(definitions))
	for _, definition := range definitions {
		available = append(available, definition.Name)
	}

	payload := unknownToolPayload{
		Error:          "unknown_tool",
		RejectedTool:   call.Name,
		AvailableTools: available,
	}
	if len(available) > maxUnknownToolListing {
		payload.AvailableTools = available[:maxUnknownToolListing]
		payload.Truncated = true
		payload.TotalAvailable = len(available)
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return toolCallOutcome{}, err
	}
	result := toolResultMessage(call, data)
	return toolCallOutcome{ResultMessage: &result, AppendedBytes: len(data)}, nil
}

func toolDefinitionAvailable(definitions []llm.ToolDefinition, name string) bool {
	for _, definition := range definitions {
		if definition.Name == name {
			return true
		}
	}
	return false
}

func toolErrorOutcome(call llm.ToolCall, message string) (toolCallOutcome, error) {
	data, err := json.Marshal(map[string]string{"error": message})
	if err != nil {
		return toolCallOutcome{}, err
	}
	result := toolResultMessage(call, data)
	return toolCallOutcome{ResultMessage: &result, AppendedBytes: len(data)}, nil
}

func normalizeToolCallIDs(calls []llm.ToolCall, runID string, toolRound int, used map[string]struct{}) {
	counts := make(map[string]int, len(calls))
	for _, call := range calls {
		if validProviderToolCallID(call.ID) {
			counts[call.ID]++
		}
	}
	for id, count := range counts {
		if count > 1 {
			used[id] = struct{}{}
		}
	}
	for index := range calls {
		providerID := calls[index].ID
		_, alreadyUsed := used[providerID]
		if validProviderToolCallID(providerID) && counts[providerID] == 1 && !alreadyUsed {
			used[providerID] = struct{}{}
			continue
		}
		arguments, err := json.Marshal(calls[index].Arguments)
		if err != nil {
			arguments = []byte(fmt.Sprintf("%#v", calls[index].Arguments))
		}
		for collision := 0; ; collision++ {
			input := fmt.Sprintf(
				"%d:%s:%d:%d:%d:%s:%d:%s:%d",
				len(runID), runID,
				toolRound,
				index,
				len(calls[index].Name), calls[index].Name,
				len(arguments), arguments,
				collision,
			)
			sum := sha256.Sum256([]byte(input))
			id := "call_" + base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(sum[:])
			if _, duplicate := used[id]; duplicate {
				continue
			}
			calls[index].ID = id
			used[id] = struct{}{}
			break
		}
	}
}

func validProviderToolCallID(id string) bool {
	if id == "" || len(id) > 128 {
		return false
	}
	for index := range len(id) {
		character := id[index]
		if character >= 'a' && character <= 'z' ||
			character >= 'A' && character <= 'Z' ||
			character >= '0' && character <= '9' ||
			character == '_' || character == '-' {
			continue
		}
		return false
	}
	return true
}

// runTokenAccumulator sums what providers reported across a run's model turns.
//
// The zero value has reported nothing, which is the state a run stays in when
// its provider is silent. Input and output are tracked independently because a
// provider can report one and not the other, and folding a missing half into a
// zero would turn silence into a claim.
type runTokenAccumulator struct {
	input            int64
	output           int64
	cacheRead        int64
	cacheCreation    int64
	hasInput         bool
	hasOutput        bool
	hasCacheRead     bool
	hasCacheCreation bool
	overflowed       bool
}

func (a *runTokenAccumulator) add(usage *llm.TokenUsage) {
	if usage == nil {
		return
	}
	// A negative count cannot reach here — the providers drop those before
	// building a TokenUsage — and is ignored rather than trusted if one ever
	// does. There is no token count worth publishing that is below zero.
	if count := usage.InputTokens; count != nil && *count >= 0 {
		if a.input > math.MaxInt64-*count {
			a.overflowed = true
			return
		}
		a.input += *count
		a.hasInput = true
	}
	if count := usage.OutputTokens; count != nil && *count >= 0 {
		if a.output > math.MaxInt64-*count {
			a.overflowed = true
			return
		}
		a.output += *count
		a.hasOutput = true
	}
	if count := usage.CacheReadTokens; count != nil && *count >= 0 {
		if a.cacheRead > math.MaxInt64-*count {
			a.overflowed = true
			return
		}
		a.cacheRead += *count
		a.hasCacheRead = true
	}
	if count := usage.CacheCreationTokens; count != nil && *count >= 0 {
		if a.cacheCreation > math.MaxInt64-*count {
			a.overflowed = true
			return
		}
		a.cacheCreation += *count
		a.hasCacheCreation = true
	}
}

// reported returns nil when nothing was reported, which is what "unknown"
// looks like on the wire.
//
// An overflowed sum reports nothing at all rather than a wrapped number.
// Reaching it needs roughly nine quintillion tokens, so this is not a case
// anyone will hit — it exists because the alternative to discarding a
// nonsensical total is publishing one.
func (a *runTokenAccumulator) reported() *turingv1.RunTokenUsage {
	if a.overflowed || (!a.hasInput && !a.hasOutput && !a.hasCacheRead && !a.hasCacheCreation) {
		return nil
	}
	// Copied, not aliased: nothing handed to the emitted message may still be
	// reachable through the accumulator.
	usage := &turingv1.RunTokenUsage{}
	if a.hasInput {
		input := a.input
		usage.InputTokens = &input
	}
	if a.hasOutput {
		output := a.output
		usage.OutputTokens = &output
	}
	if a.hasCacheRead {
		cacheRead := a.cacheRead
		usage.CacheReadTokens = &cacheRead
	}
	if a.hasCacheCreation {
		cacheCreation := a.cacheCreation
		usage.CacheCreationTokens = &cacheCreation
	}
	return usage
}

// runTimingAccumulator measures provider wall-clock duration and time-to-first-
// token across all completed model turns of a run, excluding tool execution,
// approval waits, and queue wait.
type runTimingAccumulator struct {
	providerDurationMs int64
	firstTokenMs       int64
	hasFirstToken      bool
	modelTurns         int32
	overflowed         bool
}

func (a *runTimingAccumulator) recordFirstToken(turnStart, observedAt time.Time) {
	if a.hasFirstToken {
		return
	}
	elapsed := observedAt.Sub(turnStart).Milliseconds()
	if elapsed < 0 {
		elapsed = 0
	}
	a.firstTokenMs = elapsed
	a.hasFirstToken = true
}

func (a *runTimingAccumulator) recordTurnCompleted(turnStart, completedAt time.Time) {
	if a.overflowed {
		return
	}
	elapsed := completedAt.Sub(turnStart).Milliseconds()
	if elapsed < 0 {
		elapsed = 0
	}
	if a.providerDurationMs > math.MaxInt64-elapsed || a.modelTurns == math.MaxInt32 {
		a.overflowed = true
		return
	}
	a.providerDurationMs += elapsed
	a.modelTurns++
}

func (a *runTimingAccumulator) reported() *turingv1.RunProviderTiming {
	if a.overflowed || a.modelTurns == 0 {
		return nil
	}
	duration := a.providerDurationMs
	turns := a.modelTurns
	timing := &turingv1.RunProviderTiming{
		ProviderDurationMs: &duration,
		ModelTurns:         &turns,
	}
	if a.hasFirstToken {
		first := a.firstTokenMs
		timing.FirstTokenMs = &first
	}
	return timing
}

func completeRun(emit func(*turingv1.RuntimeUpdate) error, job *turingv1.AgentJob, content string, usage *turingv1.RunTokenUsage, timing *turingv1.RunProviderTiming) error {
	if err := emit(messageEvent(job, turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_COMPLETED, map[string]any{"messageId": job.GetAssistantMessageId(), "content": content})); err != nil {
		return err
	}
	return emit(&turingv1.RuntimeUpdate{Update: &turingv1.RuntimeUpdate_RunCompleted{RunCompleted: &turingv1.RuntimeRunCompleted{
		RunId:              job.GetRunId(),
		AssistantMessageId: job.GetAssistantMessageId(),
		Content:            content,
		TokenUsage:         usage,
		ProviderTiming:     timing,
	}}})
}

func (a *GeneralAssistant) tryDebugTool(ctx context.Context, job *turingv1.AgentJob, trimmed string, emit func(*turingv1.RuntimeUpdate) error) (bool, error) {
	// The shortcut calls the runner directly, past the offered definitions and
	// the context budget, so a specialist's or an enforcing job's text is only
	// ever a message to the model.
	if a.tools == nil || a.tools.Runner == nil || job.GetAgentProfile() != nil || job.GetEnforceSelectedTools() {
		return false, nil
	}
	var client ToolLister
	serverName := ""
	toolName := ""
	args := map[string]any{}
	switch trimmed {
	case "/tool system.time":
		client = a.tools.SystemMCP
		serverName = "system"
		toolName = "system.time"
	case "/tool files.create":
		client = a.tools.FilesMCP
		serverName = "files"
		toolName = "files.create"
		args = map[string]any{"path": "runtime-smoke.txt", "content": "created through approval flow"}
	default:
		return false, nil
	}
	if isNilToolLister(client) {
		return true, emitRunFailed(emit, job, "tool_runner_unavailable", turingv1.FailureOrigin_FAILURE_ORIGIN_TOOL_INFRASTRUCTURE, retryClass(false))
	}
	result, err := a.tools.Runner.Run(ctx, tools.RunInput{
		AgentID:      turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		RunID:        job.GetRunId(),
		TraceID:      job.GetTraceId(),
		ServerName:   serverName,
		ToolName:     toolName,
		Args:         args,
		MCPClient:    client,
		Timeout:      a.toolTimeout(),
		TotalTimeout: a.totalToolTimeout(),
	})
	if err != nil {
		if tools.RunWasTerminalized(err) {
			return true, terminalizedRunExitError{}
		}
		if tools.SideEffectWasCommitted(err) || tools.SideEffectWasUncertain(err) ||
			tools.ApprovalWaitFailed(err) || tools.ReportingFailed(err) {
			return true, err
		}
		return true, emitRunFailed(emit, job, "tool_call_failed", turingv1.FailureOrigin_FAILURE_ORIGIN_TOOL_EXECUTION, retryClass(false))
	}
	data, err := json.Marshal(result)
	if err != nil {
		return true, ToolResultReportingError{err: err}
	}
	content := string(data)
	if err := emit(messageEvent(job, turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_DELTA, map[string]any{"messageId": job.GetAssistantMessageId(), "delta": content})); err != nil {
		return true, err
	}
	if err := emit(messageEvent(job, turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_COMPLETED, map[string]any{"messageId": job.GetAssistantMessageId(), "content": content})); err != nil {
		return true, err
	}
	return true, emit(&turingv1.RuntimeUpdate{Update: &turingv1.RuntimeUpdate_RunCompleted{RunCompleted: &turingv1.RuntimeRunCompleted{RunId: job.GetRunId(), AssistantMessageId: job.GetAssistantMessageId(), Content: content}}})
}

func messageEvent(job *turingv1.AgentJob, eventType turingv1.TuringEventType, payload map[string]any) *turingv1.RuntimeUpdate {
	structPayload, err := safejson.ToStruct(payload)
	if err != nil {
		structPayload = nil
	}
	return &turingv1.RuntimeUpdate{Update: &turingv1.RuntimeUpdate_Event{Event: &turingv1.TuringEvent{SessionId: job.GetSessionId(), RunId: job.GetRunId(), TraceId: job.GetTraceId(), Type: eventType, Payload: structPayload}}}
}

// emitRunFailed reports a run failure as the orchestrator can actually use it:
// an allowlisted code, the typed origin this call site knows first-hand, and
// the retry class internal dispatch policy needs.
//
// It carries no message. Whatever the provider, the tool, or Go said about the
// failure stays here, in the runtime's own logs and errors, because anything
// this function puts on the wire can end up persisted on the run and returned
// to a client.
func emitRunFailed(
	emit func(*turingv1.RuntimeUpdate) error,
	job *turingv1.AgentJob,
	code string,
	origin turingv1.FailureOrigin,
	retry turingv1.AutomaticRetryClass,
) error {
	return emit(&turingv1.RuntimeUpdate{Update: &turingv1.RuntimeUpdate_RunFailed{RunFailed: &turingv1.RuntimeRunFailed{
		RunId:                job.GetRunId(),
		Code:                 code,
		FailureOrigin:        origin,
		AutomaticRetryClass:  retry,
		ExpectedStateVersion: job.GetExpectedStateVersion(),
	}}})
}

// retryClass turns an existing retryability judgement into the typed class the
// orchestrator reads. The judgements themselves are unchanged; only the way
// they are reported is.
func retryClass(retryable bool) turingv1.AutomaticRetryClass {
	if retryable {
		return turingv1.AutomaticRetryClass_AUTOMATIC_RETRY_CLASS_SAME_RUN_TRANSIENT
	}
	return turingv1.AutomaticRetryClass_AUTOMATIC_RETRY_CLASS_NEVER
}

// streamErrorFailure reads a provider's error event as the typed report it is.
// The code and the origin both come from the provider's own classification of
// protocol facts; the provider's sentence is never consulted.
func streamErrorFailure(event llm.StreamEvent) (string, turingv1.FailureOrigin) {
	if event.Code == "" {
		return "model_error", turingv1.FailureOrigin_FAILURE_ORIGIN_EXTERNAL_PROVIDER
	}
	if event.Origin == turingv1.FailureOrigin_FAILURE_ORIGIN_UNSPECIFIED {
		return event.Code, turingv1.FailureOrigin_FAILURE_ORIGIN_UNKNOWN
	}
	return event.Code, event.Origin
}

func retryableModelError(code string) bool {
	switch code {
	case "model_unavailable", "model_stream_error", "model_timeout":
		return true
	default:
		return false
	}
}

func retryableMessageFetchError(err error) bool {
	switch status.Code(err) {
	case codes.Unavailable, codes.DeadlineExceeded, codes.ResourceExhausted, codes.Aborted:
		return true
	case codes.Canceled, codes.Unimplemented, codes.Unauthenticated, codes.PermissionDenied, codes.InvalidArgument, codes.NotFound, codes.FailedPrecondition:
		return false
	default:
		return true
	}
}

func retryableProviderStartError(err error) bool {
	var classified interface{ Retryable() bool }
	if errors.As(err, &classified) {
		return classified.Retryable()
	}

	var unsupportedType *json.UnsupportedTypeError
	if errors.As(err, &unsupportedType) {
		return false
	}
	var unsupportedValue *json.UnsupportedValueError
	if errors.As(err, &unsupportedValue) {
		return false
	}

	var urlError *url.Error
	if errors.As(err, &urlError) {
		if urlError.Op == "parse" {
			return false
		}
	}
	var escapeError url.EscapeError
	if errors.As(err, &escapeError) {
		return false
	}
	var invalidHostError url.InvalidHostError
	return !errors.As(err, &invalidHostError)
}

func (a *GeneralAssistant) modelTimeout() time.Duration {
	if a.tools == nil {
		return 0
	}
	return a.tools.ModelTimeout
}

func (a *GeneralAssistant) toolTimeout() time.Duration {
	if a.tools == nil {
		return 0
	}
	return a.tools.ToolTimeout
}

func (a *GeneralAssistant) totalToolTimeout() time.Duration {
	if a.tools == nil {
		return 0
	}
	return a.tools.TotalToolTimeout
}

func boundedContext(parent context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if timeout <= 0 {
		return context.WithCancel(parent)
	}
	return context.WithTimeout(parent, timeout)
}
