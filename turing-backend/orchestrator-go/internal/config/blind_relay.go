package config

import (
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/blindrelay"
)

const (
	defaultBlindRelayPollIntervalMS   = 2000
	minBlindRelayPollIntervalMS       = 200
	maxBlindRelayPollIntervalMS       = 60000
	defaultBlindRelayRequestTimeoutMS = 30000
	minBlindRelayRequestTimeoutMS     = 1000
	maxBlindRelayRequestTimeoutMS     = 120000
	defaultBlindRelayEnvelopeTTLMS    = 60000
	minBlindRelayEnvelopeTTLMS        = 5000
	maxBlindRelayEnvelopeTTLMS        = 300000
	defaultBlindRelayMaxPayloadBytes  = blindrelay.DefaultMaxPayloadBytes
	minBlindRelayMaxPayloadBytes      = blindrelay.MinTunnelPayloadBytes
	maxBlindRelayMaxPayloadBytes      = blindrelay.HardMaxPayloadBytes
)

// BlindRelayBundle holds the validated hub private identity and paired remote
// peers loaded from TURING_BLIND_RELAY_HUB_KEY_FILE and
// TURING_BLIND_RELAY_PEERS_FILE.
type BlindRelayBundle struct {
	HubIdentity *blindrelay.Identity
	Peers       []blindrelay.ParsedPeer
}

// ValidateAndLoadBlindRelay validates blind-relay settings fail-closed and,
// when enabled, reads and cryptographically verifies both the hub identity file
// and paired peers bundle file. When disabled, it touches nothing on disk.
func (c Config) ValidateAndLoadBlindRelay() (*BlindRelayBundle, error) {
	return validateAndLoadBlindRelay(
		c.BlindRelayEnabled,
		c.BlindRelayURL,
		c.BlindRelayHubKeyFile,
		c.BlindRelayPeersFile,
		c.BlindRelayAllowInsecureLoopback,
	)
}

func validateAndLoadBlindRelay(enabled bool, relayURL, hubKeyFile, peersFile string, allowInsecureLoopback bool) (*BlindRelayBundle, error) {
	for _, item := range []struct {
		name string
		path string
	}{
		{"TURING_BLIND_RELAY_HUB_KEY_FILE", hubKeyFile},
		{"TURING_BLIND_RELAY_PEERS_FILE", peersFile},
	} {
		if item.path == "" {
			continue
		}
		if !filepath.IsAbs(item.path) || filepath.Clean(item.path) != item.path {
			return nil, fmt.Errorf("%s must be a clean absolute path", item.name)
		}
	}

	if relayURL != "" {
		if _, err := parseBlindRelayURL(relayURL, allowInsecureLoopback); err != nil {
			return nil, err
		}
	}

	if !enabled {
		return nil, nil
	}

	if relayURL == "" {
		return nil, errors.New("TURING_BLIND_RELAY_URL must be set to a canonical HTTPS URL when TURING_BLIND_RELAY_ENABLED=true")
	}
	if hubKeyFile == "" {
		return nil, errors.New("TURING_BLIND_RELAY_HUB_KEY_FILE must be set when TURING_BLIND_RELAY_ENABLED=true")
	}
	if peersFile == "" {
		return nil, errors.New("TURING_BLIND_RELAY_PEERS_FILE must be set when TURING_BLIND_RELAY_ENABLED=true")
	}

	hubID, err := blindrelay.LoadIdentityFile(hubKeyFile)
	if err != nil {
		return nil, fmt.Errorf("invalid TURING_BLIND_RELAY_HUB_KEY_FILE: %w", err)
	}
	peers, err := blindrelay.LoadPeersFile(peersFile, hubID)
	if err != nil {
		return nil, fmt.Errorf("invalid TURING_BLIND_RELAY_PEERS_FILE: %w", err)
	}
	return &BlindRelayBundle{
		HubIdentity: hubID,
		Peers:       peers,
	}, nil
}

func parseBlindRelayURL(raw string, allowInsecureLoopback bool) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if !allowInsecureLoopback {
		return parseOptionalHTTPSPublicURL("TURING_BLIND_RELAY_URL", trimmed, false)
	}
	if strings.Contains(trimmed, "*") {
		return "", errors.New("TURING_BLIND_RELAY_URL must not contain wildcards")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || !parsed.IsAbs() || parsed.Host == "" || parsed.User != nil ||
		parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" {
		return "", errors.New("TURING_BLIND_RELAY_URL must be a canonical URL without query, fragment, or userinfo")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "https" && scheme != "http" {
		return "", errors.New("TURING_BLIND_RELAY_URL must use https://")
	}
	parsed.Scheme = scheme
	parsed.Host = strings.ToLower(parsed.Host)
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	return parsed.String(), nil
}
