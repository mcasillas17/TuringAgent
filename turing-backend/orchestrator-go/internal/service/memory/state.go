package memory

import (
	"context"
	"errors"
	"path/filepath"
	"sort"
	"strings"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/persisttime"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"golang.org/x/sys/unix"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// maxCandidateListing bounds one listing of proposals. It is the repository's
// own ceiling; a page beyond it is a bug in the caller, not something to widen.
const maxCandidateListing = 200

// ListMemoryState is the whole page: what memory is doing, what it holds, and
// everything it could not read.
//
// It runs the writing reconcile pass first. This is the one user-facing read
// where that is right: the user is looking at their vault, so a note they
// hand-wrote should be adopted, a candidate whose file they deleted should be
// retired, and citations should catch up — all of which is invisible unless a
// pass that may write runs. A tool call never does this; search uses the
// read-only pass instead.
func (s *Server) ListMemoryState(ctx context.Context, _ *turingv1.ListMemoryStateRequest) (*turingv1.ListMemoryStateResponse, error) {
	tierSettings, sensitivities, err := s.readMemoryGovernance(ctx)
	if err != nil {
		return nil, err
	}
	settings := s.settingsProto(tierSettings, sensitivities)
	response := &turingv1.ListMemoryStateResponse{
		Settings:   settings,
		Tiers:      []*turingv1.MemoryTierState{},
		Notes:      []*turingv1.MemoryNote{},
		Candidates: []*turingv1.MemoryCandidate{},
	}
	if s.vault == nil {
		// A proposal the last run left in the inbox is still waiting on the
		// user, so it stays on the page: dropping it would say there is
		// nothing to decide when there is. What the page cannot do is speak
		// for the file — the row is Turing's record of what it wrote, kept for
		// the audit trail, not a second copy to serve when the vault the words
		// actually live in is unreachable.
		candidates, err := s.listCandidates(ctx, repository.MemoryCandidateQuery{Limit: maxCandidateListing})
		if err != nil {
			return nil, err
		}
		s.overlayCandidatesFromVault(ctx, candidates)
		response.Candidates = candidates
		response.Profile = &turingv1.MemoryProfile{
			UnavailableReason: turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_VAULT_MISSING,
			Sensitivity:       sensitivityProto(backendegress.ResolvePinnedSensitivity("", sensitivities.Profile)),
		}
		response.Persona = &turingv1.MemoryPersona{
			Status:            turingv1.MemoryNoteStatus_MEMORY_NOTE_STATUS_UNMANAGED,
			UnavailableReason: turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_VAULT_MISSING,
			Sensitivity:       sensitivityProto(backendegress.ResolvePinnedSensitivity("", sensitivities.Persona)),
		}
		return response, nil
	}

	view, err := s.readVault(ctx)
	if err != nil {
		return nil, err
	}
	if view.reason != turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_NONE &&
		settings.GetUnavailableReason() != turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_DISABLED {
		// A vault the pass could not read is stated on the settings row rather
		// than rendered as an empty, healthy vault — unless the row is already
		// saying the user turned memory off, which outranks it. The folder
		// problem is not lost: it stays on the tier it actually stops.
		settings.UnavailableReason = view.reason
		settings.ParseError = view.detail
	}
	response.Notes = view.notes
	response.Candidates = view.candidates
	response.Profile = s.profile(ctx, tierSettings, sensitivities)
	response.Persona = s.persona(ctx, tierSettings, sensitivities)
	response.Tiers = s.tiers(tierSettings, view, response.Profile, response.Persona)
	return response, nil
}

func (s *Server) GetMemorySettings(ctx context.Context, _ *turingv1.GetMemorySettingsRequest) (*turingv1.MemorySettings, error) {
	return s.settings(ctx)
}

// SetMemoryEnabled writes either the master memory toggle (tier UNSPECIFIED)
// or one per-tier toggle (persona, profile, or belief) and republishes the
// tool list when tool visibility may have changed.
//
// The republish happens only when the value actually moved: telling every
// connected worker to rebuild its tools because a setting was written to the
// value it already had is noise, and noise is how a real change gets missed.
func (s *Server) SetMemoryEnabled(ctx context.Context, req *turingv1.SetMemoryEnabledRequest) (*turingv1.MemorySettings, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "a memory toggle needs a value")
	}
	tierName, err := memoryToggleTierName(req.GetTier())
	if err != nil {
		return nil, err
	}
	changed, err := s.repo.SetMemoryTierEnabled(ctx, tierName, req.GetEnabled())
	if err != nil {
		return nil, memoryError(err, "write memory settings failed")
	}
	if changed {
		target := ServerName
		payload := map[string]any{"enabled": req.GetEnabled()}
		if tierName != "" {
			target = ServerName + "." + tierName
			payload["tier"] = tierName
		}
		s.record(ctx, "memory.enabled_changed", target, payload)
		if tierName == "" || tierName == repository.MemoryTierBelief || tierName == repository.MemoryTierProfile {
			s.notifyRegistryChanged()
		}
	}
	return s.settings(ctx)
}

func memoryToggleTierName(tier turingv1.MemoryTier) (string, error) {
	switch tier {
	case turingv1.MemoryTier_MEMORY_TIER_UNSPECIFIED:
		return "", nil
	case turingv1.MemoryTier_MEMORY_TIER_PERSONA:
		return repository.MemoryTierPersona, nil
	case turingv1.MemoryTier_MEMORY_TIER_PROFILE:
		return repository.MemoryTierProfile, nil
	case turingv1.MemoryTier_MEMORY_TIER_BELIEF:
		return repository.MemoryTierBelief, nil
	default:
		return "", status.Error(codes.InvalidArgument, "per-tier memory toggles support persona, profile, or belief")
	}
}

func (s *Server) readMemoryGovernance(ctx context.Context) (repository.MemoryTierSettings, repository.MemoryPinnedSensitivities, error) {
	tierSettings, err := s.repo.MemorySettings(ctx)
	if err != nil {
		return repository.MemoryTierSettings{}, repository.MemoryPinnedSensitivities{}, memoryError(err, "read memory settings failed")
	}
	sensitivities, err := s.repo.MemoryPinnedSensitivities(ctx)
	if err != nil {
		return repository.MemoryTierSettings{}, repository.MemoryPinnedSensitivities{}, memoryError(err, "read memory sensitivity settings failed")
	}
	return tierSettings, sensitivities, nil
}

// settings describes what memory is doing, in the order a person can act on.
//
// A toggle that is off outranks every other reason. "Memory is off" is a
// decision the user made and the one thing on this row they can change; a vault
// that has since gone missing is a fact about a folder. Reporting the folder
// instead would invite them to go and fix it and expect memory back — so the
// row keeps saying DISABLED, and the vault's own trouble is reported beside the
// tier it actually stops from being read.
func (s *Server) settings(ctx context.Context) (*turingv1.MemorySettings, error) {
	tierSettings, sensitivities, err := s.readMemoryGovernance(ctx)
	if err != nil {
		return nil, err
	}
	return s.settingsProto(tierSettings, sensitivities), nil
}

