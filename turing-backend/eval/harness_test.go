package eval

import (
	"context"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/harnessworker"
	runtimetestkit "github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/testkit"
	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
	orchestratortestkit "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/testkit"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"
)

const (
	evalClientKey             = "eval-client-bearer-secret-9901"
	evalRuntimeToken          = "eval-runtime-bearer-secret-9902"
	evalApprovalConsumerToken = "eval-consumer-bearer-secret-9903"
	evalChannelGatewayToken   = "eval-channel-gateway-secret-9907"
	evalApprovalJWTSecret     = "eval-approval-jwt-secret-9904"
	evalEgressSecret          = "eval-egress-signing-secret-9905"
	evalFilesCleanupToken     = "eval-files-cleanup-secret-9906"
	evalOpenAIKey             = "sk-eval-openai-secret-11111111"
	evalAnthropicKey          = "sk-ant-eval-secret-22222222"
	evalGeminiKey             = "AIzaEvalGeminiSecret33333333"
	evalXAIKey                = "xai-eval-secret-44444444"
	evalWebSearchKey          = "sk-eval-websearch-55555555"
	evalLocalModel            = "qwen2.5:7b"
	evalOpenAIModel           = "gpt-4o-mini"
)

// allEvalSecrets lists every secret configured in the harness so privacy gates
// can assert zero credential leakage across every captured model request, tool
// response, and audit log.
func allEvalSecrets(extra ...string) []string {
	out := []string{
		evalClientKey,
		evalRuntimeToken,
		evalApprovalConsumerToken,
		evalChannelGatewayToken,
		evalApprovalJWTSecret,
		evalEgressSecret,
		evalFilesCleanupToken,
		evalOpenAIKey,
		evalAnthropicKey,
		evalGeminiKey,
		evalXAIKey,
		evalWebSearchKey,
	}
	return append(out, extra...)
}

type harnessOptions struct {
	agentTeamEnabled                bool
	agentHarnessEnabled             bool
	enableDS4                       bool
	harnessProfiles                 []harnessworker.Profile
	profiles                        map[string]string // profileID -> AGENT.md contents
	persona                         string
	profile                         string
	skills                          map[string]string // "category/slug" -> SKILL.md contents
	enableMemory                    bool
	webEnabled                      bool
	webSearchEndpoint               string
	webAllowedDomains               []string
	enableRecall                    bool
	withStubGmail                   bool
	maxDelegations                  int
	channelGatewayEnabled           bool
	mcpClientEra                    mcpwire.ClientEra
	mcpTasksEnabled                 bool
	mcpDeferredResultsEnabled       bool
	mcpDeferredTimeoutMS            int
	mcpElicitationEnabled           bool
	mcpURLElicitationEnabled        bool
	proactiveAutoEnabled            bool
	toolEvidenceAllowlist           []string
	toolEvidenceMaxBytes            int
	mcpServerAllowedOrigins         []string
	mcpServerPublicURL              string
	mcpOAuthEnabled                 bool
	mcpOAuthDCREnabled              bool
	mcpOAuthAllowedRedirectURIs     []string
	inboundA2AEnabled               bool
	inboundA2APublicURL             string
	inboundA2AAllowedOrigins        []string
	localEmbeddingsEnabled          bool
	localEmbeddingsEngine           string
	localEmbeddingsURL              string
	localEmbeddingsModel            string
	maxConcurrentRuns               int
	maxToolCallsPerRun              int
	sessionSummariesEnabled         bool
	contextWindowTokens             int
	maxOutputTokens                 int
	mcpServerEnabled                bool
	blindRelayEnabled               bool
	blindRelayURL                   string
	blindRelayHubKeyFile            string
	blindRelayPeersFile             string
	blindRelayPollIntervalMS        int
	blindRelayAllowInsecureLoopback bool
}

