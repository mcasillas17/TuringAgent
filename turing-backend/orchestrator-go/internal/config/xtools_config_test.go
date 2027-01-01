package config

import (
	"strings"
	"testing"
)

func baseValidConfigMap() map[string]string {
	return map[string]string{
		"TURING_CLIENT_API_KEY":          "client-key",
		"TURING_RUNTIME_TOKEN":           "runtime-token",
		"TURING_APPROVAL_CONSUMER_TOKEN": "approval-consumer-token",
		"TURING_MCP_FILES_CLEANUP_TOKEN": "cleanup-token",
		"MCP_FILES_ENABLED":              "true",
		"TURING_APPROVAL_JWT_SECRET":     "jwt-secret",
		"TURING_EGRESS_SIGNING_SECRET":   "egress-secret",
		"TURING_CURSOR_HMAC_SECRET":      strings.Repeat("ab", 32),
	}
}

func TestXToolsConfigDefaultsAndValidation(t *testing.T) {
	cfg, err := LoadFromMap(baseValidConfigMap())
	if err != nil {
		t.Fatalf("LoadFromMap defaults: %v", err)
	}
	if cfg.XToolsEnabled || cfg.XToolsTimeoutMS != 10000 || cfg.XToolsMaxOutputBytes != 16384 || cfg.XToolsWorkspaceRoot != "" ||
		cfg.XToolsSandboxMode != "subprocess" || cfg.XToolsContainer.RuntimeBinary != "docker" || cfg.XToolsContainer.User != "65534:65534" ||
		cfg.XToolsContainer.MemoryMB != 128 || cfg.XToolsContainer.CPUs != "0.5" || cfg.XToolsContainer.PIDsLimit != 64 || cfg.XToolsContainer.TmpfsMB != 16 {
		t.Fatalf("unexpected xtools defaults: enabled=%v timeout=%d maxOut=%d root=%q mode=%q container=%+v",
			cfg.XToolsEnabled, cfg.XToolsTimeoutMS, cfg.XToolsMaxOutputBytes, cfg.XToolsWorkspaceRoot, cfg.XToolsSandboxMode, cfg.XToolsContainer)
	}

	// Valid container sandbox configuration succeeds.
	containerEnv := baseValidConfigMap()
	containerEnv["TURING_XTOOLS_SANDBOX_MODE"] = "container"
	containerEnv["TURING_XTOOLS_CONTAINER_RUNTIME"] = "podman"
	containerEnv["TURING_XTOOLS_CONTAINER_IMAGE"] = "ghcr.io/mcasillas17/turing-xtool-sandbox:latest"
	containerEnv["TURING_XTOOLS_CONTAINER_USER"] = "10001:10001"
	containerEnv["TURING_XTOOLS_CONTAINER_MEMORY_MB"] = "256"
	containerEnv["TURING_XTOOLS_CONTAINER_CPUS"] = "1.0"
	containerEnv["TURING_XTOOLS_CONTAINER_PIDS_LIMIT"] = "32"
	containerEnv["TURING_XTOOLS_CONTAINER_TMPFS_MB"] = "32"
	containerCfg, err := LoadFromMap(containerEnv)
	if err != nil {
		t.Fatalf("LoadFromMap valid container config: %v", err)
	}
	if containerCfg.XToolsSandboxMode != "container" || containerCfg.XToolsContainer.Image != "ghcr.io/mcasillas17/turing-xtool-sandbox:latest" {
		t.Fatalf("unexpected container config: mode=%q cfg=%+v", containerCfg.XToolsSandboxMode, containerCfg.XToolsContainer)
	}

	// Out-of-range timeout / output / workspace / sandbox mode / unsafe container overrides fail closed.
	for name, patch := range map[string]map[string]string{
		"timeout-low":          {"TURING_XTOOLS_TIMEOUT_MS": "500"},
		"timeout-high":         {"TURING_XTOOLS_TIMEOUT_MS": "60001"},
		"output-low":           {"TURING_XTOOLS_MAX_OUTPUT_BYTES": "512"},
		"output-high":          {"TURING_XTOOLS_MAX_OUTPUT_BYTES": "70000"},
		"workspace-rel":        {"TURING_XTOOLS_WORKSPACE_ROOT": "relative/path"},
		"workspace-root":       {"TURING_XTOOLS_WORKSPACE_ROOT": "/"},
		"workspace-unclean":    {"TURING_XTOOLS_WORKSPACE_ROOT": "/tmp/../var"},
		"sandbox-mode-unknown": {"TURING_XTOOLS_SANDBOX_MODE": "privileged_host"},
		"container-no-image":   {"TURING_XTOOLS_SANDBOX_MODE": "container"},
		"container-bad-image":  {"TURING_XTOOLS_SANDBOX_MODE": "container", "TURING_XTOOLS_CONTAINER_IMAGE": "--privileged"},
		"container-bad-rt":     {"TURING_XTOOLS_CONTAINER_RUNTIME": "/bin/sh"},
		"container-root-user":  {"TURING_XTOOLS_CONTAINER_USER": "0:0"},
		"container-net-bridge": {"TURING_XTOOLS_CONTAINER_NETWORK": "bridge"},
		"container-net-host":   {"TURING_XTOOLS_CONTAINER_NETWORK": "host"},
		"container-mem-low":    {"TURING_XTOOLS_CONTAINER_MEMORY_MB": "8"},
		"container-cpus-high":  {"TURING_XTOOLS_CONTAINER_CPUS": "16"},
		"container-pids-low":   {"TURING_XTOOLS_CONTAINER_PIDS_LIMIT": "2"},
		"container-tmpfs-high": {"TURING_XTOOLS_CONTAINER_TMPFS_MB": "512"},
	} {
		t.Run(name, func(t *testing.T) {
			env := baseValidConfigMap()
			for k, v := range patch {
				env[k] = v
			}
			if _, err := LoadFromMap(env); err == nil {
				t.Fatalf("LoadFromMap accepted invalid xtools config %s", name)
			}
		})
	}
}
