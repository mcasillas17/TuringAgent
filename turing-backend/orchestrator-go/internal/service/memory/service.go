package memory

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/embeddings"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ServerName is the pseudo-server every memory tool is registered under. It has
// no MCP process behind it: the orchestrator dispatches these calls itself, so
// its tool rows carry a NULL mcp_server_id (see repository.IsPseudoServerName).
const ServerName = "memory"

// The three tools, and the whole of what a model may do with memory. There is
// no delete, no rename and no write outside the inbox, because none of those
// are things a model gets to decide about what the user is remembered as.
const (
	ToolSearch   = "memory.search"
	ToolRead     = "memory.read"
	ToolRemember = "memory.remember"
)

// promotionSourceChangedMessage is what a caller is told when a promotion was
// abandoned because the candidate stopped being the file that was read.
//
// It is one sentence for every way that can happen — another writer took the
// name, an editor saved over it in place, the original could not be taken off
// its name at all — because those differ only in detail the caller cannot act
// on, and the detail is exactly what must not be handed out: the vault's own
// sentence names the candidate's path and the reserved name a copy may have
// been kept under.
const promotionSourceChangedMessage = "this proposal changed while it was being promoted; read it again and decide on what it says now"

// unprovableEntryMessage is what a caller is told when a rejection was refused
// because nothing could open the file it names.
//
// It is the one refusal here that ends in an instruction, because it is the one
// the user can clear themselves and the only one that otherwise has no way
// forward: the proposal cannot be shown, cannot be accepted, and cannot be
// thrown away either. It names no path and repeats no word of the file.
const unprovableEntryMessage = "Turing could not open this proposal to check it is still the same file, so it left it alone; make the file readable in your vault and reject it again"

// AuditRecorder is the redacted trail a user action leaves behind.
//
// Two methods, because memory writes two different kinds of row. Record is for
// a decision the person made about their whole account — the toggle, an applied
// profile — which belongs to no conversation and is correlated to nothing.
// RecordForExistingRun is for what a model did inside one conversation, and it
// insists the run still exists: a memory row that named no run would sit
// outside the reach of the session-deletion scrub forever.
type AuditRecorder interface {
	Record(ctx context.Context, correlationID string, actorType string, actorID string, action string, target string, payload map[string]any) error
	RecordForExistingRun(ctx context.Context, runID string, actorType string, actorID string, action string, target string, payload map[string]any) (bool, error)
}

// RegistryChangeNotifier republishes the tool list to connected workers. The
// memory toggle has to reach a running worker without a restart, and this is
// the same fan-out the MCP registry and integrations already use.
type RegistryChangeNotifier interface {
	NotifyMCPRegistryChanged(context.Context) error
}

// ApprovalEnforcer consumes the approval a caller-enforced tool call depends
// on. memory.remember is approval_required by default, and the orchestrator is
// the component executing it, so the check has to happen on this side.
type ApprovalEnforcer interface {
	ConsumeApprovalForThirdParty(ctx context.Context, approvalID string, runID string, serverName string, serverID string, toolName string, args map[string]any) error
}

// UnattendedRefuser fails and publishes an unattended run whose memory call
// violated its automation's allowlist ceiling. The runtime implements it.
type UnattendedRefuser interface {
	RefuseUnattendedCall(ctx context.Context, runID string, block repository.UnattendedToolBlock) error
}

const defaultExtractionTimeout = 5 * time.Second

// Server owns the memory surface: the public facet a person reads and decides
// through, and the internal facet the runtime discovers and dispatches through.
// Both share one instance, because the toggle and the vault are one thing.
type Server struct {
	repo              *repository.Repository
	vault             *memoryfiles.Vault
	audit             AuditRecorder
	notifier          RegistryChangeNotifier
	approvals         ApprovalEnforcer
	unattendedRefuser UnattendedRefuser
	extractor         LocalCandidateExtractor
	extractionTimeout time.Duration
	extractMu         sync.Mutex
	extractCancel     context.CancelFunc
	extractCh         chan string
	extractWG         sync.WaitGroup
	embedder          embeddings.Embedder
	cursorKey         [32]byte
	// displayRoot is the vault named the way the person using it would name
	// it, and it is the only thing MemorySettings.vault_root ever carries.
	//
	// It is separate from vault.Root() because the two are not the same path
	// under Compose: the orchestrator opens `/memory`, which exists inside one
	// container, and the folder the user can actually open is on their own
	// disk. Nothing here reads it except the settings response — every open,
	// confinement check and refusal goes through the vault, which knows its own
	// root and never consults this.
	displayRoot string
}

