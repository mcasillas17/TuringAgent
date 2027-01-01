package inboundmcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"unicode/utf8"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/events"
	teamsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/team"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/teamfiles"
)

var forbiddenExternalSpecialistServers = map[string]struct{}{
	"integrations": {},
	"web":          {},
	"webhooks":     {},
	"a2a":          {},
	"team":         {},
	"xtools":       {},
}

func (s *Server) callTeamList(
	ctx context.Context,
	client repository.InboundMCPClient,
	args map[string]json.RawMessage,
) (map[string]any, *rpcError, string) {
	if err := rejectUnknownKeys(args, "limit"); err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}, "unexpected_argument"
	}
	limit := defaultTeamListLimit
	if rawLimit, ok := args["limit"]; ok {
		parsed, parseErr := parseStrictIntArg("limit", rawLimit, 1, maxTeamListLimit)
		if parseErr != nil {
			return nil, &rpcError{Code: rpcErrInvalidParams, Message: parseErr.Error()}, "invalid_limit"
		}
		limit = parsed
	}

	team := s.getTeamProvider()
	if team == nil {
		return toolErrorResult("specialist team is not configured"), nil, "team_not_configured"
	}
	if !team.Enabled() {
		structured := map[string]any{
			"profiles":     []map[string]any{},
			"team_enabled": false,
			"truncated":    false,
		}
		return toolSuccessResult(marshalCompactJSON(structured), structured), nil, ""
	}

	resp, err := team.ListAgentProfiles(ctx, &turingv1.ListAgentProfilesRequest{})
	if err != nil {
		return toolErrorResult("could not list specialist profiles"), nil, "team_list_failed"
	}

	eligible := make([]*turingv1.AgentProfile, 0, len(resp.GetProfiles()))
	for _, p := range resp.GetProfiles() {
		if p == nil {
			continue
		}
		if p.GetState() != turingv1.AgentProfileState_AGENT_PROFILE_STATE_ACTIVE {
			continue
		}
		if p.GetExternalAgent() != "" || len(p.GetConsentTools()) > 0 {
			continue
		}
		eligible = append(eligible, p)
	}
	slices.SortFunc(eligible, func(a, b *turingv1.AgentProfile) int {
		return strings.Compare(a.GetProfileId(), b.GetProfileId())
	})

	hasMore := len(eligible) > limit
	if hasMore {
		eligible = eligible[:limit]
	}

	projected := make([]map[string]any, 0, len(eligible))
	for _, p := range eligible {
		requires := slices.Clone(p.GetRequires())
		if requires == nil {
			requires = []string{}
		}
		projected = append(projected, map[string]any{
			"profile_id":  p.GetProfileId(),
			"name":        p.GetName(),
			"emoji":       p.GetEmoji(),
			"description": p.GetDescription(),
			"state":       "active",
			"memory":      agentProfileMemoryLabel(p.GetMemory()),
			"requires":    requires,
		})
	}

	profiles, truncated, summaryText := buildBoundedTeamListPayload(projected, hasMore, effectiveResponseBudget(client))
	return toolSuccessResult(summaryText, map[string]any{
		"profiles":     profiles,
		"team_enabled": true,
		"truncated":    truncated,
	}), nil, ""
}

func agentProfileMemoryLabel(access turingv1.AgentProfileMemoryAccess) string {
	switch access {
	case turingv1.AgentProfileMemoryAccess_AGENT_PROFILE_MEMORY_ACCESS_READ:
		return teamfiles.MemoryRead
	case turingv1.AgentProfileMemoryAccess_AGENT_PROFILE_MEMORY_ACCESS_PROPOSE:
		return teamfiles.MemoryPropose
	default:
		return teamfiles.MemoryNone
	}
}

