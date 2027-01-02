package workflows_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestCIDocumentationGuardPreparesNestedModuleCaches(t *testing.T) {
	data, err := os.ReadFile("ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	if problem := documentationPreparationProblem(data); problem != "" {
		t.Fatal(problem)
	}
}

func TestCIWorkflowCoversCoreChecks(t *testing.T) {
	data, err := os.ReadFile("ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	workflow := string(data)

	docsJob := requireIndentedBlock(t, workflow, "  docs-guards:", 2)
	requireContains(t, docsJob, "go test -tags sqlite_fts5 ./tools/docs -count=1")

	goJob := requireIndentedBlock(t, workflow, "  go:", 2)
	requireContains(t, goJob, "go test -tags sqlite_fts5 -race ./turing-backend/... ./tools/proto -count=1")
	requireContains(t, goJob, "go vet -tags sqlite_fts5 ./...")
	requireContains(t, goJob, "go build -tags sqlite_fts5 ./...")

	sqlcipherJob := requireIndentedBlock(t, workflow, "  go-sqlcipher:", 2)
	requireContains(t, sqlcipherJob, "tools/sqlcipher/build.sh")
	requireContains(t, sqlcipherJob, "sqlcipher-${{ runner.os }}-${{ runner.arch }}-4.22.0-")
	requireContains(t, sqlcipherJob, "go test -tags sqlite_fts5,libsqlite3 -race ./turing-backend/orchestrator-go/internal/db ./turing-backend/orchestrator-go/internal/service/dbsecurity ./turing-backend/orchestrator-go/cmd/server -count=1")
	requireContains(t, sqlcipherJob, "go test -tags sqlite_fts5,libsqlite3 ./turing-backend/orchestrator-go/internal/repository ./turing-backend/orchestrator-go/internal/export -count=1")
	requireContains(t, sqlcipherJob, "go build -tags sqlite_fts5,libsqlite3 ./turing-backend/orchestrator-go/...")
	// The per-module commands below are asserted as `cd <dir>` + the command on
	// the next line, not as two independent substrings. The modules share command
	// text ("go test ./... -count=1" is identical in mcp-files and mcp-system), so
	// unpaired assertions are satisfied by whichever module still has the step and
	// deleting the other module's step would go unnoticed.
	requireRunsIn(t, workflow, "turing-backend/mcp-files", "go test -race ./... -count=1")
	requireRunsIn(t, workflow, "turing-backend/mcp-files", "go test -tags sqlite_fts5 -race ./cmd/server -run TestReal -count=1")
	requireRunsIn(t, workflow, "turing-backend/mcp-files", "go vet ./...")
	requireRunsIn(t, workflow, "turing-backend/mcp-files", "go build ./cmd/server")
	// mcp-system is a separate module; nothing else in CI compiles it.
	requireRunsIn(t, workflow, "turing-backend/mcp-system", "go test -race ./... -count=1")
	requireRunsIn(t, workflow, "turing-backend/mcp-system", "go vet ./...")
	requireRunsIn(t, workflow, "turing-backend/mcp-system", "go build ./...")

	// Lint must cover all three modules, with the repo config pinned explicitly
	// so a missed config lookup cannot silently downgrade this to defaults.
	requireContains(t, workflow, "go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@")
	// The trailing ./.github/workflows is load-bearing and is asserted as part of
	// the same string: `./...` skips dot-directories, so dropping it would leave
	// this very file unlinted while the command still looked correct.
	requireContains(t, workflow, `golangci-lint run --config "$GITHUB_WORKSPACE/.golangci.yml" --build-tags sqlite_fts5 ./... ./.github/workflows`)
	requireRunsIn(t, workflow, "turing-backend/mcp-files", `golangci-lint run --config "$GITHUB_WORKSPACE/.golangci.yml" ./...`)
	requireRunsIn(t, workflow, "turing-backend/mcp-system", `golangci-lint run --config "$GITHUB_WORKSPACE/.golangci.yml" ./...`)

	protoJob := requireIndentedBlock(t, workflow, "  proto-and-scripts:", 2)
	requireContains(t, protoJob, "uses: bufbuild/buf-action@37ac33d8960807670a6e9719080e885197b09cc6 # v1.7.0")
	requireContains(t, protoJob, `version: "1.72.0"`)
	requireContains(t, protoJob, "setup_only: true")
	requireContains(t, protoJob, `TURING_REQUIRE_BUF=1 go test ./tools/proto -run '^TestBreaking' -count=1`)
	requireContains(t, protoJob, `tools/proto/breaking.sh "origin/${GITHUB_BASE_REF:-main}"`)
	requireContains(t, protoJob, "tools/proto/check.sh")
	requireContains(t, protoJob, `bash -n "$script"`)
	for _, script := range []string{
		"tools/proto/breaking.sh",
		"tools/sqlcipher/build.sh",
		"turing-backend/scripts/compose.sh",
		"turing-backend/scripts/dev.sh",
		"turing-backend/scripts/init.sh",
		"turing-backend/scripts/reset.sh",
		"turing-backend/scripts/rotate-client-key.sh",
		"turing-backend/scripts/smoke-grpc.sh",
		"turing-backend/scripts/smoke.sh",
		"turing-backend/scripts/verify-tool-loop.sh",
		"turing-backend/turing",
		".github/scripts/ci-changes.sh",
		".github/scripts/publish-android-debug.sh",
	} {
		requireContains(t, protoJob, script)
	}
	goProtoPin := extractSinglePin(t, protoJob, `protoc-gen-go@(v[0-9]+\.[0-9]+\.[0-9]+)`)
	goGRPCProtoPin := extractSinglePin(t, protoJob, `protoc-gen-go-grpc@v([0-9]+\.[0-9]+\.[0-9]+)`)
	dartProtoPin := extractSinglePin(t, protoJob, `dart pub global activate protoc_plugin ([0-9]+\.[0-9]+\.[0-9]+)`)
	requireContains(t, protoJob, "go-proto-plugins-${{ runner.os }}-${{ runner.arch }}-go1.26-"+goProtoPin+"-"+goGRPCProtoPin)
	requireContains(t, protoJob, "dart-protoc-plugin-${{ runner.os }}-${{ runner.arch }}-${{ steps.dart-sdk.outputs.hash }}-"+dartProtoPin)
	requireContains(t, workflow, "uses: dart-lang/setup-dart@v1")
	requireContains(t, workflow, "dart pub global activate protoc_plugin 25.1.0")
	requireContains(t, workflow, `echo "$HOME/.pub-cache/bin" >> "$GITHUB_PATH"`)
	requireContains(t, workflow, "go test -tags sqlite_fts5 ./.github/workflows")
	requireContains(t, workflow, "flutter analyze")
	requireContains(t, workflow, "flutter test")
}

// stepIndent is the column commands sit at inside ci.yml's `run: |` blocks
// (6 for the step, 2 for the block scalar, 2 for the script body).
const stepIndent = "\n          "

// requireRunsIn asserts that command is the line immediately after `cd dir`,
// so the assertion is pinned to one specific job step rather than being
// satisfiable by an identical command in some other module's job.
func requireRunsIn(t *testing.T, workflow string, dir string, command string) {
	t.Helper()
	requireContains(t, workflow, "cd "+dir+stepIndent+command)
}

func TestCIWorkflowRunsPinnedLintInRootAndNestedModules(t *testing.T) {
	data, err := os.ReadFile("ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	workflow := string(data)
	if got := strings.Count(workflow, "\n  lint:\n"); got != 1 {
		t.Fatalf("lint job count = %d, want exactly one", got)
	}
	lintJob := requireIndentedBlock(t, workflow, "  lint:", 2)
	requireContains(t, lintJob, `go-version: "1.26.x"`)
	// Every Go job must pin the same toolchain, and each is asserted inside its
	// own job block rather than by counting occurrences across the file — a
	// count is satisfied by any five, including five copies in one job and none
	// in another. All modules declare `go 1.26.0`, so a
	// job that drifted back to 1.23.x would not fail outright: with the default
	// GOTOOLCHAIN=auto it would silently switch toolchains and pass, which is
	// exactly how the pins fell out of step before #92 and #115 repaired them.
	// Only this assertion makes that drift visible.
	for _, job := range []string{"  docs-guards:", "  go:", "  go-sqlcipher:", "  mcp-files:", "  mcp-system:", "  proto-and-scripts:"} {
		requireContains(t, requireIndentedBlock(t, workflow, job, 2), `go-version: "1.26.x"`)
	}
	requireContains(t, lintJob, "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2")
	lintPin := extractSinglePin(t, lintJob, `golangci-lint/v2/cmd/golangci-lint@(v[0-9]+\.[0-9]+\.[0-9]+)`)
	requireContains(t, lintJob, "golangci-lint-${{ runner.os }}-${{ runner.arch }}-go1.26-"+lintPin+"-")
	requireContains(t, lintJob, `golangci-lint run --config "$GITHUB_WORKSPACE/.golangci.yml" --build-tags sqlite_fts5 ./... ./.github/workflows`)
	requireRunsIn(t, lintJob, "turing-backend/mcp-files", `golangci-lint run --config "$GITHUB_WORKSPACE/.golangci.yml" ./...`)
	requireRunsIn(t, lintJob, "turing-backend/mcp-system", `golangci-lint run --config "$GITHUB_WORKSPACE/.golangci.yml" ./...`)
}

// TestCIFlutterJobBuildsTheLinuxDesktopApp pins the proof that the app runs on
// the server, which is the supported setup until SEC-001 pairs other devices
// (host-command design, section 6.4). Nothing else in CI compiles the Linux
// runner, and flutter_secure_storage_linux cannot link without libsecret.
//
// Every requirement is asserted inside the flutter job's own block, because
// "flutter test" and the package names would otherwise be satisfied by a step
// added to some other job.
func TestCIFlutterJobBuildsTheLinuxDesktopApp(t *testing.T) {
	data, err := os.ReadFile("ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	flutterJob := requireIndentedBlock(t, string(data), "  flutter:", 2)

	requireContains(t, flutterJob, "working-directory: turing-client/turing_app")
	for _, snippet := range []string{
		"libsecret-1-dev",
		"libgtk-3-dev",
		"ninja-build",
		"flutter build linux",
	} {
		requireContains(t, flutterJob, snippet)
	}
	requireInOrder(t, flutterJob,
		"run: flutter test\n",
		"name: Install Linux desktop build dependencies",
		"sudo apt-get install -y --no-install-recommends",
		"name: Build the Linux desktop app",
		"run: flutter build linux --debug",
	)
}

func extractSinglePin(t *testing.T, text, pattern string) string {
	t.Helper()
	matches := regexp.MustCompile(pattern).FindAllStringSubmatch(text, -1)
	if len(matches) != 1 {
		t.Fatalf("pattern %q matched %d times, want 1", pattern, len(matches))
	}
	return matches[0][1]
}

func TestCIWorkflowCancelsSupersededPRRunsAndGatesSubsystemJobs(t *testing.T) {
	data, err := os.ReadFile("ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	workflow := string(data)

	concurrency := requireIndentedBlock(t, workflow, "concurrency:", 0)
	requireContains(t, concurrency, "group: ${{ github.workflow }}-${{ github.event_name }}-${{ github.event.pull_request.number || github.run_id }}")
	requireContains(t, concurrency, "cancel-in-progress: ${{ github.event_name == 'pull_request' }}")

	changesJob := requireIndentedBlock(t, workflow, "  changes:", 2)
	requireContains(t, changesJob, "bash .github/scripts/ci-changes.sh github")

	for jobHeader, output := range map[string]string{
		"  go:":           "go",
		"  go-sqlcipher:": "go_sqlcipher",
		"  flutter:":      "flutter",
		"  mcp-files:":    "mcp_files",
		"  mcp-system:":   "mcp_system",
		"  lint:":         "lint",
	} {
		block := requireIndentedBlock(t, workflow, jobHeader, 2)
		requireContains(t, block, "needs: changes")
		requireContains(t, block, "if: ${{ !cancelled() && needs.changes.outputs."+output+" != 'false' }}")
	}

	// Light non-race Go jobs share one 3-module cache key, while heavy -race
	// and SQLCipher CGO jobs keep isolated cache keys so fast jobs never
	// shadow their build caches.
	sharedLightKey := "          cache-dependency-path: |\n            go.sum\n            turing-backend/mcp-files/go.sum\n            turing-backend/mcp-system/go.sum"
	for _, jobHeader := range []string{"  docs-guards:", "  lint:", "  proto-and-scripts:"} {
		requireContains(t, requireIndentedBlock(t, workflow, jobHeader, 2), sharedLightKey)
	}
	requireContains(t, requireIndentedBlock(t, workflow, "  go:", 2), "          cache-dependency-path: go.sum\n")
	requireContains(t, requireIndentedBlock(t, workflow, "  go-sqlcipher:", 2), "          cache-dependency-path: |\n            go.sum\n            tools/sqlcipher/build.sh\n")
}

func TestAndroidDebugAPKWorkflowCoversBuildAndSafeRelease(t *testing.T) {
	data, err := os.ReadFile("android-debug-apk.yml")
	if err != nil {
		t.Fatal(err)
	}

	type concurrencySpec struct {
		Group            string `yaml:"group"`
		CancelInProgress any    `yaml:"cancel-in-progress"`
	}
	type stepSpec struct {
		Name             string            `yaml:"name"`
		Uses             string            `yaml:"uses"`
		If               string            `yaml:"if"`
		WorkingDirectory string            `yaml:"working-directory"`
		Run              string            `yaml:"run"`
		With             map[string]any    `yaml:"with"`
		Env              map[string]string `yaml:"env"`
	}
	type jobSpec struct {
		Needs       any               `yaml:"needs"`
		If          string            `yaml:"if"`
		RunsOn      string            `yaml:"runs-on"`
		Concurrency concurrencySpec   `yaml:"concurrency"`
		Permissions map[string]string `yaml:"permissions"`
		Outputs     map[string]string `yaml:"outputs"`
		Steps       []stepSpec        `yaml:"steps"`
	}
	var wf struct {
		Name string `yaml:"name"`
		On   struct {
			Push struct {
				Branches []string `yaml:"branches"`
				Paths    []string `yaml:"paths"`
			} `yaml:"push"`
			PullRequest struct {
				Paths []string `yaml:"paths"`
			} `yaml:"pull_request"`
			WorkflowDispatch struct {
				Inputs map[string]struct {
					Default any    `yaml:"default"`
					Type    string `yaml:"type"`
				} `yaml:"inputs"`
			} `yaml:"workflow_dispatch"`
		} `yaml:"on"`
		Permissions map[string]string  `yaml:"permissions"`
		Jobs        map[string]jobSpec `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(data, &wf); err != nil {
		t.Fatalf("android-debug-apk.yml invalid YAML: %v", err)
	}

	if !slices.Equal(wf.On.Push.Branches, []string{"main"}) {
		t.Fatalf("push branches = %v, want [main]", wf.On.Push.Branches)
	}
	wantPushPaths := []string{
		"turing-client/turing_app/**",
		"!turing-client/turing_app/**/*.md",
		"!turing-client/turing_app/test/**",
		"!turing-client/turing_app/ios/**",
		"!turing-client/turing_app/linux/**",
		"!turing-client/turing_app/macos/**",
		"!turing-client/turing_app/web/**",
		"!turing-client/turing_app/windows/**",
		"proto/**",
		".github/workflows/android-debug-apk.yml",
		".github/scripts/publish-android-debug.sh",
	}
	if !slices.Equal(wf.On.Push.Paths, wantPushPaths) {
		t.Fatalf("push paths = %v, want %v", wf.On.Push.Paths, wantPushPaths)
	}
	wantPRPaths := []string{
		"turing-client/turing_app/android/**",
		".github/workflows/android-debug-apk.yml",
		".github/scripts/publish-android-debug.sh",
	}
	if !slices.Equal(wf.On.PullRequest.Paths, wantPRPaths) {
		t.Fatalf("pull_request paths = %v, want %v", wf.On.PullRequest.Paths, wantPRPaths)
	}
	if wf.On.WorkflowDispatch.Inputs["release_tag"].Default != "" {
		t.Fatalf("workflow_dispatch release_tag default = %v, want empty string (auto-generated per-build tag)", wf.On.WorkflowDispatch.Inputs["release_tag"].Default)
	}
	if wf.On.WorkflowDispatch.Inputs["publish_release"].Default != true {
		t.Fatalf("workflow_dispatch publish_release default = %v, want true", wf.On.WorkflowDispatch.Inputs["publish_release"].Default)
	}

	if len(wf.Permissions) != 1 || wf.Permissions["contents"] != "read" {
		t.Fatalf("top-level permissions = %v, want contents: read only", wf.Permissions)
	}

	buildJob, ok := wf.Jobs["build"]
	if !ok {
		t.Fatal("missing build job")
	}
	if len(buildJob.Permissions) != 1 || buildJob.Permissions["contents"] != "read" {
		t.Fatalf("build permissions = %v, want contents: read only", buildJob.Permissions)
	}
	if buildJob.Concurrency.Group != "android-debug-apk-build-${{ github.event_name }}-${{ github.event.pull_request.number || github.run_id }}" ||
		buildJob.Concurrency.CancelInProgress != "${{ github.event_name == 'pull_request' }}" {
		t.Fatalf("build concurrency = %+v, want per-run main group with PR-only cancellation", buildJob.Concurrency)
	}
	if len(buildJob.Outputs) != 2 ||
		buildJob.Outputs["app_version"] != "${{ steps.meta.outputs.app_version }}" ||
		buildJob.Outputs["release_tag"] != "${{ steps.meta.outputs.release_tag }}" {
		t.Fatalf("build outputs = %v, want exact meta step outputs", buildJob.Outputs)
	}

	var metaIdx, validateIdx, setupJavaIdx, buildAPKIdx, stageIdx, uploadIdx = -1, -1, -1, -1, -1, -1
	var metaScript string
	wantValidateIf := "${{ github.event_name != 'pull_request' && (github.event_name != 'workflow_dispatch' || inputs.publish_release) }}"
	for i, step := range buildJob.Steps {
		if strings.Contains(step.Run, "android-debug-v${base_version}-b${build_number}-${GITHUB_SHA::7}") &&
			step.Env["INPUT_RELEASE_TAG"] == "${{ inputs.release_tag }}" {
			metaIdx = i
			metaScript = step.Run
		}
		if strings.Contains(step.Run, "publish-android-debug.sh --validate-only") &&
			step.Env["RELEASE_TAG"] == "${{ steps.meta.outputs.release_tag }}" &&
			step.If == wantValidateIf {
			validateIdx = i
		}
		if step.Uses == "actions/setup-java@v6" && step.With["java-version"] == "17" {
			setupJavaIdx = i
		}
		if strings.TrimSpace(step.Run) == `flutter build apk --release --split-per-abi --android-project-arg=force-version-code-ignoring-abi=true --build-name="$BUILD_NAME" --build-number="$BUILD_NUMBER"` &&
			step.WorkingDirectory == "turing-client/turing_app" &&
			step.Env["BUILD_NAME"] == "${{ steps.meta.outputs.build_name }}" &&
			step.Env["BUILD_NUMBER"] == "${{ steps.meta.outputs.build_number }}" {
			buildAPKIdx = i
		}
		if strings.Contains(step.Run, "arm64-v8a armeabi-v7a x86_64") &&
			strings.Contains(step.Run, "app-${abi}-release.apk") &&
			strings.Contains(step.Run, "turing-agent-android-${abi}.apk") {
			stageIdx = i
		}
		if step.Uses == "actions/upload-artifact@v7" &&
			step.With["name"] == "turing-agent-android-apks" &&
			step.With["retention-days"] == 14 {
			uploadIdx = i
		}
	}
	if metaIdx < 0 || validateIdx < 0 || setupJavaIdx < 0 || metaIdx > validateIdx || validateIdx > setupJavaIdx {
		t.Fatalf("meta (%d) -> fail-fast validation (%d) must run before Java setup (%d)", metaIdx, validateIdx, setupJavaIdx)
	}
	if buildAPKIdx < 0 || stageIdx < 0 || uploadIdx < 0 || buildAPKIdx > stageIdx || stageIdx > uploadIdx {
		t.Fatalf("flutter build apk --release --split-per-abi (%d) -> stage (%d) -> upload-artifact (%d) out of order or missing", buildAPKIdx, stageIdx, uploadIdx)
	}

	// Execute the parsed meta step script against the live repo pubspec and
	// fixture pubspecs (valid, pre-release, malformed, missing) with captured stderr.
	runMetaInDir := func(dir, inputTag, runNumber string) (map[string]string, string, error) {
		tmp := t.TempDir()
		outFile := filepath.Join(tmp, "github_output")
		cmd := exec.Command("bash", "-c", metaScript)
		cmd.Dir = dir
		var stderr strings.Builder
		cmd.Stderr = &stderr
		cmd.Env = append(os.Environ(),
			"GITHUB_OUTPUT="+outFile,
			"GITHUB_RUN_NUMBER="+runNumber,
			"GITHUB_SHA=1234567890abcdef1234567890abcdef12345678",
			"INPUT_RELEASE_TAG="+inputTag,
		)
		err := cmd.Run()
		raw, _ := os.ReadFile(outFile)
		parsed := map[string]string{}
		for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
			if k, v, ok := strings.Cut(line, "="); ok {
				parsed[k] = v
			}
		}
		return parsed, stderr.String(), err
	}
	makeFixtureDir := func(pubspecBody string) string {
		dir := t.TempDir()
		appDir := filepath.Join(dir, "turing-client", "turing_app")
		if err := os.MkdirAll(appDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(appDir, "pubspec.yaml"), []byte(pubspecBody), 0o644); err != nil {
			t.Fatal(err)
		}
		return dir
	}

	repoRoot := filepath.Join("..", "..")
	if out, stderr, err := runMetaInDir(repoRoot, "", "42"); err != nil ||
		!strings.HasPrefix(out["release_tag"], "android-debug-v") ||
		!strings.HasSuffix(out["release_tag"], "-b42-1234567") ||
		out["build_number"] != "42" ||
		!strings.HasSuffix(out["build_name"], "-debug.42") ||
		out["app_version"] != out["build_name"]+"+42" {
		t.Fatalf("live repo meta output = %v err=%v stderr=%q", out, err, stderr)
	}
	if out, stderr, err := runMetaInDir(repoRoot, "v1.0.0-debug.9", "42"); err != nil ||
		out["release_tag"] != "v1.0.0-debug.9" ||
		out["build_number"] != "42" ||
		out["app_version"] != out["build_name"]+"+42" {
		t.Fatalf("custom meta output = %v err=%v stderr=%q", out, err, stderr)
	}
	for _, tc := range []struct {
		name     string
		pubspec  string
		wantName string
		wantTag  string
		wantVer  string
	}{
		{
			name:     "standard version with build number",
			pubspec:  "name: turing_flutter_app\nversion: 1.0.0+1\n",
			wantName: "1.0.0-debug.42",
			wantTag:  "android-debug-v1.0.0-b42-1234567",
			wantVer:  "1.0.0-debug.42+42",
		},
		{
			name:     "standard version without build number",
			pubspec:  "name: turing_flutter_app\nversion: 2.3.4\n",
			wantName: "2.3.4-debug.42",
			wantTag:  "android-debug-v2.3.4-b42-1234567",
			wantVer:  "2.3.4-debug.42+42",
		},
		{
			name:     "pre-release semver version",
			pubspec:  "name: turing_flutter_app\nversion: 1.0.0-rc.1+1\n",
			wantName: "1.0.0-rc.1-debug.42",
			wantTag:  "android-debug-v1.0.0-rc.1-b42-1234567",
			wantVer:  "1.0.0-rc.1-debug.42+42",
		},
	} {
		out, stderr, err := runMetaInDir(makeFixtureDir(tc.pubspec), "", "42")
		if err != nil || out["build_name"] != tc.wantName || out["build_number"] != "42" ||
			out["release_tag"] != tc.wantTag || out["app_version"] != tc.wantVer {
			t.Fatalf("%s: out=%v err=%v stderr=%q", tc.name, out, err, stderr)
		}
	}
	if _, stderr, err := runMetaInDir(repoRoot, "good\nrelease_tag=injected", "42"); err == nil || !strings.Contains(stderr, "invalid release_tag") {
		t.Fatalf("multiline tag: err=%v stderr=%q, want invalid release_tag", err, stderr)
	}
	if _, stderr, err := runMetaInDir(repoRoot, "", "0"); err == nil || !strings.Contains(stderr, "invalid GITHUB_RUN_NUMBER") {
		t.Fatalf("zero run number: err=%v stderr=%q, want invalid GITHUB_RUN_NUMBER", err, stderr)
	}
	if _, stderr, err := runMetaInDir(makeFixtureDir("name: turing_flutter_app\nversion: 1.2+1\n"), "", "42"); err == nil || !strings.Contains(stderr, "invalid base version") {
		t.Fatalf("malformed pubspec version: err=%v stderr=%q, want invalid base version", err, stderr)
	}
	if _, stderr, err := runMetaInDir(makeFixtureDir("name: turing_flutter_app\n"), "", "42"); err == nil || !strings.Contains(stderr, "failed to read version") {
		t.Fatalf("missing pubspec version: err=%v stderr=%q, want failed to read version", err, stderr)
	}

	// Guard that Android Gradle continues forwarding Flutter's --build-name / --build-number flags.
	gradleBytes, err := os.ReadFile(filepath.Join(repoRoot, "turing-client", "turing_app", "android", "app", "build.gradle.kts"))
	if err != nil {
		t.Fatal(err)
	}
	gradleSrc := string(gradleBytes)
	if !strings.Contains(gradleSrc, "versionCode = flutter.versionCode") || !strings.Contains(gradleSrc, "versionName = flutter.versionName") {
		t.Fatal("android/app/build.gradle.kts must forward flutter.versionCode and flutter.versionName")
	}

	releaseJob, ok := wf.Jobs["release"]
	if !ok {
		t.Fatal("missing release job")
	}
	if releaseJob.Needs != "build" {
		t.Fatalf("release needs = %v, want build", releaseJob.Needs)
	}
	if len(releaseJob.Permissions) != 1 || releaseJob.Permissions["contents"] != "write" {
		t.Fatalf("release permissions = %v, want contents: write only", releaseJob.Permissions)
	}
	wantReleaseIf := "${{ success() && github.event_name != 'pull_request' && (github.event_name != 'workflow_dispatch' || inputs.publish_release) }}"
	if releaseJob.If != wantReleaseIf {
		t.Fatalf("release if = %q, want %q", releaseJob.If, wantReleaseIf)
	}
	if strings.Contains(releaseJob.If, "!cancelled()") || strings.Contains(releaseJob.If, "always()") {
		t.Fatalf("release if must not bypass success(): %q", releaseJob.If)
	}
	if releaseJob.Concurrency.Group != "android-debug-apk-release-${{ needs.build.outputs.release_tag }}" ||
		releaseJob.Concurrency.CancelInProgress != false {
		t.Fatalf("release concurrency = %+v, want non-cancelling tag-scoped group", releaseJob.Concurrency)
	}
	foundDownload := false
	foundPublish := false
	for _, step := range releaseJob.Steps {
		if step.Uses == "actions/download-artifact@v8" &&
			step.With["name"] == "turing-agent-android-apks" {
			foundDownload = true
		}
		if strings.TrimSpace(step.Run) == "bash .github/scripts/publish-android-debug.sh" &&
			step.Env["RELEASE_TAG"] == "${{ needs.build.outputs.release_tag }}" &&
			step.Env["APP_VERSION"] == "${{ needs.build.outputs.app_version }}" {
			foundPublish = true
		}
	}
	if !foundDownload {
		t.Fatal("release job missing matching download-artifact step for turing-agent-android-apks")
	}
	if !foundPublish {
		t.Fatal("release job missing publish-android-debug.sh invocation with RELEASE_TAG and APP_VERSION env")
	}
}

func TestPublishAndroidDebugScriptEnforcesTagRefChecksumAndReleaseLifecycle(t *testing.T) {
	runScript := func(t *testing.T, args []string, extraEnv []string, ghScript string, corruptABI string, omitABI string) (string, string, string, error) {
		t.Helper()
		tmp := t.TempDir()
		fakeBin := filepath.Join(tmp, "bin")
		distDir := filepath.Join(tmp, "dist")
		logFile := filepath.Join(tmp, "gh.log")
		if err := os.MkdirAll(fakeBin, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(distDir, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, abi := range []string{"arm64-v8a", "armeabi-v7a", "x86_64"} {
			if abi == omitABI {
				continue
			}
			apkName := "turing-agent-android-" + abi + ".apk"
			apkBytes := []byte("fake-android-release-apk-payload-" + abi)
			if err := os.WriteFile(filepath.Join(distDir, apkName), apkBytes, 0o644); err != nil {
				t.Fatal(err)
			}
			sum := sha256.Sum256(apkBytes)
			sumHex := hex.EncodeToString(sum[:])
			if abi == corruptABI {
				sumHex = strings.Repeat("0", 64)
			}
			if err := os.WriteFile(filepath.Join(distDir, apkName+".sha256"), []byte(sumHex+"  "+apkName+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		ghPath := filepath.Join(fakeBin, "gh")
		if err := os.WriteFile(ghPath, []byte(ghScript), 0o755); err != nil {
			t.Fatal(err)
		}

		cmdArgs := append([]string{"../scripts/publish-android-debug.sh"}, args...)
		cmd := exec.Command("bash", cmdArgs...)
		var stdout, stderr strings.Builder
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		baseEnv := []string{
			"PATH=" + fakeBin + string(os.PathListSeparator) + os.Getenv("PATH"),
			"GITHUB_REPOSITORY=mcasillas17/TuringAgent",
			"GITHUB_REF=refs/heads/main",
			"GITHUB_SHA=1234567890abcdef1234567890abcdef12345678",
			"APP_VERSION=1.0.0+1",
			"DIST_DIR=" + distDir,
			"GH_LOG=" + logFile,
		}
		cmd.Env = append(baseEnv, extraEnv...)
		err := cmd.Run()
		logBytes, _ := os.ReadFile(logFile)
		return stdout.String(), stderr.String(), string(logBytes), err
	}

	const absentGH = `#!/usr/bin/env bash
printf '%s\n' "$*" >> "$GH_LOG"
case "$1 $2" in
  "api -i")
    printf 'HTTP/2.0 404 Not Found\n\n{"message":"Not Found"}\n'
    exit 1
    ;;
  "release create")
    exit 0
    ;;
  *)
    exit 1
    ;;
esac`

	for _, badTag := range []string{".", "..", "v1..2", "v1.lock", "v1.", "-leading", "bad tag"} {
		t.Run("rejects invalid tag "+badTag, func(t *testing.T) {
			_, stderr, log, err := runScript(t, []string{"--validate-only"}, []string{"RELEASE_TAG=" + badTag}, absentGH, "", "")
			if err == nil {
				t.Fatalf("expected error for invalid tag %q", badTag)
			}
			if !strings.Contains(stderr, "invalid release_tag") {
				t.Fatalf("stderr = %q, want invalid release_tag", stderr)
			}
			if log != "" {
				t.Fatalf("unexpected gh invocations for invalid tag: %s", log)
			}
		})
	}

	t.Run("refuses publishing from non-main ref for generated and custom tags", func(t *testing.T) {
		for _, tag := range []string{"android-debug-v1.0.0-b42-1234567", "v1.0.0-debug.1"} {
			_, stderr, log, err := runScript(t, []string{"--validate-only"}, []string{
				"GITHUB_REF=refs/heads/feature-branch",
				"RELEASE_TAG=" + tag,
			}, absentGH, "", "")
			if err == nil {
				t.Fatalf("expected non-main refusal for tag %q", tag)
			}
			if !strings.Contains(stderr, "refusing to publish release") {
				t.Fatalf("stderr = %q, want non-main refusal", stderr)
			}
			if log != "" {
				t.Fatalf("unexpected gh calls on non-main ref: %s", log)
			}
		}
	})

	t.Run("refuses overwriting any existing release including legacy rolling tag", func(t *testing.T) {
		for _, tag := range []string{"v1.0.0-debug.1", "android-debug-latest"} {
			gh := `#!/usr/bin/env bash
printf '%s\n' "$*" >> "$GH_LOG"
printf 'HTTP/2.0 200 OK\n\n{}\n'
exit 0`
			_, stderr, log, err := runScript(t, nil, []string{"RELEASE_TAG=" + tag}, gh, "", "")
			if err == nil || !strings.Contains(stderr, "refusing to overwrite an existing release") {
				t.Fatalf("tag=%q err=%v stderr=%q, want existing release refusal", tag, err, stderr)
			}
			if strings.Contains(log, "release upload") || strings.Contains(log, "PATCH") || strings.Contains(log, "release create") {
				t.Fatalf("must not mutate or overwrite existing release %q: %s", tag, log)
			}
		}
	})

	t.Run("refuses existing git tag without a release", func(t *testing.T) {
		gh := `#!/usr/bin/env bash
printf '%s\n' "$*" >> "$GH_LOG"
case "$*" in
  *"releases/tags/v1.0.0-debug.2"*) printf 'HTTP/2.0 404 Not Found\n\n{}\n'; exit 1 ;;
  *"git/ref/tags/v1.0.0-debug.2"*) printf 'HTTP/2.0 200 OK\n\n{}\n'; exit 0 ;;
  *) exit 1 ;;
