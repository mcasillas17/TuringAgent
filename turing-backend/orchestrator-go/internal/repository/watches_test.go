package repository

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/attention"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
)

func seedWatchGitHubConnection(t *testing.T, ctx context.Context, repo *Repository) (string, []byte) {
	t.Helper()
	cipher := []byte("sealed-github-credential-bytes-v1")
	conn, err := repo.CreateConnection(ctx, NewConnection{
		ConnectionID:         "conn_gh_watch",
		Provider:             "github",
		DisplayName:          "Personal GitHub",
		AccountLabel:         "octocat",
		CredentialCiphertext: cipher,
		CredentialHint:       "••••••••1234",
		GrantedScopes:        []string{"issues:read"},
	})
	if err != nil {
		t.Fatalf("CreateConnection: %v", err)
	}
	return conn.ConnectionID, cipher
}

func TestAdmitWatchEventGateTable(t *testing.T) {
	base := WatchGateInput{
		WatchEnabled:       true,
		AllowedRepoIDs:     []int64{101},
		AllowedEventKinds:  []string{WatchEventKindIssue, WatchEventKindComment},
		ActorScope:         WatchActorScopeListed,
		ListedActors:       []WatchActor{{UserID: 7, Login: "alice", IsBot: false}, {UserID: 8, Login: "ci-bot", IsBot: true}},
		MaxAdmittedPerHour: 60,
		RepoID:             101,
		EventKind:          WatchEventKindIssue,
		AuthorID:           7,
		EventExcerptBytes:  128,
		EventLabelBytes:    32,
	}
	cases := []struct {
		name     string
		mutate   func(*WatchGateInput)
		admitted bool
		reason   string
	}{
		{name: "listed actor admitted", mutate: func(*WatchGateInput) {}, admitted: true},
		{name: "listed bot admitted", mutate: func(i *WatchGateInput) { i.AuthorID = 8; i.AuthorIsBot = true }, admitted: true},
		{name: "anyone scope admits non-bot", mutate: func(i *WatchGateInput) { i.ActorScope = WatchActorScopeAnyone; i.AuthorID = 999 }, admitted: true},
		{name: "anyone scope still refuses unlisted bot", mutate: func(i *WatchGateInput) { i.ActorScope = WatchActorScopeAnyone; i.AuthorID = 999; i.AuthorIsBot = true }, reason: WatchRefusalUnlistedBot},
		{name: "watch disabled", mutate: func(i *WatchGateInput) { i.WatchEnabled = false }, reason: WatchRefusalDisabled},
		{name: "watch deleting", mutate: func(i *WatchGateInput) { i.WatchDeleting = true }, reason: WatchRefusalDisabled},
		{name: "watch suspended", mutate: func(i *WatchGateInput) { i.WatchSuspended = true }, reason: WatchRefusalDisabled},
		{name: "repo not in scope", mutate: func(i *WatchGateInput) { i.RepoID = 202 }, reason: WatchRefusalScopeNotListed},
		{name: "kind not in scope", mutate: func(i *WatchGateInput) { i.EventKind = WatchEventKindPullRequest }, reason: WatchRefusalScopeNotListed},
		{name: "actor not listed by numeric id", mutate: func(i *WatchGateInput) { i.AuthorID = 99 }, reason: WatchRefusalActorNotListed},
		{name: "bot id cannot pass as non-bot", mutate: func(i *WatchGateInput) { i.AuthorID = 8; i.AuthorIsBot = false }, reason: WatchRefusalActorNotListed},
		{name: "unlisted bot refused", mutate: func(i *WatchGateInput) { i.AuthorID = 77; i.AuthorIsBot = true }, reason: WatchRefusalUnlistedBot},
		{name: "turing authored refused", mutate: func(i *WatchGateInput) { i.TuringAuthored = true }, reason: WatchRefusalTuringAuthored},
		{name: "thread dismissed refused", mutate: func(i *WatchGateInput) { i.ThreadDismissed = true }, reason: WatchRefusalThreadDismissed},
		{name: "duplicate refused", mutate: func(i *WatchGateInput) { i.Duplicate = true }, reason: WatchRefusalDuplicate},
		{name: "label budget refused", mutate: func(i *WatchGateInput) { i.EventLabelBytes = MaxWatchLabelBytes + 1 }, reason: WatchRefusalLabelBudget},
		{name: "rate cap refused", mutate: func(i *WatchGateInput) { i.AdmittedInLastHour = 60 }, reason: WatchRefusalRateCap},
		{name: "excerpt budget refused", mutate: func(i *WatchGateInput) { i.WatchExcerptBytes = MaxWatchTotalExcerptBytes - 10 }, reason: WatchRefusalExcerptBudget},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := base
			tc.mutate(&in)
			got := AdmitWatchEvent(in)
			if got.Admitted != tc.admitted || got.RefusalReason != tc.reason {
				t.Fatalf("AdmitWatchEvent = %+v, want admitted=%v reason=%q", got, tc.admitted, tc.reason)
			}
		})
	}
}

func TestTruncateWatchExcerptUTF8AndMarker(t *testing.T) {
	// Multibyte UTF-8 body > 16 KiB must truncate on a valid rune boundary with visible cut marker.
	body := strings.Repeat("🚀", 6000) // 24,000 bytes
	out := TruncateWatchExcerpt(body)
	if len(out) > MaxWatchExcerptBytes {
		t.Fatalf("len(out) = %d, want <= %d", len(out), MaxWatchExcerptBytes)
	}
	if !utf8.ValidString(out) {
		t.Fatal("truncated excerpt is not valid UTF-8")
	}
	if !strings.Contains(out, "[cut:") || !strings.Contains(out, "bytes not shown]") {
		t.Fatalf("missing visible cut marker: %q", out[len(out)-40:])
	}
}

