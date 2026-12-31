package mcp

import (
	"context"
	"errors"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/protobuf/types/known/structpb"
)

type WebRPC interface {
	ListWebTools(context.Context) (*turingv1.ListWebToolsResponse, error)
	CallWebTool(context.Context, *turingv1.CallWebToolRequest) (*turingv1.CallWebToolResponse, error)
}

type WebClient struct{ rpc WebRPC }

func NewWebClient(rpc WebRPC) *WebClient { return &WebClient{rpc: rpc} }

func (c *WebClient) ListTools(ctx context.Context) ([]map[string]any, error) {
	response, err := c.rpc.ListWebTools(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]map[string]any, 0, len(response.GetTools()))
	for _, descriptor := range response.GetTools() {
		if descriptor.GetPolicy() == turingv1.ToolPolicy_TOOL_POLICY_DISABLED {
			continue
		}
		schema := map[string]any{"type": "object"}
		if descriptor.GetSchema() != nil {
			schema = descriptor.GetSchema().AsMap()
		}
		result = append(result, map[string]any{
			"name":        descriptor.GetToolName(),
			"description": descriptor.GetDescription(),
			"inputSchema": schema,
		})
	}
	return result, nil
}

func (*WebClient) CallTool(context.Context, string, map[string]any, ...string) (map[string]any, error) {
	return nil, errors.New("web tools require orchestrator caller-side enforcement")
}

func (c *WebClient) CallToolWithCallerApproval(ctx context.Context, runID, approvalID, name string, args map[string]any) (map[string]any, error) {
	value, err := structpb.NewStruct(args)
	if err != nil {
		return nil, err
	}
	response, err := c.rpc.CallWebTool(ctx, &turingv1.CallWebToolRequest{
		RunId:      runID,
		ApprovalId: approvalID,
		ToolName:   name,
		Args:       value,
	})
	if err != nil {
		return nil, err
	}
	if response.GetResult() == nil {
		return nil, errors.New("web tool returned no result")
	}
	return response.GetResult().AsMap(), nil
}
