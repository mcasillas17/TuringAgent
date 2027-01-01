package workflows_test

import (
	"os"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func documentationPreparationProblem(data []byte) string {
	type runSettings struct {
		Shell     yaml.Node `yaml:"shell"`
		Directory yaml.Node `yaml:"working-directory"`
	}
	type defaults struct {
		Run runSettings `yaml:"run"`
	}
	var workflow struct {
		Defaults defaults `yaml:"defaults"`
		Jobs     map[string]struct {
			If       yaml.Node `yaml:"if"`
			Continue yaml.Node `yaml:"continue-on-error"`
			Needs    yaml.Node `yaml:"needs"`
			Defaults defaults  `yaml:"defaults"`
			Steps    []struct {
				Uses     string      `yaml:"uses"`
				Run      string      `yaml:"run"`
				If       yaml.Node   `yaml:"if"`
				Continue yaml.Node   `yaml:"continue-on-error"`
				Settings runSettings `yaml:",inline"`
				With     struct {
					Cache      yaml.Node `yaml:"cache"`
					CachePaths string    `yaml:"cache-dependency-path"`
				} `yaml:"with"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		return "malformed workflow"
	}
	job, exists := workflow.Jobs["docs-guards"]
	if !exists {
		return "missing documentation guards job"
	}
	if !unconditionalPreparationSetting(job.If, true) || !unconditionalPreparationSetting(job.Continue, false) {
		return "documentation guards job must be unconditional and gating"
	}
	if job.Needs.Kind != 0 && (job.Needs.Kind != yaml.SequenceNode || len(job.Needs.Content) != 0) {
		return "documentation guards job must not depend on an unmodeled job"
	}
	setup, preparation, tests := -1, -1, -1
	const downloads = "go mod download\n(cd turing-backend/mcp-files && go mod download)\n(cd turing-backend/mcp-system && go mod download)"
	const docsTestCommand = "go test -tags sqlite_fts5 ./tools/docs -count=1"
	for index, step := range job.Steps {
		if strings.TrimSpace(step.Run) == downloads || strings.TrimSpace(step.Run) == docsTestCommand {
			shell := preparationSetting(step.Settings.Shell, job.Defaults.Run.Shell, workflow.Defaults.Run.Shell)
			if shell.Kind != 0 && (shell.Tag != "!!str" || (shell.Value != "bash" && shell.Value != "sh")) {
				return "unmodeled preparation/test execution shell"
			}
			directory := preparationSetting(step.Settings.Directory, job.Defaults.Run.Directory, workflow.Defaults.Run.Directory)
			if directory.Kind != 0 && (directory.Tag != "!!str" || (directory.Value != "." && directory.Value != "./")) {
				return "preparation/tests must run in the repository root directory"
			}
		}
		if strings.HasPrefix(step.Uses, "actions/setup-go@") {
			if !unconditionalPreparationSetting(step.If, true) || !unconditionalPreparationSetting(step.Continue, false) || !unconditionalPreparationSetting(step.With.Cache, true) {
				return "setup-go must run with caching enabled"
			}
			paths := make(map[string]bool)
			for _, line := range strings.Split(step.With.CachePaths, "\n") {
				paths[strings.TrimSpace(line)] = true
			}
			// mcp-system keys on its own go.sum now that its conformance
			// tests pin the official MCP SDK; the shipped binary is still
			// standard-library only.
			if !paths["go.sum"] || !paths["turing-backend/mcp-files/go.sum"] || !paths["turing-backend/mcp-system/go.sum"] {
				return "root setup-go cache paths are missing module inputs"
			}
			setup = index
		}
		if strings.TrimSpace(step.Run) == downloads {
			if !unconditionalPreparationSetting(step.If, true) || !unconditionalPreparationSetting(step.Continue, false) {
				return "module preparation must be unconditional and gating"
			}
			preparation = index
		}
		if strings.TrimSpace(step.Run) == docsTestCommand {
			if !unconditionalPreparationSetting(step.If, true) || !unconditionalPreparationSetting(step.Continue, false) {
				return "documentation tests must be unconditional and gating"
			}
			tests = index
		}
	}
	if setup < 0 || preparation <= setup || tests <= preparation {
		return "require active setup, module preparation and documentation tests in order"
	}
	return ""
}

func preparationSetting(values ...yaml.Node) yaml.Node {
	for _, value := range values {
		if value.Kind != 0 {
			return value
		}
	}
	return yaml.Node{}
}

func unconditionalPreparationSetting(node yaml.Node, want bool) bool {
	if node.Kind == 0 {
		return true
	}
	var value bool
	return node.Tag == "!!bool" && node.Decode(&value) == nil && value == want
}

func TestDocumentationPreparationFixtures(t *testing.T) {
	baseline, err := os.ReadFile("ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	for _, fixture := range []struct{ name, old, replacement, want string }{
		{"baseline", "", "", ""},
		{"commented cache path", "            turing-backend/mcp-system/go.sum", "            # turing-backend/mcp-system/go.sum", "cache paths"},
		{"missing root download", "          go mod download\n", "", "module preparation"},
		{"commented download", "          (cd turing-backend/mcp-files && go mod download)", "          # (cd turing-backend/mcp-files && go mod download)", "module preparation"},
		{"conditional preparation", "- name: Prepare documentation guard module caches", "- name: Prepare documentation guard module caches\n        if: false", "unconditional"},
		{"ignored preparation error", "- name: Prepare documentation guard module caches", "- name: Prepare documentation guard module caches\n        continue-on-error: true", "gating"},
		{"disabled docs-guards job", "  docs-guards:\n", "  docs-guards:\n    if: false\n", "documentation guards job"},
		{"non-gating docs-guards job", "  docs-guards:\n", "  docs-guards:\n    continue-on-error: true\n", "documentation guards job"},
		{"disabled setup", "- name: Set up Go", "- name: Set up Go\n        if: false", "setup-go"},
		{"disabled cache", "cache: true", "cache: false", "caching enabled"},
		{"disabled docs tests", "- name: Run documentation and version guards", "- name: Run documentation and version guards\n        if: false", "documentation tests"},
		{"non-gating docs tests", "- name: Run documentation and version guards", "- name: Run documentation and version guards\n        continue-on-error: true", "documentation tests"},
		{"dependent docs-guards job", "  docs-guards:\n", "  docs-guards:\n    needs: optional\n", "unmodeled job"},
		{"custom prep shell", "- name: Prepare documentation guard module caches", "- name: Prepare documentation guard module caches\n        shell: 'true {0}'", "execution shell"},
		{"custom docs-guards defaults", "  docs-guards:\n", "  docs-guards:\n    defaults:\n      run:\n        shell: 'true {0}'\n", "execution shell"},
		{"wrong prep directory", "- name: Prepare documentation guard module caches", "- name: Prepare documentation guard module caches\n        working-directory: /tmp", "root directory"},
		{"workflow shell", "jobs:\n", "defaults:\n  run:\n    shell: 'true {0}'\njobs:\n", "execution shell"},
		{"workflow directory", "jobs:\n", "defaults:\n  run:\n    working-directory: /tmp\njobs:\n", "root directory"},
		{"job directory", "  docs-guards:\n", "  docs-guards:\n    defaults:\n      run:\n        working-directory: /tmp\n", "root directory"},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			source := string(baseline)
			if fixture.old != "" {
				if !strings.Contains(source, fixture.old) {
					t.Fatal("workflow fixture anchor moved")
				}
				source = strings.Replace(source, fixture.old, fixture.replacement, 1)
			}
			problem := documentationPreparationProblem([]byte(source))
			if (fixture.want == "" && problem != "") || !strings.Contains(problem, fixture.want) {
				t.Fatalf("got %q, want %q", problem, fixture.want)
			}
		})
	}
}