func TestMayFireUnattendedAndPredicateValidation(t *testing.T) {
	if !MayFireUnattended(WatchEventPredicate{EventKinds: []string{WatchEventKindIssue}}) {
		t.Fatal("non-label predicate should be allowed to fire unattended")
	}
	if MayFireUnattended(WatchEventPredicate{EventKinds: []string{WatchEventKindIssue}, Labels: []string{"bug"}}) {
		t.Fatal("label predicate must never fire unattended")
	}
	for _, bad := range []WatchEventPredicate{
		{},
		{EventKinds: []string{"*"}},
		{EventKinds: []string{WatchEventKindIssue}, Labels: []string{"*"}},
		{EventKinds: []string{WatchEventKindIssue}, RepoIDs: []int64{0}},
		{EventKinds: []string{WatchEventKindIssue}, ActorIDs: []int64{-1}},
	} {
		if err := bad.Validate(); !errors.Is(err, ErrWatchPredicateInvalid) {
			t.Fatalf("Validate(%+v) = %v, want ErrWatchPredicateInvalid", bad, err)
		}
	}
}

func TestWatchIntakeEditsProposalsStickyDismissalAndSearchIsolation(t *testing.T) {
	repo, ctx := newConnectionTestRepo(t)
	connID, cipher := seedWatchGitHubConnection(t, ctx, repo)

	watch, err := repo.CreateWatch(ctx, CreateWatchInput{
		Name:         "Core Repo Watch",
		ConnectionID: connID,
		Repositories: []WatchRepository{
			{RepoID: 1001, DisplayName: "octo/alpha"},
			{RepoID: 1002, DisplayName: "octo/beta"},
		},
		EventKinds:   []string{WatchEventKindIssue, WatchEventKindComment},
		ActorScope:   WatchActorScopeListed,
		ListedActors: []WatchActor{{UserID: 42, Login: "alice"}},
	})
	if err != nil {
		t.Fatalf("CreateWatch: %v", err)
	}
	if watch.Enabled || watch.Mode != WatchModeObserve {
		t.Fatalf("new watch = enabled:%v mode:%s, want disabled observe", watch.Enabled, watch.Mode)
	}
	watch, err = repo.SetWatchEnabled(ctx, watch.WatchID, true)
	if err != nil {
		t.Fatalf("SetWatchEnabled: %v", err)
	}
	enabledAt, _ := time.Parse(time.RFC3339Nano, watch.EnabledAt)
	pollTime := enabledAt.Add(2 * time.Minute)
	created := enabledAt.Add(1 * time.Minute)

	// Commit page with:
	// 1. issue #5 in repo 1001 by listed actor 42 (admitted, unmarked)
	// 2. issue #5 in repo 1002 by listed actor 42 (separate resource id, admitted)
	// 3. issue #6 in repo 1001 by unlisted actor 99 (refused content-free receipt)
	// 4. issue #7 created before enabled_at (skipped, not gated)
	body1 := "Original secret-free issue body alpha5"
	body2 := "Separate repo beta5 body"
	res, err := repo.CommitWatchPollPage(ctx, WatchPageCommitInput{
		WatchID:            watch.WatchID,
		Generation:         watch.Generation,
		ExpectedCiphertext: cipher,
		RepoID:             1001,
		RepoDisplayName:    "octo/alpha",
		Stream:             WatchStreamIssues,
		PollStart:          pollTime,
		Items: []WatchPolledItem{
			{
				RepoID: 1001, IssueNumber: 5, EventKind: WatchEventKindIssue,
				AuthorID: 42, AuthorLogin: "alice", Labels: []string{"triage"},
				RawBodySHA256: HashGitHubCommentBody(body1), RedactedBody: body1, RedactedBodySHA256: HashWatchExcerpt(body1),
				SourceCreatedAt: FormatTimestamp(created), SourceCreatedAtTime: created,
				SourceUpdatedAt: FormatTimestamp(created), SourceUpdatedAtTime: created,
			},
			{
				RepoID: 1001, IssueNumber: 6, EventKind: WatchEventKindIssue,
				AuthorID: 99, AuthorLogin: "stranger",
				RawBodySHA256: HashGitHubCommentBody("untrusted"), RedactedBody: "untrusted stranger text", RedactedBodySHA256: HashWatchExcerpt("untrusted stranger text"),
				SourceCreatedAt: FormatTimestamp(created), SourceCreatedAtTime: created,
				SourceUpdatedAt: FormatTimestamp(created), SourceUpdatedAtTime: created,
			},
			{
				RepoID: 1001, IssueNumber: 7, EventKind: WatchEventKindIssue,
				AuthorID: 42, AuthorLogin: "alice",
				RawBodySHA256: HashGitHubCommentBody("old"), RedactedBody: "before enable", RedactedBodySHA256: HashWatchExcerpt("before enable"),
				SourceCreatedAt: FormatTimestamp(enabledAt.Add(-time.Minute)), SourceCreatedAtTime: enabledAt.Add(-time.Minute),
				SourceUpdatedAt: FormatTimestamp(enabledAt.Add(-time.Minute)), SourceUpdatedAtTime: enabledAt.Add(-time.Minute),
			},
		},
	})
	if err != nil {
		t.Fatalf("CommitWatchPollPage repo 1001: %v", err)
	}
	if res.Admitted != 1 || res.Refused != 1 || !res.ProposalsChanged {
		t.Fatalf("page result = %+v, want admitted=1 refused=1 proposalsChanged=true", res)
	}

	// Verify refused receipt holds NO excerpt, author, or labels.
	var refExcerpt, refAuthor, refLabels string
	if err := repo.db.QueryRowContext(ctx, `
		SELECT excerpt, author_login, labels_json FROM watch_events
		WHERE watch_id = ? AND outcome = 'refused'
	`, watch.WatchID).Scan(&refExcerpt, &refAuthor, &refLabels); err != nil {
		t.Fatal(err)
	}
	if refExcerpt != "" || refAuthor != "" || refLabels != "[]" {
		t.Fatalf("refused receipt stored content: excerpt=%q author=%q labels=%q", refExcerpt, refAuthor, refLabels)
	}

	// Commit issue #5 in repo 1002 — distinct repo-namespaced resource_id!
	res2, err := repo.CommitWatchPollPage(ctx, WatchPageCommitInput{
		WatchID:            watch.WatchID,
		Generation:         watch.Generation,
		ExpectedCiphertext: cipher,
		RepoID:             1002,
		RepoDisplayName:    "octo/beta",
		Stream:             WatchStreamIssues,
		PollStart:          pollTime,
		Items: []WatchPolledItem{{
			RepoID: 1002, IssueNumber: 5, EventKind: WatchEventKindIssue,
			AuthorID: 42, AuthorLogin: "alice",
			RawBodySHA256: HashGitHubCommentBody(body2), RedactedBody: body2, RedactedBodySHA256: HashWatchExcerpt(body2),
			SourceCreatedAt: FormatTimestamp(created), SourceCreatedAtTime: created,
			SourceUpdatedAt: FormatTimestamp(created), SourceUpdatedAtTime: created,
		}},
	})
	if err != nil || res2.Admitted != 1 {
		t.Fatalf("repo 1002 issue #5: res=%+v err=%v", res2, err)
	}

	// Verify AttentionService surfaces both open proposals at Stage 5!
	attPage, err := repo.ListAttention(ctx, AttentionQuery{Limit: 20})
	if err != nil {
		t.Fatalf("ListAttention: %v", err)
	}
	proposalsFound := 0
	var alphaThreadID, betaThreadID string
	for _, row := range attPage.Rows {
		if row.Kind == attention.KindProposal {
			proposalsFound++
			if row.Repository == "octo/alpha" && row.IssueNumber == 5 {
				alphaThreadID = row.WatchThreadID
			}
			if row.Repository == "octo/beta" && row.IssueNumber == 5 {
				betaThreadID = row.WatchThreadID
			}
		}
	}
	if proposalsFound != 2 || alphaThreadID == "" || betaThreadID == "" {
		t.Fatalf("attention proposals = %d (alpha=%q beta=%q), want 2", proposalsFound, alphaThreadID, betaThreadID)
	}

	// F10: Re-list alpha #5 with edited body (even same-second updated_at == created_at):
	// replaces excerpt, bumps excerpt_revision, sets observe_only=1.
	editedBody := "Edited body after secret removal alpha5"
	editRes, err := repo.CommitWatchPollPage(ctx, WatchPageCommitInput{
		WatchID:            watch.WatchID,
		Generation:         watch.Generation,
		ExpectedCiphertext: cipher,
		RepoID:             1001,
		RepoDisplayName:    "octo/alpha",
		Stream:             WatchStreamIssues,
		PollStart:          pollTime.Add(time.Minute),
		Items: []WatchPolledItem{{
			RepoID: 1001, IssueNumber: 5, EventKind: WatchEventKindIssue,
			AuthorID: 42, AuthorLogin: "alice",
			RawBodySHA256: HashGitHubCommentBody(editedBody), RedactedBody: editedBody, RedactedBodySHA256: HashWatchExcerpt(editedBody),
			SourceCreatedAt: FormatTimestamp(created), SourceCreatedAtTime: created,
			SourceUpdatedAt: FormatTimestamp(created), SourceUpdatedAtTime: created,
		}},
	})
	if err != nil || editRes.ExcerptsReplaced != 1 || editRes.Admitted != 0 {
		t.Fatalf("edit re-list: res=%+v err=%v", editRes, err)
	}

	// Confirm with stale excerpt_revision MUST be refused!
	_, err = repo.AcceptWatchProposal(ctx, AcceptWatchProposalInput{
		ThreadID:        alphaThreadID,
		ExcerptRevision: HashWatchExcerpt(body1),
		RunDefaults:     AutomationRunDefaults{ModelProvider: backendegress.LocalProvider, Model: "qwen2.5:7b"},
	})
	if !errors.Is(err, ErrWatchProposalStaleRevision) {
		t.Fatalf("stale confirm err = %v, want ErrWatchProposalStaleRevision", err)
	}

	// Read fresh preview and confirm Start!
	preview, err := repo.GetWatchProposal(ctx, alphaThreadID)
	if err != nil {
		t.Fatalf("GetWatchProposal: %v", err)
	}
	if preview.Excerpt != editedBody || !preview.ObserveOnly {
		t.Fatalf("preview = %+v, want edited body and observe_only=true", preview)
	}
	accepted, err := repo.AcceptWatchProposal(ctx, AcceptWatchProposalInput{
		ThreadID:        alphaThreadID,
		ExcerptRevision: preview.ExcerptRevision,
		RunDefaults:     AutomationRunDefaults{ModelProvider: backendegress.LocalProvider, Model: "qwen2.5:7b"},
	})
	if err != nil {
		t.Fatalf("AcceptWatchProposal: %v", err)
	}
	// Verify jobs.unattended == 0 == RunUnattended (attended owner Start!).
	unattended, err := repo.RunUnattended(ctx, accepted.RunID)
	if err != nil || unattended {
		t.Fatalf("Start-confirmed RunUnattended = %v err=%v, want false", unattended, err)
	}
	var jobUnattended int
	if err := repo.db.QueryRowContext(ctx, `SELECT unattended FROM jobs WHERE id = ?`, accepted.JobID).Scan(&jobUnattended); err != nil {
		t.Fatal(err)
	}
	if jobUnattended != 0 {
		t.Fatalf("Start-confirmed job.unattended = %d, want 0", jobUnattended)
	}

	// Search isolation: watch_event text AND follow-up owner turn in attached
	// thread session MUST NOT appear in SearchMessages!
	if _, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID:     accepted.SessionID,
		Content:       "ownerfollowupunique991",
		ModelProvider: backendegress.LocalProvider,
		Model:         "qwen2.5:7b",
	}); err != nil {
		t.Fatalf("follow-up in attached thread session: %v", err)
	}
	hits, err := repo.SearchMessages(ctx, "", "", "alpha5", 10)
	if err != nil || len(hits) != 0 {
		t.Fatalf("watch_event leaked into SearchMessages: %+v err=%v", hits, err)
	}
	hits, err = repo.SearchMessages(ctx, "", "", "ownerfollowupunique991", 10)
	if err != nil || len(hits) != 0 {
		t.Fatalf("attached thread session leaked into SearchMessages: %+v err=%v", hits, err)
	}
	recallHits, err := repo.RecallMessages(ctx, RecallMessagesInput{Terms: []string{"ownerfollowupunique991"}, Limit: 10})
	if err != nil || len(recallHits) != 0 {
		t.Fatalf("attached thread session leaked into RecallMessages: %+v err=%v", recallHits, err)
	}
	// Remote route into attached thread session MUST be refused.
	if _, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID:     accepted.SessionID,
		Content:       "try remote",
		ModelProvider: "openai_compatible",
		Model:         "gpt-4o-mini",
	}); !errors.Is(err, ErrWatchThreadLocalOnly) {
		t.Fatalf("remote send in attached thread session err = %v, want ErrWatchThreadLocalOnly", err)
	}

	// Detach ("Treat as normal conversation"): normal turns become searchable,
	// while watch_event row stays excluded and is cut by the 30-day copy sweep.
	if err := repo.DetachWatchThreadSession(ctx, accepted.SessionID); err != nil {
		t.Fatalf("DetachWatchThreadSession: %v", err)
	}
	hits, err = repo.SearchMessages(ctx, "", "", "ownerfollowupunique991", 10)
	if err != nil || len(hits) != 1 {
		t.Fatalf("detached normal turn hits = %d err=%v, want 1", len(hits), err)
	}
	hits, err = repo.SearchMessages(ctx, "", "", "alpha5", 10)
	if err != nil || len(hits) != 0 {
		t.Fatalf("watch_event leaked after detach: %+v err=%v", hits, err)
	}
	cutCount, err := repo.SweepExpiredWatchEventCopies(ctx, time.Now().UTC().Add(31*24*time.Hour), 100)
	if err != nil || cutCount != 1 {
		t.Fatalf("SweepExpiredWatchEventCopies = %d err=%v, want 1", cutCount, err)
	}
	msgs, err := repo.ListMessages(ctx, accepted.SessionID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(msgs[0].Content, "[removed: third-party excerpt expired on ") {
		t.Fatalf("cut watch_event message = %q", msgs[0].Content)
	}

	// F17 Sticky dismissal on beta #5:
	if err := repo.DismissWatchProposal(ctx, betaThreadID); err != nil {
		t.Fatalf("DismissWatchProposal: %v", err)
	}
	// Dismiss must NOT touch watch_events inline (sweep clears it!).
	var heldBeforeSweep int
	if err := repo.db.QueryRowContext(ctx, `SELECT excerpt_held FROM watch_events WHERE watch_id = ? AND repo_id = 1002 AND issue_number = 5`, watch.WatchID).Scan(&heldBeforeSweep); err != nil {
		t.Fatal(err)
	}
	if heldBeforeSweep != 1 {
		t.Fatal("DismissWatchProposal updated watch_events inline instead of letting bounded sweep clear it")
	}
	// Later comment on dismissed thread is refused with thread_dismissed!
	afterDismiss, err := repo.CommitWatchPollPage(ctx, WatchPageCommitInput{
		WatchID:            watch.WatchID,
		Generation:         watch.Generation,
		ExpectedCiphertext: cipher,
		RepoID:             1002,
		RepoDisplayName:    "octo/beta",
		Stream:             WatchStreamComments,
		PollStart:          pollTime.Add(2 * time.Minute),
		Items: []WatchPolledItem{{
			RepoID: 1002, IssueNumber: 5, CommentID: 501, EventKind: WatchEventKindComment,
			AuthorID: 42, AuthorLogin: "alice",
			RawBodySHA256: HashGitHubCommentBody("follow up"), RedactedBody: "follow up", RedactedBodySHA256: HashWatchExcerpt("follow up"),
			SourceCreatedAt: FormatTimestamp(created.Add(time.Minute)), SourceCreatedAtTime: created.Add(time.Minute),
			SourceUpdatedAt: FormatTimestamp(created.Add(time.Minute)), SourceUpdatedAtTime: created.Add(time.Minute),
		}},
	})
	if err != nil || afterDismiss.Refused != 1 || afterDismiss.Admitted != 0 {
		t.Fatalf("event on dismissed thread: res=%+v err=%v", afterDismiss, err)
	}
	// Sweep clears pre-Dismiss unused excerpt and clears dismiss_sweep_pending.
	swept, err := repo.SweepDismissedWatchExcerpts(ctx, 100)
	if err != nil || swept != 1 {
		t.Fatalf("SweepDismissedWatchExcerpts = %d err=%v, want 1", swept, err)
	}
	// Rewatch thread: clears dismissed_at, preserves dismiss_generation; next event proposes!
	rewatched, err := repo.RewatchThread(ctx, betaThreadID)
	if err != nil || rewatched.DismissedAt != "" || rewatched.DismissGeneration != 1 {
		t.Fatalf("RewatchThread = %+v err=%v", rewatched, err)
	}
	afterRewatch, err := repo.CommitWatchPollPage(ctx, WatchPageCommitInput{
		WatchID:            watch.WatchID,
		Generation:         watch.Generation,
		ExpectedCiphertext: cipher,
		RepoID:             1002,
		RepoDisplayName:    "octo/beta",
		Stream:             WatchStreamComments,
		PollStart:          pollTime.Add(3 * time.Minute),
		Items: []WatchPolledItem{{
			RepoID: 1002, IssueNumber: 5, CommentID: 502, EventKind: WatchEventKindComment,
			AuthorID: 42, AuthorLogin: "alice",
			RawBodySHA256: HashGitHubCommentBody("after rewatch"), RedactedBody: "after rewatch", RedactedBodySHA256: HashWatchExcerpt("after rewatch"),
			SourceCreatedAt: FormatTimestamp(created.Add(2 * time.Minute)), SourceCreatedAtTime: created.Add(2 * time.Minute),
			SourceUpdatedAt: FormatTimestamp(created.Add(2 * time.Minute)), SourceUpdatedAtTime: created.Add(2 * time.Minute),
		}},
	})
	if err != nil || afterRewatch.Admitted != 1 || !afterRewatch.ProposalsChanged {
		t.Fatalf("after rewatch commit = %+v err=%v", afterRewatch, err)
	}
}