func (s *Server) settingsProto(
	tierSettings repository.MemoryTierSettings,
	sensitivities repository.MemoryPinnedSensitivities,
) *turingv1.MemorySettings {
	settings := &turingv1.MemorySettings{
		Enabled:            tierSettings.Enabled,
		AutoExtractEnabled: tierSettings.AutoExtract,
		UnavailableReason:  turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_NONE,
		TierToggles: &turingv1.MemoryTierToggles{
			PersonaEnabled:     tierSettings.Persona,
			ProfileEnabled:     tierSettings.Profile,
			BeliefEnabled:      tierSettings.Belief,
			PersonaSensitivity: sensitivityProto(backendegress.ResolvePinnedSensitivity("", sensitivities.Persona)),
			ProfileSensitivity: sensitivityProto(backendegress.ResolvePinnedSensitivity("", sensitivities.Profile)),
		},
	}
	if s.vault != nil {
		// The path handed to the client is the display root and never the one
		// the orchestrator opens: under Compose that is a container mount
		// point, and telling a desktop user their memory is at `/memory` names
		// a place they cannot go. Writability, by contrast, is a fact about the
		// vault itself, so it is answered against the vault.
		settings.VaultRoot = presentableVaultRoot(s.displayRoot)
		settings.VaultWritable = unix.Access(s.vault.Root(), unix.W_OK) == nil
	}
	switch {
	case !tierSettings.Enabled:
		settings.UnavailableReason = turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_DISABLED
	case s.vault == nil:
		settings.UnavailableReason = turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_VAULT_MISSING
	}
	return settings
}

// presentableVaultRoot is the last check before a path is shown to a person as
// somewhere to go.
//
// Config refuses anything that is not a clean absolute path at load, so this is
// a second answer to a question that already has one — deliberately, because
// the failure it guards is silent. A display root that is relative, or that
// still contains a traversal, renders as a plausible-looking instruction and
// somebody eventually pastes it into a terminal. Saying nothing is the honest
// answer to "where is my memory?" when nothing usable is known, and naming the
// container's own mount point instead would be worse than saying nothing.
func presentableVaultRoot(root string) string {
	if root == "" || !filepath.IsAbs(root) || filepath.Clean(root) != root {
		return ""
	}
	return root
}

// vaultView is one pass over the vault, in the shapes the public surface needs.
type vaultView struct {
	notes      []*turingv1.MemoryNote
	candidates []*turingv1.MemoryCandidate
	beliefs    int
	reason     turingv1.MemoryUnavailableReason
	detail     string
}

func (s *Server) readVault(ctx context.Context) (vaultView, error) {
	view := vaultView{
		notes:      []*turingv1.MemoryNote{},
		candidates: []*turingv1.MemoryCandidate{},
		reason:     turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_NONE,
	}
	report, reconcileErr := s.repo.ReconcileMemoryVault(ctx)
	if reconcileErr != nil {
		if errors.Is(reconcileErr, context.Canceled) || errors.Is(reconcileErr, context.DeadlineExceeded) {
			return view, memoryError(reconcileErr, "reconcile memory vault failed")
		}
		view.reason = turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_VAULT_UNREADABLE
		view.detail = "the vault could not be reconciled; open it and check the folder is readable"
	}
	// The render pass goes through the repository, not straight at the vault,
	// so it shares the lock and the cache the reconcile above just filled.
	// Walking the user's whole vault a second time to draw one page is a walk
	// too many, and two independent walks can disagree about what is in it.
	scan, scanErr := s.repo.ScanMemoryVault(ctx)
	if scanErr != nil {
		if errors.Is(scanErr, context.Canceled) || errors.Is(scanErr, context.DeadlineExceeded) {
			return view, memoryError(scanErr, "scan memory vault failed")
		}
		view.reason = turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_VAULT_UNREADABLE
		view.detail = "the vault could not be read; open it and check the folder is readable"
		// A walk that refused says nothing about what is waiting in the inbox.
		// The proposals are rows, they are still pending, and answering with an
		// empty list would tell the user there is nothing to decide about
		// themselves while a claim about them sits in their vault waiting on
		// them — which is the one answer that is not true.
		//
		// They are served the way every other read with no whole-vault walk
		// behind it serves them: one confined read per proposal. A folder too
		// large to index or too damaged to enumerate is not a file nobody can
		// open, and the read that a decision performs is this same read — so
		// the page shows the words the decision will be checked against, or it
		// shows nothing and says why.
		candidates, err := s.listCandidates(ctx, repository.MemoryCandidateQuery{Limit: maxCandidateListing})
		if err != nil {
			return view, err
		}
		s.overlayCandidatesFromVault(ctx, candidates)
		view.candidates = candidates
		sortCandidatesByInboxPath(view.candidates)
		return view, nil
	}
	if !scan.Completeness.Beliefs.Complete || !scan.Completeness.Inbox.Complete {
		view.reason = turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_VAULT_UNREADABLE
		view.detail = "part of the vault could not be listed, so this is not the whole of it"
	}

	drafts := make(map[string]struct{}, len(report.Index.UnmanagedInboxDrafts))
	for _, path := range report.Index.UnmanagedInboxDrafts {
		drafts[path] = struct{}{}
	}
	// Inbox files Turing wrote and then lost the record of: a creation that
	// died between the write and its transaction. Nothing in the database
	// claims them, so no decision RPC will take them — but they are claims
	// about the user sitting in the user's vault, and leaving them off the
	// page is the one outcome that makes them invisible as well as undecidable.
	orphans := make(map[string]struct{}, len(report.Index.OrphanInboxNotes))
	for _, path := range report.Index.OrphanInboxNotes {
		orphans[path] = struct{}{}
	}
	// What the pass could not account for, by path. A note it stepped over is
	// still on this page and still readable, and without this it would arrive
	// looking like every other note while quietly never turning up in search —
	// which, to the person whose memory it is, is indistinguishable from one
	// Turing decided to forget.
	//
	// A rename the pass held back lands here for the same reason and is not a
	// lesser case: the file is in the vault under its new name, the row still
	// names the old one, and search answers from the row. Rendering it as an
	// ordinary note would be presenting a stale projection as the current one.
	refused := make(map[string]string, len(report.Index.Errors)+len(report.Index.ContestedPaths))
	for _, issue := range report.Index.Errors {
		if _, already := refused[issue.RelPath]; !already {
			refused[issue.RelPath] = issue.Reason
		}
	}
	for _, issue := range report.Index.ContestedPaths {
		if _, already := refused[issue.RelPath]; !already {
			refused[issue.RelPath] = issue.Reason
		}
	}
	// Collect beliefs and inbox entries first so all belief provenance session
	// IDs are resolved in a single batched query rather than one query per note.
	inbox := make(map[string]memoryfiles.NoteRow, len(scan.Notes))
	beliefRows := make([]memoryfiles.NoteRow, 0, len(scan.Notes))
	for _, row := range scan.Notes {
		switch row.Area {
		case memoryfiles.AreaBeliefs:
			beliefRows = append(beliefRows, row)
			view.beliefs++
		case memoryfiles.AreaInbox:
			inbox[row.RelPath] = row
			if _, unmanaged := drafts[row.RelPath]; unmanaged {
				view.candidates = append(view.candidates, unmanagedDraftProto(row))
				continue
			}
			if _, untracked := orphans[row.RelPath]; untracked {
				view.candidates = append(view.candidates, untrackedInboxProto(row))
			}
		}
	}
	evidenceByNote := make(map[string][]repository.MemoryNoteEvidence, len(beliefRows))
	indexedByNote := make(map[string]repository.MemoryNote, len(beliefRows))
	provSessionIDs := make([]string, 0, len(beliefRows))
	beliefNoteIDs := make([]string, 0, len(beliefRows))
	for _, row := range beliefRows {
		if row.NoteID == "" {
			continue
		}
		beliefNoteIDs = append(beliefNoteIDs, row.NoteID)
		if indexed, idxErr := s.repo.MemoryNoteByID(ctx, row.NoteID); idxErr == nil {
			indexedByNote[row.NoteID] = indexed
		}
		if evidence, evErr := s.repo.MemoryNoteEvidence(ctx, row.NoteID); evErr == nil {
			evidenceByNote[row.NoteID] = evidence
			for _, cited := range evidence {
				provSessionIDs = append(provSessionIDs, cited.SessionID)
			}
		}
	}
	revisionCounts, err := s.repo.MemoryNoteRevisionCounts(ctx, beliefNoteIDs)
	if err != nil {
		return view, memoryError(err, "read memory revision counts failed")
	}
	resolvedBeliefSessions, err := s.repo.ResolveMemoryProvenanceSessions(ctx, provSessionIDs)
	if err != nil {
		return view, memoryError(err, "resolve memory provenance failed")
	}
	for _, row := range beliefRows {
		indexed, hasIndexed := indexedByNote[row.NoteID]
		view.notes = append(view.notes, beliefProto(row, refused[row.RelPath], indexed, hasIndexed, revisionCounts[row.NoteID], evidenceByNote[row.NoteID], resolvedBeliefSessions))
	}
	// Every candidate row, not just the pending ones: a decided candidate is
	// deleted outright, so what is left is exactly what is still sitting in the
	// inbox — including one withdrawn because its conversation was deleted,
	// whose file is still there and would otherwise vanish from the page while
	// staying on disk.
	managed, err := s.listCandidates(ctx, repository.MemoryCandidateQuery{Limit: maxCandidateListing})
	if err != nil {
		return view, err
	}
	for _, candidate := range managed {
		overlayCandidateFile(candidate, inbox, unseenInboxReason(scan.Completeness.Inbox))
	}
	view.candidates = append(view.candidates, managed...)
	sortCandidatesByInboxPath(view.candidates)
	return view, nil
}