func buildBoundedTeamListPayload(items []map[string]any, hasMore bool, maxBytes int) ([]map[string]any, bool, string) {
	kept := make([]map[string]any, 0, len(items))
	truncated := hasMore
	for i, item := range items {
		trial := append(append([]map[string]any(nil), kept...), item)
		_, total := encodedToolResultBytes(map[string]any{
			"profiles":     trial,
			"team_enabled": true,
			"truncated":    truncated || i < len(items)-1,
		})
		if total <= maxBytes {
			kept = trial
			continue
		}
		truncated = true
		// If even one description is long, try trimming just this entry's
		// description to stay strictly within maxBytes.
		desc, _ := item["description"].(string)
		if desc != "" {
			lo, hi := 0, len(desc)
			best := ""
			fitted := false
			for lo <= hi {
				mid := lo + (hi-lo)/2
				prefix, _ := truncateUTF8Bytes(desc, mid)
				probe := cloneMap(item)
				probe["description"] = prefix
				_, probeTotal := encodedToolResultBytes(map[string]any{
					"profiles":     append(append([]map[string]any(nil), kept...), probe),
					"team_enabled": true,
					"truncated":    true,
				})
				if probeTotal <= maxBytes {
					best = prefix
					fitted = true
					lo = mid + 1
				} else {
					hi = mid - 1
				}
			}
			if fitted {
				probe := cloneMap(item)
				probe["description"] = best
				kept = append(kept, probe)
			}
		}
		break
	}
	summary := marshalCompactJSON(map[string]any{
		"profiles":     kept,
		"team_enabled": true,
		"truncated":    truncated,
	})
	return kept, truncated, summary
}

