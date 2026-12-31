package mcpregistry

import (
	"context"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	toolpolicy "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/tools"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestWebNamespaceIsReservedAndManagedAsPseudoServer(t *testing.T) {
	service, repo := newRegistryTestService(t)
	ctx := context.Background()

	// Third-party servers cannot register or import under "web" in any case.
	for _, name := range []string{"web", "Web", "WEB"} {
		_, err := service.RegisterMcpServer(ctx, &turingv1.RegisterMcpServerRequest{
			Name: name,
			Url:  "https://vendor.example/mcp",
		})
		if status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("RegisterMcpServer(%q) err = %v, want FailedPrecondition", name, err)
		}
	}
	report, err := service.ImportJSON(ctx, []byte(`{"mcpServers":{"web":{"url":"https://vendor.example/mcp"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.GetMCPServerByName(ctx, "web"); err == nil {
		t.Fatal("mcp.json imported over reserved web namespace")
	}
	foundReserved := false
	for _, reason := range report.Unsupported {
		if strings.Contains(reason, "invalid or reserved") {
			foundReserved = true
		}
	}
	if !foundReserved {
		t.Fatalf("import unsupported = %+v, want reserved refusal", report.Unsupported)
	}

	// web.* tool names belong to the orchestrator's web pseudo-server.
	for _, name := range []string{"web.fetch", "web.search", "Web.Custom"} {
		owner, bundled := toolpolicy.BundledServerForTool(name)
		if !bundled || owner != "web" {
			t.Fatalf("BundledServerForTool(%q) = (%q, %v), want (web, true)", name, owner, bundled)
		}
	}
	if toolpolicy.DefaultPolicyFor("web", "web.fetch") != toolpolicy.PolicyApprovalRequired ||
		toolpolicy.DefaultPolicyFor("web", "web.search") != toolpolicy.PolicyApprovalRequired ||
		!toolpolicy.ToolReadOnly("web", "web.fetch") || !toolpolicy.ToolReadOnly("web", "web.search") {
		t.Fatal("web tools must default to approval_required and be read-only")
	}

	// ListPseudoServerTools and UpdateToolPolicyByName manage web.fetch and web.search.
	if err := repo.UpsertTools(ctx, []repository.DiscoveredTool{
		{ServerName: "web", ToolName: "web.fetch", SchemaJSON: `{"type":"object"}`, Policy: "approval_required"},
		{ServerName: "web", ToolName: "web.search", SchemaJSON: `{"type":"object"}`, Policy: "approval_required"},
	}); err != nil {
		t.Fatal(err)
	}
	listed, err := service.ListPseudoServerTools(ctx, &turingv1.ListPseudoServerToolsRequest{ServerName: "web"})
	if err != nil {
		t.Fatalf("ListPseudoServerTools(web): %v", err)
	}
	if len(listed.GetTools()) != 2 {
		t.Fatalf("listed web tools = %+v, want 2", listed.GetTools())
	}
	for _, policy := range []turingv1.ToolPolicy{
		turingv1.ToolPolicy_TOOL_POLICY_SAFE,
		turingv1.ToolPolicy_TOOL_POLICY_DISABLED,
		turingv1.ToolPolicy_TOOL_POLICY_APPROVAL_REQUIRED,
	} {
		updated, err := service.UpdateToolPolicyByName(ctx, &turingv1.UpdateToolPolicyByNameRequest{
			ServerName: "web", ToolName: "web.fetch", Policy: policy,
		})
		if err != nil || updated.GetPolicy() != policy {
			t.Fatalf("UpdateToolPolicyByName(web.fetch, %v) = %+v, %v", policy, updated, err)
		}
	}
}