// sortCandidatesByInboxPath is the one order the inbox is presented in, so a
// page redrawn after a failed walk does not reshuffle itself under the user.
func sortCandidatesByInboxPath(candidates []*turingv1.MemoryCandidate) {
	sort.SliceStable(candidates, func(i int, j int) bool {
		return candidates[i].GetInboxPath() < candidates[j].GetInboxPath()
	})
}

// unseenInboxReason says what it means that the walk did not find a proposal's
// file.
//
// Over a complete listing it means the file is not there: reconcile retires
// such a row once it can see the whole inbox, and this is the narrow window
// before it has. Over a listing the walk could not finish it means nobody
// looked — the file may be sitting in the folder untouched — and reporting it
// as missing would put a sentence on the page that the server has no grounds
// for. Both withhold the body; only one of them is entitled to say the file is
// gone.
func unseenInboxReason(inbox memoryfiles.AreaScan) turingv1.MemoryUnavailableReason {
	if inbox.Complete {
		return turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_VAULT_MISSING
	}
	return turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_VAULT_UNREADABLE
}

// overlayCandidateFile makes a listed proposal say what its file says.
//
// The database row is Turing's record of what it proposed; the file is what the
// user is looking at, and the vault is a vault precisely so they can open it
// and rewrite the claim before deciding. Serving the row's copy would show one
// text and carry the decision against another — and the hash the client sends
// back is compared against the file, so a stale hash would refuse every
// decision the page offered.
//
// Only content, hash and kind come from the file. Identity, provenance, source
// and lifecycle are the row's, because the file cannot know them.
//
// unseen is what it means that the walk did not turn this proposal's file up,
// which depends on whether the walk could see the whole inbox.
func overlayCandidateFile(
	candidate *turingv1.MemoryCandidate,
	inbox map[string]memoryfiles.NoteRow,
	unseen turingv1.MemoryUnavailableReason,
) {
	row, found := inbox[candidate.GetInboxPath()]
	if !found {
		// The walk did not find this proposal's file. Either it is not there,
		// or the walk could not finish looking — a proposal whose text nobody
		// read is not one to offer a decision on in either case.
		withholdCandidateBody(candidate, unseen)
		return
	}
	if row.ParseError != "" {
		// The bytes are in the vault and they are not a note. What the row
		// holds is what Turing wrote before the user opened the file, so
		// serving it here would show text the file no longer says above a
		// token taken over bytes nobody could parse — and every decision the
		// page then offered would be checked against the file and refused.
		// The same answer every other read gives for the same file: identity,
		// path and lifecycle kept, text and token withheld, and the parse
		// failure said out loud.
		withholdCandidateBody(candidate, turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_CONTENT_PARSE_FAILED)
		candidate.ParseError = row.ParseError
		return
	}
	candidate.Content = candidateBodyText(row.Body)
	candidate.ContentHash = row.ContentHash
	candidate.Kind = candidateKindProto(string(row.Kind))
	candidate.Sensitivity = sensitivityProto(string(row.Sensitivity.EffectiveForBelief()))
	if row.UntrustedExternal {
		candidate.Provenance = externalMCPProvenance(row.SourceClientID, row.SourceClientName)
	}
}

func externalMCPProvenance(clientID, clientName string) []*turingv1.MemoryProvenance {
	label := strings.TrimSpace(clientName)
	if label == "" {
		label = strings.TrimSpace(clientID)
	}
	if label == "" {
		label = "external client"
	}
	sourceID := "external_mcp"
	if trimmed := strings.TrimSpace(clientID); trimmed != "" {
		sourceID = "external_mcp:" + trimmed
	}
	return []*turingv1.MemoryProvenance{{
		Kind:               turingv1.MemoryProvenanceKind_MEMORY_PROVENANCE_KIND_IMPORTED,
		SourceSessionId:    sourceID,
		SourceSessionTitle: "External MCP (" + label + ")",
		EvidenceCount:      1,
	}}
}

// candidateBodyText is the claim as the user reads it, without the blank line
// the note renderer puts between the frontmatter and the body or the newline it
// ends the file with. Those two are the file's shape, not the proposal's words,
// and a client that showed them would render every proposal with a leading
// blank line the model never wrote. Nothing inside the claim is touched.
func candidateBodyText(body string) string {
	return strings.Trim(body, "\r\n")
}

