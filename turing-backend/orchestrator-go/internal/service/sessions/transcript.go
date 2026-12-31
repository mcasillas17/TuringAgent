package sessions

import (
	"strings"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	eventsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
)

const placeholderTranscriptToolName = "tool"

// projectRunTranscript folds one correlated assistant run's durable events
// (ordered by ascending session event sequence) into a deterministic,
// chronologically interleaved transcript projection (EVT-001).
//
// Every event passes through eventsvc.Decode — the single TUR-023 public
// allowlist boundary — so unallowlisted keys, legacy secrets, raw provider
// prose, and forged RunState payloads can never reach TranscriptItem.
// Lifecycle truth stays exclusively on Message.RunState (TUR-009).
func projectRunTranscript(sessionID string, message repository.Message, runEvents []repository.Event) []*turingv1.TranscriptItem {
	if message.Role != "assistant" || message.RunState == nil || message.RunID == "" {
		return nil
	}
	if sessionID == "" {
		sessionID = message.SessionID
	}

	var (
		items           []*turingv1.TranscriptItem
		openTextIdx     = -1
		toolIdxByID     = make(map[string]int)
		approvalIdxByID = make(map[string]int)
		streamedText    strings.Builder
	)

	for _, ev := range runEvents {
		if ev.SessionID != sessionID || !ev.RunID.Valid || ev.RunID.String != message.RunID {
			continue
		}
		canonical := eventsvc.CanonicalType(ev.Type)
		if canonical == "" {
			continue
		}
		safe := eventsvc.Decode(ev.Type, message.RunID, ev.PayloadJSON)
		payload := safe.Payload

		switch canonical {
		case "message.delta":
			msgID := stringField(payload, "messageId")
			if msgID == "" {
				msgID = stringField(payload, "message_id")
			}
			if msgID != "" && msgID != message.MessageID {
				continue
			}
			delta := stringField(payload, "delta")
			if delta == "" {
				continue
			}
			streamedText.WriteString(delta)
			if openTextIdx >= 0 {
				items[openTextIdx].Text += delta
				if ev.Sequence > items[openTextIdx].LastEventSequence {
					items[openTextIdx].LastEventSequence = ev.Sequence
				}
			} else {
				items = append(items, &turingv1.TranscriptItem{
					Kind:              turingv1.TranscriptItemKind_TRANSCRIPT_ITEM_KIND_TEXT,
					EventSequence:     ev.Sequence,
					LastEventSequence: ev.Sequence,
					CreatedAt:         parseTimestamp(ev.CreatedAt),
					Text:              delta,
				})
				openTextIdx = len(items) - 1
			}

		case "tool.call.started", "tool.call.completed", "tool.call.failed", "tool.call.denied":
			toolCallID := stringField(payload, "toolCallId")
			if toolCallID == "" {
				continue
			}
			toolName := stringField(payload, "toolName")
			serverName := stringField(payload, "serverName")
			toolCategory := stringField(payload, "category")
			toolStatus := mapTranscriptToolStatus(canonical)

			if idx, exists := toolIdxByID[toolCallID]; exists {
				existing := items[idx]
				if existing.ServerName == "" && serverName != "" {
					existing.ServerName = serverName
				}
				if (existing.ToolName == "" || existing.ToolName == placeholderTranscriptToolName) && toolName != "" {
					existing.ToolName = toolName
				}
				// Terminal tool statuses are final: never regress to running on
				// a stale or out-of-order started event.
				if toolStatus != turingv1.TranscriptToolStatus_TRANSCRIPT_TOOL_STATUS_RUNNING ||
					existing.ToolStatus == turingv1.TranscriptToolStatus_TRANSCRIPT_TOOL_STATUS_RUNNING {
					existing.ToolStatus = toolStatus
					if toolCategory != "" {
						existing.ToolCategory = toolCategory
					}
				}
				if ev.Sequence > existing.LastEventSequence {
					existing.LastEventSequence = ev.Sequence
				}
				continue
			}

			// Creating a new tool card seals any preceding assistant text
			// segment so post-tool text renders below the card, matching live
			// ChatScreen._applyToolCall.
			openTextIdx = -1
			if toolName == "" {
				toolName = placeholderTranscriptToolName
			}
			items = append(items, &turingv1.TranscriptItem{
				Kind:              turingv1.TranscriptItemKind_TRANSCRIPT_ITEM_KIND_TOOL_CALL,
				EventSequence:     ev.Sequence,
				LastEventSequence: ev.Sequence,
				CreatedAt:         parseTimestamp(ev.CreatedAt),
				ToolCallId:        toolCallID,
				ToolName:          toolName,
				ServerName:        serverName,
				ToolStatus:        toolStatus,
				ToolCategory:      toolCategory,
			})
			toolIdxByID[toolCallID] = len(items) - 1

		case "agent.run.step":
			openTextIdx = -1
			category := stringField(payload, "category")
			if isLocalizedRunStepCategory(category) {
				attempt, _ := int64Field(payload, "attempt")
				maxAttempts, _ := int64Field(payload, "maxAttempts")
				stateVersion, _ := int64Field(payload, "stateVersion")
				items = append(items, &turingv1.TranscriptItem{
					Kind:               turingv1.TranscriptItemKind_TRANSCRIPT_ITEM_KIND_RUN_NOTICE,
					EventSequence:      ev.Sequence,
					LastEventSequence:  ev.Sequence,
					CreatedAt:          parseTimestamp(ev.CreatedAt),
					NoticeCategory:     category,
					NoticeAttempt:      int32(attempt),
					NoticeMaxAttempts:  int32(maxAttempts),
					NoticeStateVersion: stateVersion,
				})
				continue
			}
			note := strings.TrimSpace(stringField(payload, "note"))
			items = append(items, &turingv1.TranscriptItem{
				Kind:              turingv1.TranscriptItemKind_TRANSCRIPT_ITEM_KIND_RUN_NOTICE,
				EventSequence:     ev.Sequence,
				LastEventSequence: ev.Sequence,
				CreatedAt:         parseTimestamp(ev.CreatedAt),
				NoticeNote:        note,
			})

		case "approval.requested", "approval.approved", "approval.denied", "approval.expired", "approval.consumed":
			approvalID := stringField(payload, "approvalId")
			if approvalID == "" {
				continue
			}
			toolCallID := stringField(payload, "toolCallId")
			toolName := stringField(payload, "toolName")
			approvalStatus := mapTranscriptApprovalStatus(canonical)

			if idx, exists := approvalIdxByID[approvalID]; exists {
				existing := items[idx]
				if existing.ApprovalToolCallId == "" && toolCallID != "" {
					existing.ApprovalToolCallId = toolCallID
				}
				if existing.ApprovalToolName == "" && toolName != "" {
					existing.ApprovalToolName = toolName
				}
				if transcriptApprovalRank(approvalStatus) >= transcriptApprovalRank(existing.ApprovalStatus) {
					existing.ApprovalStatus = approvalStatus
				}
				if ev.Sequence > existing.LastEventSequence {
					existing.LastEventSequence = ev.Sequence
				}
				if approvalStatus != turingv1.TranscriptApprovalStatus_TRANSCRIPT_APPROVAL_STATUS_PENDING {
					openTextIdx = -1
				}
				continue
			}

			if approvalStatus != turingv1.TranscriptApprovalStatus_TRANSCRIPT_APPROVAL_STATUS_PENDING {
				openTextIdx = -1
			}
			items = append(items, &turingv1.TranscriptItem{
				Kind:               turingv1.TranscriptItemKind_TRANSCRIPT_ITEM_KIND_APPROVAL,
				EventSequence:      ev.Sequence,
				LastEventSequence:  ev.Sequence,
				CreatedAt:          parseTimestamp(ev.CreatedAt),
				ApprovalId:         approvalID,
				ApprovalToolCallId: toolCallID,
				ApprovalToolName:   toolName,
				ApprovalStatus:     approvalStatus,
			})
			approvalIdxByID[approvalID] = len(items) - 1
		}
	}

	streamed := streamedText.String()
	if message.Content != "" && len(message.Content) > len(streamed) && strings.HasPrefix(message.Content, streamed) {
		suffix := message.Content[len(streamed):]
		if len(items) == 0 {
			return nil
		}
		if openTextIdx >= 0 {
			items[openTextIdx].Text += suffix
		} else {
			anchorSeq := message.EventSequence
			if last := items[len(items)-1].LastEventSequence; last > anchorSeq {
				anchorSeq = last
			}
			items = append(items, &turingv1.TranscriptItem{
				Kind:              turingv1.TranscriptItemKind_TRANSCRIPT_ITEM_KIND_TEXT,
				EventSequence:     anchorSeq,
				LastEventSequence: anchorSeq,
				CreatedAt:         parseTimestamp(message.CreatedAt),
				Text:              suffix,
			})
		}
	}

	// Plain single-segment completed turn with no tool calls, notices, or
	// approvals: Message.content already carries the exact text, so avoid
	// duplicating it on the wire. Partial output on unfinished/failed/cancelled
	// turns has empty Message.content and always retains its TEXT items.
	if len(items) == 1 &&
		items[0].Kind == turingv1.TranscriptItemKind_TRANSCRIPT_ITEM_KIND_TEXT &&
		message.Content != "" &&
		items[0].Text == message.Content {
		return nil
	}

	return items
}

