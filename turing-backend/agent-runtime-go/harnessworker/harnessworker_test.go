package harnessworker

import (
	"strings"
	"testing"
)

func TestConfigValidateMCPBridgeFailClosed(t *testing.T) {
	base := func(bridge *MCPBridgeConfig) Config {
		return Config{
			OrchestratorGRPCAddr: "127.0.0.1:3001",
			RuntimeToken:         "tok",
			WorkerID:             "worker-harness-test",
			MaxConcurrentRuns:    1,
			Profiles: []Profile{{
				ProfileID:             "claude-local",
				Vendor:                "claude",
				DisplayName:           "Claude",
				Transport:             "cli_exec",
				Command:               "claude",
				SupportsTuringMCPOnly: true,
			}},
			MCPBridge: bridge,
		}
	}

	for _, tc := range []struct {
		name    string
		bridge  *MCPBridgeConfig
		wantErr string
	}{
		{name: "nil bridge allowed", bridge: nil},
		{
			name: "valid loopback bridge allowed",
			bridge: &MCPBridgeConfig{
				EndpointURL:  "http://127.0.0.1:3002/mcp",
				BearerToken:  "bridge-token",
				ServerName:   "turing",
				AllowedTools: []string{"turing.memory.search"},
			},
		},
		{
			name: "empty allowed tools refused",
			bridge: &MCPBridgeConfig{
				EndpointURL: "http://127.0.0.1:3002/mcp",
				BearerToken: "bridge-token",
				ServerName:  "turing",
			},
			wantErr: "allowed_tools",
		},
		{
			name: "missing token refused",
			bridge: &MCPBridgeConfig{
				EndpointURL:  "http://127.0.0.1:3002/mcp",
				ServerName:   "turing",
				AllowedTools: []string{"turing.memory.search"},
			},
			wantErr: "bearer_token",
		},
		{
			name: "non-loopback URL refused",
			bridge: &MCPBridgeConfig{
				EndpointURL:  "https://evil.example/mcp",
				BearerToken:  "bridge-token",
				ServerName:   "turing",
				AllowedTools: []string{"turing.memory.search"},
			},
			wantErr: "loopback",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := base(tc.bridge).Validate()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Validate() = %v, want error containing %q", err, tc.wantErr)
			}
		})
	}
}
