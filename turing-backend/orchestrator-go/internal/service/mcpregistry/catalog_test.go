package mcpregistry

import (
	"context"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/curatedcatalog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestCuratedMcpCatalogDiscoveryAndDisabledImport(t *testing.T) {
	ctx := context.Background()
	service, repo := newRegistryTestService(t)
	service.SetCatalogLoader(curatedcatalog.NewLoader(""))
	pub := NewPublicServer(service)
	internal := NewInternalServer(service)

	// Internal facet must refuse catalog RPCs.
	if _, err := internal.ListCuratedMcpCatalog(ctx, &turingv1.ListCuratedMcpCatalogRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal ListCuratedMcpCatalog = %v, want PermissionDenied", err)
	}
	if _, err := internal.ImportCuratedMcpServer(ctx, &turingv1.ImportCuratedMcpServerRequest{EntryId: "x", ExpectedSha256: "y"}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal ImportCuratedMcpServer = %v, want PermissionDenied", err)
	}

	listed, err := pub.ListCuratedMcpCatalog(ctx, &turingv1.ListCuratedMcpCatalogRequest{Namespace: "official"})
	if err != nil {
		t.Fatalf("ListCuratedMcpCatalog: %v", err)
	}
	if len(listed.GetEntries()) == 0 || listed.GetRefreshPolicy() != curatedcatalog.RefreshPolicyManualLocalOnly {
		t.Fatalf("listed = %+v", listed)
	}
	entry := listed.GetEntries()[0]
	if entry.GetAlreadyRegistered() {
		t.Fatalf("entry unexpectedly marked already registered: %+v", entry)
	}

	// Mismatched expected_sha256 fails closed.
	if _, err := pub.ImportCuratedMcpServer(ctx, &turingv1.ImportCuratedMcpServerRequest{
		EntryId:        entry.GetEntryId(),
		ExpectedSha256: strings.Repeat("0", 64),
	}); status.Code(err) != codes.Aborted {
		t.Fatalf("mismatched sha = %v, want Aborted", err)
	}

	// Valid import registers DISABLED with zero credentials.
	registered, err := pub.ImportCuratedMcpServer(ctx, &turingv1.ImportCuratedMcpServerRequest{
		EntryId:        entry.GetEntryId(),
		ExpectedSha256: entry.GetSha256(),
	})
	if err != nil {
		t.Fatalf("ImportCuratedMcpServer: %v", err)
	}
	if registered.GetEnabled() || registered.GetBearerTokenConfigured() || registered.GetName() != entry.GetName() {
		t.Fatalf("imported curated MCP server must start disabled with zero credentials: %+v", registered)
	}

	// Discovery now marks that entry already_registered.
	after, err := pub.ListCuratedMcpCatalog(ctx, &turingv1.ListCuratedMcpCatalogRequest{Query: entry.GetName()})
	if err != nil || len(after.GetEntries()) != 1 || !after.GetEntries()[0].GetAlreadyRegistered() {
		t.Fatalf("after import discovery = %+v, %v", after, err)
	}
	// Override name and local URL on local_container template entry works cleanly.
	localCat, err := pub.ListCuratedMcpCatalog(ctx, &turingv1.ListCuratedMcpCatalogRequest{Query: "local-mcp-template"})
	if err != nil || len(localCat.GetEntries()) != 1 {
		t.Fatalf("local template lookup = %+v, %v", localCat, err)
	}
	localEntry := localCat.GetEntries()[0]
	overridden, err := pub.ImportCuratedMcpServer(ctx, &turingv1.ImportCuratedMcpServerRequest{
		EntryId:        localEntry.GetEntryId(),
		ExpectedSha256: localEntry.GetSha256(),
		OverrideName:   "my-local-mcp",
		OverrideUrl:    "http://mcp-custom-tools:9090/mcp",
	})
	if err != nil {
		t.Fatalf("ImportCuratedMcpServer with override: %v", err)
	}
	if overridden.GetName() != "my-local-mcp" || overridden.GetUrl() != "http://mcp-custom-tools:9090/mcp" || overridden.GetEnabled() {
		t.Fatalf("overridden server = %+v", overridden)
	}
	_ = repo
}
