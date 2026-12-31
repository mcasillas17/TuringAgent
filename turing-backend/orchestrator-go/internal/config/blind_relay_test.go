package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/blindrelay"
)

func writeBlindRelayFixtures(t *testing.T) (hubPath, peersPath string) {
	t.Helper()
	dir := t.TempDir()
	hub, err := blindrelay.GenerateIdentity("hub-home")
	if err != nil {
		t.Fatal(err)
	}
	peer, err := blindrelay.GenerateIdentity("edge-1")
	if err != nil {
		t.Fatal(err)
	}
	hubDoc, err := hub.ExportJSON(true)
	if err != nil {
		t.Fatal(err)
	}
	peerDoc, err := peer.ExportJSON(false)
	if err != nil {
		t.Fatal(err)
	}
	hubRaw, _ := json.Marshal(hubDoc)
	peersRaw, _ := json.Marshal(map[string]any{
		"peers": []blindrelay.PeerConfig{{
			ID:             peerDoc.ID,
			Ed25519Public:  peerDoc.Ed25519Public,
			X25519Public:   peerDoc.X25519Public,
			KeyFingerprint: peerDoc.KeyFingerprint,
			AllowedTargets: []string{"mcp", "a2a"},
		}},
	})
	hubPath = filepath.Join(dir, "hub.json")
	peersPath = filepath.Join(dir, "peers.json")
	if err := os.WriteFile(hubPath, hubRaw, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(peersPath, peersRaw, 0o600); err != nil {
		t.Fatal(err)
	}
	return hubPath, peersPath
}

func TestLoadFromMapValidatesBlindRelaySettings(t *testing.T) {
	t.Run("disabled by default with safe defaults", func(t *testing.T) {
		cfg, err := LoadFromMap(requiredEnv())
		if err != nil {
			t.Fatalf("LoadFromMap: %v", err)
		}
		if cfg.BlindRelayEnabled || cfg.BlindRelayURL != "" || cfg.BlindRelayHubKeyFile != "" || cfg.BlindRelayPeersFile != "" {
			t.Fatalf("unexpected enabled/non-empty defaults: %+v", cfg)
		}
		if cfg.BlindRelayPollIntervalMS != defaultBlindRelayPollIntervalMS ||
			cfg.BlindRelayRequestTimeoutMS != defaultBlindRelayRequestTimeoutMS ||
			cfg.BlindRelayEnvelopeTTLMS != defaultBlindRelayEnvelopeTTLMS ||
			cfg.BlindRelayMaxPayloadBytes != defaultBlindRelayMaxPayloadBytes {
			t.Fatalf("unexpected numeric defaults: %+v", cfg)
		}
	})

	t.Run("valid enabled config loads and verifies files", func(t *testing.T) {
		hubPath, peersPath := writeBlindRelayFixtures(t)
		env := requiredEnv()
		env["TURING_BLIND_RELAY_ENABLED"] = "true"
		env["TURING_BLIND_RELAY_URL"] = "https://Relay.Example.com/"
		env["TURING_BLIND_RELAY_HUB_KEY_FILE"] = hubPath
		env["TURING_BLIND_RELAY_PEERS_FILE"] = peersPath
		env["TURING_BLIND_RELAY_POLL_INTERVAL_MS"] = "500"
		env["TURING_BLIND_RELAY_REQUEST_TIMEOUT_MS"] = "15000"
		env["TURING_BLIND_RELAY_ENVELOPE_TTL_MS"] = "30000"
		env["TURING_BLIND_RELAY_MAX_PAYLOAD_BYTES"] = "131072"

		cfg, err := LoadFromMap(env)
		if err != nil {
			t.Fatalf("LoadFromMap: %v", err)
		}
		if !cfg.BlindRelayEnabled || cfg.BlindRelayURL != "https://relay.example.com" {
			t.Fatalf("cfg = %+v", cfg)
		}
		bundle, err := cfg.ValidateAndLoadBlindRelay()
		if err != nil || bundle == nil || bundle.HubIdentity.ID != "hub-home" || len(bundle.Peers) != 1 {
			t.Fatalf("ValidateAndLoadBlindRelay = (%+v, %v)", bundle, err)
		}
	})

	hubPath, peersPath := writeBlindRelayFixtures(t)
	symHub := filepath.Join(filepath.Dir(hubPath), "hub-sym.json")
	if err := os.Symlink(hubPath, symHub); err != nil {
		t.Fatal(err)
	}
	corruptPath := filepath.Join(filepath.Dir(hubPath), "corrupt.json")
	if err := os.WriteFile(corruptPath, []byte(`{"id":"bad"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	cases := map[string]struct {
		mutate  func(map[string]string)
		wantErr string
	}{
		"http URL rejected": {
			mutate: func(e map[string]string) {
				e["TURING_BLIND_RELAY_ENABLED"] = "true"
				e["TURING_BLIND_RELAY_URL"] = "http://127.0.0.1:3004"
				e["TURING_BLIND_RELAY_HUB_KEY_FILE"] = hubPath
				e["TURING_BLIND_RELAY_PEERS_FILE"] = peersPath
			},
			wantErr: "TURING_BLIND_RELAY_URL",
		},
		"missing URL when enabled": {
			mutate: func(e map[string]string) {
				e["TURING_BLIND_RELAY_ENABLED"] = "true"
				e["TURING_BLIND_RELAY_HUB_KEY_FILE"] = hubPath
				e["TURING_BLIND_RELAY_PEERS_FILE"] = peersPath
			},
			wantErr: "TURING_BLIND_RELAY_URL",
		},
		"missing hub key file when enabled": {
			mutate: func(e map[string]string) {
				e["TURING_BLIND_RELAY_ENABLED"] = "true"
				e["TURING_BLIND_RELAY_URL"] = "https://relay.example.com"
				e["TURING_BLIND_RELAY_PEERS_FILE"] = peersPath
			},
			wantErr: "TURING_BLIND_RELAY_HUB_KEY_FILE",
		},
		"missing peers file when enabled": {
			mutate: func(e map[string]string) {
				e["TURING_BLIND_RELAY_ENABLED"] = "true"
				e["TURING_BLIND_RELAY_URL"] = "https://relay.example.com"
				e["TURING_BLIND_RELAY_HUB_KEY_FILE"] = hubPath
			},
			wantErr: "TURING_BLIND_RELAY_PEERS_FILE",
		},
		"relative hub key path rejected": {
			mutate: func(e map[string]string) {
				e["TURING_BLIND_RELAY_HUB_KEY_FILE"] = "relative/hub.json"
			},
			wantErr: "clean absolute path",
		},
		"symlinked hub key rejected": {
			mutate: func(e map[string]string) {
				e["TURING_BLIND_RELAY_ENABLED"] = "true"
				e["TURING_BLIND_RELAY_URL"] = "https://relay.example.com"
				e["TURING_BLIND_RELAY_HUB_KEY_FILE"] = symHub
				e["TURING_BLIND_RELAY_PEERS_FILE"] = peersPath
			},
			wantErr: "TURING_BLIND_RELAY_HUB_KEY_FILE",
		},
		"corrupt hub key rejected": {
			mutate: func(e map[string]string) {
				e["TURING_BLIND_RELAY_ENABLED"] = "true"
				e["TURING_BLIND_RELAY_URL"] = "https://relay.example.com"
				e["TURING_BLIND_RELAY_HUB_KEY_FILE"] = corruptPath
				e["TURING_BLIND_RELAY_PEERS_FILE"] = peersPath
			},
			wantErr: "TURING_BLIND_RELAY_HUB_KEY_FILE",
		},
		"corrupt peers file rejected": {
			mutate: func(e map[string]string) {
				e["TURING_BLIND_RELAY_ENABLED"] = "true"
				e["TURING_BLIND_RELAY_URL"] = "https://relay.example.com"
				e["TURING_BLIND_RELAY_HUB_KEY_FILE"] = hubPath
				e["TURING_BLIND_RELAY_PEERS_FILE"] = corruptPath
			},
			wantErr: "TURING_BLIND_RELAY_PEERS_FILE",
		},
		"poll interval out of bounds": {
			mutate: func(e map[string]string) {
				e["TURING_BLIND_RELAY_POLL_INTERVAL_MS"] = "50"
			},
			wantErr: "TURING_BLIND_RELAY_POLL_INTERVAL_MS",
		},
		"max payload above hard cap": {
			mutate: func(e map[string]string) {
				e["TURING_BLIND_RELAY_MAX_PAYLOAD_BYTES"] = "524288"
			},
			wantErr: "TURING_BLIND_RELAY_MAX_PAYLOAD_BYTES",
		},
		"max payload below usable minimum": {
			mutate: func(e map[string]string) {
				e["TURING_BLIND_RELAY_MAX_PAYLOAD_BYTES"] = "4096"
			},
			wantErr: "TURING_BLIND_RELAY_MAX_PAYLOAD_BYTES",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			env := requiredEnv()
			tc.mutate(env)
			_, err := LoadFromMap(env)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("LoadFromMap err = %v, want error containing %q", err, tc.wantErr)
			}
		})
	}
}
