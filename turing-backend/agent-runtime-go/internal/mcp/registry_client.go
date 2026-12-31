package mcp

import (
	"context"
	"errors"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/protobuf/types/known/structpb"
)

type RegistryRPC interface {
	ListMCPServers(context.Context) (*turingv1.ListMcpServersResponse, error)
	CallRegisteredMCPTool(
		context.Context,
		*turingv1.CallRegisteredMcpToolRequest,
	) (*turingv1.CallRegisteredMcpToolResponse, error)
}

type RegistryClient struct {
	rpc        RegistryRPC
	serverID   string
	tools      []*turingv1.McpToolDescriptor
	attemptID  string
	toolCallID string
}

// WithCallContext returns a per-call view of c bound to the active assignment
// attempt and model tool call ID so orchestrator-owned MCPP-005 deferred task
// custody can fence stale attempts and deduplicate replays.
func (c *RegistryClient) WithCallContext(attemptID, toolCallID string) *RegistryClient {
	if c == nil {
		return nil
	}
	clone := *c
	clone.attemptID = attemptID
	clone.toolCallID = toolCallID
	return &clone
}

func NewRegistryClients(ctx context.Context, rpc RegistryRPC) (map[string]*RegistryClient, error) {
	response, err := rpc.ListMCPServers(ctx)
	if err != nil {
		return nil, err
	}
	clients := make(map[string]*RegistryClient)
	for _, server := range response.GetServers() {
		if !server.GetEnabled() ||
			server.GetTier() == turingv1.McpServerTier_MCP_SERVER_TIER_BUNDLED ||
			server.GetTier() == turingv1.McpServerTier_MCP_SERVER_TIER_UNSPECIFIED {
			continue
		}
		clients[server.GetName()] = &RegistryClient{
			rpc:      rpc,
			serverID: server.GetServerId(),
			tools:    append([]*turingv1.McpToolDescriptor(nil), server.GetTools()...),
		}
	}
	return clients, nil
}

func (c *RegistryClient) ListTools(context.Context) ([]map[string]any, error) {
	tools := make([]map[string]any, 0, len(c.tools))
	for _, descriptor := range c.tools {
		if !descriptor.GetEnabled() ||
			descriptor.GetPolicy() == turingv1.ToolPolicy_TOOL_POLICY_DISABLED {
			continue
		}
		schema := map[string]any{"type": "object"}
		if descriptor.GetSchema() != nil {
			schema = descriptor.GetSchema().AsMap()
		}
		tools = append(tools, map[string]any{
			"name":        descriptor.GetToolName(),
			"inputSchema": schema,
		})
	}
	return tools, nil
}

func (*RegistryClient) CallTool(context.Context, string, map[string]any, ...string) (map[string]any, error) {
	return nil, errors.New("registered MCP server requires orchestrator caller-side enforcement")
}

// UsesTotalToolTimeout reports that CallRegisteredMcpTool enforces its own
// per-HTTP-request transport timeout on the orchestrator and may span a
// bounded MCPP-007 user-answered form elicitation wait within TotalTimeout.
func (*RegistryClient) UsesTotalToolTimeout() bool {
	return true
}

func (c *RegistryClient) CallToolWithCallerApproval(
	ctx context.Context,
	runID string,
	approvalID string,
	name string,
	args map[string]any,
) (map[string]any, error) {
	value, err := structpb.NewStruct(args)
	if err != nil {
		return nil, err
	}
	response, err := c.rpc.CallRegisteredMCPTool(ctx, &turingv1.CallRegisteredMcpToolRequest{
		ServerId:            c.serverID,
		RunId:               runID,
		ApprovalId:          approvalID,
		ToolName:            name,
		Args:                value,
		AssignmentAttemptId: c.attemptID,
		ToolCallId:          c.toolCallID,
	})
	if err != nil {
		return nil, err
	}
	if response.GetResult() == nil {
		return nil, errors.New("registered MCP server returned no result")
	}
	result := response.GetResult().AsMap()
	// A registered server reports a tool *execution* failure the protocol's own
	// way, with isError on an otherwise successful result. Classify it here,
	// exactly as the bundled client does: without this the orchestrator hop
	// turns a failed tool into a completed one, and the model is handed a
	// result that only looks successful.
	if isError, ok := result["isError"].(bool); ok && isError {
		return nil, ToolCallError{Result: result}
	}
	return unwrapCallToolResult(result), nil
}