func mapTranscriptToolStatus(canonicalType string) turingv1.TranscriptToolStatus {
	switch canonicalType {
	case "tool.call.started":
		return turingv1.TranscriptToolStatus_TRANSCRIPT_TOOL_STATUS_RUNNING
	case "tool.call.completed":
		return turingv1.TranscriptToolStatus_TRANSCRIPT_TOOL_STATUS_COMPLETED
	case "tool.call.failed":
		return turingv1.TranscriptToolStatus_TRANSCRIPT_TOOL_STATUS_FAILED
	case "tool.call.denied":
		return turingv1.TranscriptToolStatus_TRANSCRIPT_TOOL_STATUS_DENIED
	default:
		return turingv1.TranscriptToolStatus_TRANSCRIPT_TOOL_STATUS_UNSPECIFIED
	}
}

func mapTranscriptApprovalStatus(canonicalType string) turingv1.TranscriptApprovalStatus {
	switch canonicalType {
	case "approval.requested":
		return turingv1.TranscriptApprovalStatus_TRANSCRIPT_APPROVAL_STATUS_PENDING
	case "approval.approved":
		return turingv1.TranscriptApprovalStatus_TRANSCRIPT_APPROVAL_STATUS_APPROVED
	case "approval.denied":
		return turingv1.TranscriptApprovalStatus_TRANSCRIPT_APPROVAL_STATUS_DENIED
	case "approval.expired":
		return turingv1.TranscriptApprovalStatus_TRANSCRIPT_APPROVAL_STATUS_EXPIRED
	case "approval.consumed":
		return turingv1.TranscriptApprovalStatus_TRANSCRIPT_APPROVAL_STATUS_CONSUMED
	default:
		return turingv1.TranscriptApprovalStatus_TRANSCRIPT_APPROVAL_STATUS_UNSPECIFIED
	}
}