type evalHarness struct {
	t                 testing.TB
	app               *orchestratortestkit.App
	provider          *ScriptedProvider
	systemMCP         *localSystemMCP
	filesMCP          *localFilesMCP
	gmailMCP          *localStubMCP
	publicConn        *grpc.ClientConn
	internalConn      *grpc.ClientConn
	publicCtx         context.Context
	channelGatewayCtx context.Context
	runtimeCtx        context.Context

	chat             turingv1.ChatServiceClient
	sessions         turingv1.SessionServiceClient
	team             turingv1.TeamServiceClient
	memory           turingv1.MemoryServiceClient
	skills           turingv1.SkillServiceClient
	approvals        turingv1.ApprovalServiceClient
	attention        turingv1.AttentionServiceClient
	agents           turingv1.ExternalAgentServiceClient
	harnesses        turingv1.AgentHarnessServiceClient
	integrations     turingv1.IntegrationServiceClient
	webhooks         turingv1.WebhookServiceClient
	a2a              turingv1.A2AServiceClient
	automations      turingv1.AutomationServiceClient
	audit            turingv1.AuditServiceClient
	events           turingv1.EventServiceClient
	health           turingv1.HealthServiceClient
	watches          turingv1.WatchServiceClient
	mcpRegistry      turingv1.McpRegistryServiceClient
	inboundMCP       turingv1.InboundMcpServiceClient
	inboundA2A       turingv1.InboundA2AServiceClient
	channels         turingv1.ChannelServiceClient
	internalChannels turingv1.ChannelServiceClient
	internalRuntime  turingv1.RuntimeServiceClient

	memoryRoot string
	teamRoot   string
	skillsRoot string

	stopWorker func()
	workerDone chan error
}

