package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/blindrelay"
)

func TestCheckConfigValidatesBlindRelaySettingsFailClosed(t *testing.T) {
	dir := t.TempDir()
	hub, err := blindrelay.GenerateIdentity("hub-home")
	if err != nil {
		t.Fatal(err)
	}
	peer, err := blindrelay.GenerateIdentity("edge-1")
	if err != nil {
		t.Fatal(err)
	}
	hubDoc, _ := hub.ExportJSON(true)
	peerDoc, _ := peer.ExportJSON(false)
	hubRaw, _ := json.Marshal(hubDoc)
	peersRaw, _ := json.Marshal([]blindrelay.PeerConfig{{
		ID:             peerDoc.ID,
		Ed25519Public:  peerDoc.Ed25519Public,
		X25519Public:   peerDoc.X25519Public,
		KeyFingerprint: peerDoc.KeyFingerprint,
	}})
	hubPath := filepath.Join(dir, "hub.json")
	peersPath := filepath.Join(dir, "peers.json")
	if err := os.WriteFile(hubPath, hubRaw, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(peersPath, peersRaw, 0o600); err != nil {
		t.Fatal(err)
	}

	// Valid enabled blind-relay config passes check-config.
	code, stdout, stderr := checkConfigWith(t, validEnviron(
		"TURING_BLIND_RELAY_ENABLED=true",
		"TURING_BLIND_RELAY_URL=https://relay.example.com",
		"TURING_BLIND_RELAY_HUB_KEY_FILE="+hubPath,
		"TURING_BLIND_RELAY_PEERS_FILE="+peersPath,
	))
	if code != 0 || stdout != "configuration is valid\n" || stderr != "" {
		t.Fatalf("valid blind-relay check-config = (%d, %q, %q)", code, stdout, stderr)
	}

	// Plaintext HTTP relay URL fails closed.
	code, _, stderr = checkConfigWith(t, validEnviron(
		"TURING_BLIND_RELAY_ENABLED=true",
		"TURING_BLIND_RELAY_URL=http://127.0.0.1:3004",
		"TURING_BLIND_RELAY_HUB_KEY_FILE="+hubPath,
		"TURING_BLIND_RELAY_PEERS_FILE="+peersPath,
	))
	if code == 0 || !strings.Contains(stderr, "TURING_BLIND_RELAY_URL") {
		t.Fatalf("http blind-relay check-config = (%d, %q), want nonzero", code, stderr)
	}

	// Missing key file fails closed.
	code, _, stderr = checkConfigWith(t, validEnviron(
		"TURING_BLIND_RELAY_ENABLED=true",
		"TURING_BLIND_RELAY_URL=https://relay.example.com",
		"TURING_BLIND_RELAY_HUB_KEY_FILE="+filepath.Join(dir, "missing.json"),
		"TURING_BLIND_RELAY_PEERS_FILE="+peersPath,
	))
	if code == 0 || !strings.Contains(stderr, "TURING_BLIND_RELAY_HUB_KEY_FILE") {
		t.Fatalf("missing key check-config = (%d, %q), want nonzero", code, stderr)
	}
}
