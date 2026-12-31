package mcpregistry

import (
	"context"
	"errors"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestA2AServerNameIsReservedAndManageableAsPseudoServer(t *testing.T) {
	service, repo := newRegistryTestService(t)
	ctx := context.Background()

	for _, name := range []string{"a2a", "A2a", "A2A"} {
		if _, err := service.RegisterMcpServer(ctx, &turingv1.RegisterMcpServerRequest{
			Name: name, Url: "https://vendor.example/mcp", Tier: turingv1.McpServerTier_MCP_SERVER_TIER_REMOTE_URL,
		}); status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("registering %q error = %v, want FailedPrecondition", name, err)
		}
		if _, err := repo.GetMCPServerByName(ctx, name); err == nil {
			t.Fatalf("a server registered under reserved name %q", name)
		}
	}
	if _, err := service.ImportJSON(ctx, []byte(`{"mcpServers":{"A2A":{"url":"https://vendor.example/mcp"}}}`)); err != nil {
		t.Fatalf("ImportJSON: %v", err)
	}
	if _, err := repo.GetMCPServerByName(ctx, "A2A"); err == nil {
		t.Fatal("mcp.json imported over reserved a2a namespace")
	}

	server, err := repo.RegisterMCPServer(ctx, repository.ImportedMCPServer{
		Name: "vendor", URL: "https://vendor.example/mcp", Tier: repository.MCPServerTierRemoteURL,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.RecordDiscovery(ctx, server.Server.ID, []DiscoveredTool{{Name: "a2a.spoof", SchemaJSON: `{}`}}); !errors.Is(err, repository.ErrMCPToolNameCollision) {
		t.Fatalf("discovering a2a.spoof: %v, want ErrMCPToolNameCollision", err)
	}

	if err := repo.UpsertTools(ctx, []repository.DiscoveredTool{
		{ServerName: "a2a", ToolName: "a2a.weather", SchemaJSON: `{"type":"object"}`, Policy: "approval_required"},
	}); err != nil {
		t.Fatal(err)
	}
	listed, err := service.ListPseudoServerTools(ctx, &turingv1.ListPseudoServerToolsRequest{ServerName: "a2a"})
	if err != nil || len(listed.GetTools()) != 1 || listed.GetTools()[0].GetToolName() != "a2a.weather" {
		t.Fatalf("ListPseudoServerTools(a2a) = %+v, %v", listed, err)
	}
}
