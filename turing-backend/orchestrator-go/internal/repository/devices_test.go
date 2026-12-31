package repository

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

func newTestEd25519Keypair(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func random32Bytes(t *testing.T) []byte {
	t.Helper()
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		t.Fatal(err)
	}
	return buf
}

func TestDevicePairingLifecycleTokenAuthRefreshAndRevocation(t *testing.T) {
	repo := New(openTestDB(t))
	ctx := context.Background()
	base := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)

	rawCode := "tpc_secret-pairing-code"
	codeHash := HashDeviceSecret(rawCode)
	nonce := random32Bytes(t)

	challenge, err := repo.CreatePairingChallenge(ctx, CreatePairingChallengeInput{
		DisplayName:     "MacBook Pro",
		Scopes:          []string{DeviceScopeChat, DeviceScopeRead, DeviceScopeRead},
		PairingCodeHash: codeHash,
		ChallengeNonce:  nonce,
		Now:             base,
		ExpiresAt:       base.Add(5 * time.Minute),
	})
	if err != nil {
		t.Fatalf("CreatePairingChallenge: %v", err)
	}
	if !reflect.DeepEqual(challenge.Scopes, []string{DeviceScopeChat, DeviceScopeRead}) {
		t.Fatalf("canonical scopes = %v, want [chat read]", challenge.Scopes)
	}

	// Verify plaintext pairing code is never stored in SQLite.
	var storedHash string
	if err := repo.db.QueryRowContext(ctx, `SELECT pairing_code_hash FROM device_pairing_challenges WHERE id = ?`, challenge.ID).Scan(&storedHash); err != nil {
		t.Fatal(err)
	}
	if storedHash != codeHash || strings.Contains(storedHash, rawCode) {
		t.Fatalf("stored pairing_code_hash = %q, want sha256 %q", storedHash, codeHash)
	}

	pub, priv := newTestEd25519Keypair(t)
	sig := ed25519.Sign(priv, DevicePairingSignPayload(challenge.ID, challenge.ChallengeNonce, pub))
	rawToken1 := "tdt_initial-secret-token"
	tokenHash1 := HashDeviceSecret(rawToken1)

	// Wrong pairing code fails and does not consume the challenge.
	if _, err := repo.CompleteDevicePairing(ctx, CompleteDevicePairingInput{
		ChallengeID:     challenge.ID,
		PairingCodeHash: HashDeviceSecret("tpc_wrong-code"),
		PublicKey:       pub,
		Signature:       sig,
		TokenHash:       tokenHash1,
		Now:             base.Add(time.Minute),
		TokenExpiresAt:  base.Add(16 * time.Minute),
	}); !errors.Is(err, ErrDevicePairingCodeInvalid) {
		t.Fatalf("wrong pairing code error = %v, want ErrDevicePairingCodeInvalid", err)
	}

	// Bad signature fails cleanly.
	badSig := append([]byte(nil), sig...)
	badSig[0] ^= 0xff
	if _, err := repo.CompleteDevicePairing(ctx, CompleteDevicePairingInput{
		ChallengeID:     challenge.ID,
		PairingCodeHash: codeHash,
		PublicKey:       pub,
		Signature:       badSig,
		TokenHash:       tokenHash1,
		Now:             base.Add(time.Minute),
		TokenExpiresAt:  base.Add(16 * time.Minute),
	}); !errors.Is(err, ErrDeviceSignatureInvalid) {
		t.Fatalf("bad signature error = %v, want ErrDeviceSignatureInvalid", err)
	}

	// Valid completion pairs the device and mints a hashed token.
	paired, err := repo.CompleteDevicePairing(ctx, CompleteDevicePairingInput{
		ChallengeID:     challenge.ID,
		PairingCodeHash: codeHash,
		PublicKey:       pub,
		Signature:       sig,
		TokenHash:       tokenHash1,
		Now:             base.Add(time.Minute),
		TokenExpiresAt:  base.Add(16 * time.Minute),
	})
	if err != nil {
		t.Fatalf("CompleteDevicePairing: %v", err)
	}
	if paired.Device.Status != DeviceStatusActive || paired.Device.DisplayName != "MacBook Pro" {
		t.Fatalf("paired device = %+v", paired.Device)
	}

	// Replay of the same challenge is rejected as consumed.
	pub2, priv2 := newTestEd25519Keypair(t)
	sig2 := ed25519.Sign(priv2, DevicePairingSignPayload(challenge.ID, challenge.ChallengeNonce, pub2))
	if _, err := repo.CompleteDevicePairing(ctx, CompleteDevicePairingInput{
		ChallengeID:     challenge.ID,
		PairingCodeHash: codeHash,
		PublicKey:       pub2,
		Signature:       sig2,
		TokenHash:       HashDeviceSecret("tdt_replay"),
		Now:             base.Add(2 * time.Minute),
		TokenExpiresAt:  base.Add(17 * time.Minute),
	}); !errors.Is(err, ErrDeviceChallengeConsumed) {
		t.Fatalf("replayed challenge error = %v, want ErrDeviceChallengeConsumed", err)
	}

	// Plaintext token is never persisted in device_tokens or audit_logs.
	var storedTokenHash string
	if err := repo.db.QueryRowContext(ctx, `SELECT token_hash FROM device_tokens WHERE id = ?`, paired.Token.ID).Scan(&storedTokenHash); err != nil {
		t.Fatal(err)
	}
	if storedTokenHash != tokenHash1 || strings.Contains(storedTokenHash, rawToken1) {
		t.Fatalf("stored token_hash = %q, want sha256 %q", storedTokenHash, tokenHash1)
	}

	// Authenticate active token updates last_seen_at.
	authed, err := repo.AuthenticateDeviceToken(ctx, tokenHash1, base.Add(5*time.Minute))
	if err != nil {
		t.Fatalf("AuthenticateDeviceToken: %v", err)
	}
	if authed.DeviceID != paired.Device.ID || !reflect.DeepEqual(authed.Scopes, []string{DeviceScopeChat, DeviceScopeRead}) {
		t.Fatalf("authenticated = %+v", authed)
	}

	// Expired token is rejected fail-closed.
	if _, err := repo.AuthenticateDeviceToken(ctx, tokenHash1, base.Add(16*time.Minute)); !errors.Is(err, ErrDeviceTokenExpired) {
		t.Fatalf("expired token error = %v, want ErrDeviceTokenExpired", err)
	}

	// Refresh challenge + rotation mints a new token and revokes previous token.
	refreshNonce := random32Bytes(t)
	refreshChallenge, err := repo.CreateTokenRefreshChallenge(ctx, CreateRefreshChallengeInput{
		DeviceID:       paired.Device.ID,
		ChallengeNonce: refreshNonce,
		Now:            base.Add(17 * time.Minute),
		ExpiresAt:      base.Add(18 * time.Minute),
	})
	if err != nil {
		t.Fatalf("CreateTokenRefreshChallenge: %v", err)
	}
	refreshSig := ed25519.Sign(priv, DeviceRefreshSignPayload(paired.Device.ID, refreshChallenge.ID, refreshChallenge.ChallengeNonce, pub))
	tokenHash2 := HashDeviceSecret("tdt_rotated-token")
	rotated, err := repo.RefreshDeviceToken(ctx, RefreshDeviceTokenInput{
		DeviceID:             paired.Device.ID,
		ChallengeID:          refreshChallenge.ID,
		Signature:            refreshSig,
		TokenHash:            tokenHash2,
		RevokePreviousTokens: true,
		Now:                  base.Add(17*time.Minute + 10*time.Second),
		TokenExpiresAt:       base.Add(32 * time.Minute),
	})
	if err != nil {
		t.Fatalf("RefreshDeviceToken: %v", err)
	}
	if rotated.ID == paired.Token.ID {
		t.Fatal("rotated token reused previous token ID")
	}
	if _, err := repo.AuthenticateDeviceToken(ctx, tokenHash1, base.Add(10*time.Minute)); !errors.Is(err, ErrDeviceTokenRevoked) {
		t.Fatalf("previous token after rotation = %v, want ErrDeviceTokenRevoked", err)
	}
	if _, err := repo.AuthenticateDeviceToken(ctx, tokenHash2, base.Add(20*time.Minute)); err != nil {
		t.Fatalf("rotated token failed auth: %v", err)
	}

	// Immediate revocation rejects token auth AND future refresh challenges.
	revoked, err := repo.RevokeDevice(ctx, paired.Device.ID, "lost laptop", "client", "", base.Add(21*time.Minute))
	if err != nil {
		t.Fatalf("RevokeDevice: %v", err)
	}
	if revoked.Status != DeviceStatusRevoked || !revoked.RevokedAt.Valid || revoked.RevokedReason.String != "lost laptop" {
		t.Fatalf("revoked device = %+v", revoked)
	}
	if _, err := repo.AuthenticateDeviceToken(ctx, tokenHash2, base.Add(22*time.Minute)); !errors.Is(err, ErrDeviceRevoked) {
		t.Fatalf("revoked device token error = %v, want ErrDeviceRevoked", err)
	}
	if _, err := repo.CreateTokenRefreshChallenge(ctx, CreateRefreshChallengeInput{
		DeviceID:       paired.Device.ID,
		ChallengeNonce: random32Bytes(t),
		Now:            base.Add(22 * time.Minute),
		ExpiresAt:      base.Add(23 * time.Minute),
	}); !errors.Is(err, ErrDeviceRevoked) {
		t.Fatalf("refresh challenge for revoked device = %v, want ErrDeviceRevoked", err)
	}

	// ListDevices filters revoked devices unless requested.
	activeOnly, err := repo.ListDevices(ctx, false)
	if err != nil || len(activeOnly) != 0 {
		t.Fatalf("active devices = %+v, err = %v", activeOnly, err)
	}
	allDevices, err := repo.ListDevices(ctx, true)
	if err != nil || len(allDevices) != 1 || allDevices[0].ID != paired.Device.ID {
		t.Fatalf("all devices = %+v, err = %v", allDevices, err)
	}

	// Audit rows exist and never contain plaintext secrets.
	var auditActions []string
	rows, err := repo.db.QueryContext(ctx, `SELECT action, COALESCE(payload_json, '') FROM audit_logs ORDER BY rowid ASC`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var action, payload string
		if err := rows.Scan(&action, &payload); err != nil {
			t.Fatal(err)
		}
		auditActions = append(auditActions, action)
		for _, secret := range []string{rawCode, rawToken1, "tdt_rotated-token", tokenHash1, tokenHash2, codeHash} {
			if strings.Contains(payload, secret) {
				t.Fatalf("audit action %q leaked secret material in payload: %s", action, payload)
			}
		}
	}
	wantActions := []string{"device.paired", "device.token.issued", "device.token.issued", "device.revoked"}
	if !reflect.DeepEqual(auditActions, wantActions) {
		t.Fatalf("audit actions = %v, want %v", auditActions, wantActions)
	}
}

