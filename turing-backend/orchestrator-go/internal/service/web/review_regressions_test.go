package web

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestWebFetchIDNUnicodeHostsCannotBypassDenylist(t *testing.T) {
	h := newWebHarness(t)
	h.seedTools("safe", "safe")

	srv := New(h.repo, Options{
		Enabled:       true,
		DeniedDomains: []string{"evil.com", "xn--bcher-kva.example"},
	})
	dialed := 0
	srv.SetHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path == "/redirect-fullwidth" {
			return &http.Response{
				StatusCode: http.StatusFound,
				Header:     http.Header{"Location": []string{"https://\uff45\uff56\uff49\uff4c.com/secret"}},
				Body:       io.NopCloser(strings.NewReader("")),
				Request:    req,
			}, nil
		}
		if req.URL.Path == "/redirect-ideographic-dot" {
			return &http.Response{
				StatusCode: http.StatusFound,
				Header:     http.Header{"Location": []string{"https://evil\u3002com/secret"}},
				Body:       io.NopCloser(strings.NewReader("")),
				Request:    req,
			}, nil
		}
		dialed++
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"text/plain"}},
			Body:       io.NopCloser(strings.NewReader("ok")),
			Request:    req,
		}, nil
	})})

	dests, err := srv.WebDestinationsForTools(h.ctx, []string{"web/web.fetch"})
	if err != nil {
		t.Fatal(err)
	}
	runID := h.runningRunWithWebDecision([]string{"web/web.fetch"}, dests)

	for _, bad := range []string{
		"https://\uff45\uff56\uff49\uff4c.com/page",       // fullwidth "evil.com"
		"https://evil\u3002com/page",                      // U+3002 ideographic full stop
		"https://b\u00fccher.example/page",                // Unicode spelling of xn--bcher-kva.example
		"https://public.example/redirect-fullwidth",       // redirect to fullwidth denied host
		"https://public.example/redirect-ideographic-dot", // redirect to U+3002 denied host
	} {
		_, err := srv.CallWebTool(h.ctx, callReq(t, runID, "", ToolFetch, map[string]any{"url": bad}))
		if status.Code(err) != codes.PermissionDenied {
			t.Errorf("IDN bypass attempt %q: err = %v (code %v), want PermissionDenied", bad, err, status.Code(err))
		}
	}
	if dialed != 0 {
		t.Fatalf("denied IDN hosts reached transport %d times, want 0", dialed)
	}
}

