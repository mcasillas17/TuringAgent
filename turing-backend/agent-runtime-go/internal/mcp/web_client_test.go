package mcp

import (
	"context"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/protobuf/types/known/structpb"
)

type fakeWebRPC struct {
	listed  []*turingv1.WebToolDescriptor
	lastReq *turingv1.CallWebToolRequest
	result  map[string]any
}

func (f *fakeWebRPC) ListWebTools(context.Context) (*turingv1.ListWebToolsResponse, error) {
	return &turingv1.ListWebToolsResponse{Tools: f.listed}, nil
}

func (f *fakeWebRPC) CallWebTool(_ context.Context, req *turingv1.CallWebToolRequest) (*turingv1.CallWebToolResponse, error) {
	f.lastReq = req
	st, err := structpb.NewStruct(f.result)
	if err != nil {
		return nil, err
	}
	return &turingv1.CallWebToolResponse{Result: st}, nil
}

func TestWebClientListsEnabledToolsAndEnforcesCallerSideApprovalPath(t *testing.T) {
	schema, _ := structpb.NewStruct(map[string]any{"type": "object"})
	rpc := &fakeWebRPC{
		listed: []*turingv1.WebToolDescriptor{
			{ToolName: "web.fetch", Description: "Fetch page", Schema: schema, ReadOnly: true, Policy: turingv1.ToolPolicy_TOOL_POLICY_APPROVAL_REQUIRED},
			{ToolName: "web.search", Description: "Search", Schema: schema, ReadOnly: true, Policy: turingv1.ToolPolicy_TOOL_POLICY_DISABLED},
		},
		result: map[string]any{"content": "BEGIN TURING_RETRIEVED_WEB_FETCH_x\n..."},
	}
	client := NewWebClient(rpc)

	tools, err := client.ListTools(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(tools) != 1 || tools[0]["name"] != "web.fetch" {
		t.Fatalf("ListTools = %+v, want only enabled web.fetch", tools)
	}

	if _, err := client.CallTool(context.Background(), "web.fetch", map[string]any{"url": "https://example.com"}); err == nil || !strings.Contains(err.Error(), "caller-side enforcement") {
		t.Fatalf("direct CallTool err = %v, want caller-side enforcement refusal", err)
	}

	out, err := client.CallToolWithCallerApproval(context.Background(), "run_1", "appr_1", "web.fetch", map[string]any{"url": "https://example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if rpc.lastReq.GetRunId() != "run_1" || rpc.lastReq.GetApprovalId() != "appr_1" || rpc.lastReq.GetToolName() != "web.fetch" {
		t.Fatalf("forwarded request = %+v", rpc.lastReq)
	}
	if out["content"] != "BEGIN TURING_RETRIEVED_WEB_FETCH_x\n..." {
		t.Fatalf("result = %+v", out)
	}
}
