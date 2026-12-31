package dbkey

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestKeyHygieneDomainSeparationAndZeroization(t *testing.T) {
	k, err := GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	hexBytes, err := k.HexBytes()
	if err != nil {
		t.Fatal(err)
	}
	hexStr := string(hexBytes)
	ZeroBytes(hexBytes)

	// G3: formatting a Key must never reveal key bytes.
	for _, rendered := range []string{
		k.String(),
		fmt.Sprintf("%v", k),
		fmt.Sprintf("%#v", k),
	} {
		if strings.Contains(rendered, hexStr) || strings.Contains(rendered, hexStr[:12]) {
			t.Fatalf("formatted key leaked bytes: %q", rendered)
		}
	}

	// G3: domain collision check detects reuse of TURING_INTEGRATION_KEY.
	if !k.EqualsCredentialKeyHex(hexStr) {
		t.Fatal("expected EqualsCredentialKeyHex to detect identical credential key")
	}
	other, err := GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	defer other.Zero()
	otherHex, _ := other.HexBytes()
	defer ZeroBytes(otherHex)
	if k.EqualsCredentialKeyHex(string(otherHex)) {
		t.Fatal("distinct keys must not collide")
	}

	// Offline stdin channel parses 64-hex key cleanly and rejects invalid input without echoing it.
	parsed, err := ReadKeyFromReader(strings.NewReader(hexStr + "\n"))
	if err != nil {
		t.Fatalf("ReadKeyFromReader: %v", err)
	}
	if parsed.Fingerprint() != k.Fingerprint() {
		t.Fatalf("fingerprint mismatch: %s != %s", parsed.Fingerprint(), k.Fingerprint())
	}
	parsed.Zero()
	if parsed.Valid() {
		t.Fatal("expected zeroed key to report Valid() == false")
	}

	const canaryBad = "SECRET_CANARY_NOT_VALID_HEX_12345"
	if _, err := ReadKeyFromReader(strings.NewReader(canaryBad)); err == nil || strings.Contains(err.Error(), canaryBad) {
		t.Fatalf("invalid key error leaked input or succeeded: %v", err)
	}

	// Zeroing clears key material.
	k.Zero()
	if k.Valid() {
		t.Fatal("expected k.Valid() == false after Zero()")
	}
	if !bytes.Equal(k.raw[:], make([]byte, KeyBytes)) {
		t.Fatal("raw key bytes were not zeroed")
	}
}

func TestEnvelopeAtomicRotationAndDestruction(t *testing.T) {
	dataDir := t.TempDir()
	k, err := GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	defer k.Zero()

	env1 := Envelope{
		FormatVersion:        EnvelopeFormatVersion,
		KEKID:                "kek_1",
		CustodyClass:         CustodyRetirementEligible,
		ExternalWrapperState: ExternalWrapperNoneConfirmed,
		Algorithm:            "ecies-p256-aes256gcm",
		WrappedDEKB64:        base64.StdEncoding.EncodeToString(make([]byte, 48)),
		DEKFingerprint:       k.Fingerprint(),
		CreatedAt:            "2026-12-31T00:00:00Z",
	}
	if err := WriteEnvelopeAtomic(PrimaryWrapperPath(dataDir), env1); err != nil {
		t.Fatal(err)
	}

	env2 := env1
	env2.KEKID = "kek_2"
	env2.RotatedAt = "2026-12-31T01:00:00Z"
	if err := WriteEnvelopeAtomic(RotationWrapperPath(dataDir), env2); err != nil {
		t.Fatal(err)
	}
	if err := CommitRotationWrapper(dataDir); err != nil {
		t.Fatal(err)
	}
	got, err := ReadEnvelope(PrimaryWrapperPath(dataDir))
	if err != nil {
		t.Fatal(err)
	}
	if got.KEKID != "kek_2" {
		t.Fatalf("KEKID after rotation commit = %q, want kek_2", got.KEKID)
	}
	if _, err := os.Lstat(RotationWrapperPath(dataDir)); !os.IsNotExist(err) {
		t.Fatalf("expected staging wrapper removed after commit, err=%v", err)
	}

	// Stage another .next wrapper and verify DestroyManagedWrappers destroys both.
	if err := WriteEnvelopeAtomic(RotationWrapperPath(dataDir), env2); err != nil {
		t.Fatal(err)
	}
	destroyed, err := DestroyManagedWrappers(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(destroyed) != 2 {
		t.Fatalf("destroyed = %v, want 2 wrappers", destroyed)
	}
}