esac`
		_, stderr, log, err := runScript(t, nil, []string{"RELEASE_TAG=v1.0.0-debug.2"}, gh, "", "")
		if err == nil || !strings.Contains(stderr, "refusing to attach a release to an existing tag") {
			t.Fatalf("err=%v stderr=%q, want existing git tag refusal", err, stderr)
		}
		if strings.Contains(log, "release create") {
			t.Fatalf("must not invoke release create when git tag exists: %s", log)
		}
	})

	t.Run("fails closed on non-404 API error", func(t *testing.T) {
		gh := `#!/usr/bin/env bash
printf '%s\n' "$*" >> "$GH_LOG"
printf 'HTTP/2.0 500 Internal Server Error\n\n{"message":"boom"}\n'
exit 1`
		_, stderr, log, err := runScript(t, []string{"--validate-only"}, []string{"RELEASE_TAG=v1.0.0-debug.3"}, gh, "", "")
		if err == nil || !strings.Contains(stderr, "failed to inspect") {
			t.Fatalf("err=%v stderr=%q, want fail-closed API error", err, stderr)
		}
		if strings.Contains(log, "release create") {
			t.Fatalf("unexpected release create on API error: %s", log)
		}
	})

	t.Run("validate-only succeeds without publishing when tag is absent", func(t *testing.T) {
		_, stderr, log, err := runScript(t, []string{"--validate-only"}, []string{"RELEASE_TAG=v1.0.0-debug.4"}, absentGH, "", "")
		if err != nil {
			t.Fatalf("validate-only failed: %v\nstderr: %s", err, stderr)
		}
		if strings.Contains(log, "release create") {
			t.Fatalf("validate-only must not publish: %s", log)
		}
	})

	t.Run("fails closed on checksum mismatch for any ABI before publishing", func(t *testing.T) {
		for _, corruptABI := range []string{"arm64-v8a", "x86_64"} {
			_, _, log, err := runScript(t, nil, []string{"RELEASE_TAG=android-debug-v1.0.0-b42-1234567"}, absentGH, corruptABI, "")
			if err == nil {
				t.Fatalf("expected checksum verification failure for %s", corruptABI)
			}
			if strings.Contains(log, "release create") {
				t.Fatalf("must not publish when %s checksum mismatches: %s", corruptABI, log)
			}
		}
	})

	t.Run("fails closed when any ABI APK is missing", func(t *testing.T) {
		_, _, log, err := runScript(t, nil, []string{"RELEASE_TAG=android-debug-v1.0.0-b42-1234567"}, absentGH, "", "armeabi-v7a")
		if err == nil {
			t.Fatal("expected missing ABI failure")
		}
		if strings.Contains(log, "release create") {
			t.Fatalf("must not publish when an ABI APK is missing: %s", log)
		}
	})

	t.Run("creates fresh immutable pre-release with all split ABIs and honest debug-signed notes", func(t *testing.T) {
		gh := `#!/usr/bin/env bash
