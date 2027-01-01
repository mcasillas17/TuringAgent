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
	toolTeamList      = "turing.team.list"
	toolTasksDelegate = "turing.tasks.delegate"
	toolMemoryTraces  = "turing.memory.traces"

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
	maxProfileIDBytes     = 128
	defaultTeamListLimit  = 20
	maxTeamListLimit      = 50
	defaultTracesLimit    = 20
	maxTracesLimit        = 50
	schemaMaxBytesKeyword = "x-turing-maxBytes"
)

type inboundToolDef struct {
	name        string
	scope       string
	description string
	inputSchema map[string]any
	execution   map[string]any
}

var inboundTools = []inboundToolDef{
	{
		name:        toolMemorySearch,
		scope:       repository.InboundMCPScopeMemoryRead,
		description: "Hybrid lexical and local semantic search over accepted Turing memory beliefs permitted for MCP export (agent_shareable by default, or explicitly overridden for this client). Never exposes inbox proposals, withdrawn notes, persona.md, or profile.md.",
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
		execution: map[string]any{
			"taskSupport": "optional",
		},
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
					"description":         "Run identifier returned by turing.tasks.submit or turing.tasks.delegate (1..128 UTF-8 bytes).",
				},
			},
		},
	},
	{
		name:        toolTeamList,
		scope:       repository.InboundMCPScopeTeamRead,
		description: "List bounded metadata of active, strictly local Turing specialist profiles. Never exposes raw instructions, remote external agents, disabled or ungranted profiles, or internal secrets.",
		inputSchema: map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"properties": map[string]any{
				"limit": map[string]any{
					"type":        "integer",
					"minimum":     1,
					"maximum":     maxTeamListLimit,
					"default":     defaultTeamListLimit,
					"description": "Maximum number of specialist profiles to return (1..50, default 20).",
				},
			},
		},
	},
	{
		name:        toolTasksDelegate,
		scope:       repository.InboundMCPScopeTeamDelegate,
		description: "Queue a bounded task for an active local Turing specialist profile in an explicitly permitted chat session. Refuses remote-model, egressing, disabled, and ungranted profiles; enforces MEM-017 and native Turing approvals.",
		execution: map[string]any{
			"taskSupport": "optional",
		},
		inputSchema: map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"session_id", "profile_id", "task"},
			"properties": map[string]any{
				"session_id": map[string]any{
					"type":                "string",
					"minLength":           1,
					schemaMaxBytesKeyword: maxSessionIDBytes,
					"description":         "Explicitly permitted chat session ID.",
				},
				"profile_id": map[string]any{
					"type":                "string",
					"minLength":           1,
					schemaMaxBytesKeyword: maxProfileIDBytes,
					"description":         "Active local specialist profile ID returned by turing.team.list (1..128 UTF-8 bytes).",
				},
				"task": map[string]any{
					"type":                "string",
					"minLength":           1,
					schemaMaxBytesKeyword: backendegress.DelegationBriefMaxTaskBytes,
					"description":         "Task brief for the specialist (1..4096 UTF-8 bytes).",
				},
				"context": map[string]any{
					"type":                "string",
					schemaMaxBytesKeyword: backendegress.DelegationBriefMaxContextBytes,
					"description":         "Optional additional context framed as untrusted brief data (0..8192 UTF-8 bytes).",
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
		name:        toolMemoryTraces,
		scope:       repository.InboundMCPScopeMemoryTracesRead,
		description: "Read bounded, content-free MEM-012 memory observability traces strictly for runs submitted by this MCP client in its permitted sessions. Never exposes other sessions' traces or private note bodies.",
		inputSchema: map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"properties": map[string]any{
				"session_id": map[string]any{
					"type":                "string",
					"minLength":           1,
					schemaMaxBytesKeyword: maxSessionIDBytes,
					"description":         "Optional permitted chat session ID filter (1..256 UTF-8 bytes).",
				},
				"run_id": map[string]any{
					"type":                "string",
					"minLength":           1,
					schemaMaxBytesKeyword: maxRunIDBytes,
					"description":         "Optional run ID filter owned by this client (1..128 UTF-8 bytes).",
				},
				"event_kind": map[string]any{
					"type": "string",
					"enum": []string{
						repository.MemoryTraceEventRetrieved,
						repository.MemoryTraceEventInjected,
						repository.MemoryTraceEventSuppressed,
						repository.MemoryTraceEventExtracted,
					},
					"description": "Optional run-scoped trace event kind filter (retrieved, injected, suppressed, or extracted).",
				},
				"limit": map[string]any{
					"type":        "integer",
					"minimum":     1,
					"maximum":     maxTracesLimit,
					"default":     defaultTracesLimit,
					"description": "Maximum number of trace entries to return (1..50, default 20).",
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
		entry := map[string]any{
			"name":        tool.name,
			"description": tool.description,
			"inputSchema": tool.inputSchema,
		}
		if len(tool.execution) > 0 {
			entry["execution"] = tool.execution
		}
		tools = append(tools, entry)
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
		if key != "name" && key != "arguments" && key != "_meta" && key != "task" {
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
	if !client.EgressGranted {
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.denied", tool.name, map[string]any{
			"clientId":        client.ClientID,
			"toolName":        tool.name,
			"status":          "denied",
			"reason":          "egress_not_granted",
			"protocolVersion": protocolVersion,
		})
		return nil, &rpcError{Code: rpcErrForbidden, Message: "client lacks explicit egress grant"}
	}
	if _, hasTask := params["task"]; hasTask && ((tool.name != toolTasksSubmit && tool.name != toolTasksDelegate) || protocolVersion != ProtocolVersionModern) {
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.called", tool.name, map[string]any{
			"clientId":        client.ClientID,
			"toolName":        tool.name,
			"status":          "invalid_params",
			"reason":          "task_param_unsupported",
			"protocolVersion": protocolVersion,
		})
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: "task execution parameter is only supported for turing.tasks.submit and turing.tasks.delegate in 2026-07-28 mode"}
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
		var runID, sessionID, taskID string
		result, callErr, runID, sessionID, taskID = s.callTasksSubmit(ctx, client, protocolVersion, params, args)
		if runID != "" {
			correlationID = runID
			extraAudit["runId"] = runID
		}
		if sessionID != "" {
			extraAudit["sessionId"] = sessionID
		}
		if taskID != "" {
			extraAudit["taskId"] = taskID
		}
	case toolTasksStatus:
		result, callErr = s.callTasksStatus(ctx, client, args)
	case toolTeamList:
		var auditReason string
		result, callErr, auditReason = s.callTeamList(ctx, client, args)
		if auditReason != "" {
			extraAudit["reason"] = auditReason
		}
	case toolTasksDelegate:
		var runID, sessionID, taskID, profileID, auditReason string
		result, callErr, runID, sessionID, taskID, profileID, auditReason = s.callTasksDelegate(ctx, client, protocolVersion, params, args)
		if runID != "" {
			correlationID = runID
			extraAudit["runId"] = runID
		}
		if sessionID != "" {
			extraAudit["sessionId"] = sessionID
		}
		if taskID != "" {
			extraAudit["taskId"] = taskID
		}
		if profileID != "" {
			extraAudit["profileId"] = sanitizeAuditString(profileID, 128)
		}
		if auditReason != "" {
			extraAudit["reason"] = auditReason
		}
	case toolMemoryTraces:
		var auditReason string
		result, callErr, auditReason = s.callMemoryTraces(ctx, client, args)
		if auditReason != "" {
			extraAudit["reason"] = auditReason
		}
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

func effectiveResponseBudget(client repository.InboundMCPClient) int {
	budget := maxToolResponseBytes
	if client.MaxResponseBytes > 0 && client.MaxResponseBytes < budget {
		budget = client.MaxResponseBytes
	}
	if budget < repository.MinInboundMCPMaxRespBytes {
		budget = repository.MinInboundMCPMaxRespBytes
	}
	return budget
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
	hits, err := s.repo.SearchMemoryNotesHybrid(ctx, query, limit, scope, s.getEmbedder())
	if err != nil {
		return toolErrorResult("memory search failed"), nil
	}

	notes := make([]repository.MemoryNote, len(hits))
	overriddenIDs := make(map[string]bool, len(hits))
	for i, hit := range hits {
		notes[i] = hit.Note
		if hit.OverrideUsed {
			overriddenIDs[hit.Note.NoteID] = true
		}
	}

	results, truncated, summaryText := buildBoundedSearchResults(notes, effectiveResponseBudget(client))
	// Audit only overridden beliefs that actually survived the response budget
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
		// Return the same opaque refusal for missing, withdrawn, and
		// sensitivity-blocked beliefs so external clients cannot probe whether
		// a local_only or remote_ok belief exists.
		return toolErrorResult("belief not found"), nil
	}
	if overrideUsed {
		if err := s.recordSensitivityOverrideUsed(ctx, client.ClientID, doc.NoteID, toolMemoryRead); err != nil {
			return toolErrorResult("memory sensitivity override auditing is unavailable"), nil
		}
	}

	content, truncated, summaryText := buildBoundedReadResult(doc.NoteID, doc.Title, doc.Content, effectiveResponseBudget(client))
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
		sessionPolicy, err := s.repo.ResolveSessionMemoryPolicy(ctx, sessionID, nil)
		if err != nil {
			return toolErrorResult("memory is currently unavailable"), nil
		}
		if kind == string(memoryfiles.KindBelief) && !sessionPolicy.Belief {
			return toolErrorResult("belief memory tier is disabled for this session"), nil
		}
		if kind == string(memoryfiles.KindProfileEdit) && !sessionPolicy.Profile {
			return toolErrorResult("profile memory tier is disabled for this session"), nil
		}
		candidate, err := s.repo.CreateMemoryCandidate(ctx, repository.CreateMemoryCandidateInput{
			SessionID:          sessionID,
			Kind:               kind,
			Title:              title,
			Body:               body,
			Sensitivity:        backendegress.SensitivityLocalOnly,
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

func (s *Server) callTasksSubmit(
	ctx context.Context,
	client repository.InboundMCPClient,
	protocolVersion string,
	params map[string]json.RawMessage,
	args map[string]json.RawMessage,
) (map[string]any, *rpcError, string, string, string) {
	if err := rejectUnknownKeys(args, "session_id", "prompt", "idempotency_key"); err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}, "", "", ""
	}
	sessionID, err := parseRequiredStringArg(args, "session_id", maxSessionIDBytes)
	if err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}, "", "", ""
	}
	prompt, err := parseRequiredStringArg(args, "prompt", maxTaskPromptBytes)
	if err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}, "", "", ""
	}
	var namespacedIdempotencyKey string
	if _, hasKey := args["idempotency_key"]; hasKey {
		parsed, parseErr := parseRequiredStringArg(args, "idempotency_key", maxIdempotencyBytes)
		if parseErr != nil {
			return nil, &rpcError{Code: rpcErrInvalidParams, Message: parseErr.Error()}, "", "", ""
		}
		namespacedIdempotencyKey = "mcp:" + client.ClientID + ":" + parsed
	}
	taskMode, taskTTL, taskErr := s.parseTaskModeRequest(protocolVersion, params)
	if taskErr != nil {
		return nil, taskErr, "", "", ""
	}

	if !client.AllowsSession(sessionID) {
		return toolErrorResult("session is not permitted for this client"), nil, "", "", ""
	}
	state, err := s.repo.SessionWithdrawalState(ctx, sessionID)
	if err != nil || !state.Active || state.Kind != "chat" {
		return toolErrorResult("session is not an active chat session"), nil, "", sessionID, ""
	}
	_, routed, err := s.repo.GetSessionAgent(ctx, sessionID)
	if err != nil {
		return toolErrorResult("could not verify session routing"), nil, "", sessionID, ""
	}
	if routed {
		return toolErrorResult("external MCP clients cannot submit tasks to sessions routed to remote agents"), nil, "", sessionID, ""
	}
	if _, harnessRouted, err := s.repo.GetSessionAgentHarness(ctx, sessionID); err != nil {
		return toolErrorResult("could not verify session routing"), nil, "", sessionID, ""
	} else if harnessRouted {
		return toolErrorResult("external MCP clients cannot submit tasks to sessions routed to external agent harnesses"), nil, "", sessionID, ""
	}
	if len(client.AllowedTools) > 0 {
		hasRemote, err := s.repo.HasRemoteMCPServerInTools(ctx, client.AllowedTools)
		if err != nil {
			return toolErrorResult("could not verify allowed tool routing"), nil, "", sessionID, ""
		}
		if hasRemote {
			return toolErrorResult("external MCP client allowed_tools may not include remote MCP servers"), nil, "", sessionID, ""
		}
	}

	executionModel := s.localModel
	var validateRouting func(context.Context, repository.RoutingRequirements) error
	var resolveCapabilities func(repository.RoutingRequirements) *repository.ProviderCapabilityRecord
	var resolveLocalModel func(string, string) string
	if s.dispatcher != nil {
		if routedModel := strings.TrimSpace(s.dispatcher.RoutableDefaultModel(backendegress.LocalProvider, s.localModel)); routedModel != "" {
			executionModel = routedModel
		}
		validateRouting = s.dispatcher.ValidateRouting
		if capResolver, ok := s.dispatcher.(interface {
			ResolveRouteCapabilities(repository.RoutingRequirements) *repository.ProviderCapabilityRecord
		}); ok {
			resolveCapabilities = capResolver.ResolveRouteCapabilities
		}
		if engineModelResolver, ok := s.dispatcher.(interface {
			RoutableDefaultModelForEngine(string, string, string) string
		}); ok {
			resolveLocalModel = func(engineID, configured string) string {
				return engineModelResolver.RoutableDefaultModelForEngine(backendegress.LocalProvider, engineID, configured)
			}
		}
	}

	// External MCP task submissions must never read local_only/private profile,
	// beliefs, or cross-session recall that could be echoed back through
	// turing.tasks.status output_preview (MEM-017). Clients read explicitly
	// shared beliefs via turing.memory.search / turing.memory.read instead.
	memoryOff := false
	enqueueInput := repository.EnqueueUserMessageInput{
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
		MemoryDestination: &repository.RunMemoryDestination{
			DestinationKind: backendegress.DestinationMCPExport,
			Destination:     client.ClientID,
		},
		ValidateRouting:     validateRouting,
		ResolveCapabilities: resolveCapabilities,
		ResolveLocalModel:   resolveLocalModel,
		TriggerOrigin:       repository.RunTriggerOriginExternalMCP,
	}
	if len(client.AllowedTools) > 0 {
		enqueueInput.SelectedTools = append([]string(nil), client.AllowedTools...)
		enqueueInput.EnforceSelectedTools = true
	}

	enqueued, err := s.repo.EnqueueUserMessage(ctx, enqueueInput)
	if err != nil {
		if errors.Is(err, repository.ErrIdempotencyConflict) {
			return toolErrorResult("idempotency_key was already used with a different request"), nil, "", sessionID, ""
		}
		return toolErrorResult("could not enqueue task"), nil, "", sessionID, ""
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

	if taskMode {
		taskID, mintErr := mintPrefixedToken(mcpTaskIDPrefix, taskIDEntropyBytes)
		if mintErr != nil {
			return toolErrorResult("could not mint task handle"), nil, enqueued.RunID, enqueued.SessionID, ""
		}
		now := s.now().UTC()
		expiresAt := now.Add(taskTTL)
		taskRec, taskCreateErr := s.repo.CreateOrGetInboundMCPTask(
			ctx, taskID, client.ClientID, enqueued.RunID, enqueued.SessionID,
			repository.FormatTimestamp(expiresAt),
		)
		if taskCreateErr != nil {
			return toolErrorResult("could not register task handle"), nil, enqueued.RunID, enqueued.SessionID, ""
		}
		return s.buildTaskCreateResult(taskRec, now), nil, enqueued.RunID, enqueued.SessionID, taskRec.TaskID
	}

	structured := map[string]any{
		"run_id":     enqueued.RunID,
		"session_id": enqueued.SessionID,
		"status":     "queued",
		"replayed":   enqueued.Replayed,
	}
	return toolSuccessResult(marshalCompactJSON(structured), structured), nil, enqueued.RunID, enqueued.SessionID, ""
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
	structured, text := buildBoundedTaskStatusPayload(run, pendingApprovals, effectiveResponseBudget(client))
	return toolSuccessResult(text, structured), nil
}

