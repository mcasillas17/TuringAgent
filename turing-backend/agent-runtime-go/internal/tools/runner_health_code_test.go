package tools

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
)

type scriptedFailMCPClient struct {
	err error
}

func (f scriptedFailMCPClient) CallTool(context.Context, string, map[string]any, ...string) (map[string]any, error) {
	return nil, f.err
}

func TestRunnerClassifiesTransportVsOrdinaryToolErrors(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantCode string
	}{
		{
			name:     "jsonrpc invalid params stays mcp_call_failed",
			err:      mcpwire.JSONRPCError{Code: -32602, Message: "missing path"},
			wantCode: "mcp_call_failed",
		},
		{
			name:     "jsonrpc missing file stays mcp_call_failed",
			err:      mcpwire.JSONRPCError{Code: -32000, Message: "not found"},
			wantCode: "mcp_call_failed",
		},
		{
			name:     "http 400 stays mcp_call_failed",
			err:      &mcpwire.PeerHTTPError{StatusCode: 400, BodySnippet: "bad request"},
			wantCode: "mcp_call_failed",
		},
		{
			name:     "http 503 becomes mcp_transport_failed",
			err:      &mcpwire.PeerHTTPError{StatusCode: 503, BodySnippet: "service unavailable"},
			wantCode: "mcp_transport_failed",
		},
		{
			name:     "timeout becomes mcp_transport_failed",
			err:      context.DeadlineExceeded,
			wantCode: "mcp_transport_failed",
		},
		{
			name:     "eof becomes mcp_transport_failed",
			err:      io.EOF,
			wantCode: "mcp_transport_failed",
		},
		{
			name:     "premature stream closure becomes mcp_transport_failed",
			err:      mcpwire.ErrPrematureStreamClosure,
			wantCode: "mcp_transport_failed",
		},
		{
			name:     "net error becomes mcp_transport_failed",
			err:      &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")},
			wantCode: "mcp_transport_failed",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var afterCode string
			runner := &Runner{
				PostBeacon: func(_ context.Context, beacon *turingv1.ToolCallBeacon) (*turingv1.ToolPolicyDecision, error) {
					if beacon.GetPhase() == turingv1.ToolCallPhase_TOOL_CALL_PHASE_AFTER {
						afterCode = beacon.GetError().GetCode()
					}
					return &turingv1.ToolPolicyDecision{
						Decision:   turingv1.ToolPolicyDecision_DECISION_ALLOW,
						ToolCallId: beacon.GetToolCallId(),
					}, nil
				},
			}
			_, err := runner.Run(context.Background(), RunInput{
				AgentID:    turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
				RunID:      "run_1",
				TraceID:    "trace_1",
				ServerName: "files",
				ToolName:   "files.read",
				Args:       map[string]any{"path": "missing.txt"},
				MCPClient:  scriptedFailMCPClient{err: tc.err},
			})
			if err == nil {
				t.Fatal("expected tool error")
			}
			if afterCode != tc.wantCode {
				t.Fatalf("after beacon error code = %q, want %q", afterCode, tc.wantCode)
			}
		})
	}
}