printf '%s\n' "$*" >> "$GH_LOG"
case "$1 $2" in
  "api -i")
    printf 'HTTP/2.0 404 Not Found\n\n{}\n'
    exit 1
    ;;
  "release create")
    for ((i=1; i<=$#; i++)); do
      if [ "${!i}" = "--notes-file" ]; then
        next=$((i+1))
        cat "${!next}" >> "$GH_LOG"
      fi
    done
    exit 0
    ;;
  *) exit 1 ;;
esac`
		_, stderr, log, err := runScript(t, nil, []string{"RELEASE_TAG=android-debug-v1.0.0-b42-1234567"}, gh, "", "")
		if err != nil {
			t.Fatalf("publish failed: %v\nstderr: %s", err, stderr)
		}
		for _, want := range []string{
			"release create --repo mcasillas17/TuringAgent android-debug-v1.0.0-b42-1234567",
			"/turing-agent-android-arm64-v8a.apk ",
			"/turing-agent-android-arm64-v8a.apk.sha256 ",
			"/turing-agent-android-armeabi-v7a.apk ",
			"/turing-agent-android-armeabi-v7a.apk.sha256 ",
			"/turing-agent-android-x86_64.apk ",
			"/turing-agent-android-x86_64.apk.sha256 ",
			"--target 1234567890abcdef1234567890abcdef12345678",
			"--prerelease",
			"Turing Agent Android Sideload APKs (android-debug-v1.0.0-b42-1234567 — v1.0.0+1, 1234567)",
			"flutter build apk --release --split-per-abi",
			"adb uninstall dev.turingagent.app",
			"ephemeral per-runner Android debug keystore",
		} {
			if !strings.Contains(log, want) {
				t.Fatalf("publish log missing %q:\n%s", want, log)
			}
		}
	})

	t.Run("propagates failure when gh release create fails", func(t *testing.T) {
		gh := `#!/usr/bin/env bash
printf '%s\n' "$*" >> "$GH_LOG"
case "$1 $2" in
  "api -i")
    printf 'HTTP/2.0 404 Not Found\n\n{}\n'
    exit 1
    ;;
  "release create")
    echo "release create failed" >&2
    exit 1
    ;;
  *) exit 1 ;;
