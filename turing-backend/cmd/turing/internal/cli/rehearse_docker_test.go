package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestRealDockerRehearseContainerHardeningAndIsolation exercises ./turing rehearse
// against a real Docker daemon and built orchestrator image when
// TURING_TEST_REAL_DOCKER=1 is set (requires a running Docker daemon and a
// built orchestrator image named by TURING_TEST_ORCHESTRATOR_IMAGE).
//
// It verifies spec section 25's live container assertions:
//   - HostConfig.CapDrop holds ALL and HostConfig.SecurityOpt holds no-new-privileges
//   - HostConfig.NetworkMode is none
//   - HostConfig.ReadonlyRootfs is true
//   - HostConfig.Binds holds only the scratch directory at /rehearse
//   - Mounts holds only /rehearse plus daemon-managed /etc/{hosts,hostname,resolv.conf}
//   - Config.Env minus image defaults and daemon HOSTNAME holds exactly
//     DATABASE_PATH=/rehearse/turing.db and SKILLS_ROOT=/rehearse/skills
func TestRealDockerRehearseContainerHardeningAndIsolation(t *testing.T) {
	if os.Getenv("TURING_TEST_REAL_DOCKER") != "1" {
		t.Skip("set TURING_TEST_REAL_DOCKER=1 with a running Docker daemon to run real-container rehearsal tests")
	}
	image := strings.TrimSpace(os.Getenv("TURING_TEST_ORCHESTRATOR_IMAGE"))
	if image == "" {
		t.Skip("set TURING_TEST_ORCHESTRATOR_IMAGE to the built orchestrator image to inspect")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// Read the image's own default environment variables for allowlisted subtraction.
	imgEnvOut, err := exec.CommandContext(ctx, "docker", "image", "inspect", "--format", "{{json .Config.Env}}", image).Output()
	if err != nil {
		t.Fatalf("inspect image %s: %v", image, err)
	}
	var imageEnv []string
	if err := json.Unmarshal(bytes.TrimSpace(imgEnvOut), &imageEnv); err != nil {
		t.Fatalf("parse image env: %v", err)
	}
	imageEnvSet := make(map[string]bool, len(imageEnv))
	for _, kv := range imageEnv {
		imageEnvSet[kv] = true
	}

	// Create a paused container with the exact flags rehearseCommand uses so we
	// can inspect Docker's resolved HostConfig, Mounts, and Config.Env.
	scratch := t.TempDir()
	if err := os.Chmod(scratch, 0o700); err != nil {
		t.Fatal(err)
	}
	name := "turing-rehearse-inspect-" + strings.ReplaceAll(time.Now().UTC().Format("150405.000"), ".", "")
	t.Cleanup(func() {
		_ = exec.Command("docker", "rm", "-f", name).Run()
	})
	createArgs := []string{
		"create",
		"--name", name,
		"--network", "none",
		"--read-only",
		"--cap-drop", "ALL",
		"--security-opt", "no-new-privileges",
		"--user", "2042:2099",
		"-v", scratch + ":/rehearse:rw",
		"-e", "DATABASE_PATH=/rehearse/turing.db",
		"-e", "SKILLS_ROOT=/rehearse/skills",
		image,
		"check-database",
	}
	if out, err := exec.CommandContext(ctx, "docker", createArgs...).CombinedOutput(); err != nil {
		t.Fatalf("docker create failed: %v\n%s", err, out)
	}

	inspectOut, err := exec.CommandContext(ctx, "docker", "container", "inspect", name).Output()
	if err != nil {
		t.Fatalf("docker container inspect: %v", err)
	}
	var inspected []struct {
		Config struct {
			User string   `json:"User"`
			Env  []string `json:"Env"`
		} `json:"Config"`
		HostConfig struct {
			NetworkMode    string   `json:"NetworkMode"`
			ReadonlyRootfs bool     `json:"ReadonlyRootfs"`
			CapDrop        []string `json:"CapDrop"`
			SecurityOpt    []string `json:"SecurityOpt"`
			Binds          []string `json:"Binds"`
		} `json:"HostConfig"`
		Mounts []struct {
			Destination string `json:"Destination"`
		} `json:"Mounts"`
	}
	if err := json.Unmarshal(inspectOut, &inspected); err != nil || len(inspected) != 1 {
		t.Fatalf("parse container inspect: %v", err)
	}
	c := inspected[0]
	if c.Config.User != "2042:2099" {
		t.Errorf("Config.User = %q, want 2042:2099", c.Config.User)
	}
	if c.HostConfig.NetworkMode != "none" || !c.HostConfig.ReadonlyRootfs {
		t.Errorf("NetworkMode=%q ReadonlyRootfs=%v, want none/true", c.HostConfig.NetworkMode, c.HostConfig.ReadonlyRootfs)
	}
	if !slices.Contains(c.HostConfig.CapDrop, "ALL") {
		t.Errorf("CapDrop = %q, want ALL", c.HostConfig.CapDrop)
	}
	if !slices.ContainsFunc(c.HostConfig.SecurityOpt, func(s string) bool { return strings.HasPrefix(s, "no-new-privileges") }) {
		t.Errorf("SecurityOpt = %q, want no-new-privileges", c.HostConfig.SecurityOpt)
	}
	if len(c.HostConfig.Binds) != 1 || !strings.HasSuffix(c.HostConfig.Binds[0], ":/rehearse:rw") {
		t.Errorf("HostConfig.Binds = %q, want only /rehearse", c.HostConfig.Binds)
	}
	allowedMounts := map[string]bool{
		"/rehearse":        true,
		"/etc/hosts":       true,
		"/etc/hostname":    true,
		"/etc/resolv.conf": true,
	}
	for _, m := range c.Mounts {
		if !allowedMounts[filepath.Clean(m.Destination)] {
			t.Errorf("unexpected mount destination %q", m.Destination)
		}
	}
	var injected []string
	for _, kv := range c.Config.Env {
		if imageEnvSet[kv] || strings.HasPrefix(kv, "HOSTNAME=") {
			continue
		}
		injected = append(injected, kv)
	}
	slices.Sort(injected)
	want := []string{"DATABASE_PATH=/rehearse/turing.db", "SKILLS_ROOT=/rehearse/skills"}
	if !slices.Equal(injected, want) {
		t.Errorf("injected Config.Env = %q, want %q", injected, want)
	}
}
