package inboundmcp

import (
	"bytes"
	"context"
	"encoding/json"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
)

const (
	metaClientCapabilitiesKey = "io.modelcontextprotocol/clientCapabilities"
	mcpTasksExtensionKey      = "io.modelcontextprotocol/tasks"
	defaultTaskPollIntervalMs = 2000
	maxMCPTaskIDBytes         = 256
)

func (s *Server) parseTaskModeRequest(protocolVersion string, params map[string]json.RawMessage) (bool, time.Duration, *rpcError) {
	if protocolVersion != ProtocolVersionModern {
		return false, 0, nil
	}
	ttl := s.taskHandleTTL
	if rawTask, hasTask := params["task"]; hasTask {
		trimmed := bytes.TrimSpace(rawTask)
		if len(trimmed) == 0 || trimmed[0] != '{' {
			return false, 0, &rpcError{Code: rpcErrInvalidParams, Message: "task parameter must be a JSON object"}
		}
		var taskObj map[string]json.RawMessage
		if err := json.Unmarshal(trimmed, &taskObj); err != nil {
			return false, 0, &rpcError{Code: rpcErrInvalidParams, Message: "task parameter must be a JSON object"}
		}
		if err := rejectUnknownKeys(taskObj, "ttlMs"); err != nil {
			return false, 0, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
		}
		if rawTTL, hasTTL := taskObj["ttlMs"]; hasTTL {
			ttlMs, err := parseStrictIntArg("ttlMs", rawTTL, int(minTaskHandleTTL.Milliseconds()), int(maxTaskHandleTTL.Milliseconds()))
			if err != nil {
				return false, 0, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
			}
			ttl = time.Duration(ttlMs) * time.Millisecond
		}
		return true, ttl, nil
	}
	if clientAdvertisesTasks(params) {
		return true, ttl, nil
	}
	return false, 0, nil
}

func clientAdvertisesTasks(params map[string]json.RawMessage) bool {
	rawMeta, ok := params["_meta"]
	if !ok {
		return false
	}
	var meta map[string]json.RawMessage
	if err := json.Unmarshal(rawMeta, &meta); err != nil {
		return false
	}
	rawCaps, ok := meta[metaClientCapabilitiesKey]
	if !ok {
		return false
	}
	var caps struct {
		Extensions map[string]json.RawMessage `json:"extensions"`
	}
	if err := json.Unmarshal(rawCaps, &caps); err != nil {
		return false
	}
	_, hasTasks := caps.Extensions[mcpTasksExtensionKey]
	return hasTasks
}

func (s *Server) buildTaskCreateResult(task repository.InboundMCPTask, now time.Time) map[string]any {
	return map[string]any{
		"resultType":     mcpwire.ResultTypeTask,
		"taskId":         task.TaskID,
		"status":         mcpwire.TaskStatusWorking,
		"statusMessage":  "Run is queued",
		"ttlMs":          remainingTTLMs(task.ExpiresAt, now),
		"pollIntervalMs": int64(defaultTaskPollIntervalMs),
	}
}

func (s *Server) handleTasksGet(
	ctx context.Context,
	client repository.InboundMCPClient,
	protocolVersion string,
	params map[string]json.RawMessage,
) (map[string]any, *rpcError) {
	if !client.HasScope(repository.InboundMCPScopeTasksRead) {
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.denied", "tasks/get", map[string]any{
			"clientId":        client.ClientID,
			"toolName":        "tasks/get",
			"requiredScope":   repository.InboundMCPScopeTasksRead,
			"status":          "denied",
			"reason":          "missing_scope",
			"protocolVersion": protocolVersion,
		})
		return nil, &rpcError{Code: rpcErrForbidden, Message: "client lacks required tasks:read scope"}
	}
	if !client.EgressGranted {
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.denied", "tasks/get", map[string]any{
			"clientId":        client.ClientID,
			"toolName":        "tasks/get",
			"status":          "denied",
			"reason":          "egress_not_granted",
			"protocolVersion": protocolVersion,
		})
		return nil, &rpcError{Code: rpcErrForbidden, Message: "client lacks explicit egress grant"}
	}
	if err := rejectUnknownKeys(params, "taskId", "_meta"); err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
	}
	taskID, err := parseRequiredStringArg(params, "taskId", maxMCPTaskIDBytes)
	if err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
	}

	now := s.now().UTC()
	task, err := s.repo.GetInboundMCPTaskForClient(ctx, client.ClientID, taskID, now)
	if err != nil || !client.AllowsSession(task.SessionID) {
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.task.denied", sanitizeAuditString(taskID, 128), map[string]any{
			"clientId":        client.ClientID,
			"method":          "tasks/get",
			"reason":          "task_not_found",
			"protocolVersion": protocolVersion,
		})
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: "task not found"}
	}
	run, err := s.repo.GetRun(ctx, task.RunID)
	if err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: "task not found"}
	}
	pendingApprovals, err := s.repo.CountPendingApprovalsForRun(ctx, task.RunID)
	if err != nil {
		return nil, &rpcError{Code: rpcErrInternal, Message: "could not read task state"}
	}

	result := mapRunToMCPTaskState(task, run, pendingApprovals, effectiveResponseBudget(client), now)
	s.record(ctx, task.RunID, "mcp", client.ClientID, "inbound_mcp.task.read", task.TaskID, map[string]any{
		"clientId":        client.ClientID,
		"runId":           task.RunID,
		"sessionId":       task.SessionID,
		"status":          result["status"],
		"protocolVersion": protocolVersion,
	})
	return result, nil
}