esac`
		_, stderr, _, err := runScript(t, nil, []string{"RELEASE_TAG=android-debug-v1.0.0-b43-1234567"}, gh, "", "")
		if err == nil || !strings.Contains(stderr, "release create failed") {
			t.Fatalf("err=%v stderr=%q, want non-zero release create failure", err, stderr)
		}
	})
}

func TestCIChangeClassifierCoversSubsystemDependenciesAndFailsSafe(t *testing.T) {
	cases := []struct {
		name  string
		paths string
		want  map[string]string
	}{
		{
			name:  "empty input fails safe to all true",
			paths: "",
			want:  map[string]string{"go": "true", "go_sqlcipher": "true", "flutter": "true", "mcp_files": "true", "mcp_system": "true", "lint": "true"},
		},
		{
			name:  "docs only skips all gated subsystem jobs",
			paths: "CLAUDE.md\ndocs/NORTH_STAR.md\n",
			want:  map[string]string{"go": "false", "go_sqlcipher": "false", "flutter": "false", "mcp_files": "false", "mcp_system": "false", "lint": "false"},
		},
		{
			name:  "flutter only skips Go, SQLCipher, lint, and MCP modules",
			paths: "turing-client/turing_app/lib/app.dart\n",
			want:  map[string]string{"go": "false", "go_sqlcipher": "false", "flutter": "true", "mcp_files": "false", "mcp_system": "false", "lint": "false"},
		},
		{
			name:  "tools docs test change triggers lint only (docs-guards runs unconditionally)",
			paths: "tools/docs/versions_test.go\n",
			want:  map[string]string{"go": "false", "go_sqlcipher": "false", "flutter": "false", "mcp_files": "false", "mcp_system": "false", "lint": "true"},
		},
		{
			name:  "root dockerignore triggers go security tests",
			paths: ".dockerignore\n",
			want:  map[string]string{"go": "true", "go_sqlcipher": "false", "flutter": "false", "mcp_files": "false", "mcp_system": "false", "lint": "false"},
		},
		{
			name:  "root gitignore triggers go backup containment tests",
			paths: ".gitignore\n",
			want:  map[string]string{"go": "true", "go_sqlcipher": "false", "flutter": "false", "mcp_files": "false", "mcp_system": "false", "lint": "false"},
		},
		{
			name:  "tracked backup database path triggers go backup containment tests",
			paths: "data.backup-20261231/turing.db\n",
			want:  map[string]string{"go": "true", "go_sqlcipher": "false", "flutter": "false", "mcp_files": "false", "mcp_system": "false", "lint": "false"},
		},
		{
			name:  "orchestrator Go change triggers go, sqlcipher, mcp-files, and lint",
			paths: "turing-backend/orchestrator-go/internal/app/app.go\n",
			want:  map[string]string{"go": "true", "go_sqlcipher": "true", "flutter": "false", "mcp_files": "true", "mcp_system": "false", "lint": "true"},
		},
		{
			name:  "shared internal Go package triggers go, sqlcipher, mcp-files, and lint",
			paths: "turing-backend/internal/dbkey/key.go\n",
			want:  map[string]string{"go": "true", "go_sqlcipher": "true", "flutter": "false", "mcp_files": "true", "mcp_system": "false", "lint": "true"},
		},
		{
			name:  "approvalpreview package triggers go, sqlcipher, mcp-files, and lint",
			paths: "turing-backend/approvalpreview/preview.go\n",
			want:  map[string]string{"go": "true", "go_sqlcipher": "true", "flutter": "false", "mcp_files": "true", "mcp_system": "false", "lint": "true"},
		},
		{
			name:  "agent-runtime Go change triggers go and lint without sqlcipher or mcp-files",
			paths: "turing-backend/agent-runtime-go/internal/llm/local.go\n",
			want:  map[string]string{"go": "true", "go_sqlcipher": "false", "flutter": "false", "mcp_files": "false", "mcp_system": "false", "lint": "true"},
		},
		{
			name:  "sqlcipher build script triggers go and sqlcipher without mcp or flutter",
			paths: "tools/sqlcipher/build.sh\n",
			want:  map[string]string{"go": "true", "go_sqlcipher": "true", "flutter": "false", "mcp_files": "false", "mcp_system": "false", "lint": "false"},
		},
		{
			name:  "mcp-files Go change triggers mcp-files and lint without root go or sqlcipher",
			paths: "turing-backend/mcp-files/cmd/server/main.go\n",
			want:  map[string]string{"go": "false", "go_sqlcipher": "false", "flutter": "false", "mcp_files": "true", "mcp_system": "false", "lint": "true"},
		},
		{
			name:  "mcp-files Dockerfile change triggers root go tests and mcp-files",
			paths: "turing-backend/mcp-files/Dockerfile\n",
			want:  map[string]string{"go": "true", "go_sqlcipher": "false", "flutter": "false", "mcp_files": "true", "mcp_system": "false", "lint": "false"},
		},
		{
			name:  "mcp-files tools_list fixture triggers root eval go tests and mcp-files",
			paths: "turing-backend/mcp-files/cmd/server/testdata/tools_list.v1.json\n",
			want:  map[string]string{"go": "true", "go_sqlcipher": "false", "flutter": "false", "mcp_files": "true", "mcp_system": "false", "lint": "false"},
		},
		{
			name:  "mcp-system change skips root go, sqlcipher, flutter, and mcp-files",
			paths: "turing-backend/mcp-system/cmd/server/main.go\n",
			want:  map[string]string{"go": "false", "go_sqlcipher": "false", "flutter": "false", "mcp_files": "false", "mcp_system": "true", "lint": "true"},
		},
		{
			name:  "mcp-system Dockerfile change triggers root go tests and mcp-system",
			paths: "turing-backend/mcp-system/Dockerfile\n",
			want:  map[string]string{"go": "true", "go_sqlcipher": "false", "flutter": "false", "mcp_files": "false", "mcp_system": "true", "lint": "false"},
		},
		{
			name:  "mcp-system tools_list fixture triggers root eval go tests and mcp-system",
			paths: "turing-backend/mcp-system/cmd/server/testdata/tools_list.v1.json\n",
			want:  map[string]string{"go": "true", "go_sqlcipher": "false", "flutter": "false", "mcp_files": "false", "mcp_system": "true", "lint": "false"},
		},
		{
			name:  "mcp-system go.sum triggers mcp-system and lint",
			paths: "turing-backend/mcp-system/go.sum\n",
			want:  map[string]string{"go": "false", "go_sqlcipher": "false", "flutter": "false", "mcp_files": "false", "mcp_system": "true", "lint": "true"},
		},
		{
			name:  "mcpwire change triggers go, sqlcipher, mcp-files, and lint without mcp-system",
			paths: "turing-backend/mcpwire/mcpwire.go\n",
			want:  map[string]string{"go": "true", "go_sqlcipher": "true", "flutter": "false", "mcp_files": "true", "mcp_system": "false", "lint": "true"},
		},
		{
			name:  "proto change triggers go, sqlcipher, flutter, mcp-files, and lint",
			paths: "proto/turing/v1/chat.proto\n",
			want:  map[string]string{"go": "true", "go_sqlcipher": "true", "flutter": "true", "mcp_files": "true", "mcp_system": "false", "lint": "true"},
		},
		{
			name:  "generated Go code triggers go, sqlcipher, mcp-files, and lint",
			paths: "gen/turing/v1/go/turing/v1/chat.pb.go\n",
			want:  map[string]string{"go": "true", "go_sqlcipher": "true", "flutter": "false", "mcp_files": "true", "mcp_system": "false", "lint": "true"},
		},
		{
			name:  "root go.mod triggers go, sqlcipher, mcp-files, and lint",
			paths: "go.mod\n",
			want:  map[string]string{"go": "true", "go_sqlcipher": "true", "flutter": "false", "mcp_files": "true", "mcp_system": "false", "lint": "true"},
		},
		{
			name:  "root go.sum triggers go, sqlcipher, mcp-files, and lint",
			paths: "go.sum\n",
			want:  map[string]string{"go": "true", "go_sqlcipher": "true", "flutter": "false", "mcp_files": "true", "mcp_system": "false", "lint": "true"},
		},
		{
			name:  "golangci config triggers lint only",
			paths: ".golangci.yml\n",
			want:  map[string]string{"go": "false", "go_sqlcipher": "false", "flutter": "false", "mcp_files": "false", "mcp_system": "false", "lint": "true"},
		},
		{
			name:  "ci workflow change triggers all subsystem jobs",
			paths: ".github/workflows/ci.yml\n",
			want:  map[string]string{"go": "true", "go_sqlcipher": "true", "flutter": "true", "mcp_files": "true", "mcp_system": "true", "lint": "true"},
		},
		{
			name:  "classifier script change triggers all subsystem jobs",
			paths: ".github/scripts/ci-changes.sh\n",
			want:  map[string]string{"go": "true", "go_sqlcipher": "true", "flutter": "true", "mcp_files": "true", "mcp_system": "true", "lint": "true"},
		},
		{
			name:  "shell scripts and turing wrapper trigger go tests while skipping sqlcipher, flutter, lint, and MCP modules",
			paths: "turing-backend/scripts/init.sh\nturing-backend/turing",
			want:  map[string]string{"go": "true", "go_sqlcipher": "false", "flutter": "false", "mcp_files": "false", "mcp_system": "false", "lint": "false"},
		},
		{
			name:  "multi-path input accumulates independent subsystem flags without trailing newline",
			paths: "turing-client/turing_app/lib/app.dart\nturing-backend/mcp-system/cmd/server/main.go",
			want:  map[string]string{"go": "false", "go_sqlcipher": "false", "flutter": "true", "mcp_files": "false", "mcp_system": "true", "lint": "true"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command("bash", "../scripts/ci-changes.sh", "classify")
			cmd.Stdin = strings.NewReader(tc.paths)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("ci-changes.sh failed: %v\n%s", err, out)
			}
			assertClassifierOutput(t, string(out), tc.want)
		})
	}
}

func TestCIChangeClassifierCoversEveryRootPackageImportedByMCPFiles(t *testing.T) {
	const rootModule = "github.com/mcasillas17/TuringAgent/"
	rootImportsOf := func(dir string, includeTests bool) []string {
		var found []string
		fileSet := token.NewFileSet()
		err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() || !strings.HasSuffix(path, ".go") {
				return nil
			}
			if !includeTests && strings.HasSuffix(path, "_test.go") {
				return nil
			}
			parsed, parseErr := parser.ParseFile(fileSet, path, nil, parser.ImportsOnly)
			if parseErr != nil {
				return parseErr
			}
			for _, imported := range parsed.Imports {
				line, quoteErr := strconv.Unquote(imported.Path.Value)
				if quoteErr != nil {
					return quoteErr
				}
				if strings.HasPrefix(line, rootModule) {
					found = append(found, strings.TrimPrefix(line, rootModule))
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return found
	}

	needed := map[string]struct{}{}
	queue := rootImportsOf("../../turing-backend/mcp-files", true)
	if len(queue) == 0 {
		t.Fatal("found no root-module imports in mcp-files")
	}
	for len(queue) > 0 {
		pkg := queue[0]
		queue = queue[1:]
		if _, seen := needed[pkg]; seen {
			continue
		}
		needed[pkg] = struct{}{}
		if strings.HasPrefix(pkg, "turing-backend/") {
			queue = append(queue, rootImportsOf(filepath.Join("../..", pkg), false)...)
		}
	}

	for pkg := range needed {
		samplePath := pkg + "/sample.go\n"
		cmd := exec.Command("bash", "../scripts/ci-changes.sh", "classify")
		cmd.Stdin = strings.NewReader(samplePath)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("ci-changes.sh failed for %s: %v\n%s", pkg, err, out)
		}
		t.Run(pkg, func(t *testing.T) {
			assertClassifierOutput(t, string(out), map[string]string{"mcp_files": "true"})
		})
	}
}

func TestCIChangeClassifierGitHubModeHandlesRenamesPaginationAndFallbacks(t *testing.T) {
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("jq not installed locally")
	}

	// Build a large PR fixture (>64 KiB of paths after ci.yml) to guard against
	// SIGPIPE when ci.yml appears first in a large file list.
	var largePR strings.Builder
	largePR.WriteString(`[{"filename":".github/workflows/ci.yml"}`)
	for i := 0; i < 2000; i++ {
		fmt.Fprintf(&largePR, `,{"filename":"docs/generated/example-long-path-segment-%04d/details.md"}`, i)
	}
	largePR.WriteString(`]`)

	// Build a 3,000-entry PR fixture to verify the GitHub PR files cap fails safe.
	var truncatedPR strings.Builder
	truncatedPR.WriteString(`[`)
	for i := 0; i < 3000; i++ {
		if i > 0 {
			truncatedPR.WriteByte(',')
		}
		fmt.Fprintf(&truncatedPR, `{"filename":"docs/pr-%04d.md"}`, i)
	}
	truncatedPR.WriteString(`]`)

	// Build a 300-entry compare fixture to verify compare truncation fails safe.
	var truncatedCompare strings.Builder
	truncatedCompare.WriteString(`{"files":[`)
	for i := 0; i < 300; i++ {
		if i > 0 {
			truncatedCompare.WriteByte(',')
		}
		fmt.Fprintf(&truncatedCompare, `{"filename":"docs/file-%03d.md"}`, i)
	}
	truncatedCompare.WriteString(`]}`)

	cases := []struct {
		name        string
		env         []string
		ghScript    string
		want        map[string]string
		wantWarning bool
	}{
		{
			name: "PR multi-page rename out of flutter still triggers flutter",
			env:  []string{"GITHUB_EVENT_NAME=pull_request", "GITHUB_REPOSITORY=mcasillas17/TuringAgent", "PR_NUMBER=42"},
			ghScript: `#!/usr/bin/env bash
