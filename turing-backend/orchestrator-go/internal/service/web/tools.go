package web

import (
	"context"
	"fmt"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	toolpolicy "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/tools"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

type webTool struct {
	name        string
	description string
	schema      map[string]any
}

var webTools = []webTool{
	{
		name: ToolSearch,
		description: fmt.Sprintf(
			"Search the public web through the configured search provider and return at most %d attributed results "+
				"(title, URL, and snippet), framed as untrusted external data.",
			MaxSearchLimit,
		),
		schema: objectSchema([]string{"query"}, map[string]any{
			"query": map[string]any{
				"type":        "string",
				"description": fmt.Sprintf("Search query. At most %d bytes of UTF-8.", MaxSearchQueryBytes),
				"minLength":   1,
			},
			"limit": map[string]any{
				"type":        "integer",
				"minimum":     1,
				"maximum":     MaxSearchLimit,
				"description": fmt.Sprintf("Maximum results to return (1-%d, default %d).", MaxSearchLimit, DefaultSearchLimit),
			},
		}),
	},
	{
		name: ToolFetch,
		description: "Fetch one public HTTPS web page and return its extracted readable text/markdown, title, " +
			"final URL, and content type, framed as untrusted external data. Private networks, plain HTTP, " +
			"binaries, scripts, styles, and oversized responses are refused.",
		schema: objectSchema([]string{"url"}, map[string]any{
			"url": map[string]any{
				"type":        "string",
				"description": fmt.Sprintf("Absolute public HTTPS URL to fetch. At most %d bytes.", maxWebURLBytes),
				"minLength":   1,
			},
		}),
	},
}

func objectSchema(required []string, properties map[string]any) map[string]any {
	requiredValues := make([]any, len(required))
	for index, value := range required {
		requiredValues[index] = value
	}
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             requiredValues,
		"properties":           properties,
	}
}

func lookupWebTool(name string) (webTool, bool) {
	for _, tool := range webTools {
		if tool.name == name {
			return tool, true
		}
	}
	return webTool{}, false
}

func (s *Server) ListWebTools(ctx context.Context, _ *turingv1.ListWebToolsRequest) (*turingv1.ListWebToolsResponse, error) {
	response := &turingv1.ListWebToolsResponse{Tools: []*turingv1.WebToolDescriptor{}}
	if !s.enabled {
		return response, nil
	}
	if collision, err := s.repo.WebNameCollision(ctx); err != nil {
		return nil, status.Error(codes.Internal, "list web tools failed")
	} else if collision != "" {
		return response, nil
	}
	for _, tool := range webTools {
		if tool.name == ToolSearch && s.searchProvider == nil {
			continue
		}
		available, err := s.repo.PseudoServerToolAvailable(ctx, ServerName, tool.name)
		if err != nil {
			return nil, status.Error(codes.Internal, "list web tools failed")
		}
		if !available {
			continue
		}
		schema, err := structpb.NewStruct(tool.schema)
		if err != nil {
			return nil, status.Error(codes.Internal, "build web tool schema failed")
		}
		policy, found, err := s.repo.PseudoServerToolPolicy(ctx, ServerName, tool.name)
		if err != nil {
			return nil, status.Error(codes.Internal, "list web tools failed")
		}
		if !found {
			policy = string(toolpolicy.DefaultPolicyFor(ServerName, tool.name))
		}
		response.Tools = append(response.Tools, &turingv1.WebToolDescriptor{
			ToolName:    tool.name,
			Description: tool.description,
			Schema:      schema,
			ReadOnly:    toolpolicy.ToolReadOnly(ServerName, tool.name),
			Policy:      toolpolicy.ProtoFor(policy),
		})
	}
	return response, nil
}