func (s *Server) handleTasksCancel(
	ctx context.Context,
	client repository.InboundMCPClient,
	protocolVersion string,
	params map[string]json.RawMessage,
) (map[string]any, *rpcError) {
	if !client.HasScope(repository.InboundMCPScopeTasksSubmit) && !client.HasScope(repository.InboundMCPScopeTeamDelegate) {
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.denied", "tasks/cancel", map[string]any{
			"clientId":        client.ClientID,
			"toolName":        "tasks/cancel",
			"requiredScope":   repository.InboundMCPScopeTasksSubmit,
			"status":          "denied",
			"reason":          "missing_scope",
			"protocolVersion": protocolVersion,
		})
		return nil, &rpcError{Code: rpcErrForbidden, Message: "client lacks required tasks:submit or team:delegate scope"}
	}
	if !client.EgressGranted {
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.denied", "tasks/cancel", map[string]any{
			"clientId":        client.ClientID,
			"toolName":        "tasks/cancel",
			"status":          "denied",
			"reason":          "egress_not_granted",
			"protocolVersion": protocolVersion,
		})
		return nil, &rpcError{Code: rpcErrForbidden, Message: "client lacks explicit egress grant"}
	}
	if err := rejectUnknownKeys(params, "taskId", "_meta"); err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
	}
	taskID, err := parseRequiredStringArg(params, "taskId", maxMCPTaskIDBytes)
	if err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
	}

	now := s.now().UTC()
	task, err := s.repo.GetInboundMCPTaskForClient(ctx, client.ClientID, taskID, now)
	if err != nil || !client.AllowsSession(task.SessionID) {
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.task.denied", sanitizeAuditString(taskID, 128), map[string]any{
			"clientId":        client.ClientID,
			"method":          "tasks/cancel",
			"reason":          "task_not_found",
			"protocolVersion": protocolVersion,
		})
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: "task not found"}
	}

	cancelRes, err := s.repo.CancelExternalTaskRun(ctx, task.SessionID, task.RunID, "mcp", client.ClientID, "inbound_mcp.task.cancelled")
	if err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: "task not found"}
	}
	if s.bus != nil {
		for _, ev := range cancelRes.Events {
			s.bus.Publish(events.FromRepositoryEvent(ev))
		}
	}
	if cancelRes.Accepted {
		if canceller, ok := s.dispatcher.(RunCanceller); ok {
			notifyCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
			canceller.CancelRun(notifyCtx, task.RunID, runoutcome.CodeClientCancelled)
			for _, childRunID := range cancelRes.StoppedTasks {
				canceller.CancelRun(notifyCtx, childRunID, runoutcome.CodeParentRunEnded)
			}
			cancel()
		}
	}

	run, err := s.repo.GetRun(ctx, task.RunID)
	if err != nil {
		return nil, &rpcError{Code: rpcErrInternal, Message: "could not read task state"}
	}
	pendingApprovals, err := s.repo.CountPendingApprovalsForRun(ctx, task.RunID)
	if err != nil {
		return nil, &rpcError{Code: rpcErrInternal, Message: "could not read task state"}
	}
	return mapRunToMCPTaskState(task, run, pendingApprovals, effectiveResponseBudget(client), now), nil
}

func mapRunToMCPTaskState(
	task repository.InboundMCPTask,
	run repository.Run,
	pendingApprovals int,
	maxResponseBytes int,
	now time.Time,
) map[string]any {
	out := map[string]any{
		"taskId": task.TaskID,
		"ttlMs":  remainingTTLMs(task.ExpiresAt, now),
	}
	switch run.Status {
	case "queued":
		out["status"] = mcpwire.TaskStatusWorking
		out["statusMessage"] = "Run is queued"
		out["pollIntervalMs"] = int64(defaultTaskPollIntervalMs)
	case "running":
		out["status"] = mcpwire.TaskStatusWorking
		out["statusMessage"] = "Run is in progress"
		out["pollIntervalMs"] = int64(defaultTaskPollIntervalMs)
	case "recovering":
		out["status"] = mcpwire.TaskStatusWorking
		out["statusMessage"] = "Run is recovering"
		out["pollIntervalMs"] = int64(defaultTaskPollIntervalMs)
	case "waiting_approval":
		out["status"] = mcpwire.TaskStatusInputRequired
		out["statusMessage"] = "Waiting for owner approval in Turing"
		out["pollIntervalMs"] = int64(defaultTaskPollIntervalMs)
	case "completed":
		structured, summaryText := buildBoundedTaskStatusPayload(run, pendingApprovals, maxResponseBytes)
		out["status"] = mcpwire.TaskStatusCompleted
		out["statusMessage"] = "Run completed"
		out["result"] = toolSuccessResult(summaryText, structured)
	case "cancelled":
		out["status"] = mcpwire.TaskStatusCancelled
		out["statusMessage"] = "Run was cancelled"
	default:
		reason := run.OutcomeReason
		if reason == "" {
			reason = string(runoutcome.ReasonInternalFailure)
		}
		out["status"] = mcpwire.TaskStatusFailed
		out["statusMessage"] = "Run failed: " + reason
		out["error"] = map[string]any{
			"code":    -32000,
			"message": "run failed: " + reason,
		}
	}
	return out
}

func remainingTTLMs(expiresAt string, now time.Time) int64 {
	exp, err := time.Parse(time.RFC3339Nano, expiresAt)
	if err != nil || !now.Before(exp) {
		return 0
	}
	return exp.Sub(now).Milliseconds()
}