func TestWebFetchHTMLNestedBlockquoteAmplificationNoembedNoframesAndElements(t *testing.T) {
	// 250 nested blockquotes around a <pre> of 10,000 newlines must stay bounded and fast.
	var bomb strings.Builder
	bomb.WriteString("<html><body>")
	for range 250 {
		bomb.WriteString("<blockquote>")
	}
	bomb.WriteString("<pre>")
	bomb.WriteString(strings.Repeat("x\n", 10000))
	bomb.WriteString("</pre>")
	for range 250 {
		bomb.WriteString("</blockquote>")
	}
	bomb.WriteString("</body></html>")

	start := time.Now()
	_, extracted, err := extractHTML(context.Background(), []byte(bomb.String()), nil)
	if err != nil {
		t.Fatalf("extractHTML(bomb): %v", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("extractHTML(bomb) took %v, want fast bounded extraction", elapsed)
	}
	if len(extracted) > maxExtractedHTMLBytes {
		t.Fatalf("extracted len = %d, exceeds bound %d", len(extracted), maxExtractedHTMLBytes)
	}

	// <noembed>, <noframes>, <pre>, <code>, <table>, and >300-deep nesting.
	rich := `<html><body>
		<noembed><script>pwn()</script><!-- secret --></noembed>
		<noframes><script>pwn2()</script>hidden frame text</noframes>
		<blockquote><p>Quoted line</p></blockquote>
		<p>Inline <code>fmt.Println()</code></p>
		<pre><code>func main() {}</code></pre>
		<table><tr><th>ColA</th><td>ValB</td></tr></table>
		` + strings.Repeat("<div>", 300) + "deep" + strings.Repeat("</div>", 300) + `
	</body></html>`
	_, out, err := extractHTML(context.Background(), []byte(rich), nil)
	if err != nil {
		t.Fatalf("extractHTML(rich): %v", err)
	}
	for _, forbidden := range []string{"pwn()", "pwn2()", "secret", "hidden frame text"} {
		if strings.Contains(out, forbidden) {
			t.Errorf("rich HTML leaked forbidden %q:\n%s", forbidden, out)
		}
	}
	for _, wanted := range []string{"> Quoted line", "`fmt.Println()`", "```", "func main() {}", "ColA", "ValB"} {
		if !strings.Contains(out, wanted) {
			t.Errorf("rich HTML missing %q:\n%s", wanted, out)
		}
	}
}

func TestWebFetchDecodesNonUTF8CharsetsAndRejectsUnknownCharsets(t *testing.T) {
	h := newWebHarness(t)
	h.seedTools("safe", "safe")

	// Shift_JIS bytes for "日本語" = 0x93 0xFA 0x96 0x7B 0x8C 0xEA
	shiftJISWord := []byte{0x93, 0xfa, 0x96, 0x7b, 0x8c, 0xea}
	shiftJISMetaHTML := append([]byte(`<html><head><meta charset="shift_jis"><title>`), shiftJISWord...)
	shiftJISMetaHTML = append(shiftJISMetaHTML, []byte(`</title></head><body><p>`)...)
	shiftJISMetaHTML = append(shiftJISMetaHTML, shiftJISWord...)
	shiftJISMetaHTML = append(shiftJISMetaHTML, []byte(`</p></body></html>`)...)

	srv := New(h.repo, Options{Enabled: true})
	srv.SetHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		resp := &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Request: req}
		switch req.URL.Path {
		case "/latin1":
			resp.Header.Set("Content-Type", "text/plain; charset=iso-8859-1")
			resp.Body = io.NopCloser(strings.NewReader("Caf\xe9 na\xefve"))
		case "/sjis-header":
			resp.Header.Set("Content-Type", "text/plain; charset=shift_jis")
			resp.Body = io.NopCloser(strings.NewReader(string(shiftJISWord)))
		case "/sjis-meta":
			resp.Header.Set("Content-Type", "text/html")
			resp.Body = io.NopCloser(strings.NewReader(string(shiftJISMetaHTML)))
		case "/unknown-charset":
			resp.Header.Set("Content-Type", "text/html; charset=bogus-encoding-999")
			resp.Body = io.NopCloser(strings.NewReader("<html><body>hi</body></html>"))
		}
		return resp, nil
	})})

	dests, err := srv.WebDestinationsForTools(h.ctx, []string{"web/web.fetch"})
	if err != nil {
		t.Fatal(err)
	}
	runID := h.runningRunWithWebDecision([]string{"web/web.fetch"}, dests)

	res, err := srv.CallWebTool(h.ctx, callReq(t, runID, "", ToolFetch, map[string]any{"url": "https://public.example/latin1"}))
	if err != nil || !strings.Contains(res.GetResult().AsMap()["content"].(string), "Café naïve") {
		t.Fatalf("iso-8859-1 decode = %+v, %v; want Café naïve", res, err)
	}
	for _, path := range []string{"/sjis-header", "/sjis-meta"} {
		res, err := srv.CallWebTool(h.ctx, callReq(t, runID, "", ToolFetch, map[string]any{"url": "https://public.example" + path}))
		if err != nil || !strings.Contains(res.GetResult().AsMap()["content"].(string), "日本語") {
			t.Fatalf("shift_jis (%s) decode = %+v, %v; want 日本語", path, res, err)
		}
	}
	if _, err := srv.CallWebTool(h.ctx, callReq(t, runID, "", ToolFetch, map[string]any{"url": "https://public.example/unknown-charset"})); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("unknown charset err = %v, want PermissionDenied", err)
	}
}

