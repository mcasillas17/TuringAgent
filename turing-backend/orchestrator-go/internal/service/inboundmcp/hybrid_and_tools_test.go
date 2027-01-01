package inboundmcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	memorysvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/memory"
	teamsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/team"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/skillfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/teamfiles"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

func newTestMemoryServer(f *testFixture) *memorysvc.Server {
	return memorysvc.New(f.repo, f.vault, f.audit)
}

type stubEmbedder struct {
	model   string
	vectors map[string][]float32
	err     error
}

func (e *stubEmbedder) Model() string { return e.model }

func (e *stubEmbedder) Embed(_ context.Context, texts []string) ([][]float32, error) {
	if e.err != nil {
		return nil, e.err
	}
	out := make([][]float32, len(texts))
	for i, text := range texts {
		lower := strings.ToLower(text)
		matched := false
		for key, vec := range e.vectors {
			if strings.Contains(lower, strings.ToLower(key)) {
				out[i] = append([]float32(nil), vec...)
				matched = true
				break
			}
		}
		if !matched {
			out[i] = []float32{0, 0, 0, 1}
		}
	}
	return out, nil
}

type stubTeamRoutes struct {
	models        []string
	tools         map[string][]string
	decisionTools map[string][]string
	extCredRefs   []string
}

func (r *stubTeamRoutes) ProviderCapabilities() map[turingv1.ModelProvider][]*turingv1.ModelCapability {
	out := map[turingv1.ModelProvider][]*turingv1.ModelCapability{}
	for _, m := range r.models {
		out[turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA] = append(
			out[turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA],
			&turingv1.ModelCapability{
				Provider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
				Model:    m,
			},
		)
	}
	return out
}

func (r *stubTeamRoutes) ValidateRouting(_ context.Context, route repository.RoutingRequirements) error {
	if route.ExternalAgent {
		if slices.Contains(r.extCredRefs, route.ExternalAgentCredentialRef) {
			return nil
		}
		return errors.New("external agent not served")
	}
	if slices.Contains(r.models, route.Model) {
		return nil
	}
	return errors.New("model not served")
}

func (r *stubTeamRoutes) EgressToolNames(route repository.RoutingRequirements) []string {
	if route.ExternalAgent {
		return r.decisionTools[route.Model]
	}
	if route.RemoteEgressDecision {
		if list, ok := r.decisionTools[route.Model]; ok {
			return list
		}
	}
	return r.tools[route.Model]
}

func (r *stubTeamRoutes) RouteMaxToolCalls(repository.RoutingRequirements) int      { return 12 }
func (r *stubTeamRoutes) RouteMaxToolIterations(repository.RoutingRequirements) int { return 8 }
func (r *stubTeamRoutes) DispatchPending(context.Context) error                     { return nil }
func (r *stubTeamRoutes) RefreshPendingRoutingState(context.Context, string) error  { return nil }

func modernTestHeaders(method, name string) map[string]string {
	headers := map[string]string{
		headerProtocolVersion: ProtocolVersionModern,
		headerMCPMethod:       method,
	}
	if name != "" {
		headers[headerMCPName] = name
	}
	return headers
}

func setupTeamFixture(t *testing.T, f *testFixture, profiles map[string]string, routes *stubTeamRoutes) *teamsvc.Server {
	t.Helper()
	teamDir := t.TempDir()
	for id, raw := range profiles {
		dir := filepath.Join(teamDir, id)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatalf("mkdir team/%s: %v", id, err)
		}
		if err := os.WriteFile(filepath.Join(dir, "AGENT.md"), []byte(raw), 0o600); err != nil {
			t.Fatalf("write team/%s/AGENT.md: %v", id, err)
		}
	}
	f.repo.SetTeamStore(teamfiles.New(teamDir))
	teamSrv := teamsvc.New(f.repo, routes, "qwen2.5:7b", true)
	f.server.SetTeamProvider(teamSrv)
	return teamSrv
}

func enableAndGrantProfile(t *testing.T, teamSrv *teamsvc.Server, profileID string) *turingv1.AgentProfile {
	t.Helper()
	ctx := context.Background()
	listed, err := teamSrv.ListAgentProfiles(ctx, &turingv1.ListAgentProfilesRequest{})
	if err != nil {
		t.Fatalf("ListAgentProfiles: %v", err)
	}
	var target *turingv1.AgentProfile
	for _, p := range listed.GetProfiles() {
		if p.GetProfileId() == profileID {
			target = p
			break
		}
	}
	if target == nil {
		t.Fatalf("profile %q not found", profileID)
	}
	if _, err := teamSrv.SetAgentProfileEnabled(ctx, &turingv1.SetAgentProfileEnabledRequest{
		ProfileId: profileID,
		Enabled:   true,
	}); err != nil {
		t.Fatalf("SetAgentProfileEnabled(%s): %v", profileID, err)
	}
	granted, err := teamSrv.GrantAgentProfile(ctx, &turingv1.GrantAgentProfileRequest{
		ProfileId: profileID,
		Revision:  target.GetRevision(),
	})
	if err != nil {
		t.Fatalf("GrantAgentProfile(%s): %v", profileID, err)
	}
	return granted
}

