package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/teamfiles"
)

// TeamRootWritable reports whether TEAM_ROOT is writable by the orchestrator.
// Under Docker Compose `/team` is mounted read-only by default.
func (r *Repository) TeamRootWritable() bool {
	if r.teamStore == nil {
		return false
	}
	return r.teamStore.Writable()
}

type AgentProfileDocument struct {
	Profile               AgentProfile
	RawContent            string
	ContentHash           string
	Writable              bool
	DefaultStatus         teamfiles.DefaultStatus
	ShippedDefaultContent string
}

type PreviewAgentProfileEditResult struct {
	Preview            AgentProfile
	Diff               string
	AuthorityChanged   bool
	Stale              bool
	CurrentContentHash string
	Writable           bool
}

type SaveAgentProfileDocumentResult struct {
	Document         AgentProfileDocument
	Stale            bool
	Changed          bool
	AuthorityChanged bool
}

// GetAgentProfileDocument reads a specialist profile's raw AGENT.md document
// decorated with its persisted enablement and grant revision (OPS-003 / F8).
func (r *Repository) GetAgentProfileDocument(ctx context.Context, profileID string) (AgentProfileDocument, error) {
	if r.teamStore == nil {
		return AgentProfileDocument{}, ErrAgentProfileNotFound
	}
	doc, err := r.teamStore.GetDocument(profileID)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return AgentProfileDocument{}, ErrAgentProfileNotFound
		}
		return AgentProfileDocument{}, err
	}
	decorated, err := r.agentProfileWithSettings(ctx, doc.Profile)
	if err != nil {
		return AgentProfileDocument{}, err
	}
	return AgentProfileDocument{
		Profile:               decorated,
		RawContent:            doc.RawContent,
		ContentHash:           doc.ContentHash,
		Writable:              doc.Writable,
		DefaultStatus:         doc.DefaultStatus,
		ShippedDefaultContent: doc.ShippedDefaultContent,
	}, nil
}

// PreviewAgentProfileEdit validates an edited AGENT.md without writing disk and
// reports whether saving would invalidate an existing authority grant.
func (r *Repository) PreviewAgentProfileEdit(
	ctx context.Context,
	profileID string,
	rawContent string,
	expectedContentHash string,
) (PreviewAgentProfileEditResult, error) {
	if r.teamStore == nil {
		return PreviewAgentProfileEditResult{}, teamfiles.ErrTeamRootReadOnly
	}
	res, err := r.teamStore.PreviewEdit(profileID, rawContent, expectedContentHash)
	if err != nil {
		return PreviewAgentProfileEditResult{}, err
	}
	settings, err := r.agentProfileSettings(ctx)
	if err != nil {
		return PreviewAgentProfileEditResult{}, err
	}
	decorated := decorateAgentProfile(res.Preview, settings)
	authorityChanged := (res.ExistingRevision != "" && res.Preview.Revision != res.ExistingRevision) ||
		(decorated.GrantedRevision != "" && res.Preview.Revision != decorated.GrantedRevision)

	return PreviewAgentProfileEditResult{
		Preview:            decorated,
		Diff:               res.Diff,
		AuthorityChanged:   authorityChanged,
		Stale:              res.Stale,
		CurrentContentHash: res.CurrentContentHash,
		Writable:           res.Writable,
	}, nil
}

