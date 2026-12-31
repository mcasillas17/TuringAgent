package inboundmcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"unicode/utf8"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
)

const (
	toolMemorySearch  = "turing.memory.search"
	toolMemoryRead    = "turing.memory.read"
	toolMemoryPropose = "turing.memory.propose"
	toolTasksSubmit   = "turing.tasks.submit"
	toolTasksStatus   = "turing.tasks.status"

	maxToolResponseBytes            = 16 * 1024
	maxTaskStatusOutputPreviewBytes = 4096

	maxMemoryQueryBytes   = 512
	defaultMemoryLimit    = 5
	maxMemoryLimit        = 10
	maxBeliefIDBytes      = 128
	maxProposeTitleRunes  = 200
	maxProposeBodyBytes   = 16384
	maxSessionIDBytes     = 256
	maxTaskPromptBytes    = 32768
	maxIdempotencyBytes   = 128
	maxRunIDBytes         = 128
	schemaMaxBytesKeyword = "x-turing-maxBytes"
)

type inboundToolDef struct {
	name        string
	scope       string
	description string
	inputSchema map[string]any
}

var inboundTools = []inboundToolDef{
	{
		name:        toolMemorySearch,
		scope:       repository.InboundMCPScopeMemoryRead,
		description: "Search accepted Turing memory beliefs permitted for MCP export (agent_shareable by default, or explicitly overridden for this client). Never exposes inbox proposals, withdrawn notes, persona.md, or profile.md.",
		inputSchema: map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"query"},
			"properties": map[string]any{
				"query": map[string]any{
					"type":                "string",
					"minLength":           1,
					schemaMaxBytesKeyword: maxMemoryQueryBytes,
					"description":         "Search query over accepted memory beliefs (1..512 UTF-8 bytes).",
				},
				"limit": map[string]any{
					"type":        "integer",
					"minimum":     1,
					"maximum":     maxMemoryLimit,
					"default":     defaultMemoryLimit,
					"description": "Maximum number of matching beliefs to return (1..10, default 5).",
				},
			},
		},
	},
	{
		name:        toolMemoryRead,
		scope:       repository.InboundMCPScopeMemoryRead,
		description: "Read one accepted Turing memory belief permitted for MCP export (agent_shareable by default, or explicitly overridden for this client) by its stable belief_id.",
		inputSchema: map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"belief_id"},
			"properties": map[string]any{
				"belief_id": map[string]any{
					"type":                "string",
					"minLength":           1,
					schemaMaxBytesKeyword: maxBeliefIDBytes,
					"description":         "Stable belief identifier returned by turing.memory.search (1..128 UTF-8 bytes).",
				},
			},
		},
	},
	{
		name:        toolMemoryPropose,
		scope:       repository.InboundMCPScopeMemoryPropose,
		description: "Propose a memory note into Turing's review inbox. Never writes directly to active beliefs, persona.md, or profile.md.",
		inputSchema: map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"title", "body"},
			"properties": map[string]any{
				"title": map[string]any{
					"type":        "string",
					"minLength":   1,
					"maxLength":   maxProposeTitleRunes,
					"description": "Short human-readable title for the proposal (1..200 characters).",
				},
				"body": map[string]any{
					"type":                "string",
					"minLength":           1,
					schemaMaxBytesKeyword: maxProposeBodyBytes,
					"description":         "Proposed memory text (1..16384 UTF-8 bytes).",
				},
				"kind": map[string]any{
					"type":        "string",
					"enum":        []string{string(memoryfiles.KindBelief), string(memoryfiles.KindProfileEdit)},
					"default":     string(memoryfiles.KindBelief),
					"description": "Proposal kind: belief or profile_edit (default belief).",
				},
				"session_id": map[string]any{
					"type":                "string",
					"minLength":           1,
					schemaMaxBytesKeyword: maxSessionIDBytes,
					"description":         "Optional explicitly permitted chat session ID to anchor evidence to.",
				},
			},
		},
	},
	{
		name:        toolTasksSubmit,
		scope:       repository.InboundMCPScopeTasksSubmit,
		description: "Submit a local Turing task prompt into an explicitly permitted chat session. All tool calls remain subject to Turing's native approval policy.",
		inputSchema: map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"session_id", "prompt"},
			"properties": map[string]any{
				"session_id": map[string]any{
					"type":                "string",
					"minLength":           1,
					schemaMaxBytesKeyword: maxSessionIDBytes,
					"description":         "Explicitly permitted chat session ID.",
				},
				"prompt": map[string]any{
					"type":                "string",
					"minLength":           1,
					schemaMaxBytesKeyword: maxTaskPromptBytes,
					"description":         "Prompt text to enqueue on the local assistant (1..32768 UTF-8 bytes).",
				},
				"idempotency_key": map[string]any{
					"type":                "string",
					"minLength":           1,
					schemaMaxBytesKeyword: maxIdempotencyBytes,
					"description":         "Optional idempotency key (1..128 UTF-8 bytes).",
				},
			},
		},
	},
	{
		name:        toolTasksStatus,
		scope:       repository.InboundMCPScopeTasksRead,
		description: "Read bounded status and pending approval count for a Turing run in a permitted session.",
		inputSchema: map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"run_id"},
			"properties": map[string]any{
				"run_id": map[string]any{
					"type":                "string",
					"minLength":           1,
					schemaMaxBytesKeyword: maxRunIDBytes,
					"description":         "Run identifier returned by turing.tasks.submit (1..128 UTF-8 bytes).",
				},
			},
		},
	},
}

