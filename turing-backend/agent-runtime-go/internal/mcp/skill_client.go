package mcp

import (
	"context"
	"errors"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/protobuf/types/known/structpb"
)

// SkillRPC is the internal SkillService facet exposed to the runtime for
// SKL-003/SKL-004 self-authored skill candidates and improvement proposals.
type SkillRPC interface {
	ListSkillTools(context.Context) (*turingv1.ListSkillToolsResponse, error)
	CallSkillTool(context.Context, *turingv1.CallSkillToolRequest) (*turingv1.CallSkillToolResponse, error)
}

// SkillClient discovers orchestrator-owned skill proposal tools and forces
// caller-side approval enforcement on every call.
type SkillClient struct{ rpc SkillRPC }

func NewSkillClient(rpc SkillRPC) *SkillClient { return &SkillClient{rpc: rpc} }

func (c *SkillClient) RPC() SkillRPC { return c.rpc }

func (c *SkillClient) ListTools(ctx context.Context) ([]map[string]any, error) {
	response, err := c.rpc.ListSkillTools(ctx)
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

func (*SkillClient) CallTool(context.Context, string, map[string]any, ...string) (map[string]any, error) {
	return nil, errors.New("skill proposal tools require orchestrator caller-side enforcement")
}

// SkillCallClient binds one skill proposal tool call to the job's assignment
// attempt and model tool-call ID for fencing and idempotent replay.
type SkillCallClient struct {
	rpc                 SkillRPC
	assignmentAttemptID string
	toolCallID          string
}

func NewSkillCallClient(rpc SkillRPC, assignmentAttemptID, toolCallID string) *SkillCallClient {
	return &SkillCallClient{
		rpc:                 rpc,
		assignmentAttemptID: assignmentAttemptID,
		toolCallID:          toolCallID,
	}
}

func (*SkillCallClient) CallTool(context.Context, string, map[string]any, ...string) (map[string]any, error) {
	return nil, errors.New("skill proposal tools require orchestrator caller-side enforcement")
}

func (c *SkillCallClient) CallToolWithCallerApproval(ctx context.Context, runID, approvalID, name string, args map[string]any) (map[string]any, error) {
	value, err := structpb.NewStruct(args)
	if err != nil {
		return nil, err
	}
	response, err := c.rpc.CallSkillTool(ctx, &turingv1.CallSkillToolRequest{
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
		return nil, errors.New("skill proposal tool returned no result")
	}
	return response.GetResult().AsMap(), nil
}
