package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

// RecordRunFlowTaint durably records one or more flow taint labels on runID
// (and, when runID belongs to a delegation, on that delegation's taint_labels_json).
// Callers use this fail-closed before releasing private local data (such as a
// local_only belief note) to a running model so any subsequent brokered
// team.ask to an egress-capable specialist is refused.
func (r *Repository) RecordRunFlowTaint(ctx context.Context, runID string, labels ...string) error {
	clean := normalizeFlowTaintLabels(labels)
	if runID == "" || len(clean) == 0 {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := recordRunFlowTaintTx(ctx, tx, runID, clean...); err != nil {
		return err
	}
	return tx.Commit()
}

func recordRunFlowTaintTx(ctx context.Context, tx *sql.Tx, runID string, labels ...string) error {
	clean := normalizeFlowTaintLabels(labels)
	if runID == "" || len(clean) == 0 {
		return nil
	}
	var currentRaw string
	err := tx.QueryRowContext(ctx, `SELECT flow_taint_json FROM agent_runs WHERE id = ?`, runID).Scan(&currentRaw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	merged, err := mergeFlowTaintJSON(currentRaw, clean)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE agent_runs SET flow_taint_json = ? WHERE id = ?`, merged, runID); err != nil {
		return err
	}
	var delegationID, delegationTaintRaw string
	err = tx.QueryRowContext(ctx, `
		SELECT id, taint_labels_json FROM delegations
		WHERE child_run_id = ? OR result_run_id = ?`, runID, runID).Scan(&delegationID, &delegationTaintRaw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	mergedDelegation, err := mergeFlowTaintJSON(delegationTaintRaw, clean)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE delegations SET taint_labels_json = ? WHERE id = ?`, mergedDelegation, delegationID)
	return err
}

// classifyToolFlowTaint maps one tool invocation to its private-local flow
// taint label, or "" when the call exposes no sensitive local context.
//
// Deliberately explicit rather than matching the entire "bundled" server tier:
// benign bundled utilities (system.time, system.health, system.echo) do not
// taint a specialist, whereas local sandbox file reads, host inspection
// (system.info), and third-party local_container MCP servers do.
func classifyToolFlowTaint(serverName, toolName, serverTier string) string {
	switch {
	case serverName == "files" && (toolName == "files.read" || toolName == "files.search" || toolName == "files.list"):
		return backendegress.FlowTaintLocalSandboxFiles
	case serverName == "system" && toolName == "system.info":
		return backendegress.FlowTaintLocalSystemContext
	case serverTier == string(MCPServerTierLocalContainer):
		return backendegress.FlowTaintLocalSystemContext
	default:
		return ""
	}
}

// recordToolCallFlowTaintTx persists a local tool call's flow taint directly
// onto agent_runs.flow_taint_json (and delegations.taint_labels_json) at call
// time, so deleting a local_container MCP server later (ON DELETE SET NULL on
// tool_calls.mcp_server_id) can never erase an already-acquired taint.
func recordToolCallFlowTaintTx(ctx context.Context, tx *sql.Tx, runID, serverName, toolName string, mcpServerID any) error {
	serverTier := ""
	if id, ok := mcpServerID.(string); ok && id != "" {
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(tier, '') FROM mcp_servers WHERE id = ?`, id).Scan(&serverTier); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}
	label := classifyToolFlowTaint(serverName, toolName, serverTier)
	if label == "" {
		return nil
	}
	return recordRunFlowTaintTx(ctx, tx, runID, label)
}

// EffectiveRunFlowTaints returns the sorted, deduplicated set of flow taint
// labels held by runID, combining run-level taints, inherited ancestor
// delegation taints, sandbox file handoffs, and durable local tool_calls.
func (r *Repository) EffectiveRunFlowTaints(ctx context.Context, runID string) ([]string, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	labels, err := effectiveRunFlowTaintsTx(ctx, tx, runID)
	if err != nil {
		return nil, err
	}
	return labels, tx.Commit()
}

func effectiveRunFlowTaintsTx(ctx context.Context, q txQuerier, runID string) ([]string, error) {
	var collected []string
	var runTaintRaw string
	err := q.QueryRowContext(ctx, `SELECT flow_taint_json FROM agent_runs WHERE id = ?`, runID).Scan(&runTaintRaw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	parsed, err := decodeFlowTaintJSON(runTaintRaw)
	if err != nil {
		return nil, err
	}
	collected = append(collected, parsed...)

	// Walk this delegation and all of its ancestors (if runID is a specialist
	// run) so private context cannot be laundered through an intermediate local
	// specialist before reaching an egress-capable specialist.
	rows, err := q.QueryContext(ctx, `
		WITH RECURSIVE chain(id, asked_by_delegation_id, parent_run_id, child_run_id, root_run_id, taint_labels_json, handoff_files_json) AS (
			SELECT d.id, d.asked_by_delegation_id, d.parent_run_id, d.child_run_id, d.root_run_id, d.taint_labels_json, d.handoff_files_json
			FROM delegations d
			WHERE d.child_run_id = ? OR d.result_run_id = ?
			UNION ALL
			SELECT anc.id, anc.asked_by_delegation_id, anc.parent_run_id, anc.child_run_id, anc.root_run_id, anc.taint_labels_json, anc.handoff_files_json
			FROM delegations anc
			JOIN chain c ON anc.id = c.asked_by_delegation_id
		)
		SELECT c.taint_labels_json, c.handoff_files_json, c.child_run_id, c.parent_run_id, c.root_run_id,
			COALESCE(parent_run.flow_taint_json, '[]'),
			COALESCE(root_run.flow_taint_json, '[]')
		FROM chain c
		LEFT JOIN agent_runs parent_run ON parent_run.id = c.parent_run_id
		LEFT JOIN agent_runs root_run ON root_run.id = c.root_run_id
	`, runID, runID)
	if err != nil {
		return nil, err
	}
	runIDsToInspect := []string{runID}
	for rows.Next() {
		var taintRaw, handoffRaw, childRunID, parentRunID, rootRunID, parentTaintRaw, rootTaintRaw string
		if err := rows.Scan(&taintRaw, &handoffRaw, &childRunID, &parentRunID, &rootRunID, &parentTaintRaw, &rootTaintRaw); err != nil {
			return nil, errors.Join(err, rows.Close())
		}
		for _, raw := range []string{taintRaw, parentTaintRaw, rootTaintRaw} {
			labels, decErr := decodeFlowTaintJSON(raw)
			if decErr != nil {
				return nil, errors.Join(decErr, rows.Close())
			}
			collected = append(collected, labels...)
		}
		if handoffRaw != "" && handoffRaw != "[]" {
			var files []string
			if decErr := json.Unmarshal([]byte(handoffRaw), &files); decErr != nil {
				return nil, errors.Join(decErr, rows.Close())
			}
			if len(files) > 0 {
				collected = append(collected, backendegress.FlowTaintLocalSandboxFiles)
			}
		}
		if childRunID != "" && !slices.Contains(runIDsToInspect, childRunID) {
			runIDsToInspect = append(runIDsToInspect, childRunID)
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, err
	}

	// Inspect durable tool_calls across the specialist chain as defense in
	// depth alongside run-level flow_taint_json.
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(runIDsToInspect)), ",")
	args := make([]any, len(runIDsToInspect))
	for i, id := range runIDsToInspect {
		args[i] = id
	}
	toolRows, err := q.QueryContext(ctx, `
		SELECT tc.server_name, tc.tool_name, COALESCE(srv.tier, '')
		FROM tool_calls tc
		LEFT JOIN mcp_servers srv ON srv.id = tc.mcp_server_id
		WHERE tc.run_id IN (`+placeholders+`)
			AND tc.status IN ('allowed', 'completed')
	`, args...)
	if err != nil {
		return nil, err
	}
	for toolRows.Next() {
		var serverName, toolName, serverTier string
		if err := toolRows.Scan(&serverName, &toolName, &serverTier); err != nil {
			return nil, errors.Join(err, toolRows.Close())
		}
		if label := classifyToolFlowTaint(serverName, toolName, serverTier); label != "" {
			collected = append(collected, label)
		}
	}
	if err := errors.Join(toolRows.Err(), toolRows.Close()); err != nil {
		return nil, err
	}

	return normalizeFlowTaintLabels(collected), nil
}

func decodeFlowTaintJSON(raw string) ([]string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "null" {
		return nil, nil
	}
	var labels []string
	if err := json.Unmarshal([]byte(trimmed), &labels); err != nil {
		return nil, err
	}
	return normalizeFlowTaintLabels(labels), nil
}

func mergeFlowTaintJSON(currentRaw string, add []string) (string, error) {
	existing, err := decodeFlowTaintJSON(currentRaw)
	if err != nil {
		return "", err
	}
	merged := normalizeFlowTaintLabels(append(existing, add...))
	if merged == nil {
		merged = []string{}
	}
	encoded, err := json.Marshal(merged)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

func normalizeFlowTaintLabels(labels []string) []string {
	var out []string
	for _, label := range labels {
		trimmed := strings.TrimSpace(label)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return nil
	}
	slices.Sort(out)
	return slices.Compact(out)
}