func lookupInboundTool(name string) (inboundToolDef, bool) {
	for _, tool := range inboundTools {
		if tool.name == name {
			return tool, true
		}
	}
	return inboundToolDef{}, false
}

func (s *Server) handleToolsList(client repository.InboundMCPClient, params map[string]json.RawMessage) (map[string]any, *rpcError) {
	for key := range params {
		if key != "_meta" && key != "cursor" {
			return nil, &rpcError{Code: rpcErrInvalidParams, Message: "unexpected parameter for tools/list"}
		}
	}
	tools := make([]map[string]any, 0, len(inboundTools))
	for _, tool := range inboundTools {
		if !client.HasScope(tool.scope) {
			continue
		}
		tools = append(tools, map[string]any{
			"name":        tool.name,
			"description": tool.description,
			"inputSchema": tool.inputSchema,
		})
	}
	return map[string]any{"tools": tools}, nil
}

func (s *Server) handleToolsCall(
	ctx context.Context,
	client repository.InboundMCPClient,
	protocolVersion string,
	params map[string]json.RawMessage,
) (map[string]any, *rpcError) {
	for key := range params {
		if key != "name" && key != "arguments" && key != "_meta" {
			s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.called", "tools/call", map[string]any{
				"clientId":        client.ClientID,
				"toolName":        "tools/call",
				"status":          "invalid_params",
				"reason":          "unexpected_parameter",
				"protocolVersion": protocolVersion,
			})
			return nil, &rpcError{Code: rpcErrInvalidParams, Message: "unexpected parameter for tools/call"}
		}
	}
	rawName, ok := params["name"]
	if !ok {
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.called", "tools/call", map[string]any{
			"clientId":        client.ClientID,
			"toolName":        "tools/call",
			"status":          "invalid_params",
			"reason":          "missing_tool_name",
			"protocolVersion": protocolVersion,
		})
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: "tool name is required"}
	}
	var toolName string
	if err := json.Unmarshal(rawName, &toolName); err != nil || strings.TrimSpace(toolName) == "" {
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.called", "tools/call", map[string]any{
			"clientId":        client.ClientID,
			"toolName":        "tools/call",
			"status":          "invalid_params",
			"reason":          "invalid_tool_name",
			"protocolVersion": protocolVersion,
		})
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: "tool name must be a non-empty string"}
	}

	tool, known := lookupInboundTool(toolName)
	if !known {
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.denied", sanitizeAuditString(toolName, 128), map[string]any{
			"clientId":        client.ClientID,
			"toolName":        sanitizeAuditString(toolName, 128),
			"status":          "denied",
			"reason":          "unknown_tool",
			"protocolVersion": protocolVersion,
		})
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: "unknown tool"}
	}
	if !client.HasScope(tool.scope) {
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.denied", tool.name, map[string]any{
			"clientId":        client.ClientID,
			"toolName":        tool.name,
			"requiredScope":   tool.scope,
			"status":          "denied",
			"reason":          "missing_scope",
			"protocolVersion": protocolVersion,
		})
		return nil, &rpcError{Code: rpcErrForbidden, Message: "client lacks required scope for tool"}
	}

	args := map[string]json.RawMessage{}
	if rawArgs, hasArgs := params["arguments"]; hasArgs {
		trimmed := bytes.TrimSpace(rawArgs)
		if len(trimmed) == 0 || trimmed[0] != '{' {
			s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.called", tool.name, map[string]any{
				"clientId":        client.ClientID,
				"toolName":        tool.name,
				"status":          "invalid_params",
				"reason":          "invalid_arguments_object",
				"protocolVersion": protocolVersion,
			})
			return nil, &rpcError{Code: rpcErrInvalidParams, Message: "arguments must be a JSON object"}
		}
		if err := json.Unmarshal(trimmed, &args); err != nil {
			s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.called", tool.name, map[string]any{
				"clientId":        client.ClientID,
				"toolName":        tool.name,
				"status":          "invalid_params",
				"reason":          "invalid_arguments_object",
				"protocolVersion": protocolVersion,
			})
			return nil, &rpcError{Code: rpcErrInvalidParams, Message: "arguments must be a JSON object"}
		}
	}

	var result map[string]any
	var callErr *rpcError
	correlationID := ""
	extraAudit := map[string]any{}
	switch tool.name {
	case toolMemorySearch:
		result, callErr = s.callMemorySearch(ctx, client, args)
	case toolMemoryRead:
		result, callErr = s.callMemoryRead(ctx, client, args)
	case toolMemoryPropose:
		result, callErr = s.callMemoryPropose(ctx, client, args)
	case toolTasksSubmit:
		var runID, sessionID string
		result, callErr, runID, sessionID = s.callTasksSubmit(ctx, client, args)
		if runID != "" {
			correlationID = runID
			extraAudit["runId"] = runID
		}
		if sessionID != "" {
			extraAudit["sessionId"] = sessionID
		}
	case toolTasksStatus:
		result, callErr = s.callTasksStatus(ctx, client, args)
	default:
		callErr = &rpcError{Code: rpcErrInvalidParams, Message: "unknown tool"}
	}

	statusLabel := "ok"
	if callErr != nil {
		statusLabel = "invalid_params"
	} else if isErr, _ := result["isError"].(bool); isErr {
		statusLabel = "tool_error"
	}
	auditPayload := map[string]any{
		"clientId":        client.ClientID,
		"toolName":        tool.name,
		"status":          statusLabel,
		"protocolVersion": protocolVersion,
	}
	for k, v := range extraAudit {
		auditPayload[k] = v
	}
	s.record(ctx, correlationID, "mcp", client.ClientID, "inbound_mcp.tool.called", tool.name, auditPayload)
	return result, callErr
}