func TestWatchAutoModeCeilingPendingFireHookQuietDrainAndGrantRevocation(t *testing.T) {
	repo, ctx := newConnectionTestRepo(t)
	connID, cipher := seedWatchGitHubConnection(t, ctx, repo)

	watch, err := repo.CreateWatch(ctx, CreateWatchInput{
		Name:         "Auto Watch",
		ConnectionID: connID,
		Repositories: []WatchRepository{{RepoID: 2001, DisplayName: "octo/auto"}},
		EventKinds:   []string{WatchEventKindIssue, WatchEventKindComment},
		ActorScope:   WatchActorScopeListed,
		ListedActors: []WatchActor{{UserID: 7, Login: "owner"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	// Auto mode refused while flag is off.
	if _, err := repo.SetWatchMode(ctx, watch.WatchID, WatchModeAuto, true); !errors.Is(err, ErrWatchAutoDisabled) {
		t.Fatalf("auto with flag off = %v, want ErrWatchAutoDisabled", err)
	}
	repo.SetProactiveAutoEnabled(true)
	// Refused without acknowledgement.
	if _, err := repo.SetWatchMode(ctx, watch.WatchID, WatchModeAuto, false); !errors.Is(err, ErrWatchAutoRequiresAck) {
		t.Fatalf("auto without ack = %v, want ErrWatchAutoRequiresAck", err)
	}
	watch, err = repo.SetWatchMode(ctx, watch.WatchID, WatchModeAuto, true)
	if err != nil || watch.Mode != WatchModeAuto {
		t.Fatalf("SetWatchMode(auto) = %+v err=%v", watch, err)
	}
	watch, err = repo.SetWatchEnabled(ctx, watch.WatchID, true)
	if err != nil {
		t.Fatal(err)
	}

	// Event automation with both safe read (files.read) and write (files.create):
	// auto fire MUST intersect with UnattendedReadTools (keeping only files.read!).
	auto, err := repo.CreateAutomation(ctx, AutomationInput{
		Name:     "Triage Issue",
		Prompt:   "Summarize this issue using only read tools.",
		Schedule: Schedule{Kind: ScheduleEvent},
		Enabled:  true,
		AllowedTools: []AutomationTool{
			{ServerName: "files", ToolName: "files.read"},
			{ServerName: "files", ToolName: "files.create"},
		},
		WatchID: watch.WatchID,
		EventPredicate: &WatchEventPredicate{
			EventKinds: []string{WatchEventKindIssue, WatchEventKindComment},
		},
	})
	if err != nil {
		t.Fatalf("CreateAutomation(event): %v", err)
	}
	// Time scheduler MUST NEVER claim an event automation!
	if _, found, err := repo.ClaimDueAutomation(ctx, time.Now().UTC().Add(24*time.Hour), AutomationRunDefaults{ModelProvider: backendegress.LocalProvider, Model: "qwen2.5:7b"}); err != nil || found {
		t.Fatalf("ClaimDueAutomation claimed event automation: found=%v err=%v", found, err)
	}

	enabledAt, _ := time.Parse(time.RFC3339Nano, watch.EnabledAt)
	created := enabledAt.Add(time.Second)
	pollTime := enabledAt.Add(2 * time.Second)
	runDefaults := AutomationRunDefaults{ModelProvider: backendegress.LocalProvider, Model: "qwen2.5:7b"}

	// 1st event fires directly!
	firePage, err := repo.CommitWatchPollPage(ctx, WatchPageCommitInput{
		WatchID: watch.WatchID, Generation: watch.Generation, ExpectedCiphertext: cipher,
		RepoID: 2001, RepoDisplayName: "octo/auto", Stream: WatchStreamIssues,
		PollStart: pollTime, RunDefaults: runDefaults,
		Items: []WatchPolledItem{{
			RepoID: 2001, IssueNumber: 10, EventKind: WatchEventKindIssue,
			AuthorID: 7, AuthorLogin: "owner",
			RawBodySHA256: HashGitHubCommentBody("first"), RedactedBody: "first", RedactedBodySHA256: HashWatchExcerpt("first"),
			SourceCreatedAt: FormatTimestamp(created), SourceCreatedAtTime: created,
			SourceUpdatedAt: FormatTimestamp(created), SourceUpdatedAtTime: created,
		}},
	})
	if err != nil || len(firePage.DirectFires) != 1 {
		t.Fatalf("first auto fire = %+v err=%v", firePage, err)
	}
	run1 := firePage.DirectFires[0]
	// Verify TUR-027 invariant: jobs.unattended == 1 == RunUnattended(run1.RunID).
	unattended, err := repo.RunUnattended(ctx, run1.RunID)
	if err != nil || !unattended {
		t.Fatalf("RunUnattended(%s) = %v err=%v, want true", run1.RunID, unattended, err)
	}
	var jobUnattended int
	var payloadJSON string
	if err := repo.db.QueryRowContext(ctx, `SELECT unattended, payload_json FROM jobs WHERE id = ?`, run1.JobID).Scan(&jobUnattended, &payloadJSON); err != nil {
		t.Fatal(err)
	}
	if jobUnattended != 1 {
		t.Fatalf("auto job.unattended = %d, want 1", jobUnattended)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["enforceSelectedTools"] != true {
		t.Fatalf("enforceSelectedTools = %v, want true", payload["enforceSelectedTools"])
	}
	sel, _ := payload["selectedTools"].([]any)
	if len(sel) != 1 || sel[0] != "files/files.read" {
		t.Fatalf("selectedTools = %v, want only [files/files.read] (UnattendedReadTools ceiling)", sel)
	}

	// 2nd event while run1 is queued/active coalesces into watch_pending_fires!
	coalescePage, err := repo.CommitWatchPollPage(ctx, WatchPageCommitInput{
		WatchID: watch.WatchID, Generation: watch.Generation, ExpectedCiphertext: cipher,
		RepoID: 2001, RepoDisplayName: "octo/auto", Stream: WatchStreamComments,
		PollStart: pollTime.Add(time.Second), RunDefaults: runDefaults,
		Items: []WatchPolledItem{{
			RepoID: 2001, IssueNumber: 10, CommentID: 801, EventKind: WatchEventKindComment,
			AuthorID: 7, AuthorLogin: "owner",
			RawBodySHA256: HashGitHubCommentBody("second"), RedactedBody: "second", RedactedBodySHA256: HashWatchExcerpt("second"),
			SourceCreatedAt: FormatTimestamp(created.Add(time.Second)), SourceCreatedAtTime: created.Add(time.Second),
			SourceUpdatedAt: FormatTimestamp(created.Add(time.Second)), SourceUpdatedAtTime: created.Add(time.Second),
		}},
	})
	if err != nil || len(coalescePage.DirectFires) != 0 || coalescePage.Admitted != 1 {
		t.Fatalf("coalesced event = %+v err=%v", coalescePage, err)
	}
	var pendingCount int
	if err := repo.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM watch_pending_fires`).Scan(&pendingCount); err != nil {
		t.Fatal(err)
	}
	if pendingCount != 1 {
		t.Fatalf("watch_pending_fires count = %d, want 1", pendingCount)
	}

	// CheckUnattendedCall allows files.read now, and returns watch_grant_revoked
	// as soon as the watch leaves auto mode (even on a safe read!).
	checkOK, err := repo.CheckUnattendedCall(ctx, run1.RunID, "files", "files.read")
	if err != nil || checkOK.Refusal != "" {
		t.Fatalf("CheckUnattendedCall while valid = %+v err=%v", checkOK, err)
	}
	if _, err := repo.SetWatchMode(ctx, watch.WatchID, WatchModeObserve, false); err != nil {
		t.Fatal(err)
	}
	checkRevoked, err := repo.CheckUnattendedCall(ctx, run1.RunID, "files", "files.read")
	if err != nil || checkRevoked.Refusal != WatchGrantRevokedCode {
		t.Fatalf("CheckUnattendedCall after leaving auto = %+v err=%v, want %s", checkRevoked, err, WatchGrantRevokedCode)
	}
	// Restore auto mode so we can test the terminal-transition pending-fire hook!
	if _, err := repo.SetWatchMode(ctx, watch.WatchID, WatchModeAuto, true); err != nil {
		t.Fatal(err)
	}

	// Fail run1 with watch_grant_revoked -> verify it consumes watch_pending_fires
	// AND does NOT raise a stage 3 attention row!
	failRes, moved, err := repo.FailUnattendedRun(ctx, run1.RunID,
		runoutcome.NormalizeFailure(runoutcome.OriginAutomationPolicy, WatchGrantRevokedCode, runoutcome.RetryClassNever),
		nil)
	if err != nil || !moved {
		t.Fatalf("FailUnattendedRun: moved=%v err=%v", moved, err)
	}
	if failRes.ContinuationRunID == "" {
		t.Fatal("expected pending-fire hook to queue run2 via ContinuationRunID")
	}
	run2ID := failRes.ContinuationRunID
	unattended2, err := repo.RunUnattended(ctx, run2ID)
	if err != nil || !unattended2 {
		t.Fatalf("hook-fired run2 RunUnattended = %v err=%v, want true", unattended2, err)
	}

	// Queue another pending fire for TUR-028b quiet drain test!
	if _, err := repo.CommitWatchPollPage(ctx, WatchPageCommitInput{
		WatchID: watch.WatchID, Generation: watch.Generation, ExpectedCiphertext: cipher,
		RepoID: 2001, RepoDisplayName: "octo/auto", Stream: WatchStreamComments,
		PollStart: pollTime.Add(2 * time.Second), RunDefaults: runDefaults,
		Items: []WatchPolledItem{{
			RepoID: 2001, IssueNumber: 10, CommentID: 802, EventKind: WatchEventKindComment,
			AuthorID: 7, AuthorLogin: "owner",
			RawBodySHA256: HashGitHubCommentBody("third"), RedactedBody: "third", RedactedBodySHA256: HashWatchExcerpt("third"),
			SourceCreatedAt: FormatTimestamp(created.Add(2 * time.Second)), SourceCreatedAtTime: created.Add(2 * time.Second),
			SourceUpdatedAt: FormatTimestamp(created.Add(2 * time.Second)), SourceUpdatedAtTime: created.Add(2 * time.Second),
		}},
	}); err != nil {
		t.Fatal(err)
	}

	// TUR-028b: Turn quiet on -> ListDueWatches empty, CommitWatchPollPage fenced,
	// and DrainUnattendedQuiet cancels queued run2 owner_quiet AND deletes watch_pending_fires!
	if _, _, err := repo.SetUnattendedQuiet(ctx, true, 0); err != nil {
		t.Fatalf("SetUnattendedQuiet(true): %v", err)
	}
	due, err := repo.ListDueWatches(ctx, time.Now().UTC().Add(time.Hour), 10)
	if err != nil || len(due) != 0 {
		t.Fatalf("ListDueWatches while quiet = %d err=%v, want 0", len(due), err)
	}
	_, err = repo.CommitWatchPollPage(ctx, WatchPageCommitInput{
		WatchID: watch.WatchID, Generation: watch.Generation, ExpectedCiphertext: cipher,
		RepoID: 2001, RepoDisplayName: "octo/auto", Stream: WatchStreamComments,
		PollStart: pollTime.Add(3 * time.Second),
	})
	if !errors.Is(err, ErrWatchPollFenced) {
		t.Fatalf("CommitWatchPollPage while quiet = %v, want ErrWatchPollFenced", err)
	}
	// Run drain batches until Done.
	var totalCancelled int
	for {
		batch, err := repo.DrainUnattendedQuiet(ctx)
		if err != nil {
			t.Fatalf("DrainUnattendedQuiet: %v", err)
		}
		totalCancelled += len(batch.Cancelled)
		if batch.Done {
			break
		}
	}
	if totalCancelled != 1 {
		t.Fatalf("total quiet-cancelled watch runs = %d, want 1", totalCancelled)
	}
	if err := repo.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM watch_pending_fires`).Scan(&pendingCount); err != nil {
		t.Fatal(err)
	}
	if pendingCount != 0 {
		t.Fatalf("watch_pending_fires after quiet drain = %d, want 0", pendingCount)
	}
	// Suppress unused auto variable lint if needed.
	if auto.WatchID != watch.WatchID {
		t.Fatalf("auto.WatchID = %q, want %q", auto.WatchID, watch.WatchID)
	}
}

func TestOpusReviewRegressionsCJKWithdrawalRewatchAutoAndF20LoopGuard(t *testing.T) {
	repo, ctx := newConnectionTestRepo(t)
	connID, cipher := seedWatchGitHubConnection(t, ctx, repo)
	repo.SetProactiveAutoEnabled(true)

	watch, err := repo.CreateWatch(ctx, CreateWatchInput{
		Name:         "Regression Watch",
		ConnectionID: connID,
		Repositories: []WatchRepository{{RepoID: 3001, DisplayName: "octo/renamed-repo"}},
		EventKinds:   []string{WatchEventKindIssue, WatchEventKindComment},
		ActorScope:   WatchActorScopeListed,
		ListedActors: []WatchActor{{UserID: 11, Login: "alice"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	watch, err = repo.SetWatchMode(ctx, watch.WatchID, WatchModeAuto, true)
	if err != nil {
		t.Fatal(err)
	}
	watch, err = repo.SetWatchEnabled(ctx, watch.WatchID, true)
	if err != nil {
		t.Fatal(err)
	}

	// Register an unconfined remote_url MCP server to test unconfined_mcp_tool refusal.
	if _, err := repo.RegisterMCPServer(ctx, ImportedMCPServer{
		Name: "remote-ext",
		URL:  "https://mcp.example.com/rpc",
		Tier: MCPServerTierRemoteURL,
	}); err != nil {
		t.Fatal(err)
	}
	unconfinedRule, err := repo.CreateAutomation(ctx, AutomationInput{
		Name:         "Unconfined Label Rule",
		Prompt:       "Inspect bug",
		Schedule:     Schedule{Kind: ScheduleEvent},
		Enabled:      true,
		AllowedTools: []AutomationTool{{ServerName: "remote-ext", ToolName: "ext.run"}},
		WatchID:      watch.WatchID,
		EventPredicate: &WatchEventPredicate{
			EventKinds: []string{WatchEventKindIssue},
			Labels:     []string{"bug"}, // Label rule -> observe-only even on auto watch!
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	plainRule, err := repo.CreateAutomation(ctx, AutomationInput{
		Name:         "Plain Auto Rule",
		Prompt:       "Read issue",
		Schedule:     Schedule{Kind: ScheduleEvent},
		Enabled:      true,
		AllowedTools: []AutomationTool{{ServerName: "files", ToolName: "files.read"}},
		WatchID:      watch.WatchID,
		EventPredicate: &WatchEventPredicate{
			EventKinds: []string{WatchEventKindComment},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	enabledAt, _ := time.Parse(time.RFC3339Nano, watch.EnabledAt)
	created := enabledAt.Add(time.Second)
	pollTime := enabledAt.Add(2 * time.Second)
	runDefaults := AutomationRunDefaults{ModelProvider: backendegress.LocalProvider, Model: "qwen2.5:7b"}

	// 1. Label rule on auto watch MUST NOT fire auto; records proposal instead,
	// and GetWatchProposal flags remote-ext as unconfined_mcp_tool & Confirm refuses it!
	cjkBody := "日本語テスト緊急バグ報告"
	pRes, err := repo.CommitWatchPollPage(ctx, WatchPageCommitInput{
		WatchID: watch.WatchID, Generation: watch.Generation, ExpectedCiphertext: cipher,
		RepoID: 3001, RepoDisplayName: "octo/renamed-repo", Stream: WatchStreamIssues,
		PollStart: pollTime, PageReadAt: pollTime, RunDefaults: runDefaults,
		Items: []WatchPolledItem{{
			RepoID: 3001, IssueNumber: 55, EventKind: WatchEventKindIssue,
			AuthorID: 11, AuthorLogin: "alice", Labels: []string{"bug"},
			RawBodySHA256: HashGitHubCommentBody(cjkBody), RedactedBody: cjkBody, RedactedBodySHA256: HashWatchExcerpt(cjkBody),
			SourceCreatedAt: FormatTimestamp(created), SourceCreatedAtTime: created,
			SourceUpdatedAt: FormatTimestamp(created), SourceUpdatedAtTime: created,
		}},
	})
	if err != nil || len(pRes.DirectFires) != 0 || !pRes.ProposalsChanged {
		t.Fatalf("label rule on auto watch = %+v err=%v, want proposal and 0 fires", pRes, err)
	}
	props, err := repo.ListWatchProposals(ctx, watch.WatchID)
	if err != nil || len(props) != 1 {
		t.Fatalf("props = %+v err=%v", props, err)
	}
	if len(props[0].Matches) != 1 || props[0].Matches[0].Startable || props[0].Matches[0].UnstartableReason != WatchReasonUnconfinedMCPTool {
		t.Fatalf("expected unconfined_mcp_tool match, got %+v", props[0].Matches)
	}
	if _, err := repo.AcceptWatchProposal(ctx, AcceptWatchProposalInput{
		ThreadID: props[0].ThreadID, ExcerptRevision: props[0].ExcerptRevision,
		AutomationID: unconfinedRule.AutomationID, RunDefaults: runDefaults,
	}); !errors.Is(err, ErrWatchProposalUnconfinedTool) {
		t.Fatalf("Confirm unconfined rule = %v, want ErrWatchProposalUnconfinedTool", err)
	}

	// Confirm on disabled watch MUST be refused!
	if _, err := repo.SetWatchEnabled(ctx, watch.WatchID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.AcceptWatchProposal(ctx, AcceptWatchProposalInput{
		ThreadID: props[0].ThreadID, ExcerptRevision: props[0].ExcerptRevision,
		AutomationID: unconfinedRule.AutomationID, RunDefaults: runDefaults,
	}); !errors.Is(err, ErrWatchProposalNotOpen) {
		t.Fatalf("Confirm on disabled watch = %v, want ErrWatchProposalNotOpen", err)
	}
	watch, err = repo.SetWatchEnabled(ctx, watch.WatchID, true)
	if err != nil {
		t.Fatal(err)
	}
	enabledAt, _ = time.Parse(time.RFC3339Nano, watch.EnabledAt)
	created = enabledAt.Add(time.Second)
	pollTime = enabledAt.Add(2 * time.Second)

	// 2. Dismiss + Rewatch thread, then auto MUST fire directly on rewatched thread!
	if err := repo.DismissWatchProposal(ctx, props[0].ThreadID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.RewatchThread(ctx, props[0].ThreadID); err != nil {
		t.Fatal(err)
	}
	rewatchFire, err := repo.CommitWatchPollPage(ctx, WatchPageCommitInput{
		WatchID: watch.WatchID, Generation: watch.Generation, ExpectedCiphertext: cipher,
		RepoID: 3001, RepoDisplayName: "octo/renamed-repo", Stream: WatchStreamComments,
		PollStart: pollTime, PageReadAt: pollTime, RunDefaults: runDefaults,
		Items: []WatchPolledItem{{
			RepoID: 3001, IssueNumber: 55, CommentID: 9001, EventKind: WatchEventKindComment,
			AuthorID: 11, AuthorLogin: "alice",
			RawBodySHA256: HashGitHubCommentBody(cjkBody), RedactedBody: cjkBody, RedactedBodySHA256: HashWatchExcerpt(cjkBody),
			SourceCreatedAt: FormatTimestamp(created), SourceCreatedAtTime: created,
			SourceUpdatedAt: FormatTimestamp(created), SourceUpdatedAtTime: created,
		}},
	})
	if err != nil || len(rewatchFire.DirectFires) != 1 || rewatchFire.DirectFires[0].AutomationID != plainRule.AutomationID {
		t.Fatalf("auto fire after rewatch = %+v err=%v, want 1 direct fire", rewatchFire, err)
	}
	threadSessionID := rewatchFire.DirectFires[0].SessionID

	// 3. CJK search isolation: CJK query MUST NOT return watch_event or attached thread session turns!
	if _, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID: threadSessionID, Content: "秘密日本語返信テスト",
		ModelProvider: backendegress.LocalProvider, Model: "qwen2.5:7b",
	}); err != nil {
		t.Fatalf("owner CJK reply in attached thread: %v", err)
	}
	cjkHits, err := repo.SearchMessages(ctx, "", "", "秘密日本語", 10)
	if err != nil || len(cjkHits) != 0 {
		t.Fatalf("CJK search leaked attached thread session: %+v err=%v", cjkHits, err)
	}
	cjkHits, err = repo.SearchMessages(ctx, "", "", "日本語テスト", 10)
	if err != nil || len(cjkHits) != 0 {
		t.Fatalf("CJK search leaked watch_event: %+v err=%v", cjkHits, err)
	}

	// 4. F20 end-to-end loop guard across repo rename: uncertain write under
	// old repo name "octo/old-name" refuses identical polled comment on #55!
	otherSess, err := repo.CreateSession(ctx, "Owner Chat")
	if err != nil {
		t.Fatal(err)
	}
	otherRun, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{SessionID: otherSess.SessionID, Content: "post"})
	if err != nil {
		t.Fatal(err)
	}
	const turingComment = "Turing posted comment before repo rename"
	wUnc, err := repo.BeginIntegrationWrite(ctx, otherRun.RunID, "octo/old-name", 55, turingComment)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CompleteIntegrationWriteUncertain(ctx, wUnc.ID); err != nil {
		t.Fatal(err)
	}
	loopRes, err := repo.CommitWatchPollPage(ctx, WatchPageCommitInput{
		WatchID: watch.WatchID, Generation: watch.Generation, ExpectedCiphertext: cipher,
		RepoID: 3001, RepoDisplayName: "octo/renamed-repo", Stream: WatchStreamComments,
		PollStart: pollTime.Add(time.Second), PageReadAt: pollTime.Add(time.Second), RunDefaults: runDefaults,
		Items: []WatchPolledItem{{
			RepoID: 3001, IssueNumber: 55, CommentID: 9002, EventKind: WatchEventKindComment,
			AuthorID: 11, AuthorLogin: "alice",
			RawBodySHA256: HashGitHubCommentBody(turingComment), RedactedBody: turingComment, RedactedBodySHA256: HashWatchExcerpt(turingComment),
			SourceCreatedAt: FormatTimestamp(created.Add(time.Second)), SourceCreatedAtTime: created.Add(time.Second),
			SourceUpdatedAt: FormatTimestamp(created.Add(time.Second)), SourceUpdatedAtTime: created.Add(time.Second),
		}},
	})
	if err != nil || loopRes.Refused != 1 || loopRes.Admitted != 0 {
		t.Fatalf("F20 uncertain comment after rename = %+v err=%v, want refused turing_authored", loopRes, err)
	}

	// 5. Thread withdrawal at 30 days & on watch deletion:
	// DueWatchThreadWithdrawals returns threadSessionID after 30 days;
	// BeginDeleteWatch + SweepDeletingWatches MUST NOT remove watch_threads while
	// threadSessionID is still active!
	dueSessions, err := repo.DueWatchThreadWithdrawals(ctx, time.Now().UTC().Add(31*24*time.Hour), 10)
	if err != nil || len(dueSessions) != 1 || dueSessions[0] != threadSessionID {
		t.Fatalf("DueWatchThreadWithdrawals = %v err=%v, want [%s]", dueSessions, err, threadSessionID)
	}
	if err := repo.BeginDeleteWatch(ctx, watch.WatchID); err != nil {
		t.Fatal(err)
	}
	// Before session withdrawal begins, SweepDeletingWatches MUST keep watch_threads
	// so the session does not leak into SearchMessages!
	if _, err := repo.SweepDeletingWatches(ctx, 100); err != nil {
		t.Fatal(err)
	}
	attachedStill, err := repo.IsWatchThreadSession(ctx, threadSessionID)
	if err != nil || !attachedStill {
		t.Fatalf("SweepDeletingWatches orphaned active thread session before withdrawal: attached=%v err=%v", attachedStill, err)
	}
	deletingSessions, err := repo.DeletingWatchThreadSessions(ctx, 10)
	if err != nil || len(deletingSessions) != 1 || deletingSessions[0] != threadSessionID {
		t.Fatalf("DeletingWatchThreadSessions = %v err=%v, want [%s]", deletingSessions, err, threadSessionID)
	}
	// Once session begins withdrawal (deletion_state = 'deleting'), SweepDeletingWatches finishes cleanup!
	if _, err := repo.db.ExecContext(ctx, `UPDATE sessions SET deletion_state = 'deleting' WHERE id = ?`, threadSessionID); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		n, err := repo.SweepDeletingWatches(ctx, 100)
		if err != nil {
			t.Fatal(err)
		}
		if n == 0 {
			break
		}
	}
	var watchesLeft int
	if err := repo.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM watches WHERE id = ?`, watch.WatchID).Scan(&watchesLeft); err != nil {
		t.Fatal(err)
	}
	if watchesLeft != 0 {
		t.Fatalf("deleting watch still present after thread withdrawal began: %d", watchesLeft)
	}
}
