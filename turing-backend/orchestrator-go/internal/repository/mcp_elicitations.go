package repository

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/mcpwire"
)

const (
	MCPElicitationModeInlineMRTR   = "inline_mrtr"
	MCPElicitationModeDeferredTask = "deferred_task"
	MCPElicitationModeInlineTask   = "inline_task"

	MCPElicitationStatusPending   = "pending"
	MCPElicitationStatusSubmitted = "submitted"
	MCPElicitationStatusDeclined  = "declined"
	MCPElicitationStatusCancelled = "cancelled"
	MCPElicitationStatusExpired   = "expired"
	MCPElicitationStatusFailed    = "failed"

	// MCPDeferredStatusWaitingInput is the public projected state for a
	// deferred remote MCP operation that currently has a pending MCPP-007 form
	// elicitation waiting on the user.
	MCPDeferredStatusWaitingInput = "waiting_input"
)

var (
	ErrMCPElicitationNotFound       = errors.New("MCP elicitation request not found")
	ErrMCPElicitationNotPending     = errors.New("MCP elicitation request is no longer pending")
	ErrMCPElicitationExpired        = errors.New("MCP elicitation request has expired")
	ErrMCPElicitationRoundsExceeded = errors.New("MCP elicitation exceeded maximum allowed rounds")
	ErrMCPElicitationDuplicateKey   = errors.New("MCP elicitation repeated an already-seen input key")
	ErrMCPElicitationCustodyRevoked = errors.New("MCP elicitation authorization or destination changed")
)

// MCPElicitationRecord is the durable orchestrator record for one MCP
// 2026-07-28 user-answered form or opt-in URL-mode elicitation (MCPP-007).
// SealedRequestState is populated ONLY by internal custody reads and MUST
// NEVER be surfaced in logs, events, chat, audit logs, or public RPCs.
// SealedTargetURL holds the sealed HTTPS URL for pending URL-mode requests
// and is purged to NULL on every terminal transition.
type MCPElicitationRecord struct {
	ID                        string
	SessionID                 string
	SessionDeletionGeneration int64
	RunID                     string
	ToolCallID                string
	DispatchAttemptID         string
	OperationID               string
	Mode                      string
	ElicitationMode           string
	TargetHost                string
	ExternalElicitationID     string
	RoundNumber               int
	MCPServerID               string
	ServerName                string
	ToolName                  string
	PinnedEndpoint            string
	PinnedEndpointHost        string
	CredentialGeneration      string
	InputKeys                 []string
	Requests                  []mcpwire.ElicitationFormRequest
	SealedRequestState        []byte
	SealedTargetURL           []byte
	HasRequestState           bool
	Status                    string
	ResolutionAction          string
	ResolutionNote            string
	DisclosureSummary         string
	CreatedAt                 string
	CreatedAtNS               int64
	UpdatedAt                 string
	ExpiresAt                 string
	ExpiresAtNS               int64
	ResolvedAt                string
}

// EffectiveElicitationMode returns "url" for URL-mode records and "form"
// otherwise.
func (r MCPElicitationRecord) EffectiveElicitationMode() string {
	if r.ElicitationMode == mcpwire.ElicitationModeURL {
		return mcpwire.ElicitationModeURL
	}
	return mcpwire.ElicitationModeForm
}

type CreateMCPElicitationInput struct {
	ElicitationID         string
	RunID                 string
	ToolCallID            string
	DispatchAttemptID     string
	OperationID           string
	Mode                  string
	ElicitationMode       string
	TargetHost            string
	ExternalElicitationID string
	RoundNumber           int
	MCPServerID           string
	ServerName            string
	ToolName              string
	PinnedEndpoint        string
	PinnedEndpointHost    string
	CredentialGeneration  [32]byte
	Requests              []mcpwire.ElicitationFormRequest
	SealedRequestState    []byte
	SealedTargetURL       []byte
	HasRequestState       bool
	ExpiresAt             time.Time
	Now                   time.Time
}

type MCPElicitationTransitionResult struct {
	Elicitation MCPElicitationRecord
	Events      []Event
}

type MCPElicitationCustodyCheck struct {
	Authorized      bool
	SessionDeleting bool
	Expired         bool
	RevokeCode      string
	Elicitation     MCPElicitationRecord
	Operation       MCPDeferredOperation
	Server          MCPServerRecord
}

type ResolveMCPElicitationInput struct {
	ElicitationID    string
	Status           string
	ResolutionAction string
	ResolutionNote   string
	Now              time.Time
}

// MCPElicitationDisclosureSummary builds the explicit orchestrator-authored
// egress disclosure shown to the user before submitting form answers.
func MCPElicitationDisclosureSummary(serverName, toolName, endpointHost string, fieldCount int) string {
	fieldWord := "fields"
	if fieldCount == 1 {
		fieldWord = "field"
	}
	host := endpointHost
	if host == "" {
		host = "the configured endpoint"
	}
	return fmt.Sprintf(
		"Submitting sends your form answers (%d %s) to MCP server %q at %s for safe tool %s. Review every value carefully before submitting, or decline to send no form data.",
		fieldCount, fieldWord, serverName, host, toolName,
	)
}

// MCPElicitationURLDisclosureSummary builds the explicit orchestrator-authored
// security disclosure for a URL-mode elicitation. Names ONLY the verified ASCII
// target host and server metadata — NEVER the raw URL or query parameters.
func MCPElicitationURLDisclosureSummary(serverName, toolName, endpointHost, targetHost string) string {
	mcpHost := endpointHost
	if mcpHost == "" {
		mcpHost = "the configured endpoint"
	}
	return fmt.Sprintf(
		"MCP server %q (%s) asks you to open an external HTTPS page on %s in your browser for safe tool %s. Turing will never open this link automatically. Review the destination host carefully before opening, then confirm completion or decline.",
		serverName, mcpHost, targetHost, toolName,
	)
}

func mcpElicitationSelect(sealedStateExpr, sealedURLExpr string) string {
	return `
	SELECT e.id, e.session_id, e.session_deletion_generation, e.run_id,
		e.tool_call_id, e.dispatch_attempt_id, COALESCE(e.operation_id, ''),
		e.mode, e.elicitation_mode, e.target_host, e.external_elicitation_id,
		e.round_number, e.mcp_server_id, e.server_name, e.tool_name,
		e.pinned_endpoint, e.pinned_endpoint_host, e.credential_generation,
		e.input_keys_json, e.requests_json, ` + sealedStateExpr + `, ` + sealedURLExpr + `, e.has_request_state,
		e.status, e.resolution_action, e.resolution_note, e.disclosure_summary,
		e.created_at, e.created_at_ns, e.updated_at, e.expires_at, e.expires_at_ns,
		COALESCE(e.resolved_at, '')
	FROM mcp_elicitation_requests e`
}