func encodedToolResultBytes(structured map[string]any) (string, int) {
	summary := marshalCompactJSON(structured)
	return summary, len(marshalCompactJSON(toolSuccessResult(summary, structured)))
}

func buildBoundedTaskStatusPayload(run repository.Run, pendingApprovals int, maxResponseBytes int) (map[string]any, string) {
	previewBudget := maxTaskStatusOutputPreviewBytes
	if maxResponseBytes < previewBudget {
		previewBudget = maxResponseBytes
	}
	makePayload := func(preview string, truncated bool) (map[string]any, string, int) {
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
		summary, total := encodedToolResultBytes(structured)
		return structured, summary, total
	}
	preview, truncated := truncateUTF8Bytes(run.AssistantContent, previewBudget)
	structured, summary, total := makePayload(preview, truncated)
	if total <= maxResponseBytes {
		return structured, summary
	}
	lo, hi := 0, len(preview)
	best := ""
	for lo <= hi {
		mid := lo + (hi-lo)/2
		candidate, _ := truncateUTF8Bytes(preview, mid)
		_, _, probeTotal := makePayload(candidate, true)
		if probeTotal <= maxResponseBytes {
			best = candidate
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	structured, summary, _ = makePayload(best, true)
	return structured, summary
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
	return s.recordStrict(ctx, "", "mcp", clientID, "memory.sensitivity.override_used", noteID, map[string]any{
		"clientId":        clientID,
		"targetKind":      repository.MemorySensitivityTargetNote,
		"targetId":        noteID,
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
		_, total := encodedToolResultBytes(map[string]any{
			"results":   trial,
			"truncated": truncated || i < len(notes)-1,
		})
		if total <= maxBytes {
			results = trial
			continue
		}

		// Fit as much of this belief's content as keeps the entire serialized
		// tool result (both content[].text and structuredContent) strictly
		// within maxBytes.
		truncated = true
		emptyCandidate := map[string]any{
			"belief_id": note.NoteID,
			"content":   "",
		}
		_, overhead := encodedToolResultBytes(map[string]any{
			"results":   append(append([]map[string]any(nil), results...), emptyCandidate),
			"truncated": true,
		})
		if overhead < maxBytes {
			lo, hi := 0, min(len(note.Content), maxBytes-overhead)
			best := ""
			for lo <= hi {
				mid := lo + (hi-lo)/2
				prefix, _ := truncateUTF8Bytes(note.Content, mid)
				probe := map[string]any{
					"belief_id": note.NoteID,
					"content":   prefix,
				}
				_, probeTotal := encodedToolResultBytes(map[string]any{
					"results":   append(append([]map[string]any(nil), results...), probe),
					"truncated": true,
				})
				if probeTotal <= maxBytes {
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
	fullSummary, fullTotal := encodedToolResultBytes(map[string]any{
		"belief_id": beliefID,
		"title":     title,
		"content":   content,
		"truncated": false,
	})
	if fullTotal <= maxBytes {
		return content, false, fullSummary
	}
	lo, hi := 0, min(len(content), maxBytes)
	best := ""
	for lo <= hi {
		mid := lo + (hi-lo)/2
		prefix, _ := truncateUTF8Bytes(content, mid)
		_, probeTotal := encodedToolResultBytes(map[string]any{
			"belief_id": beliefID,
			"title":     title,
			"content":   prefix,
			"truncated": true,
		})
		if probeTotal <= maxBytes {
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