// SaveAgentProfileDocument atomically writes AGENT.md with compare-and-set on
// expectedContentHash (OPS-003 / F8b). Newly created profiles start disabled
// with no grant; edits to authority fields leave GrantedRevision mismatched so
// the profile moves to NeedsGrant until the owner re-reviews and re-grants.
func (r *Repository) SaveAgentProfileDocument(
	ctx context.Context,
	profileID string,
	rawContent string,
	expectedContentHash string,
	createNew bool,
) (SaveAgentProfileDocumentResult, error) {
	if r.teamStore == nil {
		return SaveAgentProfileDocumentResult{}, teamfiles.ErrTeamRootReadOnly
	}
	detached := context.WithoutCancel(ctx)
	var preWrite func() error
	if createNew {
		// Fail-closed ordering (Issue 3): clear any stale enablement/grant for
		// a recreated profile ID BEFORE AGENT.md lands on disk.
		preWrite = func() error {
			tx, txErr := r.db.BeginTx(detached, nil)
			if txErr != nil {
				return txErr
			}
			defer func() { _ = tx.Rollback() }()
			if _, execErr := tx.ExecContext(detached, `
				INSERT INTO agent_profile_settings (profile_id, enabled, granted_revision, granted_at, updated_at)
				VALUES (?, 0, NULL, NULL, ?)
				ON CONFLICT(profile_id) DO UPDATE SET
					enabled = 0,
					granted_revision = NULL,
					granted_at = NULL,
					updated_at = excluded.updated_at
			`, profileID, now()); execErr != nil {
				return execErr
			}
			return tx.Commit()
		}
	}
	saved, err := r.teamStore.SaveDocument(profileID, rawContent, expectedContentHash, createNew, preWrite)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return SaveAgentProfileDocumentResult{}, ErrAgentProfileNotFound
		}
		return SaveAgentProfileDocumentResult{}, err
	}

	if saved.Stale {
		var decorated AgentProfile
		if saved.Document.Profile.ID != "" {
			decorated, err = r.agentProfileWithSettings(ctx, saved.Document.Profile)
			if err != nil {
				return SaveAgentProfileDocumentResult{}, err
			}
		}
		return SaveAgentProfileDocumentResult{
			Document: AgentProfileDocument{
				Profile:               decorated,
				RawContent:            saved.Document.RawContent,
				ContentHash:           saved.Document.ContentHash,
				Writable:              saved.Document.Writable,
				DefaultStatus:         saved.Document.DefaultStatus,
				ShippedDefaultContent: saved.Document.ShippedDefaultContent,
			},
			Stale:   true,
			Changed: false,
		}, nil
	}

	if !saved.Changed {
		decorated, err := r.agentProfileWithSettings(ctx, saved.Document.Profile)
		if err != nil {
			return SaveAgentProfileDocumentResult{}, err
		}
		return SaveAgentProfileDocumentResult{
			Document: AgentProfileDocument{
				Profile:               decorated,
				RawContent:            saved.Document.RawContent,
				ContentHash:           saved.Document.ContentHash,
				Writable:              saved.Document.Writable,
				DefaultStatus:         saved.Document.DefaultStatus,
				ShippedDefaultContent: saved.Document.ShippedDefaultContent,
			},
			Stale:   false,
			Changed: false,
		}, nil
	}

	tx, err := r.db.BeginTx(detached, nil)
	if err != nil {
		return SaveAgentProfileDocumentResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var grantedRevision string
	var enabledInt int
	err = tx.QueryRowContext(detached,
		`SELECT enabled, COALESCE(granted_revision, '') FROM agent_profile_settings WHERE profile_id = ?`,
		profileID,
	).Scan(&enabledInt, &grantedRevision)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return SaveAgentProfileDocumentResult{}, err
	}

	authorityChanged := (saved.PreviousRevision != "" && saved.Document.Profile.Revision != saved.PreviousRevision) ||
		(grantedRevision != "" && saved.Document.Profile.Revision != grantedRevision)

	auditPayload, err := json.Marshal(map[string]any{
		"profileId":        profileID,
		"created":          createNew,
		"revision":         saved.Document.Profile.Revision,
		"authorityChanged": authorityChanged,
	})
	if err != nil {
		return SaveAgentProfileDocumentResult{}, err
	}
	if err := recordAuditTx(detached, tx, "", "client", "", "team.profile.saved", profileID, string(auditPayload)); err != nil {
		return SaveAgentProfileDocumentResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return SaveAgentProfileDocumentResult{}, err
	}

	decorated := AgentProfile{
		Profile:         saved.Document.Profile,
		Enabled:         enabledInt == 1,
		GrantedRevision: grantedRevision,
	}
	return SaveAgentProfileDocumentResult{
		Document: AgentProfileDocument{
			Profile:               decorated,
			RawContent:            saved.Document.RawContent,
			ContentHash:           saved.Document.ContentHash,
			Writable:              saved.Document.Writable,
			DefaultStatus:         saved.Document.DefaultStatus,
			ShippedDefaultContent: saved.Document.ShippedDefaultContent,
		},
		Stale:            false,
		Changed:          true,
		AuthorityChanged: authorityChanged,
	}, nil
}