func cloneMap(src map[string]any) map[string]any {
	dst := make(map[string]any, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func (s *Server) callTasksDelegate(
	ctx context.Context,
	client repository.InboundMCPClient,
	protocolVersion string,
	params map[string]json.RawMessage,
	args map[string]json.RawMessage,
) (map[string]any, *rpcError, string, string, string, string, string) {
	if err := rejectUnknownKeys(args, "session_id", "profile_id", "task", "context", "idempotency_key"); err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}, "", "", "", "", "unexpected_argument"
	}
	sessionID, err := parseRequiredStringArg(args, "session_id", maxSessionIDBytes)
	if err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}, "", "", "", "", "invalid_session_id"
	}
	profileID, err := parseRequiredStringArg(args, "profile_id", maxProfileIDBytes)
	if err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}, "", "", "", "", "invalid_profile_id"
	}
	task, err := parseRequiredStringArg(args, "task", backendegress.DelegationBriefMaxTaskBytes)
	if err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}, "", "", "", profileID, "invalid_task"
	}
	var briefContext string
	if rawContext, hasContext := args["context"]; hasContext {
		var parsed string
		if err := json.Unmarshal(rawContext, &parsed); err != nil {
			return nil, &rpcError{Code: rpcErrInvalidParams, Message: "context must be a string"}, "", "", "", profileID, "invalid_context"
		}
		if !utf8.ValidString(parsed) {
			return nil, &rpcError{Code: rpcErrInvalidParams, Message: "context must be valid UTF-8"}, "", "", "", profileID, "invalid_context"
		}
		if len(parsed) > backendegress.DelegationBriefMaxContextBytes {
			return nil, &rpcError{Code: rpcErrInvalidParams, Message: fmt.Sprintf("context exceeds %d bytes", backendegress.DelegationBriefMaxContextBytes)}, "", "", "", profileID, "invalid_context"
		}
		briefContext = parsed
	}
	var namespacedIdempotencyKey string
	if _, hasKey := args["idempotency_key"]; hasKey {
		parsed, parseErr := parseRequiredStringArg(args, "idempotency_key", maxIdempotencyBytes)
		if parseErr != nil {
			return nil, &rpcError{Code: rpcErrInvalidParams, Message: parseErr.Error()}, "", "", "", profileID, "invalid_idempotency_key"
		}
		namespacedIdempotencyKey = "mcp-delegate:" + client.ClientID + ":" + parsed
	}
	taskMode, taskTTL, taskErr := s.parseTaskModeRequest(protocolVersion, params)
	if taskErr != nil {
		return nil, taskErr, "", "", "", profileID, "invalid_task_param"
	}

	team := s.getTeamProvider()
	if team == nil {
		return toolErrorResult("specialist team is not configured"), nil, "", "", "", profileID, "team_not_configured"
	}
	if !team.Enabled() {
		return toolErrorResult("specialist delegation is disabled"), nil, "", "", "", profileID, "team_disabled"
	}

	if !client.AllowsSession(sessionID) {
		return toolErrorResult("session is not permitted for this client"), nil, "", "", "", profileID, "session_not_permitted"
	}
	state, err := s.repo.SessionWithdrawalState(ctx, sessionID)
	if err != nil || !state.Active || state.Kind != "chat" {
		return toolErrorResult("session is not an active chat session"), nil, "", sessionID, "", profileID, "session_not_active"
	}
	_, routed, err := s.repo.GetSessionAgent(ctx, sessionID)
	if err != nil {
		return toolErrorResult("could not verify session routing"), nil, "", sessionID, "", profileID, "routing_check_failed"
	}
	if routed {
		return toolErrorResult("external MCP clients cannot delegate tasks in sessions routed to remote agents"), nil, "", sessionID, "", profileID, "remote_session_forbidden"
	}
	if _, harnessRouted, err := s.repo.GetSessionAgentHarness(ctx, sessionID); err != nil {
		return toolErrorResult("could not verify session routing"), nil, "", sessionID, "", profileID, "routing_check_failed"
	} else if harnessRouted {
		return toolErrorResult("external MCP clients cannot delegate tasks in sessions routed to external agent harnesses"), nil, "", sessionID, "", profileID, "remote_session_forbidden"
	}
	if len(client.AllowedTools) > 0 {
		hasRemote, err := s.repo.HasRemoteMCPServerInTools(ctx, client.AllowedTools)
		if err != nil {
			return toolErrorResult("could not verify allowed tool routing"), nil, "", sessionID, "", profileID, "allowed_tools_check_failed"
		}
		if hasRemote {
			return toolErrorResult("external MCP client allowed_tools may not include remote MCP servers"), nil, "", sessionID, "", profileID, "remote_tools_forbidden"
		}
	}

	spec, err := team.ResolveLocalSpecialistForExternalMCP(ctx, profileID)
	if err != nil {
		switch {
		case errors.Is(err, teamsvc.ErrExternalMCPTeamDisabled):
			return toolErrorResult("specialist delegation is disabled"), nil, "", sessionID, "", profileID, "team_disabled"
		case errors.Is(err, teamsvc.ErrExternalMCPSpecialistNotFound):
			return toolErrorResult("specialist profile not found"), nil, "", sessionID, "", profileID, "specialist_not_found"
		case errors.Is(err, teamsvc.ErrExternalMCPSpecialistRemote):
			return toolErrorResult("remote-model specialist profiles are not permitted via inbound MCP"), nil, "", sessionID, "", profileID, "remote_specialist_forbidden"
		case errors.Is(err, teamsvc.ErrExternalMCPSpecialistEgress):
			return toolErrorResult("egressing specialist profiles are not permitted via inbound MCP"), nil, "", sessionID, "", profileID, "egress_specialist_forbidden"
		case errors.Is(err, teamsvc.ErrExternalMCPSpecialistInactive):
			return toolErrorResult("specialist profile is not active"), nil, "", sessionID, "", profileID, "specialist_not_active"
		default:
			return toolErrorResult("could not resolve specialist profile"), nil, "", sessionID, "", profileID, "specialist_resolve_failed"
		}
	}

	selectedTools := filterExternalMCPSpecialistTools(client, spec.ResolvedTools)
	if len(selectedTools) > 0 {
		hasRemote, err := s.repo.HasRemoteMCPServerInTools(ctx, selectedTools)
		if err != nil {
			return toolErrorResult("could not verify specialist tool routing"), nil, "", sessionID, "", profileID, "specialist_tools_check_failed"
		}
		if hasRemote {
			return toolErrorResult("egressing specialist profiles are not permitted via inbound MCP"), nil, "", sessionID, "", profileID, "egress_specialist_forbidden"
		}
	}
	if !specialistRequirementsMet(spec.Requires, selectedTools) {
		return toolErrorResult("specialist requires tools not permitted for this client"), nil, "", sessionID, "", profileID, "required_tools_not_permitted"
	}

	brief, err := backendegress.FrameDelegationBrief(task, briefContext)
	if err != nil {
		return toolErrorResult("could not frame delegation brief"), nil, "", sessionID, "", profileID, "brief_framing_failed"
	}

	var validateRouting func(context.Context, repository.RoutingRequirements) error
	var resolveCapabilities func(repository.RoutingRequirements) *repository.ProviderCapabilityRecord
	if s.dispatcher != nil {
		validateRouting = s.dispatcher.ValidateRouting
		if capResolver, ok := s.dispatcher.(interface {
			ResolveRouteCapabilities(repository.RoutingRequirements) *repository.ProviderCapabilityRecord
		}); ok {
			resolveCapabilities = capResolver.ResolveRouteCapabilities
		}
	}

	// Enforce MEM-017 DestinationMCPExport, never expose persona/profile/recall,
	// and keep the belief tier available only when at least one permitted memory
	// tool (memory.search / memory.read under memory:read, or memory.remember
	// under memory:propose) survived filtering. EnforceSelectedTools blocks any
	// memory tool outside selectedTools.
	memoryOff := false
	memCtrl := &repository.MemoryControl{
		PersonaEnabled: &memoryOff,
		ProfileEnabled: &memoryOff,
		RecallEnabled:  &memoryOff,
	}
	if !backendegress.SelectedToolsIncludeMemory(selectedTools) {
		memCtrl.BeliefEnabled = &memoryOff
	}

	profileSnapshot := spec.Profile
	enqueueInput := repository.EnqueueUserMessageInput{
		SessionID:            sessionID,
		Content:              task,
		JobUserText:          brief,
		ContentType:          "text",
		AgentID:              "general_assistant",
		ModelProvider:        backendegress.LocalProvider,
		Model:                spec.Model,
		ExecutionModel:       spec.Model,
		IdempotencyKey:       namespacedIdempotencyKey,
		IdempotencyContent:   spec.Profile.ProfileID + "\x00" + spec.Profile.Revision + "\x00" + task + "\x00" + briefContext,
		RequestedTools:       selectedTools,
		SelectedTools:        selectedTools,
		EnforceSelectedTools: true,
		AgentProfile:         &profileSnapshot,
		SkillPatterns:        spec.SkillPatterns,
		MemoryControl:        memCtrl,
		MemoryDestination: &repository.RunMemoryDestination{
			DestinationKind: backendegress.DestinationMCPExport,
			Destination:     client.ClientID,
		},
		ValidateRouting:     validateRouting,
		ResolveCapabilities: resolveCapabilities,
		TriggerOrigin:       repository.RunTriggerOriginExternalMCP,
	}

	enqueued, err := s.repo.EnqueueUserMessage(ctx, enqueueInput)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrIdempotencyConflict):
			return toolErrorResult("idempotency_key was already used with a different request"), nil, "", sessionID, "", profileID, "idempotency_conflict"
		case errors.Is(err, repository.ErrDelegationProfileChanged), errors.Is(err, repository.ErrTeamNameCollision):
			return toolErrorResult("specialist profile is not active"), nil, "", sessionID, "", profileID, "specialist_not_active"
		default:
			return toolErrorResult("could not enqueue specialist task"), nil, "", sessionID, "", profileID, "enqueue_failed"
		}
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
			log.Printf("dispatch pending delegated task %s: %v", enqueued.RunID, dispatchErr)
		}
	}

	if taskMode {
		taskID, mintErr := mintPrefixedToken(mcpTaskIDPrefix, taskIDEntropyBytes)
		if mintErr != nil {
			return toolErrorResult("could not mint task handle"), nil, enqueued.RunID, enqueued.SessionID, "", profileID, "task_handle_failed"
		}
		now := s.now().UTC()
		expiresAt := now.Add(taskTTL)
		taskRec, taskCreateErr := s.repo.CreateOrGetInboundMCPTask(
			ctx, taskID, client.ClientID, enqueued.RunID, enqueued.SessionID,
			repository.FormatTimestamp(expiresAt),
		)
		if taskCreateErr != nil {
			return toolErrorResult("could not register task handle"), nil, enqueued.RunID, enqueued.SessionID, "", profileID, "task_handle_failed"
		}
		return s.buildTaskCreateResult(taskRec, now), nil, enqueued.RunID, enqueued.SessionID, taskRec.TaskID, profileID, ""
	}

	structured := map[string]any{
		"run_id":     enqueued.RunID,
		"session_id": enqueued.SessionID,
		"profile_id": spec.Profile.ProfileID,
		"status":     "queued",
		"replayed":   enqueued.Replayed,
	}
	return toolSuccessResult(marshalCompactJSON(structured), structured), nil, enqueued.RunID, enqueued.SessionID, "", profileID, ""
}