// overlayCandidatesFromVault is the same rule as overlayCandidateFile for the
// reads that have no whole-vault walk to draw on: one confined read per
// proposal, bounded by the listing ceiling above it.
//
// It exists so every path that serves a managed proposal serves the same text
// and the same token. A read that skipped it would hand the client the row's
// hash, which the decision then compares against the file and refuses — a page
// whose buttons never work.
//
// A vault that is not attached at all takes the same answer rather than a
// typed refusal, so one rule covers every surface: the proposal is still listed
// and still identifiable, and the one thing withheld is what only the file can
// say. Refusing the call outright would take the whole inbox off the page over
// a folder that is merely unreachable, and telling the user nothing is waiting
// is the one answer that is not true.
func (s *Server) overlayCandidatesFromVault(ctx context.Context, candidates []*turingv1.MemoryCandidate) {
	for _, candidate := range candidates {
		if !candidate.GetManaged() {
			continue
		}
		if s.vault == nil {
			withholdCandidateBody(candidate, turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_VAULT_MISSING)
			continue
		}
		note, err := s.vault.ReadInboxNote(ctx, candidate.GetInboxPath())
		if err != nil {
			withholdCandidateBody(candidate, unavailableProto(memoryfiles.UnavailableReasonFor(err), false))
			candidate.ParseError = err.Error()
			continue
		}
		candidate.Content = candidateBodyText(note.Body)
		candidate.ContentHash = note.ContentHash
		candidate.Kind = candidateKindProto(string(note.Kind))
		candidate.Sensitivity = sensitivityProto(string(note.Sensitivity.EffectiveForBelief()))
		if note.UntrustedExternal {
			candidate.Provenance = externalUntrustedProvenance(note.Source, note.SourceClientID, note.SourceClientName)
		}
	}
}

// withholdCandidateBody leaves a proposal on the page and takes its claim off
// it: no text, and no compare-and-set token.
//
// The row still holds both, because a decision has to be auditable against
// what Turing originally wrote. Neither is an answer to "what is in the user's
// inbox right now" — the vault is a vault precisely so they can rewrite it —
// and serving the row's copy would show text nobody can confirm is still there
// above a hash the decision compares against a file the server cannot open, so
// every button the page offered would be refused. What is left is what the row
// genuinely knows: which proposal this is, where it lives, and why it cannot
// be read.
func withholdCandidateBody(candidate *turingv1.MemoryCandidate, reason turingv1.MemoryUnavailableReason) {
	candidate.Content = ""
	candidate.ContentHash = ""
	candidate.UnavailableReason = reason
}

// beliefProto renders one belief. refusal is what the writing pass said about
// this file, if it said anything: the pass may have read the note perfectly
// well and still been unable to give it an identity or bring its citations
// back in line, and that is the difference between a note that is memory and a
// note that is only a file. It is carried on the same line the client already
// shows for a note something is structurally wrong with, and only when the
// scan itself had nothing to say — the scan looked at the bytes, this looked at
// what could be done with them, and the first is the more specific answer.
func beliefProto(
	row memoryfiles.NoteRow,
	refusal string,
	indexed repository.MemoryNote,
	hasIndexed bool,
	revisionCount int,
	evidence []repository.MemoryNoteEvidence,
	resolved map[string]repository.MemoryProvenanceSession,
) *turingv1.MemoryNote {
	note := &turingv1.MemoryNote{
		NoteId:            row.NoteID,
		Path:              row.RelPath,
		Title:             row.Title,
		Content:           row.Content,
		ContentHash:       row.ContentHash,
		Status:            noteStatusProto(string(row.Status)),
		Tier:              turingv1.MemoryTier_MEMORY_TIER_BELIEF,
		Sensitivity:       sensitivityProto(string(row.Sensitivity.EffectiveForBelief())),
		ParseError:        row.ParseError,
		UnavailableReason: turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_NONE,
		Provenance:        []*turingv1.MemoryProvenance{},
	}
	if row.ParseError != "" {
		note.UnavailableReason = turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_CONTENT_PARSE_FAILED
	}
	if refusal != "" {
		note.ParseError = refusal
	}
	if row.NoteID == "" {
		return note
	}
	if hasIndexed {
		note.Status = noteStatusProto(indexed.Status)
		note.Sensitivity = sensitivityProto(indexed.Sensitivity)
		note.CurrentRevisionId = indexed.CurrentRevisionID
		note.RevisionCount = int32(revisionCount)
		note.SupersededByNoteId = indexed.SupersededByNoteID
		note.SupersededAt = timestampProto(indexed.SupersededAt)
		note.CreatedAt = timestampProto(indexed.CreatedAt)
		note.UpdatedAt = timestampProto(indexed.UpdatedAt)
	}
	withdrawn := row.EvidenceWithdrawn || (hasIndexed && indexed.Status == repository.MemoryNoteStatusWithdrawn)
	note.Provenance = buildNoteProvenance(evidence, resolved, withdrawn)
	return note
}

// untrackedInboxProto describes an inbox file Turing wrote and then lost the
// record of — a creation that died between the write and the transaction that
// would have described it.
//
// It is unmanaged for the same mechanical reason a hand-dropped draft is: there
// is no row, so there is no candidate id, and every decision RPC refuses it.
// What it is not is the user's own draft, and the flag says so — telling them
// they wrote a claim about themselves that a model wrote would be a lie about
// authorship, and the guidance a client offers for the two is different. The
// file is listed, never rewritten and never deleted here: the reservation still
// tracks it, and a file the user may already have read is not something to
// remove on a guess.
func untrackedInboxProto(row memoryfiles.NoteRow) *turingv1.MemoryCandidate {
	candidate := unmanagedDraftProto(row)
	candidate.Untracked = true
	return candidate
}

// unmanagedDraftProto describes a file the user put in the inbox themselves.
//
// It carries no candidate id because there is no row: nothing in the database
// claims this file, nothing will rewrite it, and every decision RPC will refuse
// it. Moving it into beliefs/ is the user's own action, in their own editor.
func unmanagedDraftProto(row memoryfiles.NoteRow) *turingv1.MemoryCandidate {
	candidate := &turingv1.MemoryCandidate{
		Kind:              turingv1.MemoryCandidateKind_MEMORY_CANDIDATE_KIND_UNSPECIFIED,
		InboxPath:         row.RelPath,
		Content:           row.Content,
		ContentHash:       row.ContentHash,
		State:             turingv1.MemoryCandidateState_MEMORY_CANDIDATE_STATE_UNSPECIFIED,
		Managed:           false,
		Sensitivity:       sensitivityProto(string(row.Sensitivity.EffectiveForBelief())),
		ParseError:        row.ParseError,
		UnavailableReason: turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_NONE,
		Provenance:        []*turingv1.MemoryProvenance{},
	}
	if row.ParseError != "" {
		candidate.UnavailableReason = turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_CONTENT_PARSE_FAILED
	}
	// An untrusted external MCP proposal written without a session anchor is
	// never attributed to the user as "Your own draft": mark it untracked and
	// surface its external MCP provenance explicitly.
	if row.UntrustedExternal {
		candidate.Untracked = true
		candidate.Provenance = externalUntrustedProvenance(row.Source, row.SourceClientID, row.SourceClientName)
	}
	return candidate
}

