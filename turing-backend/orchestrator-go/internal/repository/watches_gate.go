package repository

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	WatchModeObserve = "observe"
	WatchModeAuto    = "auto"

	WatchActorScopeListed = "listed"
	WatchActorScopeAnyone = "anyone"

	WatchEventKindIssue       = "issue"
	WatchEventKindPullRequest = "pull_request"
	WatchEventKindComment     = "comment"

	WatchStreamIssues   = "issues"
	WatchStreamComments = "comments"

	WatchEventOutcomeAdmitted = "admitted"
	WatchEventOutcomeRefused  = "refused"

	WatchProposalNone      = "none"
	WatchProposalOpen      = "open"
	WatchProposalAccepted  = "accepted"
	WatchProposalDismissed = "dismissed"
	WatchProposalExpired   = "expired"

	// Closed refusal reason codes for deterministic admission gate receipts.
	WatchRefusalDisabled        = "watch_disabled"
	WatchRefusalScopeNotListed  = "scope_not_listed"
	WatchRefusalActorNotListed  = "actor_not_listed"
	WatchRefusalUnlistedBot     = "unlisted_bot"
	WatchRefusalTuringAuthored  = "turing_authored"
	WatchRefusalThreadDismissed = "thread_dismissed"
	WatchRefusalDuplicate       = "duplicate"
	WatchRefusalRateCap         = "rate_cap"
	WatchRefusalExcerptBudget   = "excerpt_budget"
	WatchRefusalLabelBudget     = "label_budget"

	// Closed suspension cause codes for AttentionService stage 3.
	WatchSuspendHTTP401            = "http_401"
	WatchSuspendHTTP403            = "http_403"
	WatchSuspendHTTP404            = "http_404"
	WatchSuspendHTTP410            = "http_410"
	WatchSuspendConnectionUnavail  = "connection_unavailable"
	WatchSuspendUnexpectedRedirect = "unexpected_redirect"

	// Closed proposal/unstartable reason codes.
	WatchReasonUnconfinedMCPTool = "unconfined_mcp_tool"
	WatchReasonThreadSessionFull = "thread_session_full"

	// WatchGrantRevokedCode is returned by unattendedGrantCheck when a watch
	// or its rule's predicate no longer admits an auto-fired run's event.
	WatchGrantRevokedCode = "watch_grant_revoked"

	// Spec bounds (PRO-001).
	MaxWatchNameRunes         = 120
	MaxWatchRepositories      = 10
	MaxWatchListedActors      = 64
	MaxWatchEventAutomations  = 20
	DefaultWatchPollInterval  = 300 // seconds (5 min)
	MinWatchPollInterval      = 60  // seconds
	MaxWatchPollInterval      = 86400
	DefaultWatchAdmitPerHour  = 60
	MaxWatchAdmitPerHour      = 1000
	DefaultWatchReceiptsHour  = 1000
	MaxWatchExcerptBytes      = 16 * 1024
	MaxWatchTotalExcerptBytes = 64 * 1024 * 1024
	MaxWatchLabelBytes        = 20 * 1024
	MaxWatchThreadAutoRuns    = 500
	WatchFailureThreshold     = 3

	WatchRefusalReceiptRetention = 24 * time.Hour
	WatchExcerptRetention        = 30 * 24 * time.Hour
	WatchDelayedReadWindow       = 15 * time.Minute
	WatchStaleEventWindow        = 24 * time.Hour
)

