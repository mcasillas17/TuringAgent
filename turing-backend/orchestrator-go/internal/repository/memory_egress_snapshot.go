package repository

import (
	"context"
	"database/sql"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
)

// memoryUnavailableDisabled, memoryUnavailableVaultMissing and
// memoryUnavailableSensitivityBlocked are the typed reasons this layer
// produces on its own, for the cases memoryfiles never sees: the user turned a
// tier off, the orchestrator has no vault, or the document's sensitivity class
// excludes this remote destination.
const (
	memoryUnavailableDisabled           = "disabled"
	memoryUnavailableVaultMissing       = string(memoryfiles.UnavailableVaultMissing)
	memoryUnavailableSensitivityBlocked = "sensitivity_blocked"
)

// MemoryPinnedDocument is persona.md or profile.md as one run would carry it.
//
// Content is the post-truncation bytes with the truncation notice already
// attached — what a model would actually be shown — because everything
// downstream (the fingerprint, the prompt, the disclosure) is a statement about
// that and not about the file on disk.
//
// Available and Reason are kept apart from Content on purpose: a document that
// could not be read pins nothing and says why, and an empty body is a different
// fact from an absent one.
type MemoryPinnedDocument struct {
	RelPath             string
	Content             string
	ContentHash         string
	Sensitivity         string
	SensitivityOverride bool
	Truncated           bool
	Available           bool
	Reason              string
	Detail              string
}

// MemoryEgressSnapshot is the whole of the pinned memory one send is decided
// over: the toggle, and the two pinned documents as they read at that moment.
type MemoryEgressSnapshot struct {
	Enabled bool
	Persona MemoryPinnedDocument
	Profile MemoryPinnedDocument
}

// MemoryEgressOptions configures how one run's pinned memory snapshot is
// resolved against per-tier/session/turn policy and sensitivity rules.
type MemoryEgressOptions struct {
	Policy          EffectiveMemoryPolicy
	Remote          bool
	DestinationKind string
	Destination     string
}

// Preimage projects the snapshot into the shape all three parties hash. The
// selected tools come from the caller because they are frozen elsewhere — by
// the routing decision, not by the vault — and the memory category depends on
// them as much as on the pins.
//
// Canonical is called here, at the one place this repository turns a read of
// the vault into the preimage everything downstream trusts: the fingerprint,
// and the frozen job body a worker will inject. An unavailable document should
// never carry Content today, but should is not a guarantee this projection
// gets to lean on for what a withheld tier is allowed to say it pinned.
func (s MemoryEgressSnapshot) Preimage(selectedTools []string) backendegress.MemorySnapshot {
	return backendegress.MemorySnapshot{
		PersonaID:                  s.Persona.RelPath,
		PersonaDisplayName:         s.Persona.RelPath,
		PersonaBody:                s.Persona.Content,
		PersonaContentHash:         s.Persona.ContentHash,
		PersonaWithheld:            !s.Persona.Available,
		PersonaSensitivity:         s.Persona.Sensitivity,
		PersonaSensitivityOverride: s.Persona.SensitivityOverride,
		ProfileID:                  s.Profile.RelPath,
		ProfileBody:                s.Profile.Content,
		ProfileContentHash:         s.Profile.ContentHash,
		ProfileWithheld:            !s.Profile.Available,
		ProfileSensitivity:         s.Profile.Sensitivity,
		ProfileSensitivityOverride: s.Profile.SensitivityOverride,
		MemoryToolsSelected:        backendegress.SelectedToolsIncludeMemory(selectedTools),
	}.Canonical()
}

// EgressMemorySnapshot reads the toggle and the two pinned documents in one
// operation, so the bytes a consent is granted over are the bytes that were on
// disk when the toggle was read.
//
// Exactly two files are opened. There is no walk, no index and no scan here:
// this runs on the send path and, in its transactional form, inside the enqueue
// transaction, where an unbounded traversal of a vault the user may be editing
// would hold a write lock for as long as their vault is large.
func (r *Repository) EgressMemorySnapshot(ctx context.Context) (MemoryEgressSnapshot, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return MemoryEgressSnapshot{}, err
	}
	defer func() { _ = tx.Rollback() }()
	snapshot, err := r.egressMemorySnapshotTx(ctx, tx)
	if err != nil {
		return MemoryEgressSnapshot{}, err
	}
	if err := tx.Commit(); err != nil {
		return MemoryEgressSnapshot{}, err
	}
	return snapshot, nil
}

// EgressMemorySnapshotForRun reads the two pinned documents under the given
// effective policy and remote destination sensitivity rules.
func (r *Repository) EgressMemorySnapshotForRun(ctx context.Context, opts MemoryEgressOptions) (MemoryEgressSnapshot, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return MemoryEgressSnapshot{}, err
	}
	defer func() { _ = tx.Rollback() }()
	snapshot, err := r.egressMemorySnapshotForRunTx(ctx, tx, opts)
	if err != nil {
		return MemoryEgressSnapshot{}, err
	}
	if err := tx.Commit(); err != nil {
		return MemoryEgressSnapshot{}, err
	}
	return snapshot, nil
}

// EgressMemorySnapshotFingerprint is the send path's one entry point: it reads
// the toggle and both pinned documents once and returns the fingerprint bound
// to the tools this run would carry, alongside the snapshot the disclosure is
// written from.
//
// One read, one fingerprint. A caller that read the vault and then hashed a
// second read could disclose one persona and bind another.
func (r *Repository) EgressMemorySnapshotFingerprint(
	ctx context.Context,
	selectedTools []string,
) (string, MemoryEgressSnapshot, error) {
	snapshot, err := r.EgressMemorySnapshot(ctx)
	if err != nil {
		return "", MemoryEgressSnapshot{}, err
	}
	fingerprint, err := backendegress.MemorySnapshotFingerprint(snapshot.Preimage(selectedTools))
	if err != nil {
		return "", MemoryEgressSnapshot{}, err
	}
	return fingerprint, snapshot, nil
}