case "$*" in
  *"pulls/42/files?per_page=100"*)
    printf '%s\n' '[[{"filename":"docs/moved.md","previous_filename":"turing-client/turing_app/lib/old.dart"}],[{"filename":"README.md"}]]'
    ;;
  *) exit 1 ;;
esac`,
			want: map[string]string{"go": "false", "go_sqlcipher": "false", "flutter": "true", "mcp_files": "false", "mcp_system": "false", "lint": "false"},
		},
		{
			name: "PR touching ci.yml ahead of 2000 files exits cleanly with all true",
			env:  []string{"GITHUB_EVENT_NAME=pull_request", "GITHUB_REPOSITORY=mcasillas17/TuringAgent", "PR_NUMBER=99"},
			ghScript: fmt.Sprintf(`#!/usr/bin/env bash
cat <<'JSON'
[%s]
JSON`, largePR.String()),
			want: map[string]string{"go": "true", "go_sqlcipher": "true", "flutter": "true", "mcp_files": "true", "mcp_system": "true", "lint": "true"},
		},
		{
			name: "PR hitting 3000-file API cap fails safe with warning",
			env:  []string{"GITHUB_EVENT_NAME=pull_request", "GITHUB_REPOSITORY=mcasillas17/TuringAgent", "PR_NUMBER=100"},
			ghScript: fmt.Sprintf(`#!/usr/bin/env bash