var (
	mcpElicitationPublicSelect   = mcpElicitationSelect("NULL", "CASE WHEN e.status = 'pending' THEN e.sealed_target_url ELSE NULL END")
	mcpElicitationInternalSelect = mcpElicitationSelect("e.sealed_request_state", "e.sealed_target_url")
)

func scanMCPElicitation(scan func(...any) error) (MCPElicitationRecord, error) {
	var rec MCPElicitationRecord
	var keysJSON, requestsJSON string
	var sealed, sealedURL []byte
	if err := scan(
		&rec.ID, &rec.SessionID, &rec.SessionDeletionGeneration, &rec.RunID,
		&rec.ToolCallID, &rec.DispatchAttemptID, &rec.OperationID,
		&rec.Mode, &rec.ElicitationMode, &rec.TargetHost, &rec.ExternalElicitationID,
		&rec.RoundNumber, &rec.MCPServerID, &rec.ServerName, &rec.ToolName,
		&rec.PinnedEndpoint, &rec.PinnedEndpointHost, &rec.CredentialGeneration,
		&keysJSON, &requestsJSON, &sealed, &sealedURL, &rec.HasRequestState,
		&rec.Status, &rec.ResolutionAction, &rec.ResolutionNote, &rec.DisclosureSummary,
		&rec.CreatedAt, &rec.CreatedAtNS, &rec.UpdatedAt, &rec.ExpiresAt, &rec.ExpiresAtNS,
		&rec.ResolvedAt,
	); err != nil {
		return MCPElicitationRecord{}, err
	}
	if len(sealed) > 0 {
		rec.SealedRequestState = append([]byte(nil), sealed...)
	}
	if len(sealedURL) > 0 {
		rec.SealedTargetURL = append([]byte(nil), sealedURL...)
	}
	if err := json.Unmarshal([]byte(keysJSON), &rec.InputKeys); err != nil {
		return MCPElicitationRecord{}, err
	}
	if err := json.Unmarshal([]byte(requestsJSON), &rec.Requests); err != nil {
		return MCPElicitationRecord{}, err
	}
	return rec, nil
}

func mcpElicitationEventPayload(rec MCPElicitationRecord) map[string]any {
	payload := map[string]any{
		"elicitationId":     rec.ID,
		"runId":             rec.RunID,
		"serverId":          rec.MCPServerID,
		"serverName":        rec.ServerName,
		"toolName":          rec.ToolName,
		"endpointHost":      rec.PinnedEndpointHost,
		"mode":              rec.Mode,
		"elicitationMode":   rec.EffectiveElicitationMode(),
		"roundNumber":       rec.RoundNumber,
		"maxRounds":         mcpwire.MaxElicitationRounds,
		"status":            rec.Status,
		"disclosureSummary": rec.DisclosureSummary,
		"createdAt":         rec.CreatedAt,
		"updatedAt":         rec.UpdatedAt,
		"expiresAt":         rec.ExpiresAt,
	}
	if rec.TargetHost != "" {
		payload["targetHost"] = rec.TargetHost
	}
	if rec.OperationID != "" {
		payload["operationId"] = rec.OperationID
	}
	if rec.ResolutionAction != "" {
		payload["resolutionAction"] = rec.ResolutionAction
	}
	if rec.ResolutionNote != "" {
		payload["resolutionNote"] = rec.ResolutionNote
	}
	if rec.ResolvedAt != "" {
		payload["resolvedAt"] = rec.ResolvedAt
	}
	return payload
}

