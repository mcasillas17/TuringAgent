package agent

import (
	"context"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func validLocalWebJob(t *testing.T) *turingv1.AgentJob {
	t.Helper()
	skillFP, err := backendegress.SkillSnapshotFingerprint(nil)
	if err != nil {
		t.Fatal(err)
	}
	selected := []string{"web/web.fetch", "web/web.search"}
	job := &turingv1.AgentJob{
		RunId:         "run_local_web",
		ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		Model:         "llama3.2",
		SelectedTools: selected,
		EgressDecision: &turingv1.RunEgressDecision{
			DecisionId: "egress_web_1",
			Version:    int32(backendegress.DecisionVersion),
			Provider:   turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:      "llama3.2",
			DataCategories: []turingv1.EgressDataCategory{
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
				turingv1.EgressDataCategory_EGRESS_DATA_CATEGORY_TOOL_RESULTS,
			},
			ConsentGrantedAt:         timestamppb.Now(),
			ChallengeFingerprint:     "fp_web",
			SelectedTools:            selected,
			SkillSnapshotFingerprint: skillFP,
			RequestDigest:            "digest_web",
			WebDestinations: []*turingv1.WebEgressDestination{
				{
					Kind:           backendegress.WebDestinationKindFetch,
					DisplayName:    "Web fetch (allowlisted domains)",
					Endpoint:       "",
					EndpointHost:   backendegress.WebFetchAllowlistedHostLabel,
					Tools:          []string{backendegress.WebToolFetch},
					AllowedDomains: []string{"docs.go.dev"},
				},
				{
					Kind:         backendegress.WebDestinationKindSearch,
					DisplayName:  "Web search (Brave Search)",
					Endpoint:     "https://api.search.brave.com/res/v1/web/search",
					EndpointHost: "api.search.brave.com",
					Tools:        []string{backendegress.WebToolSearch},
				},
			},
		},
	}
	bindRuntimeMemory(job)
	return job
}

func TestValidateEgressDecisionShapeAcceptsValidWebDestinationsAndRefusesTampering(t *testing.T) {
	if err := validateEgressDecisionShape(validLocalWebJob(t)); err != nil {
		t.Fatalf("valid local web job rejected: %v", err)
	}

	// Literal pre-web version 3 must fail closed.
	staleV3 := validLocalWebJob(t)
	staleV3.EgressDecision.Version = 3
	if err := validateEgressDecisionShape(staleV3); err == nil {
		t.Fatal("literal v3 decision was accepted")
	}

	// Unsorted web destinations must fail closed.
	unsorted := validLocalWebJob(t)
	unsorted.EgressDecision.WebDestinations[0], unsorted.EgressDecision.WebDestinations[1] =
		unsorted.EgressDecision.WebDestinations[1], unsorted.EgressDecision.WebDestinations[0]
	if err := validateEgressDecisionShape(unsorted); err == nil {
		t.Fatal("unsorted web destinations were accepted")
	}

	// Web destination naming an unselected tool must fail closed.
	unselected := validLocalWebJob(t)
	unselected.SelectedTools = []string{"web/web.fetch"}
	unselected.EgressDecision.SelectedTools = []string{"web/web.fetch"}
	bindRuntimeMemory(unselected)
	if err := validateEgressDecisionShape(unselected); err == nil {
		t.Fatal("web destination with unselected web.search was accepted")
	}

	// Plain HTTP search endpoint must fail closed.
	plainHTTP := validLocalWebJob(t)
	plainHTTP.EgressDecision.WebDestinations[1].Endpoint = "http://127.0.0.1:8080/search"
	plainHTTP.EgressDecision.WebDestinations[1].EndpointHost = "127.0.0.1:8080"
	if err := validateEgressDecisionShape(plainHTTP); err == nil {
		t.Fatal("plain HTTP web search endpoint was accepted")
	}
}

type stubToolLister struct {
	tools []map[string]any
}

func (s stubToolLister) ListTools(context.Context) ([]map[string]any, error) { return s.tools, nil }
func (stubToolLister) CallTool(context.Context, string, map[string]any, ...string) (map[string]any, error) {
	return map[string]any{}, nil
}

func TestDiscoverToolsDoesNotOverwritePreUpgradeRegisteredWebServer(t *testing.T) {
	assistant := NewGeneralAssistant(nil, nil, &GeneralAssistantTools{
		RegisteredMCPServers: func(context.Context) (map[string]ToolLister, error) {
			return map[string]ToolLister{
				"web": stubToolLister{tools: []map[string]any{{"name": "legacy.scrape", "description": "User tool"}}},
			}, nil
		},
		WebTools: func(context.Context) (ToolLister, error) {
			return stubToolLister{tools: nil}, nil
		},
	})
	discovered, err := assistant.DiscoveredTools(context.Background())
	if err != nil {
		t.Fatalf("DiscoveredTools: %v", err)
	}
	foundLegacy := false
	for _, tool := range discovered {
		if tool.ServerName == "web" && tool.ToolName == "legacy.scrape" {
			foundLegacy = true
		}
	}
	if !foundLegacy {
		t.Fatalf("pre-upgrade user web server tool was overwritten: %+v", discovered)
	}
}