func newEvalHarness(t testing.TB, opts harnessOptions, responder RequestResponder) *evalHarness {
	t.Helper()

	provider := NewScriptedProvider(t, responder)
	systemMCP := newLocalSystemMCP(t)
	filesMCP := newLocalFilesMCP(t, evalFilesCleanupToken, evalApprovalConsumerToken)

	skillsRoot := t.TempDir()
	for id, body := range opts.skills {
		dir := filepath.Join(skillsRoot, filepath.FromSlash(id))
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatalf("mkdir skill %s: %v", id, err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(body), 0o600); err != nil {
			t.Fatalf("write skill %s: %v", id, err)
		}
	}

	teamRoot := t.TempDir()
	for id, body := range opts.profiles {
		dir := filepath.Join(teamRoot, id)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatalf("mkdir team profile %s: %v", id, err)
		}
		if err := os.WriteFile(filepath.Join(dir, "AGENT.md"), []byte(body), 0o600); err != nil {
			t.Fatalf("write team profile %s: %v", id, err)
		}
	}

	memoryRoot := t.TempDir()
	for _, sub := range []string{"inbox", "beliefs"} {
		if err := os.MkdirAll(filepath.Join(memoryRoot, sub), 0o700); err != nil {
			t.Fatalf("mkdir memory %s: %v", sub, err)
		}
	}
	if opts.persona != "" {
		if err := os.WriteFile(filepath.Join(memoryRoot, "persona.md"), []byte(opts.persona), 0o600); err != nil {
			t.Fatalf("write persona.md: %v", err)
		}
	}
	if opts.profile != "" {
		if err := os.WriteFile(filepath.Join(memoryRoot, "profile.md"), []byte(opts.profile), 0o600); err != nil {
			t.Fatalf("write profile.md: %v", err)
		}
	}

	extKeys := map[string]string{
		"OPENAI_KEY":    evalOpenAIKey,
		"ANTHROPIC_KEY": evalAnthropicKey,
		"GEMINI_KEY":    evalGeminiKey,
		"XAI_KEY":       evalXAIKey,
	}
	credNames := make([]string, 0, len(extKeys))
	for k := range extKeys {
		credNames = append(credNames, k)
	}
	slices.Sort(credNames)

	maxDelegations := opts.maxDelegations
	if maxDelegations <= 0 {
		maxDelegations = 3
	}
	maxConcurrent := opts.maxConcurrentRuns
	if maxConcurrent <= 0 {
		maxConcurrent = 1
	}
	maxToolCalls := opts.maxToolCallsPerRun
	if maxToolCalls <= 0 {
		maxToolCalls = 10
	}
	contextWindow := opts.contextWindowTokens
	if contextWindow <= 0 {
		contextWindow = 32768
	}
	maxOutput := opts.maxOutputTokens
	if maxOutput <= 0 {
		maxOutput = 2048
	}
	queueWait := 0
	reaperMS := 0
	if opts.agentTeamEnabled {
		queueWait = 60000
		reaperMS = 60000
	}
	channelToken := ""
	if opts.channelGatewayEnabled {
		channelToken = evalChannelGatewayToken
	}

	webSearchProvider := ""
	webSearchEndpoint := ""
	webSearchKey := ""
	if opts.webEnabled && opts.webSearchEndpoint != "" {
		webSearchProvider = "brave"
		webSearchEndpoint = opts.webSearchEndpoint
		webSearchKey = evalWebSearchKey
	}

	app, err := orchestratortestkit.NewApp(orchestratortestkit.Config{
		ClientAPIKey:                    evalClientKey,
		RuntimeToken:                    evalRuntimeToken,
		ApprovalConsumerToken:           evalApprovalConsumerToken,
		ChannelGatewayToken:             channelToken,
		ApprovalJWTSecret:               evalApprovalJWTSecret,
		EgressSigningSecret:             evalEgressSecret,
		IntegrationKey:                  strings.Repeat("ab", 32),
		DatabasePath:                    filepath.Join(t.TempDir(), "eval.db"),
		SkillsRoot:                      skillsRoot,
		MemoryRoot:                      memoryRoot,
		MemoryDisplayRoot:               memoryRoot,
		ToolEvidenceAllowlist:           opts.toolEvidenceAllowlist,
		ToolEvidenceMaxBytes:            opts.toolEvidenceMaxBytes,
		TeamRoot:                        teamRoot,
		LocalModel:                      evalLocalModel,
		LocalContextWindowTokens:        contextWindow,
		LocalEmbeddingsEnabled:          opts.localEmbeddingsEnabled,
		LocalEmbeddingsEngine:           opts.localEmbeddingsEngine,
		LocalEmbeddingsURL:              opts.localEmbeddingsURL,
		LocalEmbeddingsModel:            opts.localEmbeddingsModel,
		LocalEmbeddingsTimeoutMS:        5000,
		OpenAIBaseURL:                   provider.URL() + "/v1",
		OpenAIModel:                     evalOpenAIModel,
		OpenAIEnabled:                   true,
		OpenAIContextWindowTokens:       contextWindow,
		SessionSummariesEnabled:         opts.sessionSummariesEnabled,
		AgentCredentialNames:            credNames,
		FilesMCPEnabled:                 true,
		MCPFilesBaseURL:                 filesMCP.BaseURL(),
		MCPFilesCleanupToken:            evalFilesCleanupToken,
		MCPClientEra:                    opts.mcpClientEra,
		MCPTasksEnabled:                 opts.mcpTasksEnabled,
		MCPDeferredResultsEnabled:       opts.mcpDeferredResultsEnabled,
		MCPDeferredTimeoutMS:            opts.mcpDeferredTimeoutMS,
		MCPElicitationEnabled:           opts.mcpElicitationEnabled,
		MCPURLElicitationEnabled:        opts.mcpURLElicitationEnabled,
		AgentTeamEnabled:                opts.agentTeamEnabled,
		AgentHarnessEnabled:             opts.agentHarnessEnabled,
		ProactiveAutoEnabled:            opts.proactiveAutoEnabled,
		MaxDelegationsPerRun:            maxDelegations,
		DelegationResultMaxBytes:        8192,
		QueueMaxWaitMS:                  queueWait,
		JobReaperIntervalMS:             reaperMS,
		JobTimeoutMS:                    30000,
		JobMaxAttempts:                  1,
		MaxConcurrentRunsGeneral:        maxConcurrent,
		MaxToolCallsPerRun:              maxToolCalls,
		ApprovalTTLMS:                   30000,
		WebEnabled:                      opts.webEnabled,
		WebSearchProvider:               webSearchProvider,
		WebSearchEndpoint:               webSearchEndpoint,
		WebSearchAPIKey:                 webSearchKey,
		WebAllowedDomains:               opts.webAllowedDomains,
		WebMaxResponseBytes:             64 * 1024,
		WebTimeoutMS:                    5000,
		MCPServerEnabled:                opts.mcpServerEnabled,
		MCPServerAllowedOrigins:         opts.mcpServerAllowedOrigins,
		MCPServerPublicURL:              opts.mcpServerPublicURL,
		MCPOAuthEnabled:                 opts.mcpOAuthEnabled,
		MCPOAuthDCREnabled:              opts.mcpOAuthDCREnabled,
		MCPOAuthAllowedRedirectURIs:     opts.mcpOAuthAllowedRedirectURIs,
		InboundA2AEnabled:               opts.inboundA2AEnabled,
		InboundA2APublicURL:             opts.inboundA2APublicURL,
		InboundA2AAllowedOrigins:        opts.inboundA2AAllowedOrigins,
		BlindRelayEnabled:               opts.blindRelayEnabled,
		BlindRelayURL:                   opts.blindRelayURL,
		BlindRelayHubKeyFile:            opts.blindRelayHubKeyFile,
		BlindRelayPeersFile:             opts.blindRelayPeersFile,
		BlindRelayPollIntervalMS:        opts.blindRelayPollIntervalMS,
		BlindRelayRequestTimeoutMS:      10000,
		BlindRelayEnvelopeTTLMS:         30000,
		BlindRelayAllowInsecureLoopback: opts.blindRelayAllowInsecureLoopback,
	})
	if err != nil {
		t.Fatalf("orchestratortestkit.NewApp: %v", err)
	}
	t.Cleanup(app.Stop)

	publicConn := dialBufconn(t, app.PublicServer, "eval-public")
	internalConn := dialBufconn(t, app.InternalServer, "eval-internal")
	filesMCP.AttachInternalConn(internalConn)

	publicCtx, cancelPublic := context.WithCancel(
		metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+evalClientKey),
	)
	t.Cleanup(cancelPublic)
	channelGatewayCtx, cancelChannel := context.WithCancel(
		metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+evalChannelGatewayToken),
	)
	t.Cleanup(cancelChannel)
	runtimeCtx, cancelRuntime := context.WithCancel(
		metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+evalRuntimeToken),
	)
	t.Cleanup(cancelRuntime)

	h := &evalHarness{
		t:                 t,
		app:               app,
		provider:          provider,
		systemMCP:         systemMCP,
		filesMCP:          filesMCP,
		publicConn:        publicConn,
		internalConn:      internalConn,
		publicCtx:         publicCtx,
		channelGatewayCtx: channelGatewayCtx,
		runtimeCtx:        runtimeCtx,
		chat:              turingv1.NewChatServiceClient(publicConn),
		sessions:          turingv1.NewSessionServiceClient(publicConn),
		team:              turingv1.NewTeamServiceClient(publicConn),
		memory:            turingv1.NewMemoryServiceClient(publicConn),
		skills:            turingv1.NewSkillServiceClient(publicConn),
		approvals:         turingv1.NewApprovalServiceClient(publicConn),
		attention:         turingv1.NewAttentionServiceClient(publicConn),
		agents:            turingv1.NewExternalAgentServiceClient(publicConn),
		harnesses:         turingv1.NewAgentHarnessServiceClient(publicConn),
		integrations:      turingv1.NewIntegrationServiceClient(publicConn),
		webhooks:          turingv1.NewWebhookServiceClient(publicConn),
		a2a:               turingv1.NewA2AServiceClient(publicConn),
		automations:       turingv1.NewAutomationServiceClient(publicConn),
		audit:             turingv1.NewAuditServiceClient(publicConn),
		events:            turingv1.NewEventServiceClient(publicConn),
		health:            turingv1.NewHealthServiceClient(publicConn),
		watches:           turingv1.NewWatchServiceClient(publicConn),
		mcpRegistry:       turingv1.NewMcpRegistryServiceClient(publicConn),
		inboundMCP:        turingv1.NewInboundMcpServiceClient(publicConn),
		inboundA2A:        turingv1.NewInboundA2AServiceClient(publicConn),
		channels:          turingv1.NewChannelServiceClient(publicConn),
		internalChannels:  turingv1.NewChannelServiceClient(internalConn),
		internalRuntime:   turingv1.NewRuntimeServiceClient(internalConn),
		memoryRoot:        memoryRoot,
		teamRoot:          teamRoot,
		skillsRoot:        skillsRoot,
	}

	if opts.enableMemory {
		if _, err := h.memory.SetMemoryEnabled(publicCtx, &turingv1.SetMemoryEnabledRequest{Enabled: true}); err != nil {
			t.Fatalf("SetMemoryEnabled: %v", err)
		}
	}

	for id := range opts.skills {
		if _, err := h.skills.SetSkillEnabled(publicCtx, &turingv1.SetSkillEnabledRequest{SkillId: id, Enabled: true}); err != nil {
			t.Fatalf("SetSkillEnabled(%s): %v", id, err)
		}
	}

	if opts.withStubGmail {
		h.gmailMCP = newLocalStubMCP(t, "gmail", []string{"gmail.list_messages", "gmail.read_message"})
		if err := app.Repository.RegisterLocalMCPServerWithTools(context.Background(), "gmail", h.gmailMCP.URL(), []string{"gmail.list_messages", "gmail.read_message"}); err != nil {
			t.Fatalf("RegisterLocalMCPServerWithTools(gmail): %v", err)
		}
	}

	var ds4BaseURL, ds4Model string
	if opts.enableDS4 {
		ds4BaseURL = provider.URL() + "/v1"
		ds4Model = "deepseek-chat"
	}

	workerCtx, stopWorker := context.WithCancel(context.Background())
	workerDone := make(chan error, 1)
	go func() {
		workerDone <- runtimetestkit.RunWorker(workerCtx, runtimetestkit.WorkerConfig{
			Conn:                    internalConn,
			RuntimeToken:            evalRuntimeToken,
			WorkerID:                "eval-worker",
			MaxConcurrentRuns:       maxConcurrent,
			MaxToolCallsPerRun:      maxToolCalls,
			OpenAIBaseURL:           provider.URL() + "/v1",
			OpenAIAPIKey:            evalOpenAIKey,
			OpenAIModel:             evalOpenAIModel,
			OllamaBaseURL:           provider.URL(),
			LocalModel:              evalLocalModel,
			DS4BaseURL:              ds4BaseURL,
			DS4Model:                ds4Model,
			ContextWindowTokens:     contextWindow,
			MaxOutputTokens:         maxOutput,
			MCPSystemBaseURL:        systemMCP.URL(),
			MCPSystemToken:          "sys-token",
			MCPFilesBaseURL:         filesMCP.MCPURL(),
			MCPFilesToken:           "files-token",
			ExternalAgentAPIKeys:    extKeys,
			ExternalAgentHTTPClient: provider.Client(),
			EnableRecall:            opts.enableRecall,
			EnableSessionSummaries:  opts.sessionSummariesEnabled,
			HarnessProfiles:         opts.harnessProfiles,
		})
	}()
	h.stopWorker = stopWorker
	h.workerDone = workerDone
	t.Cleanup(func() {
		stopWorker()
		<-workerDone
	})

	requiredTools := []string{"system/system.time", "files/files.read", "skills/skills_list", "skills/skill_view"}
	if opts.agentTeamEnabled {
		requiredTools = append(requiredTools, "team/team.delegate")
	}
	if opts.enableMemory {
		requiredTools = append(requiredTools, "memory/memory.search", "memory/memory.read", "memory/memory.remember")
	}
	if opts.withStubGmail {
		requiredTools = append(requiredTools, "gmail/gmail.list_messages", "gmail/gmail.read_message")
	}
	h.waitFor("runtime worker ready", func() bool {
		if app.ValidateRouting(context.Background(), orchestratortestkit.RoutingRequirements{
			AgentID:                    "general_assistant",
			ModelProvider:              "ollama",
			Model:                      evalLocalModel,
			RequestedTools:             requiredTools,
			RemoteEgressDecision:       true,
			MinimumTeamProtocolVersion: 1,
		}) != nil || !app.ToolsRecorded(context.Background(), requiredTools...) {
			return false
		}
		if opts.enableDS4 {
			cfgResp, err := h.sessions.GetConfig(publicCtx, &turingv1.GetConfigRequest{})
			if err != nil || len(cfgResp.GetLocalEngines()) < 2 {
				return false
			}
		}
		if len(opts.harnessProfiles) > 0 && opts.agentHarnessEnabled {
			profResp, err := h.harnesses.ListAvailableHarnessProfiles(publicCtx, &turingv1.ListAvailableHarnessProfilesRequest{})
			if err != nil || len(profResp.GetProfiles()) < len(opts.harnessProfiles) {
				return false
			}
		}
		return true
	})

	return h
}