// CreateMCPElicitation durably persists a pending MCPP-007 form elicitation
// request after re-verifying safe-only policy, destination/credential pinning,
// session liveness, round caps, and (for deferred tasks) key deduplication in
// one transaction.
func (r *Repository) CreateMCPElicitation(ctx context.Context, input CreateMCPElicitationInput) (MCPElicitationTransitionResult, error) {
	if input.ElicitationID == "" || input.RunID == "" || input.MCPServerID == "" || input.ServerName == "" || input.ToolName == "" || input.PinnedEndpoint == "" {
		return MCPElicitationTransitionResult{}, errors.New("elicitation id, run, server, tool, and pinned endpoint are required")
	}
	if input.RoundNumber < 1 || input.RoundNumber > mcpwire.MaxElicitationRounds {
		return MCPElicitationTransitionResult{}, ErrMCPElicitationRoundsExceeded
	}
	if len(input.Requests) == 0 {
		return MCPElicitationTransitionResult{}, errors.New("elicitation must contain at least one form prompt")
	}
	switch input.Mode {
	case MCPElicitationModeInlineMRTR, MCPElicitationModeDeferredTask, MCPElicitationModeInlineTask:
	default:
		return MCPElicitationTransitionResult{}, fmt.Errorf("invalid elicitation mode %q", input.Mode)
	}
	if input.Mode == MCPElicitationModeDeferredTask && input.OperationID == "" {
		return MCPElicitationTransitionResult{}, errors.New("deferred_task elicitation requires operation_id")
	}
	elicitMode := input.ElicitationMode
	if elicitMode == "" {
		elicitMode = mcpwire.ElicitationModeForm
	}
	switch elicitMode {
	case mcpwire.ElicitationModeForm:
	case mcpwire.ElicitationModeURL:
		if input.TargetHost == "" || len(input.SealedTargetURL) == 0 || len(input.Requests) != 1 {
			return MCPElicitationTransitionResult{}, errors.New("url-mode elicitation requires single prompt, verified target_host, and sealed target_url")
		}
	default:
		return MCPElicitationTransitionResult{}, fmt.Errorf("invalid elicitation interaction mode %q", elicitMode)
	}

	inputKeys := mcpwire.ElicitationRequestKeys(input.Requests)
	keysJSON, err := json.Marshal(inputKeys)
	if err != nil {
		return MCPElicitationTransitionResult{}, err
	}
	sanitizedRequests := make([]mcpwire.ElicitationFormRequest, len(input.Requests))
	for i, req := range input.Requests {
		req.URL = ""
		sanitizedRequests[i] = req
	}
	requestsJSON, err := json.Marshal(sanitizedRequests)
	if err != nil {
		return MCPElicitationTransitionResult{}, err
	}

	var disclosure string
	if elicitMode == mcpwire.ElicitationModeURL {
		disclosure = MCPElicitationURLDisclosureSummary(input.ServerName, input.ToolName, input.PinnedEndpointHost, input.TargetHost)
	} else {
		fieldCount := 0
		for _, req := range input.Requests {
			fieldCount += len(req.Fields)
		}
		disclosure = MCPElicitationDisclosureSummary(input.ServerName, input.ToolName, input.PinnedEndpointHost, fieldCount)
	}

	nowTime := input.Now.UTC()
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	expiresAt := input.ExpiresAt.UTC()
	if expiresAt.IsZero() || !expiresAt.After(nowTime) {
		expiresAt = nowTime.Add(5 * time.Minute)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return MCPElicitationTransitionResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var sessionID, traceID, sessionKind, deletionState, runStatus, triggerOrigin string
	var unattended, channelOrExternal bool
	err = tx.QueryRowContext(ctx, `
		SELECT r.session_id, r.trace_id, r.status, s.kind, s.deletion_state, j.unattended,
			r.trigger_origin,
			CASE
				WHEN r.trigger_origin <> 'chat' THEN 1
				WHEN EXISTS (SELECT 1 FROM channel_inbound_events cie WHERE cie.run_id = r.id) THEN 1
				WHEN COALESCE(json_extract(j.payload_json, '$.triggerOrigin'), '') NOT IN ('', 'chat') THEN 1
				WHEN COALESCE(json_extract(j.payload_json, '$.memoryDestination.destinationKind'), '') IN ('channel', 'mcp_export', 'a2a') THEN 1
				ELSE 0
			END
		FROM agent_runs r
		JOIN sessions s ON s.id = r.session_id
		JOIN jobs j ON j.run_id = r.id
		WHERE r.id = ?`, input.RunID).
		Scan(&sessionID, &traceID, &runStatus, &sessionKind, &deletionState, &unattended, &triggerOrigin, &channelOrExternal)
	if errors.Is(err, sql.ErrNoRows) {
		return MCPElicitationTransitionResult{}, ErrMCPElicitationCustodyRevoked
	}
	if err != nil {
		return MCPElicitationTransitionResult{}, err
	}
	if sessionKind != "chat" || deletionState != "active" || unattended || triggerOrigin != RunTriggerOriginChat || channelOrExternal {
		return MCPElicitationTransitionResult{}, ErrMCPElicitationCustodyRevoked
	}
	if runStatus == lifecycleFailed || runStatus == lifecycleCancelled {
		return MCPElicitationTransitionResult{}, ErrMCPElicitationCustodyRevoked
	}
	if input.Mode != MCPElicitationModeDeferredTask && runStatus == lifecycleCompleted {
		return MCPElicitationTransitionResult{}, ErrMCPElicitationCustodyRevoked
	}

	deletionGen, err := sessionDeletionGeneration(ctx, tx, sessionID)
	if err != nil {
		return MCPElicitationTransitionResult{}, err
	}

	// Enforce server enablement, pinned endpoint, credential generation, and
	// SAFE-ONLY (non-mutating) tool policy inside the write transaction.
	credGen, currentURL, serverEnabled, err := mcpServerCredentialGenerationTx(ctx, tx, input.MCPServerID)
	if err != nil {
		return MCPElicitationTransitionResult{}, err
	}
	if !serverEnabled || currentURL != input.PinnedEndpoint || credGen != input.CredentialGeneration {
		return MCPElicitationTransitionResult{}, ErrMCPElicitationCustodyRevoked
	}
	var toolSafe bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM tools
			WHERE mcp_server_id = ? AND tool_name = ? AND present = 1 AND enabled = 1 AND policy = 'safe'
		)`, input.MCPServerID, input.ToolName).Scan(&toolSafe); err != nil {
		return MCPElicitationTransitionResult{}, err
	}
	if !toolSafe {
		return MCPElicitationTransitionResult{}, mcpwire.ErrElicitationMutatingToolRefused
	}

	var opParam any
	if input.OperationID != "" {
		opParam = input.OperationID
		var opStatus, opParentRunID, opExpectedPolicy string
		var opDeadlineNS int64
		err := tx.QueryRowContext(ctx, `
			SELECT status, parent_run_id, expected_policy, deadline_at_ns
			FROM mcp_deferred_operations
			WHERE id = ?`, input.OperationID).
			Scan(&opStatus, &opParentRunID, &opExpectedPolicy, &opDeadlineNS)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && (opParentRunID != input.RunID || opExpectedPolicy != "safe" ||
			(opStatus != MCPDeferredStatusPending && opStatus != MCPDeferredStatusWorking))) {
			return MCPElicitationTransitionResult{}, ErrMCPElicitationCustodyRevoked
		}
		if err != nil {
			return MCPElicitationTransitionResult{}, err
		}
		if opDeadlineNS < expiresAt.UnixNano() {
			expiresAt = time.Unix(0, opDeadlineNS).UTC()
		}
		if !expiresAt.After(nowTime) {
			return MCPElicitationTransitionResult{}, ErrMCPElicitationExpired
		}
		for _, key := range inputKeys {
			var seen bool
			if err := tx.QueryRowContext(ctx,
				`SELECT EXISTS(SELECT 1 FROM mcp_elicitation_seen_keys WHERE operation_id = ? AND input_key = ?)`,
				input.OperationID, key).Scan(&seen); err != nil {
				return MCPElicitationTransitionResult{}, err
			}
			if seen {
				return MCPElicitationTransitionResult{}, ErrMCPElicitationDuplicateKey
			}
		}
	}

	// Count prior rounds across the entire logical tool call (sharing one
	// MaxElicitationRounds cap even if a server switches from MRTR to a
	// deferred or inline task mid-call).
	priorRounds, err := countPriorElicitationRoundsTx(ctx, tx, input.RunID, input.ToolCallID, input.OperationID)
	if err != nil {
		return MCPElicitationTransitionResult{}, err
	}
	if priorRounds >= mcpwire.MaxElicitationRounds {
		return MCPElicitationTransitionResult{}, ErrMCPElicitationRoundsExceeded
	}
	effectiveRound := priorRounds + 1
	if input.RoundNumber > effectiveRound {
		effectiveRound = input.RoundNumber
	}
	if effectiveRound > mcpwire.MaxElicitationRounds {
		return MCPElicitationTransitionResult{}, ErrMCPElicitationRoundsExceeded
	}

	ts := FormatTimestamp(nowTime)
	expiresStr := FormatTimestamp(expiresAt)
	credGenHex := hex.EncodeToString(input.CredentialGeneration[:])
	var sealedParam any
	if len(input.SealedRequestState) > 0 {
		sealedParam = input.SealedRequestState
	}
	var sealedURLParam any
	if len(input.SealedTargetURL) > 0 {
		sealedURLParam = input.SealedTargetURL
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO mcp_elicitation_requests (
			id, session_id, session_deletion_generation, run_id, tool_call_id,
			dispatch_attempt_id, operation_id, mode, elicitation_mode,
			target_host, external_elicitation_id, round_number,
			mcp_server_id, server_name, tool_name,
			pinned_endpoint, pinned_endpoint_host, credential_generation,
			input_keys_json, requests_json, sealed_request_state, sealed_target_url, has_request_state,
			status, resolution_action, resolution_note, disclosure_summary,
			created_at, created_at_ns, updated_at, expires_at, expires_at_ns
		) VALUES (
			?, ?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?,
			?, ?, ?,
			?, ?, ?,
			?, ?, ?, ?, ?,
			'pending', '', '', ?,
			?, ?, ?, ?, ?
		)`,
		input.ElicitationID, sessionID, deletionGen, input.RunID, input.ToolCallID,
		input.DispatchAttemptID, opParam, input.Mode, elicitMode,
		input.TargetHost, input.ExternalElicitationID, effectiveRound,
		input.MCPServerID, input.ServerName, input.ToolName,
		input.PinnedEndpoint, input.PinnedEndpointHost, credGenHex,
		string(keysJSON), string(requestsJSON), sealedParam, sealedURLParam, input.HasRequestState,
		disclosure,
		ts, nowTime.UnixNano(), ts, expiresStr, expiresAt.UnixNano(),
	); err != nil {
		return MCPElicitationTransitionResult{}, err
	}

	if input.OperationID != "" {
		for _, key := range inputKeys {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO mcp_elicitation_seen_keys (operation_id, input_key, elicitation_id, created_at)
				VALUES (?, ?, ?, ?)`,
				input.OperationID, key, input.ElicitationID, ts); err != nil {
				return MCPElicitationTransitionResult{}, err
			}
		}
	}

	rec, err := scanMCPElicitation(tx.QueryRowContext(ctx,
		mcpElicitationPublicSelect+` WHERE e.id = ?`, input.ElicitationID).Scan)
	if err != nil {
		return MCPElicitationTransitionResult{}, err
	}

	payloadJSON, err := json.Marshal(mcpElicitationEventPayload(rec))
	if err != nil {
		return MCPElicitationTransitionResult{}, err
	}
	reqEvent, err := appendRunEventTx(ctx, tx, sessionID, input.RunID, traceID,
		"mcp.elicitation.requested", string(payloadJSON), ts)
	if err != nil {
		return MCPElicitationTransitionResult{}, err
	}
	events := []Event{reqEvent}

	if input.OperationID != "" {
		op, opErr := scanMCPDeferredOperation(tx.QueryRowContext(ctx,
			mcpDeferredOperationPublicSelect+` WHERE op.id = ?`, input.OperationID).Scan)
		if opErr != nil {
			return MCPElicitationTransitionResult{}, opErr
		}
		opPayload, mErr := json.Marshal(mcpOperationEventPayload(op))
		if mErr != nil {
			return MCPElicitationTransitionResult{}, mErr
		}
		opEv, evErr := appendRunEventTx(ctx, tx, sessionID, input.RunID, traceID,
			"mcp.operation.updated", string(opPayload), ts)
		if evErr != nil {
			return MCPElicitationTransitionResult{}, evErr
		}
		events = append(events, opEv)
	}

	if err := tx.Commit(); err != nil {
		return MCPElicitationTransitionResult{}, err
	}
	return MCPElicitationTransitionResult{Elicitation: rec, Events: events}, nil
}

func countPriorElicitationRoundsTx(ctx context.Context, q rowQuerier, runID, toolCallID, operationID string) (int, error) {
	var count int
	switch {
	case toolCallID != "" && operationID != "":
		err := q.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM mcp_elicitation_requests
			WHERE operation_id = ? OR (run_id = ? AND tool_call_id = ?)`,
			operationID, runID, toolCallID).Scan(&count)
		return count, err
	case operationID != "":
		err := q.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM mcp_elicitation_requests WHERE operation_id = ?`,
			operationID).Scan(&count)
		return count, err
	case toolCallID != "":
		err := q.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM mcp_elicitation_requests WHERE run_id = ? AND tool_call_id = ?`,
			runID, toolCallID).Scan(&count)
		return count, err
	default:
		return 0, nil
	}
}

