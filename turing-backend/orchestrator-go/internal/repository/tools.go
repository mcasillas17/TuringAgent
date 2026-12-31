package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
)

const toolRegistryInitializedKey = "tool_registry_initialized"

// DiscoveredTool is one tool a worker reports.
type DiscoveredTool struct {
	ServerName string
	ToolName   string
	SchemaJSON string
	Policy     string
}

// IsPseudoServerName reports whether a server name belongs to the orchestrator
// itself rather than to an MCP process. A pseudo-server has no mcp_servers row,
// so its tool rows carry a NULL mcp_server_id and are gated on policy alone.
//
// The list lives here because three different layers ask the same question —
// the upsert that writes the rows, the capability filter that decides what a
// worker may see, and the trigger last restated in
// schema/0041_a2a_peers.sql that refuses everything else with a
// NULL server. A name added to one and not the
// others is a tool that registers and then vanishes.
func IsPseudoServerName(serverName string) bool {
	switch serverName {
	case "skills", "integrations", "memory", "team", "web", "webhooks", "a2a", "xtools":
		return true
	default:
		return false
	}
}

// WebServerCollisionReason is shown while a pre-upgrade user MCP server is
// named web in any letter case. Built-in web tools are withheld rather than
// overwriting or capturing the user's server.
const WebServerCollisionReason = "Built-in web tools are off: an MCP server named `web` exists. Remove it and register it under another name."

// WebToolCollisionReason is shown while a third-party server provides a
// present tool named web.*, which would collide with built-in web.search/web.fetch.
func WebToolCollisionReason(serverName, toolName string) string {
	return fmt.Sprintf("Built-in web tools are off: `%s` provides a tool named `%s`.", serverName, toolName)
}

// IsWebServerName reports whether a server name is web in any letter case.
func IsWebServerName(serverName string) bool {
	return strings.EqualFold(serverName, "web")
}

// WebNameCollision returns why built-in web tools are withheld because a
// user-registered MCP server or tool collides with the web namespace, or ""
// when nothing collides.
func (r *Repository) WebNameCollision(ctx context.Context) (string, error) {
	return webNameCollision(ctx, r.db)
}

func webNameCollision(ctx context.Context, q rowQuerier) (string, error) {
	var serverNamedWeb bool
	if err := q.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM mcp_servers WHERE lower(name) = 'web')
	`).Scan(&serverNamedWeb); err != nil {
		return "", err
	}
	if serverNamedWeb {
		return WebServerCollisionReason, nil
	}
	var serverName, toolName string
	err := q.QueryRowContext(ctx, `
		SELECT server_name, tool_name FROM tools
		WHERE present = 1 AND server_name <> 'web' AND lower(substr(tool_name, 1, 4)) = 'web.'
		ORDER BY server_name, tool_name
		LIMIT 1
	`).Scan(&serverName, &toolName)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return WebToolCollisionReason(serverName, toolName), nil
}

// IsWebhookServerName reports whether serverName is webhooks in any letter case.
func IsWebhookServerName(serverName string) bool {
	return strings.EqualFold(serverName, "webhooks")
}

// WebhookNameCollision reports whether an existing user MCP server registered
// before migration 0039 occupies the reserved "webhooks" name (any case). While
// true, the orchestrator withholds the built-in webhooks pseudo-tool rather
// than overwriting the user's server rows.
func (r *Repository) WebhookNameCollision(ctx context.Context) (bool, error) {
	return webhookNameCollision(ctx, r.db)
}

func webhookNameCollision(ctx context.Context, q rowQuerier) (bool, error) {
	var exists bool
	err := q.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM mcp_servers WHERE lower(name) = 'webhooks')
	`).Scan(&exists)
	return exists, err
}

// IsXToolServerName reports whether serverName is xtools in any letter case.
func IsXToolServerName(serverName string) bool {
	return strings.EqualFold(serverName, "xtools")
}

// XToolNameCollision reports whether an existing user MCP server occupies the
// reserved "xtools" name (any case). While true, built-in xtools pseudo-tools
// are withheld rather than shadowing the user's server.
func (r *Repository) XToolNameCollision(ctx context.Context) (bool, error) {
	return xtoolNameCollision(ctx, r.db)
}