func New(repo *repository.Repository, vault *memoryfiles.Vault, audit AuditRecorder) *Server {
	return &Server{
		repo:              repo,
		vault:             vault,
		audit:             audit,
		extractor:         DeterministicLocalExtractor{},
		extractionTimeout: defaultExtractionTimeout,
	}
}

// SetLocalExtractor overrides the strictly local post-run candidate extractor
// (used by tests to inject deterministic timeout or malformed-output probes).
func (s *Server) SetLocalExtractor(extractor LocalCandidateExtractor) {
	if extractor == nil {
		s.extractor = DeterministicLocalExtractor{}
		return
	}
	s.extractor = extractor
}

// SetExtractionTimeout bounds each post-run extraction call. Non-positive
// values restore the default bound.
func (s *Server) SetExtractionTimeout(timeout time.Duration) {
	if timeout <= 0 {
		s.extractionTimeout = defaultExtractionTimeout
		return
	}
	s.extractionTimeout = timeout
}

// SetMemoryDisplayRoot names the vault for the person using it. It is a
// configured string, not anything derived from a request, and it is set once at
// startup for the same reason the vault is.
func (s *Server) SetMemoryDisplayRoot(root string) { s.displayRoot = root }

func (s *Server) SetRegistryChangeNotifier(notifier RegistryChangeNotifier) { s.notifier = notifier }
func (s *Server) SetApprovalEnforcer(enforcer ApprovalEnforcer)             { s.approvals = enforcer }
func (s *Server) SetUnattendedRefuser(refuser UnattendedRefuser)            { s.unattendedRefuser = refuser }
func (s *Server) SetEmbedder(embedder embeddings.Embedder)                  { s.embedder = embedder }
func (s *Server) SetCursorHMACKey(key [32]byte)                             { s.cursorKey = key }

func (s *Server) notifyRegistryChanged() {
	if s.notifier == nil {
		return
	}
	if err := s.notifier.NotifyMCPRegistryChanged(context.Background()); err != nil {
		log.Printf("notify runtime of memory registry change: %v", err)
	}
}

func (s *Server) record(ctx context.Context, action string, target string, payload map[string]any) {
	if s.audit == nil {
		return
	}
	if err := s.audit.Record(ctx, "", "client", "", action, target, payload); err != nil {
		log.Printf("record %s for %s: %v", action, target, err)
	}
}

// recordForRun writes the trail entry for something a model did inside one
// conversation, correlated to the run so that deleting the conversation can
// reach it.
//
// The one failure it reports is the run being gone, and it is a hard failure
// on purpose. There is no fallback to Record: the session-deletion scrub finds
// memory rows through the session's runs, so an uncorrelated row is residue
// the user can never withdraw. And an insert that found no run means the
// conversation is being withdrawn or already has been — the candidate went
// with it through the session cascade, or is about to — so there is no
// proposal left for a success to be about.
//
// A genuine write failure is logged and swallowed, like every other audit
// write in this orchestrator. It is the opposite case: the run is still there,
// the proposal is durable and sitting in the user's inbox, and refusing the
// call would only invite a retry that files the claim a second time. A missing
// row is a gap in the trail; two identical proposals are a mess in the vault
// the user has to clean up.
//
// actorID is deliberately empty. "runtime" is the whole of the identity there
// is to state — the orchestrator dispatched this itself — and a bounded empty
// id is honest where an invented one would not be.
func (s *Server) recordForRun(ctx context.Context, runID string, action string, target string, payload map[string]any) error {
	if s.audit == nil {
		// Unreachable once wired, and refused rather than skipped anyway: a
		// memory proposal that nothing can record is not a lesser version of
		// this call, it is the untraceable one this method exists to prevent.
		return status.Error(codes.Internal, "memory auditing is not configured")
	}
	recorded, err := s.audit.RecordForExistingRun(ctx, runID, "runtime", "", action, target, payload)
	if err != nil {
		log.Printf("record %s for %s: %v", action, target, err)
		return nil
	}
	if !recorded {
		return status.Error(codes.FailedPrecondition, "the conversation this memory was filed against is gone")
	}
	return nil
}