type revokingApprovalStub struct {
	inner   ApprovalEnforcer
	onAfter func()
}

func (r *revokingApprovalStub) ConsumeApprovalForThirdParty(ctx context.Context, approvalID, runID, serverName, serverID, toolName string, args map[string]any) error {
	if err := r.inner.ConsumeApprovalForThirdParty(ctx, approvalID, runID, serverName, serverID, toolName, args); err != nil {
		return err
	}
	if r.onAfter != nil {
		r.onAfter()
	}
	return nil
}

func TestApprovalNotSpentOnInvalidArgsArgumentBindingAndRevocationBeforeDispatch(t *testing.T) {
	h := newWebHarness(t)
	h.seedTools("approval_required", "approval_required")

	httpCalls := 0
	srv := New(h.repo, Options{
		Enabled:       true,
		DeniedDomains: []string{"denied.example"},
	})
	srv.SetApprovalEnforcer(h.approvals)
	srv.SetHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		httpCalls++
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"text/plain"}},
			Body:       io.NopCloser(strings.NewReader("ok")),
			Request:    req,
		}, nil
	})})

	dests, err := srv.WebDestinationsForTools(h.ctx, []string{"web/web.fetch"})
	if err != nil {
		t.Fatal(err)
	}
	runID := h.runningRunWithWebDecision([]string{"web/web.fetch"}, dests)

	// 1. Invalid / denied argument fails BEFORE consuming the approval.
	deniedArgs := map[string]any{"url": "https://denied.example/secret"}
	deniedApproval := h.approveCall(runID, ToolFetch, deniedArgs)
	if _, err := srv.CallWebTool(h.ctx, callReq(t, runID, deniedApproval, ToolFetch, deniedArgs)); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("denied domain err = %v, want PermissionDenied", err)
	}
	stored, err := h.repo.GetApproval(h.ctx, deniedApproval)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != "approved" {
		t.Fatalf("approval status after invalid-arg refusal = %q, want unconsumed 'approved'", stored.Status)
	}

	// 2. Approval minted for URL A cannot be reused for URL B.
	argsA := map[string]any{"url": "https://public.example/a"}
	argsB := map[string]any{"url": "https://public.example/b"}
	approvalA := h.approveCall(runID, ToolFetch, argsA)
	if _, err := srv.CallWebTool(h.ctx, callReq(t, runID, approvalA, ToolFetch, argsB)); status.Code(err) == codes.OK {
		t.Fatal("approval for URL A was accepted for URL B")
	}

	// 3. Revocation occurring AFTER approval consumption is caught by beforeDispatch before HTTP I/O.
	srv.SetApprovalEnforcer(&revokingApprovalStub{
		inner: h.approvals,
		onAfter: func() {
			_, _ = h.db.ExecContext(h.ctx, `UPDATE agent_runs SET execution_active = 0 WHERE id = ?`, runID)
		},
	})
	if _, err := srv.CallWebTool(h.ctx, callReq(t, runID, approvalA, ToolFetch, argsA)); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("post-approval revocation err = %v, want FailedPrecondition", err)
	}
	if httpCalls != 0 {
		t.Fatalf("revoked call still performed %d HTTP calls, want 0", httpCalls)
	}
}