func TestInboundMCPHybridSemanticSearchRespectsMEM017AndLexicalFallback(t *testing.T) {
	f := newTestFixture(t, nil)
	ctx := context.Background()

	sess, err := f.repo.CreateSession(ctx, "Hybrid Semantic Session")
	if err != nil {
		t.Fatal(err)
	}
	clientA, tokenA := f.createClient(t, "Dots Host", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
	}, []string{sess.SessionID})
	_, tokenB := f.createClient(t, "Spark Host", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
	}, []string{sess.SessionID})

	// Three notes with zero lexical overlap with query "deployment-concept-query"
	// but matching semantic vectors.
	localNote := promoteBeliefWithSensitivity(t, f, sess.SessionID, "Private Keys", "orbital vault LOCAL_SEMANTIC_SECRET", backendegress.SensitivityLocalOnly)
	_ = promoteBeliefWithSensitivity(t, f, sess.SessionID, "Remote Policy", "orbital cloud REMOTE_SEMANTIC_SECRET", backendegress.SensitivityRemoteOK)
	shareNote := promoteBeliefWithSensitivity(t, f, sess.SessionID, "Release Cadence", "orbital release AGENT_SHAREABLE_SEMANTIC", backendegress.SensitivityAgentShareable)

	embedder := &stubEmbedder{
		model: "local-test-embed-v1",
		vectors: map[string][]float32{
			"deployment-concept-query": {1, 0, 0, 0},
			"orbital":                  {1, 0, 0, 0},
		},
	}
	if _, err := f.repo.SyncPendingEmbeddings(ctx, embedder, 16); err != nil {
		t.Fatalf("SyncPendingEmbeddings: %v", err)
	}

	// Without embedder wired, purely semantic query returns zero hits.
	before := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"deployment-concept-query","limit":10}}}`))
	if got := before["structuredContent"].(map[string]any)["results"].([]any); len(got) != 0 {
		t.Fatalf("expected 0 lexical-only hits before embedder, got %#v", got)
	}

	// Wire local embedder: semantic hit returns ONLY agent_shareable belief.
	f.server.SetEmbedder(embedder)
	after := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"deployment-concept-query","limit":10}}}`))
	if after["isError"] != false {
		t.Fatalf("hybrid search failed: %v", after)
	}
	items := after["structuredContent"].(map[string]any)["results"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["belief_id"] != shareNote.NoteID {
		t.Fatalf("expected only agent_shareable semantic note %s, got %#v", shareNote.NoteID, items)
	}
	bodyText := after["content"].([]any)[0].(map[string]any)["text"].(string)
	for _, secret := range []string{"LOCAL_SEMANTIC_SECRET", "REMOTE_SEMANTIC_SECRET"} {
		if strings.Contains(bodyText, secret) {
			t.Fatalf("hybrid search leaked restricted belief %q", secret)
		}
	}

	// Explicit ALLOW override for clientA on localNote surfaces it semantically
	// for clientA (and records content-free override_used audit), never clientB.
	if _, err := f.repo.SetMemorySensitivityOverride(
		ctx, repository.MemorySensitivityTargetNote, localNote.NoteID,
		backendegress.DestinationMCPExport, clientA.GetClientId(), true,
	); err != nil {
		t.Fatal(err)
	}
	withOverrideA := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"deployment-concept-query","limit":10}}}`))
	gotIDsA := make([]string, 0)
	for _, raw := range withOverrideA["structuredContent"].(map[string]any)["results"].([]any) {
		gotIDsA = append(gotIDsA, raw.(map[string]any)["belief_id"].(string))
	}
	if !slices.Contains(gotIDsA, shareNote.NoteID) || !slices.Contains(gotIDsA, localNote.NoteID) {
		t.Fatalf("expected shareNote and overridden localNote for clientA, got %v", gotIDsA)
	}
	if !f.audit.hasAction("memory.sensitivity.override_used") {
		t.Fatal("expected memory.sensitivity.override_used audit row for semantic override")
	}
	if strings.Contains(f.audit.allText(), "LOCAL_SEMANTIC_SECRET") {
		t.Fatal("audit leaked belief body")
	}

	// clientB still sees ONLY shareNote.
	withOverrideB := mustRPCResult(t, f.postMCP(t, "/mcp", tokenB, nil, `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"deployment-concept-query","limit":10}}}`))
	gotItemsB := withOverrideB["structuredContent"].(map[string]any)["results"].([]any)
	if len(gotItemsB) != 1 || gotItemsB[0].(map[string]any)["belief_id"] != shareNote.NoteID {
		t.Fatalf("clientB must not see clientA's override; got %#v", gotItemsB)
	}

	// When the embedder fails, lexical fallback still succeeds cleanly.
	embedder.err = errors.New("local embedder offline")
	fallback := mustRPCResult(t, f.postMCP(t, "/mcp", tokenB, nil, `{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"AGENT_SHAREABLE_SEMANTIC","limit":5}}}`))
	if fallback["isError"] != false {
		t.Fatalf("expected graceful lexical fallback on embedder failure, got %v", fallback)
	}
	fallbackItems := fallback["structuredContent"].(map[string]any)["results"].([]any)
	if len(fallbackItems) != 1 || fallbackItems[0].(map[string]any)["belief_id"] != shareNote.NoteID {
		t.Fatalf("expected lexical fallback hit %s, got %#v", shareNote.NoteID, fallbackItems)
	}

	// Disabling belief tier (MEM-008) refuses hybrid search fail-closed.
	embedder.err = nil
	if _, err := f.repo.SetMemoryTierEnabled(ctx, repository.MemoryTierBelief, false); err != nil {
		t.Fatal(err)
	}
	disabledRes := mustRPCResult(t, f.postMCP(t, "/mcp", tokenA, nil, `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"turing.memory.search","arguments":{"query":"deployment-concept-query","limit":5}}}`))
	if disabledRes["isError"] != true {
		t.Fatalf("expected refusal when belief tier disabled, got %v", disabledRes)
	}
}

func TestInboundMCPNewScopesOAuthDiscoveryAndZeroWidening(t *testing.T) {
	f := newTestFixture(t, func(opts *Options) {
		opts.PublicURL = "https://turing.example"
		opts.OAuthEnabled = true
	})

	// OAuth discovery metadata advertises the 3 new opt-in scopes.
	for _, path := range []string{"/.well-known/oauth-protected-resource", "/.well-known/oauth-authorization-server"} {
		rec := httptest.NewRecorder()
		f.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d", path, rec.Code)
		}
		var doc map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
			t.Fatalf("decode %s: %v", path, err)
		}
		rawScopes := doc["scopes_supported"].([]any)
		var scopes []string
		for _, item := range rawScopes {
			scopes = append(scopes, item.(string))
		}
		for _, want := range []string{
			repository.InboundMCPScopeTeamRead,
			repository.InboundMCPScopeTeamDelegate,
			repository.InboundMCPScopeMemoryTracesRead,
		} {
			if !slices.Contains(scopes, want) {
				t.Fatalf("%s missing scope %q in %v", path, want, scopes)
			}
		}
	}

	// An existing client holding all 5 legacy scopes gets zero new tools.
	_, legacyTok := f.createClient(t, "Legacy Client", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_PROPOSE,
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_SUBMIT,
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_READ,
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
	}, nil)
	listLegacy := mustRPCResult(t, f.postMCP(t, "/mcp", legacyTok, nil, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	for _, raw := range listLegacy["tools"].([]any) {
		name := raw.(map[string]any)["name"].(string)
		if name == toolTeamList || name == toolTasksDelegate || name == toolMemoryTraces {
			t.Fatalf("legacy client unexpectedly saw opt-in tool %q", name)
		}
	}
	for _, toolName := range []string{toolTeamList, toolTasksDelegate, toolMemoryTraces} {
		rec := f.postMCP(t, "/mcp", legacyTok, nil, fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":%q,"arguments":{}}}`, toolName))
		mustRPCError(t, rec, rpcErrForbidden)
	}

	// A team:delegate-only client advertises io.modelcontextprotocol/tasks in server/discover.
	_, delTok := f.createClient(t, "Delegate Only", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TEAM_DELEGATE,
	}, nil)
	disc := mustRPCResult(t, f.postMCP(t, "/mcp", delTok, modernTestHeaders("server/discover", ""), `{"jsonrpc":"2.0","id":3,"method":"server/discover"}`))
	caps := disc["capabilities"].(map[string]any)
	exts, ok := caps["extensions"].(map[string]any)
	if !ok || exts["io.modelcontextprotocol/tasks"] == nil {
		t.Fatalf("expected tasks extension capability for team:delegate client, got %#v", caps)
	}
}