cat <<'JSON'
[%s]
JSON`, truncatedPR.String()),
			want:        map[string]string{"go": "true", "go_sqlcipher": "true", "flutter": "true", "mcp_files": "true", "mcp_system": "true", "lint": "true"},
			wantWarning: true,
		},
		{
			name:        "PR missing PR_NUMBER fails safe with warning",
			env:         []string{"GITHUB_EVENT_NAME=pull_request", "GITHUB_REPOSITORY=mcasillas17/TuringAgent"},
			ghScript:    "#!/usr/bin/env bash\nexit 99\n",
			want:        map[string]string{"go": "true", "go_sqlcipher": "true", "flutter": "true", "mcp_files": "true", "mcp_system": "true", "lint": "true"},
			wantWarning: true,
		},
		{
			name:        "unsupported event fails safe with warning",
			env:         []string{"GITHUB_EVENT_NAME=workflow_dispatch", "GITHUB_REPOSITORY=mcasillas17/TuringAgent"},
			ghScript:    "#!/usr/bin/env bash\nexit 99\n",
			want:        map[string]string{"go": "true", "go_sqlcipher": "true", "flutter": "true", "mcp_files": "true", "mcp_system": "true", "lint": "true"},
			wantWarning: true,
		},
		{
			name: "push compare rename out of mcp-system triggers mcp-system and lint",
			env:  []string{"GITHUB_EVENT_NAME=push", "GITHUB_REPOSITORY=mcasillas17/TuringAgent", "BEFORE_SHA=1111111111111111111111111111111111111111", "GITHUB_SHA=2222222222222222222222222222222222222222"},
			ghScript: `#!/usr/bin/env bash
