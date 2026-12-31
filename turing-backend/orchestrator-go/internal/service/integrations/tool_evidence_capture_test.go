package integrations

import (
	"context"
	"net/http"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/protobuf/types/known/structpb"
)

func TestCallIntegrationToolCapturesGitHubIssueEvidenceWithExactCallID(t *testing.T) {
	server, repo, database, runID, connectionID := integrationCallHarness(t, "evidence-gh-token")
	configureHarnessTool(t, repo, database, runID, "github.get_issue", []repository.IntegrationEndpointEgress{{
		Endpoint:     repository.GitHubIntegrationEndpoint,
		EndpointHost: repository.GitHubIntegrationEndpointHost,
		ConnectionID: connectionID,
		DisplayName:  "Personal GitHub",
		Tools:        []string{"github.get_issue"},
	}})
	if err := repo.SetToolPolicyByName(context.Background(), "integrations", "github.get_issue", "safe"); err != nil {
		t.Fatal(err)
	}
	// Seed an open allowed tool_calls row for github.get_issue on runID.
	if _, err := database.ExecContext(context.Background(), `
		INSERT INTO tool_calls (id, run_id, agent_id, server_name, tool_name, args_json, args_hash, status, created_at)
		VALUES ('tc_gh_issue_1347', ?, 'general_assistant', 'integrations', 'github.get_issue', '{}', 'sha256:gh', 'allowed', datetime('now'))
	`, runID); err != nil {
		t.Fatal(err)
	}
	server.SetHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		issue := recordedIssue(t)
		issue["body"] = "Migration checklist for CELESTIA_ISSUE_5519."
		return githubAnswer(http.StatusOK, encodeIssue(t, issue), nil), nil
	})})

	args, _ := structpb.NewStruct(map[string]any{
		"connection_id": connectionID,
		"owner":         "acme",
		"repo":          "widgets",
		"issue_number":  float64(1347),
	})
	if _, err := server.CallIntegrationTool(context.Background(), &turingv1.CallIntegrationToolRequest{
		RunId:    runID,
		ToolName: "github.get_issue",
		Args:     args,
	}); err != nil {
		t.Fatalf("CallIntegrationTool: %v", err)
	}

	var callID, serverName, toolName, label, trust, content string
	if err := database.QueryRowContext(context.Background(), `
		SELECT tool_call_id, server_name, tool_name, source_label, trust_class, content
		FROM tool_evidence
		WHERE run_id = ?
	`, runID).Scan(&callID, &serverName, &toolName, &label, &trust, &content); err != nil {
		t.Fatalf("query tool_evidence: %v", err)
	}
	if callID != "tc_gh_issue_1347" ||
		serverName != "integrations" ||
		toolName != "github.get_issue" ||
		label != "github:acme/widgets#1347" ||
		trust != backendegress.TrustClassExternalToolEvidence ||
		!strings.Contains(content, "CELESTIA_ISSUE_5519") {
		t.Fatalf("unexpected github tool_evidence: call=%q %s/%s label=%q trust=%q content=%q",
			callID, serverName, toolName, label, trust, content)
	}
}
