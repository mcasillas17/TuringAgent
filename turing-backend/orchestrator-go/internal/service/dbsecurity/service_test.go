package dbsecurity_test

import (
	"context"
	"encoding/base64"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/dbkey"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/app"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/auth"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	automationsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/automations"
	dbsecuritysvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/dbsecurity"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

func testAppConfig(t *testing.T, dbPath string, mode dbkey.EncryptionMode) config.Config {
	t.Helper()
	root := filepath.Dir(filepath.Dir(dbPath))
	skillsDir := filepath.Join(root, "skills")
	teamDir := filepath.Join(root, "team")
	memDir := filepath.Join(root, "memory")
	for _, d := range []string{filepath.Dir(dbPath), skillsDir, teamDir, memDir} {
		_ = os.MkdirAll(d, 0o700)
	}
	return config.Config{
		ClientAPIKey:             "client-key",
		RuntimeToken:             "runtime-token",
		ApprovalConsumerToken:    "approval-consumer-token",
		ApprovalJWTSecret:        "approval-secret",
		EgressSigningSecret:      "egress-secret",
		IntegrationKey:           strings.Repeat("ab", 32),
		DatabasePath:             dbPath,
		DatabaseEncryption:       mode,
		SkillsRoot:               skillsDir,
		TeamRoot:                 teamDir,
		MemoryRoot:               memDir,
		MemoryDisplayRoot:        memDir,
		LocalModel:               "qwen2.5:7b",
		LocalContextWindowTokens: 32768,
		JobTimeoutMS:             300000,
		JobMaxAttempts:           3,
		MaxConcurrentRunsGeneral: 1,
		ApprovalTTLMS:            65000,
		QueueMaxWaitMS:           3600000,
		QueueNoWorkerTimeoutMS:   900000,
		QueueTimeoutPolicy:       "fail",
		DeltaFlushIntervalMS:     50,
		DeltaFlushMaxBytes:       4096,
		MaxDelegationsPerRun:     3,
		DelegationResultMaxBytes: 8192,
	}
}

func dialAppPublic(t *testing.T, a *app.App) *grpc.ClientConn {
	t.Helper()
	lis := bufconn.Listen(1024 * 1024)
	go func() { _ = a.PublicServer.Serve(lis) }()
	t.Cleanup(func() { _ = lis.Close() })

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return lis.Dial() }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func authCtx() context.Context {
	return metadata.NewOutgoingContext(context.Background(), metadata.Pairs("authorization", "Bearer client-key"))
}

// G3, G5, G6, G7: LOCKED boot within startup budget, non-loopback unlock
// refused, data RPCs gated, automation tick records durable failure without
// opening DB or buffering, and RETIRING sentinel survives restart!
func TestTUR022LockedBootAutomationGateLoopbackUnlockAndRestartDeterminism(t *testing.T) {
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	_ = os.MkdirAll(dataDir, 0o700)
	dbPath := filepath.Join(dataDir, "turing.db")

	// Start in ModeKeystore with no DB yet: must boot LOCKED fast (<5s) and NEVER create turing.db!
	bootStart := time.Now()
	cfg := testAppConfig(t, dbPath, dbkey.ModeKeystore)
	a, err := app.New(cfg)
	if err != nil {
		t.Fatalf("app.New locked: %v", err)
	}
	defer a.Stop()
	if elapsed := time.Since(bootStart); elapsed > 5*time.Second {
		t.Fatalf("locked boot took %v, exceeds 5s startup budget", elapsed)
	}
	if _, err := os.Lstat(dbPath); !os.IsNotExist(err) {
		t.Fatalf("LOCKED boot created database file: %v", err)
	}

	conn := dialAppPublic(t, a)
	secClient := turingv1.NewDatabaseSecurityServiceClient(conn)
	sessClient := turingv1.NewSessionServiceClient(conn)
	healthClient := turingv1.NewHealthServiceClient(conn)
	ctx := authCtx()

	// HealthService stays live in LOCKED state.
	if _, err := healthClient.Check(ctx, &turingv1.HealthCheckRequest{}); err != nil {
		t.Fatalf("HealthService.Check while LOCKED failed: %v", err)
	}

	// Status reports LOCKED + honest disclosure text (G12).
	st, err := secClient.GetDatabaseSecurityStatus(ctx, &turingv1.GetDatabaseSecurityStatusRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if st.GetLifecycleState() != turingv1.DatabaseLifecycleState_DATABASE_LIFECYCLE_STATE_LOCKED {
		t.Fatalf("state = %v, want LOCKED", st.GetLifecycleState())
	}
	if !strings.Contains(st.GetHonestyNotice(), "one database key cannot erase") {
		t.Fatalf("honesty notice missing per-session boundary: %q", st.GetHonestyNotice())
	}

	// Data RPCs fail closed with FailedPrecondition while LOCKED.
	if _, err := sessClient.ListSessions(ctx, &turingv1.ListSessionsRequest{}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("ListSessions while LOCKED err = %v, want FailedPrecondition", err)
	}

	// G3: Direct call to UnlockDatabase from non-loopback peer MUST be refused with PermissionDenied.
	remoteCtx := peer.NewContext(context.Background(), &peer.Peer{
		Addr: &net.TCPAddr{IP: net.ParseIP("192.168.1.50"), Port: 54321},
	})
	rawKey, _ := dbkey.GenerateKey()
	defer rawKey.Zero()
	dekBytes, _ := rawKey.BytesCopy()
	defer dbkey.ZeroBytes(dekBytes)
	if _, err := a.DatabaseSecurityService.UnlockDatabase(remoteCtx, &turingv1.UnlockDatabaseRequest{Dek: dekBytes}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("non-loopback UnlockDatabase err = %v, want PermissionDenied", err)
	}

	// G6: Automation scheduler tick while LOCKED writes durable failure entry, executes nothing, creates no DB!
	sched := automationsvc.NewScheduler(a.Repository, a.EventBus, a.RuntimeService, repository.AutomationRunDefaults{})
	sched.SetLifecycleGate(a.DatabaseSecurityService)
	if err := sched.Tick(context.Background()); err != nil {
		t.Fatalf("locked scheduler tick err = %v", err)
	}
	failureLog, err := os.ReadFile(dbkey.AutomationLockFailuresPath(dataDir))
	if err != nil || !strings.Contains(string(failureLog), "automation_blocked_database_locked") {
		t.Fatalf("expected durable automation lock failure record, got %q (err=%v)", failureLog, err)
	}
	if _, err := os.Lstat(dbPath); !os.IsNotExist(err) {
		t.Fatal("automation tick while LOCKED touched database file")
	}

	// G7: Restart during RETIRING boots into RETIRING and refuses UnlockDatabase!
	sentinelPath := dbkey.RetirementSentinelPath(dataDir)
	if err := os.WriteFile(sentinelPath, []byte(`{"state":"retiring","updated_at":"2026-12-31T00:00:00Z"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a2, err := app.New(cfg)
	if err != nil {
		t.Fatalf("app.New with retiring sentinel: %v", err)
	}
	defer a2.Stop()
	if a2.DatabaseSecurityService.State() != dbsecuritysvc.StateRetiring {
		t.Fatalf("restarted state with retiring sentinel = %v, want RETIRING", a2.DatabaseSecurityService.State())
	}
	conn2 := dialAppPublic(t, a2)
	sec2 := turingv1.NewDatabaseSecurityServiceClient(conn2)
	freshKey, _ := dbkey.GenerateKey()
	defer freshKey.Zero()
	freshBytes, _ := freshKey.BytesCopy()
	defer dbkey.ZeroBytes(freshBytes)
	if _, err := sec2.UnlockDatabase(ctx, &turingv1.UnlockDatabaseRequest{Dek: freshBytes}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("UnlockDatabase in RETIRING err = %v, want FailedPrecondition", err)
	}
}

// G11: Full end-to-end encrypted unlock + retirement ceremony (fail-closed on
// encryption_only, unknown external wrapper, plaintext predecessor, unquiesced
// client; succeeds when all preconditions hold; destroys wrappers, zeroes DEK,
// discloses SKILL.md without counting as retired, and blocks both connected
// client and fresh restart!).
func TestTUR022GateG11EndToEndEncryptedUnlockAndRetirementCeremony(t *testing.T) {
	if _, linked := db.SQLCipherCompiledIn(); !linked {
		t.Skip("SQLCipher is not linked in this build flavor (run with -tags sqlite_fts5,libsqlite3)")
	}

	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	skillsDir := filepath.Join(root, "skills")
	importedDir := filepath.Join(skillsDir, "imported", "legacy_one")
	for _, d := range []string{dataDir, importedDir} {
		_ = os.MkdirAll(d, 0o700)
	}
	if err := os.WriteFile(filepath.Join(importedDir, "SKILL.md"), []byte("---\nname: Legacy\n---\nbody\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	dbPath := filepath.Join(dataDir, "turing.db")
	key, _ := dbkey.GenerateKey()
	defer key.Zero()

	// Create encrypted DB + encrypted backup so managed inventory has both!
	encDB, err := db.OpenEncryptedCreate(dbPath, key, "WAL")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.ApplyMigrationsWithSkillsRoot(context.Background(), encDB, skillsDir); err != nil {
		t.Fatal(err)
	}
	if _, err := db.CreateBackupWithOptions(context.Background(), dbPath, filepath.Join(dataDir, "backups"), db.BackupOptions{
		Key:      key,
		SourceDB: encDB,
	}); err != nil {
		t.Fatal(err)
	}
	_ = encDB.Close()

	// Start with encryption_only wrapper first -> retirement MUST refuse!
	encOnlyEnv := dbkey.Envelope{
		FormatVersion:        dbkey.EnvelopeFormatVersion,
		KEKID:                "kek_1",
		CustodyClass:         dbkey.CustodyEncryptionOnly,
		ExternalWrapperState: dbkey.ExternalWrapperUnknown,
		Algorithm:            "keychain-aes256gcm",
		WrappedDEKB64:        base64.StdEncoding.EncodeToString(make([]byte, 48)),
		DEKFingerprint:       key.Fingerprint(),
		CreatedAt:            "2026-12-31T00:00:00Z",
	}
	if err := dbkey.WriteEnvelopeAtomic(dbkey.PrimaryWrapperPath(dataDir), encOnlyEnv); err != nil {
		t.Fatal(err)
	}

	cfg := testAppConfig(t, dbPath, dbkey.ModeKeystore)
	a, err := app.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Stop()

	conn := dialAppPublic(t, a)
	sec := turingv1.NewDatabaseSecurityServiceClient(conn)
	sess := turingv1.NewSessionServiceClient(conn)
	ctx := authCtx()

	// Unlock with valid DEK -> transitions LOCKED -> OPEN!
	dekCopy, _ := key.BytesCopy()
	unlockResp, err := sec.UnlockDatabase(ctx, &turingv1.UnlockDatabaseRequest{Dek: dekCopy})
	dbkey.ZeroBytes(dekCopy)
	if err != nil {
		t.Fatalf("UnlockDatabase: %v", err)
	}
	if unlockResp.GetStatus().GetLifecycleState() != turingv1.DatabaseLifecycleState_DATABASE_LIFECYCLE_STATE_OPEN {
		t.Fatalf("state after unlock = %v, want OPEN", unlockResp.GetStatus().GetLifecycleState())
	}
	if !a.DatabaseSecurityService.HasLiveKeyMaterial() {
		t.Fatal("expected orchestrator to hold live DEK after unlock")
	}
	if _, err := sess.CreateSession(ctx, &turingv1.CreateSessionRequest{Title: "Secret Chat"}); err != nil {
		t.Fatalf("CreateSession after unlock: %v", err)
	}

	// 1. Refuse retirement under encryption_only custody.
	if _, err := sec.RetireDatabase(ctx, &turingv1.RetireDatabaseRequest{
		Confirmed:               true,
		ClientKeyHolderQuiesced: true,
		KekDestroyedInKeystore:  true,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("retire under encryption_only err = %v, want FailedPrecondition", err)
	}

	// 2. Upgrade wrapper to retirement_eligible BUT keep external_wrapper_state=unknown -> MUST still refuse!
	eligUnknown := encOnlyEnv
	eligUnknown.CustodyClass = dbkey.CustodyRetirementEligible
	if err := dbkey.WriteEnvelopeAtomic(dbkey.PrimaryWrapperPath(dataDir), eligUnknown); err != nil {
		t.Fatal(err)
	}
	if _, err := sec.RetireDatabase(ctx, &turingv1.RetireDatabaseRequest{
		Confirmed:               true,
		ClientKeyHolderQuiesced: true,
		KekDestroyedInKeystore:  true,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("retire with unknown external wrapper err = %v, want FailedPrecondition", err)
	}

	// 3. Set external_wrapper_state=none_confirmed, plant a readable plaintext predecessor -> MUST still refuse!
	eligConfirmed := eligUnknown
	eligConfirmed.ExternalWrapperState = dbkey.ExternalWrapperNoneConfirmed
	if err := dbkey.WriteEnvelopeAtomic(dbkey.PrimaryWrapperPath(dataDir), eligConfirmed); err != nil {
		t.Fatal(err)
	}
	// Stage a .next wrapper too so we verify both wrappers are destroyed!
	if err := dbkey.WriteEnvelopeAtomic(dbkey.RotationWrapperPath(dataDir), eligConfirmed); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(db.PredecessorPath(dbPath), []byte("SQLite format 3\x00plaintext-predecessor"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := sec.RetireDatabase(ctx, &turingv1.RetireDatabaseRequest{
		Confirmed:               true,
		ClientKeyHolderQuiesced: true,
		KekDestroyedInKeystore:  true,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("retire with readable plaintext predecessor err = %v, want FailedPrecondition", err)
	}

	// 4. Remove plaintext predecessor, try without client quiesce -> MUST refuse!
	if _, err := db.DestroyPlaintextPredecessors(dataDir, "turing.db"); err != nil {
		t.Fatal(err)
	}
	if _, err := sec.RetireDatabase(ctx, &turingv1.RetireDatabaseRequest{
		Confirmed:               true,
		ClientKeyHolderQuiesced: false,
		KekDestroyedInKeystore:  true,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("retire without client quiesce err = %v, want FailedPrecondition", err)
	}

	// 5. All preconditions met -> retirement succeeds!
	retResp, err := sec.RetireDatabase(ctx, &turingv1.RetireDatabaseRequest{
		Confirmed:               true,
		ClientKeyHolderQuiesced: true,
		KekDestroyedInKeystore:  true,
		RemoveEncryptedFiles:    false,
	})
	if err != nil {
		t.Fatalf("RetireDatabase: %v", err)
	}
	receipt := retResp.GetReceipt()
	if !receipt.GetZeroLiveKeyHolders() || !receipt.GetClientKeyHolderQuiesced() {
		t.Fatalf("expected zero live key holders confirmed in receipt: %+v", receipt)
	}
	if a.DatabaseSecurityService.HasLiveKeyMaterial() {
		t.Fatal("orchestrator still holds live DEK after retirement!")
	}
	if len(receipt.GetDestroyedWrappers()) != 2 {
		t.Fatalf("destroyed wrappers = %v, want primary + rotation staging", receipt.GetDestroyedWrappers())
	}
	if receipt.GetResidualStorageBytes() <= 0 {
		t.Fatalf("expected residual storage bytes reported, got %d", receipt.GetResidualStorageBytes())
	}
	// Separately governed SKILL.md MUST be disclosed (NOT counted as retired!).
	disclosedStr := strings.Join(receipt.GetDisclosedExternalArtifacts(), ",")
	retiredStr := strings.Join(receipt.GetRetiredManagedArtifacts(), ",")
	if !strings.Contains(disclosedStr, "SKILL.md") || strings.Contains(retiredStr, "SKILL.md") {
		t.Fatalf("SKILL.md misclassified: disclosed=%v retired=%v", receipt.GetDisclosedExternalArtifacts(), receipt.GetRetiredManagedArtifacts())
	}

	// Both wrappers must be gone on disk.
	for _, wp := range []string{dbkey.PrimaryWrapperPath(dataDir), dbkey.RotationWrapperPath(dataDir)} {
		if _, err := os.Lstat(wp); !os.IsNotExist(err) {
			t.Fatalf("wrapper %s still exists after retirement", wp)
		}
	}

	// Previously connected client can no longer read any data!
	if _, err := sess.ListSessions(ctx, &turingv1.ListSessionsRequest{}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("connected client ListSessions after retirement err = %v, want FailedPrecondition", err)
	}

	// Fresh process restart lands in RETIRED, refuses unlock, and serves no data!
	a.Stop()
	restarted, err := app.New(cfg)
	if err != nil {
		t.Fatalf("restart after retirement: %v", err)
	}
	defer restarted.Stop()
	if restarted.DatabaseSecurityService.State() != dbsecuritysvc.StateRetired {
		t.Fatalf("state after restart = %v, want RETIRED", restarted.DatabaseSecurityService.State())
	}
	connRestart := dialAppPublic(t, restarted)
	sessRestart := turingv1.NewSessionServiceClient(connRestart)
	secRestart := turingv1.NewDatabaseSecurityServiceClient(connRestart)
	if _, err := sessRestart.ListSessions(ctx, &turingv1.ListSessionsRequest{}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("restarted ListSessions err = %v, want FailedPrecondition", err)
	}
	dekRetry, _ := key.BytesCopy()
	if _, err := secRestart.UnlockDatabase(ctx, &turingv1.UnlockDatabaseRequest{Dek: dekRetry}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("restarted UnlockDatabase err = %v, want FailedPrecondition", err)
	}
	dbkey.ZeroBytes(dekRetry)
}

// Regression tests for Opus review findings:
// #1 (active stream cancellation during migration/retirement, no deadlock),
// #2 (tdt_ device token while LOCKED returns Unavailable, no nil-DB panic),
// #3 (Docker bridge peer allowed when !TLS, denied when TLS / paired device),
// #5/#9 (two-phase retirement + crash recovery after wrapper destruction),
// #6 (migrating sentinel restart determinism & fail-closed corrupt swap-intent),
// #7 (wrapper fingerprint verification),
// #10 (RecoverFromKeyLoss refuses plaintext DB),
// #12 (HTTPGateMiddleware returns 503 when LOCKED),
// #15/#16/#21/#24 (CreateManagedBackup, backup ack, already-open wrong key, DestroyPlaintextPredecessors).
func TestTUR022OpusReviewRegressions(t *testing.T) {
	if _, linked := db.SQLCipherCompiledIn(); !linked {
		t.Skip("SQLCipher is not linked in this build flavor (run with -tags sqlite_fts5,libsqlite3)")
	}

	// 1. Finding #2: paired device tdt_ bearer token while LOCKED returns Unavailable, never panics!
	lockedRoot := t.TempDir()
	lockedDBPath := filepath.Join(lockedRoot, "data", "turing.db")
	lockedCfg := testAppConfig(t, lockedDBPath, dbkey.ModeKeystore)
	lockedApp, err := app.New(lockedCfg)
	if err != nil {
		t.Fatal(err)
	}
	lockedConn := dialAppPublic(t, lockedApp)
	deviceCtx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("authorization", "Bearer tdt_fake_device_token_12345678"))
	if _, err := turingv1.NewSessionServiceClient(lockedConn).ListSessions(deviceCtx, &turingv1.ListSessionsRequest{}); status.Code(err) != codes.Unavailable {
		lockedApp.Stop()
		t.Fatalf("tdt_ bearer token while LOCKED err = %v, want Unavailable", err)
	}

	// 2. Finding #12: HTTPGateMiddleware returns 503 when LOCKED.
	guarded := lockedApp.DatabaseSecurityService.HTTPGateMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	guarded.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/mcp", nil))
	if rec.Code != http.StatusServiceUnavailable {
		lockedApp.Stop()
		t.Fatalf("HTTPGateMiddleware while LOCKED status = %d, want 503", rec.Code)
	}

	// 3. Finding #3: Native host rejects 10.x / 172.x RFC1918 peers; inside a
	// container without TLS, Docker bridge peer (172.18.0.1) with
	// PrincipalLoopbackClient is accepted while PrincipalDevice is rejected,
	// and DropLegacySkillRecovery enforces local-owner peer too!
	bridgeCtx := auth.WithPrincipal(
		peer.NewContext(context.Background(), &peer.Peer{
			Addr: &net.TCPAddr{IP: net.ParseIP("172.18.0.1"), Port: 44444},
		}),
		auth.Principal{Kind: auth.PrincipalLoopbackClient},
	)
	lanTenCtx := auth.WithPrincipal(
		peer.NewContext(context.Background(), &peer.Peer{
			Addr: &net.TCPAddr{IP: net.ParseIP("10.0.0.42"), Port: 44444},
		}),
		auth.Principal{Kind: auth.PrincipalLoopbackClient},
	)
	kTmp, _ := dbkey.GenerateKey()
	defer kTmp.Zero()
	kTmpBytes, _ := kTmp.BytesCopy()
	defer dbkey.ZeroBytes(kTmpBytes)
	lockedApp.DatabaseSecurityService.SetInContainerForTest(false)
	if _, err := lockedApp.DatabaseSecurityService.UnlockDatabase(lanTenCtx, &turingv1.UnlockDatabaseRequest{Dek: kTmpBytes}); status.Code(err) != codes.PermissionDenied {
		lockedApp.Stop()
		t.Fatalf("native host 10.0.0.42 UnlockDatabase err = %v, want PermissionDenied", err)
	}
	if _, err := lockedApp.DatabaseSecurityService.UnlockDatabase(bridgeCtx, &turingv1.UnlockDatabaseRequest{Dek: kTmpBytes}); status.Code(err) != codes.PermissionDenied {
		lockedApp.Stop()
		t.Fatalf("native host 172.18.0.1 UnlockDatabase err = %v, want PermissionDenied", err)
	}
	lockedApp.DatabaseSecurityService.SetInContainerForTest(true)
	// Unlock fails with FailedPrecondition (missing DB), NOT PermissionDenied -> container bridge peer was accepted!
	if _, err := lockedApp.DatabaseSecurityService.UnlockDatabase(bridgeCtx, &turingv1.UnlockDatabaseRequest{Dek: kTmpBytes}); status.Code(err) == codes.PermissionDenied {
		lockedApp.Stop()
		t.Fatalf("container Docker bridge PrincipalLoopbackClient was wrongly rejected: %v", err)
	}
	pairedDevicePeerCtx := auth.WithPrincipal(
		peer.NewContext(context.Background(), &peer.Peer{
			Addr: &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 44445},
		}),
		auth.Principal{Kind: auth.PrincipalDevice, DeviceID: "dev_1"},
	)
	if _, err := lockedApp.DatabaseSecurityService.UnlockDatabase(pairedDevicePeerCtx, &turingv1.UnlockDatabaseRequest{Dek: kTmpBytes}); status.Code(err) != codes.PermissionDenied {
		lockedApp.Stop()
		t.Fatalf("paired device UnlockDatabase err = %v, want PermissionDenied", err)
	}
	if _, err := lockedApp.DatabaseSecurityService.DropLegacySkillRecovery(pairedDevicePeerCtx, &turingv1.DropLegacySkillRecoveryRequest{
		ExpectedRowCount: 1,
		Confirmed:        true,
	}); status.Code(err) != codes.PermissionDenied {
		lockedApp.Stop()
		t.Fatalf("paired device DropLegacySkillRecovery err = %v, want PermissionDenied", err)
	}

	// Finding #7 while LOCKED: StoreWrapper must refuse overwriting an existing
	// primary wrapper with a different DEK fingerprint even when no key is in memory!
	kOrig, _ := dbkey.GenerateKey()
	defer kOrig.Zero()
	if err := dbkey.WriteEnvelopeAtomic(dbkey.PrimaryWrapperPath(filepath.Join(lockedRoot, "data")), dbkey.Envelope{
		FormatVersion:        dbkey.EnvelopeFormatVersion,
		KEKID:                "kek_locked_orig",
		CustodyClass:         dbkey.CustodyEncryptionOnly,
		ExternalWrapperState: dbkey.ExternalWrapperUnknown,
		Algorithm:            "ecies-p256-aes256gcm",
		WrappedDEKB64:        base64.StdEncoding.EncodeToString(make([]byte, 48)),
		DEKFingerprint:       kOrig.Fingerprint(),
		CreatedAt:            "2026-12-31T00:00:00Z",
	}); err != nil {
		lockedApp.Stop()
		t.Fatal(err)
	}
	if _, err := turingv1.NewDatabaseSecurityServiceClient(lockedConn).StoreWrapper(authCtx(), &turingv1.StoreWrapperRequest{
		Envelope: &turingv1.WrappedKeyEnvelope{
			FormatVersion:        1,
			KekId:                "kek_overwrite",
			CustodyClass:         turingv1.KeyCustodyClass_KEY_CUSTODY_CLASS_ENCRYPTION_ONLY,
			ExternalWrapperState: turingv1.ExternalWrapperState_EXTERNAL_WRAPPER_STATE_UNKNOWN,
			Algorithm:            "ecies-p256-aes256gcm",
			WrappedDekB64:        base64.StdEncoding.EncodeToString(make([]byte, 48)),
			DekFingerprint:       kTmp.Fingerprint(),
			CreatedAt:            "2026-12-31T00:00:00Z",
		},
	}); status.Code(err) != codes.InvalidArgument {
		lockedApp.Stop()
		t.Fatalf("StoreWrapper overwrite with different DEK while LOCKED err = %v, want InvalidArgument", err)
	}

	// Verify data/attachments/ blobs are disclosed as DISCLOSED_EXTERNAL in inventory!
	attDir := filepath.Join(lockedRoot, "data", "attachments")
	_ = os.MkdirAll(attDir, 0o700)
	if err := os.WriteFile(filepath.Join(attDir, "blob.bin"), []byte("attachment-data"), 0o600); err != nil {
		lockedApp.Stop()
		t.Fatal(err)
	}
	invResp, err := turingv1.NewDatabaseSecurityServiceClient(lockedConn).GetArtifactInventory(authCtx(), &turingv1.GetArtifactInventoryRequest{})
	if err != nil {
		lockedApp.Stop()
		t.Fatal(err)
	}
	sawAttachment := false
	for _, e := range invResp.GetEntries() {
		if e.GetCategory() == "attachment_blob" && e.GetArtifactClass() == turingv1.ArtifactInventoryClass_ARTIFACT_INVENTORY_CLASS_DISCLOSED_EXTERNAL && !e.GetRetiresWithDek() {
			sawAttachment = true
		}
	}
	if !sawAttachment {
		lockedApp.Stop()
		t.Fatalf("expected data/attachments/ blob to be disclosed as DISCLOSED_EXTERNAL, got %+v", invResp.GetEntries())
	}

	// 4. Finding #6: Corrupt swap-intent marker fails closed in InspectBootState;
	// migrating sentinel boots into StateMigrating!
	corruptDir := t.TempDir()
	corruptDB := filepath.Join(corruptDir, "turing.db")
	if err := os.WriteFile(db.SwapIntentPath(corruptDB), []byte("{corrupt-json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := dbsecuritysvc.InspectBootState(corruptDB, dbkey.ModeOff); err == nil {
		lockedApp.Stop()
		t.Fatal("expected InspectBootState to fail closed on corrupt swap-intent marker")
	}
	_ = os.Remove(db.SwapIntentPath(corruptDB))
	if err := os.WriteFile(dbkey.MigrationSentinelPath(corruptDir), []byte(`{"direction":"encrypt"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	migBoot, err := dbsecuritysvc.InspectBootState(corruptDB, dbkey.ModeOff)
	if err != nil || migBoot.State != dbsecuritysvc.StateMigrating {
		lockedApp.Stop()
		t.Fatalf("InspectBootState with migrating sentinel = (%+v, %v), want StateMigrating", migBoot, err)
	}

	// 5. Finding #10: RecoverFromKeyLoss refuses when canonical DB is readable plaintext!
	plainDB, err := db.Open(lockedDBPath)
	if err != nil {
		t.Fatal(err)
	}
	_ = db.ApplyMigrations(context.Background(), plainDB)
	_ = plainDB.Close()
	if _, err := turingv1.NewDatabaseSecurityServiceClient(lockedConn).RecoverFromKeyLoss(authCtx(), &turingv1.RecoverFromKeyLossRequest{
		Action:    turingv1.KeyLossRecoveryAction_KEY_LOSS_RECOVERY_ACTION_CREATE_FRESH_DATABASE,
		Confirmed: true,
	}); status.Code(err) != codes.FailedPrecondition {
		lockedApp.Stop()
		t.Fatalf("RecoverFromKeyLoss on plaintext DB err = %v, want FailedPrecondition", err)
	}
	lockedApp.Stop()

	// 6. Full live OPEN flow: active stream cancellation (#1), wrapper validation (#7),
	// CreateManagedBackup (#15), encrypted backup ack (#16), already-open wrong key (#21),
	// DestroyPlaintextPredecessors (#24), and two-phase retirement + sentinel recovery (#5/#9)!
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	_ = os.MkdirAll(dataDir, 0o700)
	dbPath := filepath.Join(dataDir, "turing.db")
	cfg := testAppConfig(t, dbPath, dbkey.ModeOff)
	a, err := app.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Stop()

	conn := dialAppPublic(t, a)
	sec := turingv1.NewDatabaseSecurityServiceClient(conn)
	sessClient := turingv1.NewSessionServiceClient(conn)
	evClient := turingv1.NewEventServiceClient(conn)
	ctx := authCtx()

	createdSess, err := sessClient.CreateSession(ctx, &turingv1.CreateSessionRequest{Title: "Stream Gate Test"})
	if err != nil {
		t.Fatal(err)
	}

	// Open a long-lived SubscribeSessionEvents stream BEFORE starting encryption migration!
	streamCtx, cancelStream := context.WithCancel(ctx)
	defer cancelStream()
	stream, err := evClient.SubscribeSessionEvents(streamCtx, &turingv1.SubscribeSessionEventsRequest{
		SessionId: createdSess.GetSessionId(),
	})
	if err != nil {
		t.Fatal(err)
	}
	streamDone := make(chan error, 1)
	go func() {
		for {
			if _, rErr := stream.Recv(); rErr != nil {
				streamDone <- rErr
				return
			}
		}
	}()
	// Wait briefly so the server stream enters StreamGateInterceptor and holds gateMu.RLock().
	time.Sleep(50 * time.Millisecond)

	key1, _ := dbkey.GenerateKey()
	defer key1.Zero()
	key1Bytes, _ := key1.BytesCopy()
	defer dbkey.ZeroBytes(key1Bytes)

	// Finding #7: Missing new_wrapper MUST be refused!
	if _, err := sec.StartEncryptionMigration(ctx, &turingv1.StartEncryptionMigrationRequest{
		Direction: turingv1.EncryptionMigrationDirection_ENCRYPTION_MIGRATION_DIRECTION_ENCRYPT,
		NewDek:    append([]byte(nil), key1Bytes...),
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("encrypt without new_wrapper err = %v, want InvalidArgument", err)
	}

	// Encrypt with matching wrapper: MUST cancel the active stream and finish WITHOUT deadlocking!
	wrap1 := &turingv1.WrappedKeyEnvelope{
		FormatVersion:        1,
		KekId:                "kek_1",
		CustodyClass:         turingv1.KeyCustodyClass_KEY_CUSTODY_CLASS_RETIREMENT_ELIGIBLE,
		ExternalWrapperState: turingv1.ExternalWrapperState_EXTERNAL_WRAPPER_STATE_NONE_CONFIRMED,
		Algorithm:            "ecies-p256-aes256gcm",
		WrappedDekB64:        base64.StdEncoding.EncodeToString(make([]byte, 48)),
		DekFingerprint:       key1.Fingerprint(),
		CreatedAt:            "2026-12-31T00:00:00Z",
	}
	migDone := make(chan error, 1)
	go func() {
		_, mErr := sec.StartEncryptionMigration(ctx, &turingv1.StartEncryptionMigrationRequest{
			Direction:  turingv1.EncryptionMigrationDirection_ENCRYPTION_MIGRATION_DIRECTION_ENCRYPT,
			NewDek:     append([]byte(nil), key1Bytes...),
			NewWrapper: wrap1,
		})
		migDone <- mErr
	}()
	select {
	case mErr := <-migDone:
		if mErr != nil {
			t.Fatalf("StartEncryptionMigration with active stream failed: %v", mErr)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("StartEncryptionMigration deadlocked on active SubscribeSessionEvents stream!")
	}
	select {
	case <-streamDone:
	case <-time.After(2 * time.Second):
		t.Fatal("expected active stream to terminate when migration fenced the database")
	}

	// Finding #21: UnlockDatabase while already OPEN with wrong DEK must refuse!
	wrongKey, _ := dbkey.GenerateKey()
	defer wrongKey.Zero()
	wrongBytes, _ := wrongKey.BytesCopy()
	defer dbkey.ZeroBytes(wrongBytes)
	if _, err := sec.UnlockDatabase(ctx, &turingv1.UnlockDatabaseRequest{Dek: wrongBytes}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("UnlockDatabase while OPEN with wrong key err = %v, want FailedPrecondition", err)
	}

	// Finding #7: StoreWrapper with mismatched fingerprint must refuse!
	badWrap := &turingv1.WrappedKeyEnvelope{
		FormatVersion:        1,
		KekId:                "kek_bad",
		CustodyClass:         turingv1.KeyCustodyClass_KEY_CUSTODY_CLASS_RETIREMENT_ELIGIBLE,
		ExternalWrapperState: turingv1.ExternalWrapperState_EXTERNAL_WRAPPER_STATE_NONE_CONFIRMED,
		Algorithm:            "ecies-p256-aes256gcm",
		WrappedDekB64:        base64.StdEncoding.EncodeToString(make([]byte, 48)),
		DekFingerprint:       wrongKey.Fingerprint(),
		CreatedAt:            "2026-12-31T00:00:00Z",
	}
	if _, err := sec.StoreWrapper(ctx, &turingv1.StoreWrapperRequest{Envelope: badWrap}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("StoreWrapper with mismatched fingerprint err = %v, want InvalidArgument", err)
	}

	// Finding #15: CreateManagedBackup works online while DB is OPEN under EXCLUSIVE lock!
	bakResp, err := sec.CreateManagedBackup(ctx, &turingv1.CreateManagedBackupRequest{})
	if err != nil {
		t.Fatalf("CreateManagedBackup: %v", err)
	}
	if !bakResp.GetEncrypted() || bakResp.GetBackupId() == "" {
		t.Fatalf("unexpected CreateManagedBackupResponse: %+v", bakResp)
	}

	// Finding #16: ROLLBACK refused without acknowledge_existing_encrypted_backups!
	if _, err := sec.StartEncryptionMigration(ctx, &turingv1.StartEncryptionMigrationRequest{
		Direction: turingv1.EncryptionMigrationDirection_ENCRYPTION_MIGRATION_DIRECTION_ROLLBACK,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("rollback without encrypted-backup ack err = %v, want FailedPrecondition", err)
	}

	// Finding #5 + #24: Phase 1 retirement refuses while .pre-encryption exists;
	// DestroyPlaintextPredecessors removes it; Phase 1 then succeeds; even if
	// primary wrapper is destroyed before Phase 2 (crash simulation, #9), Phase 2
	// completes cleanly from the verified retiring sentinel!
	if _, err := sec.RetireDatabase(ctx, &turingv1.RetireDatabaseRequest{
		Confirmed:               true,
		ClientKeyHolderQuiesced: true,
		PrepareOnly:             true,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("Phase 1 retire with predecessor err = %v, want FailedPrecondition", err)
	}

	destroyResp, err := sec.DestroyPlaintextPredecessors(ctx, &turingv1.DestroyPlaintextPredecessorsRequest{Confirmed: true})
	if err != nil || len(destroyResp.GetRemovedPaths()) == 0 {
		t.Fatalf("DestroyPlaintextPredecessors = (%+v, %v)", destroyResp, err)
	}

	// Phase 1 succeeds: fences into RETIRING, closes DB, zeroes DEK!
	p1Resp, err := sec.RetireDatabase(ctx, &turingv1.RetireDatabaseRequest{
		Confirmed:               true,
		ClientKeyHolderQuiesced: true,
		PrepareOnly:             true,
	})
	if err != nil {
		t.Fatalf("Phase 1 RetireDatabase: %v", err)
	}
	if p1Resp.GetStatus().GetLifecycleState() != turingv1.DatabaseLifecycleState_DATABASE_LIFECYCLE_STATE_RETIRING {
		t.Fatalf("state after Phase 1 = %v, want RETIRING", p1Resp.GetStatus().GetLifecycleState())
	}
	if a.DatabaseSecurityService.HasLiveKeyMaterial() {
		t.Fatal("expected orchestrator DEK zeroed after Phase 1")
	}

	// Simulate crash mid-Phase-2 after primary wrapper was already unlinked (#9):
	_ = os.Remove(dbkey.PrimaryWrapperPath(dataDir))

	// Retry Phase 2: MUST complete cleanly using the verified retiring sentinel!
	p2Resp, err := sec.RetireDatabase(ctx, &turingv1.RetireDatabaseRequest{
		Confirmed:               true,
		ClientKeyHolderQuiesced: true,
		KekDestroyedInKeystore:  true,
		PrepareOnly:             false,
	})
	if err != nil {
		t.Fatalf("Phase 2 RetireDatabase crash recovery failed: %v", err)
	}
	if p2Resp.GetStatus().GetLifecycleState() != turingv1.DatabaseLifecycleState_DATABASE_LIFECYCLE_STATE_RETIRED {
		t.Fatalf("state after Phase 2 = %v, want RETIRED", p2Resp.GetStatus().GetLifecycleState())
	}
	if !p2Resp.GetReceipt().GetZeroLiveKeyHolders() {
		t.Fatalf("expected zero live key holders in Phase 2 receipt: %+v", p2Resp.GetReceipt())
	}
}
