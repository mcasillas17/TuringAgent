package web

import (
	"io"
	"net/http"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/protobuf/types/known/structpb"
)

func TestCallWebToolCapturesDistinctApprovalGatedEvidenceWithExactCallIDs(t *testing.T) {
	h := newWebHarness(t)
	h.seedTools("approval_required", "approval_required")

	srv := New(h.repo, Options{Enabled: true})
	srv.SetApprovalEnforcer(h.approvals)
	srv.SetHTTPClient(&http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if strings.Contains(req.URL.Path, "fail") {
				return &http.Response{
					StatusCode: http.StatusBadGateway,
					Header:     http.Header{"Content-Type": []string{"text/plain"}},
					Body:       io.NopCloser(strings.NewReader("upstream down")),
					Request:    req,
				}, nil
			}
			body := "Fetched page body for " + req.URL.Path
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"text/plain"}},
				Body:       io.NopCloser(strings.NewReader(body)),
				Request:    req,
			}, nil
		}),
	})

	runID := h.runningRunWithWebDecision(
		[]string{ServerName + "/" + ToolFetch},
		[]repository.WebEgressDestination{srv.fetchDestination()},
	)

	args1 := map[string]any{"url": "https://docs.go.dev/page-one?ref=v1"}
	args2 := map[string]any{"url": "https://docs.go.dev/page-two"}
	argsFail := map[string]any{"url": "https://docs.go.dev/fail"}

	var appr1, appr2 string
	for idx, tc := range []struct {
		args    map[string]any
		wantErr bool
	}{
		{args1, false},
		{args2, false},
		{argsFail, true},
	} {
		apprID := h.approveCall(runID, ToolFetch, tc.args)
		switch idx {
		case 0:
			appr1 = apprID
		case 1:
			appr2 = apprID
		}
		st, err := structpb.NewStruct(tc.args)
		if err != nil {
			t.Fatal(err)
		}
		_, err = srv.CallWebTool(h.ctx, &turingv1.CallWebToolRequest{
			RunId:      runID,
			ApprovalId: apprID,
			ToolName:   ToolFetch,
			Args:       st,
		})
		if tc.wantErr && err == nil {
			t.Fatalf("expected CallWebTool error for %v", tc.args)
		}
		if !tc.wantErr && err != nil {
			t.Fatalf("CallWebTool(%v): %v", tc.args, err)
		}
	}

	// Read expected tool_call_ids directly from approvals table.
	var wantCall1, wantCall2 string
	if err := h.db.QueryRowContext(h.ctx, `SELECT tool_call_id FROM approvals WHERE id = ?`, appr1).Scan(&wantCall1); err != nil {
		t.Fatal(err)
	}
	if err := h.db.QueryRowContext(h.ctx, `SELECT tool_call_id FROM approvals WHERE id = ?`, appr2).Scan(&wantCall2); err != nil {
		t.Fatal(err)
	}
	if wantCall1 == "" || wantCall2 == "" || wantCall1 == wantCall2 {
		t.Fatalf("expected distinct non-empty approval tool_call_ids, got %q and %q", wantCall1, wantCall2)
	}

	rows, err := h.db.QueryContext(h.ctx, `
		SELECT tool_call_id, server_name, tool_name, source_label, trust_class, content
		FROM tool_evidence
		WHERE run_id = ?
		ORDER BY created_at ASC, id ASC
	`, runID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()

	type evRow struct {
		callID, server, tool, label, trust, content string
	}
	var got []evRow
	for rows.Next() {
		var r evRow
		if err := rows.Scan(&r.callID, &r.server, &r.tool, &r.label, &r.trust, &r.content); err != nil {
			t.Fatal(err)
		}
		got = append(got, r)
	}
	if len(got) != 2 {
		t.Fatalf("tool_evidence rows = %d, want 2 (failed call must store nothing): %+v", len(got), got)
	}
	if got[0].callID != wantCall1 || got[0].label != "https://docs.go.dev/page-one" ||
		got[0].trust != backendegress.TrustClassExternalToolEvidence || !strings.Contains(got[0].content, "/page-one") {
		t.Fatalf("evidence[0] = %+v, want callID=%s label=https://docs.go.dev/page-one", got[0], wantCall1)
	}
	if got[1].callID != wantCall2 || got[1].label != "https://docs.go.dev/page-two" ||
		!strings.Contains(got[1].content, "/page-two") {
		t.Fatalf("evidence[1] = %+v, want callID=%s label=https://docs.go.dev/page-two", got[1], wantCall2)
	}

	// Disabling tool evidence policy prevents storing further evidence.
	h.repo.SetToolEvidencePolicy([]string{}, 0)
	args3 := map[string]any{"url": "https://docs.go.dev/page-three"}
	appr3 := h.approveCall(runID, ToolFetch, args3)
	st3, _ := structpb.NewStruct(args3)
	if _, err := srv.CallWebTool(h.ctx, &turingv1.CallWebToolRequest{
		RunId: runID, ApprovalId: appr3, ToolName: ToolFetch, Args: st3,
	}); err != nil {
		t.Fatalf("CallWebTool disabled policy: %v", err)
	}
	var count int
	if err := h.db.QueryRowContext(h.ctx, `SELECT COUNT(*) FROM tool_evidence WHERE run_id = ?`, runID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("tool_evidence count after disabling allowlist = %d, want 2", count)
	}
}
