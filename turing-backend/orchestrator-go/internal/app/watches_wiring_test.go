package app

import (
	"context"
	"net"
	"path/filepath"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestWatchServicePublicOnlyAndStartupReconcilesPendingIntegrationWrites(t *testing.T) {
	ctx := context.Background()
	tmp := t.TempDir()
	dbPath := filepath.Join(tmp, "turing.db")

	// Seed a crash-orphaned pending GitHub comment write-ahead record before app.New.
	rawDB, err := db.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.ApplyMigrations(ctx, rawDB); err != nil {
		t.Fatal(err)
	}
	seedRepo := repository.New(rawDB)
	sess, err := seedRepo.CreateSession(ctx, "Crash Recovery Chat")
	if err != nil {
		t.Fatal(err)
	}
	enq, err := seedRepo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: sess.SessionID,
		Content:   "comment before crash",
	})
	if err != nil {
		t.Fatal(err)
	}
	pendingWrite, err := seedRepo.BeginIntegrationWrite(ctx, enq.RunID, "octo/recovery", 88, "do not leak body")
	if err != nil {
		t.Fatal(err)
	}
	if err := rawDB.Close(); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.LoadFromMap(map[string]string{
		"TURING_CLIENT_API_KEY":          "client-secret-key-watch-test",
		"TURING_RUNTIME_TOKEN":           "runtime-secret-token-watch-test",
		"TURING_APPROVAL_CONSUMER_TOKEN": "approval-consumer-token-watch-test",
		"TURING_MCP_FILES_CLEANUP_TOKEN": "cleanup-token-watch-test",
		"TURING_APPROVAL_JWT_SECRET":     "approval-jwt-secret-watch-test",
		"TURING_EGRESS_SIGNING_SECRET":   "egress-signing-secret-watch-test",
		"TURING_CURSOR_HMAC_SECRET":      strings.Repeat("ef", 32),
		"TURING_INTEGRATION_KEY":         strings.Repeat("cd", 32),
		"MCP_FILES_ENABLED":              "false",
		"DATABASE_PATH":                  dbPath,
		"SKILLS_ROOT":                    filepath.Join(tmp, "skills"),
		"TEAM_ROOT":                      filepath.Join(tmp, "team"),
		"MEMORY_ROOT":                    filepath.Join(tmp, "memory"),
		"MCP_CONFIG_ROOT":                filepath.Join(tmp, "mcp"),
		"TURING_JOB_REAPER_INTERVAL_MS":  "0",
		"TURING_AUTOMATION_TICK_MS":      "0",
	})
	if err != nil {
		t.Fatalf("LoadFromMap: %v", err)
	}

	application, err := New(cfg)
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	defer application.Stop()

	// 1. Verify startup transitioned the crash-orphaned pending write to uncertain
	// and wrote its content-free integration_uncertain notice with issue link!
	writes, err := application.Repository.ListIntegrationWritesForRun(ctx, enq.RunID)
	if err != nil || len(writes) != 1 || writes[0].State != repository.IntegrationWriteUncertain {
		t.Fatalf("reconciled writes = %+v err=%v, want uncertain", writes, err)
	}
	msgs, err := application.Repository.ListMessages(ctx, sess.SessionID, 20)
	if err != nil {
		t.Fatal(err)
	}
	foundNotice := false
	for _, m := range msgs {
		if m.ContentType == backendegress.IntegrationUncertainContentType {
			foundNotice = true
			if !strings.Contains(m.Content, "https://github.com/octo/recovery/issues/88") ||
				!strings.Contains(m.Content, pendingWrite.ID) ||
				strings.Contains(m.Content, "do not leak body") {
				t.Fatalf("unexpected startup uncertain notice: %q", m.Content)
			}
		}
	}
	if !foundNotice {
		t.Fatal("expected startup integration_uncertain notice")
	}

	// 2. Verify WatchService is reachable on PublicServer with client key,
	// and REFUSED on InternalServer even with the runtime token.
	pubLis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = application.PublicServer.Serve(pubLis) }()
	intLis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = application.InternalServer.Serve(intLis) }()

	pubConn, err := grpc.NewClient(pubLis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = pubConn.Close() }()
	pubClient := turingv1.NewWatchServiceClient(pubConn)

	pubCtx := metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer client-secret-key-watch-test")
	resp, err := pubClient.ListWatches(pubCtx, &turingv1.ListWatchesRequest{})
	if err != nil {
		t.Fatalf("public WatchService.ListWatches: %v", err)
	}
	if resp.GetAutoModeAvailable() {
		t.Fatal("expected auto_mode_available=false by default")
	}

	intConn, err := grpc.NewClient(intLis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = intConn.Close() }()
	intClient := turingv1.NewWatchServiceClient(intConn)
	intCtx := metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer runtime-secret-token-watch-test")
	if _, err := intClient.ListWatches(intCtx, &turingv1.ListWatchesRequest{}); status.Code(err) != codes.PermissionDenied && status.Code(err) != codes.Unimplemented {
		t.Fatalf("internal WatchService.ListWatches = %v, want PermissionDenied or Unimplemented", err)
	}
}