// EgressMemorySnapshotFingerprintForRun reads the pinned documents under opts
// once and returns both the snapshot and its bound fingerprint.
func (r *Repository) EgressMemorySnapshotFingerprintForRun(
	ctx context.Context,
	selectedTools []string,
	opts MemoryEgressOptions,
) (string, MemoryEgressSnapshot, error) {
	snapshot, err := r.EgressMemorySnapshotForRun(ctx, opts)
	if err != nil {
		return "", MemoryEgressSnapshot{}, err
	}
	fingerprint, err := backendegress.MemorySnapshotFingerprint(snapshot.Preimage(selectedTools))
	if err != nil {
		return "", MemoryEgressSnapshot{}, err
	}
	return fingerprint, snapshot, nil
}

func (r *Repository) egressMemorySnapshotTx(ctx context.Context, q txQuerier) (MemoryEgressSnapshot, error) {
	global, err := memorySettingsTx(ctx, q)
	if err != nil {
		return MemoryEgressSnapshot{}, err
	}
	policy := ResolveEffectiveMemoryPolicy(global, MemoryControl{}, nil)
	return r.egressMemorySnapshotForRunTx(ctx, q, MemoryEgressOptions{Policy: policy})
}

func (r *Repository) egressMemorySnapshotForRunTx(ctx context.Context, q txQuerier, opts MemoryEgressOptions) (MemoryEgressSnapshot, error) {
	global, err := memorySettingsTx(ctx, q)
	if err != nil {
		return MemoryEgressSnapshot{}, err
	}
	sensitivities, err := memoryPinnedSensitivitiesTx(ctx, q)
	if err != nil {
		return MemoryEgressSnapshot{}, err
	}
	destKind := opts.DestinationKind
	if destKind == "" && opts.Remote {
		destKind = backendegress.DestinationRemoteModel
	}
	snapshot := MemoryEgressSnapshot{Enabled: global.Enabled}
	if !opts.Policy.Persona {
		snapshot.Persona = withheldPinnedDocument(memoryfiles.PersonaFileName, memoryUnavailableDisabled)
	} else if r.memoryVault == nil {
		snapshot.Persona = withheldPinnedDocument(memoryfiles.PersonaFileName, memoryUnavailableVaultMissing)
	} else {
		doc := pinnedDocument(r.memoryVault.LoadPersona(ctx))
		doc, err = applyPinnedSensitivityTx(ctx, q, doc, MemorySensitivityTargetPersona, sensitivities.Persona, destKind, opts.Destination)
		if err != nil {
			return MemoryEgressSnapshot{}, err
		}
		snapshot.Persona = doc
	}
	if !opts.Policy.Profile {
		snapshot.Profile = withheldPinnedDocument(memoryfiles.ProfileFileName, memoryUnavailableDisabled)
	} else if r.memoryVault == nil {
		snapshot.Profile = withheldPinnedDocument(memoryfiles.ProfileFileName, memoryUnavailableVaultMissing)
	} else {
		doc := pinnedDocument(r.memoryVault.LoadProfile(ctx))
		doc, err = applyPinnedSensitivityTx(ctx, q, doc, MemorySensitivityTargetProfile, sensitivities.Profile, destKind, opts.Destination)
		if err != nil {
			return MemoryEgressSnapshot{}, err
		}
		snapshot.Profile = doc
	}
	return snapshot, nil
}

func applyPinnedSensitivityTx(
	ctx context.Context,
	q rowQuerier,
	doc MemoryPinnedDocument,
	targetKind string,
	configuredSensitivity string,
	destinationKind string,
	destination string,
) (MemoryPinnedDocument, error) {
	if !doc.Available {
		return doc, nil
	}
	effective := backendegress.ResolvePinnedSensitivity(doc.Sensitivity, configuredSensitivity)
	doc.Sensitivity = effective
	if destinationKind == "" || destinationKind == backendegress.DestinationLocal {
		return doc, nil
	}
	allowed, overrideUsed, err := evaluateMemorySensitivityTx(
		ctx, q, targetKind, doc.RelPath, effective, destinationKind, destination,
	)
	if err != nil {
		return MemoryPinnedDocument{}, err
	}
	if !allowed {
		blocked := withheldPinnedDocument(doc.RelPath, memoryUnavailableSensitivityBlocked)
		blocked.Sensitivity = effective
		return blocked, nil
	}
	doc.SensitivityOverride = overrideUsed
	return doc, nil
}

func pinnedDocument(document memoryfiles.PinnedDocument) MemoryPinnedDocument {
	return MemoryPinnedDocument{
		RelPath:     document.RelPath,
		Content:     document.Content,
		ContentHash: document.ContentHash,
		Sensitivity: string(document.Sensitivity),
		Truncated:   document.Truncated,
		Available:   document.Available,
		Reason:      string(document.Reason),
		Detail:      document.Detail,
	}
}

// withheldPinnedDocument is the row for a tier that was never opened. It says
// which document it is about and why nothing came back, and it deliberately
// carries no hash: hashing the empty string here would produce a content hash
// for content that was never read.
func withheldPinnedDocument(relPath string, reason string) MemoryPinnedDocument {
	return MemoryPinnedDocument{RelPath: relPath, Available: false, Reason: reason}
}