func TestDevicePairingRejectsExpiredExhaustedAndDuplicatePublicKey(t *testing.T) {
	repo := New(openTestDB(t))
	ctx := context.Background()
	base := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)

	// Expired challenge fails.
	chExpired, err := repo.CreatePairingChallenge(ctx, CreatePairingChallengeInput{
		DisplayName:     "Expired",
		Scopes:          []string{DeviceScopeRead},
		PairingCodeHash: HashDeviceSecret("code-1"),
		ChallengeNonce:  random32Bytes(t),
		Now:             base,
		ExpiresAt:       base.Add(time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	pub, priv := newTestEd25519Keypair(t)
	sig := ed25519.Sign(priv, DevicePairingSignPayload(chExpired.ID, chExpired.ChallengeNonce, pub))
	if _, err := repo.CompleteDevicePairing(ctx, CompleteDevicePairingInput{
		ChallengeID:     chExpired.ID,
		PairingCodeHash: HashDeviceSecret("code-1"),
		PublicKey:       pub,
		Signature:       sig,
		TokenHash:       HashDeviceSecret("tok-1"),
		Now:             base.Add(2 * time.Minute),
		TokenExpiresAt:  base.Add(17 * time.Minute),
	}); !errors.Is(err, ErrDeviceChallengeExpired) {
		t.Fatalf("expired challenge = %v, want ErrDeviceChallengeExpired", err)
	}

	// Exhausting failed attempts burns the challenge even if the real code arrives later.
	chBurn, err := repo.CreatePairingChallenge(ctx, CreatePairingChallengeInput{
		DisplayName:     "Burned",
		Scopes:          []string{DeviceScopeRead},
		PairingCodeHash: HashDeviceSecret("real-code"),
		ChallengeNonce:  random32Bytes(t),
		Now:             base,
		ExpiresAt:       base.Add(5 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	sigBurn := ed25519.Sign(priv, DevicePairingSignPayload(chBurn.ID, chBurn.ChallengeNonce, pub))
	for i := 0; i < MaxDeviceChallengeFailedAttempts; i++ {
		if _, err := repo.CompleteDevicePairing(ctx, CompleteDevicePairingInput{
			ChallengeID:     chBurn.ID,
			PairingCodeHash: HashDeviceSecret("wrong"),
			PublicKey:       pub,
			Signature:       sigBurn,
			TokenHash:       HashDeviceSecret("tok-burn"),
			Now:             base.Add(time.Second),
			TokenExpiresAt:  base.Add(10 * time.Minute),
		}); !errors.Is(err, ErrDevicePairingCodeInvalid) {
			t.Fatalf("attempt %d err = %v, want ErrDevicePairingCodeInvalid", i, err)
		}
	}
	if _, err := repo.CompleteDevicePairing(ctx, CompleteDevicePairingInput{
		ChallengeID:     chBurn.ID,
		PairingCodeHash: HashDeviceSecret("real-code"),
		PublicKey:       pub,
		Signature:       sigBurn,
		TokenHash:       HashDeviceSecret("tok-burn"),
		Now:             base.Add(2 * time.Second),
		TokenExpiresAt:  base.Add(10 * time.Minute),
	}); !errors.Is(err, ErrDeviceChallengeExhausted) {
		t.Fatalf("post-exhaustion err = %v, want ErrDeviceChallengeExhausted", err)
	}

	// Duplicate public key across two pairing challenges is rejected.
	ch1, err := repo.CreatePairingChallenge(ctx, CreatePairingChallengeInput{
		DisplayName:     "First",
		Scopes:          []string{DeviceScopeRead},
		PairingCodeHash: HashDeviceSecret("dup-1"),
		ChallengeNonce:  random32Bytes(t),
		Now:             base,
		ExpiresAt:       base.Add(5 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CompleteDevicePairing(ctx, CompleteDevicePairingInput{
		ChallengeID:     ch1.ID,
		PairingCodeHash: HashDeviceSecret("dup-1"),
		PublicKey:       pub,
		Signature:       ed25519.Sign(priv, DevicePairingSignPayload(ch1.ID, ch1.ChallengeNonce, pub)),
		TokenHash:       HashDeviceSecret("tok-dup-1"),
		Now:             base.Add(time.Second),
		TokenExpiresAt:  base.Add(10 * time.Minute),
	}); err != nil {
		t.Fatal(err)
	}
	ch2, err := repo.CreatePairingChallenge(ctx, CreatePairingChallengeInput{
		DisplayName:     "Second",
		Scopes:          []string{DeviceScopeRead},
		PairingCodeHash: HashDeviceSecret("dup-2"),
		ChallengeNonce:  random32Bytes(t),
		Now:             base,
		ExpiresAt:       base.Add(5 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CompleteDevicePairing(ctx, CompleteDevicePairingInput{
		ChallengeID:     ch2.ID,
		PairingCodeHash: HashDeviceSecret("dup-2"),
		PublicKey:       pub,
		Signature:       ed25519.Sign(priv, DevicePairingSignPayload(ch2.ID, ch2.ChallengeNonce, pub)),
		TokenHash:       HashDeviceSecret("tok-dup-2"),
		Now:             base.Add(2 * time.Second),
		TokenExpiresAt:  base.Add(10 * time.Minute),
	}); !errors.Is(err, ErrDevicePublicKeyExists) {
		t.Fatalf("duplicate pubkey err = %v, want ErrDevicePublicKeyExists", err)
	}

	// Purge removes aged expired challenges/tokens while keeping durable device rows.
	purged, err := repo.PurgeExpiredDeviceAuthState(ctx, base.Add(48*time.Hour))
	if err != nil {
		t.Fatalf("PurgeExpiredDeviceAuthState: %v", err)
	}
	if purged < 3 {
		t.Fatalf("purged = %d, want at least 3 aged rows", purged)
	}
	devices, err := repo.ListDevices(ctx, true)
	if err != nil || len(devices) != 1 {
		t.Fatalf("devices after purge = %+v, err = %v", devices, err)
	}
}

func TestDeviceOwnerDisplayNameWinsAndBlankNameRefused(t *testing.T) {
	repo := New(openTestDB(t))
	ctx := context.Background()
	base := time.Date(2026, 12, 31, 13, 0, 0, 0, time.UTC)

	// Owner-chosen name wins even when remote device submits a different name.
	chOwner, err := repo.CreatePairingChallenge(ctx, CreatePairingChallengeInput{
		DisplayName:     "Alice's iPad",
		Scopes:          []string{DeviceScopeRead},
		PairingCodeHash: HashDeviceSecret("owner-code"),
		ChallengeNonce:  random32Bytes(t),
		Now:             base,
		ExpiresAt:       base.Add(5 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	pub1, priv1 := newTestEd25519Keypair(t)
	paired, err := repo.CompleteDevicePairing(ctx, CompleteDevicePairingInput{
		ChallengeID:     chOwner.ID,
		PairingCodeHash: HashDeviceSecret("owner-code"),
		DisplayName:     "Spoofed Owner MacBook",
		PublicKey:       pub1,
		Signature:       ed25519.Sign(priv1, DevicePairingSignPayload(chOwner.ID, chOwner.ChallengeNonce, pub1)),
		TokenHash:       HashDeviceSecret("tok-owner"),
		Now:             base.Add(time.Second),
		TokenExpiresAt:  base.Add(15 * time.Minute),
	})
	if err != nil {
		t.Fatalf("CompleteDevicePairing: %v", err)
	}
	if paired.Device.DisplayName != "Alice's iPad" {
		t.Fatalf("display_name = %q, want owner's %q", paired.Device.DisplayName, "Alice's iPad")
	}

	// Blank name in both challenge and completion returns ErrDeviceDisplayNameRequired.
	chBlank, err := repo.CreatePairingChallenge(ctx, CreatePairingChallengeInput{
		DisplayName:     "",
		Scopes:          []string{DeviceScopeRead},
		PairingCodeHash: HashDeviceSecret("blank-code"),
		ChallengeNonce:  random32Bytes(t),
		Now:             base,
		ExpiresAt:       base.Add(5 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	pub2, priv2 := newTestEd25519Keypair(t)
	if _, err := repo.CompleteDevicePairing(ctx, CompleteDevicePairingInput{
		ChallengeID:     chBlank.ID,
		PairingCodeHash: HashDeviceSecret("blank-code"),
		DisplayName:     "",
		PublicKey:       pub2,
		Signature:       ed25519.Sign(priv2, DevicePairingSignPayload(chBlank.ID, chBlank.ChallengeNonce, pub2)),
		TokenHash:       HashDeviceSecret("tok-blank"),
		Now:             base.Add(time.Second),
		TokenExpiresAt:  base.Add(15 * time.Minute),
	}); !errors.Is(err, ErrDeviceDisplayNameRequired) {
		t.Fatalf("blank display_name err = %v, want ErrDeviceDisplayNameRequired", err)
	}
}

func TestDeviceRefreshNegativePathsLimitAndRevokeBurnsChallenges(t *testing.T) {
	repo := New(openTestDB(t))
	ctx := context.Background()
	base := time.Date(2026, 12, 31, 14, 0, 0, 0, time.UTC)

	pair := func(name, code, tok string) (CompleteDevicePairingResult, ed25519.PublicKey, ed25519.PrivateKey) {
		ch, err := repo.CreatePairingChallenge(ctx, CreatePairingChallengeInput{
			DisplayName:     name,
			Scopes:          []string{DeviceScopeRead},
			PairingCodeHash: HashDeviceSecret(code),
			ChallengeNonce:  random32Bytes(t),
			Now:             base,
			ExpiresAt:       base.Add(5 * time.Minute),
		})
		if err != nil {
			t.Fatal(err)
		}
		pub, priv := newTestEd25519Keypair(t)
		res, err := repo.CompleteDevicePairing(ctx, CompleteDevicePairingInput{
			ChallengeID:     ch.ID,
			PairingCodeHash: HashDeviceSecret(code),
			PublicKey:       pub,
			Signature:       ed25519.Sign(priv, DevicePairingSignPayload(ch.ID, ch.ChallengeNonce, pub)),
			TokenHash:       HashDeviceSecret(tok),
			Now:             base.Add(time.Second),
			TokenExpiresAt:  base.Add(15 * time.Minute),
		})
		if err != nil {
			t.Fatal(err)
		}
		return res, pub, priv
	}

	devA, pubA, privA := pair("Device A", "code-a", "tok-a1")
	devB, pubB, privB := pair("Device B", "code-b", "tok-b1")

	// Pending refresh challenge cap: 3 allowed, 4th refused with ErrDeviceRefreshChallengeLimit.
	var challenges []DeviceChallenge
	for i := 0; i < MaxPendingRefreshChallengesPerDevice; i++ {
		ch, err := repo.CreateTokenRefreshChallenge(ctx, CreateRefreshChallengeInput{
			DeviceID:       devA.Device.ID,
			ChallengeNonce: random32Bytes(t),
			Now:            base.Add(2 * time.Second),
			ExpiresAt:      base.Add(62 * time.Second),
		})
		if err != nil {
			t.Fatalf("refresh challenge %d: %v", i, err)
		}
		challenges = append(challenges, ch)
	}
	if _, err := repo.CreateTokenRefreshChallenge(ctx, CreateRefreshChallengeInput{
		DeviceID:       devA.Device.ID,
		ChallengeNonce: random32Bytes(t),
		Now:            base.Add(3 * time.Second),
		ExpiresAt:      base.Add(63 * time.Second),
	}); !errors.Is(err, ErrDeviceRefreshChallengeLimit) {
		t.Fatalf("4th pending refresh err = %v, want ErrDeviceRefreshChallengeLimit", err)
	}

	// Cross-device challenge theft: device B presenting device A's challenge fails.
	if _, err := repo.RefreshDeviceToken(ctx, RefreshDeviceTokenInput{
		DeviceID:       devB.Device.ID,
		ChallengeID:    challenges[0].ID,
		Signature:      ed25519.Sign(privB, DeviceRefreshSignPayload(devB.Device.ID, challenges[0].ID, challenges[0].ChallengeNonce, pubB)),
		TokenHash:      HashDeviceSecret("tok-stolen"),
		Now:            base.Add(4 * time.Second),
		TokenExpiresAt: base.Add(20 * time.Minute),
	}); !errors.Is(err, ErrDeviceChallengeNotFound) {
		t.Fatalf("cross-device refresh err = %v, want ErrDeviceChallengeNotFound", err)
	}

	// Bad refresh signatures exhaust challenge attempts.
	badSig := make([]byte, ed25519.SignatureSize)
	for i := 0; i < MaxDeviceChallengeFailedAttempts; i++ {
		if _, err := repo.RefreshDeviceToken(ctx, RefreshDeviceTokenInput{
			DeviceID:       devA.Device.ID,
			ChallengeID:    challenges[0].ID,
			Signature:      badSig,
			TokenHash:      HashDeviceSecret("tok-bad"),
			Now:            base.Add(5 * time.Second),
			TokenExpiresAt: base.Add(20 * time.Minute),
		}); !errors.Is(err, ErrDeviceSignatureInvalid) {
			t.Fatalf("bad refresh attempt %d err = %v, want ErrDeviceSignatureInvalid", i, err)
		}
	}
	validSig0 := ed25519.Sign(privA, DeviceRefreshSignPayload(devA.Device.ID, challenges[0].ID, challenges[0].ChallengeNonce, pubA))
	if _, err := repo.RefreshDeviceToken(ctx, RefreshDeviceTokenInput{
		DeviceID:       devA.Device.ID,
		ChallengeID:    challenges[0].ID,
		Signature:      validSig0,
		TokenHash:      HashDeviceSecret("tok-after-exhaust"),
		Now:            base.Add(6 * time.Second),
		TokenExpiresAt: base.Add(20 * time.Minute),
	}); !errors.Is(err, ErrDeviceChallengeExhausted) {
		t.Fatalf("exhausted refresh err = %v, want ErrDeviceChallengeExhausted", err)
	}

	// RevokePreviousTokens=false leaves prior token valid; replay of same refresh challenge fails.
	validSig1 := ed25519.Sign(privA, DeviceRefreshSignPayload(devA.Device.ID, challenges[1].ID, challenges[1].ChallengeNonce, pubA))
	if _, err := repo.RefreshDeviceToken(ctx, RefreshDeviceTokenInput{
		DeviceID:             devA.Device.ID,
		ChallengeID:          challenges[1].ID,
		Signature:            validSig1,
		TokenHash:            HashDeviceSecret("tok-a2"),
		RevokePreviousTokens: false,
		Now:                  base.Add(10 * time.Second),
		TokenExpiresAt:       base.Add(25 * time.Minute),
	}); err != nil {
		t.Fatalf("RefreshDeviceToken keep-previous: %v", err)
	}
	if _, err := repo.AuthenticateDeviceToken(ctx, HashDeviceSecret("tok-a1"), base.Add(15*time.Second)); err != nil {
		t.Fatalf("earlier token should remain valid when RevokePreviousTokens=false: %v", err)
	}
	if _, err := repo.RefreshDeviceToken(ctx, RefreshDeviceTokenInput{
		DeviceID:       devA.Device.ID,
		ChallengeID:    challenges[1].ID,
		Signature:      validSig1,
		TokenHash:      HashDeviceSecret("tok-a-replay"),
		Now:            base.Add(11 * time.Second),
		TokenExpiresAt: base.Add(25 * time.Minute),
	}); !errors.Is(err, ErrDeviceChallengeConsumed) {
		t.Fatalf("replayed refresh err = %v, want ErrDeviceChallengeConsumed", err)
	}

	// Expired refresh challenge fails.
	validSig2 := ed25519.Sign(privA, DeviceRefreshSignPayload(devA.Device.ID, challenges[2].ID, challenges[2].ChallengeNonce, pubA))
	if _, err := repo.RefreshDeviceToken(ctx, RefreshDeviceTokenInput{
		DeviceID:       devA.Device.ID,
		ChallengeID:    challenges[2].ID,
		Signature:      validSig2,
		TokenHash:      HashDeviceSecret("tok-a-exp"),
		Now:            base.Add(2 * time.Minute),
		TokenExpiresAt: base.Add(25 * time.Minute),
	}); !errors.Is(err, ErrDeviceChallengeExpired) {
		t.Fatalf("expired refresh err = %v, want ErrDeviceChallengeExpired", err)
	}

	// RevokeDevice marks outstanding refresh challenges consumed.
	chBeforeRevoke, err := repo.CreateTokenRefreshChallenge(ctx, CreateRefreshChallengeInput{
		DeviceID:       devB.Device.ID,
		ChallengeNonce: random32Bytes(t),
		Now:            base.Add(10 * time.Second),
		ExpiresAt:      base.Add(70 * time.Second),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.RevokeDevice(ctx, devB.Device.ID, "done", "device", devA.Device.ID, base.Add(20*time.Second)); err != nil {
		t.Fatal(err)
	}
	var consumedAt string
	if err := repo.db.QueryRowContext(ctx, `SELECT COALESCE(consumed_at, '') FROM device_pairing_challenges WHERE id = ?`, chBeforeRevoke.ID).Scan(&consumedAt); err != nil {
		t.Fatal(err)
	}
	if consumedAt == "" {
		t.Fatal("RevokeDevice did not mark pending refresh challenge consumed")
	}
}

func TestPurgePreservesLiveAndGraceWindowRowsAndRespectsBatchCap(t *testing.T) {
	repo := New(openTestDB(t))
	ctx := context.Background()
	now := time.Date(2026, 12, 31, 20, 0, 0, 0, time.UTC)

	// Pair a live device with a live token (expires at now+15m).
	chPair, err := repo.CreatePairingChallenge(ctx, CreatePairingChallengeInput{
		DisplayName:     "Live Device",
		Scopes:          []string{DeviceScopeRead},
		PairingCodeHash: HashDeviceSecret("live-pair"),
		ChallengeNonce:  random32Bytes(t),
		Now:             now.Add(-5 * time.Minute),
		ExpiresAt:       now,
	})
	if err != nil {
		t.Fatal(err)
	}
	pub, priv := newTestEd25519Keypair(t)
	liveTokHash := HashDeviceSecret("tdt_live-token")
	paired, err := repo.CompleteDevicePairing(ctx, CompleteDevicePairingInput{
		ChallengeID:     chPair.ID,
		PairingCodeHash: HashDeviceSecret("live-pair"),
		PublicKey:       pub,
		Signature:       ed25519.Sign(priv, DevicePairingSignPayload(chPair.ID, chPair.ChallengeNonce, pub)),
		TokenHash:       liveTokHash,
		Now:             now.Add(-4 * time.Minute),
		TokenExpiresAt:  now.Add(15 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}

	// Unexpired pairing challenge + recently expired challenge inside the 1h grace window.
	liveCh, err := repo.CreatePairingChallenge(ctx, CreatePairingChallengeInput{
		DisplayName:     "Pending",
		Scopes:          []string{DeviceScopeRead},
		PairingCodeHash: HashDeviceSecret("pending-code"),
		ChallengeNonce:  random32Bytes(t),
		Now:             now.Add(-time.Minute),
		ExpiresAt:       now.Add(4 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	graceCh, err := repo.CreatePairingChallenge(ctx, CreatePairingChallengeInput{
		DisplayName:     "Grace",
		Scopes:          []string{DeviceScopeRead},
		PairingCodeHash: HashDeviceSecret("grace-code"),
		ChallengeNonce:  random32Bytes(t),
		Now:             now.Add(-40 * time.Minute),
		ExpiresAt:       now.Add(-30 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}

	// Seed MaxDevicePurgeBatch + 5 aged expired challenges (older than 1h).
	agedTotal := MaxDevicePurgeBatch + 5
	for i := 0; i < agedTotal; i++ {
		if _, err := repo.CreatePairingChallenge(ctx, CreatePairingChallengeInput{
			DisplayName:     "Aged",
			Scopes:          []string{DeviceScopeRead},
			PairingCodeHash: HashDeviceSecret("aged-code"),
			ChallengeNonce:  random32Bytes(t),
			Now:             now.Add(-3 * time.Hour),
			ExpiresAt:       now.Add(-2 * time.Hour),
		}); err != nil {
			t.Fatal(err)
		}
	}

	// First pass deletes exactly MaxDevicePurgeBatch aged challenges and leaves live + grace + 5 overflow rows.
	deleted1, err := repo.PurgeExpiredDeviceAuthState(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if deleted1 != MaxDevicePurgeBatch {
		t.Fatalf("first purge deleted = %d, want batch cap %d", deleted1, MaxDevicePurgeBatch)
	}
	// Second pass clears the remaining 5 aged rows without touching live/grace rows.
	deleted2, err := repo.PurgeExpiredDeviceAuthState(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if deleted2 != 5 {
		t.Fatalf("second purge deleted = %d, want 5", deleted2)
	}

	// Live token, live challenge, and grace-window challenge must all survive.
	if _, err := repo.AuthenticateDeviceToken(ctx, liveTokHash, now); err != nil {
		t.Fatalf("live token did not survive purge: %v", err)
	}
	for _, id := range []string{liveCh.ID, graceCh.ID} {
		var count int
		if err := repo.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM device_pairing_challenges WHERE id = ?`, id).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("challenge %s was prematurely purged", id)
		}
	}
	if !repo.IsDeviceTokenActive(ctx, paired.Device.ID, paired.Token.ID) {
		t.Fatal("IsDeviceTokenActive returned false for live token")
	}
}
