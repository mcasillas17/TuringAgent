package app

import (
	"context"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestSettingsServiceIsPublicOnlyAuthenticatedAndAppliesLiveAcrossRestart(t *testing.T) {
	dbPath := t.TempDir() + "/turing.db"
	teamRoot := t.TempDir()
	baseCfg := config.Config{
		ClientAPIKey:             "client",
		RuntimeToken:             "internal",
		ApprovalConsumerToken:    "internal-approval-consumer",
		ApprovalJWTSecret:        "approval-secret",
		EgressSigningSecret:      "egress-secret",
		IntegrationKey:           strings.Repeat("ab", 32),
		DatabasePath:             dbPath,
		LocalModel:               "llama3.2",
		TeamRoot:                 teamRoot,
		SkillsRoot:               t.TempDir(),
		JobReaperIntervalMS:      60000,
		QueueMaxWaitMS:           12 * 60 * 60 * 1000,
		QueueNoWorkerTimeoutMS:   15 * 60 * 1000,
		QueueTimeoutPolicy:       "fail",
		JobMaxAttempts:           3,
		ApprovalTTLMS:            65000,
		DeltaFlushIntervalMS:     50,
		DeltaFlushMaxBytes:       4096,
		AgentTeamEnabled:         false,
		MaxDelegationsPerRun:     3,
		DelegationResultMaxBytes: 8192,
	}

	application, err := New(baseCfg)
	if err != nil {
		t.Fatal(err)
	}
	defer application.Stop()

	if _, ok := application.InternalServer.GetServiceInfo()["turing.v1.SettingsService"]; ok {
		t.Fatal("internal server must never register SettingsService")
	}

	publicClient := turingv1.NewSettingsServiceClient(newBufconnClient(t, application.PublicServer))
	internalClient := turingv1.NewSettingsServiceClient(newBufconnClient(t, application.InternalServer))
	publicCtx := metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer client")
	runtimeCtx := metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer internal")

	// Unauthenticated public caller is refused.
	if _, err := publicClient.GetServerSettings(context.Background(), &turingv1.GetServerSettingsRequest{}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("unauthenticated GetServerSettings = %v, want Unauthenticated", err)
	}
	// Runtime identity on internal server cannot reach SettingsService at all
	// because it is never registered on InternalServer (Unimplemented).
	if _, err := internalClient.GetServerSettings(runtimeCtx, &turingv1.GetServerSettingsRequest{}); status.Code(err) != codes.Unimplemented {
		t.Fatalf("internal GetServerSettings = %v, want Unimplemented", err)
	}
	if _, err := internalClient.UpdateServerSettingsGroup(runtimeCtx, &turingv1.UpdateServerSettingsGroupRequest{}); status.Code(err) != codes.Unimplemented {
		t.Fatalf("internal UpdateServerSettingsGroup = %v, want Unimplemented", err)
	}
	// Runtime identity also cannot invoke SkillService quarantine/editor or
	// TeamService profile editor RPCs (F8b). Both services expose split
	// internal facets that refuse every owner management RPC with
	// PermissionDenied.
	internalSkillClient := turingv1.NewSkillServiceClient(newBufconnClient(t, application.InternalServer))
	if _, err := internalSkillClient.SaveSkillDocument(runtimeCtx, &turingv1.SaveSkillDocumentRequest{SkillId: "a/b"}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal SaveSkillDocument = %v, want PermissionDenied", err)
	}
	if _, err := internalSkillClient.StageSkillImport(runtimeCtx, &turingv1.StageSkillImportRequest{SkillId: "a/b"}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal StageSkillImport = %v, want PermissionDenied", err)
	}
	internalTeamClient := turingv1.NewTeamServiceClient(newBufconnClient(t, application.InternalServer))
	if _, err := internalTeamClient.SaveAgentProfileDocument(runtimeCtx, &turingv1.SaveAgentProfileDocumentRequest{ProfileId: "dev"}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal SaveAgentProfileDocument = %v, want PermissionDenied", err)
	}

	// Authenticated public update applies live to ApprovalService (lowering
	// within startup baseline applies live immediately; raising reports restart).
	resp, err := publicClient.UpdateServerSettingsGroup(publicCtx, &turingv1.UpdateServerSettingsGroupRequest{
		Group:            turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_APPROVALS,
		ExpectedRevision: 0,
		Settings: &turingv1.UpdateServerSettingsGroupRequest_Approvals{
			Approvals: &turingv1.ApprovalsServerSettings{ApprovalTimeoutMs: 45000},
		},
	})
	if err != nil || resp.GetStale() || !resp.GetChanged() || !resp.GetAppliedLive() {
		t.Fatalf("update approvals = %+v, %v", resp, err)
	}
	if got := application.ApprovalService.ApprovalTTL(); got != 45*time.Second {
		t.Fatalf("live ApprovalTTL = %v, want 45s", got)
	}

	// Live delegation, streaming, and queue updates hit real wired services.
	delResp, err := publicClient.UpdateServerSettingsGroup(publicCtx, &turingv1.UpdateServerSettingsGroupRequest{
		Group:            turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_DELEGATION,
		ExpectedRevision: 0,
		Settings: &turingv1.UpdateServerSettingsGroupRequest_Delegation{
			Delegation: &turingv1.DelegationServerSettings{
				AgentTeamEnabled:         true,
				MaxDelegationsPerRun:     2,
				DelegationResultMaxBytes: 4096,
			},
		},
	})
	if err != nil || delResp.GetStale() || !delResp.GetChanged() || !delResp.GetAppliedLive() {
		t.Fatalf("update delegation = %+v, %v", delResp, err)
	}
	streamResp, err := publicClient.UpdateServerSettingsGroup(publicCtx, &turingv1.UpdateServerSettingsGroupRequest{
		Group:            turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_STREAMING,
		ExpectedRevision: 0,
		Settings: &turingv1.UpdateServerSettingsGroupRequest_Streaming{
			Streaming: &turingv1.StreamingServerSettings{
				DeltaFlushIntervalMs: 0,
				DeltaFlushMaxBytes:   0,
			},
		},
	})
	if err != nil || streamResp.GetStale() || !streamResp.GetChanged() || !streamResp.GetAppliedLive() {
		t.Fatalf("update streaming = %+v, %v", streamResp, err)
	}
	queueResp, err := publicClient.UpdateServerSettingsGroup(publicCtx, &turingv1.UpdateServerSettingsGroupRequest{
		Group:            turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_QUEUE,
		ExpectedRevision: 0,
		Settings: &turingv1.UpdateServerSettingsGroupRequest_Queue{
			Queue: &turingv1.QueueServerSettings{
				QueueMaxWaitMs:         60000,
				QueueNoWorkerTimeoutMs: 30000,
				QueueTimeoutPolicy:     "cancel",
				JobMaxAttempts:         1,
			},
		},
	})
	if err != nil || queueResp.GetStale() || !queueResp.GetChanged() || !queueResp.GetAppliedLive() {
		t.Fatalf("update queue = %+v, %v", queueResp, err)
	}

	// Restart against the same SQLite DB: stored settings are loaded once at
	// startup BEFORE recovery/service construction (Issue 6).
	application.Stop()
	restarted, err := New(baseCfg)
	if err != nil {
		t.Fatal(err)
	}
	defer restarted.Stop()
	if got := restarted.ApprovalService.ApprovalTTL(); got != 45*time.Second {
		t.Fatalf("post-restart ApprovalTTL = %v, want 45s", got)
	}

	// Issue 6: Restarting with .env JobReaperIntervalMS=0 forces stored
	// agent_team_enabled=true off AND GetServerSettings honestly reports false.
	restarted.Stop()
	noReaperCfg := baseCfg
	noReaperCfg.JobReaperIntervalMS = 0
	noReaperApp, err := New(noReaperCfg)
	if err != nil {
		t.Fatalf("restart with reaper off: %v", err)
	}
	defer noReaperApp.Stop()
	noReaperClient := turingv1.NewSettingsServiceClient(newBufconnClient(t, noReaperApp.PublicServer))
	snap, err := noReaperClient.GetServerSettings(publicCtx, &turingv1.GetServerSettingsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if snap.GetDelegation().GetAgentTeamEnabled() {
		t.Fatalf("GetServerSettings must report agent_team_enabled=false when startup forced it off, got %+v", snap.GetDelegation())
	}

	// Issue 6: Storing queue_max_wait_ms=0 with delegation off, then restarting
	// with .env TURING_AGENT_TEAM_ENABLED=true still enforces startup safety.
	noReaperApp.Stop()
	zeroQueueDB := t.TempDir() + "/zero_queue.db"
	zCfg := baseCfg
	zCfg.DatabasePath = zeroQueueDB
	zApp, err := New(zCfg)
	if err != nil {
		t.Fatal(err)
	}
	zClient := turingv1.NewSettingsServiceClient(newBufconnClient(t, zApp.PublicServer))
	if _, err := zClient.UpdateServerSettingsGroup(publicCtx, &turingv1.UpdateServerSettingsGroupRequest{
		Group:            turingv1.ServerSettingsGroup_SERVER_SETTINGS_GROUP_QUEUE,
		ExpectedRevision: 0,
		Settings: &turingv1.UpdateServerSettingsGroupRequest_Queue{
			Queue: &turingv1.QueueServerSettings{
				QueueMaxWaitMs:         0,
				QueueNoWorkerTimeoutMs: 0,
				QueueTimeoutPolicy:     "fail",
				JobMaxAttempts:         2,
			},
		},
	}); err != nil {
		t.Fatal(err)
	}
	zApp.Stop()
	envTeamCfg := zCfg
	envTeamCfg.AgentTeamEnabled = true
	envTeamApp, err := New(envTeamCfg)
	if err != nil {
		t.Fatal(err)
	}
	defer envTeamApp.Stop()
	envTeamClient := turingv1.NewSettingsServiceClient(newBufconnClient(t, envTeamApp.PublicServer))
	envSnap, err := envTeamClient.GetServerSettings(publicCtx, &turingv1.GetServerSettingsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if envSnap.GetDelegation().GetAgentTeamEnabled() {
		t.Fatalf("expected startup safety to force .env AgentTeamEnabled off when stored queue_max_wait_ms=0")
	}
}
