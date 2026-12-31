package app

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	devicesvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/devices"
)

func TestAppRegistersDeviceServicePublicOnlyAndAcceptsDeviceAuditActor(t *testing.T) {
	app := newTestApp(t)
	if _, ok := app.PublicServer.GetServiceInfo()["turing.v1.DeviceService"]; !ok {
		t.Fatal("public server missing turing.v1.DeviceService")
	}
	if _, ok := app.InternalServer.GetServiceInfo()["turing.v1.DeviceService"]; ok {
		t.Fatal("internal server must not register turing.v1.DeviceService")
	}
	// ApproveInboundMcpOAuthRequest mutates client scopes, allowed sessions,
	// egress grant, and tool policy — an approvals-only device must not be
	// able to invoke it.
	if allowed, ok := devicesvc.MethodAllowedScopes(turingv1.InboundMcpService_ApproveInboundMcpOAuthRequest_FullMethodName); !ok ||
		devicesvc.HasAnyScope([]string{"approvals"}, allowed) || !devicesvc.HasAnyScope([]string{"workspace"}, allowed) {
		t.Fatalf("ApproveInboundMcpOAuthRequest scopes = %v (ok=%v); want workspace only", allowed, ok)
	}
	if err := app.AuditService.Record(context.Background(), "", "device", "dev_probe", "schema.probe", "dev_probe", nil); err != nil {
		t.Fatalf("actor_type 'device' rejected by audit_logs schema: %v", err)
	}
}

// Every method registered on PublicServer must be explicitly classified for
// paired device authorization — either self-authenticated cryptographically,
// mapped to an explicit DeviceScope, or an explicitly listed internal-only
// method that the public facet itself refuses. Any new public RPC added
// without updating devices/scopes.go fails here immediately.
func TestEveryPublicRPCMethodIsClassifiedForDeviceScopes(t *testing.T) {
	app := newTestApp(t)
	selfAuthed := devicesvc.UnauthenticatedMethods()
	internalOnlyOnSplitFacets := map[string]struct{}{
		turingv1.ApprovalService_GetApprovalForRuntime_FullMethodName:       {},
		turingv1.ApprovalService_ConsumeApproval_FullMethodName:             {},
		turingv1.ApprovalService_FinalizeSandboxArtifact_FullMethodName:     {},
		turingv1.ApprovalService_CheckSessionCapability_FullMethodName:      {},
		turingv1.IntegrationService_ListIntegrationTools_FullMethodName:     {},
		turingv1.IntegrationService_CallIntegrationTool_FullMethodName:      {},
		turingv1.WebhookService_ListWebhookTools_FullMethodName:             {},
		turingv1.WebhookService_CallWebhookTool_FullMethodName:              {},
		turingv1.XToolService_ListXTools_FullMethodName:                     {},
		turingv1.XToolService_CallXTool_FullMethodName:                      {},
		turingv1.McpRegistryService_CallRegisteredMcpTool_FullMethodName:    {},
		turingv1.MemoryService_ListMemoryTools_FullMethodName:               {},
		turingv1.MemoryService_CallMemoryTool_FullMethodName:                {},
		turingv1.MemoryService_RecordMemoryTraces_FullMethodName:            {},
		turingv1.MemoryService_RecordToolEvidence_FullMethodName:            {},
		turingv1.TeamService_ListTeamTools_FullMethodName:                   {},
		turingv1.TeamService_CallTeamTool_FullMethodName:                    {},
		turingv1.A2AService_ListA2ATools_FullMethodName:                     {},
		turingv1.A2AService_CallA2ATool_FullMethodName:                      {},
		turingv1.SkillService_ListSkillTools_FullMethodName:                 {},
		turingv1.SkillService_CallSkillTool_FullMethodName:                  {},
		turingv1.ChannelService_IngestChannelEvent_FullMethodName:           {},
		turingv1.ChannelService_PollOutboundDeliveries_FullMethodName:       {},
		turingv1.ChannelService_ReportDeliveryOutcome_FullMethodName:        {},
		turingv1.AttachmentService_FetchAttachmentForRuntime_FullMethodName: {},
	}

	for serviceName, info := range app.PublicServer.GetServiceInfo() {
		for _, method := range info.Methods {
			fullMethod := "/" + serviceName + "/" + method.Name
			_, isSelfAuthed := selfAuthed[fullMethod]
			_, isScoped := devicesvc.MethodAllowedScopes(fullMethod)
			_, isInternalOnly := internalOnlyOnSplitFacets[fullMethod]

			if isInternalOnly && (isSelfAuthed || isScoped) {
				t.Errorf("internal-only facet method %s must not be exposed to paired devices", fullMethod)
			}
			if !isSelfAuthed && !isScoped && !isInternalOnly {
				t.Errorf("public method %s has no device scope classification in service/devices/scopes.go", fullMethod)
			}
		}
	}
}

func TestAppRefusesPartialPublicTLSConfigurationFailClosed(t *testing.T) {
	_, err := New(config.Config{
		ClientAPIKey:          "client",
		RuntimeToken:          "internal",
		ApprovalConsumerToken: "internal-approval-consumer",
		ApprovalJWTSecret:     "approval-secret",
		DatabasePath:          filepath.Join(t.TempDir(), "turing.db"),
		PublicTLSCertFile:     filepath.Join(t.TempDir(), "missing.crt"),
	})
	if err == nil || !strings.Contains(err.Error(), "TURING_PUBLIC_TLS_KEY_FILE") {
		t.Fatalf("New with partial TLS = %v, want TURING_PUBLIC_TLS_KEY_FILE refusal", err)
	}
}
