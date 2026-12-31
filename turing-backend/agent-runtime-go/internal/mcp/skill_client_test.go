package mcp

import (
	"context"
	"errors"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/protobuf/types/known/structpb"
)

type fakeSkillRPC struct {
	tools   []*turingv1.SkillToolDescriptor
	lastReq *turingv1.CallSkillToolRequest
	res     *turingv1.CallSkillToolResponse
	callErr error
}

func (f *fakeSkillRPC) ListSkillTools(context.Context) (*turingv1.ListSkillToolsResponse, error) {
	return &turingv1.ListSkillToolsResponse{Tools: f.tools}, nil
}

func (f *fakeSkillRPC) CallSkillTool(_ context.Context, req *turingv1.CallSkillToolRequest) (*turingv1.CallSkillToolResponse, error) {
	f.lastReq = req
	if f.callErr != nil {
		return nil, f.callErr
	}
	return f.res, nil
}

func TestSkillClientListsEnabledToolsRefusesUnenforcedAndBindsCallIdentity(t *testing.T) {
	schema, _ := structpb.NewStruct(map[string]any{"type": "object"})
	res, _ := structpb.NewStruct(map[string]any{"proposal_id": "sklprop_1"})
	rpc := &fakeSkillRPC{
		tools: []*turingv1.SkillToolDescriptor{
			{ToolName: "skills.propose_candidate", Policy: turingv1.ToolPolicy_TOOL_POLICY_APPROVAL_REQUIRED, Schema: schema, Enabled: true, Description: "propose"},
			{ToolName: "skills.disabled", Policy: turingv1.ToolPolicy_TOOL_POLICY_DISABLED, Schema: schema},
		},
		res: &turingv1.CallSkillToolResponse{Result: res},
	}
	client := NewSkillClient(rpc)
	listed, err := client.ListTools(context.Background())
	if err != nil || len(listed) != 1 || listed[0]["name"] != "skills.propose_candidate" {
		t.Fatalf("ListTools = %+v, %v", listed, err)
	}
	if _, err := client.CallTool(context.Background(), "skills.propose_candidate", map[string]any{}); err == nil {
		t.Fatal("unenforced CallTool unexpectedly succeeded")
	}

	callClient := NewSkillCallClient(rpc, "attempt_9", "tc_42")
	if _, err := callClient.CallTool(context.Background(), "skills.propose_candidate", map[string]any{}); err == nil {
		t.Fatal("unenforced SkillCallClient.CallTool unexpectedly succeeded")
	}
	got, err := callClient.CallToolWithCallerApproval(context.Background(), "run_1", "appr_7", "skills.propose_candidate", map[string]any{"skill_id": "a/b"})
	if err != nil || got["proposal_id"] != "sklprop_1" {
		t.Fatalf("CallToolWithCallerApproval = %+v, %v", got, err)
	}
	if rpc.lastReq.GetRunId() != "run_1" || rpc.lastReq.GetApprovalId() != "appr_7" ||
		rpc.lastReq.GetAssignmentAttemptId() != "attempt_9" || rpc.lastReq.GetToolCallId() != "tc_42" {
		t.Fatalf("lastReq = %+v", rpc.lastReq)
	}

	if _, err := NewSkillCallClient(&fakeSkillRPC{}, "a", "b").CallToolWithCallerApproval(context.Background(), "r", "", "skills.propose_candidate", map[string]any{}); err == nil {
		t.Fatal("resultless dispatch unexpectedly succeeded")
	}
	if _, err := NewSkillCallClient(&fakeSkillRPC{callErr: errors.New("denied")}, "a", "b").CallToolWithCallerApproval(context.Background(), "r", "", "skills.propose_candidate", map[string]any{}); err == nil {
		t.Fatal("error dispatch unexpectedly succeeded")
	}
}
