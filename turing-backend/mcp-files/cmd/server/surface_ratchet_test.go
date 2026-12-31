package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	filetools "github.com/project-turing/mcp-files/internal/tools"
)

type toolsListRatchetBaseline struct {
	Version        int `json:"version"`
	LegacyBytes    int `json:"legacy_tools_list_bytes"`
	ModernBytes    int `json:"modern_tools_list_bytes"`
	ToolsOnlyBytes int `json:"tools_array_bytes"`
}

func fetchMCPFilesToolsList(t *testing.T, handler http.Handler, modern bool) ([]byte, []map[string]any) {
	t.Helper()
	var body string
	if modern {
		body = fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":%q,"io.modelcontextprotocol/clientCapabilities":{}}}}`, modernProtocolVersion)
	} else {
		body = `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`
	}
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer files-token")
	req.Header.Set("Content-Type", "application/json")
	if modern {
		req.Header.Set(protocolVersionHeader, modernProtocolVersion)
		req.Header.Set(methodHeader, "tools/list")
	} else {
		req.Header.Set(protocolVersionHeader, supportedProtocolVersion)
	}
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("tools/list (modern=%v) status = %d, body = %s", modern, res.Code, res.Body.String())
	}
	raw := bytes.TrimSpace(res.Body.Bytes())
	var envelope struct {
		Error  any `json:"error"`
		Result struct {
			Tools []map[string]any `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		t.Fatalf("decode tools/list response: %v", err)
	}
	if envelope.Error != nil {
		t.Fatalf("tools/list returned error: %v", envelope.Error)
	}
	return raw, envelope.Result.Tools
}

func checkToolsListRatchet(got, want toolsListRatchetBaseline) error {
	var problems []string
	check := func(field string, actual, expected int) {
		switch {
		case actual > expected:
			problems = append(problems, fmt.Sprintf("%s grew from %d to %d bytes (+%d); update testdata/tools_list_bytes.json intentionally in this PR", field, expected, actual, actual-expected))
		case actual < expected:
			problems = append(problems, fmt.Sprintf("%s shrank from %d to %d bytes (-%d); lower testdata/tools_list_bytes.json to %d to lock in the savings", field, expected, actual, expected-actual, actual))
		}
	}
	check("legacy_tools_list_bytes", got.LegacyBytes, want.LegacyBytes)
	check("modern_tools_list_bytes", got.ModernBytes, want.ModernBytes)
	check("tools_array_bytes", got.ToolsOnlyBytes, want.ToolsOnlyBytes)
	if len(problems) > 0 {
		return fmt.Errorf("mcp-files EVAL-001a byte ratchet mismatch:\n- %s", strings.Join(problems, "\n- "))
	}
	return nil
}

// TestToolsListModelSurfaceRatchet enforces EVAL-001a (F11) inside the
// standalone mcp-files module because root `go test ./...` never reaches it.
func TestToolsListModelSurfaceRatchet(t *testing.T) {
	handler := newHandler(serverConfig{
		filesToken:            "files-token",
		approvalJwtSecret:     "jwt-secret",
		orchestratorGRPCAddr:  "orchestrator:3001",
		approvalConsumerToken: "internal-token",
		cleanupToken:          "cleanup-token",
		sandboxRoot:           t.TempDir(),
	})

	legacyRaw, legacyTools := fetchMCPFilesToolsList(t, handler, false)
	modernRaw, modernTools := fetchMCPFilesToolsList(t, handler, true)

	wantNames := []string{"files.list", "files.search", "files.read", "files.create", "files.update"}
	gotNames := make([]string, 0, len(legacyTools))
	for _, tool := range legacyTools {
		gotNames = append(gotNames, tool["name"].(string))
	}
	if !slices.Equal(gotNames, wantNames) {
		t.Fatalf("legacy tool names = %v, want %v", gotNames, wantNames)
	}
	if len(modernTools) != len(legacyTools) {
		t.Fatalf("modern tool count = %d, legacy = %d", len(modernTools), len(legacyTools))
	}

	// Verify schema constants agree with Go source constants.
	byName := make(map[string]map[string]any, len(legacyTools))
	for _, tool := range legacyTools {
		byName[tool["name"].(string)] = tool
		schema := tool["inputSchema"].(map[string]any)
		if schema["additionalProperties"] != false {
			t.Fatalf("tool %s missing additionalProperties: false", tool["name"])
		}
	}
	readProps := byName["files.read"]["inputSchema"].(map[string]any)["properties"].(map[string]any)
	maxBytesMax := int(readProps["maxBytes"].(map[string]any)["maximum"].(float64))
	if maxBytesMax != filetools.MaxReadBytes {
		t.Fatalf("files.read maxBytes.maximum = %d, want %d", maxBytesMax, filetools.MaxReadBytes)
	}
	pathDesc := readProps["path"].(map[string]any)["description"].(string)
	for _, wantConst := range []int{filetools.MaxSandboxPathBytes, filetools.MaxSandboxComponentBytes, filetools.MaxSandboxPathDepth} {
		if !strings.Contains(pathDesc, fmt.Sprintf("%d", wantConst)) {
			t.Fatalf("files.read path description %q missing constant %d", pathDesc, wantConst)
		}
	}
	createProps := byName["files.create"]["inputSchema"].(map[string]any)["properties"].(map[string]any)
	contentDesc := createProps["content"].(map[string]any)["description"].(string)
	if !strings.Contains(contentDesc, fmt.Sprintf("%d", filetools.MaxMutationContentBytes)) {
		t.Fatalf("files.create content description %q missing MaxMutationContentBytes %d", contentDesc, filetools.MaxMutationContentBytes)
	}

	toolsOnly, err := json.Marshal(legacyTools)
	if err != nil {
		t.Fatalf("marshal tools array: %v", err)
	}
	canonicalPath := filepath.Join("testdata", "tools_list.v1.json")
	if os.Getenv("TURING_UPDATE_TOOLS_FIXTURE") == "1" {
		var pretty bytes.Buffer
		if err := json.Indent(&pretty, toolsOnly, "", "  "); err != nil {
			t.Fatal(err)
		}
		pretty.WriteByte('\n')
		if err := os.WriteFile(canonicalPath, pretty.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	canonicalRaw, err := os.ReadFile(canonicalPath)
	if err != nil {
		t.Fatalf("read %s: %v", canonicalPath, err)
	}
	var compactCanonical bytes.Buffer
	if err := json.Compact(&compactCanonical, canonicalRaw); err != nil {
		t.Fatalf("compact %s: %v", canonicalPath, err)
	}
	if !bytes.Equal(toolsOnly, compactCanonical.Bytes()) {
		t.Fatalf("live mcp-files tools/list drifted from %s; regenerate with TURING_UPDATE_TOOLS_FIXTURE=1 and update ratchets intentionally", canonicalPath)
	}
	actual := toolsListRatchetBaseline{
		Version:        1,
		LegacyBytes:    len(legacyRaw),
		ModernBytes:    len(modernRaw),
		ToolsOnlyBytes: len(toolsOnly),
	}

	data, err := os.ReadFile(filepath.Join("testdata", "tools_list_bytes.json"))
	if err != nil {
		t.Fatalf("read testdata/tools_list_bytes.json (measured %+v): %v", actual, err)
	}
	var baseline toolsListRatchetBaseline
	if err := json.Unmarshal(data, &baseline); err != nil {
		t.Fatalf("decode testdata/tools_list_bytes.json: %v", err)
	}
	if err := checkToolsListRatchet(actual, baseline); err != nil {
		t.Fatal(err)
	}
}

func TestToolsListRatchetRejectsGrowthAndShrink(t *testing.T) {
	base := toolsListRatchetBaseline{Version: 1, LegacyBytes: 1000, ModernBytes: 1100, ToolsOnlyBytes: 950}
	if err := checkToolsListRatchet(base, base); err != nil {
		t.Fatalf("exact match rejected: %v", err)
	}
	grown := base
	grown.ToolsOnlyBytes += 1024
	if err := checkToolsListRatchet(grown, base); err == nil || !strings.Contains(err.Error(), "grew from 950 to 1974") {
		t.Fatalf("1 KiB growth was not caught: %v", err)
	}
	shrank := base
	shrank.LegacyBytes -= 12
	if err := checkToolsListRatchet(shrank, base); err == nil || !strings.Contains(err.Error(), "lower testdata/tools_list_bytes.json to 988") {
		t.Fatalf("byte shrink did not report new lower target: %v", err)
	}
}