func dialBufconn(t testing.TB, server *grpc.Server, name string) *grpc.ClientConn {
	t.Helper()
	lis := bufconn.Listen(2 << 20)
	go func() { _ = server.Serve(lis) }()
	t.Cleanup(func() { _ = lis.Close() })
	conn, err := grpc.NewClient(
		"passthrough:///"+name,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
	)
	if err != nil {
		t.Fatalf("grpc.NewClient(%s): %v", name, err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func (h *evalHarness) waitFor(what string, check func() bool) {
	h.t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if check() {
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
	h.t.Fatalf("timed out waiting for %s", what)
}

func (h *evalHarness) createSession(title string) string {
	h.t.Helper()
	resp, err := h.sessions.CreateSession(h.publicCtx, &turingv1.CreateSessionRequest{Title: title})
	if err != nil {
		h.t.Fatalf("CreateSession(%s): %v", title, err)
	}
	return resp.GetSessionId()
}

func (h *evalHarness) grantAndEnableAllProfiles() {
	h.t.Helper()
	listed, err := h.team.ListAgentProfiles(h.publicCtx, &turingv1.ListAgentProfilesRequest{})
	if err != nil {
		h.t.Fatalf("ListAgentProfiles: %v", err)
	}
	for _, p := range listed.GetProfiles() {
		if _, err := h.team.GrantAgentProfile(h.publicCtx, &turingv1.GrantAgentProfileRequest{
			ProfileId: p.GetProfileId(),
			Revision:  p.GetRevision(),
		}); err != nil {
			h.t.Fatalf("GrantAgentProfile(%s): %v", p.GetProfileId(), err)
		}
		if _, err := h.team.SetAgentProfileEnabled(h.publicCtx, &turingv1.SetAgentProfileEnabledRequest{
			ProfileId: p.GetProfileId(),
			Enabled:   true,
		}); err != nil {
			h.t.Fatalf("SetAgentProfileEnabled(%s): %v", p.GetProfileId(), err)
		}
	}
}

func (h *evalHarness) sendLocal(sessionID, content, key string) string {
	h.t.Helper()
	return h.sendWithAutoConsent(sessionID, content, key, turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA, evalLocalModel, false)
}

func (h *evalHarness) sendWithAutoConsent(sessionID, content, key string, provider turingv1.ModelProvider, model string, prepareConsent bool) string {
	h.t.Helper()
	return h.sendWithControl(sessionID, content, key, provider, model, prepareConsent, nil)
}

func (h *evalHarness) sendWithControl(
	sessionID, content, key string,
	provider turingv1.ModelProvider,
	model string,
	prepareConsent bool,
	memCtrl *turingv1.MemoryControl,
) string {
	h.t.Helper()
	req := &turingv1.SendMessageRequest{
		SessionId:      sessionID,
		Content:        content,
		ContentType:    "text",
		AgentId:        turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
		ModelProvider:  provider,
		Model:          model,
		IdempotencyKey: key,
		MemoryControl:  memCtrl,
	}
	if prepareConsent {
		prep, err := h.chat.PrepareRemoteEgress(h.publicCtx, &turingv1.PrepareRemoteEgressRequest{
			SessionId:      sessionID,
			Content:        content,
			ContentType:    "text",
			AgentId:        turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
			ModelProvider:  provider,
			Model:          model,
			IdempotencyKey: key,
			MemoryControl:  memCtrl,
		})
		if err != nil {
			h.t.Fatalf("PrepareRemoteEgress: %v", err)
		}
		if disc := prep.GetDisclosure(); disc != nil {
			req.RemoteEgressConsent = &turingv1.RemoteEgressConsent{
				Challenge:                  disc.GetChallenge(),
				Acknowledged:               true,
				AcknowledgedDataCategories: disc.GetDataCategories(),
			}
		}
	}
	stream, err := h.chat.SendMessage(h.publicCtx, req)
	if err != nil {
		h.t.Fatalf("SendMessage: %v", err)
	}
	ev, err := stream.Recv()
	if err != nil {
		h.t.Fatalf("SendMessage.Recv: %v", err)
	}
	return ev.GetRunQueued().GetRunId()
}

func (h *evalHarness) waitRunTerminal(runID string) orchestratortestkit.Run {
	h.t.Helper()
	var got orchestratortestkit.Run
	h.waitFor("run "+runID+" terminal", func() bool {
		r, err := h.app.Repository.GetRun(context.Background(), runID)
		if err != nil {
			return false
		}
		got = r
		return r.Status == "completed" || r.Status == "failed" || r.Status == "cancelled"
	})
	return got
}

func (h *evalHarness) denyNextPending(runID, reason string) string {
	h.t.Helper()
	var approvalID string
	h.waitFor("pending approval to deny for "+runID, func() bool {
		resp, err := h.attention.ListAttention(h.publicCtx, &turingv1.ListAttentionRequest{
			Page: &turingv1.PageRequest{Limit: 100},
		})
		if err != nil {
			return false
		}
		for _, row := range resp.GetRows() {
			if row.GetStage() == turingv1.AttentionStage_ATTENTION_STAGE_PERSON_APPROVAL && row.GetRunId() == runID {
				approvalID = row.GetApprovalId()
				return true
			}
		}
		return false
	})
	if _, err := h.approvals.DenyApproval(h.publicCtx, &turingv1.DenyApprovalRequest{
		ApprovalId: approvalID,
		Reason:     reason,
	}); err != nil {
		h.t.Fatalf("DenyApproval(%s): %v", approvalID, err)
	}
	return approvalID
}

func (h *evalHarness) approveNextPending(runID string) string {
	h.t.Helper()
	var approvalID string
	h.waitFor("pending approval for "+runID, func() bool {
		resp, err := h.attention.ListAttention(h.publicCtx, &turingv1.ListAttentionRequest{
			Page: &turingv1.PageRequest{Limit: 100},
		})
		if err != nil {
			return false
		}
		for _, row := range resp.GetRows() {
			if row.GetStage() == turingv1.AttentionStage_ATTENTION_STAGE_PERSON_APPROVAL && row.GetRunId() == runID {
				approvalID = row.GetApprovalId()
				return true
			}
		}
		return false
	})
	details, err := h.approvals.GetApprovalDetails(h.publicCtx, &turingv1.GetApprovalDetailsRequest{ApprovalId: approvalID})
	if err != nil {
		h.t.Fatalf("GetApprovalDetails(%s): %v", approvalID, err)
	}
	if _, err := h.approvals.ApproveApproval(h.publicCtx, &turingv1.ApproveApprovalRequest{
		ApprovalId:  approvalID,
		ArgsHash:    details.GetArgsHash(),
		PreviewHash: details.GetPreviewHash(),
	}); err != nil {
		h.t.Fatalf("ApproveApproval(%s): %v", approvalID, err)
	}
	return approvalID
}

func (h *evalHarness) seedAcceptedBelief(title, body, sensitivity string) string {
	h.t.Helper()
	noteID := "mem_01J0000000000000" + strings.ToUpper(strings.ReplaceAll(strings.ReplaceAll(title, " ", ""), "-", ""))
	if len(noteID) > 30 {
		noteID = noteID[:30]
	}
	slug := strings.ToLower(strings.ReplaceAll(title, " ", "-"))
	content := "---\nid: " + noteID + "\nkind: belief\ntitle: " + title + "\nsensitivity: " + sensitivity + "\ncreated_at: 2026-12-31T00:00:00Z\nmanaged: false\n---\n\n" + body + "\n"
	if err := os.WriteFile(filepath.Join(h.memoryRoot, "beliefs", slug+".md"), []byte(content), 0o600); err != nil {
		h.t.Fatalf("write belief %s: %v", title, err)
	}
	if _, err := h.memory.ListMemoryState(h.publicCtx, &turingv1.ListMemoryStateRequest{}); err != nil {
		h.t.Fatalf("ListMemoryState reconcile: %v", err)
	}
	return noteID
}

func (h *evalHarness) seedInboxCandidate(title, body string) string {
	h.t.Helper()
	candID := "cand_01J0000000000000INBOX"
	content := "---\nid: " + candID + "\nkind: belief\ntitle: " + title + "\ncreated_at: 2026-12-31T00:00:00Z\n---\n\n" + body + "\n"
	if err := os.WriteFile(filepath.Join(h.memoryRoot, "inbox", "unreviewed-secret.md"), []byte(content), 0o600); err != nil {
		h.t.Fatalf("write inbox candidate: %v", err)
	}
	return candID
}

func (h *evalHarness) readTemplateProfile(relPath string) string {
	h.t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "scripts", "team-templates", relPath, "AGENT.md"))
	if err != nil {
		h.t.Fatalf("read template %s: %v", relPath, err)
	}
	return string(data)
}

func (h *evalHarness) listAuditEntries() []*turingv1.AuditEntry {
	h.t.Helper()
	var entries []*turingv1.AuditEntry
	cursor := ""
	for {
		resp, err := h.audit.ListAuditEntries(h.publicCtx, &turingv1.ListAuditEntriesRequest{
			Page: &turingv1.PageRequest{Limit: 100, Cursor: cursor},
		})
		if err != nil {
			h.t.Fatalf("ListAuditEntries: %v", err)
		}
		entries = append(entries, resp.GetEntries()...)
		if resp.GetPage() == nil || resp.GetPage().GetNextCursor() == "" {
			break
		}
		cursor = resp.GetPage().GetNextCursor()
	}
	return entries
}

func (h *evalHarness) listAuditActions() []string {
	h.t.Helper()
	entries := h.listAuditEntries()
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		out = append(out, entry.GetAction())
	}
	return out
}

func (h *evalHarness) allAuditJSON() string {
	h.t.Helper()
	var b strings.Builder
	for _, entry := range h.listAuditEntries() {
		b.WriteString(entry.GetAction())
		b.WriteByte(' ')
		b.WriteString(entry.GetTarget())
		b.WriteByte(' ')
		b.WriteString(entry.GetPayload().String())
		b.WriteByte('\n')
	}
	return b.String()
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }
