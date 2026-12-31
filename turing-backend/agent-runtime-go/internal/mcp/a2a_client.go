package mcp

import (
	"context"
	"errors"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/protobuf/types/known/structpb"
)

type A2ARPC interface {
	ListA2ATools(context.Context) (*turingv1.ListA2AToolsResponse, error)
	CallA2ATool(context.Context, *turingv1.CallA2AToolRequest) (*turingv1.CallA2AToolResponse, error)
}

type A2AClient struct{ rpc A2ARPC }

func NewA2AClient(rpc A2ARPC) *A2AClient { return &A2AClient{rpc: rpc} }

func (c *A2AClient) RPC() A2ARPC { return c.rpc }

func (c *A2AClient) ListTools(ctx context.Context) ([]map[string]any, error) {
	response, err := c.rpc.ListA2ATools(ctx)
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

func (*A2AClient) CallTool(context.Context, string, map[string]any, ...string) (map[string]any, error) {
	return nil, errors.New("A2A tools require orchestrator caller-side enforcement")
}

// A2ACallClient binds one tool call to the job's assignment attempt and
// model tool-call identity so the orchestrator can fence stale workers.
type A2ACallClient struct {
	rpc                 A2ARPC
	assignmentAttemptID string
	toolCallID          string
}

func NewA2ACallClient(rpc A2ARPC, assignmentAttemptID, toolCallID string) *A2ACallClient {
	return &A2ACallClient{
		rpc:                 rpc,
		assignmentAttemptID: assignmentAttemptID,
		toolCallID:          toolCallID,
	}
}

func (*A2ACallClient) CallTool(context.Context, string, map[string]any, ...string) (map[string]any, error) {
	return nil, errors.New("A2A tools require orchestrator caller-side enforcement")
}

func (c *A2ACallClient) CallToolWithCallerApproval(ctx context.Context, runID, approvalID, name string, args map[string]any) (map[string]any, error) {
	value, err := structpb.NewStruct(args)
	if err != nil {
		return nil, err
	}
	response, err := c.rpc.CallA2ATool(ctx, &turingv1.CallA2AToolRequest{
		RunId:               runID,
		AssignmentAttemptId: c.assignmentAttemptID,
		ApprovalId:          approvalID,
		ToolCallId:          c.toolCallID,
		ToolName:            name,
		Args:                value,
	})
	if err != nil {
		return nil, err
	}
	if response.GetResult() == nil {
		return nil, errors.New("A2A tool returned no result")
	}
	return response.GetResult().AsMap(), nil
}