func TestInboundMCPTeamListBoundsMetadataAndExcludesRestrictedProfiles(t *testing.T) {
	f := newTestFixture(t, nil)
	ctx := context.Background()

	// Seed catalog with local tools and one egressing integration tool.
	if err := f.repo.UpsertTools(ctx, []repository.DiscoveredTool{
		{ServerName: "files", ToolName: "files.read", Policy: "safe"},
		{ServerName: "memory", ToolName: "memory.search", Policy: "safe"},
		{ServerName: "integrations", ToolName: "github.list_issues", Policy: "safe"},
	}); err != nil {
		t.Fatal(err)
	}
	extAgent, err := f.repo.CreateExternalAgent(ctx, repository.ExternalAgentInput{
		DisplayName:   "Cloud GPT",
		BaseURL:       "https://api.openai.com/v1",
		CredentialRef: "OPENAI_API_KEY",
		Model:         "gpt-4o-mini",
		Provider:      "openai",
		WireProtocol:  "openai_chat_completions",
	})
	if err != nil {
		t.Fatal(err)
	}

	routes := &stubTeamRoutes{
		models:      []string{"qwen2.5:7b"},
		extCredRefs: []string{"OPENAI_API_KEY"},
		tools: map[string][]string{
			"qwen2.5:7b": {"files/files.read", "memory/memory.search"},
		},
		decisionTools: map[string][]string{
			"qwen2.5:7b":  {"files/files.read", "memory/memory.search", "integrations/github.list_issues"},
			"gpt-4o-mini": {"files/files.read"},
		},
	}

	teamSrv := setupTeamFixture(t, f, map[string]string{
		"dev": `---
name: Dev
emoji: "💻"
description: Local coding specialist.
version: 1
model: ""
tools:
  - files.read
skills: []
memory: none
requires:
  - files.read
---
SECRET_DEV_INSTRUCTIONS_NEVER_EXPOSE
`,
		"research": `---
name: Research
emoji: "🔬"
description: Local research specialist.
version: 1
model: ""
tools:
  - memory.search
  - files.read
skills: []
memory: read
requires: []
---
SECRET_RESEARCH_INSTRUCTIONS_NEVER_EXPOSE
`,
		"disabled-spec": `---
name: Disabled
emoji: "🚫"
description: Should not appear.
version: 1
model: ""
tools:
  - files.read
skills: []
memory: none
requires: []
---
SECRET_DISABLED_INSTRUCTIONS
`,
		"ungranted-spec": `---
name: Ungranted
emoji: "⏳"
description: Needs user grant.
version: 1
model: ""
tools:
  - files.read
skills: []
memory: none
requires: []
---
SECRET_UNGRANTED_INSTRUCTIONS
`,
		"remote-spec": fmt.Sprintf(`---
name: Remote
emoji: "☁️"
description: Uses remote external agent.
version: 1
external_agent: %q
tools:
  - files.read
skills: []
memory: none
requires: []
---
SECRET_REMOTE_INSTRUCTIONS
`, extAgent.AgentID),
		"egress-spec": `---
name: Egress
emoji: "🌐"
description: Uses GitHub integration.
version: 1
model: ""
tools:
  - github.list_issues
skills: []
memory: none
requires: []
---
SECRET_EGRESS_INSTRUCTIONS
`,
	}, routes)

	enableAndGrantProfile(t, teamSrv, "dev")
	enableAndGrantProfile(t, teamSrv, "research")
	enableAndGrantProfile(t, teamSrv, "remote-spec")
	enableAndGrantProfile(t, teamSrv, "egress-spec")
	// Enable ungranted-spec without granting it.
	if _, err := teamSrv.SetAgentProfileEnabled(ctx, &turingv1.SetAgentProfileEnabledRequest{
		ProfileId: "ungranted-spec",
		Enabled:   true,
	}); err != nil {
		t.Fatal(err)
	}

	_, tok := f.createClient(t, "Team Lister", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TEAM_READ,
	}, nil)

	res := mustRPCResult(t, f.postMCP(t, "/mcp", tok, nil, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"turing.team.list","arguments":{}}}`))
	if res["isError"] != false {
		t.Fatalf("turing.team.list failed: %v", res)
	}
	sc := res["structuredContent"].(map[string]any)
	if sc["team_enabled"] != true || sc["truncated"] != false {
		t.Fatalf("unexpected flags: %#v", sc)
	}
	profiles := sc["profiles"].([]any)
	if len(profiles) != 2 {
		t.Fatalf("expected exactly 2 local active profiles (dev, research), got %#v", profiles)
	}
	first := profiles[0].(map[string]any)
	second := profiles[1].(map[string]any)
	if first["profile_id"] != "dev" || first["name"] != "Dev" || first["emoji"] != "💻" ||
		first["state"] != "active" || first["memory"] != "none" {
		t.Fatalf("unexpected dev profile metadata: %#v", first)
	}
	if second["profile_id"] != "research" || second["memory"] != "read" {
		t.Fatalf("unexpected research profile metadata: %#v", second)
	}
	rawJSON := marshalCompactJSON(res)
	for _, forbidden := range []string{
		"SECRET_DEV_INSTRUCTIONS",
		"SECRET_RESEARCH_INSTRUCTIONS",
		"disabled-spec",
		"ungranted-spec",
		"remote-spec",
		"egress-spec",
		"instructions",
	} {
		if strings.Contains(rawJSON, forbidden) {
			t.Fatalf("turing.team.list leaked forbidden token %q: %s", forbidden, rawJSON)
		}
	}

	// Strict max_response_bytes truncation (1024 B budget).
	egressTrue := true
	smallResp, err := f.server.CreateInboundMcpClient(ctx, &turingv1.CreateInboundMcpClientRequest{
		Name:             "Small Budget Team Reader",
		Scopes:           []turingv1.InboundMcpScope{turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TEAM_READ},
		EgressGranted:    &egressTrue,
		MaxResponseBytes: 1024,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Limit=1 forces truncated=true even when byte budget has room.
	limRes := mustRPCResult(t, f.postMCP(t, "/mcp", smallResp.GetBearerToken(), nil, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"turing.team.list","arguments":{"limit":1}}}`))
	if len(marshalCompactJSON(limRes)) > 1024 {
		t.Fatalf("response exceeded 1024 bytes: %d", len(marshalCompactJSON(limRes)))
	}
	if limRes["structuredContent"].(map[string]any)["truncated"] != true {
		t.Fatalf("expected truncated=true for limit=1, got %#v", limRes["structuredContent"])
	}

	// Byte-budget trimming (without limit=1): two profiles with 480-char
	// descriptions exceed the 1024-byte serialized tool result cap (which
	// covers both content[].text and structuredContent), exercising description
	// trimming strictly within max_response_bytes=1024.
	longDesc := strings.Repeat("detailed-summary ", 28)
	longTeamSrv := setupTeamFixture(t, f, map[string]string{
		"alpha": fmt.Sprintf(`---
name: Alpha
emoji: "🅰️"
description: %q
version: 1
model: ""
tools:
  - files.read
skills: []
memory: none
requires: []
---
Alpha instructions.
`, longDesc),
		"beta": fmt.Sprintf(`---
name: Beta
emoji: "🅱️"
description: %q
version: 1
model: ""
tools:
  - files.read
skills: []
memory: none
requires: []
---
Beta instructions.
`, longDesc),
	}, routes)
	enableAndGrantProfile(t, longTeamSrv, "alpha")
	enableAndGrantProfile(t, longTeamSrv, "beta")
	budgetRes := mustRPCResult(t, f.postMCP(t, "/mcp", smallResp.GetBearerToken(), nil, `{"jsonrpc":"2.0","id":20,"method":"tools/call","params":{"name":"turing.team.list","arguments":{}}}`))
	if gotLen := len(marshalCompactJSON(budgetRes)); gotLen > 1024 {
		t.Fatalf("byte-budget response exceeded 1024 bytes: %d", gotLen)
	}
	budgetSC := budgetRes["structuredContent"].(map[string]any)
	if budgetSC["truncated"] != true {
		t.Fatalf("expected truncated=true under byte budget, got %#v", budgetSC)
	}
	budgetProfiles := budgetSC["profiles"].([]any)
	if len(budgetProfiles) == 0 {
		t.Fatalf("expected trimmed first profile to fit within 1024-byte budget")
	}
	if gotDesc := budgetProfiles[0].(map[string]any)["description"].(string); len(gotDesc) >= len(longDesc) {
		t.Fatalf("expected description to be trimmed under byte budget, got len=%d (orig=%d)", len(gotDesc), len(longDesc))
	}

	// Turning team off live reports team_enabled=false and empty profiles.
	longTeamSrv.ApplyDelegationSettings(false, 3, 8192)
	offRes := mustRPCResult(t, f.postMCP(t, "/mcp", tok, nil, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"turing.team.list","arguments":{}}}`))
	offSC := offRes["structuredContent"].(map[string]any)
	if offSC["team_enabled"] != false || len(offSC["profiles"].([]any)) != 0 {
		t.Fatalf("expected empty list when team disabled, got %#v", offSC)
	}
}

func TestInboundMCPTasksDelegateEnforcesLocalSpecialistZeroEscalationAndTasksHandle(t *testing.T) {
	f := newTestFixture(t, nil)
	ctx := context.Background()

	if err := f.repo.UpsertTools(ctx, []repository.DiscoveredTool{
		{ServerName: "files", ToolName: "files.read", Policy: "safe"},
		{ServerName: "memory", ToolName: "memory.search", Policy: "safe"},
		{ServerName: "memory", ToolName: "memory.read", Policy: "safe"},
		{ServerName: "memory", ToolName: "memory.remember", Policy: "safe"},
		{ServerName: "team", ToolName: "team.ask", Policy: "safe"},
		{ServerName: "integrations", ToolName: "github.list_issues", Policy: "safe"},
	}); err != nil {
		t.Fatal(err)
	}
	extAgent, err := f.repo.CreateExternalAgent(ctx, repository.ExternalAgentInput{
		DisplayName:   "Remote Ext",
		BaseURL:       "https://api.openai.com/v1",
		CredentialRef: "OPENAI_API_KEY",
		Model:         "gpt-4o-mini",
		Provider:      "openai",
		WireProtocol:  "openai_chat_completions",
	})
	if err != nil {
		t.Fatal(err)
	}

	routes := &stubTeamRoutes{
		models:      []string{"qwen2.5:7b"},
		extCredRefs: []string{"OPENAI_API_KEY"},
		tools: map[string][]string{
			"qwen2.5:7b": {"files/files.read", "memory/memory.search", "memory/memory.read", "memory/memory.remember", "team/team.ask"},
		},
		decisionTools: map[string][]string{
			"qwen2.5:7b":  {"files/files.read", "memory/memory.search", "memory/memory.read", "integrations/github.list_issues"},
			"gpt-4o-mini": {"files/files.read"},
		},
	}

	teamSrv := setupTeamFixture(t, f, map[string]string{
		"research": `---
name: Research
emoji: "🔬"
description: Local research specialist.
version: 1
model: ""
tools:
  - files.read
  - memory.search
  - memory.read
  - memory.remember
  - team.ask
skills: []
memory: propose
requires: []
max_tool_calls: 6
---
You are Research.
`,
		"strict-files": `---
name: StrictFiles
emoji: "📁"
description: Requires files.read.
version: 1
model: ""
tools:
  - files.read
skills: []
memory: none
requires:
  - files.read
---
You are StrictFiles.
`,
		"remote-spec": fmt.Sprintf(`---
name: Remote
emoji: "☁️"
description: Remote specialist.
version: 1
external_agent: %q
tools:
  - files.read
skills: []
memory: none
requires: []
---
Remote instructions.
`, extAgent.AgentID),
		"egress-spec": `---
name: Egress
emoji: "🌐"
description: Egressing specialist.
version: 1
model: ""
tools:
  - github.list_issues
skills: []
memory: none
requires: []
---
Egress instructions.
`,
		"inactive-spec": `---
name: Inactive
emoji: "🚫"
description: Disabled specialist.
version: 1
model: ""
tools:
  - files.read
