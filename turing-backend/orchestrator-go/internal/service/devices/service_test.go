package devices

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/auth"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func newTestDeviceService(t *testing.T) (*Server, *[]auth.Failure, *time.Time) {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "turing.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.ApplyMigrations(context.Background(), database); err != nil {
		t.Fatal(err)
	}
	var failures []auth.Failure
	now := time.Date(2026, 12, 31, 14, 0, 0, 0, time.UTC)
	svc := New(repository.New(database), func(_ context.Context, failure auth.Failure) error {
		failures = append(failures, failure)
		return nil
	})
	svc.SetClock(func() time.Time { return now })
	return svc, &failures, &now
}

func TestDeviceServiceEndToEndPairingScopesRefreshAndRevocation(t *testing.T) {
	svc, failures, now := newTestDeviceService(t)
	ctx := context.Background()

	// Create pairing challenge with explicit read-only scope.
	ch, err := svc.CreatePairingChallenge(ctx, &turingv1.CreatePairingChallengeRequest{
		DisplayName: "iPad mini",
		Scopes:      []turingv1.DeviceScope{turingv1.DeviceScope_DEVICE_SCOPE_READ},
		TtlSeconds:  120,
	})
	if err != nil {
		t.Fatalf("CreatePairingChallenge: %v", err)
	}
	if !strings.HasPrefix(ch.GetPairingCode(), pairingCodePrefix) || len(ch.GetChallengeNonce()) != 32 {
		t.Fatalf("unexpected challenge shape: id=%q nonce=%d", ch.GetChallengeId(), len(ch.GetChallengeNonce()))
	}

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	// Cross-domain transcript (refresh signature submitted to CompletePairing) fails closed.
	wrongDomainSig := ed25519.Sign(priv, repository.DeviceRefreshSignPayload("dev_fake", ch.GetChallengeId(), ch.GetChallengeNonce(), pub))
	if _, err := svc.CompletePairing(ctx, &turingv1.CompletePairingRequest{
		ChallengeId: ch.GetChallengeId(),
		PairingCode: ch.GetPairingCode(),
		PublicKey:   pub,
		Signature:   wrongDomainSig,
	}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("wrong domain signature = %v, want Unauthenticated", err)
	}
	if len(*failures) != 1 || (*failures)[0].Reason != "invalid_signature" {
		t.Fatalf("failure audit = %+v", *failures)
	}
	*failures = nil

	// Valid pairing succeeds and issues a short-lived tdt_ token.
	pairSig := ed25519.Sign(priv, repository.DevicePairingSignPayload(ch.GetChallengeId(), ch.GetChallengeNonce(), pub))
	paired, err := svc.CompletePairing(ctx, &turingv1.CompletePairingRequest{
		ChallengeId: ch.GetChallengeId(),
		PairingCode: ch.GetPairingCode(),
		PublicKey:   pub,
		Signature:   pairSig,
	})
	if err != nil {
		t.Fatalf("CompletePairing: %v", err)
	}
	if !strings.HasPrefix(paired.GetAccessToken(), deviceTokenPrefix) {
		t.Fatalf("unexpected token prefix")
	}
	deviceID := paired.GetDevice().GetDeviceId()

	// AuthenticateBearer accepts in-scope read methods, rejects out-of-scope chat/admin/internal methods.
	okRes := svc.AuthenticateBearer(ctx, paired.GetAccessToken(), turingv1.HealthService_Check_FullMethodName)
	if okRes.Status != auth.DeviceAuthOK || okRes.Principal.DeviceID != deviceID {
		t.Fatalf("read auth = %+v", okRes)
	}
	deniedRes := svc.AuthenticateBearer(ctx, paired.GetAccessToken(), turingv1.ChatService_SendMessage_FullMethodName)
	if deniedRes.Status != auth.DeviceAuthPermissionDenied || deniedRes.Reason != "scope_denied" {
		t.Fatalf("chat auth on read-only device = %+v", deniedRes)
	}
	internalRes := svc.AuthenticateBearer(ctx, paired.GetAccessToken(), turingv1.ApprovalService_ConsumeApproval_FullMethodName)
	if internalRes.Status != auth.DeviceAuthPermissionDenied || internalRes.Reason != "scope_denied" {
		t.Fatalf("internal method auth on device = %+v", internalRes)
	}

	// Advance clock past token TTL -> AuthenticateBearer rejects as token_expired.
	*now = now.Add(DefaultDeviceTokenTTL + time.Second)
	expRes := svc.AuthenticateBearer(ctx, paired.GetAccessToken(), turingv1.HealthService_Check_FullMethodName)
	if expRes.Status != auth.DeviceAuthUnauthenticated || expRes.Reason != "token_expired" || expRes.Principal.DeviceID != deviceID {
		t.Fatalf("expired auth = %+v", expRes)
	}

	// Device rotates its token using Ed25519 challenge signing even after previous token expired.
	refreshCh, err := svc.RequestTokenRefreshChallenge(ctx, &turingv1.RequestTokenRefreshChallengeRequest{DeviceId: deviceID})
	if err != nil {
		t.Fatalf("RequestTokenRefreshChallenge: %v", err)
	}
	refreshSig := ed25519.Sign(priv, repository.DeviceRefreshSignPayload(deviceID, refreshCh.GetChallengeId(), refreshCh.GetChallengeNonce(), pub))
	refreshed, err := svc.RefreshDeviceToken(ctx, &turingv1.RefreshDeviceTokenRequest{
		DeviceId:             deviceID,
		ChallengeId:          refreshCh.GetChallengeId(),
		Signature:            refreshSig,
		RevokePreviousTokens: true,
	})
	if err != nil {
		t.Fatalf("RefreshDeviceToken: %v", err)
	}
	if !reflect.DeepEqual(refreshed.GetScopes(), []turingv1.DeviceScope{turingv1.DeviceScope_DEVICE_SCOPE_READ}) {
		t.Fatalf("refreshed scopes = %v", refreshed.GetScopes())
	}
	if res := svc.AuthenticateBearer(ctx, refreshed.GetAccessToken(), turingv1.HealthService_Check_FullMethodName); res.Status != auth.DeviceAuthOK {
		t.Fatalf("rotated token auth = %+v", res)
	}

	// Revocation immediately rejects the live rotated token and subsequent refresh attempts.
	revResp, err := svc.RevokeDevice(ctx, &turingv1.RevokeDeviceRequest{
		DeviceId: deviceID,
		Reason:   "retired",
	})
	if err != nil {
		t.Fatalf("RevokeDevice: %v", err)
	}
	if revResp.GetDevice().GetStatus() != turingv1.DeviceStatus_DEVICE_STATUS_REVOKED {
		t.Fatalf("revoked status = %v", revResp.GetDevice().GetStatus())
	}
	revAuth := svc.AuthenticateBearer(ctx, refreshed.GetAccessToken(), turingv1.HealthService_Check_FullMethodName)
	if revAuth.Status != auth.DeviceAuthUnauthenticated || revAuth.Reason != "device_revoked" {
		t.Fatalf("revoked token auth = %+v", revAuth)
	}
	if _, err := svc.RequestTokenRefreshChallenge(ctx, &turingv1.RequestTokenRefreshChallengeRequest{DeviceId: deviceID}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("refresh after revoke = %v, want Unauthenticated", err)
	}
}

