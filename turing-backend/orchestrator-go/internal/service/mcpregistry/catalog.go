package mcpregistry

import (
	"context"
	"errors"
	"strings"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/curatedcatalog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SetCatalogLoader configures the CON-REG-001 curated catalog loader. When
// omitted, ListCuratedMcpCatalog / ImportCuratedMcpServer load the bundled
// catalog plus any verified curated-catalog.json under configRoot.
func (s *Server) SetCatalogLoader(loader *curatedcatalog.Loader) {
	s.catalogLoader = loader
}

func (s *Server) effectiveCatalogLoader() *curatedcatalog.Loader {
	if s.catalogLoader != nil {
		return s.catalogLoader
	}
	return curatedcatalog.NewLoader(s.configRoot)
}

// ListCuratedMcpCatalog serves CON-REG-001 read-only MCP package discovery.
// It never makes network calls, never installs or enables a server, and marks
// entries that are already registered in this workspace.
func (s *Server) ListCuratedMcpCatalog(ctx context.Context, req *turingv1.ListCuratedMcpCatalogRequest) (*turingv1.ListCuratedMcpCatalogResponse, error) {
	cat, err := s.effectiveCatalogLoader().Load()
	if err != nil {
		return nil, status.Error(codes.Internal, "load curated MCP catalog failed")
	}
	existing, err := s.repo.ListMCPServers(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "list registered MCP servers failed")
	}
	registeredByName := make(map[string]struct{}, len(existing))
	registeredByURL := make(map[string]struct{}, len(existing))
	for _, srv := range existing {
		registeredByName[strings.ToLower(srv.Name)] = struct{}{}
		if srv.URL != "" {
			registeredByURL[strings.TrimRight(strings.ToLower(srv.URL), "/")] = struct{}{}
		}
	}

	filtered := cat.FilterMCP(req.GetQuery(), req.GetNamespace())
	entries := make([]*turingv1.CuratedMcpCatalogEntry, 0, len(filtered))
	for _, item := range filtered {
		_, byName := registeredByName[strings.ToLower(item.Name)]
		_, byURL := registeredByURL[strings.TrimRight(strings.ToLower(item.EndpointURL), "/")]
		entries = append(entries, &turingv1.CuratedMcpCatalogEntry{
			EntryId:           item.EntryID,
			Namespace:         item.Namespace,
			Name:              item.Name,
			DisplayName:       item.DisplayName,
			Description:       item.Description,
			Category:          item.Category,
			Version:           item.Version,
			Sha256:            item.SHA256,
			SourceUrl:         item.SourceURL,
			HomepageUrl:       item.HomepageURL,
			License:           item.License,
			Tier:              catalogTierToProto(item.Tier),
			EndpointUrl:       item.EndpointURL,
			AuthHint:          item.AuthHint,
			Capabilities:      append([]string(nil), item.Capabilities...),
			TrustNote:         item.TrustNote,
			SourceOrigin:      item.SourceOrigin,
			AlreadyRegistered: byName || byURL,
		})
	}
	return &turingv1.ListCuratedMcpCatalogResponse{
		Entries:        entries,
		CatalogVersion: cat.CatalogVersion,
		ManifestSha256: cat.ManifestSHA256,
		RefreshedAt:    cat.RefreshedAt,
		RefreshPolicy:  cat.RefreshPolicy,
		Warnings:       append([]string(nil), cat.Warnings...),
	}, nil
}

// ImportCuratedMcpServer registers a reviewed curated MCP catalog entry through
// RegisterMcpServer after verifying expected_sha256. Imported servers always
// start DISABLED with zero credentials and approval-required tool policies.
func (s *Server) ImportCuratedMcpServer(ctx context.Context, req *turingv1.ImportCuratedMcpServerRequest) (*turingv1.McpServerDescriptor, error) {
	if req == nil || strings.TrimSpace(req.GetEntryId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "entry_id is required")
	}
	if strings.TrimSpace(req.GetExpectedSha256()) == "" {
		return nil, status.Error(codes.InvalidArgument, "expected_sha256 is required")
	}
	cat, err := s.effectiveCatalogLoader().Load()
	if err != nil {
		return nil, status.Error(codes.Internal, "load curated MCP catalog failed")
	}
	entry, err := cat.LookupMCP(req.GetEntryId(), req.GetExpectedSha256())
	if err != nil {
		switch {
		case errors.Is(err, curatedcatalog.ErrEntryNotFound):
			return nil, status.Error(codes.NotFound, "curated MCP catalog entry not found")
		case errors.Is(err, curatedcatalog.ErrDigestMismatch):
			return nil, status.Error(codes.Aborted, "curated MCP catalog entry digest changed; review again before importing")
		default:
			return nil, status.Error(codes.Internal, "lookup curated MCP catalog entry failed")
		}
	}

	name := strings.TrimSpace(req.GetOverrideName())
	if name == "" {
		name = entry.Name
	}
	endpointURL := strings.TrimSpace(req.GetOverrideUrl())
	if endpointURL == "" {
		endpointURL = entry.EndpointURL
	}
	descriptor, err := s.RegisterMcpServer(ctx, &turingv1.RegisterMcpServerRequest{
		Name: name,
		Url:  endpointURL,
		Tier: catalogTierToProto(entry.Tier),
	})
	if err != nil {
		return nil, err
	}
	s.auditMCPEvent(ctx, "mcp.catalog.imported", descriptor.GetServerId(), map[string]any{
		"entryId":            entry.EntryID,
		"name":               descriptor.GetName(),
		"tier":               entry.Tier,
		"version":            entry.Version,
		"sha256":             entry.SHA256,
		"overrideUrlApplied": strings.TrimSpace(req.GetOverrideUrl()) != "",
		"registeredUrl":      descriptor.GetUrl(),
	})
	return descriptor, nil
}

func catalogTierToProto(tier string) turingv1.McpServerTier {
	switch tier {
	case "remote_url":
		return turingv1.McpServerTier_MCP_SERVER_TIER_REMOTE_URL
	case "local_container":
		return turingv1.McpServerTier_MCP_SERVER_TIER_LOCAL_CONTAINER
	default:
		return turingv1.McpServerTier_MCP_SERVER_TIER_UNSPECIFIED
	}
}