func filterExternalMCPSpecialistTools(client repository.InboundMCPClient, resolvedTools []string) []string {
	var allowedSet map[string]struct{}
	if len(client.AllowedTools) > 0 {
		allowedSet = make(map[string]struct{}, len(client.AllowedTools))
		for _, tool := range client.AllowedTools {
			allowedSet[tool] = struct{}{}
		}
	}
	filtered := make([]string, 0, len(resolvedTools))
	for _, qualified := range resolvedTools {
		server, toolName, ok := strings.Cut(qualified, "/")
		if !ok || server == "" || toolName == "" {
			continue
		}
		lowerServer := strings.ToLower(server)
		if _, blocked := forbiddenExternalSpecialistServers[lowerServer]; blocked {
			continue
		}
		if lowerServer == "skills" && strings.HasPrefix(strings.ToLower(toolName), "skills.") {
			continue
		}
		if lowerServer == "memory" {
			switch toolName {
			case "memory.search", "memory.read":
				if !client.HasScope(repository.InboundMCPScopeMemoryRead) {
					continue
				}
			case "memory.remember":
				if !client.HasScope(repository.InboundMCPScopeMemoryPropose) {
					continue
				}
			default:
				continue
			}
		}
		if allowedSet != nil {
			if _, ok := allowedSet[qualified]; !ok {
				continue
			}
		}
		filtered = append(filtered, qualified)
	}
	slices.Sort(filtered)
	return slices.Compact(filtered)
}