func xtoolNameCollision(ctx context.Context, q rowQuerier) (bool, error) {
	var exists bool
	err := q.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM mcp_servers WHERE lower(name) = 'xtools')
	`).Scan(&exists)
	return exists, err
}

// TeamServerCollisionReason is shown while a user MCP server is named team in
// any letter case. Registration and import refuse the name, but an install
// that registered it earlier keeps the row.
const TeamServerCollisionReason = "Delegation is off: an MCP server named `team` exists. Remove it and register it under another name."

// TeamToolCollisionReason is shown while a third-party server provides a
// present tool named team.*, which would sit beside team.delegate under the
// same name.
func TeamToolCollisionReason(serverName, toolName string) string {
	return fmt.Sprintf("Delegation is off: `%s` provides a tool named `%s`.", serverName, toolName)
}

// IsTeamServerName reports whether a server name is team in any letter case.
// IsPseudoServerName matches exact case only, so a user server named Team
// would otherwise pass as an ordinary server beside the reserved name.
func IsTeamServerName(serverName string) bool {
	return strings.EqualFold(serverName, "team")
}

// TeamNameCollision returns why delegation is off because a user-registered
// name collides with the orchestrator's team namespace, or "" when nothing
// collides. While it is non-empty no team-named tool is registered,
// advertised or called, and no specialist is offered.
func (r *Repository) TeamNameCollision(ctx context.Context) (string, error) {
	return teamNameCollision(ctx, r.db)
}

func teamNameCollision(ctx context.Context, q rowQuerier) (string, error) {
	var serverNamedTeam bool
	if err := q.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM mcp_servers WHERE lower(name) = 'team')
	`).Scan(&serverNamedTeam); err != nil {
		return "", err
	}
	if serverNamedTeam {
		return TeamServerCollisionReason, nil
	}
	var serverName, toolName string
	err := q.QueryRowContext(ctx, `
		SELECT server_name, tool_name FROM tools
		WHERE present = 1 AND server_name <> 'team' AND lower(substr(tool_name, 1, 5)) = 'team.'
		ORDER BY server_name, tool_name
		LIMIT 1
	`).Scan(&serverName, &toolName)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return TeamToolCollisionReason(serverName, toolName), nil
}

