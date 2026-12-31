package mcp

import (
	"context"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/protobuf/types/known/structpb"
)

type fakeXToolRPC struct {
	listResp *turingv1.ListXToolsResponse
	lastCall *turingv1.CallXToolRequest
	callResp *turingv1.CallXToolResponse
}

func (f *fakeXToolRPC) ListXTools(context.Context) (*turingv1.ListXToolsResponse, error) {
	return f.listResp, nil
}

func (f *fakeXToolRPC) CallXTool(_ context.Context, req *turingv1.CallXToolRequest) (*turingv1.CallXToolResponse, error) {
	f.lastCall = req
	return f.callResp, nil
}

func TestXToolClientFiltersDisabledAndRequiresCallerApproval(t *testing.T) {
	schema, _ := structpb.NewStruct(map[string]any{"type": "object"})
	resStruct, _ := structpb.NewStruct(map[string]any{"outcome": "succeeded"})
	rpc := &fakeXToolRPC{
		listResp: &turingv1.ListXToolsResponse{
			Tools: []*turingv1.XToolDescriptor{
				{ToolName: "xtools.enabled_one", Description: "ok", Schema: schema, Policy: turingv1.ToolPolicy_TOOL_POLICY_APPROVAL_REQUIRED},
				{ToolName: "xtools.disabled_one", Description: "off", Schema: schema, Policy: turingv1.ToolPolicy_TOOL_POLICY_DISABLED},
			},
		},
		callResp: &turingv1.CallXToolResponse{Result: resStruct},
	}
	client := NewXToolClient(rpc)

	listed, err := client.ListTools(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0]["name"] != "xtools.enabled_one" {
		t.Fatalf("ListTools = %+v, want only xtools.enabled_one", listed)
	}
	if _, err := client.CallTool(context.Background(), "xtools.enabled_one", map[string]any{}); err == nil {
		t.Fatal("direct CallTool without caller approval must fail closed")
	}
	out, err := client.CallToolWithCallerApproval(context.Background(), "run-1", "appr-1", "xtools.enabled_one", map[string]any{"x": "y"})
	if err != nil {
		t.Fatal(err)
	}
	if out["outcome"] != "succeeded" || rpc.lastCall.GetRunId() != "run-1" || rpc.lastCall.GetApprovalId() != "appr-1" {
		t.Fatalf("unexpected CallXTool dispatch: out=%+v req=%+v", out, rpc.lastCall)
	}
}