func (s *Server) callMemorySearch(ctx context.Context, client repository.InboundMCPClient, args map[string]json.RawMessage) (map[string]any, *rpcError) {
	if err := rejectUnknownKeys(args, "query", "limit"); err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
	}
	query, err := parseRequiredStringArg(args, "query", maxMemoryQueryBytes)
	if err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
	}
	limit := defaultMemoryLimit
	if rawLimit, ok := args["limit"]; ok {
		parsed, parseErr := parseStrictIntArg("limit", rawLimit, 1, maxMemoryLimit)
		if parseErr != nil {
			return nil, &rpcError{Code: rpcErrInvalidParams, Message: parseErr.Error()}
		}
		limit = parsed
	}

	if msg, unavailable := s.checkMemoryBeliefReadAvailable(ctx); unavailable {
		return toolErrorResult(msg), nil
	}
	if _, err := s.repo.RefreshMemoryIndex(ctx); err != nil {
		return toolErrorResult("memory index is currently unavailable"), nil
	}
	scope := repository.MemorySearchScope{
		DestinationKind: backendegress.DestinationMCPExport,
		Destination:     client.ClientID,
	}
	hits, err := s.repo.SearchMemoryNotesScoped(ctx, query, limit, scope)
	if err != nil {
		return toolErrorResult("memory search failed"), nil
	}

	notes := make([]repository.MemoryNote, len(hits))
	overriddenIDs := make(map[string]bool)
	for i, hit := range hits {
		notes[i] = hit.Note
		if hit.OverrideUsed {
			overriddenIDs[hit.Note.NoteID] = true
		}
	}

	results, truncated, summaryText := buildBoundedSearchResults(notes, maxToolResponseBytes)
	// Audit only overridden beliefs that actually survived the 16 KiB response
	// bound, and fail closed if recording any audit row fails.
	for _, item := range results {
		if id, _ := item["belief_id"].(string); overriddenIDs[id] {
			if err := s.recordSensitivityOverrideUsed(ctx, client.ClientID, id, toolMemorySearch); err != nil {
				return toolErrorResult("memory sensitivity override auditing is unavailable"), nil
			}
		}
	}
	return toolSuccessResult(summaryText, map[string]any{
		"results":   results,
		"truncated": truncated,
	}), nil
}