func TestDNSRebindingAndAllowlistRedirectEscapeAndFetchErrors(t *testing.T) {
	h := newWebHarness(t)
	h.seedTools("safe", "safe")

	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = io.WriteString(w, "public")
	})
	mux.HandleFunc("/escape-allowlist", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://other.example.net/ok", http.StatusFound)
	})
	mux.HandleFunc("/missing-ct", func(w http.ResponseWriter, _ *http.Request) {
		w.Header()["Content-Type"] = nil
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/status-500", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	slowRelease := make(chan struct{})
	mux.HandleFunc("/slow", func(w http.ResponseWriter, _ *http.Request) {
		// Wait only on slowRelease (not r.Context().Done()): on TLS close_notify
		// Go's http.Server cancels r.Context() and returning early can race an
		// implicit empty 200 OK back into the client before the socket closes.
		<-slowRelease
	})
	tlsSrv := httptest.NewTLSServer(mux)
	defer tlsSrv.Close()
	// Close slowRelease before tlsSrv.Close() (LIFO) so shutdown is immediate.
	defer close(slowRelease)

	srv := New(h.repo, Options{
		Enabled:        true,
		AllowedDomains: []string{"rebind.example", "allowed.example"},
		Timeout:        10 * time.Second,
	})
	var rebindCalls atomic.Int32
	srv.lookupIP = func(_ context.Context, host string) ([]net.IPAddr, error) {
		if strings.EqualFold(host, "rebind.example") {
			if rebindCalls.Add(1) == 1 {
				return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}}, nil
			}
			// Second lookup rebinds to RFC1918 private address.
			return []net.IPAddr{{IP: net.ParseIP("10.0.0.2")}}, nil
		}
		return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}}, nil
	}
	srv.dialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, network, tlsSrv.Listener.Addr().String())
	}
	cfg := tlsSrv.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	cfg.InsecureSkipVerify = true
	srv.tlsConfig = cfg

	dests, err := srv.WebDestinationsForTools(h.ctx, []string{"web/web.fetch"})
	if err != nil {
		t.Fatal(err)
	}
	runID := h.runningRunWithWebDecision([]string{"web/web.fetch"}, dests)

	// 1. DNS rebinding: first resolution (public) succeeds, second (rebound private) is blocked.
	if _, err := srv.CallWebTool(h.ctx, callReq(t, runID, "", ToolFetch, map[string]any{"url": "https://rebind.example/ok"})); err != nil {
		t.Fatalf("first public resolution failed: %v", err)
	}
	if _, err := srv.CallWebTool(h.ctx, callReq(t, runID, "", ToolFetch, map[string]any{"url": "https://rebind.example/ok"})); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("rebound private resolution err = %v, want PermissionDenied", err)
	}

	// 2. Redirect leaving the allowlist is blocked.
	if _, err := srv.CallWebTool(h.ctx, callReq(t, runID, "", ToolFetch, map[string]any{"url": "https://allowed.example/escape-allowlist"})); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("allowlist redirect escape err = %v, want PermissionDenied", err)
	}

	// 3. Missing Content-Type, non-2xx, and timeout all fail cleanly.
	if _, err := srv.CallWebTool(h.ctx, callReq(t, runID, "", ToolFetch, map[string]any{"url": "https://allowed.example/missing-ct"})); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("missing Content-Type err = %v, want PermissionDenied", err)
	}
	if _, err := srv.CallWebTool(h.ctx, callReq(t, runID, "", ToolFetch, map[string]any{"url": "https://allowed.example/status-500"})); status.Code(err) != codes.Unavailable || !strings.Contains(err.Error(), "HTTP status 500") {
		t.Fatalf("HTTP 500 err = %v, want Unavailable mentioning HTTP status 500", err)
	}
	// Tighten the client timeout only for /slow so earlier calls never time out
	// under -race CPU load, and prove the configured timeout (not DefaultTimeout)
	// governs the failure.
	srv.timeout = 150 * time.Millisecond
	started := time.Now()
	_, slowErr := srv.CallWebTool(h.ctx, callReq(t, runID, "", ToolFetch, map[string]any{"url": "https://allowed.example/slow"}))
	elapsed := time.Since(started)
	if status.Code(slowErr) != codes.Unavailable {
		t.Fatalf("timeout err = %v, want Unavailable", slowErr)
	}
	lowerErr := strings.ToLower(slowErr.Error())
	if !strings.Contains(lowerErr, "timeout") && !strings.Contains(lowerErr, "deadline") {
		t.Fatalf("timeout err = %v, want Unavailable mentioning timeout/deadline", slowErr)
	}
	if elapsed >= 5*time.Second {
		t.Fatalf("/slow took %v, want configured 150ms timeout (well below DefaultTimeout %v)", elapsed, DefaultTimeout)
	}
}