// UpsertTools replaces the enabled tool snapshot while retaining rows for
// tools that disappeared. Existing policies remain authoritative.
func (r *Repository) UpsertTools(ctx context.Context, tools []DiscoveredTool) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// Checked inside the transaction: a collision that appears while workers
	// register must not let the pseudo upsert below capture a user server's
	// rows by setting their mcp_server_id to NULL.
	teamCollision, err := teamNameCollision(ctx, tx)
	if err != nil {
		return err
	}
	webCollision, err := webNameCollision(ctx, tx)
	if err != nil {
		return err
	}
	webhookCollision, err := webhookNameCollision(ctx, tx)
	if err != nil {
		return err
	}
	xtoolCollision, err := xtoolNameCollision(ctx, tx)
	if err != nil {
		return err
	}
	discoveredAt := now()
	if _, err := tx.ExecContext(ctx, `
		UPDATE tools
		SET present = 0, enabled = 0
		WHERE mcp_server_id IS NULL OR mcp_server_id IN (
			SELECT id FROM mcp_servers WHERE tier = 'bundled'
		)
	`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE mcp_server_status
		SET status = 'down', error = '', checked_at = ?
		WHERE mcp_server_id IN (
			SELECT id FROM mcp_servers WHERE tier = 'bundled'
		)
	`, discoveredAt); err != nil {
		return err
	}
	for _, tool := range tools {
		if teamCollision != "" && IsTeamServerName(tool.ServerName) {
			continue
		}
		if webhookCollision && IsWebhookServerName(tool.ServerName) {
			continue
		}
		if xtoolCollision && IsXToolServerName(tool.ServerName) {
			continue
		}
		if IsPseudoServerName(tool.ServerName) && (webCollision == "" || !IsWebServerName(tool.ServerName)) {
			_, err := tx.ExecContext(ctx, `
				INSERT INTO tools (
					id, server_name, tool_name, policy, schema_json, enabled, discovered_at, mcp_server_id, present
				) VALUES (?, ?, ?, ?, ?, 1, ?, NULL, 1)
				ON CONFLICT(server_name, tool_name) DO UPDATE SET
					schema_json = excluded.schema_json,
					enabled = CASE WHEN tools.policy = 'disabled' THEN 0 ELSE 1 END,
					discovered_at = excluded.discovered_at,
					mcp_server_id = NULL,
					present = 1
			`, ids.New("tool"), tool.ServerName, tool.ToolName, tool.Policy, tool.SchemaJSON, discoveredAt)
			if err != nil {
				return err
			}
			continue
		}
		result, err := tx.ExecContext(ctx, `
			INSERT INTO tools (
				id, server_name, tool_name, policy, schema_json, enabled, discovered_at, mcp_server_id, present
			)
			SELECT ?, ?, ?, ?, ?, CASE WHEN ? = 'disabled' THEN 0 ELSE 1 END, ?, id, 1
			FROM mcp_servers
			WHERE name = ? AND enabled = 1
			ON CONFLICT(server_name, tool_name) DO UPDATE SET
				schema_json = excluded.schema_json,
				enabled = CASE WHEN tools.policy = 'disabled' THEN 0 ELSE 1 END,
				discovered_at = excluded.discovered_at,
				mcp_server_id = excluded.mcp_server_id,
				present = 1
		`, ids.New("tool"), tool.ServerName, tool.ToolName, tool.Policy, tool.SchemaJSON, tool.Policy, discoveredAt, tool.ServerName)
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected != 1 {
			continue
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE mcp_server_status
			SET status = 'up', error = '', checked_at = ?
			WHERE mcp_server_id IN (
				SELECT id FROM mcp_servers WHERE tier = 'bundled' AND name = ?
			)
		`, discoveredAt, tool.ServerName); err != nil {
			return err
		}
	}
	// The same registry-wide aggregate budget replaceServerToolsTx
	// enforces for every other tool-reconciliation path (ImportMCPServer,
	// RegisterMCPServer's placeholder adoption, ReplaceMCPServerTools)
	// applies here too: before this check, UpsertTools — the
	// bundled/skills/legacy path the runtime uses to publish worker tool
	// capabilities — was the one write path that could grow the
	// registry's aggregate tool byte total (see MaxMCPRegistryToolBytes)
	// without limit, even though a ListMcpServers response sums every
	// server's tools together regardless of which path populated them,
	// present or withdrawn. Checked after the withdrawal and every
	// replacement row above have already run — not computed beforehand
	// from a present-only baseline plus the incoming tools' own Go-side
	// byte count — so this one query measures exactly the table's real
	// resulting state, the same way replaceServerToolsTx's own budget
	// check does. A third-party server's own tools (populated entirely
	// separately, via replaceServerToolsTx) are unaffected by the
	// withdrawal above and so are still counted here — the two paths
	// share one registry-wide budget, not two independently-budgeted
	// halves. A refusal returns before tx.Commit, so the deferred
	// Rollback above discards the withdrawal and every replacement row
	// together: a refused snapshot never leaves the bundled/skills/legacy
	// tools it was about to replace withdrawn with nothing reconfirmed.
	totalBytes, err := aggregateAllToolBytes(ctx, tx)
	if err != nil {
		return err
	}
	if totalBytes > MaxMCPRegistryToolBytes {
		return ErrMCPRegistryToolBudgetExceeded
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO settings (key, value_json, updated_at)
		VALUES (?, 'true', ?)
		ON CONFLICT(key) DO UPDATE SET value_json = excluded.value_json, updated_at = excluded.updated_at
	`, toolRegistryInitializedKey, discoveredAt); err != nil {
		return err
	}
	return tx.Commit()
}

// PseudoServerToolAvailable is policy-only. A missing row is available so a
// newly discovered pseudo-server tool can bootstrap into the registry.
// Deliberately do not add present/enabled checks: UpsertTools derives those
// bits from the report this predicate gates.
func (r *Repository) PseudoServerToolAvailable(ctx context.Context, serverName, toolName string) (bool, error) {
	var policy string
	err := r.db.QueryRowContext(ctx, `
		SELECT policy FROM tools
		WHERE server_name = ? AND tool_name = ? AND mcp_server_id IS NULL
	`, serverName, toolName).Scan(&policy)
	if err == sql.ErrNoRows {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return policy != "disabled", nil
}

func (r *Repository) PseudoServerToolPolicy(ctx context.Context, serverName, toolName string) (string, bool, error) {
	var policy string
	err := r.db.QueryRowContext(ctx, `
		SELECT policy FROM tools
		WHERE server_name = ? AND tool_name = ? AND mcp_server_id IS NULL
	`, serverName, toolName).Scan(&policy)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	return policy, err == nil, err
}

// MemoryDispatchActive answers whether one memory tool call may still go
// ahead, immediately before it does: the tool still carries the policy the
// caller was admitted under, the run is still executing, and its conversation
// is not being deleted. A run cancelled after the BEFORE beacon — or during an
// approval wait — fails this, so a stopped run never touches the vault.
// MemoryDispatchCheck re-reads memory dispatch liveness AND the unattended
// automation allowlist ceiling in one read-only transaction immediately before
// touching the vault, mirroring MCPDispatchActive.
func (r *Repository) MemoryDispatchCheck(ctx context.Context, runID, toolName, expectedPolicy string) (bool, UnattendedCall, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return false, UnattendedCall{}, err
	}
	defer func() { _ = tx.Rollback() }()
	unattended, err := unattendedGrantCheck(ctx, tx, runID, "memory", toolName)
	if err != nil {
		return false, UnattendedCall{}, err
	}
	if unattended.Refusal != "" {
		return false, unattended, tx.Commit()
	}
	active, err := pseudoServerDispatchActive(ctx, tx, "memory", runID, toolName, expectedPolicy)
	if err != nil {
		return false, UnattendedCall{}, err
	}
	return active, unattended, tx.Commit()
}

// SkillDispatchCheck re-reads skill proposal tool liveness, native-chat
// trigger_origin ('chat'), and the unattended automation allowlist ceiling in
// one read-only transaction immediately before touching SKL-002 quarantine or
// reading skill sources.
func (r *Repository) SkillDispatchCheck(ctx context.Context, runID, toolName, expectedPolicy string) (bool, UnattendedCall, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return false, UnattendedCall{}, err
	}
	defer func() { _ = tx.Rollback() }()
	unattended, err := unattendedGrantCheck(ctx, tx, runID, "skills", toolName)
	if err != nil {
		return false, UnattendedCall{}, err
	}
	if unattended.Refusal != "" {
		return false, unattended, tx.Commit()
	}
	var active bool
	err = tx.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM tools tool
			JOIN agent_runs run ON run.id = ?
			JOIN sessions session ON session.id = run.session_id
			LEFT JOIN sessions parent ON parent.id = session.parent_session_id
			WHERE tool.server_name = 'skills' AND tool.tool_name = ?
				AND tool.policy = ? AND tool.mcp_server_id IS NULL
				AND run.execution_active = 1 AND run.status = 'running'
				AND run.trigger_origin = 'chat'
				AND session.kind = 'chat' AND session.deletion_state = 'active'
				AND (parent.id IS NULL OR parent.deletion_state = 'active')
		)
	`, runID, toolName, expectedPolicy).Scan(&active)
	if err != nil {
		return false, UnattendedCall{}, err
	}
	return active, unattended, tx.Commit()
}