func (s *Server) callMemoryRead(ctx context.Context, client repository.InboundMCPClient, args map[string]json.RawMessage) (map[string]any, *rpcError) {
	if err := rejectUnknownKeys(args, "belief_id"); err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
	}
	beliefID, err := parseRequiredStringArg(args, "belief_id", maxBeliefIDBytes)
	if err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
	}

	if msg, unavailable := s.checkMemoryBeliefReadAvailable(ctx); unavailable {
		return toolErrorResult(msg), nil
	}
	scope := repository.MemorySearchScope{
		DestinationKind: backendegress.DestinationMCPExport,
		Destination:     client.ClientID,
	}
	doc, overrideUsed, err := s.repo.ReadMemoryBeliefScoped(ctx, beliefID, scope)
	if err != nil {
		if !errors.Is(err, repository.ErrMemoryNoteNotFound) &&
			!errors.Is(err, repository.ErrMemoryNoteWithdrawn) &&
			!errors.Is(err, repository.ErrMemorySensitivityBlocked) {
			log.Printf("inboundmcp: read memory belief failed unexpectedly: %v", err)
		}
		return toolErrorResult("belief not found"), nil
	}
	if overrideUsed {
		if err := s.recordSensitivityOverrideUsed(ctx, client.ClientID, doc.NoteID, toolMemoryRead); err != nil {
			return toolErrorResult("memory sensitivity override auditing is unavailable"), nil
		}
	}

	content, truncated, summaryText := buildBoundedReadResult(doc.NoteID, doc.Title, doc.Content, maxToolResponseBytes)
	return toolSuccessResult(summaryText, map[string]any{
		"belief_id": doc.NoteID,
		"title":     doc.Title,
		"content":   content,
		"truncated": truncated,
	}), nil
}

