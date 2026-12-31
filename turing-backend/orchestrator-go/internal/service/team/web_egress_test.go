package team

import (
	"context"
	"slices"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	websvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/web"
	"google.golang.org/grpc/codes"
)

func TestResearchRemainsActiveWithoutWebAndUsesChildEgressConsentWhenAvailable(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)

	// Research declares optional web.* (not in requires).
	researchWithWeb := strings.Replace(researchFrontmatter, "system.time]", "system.time, web.*]", 1)
	h.write(t, "research", researchWithWeb)
	h.activate(t, "research")

	// 1. With no web tools advertised, Research is still ACTIVE locally with empty ConsentTools.
	profile := h.profile(t, "research")
	wantState(t, profile, turingv1.AgentProfileState_AGENT_PROFILE_STATE_ACTIVE)
	if len(profile.GetConsentTools()) != 0 {
		t.Fatalf("without web tools, ConsentTools = %v, want empty", profile.GetConsentTools())
	}

	// 2. When web.fetch and web.search are registered on the decision-capable worker,
	// Research lists them in ConsentTools and Continuation excludes them.
	if err := h.repo.UpsertTools(ctx, []repository.DiscoveredTool{
		{ServerName: "files", ToolName: "files.read", SchemaJSON: `{}`, Policy: "safe"},
		{ServerName: "files", ToolName: "files.write", SchemaJSON: `{}`, Policy: "approval_required"},
		{ServerName: "memory", ToolName: "memory.read", SchemaJSON: `{}`, Policy: "safe"},
		{ServerName: "memory", ToolName: "memory.search", SchemaJSON: `{}`, Policy: "safe"},
		{ServerName: "skills", ToolName: "skills_list", SchemaJSON: `{}`, Policy: "safe"},
		{ServerName: "skills", ToolName: "skill_view", SchemaJSON: `{}`, Policy: "safe"},
		{ServerName: "system", ToolName: "system.time", SchemaJSON: `{}`, Policy: "safe"},
		{ServerName: "team", ToolName: "team.delegate", SchemaJSON: `{}`, Policy: "safe"},
		{ServerName: "web", ToolName: "web.fetch", SchemaJSON: `{}`, Policy: "approval_required"},
		{ServerName: "web", ToolName: "web.search", SchemaJSON: `{}`, Policy: "approval_required"},
	}); err != nil {
		t.Fatal(err)
	}
	h.routes.tools[defaultModel] = append(slices.Clone(builtinTools), "web/web.fetch", "web/web.search")

	profile = h.profile(t, "research")
	wantState(t, profile, turingv1.AgentProfileState_AGENT_PROFILE_STATE_ACTIVE)
	wantConsent := []string{"web/web.fetch", "web/web.search"}
	if !slices.Equal(profile.GetConsentTools(), wantConsent) {
		t.Fatalf("ConsentTools = %v, want %v", profile.GetConsentTools(), wantConsent)
	}
	cont, err := h.server.Continuation(ctx, childRoute(defaultModel))
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range cont.Tools {
		if strings.HasPrefix(tool, "web/") {
			t.Fatalf("Continuation must never inherit egressing web tool %q: %v", tool, cont.Tools)
		}
	}

	// 3. Delegate a task to Research and verify child egress consent binds WebDestinations.
	provider, err := websvc.NewSearchProvider(websvc.ProviderBrave, "", "test-brave-secret")
	if err != nil {
		t.Fatal(err)
	}
	webSrv := websvc.New(h.repo, websvc.Options{
		Enabled:        true,
		SearchProvider: provider,
		AllowedDomains: []string{"docs.go.dev"},
	})
	h.server.SetEgressSigningSecret(testEgressSecret)
	h.server.SetWebEgressResolver(webSrv.WebDestinationsForTools)

	d := h.delegatingRunAs(t, "safe", researchWithWeb)
	resp, err := h.delegate(d, "call_web_1", "", researchTask)
	if err != nil {
		t.Fatalf("delegate: %v", err)
	}
	dlgID := resp.GetResult().AsMap()["delegation_id"].(string)

	got, err := h.server.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: dlgID})
	if err != nil {
		t.Fatal(err)
	}
	if got.GetState() != repository.DelegationWaitingConsent || got.GetEgressRequired() ||
		!slices.Equal(got.GetEgressTools(), wantConsent) {
		t.Fatalf("delegation = %+v, want waiting_consent with optional web tools", got)
	}

	disclosure := h.prepare(t, dlgID)
	if len(disclosure.GetWebDestinations()) != 2 {
		t.Fatalf("disclosure web destinations = %+v, want 2", disclosure.GetWebDestinations())
	}

	// Drift in web domain policy between PrepareDelegationEgress and DecideDelegationEgress fails closed.
	driftedWeb := websvc.New(h.repo, websvc.Options{
		Enabled:        true,
		SearchProvider: provider,
		AllowedDomains: []string{"other.example"},
	})
	h.server.SetWebEgressResolver(driftedWeb.WebDestinationsForTools)
	_, err = h.decide(dlgID, allow(disclosure))
	wantCode(t, err, codes.FailedPrecondition)

	// Restoring policy lets DecideDelegationEgress succeed and bind RunAllowsWeb on the child run.
	h.server.SetWebEgressResolver(webSrv.WebDestinationsForTools)
	decided, err := h.decide(dlgID, allow(disclosure))
	if err != nil {
		t.Fatalf("DecideDelegationEgress: %v", err)
	}
	if decided.GetEgressConsent() != "granted" || decided.GetState() != "queued" {
		t.Fatalf("after grant: delegation = %+v", decided)
	}
	if allowed, err := h.repo.RunAllowsWeb(ctx, decided.GetChildRunId(), backendegress.WebDestinationKindFetch, "", websvc.ToolFetch, []string{"docs.go.dev"}, nil); err != nil || !allowed {
		t.Fatalf("child RunAllowsWeb(fetch) = %v, %v; want true", allowed, err)
	}
	if allowed, err := h.repo.RunAllowsWeb(ctx, decided.GetChildRunId(), backendegress.WebDestinationKindSearch, websvc.DefaultBraveEndpoint, websvc.ToolSearch, nil, nil); err != nil || !allowed {
		t.Fatalf("child RunAllowsWeb(search) = %v, %v; want true", allowed, err)
	}

	// 4. Declining optional web.* lets a second delegated task run locally without web tools.
	resp2, err := h.delegate(d, "call_web_2", "", researchTask)
	if err != nil {
		t.Fatal(err)
	}
	dlgID2 := resp2.GetResult().AsMap()["delegation_id"].(string)
	declined, err := h.decide(dlgID2, nil)
	if err != nil {
		t.Fatalf("decline optional web consent: %v", err)
	}
	if declined.GetEgressConsent() != "declined" || declined.GetState() != "queued" {
		t.Fatalf("declined optional task = %+v, want declined and queued locally", declined)
	}
}