func externalUntrustedProvenance(source, sourceID, sourceName string) []*turingv1.MemoryProvenance {
	switch source {
	case "local_import":
		label := "Local import"
		if sourceName != "" {
			label = "Local import (" + sourceName + ")"
		}
		return []*turingv1.MemoryProvenance{{
			Kind:               turingv1.MemoryProvenanceKind_MEMORY_PROVENANCE_KIND_IMPORTED,
			SourceSessionId:    sourceID,
			SourceSessionTitle: label,
		}}
	case "connector":
		label := "Connector"
		if sourceName != "" {
			label = "Connector (" + sourceName + ")"
		}
		return []*turingv1.MemoryProvenance{{
			Kind:               turingv1.MemoryProvenanceKind_MEMORY_PROVENANCE_KIND_IMPORTED,
			SourceSessionId:    sourceID,
			SourceSessionTitle: label,
		}}
	default:
		return externalMCPProvenance(sourceID, sourceName)
	}
}

// ListMemoryCandidates lists the inbox.
//
// An unfiltered listing is the whole inbox, which includes the drafts the user
// dropped in themselves — those have no state and no kind, so they appear only
// here and drop out the moment either filter is applied, which is the honest
// answer rather than pretending they carry a lifecycle they do not have.
func (s *Server) ListMemoryCandidates(ctx context.Context, req *turingv1.ListMemoryCandidatesRequest) (*turingv1.ListMemoryCandidatesResponse, error) {
	query := repository.MemoryCandidateQuery{Limit: maxCandidateListing}
	kind := turingv1.MemoryCandidateKind_MEMORY_CANDIDATE_KIND_UNSPECIFIED
	if req != nil {
		state, err := candidateStateName(req.GetState())
		if err != nil {
			return nil, err
		}
		query.State = state
		kind = req.GetKind()
	}
	var candidates []*turingv1.MemoryCandidate
	var err error
	if query.State == "" && kind == turingv1.MemoryCandidateKind_MEMORY_CANDIDATE_KIND_UNSPECIFIED && s.vault != nil {
		view, viewErr := s.readVault(ctx)
		if viewErr != nil {
			return nil, viewErr
		}
		candidates = view.candidates
	} else {
		if candidates, err = s.listCandidates(ctx, query); err != nil {
			return nil, err
		}
		// A filtered listing has no whole-vault walk behind it, so the same
		// "the file is what the user is looking at" rule is applied one
		// proposal at a time. The kind filter below then reads the kind the
		// file declares rather than the one the row remembers.
		s.overlayCandidatesFromVault(ctx, candidates)
	}
	if kind != turingv1.MemoryCandidateKind_MEMORY_CANDIDATE_KIND_UNSPECIFIED {
		filtered := make([]*turingv1.MemoryCandidate, 0, len(candidates))
		for _, candidate := range candidates {
			if candidate.GetKind() == kind {
				filtered = append(filtered, candidate)
			}
		}
		candidates = filtered
	}
	response := &turingv1.ListMemoryCandidatesResponse{
		Candidates:        candidates,
		UnavailableReason: turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_NONE,
	}
	enabled, err := s.repo.MemoryEnabled(ctx)
	if err != nil {
		return nil, memoryError(err, "read memory settings failed")
	}
	// The same order the settings row uses. Memory being off is a decision the
	// user made and the one thing here they can change; a vault that is not
	// attached is a fact about a folder, and it is what the listing says when
	// nothing outranks it — because every proposal in this response is one
	// nobody could read.
	switch {
	case !enabled:
		response.UnavailableReason = turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_DISABLED
	case s.vault == nil:
		response.UnavailableReason = turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_VAULT_MISSING
	}
	return response, nil
}

func (s *Server) listCandidates(ctx context.Context, query repository.MemoryCandidateQuery) ([]*turingv1.MemoryCandidate, error) {
	rows, err := s.repo.ListMemoryCandidates(ctx, query)
	if err != nil {
		return nil, memoryError(err, "list memory candidates failed")
	}
	sessionIDs := make([]string, 0, len(rows))
	for _, row := range rows {
		sessionIDs = append(sessionIDs, row.EvidenceRefs...)
	}
	resolved, err := s.repo.ResolveMemoryProvenanceSessions(ctx, sessionIDs)
	if err != nil {
		return nil, memoryError(err, "resolve memory provenance failed")
	}
	candidates := make([]*turingv1.MemoryCandidate, 0, len(rows))
	for _, row := range rows {
		candidates = append(candidates, candidateProto(row, resolved))
	}
	return candidates, nil
}

func (s *Server) GetMemoryCandidate(ctx context.Context, req *turingv1.GetMemoryCandidateRequest) (*turingv1.MemoryCandidate, error) {
	if req == nil || req.GetCandidateId() == "" {
		return nil, status.Error(codes.InvalidArgument, "candidate_id is required")
	}
	candidate, err := s.repo.MemoryCandidateByID(ctx, req.GetCandidateId())
	if err != nil {
		return nil, memoryError(err, "read memory candidate failed")
	}
	resolved, err := s.repo.ResolveMemoryProvenanceSessions(ctx, candidate.EvidenceRefs)
	if err != nil {
		return nil, memoryError(err, "resolve memory provenance failed")
	}
	proposal := candidateProto(candidate, resolved)
	s.overlayCandidatesFromVault(ctx, []*turingv1.MemoryCandidate{proposal})
	return proposal, nil
}

