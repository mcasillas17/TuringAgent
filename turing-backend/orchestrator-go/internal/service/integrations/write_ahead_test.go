package integrations

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

func newWriteAheadTestRepo(t *testing.T) (*repository.Repository, string, string) {
	t.Helper()
	ctx := context.Background()
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.ApplyMigrations(ctx, database); err != nil {
		t.Fatal(err)
	}
	repo := repository.New(database)
	sess, err := repo.CreateSession(ctx, "F20 Service Test")
	if err != nil {
		t.Fatal(err)
	}
	enq, err := repo.EnqueueUserMessage(ctx, repository.EnqueueUserMessageInput{
		SessionID: sess.SessionID,
		Content:   "post a comment",
	})
	if err != nil {
		t.Fatal(err)
	}
	return repo, sess.SessionID, enq.RunID
}

func TestCreateCommentWriteAheadPendingBeforePostAndOutcomes(t *testing.T) {
	ctx := context.Background()

	t.Run("201 posted records comment id and saw pending before POST", func(t *testing.T) {
		repo, _, runID := newWriteAheadTestRepo(t)
		sawPending := false
		postCount := 0
		srv := New(repo, nil, nil)
		srv.SetHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			postCount++
			writes, err := repo.ListIntegrationWritesForRun(ctx, runID)
			if err != nil {
				t.Fatalf("ListIntegrationWritesForRun inside RoundTrip: %v", err)
			}
			if len(writes) == 1 && writes[0].State == repository.IntegrationWritePending {
				sawPending = true
			}
			return githubAnswer(http.StatusCreated, `{"id":987654,"body":"ok"}`, nil), nil
		})})
		_, err := srv.callGitHubGuarded(ctx, runID, "github.create_comment", map[string]any{
			"connection_id": "conn_1",
			"owner":         "octo",
			"repo":          "app",
			"issue_number":  float64(17),
			"body":          "approved reply",
		}, []byte("ghp_secret_token_123456"), nil)
		if err != nil {
			t.Fatalf("callGitHubGuarded: %v", err)
		}
		if !sawPending || postCount != 1 {
			t.Fatalf("sawPending=%v postCount=%d, want true and 1", sawPending, postCount)
		}
		writes, err := repo.ListIntegrationWritesForRun(ctx, runID)
		if err != nil || len(writes) != 1 {
			t.Fatalf("writes = %+v err=%v", writes, err)
		}
		if writes[0].State != repository.IntegrationWritePosted || !writes[0].CommentID.Valid || writes[0].CommentID.Int64 != 987654 {
			t.Fatalf("write = %+v, want posted with comment_id=987654", writes[0])
		}
	})

	t.Run("422 marks rejected and does not block loop guard", func(t *testing.T) {
		repo, sessID, runID := newWriteAheadTestRepo(t)
		srv := New(repo, nil, nil)
		srv.SetHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return githubAnswer(http.StatusUnprocessableEntity, `{"message":"locked"}`, nil), nil
		})})
		_, err := srv.callGitHubGuarded(ctx, runID, "github.create_comment", map[string]any{
			"connection_id": "conn_1",
			"owner":         "octo",
			"repo":          "app",
			"issue_number":  float64(18),
			"body":          "rejected reply",
		}, []byte("ghp_secret_token_123456"), nil)
		if err == nil {
			t.Fatal("expected 422 error")
		}
		writes, err := repo.ListIntegrationWritesForRun(ctx, runID)
		if err != nil || len(writes) != 1 || writes[0].State != repository.IntegrationWriteRejected {
			t.Fatalf("writes = %+v err=%v, want rejected", writes, err)
		}
		matched, err := repo.IsTuringAuthoredGitHubComment(ctx, 0, 18, repository.HashGitHubCommentBody("rejected reply"))
		if err != nil || matched {
			t.Fatalf("rejected row should not match loop guard: matched=%v err=%v", matched, err)
		}
		msgs, err := repo.ListMessages(ctx, sessID, 100)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range msgs {
			if m.ContentType == backendegress.IntegrationUncertainContentType {
				t.Fatalf("unexpected uncertain notice on 422: %+v", m)
			}
		}
	})

	for _, tc := range []struct {
		name      string
		transport roundTripFunc
	}{
		{
			name: "502 becomes uncertain with issue link and no replay",
			transport: func(*http.Request) (*http.Response, error) {
				return githubAnswer(http.StatusBadGateway, `{"message":"bad gateway"}`, nil), nil
			},
		},
		{
			name: "transport timeout becomes uncertain with issue link and no replay",
			transport: func(*http.Request) (*http.Response, error) {
				return nil, errors.New("context deadline exceeded")
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo, sessID, runID := newWriteAheadTestRepo(t)
			posts := 0
			srv := New(repo, nil, nil)
			srv.SetHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				posts++
				return tc.transport(req)
			})})
			const body = "sensitive comment content never placed in notice"
			_, err := srv.callGitHubGuarded(ctx, runID, "github.create_comment", map[string]any{
				"connection_id": "conn_1",
				"owner":         "octo",
				"repo":          "my%repo",
				"issue_number":  float64(23),
				"body":          body,
			}, []byte("ghp_secret_token_123456"), nil)
			if err == nil {
				t.Fatal("expected error")
			}
			if posts != 1 {
				t.Fatalf("POST count = %d, want 1 (never replay)", posts)
			}
			writes, err := repo.ListIntegrationWritesForRun(ctx, runID)
			if err != nil || len(writes) != 1 || writes[0].State != repository.IntegrationWriteUncertain {
				t.Fatalf("writes = %+v err=%v, want uncertain", writes, err)
			}
			matched, err := repo.IsTuringAuthoredGitHubComment(ctx, 0, 23, repository.HashGitHubCommentBody(body))
			if err != nil || !matched {
				t.Fatalf("uncertain row must match loop guard: matched=%v err=%v", matched, err)
			}
			msgs, err := repo.ListMessages(ctx, sessID, 100)
			if err != nil {
				t.Fatal(err)
			}
			found := 0
			for _, m := range msgs {
				if m.ContentType == backendegress.IntegrationUncertainContentType {
					found++
					if !strings.Contains(m.Content, "https://github.com/octo/my%25repo/issues/23") {
						t.Fatalf("notice missing escaped issue link: %q", m.Content)
					}
					if !strings.Contains(m.Content, writes[0].ID) {
						t.Fatalf("notice missing write id %s: %q", writes[0].ID, m.Content)
					}
					if strings.Contains(m.Content, body) {
						t.Fatalf("notice leaked comment text: %q", m.Content)
					}
				}
			}
			if found != 1 {
				t.Fatalf("found %d integration_uncertain notices, want 1", found)
			}
		})
	}
}