var (
	ErrWatchNotFound               = errors.New("watch not found")
	ErrWatchNameEmpty              = errors.New("watch name is required")
	ErrWatchNameTooLong            = errors.New("watch name is too long")
	ErrWatchNameTaken              = errors.New("a watch with that name already exists")
	ErrWatchConnectionRequired     = errors.New("watch connection_id is required")
	ErrWatchRepositoriesRequired   = errors.New("at least one repository is required")
	ErrWatchTooManyRepositories    = errors.New("a watch may follow at most 10 repositories")
	ErrWatchDuplicateRepository    = errors.New("duplicate repository in watch scope")
	ErrWatchRepositoryInvalid      = errors.New("repository name is invalid")
	ErrWatchEventKindsInvalid      = errors.New("at least one valid event kind (issue, pull_request, comment) is required")
	ErrWatchActorScopeInvalid      = errors.New("actor scope must be listed or anyone")
	ErrWatchTooManyActors          = errors.New("too many listed actors")
	ErrWatchPollIntervalInvalid    = errors.New("poll interval must be between 60 and 86400 seconds")
	ErrWatchRateCapInvalid         = errors.New("max_admitted_per_hour must be between 1 and 1000")
	ErrWatchModeInvalid            = errors.New("watch mode must be observe or auto")
	ErrWatchAutoDisabled           = errors.New("automatic watch mode is disabled by server configuration")
	ErrWatchAutoRequiresAck        = errors.New("enabling automatic watch mode requires explicit acknowledgement")
	ErrWatchAutoRequiresListed     = errors.New("automatic watch mode requires listed actor scope")
	ErrWatchNotSuspended           = errors.New("watch is not suspended")
	ErrWatchDeleting               = errors.New("watch is being deleted")
	ErrWatchPollFenced             = errors.New("watch poll fenced by state, generation, quiet, or credential change")
	ErrWatchThreadNotFound         = errors.New("watch thread not found")
	ErrWatchProposalNotOpen        = errors.New("watch proposal is not open")
	ErrWatchProposalStaleRevision  = errors.New("watch proposal excerpt changed; reload the preview before confirming")
	ErrWatchProposalAutomationBad  = errors.New("automation is not an eligible match for this proposal")
	ErrWatchProposalUnconfinedTool = errors.New("automation allowlist includes an unconfined MCP tool")
	ErrWatchThreadLocalOnly        = errors.New("watch thread sessions require a local model route")
	ErrWatchEventAutomationLimit   = errors.New("a watch may have at most 20 event automations")
	ErrWatchPredicateInvalid       = errors.New("event automation predicate is invalid")
)

// WatchRepository is one GitHub repository bound by its immutable numeric id.
type WatchRepository struct {
	RepoID      int64  `json:"repoId"`
	DisplayName string `json:"displayName"`
	Position    int    `json:"position"`
	AddedAt     string `json:"addedAt"`
}

// WatchActor is one GitHub account bound by its immutable numeric user id.
type WatchActor struct {
	UserID int64  `json:"userId"`
	Login  string `json:"login"`
	IsBot  bool   `json:"isBot"`
}

// WatchPageValidator caches one conditional-request ETag for one page of a
// fixed since walk (never a page cursor).
type WatchPageValidator struct {
	Page               int    `json:"page"`
	ETag               string `json:"etag"`
	Full               bool   `json:"full"`
	Page1LastUpdatedAt string `json:"page1LastUpdatedAt,omitempty"`
}

// WatchStreamStatus holds per-(watch, repo, stream) cursor and failure streaks.
type WatchStreamStatus struct {
	WatchID           string
	RepoID            int64
	Stream            string
	Since             string
	StartedAt         string
	Validators        []WatchPageValidator
	FailedPolls       int
	AccessFailures    int
	ConsecutiveBehind int
	InBacklog         bool
	LastStatusCode    int
	LastSkippedFrom   string
	LastSkippedTo     string
	BehindPollsTotal  int64
	UpdatedAt         string
}

// Watch is an owner-authored proactive GitHub watch.
type Watch struct {
	WatchID               string
	Name                  string
	ConnectionID          string
	Enabled               bool
	Mode                  string
	ActorScope            string
	EventKinds            []string
	Repositories          []WatchRepository
	ListedActors          []WatchActor
	PollIntervalSeconds   int
	MaxAdmittedPerHour    int
	MaxReceiptsPerHour    int
	ExcerptBytes          int64
	EnabledAt             string
	Generation            int64
	LastRepositoryBegun   int
	NextPollAt            string
	RateLimitBackoffCount int
	Suspended             bool
	SuspendedCause        string
	SuspendedAt           string
	StaleSkippedCount     int64
	MalformedSkippedCount int64
	Deleting              bool
	Streams               []WatchStreamStatus
	CreatedAt             string
	UpdatedAt             string
}

// WatchEventPredicate is the deterministic metadata filter on an event
// automation (schedule_kind = 'event'). No wildcards are allowed.
type WatchEventPredicate struct {
	EventKinds []string `json:"eventKinds"`
	RepoIDs    []int64  `json:"repoIds,omitempty"`
	Labels     []string `json:"labels,omitempty"`
	ActorIDs   []int64  `json:"actorIds,omitempty"`
}