// WebDispatchActive answers whether one web tool call may still proceed
// immediately before outbound HTTP I/O: the tool policy is unchanged, the run
// is still executing, and its conversation is not being deleted.
func (r *Repository) WebDispatchActive(ctx context.Context, runID, toolName, expectedPolicy string) (bool, error) {
	return pseudoServerDispatchActive(ctx, r.db, "web", runID, toolName, expectedPolicy)
}

func pseudoServerDispatchActive(ctx context.Context, q rowQuerier, serverName, runID, toolName, expectedPolicy string) (bool, error) {
	var active bool
	err := q.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM tools tool
			JOIN agent_runs run ON run.id = ?
			JOIN sessions session ON session.id = run.session_id
			LEFT JOIN sessions parent ON parent.id = session.parent_session_id
			WHERE tool.server_name = ? AND tool.tool_name = ?
				AND tool.policy = ? AND tool.mcp_server_id IS NULL
				AND run.execution_active = 1 AND run.status = 'running'
				AND session.deletion_state = 'active'
				AND (parent.id IS NULL OR parent.deletion_state = 'active')
		)
	`, runID, serverName, toolName, expectedPolicy).Scan(&active)
	return active, err
}

func (r *Repository) SetToolPolicyByName(ctx context.Context, serverName, toolName, policy string) error {
	// The server-backed branches mirror SetMCPToolPolicy exactly. Dropping the
	// present clauses would let this public RPC resurrect a tool the server no
	// longer exports (present = 0 after its last discovery prune).
	result, err := r.db.ExecContext(ctx, `
		UPDATE tools
		SET policy = ?,
			present = CASE
				WHEN mcp_server_id IS NOT NULL AND EXISTS (
					SELECT 1 FROM mcp_servers
					WHERE id = tools.mcp_server_id AND tier = 'bundled'
				) THEN 1
				ELSE present
			END,
			enabled = CASE
				WHEN ? = 'disabled' THEN 0
				WHEN mcp_server_id IS NULL THEN 1
				WHEN present = 0 AND NOT EXISTS (
					SELECT 1 FROM mcp_servers
					WHERE id = tools.mcp_server_id AND tier = 'bundled'
				) THEN 0
				WHEN EXISTS (SELECT 1 FROM mcp_servers WHERE id = tools.mcp_server_id AND enabled = 1) THEN 1
				ELSE 0
			END
		WHERE server_name = ? AND tool_name = ?
	`, policy, policy, serverName, toolName)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return ErrMCPToolNotFound
	}
	return nil
}

func (r *Repository) ListPseudoServerTools(ctx context.Context, serverName string) ([]MCPServerTool, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT tool_name, policy, schema_json, enabled, present
		FROM tools WHERE server_name = ? AND mcp_server_id IS NULL
		ORDER BY tool_name
	`, serverName)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	tools := make([]MCPServerTool, 0)
	for rows.Next() {
		var tool MCPServerTool
		if err := rows.Scan(&tool.Name, &tool.Policy, &tool.SchemaJSON, &tool.Enabled, &tool.Present); err != nil {
			return nil, err
		}
		tools = append(tools, tool)
	}
	return tools, rows.Err()
}

