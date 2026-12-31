package mcpwire

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"time"
)

const (
	TaskStatusWorking       = "working"
	TaskStatusInputRequired = "input_required"
	TaskStatusCompleted     = "completed"
	TaskStatusFailed        = "failed"
	TaskStatusCancelled     = "cancelled"

	// MinTaskPollInterval is the floor on how fast Turing polls tasks/get.
	MinTaskPollInterval = 2 * time.Second

	// DefaultTaskPollInterval is used when a peer omits pollIntervalMs.
	DefaultTaskPollInterval = 5 * time.Second

	// MaxTaskIDBytes bounds an opaque server-issued taskId handle.
	MaxTaskIDBytes = 4096

	// MaxTaskStatusMessageBytes bounds peer-supplied statusMessage text.
	MaxTaskStatusMessageBytes = 256
)

// TaskState describes the decoded state of a modern io.modelcontextprotocol/tasks
// handle from either a flat tools/call resultType="task" response or a
// tasks/get response.
type TaskState struct {
	TaskID         string
	Status         string
	StatusMessage  string
	TTLMs          *int64
	PollIntervalMs *int64
	InputRequests  map[string]any
	Result         map[string]any
	Error          *JSONRPCError
}

// ParseTaskCreateResult validates a flat resultType="task" tools/call response
// per the 2026-07-28 io.modelcontextprotocol/tasks schema.
func ParseTaskCreateResult(raw map[string]any) (TaskState, error) {
	return ParseTaskCreateResultRedacted(raw, nil)
}

// ParseTaskCreateResultRedacted is ParseTaskCreateResult with redaction applied
// to statusMessage and error.message BEFORE truncation.
func ParseTaskCreateResultRedacted(raw map[string]any, redact func(string) string) (TaskState, error) {
	rt, ok := raw["resultType"].(string)
	if !ok || rt != ResultTypeTask {
		return TaskState{}, ErrUnsupportedResultType
	}
	return parseTaskFields(raw, true, redact)
}

// ParseTaskGetResult validates a tasks/get JSON-RPC result object. Its
// resultType is "complete" (or absent) and its body carries the task state plus
// inline result (when completed) or error (when failed).
func ParseTaskGetResult(raw map[string]any) (TaskState, error) {
	return ParseTaskGetResultRedacted(raw, nil)
}

// ParseTaskGetResultRedacted is ParseTaskGetResult with redaction applied to
// statusMessage and error.message BEFORE truncation.
func ParseTaskGetResultRedacted(raw map[string]any, redact func(string) string) (TaskState, error) {
	if rawRT, present := raw["resultType"]; present {
		rt, ok := rawRT.(string)
		if !ok || rt != ResultTypeComplete {
			return TaskState{}, ErrUnsupportedResultType
		}
	}
	return parseTaskFields(raw, false, redact)
}

func parseTaskFields(raw map[string]any, requireTaskID bool, redact func(string) string) (TaskState, error) {
	var state TaskState
	if rawID, present := raw["taskId"]; present && rawID != nil {
		taskID, ok := rawID.(string)
		if !ok || strings.TrimSpace(taskID) == "" || len(taskID) > MaxTaskIDBytes {
			return TaskState{}, errors.New("MCP task response contains an invalid taskId")
		}
		state.TaskID = taskID
	} else if requireTaskID {
		return TaskState{}, errors.New("MCP task response is missing taskId")
	}

	// Ensure taskId itself is always redacted before statusMessage/error
	// truncation, even when the caller hasn't added it yet (e.g. on creation).
	effectiveRedact := func(text string) string {
		if state.TaskID != "" {
			text = strings.ReplaceAll(text, state.TaskID, "[redacted]")
		}
		if redact != nil {
			text = redact(text)
		}
		return text
	}

	status, ok := raw["status"].(string)
	if !ok {
		return TaskState{}, errors.New("MCP task response is missing status")
	}
	switch status {
	case TaskStatusWorking, TaskStatusInputRequired, TaskStatusCompleted, TaskStatusFailed, TaskStatusCancelled:
		state.Status = status
	default:
		return TaskState{}, errors.New("MCP task response has an unsupported status")
	}

	if msg, ok := raw["statusMessage"].(string); ok {
		state.StatusMessage = SanitizePeerText(effectiveRedact(msg), MaxTaskStatusMessageBytes)
	}
	if rawTTL, present := raw["ttlMs"]; present && rawTTL != nil {
		ttl, valid := parseInt64Value(rawTTL)
		if !valid || ttl < 0 {
			return TaskState{}, errors.New("MCP task response has an invalid ttlMs")
		}
		state.TTLMs = &ttl
	}
	if rawPoll, present := raw["pollIntervalMs"]; present && rawPoll != nil {
		poll, valid := parseInt64Value(rawPoll)
		if !valid || poll < 0 {
			return TaskState{}, errors.New("MCP task response has an invalid pollIntervalMs")
		}
		state.PollIntervalMs = &poll
	}

	switch state.Status {
	case TaskStatusInputRequired:
		if rawReq, present := raw["inputRequests"]; present && rawReq != nil {
			reqMap, ok := rawReq.(map[string]any)
			if !ok {
				return TaskState{}, errors.New("MCP input_required task response has invalid inputRequests")
			}
			state.InputRequests = reqMap
		}
	case TaskStatusCompleted:
		res, ok := raw["result"].(map[string]any)
		if !ok || res == nil {
			return TaskState{}, errors.New("MCP completed task response is missing inline result object")
		}
		state.Result = res
	case TaskStatusFailed:
		errObj, ok := raw["error"].(map[string]any)
		if !ok || errObj == nil {
			return TaskState{}, errors.New("MCP failed task response is missing error object")
		}
		code, valid := parseInt64Value(errObj["code"])
		if !valid {
			return TaskState{}, errors.New("MCP failed task error code must be an integer")
		}
		msg, _ := errObj["message"].(string)
		msg = SanitizePeerText(effectiveRedact(msg), MaxErrorMessageBytes)
		if msg == "" {
			msg = "remote task failed"
		}
		var data json.RawMessage
		if rawData, exists := errObj["data"]; exists && rawData != nil {
			if encoded, err := json.Marshal(rawData); err == nil && int64(len(encoded)) <= MaxErrorBodyBytes {
				rawText := string(encoded)
				if effectiveRedact(rawText) == rawText {
					data = encoded
				}
			}
		}
		state.Error = &JSONRPCError{Code: code, Message: msg, Data: data}
	}

	return state, nil
}

// DurationFromMillis converts a non-negative millisecond count to a
// time.Duration without overflowing int64 (saturating at math.MaxInt64).
func DurationFromMillis(ms int64) time.Duration {
	if ms <= 0 {
		return 0
	}
	const maxSafeDurationMs = math.MaxInt64 / int64(time.Millisecond)
	if ms >= maxSafeDurationMs {
		return time.Duration(math.MaxInt64)
	}
	return time.Duration(ms) * time.Millisecond
}

// NextTaskPollDelay returns how long to wait before the next tasks/get poll.
//
// An absent hint defaults to DefaultTaskPollInterval (5s). Hints below
// MinTaskPollInterval (2s) are clamped up to 2s. Hints larger than 5s are
// NEVER clamped downward — callers must check whether waiting that long exceeds
// their own remaining deadline and stop rather than polling faster than asked.
func NextTaskPollDelay(pollIntervalMs *int64) time.Duration {
	if pollIntervalMs == nil {
		return DefaultTaskPollInterval
	}
	delay := DurationFromMillis(*pollIntervalMs)
	if delay < MinTaskPollInterval {
		return MinTaskPollInterval
	}
	return delay
}