// ListPendingMCPElicitations returns unexpired pending form elicitation
// requests for active chat sessions (optionally filtered to one session_id),
// omitting sealed_request_state.
func (r *Repository) ListPendingMCPElicitations(ctx context.Context, sessionID string, nowTime time.Time) ([]MCPElicitationRecord, error) {
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if sessionID != "" {
		var kind string
		err = tx.QueryRowContext(ctx,
			`SELECT kind FROM sessions WHERE id = ? AND deletion_state = 'active'`, sessionID).Scan(&kind)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && kind != "chat") {
			return nil, ErrSessionNotFound
		}
		if err != nil {
			return nil, err
		}
	}

	query := mcpElicitationPublicSelect + `
		JOIN sessions s ON s.id = e.session_id AND s.deletion_state = 'active' AND s.kind = 'chat'
		WHERE e.status = 'pending'
			AND e.expires_at_ns > ?`
	args := []any{nowTime.UTC().UnixNano()}
	if sessionID != "" {
		query += ` AND e.session_id = ?`
		args = append(args, sessionID)
	}
	query += ` ORDER BY e.created_at_ns ASC, e.id ASC`

	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]MCPElicitationRecord, 0)
	for rows.Next() {
		rec, err := scanMCPElicitation(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, tx.Commit()
}

// GetMCPElicitation returns one public form elicitation record (never
// containing sealed_request_state) if its owning chat session is active.
func (r *Repository) GetMCPElicitation(ctx context.Context, elicitationID string) (MCPElicitationRecord, error) {
	rec, err := scanMCPElicitation(r.db.QueryRowContext(ctx, mcpElicitationPublicSelect+`
		JOIN sessions s ON s.id = e.session_id AND s.deletion_state = 'active' AND s.kind = 'chat'
		WHERE e.id = ?`, elicitationID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return MCPElicitationRecord{}, ErrMCPElicitationNotFound
	}
	return rec, err
}

// SeenKeysWithStatusForMCPDeferredOperation returns each inputRequests key
// previously presented for operationID mapped to the current status of the
// elicitation that owns it (e.g. "submitted", "declined", "expired", "failed").
func (r *Repository) SeenKeysWithStatusForMCPDeferredOperation(ctx context.Context, operationID string) (map[string]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT k.input_key, e.status
		FROM mcp_elicitation_seen_keys k
		JOIN mcp_elicitation_requests e ON e.id = k.elicitation_id
		WHERE k.operation_id = ?`, operationID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	seen := map[string]string{}
	for rows.Next() {
		var key, st string
		if err := rows.Scan(&key, &st); err != nil {
			return nil, err
		}
		seen[key] = st
	}
	return seen, rows.Err()
}

// PendingMCPElicitationForOperation returns the active pending elicitation for
// operationID, if any.
func (r *Repository) PendingMCPElicitationForOperation(ctx context.Context, operationID string) (MCPElicitationRecord, bool, error) {
	rec, err := scanMCPElicitation(r.db.QueryRowContext(ctx, mcpElicitationPublicSelect+`
		WHERE e.operation_id = ? AND e.status = 'pending'`, operationID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return MCPElicitationRecord{}, false, nil
	}
	if err != nil {
		return MCPElicitationRecord{}, false, err
	}
	return rec, true, nil
}

// CountMCPElicitationsForCall counts prior elicitation rounds across the
// entire logical tool call (both MRTR and deferred/inline task rounds).
func (r *Repository) CountMCPElicitationsForCall(ctx context.Context, runID, toolCallID, operationID string) (int, error) {
	return countPriorElicitationRoundsTx(ctx, r.db, runID, toolCallID, operationID)
}

// VerifyMCPElicitationCustody checks every destination-binding, credential,
// safe-policy, liveness, expiry, and session-deletion invariant in one read
// transaction BEFORE accepting a user's form answers or dispatching any
// continuation / tasks/update request.
func (r *Repository) VerifyMCPElicitationCustody(
	ctx context.Context,
	elicitationID string,
	nowTime time.Time,
) (MCPElicitationCustodyCheck, error) {
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return MCPElicitationCustodyCheck{}, err
	}
	defer func() { _ = tx.Rollback() }()

	rec, err := scanMCPElicitation(tx.QueryRowContext(ctx,
		mcpElicitationInternalSelect+` WHERE e.id = ?`, elicitationID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return MCPElicitationCustodyCheck{}, ErrMCPElicitationNotFound
	}
	if err != nil {
		return MCPElicitationCustodyCheck{}, err
	}

	var sessionDeletionState, sessionKind string
	var currentGen int64
	err = tx.QueryRowContext(ctx, `
		SELECT s.deletion_state, s.kind,
			COALESCE((SELECT lifecycle_version FROM session_deletions WHERE session_id = s.id), 0)
		FROM sessions s WHERE s.id = ?`, rec.SessionID).Scan(&sessionDeletionState, &sessionKind, &currentGen)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && (sessionDeletionState != "active" || sessionKind != "chat" || currentGen != rec.SessionDeletionGeneration)) {
		return MCPElicitationCustodyCheck{Elicitation: rec, SessionDeleting: true, RevokeCode: "session_withdrawn"}, tx.Commit()
	}
	if err != nil {
		return MCPElicitationCustodyCheck{}, err
	}

	if rec.Status != MCPElicitationStatusPending {
		return MCPElicitationCustodyCheck{Elicitation: rec, RevokeCode: "not_pending"}, tx.Commit()
	}
	if nowTime.UTC().UnixNano() >= rec.ExpiresAtNS {
		return MCPElicitationCustodyCheck{Elicitation: rec, Expired: true, RevokeCode: "elicitation_expired"}, tx.Commit()
	}

	var runStatus, triggerOrigin string
	var channelOrExternal bool
	err = tx.QueryRowContext(ctx, `
		SELECT r.status, r.trigger_origin,
			CASE
				WHEN r.trigger_origin <> 'chat' THEN 1
				WHEN EXISTS (SELECT 1 FROM channel_inbound_events cie WHERE cie.run_id = r.id) THEN 1
				WHEN COALESCE(json_extract(j.payload_json, '$.triggerOrigin'), '') NOT IN ('', 'chat') THEN 1
				WHEN COALESCE(json_extract(j.payload_json, '$.memoryDestination.destinationKind'), '') IN ('channel', 'mcp_export', 'a2a') THEN 1
				ELSE 0
			END
		FROM agent_runs r
		LEFT JOIN jobs j ON j.run_id = r.id
		WHERE r.id = ?`, rec.RunID).Scan(&runStatus, &triggerOrigin, &channelOrExternal)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && (runStatus == lifecycleFailed || runStatus == lifecycleCancelled)) {
		return MCPElicitationCustodyCheck{Elicitation: rec, RevokeCode: "parent_run_ended"}, tx.Commit()
	}
	if err != nil {
		return MCPElicitationCustodyCheck{}, err
	}
	if triggerOrigin != RunTriggerOriginChat || channelOrExternal {
		return MCPElicitationCustodyCheck{Elicitation: rec, RevokeCode: "channel_or_external_run_refused"}, tx.Commit()
	}
	if rec.Mode != MCPElicitationModeDeferredTask {
		if runStatus == lifecycleCompleted {
			return MCPElicitationCustodyCheck{Elicitation: rec, RevokeCode: "parent_run_ended"}, tx.Commit()
		}
		if rec.DispatchAttemptID != "" {
			if current, err := delegationAssignmentCurrent(ctx, tx, rec.RunID, rec.DispatchAttemptID); err != nil || !current {
				return MCPElicitationCustodyCheck{Elicitation: rec, RevokeCode: "assignment_fenced"}, tx.Commit()
			}
		}
	}

	var op MCPDeferredOperation
	if rec.Mode == MCPElicitationModeDeferredTask {
		op, err = scanMCPDeferredOperation(tx.QueryRowContext(ctx,
			mcpDeferredOperationInternalSelect+` WHERE op.id = ?`, rec.OperationID).Scan)
		if errors.Is(err, sql.ErrNoRows) {
			return MCPElicitationCustodyCheck{Elicitation: rec, RevokeCode: "operation_missing"}, tx.Commit()
		}
		if err != nil {
			return MCPElicitationCustodyCheck{}, err
		}
		if op.Status != MCPDeferredStatusPending && op.Status != MCPDeferredStatusWorking {
			return MCPElicitationCustodyCheck{Elicitation: rec, Operation: op, RevokeCode: "operation_not_active"}, tx.Commit()
		}
		if !op.AllowsMethod(mcpwire.MethodTasksUpdate) {
			return MCPElicitationCustodyCheck{Elicitation: rec, Operation: op, RevokeCode: "authorization_revoked"}, tx.Commit()
		}
		if nowTime.UTC().UnixNano() >= op.DeadlineAtNS {
			return MCPElicitationCustodyCheck{Elicitation: rec, Operation: op, Expired: true, RevokeCode: "deadline_exceeded"}, tx.Commit()
		}
	}

	server, err := mcpServerByID(ctx, tx, rec.MCPServerID)
	if errors.Is(err, sql.ErrNoRows) {
		return MCPElicitationCustodyCheck{Elicitation: rec, Operation: op, RevokeCode: "mcp_server_revoked"}, tx.Commit()
	}
	if err != nil {
		return MCPElicitationCustodyCheck{}, err
	}
	credGen, currentURL, serverEnabled, err := mcpServerCredentialGenerationTx(ctx, tx, rec.MCPServerID)
	if err != nil {
		return MCPElicitationCustodyCheck{}, err
	}
	if !serverEnabled || currentURL != rec.PinnedEndpoint || hex.EncodeToString(credGen[:]) != rec.CredentialGeneration {
		return MCPElicitationCustodyCheck{Elicitation: rec, Operation: op, Server: server, RevokeCode: "destination_or_credential_drift"}, tx.Commit()
	}

	var toolSafe bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM tools
			WHERE mcp_server_id = ? AND tool_name = ? AND present = 1 AND enabled = 1 AND policy = 'safe'
		)`, rec.MCPServerID, rec.ToolName).Scan(&toolSafe); err != nil {
		return MCPElicitationCustodyCheck{}, err
	}
	if !toolSafe {
		return MCPElicitationCustodyCheck{Elicitation: rec, Operation: op, Server: server, RevokeCode: "tool_policy_changed"}, tx.Commit()
	}

	if server.Tier == MCPServerTierRemoteURL {
		allowed, err := runAllowsRemoteMCPTx(ctx, tx, rec.RunID, rec.ServerName, currentURL, rec.ToolName, rec.Mode == MCPElicitationModeDeferredTask)
		if err != nil {
			return MCPElicitationCustodyCheck{}, err
		}
		if !allowed {
			return MCPElicitationCustodyCheck{Elicitation: rec, Operation: op, Server: server, RevokeCode: "egress_revoked"}, tx.Commit()
		}
	}

	return MCPElicitationCustodyCheck{
		Authorized:  true,
		Elicitation: rec,
		Operation:   op,
		Server:      server,
	}, tx.Commit()
}

// terminalizeMCPElicitationTx is the single guarded writer that transitions a
// pending elicitation row to a terminal status, purges sealed_request_state,
// and appends mcp.elicitation.resolved (plus mcp.operation.updated for active
// deferred operations when emitOpUpdate is true), propagating all errors.
func terminalizeMCPElicitationTx(
	ctx context.Context,
	tx *sql.Tx,
	rec MCPElicitationRecord,
	nextStatus string,
	action string,
	note string,
	ts string,
	emitOpUpdate bool,
) (MCPElicitationRecord, []Event, bool, error) {
	res, err := tx.ExecContext(ctx, `
		UPDATE mcp_elicitation_requests
		SET status = ?,
			resolution_action = ?,
			resolution_note = ?,
			sealed_request_state = NULL,
			sealed_target_url = NULL,
			updated_at = ?,
			resolved_at = ?
		WHERE id = ? AND status = 'pending'`,
		nextStatus, action, note, ts, ts, rec.ID)
	if err != nil {
		return MCPElicitationRecord{}, nil, false, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return MCPElicitationRecord{}, nil, false, err
	}
	if affected == 0 {
		return rec, nil, false, nil
	}
	updated, err := scanMCPElicitation(tx.QueryRowContext(ctx,
		mcpElicitationPublicSelect+` WHERE e.id = ?`, rec.ID).Scan)
	if err != nil {
		return MCPElicitationRecord{}, nil, false, err
	}
	active, traceID, err := deferredOpSessionActiveTx(ctx, tx, rec.SessionID, rec.RunID, rec.SessionDeletionGeneration)
	if err != nil {
		return MCPElicitationRecord{}, nil, false, err
	}
	var events []Event
	if active {
		payloadJSON, err := json.Marshal(mcpElicitationEventPayload(updated))
		if err != nil {
			return MCPElicitationRecord{}, nil, false, err
		}
		ev, err := appendRunEventTx(ctx, tx, rec.SessionID, rec.RunID, traceID,
			"mcp.elicitation.resolved", string(payloadJSON), ts)
		if err != nil {
			return MCPElicitationRecord{}, nil, false, err
		}
		events = append(events, ev)
		if emitOpUpdate && rec.OperationID != "" {
			op, opErr := scanMCPDeferredOperation(tx.QueryRowContext(ctx,
				mcpDeferredOperationPublicSelect+` WHERE op.id = ?`, rec.OperationID).Scan)
			if opErr != nil && !errors.Is(opErr, sql.ErrNoRows) {
				return MCPElicitationRecord{}, nil, false, opErr
			}
			if opErr == nil && !op.IsTerminal() {
				opPayload, err := json.Marshal(mcpOperationEventPayload(op))
				if err != nil {
					return MCPElicitationRecord{}, nil, false, err
				}
				opEv, err := appendRunEventTx(ctx, tx, rec.SessionID, rec.RunID, traceID,
					"mcp.operation.updated", string(opPayload), ts)
				if err != nil {
					return MCPElicitationRecord{}, nil, false, err
				}
				events = append(events, opEv)
			}
		}
	}
	return updated, events, true, nil
}

// ResolveMCPElicitation atomically transitions a pending elicitation into a
// terminal status, purges sealed_request_state, and emits
// mcp.elicitation.resolved (plus mcp.operation.updated for deferred tasks).
func (r *Repository) ResolveMCPElicitation(ctx context.Context, input ResolveMCPElicitationInput) (MCPElicitationTransitionResult, error) {
	switch input.Status {
	case MCPElicitationStatusSubmitted,
		MCPElicitationStatusDeclined,
		MCPElicitationStatusCancelled,
		MCPElicitationStatusExpired,
		MCPElicitationStatusFailed:
	default:
		return MCPElicitationTransitionResult{}, fmt.Errorf("invalid terminal elicitation status %q", input.Status)
	}
	nowTime := input.Now.UTC()
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	ts := FormatTimestamp(nowTime)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return MCPElicitationTransitionResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	rec, err := scanMCPElicitation(tx.QueryRowContext(ctx,
		mcpElicitationPublicSelect+` WHERE e.id = ?`, input.ElicitationID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return MCPElicitationTransitionResult{}, ErrMCPElicitationNotFound
	}
	if err != nil {
		return MCPElicitationTransitionResult{}, err
	}
	if rec.Status != MCPElicitationStatusPending {
		return MCPElicitationTransitionResult{Elicitation: rec}, ErrMCPElicitationNotPending
	}

	// If this resolved a deferred-task elicitation (submitted, declined, or
	// expired), immediately mark the deferred operation due for its next poll
	// so the poller wakes promptly.
	if rec.OperationID != "" && (input.Status == MCPElicitationStatusSubmitted ||
		input.Status == MCPElicitationStatusDeclined ||
		input.Status == MCPElicitationStatusExpired) {
		if _, err := tx.ExecContext(ctx, `
			UPDATE mcp_deferred_operations
			SET next_poll_at = ?, next_poll_at_ns = ?, updated_at = ?
			WHERE id = ? AND status IN ('pending', 'working')`,
			ts, nowTime.UnixNano(), ts, rec.OperationID); err != nil {
			return MCPElicitationTransitionResult{}, err
		}
	}

	updated, events, moved, err := terminalizeMCPElicitationTx(
		ctx, tx, rec, input.Status, input.ResolutionAction, input.ResolutionNote, ts, true,
	)
	if err != nil {
		return MCPElicitationTransitionResult{}, err
	}
	if !moved {
		return MCPElicitationTransitionResult{}, ErrMCPElicitationNotPending
	}

	if err := tx.Commit(); err != nil {
		return MCPElicitationTransitionResult{}, err
	}
	return MCPElicitationTransitionResult{Elicitation: updated, Events: events}, nil
}

// MarkMCPElicitationDeliveryFailed updates a submitted/declined elicitation to
// failed when the subsequent continuation or tasks/update network exchange
// fails. When releaseSeenKeys is true, the elicitation's entries in
// mcp_elicitation_seen_keys are deleted in the same transaction so the next
// poll can re-prompt instead of stranding the operation until its deadline.
func (r *Repository) MarkMCPElicitationDeliveryFailed(
	ctx context.Context,
	elicitationID string,
	note string,
	releaseSeenKeys bool,
	nowTime time.Time,
) (MCPElicitationTransitionResult, error) {
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	ts := FormatTimestamp(nowTime.UTC())
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return MCPElicitationTransitionResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		UPDATE mcp_elicitation_requests
		SET status = 'failed',
			resolution_note = ?,
			sealed_request_state = NULL,
			sealed_target_url = NULL,
			updated_at = ?,
			resolved_at = COALESCE(resolved_at, ?)
		WHERE id = ? AND status IN ('submitted', 'declined')`,
		note, ts, ts, elicitationID); err != nil {
		return MCPElicitationTransitionResult{}, err
	}
	if releaseSeenKeys {
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM mcp_elicitation_seen_keys WHERE elicitation_id = ?`, elicitationID); err != nil {
			return MCPElicitationTransitionResult{}, err
		}
	}
	updated, err := scanMCPElicitation(tx.QueryRowContext(ctx,
		mcpElicitationPublicSelect+` WHERE e.id = ?`, elicitationID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return MCPElicitationTransitionResult{}, tx.Commit()
	}
	if err != nil {
		return MCPElicitationTransitionResult{}, err
	}
	active, traceID, err := deferredOpSessionActiveTx(ctx, tx, updated.SessionID, updated.RunID, updated.SessionDeletionGeneration)
	if err != nil {
		return MCPElicitationTransitionResult{}, err
	}
	var events []Event
	if active {
		payloadJSON, err := json.Marshal(mcpElicitationEventPayload(updated))
		if err != nil {
			return MCPElicitationTransitionResult{}, err
		}
		ev, err := appendRunEventTx(ctx, tx, updated.SessionID, updated.RunID, traceID,
			"mcp.elicitation.resolved", string(payloadJSON), ts)
		if err != nil {
			return MCPElicitationTransitionResult{}, err
		}
		events = append(events, ev)
	}
	if err := tx.Commit(); err != nil {
		return MCPElicitationTransitionResult{}, err
	}
	return MCPElicitationTransitionResult{Elicitation: updated, Events: events}, nil
}

// ExpirePendingMCPElicitations is the maintenance-loop sweep that expires
// overdue pending elicitations (or ones whose owning run/operation is already
// terminal), purges their sealed_request_state, and returns resolved events
// plus whether any deferred-task elicitation expired (so the poller can wake).
func (r *Repository) ExpirePendingMCPElicitations(ctx context.Context, nowTime time.Time) ([]Event, bool, error) {
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	nowTime = nowTime.UTC()
	nowNS := nowTime.UnixNano()
	ts := FormatTimestamp(nowTime)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, mcpElicitationPublicSelect+`
		LEFT JOIN agent_runs run ON run.id = e.run_id
		LEFT JOIN mcp_deferred_operations op ON op.id = e.operation_id
		WHERE e.status = 'pending'
			AND (
				e.expires_at_ns <= ?
				OR run.status IN ('failed', 'cancelled')
				OR (e.mode <> 'deferred_task' AND run.status = 'completed')
				OR (e.operation_id IS NOT NULL AND op.status NOT IN ('pending', 'working'))
			)
		ORDER BY e.created_at_ns ASC, e.id ASC
		LIMIT 100`, nowNS)
	if err != nil {
		return nil, false, err
	}
	var due []MCPElicitationRecord
	for rows.Next() {
		rec, err := scanMCPElicitation(rows.Scan)
		if err != nil {
			return nil, false, errors.Join(err, rows.Close())
		}
		due = append(due, rec)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, false, err
	}
	if len(due) == 0 {
		return nil, false, tx.Commit()
	}

	var events []Event
	expiredDeferred := false
	for _, rec := range due {
		nextStatus := MCPElicitationStatusExpired
		note := "Elicitation expired before a response was submitted."
		if rec.ExpiresAtNS > nowNS {
			nextStatus = MCPElicitationStatusCancelled
			note = "Elicitation was cancelled because its operation or run ended."
		}
		_, evts, moved, err := terminalizeMCPElicitationTx(ctx, tx, rec, nextStatus, "", note, ts, true)
		if err != nil {
			return nil, false, err
		}
		if !moved {
			continue
		}
		events = append(events, evts...)
		if rec.OperationID != "" && nextStatus == MCPElicitationStatusExpired {
			expiredDeferred = true
			if _, err := tx.ExecContext(ctx, `
				UPDATE mcp_deferred_operations
				SET next_poll_at = ?, next_poll_at_ns = ?, updated_at = ?
				WHERE id = ? AND status IN ('pending', 'working')`,
				ts, nowNS, ts, rec.OperationID); err != nil {
				return nil, false, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, false, err
	}
	return events, expiredDeferred, nil
}

// PurgeOrphanedInlineMCPElicitations runs on orchestrator startup to cancel
// any pending inline_mrtr or inline_task elicitations whose in-memory waiter
// died with the previous process, purging their sealed_request_state.
func (r *Repository) PurgeOrphanedInlineMCPElicitations(ctx context.Context, nowTime time.Time) ([]Event, error) {
	if nowTime.IsZero() {
		nowTime = time.Now().UTC()
	}
	ts := FormatTimestamp(nowTime.UTC())
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, mcpElicitationPublicSelect+`
		WHERE e.status = 'pending' AND e.mode IN ('inline_mrtr', 'inline_task')
		ORDER BY e.created_at_ns ASC, e.id ASC`)
	if err != nil {
		return nil, err
	}
	var orphaned []MCPElicitationRecord
	for rows.Next() {
		rec, err := scanMCPElicitation(rows.Scan)
		if err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		orphaned = append(orphaned, rec)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, err
	}
	if len(orphaned) == 0 {
		return nil, tx.Commit()
	}
	var events []Event
	const note = "Inline elicitation was interrupted by orchestrator restart."
	for _, rec := range orphaned {
		_, evts, _, err := terminalizeMCPElicitationTx(ctx, tx, rec, MCPElicitationStatusCancelled, "", note, ts, false)
		if err != nil {
			return nil, err
		}
		events = append(events, evts...)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return events, nil
}

func cancelPendingMCPElicitationsForRunTx(ctx context.Context, tx *sql.Tx, runID, note, at string) ([]Event, error) {
	return cancelPendingMCPElicitationsWhereTx(ctx, tx, `e.run_id = ?`, runID, note, at)
}

func cancelPendingMCPElicitationsForOperationTx(ctx context.Context, tx *sql.Tx, operationID, note, at string) ([]Event, error) {
	return cancelPendingMCPElicitationsWhereTx(ctx, tx, `e.operation_id = ?`, operationID, note, at)
}

func cancelPendingMCPElicitationsWhereTx(ctx context.Context, tx *sql.Tx, filterSQL, filterArg, note, at string) ([]Event, error) {
	rows, err := tx.QueryContext(ctx, mcpElicitationPublicSelect+`
		WHERE e.status = 'pending' AND `+filterSQL+`
		ORDER BY e.created_at_ns ASC, e.id ASC`, filterArg)
	if err != nil {
		return nil, err
	}
	var pending []MCPElicitationRecord
	for rows.Next() {
		rec, err := scanMCPElicitation(rows.Scan)
		if err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		pending = append(pending, rec)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, err
	}
	if len(pending) == 0 {
		return nil, nil
	}
	var events []Event
	for _, rec := range pending {
		_, evts, _, err := terminalizeMCPElicitationTx(ctx, tx, rec, MCPElicitationStatusCancelled, "", note, at, false)
		if err != nil {
			return nil, err
		}
		events = append(events, evts...)
	}
	return events, nil
}

// MCPElicitationSealedCount reports how many mcp_elicitation_requests rows
// currently hold a non-null sealed_request_state or sealed_target_url.
func (r *Repository) MCPElicitationSealedCount(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM mcp_elicitation_requests WHERE sealed_request_state IS NOT NULL OR sealed_target_url IS NOT NULL`).Scan(&count)
	return count, err
}

// MCPElicitationPlaintextLeakCount counts occurrences of sentinel across
// mcp_elicitation_requests (all text/blob columns), tool_calls, events, and
// audit_logs to prove raw form answers, opaque requestState, and sensitive URL
// query parameters are never persisted in plaintext.
func (r *Repository) MCPElicitationPlaintextLeakCount(ctx context.Context, sentinel string) (int, error) {
	if sentinel == "" {
		return 0, nil
	}
	queries := []string{
		`SELECT COUNT(*) FROM mcp_elicitation_requests
		 WHERE instr(requests_json, ?) > 0
		    OR instr(resolution_note, ?) > 0
		    OR instr(disclosure_summary, ?) > 0
		    OR instr(target_host, ?) > 0
		    OR instr(external_elicitation_id, ?) > 0
		    OR (sealed_request_state IS NOT NULL AND instr(CAST(sealed_request_state AS TEXT), ?) > 0)
		    OR (sealed_target_url IS NOT NULL AND instr(CAST(sealed_target_url AS TEXT), ?) > 0)`,
		`SELECT COUNT(*) FROM mcp_deferred_operations
		 WHERE instr(status_message, ?) > 0
		    OR instr(summary, ?) > 0
		    OR instr(result_json, ?) > 0
		    OR instr(cancel_receipt_summary, ?) > 0`,
		`SELECT COUNT(*) FROM mcp_server_status
		 WHERE instr(COALESCE(error, ''), ?) > 0`,
		`SELECT COUNT(*) FROM tool_calls
		 WHERE instr(args_json, ?) > 0
		    OR instr(COALESCE(result_summary, ''), ?) > 0
		    OR instr(COALESCE(error_message, ''), ?) > 0`,
		`SELECT COUNT(*) FROM events WHERE instr(COALESCE(payload_json, ''), ?) > 0`,
		`SELECT COUNT(*) FROM audit_logs WHERE instr(COALESCE(payload_json, ''), ?) > 0`,
	}
	argCounts := []int{7, 4, 1, 3, 1, 1}
	total := 0
	for i, q := range queries {
		args := make([]any, argCounts[i])
		for j := range args {
			args[j] = sentinel
		}
		var n int
		if err := r.db.QueryRowContext(ctx, q, args...).Scan(&n); err != nil {
			return 0, err
		}
		total += n
	}
	return total, nil
}
