package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/skillfiles"
)

// SkillsRootWritable reports whether the configured skills directory is
// writable for SKL-002 quarantine installs and OPS-003 skill edits.
func (r *Repository) SkillsRootWritable() bool {
	if r.skillStore == nil {
		return false
	}
	return r.skillStore.Writable()
}

// StageSkillImport validates and stages an incoming skill bundle in
// SKILLS_ROOT/.turing-quarantine/ (SKL-002) and writes a content-free audit row.
func (r *Repository) StageSkillImport(
	ctx context.Context,
	skillID string,
	files []skillfiles.BundleFile,
	sourceURL string,
	expectedExistingBundleHash string,
) (skillfiles.StagedImport, error) {
	return r.StageSkillImportWithOrigin(ctx, skillID, files, sourceURL, expectedExistingBundleHash, "import")
}

// StageSkillImportWithOrigin validates and stages an incoming skill bundle
// with an explicit provenance origin ("import", "curated_registry", etc.) and
// writes a content-free audit row.
func (r *Repository) StageSkillImportWithOrigin(
	ctx context.Context,
	skillID string,
	files []skillfiles.BundleFile,
	sourceURL string,
	expectedExistingBundleHash string,
	origin string,
) (skillfiles.StagedImport, error) {
	if r.skillStore == nil {
		return skillfiles.StagedImport{}, skillfiles.ErrSkillsRootReadOnly
	}
	staged, err := r.skillStore.StageImport(skillID, files, sourceURL, expectedExistingBundleHash, origin)
	if err != nil {
		return skillfiles.StagedImport{}, err
	}
	if !staged.IdempotentNoChange {
		payload, marshalErr := json.Marshal(map[string]any{
			"importId":     staged.ImportID,
			"skillId":      staged.SkillID,
			"bundleHash":   staged.BundleHash,
			"findingCount": len(staged.Findings),
			"isNew":        staged.Diff.IsNewSkill,
			"origin":       staged.Origin,
		})
		if marshalErr == nil {
			action := "skill.import.staged"
			if origin == "curated_registry" {
				action = "skill.catalog.staged"
			}
			_ = r.recordSkillAudit(ctx, action, staged.SkillID, string(payload))
		}
	}
	return staged, nil
}

// ListStagedSkillImports lists pending quarantine bundles and rollback records.
func (r *Repository) ListStagedSkillImports() ([]skillfiles.StagedImport, []skillfiles.RollbackRecord, error) {
	if r.skillStore == nil {
		return nil, nil, nil
	}
	return r.skillStore.ListStagedImports()
}