// PromoteMemoryCandidate accepts a belief.
//
// Only a belief: a profile edit rewrites the user's profile document and goes
// through ApplyMemoryProfile, which has the compare-and-set that protects it.
// The expected hash is checked here before anything moves, so a decision
// composed against text that has since changed is refused rather than applied
// to text the user never read.
func (s *Server) PromoteMemoryCandidate(ctx context.Context, req *turingv1.PromoteMemoryCandidateRequest) (*turingv1.PromoteMemoryCandidateResponse, error) {
	if req == nil || req.GetCandidateId() == "" {
		return nil, status.Error(codes.InvalidArgument, "candidate_id is required")
	}
	editedContent := req.GetEditedContent()
	expectedHash := candidateCompareAndSet(req.GetExpectedCandidateHash(), deprecatedPromoteHash(req))
	if editedContent != "" {
		if strings.TrimSpace(editedContent) == "" {
			return nil, status.Error(codes.InvalidArgument, "edited_content must not be empty")
		}
		if expectedHash == "" {
			return nil, status.Error(codes.InvalidArgument, "expected_candidate_hash is required when promoting with edited_content")
		}
	}
	switch req.GetTargetTier() {
	case turingv1.MemoryTier_MEMORY_TIER_UNSPECIFIED, turingv1.MemoryTier_MEMORY_TIER_BELIEF:
	default:
		return nil, status.Error(codes.InvalidArgument, "a promoted candidate becomes a belief; no other tier is written this way")
	}
	candidate, err := s.repo.MemoryCandidateByID(ctx, req.GetCandidateId())
	if err != nil {
		return nil, memoryError(err, "read memory candidate failed")
	}
	note, err := s.repo.PromoteMemoryCandidate(ctx, repository.MemoryCandidateDecision{
		CandidateID:           candidate.CandidateID,
		ExpectedCandidateHash: expectedHash,
		EditedContent:         editedContent,
	})
	if err != nil {
		if errors.Is(err, repository.ErrMemoryCandidateKind) {
			return nil, status.Error(codes.FailedPrecondition, "this is a profile edit; apply it to the profile instead")
		}
		return nil, memoryError(err, "promote memory candidate failed")
	}
	resolved, _ := s.repo.ResolveMemoryProvenanceSessions(ctx, candidate.EvidenceRefs)
	decided := candidateProto(candidate, resolved)
	decided.State = turingv1.MemoryCandidateState_MEMORY_CANDIDATE_STATE_PROMOTED
	decided.PromotedNoteId = note.NoteID
	title := ""
	if parsed, parseErr := memoryfiles.ParseNote(note.Path, note.Content); parseErr == nil {
		title = parsed.Title
	}
	noteProvenance := s.noteProvenanceProto(ctx, note.NoteID, note.Status == repository.MemoryNoteStatusWithdrawn)
	return &turingv1.PromoteMemoryCandidateResponse{
		Candidate: decided,
		Note: &turingv1.MemoryNote{
			NoteId:             note.NoteID,
			Path:               note.Path,
			Title:              title,
			Content:            note.Content,
			ContentHash:        note.ContentHash,
			Status:             noteStatusProto(note.Status),
			Tier:               turingv1.MemoryTier_MEMORY_TIER_BELIEF,
			Sensitivity:        sensitivityProto(note.Sensitivity),
			CurrentRevisionId:  note.CurrentRevisionID,
			RevisionCount:      1,
			SupersededByNoteId: note.SupersededByNoteID,
			SupersededAt:       timestampProto(note.SupersededAt),
			CreatedAt:          timestampProto(note.CreatedAt),
			UpdatedAt:          timestampProto(note.UpdatedAt),
			UnavailableReason:  turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_NONE,
			Provenance:         noteProvenance,
		},
	}, nil
}

// RejectMemoryCandidate refuses a proposal: the row and the file both go.
func (s *Server) RejectMemoryCandidate(ctx context.Context, req *turingv1.RejectMemoryCandidateRequest) (*turingv1.RejectMemoryCandidateResponse, error) {
	if req == nil || req.GetCandidateId() == "" {
		return nil, status.Error(codes.InvalidArgument, "candidate_id is required")
	}
	candidate, err := s.repo.MemoryCandidateByID(ctx, req.GetCandidateId())
	if err != nil {
		return nil, memoryError(err, "read memory candidate failed")
	}
	if err := s.repo.RejectMemoryCandidate(ctx, repository.MemoryCandidateDecision{
		CandidateID:           candidate.CandidateID,
		ExpectedCandidateHash: candidateCompareAndSet(req.GetExpectedCandidateHash(), deprecatedRejectHash(req)),
	}); err != nil {
		return nil, memoryError(err, "reject memory candidate failed")
	}
	resolved, _ := s.repo.ResolveMemoryProvenanceSessions(ctx, candidate.EvidenceRefs)
	decided := candidateProto(candidate, resolved)
	decided.State = turingv1.MemoryCandidateState_MEMORY_CANDIDATE_STATE_REJECTED
	return &turingv1.RejectMemoryCandidateResponse{Candidate: decided}, nil
}

func (s *Server) GetMemoryProfile(ctx context.Context, _ *turingv1.GetMemoryProfileRequest) (*turingv1.MemoryProfile, error) {
	tierSettings, sensitivities, err := s.readMemoryGovernance(ctx)
	if err != nil {
		return nil, err
	}
	return s.profile(ctx, tierSettings, sensitivities), nil
}

// ApplyMemoryProfile writes profile.md on the authority of a profile_edit the
// user is looking at, under compare-and-set against the profile itself.
func (s *Server) ApplyMemoryProfile(ctx context.Context, req *turingv1.ApplyMemoryProfileRequest) (*turingv1.ApplyMemoryProfileResponse, error) {
	if req == nil || req.GetCandidateId() == "" {
		return nil, status.Error(codes.InvalidArgument, "candidate_id is required: Turing writes the profile only on the authority of a proposal")
	}
	if strings.TrimSpace(req.GetContent()) == "" {
		return nil, status.Error(codes.InvalidArgument, "content is required")
	}
	candidate, err := s.repo.MemoryCandidateByID(ctx, req.GetCandidateId())
	if err != nil {
		return nil, memoryError(err, "read memory candidate failed")
	}
	applied, err := s.repo.ApplyMemoryProfileCandidate(ctx, repository.ApplyMemoryProfileInput{
		CandidateID: candidate.CandidateID,
		// The profile's own compare-and-set, and the only place
		// expected_content_hash still means the profile document.
		ExpectedContentHash:   req.GetExpectedContentHash(),
		Content:               req.GetContent(),
		ExpectedCandidateHash: req.GetExpectedCandidateHash(),
	})
	if err != nil {
		if errors.Is(err, repository.ErrMemoryCandidateKind) || errors.Is(err, memoryfiles.ErrKind) {
			return nil, status.Error(codes.FailedPrecondition, "this is a belief; promote it instead")
		}
		return nil, memoryError(err, "apply memory profile failed")
	}
	document := applied.Document
	s.record(ctx, "memory.profile.applied", candidate.CandidateID, map[string]any{"kind": candidate.Kind})
	return &turingv1.ApplyMemoryProfileResponse{
		CleanupPending: applied.CleanupPending,
		Profile: &turingv1.MemoryProfile{
			Content:           document.Content,
			ContentHash:       document.ContentHash,
			Status:            turingv1.MemoryNoteStatus_MEMORY_NOTE_STATUS_MANAGED,
			UnavailableReason: turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_NONE,
			PinnedTruncated:   document.PinnedTruncated,
			PinnedBytes:       int32(document.PinnedBytes),
		},
	}, nil
}

// deprecatedPromoteHash and deprecatedRejectHash read the field this server
// asks clients to stop sending.
//
// Reading it is the point. A server is the one component that has to go on
// honouring a name it has deprecated, because the alternative is a client built
// before the split arriving with no compare-and-set at all and having its user's
// decision applied to text they never read. The linter is told so here, in one
// place, rather than at every call site.
func deprecatedPromoteHash(req *turingv1.PromoteMemoryCandidateRequest) string {
	return req.GetExpectedContentHash() //nolint:staticcheck // deliberately still honoured; see above
}

func deprecatedRejectHash(req *turingv1.RejectMemoryCandidateRequest) string {
	return req.GetExpectedContentHash() //nolint:staticcheck // deliberately still honoured; see above
}