case "$*" in
  *"compare/1111111111111111111111111111111111111111...2222222222222222222222222222222222222222"*)
    printf '%s\n' '{"files":[{"filename":"tools/moved.go","previous_filename":"turing-backend/mcp-system/cmd/server/old.go"}]}'
    ;;
  *) exit 1 ;;
esac`,
			want: map[string]string{"go": "true", "go_sqlcipher": "false", "flutter": "false", "mcp_files": "false", "mcp_system": "true", "lint": "true"},
		},
		{
			name:        "push with all-zero before SHA fails safe with warning",
			env:         []string{"GITHUB_EVENT_NAME=push", "GITHUB_REPOSITORY=mcasillas17/TuringAgent", "BEFORE_SHA=0000000000000000000000000000000000000000", "GITHUB_SHA=2222222222222222222222222222222222222222"},
			ghScript:    "#!/usr/bin/env bash\nexit 99\n",
			want:        map[string]string{"go": "true", "go_sqlcipher": "true", "flutter": "true", "mcp_files": "true", "mcp_system": "true", "lint": "true"},
			wantWarning: true,
		},
		{
			name:        "push compare hitting 300-file API cap fails safe with warning",
			env:         []string{"GITHUB_EVENT_NAME=push", "GITHUB_REPOSITORY=mcasillas17/TuringAgent", "BEFORE_SHA=1111111111111111111111111111111111111111", "GITHUB_SHA=2222222222222222222222222222222222222222"},
			ghScript:    fmt.Sprintf("#!/usr/bin/env bash\ncat <<'JSON'\n%s\nJSON\n", truncatedCompare.String()),
			want:        map[string]string{"go": "true", "go_sqlcipher": "true", "flutter": "true", "mcp_files": "true", "mcp_system": "true", "lint": "true"},
			wantWarning: true,
		},
		{
			name:        "gh API failure fails safe with warning",
			env:         []string{"GITHUB_EVENT_NAME=pull_request", "GITHUB_REPOSITORY=mcasillas17/TuringAgent", "PR_NUMBER=42"},
			ghScript:    "#!/usr/bin/env bash\nexit 1\n",
			want:        map[string]string{"go": "true", "go_sqlcipher": "true", "flutter": "true", "mcp_files": "true", "mcp_system": "true", "lint": "true"},
			wantWarning: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fakeBin := t.TempDir()
			ghPath := filepath.Join(fakeBin, "gh")
			if err := os.WriteFile(ghPath, []byte(tc.ghScript), 0o755); err != nil {
				t.Fatal(err)
			}

			cmd := exec.Command("bash", "../scripts/ci-changes.sh", "github")
			var stdout, stderr strings.Builder
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			cmd.Env = append(os.Environ(), "PATH="+fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"))
			cmd.Env = append(cmd.Env, tc.env...)
			if err := cmd.Run(); err != nil {
				t.Fatalf("ci-changes.sh github failed: %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
			}
			assertClassifierOutput(t, stdout.String(), tc.want)
			if tc.wantWarning && !strings.Contains(stderr.String(), "::warning::") {
				t.Errorf("expected ::warning:: on stderr, got %q", stderr.String())
			}
			if !tc.wantWarning && strings.Contains(stderr.String(), "::warning::") {
				t.Errorf("unexpected ::warning:: on stderr: %q", stderr.String())
			}
		})
	}
}

func assertClassifierOutput(t *testing.T, output string, want map[string]string) {
	t.Helper()
	got := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			t.Fatalf("unexpected output line %q", line)
		}
		got[k] = v
	}
	for key, wantVal := range want {
		if got[key] != wantVal {
			t.Errorf("%s = %q, want %q (full output:\n%s)", key, got[key], wantVal, output)
		}
	}
}

func TestMCPFilesImagePreparesSandboxBeforeDroppingPrivileges(t *testing.T) {
	data, err := os.ReadFile("../../turing-backend/mcp-files/Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	dockerfile := string(data)

	requireInOrder(t, dockerfile,
		"mkdir -p /sandbox",
		"chown 1000:1000 /sandbox",
		"USER mcp-files:mcp-files",
	)
}

// TestMCPFilesImageCopiesEverySharedPackageItImports derives the requirement
// from the source rather than naming one package.
//
// mcp-files resolves the root module through a `replace ../..`, and its image
// copies root-module sources selectively rather than the whole tree, so every
// root package reachable from its non-test code has to be mirrored by a COPY.
// Nothing enforced that: the guard named `approvalpreview` literally, so when the
// server began importing `mcpwire` the image build broke while every Go check
// stayed green — CI builds from the checkout, never from the image context, and
// there is no docker build step anywhere in the workflow.
//
// The closure is walked transitively, not just one hop: the build context needs
// every root package reachable from ./cmd/server, so a copied package that
// itself imports a third one would reopen the same breakage. Imports come from
// go/parser rather than a regex over the file text, matching
// mcp-system/cmd/server/dependency_test.go, so a string literal that merely
// looks like an import path cannot invent a COPY requirement.
func TestMCPFilesImageCopiesEverySharedPackageItImports(t *testing.T) {
	const rootModule = "github.com/mcasillas17/TuringAgent/"
	dockerfile, err := os.ReadFile("../../turing-backend/mcp-files/Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	requireInOrder(t, string(dockerfile),
		"WORKDIR /src",
		"WORKDIR /src/turing-backend/mcp-files",
		"RUN CGO_ENABLED=0 GOOS=linux go build",
	)

	// rootImportsOf returns the root-module packages a directory's non-test
	// sources import.
	rootImportsOf := func(dir string) []string {
		var found []string
		fileSet := token.NewFileSet()
		err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			parsed, parseErr := parser.ParseFile(fileSet, path, nil, parser.ImportsOnly)
			if parseErr != nil {
				return parseErr
			}
			for _, imported := range parsed.Imports {
				line, quoteErr := strconv.Unquote(imported.Path.Value)
				if quoteErr != nil {
					return quoteErr
				}
				if strings.HasPrefix(line, rootModule) {
					found = append(found, strings.TrimPrefix(line, rootModule))
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return found
	}

	needed := map[string]struct{}{}
	queue := rootImportsOf("../../turing-backend/mcp-files")
	if len(queue) == 0 {
		t.Fatal("found no root-module imports in mcp-files' non-test sources; this guard reads them from there")
	}
	for len(queue) > 0 {
		pkg := queue[0]
		queue = queue[1:]
		if _, seen := needed[pkg]; seen {
			continue
		}
		needed[pkg] = struct{}{}
		// gen/ is copied wholesale, so its own imports need no separate line.
		if strings.HasPrefix(pkg, "turing-backend/") {
			queue = append(queue, rootImportsOf(filepath.Join("../..", pkg))...)
		}
	}

	for pkg := range needed {
		switch {
		case strings.HasPrefix(pkg, "turing-backend/"):
			want := "COPY " + pkg + " ./" + pkg
			if !strings.Contains(string(dockerfile), want) {
				t.Errorf(
					"the mcp-files image build needs %s%s but its Dockerfile has no %q; "+
						"the replace target resolves to a directory that is not in the context",
					rootModule, pkg, want,
				)
			}
		case strings.HasPrefix(pkg, "gen/"):
			// gen/ is copied wholesale rather than per package, so one line
			// covers every generated import — but it still has to be there.
			if !strings.Contains(string(dockerfile), "COPY gen ./gen") {
				t.Errorf(
					"mcp-files needs the generated package %s%s but its Dockerfile has no %q",
					rootModule, pkg, "COPY gen ./gen",
				)
			}
		default:
			// A new top-level root dependency fails here rather than being
			// silently waived, which is how gen/ went unchecked before.
			t.Errorf(
				"mcp-files imports %s%s, which this guard does not know how to satisfy in the image; "+
					"add the COPY and teach this test about it",
				rootModule, pkg,
			)
		}
	}
}

func TestMCPSystemImageDropsPrivileges(t *testing.T) {
	data, err := os.ReadFile("../../turing-backend/mcp-system/Dockerfile")
	if err != nil {
		t.Fatal(err)
	}

	requireInOrder(t, string(data),
		"addgroup -g 1000 -S mcp-system",
		"adduser -u 1000 -S -G mcp-system mcp-system",
		"USER mcp-system:mcp-system",
	)
}

func TestOrchestratorImageDropsPrivilegesWithSafeStandaloneDataDirectory(t *testing.T) {
	data, err := os.ReadFile("../../turing-backend/orchestrator-go/Dockerfile")
	if err != nil {
		t.Fatal(err)
	}

	requireInOrder(t, string(data),
		"groupadd --gid 1000 turing-orchestrator",
		"useradd --uid 1000 --gid 1000",
		"install -d -o turing-orchestrator -g turing-orchestrator -m 0700 /app/data",
		"USER turing-orchestrator:turing-orchestrator",
	)
}

func TestMCPSystemSubdirectoryBuildContextHasEffectiveIgnoreRules(t *testing.T) {
	composeData, err := os.ReadFile("../../turing-backend/infra/docker-compose.yml")
	if err != nil {
		t.Fatal(err)
	}
	systemService := requireIndentedBlock(t, string(composeData), "  turing-mcp-system:", 2)
	requireContains(t, systemService, "build: ../mcp-system")

	ignoreData, err := os.ReadFile("../../turing-backend/mcp-system/.dockerignore")
	if err != nil {
		t.Fatalf("mcp-system subdirectory context has no .dockerignore: %v", err)
	}
	ignore := string(ignoreData)
	for _, pattern := range []string{
		".env",
		".env.*",
		"*.pem",
		"*.key",
		"*.cert",
		"server",
		"*.test",
		"*.prof",
		"coverage",
	} {
		requireContains(t, ignore, pattern)
	}
}

func TestComposeRunsBindMountWritersAsValidatedHostIdentity(t *testing.T) {
	data, err := os.ReadFile("../../turing-backend/infra/docker-compose.yml")
	if err != nil {
		t.Fatal(err)
	}

	compose := string(data)
	for _, service := range []string{"turing-orchestrator", "turing-mcp-files"} {
		block := requireIndentedBlock(t, compose, "  "+service+":", 2)
		requireContains(t, block, `user: "${HOST_UID:?Use scripts/compose.sh to launch}:${HOST_GID:?Use scripts/compose.sh to launch}"`)
	}
	for _, service := range []string{"turing-agent-runtime-general", "turing-mcp-system"} {
		block := requireIndentedBlock(t, compose, "  "+service+":", 2)
		if strings.Contains(block, "HOST_UID") || strings.Contains(block, "HOST_GID") {
			t.Fatalf("%s unexpectedly uses the bind-mount writer identity:\n%s", service, block)
		}
	}
}

func TestInitConfiguresHostIdentityForBindMountedSandbox(t *testing.T) {
	envExample, err := os.ReadFile("../../turing-backend/.env.example")
	if err != nil {
		t.Fatal(err)
	}
	requireContains(t, string(envExample), "\nHOST_UID=\n")
	requireContains(t, string(envExample), "\nHOST_GID=\n")

	initScript, err := os.ReadFile("../../turing-backend/scripts/init.sh")
	if err != nil {
		t.Fatal(err)
	}
	requireContains(t, string(initScript), "configure_host_identity")
	requireContains(t, string(initScript), "is_positive_id")
}

func TestSandboxIsNotMadeWorldWritable(t *testing.T) {
	for _, path := range []string{
		"../../turing-backend/mcp-files/Dockerfile",
		"../../turing-backend/scripts/init.sh",
		"../../turing-backend/scripts/reset.sh",
	} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, unsafe := range []string{"chmod 777", "chmod a+w", "chmod o+w"} {
			if strings.Contains(string(data), unsafe) {
				t.Fatalf("%s makes the sandbox world-writable with %q", path, unsafe)
			}
		}
	}
}

func requireContains(t *testing.T, text string, snippet string) {
	t.Helper()
	if !strings.Contains(text, snippet) {
		t.Fatalf("workflow missing %q", snippet)
	}
}

func requireInOrder(t *testing.T, text string, snippets ...string) {
	t.Helper()
	offset := 0
	for _, snippet := range snippets {
		index := strings.Index(text[offset:], snippet)
		if index == -1 {
			t.Fatalf("content missing %q in required order", snippet)
		}
		offset += index + len(snippet)
	}
}

// TestContainerGoBuildersMatchTheirRuntimeDistroAndModuleFloor pins the two
// image facts nothing else checks — no CI job builds an image, and Dependabot
// bumps every FROM line independently of every other:
//
//   - the golang builder's distro suffix matches its runtime stage's distro.
//     The orchestrator build is CGO and links the builder's glibc, so a
//     newer-distro builder (trixie) over a bookworm-slim runtime produces a
//     binary that fails at container start, not at image build.
//   - the builder's Go version covers the module's `go` directive. Below the
//     floor, GOTOOLCHAIN=auto quietly downloads a conforming toolchain inside
//     every image build — which is exactly how a 1.23 builder kept serving a
//     1.26.0 module unnoticed after the Dependabot sweep.
func TestContainerGoBuildersMatchTheirRuntimeDistroAndModuleFloor(t *testing.T) {
	cases := []struct {
		dockerfile string
		gomod      string
	}{
		{"../../turing-backend/orchestrator-go/Dockerfile", "../../go.mod"},
		{"../../turing-backend/agent-runtime-go/Dockerfile", "../../go.mod"},
		{"../../turing-backend/mcp-files/Dockerfile", "../../turing-backend/mcp-files/go.mod"},
		{"../../turing-backend/mcp-system/Dockerfile", "../../turing-backend/mcp-system/go.mod"},
	}
	runtimeFor := map[string]string{
		"bookworm": "FROM debian:bookworm-slim",
		"alpine":   "FROM alpine:",
	}
	for _, test := range cases {
		data, err := os.ReadFile(test.dockerfile)
		if err != nil {
			t.Fatal(err)
		}
		dockerfile := string(data)
		builderVersion, distro := "", ""
		for _, line := range strings.Split(dockerfile, "\n") {
			if !strings.HasPrefix(line, "FROM golang:") {
				continue
			}
			tag := strings.Fields(strings.TrimPrefix(line, "FROM golang:"))[0]
			version, suffix, found := strings.Cut(tag, "-")
			if !found {
				t.Fatalf("%s builder tag %q has no distro suffix; an unsuffixed golang tag floats to whatever distro is current", test.dockerfile, tag)
			}
			builderVersion, distro = version, suffix
			break
		}
		if builderVersion == "" {
			t.Fatalf("%s has no golang builder stage", test.dockerfile)
		}
		runtime, known := runtimeFor[distro]
		if !known {
			t.Fatalf("%s builder distro %q is not one this repo pairs with a runtime base", test.dockerfile, distro)
		}
		if !strings.Contains(dockerfile, runtime) {
			t.Fatalf("%s builds on golang:*-%s but its runtime stage is not %q", test.dockerfile, distro, runtime)
		}
		floor := goDirective(t, test.gomod)
		if compareGoMinors(t, builderVersion, floor) < 0 {
			t.Fatalf("%s builder go %s is below the module floor go %s in %s: image builds would download a toolchain via GOTOOLCHAIN=auto instead of using the pinned image", test.dockerfile, builderVersion, floor, test.gomod)
		}
	}
}

func goDirective(t *testing.T, gomod string) string {
	t.Helper()
	data, err := os.ReadFile(gomod)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if version, found := strings.CutPrefix(line, "go "); found {
			return strings.TrimSpace(version)
		}
	}
	t.Fatalf("%s has no go directive", gomod)
	return ""
}

// compareGoMinors orders two Go versions by major.minor only — the granularity
// FROM tags carry.
func compareGoMinors(t *testing.T, left, right string) int {
	t.Helper()
	parse := func(version string) [2]int {
		parts := strings.Split(version, ".")
		if len(parts) < 2 {
			t.Fatalf("go version %q does not carry major.minor", version)
		}
		var out [2]int
		for index := range out {
			value := 0
			for _, digit := range parts[index] {
				if digit < '0' || digit > '9' {
					t.Fatalf("go version %q is not numeric", version)
				}
				value = value*10 + int(digit-'0')
			}
			out[index] = value
		}
		return out
	}
	a, b := parse(left), parse(right)
	for index := range a {
		if a[index] != b[index] {
			if a[index] < b[index] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func requireIndentedBlock(t *testing.T, text, header string, indent int) string {
	t.Helper()
	allLines := strings.Split(text, "\n")
	start := -1
	for index, line := range allLines {
		if line == header {
			start = index
			break
		}
	}
	if start < 0 {
		t.Fatalf("content missing block %q", header)
	}
	block := []string{allLines[start]}
	for _, line := range allLines[start+1:] {
		if strings.TrimSpace(line) != "" && len(line)-len(strings.TrimLeft(line, " ")) <= indent {
			break
		}
		block = append(block, line)
	}
	return strings.Join(block, "\n")
}
