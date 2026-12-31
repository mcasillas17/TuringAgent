package events

import (
	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/eventtype"
)

// eventTypes is the one place a durable event type name is paired with the
// public enum value a client is told. Canonical name folding lives in
// internal/eventtype so both the public read boundary and the repository's
// bounded legacy scrub agree on every spelling.
var eventTypes = map[string]turingv1.TuringEventType{
	"message.started":           turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_STARTED,
	"message.delta":             turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_DELTA,
	"message.completed":         turingv1.TuringEventType_TURING_EVENT_TYPE_MESSAGE_COMPLETED,
	"agent.run.queued":          turingv1.TuringEventType_TURING_EVENT_TYPE_AGENT_RUN_QUEUED,
	"agent.run.started":         turingv1.TuringEventType_TURING_EVENT_TYPE_AGENT_RUN_STARTED,
	"agent.run.step":            turingv1.TuringEventType_TURING_EVENT_TYPE_AGENT_RUN_STEP,
	"agent.run.completed":       turingv1.TuringEventType_TURING_EVENT_TYPE_AGENT_RUN_COMPLETED,
	"agent.run.failed":          turingv1.TuringEventType_TURING_EVENT_TYPE_AGENT_RUN_FAILED,
	"agent.run.cancelled":       turingv1.TuringEventType_TURING_EVENT_TYPE_AGENT_RUN_CANCELLED,
	"agent.run.state_changed":   turingv1.TuringEventType_TURING_EVENT_TYPE_AGENT_RUN_STATE_CHANGED,
	"tool.call.started":         turingv1.TuringEventType_TURING_EVENT_TYPE_TOOL_CALL_STARTED,
	"tool.call.completed":       turingv1.TuringEventType_TURING_EVENT_TYPE_TOOL_CALL_COMPLETED,
	"tool.call.failed":          turingv1.TuringEventType_TURING_EVENT_TYPE_TOOL_CALL_FAILED,
	"tool.call.denied":          turingv1.TuringEventType_TURING_EVENT_TYPE_TOOL_CALL_DENIED,
	"approval.requested":        turingv1.TuringEventType_TURING_EVENT_TYPE_APPROVAL_REQUESTED,
	"approval.approved":         turingv1.TuringEventType_TURING_EVENT_TYPE_APPROVAL_APPROVED,
	"approval.denied":           turingv1.TuringEventType_TURING_EVENT_TYPE_APPROVAL_DENIED,
	"approval.expired":          turingv1.TuringEventType_TURING_EVENT_TYPE_APPROVAL_EXPIRED,
	"approval.consumed":         turingv1.TuringEventType_TURING_EVENT_TYPE_APPROVAL_CONSUMED,
	"error":                     turingv1.TuringEventType_TURING_EVENT_TYPE_ERROR,
	"system":                    turingv1.TuringEventType_TURING_EVENT_TYPE_SYSTEM,
	"session.updated":           turingv1.TuringEventType_TURING_EVENT_TYPE_SESSION_UPDATED,
	"session.deleted":           turingv1.TuringEventType_TURING_EVENT_TYPE_SESSION_DELETED,
	"delegation.started":        turingv1.TuringEventType_TURING_EVENT_TYPE_DELEGATION_STARTED,
	"delegation.updated":        turingv1.TuringEventType_TURING_EVENT_TYPE_DELEGATION_UPDATED,
	"delegation.finished":       turingv1.TuringEventType_TURING_EVENT_TYPE_DELEGATION_FINISHED,
	"mcp.operation.started":     turingv1.TuringEventType_TURING_EVENT_TYPE_MCP_OPERATION_STARTED,
	"mcp.operation.updated":     turingv1.TuringEventType_TURING_EVENT_TYPE_MCP_OPERATION_UPDATED,
	"mcp.operation.finished":    turingv1.TuringEventType_TURING_EVENT_TYPE_MCP_OPERATION_FINISHED,
	"mcp.elicitation.requested": turingv1.TuringEventType_TURING_EVENT_TYPE_MCP_ELICITATION_REQUESTED,
	"mcp.elicitation.resolved":  turingv1.TuringEventType_TURING_EVENT_TYPE_MCP_ELICITATION_RESOLVED,
	// Never persisted: the bus mints it for the global updates stream only.
	AttentionChangedType: turingv1.TuringEventType_TURING_EVENT_TYPE_ATTENTION_CHANGED,
}

// CanonicalType resolves one stored type onto the durable name this build
// reasons about, or reports "" for a name it has never heard of.
//
// Absence is deliberate: an unrecognized type must not resolve to a plausible
// neighbour, because every allowlist decision downstream keys off this answer.
func CanonicalType(value string) string {
	return eventtype.Canonical(value)
}

// MapEventType is the public type both services publish. An unrecognized name
// yields the unspecified value, which is what a client renders as "an event
// this build cannot name" rather than as some other event.
func MapEventType(value string) turingv1.TuringEventType {
	return eventTypes[CanonicalType(value)]
}
