package mcp

import (
	"context"
	"errors"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/protobuf/types/known/structpb"
)

type XToolRPC interface {
	ListXTools(context.Context) (*turingv1.ListXToolsResponse, error)
	CallXTool(context.Context, *turingv1.CallXToolRequest) (*turingv1.CallXToolResponse, error)
}

// XToolClient discovers and dispatches orchestrator-owned sandboxed executable
// tools (XTOOL-001/XTOOL-002). Every call requires caller-side orchestrator
// approval enforcement.
type XToolClient struct{ rpc XToolRPC }

func NewXToolClient(rpc XToolRPC) *XToolClient { return &XToolClient{rpc: rpc} }

func (c *XToolClient) ListTools(ctx context.Context) ([]map[string]any, error) {
	response, err := c.rpc.ListXTools(ctx)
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

func (*XToolClient) CallTool(context.Context, string, map[string]any, ...string) (map[string]any, error) {
	return nil, errors.New("xtool calls require orchestrator caller-side approval enforcement")
}

func (c *XToolClient) CallToolWithCallerApproval(ctx context.Context, runID, approvalID, name string, args map[string]any) (map[string]any, error) {
	value, err := structpb.NewStruct(args)
	if err != nil {
		return nil, err
	}
	response, err := c.rpc.CallXTool(ctx, &turingv1.CallXToolRequest{
		RunId:      runID,
		ApprovalId: approvalID,
		ToolName:   name,
		Args:       value,
	})
	if err != nil {
		return nil, err
	}
	if response.GetResult() == nil {
		return nil, errors.New("xtool returned no result")
	}
	return response.GetResult().AsMap(), nil
}