func TestWebSearchValidationEdgeCasesEndpointDriftURLFilteringAndCollisionGate(t *testing.T) {
	h := newWebHarness(t)
	h.seedTools("safe", "safe")

	// Secret matching a common JSON key/value ("results") must NOT break JSON decoding.
	prov, err := NewSearchProvider(ProviderGeneric, "https://search.example/v1", "results")
	if err != nil {
		t.Fatal(err)
	}
	overlongURL := "https://docs.go.dev/" + strings.Repeat("a", maxWebURLBytes)
	srv := New(h.repo, Options{Enabled: true, SearchProvider: prov, MaxResponseBytes: 4096})
	srv.SetHTTPClient(&http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		q := req.URL.Query().Get("q")
		switch q {
		case "oversize":
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(strings.Repeat("x", 5000))), Request: req}, nil
		case "badjson":
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader("{not-json")), Request: req}, nil
		case "status502":
			return &http.Response{StatusCode: http.StatusBadGateway, Header: http.Header{"Content-Type": []string{"text/plain"}}, Body: io.NopCloser(strings.NewReader("bad gateway")), Request: req}, nil
		default:
			body := `{"results":[` +
				`{"title":"Good results","url":"https://docs.go.dev/valid","snippet":"See results here"},` +
				`{"title":"Too Long URL","url":"` + overlongURL + `","snippet":"Should drop"},` +
				`{"title":"Bad Scheme","url":"javascript:alert(1)","snippet":"Should drop"}` +
				`]}`
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
		}
	})})

	dests, err := srv.WebDestinationsForTools(h.ctx, []string{"web/web.search"})
	if err != nil {
		t.Fatal(err)
	}
	runID := h.runningRunWithWebDecision([]string{"web/web.search"}, dests)

	// Decoded-only redaction preserves valid JSON and drops overlong/non-http URLs without truncating them.
	res, err := srv.CallWebTool(h.ctx, callReq(t, runID, "", ToolSearch, map[string]any{"query": "go"}))
	if err != nil {
		t.Fatalf("search with JSON-key secret failed: %v", err)
	}
	framed := res.GetResult().AsMap()["content"].(string)
	if !strings.Contains(framed, `"result_count":1`) || !strings.Contains(framed, "https://docs.go.dev/valid") ||
		!strings.Contains(framed, "[REDACTED]") || strings.Contains(framed, "javascript:") || strings.Contains(framed, "Too Long URL") {
		t.Fatalf("unexpected search projection:\n%s", framed)
	}

	// Argument validation matrix.
	for name, args := range map[string]map[string]any{
		"limit zero":     {"query": "go", "limit": float64(0)},
		"limit negative": {"query": "go", "limit": float64(-1)},
		"limit over max": {"query": "go", "limit": float64(MaxSearchLimit + 1)},
		"limit fraction": {"query": "go", "limit": 2.5},
		"query over max": {"query": strings.Repeat("a", MaxSearchQueryBytes+1)},
		"query newline":  {"query": "go\nlang"},
		"unknown arg":    {"query": "go", "extra": "bad"},
	} {
		if _, err := srv.CallWebTool(h.ctx, callReq(t, runID, "", ToolSearch, args)); status.Code(err) != codes.InvalidArgument {
			t.Errorf("%s: err = %v, want InvalidArgument", name, err)
		}
	}

	// Upstream errors: oversize, malformed JSON, non-2xx.
	if _, err := srv.CallWebTool(h.ctx, callReq(t, runID, "", ToolSearch, map[string]any{"query": "oversize"})); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("oversize search err = %v, want PermissionDenied", err)
	}
	if _, err := srv.CallWebTool(h.ctx, callReq(t, runID, "", ToolSearch, map[string]any{"query": "badjson"})); status.Code(err) != codes.Unavailable {
		t.Fatalf("malformed JSON search err = %v, want Unavailable", err)
	}
	if _, err := srv.CallWebTool(h.ctx, callReq(t, runID, "", ToolSearch, map[string]any{"query": "status502"})); status.Code(err) != codes.Unavailable {
		t.Fatalf("502 search err = %v, want Unavailable", err)
	}

	// Search endpoint drift after consent is refused.
	driftedProv, err := NewSearchProvider(ProviderGeneric, "https://other-search.example/v2", "results")
	if err != nil {
		t.Fatal(err)
	}
	srv.SetSearchProvider(driftedProv)
	if _, err := srv.CallWebTool(h.ctx, callReq(t, runID, "", ToolSearch, map[string]any{"query": "go"})); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("drifted search endpoint err = %v, want PermissionDenied", err)
	}
	srv.SetSearchProvider(prov)

	// Pre-upgrade user MCP server named "web" triggers WebNameCollision and withholds built-in web tools.
	if _, err := h.db.ExecContext(h.ctx, `
		INSERT INTO mcp_servers (id, name, transport, url, tier, enabled, created_at)
		VALUES ('mcp_legacy_web', 'web', 'http', 'http://legacy-web:9000/mcp', 'local_container', 1, '2026-12-31T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	listed, err := srv.ListWebTools(h.ctx, &turingv1.ListWebToolsRequest{})
	if err != nil || len(listed.GetTools()) != 0 {
		t.Fatalf("under web collision, ListWebTools = %+v, %v; want empty", listed, err)
	}
	if colDests, err := srv.WebDestinationsForTools(h.ctx, []string{"web/web.search", "web/web.fetch"}); err != nil || len(colDests) != 0 {
		t.Fatalf("under web collision, WebDestinationsForTools = %+v, %v; want empty", colDests, err)
	}
	if _, err := srv.CallWebTool(h.ctx, callReq(t, runID, "", ToolSearch, map[string]any{"query": "go"})); status.Code(err) != codes.FailedPrecondition || !strings.Contains(err.Error(), "named `web`") {
		t.Fatalf("under web collision, CallWebTool err = %v, want FailedPrecondition naming collision", err)
	}
	// UpsertTools must NOT capture the user server's row by setting mcp_server_id = NULL.
	if _, err := h.db.ExecContext(h.ctx, `DELETE FROM tools WHERE server_name = 'web'`); err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.ExecContext(h.ctx, `
		INSERT INTO tools (id, server_name, tool_name, policy, schema_json, enabled, discovered_at, mcp_server_id, present)
		VALUES ('tool_legacy_web', 'web', 'web.fetch', 'safe', '{}', 1, '2026-12-31T00:00:00Z', 'mcp_legacy_web', 1)
	`); err != nil {
		t.Fatal(err)
	}
	if err := h.repo.UpsertTools(h.ctx, []repository.DiscoveredTool{
		{ServerName: "web", ToolName: "web.fetch", SchemaJSON: `{}`, Policy: "approval_required"},
	}); err != nil {
		t.Fatal(err)
	}
	var boundServerID string
	if err := h.db.QueryRowContext(h.ctx, `SELECT COALESCE(mcp_server_id, '') FROM tools WHERE server_name = 'web' AND tool_name = 'web.fetch'`).Scan(&boundServerID); err != nil {
		t.Fatal(err)
	}
	if boundServerID != "mcp_legacy_web" {
		t.Fatalf("UpsertTools overwrote pre-upgrade web server row mcp_server_id = %q, want mcp_legacy_web", boundServerID)
	}
}