func (r *Repository) GetToolByName(ctx context.Context, serverName, toolName string) (MCPServerTool, error) {
	var tool MCPServerTool
	err := r.db.QueryRowContext(ctx, `
		SELECT tool_name, policy, schema_json, enabled, present
		FROM tools WHERE server_name = ? AND tool_name = ?
	`, serverName, toolName).Scan(&tool.Name, &tool.Policy, &tool.SchemaJSON, &tool.Enabled, &tool.Present)
	if errors.Is(err, sql.ErrNoRows) {
		return MCPServerTool{}, ErrMCPToolNotFound
	}
	return tool, err
}

func (r *Repository) ListEnabledTools(ctx context.Context) ([]DiscoveredTool, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT server_name, tool_name, policy, schema_json
		FROM tools
		WHERE enabled = 1
		ORDER BY server_name, tool_name
	`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	tools := make([]DiscoveredTool, 0)
	for rows.Next() {
		var tool DiscoveredTool
		if err := rows.Scan(&tool.ServerName, &tool.ToolName, &tool.Policy, &tool.SchemaJSON); err != nil {
			return nil, err
		}
		tools = append(tools, tool)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tools, nil
}

func (r *Repository) GetToolPolicy(ctx context.Context, serverName string, toolName string) (string, bool, bool, error) {
	var policy string
	var enabled int
	err := r.db.QueryRowContext(ctx, `
		SELECT policy, enabled
		FROM tools
		WHERE server_name = ? AND tool_name = ?
	`, serverName, toolName).Scan(&policy, &enabled)
	if err == nil {
		return policy, enabled == 1, true, nil
	}
	if err == sql.ErrNoRows {
		return "", false, false, nil
	}
	return "", false, false, err
}

func (r *Repository) ToolRegistryInitialized(ctx context.Context) (bool, error) {
	var initialized bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM settings WHERE key = ? AND value_json = 'true'
		)
	`, toolRegistryInitializedKey).Scan(&initialized)
	return initialized, err
}