// candidateCompareAndSet picks the token a decision is checked against.
//
// There is one candidate compare-and-set, and it names the candidate *file* as
// it reads now — the bytes every listing serves and the bytes the user was
// shown. expected_content_hash on a decision is the older spelling of the same
// question and is accepted as an alias, so a client built before the field was
// split is not left with no compare-and-set at all. It used to be checked
// against the database row instead, which is what made every proposal the user
// edited in their vault permanently undecidable: the page could only ever send
// the file's hash, and the row's was the only one that would be accepted.
func candidateCompareAndSet(candidateHash string, deprecatedRowHash string) string {
	if candidateHash != "" {
		return candidateHash
	}
	return deprecatedRowHash
}

func (s *Server) profile(
	ctx context.Context,
	tierSettings repository.MemoryTierSettings,
	sensitivities repository.MemoryPinnedSensitivities,
) *turingv1.MemoryProfile {
	document, reason, detail := s.editableDocument(ctx, tierSettings.ProfileActive(), func(ctx context.Context) memoryfiles.EditableDocument {
		return s.vault.EditableProfile(ctx)
	})
	effectiveSensitivity := effectivePinnedSensitivity(document.Sensitivity, sensitivities.Profile)
	return &turingv1.MemoryProfile{
		Content:           document.Content,
		ContentHash:       document.ContentHash,
		Status:            turingv1.MemoryNoteStatus_MEMORY_NOTE_STATUS_MANAGED,
		ParseError:        detail,
		UnavailableReason: reason,
		PinnedTruncated:   document.PinnedTruncated,
		PinnedBytes:       int32(document.PinnedBytes),
		Sensitivity:       sensitivityProto(effectiveSensitivity),
	}
}

// tiers reports the three tiers memory has, each with what it holds and why it
// could not be read when that is the answer.
//
// The pinned rows are derived from the documents the response already carries
// rather than read a second time: two reads of the same file can disagree, and
// a tier row saying "no persona" beside a persona row holding one is exactly
// the kind of disagreement a user cannot resolve.
func (s *Server) tiers(
	tierSettings repository.MemoryTierSettings,
	view vaultView,
	profile *turingv1.MemoryProfile,
	persona *turingv1.MemoryPersona,
) []*turingv1.MemoryTierState {
	beliefCandidates, profileCandidates := 0, 0
	for _, candidate := range view.candidates {
		switch candidate.GetKind() {
		case turingv1.MemoryCandidateKind_MEMORY_CANDIDATE_KIND_BELIEF:
			beliefCandidates++
		case turingv1.MemoryCandidateKind_MEMORY_CANDIDATE_KIND_PROFILE_EDIT:
			profileCandidates++
		}
	}
	personaTier := &turingv1.MemoryTierState{
		Tier:              turingv1.MemoryTier_MEMORY_TIER_PERSONA,
		Enabled:           tierSettings.PersonaActive(),
		UnavailableReason: persona.GetUnavailableReason(),
		ParseError:        persona.GetParseError(),
	}
	if strings.TrimSpace(persona.GetContent()) != "" {
		personaTier.NoteCount = 1
	}
	profileTier := &turingv1.MemoryTierState{
		Tier:                  turingv1.MemoryTier_MEMORY_TIER_PROFILE,
		Enabled:               tierSettings.ProfileActive(),
		PendingCandidateCount: int32(profileCandidates),
		UnavailableReason:     profile.GetUnavailableReason(),
		ParseError:            profile.GetParseError(),
	}
	// Both rows count what memory actually holds, which is what survives
	// trimming. The documents now arrive whole rather than pre-trimmed by the
	// pinned projection, so the trim has to happen here or a profile holding
	// nothing but whitespace would be counted as a profile.
	if strings.TrimSpace(profile.GetContent()) != "" {
		profileTier.NoteCount = 1
	}
	beliefTier := &turingv1.MemoryTierState{
		Tier:                  turingv1.MemoryTier_MEMORY_TIER_BELIEF,
		Enabled:               tierSettings.BeliefActive(),
		NoteCount:             int32(view.beliefs),
		PendingCandidateCount: int32(beliefCandidates),
		UnavailableReason:     view.reason,
		ParseError:            view.detail,
	}
	if !tierSettings.BeliefActive() && view.reason == turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_NONE {
		// Memory or the belief tier being off is why this tier is idle, unless
		// the vault has a problem of its own — in which case the tier is where
		// that problem is visible, since the settings row is busy saying
		// DISABLED.
		beliefTier.UnavailableReason = turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_DISABLED
	}
	return []*turingv1.MemoryTierState{personaTier, profileTier, beliefTier}
}

func (s *Server) noteProvenanceProto(ctx context.Context, noteID string, withdrawn bool) []*turingv1.MemoryProvenance {
	evidence, err := s.repo.MemoryNoteEvidence(ctx, noteID)
	if err != nil {
		return []*turingv1.MemoryProvenance{}
	}
	sessionIDs := make([]string, 0, len(evidence))
	for _, cited := range evidence {
		sessionIDs = append(sessionIDs, cited.SessionID)
	}
	resolved, err := s.repo.ResolveMemoryProvenanceSessions(ctx, sessionIDs)
	if err != nil {
		// Never fall back to raw stored session IDs when provenance lookup
		// fails, because a specialist's stored ID is a hidden delegation ID.
		return []*turingv1.MemoryProvenance{}
	}
	return buildNoteProvenance(evidence, resolved, withdrawn)
}

func buildNoteProvenance(
	evidence []repository.MemoryNoteEvidence,
	resolved map[string]repository.MemoryProvenanceSession,
	withdrawn bool,
) []*turingv1.MemoryProvenance {
	out := make([]*turingv1.MemoryProvenance, 0, len(evidence))
	for _, cited := range evidence {
		sourceID := cited.SessionID
		sourceTitle := ""
		if entry, ok := resolved[cited.SessionID]; ok {
			sourceID = entry.DisplaySessionID
			sourceTitle = entry.DisplayTitle
		}
		out = append(out, &turingv1.MemoryProvenance{
			Kind:               turingv1.MemoryProvenanceKind_MEMORY_PROVENANCE_KIND_PROMOTED_FROM_CANDIDATE,
			SourceSessionId:    sourceID,
			SourceSessionTitle: sourceTitle,
			Withdrawn:          withdrawn,
			EvidenceCount:      int32(cited.Count),
		})
	}
	if withdrawn && len(out) == 0 {
		out = append(out, &turingv1.MemoryProvenance{
			Kind:          turingv1.MemoryProvenanceKind_MEMORY_PROVENANCE_KIND_PROMOTED_FROM_CANDIDATE,
			Withdrawn:     true,
			EvidenceCount: 0,
		})
	}
	return out
}

