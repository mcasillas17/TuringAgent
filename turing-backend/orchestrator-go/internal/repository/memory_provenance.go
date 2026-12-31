package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
)

// MemoryProvenanceSession is the resolved user-visible identity of one
// conversation that grounded a memory proposal or promoted belief.
//
// For a regular chat session, DisplaySessionID is the session's own ID and
// DisplayTitle is its title (empty when untitled). For a hidden specialist
// delegation session (sessions.kind = 'delegation'), DisplaySessionID is its
// parent chat session's ID and DisplayTitle combines the parent conversation's
// title with the specialist's emoji/name so the user sees both which
// conversation and which specialist proposed the memory — while the underlying
// foreign keys stay on the delegation session to preserve ON DELETE CASCADE
// withdrawal semantics.
type MemoryProvenanceSession struct {
	StoredSessionID  string
	DisplaySessionID string
	DisplayTitle     string
}

// ResolveMemoryProvenanceSessions resolves display session IDs and titles for
// a set of stored session IDs in a single batched query. Missing IDs (for
// example, a session already deleted) are absent from the returned map.
func (r *Repository) ResolveMemoryProvenanceSessions(ctx context.Context, sessionIDs []string) (map[string]MemoryProvenanceSession, error) {
	unique := make([]string, 0, len(sessionIDs))
	seen := make(map[string]struct{}, len(sessionIDs))
	for _, id := range sessionIDs {
		if id == "" {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	resolved := make(map[string]MemoryProvenanceSession, len(unique))
	if len(unique) == 0 {
		return resolved, nil
	}

	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(unique)), ",")
	args := make([]any, len(unique))
	for index, id := range unique {
		args[index] = id
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			s.id,
			s.kind,
			COALESCE(s.title, ''),
			COALESCE(parent.id, ''),
			COALESCE(parent.title, ''),
			COALESCE(json_extract(job.payload_json, '$.agentProfile.emoji'), ''),
			COALESCE(json_extract(job.payload_json, '$.agentProfile.displayName'), ''),
			COALESCE(d.profile_id, '')
		FROM sessions s
		LEFT JOIN sessions parent ON parent.id = s.parent_session_id
		LEFT JOIN delegations d ON d.child_session_id = s.id
		LEFT JOIN jobs job ON job.run_id = d.child_run_id
		WHERE s.id IN (`+placeholders+`)
	`, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			storedID, kind, title                   string
			parentID, parentTitle                   string
			profileEmoji, profileDisplay, profileID string
		)
		if err := rows.Scan(
			&storedID, &kind, &title,
			&parentID, &parentTitle,
			&profileEmoji, &profileDisplay, &profileID,
		); err != nil {
			return nil, err
		}
		entry := MemoryProvenanceSession{
			StoredSessionID:  storedID,
			DisplaySessionID: storedID,
			DisplayTitle:     strings.TrimSpace(title),
		}
		if kind == "delegation" {
			if parentID != "" {
				entry.DisplaySessionID = parentID
			}
			specialist := strings.TrimSpace(strings.TrimSpace(profileEmoji) + " " + strings.TrimSpace(profileDisplay))
			if specialist == "" {
				specialist = strings.TrimSpace(title)
			}
			if specialist == "" {
				specialist = strings.TrimSpace(profileID)
			}
			cleanParent := strings.TrimSpace(parentTitle)
			switch {
			case cleanParent != "" && specialist != "":
				entry.DisplayTitle = cleanParent + " (" + specialist + ")"
			case specialist != "":
				entry.DisplayTitle = specialist
			default:
				entry.DisplayTitle = cleanParent
			}
		}
		resolved[storedID] = entry
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return resolved, nil
}

// RemoteNoteOverrideSnapshot freezes the exact set of belief note IDs that
// carried an explicit allow override when a remote run's egress consent was
// recorded. Revoking an override afterwards still blocks immediately via the
// live table; adding a new override afterwards cannot widen an already
// consented run.
type RemoteNoteOverrideSnapshot struct {
	Bound   bool     `json:"bound"`
	NoteIDs []string `json:"noteIds"`
}

// RunMemoryDestination reports where a run's memory reads and pinned context
// may travel (local, remote_model, mcp_export, or a2a) together with its
// destination identity and any consented note-override binding for MEM-017
// sensitivity evaluation.
type RunMemoryDestination struct {
	DestinationKind      string   `json:"destinationKind"`
	Destination          string   `json:"destination"`
	NoteOverridesBound   bool     `json:"noteOverridesBound,omitempty"`
	AllowedNoteOverrides []string `json:"allowedNoteOverrides,omitempty"`
}

// SearchScope converts a RunMemoryDestination into the MemorySearchScope used
// by SearchMemoryNotesScoped and ReadMemoryBeliefScoped.
func (d RunMemoryDestination) SearchScope() MemorySearchScope {
	return MemorySearchScope(d)
}

// RunMemoryDestination reads a run's execution destination from the
// orchestrator's own tables. Runs with an explicit persisted memoryDestination
// (such as inbound MCP tasks -> mcp_export, inbound A2A tasks -> a2a, or
// channel turns -> channel) honor that boundary; remote-model runs return
// DestinationRemoteModel with their canonical endpoint host and any consented
// note-override snapshot; local runs return DestinationLocal unless delegated
// under or continuing a remote ExternalAgent or external-destination root turn,
// in which case the root turn's boundary and fail-closed override binding apply
// so local_only beliefs cannot be laundered into the parent conversation's
// history on the next turn (MEM-017).
func (r *Repository) RunMemoryDestination(ctx context.Context, runID string) (RunMemoryDestination, error) {
	var provider string
	var externalHost sql.NullString
	var decisionProvider sql.NullString
	var decisionHost sql.NullString
	var jobDestKind sql.NullString
	var jobDest sql.NullString
	var overridesRaw sql.NullString
	var rootProvider sql.NullString
	var rootExternalHost sql.NullString
	var rootDecisionProvider sql.NullString
	var rootDecisionHost sql.NullString
	var rootJobDestKind sql.NullString
	var rootJobDest sql.NullString
	var rootOverridesRaw sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT
			run.model_provider,
			run.external_agent_host,
			decision.provider,
			decision.endpoint_host,
			json_extract(job.payload_json, '$.memoryDestination.destinationKind'),
			json_extract(job.payload_json, '$.memoryDestination.destination'),
			json_extract(job.payload_json, '$.remoteNoteOverrides'),
			root_run.model_provider,
			root_run.external_agent_host,
			root_dec.provider,
			root_dec.endpoint_host,
			json_extract(root_job.payload_json, '$.memoryDestination.destinationKind'),
			json_extract(root_job.payload_json, '$.memoryDestination.destination'),
			json_extract(root_job.payload_json, '$.remoteNoteOverrides')
		FROM agent_runs run
		LEFT JOIN run_egress_decisions decision ON decision.run_id = run.id
		LEFT JOIN jobs job ON job.run_id = run.id
		LEFT JOIN delegations d ON d.child_run_id = run.id OR d.result_run_id = run.id
		LEFT JOIN agent_runs root_run ON root_run.id = COALESCE(d.root_run_id, run.continues_run_id)
		LEFT JOIN run_egress_decisions root_dec ON root_dec.run_id = root_run.id
		LEFT JOIN jobs root_job ON root_job.run_id = root_run.id
		WHERE run.id = ?
	`, runID).Scan(
		&provider, &externalHost, &decisionProvider, &decisionHost,
		&jobDestKind, &jobDest, &overridesRaw,
		&rootProvider, &rootExternalHost, &rootDecisionProvider, &rootDecisionHost,
		&rootJobDestKind, &rootJobDest, &rootOverridesRaw,
	)
	if err != nil {
		return RunMemoryDestination{}, err
	}
	if jobDestKind.Valid {
		kind := strings.TrimSpace(jobDestKind.String)
		if kind != "" && kind != "local" {
			dest := ""
			if jobDest.Valid {
				dest = strings.TrimSpace(jobDest.String)
				if kind == "remote_model" {
					dest = strings.ToLower(dest)
				}
			}
			return RunMemoryDestination{
				DestinationKind: kind,
				Destination:     dest,
			}, nil
		}
	}
	remote := provider == "openai_compatible" ||
		(externalHost.Valid && strings.TrimSpace(externalHost.String) != "") ||
		(decisionProvider.Valid && decisionProvider.String == "openai_compatible")
	if remote {
		host := ""
		if decisionHost.Valid && strings.TrimSpace(decisionHost.String) != "" {
			host = strings.ToLower(strings.TrimSpace(decisionHost.String))
		} else if externalHost.Valid && strings.TrimSpace(externalHost.String) != "" {
			host = strings.ToLower(strings.TrimSpace(externalHost.String))
		}
		out := RunMemoryDestination{
			DestinationKind: "remote_model",
			Destination:     host,
		}
		if overridesRaw.Valid && overridesRaw.String != "" && overridesRaw.String != "null" {
			var snapshot RemoteNoteOverrideSnapshot
			if err := json.Unmarshal([]byte(overridesRaw.String), &snapshot); err != nil {
				return RunMemoryDestination{}, err
			}
			if snapshot.Bound {
				out.NoteOverridesBound = true
				out.AllowedNoteOverrides = snapshot.NoteIDs
			}
		}
		return out, nil
	}
	// If this is a local specialist delegated inside an ExternalAgent-routed or
	// external-destination conversation (e.g. inbound MCP/A2A), inherit the root
	// turn's sensitivity scope and fail-closed override binding so local_only
	// beliefs cannot enter the parent conversation's history through
	// delegation_results.
	if rootJobDestKind.Valid {
		kind := strings.TrimSpace(rootJobDestKind.String)
		if kind != "" && kind != "local" {
			dest := ""
			if rootJobDest.Valid {
				dest = strings.TrimSpace(rootJobDest.String)
				if kind == "remote_model" {
					dest = strings.ToLower(dest)
				}
			}
			return RunMemoryDestination{
				DestinationKind:    kind,
				Destination:        dest,
				NoteOverridesBound: true,
			}, nil
		}
	}
	rootRemote := (rootProvider.Valid && rootProvider.String == "openai_compatible") ||
		(rootExternalHost.Valid && strings.TrimSpace(rootExternalHost.String) != "") ||
		(rootDecisionProvider.Valid && rootDecisionProvider.String == "openai_compatible")
	if rootRemote {
		host := ""
		if rootDecisionHost.Valid && strings.TrimSpace(rootDecisionHost.String) != "" {
			host = strings.ToLower(strings.TrimSpace(rootDecisionHost.String))
		} else if rootExternalHost.Valid && strings.TrimSpace(rootExternalHost.String) != "" {
			host = strings.ToLower(strings.TrimSpace(rootExternalHost.String))
		}
		out := RunMemoryDestination{
			DestinationKind:    "remote_model",
			Destination:        host,
			NoteOverridesBound: true,
		}
		if rootOverridesRaw.Valid && rootOverridesRaw.String != "" && rootOverridesRaw.String != "null" {
			var snapshot RemoteNoteOverrideSnapshot
			if err := json.Unmarshal([]byte(rootOverridesRaw.String), &snapshot); err != nil {
				return RunMemoryDestination{}, err
			}
			if snapshot.Bound {
				out.AllowedNoteOverrides = snapshot.NoteIDs
			}
		}
		return out, nil
	}
	return RunMemoryDestination{DestinationKind: "local"}, nil
}
