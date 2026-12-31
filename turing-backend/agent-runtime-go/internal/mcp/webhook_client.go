package mcp

import (
	"context"
	"errors"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/protobuf/types/known/structpb"
)

type WebhookRPC interface {
	ListWebhookTools(context.Context) (*turingv1.ListWebhookToolsResponse, error)
	CallWebhookTool(context.Context, *turingv1.CallWebhookToolRequest) (*turingv1.CallWebhookToolResponse, error)
}

type WebhookClient struct{ rpc WebhookRPC }

func NewWebhookClient(rpc WebhookRPC) *WebhookClient { return &WebhookClient{rpc: rpc} }

func (c *WebhookClient) ListTools(ctx context.Context) ([]map[string]any, error) {
	response, err := c.rpc.ListWebhookTools(ctx)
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

func (*WebhookClient) CallTool(context.Context, string, map[string]any, ...string) (map[string]any, error) {
	return nil, errors.New("webhook tools require orchestrator caller-side enforcement")
}

func (c *WebhookClient) CallToolWithCallerApproval(ctx context.Context, runID, approvalID, name string, args map[string]any) (map[string]any, error) {
	value, err := structpb.NewStruct(args)
	if err != nil {
		return nil, err
	}
	response, err := c.rpc.CallWebhookTool(ctx, &turingv1.CallWebhookToolRequest{
		RunId:      runID,
		ApprovalId: approvalID,
		ToolName:   name,
		Args:       value,
	})
	if err != nil {
		return nil, err
	}
	if response.GetResult() == nil {
		return nil, errors.New("webhook tool returned no result")
	}
	return response.GetResult().AsMap(), nil
}