func transcriptApprovalRank(status turingv1.TranscriptApprovalStatus) int {
	switch status {
	case turingv1.TranscriptApprovalStatus_TRANSCRIPT_APPROVAL_STATUS_PENDING:
		return 1
	case turingv1.TranscriptApprovalStatus_TRANSCRIPT_APPROVAL_STATUS_APPROVED:
		return 2
	case turingv1.TranscriptApprovalStatus_TRANSCRIPT_APPROVAL_STATUS_CONSUMED,
		turingv1.TranscriptApprovalStatus_TRANSCRIPT_APPROVAL_STATUS_DENIED,
		turingv1.TranscriptApprovalStatus_TRANSCRIPT_APPROVAL_STATUS_EXPIRED:
		return 3
	default:
		return 0
	}
}

func isLocalizedRunStepCategory(category string) bool {
	switch category {
	case "dispatch_retry", "recovery_retry", "recovery_exhausted":
		return true
	default:
		return false
	}
}

func stringField(payload map[string]any, key string) string {
	value, _ := payload[key].(string)
	return value
}

func int64Field(payload map[string]any, key string) (int64, bool) {
	switch value := payload[key].(type) {
	case int64:
		return value, true
	case int:
		return int64(value), true
	case int32:
		return int64(value), true
	case float64:
		return int64(value), true
	default:
		return 0, false
	}
}
