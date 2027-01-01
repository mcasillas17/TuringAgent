package team

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/secretbox"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/audit"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/integrations"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/teamfiles"
	"google.golang.org/protobuf/types/known/structpb"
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

func setupSeededInboxHarness(t *testing.T) (*repository.Repository, *integrations.Server, *Server, *inboxFakeRoutes) {
	t.Helper()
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

	// Load the real shipped Inbox specialist template from scripts/team-templates/inbox/AGENT.md.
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
	teamSrv.SetMaxDelegationsPerRun(3)
	teamSrv.SetEgressSigningSecret("test-inbox-egress-signing-secret")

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
		t.Fatalf("Inbox state before any connector = %v, want UNAVAILABLE", beforeConnect.GetState())
	}
	joinedReasons := strings.Join(beforeConnect.GetUnavailableReasons(), "; ")
	for _, wantAlt := range []string{"gmail.*", "imap.*", "m365.*", "gcal.*", "caldav.*", "slack.*"} {
		if !strings.Contains(joinedReasons, wantAlt) {
			t.Fatalf("Inbox unavailable reasons %q missing alternative %q", joinedReasons, wantAlt)
		}
	}
	return repo, integrationSrv, teamSrv, routes
}

func syncIntegrationToolsToRepo(t *testing.T, repo *repository.Repository, integrationSrv *integrations.Server, routes *inboxFakeRoutes) {
	t.Helper()
	ctx := context.Background()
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
	if err := repo.UpsertTools(ctx, append(discovered, repository.DiscoveredTool{
		ServerName: "team",
		ToolName:   "team.delegate",
		SchemaJSON: `{}`,
		Policy:     "safe",
	})); err != nil {
		t.Fatal(err)
	}
	routes.decisionTools = qualified
}

func TestSeededInboxSpecialistResolvesActiveWithGmailConsentToolsAfterConnectingGoogleWorkspace(t *testing.T) {
	ctx := context.Background()
	repo, integrationSrv, teamSrv, routes := setupSeededInboxHarness(t)

	// Connect a Google Workspace account -> ListIntegrationTools advertises gmail.* and gcal.* (and gdrive.*, which Inbox does not declare).
	if _, err := integrationSrv.ConnectAccount(ctx, &turingv1.ConnectAccountRequest{
		Provider:            turingv1.IntegrationProvider_INTEGRATION_PROVIDER_GOOGLE_WORKSPACE,
		DisplayName:         "Work Gmail",
		AccountLabel:        "owner@example.com",
		Credential:          "ya29.synthetic-gmail-access-token",
		ConsentAcknowledged: true,
	}); err != nil {
		t.Fatalf("ConnectAccount google_workspace: %v", err)
	}
	syncIntegrationToolsToRepo(t, repo, integrationSrv, routes)

	afterConnect, err := teamSrv.ListAgentProfiles(ctx, &turingv1.ListAgentProfilesRequest{})
	if err != nil || len(afterConnect.GetProfiles()) != 1 {
		t.Fatalf("afterConnect = %+v, err=%v", afterConnect, err)
	}
	inbox := afterConnect.GetProfiles()[0]
	if inbox.GetState() != turingv1.AgentProfileState_AGENT_PROFILE_STATE_ACTIVE {
		t.Fatalf("Inbox state after Google Workspace connection = %v (unavailable=%v), want ACTIVE", inbox.GetState(), inbox.GetUnavailableReasons())
	}
	wantConsent := []string{
		"integrations/gcal.create_event",
		"integrations/gcal.get_event",
		"integrations/gcal.list_calendars",
		"integrations/gcal.list_events",
		"integrations/gmail.create_draft",
		"integrations/gmail.get_message",
		"integrations/gmail.list_messages",
	}
	if !slices.Equal(inbox.GetConsentTools(), wantConsent) {
		t.Fatalf("Inbox consent_tools = %v, want %v", inbox.GetConsentTools(), wantConsent)
	}
}