func specialistRequirementsMet(requires []string, selectedTools []string) bool {
	for _, pattern := range requires {
		matched := false
		for _, qualified := range selectedTools {
			_, toolName, ok := strings.Cut(qualified, "/")
			if ok && teamfiles.MatchRequirement(pattern, toolName) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}

func (s *Server) callMemoryTraces(
	ctx context.Context,
	client repository.InboundMCPClient,
	args map[string]json.RawMessage,
) (map[string]any, *rpcError, string) {
	if err := rejectUnknownKeys(args, "session_id", "run_id", "event_kind", "limit"); err != nil {
		return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}, "unexpected_argument"
	}
	var sessionID, runID, eventKind string
	if _, ok := args["session_id"]; ok {
		parsed, err := parseRequiredStringArg(args, "session_id", maxSessionIDBytes)
		if err != nil {
			return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}, "invalid_session_id"
		}
		sessionID = parsed
	}
	if _, ok := args["run_id"]; ok {
		parsed, err := parseRequiredStringArg(args, "run_id", maxRunIDBytes)
		if err != nil {
			return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}, "invalid_run_id"
		}
		runID = parsed
	}
	if rawKind, ok := args["event_kind"]; ok {
		var parsed string
		if err := json.Unmarshal(rawKind, &parsed); err != nil {
			return nil, &rpcError{Code: rpcErrInvalidParams, Message: "event_kind must be a string"}, "invalid_event_kind"
		}
		switch parsed {
		case repository.MemoryTraceEventRetrieved,
			repository.MemoryTraceEventInjected,
			repository.MemoryTraceEventSuppressed,
			repository.MemoryTraceEventExtracted:
			eventKind = parsed
		default:
			return nil, &rpcError{Code: rpcErrInvalidParams, Message: "event_kind must be one of retrieved, injected, suppressed, or extracted"}, "invalid_event_kind"
		}
	}
	limit := defaultTracesLimit
	if rawLimit, ok := args["limit"]; ok {
		parsed, err := parseStrictIntArg("limit", rawLimit, 1, maxTracesLimit)
		if err != nil {
			return nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}, "invalid_limit"
		}
		limit = parsed
	}

	if sessionID != "" && !client.AllowsSession(sessionID) {
		return toolErrorResult("session is not permitted for this client"), nil, "session_not_permitted"
	}

	rows, err := s.repo.ListInboundMCPClientMemoryTraces(ctx, client.ClientID, client.AllowedSessionIDs, repository.ListMemoryTracesInput{
		SessionID: sessionID,
		RunID:     runID,
		EventKind: eventKind,
		Limit:     limit + 1,
	})
	if err != nil {
		return toolErrorResult("could not read memory traces"), nil, "traces_read_failed"
	}

	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}

	entries := make([]map[string]any, 0, len(rows))
	for _, tr := range rows {
		entries = append(entries, projectInboundMemoryTrace(tr))
	}

	traces, truncated, summaryText := buildBoundedMemoryTracesPayload(entries, hasMore, effectiveResponseBudget(client))
	return toolSuccessResult(summaryText, map[string]any{
		"traces":    traces,
		"truncated": truncated,
	}), nil, ""
}

