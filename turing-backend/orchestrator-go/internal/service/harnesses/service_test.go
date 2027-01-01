package harnesses_test

import (
	"context"
	"path/filepath"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	auditsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/audit"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/harnesses"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeProfileSource struct {
	profiles []repository.AdvertisedHarnessProfile
}

func (f fakeProfileSource) AdvertisedHarnessProfiles() []repository.AdvertisedHarnessProfile {
	return f.profiles
}

func (f fakeProfileSource) HarnessProfileAvailable(profileID, vendor, transport, governanceMode string, requiresMCPBridge bool) bool {
	for _, p := range f.profiles {
		if p.ProfileID == profileID && p.Vendor == vendor && p.Transport == transport {
			if governanceMode == backendegress.HarnessGovernanceTuringMCPOnly && !p.SupportsTuringMCPOnly {
				return false
			}
			if requiresMCPBridge && !p.SupportsMCPBridge {
				return false
			}
			return true
		}
	}
	return false
}

func newTestHarnessRepo(t *testing.T) *repository.Repository {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "turing.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.ApplyMigrations(context.Background(), database); err != nil {
		t.Fatal(err)
	}
	return repository.New(database)
}

func TestAgentHarnessServiceFeatureFlagAvailabilityAndAudit(t *testing.T) {
	ctx := context.Background()
	repo := newTestHarnessRepo(t)
	sess, err := repo.CreateSession(ctx, "Harness Service Test")
	if err != nil {
		t.Fatal(err)
	}

	profiles := fakeProfileSource{profiles: []repository.AdvertisedHarnessProfile{{
		ProfileID:             "claude-local",
		Vendor:                backendegress.HarnessVendorClaude,
		Transport:             backendegress.HarnessTransportCLIExec,
		DisplayName:           "Claude Code",
		DefaultModel:          "claude-sonnet-4-5",
		SupportsTuringMCPOnly: true,
		SupportsMCPBridge:     true,
	}, {
		ProfileID:             "claude-no-bridge",
		Vendor:                backendegress.HarnessVendorClaude,
		Transport:             backendegress.HarnessTransportCLIExec,
		DisplayName:           "Claude No Bridge",
		DefaultModel:          "claude-sonnet-4-5",
		SupportsTuringMCPOnly: true,
		SupportsMCPBridge:     false,
	}}}

	// 1) Feature disabled: List works cleanly (feature_enabled=false, profile_available=false),
	// SetSessionAgentHarness refuses fail-closed with FailedPrecondition.
	disabledSvc := harnesses.New(repo, profiles, false)
	created, err := disabledSvc.CreateAgentHarness(ctx, &turingv1.CreateAgentHarnessRequest{
		DisplayName:            "Claude Code",
		Vendor:                 turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_CLAUDE,
		Transport:              turingv1.AgentHarnessTransport_AGENT_HARNESS_TRANSPORT_CLI_EXEC,
		ProfileId:              "claude-local",
		GovernanceMode:         turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY,
		TuringMcpBridgeEnabled: true,
		EphemeralSessionMode:   true,
		Enabled:                true,
	})
	if err != nil {
		t.Fatalf("CreateAgentHarness: %v", err)
	}
	if created.GetProfileAvailable() {
		t.Fatal("expected profile_available=false when feature is disabled")
	}

	listResp, err := disabledSvc.ListAgentHarnesses(ctx, &turingv1.ListAgentHarnessesRequest{})
	if err != nil || listResp.GetFeatureEnabled() || len(listResp.GetHarnesses()) != 1 {
		t.Fatalf("ListAgentHarnesses(disabled) = (%+v, %v)", listResp, err)
	}
	if _, err := disabledSvc.SetSessionAgentHarness(ctx, &turingv1.SetSessionAgentHarnessRequest{
		SessionId: sess.SessionID,
		HarnessId: created.GetHarnessId(),
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("SetSessionAgentHarness(disabled) code = %v, want FailedPrecondition", status.Code(err))
	}

	// 2) Feature enabled: profile_available=true, ListAvailableHarnessProfiles exposes advertised profiles
	// including supports_mcp_bridge, and Set/Get/ClearSessionAgentHarness succeed cleanly.
	enabledSvc := harnesses.New(repo, profiles, true)
	availResp, err := enabledSvc.ListAvailableHarnessProfiles(ctx, &turingv1.ListAvailableHarnessProfilesRequest{})
	if err != nil || !availResp.GetFeatureEnabled() || len(availResp.GetProfiles()) != 2 ||
		availResp.GetProfiles()[0].GetProfileId() != "claude-local" || !availResp.GetProfiles()[0].GetSupportsMcpBridge() ||
		availResp.GetProfiles()[1].GetProfileId() != "claude-no-bridge" || availResp.GetProfiles()[1].GetSupportsMcpBridge() {
		t.Fatalf("ListAvailableHarnessProfiles = (%+v, %v)", availResp, err)
	}
	// A harness requiring MCP bridge against a profile without SupportsMCPBridge reports profile_available=false.
	noBridgeNeedBridge, err := enabledSvc.CreateAgentHarness(ctx, &turingv1.CreateAgentHarnessRequest{
		DisplayName:            "Claude Missing Bridge",
		Vendor:                 turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_CLAUDE,
		Transport:              turingv1.AgentHarnessTransport_AGENT_HARNESS_TRANSPORT_CLI_EXEC,
		ProfileId:              "claude-no-bridge",
		GovernanceMode:         turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY,
		TuringMcpBridgeEnabled: true,
		EphemeralSessionMode:   true,
		Enabled:                true,
	})
	if err != nil {
		t.Fatalf("CreateAgentHarness(no-bridge): %v", err)
	}
	if noBridgeNeedBridge.GetProfileAvailable() {
		t.Fatal("expected profile_available=false when harness requires MCP bridge and worker does not support it")
	}
	noBridgeNoNeed, err := enabledSvc.CreateAgentHarness(ctx, &turingv1.CreateAgentHarnessRequest{
		DisplayName:            "Claude Direct No Bridge",
		Vendor:                 turingv1.AgentHarnessVendor_AGENT_HARNESS_VENDOR_CLAUDE,
		Transport:              turingv1.AgentHarnessTransport_AGENT_HARNESS_TRANSPORT_CLI_EXEC,
		ProfileId:              "claude-no-bridge",
		GovernanceMode:         turingv1.AgentHarnessGovernanceMode_AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY,
		TuringMcpBridgeEnabled: false,
		EphemeralSessionMode:   true,
		Enabled:                true,
	})
	if err != nil {
		t.Fatalf("CreateAgentHarness(no-bridge-disabled): %v", err)
	}
	if !noBridgeNoNeed.GetProfileAvailable() {
		t.Fatal("expected profile_available=true when harness does not require MCP bridge")
	}
	setResp, err := enabledSvc.SetSessionAgentHarness(ctx, &turingv1.SetSessionAgentHarnessRequest{
		SessionId: sess.SessionID,
		HarnessId: created.GetHarnessId(),
	})
	if err != nil || setResp.GetHarness().GetHarnessId() != created.GetHarnessId() || !setResp.GetHarness().GetProfileAvailable() {
		t.Fatalf("SetSessionAgentHarness = (%+v, %v)", setResp, err)
	}
	getResp, err := enabledSvc.GetSessionAgentHarness(ctx, &turingv1.GetSessionAgentHarnessRequest{SessionId: sess.SessionID})
	if err != nil || getResp.GetHarness().GetHarnessId() != created.GetHarnessId() {
		t.Fatalf("GetSessionAgentHarness = (%+v, %v)", getResp, err)
	}
	clearResp, err := enabledSvc.ClearSessionAgentHarness(ctx, &turingv1.ClearSessionAgentHarnessRequest{SessionId: sess.SessionID})
	if err != nil || clearResp.GetHarness() != nil {
		t.Fatalf("ClearSessionAgentHarness = (%+v, %v)", clearResp, err)
	}

	// 3) Audit entries are projected through AuditService cleanly with content-free fields.
	auditServer := auditsvc.New(repo)
	auditResp, err := auditServer.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{
		Order: turingv1.AuditOrder_AUDIT_ORDER_ASCENDING,
	})
	if err != nil {
		t.Fatalf("ListAuditEntries: %v", err)
	}
	seenActions := map[string]*turingv1.AuditPayload{}
	for _, entry := range auditResp.GetEntries() {
		seenActions[entry.GetAction()] = entry.GetPayload()
	}
	for _, action := range []string{"agent_harness.created", "session.agent_harness.set", "session.agent_harness.cleared"} {
		payload, ok := seenActions[action]
		if !ok {
			t.Fatalf("missing audit action %q in %v", action, seenActions)
		}
		if payload.GetState() != turingv1.AuditPayloadState_AUDIT_PAYLOAD_STATE_PRESENT {
			t.Fatalf("audit %q payload state = %v, want PRESENT", action, payload.GetState())
		}
	}
	if got := seenActions["session.agent_harness.set"]; got.GetProvider() != "claude" || got.GetServerName() != "claude-local" || got.GetStatus() != "turing_mcp_only" {
		t.Fatalf("session.agent_harness.set projected payload = %+v", got)
	}
}