skills: []
memory: none
requires: []
---
Inactive instructions.
`,
	}, routes)

	enableAndGrantProfile(t, teamSrv, "research")
	enableAndGrantProfile(t, teamSrv, "strict-files")
	enableAndGrantProfile(t, teamSrv, "remote-spec")
	enableAndGrantProfile(t, teamSrv, "egress-spec")

	sessAllowed, err := f.repo.CreateSession(ctx, "Permitted Chat")
	if err != nil {
		t.Fatal(err)
	}
	sessOther, err := f.repo.CreateSession(ctx, "Other Chat")
	if err != nil {
		t.Fatal(err)
	}

	// Client 1: team:delegate + tasks:read ONLY (NO memory:read, NO memory:propose, NO tasks:submit).
	clientDelegateOnly, tokDelegateOnly := f.createClient(t, "DelegateNoMem", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TEAM_DELEGATE,
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_READ,
	}, []string{sessAllowed.SessionID})

	// Refusals: disallowed session, nonexistent, inactive, remote, egress.
	refusalCases := []struct {
		name      string
		sessionID string
		profileID string
		wantErr   string
	}{
		{"disallowed_session", sessOther.SessionID, "research", "not permitted"},
		{"not_found", sessAllowed.SessionID, "ghost", "not found"},
		{"inactive", sessAllowed.SessionID, "inactive-spec", "not active"},
		{"remote", sessAllowed.SessionID, "remote-spec", "remote-model"},
		{"egress", sessAllowed.SessionID, "egress-spec", "egressing"},
	}
	for i, tc := range refusalCases {
		res := mustRPCResult(t, f.postMCP(t, "/mcp", tokDelegateOnly, nil, fmt.Sprintf(
			`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"name":"turing.tasks.delegate","arguments":{"session_id":%q,"profile_id":%q,"task":"Inspect project"}}}`,
			10+i, tc.sessionID, tc.profileID,
		)))
		if res["isError"] != true {
			t.Fatalf("%s: expected error refusal, got %#v", tc.name, res)
		}
		msg := res["content"].([]any)[0].(map[string]any)["text"].(string)
		if !strings.Contains(msg, tc.wantErr) {
			t.Fatalf("%s: error = %q, want substring %q", tc.name, msg, tc.wantErr)
		}
	}

	// Valid delegation with NO memory scopes strips all memory.* and team.ask tools!
	okRes := mustRPCResult(t, f.postMCP(t, "/mcp", tokDelegateOnly, nil, fmt.Sprintf(
		`{"jsonrpc":"2.0","id":20,"method":"tools/call","params":{"name":"turing.tasks.delegate","arguments":{"session_id":%q,"profile_id":"research","task":"Audit files","context":"Check README","idempotency_key":"dlg_1"}}}`,
		sessAllowed.SessionID,
	)))
	if okRes["isError"] != false {
		t.Fatalf("turing.tasks.delegate failed: %#v", okRes)
	}
	sc := okRes["structuredContent"].(map[string]any)
	runID := sc["run_id"].(string)
	if sc["profile_id"] != "research" || sc["status"] != "queued" || sc["replayed"] != false {
		t.Fatalf("unexpected delegate structured result: %#v", sc)
	}

	// Inspect persisted job payload and agent_runs row for strict security bounds.
	var payloadJSON, triggerOrigin string
	if err := f.database.QueryRowContext(ctx, `
		SELECT j.payload_json, r.trigger_origin
		FROM jobs j JOIN agent_runs r ON r.id = j.run_id
		WHERE j.run_id = ?
	`, runID).Scan(&payloadJSON, &triggerOrigin); err != nil {
		t.Fatal(err)
	}
	if triggerOrigin != repository.RunTriggerOriginExternalMCP {
		t.Fatalf("trigger_origin = %q, want %q", triggerOrigin, repository.RunTriggerOriginExternalMCP)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
		t.Fatal(err)
	}
	selectedRaw := payload["selectedTools"].([]any)
	var selected []string
	for _, item := range selectedRaw {
		selected = append(selected, item.(string))
	}
	if !slices.Equal(selected, []string{"files/files.read"}) {
		t.Fatalf("expected only [files/files.read] (memory.* and team.ask stripped), got %v", selected)
	}
	if payload["enforceSelectedTools"] != true || payload["skipAutomaticRecall"] != true {
		t.Fatalf("expected enforceSelectedTools & skipAutomaticRecall true: %#v", payload)
	}
	if int(payload["minimumTeamProtocolVersion"].(float64)) != 1 {
		t.Fatalf("expected minimumTeamProtocolVersion=1, got %v", payload["minimumTeamProtocolVersion"])
	}
	memDest := payload["memoryDestination"].(map[string]any)
	if memDest["destinationKind"] != backendegress.DestinationMCPExport || memDest["destination"] != clientDelegateOnly.GetClientId() {
		t.Fatalf("unexpected memoryDestination: %#v", memDest)
	}
	if payload["pinnedPersona"].(map[string]any)["withheld"] != true ||
		payload["pinnedProfile"].(map[string]any)["withheld"] != true {
		t.Fatalf("specialist run must withhold persona and profile")
	}

	// Idempotent replay returns same run_id with replayed=true; changed profile conflicts.
	replay := mustRPCResult(t, f.postMCP(t, "/mcp", tokDelegateOnly, nil, fmt.Sprintf(
		`{"jsonrpc":"2.0","id":21,"method":"tools/call","params":{"name":"turing.tasks.delegate","arguments":{"session_id":%q,"profile_id":"research","task":"Audit files","context":"Check README","idempotency_key":"dlg_1"}}}`,
		sessAllowed.SessionID,
	)))
	if replay["structuredContent"].(map[string]any)["run_id"] != runID || replay["structuredContent"].(map[string]any)["replayed"] != true {
		t.Fatalf("expected idempotent replay of %s, got %#v", runID, replay)
	}
	conflict := mustRPCResult(t, f.postMCP(t, "/mcp", tokDelegateOnly, nil, fmt.Sprintf(
		`{"jsonrpc":"2.0","id":22,"method":"tools/call","params":{"name":"turing.tasks.delegate","arguments":{"session_id":%q,"profile_id":"strict-files","task":"Audit files","context":"Check README","idempotency_key":"dlg_1"}}}`,
		sessAllowed.SessionID,
	)))
	if conflict["isError"] != true {
		t.Fatalf("expected idempotency conflict for changed profile, got %#v", conflict)
	}

	// Client 2 with allowed_tools=["memory/memory.search"] + memory:read + team:delegate:
	// - research gets ONLY ["memory/memory.search"] (no files.read escalation!)
	// - strict-files (requires files.read) is refused fail-closed!
	egressTrue := true
	restrictedClient, err := f.server.CreateInboundMcpClient(ctx, &turingv1.CreateInboundMcpClientRequest{
		Name: "Restricted AllowedTools",
		Scopes: []turingv1.InboundMcpScope{
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TEAM_DELEGATE,
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_READ,
			turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_READ,
		},
		AllowedSessionIds: []string{sessAllowed.SessionID},
		AllowedTools:      []string{"memory/memory.search"},
		EgressGranted:     &egressTrue,
	})
	if err != nil {
		t.Fatal(err)
	}
	reqDenied := mustRPCResult(t, f.postMCP(t, "/mcp", restrictedClient.GetBearerToken(), nil, fmt.Sprintf(
		`{"jsonrpc":"2.0","id":23,"method":"tools/call","params":{"name":"turing.tasks.delegate","arguments":{"session_id":%q,"profile_id":"strict-files","task":"Read file"}}}`,
		sessAllowed.SessionID,
	)))
	if reqDenied["isError"] != true || !strings.Contains(reqDenied["content"].([]any)[0].(map[string]any)["text"].(string), "requires tools not permitted") {
		t.Fatalf("expected required tools refusal, got %#v", reqDenied)
	}

	// Modern 2026-07-28 MCPP-008 task handle works with turing.tasks.delegate, tasks/get, and tasks/cancel!
	taskRes := mustRPCResult(t, f.postMCP(t, "/mcp", restrictedClient.GetBearerToken(), modernTestHeaders("tools/call", toolTasksDelegate), fmt.Sprintf(
		`{"jsonrpc":"2.0","id":24,"method":"tools/call","params":{"name":"turing.tasks.delegate","arguments":{"session_id":%q,"profile_id":"research","task":"Search shared notes"},"task":{"ttlMs":120000}}}`,
		sessAllowed.SessionID,
	)))
	if taskRes["resultType"] != mcpwire.ResultTypeTask || taskRes["taskId"] == "" {
		t.Fatalf("expected MCPP-008 task create response, got %#v", taskRes)
	}
	taskID := taskRes["taskId"].(string)

	// Cross-client isolation: tokDelegateOnly cannot read or cancel restrictedClient's task!
	mustRPCError(t, f.postMCP(t, "/mcp", tokDelegateOnly, modernTestHeaders("tasks/get", ""), fmt.Sprintf(`{"jsonrpc":"2.0","id":25,"method":"tasks/get","params":{"taskId":%q}}`, taskID)), rpcErrInvalidParams)

	// Owner client can read AND cancel via tasks/cancel even without tasks:submit scope!
	getRes := mustRPCResult(t, f.postMCP(t, "/mcp", restrictedClient.GetBearerToken(), modernTestHeaders("tasks/get", ""), fmt.Sprintf(`{"jsonrpc":"2.0","id":26,"method":"tasks/get","params":{"taskId":%q}}`, taskID)))
	if getRes["status"] != mcpwire.TaskStatusWorking {
		t.Fatalf("expected working task status, got %#v", getRes)
	}
	cancelRes := mustRPCResult(t, f.postMCP(t, "/mcp", restrictedClient.GetBearerToken(), modernTestHeaders("tasks/cancel", ""), fmt.Sprintf(`{"jsonrpc":"2.0","id":27,"method":"tasks/cancel","params":{"taskId":%q}}`, taskID)))
	if cancelRes["status"] != mcpwire.TaskStatusCancelled {
		t.Fatalf("expected cancelled task status, got %#v", cancelRes)
	}

	// Disabling research while runID is still queued withdraws it via CancelRevokedDelegations.
	if _, err := teamSrv.SetAgentProfileEnabled(ctx, &turingv1.SetAgentProfileEnabledRequest{
		ProfileId: "research",
		Enabled:   false,
	}); err != nil {
		t.Fatal(err)
	}
	batch, err := f.repo.CancelRevokedDelegations(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(batch.Cancelled, runID) {
		t.Fatalf("expected queued external MCP specialist run %s to be withdrawn on profile disable; got %v", runID, batch.Cancelled)
	}

	// Additional refusals: session routed to remote agent, remote MCP server in
	// client.AllowedTools, and team disabled.
	enableAndGrantProfile(t, teamSrv, "strict-files")
	sessRemote, err := f.repo.CreateSession(ctx, "Remote Routed Chat")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.SetSessionAgent(ctx, sessRemote.SessionID, extAgent.AgentID); err != nil {
		t.Fatal(err)
	}
	_, tokRemoteSess := f.createClient(t, "RemoteSessClient", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TEAM_DELEGATE,
	}, []string{sessRemote.SessionID})
	remoteSessRes := mustRPCResult(t, f.postMCP(t, "/mcp", tokRemoteSess, nil, fmt.Sprintf(
		`{"jsonrpc":"2.0","id":28,"method":"tools/call","params":{"name":"turing.tasks.delegate","arguments":{"session_id":%q,"profile_id":"strict-files","task":"Should fail"}}}`,
		sessRemote.SessionID,
	)))
	if remoteSessRes["isError"] != true || !strings.Contains(remoteSessRes["content"].([]any)[0].(map[string]any)["text"].(string), "remote agents") {
		t.Fatalf("expected remote-routed session refusal, got %#v", remoteSessRes)
	}

	if _, err := f.database.ExecContext(ctx, `
		INSERT INTO mcp_servers (id, name, transport, url, tier, enabled, created_at)
		VALUES ('srv_remote_1', 'remote_srv', 'http', 'https://mcp.example.com/mcp', 'remote_url', 1, '2026-12-31T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	remoteToolClient, err := f.server.CreateInboundMcpClient(ctx, &turingv1.CreateInboundMcpClientRequest{
		Name:              "RemoteToolAllowlistClient",
		Scopes:            []turingv1.InboundMcpScope{turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TEAM_DELEGATE},
		AllowedSessionIds: []string{sessAllowed.SessionID},
		AllowedTools:      []string{"remote_srv/remote.op"},
		EgressGranted:     &egressTrue,
	})
	if err != nil {
		t.Fatal(err)
	}
	remoteToolRes := mustRPCResult(t, f.postMCP(t, "/mcp", remoteToolClient.GetBearerToken(), nil, fmt.Sprintf(
		`{"jsonrpc":"2.0","id":29,"method":"tools/call","params":{"name":"turing.tasks.delegate","arguments":{"session_id":%q,"profile_id":"strict-files","task":"Should fail"}}}`,
		sessAllowed.SessionID,
	)))
	if remoteToolRes["isError"] != true || !strings.Contains(remoteToolRes["content"].([]any)[0].(map[string]any)["text"].(string), "remote MCP servers") {
		t.Fatalf("expected remote MCP server allowed_tools refusal, got %#v", remoteToolRes)
	}

	teamSrv.ApplyDelegationSettings(false, 3, 8192)
	teamOffRes := mustRPCResult(t, f.postMCP(t, "/mcp", tokDelegateOnly, nil, fmt.Sprintf(
		`{"jsonrpc":"2.0","id":30,"method":"tools/call","params":{"name":"turing.tasks.delegate","arguments":{"session_id":%q,"profile_id":"strict-files","task":"Should fail"}}}`,
		sessAllowed.SessionID,
	)))
	if teamOffRes["isError"] != true || !strings.Contains(teamOffRes["content"].([]any)[0].(map[string]any)["text"].(string), "disabled") {
		t.Fatalf("expected team disabled refusal, got %#v", teamOffRes)
	}
}