func (s *Server) callMemoryPropose(ctx context.Context, client repository.InboundMCPClient, args map[string]json.RawMessage) (map[string]any, *rpcError) {
	if err := rejectUnknownKeys(args, "title", "body", "kind", "session_id"); err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
	}
	title, err := parseRequiredRuneStringArg(args, "title", maxProposeTitleRunes)
	if err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
	}
	body, err := parseRequiredStringArg(args, "body", maxProposeBodyBytes)
	if err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
	}
	kind := string(memoryfiles.KindBelief)
	if rawKind, ok := args["kind"]; ok {
		var parsed string
		if err := json.Unmarshal(rawKind, &parsed); err != nil {
			return nil, &rpcError{Code: rpcErrInvalidParams, Message: "kind must be a string"}
		}
		if parsed != string(memoryfiles.KindBelief) && parsed != string(memoryfiles.KindProfileEdit) {
			return nil, &rpcError{Code: rpcErrInvalidParams, Message: "kind must be belief or profile_edit"}
		}
		kind = parsed
	}

	var sessionID string
	if _, hasSession := args["session_id"]; hasSession {
		parsed, parseErr := parseRequiredStringArg(args, "session_id", maxSessionIDBytes)
		if parseErr != nil {
			return nil, &rpcError{Code: rpcErrInvalidParams, Message: parseErr.Error()}
		}
		sessionID = parsed
	}

	if msg, unavailable := s.checkMemoryProposeAvailable(ctx, kind); unavailable {
		return toolErrorResult(msg), nil
	}

	if sessionID != "" {
		if !client.AllowsSession(sessionID) {
			return toolErrorResult("session is not permitted for this client"), nil
		}
		state, err := s.repo.SessionWithdrawalState(ctx, sessionID)
		if err != nil || !state.Active || state.Kind != "chat" {
			return toolErrorResult("session is not an active chat session"), nil
		}
		candidate, err := s.repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
			SessionID:          sessionID,
			Kind:               kind,
			Title:              title,
			Body:               body,
			ExternalClientID:   client.ClientID,
			ExternalClientName: client.Name,
		})
		if err != nil {
			return toolErrorResult("failed to create memory proposal"), nil
		}
		structured := map[string]any{
			"candidate_id": candidate.CandidateID,
			"title":        title,
			"status":       "pending_review",
			"provenance":   "external_mcp",
		}
		return toolSuccessResult(marshalCompactJSON(structured), structured), nil
	}

	note, err := s.vault.CreateExternalInboxNote(ctx, memoryfiles.CreateExternalInboxNoteRequest{
		ClientID:   client.ClientID,
		ClientName: client.Name,
		Kind:       memoryfiles.NoteKind(kind),
		Title:      title,
		Body:       body,
	})
	if err != nil {
		return toolErrorResult("failed to create memory proposal"), nil
	}
	structured := map[string]any{
		"note_id":    note.NoteID,
		"title":      note.Title,
		"status":     "pending_review",
		"provenance": "external_mcp",
	}
	return toolSuccessResult(marshalCompactJSON(structured), structured), nil
}