// recordOverrideUsedForRun enforces fail-closed auditing before any overridden
// local_only memory content is disclosed to a remote run: unlike memory.remember
// (where the proposal is already durable), nothing has been returned yet, so a
// missing recorder or failed audit write refuses the disclosure outright.
func (s *Server) recordOverrideUsedForRun(ctx context.Context, runID string, target string, payload map[string]any) error {
	if s.audit == nil {
		return status.Error(codes.Internal, "memory sensitivity override auditing is not configured")
	}
	recorded, err := s.audit.RecordForExistingRun(ctx, runID, "runtime", "", "memory.sensitivity.override_used", target, payload)
	if err != nil {
		return status.Error(codes.Internal, "record memory sensitivity override audit failed")
	}
	if !recorded {
		return status.Error(codes.FailedPrecondition, "the conversation this memory run belongs to is gone")
	}
	return nil
}

// memoryError maps this package's typed failures to codes a caller can act on.
//
// Everything unrecognised collapses to a fixed Internal message. That is not
// politeness: the errors underneath carry file paths, parser output and, in the
// candidate layer, the claim itself — none of which belongs in a status a model
// or a log will see.
//
// The order is part of the mapping. A request that ended is answered as that
// first, whatever else its error also matches: the vault's refusals carry the
// cancellation alongside where they left the user's bytes, and answering "the
// file changed since it was read" to a caller that had already gone would
// invent a change to the user's vault and send a retry loop round again on the
// strength of it.
func memoryError(err error, fallback string) error {
	var limit *memoryfiles.LimitError
	switch {
	case err == nil:
		return nil
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "the memory request was cancelled")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "the memory request ran out of time")
	case errors.Is(err, repository.ErrMemoryVaultUnavailable):
		return status.Error(codes.FailedPrecondition, "the memory vault is not available")
	case errors.Is(err, repository.ErrMemoryCandidateNotFound):
		return status.Error(codes.NotFound, "memory candidate not found")
	case errors.Is(err, repository.ErrMemoryNoteNotFound):
		return status.Error(codes.NotFound, "memory note not found")
	case errors.Is(err, repository.ErrMemoryNoteWithdrawn):
		// Named as a refusal rather than as a 404: the note is still in the
		// user's vault and still theirs. What is gone is the standing to answer
		// with it, and saying so is what stops a caller retrying the id.
		return status.Error(codes.FailedPrecondition,
			"the conversations behind this memory were deleted, so it is no longer answered with")
	case errors.Is(err, repository.ErrMemoryCandidateInvalidTransition):
		return status.Error(codes.FailedPrecondition, "this memory candidate has already been decided")
	case errors.Is(err, repository.ErrSessionDeleting):
		// The inbox may be a page the user opened before they deleted the
		// conversation, so pressing accept or reject on a stale card is an
		// ordinary thing to do rather than a fault. It is a precondition: the
		// conversation this claim came out of is being withdrawn, and
		// everything it was the only support for is going with it.
		return status.Error(codes.FailedPrecondition,
			"the conversation this proposal came from is being deleted, so it can no longer be decided")
	case errors.Is(err, repository.ErrSessionNotFound):
		// Unreachable by the cascade — a session row that goes takes its
		// candidates with it, so the decision refuses as "not found" on the
		// candidate first. It is mapped anyway because the alternative for a
		// named refusal is the Internal fallback, which tells the user Turing
		// broke when what happened is that their conversation is gone.
		return status.Error(codes.NotFound, "the conversation this proposal came from no longer exists")
	case errors.Is(err, repository.ErrVaultArtifactSessionUnavailable):
		// The reservation's own transactional read found the session deleting
		// or gone. Dispatch re-checks liveness just before any tool runs, so
		// this arm only fires in the window between that check and the
		// reservation — but the answer is the same precondition either way,
		// and remember is not read-only, so falling through to Internal would
		// also mis-report the refusal as a side-effect-unknown failure.
		return status.Error(codes.FailedPrecondition,
			"the conversation this memory belongs to is being deleted, so nothing new can be filed for it")
	case errors.Is(err, repository.ErrMemoryCandidateKind):
		return status.Error(codes.FailedPrecondition, "this memory candidate is not of the kind this decision applies to")
	case errors.Is(err, repository.ErrMemoryCandidateBody):
		return status.Error(codes.InvalidArgument, "the proposed memory is empty or too large")
	case errors.Is(err, repository.ErrMemoryCandidateChanged):
		return status.Error(codes.FailedPrecondition,
			"this proposal changed since it was read; read it again and decide on what it says now")
	case errors.Is(err, repository.ErrMemoryCandidateEvidence),
		errors.Is(err, repository.ErrMemoryVaultPathMismatch):
		return status.Error(codes.FailedPrecondition, "this memory candidate is not in a state Turing can act on")
	case errors.Is(err, repository.ErrMemoryCandidateQuery), errors.Is(err, repository.ErrMemorySearchQuery):
		return status.Error(codes.InvalidArgument, "the memory query is outside the bounds this server will run")
	case errors.Is(err, repository.ErrMemoryTierInvalid):
		return status.Error(codes.InvalidArgument, "that memory tier does not support this operation")
	case errors.Is(err, repository.ErrMemorySensitivityInvalid):
		return status.Error(codes.InvalidArgument, "sensitivity must be local_only, remote_ok, or agent_shareable")
	case errors.Is(err, repository.ErrMemorySensitivityOverrideInvalid):
		return status.Error(codes.InvalidArgument, "memory sensitivity override parameters are invalid")
	case errors.Is(err, repository.ErrMemorySensitivityOverrideNotFound):
		return status.Error(codes.NotFound, "memory sensitivity override not found")
	case errors.Is(err, repository.ErrMemorySensitivityBlocked):
		return status.Error(codes.PermissionDenied, "this memory's sensitivity class excludes this destination")
	case errors.Is(err, repository.ErrMemoryNoteSuperseded):
		return status.Error(codes.FailedPrecondition, "this memory belief has been superseded by a newer belief")
	case errors.Is(err, repository.ErrMemoryRevisionNotFound):
		return status.Error(codes.NotFound, "memory note revision not found")
	case errors.Is(err, repository.ErrMemoryRevisionInvalid):
		return status.Error(codes.InvalidArgument, "the memory revision request is invalid")
	case errors.Is(err, memoryfiles.ErrUnboundDecision):
		return status.Error(codes.InvalidArgument, "an expected content hash is required for this memory mutation")
	case errors.Is(err, repository.ErrDelegationSessionReadOnly):
		return status.Error(codes.FailedPrecondition, "memory settings apply to conversations, not delegated tasks")
	case errors.Is(err, memoryfiles.ErrUnprovableEntry):
		// A rejection the vault refused because it could not open the file at
		// all. This is placed above the stale-content case on purpose: the
		// refusal carries that sentinel too — to every caller it is one more
		// decision that left the proposal where it was — and "the file changed
		// since it was read" would be false here and unactionable. Nothing
		// changed; there is no descriptor, so nothing can prove which entry an
		// unlink would take, and re-reading would send the user round a loop
		// that cannot end.
		//
		// FailedPrecondition rather than Aborted for the same reason: this is
		// not a race to retry, it is a state of the file, and the sentence
		// names the one thing that changes it. It says nothing about the vault
		// — no path, no reserved name, nothing read from the file.
		return status.Error(codes.FailedPrecondition, unprovableEntryMessage)
	case errors.Is(err, memoryfiles.ErrStaleContent):
		return status.Error(codes.Aborted, "the file changed since it was read; re-read it and decide again")
	case errors.Is(err, memoryfiles.ErrSourceChanged):
		// A promotion the vault abandoned because the candidate stopped being
		// the file that was read. Aborted rather than the Internal fallback:
		// nothing broke, the user's proposal is still in their inbox, and the
		// caller — often a model mid-run — can only do the right thing if it is
		// told that reading it again is the way forward.
		//
		// The sentence is fixed and says nothing about the vault. The error
		// underneath names the candidate's path, the reserved name a copy may
		// have been kept under and whatever the filesystem said, and all three
		// are for this server's log.
		return status.Error(codes.Aborted, promotionSourceChangedMessage)
	case errors.Is(err, memoryfiles.ErrConfinement):
		return status.Error(codes.PermissionDenied, "that path is not somewhere memory may touch")
	case errors.Is(err, memoryfiles.ErrKind):
		return status.Error(codes.FailedPrecondition, "this memory candidate is not of the kind this decision applies to")
	case errors.Is(err, memoryfiles.ErrVaultTooLarge):
		// Named rather than collapsed into the fallback. This is a bound this
		// server chose, not a failure it does not recognise, and the caller —
		// often a model mid-run — can only stop asking if it is told that. The
		// sentence carries the bound and nothing about the vault: no path, no
		// count of what is actually in it, nothing read from a note.
		return status.Errorf(codes.ResourceExhausted,
			"this vault holds more than %d notes, which is past the bound memory indexing and search run within; prune or split the vault",
			memoryfiles.MaxVaultIndexedFiles)
	case errors.As(err, &limit):
		return status.Errorf(codes.InvalidArgument, "%s exceeds its %d byte limit", limit.What, limit.Limit)
	default:
		return status.Error(codes.Internal, fallback)
	}
}