func TestInboundMCPMemoryProposeDelegationProvenanceSkillsAndRevocationGuards(t *testing.T) {
	f := newTestFixture(t, nil)
	ctx := context.Background()

	if err := f.repo.UpsertTools(ctx, []repository.DiscoveredTool{
		{ServerName: "files", ToolName: "files.read", Policy: "safe"},
		{ServerName: "memory", ToolName: "memory.search", Policy: "safe"},
		{ServerName: "memory", ToolName: "memory.read", Policy: "safe"},
		{ServerName: "memory", ToolName: "memory.remember", Policy: "safe"},
	}); err != nil {
		t.Fatal(err)
	}
	routes := &stubTeamRoutes{
		models: []string{"qwen2.5:7b"},
		tools: map[string][]string{
			"qwen2.5:7b": {"files/files.read", "memory/memory.search", "memory/memory.read", "memory/memory.remember"},
		},
	}

	// Set up two enabled skills under a temporary skills root so we prove
	// SkillPatterns freezes ONLY matching skills onto the specialist run.
	skillsDir := t.TempDir()
	for _, sk := range []struct {
		rel  string
		body string
	}{
		{"ops/triage", "---\nname: Triage\ndescription: Ops triage skill\n---\nFollow ops triage.\n"},
		{"personal/diary", "---\nname: Diary\ndescription: Private diary skill\n---\nSECRET_DIARY_SKILL\n"},
	} {
		dir := filepath.Join(skillsDir, filepath.FromSlash(sk.rel))
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(sk.body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	f.repo.SetSkillStore(skillfiles.New(skillsDir))
	for _, rel := range []string{"ops/triage", "personal/diary"} {
		if _, err := f.repo.SetSkillEnabled(ctx, rel, true); err != nil {
			t.Fatalf("SetSkillEnabled(%s): %v", rel, err)
		}
	}

	teamSrv := setupTeamFixture(t, f, map[string]string{
		"proposer": `---
name: Proposer
emoji: "📝"
description: Proposes inbox notes without needing memory:read.
version: 1
model: ""
tools:
  - memory.search
  - memory.remember
skills:
  - ops/*
memory: propose
requires:
  - memory.remember
---
You are Proposer.
`,
	}, routes)
	granted := enableAndGrantProfile(t, teamSrv, "proposer")

	sess, err := f.repo.CreateSession(ctx, "Propose Delegation Session")
	if err != nil {
		t.Fatal(err)
	}

	// Client holds team:delegate + memory:propose ONLY (NO memory:read!).
	client, tok := f.createClient(t, "External Propose Host", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TEAM_DELEGATE,
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_PROPOSE,
	}, []string{sess.SessionID})

	res := mustRPCResult(t, f.postMCP(t, "/mcp", tok, nil, fmt.Sprintf(
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"turing.tasks.delegate","arguments":{"session_id":%q,"profile_id":"proposer","task":"Propose a note"}}}`,
		sess.SessionID,
	)))
	if res["isError"] != false {
		t.Fatalf("expected memory:propose-only delegation to succeed, got %#v", res)
	}
	runID := res["structuredContent"].(map[string]any)["run_id"].(string)

	// Verify frozen job payload: ONLY memory/memory.remember, belief tier NOT disabled,
	// and ONLY matching skill ops/triage (never personal/diary!).
	var payloadJSON string
	if err := f.database.QueryRowContext(ctx, `SELECT payload_json FROM jobs WHERE run_id = ?`, runID).Scan(&payloadJSON); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(payloadJSON, "SECRET_DIARY_SKILL") || !strings.Contains(payloadJSON, "ops/triage") {
		t.Fatalf("skill filtering failed: payload=%s", payloadJSON)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
		t.Fatal(err)
	}
	selectedRaw := payload["selectedTools"].([]any)
	if len(selectedRaw) != 1 || selectedRaw[0].(string) != "memory/memory.remember" {
		t.Fatalf("expected selectedTools=[memory/memory.remember], got %#v", selectedRaw)
	}
	if mp, ok := payload["memoryPolicy"].(map[string]any); ok && mp["belief"] == false {
		t.Fatalf("belief tier must stay enabled when memory.remember survived filtering: %#v", mp)
	}

	// Claim the run (verifying DelegationProfileID/Revision populated on claim for
	// dispatch-time withdrawal!) and call memory.remember via memorysvc.Server.
	job, err := f.repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker-1", 4, time.Minute, nil, nil)
	if err != nil || job.RunID != runID {
		t.Fatalf("ClaimNextCompatibleJobWithLimit = (%+v, %v), want %s", job, err, runID)
	}
	if job.DelegationProfileID != "proposer" || job.DelegationProfileRevision != granted.GetRevision() {
		t.Fatalf("claimed external MCP specialist job missing DelegationProfileID/Revision: %+v", job)
	}

	memSrv := newTestMemoryServer(f)
	argsStruct, err := structpb.NewStruct(map[string]any{
		"title": "External Proposal",
		"body":  "Proposed from external MCP delegated specialist",
		"kind":  "belief",
	})
	if err != nil {
		t.Fatal(err)
	}
	remResp, err := memSrv.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId:    job.RunID,
		ToolName: "memory.remember",
		Args:     argsStruct,
	})
	if err != nil {
		t.Fatalf("CallMemoryTool(memory.remember) failed: %v", err)
	}
	candID := remResp.GetResult().AsMap()["candidate_id"].(string)
	var gotOrigin string
	if err := f.database.QueryRowContext(ctx, `SELECT origin FROM memory_candidates WHERE id = ?`, candID).Scan(&gotOrigin); err != nil {
		t.Fatal(err)
	}
	if gotOrigin != repository.MemoryCandidateOriginExternalMCP {
		t.Fatalf("delegated memory.remember origin = %q, want %q", gotOrigin, repository.MemoryCandidateOriginExternalMCP)
	}
	inboxFiles, err := os.ReadDir(filepath.Join(f.vault.Root(), "inbox"))
	if err != nil || len(inboxFiles) == 0 {
		t.Fatalf("expected inbox file in vault: err=%v count=%d", err, len(inboxFiles))
	}
	inboxRaw, err := os.ReadFile(filepath.Join(f.vault.Root(), "inbox", inboxFiles[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(inboxRaw), client.GetClientId()) || !strings.Contains(string(inboxRaw), "External Propose Host") {
		t.Fatalf("inbox file missing external MCP client provenance:\n%s", string(inboxRaw))
	}

	// Stripping memory:propose scope mid-run causes memory.remember to fail closed!
	if _, err := f.server.UpdateInboundMcpClientScopes(ctx, &turingv1.UpdateInboundMcpClientScopesRequest{
		ClientId:          client.GetClientId(),
		Scopes:            []turingv1.InboundMcpScope{turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TEAM_DELEGATE},
		AllowedSessionIds: []string{sess.SessionID},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := memSrv.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId:    job.RunID,
		ToolName: "memory.remember",
		Args:     argsStruct,
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("expected PermissionDenied after stripping memory:propose scope, got %v", err)
	}

	// Verify withdrawal at dispatch (CancelUnsentRevokedDelegation) for a fresh
	// claimed external MCP specialist run!
	sess2, err := f.repo.CreateSession(ctx, "Dispatch Withdraw Session")
	if err != nil {
		t.Fatal(err)
	}
	_, tok2 := f.createClient(t, "Dispatch Withdraw Host", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TEAM_DELEGATE,
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_PROPOSE,
	}, []string{sess2.SessionID})
	res2 := mustRPCResult(t, f.postMCP(t, "/mcp", tok2, nil, fmt.Sprintf(
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"turing.tasks.delegate","arguments":{"session_id":%q,"profile_id":"proposer","task":"Queued task"}}}`,
		sess2.SessionID,
	)))
	run2ID := res2["structuredContent"].(map[string]any)["run_id"].(string)
	job2, err := f.repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker-1", 4, time.Minute, nil, nil)
	if err != nil || job2.RunID != run2ID {
		t.Fatalf("ClaimNextCompatibleJobWithLimit(2) = (%+v, %v)", job2, err)
	}
	if _, err := f.repo.CancelUnsentRevokedDelegation(ctx, repository.Assignment{
		JobID: job2.JobID, RunID: job2.RunID, WorkerID: "worker-1", AttemptID: job2.AssignmentAttemptID,
	}); err != nil {
		t.Fatalf("CancelUnsentRevokedDelegation on external MCP specialist failed: %v", err)
	}

	// Verify EnqueueUserMessage re-checks grant inside tx (fails if revoked) and
	// refuses team name collision!
	if _, err := teamSrv.SetAgentProfileEnabled(ctx, &turingv1.SetAgentProfileEnabledRequest{
		ProfileId: "proposer",
		Enabled:   false,
	}); err != nil {
		t.Fatal(err)
	}
	_, err = f.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID:      sess2.SessionID,
		Content:        "Revoked enqueue",
		ContentType:    "text",
		AgentID:        "general_assistant",
		ModelProvider:  backendegress.LocalProvider,
		Model:          "qwen2.5:7b",
		ExecutionModel: "qwen2.5:7b",
		AgentProfile: &repository.AgentProfileSnapshot{
			ProfileID: "proposer",
			Revision:  granted.GetRevision(),
		},
		TriggerOrigin: repository.RunTriggerOriginExternalMCP,
	})
	if !errors.Is(err, repository.ErrDelegationProfileChanged) {
		t.Fatalf("expected ErrDelegationProfileChanged on revoked profile enqueue, got %v", err)
	}

	// Re-enable proposer and simulate a team name collision -> refused at enqueue!
	enableAndGrantProfile(t, teamSrv, "proposer")
	if _, err := f.database.ExecContext(ctx, `
		INSERT INTO mcp_servers (id, name, transport, url, tier, enabled, created_at)
		VALUES ('srv_team_collision', 'team', 'http', 'http://127.0.0.1:9999/mcp', 'local_container', 1, '2026-12-31T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	_, err = f.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID:      sess2.SessionID,
		Content:        "Collision enqueue",
		ContentType:    "text",
		AgentID:        "general_assistant",
		ModelProvider:  backendegress.LocalProvider,
		Model:          "qwen2.5:7b",
		ExecutionModel: "qwen2.5:7b",
		AgentProfile: &repository.AgentProfileSnapshot{
			ProfileID: "proposer",
			Revision:  granted.GetRevision(),
		},
		TriggerOrigin: repository.RunTriggerOriginExternalMCP,
	})
	if !errors.Is(err, repository.ErrTeamNameCollision) {
		t.Fatalf("expected ErrTeamNameCollision on enqueue, got %v", err)
	}

	// Verify an internal specialist continuation (continues_run_id IS NOT NULL,
	// trigger_origin = 'delegation', with agentProfile in payload) is NEVER
	// cancelled by CancelRevokedDelegations or populated with DelegationProfileID!
	if _, err := f.database.ExecContext(ctx, `DELETE FROM mcp_servers WHERE id = 'srv_team_collision'`); err != nil {
		t.Fatal(err)
	}
	if _, err := f.database.ExecContext(ctx, `
		INSERT INTO sessions (id, kind, parent_session_id, title, title_origin, created_at, updated_at)
		VALUES ('sess_dlg_cont', 'delegation', ?, 'Proposer', 'explicit', '2026-12-31T00:00:00Z', '2026-12-31T00:00:00Z')
	`, sess.SessionID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.database.ExecContext(ctx, `
		INSERT INTO messages (id, session_id, role, content, content_type, sequence, created_at)
		VALUES ('msg_dlg_u1', 'sess_dlg_cont', 'user', 'brief', 'delegation_brief', 1, '2026-12-31T00:00:00Z'),
		       ('msg_dlg_a1', 'sess_dlg_cont', 'assistant', 'done', 'text', 2, '2026-12-31T00:00:01Z'),
		       ('msg_dlg_u2', 'sess_dlg_cont', 'system', 'peer result', 'delegation_results', 3, '2026-12-31T00:00:02Z'),
		       ('msg_dlg_a2', 'sess_dlg_cont', 'assistant', '', 'text', 4, '2026-12-31T00:00:03Z')
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := f.database.ExecContext(ctx, `
		INSERT INTO agent_runs (id, session_id, user_message_id, assistant_message_id, agent_id, trace_id, status, model_provider, model_name, created_at, state_version, state_updated_at, outcome_reason, assistant_content_sha256, queued_since_ns, trigger_origin, continues_run_id)
		VALUES ('run_dlg_parent', 'sess_dlg_cont', 'msg_dlg_u1', 'msg_dlg_a1', 'general_assistant', 'tr_1', 'completed', 'ollama', 'qwen2.5:7b', '2026-12-31T00:00:00.000000000Z', 1, '2026-12-31T00:00:01.000000000Z', 'none', 'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855', 1000, 'delegation', NULL),
		       ('run_dlg_cont', 'sess_dlg_cont', 'msg_dlg_u2', 'msg_dlg_a2', 'general_assistant', 'tr_2', 'queued', 'ollama', 'qwen2.5:7b', '2026-12-31T00:00:02.000000000Z', 1, '2026-12-31T00:00:02.000000000Z', 'none', 'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855', 2000, 'delegation', 'run_dlg_parent')
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := f.database.ExecContext(ctx, `
		UPDATE messages SET run_id = 'run_dlg_parent' WHERE id = 'msg_dlg_a1';
		UPDATE messages SET run_id = 'run_dlg_cont' WHERE id = 'msg_dlg_a2';
	`); err != nil {
		t.Fatal(err)
	}
	contPayload, err := json.Marshal(map[string]any{
		"userText":                   "peer result",
		"agentProfile":               map[string]any{"profileId": "proposer", "revision": granted.GetRevision()},
		"enforceSelectedTools":       true,
		"skipAutomaticRecall":        true,
		"minimumTeamProtocolVersion": 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.database.ExecContext(ctx, `
		INSERT INTO jobs (id, run_id, agent_id, status, payload_json, created_at, created_at_ns, unattended)
		VALUES ('job_dlg_cont', 'run_dlg_cont', 'general_assistant', 'pending', ?, '2026-12-31T00:00:02Z', 2000, 0)
	`, string(contPayload)); err != nil {
		t.Fatal(err)
	}
	// Disable proposer: continuation MUST NOT be revoked!
	if _, err := teamSrv.SetAgentProfileEnabled(ctx, &turingv1.SetAgentProfileEnabledRequest{
		ProfileId: "proposer",
		Enabled:   false,
	}); err != nil {
		t.Fatal(err)
	}
	contBatch, err := f.repo.CancelRevokedDelegations(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(contBatch.Cancelled, "run_dlg_cont") {
		t.Fatalf("specialist continuation run_dlg_cont must NOT be cancelled by CancelRevokedDelegations: %v", contBatch.Cancelled)
	}
	claimedCont, err := f.repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker-1", 4, time.Minute, nil, nil)
	if err != nil || claimedCont.RunID != "run_dlg_cont" {
		t.Fatalf("ClaimNextCompatibleJobWithLimit(continuation) = (%+v, %v)", claimedCont, err)
	}
	if claimedCont.DelegationProfileID != "" {
		t.Fatalf("specialist continuation must NOT populate DelegationProfileID (would withdraw at dispatch), got %q", claimedCont.DelegationProfileID)
	}
}

func TestInboundMCPMemoryTracesStrictClientSessionIsolationAndSuppressedRedaction(t *testing.T) {
	f := newTestFixture(t, nil)
	ctx := context.Background()

	sessShared, err := f.repo.CreateSession(ctx, "Shared Session")
	if err != nil {
		t.Fatal(err)
	}
	sessBOnly, err := f.repo.CreateSession(ctx, "B Only Session")
	if err != nil {
		t.Fatal(err)
	}

	clientA, tokA := f.createClient(t, "Trace Client A", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_SUBMIT,
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_TRACES_READ,
	}, []string{sessShared.SessionID})
	_, tokB := f.createClient(t, "Trace Client B", []turingv1.InboundMcpScope{
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_TASKS_SUBMIT,
		turingv1.InboundMcpScope_INBOUND_MCP_SCOPE_MEMORY_TRACES_READ,
	}, []string{sessShared.SessionID, sessBOnly.SessionID})

	// 1. Desktop user chat turn in sessShared with a retrieved local_only trace.
	desktopRun, err := f.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID:      sessShared.SessionID,
		Content:        "Desktop user secret turn",
		ContentType:    "text",
		AgentID:        "general_assistant",
		ModelProvider:  backendegress.LocalProvider,
		Model:          "qwen2.5:7b",
		ExecutionModel: "qwen2.5:7b",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.RecordMemoryTrace(ctx, repository.MemoryTraceInput{
		SessionID:       sessShared.SessionID,
		RunID:           desktopRun.RunID,
		EventKind:       repository.MemoryTraceEventRetrieved,
		SourceKind:      repository.MemoryTraceSourceLexical,
		Reason:          repository.MemoryTraceReasonMemorySearch,
		ScoreBucket:     repository.MemoryTraceScoreHigh,
		Rank:            1,
		NoteID:          "mem_desktop_private_999",
		TargetTier:      repository.MemoryTraceTierBelief,
		Sensitivity:     backendegress.SensitivityLocalOnly,
		DestinationKind: backendegress.DestinationLocal,
	}); err != nil {
		t.Fatal(err)
	}

	// 2. Client A submits a run in sessShared; attach:
	//   - a retrieved shareable belief trace (MUST be visible)
	//   - suppressed belief traces for sensitivity_local_only, sensitivity_remote_ok,
	//     withdrawn, and superseded (MUST ALL be excluded from SQL so counts
	//     and truncated flags cannot probe private beliefs!)
	//   - a run-level policy suppressed trace (profile/turn_control_off — already
	//     emitted at enqueue, safe to expose without note_id)
	subA := mustRPCResult(t, f.postMCP(t, "/mcp", tokA, nil, fmt.Sprintf(
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"turing.tasks.submit","arguments":{"session_id":%q,"prompt":"Client A turn"}}}`,
		sessShared.SessionID,
	)))
	runA := subA["structuredContent"].(map[string]any)["run_id"].(string)
	if err := f.repo.RecordMemoryTracesBatch(ctx, []repository.MemoryTraceInput{
		{
			SessionID:       sessShared.SessionID,
			RunID:           runA,
			EventKind:       repository.MemoryTraceEventRetrieved,
			SourceKind:      repository.MemoryTraceSourceSemantic,
			Reason:          repository.MemoryTraceReasonMemorySearch,
			ScoreBucket:     repository.MemoryTraceScoreHigh,
			Rank:            1,
			NoteID:          "mem_shareable_visible_1",
			TargetTier:      repository.MemoryTraceTierBelief,
			Sensitivity:     backendegress.SensitivityAgentShareable,
			DestinationKind: backendegress.DestinationMCPExport,
		},
		{
			SessionID:       sessShared.SessionID,
			RunID:           runA,
			EventKind:       repository.MemoryTraceEventSuppressed,
			SourceKind:      repository.MemoryTraceSourceVault,
			Reason:          repository.MemoryTraceReasonSensitivityLocalOnly,
			NoteID:          "mem_secret_local_only_id_must_not_leak",
			TargetTier:      repository.MemoryTraceTierBelief,
			Sensitivity:     backendegress.SensitivityLocalOnly,
			DestinationKind: backendegress.DestinationMCPExport,
		},
		{
			SessionID:       sessShared.SessionID,
			RunID:           runA,
			EventKind:       repository.MemoryTraceEventSuppressed,
			SourceKind:      repository.MemoryTraceSourceVault,
			Reason:          repository.MemoryTraceReasonSensitivityRemoteOK,
			NoteID:          "mem_secret_remote_ok_id_must_not_leak",
			TargetTier:      repository.MemoryTraceTierBelief,
			Sensitivity:     backendegress.SensitivityRemoteOK,
			DestinationKind: backendegress.DestinationMCPExport,
		},
		{
			SessionID:       sessShared.SessionID,
			RunID:           runA,
			EventKind:       repository.MemoryTraceEventSuppressed,
			SourceKind:      repository.MemoryTraceSourceVault,
			Reason:          repository.MemoryTraceReasonWithdrawn,
			NoteID:          "mem_secret_withdrawn_id_must_not_leak",
			TargetTier:      repository.MemoryTraceTierBelief,
			Sensitivity:     backendegress.SensitivityLocalOnly,
			DestinationKind: backendegress.DestinationMCPExport,
		},
		{
			SessionID:       sessShared.SessionID,
			RunID:           runA,
			EventKind:       repository.MemoryTraceEventSuppressed,
			SourceKind:      repository.MemoryTraceSourceVault,
			Reason:          repository.MemoryTraceReasonSuperseded,
			NoteID:          "mem_secret_superseded_id_must_not_leak",
			TargetTier:      repository.MemoryTraceTierBelief,
			Sensitivity:     backendegress.SensitivityLocalOnly,
			DestinationKind: backendegress.DestinationMCPExport,
		},
	}); err != nil {
		t.Fatal(err)
	}

	// 3. Client B submits runs in sessShared AND sessBOnly.
	subBShared := mustRPCResult(t, f.postMCP(t, "/mcp", tokB, nil, fmt.Sprintf(
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"turing.tasks.submit","arguments":{"session_id":%q,"prompt":"Client B shared turn"}}}`,
		sessShared.SessionID,
	)))
	runBShared := subBShared["structuredContent"].(map[string]any)["run_id"].(string)
	subBOnly := mustRPCResult(t, f.postMCP(t, "/mcp", tokB, nil, fmt.Sprintf(
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"turing.tasks.submit","arguments":{"session_id":%q,"prompt":"Client B private turn"}}}`,
		sessBOnly.SessionID,
	)))
	runBOnly := subBOnly["structuredContent"].(map[string]any)["run_id"].(string)
	if err := f.repo.RecordMemoryTracesBatch(ctx, []repository.MemoryTraceInput{
		{
			SessionID:       sessShared.SessionID,
			RunID:           runBShared,
			EventKind:       repository.MemoryTraceEventRetrieved,
			SourceKind:      repository.MemoryTraceSourceLexical,
			Reason:          repository.MemoryTraceReasonMemorySearch,
			ScoreBucket:     repository.MemoryTraceScoreMedium,
			Rank:            1,
			NoteID:          "mem_client_b_shared_note",
			TargetTier:      repository.MemoryTraceTierBelief,
			Sensitivity:     backendegress.SensitivityAgentShareable,
			DestinationKind: backendegress.DestinationMCPExport,
		},
		{
			SessionID:       sessBOnly.SessionID,
			RunID:           runBOnly,
			EventKind:       repository.MemoryTraceEventRetrieved,
			SourceKind:      repository.MemoryTraceSourceLexical,
			Reason:          repository.MemoryTraceReasonMemorySearch,
			ScoreBucket:     repository.MemoryTraceScoreHigh,
			Rank:            1,
			NoteID:          "mem_client_b_only_note",
			TargetTier:      repository.MemoryTraceTierBelief,
			Sensitivity:     backendegress.SensitivityAgentShareable,
			DestinationKind: backendegress.DestinationMCPExport,
		},
	}); err != nil {
		t.Fatal(err)
	}

	// Client A queries turing.memory.traces:
	tracesA := mustRPCResult(t, f.postMCP(t, "/mcp", tokA, nil, `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"turing.memory.traces","arguments":{"limit":50}}}`))
	if tracesA["isError"] != false {
		t.Fatalf("turing.memory.traces failed: %#v", tracesA)
	}
	listA := tracesA["structuredContent"].(map[string]any)["traces"].([]any)
	if len(listA) == 0 {
		t.Fatalf("expected non-empty traces for clientA (%s)", clientA.GetClientId())
	}
	sawRetrieved := false
	sawPolicySuppressed := false
	for _, raw := range listA {
		item := raw.(map[string]any)
		if item["run_id"] != runA {
			t.Fatalf("clientA saw trace from foreign run %q (want only %q): %#v", item["run_id"], runA, item)
		}
		if item["session_id"] != sessShared.SessionID {
			t.Fatalf("clientA saw trace from foreign session %q", item["session_id"])
		}
		if item["event_kind"] == repository.MemoryTraceEventRetrieved && item["note_id"] == "mem_shareable_visible_1" {
			sawRetrieved = true
		}
		if item["event_kind"] == repository.MemoryTraceEventSuppressed {
			if item["target_tier"] == repository.MemoryTraceTierBelief {
				t.Fatalf("suppressed belief trace must never be returned (private belief existence oracle): %#v", item)
			}
			if _, hasNoteID := item["note_id"]; hasNoteID {
				t.Fatalf("suppressed policy trace must omit note_id: %#v", item)
			}
			sawPolicySuppressed = true
		}
	}
	if !sawRetrieved || !sawPolicySuppressed {
		t.Fatalf("expected retrieved and non-belief policy suppressed traces for clientA; sawRetrieved=%v sawPolicySuppressed=%v", sawRetrieved, sawPolicySuppressed)
	}
	rawA := marshalCompactJSON(tracesA)
	for _, secret := range []string{
		"mem_secret_local_only_id_must_not_leak",
		"mem_secret_remote_ok_id_must_not_leak",
		"mem_secret_withdrawn_id_must_not_leak",
		"mem_secret_superseded_id_must_not_leak",
		repository.MemoryTraceReasonSensitivityLocalOnly,
		repository.MemoryTraceReasonSensitivityRemoteOK,
		repository.MemoryTraceReasonWithdrawn,
		repository.MemoryTraceReasonSuperseded,
		"mem_desktop_private_999",
		"mem_client_b_shared_note",
		"mem_client_b_only_note",
		desktopRun.RunID,
		runBShared,
		runBOnly,
	} {
		if strings.Contains(rawA, secret) {
			t.Fatalf("clientA traces leaked forbidden token %q", secret)
		}
	}

	// event_kind filtering: retrieved returns ONLY retrieved; suppressed returns
	// ONLY non-belief policy suppressions; unmatchable vault kinds like promoted
	// are rejected with invalid_params (-32602).
	onlyRetrieved := mustRPCResult(t, f.postMCP(t, "/mcp", tokA, nil, `{"jsonrpc":"2.0","id":40,"method":"tools/call","params":{"name":"turing.memory.traces","arguments":{"event_kind":"retrieved"}}}`))
	for _, raw := range onlyRetrieved["structuredContent"].(map[string]any)["traces"].([]any) {
		if raw.(map[string]any)["event_kind"] != repository.MemoryTraceEventRetrieved {
			t.Fatalf("expected only retrieved traces, got %#v", raw)
		}
	}
	onlySuppressed := mustRPCResult(t, f.postMCP(t, "/mcp", tokA, nil, `{"jsonrpc":"2.0","id":41,"method":"tools/call","params":{"name":"turing.memory.traces","arguments":{"event_kind":"suppressed"}}}`))
	for _, raw := range onlySuppressed["structuredContent"].(map[string]any)["traces"].([]any) {
		item := raw.(map[string]any)
		if item["event_kind"] != repository.MemoryTraceEventSuppressed || item["target_tier"] == repository.MemoryTraceTierBelief {
			t.Fatalf("expected only non-belief policy suppressed traces, got %#v", item)
		}
	}
	mustRPCError(t, f.postMCP(t, "/mcp", tokA, nil, `{"jsonrpc":"2.0","id":42,"method":"tools/call","params":{"name":"turing.memory.traces","arguments":{"event_kind":"promoted"}}}`), rpcErrInvalidParams)

	// Filtering by another client's run_id returns empty (no existence oracle).
	probeB := mustRPCResult(t, f.postMCP(t, "/mcp", tokA, nil, fmt.Sprintf(
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"turing.memory.traces","arguments":{"run_id":%q}}}`,
		runBShared,
	)))
	if len(probeB["structuredContent"].(map[string]any)["traces"].([]any)) != 0 {
		t.Fatalf("expected empty traces when probing clientB run_id, got %#v", probeB)
	}

	// Filtering by disallowed session returns refusal.
	badSess := mustRPCResult(t, f.postMCP(t, "/mcp", tokA, nil, fmt.Sprintf(
		`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"turing.memory.traces","arguments":{"session_id":%q}}}`,
		sessBOnly.SessionID,
	)))
	if badSess["isError"] != true {
		t.Fatalf("expected refusal for disallowed session_id, got %#v", badSess)
	}

	// Strict max_response_bytes budget enforcement.
	egressTrue := true
	if _, err := f.server.UpdateInboundMcpClientEgressPolicy(ctx, &turingv1.UpdateInboundMcpClientEgressPolicyRequest{
		ClientId:         clientA.GetClientId(),
		EgressGranted:    egressTrue,
		MaxResponseBytes: 1024,
	}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 15; i++ {
		if _, err := f.repo.RecordMemoryTrace(ctx, repository.MemoryTraceInput{
			SessionID:       sessShared.SessionID,
			RunID:           runA,
			EventKind:       repository.MemoryTraceEventRetrieved,
			SourceKind:      repository.MemoryTraceSourceLexical,
			Reason:          repository.MemoryTraceReasonMemorySearch,
			ScoreBucket:     repository.MemoryTraceScoreHigh,
			Rank:            i + 1,
			NoteID:          fmt.Sprintf("mem_budget_note_%02d", i),
			TargetTier:      repository.MemoryTraceTierBelief,
			Sensitivity:     backendegress.SensitivityAgentShareable,
			DestinationKind: backendegress.DestinationMCPExport,
		}); err != nil {
			t.Fatal(err)
		}
	}
	capped := mustRPCResult(t, f.postMCP(t, "/mcp", tokA, nil, `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"turing.memory.traces","arguments":{"limit":50}}}`))
	if len(marshalCompactJSON(capped)) > 1024 {
		t.Fatalf("turing.memory.traces exceeded 1024 byte budget: %d", len(marshalCompactJSON(capped)))
	}
	if capped["structuredContent"].(map[string]any)["truncated"] != true {
		t.Fatalf("expected truncated=true under 1024 byte cap, got %#v", capped["structuredContent"])
	}
}
