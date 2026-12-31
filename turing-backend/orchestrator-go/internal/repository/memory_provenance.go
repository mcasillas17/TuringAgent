package repository

import (
	"context"
	"database/sql"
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

// RunMemoryDestination reports whether a run targets a remote model and, when
// it does, its canonical destination host for sensitivity evaluation.
type RunMemoryDestination struct {
	DestinationKind string
	Destination     string
}

// RunMemoryDestination reads a run's execution destination from the
// orchestrator's own tables. Local runs return DestinationLocal; remote-model
// runs (openai_compatible or external agent) return DestinationRemoteModel
// together with the canonical endpoint host.
func (r *Repository) RunMemoryDestination(ctx context.Context, runID string) (RunMemoryDestination, error) {
	var provider string
	var externalHost sql.NullString
	var decisionProvider sql.NullString
	var decisionHost sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT
			run.model_provider,
			run.external_agent_host,
			decision.provider,
			decision.endpoint_host
		FROM agent_runs run
		LEFT JOIN run_egress_decisions decision ON decision.run_id = run.id
		WHERE run.id = ?
	`, runID).Scan(&provider, &externalHost, &decisionProvider, &decisionHost)
	if err != nil {
		return RunMemoryDestination{}, err
	}
	remote := provider == "openai_compatible" ||
		(externalHost.Valid && strings.TrimSpace(externalHost.String) != "") ||
		(decisionProvider.Valid && decisionProvider.String == "openai_compatible")
	if !remote {
		return RunMemoryDestination{DestinationKind: "local"}, nil
	}
	host := ""
	if decisionHost.Valid && strings.TrimSpace(decisionHost.String) != "" {
		host = strings.ToLower(strings.TrimSpace(decisionHost.String))
	} else if externalHost.Valid && strings.TrimSpace(externalHost.String) != "" {
		host = strings.ToLower(strings.TrimSpace(externalHost.String))
	}
	return RunMemoryDestination{
		DestinationKind: "remote_model",
		Destination:     host,
	}, nil
}