func candidateProto(candidate repository.MemoryCandidate, resolved map[string]repository.MemoryProvenanceSession) *turingv1.MemoryCandidate {
	proposal := &turingv1.MemoryCandidate{
		CandidateId:       candidate.CandidateID,
		Kind:              candidateKindProto(candidate.Kind),
		InboxPath:         candidate.InboxPath,
		Content:           candidate.Body,
		ContentHash:       candidate.ContentHash,
		State:             candidateStateProto(candidate.State),
		PromotedNoteId:    candidate.PromotedNoteID,
		CreatedAt:         timestampProto(candidate.CreatedAt),
		UpdatedAt:         timestampProto(candidate.UpdatedAt),
		DecidedAt:         timestampProto(candidate.DecidedAt),
		Managed:           true,
		Sensitivity:       sensitivityProto(candidate.Sensitivity),
		Origin:            candidateOriginProto(candidate.Origin),
		UnavailableReason: turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_NONE,
		Provenance:        make([]*turingv1.MemoryProvenance, 0, len(candidate.EvidenceRefs)),
	}
	withdrawn := candidate.State == repository.MemoryCandidateStateWithdrawn
	// The refs are server-derived: one per conversation the proposal was
	// written in. A withdrawn proposal is one whose conversation was deleted,
	// so what it rests on now is nothing, and the count says nothing rather
	// than repeating the one it used to have.
	evidenceCount := int32(1)
	if withdrawn {
		evidenceCount = 0
	}
	for _, ref := range candidate.EvidenceRefs {
		sourceID := ref
		sourceTitle := ""
		if entry, ok := resolved[ref]; ok {
			sourceID = entry.DisplaySessionID
			sourceTitle = entry.DisplayTitle
		}
		proposal.Provenance = append(proposal.Provenance, &turingv1.MemoryProvenance{
			Kind:               turingv1.MemoryProvenanceKind_MEMORY_PROVENANCE_KIND_PROMOTED_FROM_CANDIDATE,
			SourceSessionId:    sourceID,
			SourceSessionTitle: sourceTitle,
			Withdrawn:          withdrawn,
			WithdrawnAt:        timestampProto(candidate.DecidedAt),
			EvidenceCount:      evidenceCount,
		})
	}
	// Withdrawn with no refs left would arrive looking like a proposal that
	// never had a source at all. Say the withdrawal instead.
	if withdrawn && len(proposal.Provenance) == 0 {
		proposal.Provenance = append(proposal.Provenance, &turingv1.MemoryProvenance{
			Kind:          turingv1.MemoryProvenanceKind_MEMORY_PROVENANCE_KIND_PROMOTED_FROM_CANDIDATE,
			Withdrawn:     true,
			WithdrawnAt:   timestampProto(candidate.DecidedAt),
			EvidenceCount: 0,
		})
	}
	return proposal
}

func candidateKindProto(kind string) turingv1.MemoryCandidateKind {
	switch kind {
	case repository.MemoryCandidateKindBelief:
		return turingv1.MemoryCandidateKind_MEMORY_CANDIDATE_KIND_BELIEF
	case repository.MemoryCandidateKindProfileEdit:
		return turingv1.MemoryCandidateKind_MEMORY_CANDIDATE_KIND_PROFILE_EDIT
	default:
		return turingv1.MemoryCandidateKind_MEMORY_CANDIDATE_KIND_UNSPECIFIED
	}
}

func candidateStateProto(state string) turingv1.MemoryCandidateState {
	switch state {
	case repository.MemoryCandidateStatePending:
		return turingv1.MemoryCandidateState_MEMORY_CANDIDATE_STATE_PENDING
	case repository.MemoryCandidateStateProfileApplying:
		return turingv1.MemoryCandidateState_MEMORY_CANDIDATE_STATE_PROFILE_APPLYING
	case repository.MemoryCandidateStatePromoted:
		return turingv1.MemoryCandidateState_MEMORY_CANDIDATE_STATE_PROMOTED
	case repository.MemoryCandidateStateRejected:
		return turingv1.MemoryCandidateState_MEMORY_CANDIDATE_STATE_REJECTED
	case repository.MemoryCandidateStateWithdrawn:
		return turingv1.MemoryCandidateState_MEMORY_CANDIDATE_STATE_WITHDRAWN
	default:
		return turingv1.MemoryCandidateState_MEMORY_CANDIDATE_STATE_UNSPECIFIED
	}
}

func candidateStateName(state turingv1.MemoryCandidateState) (string, error) {
	switch state {
	case turingv1.MemoryCandidateState_MEMORY_CANDIDATE_STATE_UNSPECIFIED:
		return "", nil
	case turingv1.MemoryCandidateState_MEMORY_CANDIDATE_STATE_PENDING:
		return repository.MemoryCandidateStatePending, nil
	case turingv1.MemoryCandidateState_MEMORY_CANDIDATE_STATE_PROFILE_APPLYING:
		return repository.MemoryCandidateStateProfileApplying, nil
	case turingv1.MemoryCandidateState_MEMORY_CANDIDATE_STATE_PROMOTED:
		return repository.MemoryCandidateStatePromoted, nil
	case turingv1.MemoryCandidateState_MEMORY_CANDIDATE_STATE_REJECTED:
		return repository.MemoryCandidateStateRejected, nil
	case turingv1.MemoryCandidateState_MEMORY_CANDIDATE_STATE_WITHDRAWN:
		return repository.MemoryCandidateStateWithdrawn, nil
	default:
		return "", status.Error(codes.InvalidArgument, "that is not a memory candidate state")
	}
}

func noteStatusProto(noteStatus string) turingv1.MemoryNoteStatus {
	switch noteStatus {
	case repository.MemoryNoteStatusManaged:
		return turingv1.MemoryNoteStatus_MEMORY_NOTE_STATUS_MANAGED
	case repository.MemoryNoteStatusUnmanaged:
		return turingv1.MemoryNoteStatus_MEMORY_NOTE_STATUS_UNMANAGED
	case repository.MemoryNoteStatusWithdrawn:
		return turingv1.MemoryNoteStatus_MEMORY_NOTE_STATUS_WITHDRAWN
	default:
		return turingv1.MemoryNoteStatus_MEMORY_NOTE_STATUS_UNSPECIFIED
	}
}

// unavailableProto never answers NONE for a document that was not read. NONE is
// the server saying "nothing is wrong", and saying that about an empty vault is
// how a client renders a failure as a healthy, empty page.
func unavailableProto(reason memoryfiles.UnavailableReason, available bool) turingv1.MemoryUnavailableReason {
	switch reason {
	case memoryfiles.UnavailableVaultMissing:
		return turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_VAULT_MISSING
	case memoryfiles.UnavailableVaultUnreadable:
		return turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_VAULT_UNREADABLE
	case memoryfiles.UnavailableContentParse:
		return turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_CONTENT_PARSE_FAILED
	case memoryfiles.UnavailableContentTooLarge:
		return turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_CONTENT_TOO_LARGE
	default:
		if !available {
			return turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_VAULT_UNREADABLE
		}
		return turingv1.MemoryUnavailableReason_MEMORY_UNAVAILABLE_REASON_NONE
	}
}

func timestampProto(value string) *timestamppb.Timestamp {
	if value == "" {
		return nil
	}
	// A row this server itself wrote parses canonically; a row written by an
	// older build is one of the legacy shapes. A timestamp that parses as
	// neither is left unset rather than guessed at.
	parsed, err := persisttime.ParseCanonical(value)
	if err != nil {
		parsed, err = persisttime.ParseLegacy(value)
		if err != nil {
			return nil
		}
	}
	return timestamppb.New(parsed)
}