// Validate checks a WatchEventPredicate at save time, refusing wildcards and
// invalid event kinds or non-positive numeric ids.
func (p WatchEventPredicate) Validate() error {
	if len(p.EventKinds) == 0 {
		return ErrWatchPredicateInvalid
	}
	for _, kind := range p.EventKinds {
		if !isValidWatchEventKind(kind) {
			return ErrWatchPredicateInvalid
		}
	}
	for _, id := range p.RepoIDs {
		if id <= 0 {
			return ErrWatchPredicateInvalid
		}
	}
	for _, id := range p.ActorIDs {
		if id <= 0 {
			return ErrWatchPredicateInvalid
		}
	}
	for _, label := range p.Labels {
		trimmed := strings.TrimSpace(label)
		if trimmed == "" || trimmed == "*" || strings.Contains(trimmed, "*") {
			return ErrWatchPredicateInvalid
		}
	}
	return nil
}

// Normalize canonicalizes and deduplicates a WatchEventPredicate.
func (p WatchEventPredicate) Normalize() WatchEventPredicate {
	out := WatchEventPredicate{}
	seenKinds := map[string]struct{}{}
	for _, k := range p.EventKinds {
		k = strings.TrimSpace(k)
		if _, dup := seenKinds[k]; !dup && k != "" {
			seenKinds[k] = struct{}{}
			out.EventKinds = append(out.EventKinds, k)
		}
	}
	slices.Sort(out.EventKinds)
	seenRepos := map[int64]struct{}{}
	for _, id := range p.RepoIDs {
		if _, dup := seenRepos[id]; !dup {
			seenRepos[id] = struct{}{}
			out.RepoIDs = append(out.RepoIDs, id)
		}
	}
	slices.Sort(out.RepoIDs)
	seenLabels := map[string]struct{}{}
	for _, l := range p.Labels {
		l = strings.TrimSpace(l)
		lower := strings.ToLower(l)
		if _, dup := seenLabels[lower]; !dup && l != "" {
			seenLabels[lower] = struct{}{}
			out.Labels = append(out.Labels, l)
		}
	}
	slices.Sort(out.Labels)
	seenActors := map[int64]struct{}{}
	for _, id := range p.ActorIDs {
		if _, dup := seenActors[id]; !dup {
			seenActors[id] = struct{}{}
			out.ActorIDs = append(out.ActorIDs, id)
		}
	}
	slices.Sort(out.ActorIDs)
	return out
}

// Matches evaluates the deterministic predicate over an admitted event's
// metadata (repo id, event kind, numeric author id, and labels at intake).
func (p WatchEventPredicate) Matches(repoID int64, eventKind string, authorID int64, labels []string) bool {
	if !slices.Contains(p.EventKinds, eventKind) {
		return false
	}
	if len(p.RepoIDs) > 0 && !slices.Contains(p.RepoIDs, repoID) {
		return false
	}
	if len(p.ActorIDs) > 0 && !slices.Contains(p.ActorIDs, authorID) {
		return false
	}
	if len(p.Labels) > 0 {
		eventLabels := make(map[string]struct{}, len(labels))
		for _, label := range labels {
			eventLabels[strings.ToLower(strings.TrimSpace(label))] = struct{}{}
		}
		for _, want := range p.Labels {
			if _, ok := eventLabels[strings.ToLower(strings.TrimSpace(want))]; !ok {
				return false
			}
		}
	}
	return true
}

// MayFireUnattended reports whether an event automation rule is eligible to
// fire automatically on an auto watch (spec §5 & §7). Any rule naming a label
// only proposes because anyone with repository write access can apply a label
// and the REST snapshot cannot attest who did.
func MayFireUnattended(predicate WatchEventPredicate) bool {
	return len(predicate.Labels) == 0
}