func (s *Server) callTasksSubmit(ctx context.Context, client repository.InboundMCPClient, args map[string]json.RawMessage) (map[string]any, *rpcError, string, string) {
	if err := rejectUnknownKeys(args, "session_id", "prompt", "idempotency_key"); err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}, "", ""
	}
	sessionID, err := parseRequiredStringArg(args, "session_id", maxSessionIDBytes)
	if err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}, "", ""
	}
	prompt, err := parseRequiredStringArg(args, "prompt", maxTaskPromptBytes)
	if err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}, "", ""
	}
	var namespacedIdempotencyKey string
	if _, hasKey := args["idempotency_key"]; hasKey {
		parsed, parseErr := parseRequiredStringArg(args, "idempotency_key", maxIdempotencyBytes)
		if parseErr != nil {
			return nil, &rpcError{Code: rpcErrInvalidParams, Message: parseErr.Error()}, "", ""
		}
		namespacedIdempotencyKey = "mcp:" + client.ClientID + ":" + parsed
	}

	if !client.AllowsSession(sessionID) {
		return toolErrorResult("session is not permitted for this client"), nil, "", ""
	}
	state, err := s.repo.SessionWithdrawalState(ctx, sessionID)
	if err != nil || !state.Active || state.Kind != "chat" {
		return toolErrorResult("session is not an active chat session"), nil, "", sessionID
	}
	_, routed, err := s.repo.GetSessionAgent(ctx, sessionID)
	if err != nil {
		return toolErrorResult("could not verify session routing"), nil, "", sessionID
	}
	if routed {
		return toolErrorResult("external MCP clients cannot submit tasks to sessions routed to remote agents"), nil, "", sessionID
	}

	executionModel := s.localModel
	var validateRouting func(context.Context, repository.RoutingRequirements) error
	if s.dispatcher != nil {
		if routedModel := strings.TrimSpace(s.dispatcher.RoutableDefaultModel(backendegress.LocalProvider, s.localModel)); routedModel != "" {
			executionModel = routedModel
		}
		validateRouting = s.dispatcher.ValidateRouting
	}

	// External MCP task submissions must never read local_only/private profile,
	// beliefs, or cross-session recall that could be echoed back through
	// turing.tasks.status output_preview (MEM-017). Clients read explicitly
	// shared beliefs via turing.memory.search / turing.memory.read instead.
	memoryOff := false
	enqueued, err := s.repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID:      sessionID,
		Content:        prompt,
		ContentType:    "text",
		AgentID:        "general_assistant",
		ModelProvider:  backendegress.LocalProvider,
		Model:          s.localModel,
		ExecutionModel: executionModel,
		IdempotencyKey: namespacedIdempotencyKey,
		MemoryControl: &repository.MemoryControl{
			ProfileEnabled: &memoryOff,
			BeliefEnabled:  &memoryOff,
			RecallEnabled:  &memoryOff,
		},
		ValidateRouting: validateRouting,
	})
	if err != nil {
		if errors.Is(err, repository.ErrIdempotencyConflict) {
			return toolErrorResult("idempotency_key was already used with a different request"), nil, "", sessionID
		}
		return toolErrorResult("could not enqueue task"), nil, "", sessionID
	}

	if !enqueued.Replayed && s.bus != nil {
		if enqueued.SessionUpdatedEvent.Type != "" {
			s.bus.Publish(events.FromRepositoryEvent(enqueued.SessionUpdatedEvent))
		}
		if enqueued.QueuedEvent.Type != "" {
			s.bus.Publish(events.FromRepositoryEvent(enqueued.QueuedEvent))
		}
		for _, routingEvent := range enqueued.RoutingEvents {
			s.bus.Publish(events.FromRepositoryEvent(routingEvent))
		}
	}

	if s.dispatcher != nil {
		if dispatchErr := s.dispatcher.DispatchPending(context.WithoutCancel(ctx)); dispatchErr != nil {
			log.Printf("dispatch pending task %s: %v", enqueued.RunID, dispatchErr)
		}
	}

	structured := map[string]any{
		"run_id":     enqueued.RunID,
		"session_id": enqueued.SessionID,
		"status":     "queued",
		"replayed":   enqueued.Replayed,
	}
	return toolSuccessResult(marshalCompactJSON(structured), structured), nil, enqueued.RunID, enqueued.SessionID
}

func (s *Server) callTasksStatus(ctx context.Context, client repository.InboundMCPClient, args map[string]json.RawMessage) (map[string]any, *rpcError) {
	if err := rejectUnknownKeys(args, "run_id"); err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
	}
	runID, err := parseRequiredStringArg(args, "run_id", maxRunIDBytes)
	if err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
	}

	run, err := s.repo.GetRun(ctx, runID)
	if err != nil || !client.AllowsSession(run.SessionID) {
		return toolErrorResult("run not found"), nil
	}
	pendingApprovals, err := s.repo.CountPendingApprovalsForRun(ctx, runID)
	if err != nil {
		return toolErrorResult("could not read pending approvals"), nil
	}
	preview, truncated := truncateUTF8Bytes(run.AssistantContent, maxTaskStatusOutputPreviewBytes)
	structured := map[string]any{
		"run_id":                 run.RunID,
		"session_id":             run.SessionID,
		"status":                 run.Status,
		"outcome_reason":         run.OutcomeReason,
		"error_code":             run.CancellationReason,
		"has_output":             run.HasDisplayableContent(),
		"output_preview":         preview,
		"truncated":              truncated,
		"pending_approval_count": pendingApprovals,
	}
	return toolSuccessResult(marshalCompactJSON(structured), structured), nil
}