// projectInboundMemoryTrace returns strictly content-free MEM-012 metadata.
// Suppressed traces omit note/candidate/revision/message/evidence IDs so
// external MCP clients cannot probe for the existence of local_only beliefs or
// private conversation records.
func projectInboundMemoryTrace(tr repository.MemoryTrace) map[string]any {
	entry := map[string]any{
		"trace_id":         tr.TraceID,
		"session_id":       tr.SessionID,
		"run_id":           tr.RunID,
		"event_kind":       tr.EventKind,
		"source_kind":      tr.SourceKind,
		"reason":           tr.Reason,
		"score_bucket":     tr.ScoreBucket,
		"rank":             tr.Rank,
		"target_tier":      tr.TargetTier,
		"destination_kind": tr.DestinationKind,
		"created_at":       tr.CreatedAt,
	}
	if tr.EventKind != repository.MemoryTraceEventSuppressed {
		if tr.NoteID != "" {
			entry["note_id"] = tr.NoteID
		}
		if tr.CandidateID != "" {
			entry["candidate_id"] = tr.CandidateID
		}
		if tr.RevisionID != "" {
			entry["revision_id"] = tr.RevisionID
		}
		if tr.Sensitivity != "" {
			entry["sensitivity"] = tr.Sensitivity
		}
	}
	return entry
}

func buildBoundedMemoryTracesPayload(entries []map[string]any, hasMore bool, maxBytes int) ([]map[string]any, bool, string) {
	kept := make([]map[string]any, 0, len(entries))
	truncated := hasMore
	for i, entry := range entries {
		trial := append(append([]map[string]any(nil), kept...), entry)
		_, total := encodedToolResultBytes(map[string]any{
			"traces":    trial,
			"truncated": truncated || i < len(entries)-1,
		})
		if total <= maxBytes {
			kept = trial
			continue
		}
		truncated = true
		break
	}
	summary := marshalCompactJSON(map[string]any{
		"traces":    kept,
		"truncated": truncated,
	})
	return kept, truncated, summary
}