// InstallStagedSkill atomically installs a reviewed quarantined skill bundle
// and enforces SKL-002's fail-closed security invariant: BEFORE any new bytes
// move onto disk (Issue 3), SQLite disables the skill and removes all
// capability grants so no new content can ever reach a prompt before the owner
// explicitly grants and enables it.
func (r *Repository) InstallStagedSkill(ctx context.Context, importID, expectedBundleHash string) (Skill, string, bool, error) {
	if r.skillStore == nil {
		return Skill{}, "", false, skillfiles.ErrSkillsRootReadOnly
	}
	detached := context.WithoutCancel(ctx)
	installed, err := r.skillStore.InstallStaged(importID, expectedBundleHash, func(skillID string) error {
		return r.disableAndClearSkillGrants(detached, skillID)
	})
	if err != nil {
		return Skill{}, "", false, err
	}
	if installed.IdempotentNoChange {
		stamp := now()
		if _, syncErr := r.db.ExecContext(detached, `
			UPDATE skill_proposals
			SET status = 'installed', resolved_at = ?, updated_at = ?
			WHERE import_id = ? AND status = 'pending'
		`, stamp, stamp, importID); syncErr != nil {
			return Skill{}, "", true, syncErr
		}
		skill, getErr := r.GetSkill(detached, installed.SkillID)
		return skill, "", true, getErr
	}

	files, err := r.scanSkills()
	if err != nil {
		return Skill{}, "", false, err
	}
	tx, err := r.db.BeginTx(detached, nil)
	if err != nil {
		return Skill{}, "", false, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := reconcileSkillsTx(detached, tx, files); err != nil {
		return Skill{}, "", false, err
	}
	if err := resetInstalledSkillStateTx(detached, tx, installed.SkillID); err != nil {
		return Skill{}, "", false, err
	}
	// Keep any linked SKL-003/SKL-004 proposal row synchronized when installed
	// directly via SKL-002 InstallStagedSkill.
	stamp := now()
	if _, err := tx.ExecContext(detached, `
		UPDATE skill_proposals
		SET status = 'installed', rollback_id = ?, resolved_at = ?, updated_at = ?
		WHERE import_id = ? AND status = 'pending'
	`, installed.RollbackID, stamp, stamp, importID); err != nil {
		return Skill{}, "", false, err
	}
	payload, err := json.Marshal(map[string]any{
		"importId":   importID,
		"skillId":    installed.SkillID,
		"bundleHash": installed.BundleHash,
		"rollbackId": installed.RollbackID,
	})
	if err != nil {
		return Skill{}, "", false, err
	}
	if err := recordAuditTx(detached, tx, "", "client", "", "skill.import.installed", installed.SkillID, string(payload)); err != nil {
		return Skill{}, "", false, err
	}
	decorated, err := decorateSkillsTx(detached, tx, files)
	if err != nil {
		return Skill{}, "", false, err
	}
	if err := tx.Commit(); err != nil {
		return Skill{}, "", false, err
	}
	skill, err := decoratedSkillByID(decorated, installed.SkillID)
	return skill, installed.RollbackID, false, err
}

// DiscardStagedSkillImport deletes a pending quarantined bundle.
func (r *Repository) DiscardStagedSkillImport(ctx context.Context, importID string) error {
	if r.skillStore == nil {
		return skillfiles.ErrSkillsRootReadOnly
	}
	skillID, err := r.skillStore.DiscardStaged(importID)
	if err != nil {
		return err
	}
	stamp := now()
	_, _ = r.db.ExecContext(context.WithoutCancel(ctx), `
		UPDATE skill_proposals
		SET status = 'discarded', resolved_at = ?, updated_at = ?
		WHERE import_id = ? AND status = 'pending'
	`, stamp, stamp, importID)
	payload, marshalErr := json.Marshal(map[string]any{
		"importId": importID,
		"skillId":  skillID,
	})
	if marshalErr == nil {
		_ = r.recordSkillAudit(ctx, "skill.import.discarded", skillID, string(payload))
	}
	return nil
}

// RollbackSkillInstall restores a skill to its pre-install snapshot (or removes
// a newly installed skill), resets enablement and capability grants fail-closed,
// and records a content-free audit row.
func (r *Repository) RollbackSkillInstall(ctx context.Context, rollbackID, expectedCurrentBundleHash string) (Skill, bool, error) {
	if r.skillStore == nil {
		return Skill{}, false, skillfiles.ErrSkillsRootReadOnly
	}
	detached := context.WithoutCancel(ctx)
	result, err := r.skillStore.RollbackInstall(rollbackID, expectedCurrentBundleHash, func(skillID string, _ bool) error {
		return r.disableAndClearSkillGrants(detached, skillID)
	})
	if err != nil {
		return Skill{}, false, err
	}
	files, err := r.scanSkills()
	if err != nil {
		return Skill{}, false, err
	}
	tx, err := r.db.BeginTx(detached, nil)
	if err != nil {
		return Skill{}, false, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := reconcileSkillsTx(detached, tx, files); err != nil {
		return Skill{}, false, err
	}
	if result.Removed {
		if _, err := tx.ExecContext(detached, `DELETE FROM skill_capability_grants WHERE skill_id = ?`, result.SkillID); err != nil {
			return Skill{}, false, err
		}
		if _, err := tx.ExecContext(detached, `DELETE FROM skill_settings WHERE skill_id = ?`, result.SkillID); err != nil {
			return Skill{}, false, err
		}
	} else {
		if err := resetInstalledSkillStateTx(detached, tx, result.SkillID); err != nil {
			return Skill{}, false, err
		}
	}
	stamp := now()
	if _, err := tx.ExecContext(detached, `
		UPDATE skill_proposals
		SET status = 'rolled_back', updated_at = ?
		WHERE rollback_id = ? AND status = 'installed'
	`, stamp, rollbackID); err != nil {
		return Skill{}, false, err
	}
	payload, err := json.Marshal(map[string]any{
		"rollbackId": rollbackID,
		"skillId":    result.SkillID,
		"removed":    result.Removed,
	})
	if err != nil {
		return Skill{}, false, err
	}
	if err := recordAuditTx(detached, tx, "", "client", "", "skill.import.rolled_back", result.SkillID, string(payload)); err != nil {
		return Skill{}, false, err
	}
	var decorated []Skill
	if !result.Removed {
		decorated, err = decorateSkillsTx(detached, tx, files)
		if err != nil {
			return Skill{}, false, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Skill{}, false, err
	}
	if result.Removed {
		return Skill{}, true, nil
	}
	skill, err := decoratedSkillByID(decorated, result.SkillID)
	return skill, false, err
}

// GetSkillDocument loads the raw SKILL.md document, content hash, and
// decorated skill state for the OPS-003 editor.
func (r *Repository) GetSkillDocument(ctx context.Context, skillID string) (Skill, string, string, bool, error) {
	if r.skillStore == nil {
		return Skill{}, "", "", false, ErrSkillNotFound
	}
	doc, err := r.skillStore.GetDocument(skillID)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Skill{}, "", "", false, ErrSkillNotFound
		}
		return Skill{}, "", "", false, err
	}
	skill, err := r.GetSkill(ctx, skillID)
	if err != nil {
		return Skill{}, "", "", false, err
	}
	return skill, doc.RawContent, doc.ContentHash, doc.Writable, nil
}

// PreviewSkillEdit validates an edited SKILL.md without modifying disk.
func (r *Repository) PreviewSkillEdit(skillID, rawContent, expectedContentHash string) (skillfiles.PreviewEditResult, error) {
	if r.skillStore == nil {
		return skillfiles.PreviewEditResult{}, skillfiles.ErrSkillsRootReadOnly
	}
	return r.skillStore.PreviewEdit(skillID, rawContent, expectedContentHash)
}

// SaveSkillDocument saves an authored SKILL.md with compare-and-set on
// expectedContentHash (OPS-003 / F8b), reusing SKL-002's validation, rollback
// snapshot, and install-disabled + zero-grants invariant whenever bytes change.
func (r *Repository) SaveSkillDocument(
	ctx context.Context,
	skillID string,
	rawContent string,
	expectedContentHash string,
	createNew bool,
) (Skill, string, string, bool, bool, bool, string, error) {
	if r.skillStore == nil {
		return Skill{}, "", "", false, false, false, "", skillfiles.ErrSkillsRootReadOnly
	}
	detached := context.WithoutCancel(ctx)
	saved, err := r.skillStore.SaveDocument(skillID, rawContent, expectedContentHash, createNew, func(id string) error {
		return r.disableAndClearSkillGrants(detached, id)
	})
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Skill{}, "", "", false, false, false, "", ErrSkillNotFound
		}
		return Skill{}, "", "", false, false, false, "", err
	}
	if saved.Stale {
		var skill Skill
		if saved.Document.ContentHash != "" {
			skill, _ = r.GetSkill(detached, skillID)
		}
		return skill, saved.Document.RawContent, saved.Document.ContentHash, saved.Document.Writable, true, false, "", nil
	}
	if !saved.Changed {
		skill, getErr := r.GetSkill(detached, skillID)
		return skill, saved.Document.RawContent, saved.Document.ContentHash, saved.Document.Writable, false, false, "", getErr
	}

	files, err := r.scanSkills()
	if err != nil {
		return Skill{}, "", "", false, false, false, "", err
	}
	tx, err := r.db.BeginTx(detached, nil)
	if err != nil {
		return Skill{}, "", "", false, false, false, "", err
	}
	defer func() { _ = tx.Rollback() }()

	if err := reconcileSkillsTx(detached, tx, files); err != nil {
		return Skill{}, "", "", false, false, false, "", err
	}
	// Reuse SKL-002's install-disabled + zero-grants invariant on every change.
	if err := resetInstalledSkillStateTx(detached, tx, skillID); err != nil {
		return Skill{}, "", "", false, false, false, "", err
	}
	payload, err := json.Marshal(map[string]any{
		"skillId":     skillID,
		"created":     createNew,
		"contentHash": saved.Document.ContentHash,
		"rollbackId":  saved.RollbackID,
	})
	if err != nil {
		return Skill{}, "", "", false, false, false, "", err
	}
	if err := recordAuditTx(detached, tx, "", "client", "", "skill.document.saved", skillID, string(payload)); err != nil {
		return Skill{}, "", "", false, false, false, "", err
	}
	decorated, err := decorateSkillsTx(detached, tx, files)
	if err != nil {
		return Skill{}, "", "", false, false, false, "", err
	}
	if err := tx.Commit(); err != nil {
		return Skill{}, "", "", false, false, false, "", err
	}
	skill, err := decoratedSkillByID(decorated, skillID)
	return skill, saved.Document.RawContent, saved.Document.ContentHash, saved.Document.Writable, false, true, saved.RollbackID, err
}

func (r *Repository) disableAndClearSkillGrants(ctx context.Context, skillID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := resetInstalledSkillStateTx(ctx, tx, skillID); err != nil {
		return err
	}
	return tx.Commit()
}

func resetInstalledSkillStateTx(ctx context.Context, tx *sql.Tx, skillID string) error {
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO skill_settings (skill_id, enabled) VALUES (?, 0)
		ON CONFLICT(skill_id) DO UPDATE SET enabled = 0
	`, skillID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM skill_capability_grants WHERE skill_id = ?`, skillID); err != nil {
		return err
	}
	return nil
}

func (r *Repository) recordSkillAudit(ctx context.Context, action, target, payloadJSON string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := recordAuditTx(ctx, tx, "", "client", "", action, target, payloadJSON); err != nil {
		return err
	}
	return tx.Commit()
}