func (s *Server) checkMemoryBeliefReadAvailable(ctx context.Context) (string, bool) {
	if s.vault == nil {
		return "memory is disabled", true
	}
	tierSettings, err := s.repo.MemorySettings(ctx)
	if err != nil {
		return "memory is currently unavailable", true
	}
	if !tierSettings.Enabled {
		return "memory is disabled", true
	}
	if !tierSettings.BeliefActive() {
		return "the belief memory tier is disabled", true
	}
	return "", false
}

func (s *Server) checkMemoryProposeAvailable(ctx context.Context, kind string) (string, bool) {
	if s.vault == nil {
		return "memory is disabled", true
	}
	tierSettings, err := s.repo.MemorySettings(ctx)
	if err != nil {
		return "memory is currently unavailable", true
	}
	if !tierSettings.Enabled {
		return "memory is disabled", true
	}
	if kind == string(memoryfiles.KindBelief) && !tierSettings.BeliefActive() {
		return "the belief memory tier is disabled", true
	}
	if kind == string(memoryfiles.KindProfileEdit) && !tierSettings.ProfileActive() {
		return "the profile memory tier is disabled", true
	}
	return "", false
}

func (s *Server) recordSensitivityOverrideUsed(ctx context.Context, clientID, noteID, toolName string) error {
	if s.audit == nil {
		return errors.New("memory sensitivity override auditing is not configured")
	}
	return s.audit.Record(ctx, "", "mcp", clientID, "memory.sensitivity.override_used", noteID, map[string]any{
		"targetKind":      repository.MemorySensitivityTargetNote,
		"destinationKind": backendegress.DestinationMCPExport,
		"destination":     clientID,
		"tool":            toolName,
	})
}

func buildBoundedSearchResults(notes []repository.MemoryNote, maxBytes int) ([]map[string]any, bool, string) {
	results := make([]map[string]any, 0, len(notes))
	truncated := false
	for i, note := range notes {
		candidate := map[string]any{
			"belief_id": note.NoteID,
			"content":   note.Content,
		}
		trial := append(append([]map[string]any(nil), results...), candidate)
		encoded := marshalCompactJSON(map[string]any{
			"results":   trial,
			"truncated": truncated || i < len(notes)-1,
		})
		if len(encoded) <= maxBytes {
			results = trial
			continue
		}

		// Fit as much of this belief's content as stays strictly within maxBytes.
		truncated = true
		emptyCandidate := map[string]any{
			"belief_id": note.NoteID,
			"content":   "",
		}
		overhead := len(marshalCompactJSON(map[string]any{
			"results":   append(append([]map[string]any(nil), results...), emptyCandidate),
			"truncated": true,
		}))
		if overhead < maxBytes {
			budget := maxBytes - overhead
			lo, hi := 0, min(len(note.Content), budget)
			best := ""
			for lo <= hi {
				mid := lo + (hi-lo)/2
				prefix, _ := truncateUTF8Bytes(note.Content, mid)
				probe := map[string]any{
					"belief_id": note.NoteID,
					"content":   prefix,
				}
				probeJSON := marshalCompactJSON(map[string]any{
					"results":   append(append([]map[string]any(nil), results...), probe),
					"truncated": true,
				})
				if len(probeJSON) <= maxBytes {
					best = prefix
					lo = mid + 1
				} else {
					hi = mid - 1
				}
			}
			if best != "" {
				results = append(results, map[string]any{
					"belief_id": note.NoteID,
					"content":   best,
				})
			}
		}
		break
	}
	summaryText := marshalCompactJSON(map[string]any{
		"results":   results,
		"truncated": truncated,
	})
	return results, truncated, summaryText
}