func TestSeededInboxSpecialistActivatesForAnySingleConnectedProviderWithoutRequiringGmail(t *testing.T) {
	cases := []struct {
		name        string
		connect     *turingv1.ConnectAccountRequest
		wantConsent []string
	}{
		{
			name: "gmail_scoped_only",
			connect: &turingv1.ConnectAccountRequest{
				Provider:            turingv1.IntegrationProvider_INTEGRATION_PROVIDER_GOOGLE_WORKSPACE,
				DisplayName:         "Gmail Only",
				AccountLabel:        "owner@example.com",
				Credential:          `{"client_id":"cid-1","client_secret":"sec-1","refresh_token":"rt-1","scopes":["https://www.googleapis.com/auth/gmail.readonly","https://www.googleapis.com/auth/gmail.compose"]}`,
				ConsentAcknowledged: true,
			},
			wantConsent: []string{
				"integrations/gmail.create_draft",
				"integrations/gmail.get_message",
				"integrations/gmail.list_messages",
			},
		},
		{
			name: "imap_only",
			connect: &turingv1.ConnectAccountRequest{
				Provider:            turingv1.IntegrationProvider_INTEGRATION_PROVIDER_IMAP,
				DisplayName:         "Fastmail IMAP",
				AccountLabel:        "owner@fastmail.example",
				Endpoint:            "imap.fastmail.example",
				Credential:          "app-password-synthetic",
				ConsentAcknowledged: true,
			},
			wantConsent: []string{
				"integrations/imap.get_message",
				"integrations/imap.list_messages",
			},
		},
		{
			name: "microsoft_365_only",
			connect: &turingv1.ConnectAccountRequest{
				Provider:            turingv1.IntegrationProvider_INTEGRATION_PROVIDER_MICROSOFT_365,
				DisplayName:         "Work Outlook",
				AccountLabel:        "owner@contoso.example",
				Credential:          `{"client_id":"cid-m365","tenant_id":"common","refresh_token":"rt-m365","scopes":["Mail.Read","Mail.ReadWrite","Calendars.Read"]}`,
				ConsentAcknowledged: true,
			},
			wantConsent: []string{
				"integrations/m365.create_draft",
				"integrations/m365.get_event",
				"integrations/m365.get_message",
				"integrations/m365.list_events",
				"integrations/m365.list_messages",
			},
		},
		{
			name: "caldav_only",
			connect: &turingv1.ConnectAccountRequest{
				Provider:            turingv1.IntegrationProvider_INTEGRATION_PROVIDER_CALDAV,
				DisplayName:         "Personal CalDAV",
				AccountLabel:        "owner@caldav.example",
				Endpoint:            "https://caldav.example",
				Credential:          "caldav-app-pass",
				ConsentAcknowledged: true,
			},
			wantConsent: []string{
				"integrations/caldav.create_event",
				"integrations/caldav.delete_event",
				"integrations/caldav.get_event",
				"integrations/caldav.list_calendars",
				"integrations/caldav.list_events",
				"integrations/caldav.update_event",
			},
		},
		{
			name: "slack_only",
			connect: &turingv1.ConnectAccountRequest{
				Provider:            turingv1.IntegrationProvider_INTEGRATION_PROVIDER_SLACK,
				DisplayName:         "Team Slack",
				AccountLabel:        "acme",
				Credential:          "xoxp-synthetic-slack-token",
				ConsentAcknowledged: true,
			},
			wantConsent: []string{
				"integrations/slack.list_channels",
				"integrations/slack.post_message",
				"integrations/slack.read_thread",
				"integrations/slack.search_messages",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			repo, integrationSrv, teamSrv, routes := setupSeededInboxHarness(t)

			if _, err := integrationSrv.ConnectAccount(ctx, tc.connect); err != nil {
				t.Fatalf("ConnectAccount(%s): %v", tc.name, err)
			}
			syncIntegrationToolsToRepo(t, repo, integrationSrv, routes)

			afterConnect, err := teamSrv.ListAgentProfiles(ctx, &turingv1.ListAgentProfilesRequest{})
			if err != nil || len(afterConnect.GetProfiles()) != 1 {
				t.Fatalf("afterConnect = %+v, err=%v", afterConnect, err)
			}
			inbox := afterConnect.GetProfiles()[0]
			if inbox.GetState() != turingv1.AgentProfileState_AGENT_PROFILE_STATE_ACTIVE {
				t.Fatalf("Inbox state for %s = %v (unavailable=%v), want ACTIVE", tc.name, inbox.GetState(), inbox.GetUnavailableReasons())
			}
			if !slices.Equal(inbox.GetConsentTools(), tc.wantConsent) {
				t.Fatalf("Inbox consent_tools for %s = %v, want %v", tc.name, inbox.GetConsentTools(), tc.wantConsent)
			}
			if len(inbox.GetResolvedTools()) != 0 {
				t.Fatalf("Inbox local resolved_tools for %s = %v, want empty", tc.name, inbox.GetResolvedTools())
			}

			// Verify child delegation for this provider enters waiting_consent with
			// egressRequired=true (because the any-of requires rule is met only by
			// consent tools), PrepareDelegationEgress + DecideDelegationEgress grant
			// succeeds, and declining cancels rather than running tool-less.
			session, err := repo.CreateSession(ctx, "Inbox "+tc.name)
			if err != nil {
				t.Fatal(err)
			}
			roster, err := teamSrv.Roster(ctx)
			if err != nil {
				t.Fatalf("Roster: %v", err)
			}
			if len(roster) != 1 || roster[0].ProfileID != "inbox" {
				t.Fatalf("Roster(%s) = %+v, want [inbox]", tc.name, roster)
			}
			enqueued, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
				SessionID: session.SessionID, Content: "Check my inbox", AgentID: "general_assistant",
				ModelProvider: "ollama", Model: "qwen2.5:7b", TeamRoster: roster,
			})
			if err != nil {
				t.Fatal(err)
			}
			claimed, err := repo.ClaimNextCompatibleJobWithLimit(ctx, "general_assistant", "worker-inbox-"+tc.name, 0, time.Hour,
				&repository.WorkerRoutingCapabilities{
					Models:            []repository.RoutingModelCapability{{Provider: "ollama", Model: "qwen2.5:7b", MaxContextTokens: 8192}},
					MaxConcurrentRuns: 1, TeamProtocolVersion: 1,
				}, func(repository.RoutingRequirements) bool { return true })
			if err != nil || claimed.RunID != enqueued.RunID {
				t.Fatalf("ClaimNextCompatibleJobWithLimit = %+v, %v", claimed, err)
			}

			delegateArgs, err := structpb.NewStruct(map[string]any{
				"agent": "inbox",
				"task":  "Summarize unread messages",
			})
			if err != nil {
				t.Fatal(err)
			}
			// 1) Delegate and grant child egress consent -> queued with provider tools.
			callResp, err := teamSrv.CallTeamTool(ctx, &turingv1.CallTeamToolRequest{
				RunId:               enqueued.RunID,
				AssignmentAttemptId: claimed.AssignmentAttemptID,
				ToolCallId:          "tc_grant_" + tc.name,
				ToolName:            "team.delegate",
				Args:                delegateArgs,
			})
			if err != nil {
				t.Fatalf("CallTeamTool(grant %s): %v", tc.name, err)
			}
			grantDelegationID := callResp.GetResult().GetFields()["delegation_id"].GetStringValue()
			waiting, err := teamSrv.GetDelegation(ctx, &turingv1.GetDelegationRequest{DelegationId: grantDelegationID})
			if err != nil {
				t.Fatalf("GetDelegation(%s): %v", tc.name, err)
			}
			if waiting.GetState() != "waiting_consent" || !waiting.GetEgressRequired() || !slices.Equal(waiting.GetEgressTools(), tc.wantConsent) {
				t.Fatalf("waiting delegation(%s) = state:%s egressReq:%v tools:%v", tc.name, waiting.GetState(), waiting.GetEgressRequired(), waiting.GetEgressTools())
			}
			prep, err := teamSrv.PrepareDelegationEgress(ctx, &turingv1.PrepareDelegationEgressRequest{DelegationId: grantDelegationID})
			if err != nil {
				t.Fatalf("PrepareDelegationEgress(%s): %v", tc.name, err)
			}
			if len(prep.GetDisclosure().GetIntegrationEndpoints()) == 0 {
				t.Fatalf("PrepareDelegationEgress(%s) disclosed no integration endpoints", tc.name)
			}
			granted, err := teamSrv.DecideDelegationEgress(ctx, &turingv1.DecideDelegationEgressRequest{
				DelegationId: grantDelegationID,
				Consent: &turingv1.RemoteEgressConsent{
					Challenge:                  prep.GetDisclosure().GetChallenge(),
					Acknowledged:               true,
					AcknowledgedDataCategories: prep.GetDisclosure().GetDataCategories(),
				},
			})
			if err != nil {
				t.Fatalf("DecideDelegationEgress(grant %s): %v", tc.name, err)
			}
			if granted.GetState() != "queued" || granted.GetEgressConsent() != "granted" {
				t.Fatalf("granted delegation(%s) = state:%s consent:%s, want queued/granted", tc.name, granted.GetState(), granted.GetEgressConsent())
			}

			// 2) Delegate again and decline child egress consent -> cancelled as egress_consent_declined.
			declineResp, err := teamSrv.CallTeamTool(ctx, &turingv1.CallTeamToolRequest{
				RunId:               enqueued.RunID,
				AssignmentAttemptId: claimed.AssignmentAttemptID,
				ToolCallId:          "tc_decline_" + tc.name,
				ToolName:            "team.delegate",
				Args:                delegateArgs,
			})
			if err != nil {
				t.Fatalf("CallTeamTool(decline %s): %v", tc.name, err)
			}
			declineDelegationID := declineResp.GetResult().GetFields()["delegation_id"].GetStringValue()
			declined, err := teamSrv.DecideDelegationEgress(ctx, &turingv1.DecideDelegationEgressRequest{
				DelegationId: declineDelegationID,
			})
			if err != nil {
				t.Fatalf("DecideDelegationEgress(decline %s): %v", tc.name, err)
			}
			if declined.GetState() != "cancelled" || declined.GetErrorCode() != "egress_consent_declined" {
				t.Fatalf("declined delegation(%s) = state:%s error:%s, want cancelled/egress_consent_declined", tc.name, declined.GetState(), declined.GetErrorCode())
			}
		})
	}
}
