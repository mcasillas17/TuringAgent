package team

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/secretbox"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/audit"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/integrations"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/teamfiles"
)

type inboxFakeRoutes struct {
	model         string
	decisionTools []string
}

func (f *inboxFakeRoutes) ProviderCapabilities() map[turingv1.ModelProvider][]*turingv1.ModelCapability {
	return map[turingv1.ModelProvider][]*turingv1.ModelCapability{
		turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA: {{
			Provider:         turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			Model:            f.model,
			MaxContextTokens: 32768,
		}},
	}
}

func (f *inboxFakeRoutes) ValidateRouting(_ context.Context, route repository.RoutingRequirements) error {
	if route.Model != "" && route.Model != f.model {
		return os.ErrNotExist
	}
	return nil
}

func (f *inboxFakeRoutes) EgressToolNames(route repository.RoutingRequirements) []string {
	if route.RemoteEgressDecision {
		return append([]string(nil), f.decisionTools...)
	}
	return nil
}

func (*inboxFakeRoutes) RouteMaxToolCalls(repository.RoutingRequirements) int      { return 10 }
func (*inboxFakeRoutes) RouteMaxToolIterations(repository.RoutingRequirements) int { return 8 }
func (*inboxFakeRoutes) DispatchPending(context.Context) error                     { return nil }
func (*inboxFakeRoutes) RefreshPendingRoutingState(context.Context, string) error  { return nil }

func TestSeededInboxSpecialistResolvesActiveWithGmailConsentToolsAfterConnectingGoogleWorkspace(t *testing.T) {
	ctx := context.Background()
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	repo := repository.New(database)

	// Load the real shipped Inbox specialist template from scripts/team-templates/inbox/AGENT.md!
	templateBytes, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "scripts", "team-templates", "inbox", "AGENT.md"))
	if err != nil {
		t.Fatalf("read seeded inbox AGENT.md: %v", err)
	}
	teamRoot := t.TempDir()
	inboxDir := filepath.Join(teamRoot, "inbox")
	if err := os.MkdirAll(inboxDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(inboxDir, "AGENT.md"), templateBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	repo.SetTeamStore(teamfiles.New(teamRoot))

	sealer, err := secretbox.New(make([]byte, secretbox.KeySize))
	if err != nil {
		t.Fatal(err)
	}
	integrationSrv := integrations.New(repo, sealer, audit.New(repo))

	routes := &inboxFakeRoutes{model: "qwen2.5:7b"}
	teamSrv := New(repo, routes, "qwen2.5:7b", true)

	// 1. Before connecting Google Workspace, Inbox has no gmail.* tools -> UNAVAILABLE once enabled & granted.
	initial, err := teamSrv.ListAgentProfiles(ctx, &turingv1.ListAgentProfilesRequest{})
	if err != nil || len(initial.GetProfiles()) != 1 {
		t.Fatalf("initial profiles = %+v, err=%v", initial, err)
	}
	rev := initial.GetProfiles()[0].GetRevision()
	if _, err := teamSrv.SetAgentProfileEnabled(ctx, &turingv1.SetAgentProfileEnabledRequest{ProfileId: "inbox", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	beforeConnect, err := teamSrv.GrantAgentProfile(ctx, &turingv1.GrantAgentProfileRequest{ProfileId: "inbox", Revision: rev})
	if err != nil {
		t.Fatal(err)
	}
	if beforeConnect.GetState() != turingv1.AgentProfileState_AGENT_PROFILE_STATE_UNAVAILABLE {
		t.Fatalf("Inbox state before Gmail connection = %v, want UNAVAILABLE", beforeConnect.GetState())
	}

	// 2. Connect a Google Workspace account -> ListIntegrationTools now advertises gmail.* tools!
	if _, err := integrationSrv.ConnectAccount(ctx, &turingv1.ConnectAccountRequest{
		Provider:            turingv1.IntegrationProvider_INTEGRATION_PROVIDER_GOOGLE_WORKSPACE,
		DisplayName:         "Work Gmail",
		AccountLabel:        "owner@example.com",
		Credential:          "ya29.synthetic-gmail-access-token",
		ConsentAcknowledged: true,
	}); err != nil {
		t.Fatalf("ConnectAccount google_workspace: %v", err)
	}
	listed, err := integrationSrv.ListIntegrationTools(ctx, &turingv1.ListIntegrationToolsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	var discovered []repository.DiscoveredTool
	var qualified []string
	for _, tool := range listed.GetTools() {
		discovered = append(discovered, repository.DiscoveredTool{
			ServerName: "integrations",
			ToolName:   tool.GetToolName(),
			SchemaJSON: `{}`,
			Policy:     "approval_required",
		})
		qualified = append(qualified, "integrations/"+tool.GetToolName())
	}
	if err := repo.UpsertTools(ctx, discovered); err != nil {
		t.Fatal(err)
	}
	routes.decisionTools = qualified

	// 3. Re-resolve Inbox specialist -> MUST now be ACTIVE with all gmail.* in consent_tools!
	afterConnect, err := teamSrv.ListAgentProfiles(ctx, &turingv1.ListAgentProfilesRequest{})
	if err != nil || len(afterConnect.GetProfiles()) != 1 {
		t.Fatalf("afterConnect = %+v, err=%v", afterConnect, err)
	}
	inbox := afterConnect.GetProfiles()[0]
	if inbox.GetState() != turingv1.AgentProfileState_AGENT_PROFILE_STATE_ACTIVE {
		t.Fatalf("Inbox state after Gmail connection = %v (unavailable=%v), want ACTIVE", inbox.GetState(), inbox.GetUnavailableReasons())
	}
	wantConsent := []string{
		"integrations/gmail.create_draft",
		"integrations/gmail.get_message",
		"integrations/gmail.list_messages",
	}
	if !slices.Equal(inbox.GetConsentTools(), wantConsent) {
		t.Fatalf("Inbox consent_tools = %v, want %v", inbox.GetConsentTools(), wantConsent)
	}
}