// WatchGateInput holds all verified metadata inputs to the pure admission gate.
// Never reads event body text beyond Turing-authored loop-guard match status.
type WatchGateInput struct {
	WatchEnabled       bool
	WatchDeleting      bool
	WatchSuspended     bool
	AllowedRepoIDs     []int64
	AllowedEventKinds  []string
	ActorScope         string
	ListedActors       []WatchActor
	MaxAdmittedPerHour int
	WatchExcerptBytes  int64
	RepoID             int64
	EventKind          string
	AuthorID           int64
	AuthorIsBot        bool
	TuringAuthored     bool
	ThreadDismissed    bool
	Duplicate          bool
	AdmittedInLastHour int
	EventLabelBytes    int
	EventExcerptBytes  int
}

// WatchGateDecision is the pure result of AdmitWatchEvent.
type WatchGateDecision struct {
	Admitted      bool
	RefusalReason string
}

// AdmitWatchEvent is the pure, deterministic PRO-001 admission gate (spec §3.4).
// Zero model calls; every refusal carries a closed content-free reason code.
func AdmitWatchEvent(in WatchGateInput) WatchGateDecision {
	if !in.WatchEnabled || in.WatchDeleting || in.WatchSuspended {
		return WatchGateDecision{RefusalReason: WatchRefusalDisabled}
	}
	if !slices.Contains(in.AllowedRepoIDs, in.RepoID) || !slices.Contains(in.AllowedEventKinds, in.EventKind) {
		return WatchGateDecision{RefusalReason: WatchRefusalScopeNotListed}
	}
	if in.Duplicate {
		return WatchGateDecision{RefusalReason: WatchRefusalDuplicate}
	}
	if in.TuringAuthored {
		return WatchGateDecision{RefusalReason: WatchRefusalTuringAuthored}
	}
	if in.ThreadDismissed {
		return WatchGateDecision{RefusalReason: WatchRefusalThreadDismissed}
	}
	if in.AuthorIsBot {
		if !actorListedByID(in.ListedActors, in.AuthorID, true) {
			return WatchGateDecision{RefusalReason: WatchRefusalUnlistedBot}
		}
	} else if in.ActorScope == WatchActorScopeListed {
		if !actorListedByID(in.ListedActors, in.AuthorID, false) {
			return WatchGateDecision{RefusalReason: WatchRefusalActorNotListed}
		}
	}
	if in.EventLabelBytes > MaxWatchLabelBytes {
		return WatchGateDecision{RefusalReason: WatchRefusalLabelBudget}
	}
	limit := in.MaxAdmittedPerHour
	if limit <= 0 {
		limit = DefaultWatchAdmitPerHour
	}
	if in.AdmittedInLastHour >= limit {
		return WatchGateDecision{RefusalReason: WatchRefusalRateCap}
	}
	if in.WatchExcerptBytes+int64(in.EventExcerptBytes)+int64(in.EventLabelBytes) > MaxWatchTotalExcerptBytes {
		return WatchGateDecision{RefusalReason: WatchRefusalExcerptBudget}
	}
	return WatchGateDecision{Admitted: true}
}

func actorListedByID(actors []WatchActor, userID int64, wantBot bool) bool {
	if userID <= 0 {
		return false
	}
	for _, actor := range actors {
		if actor.UserID == userID && actor.IsBot == wantBot {
			return true
		}
	}
	return false
}

// ValidateGitHubFullName checks that name is in GitHub's owner/repo charset:
// owner of letters, digits, and hyphens; repo of letters, digits, '.', '-', '_'.
func ValidateGitHubFullName(name string) bool {
	owner, repo, ok := strings.Cut(name, "/")
	if !ok || owner == "" || repo == "" || strings.Contains(repo, "/") {
		return false
	}
	if len(owner) > 39 || len(repo) > 100 || repo == "." || repo == ".." {
		return false
	}
	for i := 0; i < len(owner); i++ {
		if !isGitHubOwnerByte(owner[i]) {
			return false
		}
	}
	for i := 0; i < len(repo); i++ {
		if !isGitHubRepoByte(repo[i]) {
			return false
		}
	}
	return true
}

func isGitHubOwnerByte(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-'
}

func isGitHubRepoByte(c byte) bool {
	return isGitHubOwnerByte(c) || c == '.' || c == '_'
}

