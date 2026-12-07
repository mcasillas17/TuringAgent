package workflows_test

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"gopkg.in/yaml.v3"
)

type dependabotConfig struct {
	Version int `yaml:"version"`
	Updates []struct {
		PackageEcosystem      string   `yaml:"package-ecosystem"`
		Directory             string   `yaml:"directory"`
		Directories           []string `yaml:"directories"`
		OpenPullRequestsLimit int      `yaml:"open-pull-requests-limit"`
		Schedule              struct {
			Interval string `yaml:"interval"`
		} `yaml:"schedule"`
		Cooldown struct {
			DefaultDays int `yaml:"default-days"`
		} `yaml:"cooldown"`
		Groups map[string]struct {
			Patterns        []string `yaml:"patterns"`
			ExcludePatterns []string `yaml:"exclude-patterns"`
			UpdateTypes     []string `yaml:"update-types"`
			GroupBy         string   `yaml:"group-by"`
		} `yaml:"groups"`
	} `yaml:"updates"`
}

func TestDependabotCoversEveryDependencySource(t *testing.T) {
	data, err := os.ReadFile("../dependabot.yml")
	if err != nil {
		t.Fatal(err)
	}

	var config dependabotConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	if config.Version != 2 {
		t.Fatalf("version = %d, want 2", config.Version)
	}

	want := map[string]bool{
		"gomod:/":                                 false,
		"gomod:/turing-backend/mcp-files":         false,
		"gomod:/turing-backend/mcp-system":        false,
		"npm:/turing-backend":                     false,
		"pub:/turing-client/turing_app":           false,
		"docker:/turing-backend/agent-runtime-go": false,
		"docker:/turing-backend/mcp-files":        false,
		"docker:/turing-backend/mcp-system":       false,
		"docker:/turing-backend/orchestrator-go":  false,
		"github-actions:/":                        false,
	}

	for _, update := range config.Updates {
		if update.Schedule.Interval != "monthly" {
			t.Errorf("%s schedule interval = %q, want monthly", update.PackageEcosystem, update.Schedule.Interval)
		}
		if update.Cooldown.DefaultDays < 7 {
			t.Errorf("%s cooldown.default-days = %d, want >= 7", update.PackageEcosystem, update.Cooldown.DefaultDays)
		}
		if update.OpenPullRequestsLimit <= 0 || update.OpenPullRequestsLimit > 3 {
			t.Errorf("%s open-pull-requests-limit = %d, want 1..3", update.PackageEcosystem, update.OpenPullRequestsLimit)
		}
		if len(update.Groups) == 0 {
			t.Errorf("%s has no dependabot groups configured", update.PackageEcosystem)
		}
		if update.PackageEcosystem == "gomod" {
			sdkGroup, ok := update.Groups["mcp-go-sdk"]
			if !ok {
				t.Errorf("gomod missing mcp-go-sdk cross-module group")
			} else {
				if sdkGroup.GroupBy != "dependency-name" {
					t.Errorf("gomod mcp-go-sdk group-by = %q, want dependency-name", sdkGroup.GroupBy)
				}
				if !slices.Equal(sdkGroup.Patterns, []string{"github.com/modelcontextprotocol/go-sdk"}) {
					t.Errorf("gomod mcp-go-sdk patterns = %v, want [github.com/modelcontextprotocol/go-sdk]", sdkGroup.Patterns)
				}
			}
			minorPatch, ok := update.Groups["go-minor-patch"]
			if !ok || !slices.Contains(minorPatch.ExcludePatterns, "github.com/modelcontextprotocol/go-sdk") {
				t.Errorf("gomod go-minor-patch must exclude github.com/modelcontextprotocol/go-sdk")
			}
		}
		if update.PackageEcosystem == "docker" {
			golangGroup, ok := update.Groups["golang-base"]
			if !ok {
				t.Errorf("docker missing golang-base cross-Dockerfile group")
			} else {
				if golangGroup.GroupBy != "dependency-name" {
					t.Errorf("docker golang-base group-by = %q, want dependency-name", golangGroup.GroupBy)
				}
				if !slices.Contains(golangGroup.Patterns, "golang") {
					t.Errorf("docker golang-base patterns = %v, want to contain golang", golangGroup.Patterns)
				}
			}
			otherDocker, ok := update.Groups["docker-updates"]
			if !ok || !slices.Contains(otherDocker.ExcludePatterns, "golang") {
				t.Errorf("docker docker-updates must exclude golang")
			}
		}
		directories := update.Directories
		if update.Directory != "" {
			directories = append(directories, update.Directory)
		}
		for _, directory := range directories {
			key := fmt.Sprintf("%s:%s", update.PackageEcosystem, directory)
			if _, ok := want[key]; !ok {
				t.Errorf("unexpected dependency source %q", key)
				continue
			}
			want[key] = true
		}
	}

	for source, found := range want {
		if !found {
			t.Errorf("missing dependency source %q", source)
		}
	}
}