func TestCreatePairingChallengeValidationAndDefaults(t *testing.T) {
	svc, _, _ := newTestDeviceService(t)
	ctx := context.Background()

	// Empty scopes defaults to READ, CHAT, APPROVALS (never DEVICES_MANAGE or WORKSPACE).
	ch, err := svc.CreatePairingChallenge(ctx, &turingv1.CreatePairingChallengeRequest{})
	if err != nil {
		t.Fatalf("default challenge: %v", err)
	}
	for _, scope := range ch.GetScopes() {
		if scope == turingv1.DeviceScope_DEVICE_SCOPE_DEVICES_MANAGE || scope == turingv1.DeviceScope_DEVICE_SCOPE_WORKSPACE {
			t.Fatalf("default pairing scopes must not grant privileged scope %v", scope)
		}
	}

	// Out-of-bounds TTL rejected.
	for _, ttl := range []int32{10, 901, -5} {
		if _, err := svc.CreatePairingChallenge(ctx, &turingv1.CreatePairingChallengeRequest{TtlSeconds: ttl}); status.Code(err) != codes.InvalidArgument {
			t.Fatalf("ttl %d error = %v, want InvalidArgument", ttl, err)
		}
	}

	// Unspecified scope rejected.
	if _, err := svc.CreatePairingChallenge(ctx, &turingv1.CreatePairingChallengeRequest{
		Scopes: []turingv1.DeviceScope{turingv1.DeviceScope_DEVICE_SCOPE_UNSPECIFIED},
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("unspecified scope err = %v, want InvalidArgument", err)
	}
}

func TestDeviceCannotEscalateScopesViaCreatePairingChallenge(t *testing.T) {
	svc, failures, _ := newTestDeviceService(t)

	// Device principal with ONLY devices:manage and read.
	limitedDeviceCtx := auth.WithPrincipal(context.Background(), auth.Principal{
		Kind:     auth.PrincipalDevice,
		DeviceID: "dev_mgr",
		TokenID:  "dtok_mgr",
		Scopes:   []string{repository.DeviceScopeDevicesManage, repository.DeviceScopeRead},
	})

	// Requesting WORKSPACE must fail with PermissionDenied + scope_escalation audit.
	if _, err := svc.CreatePairingChallenge(limitedDeviceCtx, &turingv1.CreatePairingChallengeRequest{
		DisplayName: "Escalated",
		Scopes:      []turingv1.DeviceScope{turingv1.DeviceScope_DEVICE_SCOPE_WORKSPACE},
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("workspace escalation err = %v, want PermissionDenied", err)
	}
	if len(*failures) != 1 || (*failures)[0].Reason != "scope_escalation" || (*failures)[0].DeviceID != "dev_mgr" {
		t.Fatalf("escalation audit = %+v", *failures)
	}
	*failures = nil

	// Empty scopes defaults to {read, chat, approvals}, which includes chat/approvals this device lacks -> PermissionDenied.
	if _, err := svc.CreatePairingChallenge(limitedDeviceCtx, &turingv1.CreatePairingChallengeRequest{
		DisplayName: "DefaultEscalation",
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("default scopes escalation err = %v, want PermissionDenied", err)
	}

	// Subset of held scopes ({read}) succeeds.
	if ch, err := svc.CreatePairingChallenge(limitedDeviceCtx, &turingv1.CreatePairingChallengeRequest{
		DisplayName: "ReadOnlySubordinate",
		Scopes:      []turingv1.DeviceScope{turingv1.DeviceScope_DEVICE_SCOPE_READ},
	}); err != nil || ch.GetChallengeId() == "" {
		t.Fatalf("subset challenge = %v, %v", ch, err)
	}
}

func TestDeviceServiceMissingDisplayNameBadTokensAndInfraUnavailable(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "turing.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := db.ApplyMigrations(context.Background(), database); err != nil {
		t.Fatal(err)
	}
	repo := repository.New(database)
	var failures []auth.Failure
	svc := New(repo, func(_ context.Context, failure auth.Failure) error {
		failures = append(failures, failure)
		return nil
	})
	ctx := context.Background()

	// Missing display_name in both challenge and completion -> InvalidArgument.
	ch, err := svc.CreatePairingChallenge(ctx, &turingv1.CreatePairingChallengeRequest{
		Scopes: []turingv1.DeviceScope{turingv1.DeviceScope_DEVICE_SCOPE_READ},
	})
	if err != nil {
		t.Fatal(err)
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CompletePairing(ctx, &turingv1.CompletePairingRequest{
		ChallengeId: ch.GetChallengeId(),
		PairingCode: ch.GetPairingCode(),
		PublicKey:   pub,
		Signature:   ed25519.Sign(priv, repository.DevicePairingSignPayload(ch.GetChallengeId(), ch.GetChallengeNonce(), pub)),
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("missing display_name err = %v, want InvalidArgument", err)
	}

	// Empty, non-tdt_, and oversized tokens fail closed without touching DB.
	for _, bad := range []string{"", "client-key", "tdt_" + strings.Repeat("a", maxBearerTokenBytes)} {
		res := svc.AuthenticateBearer(ctx, bad, turingv1.HealthService_Check_FullMethodName)
		if res.Status != auth.DeviceAuthUnauthenticated || res.Reason != "token_unknown" {
			t.Fatalf("bad token %q res = %+v", bad, res)
		}
	}

	// Pair a real device and verify RevokeDevice by a device principal records actor_type='device'.
	paired, err := svc.CompletePairing(ctx, &turingv1.CompletePairingRequest{
		ChallengeId: ch.GetChallengeId(),
		PairingCode: ch.GetPairingCode(),
		DisplayName: "Remote",
		PublicKey:   pub,
		Signature:   ed25519.Sign(priv, repository.DevicePairingSignPayload(ch.GetChallengeId(), ch.GetChallengeNonce(), pub)),
	})
	if err != nil {
		t.Fatal(err)
	}
	revokerCtx := auth.WithPrincipal(ctx, auth.Principal{Kind: auth.PrincipalDevice, DeviceID: "dev_admin"})
	if _, err := svc.RevokeDevice(revokerCtx, &turingv1.RevokeDeviceRequest{
		DeviceId: paired.GetDevice().GetDeviceId(),
		Reason:   "rotated",
	}); err != nil {
		t.Fatal(err)
	}
	var actorType, actorID string
	if err := database.QueryRowContext(ctx, `SELECT actor_type, actor_id FROM audit_logs WHERE action = 'device.revoked' AND target = ?`, paired.GetDevice().GetDeviceId()).Scan(&actorType, &actorID); err != nil {
		t.Fatal(err)
	}
	if actorType != "device" || actorID != "dev_admin" {
		t.Fatalf("device.revoked actor = %q/%q, want device/dev_admin", actorType, actorID)
	}

	// Closed DB returns DeviceAuthUnavailable (never falsely misreported as token_unknown).
	_ = database.Close()
	res := svc.AuthenticateBearer(ctx, paired.GetAccessToken(), turingv1.HealthService_Check_FullMethodName)
	if res.Status != auth.DeviceAuthUnavailable {
		t.Fatalf("closed DB auth status = %+v, want DeviceAuthUnavailable", res)
	}
}