// TruncateWatchExcerpt bounds body to at most MaxWatchExcerptBytes (16 KiB) on
// a valid UTF-8 boundary, appending a visible "[cut: N bytes not shown]"
// marker when bytes were omitted so the resulting string never exceeds the cap.
func TruncateWatchExcerpt(body string) string {
	if len(body) <= MaxWatchExcerptBytes {
		return body
	}
	// Reserve room for the marker, recomputing once the exact omitted byte count
	// is known.
	marker := fmt.Sprintf("\n[cut: %d bytes not shown]", len(body))
	keep := MaxWatchExcerptBytes - len(marker)
	if keep < 0 {
		keep = 0
	}
	for keep > 0 && !utf8.RuneStart(body[keep]) {
		keep--
	}
	omitted := len(body) - keep
	marker = fmt.Sprintf("\n[cut: %d bytes not shown]", omitted)
	for keep+len(marker) > MaxWatchExcerptBytes && keep > 0 {
		keep--
		for keep > 0 && !utf8.RuneStart(body[keep]) {
			keep--
		}
		omitted = len(body) - keep
		marker = fmt.Sprintf("\n[cut: %d bytes not shown]", omitted)
	}
	return body[:keep] + marker
}

// HashWatchExcerpt returns the lowercase hex SHA-256 of the credential-redacted
// decoded body, used as watch_events.excerpt_revision.
func HashWatchExcerpt(redactedBody string) string {
	sum := sha256.Sum256([]byte(redactedBody))
	return hex.EncodeToString(sum[:])
}

// WatchResourceID returns the repository-id-namespaced resource identifier.
func WatchResourceID(repoID int64, eventKind string, issueNumber int, commentID int64) string {
	if eventKind == WatchEventKindComment {
		return fmt.Sprintf("%d:comment:%d", repoID, commentID)
	}
	return fmt.Sprintf("%d:issue:%d", repoID, issueNumber)
}

// WatchThreadKey returns the external thread key "{repo_id}:issue:{number}".
func WatchThreadKey(repoID int64, issueNumber int) string {
	return fmt.Sprintf("%d:issue:%d", repoID, issueNumber)
}

func isValidWatchEventKind(kind string) bool {
	return kind == WatchEventKindIssue || kind == WatchEventKindPullRequest || kind == WatchEventKindComment
}

// WatchEvent is a stored row from watch_events.
type WatchEvent struct {
	EventID           string
	WatchID           string
	RepoID            int64
	ResourceID        string
	PlatformEventID   string
	ThreadKey         string
	IssueNumber       int
	EventKind         string
	Outcome           string
	RefusalReason     string
	AuthorID          int64
	AuthorLogin       string
	AuthorIsBot       bool
	Labels            []string
	Excerpt           string
	ExcerptRevision   string
	ExcerptHeld       bool
	ExcerptBytes      int
	ObserveOnly       bool
	DismissGeneration int64
	SourceCreatedAt   string
	SourceUpdatedAt   string
	StartedRunAt      string
	CreatedAt         string
}

// WatchThread is one external GitHub thread row in watch_threads.
type WatchThread struct {
	ThreadID            string
	WatchID             string
	RepoID              int64
	IssueNumber         int
	ThreadKey           string
	RepoDisplayName     string
	SessionID           string
	SessionAutoRuns     int
	SessionWithdrawAt   string
	ProposalStatus      string
	ProposalEventID     string
	MatchedAutomations  []string
	ProposalReason      string
	ProposalOpenedAt    string
	DismissedAt         string
	DismissGeneration   int64
	DismissSweepPending bool
	CreatedAt           string
	UpdatedAt           string
}

// WatchProposalMatch is one matched event automation in a Start preview.
type WatchProposalMatch struct {
	AutomationID      string
	AutomationName    string
	AllowedTools      []AutomationTool
	Startable         bool
	UnstartableReason string
}

// WatchProposal is the full preview for a thread's open proposal.
type WatchProposal struct {
	ThreadID        string
	WatchID         string
	WatchName       string
	RepoID          int64
	Repository      string
	IssueNumber     int
	EventID         string
	EventKind       string
	AuthorLogin     string
	AuthorIsBot     bool
	Labels          []string
	Excerpt         string
	ExcerptRevision string
	ObserveOnly     bool
	Status          string
	Reason          string
	SessionID       string
	Matches         []WatchProposalMatch
	OpenedAt        string
	DismissedAt     string
}