func buildBoundedReadResult(beliefID, title, content string, maxBytes int) (string, bool, string) {
	full := marshalCompactJSON(map[string]any{
		"belief_id": beliefID,
		"title":     title,
		"content":   content,
		"truncated": false,
	})
	if len(full) <= maxBytes {
		return content, false, full
	}
	lo, hi := 0, min(len(content), maxBytes)
	best := ""
	for lo <= hi {
		mid := lo + (hi-lo)/2
		prefix, _ := truncateUTF8Bytes(content, mid)
		probe := marshalCompactJSON(map[string]any{
			"belief_id": beliefID,
			"title":     title,
			"content":   prefix,
			"truncated": true,
		})
		if len(probe) <= maxBytes {
			best = prefix
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	summary := marshalCompactJSON(map[string]any{
		"belief_id": beliefID,
		"title":     title,
		"content":   best,
		"truncated": true,
	})
	return best, true, summary
}

func toolSuccessResult(text string, structured map[string]any) map[string]any {
	return map[string]any{
		"content":           []map[string]any{{"type": "text", "text": text}},
		"structuredContent": structured,
		"isError":           false,
	}
}

func toolErrorResult(message string) map[string]any {
	return map[string]any{
		"content": []map[string]any{{"type": "text", "text": message}},
		"isError": true,
	}
}

func marshalCompactJSON(v any) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "{}"
	}
	return strings.TrimSuffix(buf.String(), "\n")
}

func rejectUnknownKeys(args map[string]json.RawMessage, allowed ...string) error {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, key := range allowed {
		allowedSet[key] = struct{}{}
	}
	for key := range args {
		if _, ok := allowedSet[key]; !ok {
			return fmt.Errorf("unexpected argument %q", key)
		}
	}
	return nil
}

func parseRequiredStringArg(args map[string]json.RawMessage, name string, maxBytes int) (string, error) {
	raw, ok := args[name]
	if !ok {
		return "", fmt.Errorf("%s is required", name)
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", fmt.Errorf("%s must be a string", name)
	}
	if !utf8.ValidString(value) || strings.TrimSpace(value) == "" {
		return "", fmt.Errorf("%s must be a non-empty UTF-8 string", name)
	}
	if len(value) > maxBytes {
		return "", fmt.Errorf("%s exceeds %d bytes", name, maxBytes)
	}
	return value, nil
}

func parseRequiredRuneStringArg(args map[string]json.RawMessage, name string, maxRunes int) (string, error) {
	raw, ok := args[name]
	if !ok {
		return "", fmt.Errorf("%s is required", name)
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", fmt.Errorf("%s must be a string", name)
	}
	trimmed := strings.TrimSpace(value)
	if !utf8.ValidString(value) || trimmed == "" {
		return "", fmt.Errorf("%s must be a non-empty UTF-8 string", name)
	}
	if utf8.RuneCountInString(trimmed) > maxRunes {
		return "", fmt.Errorf("%s exceeds %d characters", name, maxRunes)
	}
	return trimmed, nil
}

func parseStrictIntArg(name string, raw json.RawMessage, minVal, maxVal int) (int, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || (trimmed[0] != '-' && (trimmed[0] < '0' || trimmed[0] > '9')) {
		return 0, fmt.Errorf("%s must be an integer", name)
	}
	if bytes.ContainsAny(trimmed, ".eE") {
		return 0, fmt.Errorf("%s must be an integer", name)
	}
	var value int
	if err := json.Unmarshal(trimmed, &value); err != nil {
		return 0, fmt.Errorf("%s must be an integer", name)
	}
	if value < minVal || value > maxVal {
		return 0, fmt.Errorf("%s must be between %d and %d", name, minVal, maxVal)
	}
	return value, nil
}
