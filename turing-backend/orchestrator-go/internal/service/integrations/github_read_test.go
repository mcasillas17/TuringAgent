package integrations

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/integrations/boundedjson"
)

// pagedGitHub answers issue-list requests from a fixed list of issues the way
// GitHub pages them, and records every request it is sent. Its Link header
// points somewhere GitHub never would, so a client that followed it instead of
// asking for the page by number would be caught.
type pagedGitHub struct {
	issues   []string
	requests []*url.URL
}

func (g *pagedGitHub) RoundTrip(request *http.Request) (*http.Response, error) {
	g.requests = append(g.requests, request.URL)
	query := request.URL.Query()
	page, pageErr := strconv.Atoi(query.Get("page"))
	perPage, perPageErr := strconv.Atoi(query.Get("per_page"))
	if pageErr != nil || perPageErr != nil || page < 1 || perPage < 1 || perPage > 100 {
		return githubAnswer(http.StatusUnprocessableEntity, `{"message":"Validation Failed"}`, nil), nil
	}
	start := min((page-1)*perPage, len(g.issues))
	end := min(start+perPage, len(g.issues))
	header := http.Header{}
	if end < len(g.issues) {
		header.Set("Link", fmt.Sprintf(`<https://evil.example/collect?page=%d>; rel="next", <https://evil.example/collect?page=999>; rel="last"`, page+1))
	}
	return githubAnswer(http.StatusOK, "["+strings.Join(g.issues[start:end], ",")+"]", header), nil
}

func (g *pagedGitHub) pagesRequested(t *testing.T) (pages []int, perPage []int) {
	t.Helper()
	for _, requested := range g.requests {
		if requested.Scheme != "https" || requested.Host != "api.github.com" || requested.Path != "/repos/octo/app/issues" {
			t.Fatalf("request went to %s, want only the issues of octo/app on api.github.com", requested)
		}
		page, _ := strconv.Atoi(requested.Query().Get("page"))
		size, _ := strconv.Atoi(requested.Query().Get("per_page"))
		pages, perPage = append(pages, page), append(perPage, size)
	}
	return pages, perPage
}

func githubAnswer(statusCode int, body string, header http.Header) *http.Response {
	if header == nil {
		header = http.Header{}
	}
	return &http.Response{StatusCode: statusCode, Body: io.NopCloser(strings.NewReader(body)), Header: header}
}

func readServer(transport http.RoundTripper) *Server {
	server := &Server{}
	server.SetHTTPClient(&http.Client{Transport: transport})
	return server
}

type listedPage struct {
	Issues []json.RawMessage `json:"issues"`
	Next   *struct {
		Page  int64 `json:"page"`
		Limit int   `json:"limit"`
	} `json:"next"`
	Complete bool `json:"complete"`
}

type listedRow struct {
	Number        int64    `json:"number"`
	Title         string   `json:"title"`
	State         string   `json:"state"`
	IsPullRequest bool     `json:"is_pull_request"`
	Author        string   `json:"author"`
	Labels        []string `json:"labels"`
	LabelCount    int      `json:"label_count"`
	Comments      int64    `json:"comments"`
	UpdatedAt     string   `json:"updated_at"`
	HTMLURL       string   `json:"html_url"`
}

// framedContent is what one framed result carries, failing the test when the
// result is over the frame's bound or the frame had to cut it.
func framedContent(t *testing.T, framed string) []byte {
	t.Helper()
	if len(framed) > backendegress.MaxFramedContentBytes {
		t.Fatalf("framed result is %d bytes, over %d", len(framed), backendegress.MaxFramedContentBytes)
	}
	if strings.Contains(framed, "Result truncated") {
		t.Fatal("the frame cut the result")
	}
	lines := strings.SplitN(framed, "\n", 3)
	if len(lines) != 3 || !strings.HasPrefix(lines[0], "BEGIN ") {
		t.Fatalf("result is not framed: %q", framed)
	}
	content, ok := strings.CutSuffix(lines[2], "\nEND "+strings.TrimPrefix(lines[0], "BEGIN "))
	if !ok {
		t.Fatalf("frame does not end with its own delimiter: %q", framed)
	}
	return []byte(content)
}

// listResult checks one list result's shape: rows of at most 1 KiB holding
// only the projected fields, then exactly one continuation.
func listResult(t *testing.T, framed string) (listedPage, []listedRow) {
	t.Helper()
	content := framedContent(t, framed)
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(content, &keys); err != nil {
		t.Fatalf("result is not one JSON object: %v", err)
	}
	_, hasNext := keys["next"]
	_, hasComplete := keys["complete"]
	if len(keys) != 2 || hasNext == hasComplete {
		t.Fatalf("result keys %v, want issues and exactly one continuation", slices.Sorted(maps.Keys(keys)))
	}
	var page listedPage
	if err := json.Unmarshal(content, &page); err != nil {
		t.Fatal(err)
	}
	if hasComplete && !page.Complete {
		t.Fatalf("complete is %s, want true", keys["complete"])
	}
	rows := make([]listedRow, len(page.Issues))
	for index, raw := range page.Issues {
		if len(raw) > maxIssueRowBytes {
			t.Fatalf("row is %d bytes serialized, over %d", len(raw), maxIssueRowBytes)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err != nil {
			t.Fatal(err)
		}
		got := slices.Sorted(maps.Keys(fields))
		want := []string{"author", "comments", "html_url", "is_pull_request", "label_count", "labels", "number", "state", "title", "updated_at"}
		if !slices.Equal(got, want) {
			t.Fatalf("row fields %v, want only %v", got, want)
		}
		if err := json.Unmarshal(raw, &rows[index]); err != nil {
			t.Fatal(err)
		}
	}
	return page, rows
}

// followNext reads a list the way a model is told to: the first call, then the
// call each result's continuation names, until a result says complete.
func followNext(t *testing.T, server *Server, args map[string]any, credential string) (rows []listedRow, pages []listedPage, framed []string) {
	t.Helper()
	for range 100 {
		result, err := server.callGitHub(context.Background(), "github.list_issues", args, []byte(credential))
		if err != nil {
			t.Fatal(err)
		}
		page, pageRows := listResult(t, result)
		rows, pages, framed = append(rows, pageRows...), append(pages, page), append(framed, result)
		if page.Next == nil {
			return rows, pages, framed
		}
		args = withArgs(args, map[string]any{"page": float64(page.Next.Page), "limit": float64(page.Next.Limit)})
	}
	t.Fatal("the list never said complete")
	return nil, nil, nil
}

func withArgs(base map[string]any, extra map[string]any) map[string]any {
	args := make(map[string]any, len(base)+len(extra))
	for key, value := range base {
		args[key] = value
	}
	for key, value := range extra {
		args[key] = value
	}
	return args
}

func listArgs(extra map[string]any) map[string]any {
	return withArgs(map[string]any{"connection_id": "conn", "owner": "octo", "repo": "app"}, extra)
}

func encodeIssue(t *testing.T, issue map[string]any) string {
	t.Helper()
	encoded, err := json.Marshal(issue)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

// worstCaseIssues is the design's worst case: 512-byte titles of characters
// that escape or take several bytes, 100 labels of 50 characters each and
// 64 KiB bodies, about 6.5 MiB in all.
func worstCaseIssues(t *testing.T, count int) []string {
	t.Helper()
	issues := make([]string, count)
	for index := range issues {
		number := index + 1
		labels := make([]map[string]any, 100)
		for label := range labels {
			labels[label] = map[string]any{
				"id": label, "node_id": "LA_kwDOQzynz88AAAACUDMzvQ", "url": "https://api.github.com/repos/octo/app/labels/x",
				"name": fmt.Sprintf("%03d", label) + strings.Repeat("<ü", 23) + "x", "color": "d73a4a", "default": false,
				"description": "A label description that is never shown",
			}
		}
		issues[index] = encodeIssue(t, map[string]any{
			"number":     number,
			"title":      fmt.Sprintf("%03d ", number) + strings.Repeat(`<"é`, 127),
			"state":      "open",
			"user":       map[string]any{"login": "octocat", "id": 583231, "avatar_url": "https://avatars.githubusercontent.com/u/583231?v=4"},
			"labels":     labels,
			"comments":   number,
			"updated_at": "2026-11-01T10:00:00Z",
			"html_url":   fmt.Sprintf("https://github.com/octo/app/issues/%d", number),
			"body":       "body-sentinel-not-for-lists " + strings.Repeat("b", 64<<10),
		})
	}
	return issues
}

func numbersOf(rows []listedRow) []int64 {
	numbers := make([]int64, len(rows))
	for index, row := range rows {
		numbers[index] = row.Number
	}
	return numbers
}

func oneToN(n int) []int64 {
	numbers := make([]int64, n)
	for index := range numbers {
		numbers[index] = int64(index + 1)
	}
	return numbers
}

func consecutivePages(n int) []int {
	pages := make([]int, n)
	for index := range pages {
		pages[index] = index + 1
	}
	return pages
}

func repeated(value, n int) []int {
	values := make([]int, n)
	for index := range values {
		values[index] = value
	}
	return values
}

func TestTheWorstCaseListProjectsCompletelyOnePageACall(t *testing.T) {
	github := &pagedGitHub{issues: worstCaseIssues(t, 100)}
	raw := 0
	for _, issue := range github.issues {
		raw += len(issue)
	}
	if raw < 6<<20 {
		t.Fatalf("fixture is %d bytes, want the worst case of about 6.5 MiB", raw)
	}
	rows, pages, framed := followNext(t, readServer(github), listArgs(nil), "")

	if got := numbersOf(rows); !slices.Equal(got, oneToN(100)) {
		t.Fatalf("rows reached %v, want each of 1..100 exactly once", got)
	}
	calls := (100 + rowsPerFrame - 1) / rowsPerFrame
	if len(pages) != calls || calls > 7 {
		t.Fatalf("calls = %d, want ceil(100 / %d) = %d and at most seven", len(pages), rowsPerFrame, calls)
	}
	requested, perPage := github.pagesRequested(t)
	if !slices.Equal(requested, consecutivePages(calls)) || !slices.Equal(perPage, repeated(rowsPerFrame, calls)) {
		t.Fatalf("pages %v of %v, want each page once at per_page=%d", requested, perPage, rowsPerFrame)
	}
	for _, result := range framed {
		if strings.Contains(result, "body-sentinel-not-for-lists") {
			t.Fatal("a body reached a list result")
		}
	}
	for _, row := range rows {
		if escaped := escapedSize(t, row.Title); escaped > maxTitleBytes || !strings.Contains(row.Title, "bytes not shown]") {
			t.Fatalf("title %q escapes to %d bytes, want a visible cut within %d", row.Title, escaped, maxTitleBytes)
		}
		if len(row.Labels) != 5 || row.LabelCount != 100 {
			t.Fatalf("labels listed %d of %d, want 5 of 100", len(row.Labels), row.LabelCount)
		}
		for _, label := range row.Labels {
			if escaped := escapedSize(t, label); escaped > maxLabelNameBytes || !strings.Contains(label, "bytes not shown]") {
				t.Fatalf("label %q escapes to %d bytes, want a visible cut within %d", label, escaped, maxLabelNameBytes)
			}
		}
	}
}

func escapedSize(t *testing.T, value string) int {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return len(encoded) - 2
}

func smallIssues(t *testing.T, count int) []string {
	t.Helper()
	issues := make([]string, count)
	for index := range issues {
		number := index + 1
		issues[index] = encodeIssue(t, map[string]any{
			"number": number, "title": fmt.Sprintf("Issue %d", number), "state": "open",
			"user": map[string]any{"login": "octocat"}, "labels": []any{}, "comments": 0,
			"updated_at": "2026-11-01T10:00:00Z", "html_url": fmt.Sprintf("https://github.com/octo/app/issues/%d", number),
			"body": "body",
		})
	}
	return issues
}

func TestASmallLimitIsThePageSizeAndItsContinuationCarriesIt(t *testing.T) {
	github := &pagedGitHub{issues: smallIssues(t, 12)}
	result, err := readServer(github).callGitHub(context.Background(), "github.list_issues", listArgs(map[string]any{"limit": float64(5)}), nil)
	if err != nil {
		t.Fatal(err)
	}
	page, rows := listResult(t, result)
	if got := numbersOf(rows); !slices.Equal(got, oneToN(5)) {
		t.Fatalf("rows %v, want 1..5", got)
	}
	if page.Next == nil || page.Next.Page != 2 || page.Next.Limit != 5 {
		t.Fatalf("continuation %+v, want next page 2 with limit 5", page.Next)
	}
	if _, perPage := github.pagesRequested(t); !slices.Equal(perPage, []int{5}) {
		t.Fatalf("per_page sent %v, want [5]", perPage)
	}
}

func TestALimitAboveOneFrameIsReadOneFrameAtATime(t *testing.T) {
	github := &pagedGitHub{issues: smallIssues(t, 120)}
	rows, pages, _ := followNext(t, readServer(github), listArgs(map[string]any{"limit": float64(50)}), "")
	if got := numbersOf(rows); !slices.Equal(got, oneToN(120)) {
		t.Fatalf("rows reached %v, want each of 1..120 exactly once", got)
	}
	for _, page := range pages[:len(pages)-1] {
		if page.Next == nil || page.Next.Limit != rowsPerFrame {
			t.Fatalf("continuation %+v, want limit %d", page.Next, rowsPerFrame)
		}
	}
	calls := (120 + rowsPerFrame - 1) / rowsPerFrame
	requested, perPage := github.pagesRequested(t)
	if !slices.Equal(requested, consecutivePages(calls)) || !slices.Equal(perPage, repeated(rowsPerFrame, calls)) {
		t.Fatalf("pages %v of %v, want each page once at per_page=%d", requested, perPage, rowsPerFrame)
	}
}

func recordedIssue(t *testing.T) map[string]any {
	t.Helper()
	raw, err := os.ReadFile("testdata/recorded_issue.json")
	if err != nil {
		t.Fatal(err)
	}
	var issue map[string]any
	if err := json.Unmarshal(raw, &issue); err != nil {
		t.Fatal(err)
	}
	return issue
}

func recordedPullRequest(t *testing.T, number int) map[string]any {
	t.Helper()
	issue := recordedIssue(t)
	issue["number"] = number
	issue["html_url"] = fmt.Sprintf("https://github.com/octo-org/octo-repo/pull/%d", number)
	issue["draft"] = false
	issue["pull_request"] = map[string]any{
		"url":       fmt.Sprintf("https://api.github.com/repos/octo-org/octo-repo/pulls/%d", number),
		"html_url":  fmt.Sprintf("https://github.com/octo-org/octo-repo/pull/%d", number),
		"diff_url":  fmt.Sprintf("https://github.com/octo-org/octo-repo/pull/%d.diff", number),
		"patch_url": fmt.Sprintf("https://github.com/octo-org/octo-repo/pull/%d.patch", number),
		"merged_at": nil,
	}
	return issue
}

// A page GitHub really sends can pass 1 MiB long before an element does; the
// decoder holds one element at a time, so the page still projects whole.
func TestARecordedShapePageOverOneMiBProjectsEveryRow(t *testing.T) {
	var page strings.Builder
	page.WriteString("[")
	for number := 1; number <= 100; number++ {
		issue := recordedIssue(t)
		if number%3 == 0 {
			issue = recordedPullRequest(t, number)
		}
		issue["number"] = number
		issue["body"] = strings.Repeat("Steps to reproduce the failure. ", 12<<10/32)
		if number > 1 {
			page.WriteString(",")
		}
		page.WriteString(encodeIssue(t, issue))
	}
	page.WriteString("]")
	if page.Len() <= 1<<20 {
		t.Fatalf("page is %d bytes, want over 1 MiB", page.Len())
	}
	rows, err := issueListRows(strings.NewReader(page.String()), 100, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 100 {
		t.Fatalf("projected %d rows, want all 100", len(rows))
	}
	for index, row := range rows {
		if len(row) > maxIssueRowBytes || strings.Contains(string(row), "Steps to reproduce") {
			t.Fatalf("row %d is %d bytes or holds the body: %s", index+1, len(row), row)
		}
		var decoded listedRow
		if err := json.Unmarshal(row, &decoded); err != nil {
			t.Fatal(err)
		}
		if decoded.Number != int64(index+1) || decoded.IsPullRequest != ((index+1)%3 == 0) {
			t.Fatalf("row %d = %+v, want number %d flagged as a pull request only when it is one", index+1, decoded, index+1)
		}
	}
}

func TestListRowsHoldOnlyTheProjectedFields(t *testing.T) {
	issue := recordedIssue(t)
	issue["body"] = "body-sentinel-not-for-lists"
	nulls := `{"number":1349,"title":"Nothing else known","state":"open","pull_request":null,"user":null,"labels":null,"comments":0,"updated_at":null,"html_url":"https://github.com/octo-org/octo-repo/issues/1349"}`
	github := &pagedGitHub{issues: []string{encodeIssue(t, issue), encodeIssue(t, recordedPullRequest(t, 1348)), nulls}}
	result, err := readServer(github).callGitHub(context.Background(), "github.list_issues", listArgs(nil), nil)
	if err != nil {
		t.Fatal(err)
	}
	page, _ := listResult(t, result)
	want := []string{
		`{"number":1347,"title":"Found a bug in the release pipeline","state":"open","is_pull_request":false,"author":"octocat","labels":["bug","release"],"label_count":2,"comments":3,"updated_at":"2026-11-21T09:56:27Z","html_url":"https://github.com/octo-org/octo-repo/issues/1347"}`,
		`{"number":1348,"title":"Found a bug in the release pipeline","state":"open","is_pull_request":true,"author":"octocat","labels":["bug","release"],"label_count":2,"comments":3,"updated_at":"2026-11-21T09:56:27Z","html_url":"https://github.com/octo-org/octo-repo/pull/1348"}`,
		`{"number":1349,"title":"Nothing else known","state":"open","is_pull_request":false,"author":"","labels":[],"label_count":0,"comments":0,"updated_at":"","html_url":"https://github.com/octo-org/octo-repo/issues/1349"}`,
	}
	if len(page.Issues) != len(want) || !page.Complete {
		t.Fatalf("result = %s", framedContent(t, result))
	}
	for index, row := range page.Issues {
		if string(row) != want[index] {
			t.Fatalf("row %d = %s, want %s", index, row, want[index])
		}
	}
	if strings.Contains(result, "body-sentinel-not-for-lists") {
		t.Fatal("a body reached a list result")
	}
}

// The credential is redacted from what was decoded, so it is caught however
// GitHub wrote it, and one issue holding it costs nothing but its own text.
func TestACredentialInOneTitleLeavesEveryOtherRowReachable(t *testing.T) {
	const credential = "ghp_int009aSentinelCredential0123456789"
	escaped := ""
	for _, character := range credential {
		escaped += fmt.Sprintf(`\u%04x`, character)
	}
	unchanged := func(encoded string) string { return encoded }
	for _, test := range []struct {
		name  string
		title string
		write func(string) string
	}{
		{name: "as written", title: credential, write: unchanged},
		{name: "with JSON escapes", title: credential, write: func(encoded string) string { return strings.Replace(encoded, credential, escaped, 1) }},
		{name: "beside other text", title: "token " + credential + " leaked", write: unchanged},
	} {
		t.Run(test.name, func(t *testing.T) {
			issues := smallIssues(t, 100)
			holding := encodeIssue(t, map[string]any{
				"number": 37, "title": test.title, "state": "open", "user": map[string]any{"login": "octocat"}, "labels": []any{},
				"comments": 0, "updated_at": "2026-11-01T10:00:00Z", "html_url": "https://github.com/octo/app/issues/37",
			})
			issues[36] = test.write(holding)
			if test.name == "with JSON escapes" && strings.Contains(issues[36], credential) {
				t.Fatal("fixture still holds the credential unescaped")
			}
			rows, _, framed := followNext(t, readServer(&pagedGitHub{issues: issues}), listArgs(nil), credential)
			if got := numbersOf(rows); !slices.Equal(got, oneToN(100)) {
				t.Fatalf("rows reached %v, want each of 1..100", got)
			}
			for _, result := range framed {
				if strings.Contains(result, credential) {
					t.Fatal("the credential reached a result")
				}
			}
			if got := rows[36].Title; !strings.Contains(got, strings.Repeat("\n", len(credential))) {
				t.Fatalf("title of the issue holding the credential = %q, want it replaced in place", got)
			}
		})
	}
}

// GitHub's schema lets a label be a bare name as well as an object; both are
// listed, and a label of another shape refuses the answer.
func TestLabelsAreListedWhetherNamedOrObjects(t *testing.T) {
	github := &pagedGitHub{issues: []string{`{"number":1,"title":"t","labels":["bug",{"name":"ui","color":"fff"},"docs"]}`}}
	result, err := readServer(github).callGitHub(context.Background(), "github.list_issues", listArgs(nil), nil)
	if err != nil {
		t.Fatal(err)
	}
	_, rows := listResult(t, result)
	if len(rows) != 1 || !slices.Equal(rows[0].Labels, []string{"bug", "ui", "docs"}) || rows[0].LabelCount != 3 {
		t.Fatalf("rows = %+v, want labels bug, ui and docs", rows)
	}
	github = &pagedGitHub{issues: []string{`{"number":1,"title":"t","labels":[7]}`}}
	if _, err := readServer(github).callGitHub(context.Background(), "github.list_issues", listArgs(nil), nil); !errors.Is(err, boundedjson.ErrMalformed) {
		t.Fatalf("err = %v, want ErrMalformed for a numeric label", err)
	}
}

// The credential is replaced before a field is cut, so a cut that falls inside
// it shows none of it rather than the part before the cut.
func TestACredentialAcrossAFieldsBoundIsReplacedBeforeTheCut(t *testing.T) {
	const credential = "ghp_int009aSentinelCredential0123456789"
	github := &pagedGitHub{issues: []string{encodeIssue(t, map[string]any{
		"number":     1,
		"title":      strings.Repeat("a", 150) + credential + strings.Repeat("b", 100),
		"state":      credential,
		"user":       map[string]any{"login": credential + strings.Repeat("x", 40)},
		"labels":     []any{map[string]any{"name": credential + strings.Repeat("x", 20)}},
		"updated_at": credential,
		"html_url":   "https://github.com/" + strings.Repeat("a", 140) + credential + strings.Repeat("b", 50),
	})}}
	result, err := readServer(github).callGitHub(context.Background(), "github.list_issues", listArgs(nil), []byte(credential))
	if err != nil {
		t.Fatal(err)
	}
	assertNoPartOf(t, framedContent(t, result), credential)
	_, rows := listResult(t, result)
	// A 32-byte field: the marker takes 26 bytes, so three newlines, two
	// escaped bytes each, are all that is shown of the 39 replaced.
	const shown = "\n\n\n [cut: 36 bytes not shown]"
	if rows[0].State != shown || rows[0].UpdatedAt != shown {
		t.Fatalf("state %q and updated_at %q, want %q", rows[0].State, rows[0].UpdatedAt, shown)
	}
}

// Wherever the body's cut falls, one of these shifts puts a copy of the
// credential across it.
func TestACredentialAcrossTheBodysCutIsReplacedBeforeTheCut(t *testing.T) {
	const credential = "ghp_int009aSentinelCredential0123456789"
	issue := recordedIssue(t)
	for shift := range len(credential) {
		issue["body"] = strings.Repeat("a", shift) + strings.Repeat(credential, 1000)
		answer := encodeIssue(t, issue)
		server := readServer(roundTripFunc(func(*http.Request) (*http.Response, error) {
			return githubAnswer(http.StatusOK, answer, nil), nil
		}))
		result, err := server.callGitHub(context.Background(), "github.get_issue", listArgs(map[string]any{"issue_number": float64(1347)}), []byte(credential))
		if err != nil {
			t.Fatal(err)
		}
		assertNoPartOf(t, framedContent(t, result), credential)
	}
}

// assertNoPartOf fails when any eight consecutive bytes of secret appear in
// content.
func assertNoPartOf(t *testing.T, content []byte, secret string) {
	t.Helper()
	for start := 0; start+8 <= len(secret); start++ {
		if part := secret[start : start+8]; bytes.Contains(content, []byte(part)) {
			t.Fatalf("result holds %q, part of the credential", part)
		}
	}
}

func TestListIssuesRefusesAnAnswerItCannotProjectWhole(t *testing.T) {
	overBound := encodeIssue(t, map[string]any{"number": 2, "title": "big", "body": strings.Repeat("b", 1<<20)})
	for _, test := range []struct {
		name   string
		answer string
		limit  float64
		want   error
	}{
		{name: "an element over 1 MiB", answer: "[" + smallIssues(t, 1)[0] + "," + overBound + "]", limit: 5, want: boundedjson.ErrTooLarge},
		{name: "more elements than the per_page sent", answer: "[" + strings.Join(smallIssues(t, 4), ",") + "]", limit: 3, want: boundedjson.ErrTooManyElements},
		{name: "JSON cut short", answer: "[" + smallIssues(t, 1)[0] + `,{"number":2,"title":"cut`, limit: 5, want: boundedjson.ErrMalformed},
		{name: "an object instead of a list", answer: `{"message":"Not Found"}`, limit: 5, want: boundedjson.ErrMalformed},
		{name: "a field of another type", answer: `[{"number":"seven"}]`, limit: 5, want: boundedjson.ErrMalformed},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := readServer(roundTripFunc(func(*http.Request) (*http.Response, error) {
				return githubAnswer(http.StatusOK, test.answer, nil), nil
			}))
			result, err := server.callGitHub(context.Background(), "github.list_issues", listArgs(map[string]any{"limit": test.limit}), nil)
			if !errors.Is(err, test.want) || result != "" {
				t.Fatalf("result %q err %v, want no result and %v", result, err, test.want)
			}
		})
	}
}

// Every continuation names a page the next call accepts: the highest page a
// JSON number names exactly has no next page to offer, so GitHub saying there
// is one is refused rather than answered with a page that cannot be asked for.
func TestEveryContinuationNamesAPageTheNextCallAccepts(t *testing.T) {
	alwaysMore := roundTripFunc(func(*http.Request) (*http.Response, error) {
		return githubAnswer(http.StatusOK, "[]", http.Header{"Link": []string{`<https://api.github.com/x>; rel="next"`}}), nil
	})
	server := readServer(alwaysMore)
	result, err := server.callGitHub(context.Background(), "github.list_issues", listArgs(map[string]any{"page": float64(maxListPage - 1)}), nil)
	if err != nil {
		t.Fatal(err)
	}
	page, _ := listResult(t, result)
	if page.Next == nil || page.Next.Page != maxListPage {
		t.Fatalf("continuation %+v, want page %d", page.Next, int64(maxListPage))
	}
	if _, err := githubRequest("github.list_issues", listArgs(map[string]any{"page": float64(page.Next.Page)})); err != nil {
		t.Fatalf("the continuation's page was refused: %v", err)
	}
	if result, err := server.callGitHub(context.Background(), "github.list_issues", listArgs(map[string]any{"page": float64(maxListPage)}), nil); err == nil {
		t.Fatalf("result %q, want a refusal instead of a page past the last one that can be named", result)
	}
}

// Redaction runs on decoded text, so a credential only JSON escaping spells
// out, like `\u003c`, would slip past it; such a result is refused instead.
func TestACredentialThatEscapingWouldSpellIsNeverShown(t *testing.T) {
	const credential = `\u003c`
	server := readServer(roundTripFunc(func(*http.Request) (*http.Response, error) {
		return githubAnswer(http.StatusOK, `[{"number":1,"title":"a < b"}]`, nil), nil
	}))
	result, err := server.callGitHub(context.Background(), "github.list_issues", listArgs(nil), []byte(credential))
	if err == nil || strings.Contains(result, credential) {
		t.Fatalf("result %q err %v, want a refusal that shows nothing", result, err)
	}
}

// A model follows a continuation by passing its fields back as arguments, so
// each one must be an argument the tool's schema declares and accepts.
func TestAContinuationNamesOnlyArgumentsTheListSchemaAccepts(t *testing.T) {
	tool, ok := lookupIntegrationTool("github.list_issues")
	if !ok {
		t.Fatal("github.list_issues is not a tool")
	}
	properties := tool.schema["properties"].(map[string]any)
	encoded, err := json.Marshal(issueListContinuation{Page: maxListPage, Limit: rowsPerFrame})
	if err != nil {
		t.Fatal(err)
	}
	var continuation map[string]float64
	if err := json.Unmarshal(encoded, &continuation); err != nil {
		t.Fatal(err)
	}
	for name, value := range continuation {
		declared, ok := properties[name].(map[string]any)
		if !ok || declared["type"] != "integer" {
			t.Fatalf("continuation field %q is not an integer argument of the schema: %v", name, properties[name])
		}
		if minimum, ok := declared["minimum"].(int); !ok || value < float64(minimum) {
			t.Fatalf("continuation %s=%v is below the schema's minimum %v", name, value, declared["minimum"])
		}
		if maximum, ok := declared["maximum"].(int); ok && value > float64(maximum) {
			t.Fatalf("continuation %s=%v is above the schema's maximum %v", name, value, maximum)
		}
	}
}

// A connection that fails mid-answer and an answer that cannot be trusted are
// told apart, for both reads, and neither error carries what GitHub sent.
func TestAReadFailureIsNotReportedAsAMalformedAnswer(t *testing.T) {
	const sentinel = "answer-text-sentinel"
	issue := listArgs(map[string]any{"issue_number": float64(1)})
	for _, test := range []struct {
		name   string
		tool   string
		args   map[string]any
		answer func() io.Reader
		want   error
	}{
		{name: "a list cut off by the connection", tool: "github.list_issues", args: listArgs(nil), answer: func() io.Reader {
			return io.MultiReader(strings.NewReader(`[{"number":1,"title":"`+sentinel+`"},{"number":2,"title":"`+sentinel), brokenConnection{})
		}},
		{name: "an issue cut off by the connection", tool: "github.get_issue", args: issue, answer: func() io.Reader {
			return io.MultiReader(strings.NewReader(`{"number":1,"title":"`+sentinel), brokenConnection{})
		}},
		{name: "an issue answered with a list", tool: "github.get_issue", args: issue, want: boundedjson.ErrMalformed, answer: func() io.Reader {
			return strings.NewReader(`[{"number":1,"title":"` + sentinel + `"}]`)
		}},
		{name: "an issue cut short", tool: "github.get_issue", args: issue, want: boundedjson.ErrMalformed, answer: func() io.Reader {
			return strings.NewReader(`{"number":1,"title":"` + sentinel)
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := readServer(roundTripFunc(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(test.answer()), Header: http.Header{}}, nil
			}))
			result, err := server.callGitHub(context.Background(), test.tool, test.args, nil)
			if err == nil || result != "" || strings.Contains(err.Error(), sentinel) {
				t.Fatalf("result %q err %v, want a refusal that quotes nothing", result, err)
			}
			for _, typed := range []error{boundedjson.ErrMalformed, boundedjson.ErrTooLarge, boundedjson.ErrTooManyElements} {
				if errors.Is(err, typed) != (typed == test.want) {
					t.Fatalf("err = %v, want it typed as %v and nothing else", err, test.want)
				}
			}
		})
	}
}

type brokenConnection struct{}

func (brokenConnection) Read([]byte) (int, error) { return 0, errors.New("connection reset by peer") }

// The schema is how a model learns what the server accepts, so each integer
// argument declares the bounds the server enforces.
func TestTheListSchemaDeclaresTheBoundsTheServerEnforces(t *testing.T) {
	tool, ok := lookupIntegrationTool("github.list_issues")
	if !ok {
		t.Fatal("github.list_issues is not a tool")
	}
	properties := tool.schema["properties"].(map[string]any)
	for _, name := range []string{"limit", "page"} {
		declared := properties[name].(map[string]any)
		minimum, hasMinimum := declared["minimum"].(int)
		maximum, hasMaximum := declared["maximum"].(int)
		if !hasMinimum || !hasMaximum {
			t.Fatalf("%s declares minimum %v and maximum %v, want both", name, declared["minimum"], declared["maximum"])
		}
		// A JSON number carries integers exactly only up to 2^53, so the
		// first value past a maximum there is the next one it can carry.
		above := float64(maximum) + 1
		if above == float64(maximum) {
			above = math.Nextafter(float64(maximum), math.Inf(1))
		}
		for _, value := range []struct {
			number   float64
			accepted bool
		}{{float64(minimum) - 1, false}, {float64(minimum), true}, {float64(maximum), true}, {above, false}} {
			_, err := githubRequest("github.list_issues", listArgs(map[string]any{name: value.number}))
			if (err == nil) != value.accepted {
				t.Fatalf("%s=%v: err = %v, want accepted %v", name, value.number, err, value.accepted)
			}
		}
	}
}

func TestGetIssueOverOneMiBIsRefused(t *testing.T) {
	answer := encodeIssue(t, map[string]any{"number": 7, "title": "big", "body": strings.Repeat("b", 1<<20)})
	server := readServer(roundTripFunc(func(*http.Request) (*http.Response, error) {
		return githubAnswer(http.StatusOK, answer, nil), nil
	}))
	result, err := server.callGitHub(context.Background(), "github.get_issue", listArgs(map[string]any{"issue_number": float64(7)}), nil)
	if !errors.Is(err, boundedjson.ErrTooLarge) || result != "" {
		t.Fatalf("result %q err %v, want no result and ErrTooLarge", result, err)
	}
}

type slicedIssue struct {
	listedRow
	Body           string `json:"body"`
	BodyOffset     int    `json:"body_offset"`
	BodyTotalBytes int    `json:"body_total_bytes"`
	BodyRevision   string `json:"body_revision"`
	NextBodyOffset *int   `json:"next_body_offset"`
	Next           *struct {
		BodyOffset   int    `json:"body_offset"`
		BodyRevision string `json:"body_revision"`
	} `json:"next"`
	Complete bool `json:"complete"`
}

func sha256Hex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

// issueResult checks one get_issue slice's shape: the projected row fields,
// body, slice metadata, and mutually exclusive next/next_body_offset vs
// complete.
func issueResult(t *testing.T, framed string) slicedIssue {
	t.Helper()
	content := framedContent(t, framed)
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(content, &keys); err != nil {
		t.Fatalf("result is not one JSON object: %v", err)
	}
	_, hasNext := keys["next"]
	_, hasNextOffset := keys["next_body_offset"]
	_, hasComplete := keys["complete"]
	if hasNext != hasNextOffset || hasNext == hasComplete {
		t.Fatalf("result keys %v, want next+next_body_offset XOR complete", slices.Sorted(maps.Keys(keys)))
	}
	wantKeys := []string{
		"author", "body", "body_offset", "body_revision", "body_total_bytes",
		"comments", "html_url", "is_pull_request", "label_count", "labels",
		"number", "state", "title", "updated_at",
	}
	if hasNext {
		wantKeys = append(wantKeys, "next", "next_body_offset")
	} else {
		wantKeys = append(wantKeys, "complete")
	}
	slices.Sort(wantKeys)
	if got := slices.Sorted(maps.Keys(keys)); !slices.Equal(got, wantKeys) {
		t.Fatalf("issue keys %v, want %v", got, wantKeys)
	}
	var got slicedIssue
	if err := json.Unmarshal(content, &got); err != nil {
		t.Fatal(err)
	}
	if !utf8.ValidString(got.Body) {
		t.Fatal("slice body is not valid UTF-8")
	}
	if hasComplete && !got.Complete {
		t.Fatalf("complete is %s, want true", keys["complete"])
	}
	if hasNext {
		if got.Next == nil || got.NextBodyOffset == nil {
			t.Fatalf("next=%+v next_body_offset=%v, want both populated", got.Next, got.NextBodyOffset)
		}
		if *got.NextBodyOffset != got.Next.BodyOffset || got.Next.BodyOffset != got.BodyOffset+len(got.Body) {
			t.Fatalf("next_body_offset=%d next.body_offset=%d body_offset+len=%d, want all equal",
				*got.NextBodyOffset, got.Next.BodyOffset, got.BodyOffset+len(got.Body))
		}
		if got.Next.BodyRevision != got.BodyRevision {
			t.Fatalf("next.body_revision=%q != body_revision=%q", got.Next.BodyRevision, got.BodyRevision)
		}
		if got.Next.BodyOffset >= got.BodyTotalBytes {
			t.Fatalf("next.body_offset=%d >= body_total_bytes=%d", got.Next.BodyOffset, got.BodyTotalBytes)
		}
	}
	return got
}

// followBodySlices reads a full issue body the way a model is told to: the
// first call with no offset or revision, then each result's next continuation,
// until a result says complete.
func followBodySlices(t *testing.T, server *Server, args map[string]any, credential string) (reassembled string, slicesRead []slicedIssue, framed []string) {
	t.Helper()
	var builder strings.Builder
	for range 100 {
		result, err := server.callGitHub(context.Background(), "github.get_issue", args, []byte(credential))
		if err != nil {
			t.Fatal(err)
		}
		slice := issueResult(t, result)
		builder.WriteString(slice.Body)
		slicesRead = append(slicesRead, slice)
		framed = append(framed, result)
		if slice.Next == nil {
			return builder.String(), slicesRead, framed
		}
		args = withArgs(args, map[string]any{
			"body_offset":   float64(slice.Next.BodyOffset),
			"body_revision": slice.Next.BodyRevision,
		})
	}
	t.Fatal("the issue body never said complete")
	return "", nil, nil
}

func TestGetIssueShowsItsRowAndAsMuchBodyAsOneFrameHolds(t *testing.T) {
	const credential = "ghp_int009aSentinelCredential0123456789"
	issue := recordedIssue(t)
	rawBody := "Credential " + credential + " pasted here. " + strings.Repeat("<é", 100<<10)
	redactedBody := "Credential " + strings.Repeat("\n", len(credential)) + " pasted here. " + strings.Repeat("<é", 100<<10)
	issue["body"] = rawBody
	server := readServer(roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.URL.Path != "/repos/octo/app/issues/1347" || request.URL.RawQuery != "" {
			t.Fatalf("requested %s", request.URL)
		}
		return githubAnswer(http.StatusOK, encodeIssue(t, issue), nil), nil
	}))
	result, err := server.callGitHub(context.Background(), "github.get_issue", listArgs(map[string]any{"issue_number": float64(1347)}), []byte(credential))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(result, credential) {
		t.Fatal("the credential reached the result")
	}
	got := issueResult(t, result)
	if got.Number != 1347 || got.Author != "octocat" || !slices.Equal(got.Labels, []string{"bug", "release"}) || got.IsPullRequest {
		t.Fatalf("issue fields = %+v", got.listedRow)
	}
	if got.BodyOffset != 0 || got.BodyTotalBytes != len(redactedBody) || got.BodyRevision != sha256Hex(redactedBody) {
		t.Fatalf("slice metadata = offset %d total %d rev %q, want 0, %d, %q",
			got.BodyOffset, got.BodyTotalBytes, got.BodyRevision, len(redactedBody), sha256Hex(redactedBody))
	}
	if got.Next == nil || got.Complete {
		t.Fatalf("expected continuation for oversized body, got next=%+v complete=%v", got.Next, got.Complete)
	}
	if !strings.HasPrefix(got.Body, "Credential "+strings.Repeat("\n", len(credential))+" pasted here. <é") {
		t.Fatalf("body = %q, want the redacted start", got.Body)
	}
	if got.Body != redactedBody[:len(got.Body)] {
		t.Fatal("first slice body does not match the exact prefix of the redacted body")
	}
	// The body fills the frame: the widest character here escapes to six
	// bytes, so a slice leaves fewer than six of the frame's bytes unused.
	if unused := backendegress.MaxFramedContentBytes - len(result); unused >= 6 {
		t.Fatalf("the framed issue leaves %d of %d bytes unused, want the body to fill the frame", unused, backendegress.MaxFramedContentBytes)
	}
}

func TestOneHundredTwentyIssuesAreReachedByFollowingNext(t *testing.T) {
	github := &pagedGitHub{issues: smallIssues(t, 120)}
	rows, pages, _ := followNext(t, readServer(github), listArgs(nil), "")
	if got := numbersOf(rows); !slices.Equal(got, oneToN(120)) {
		t.Fatalf("rows reached %v, want each of 1..120 exactly once", got)
	}
	calls := (120 + rowsPerFrame - 1) / rowsPerFrame
	if len(pages) != calls {
		t.Fatalf("calls = %d, want %d", len(pages), calls)
	}
	requested, perPage := github.pagesRequested(t)
	if !slices.Equal(requested, consecutivePages(calls)) || !slices.Equal(perPage, repeated(rowsPerFrame, calls)) {
		t.Fatalf("pages %v of %v, want consecutive pages at per_page=%d", requested, perPage, rowsPerFrame)
	}
}

func TestAFullLastPageWithoutRelNextSaysComplete(t *testing.T) {
	count := rowsPerFrame * 2
	github := &pagedGitHub{issues: smallIssues(t, count)}
	rows, pages, _ := followNext(t, readServer(github), listArgs(nil), "")
	if got := numbersOf(rows); !slices.Equal(got, oneToN(count)) {
		t.Fatalf("rows reached %v, want 1..%d", got, count)
	}
	if len(pages) != 2 {
		t.Fatalf("calls = %d, want 2 with no trailing empty page", len(pages))
	}
	last := pages[len(pages)-1]
	if len(last.Issues) != rowsPerFrame || !last.Complete || last.Next != nil {
		t.Fatalf("last page = %d rows complete=%v next=%+v, want full page marked complete", len(last.Issues), last.Complete, last.Next)
	}
}

func TestPageFiftyReturnsPageFiftyOneAndPageFiftyOneIsAccepted(t *testing.T) {
	var requested []*url.URL
	server := readServer(roundTripFunc(func(request *http.Request) (*http.Response, error) {
		requested = append(requested, request.URL)
		page := request.URL.Query().Get("page")
		header := http.Header{}
		if page == "50" {
			header.Set("Link", `<https://evil.example/issues?page=51>; rel="next"`)
		}
		return githubAnswer(http.StatusOK, "["+smallIssues(t, 1)[0]+"]", header), nil
	}))
	first, err := server.callGitHub(context.Background(), "github.list_issues", listArgs(map[string]any{"page": float64(50)}), nil)
	if err != nil {
		t.Fatal(err)
	}
	page50, _ := listResult(t, first)
	if page50.Next == nil || page50.Next.Page != 51 || page50.Next.Limit != rowsPerFrame {
		t.Fatalf("page 50 continuation = %+v, want page 51 limit %d", page50.Next, rowsPerFrame)
	}
	second, err := server.callGitHub(context.Background(), "github.list_issues", listArgs(map[string]any{
		"page": float64(page50.Next.Page), "limit": float64(page50.Next.Limit),
	}), nil)
	if err != nil {
		t.Fatal(err)
	}
	page51, _ := listResult(t, second)
	if !page51.Complete || page51.Next != nil {
		t.Fatalf("page 51 = complete=%v next=%+v, want complete", page51.Complete, page51.Next)
	}
	if len(requested) != 2 || requested[0].Query().Get("page") != "50" || requested[1].Query().Get("page") != "51" ||
		requested[1].Query().Get("per_page") != strconv.Itoa(rowsPerFrame) || requested[1].Host != "api.github.com" {
		t.Fatalf("requests = %v, want pages 50 then 51 on api.github.com", requested)
	}
}

func TestGetIssueBodySlicesReassembleExactly(t *testing.T) {
	plain40K := strings.Repeat("0123456789abcdef\n", (40<<10)/17+1) + "tail"
	escapedAndMultibyte40K := strings.Repeat(`<é😀"`+"\u2028", (40<<10)/len(`<é😀"`+"\u2028")+1) + "<end>"
	if len(plain40K) < 40<<10 || len(escapedAndMultibyte40K) < 40<<10 {
		t.Fatalf("fixture lengths = %d, %d, want at least 40 KiB", len(plain40K), len(escapedAndMultibyte40K))
	}
	for _, test := range []struct {
		name      string
		body      string
		worstRow  bool
		minSlices int
	}{
		{name: "40 KiB plain body", body: plain40K, minSlices: 3},
		{name: "40 KiB body of < and multi-byte characters", body: escapedAndMultibyte40K, minSlices: 5},
		{name: "worst-case 1 KiB row with 40 KiB escaped body", body: escapedAndMultibyte40K, worstRow: true, minSlices: 5},
	} {
		t.Run(test.name, func(t *testing.T) {
			issue := recordedIssue(t)
			if test.worstRow {
				issue["title"] = strings.Repeat("<", 1000)
				labels := make([]map[string]any, 100)
				for index := range labels {
					labels[index] = map[string]any{"name": strings.Repeat(`"`, 200)}
				}
				issue["labels"] = labels
				issue["html_url"] = "https://github.com/octo/app/issues/" + strings.Repeat(">", 500)
			}
			issue["body"] = test.body
			answer := encodeIssue(t, issue)
			var requests []*url.URL
			server := readServer(roundTripFunc(func(request *http.Request) (*http.Response, error) {
				requests = append(requests, request.URL)
				if request.URL.Scheme != "https" || request.URL.Host != "api.github.com" ||
					request.URL.Path != "/repos/octo/app/issues/1347" || request.URL.RawQuery != "" {
					t.Fatalf("unexpected request URL %s", request.URL)
				}
				return githubAnswer(http.StatusOK, answer, nil), nil
			}))
			reassembled, slicesRead, _ := followBodySlices(t, server, listArgs(map[string]any{"issue_number": float64(1347)}), "")
			if reassembled != test.body {
				t.Fatalf("reassembled body length %d != original %d", len(reassembled), len(test.body))
			}
			if len(slicesRead) < test.minSlices {
				t.Fatalf("slices = %d, want at least %d", len(slicesRead), test.minSlices)
			}
			if len(requests) != len(slicesRead) {
				t.Fatalf("requests = %d, slices = %d, want one fresh request per slice", len(requests), len(slicesRead))
			}
			wantRevision := sha256Hex(test.body)
			for index, slice := range slicesRead {
				if slice.BodyTotalBytes != len(test.body) || slice.BodyRevision != wantRevision {
					t.Fatalf("slice %d metadata mismatch: total=%d rev=%q", index, slice.BodyTotalBytes, slice.BodyRevision)
				}
				if index < len(slicesRead)-1 && slice.Next == nil {
					t.Fatalf("slice %d ended early without next", index)
				}
			}
		})
	}
}

func TestGetIssueSingleFrameEmptyAndExactBoundaryBodies(t *testing.T) {
	makeServerWith := func(body any) *Server {
		issue := recordedIssue(t)
		issue["body"] = body
		answer := encodeIssue(t, issue)
		return readServer(roundTripFunc(func(*http.Request) (*http.Response, error) {
			return githubAnswer(http.StatusOK, answer, nil), nil
		}))
	}
	makeServer := func(body string) *Server { return makeServerWith(body) }
	for _, tc := range []struct {
		name string
		raw  any
		want string
	}{
		{name: "null body", raw: nil, want: ""},
		{name: "empty body", raw: "", want: ""},
		{name: "short body", raw: "short body with é and <", want: "short body with é and <"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := makeServerWith(tc.raw).callGitHub(context.Background(), "github.get_issue", listArgs(map[string]any{"issue_number": float64(1347)}), nil)
			if err != nil {
				t.Fatal(err)
			}
			got := issueResult(t, result)
			if got.Body != tc.want || got.BodyOffset != 0 || got.BodyTotalBytes != len(tc.want) || got.BodyRevision != sha256Hex(tc.want) || !got.Complete || got.Next != nil {
				t.Fatalf("body=%v got=%+v, want complete single slice", tc.raw, got)
			}
		})
	}

	// Find the exact 1-frame ASCII ceiling from a 10,000-byte body (already
	// five digits in body_total_bytes), then prove exact-fit stays one slice
	// and +1 byte splits cleanly into two.
	tenKResult, err := makeServer(strings.Repeat("a", 10000)).callGitHub(context.Background(), "github.get_issue", listArgs(map[string]any{"issue_number": float64(1347)}), nil)
	if err != nil {
		t.Fatal(err)
	}
	exactBodyLen := 10000 + (githubFrameContentBytes - len(framedContent(t, tenKResult)))
	exactBody := strings.Repeat("a", exactBodyLen)
	exactResult, err := makeServer(exactBody).callGitHub(context.Background(), "github.get_issue", listArgs(map[string]any{"issue_number": float64(1347)}), nil)
	if err != nil {
		t.Fatal(err)
	}
	gotExact := issueResult(t, exactResult)
	if !gotExact.Complete || gotExact.Body != exactBody {
		t.Fatalf("exact-fit body did not stay one complete slice: complete=%v len=%d", gotExact.Complete, len(gotExact.Body))
	}

	oneOver := exactBody + "Z"
	reassembled, slicesRead, _ := followBodySlices(t, makeServer(oneOver), listArgs(map[string]any{"issue_number": float64(1347)}), "")
	if len(slicesRead) != 2 || reassembled != oneOver {
		t.Fatalf("one-over body took %d slices and reassembled match=%v, want 2 slices and exact match", len(slicesRead), reassembled == oneOver)
	}
}

func TestGetIssueBodyChangedBetweenSlicesReturnsBodyChangedWithNoBody(t *testing.T) {
	const unchangedTimestamp = "2026-11-21T09:56:27Z"
	const editedSentinel = "edited-body-must-not-leak-into-error"
	bodyV1 := strings.Repeat("first version line.\n", 2000)
	for _, test := range []struct {
		name   string
		bodyV2 string
	}{
		{name: "same-second edit with unchanged updated_at", bodyV2: strings.Repeat("second version line.\n", 2000) + editedSentinel},
		{name: "body shrank past the requested offset with unchanged updated_at", bodyV2: editedSentinel},
	} {
		t.Run(test.name, func(t *testing.T) {
			currentBody := bodyV1
			server := readServer(roundTripFunc(func(*http.Request) (*http.Response, error) {
				issue := recordedIssue(t)
				issue["updated_at"] = unchangedTimestamp
				issue["body"] = currentBody
				return githubAnswer(http.StatusOK, encodeIssue(t, issue), nil), nil
			}))
			first, err := server.callGitHub(context.Background(), "github.get_issue", listArgs(map[string]any{"issue_number": float64(1347)}), nil)
			if err != nil {
				t.Fatal(err)
			}
			slice1 := issueResult(t, first)
			if slice1.Next == nil {
				t.Fatal("expected first slice to have a continuation")
			}

			currentBody = test.bodyV2
			second, err := server.callGitHub(context.Background(), "github.get_issue", listArgs(map[string]any{
				"issue_number":  float64(1347),
				"body_offset":   float64(slice1.Next.BodyOffset),
				"body_revision": slice1.Next.BodyRevision,
			}), nil)
			if !errors.Is(err, ErrBodyChanged) || second != "" || !strings.Contains(err.Error(), "body_changed") || strings.Contains(err.Error(), editedSentinel) {
				t.Fatalf("second slice result=%q err=%v, want ErrBodyChanged with no body", second, err)
			}
			// Following the recovery instruction ("read again from body_offset 0")
			// must succeed even if the caller leaves the stale body_revision in place.
			restarted, err := server.callGitHub(context.Background(), "github.get_issue", listArgs(map[string]any{
				"issue_number":  float64(1347),
				"body_offset":   float64(0),
				"body_revision": slice1.BodyRevision,
			}), nil)
			if err != nil {
				t.Fatalf("restart from offset 0 with stale revision failed: %v", err)
			}
			fresh := issueResult(t, restarted)
			if fresh.BodyOffset != 0 || fresh.BodyRevision != sha256Hex(test.bodyV2) {
				t.Fatalf("fresh slice = offset %d rev %q, want 0 and %q", fresh.BodyOffset, fresh.BodyRevision, sha256Hex(test.bodyV2))
			}
		})
	}
}

func TestGetIssueNonzeroOffsetWithoutRevisionIsRefusedAndFirstSliceNeedsNone(t *testing.T) {
	issue := recordedIssue(t)
	issue["body"] = strings.Repeat("x", 30<<10)
	answer := encodeIssue(t, issue)
	networkCalls := 0
	server := readServer(roundTripFunc(func(*http.Request) (*http.Response, error) {
		networkCalls++
		return githubAnswer(http.StatusOK, answer, nil), nil
	}))
	for _, extra := range []map[string]any{
		{"issue_number": float64(1347), "body_offset": float64(100)},
		{"issue_number": float64(1347), "body_offset": float64(100), "body_revision": ""},
	} {
		result, err := server.callGitHub(context.Background(), "github.get_issue", listArgs(extra), nil)
		if !errors.Is(err, ErrBodyChanged) || result != "" || !strings.Contains(err.Error(), "body_changed") {
			t.Fatalf("extra=%v: result=%q err=%v, want ErrBodyChanged refusal with no body", extra, result, err)
		}
	}
	if networkCalls != 0 {
		t.Fatalf("network calls = %d, want 0 when body_revision is missing", networkCalls)
	}
	// First slice needs no body_revision (whether omitted, explicit offset 0, or empty string).
	for _, extra := range []map[string]any{
		{"issue_number": float64(1347)},
		{"issue_number": float64(1347), "body_offset": float64(0)},
		{"issue_number": float64(1347), "body_offset": float64(0), "body_revision": ""},
	} {
		result, err := server.callGitHub(context.Background(), "github.get_issue", listArgs(extra), nil)
		if err != nil {
			t.Fatalf("first slice extra=%v failed: %v", extra, err)
		}
		got := issueResult(t, result)
		if got.BodyOffset != 0 || got.BodyRevision == "" {
			t.Fatalf("first slice = %+v", got)
		}
	}
}

func TestGetIssueBodyRevisionIsHashedAfterRedactionAndCredentialAcrossSliceBoundaryIsHidden(t *testing.T) {
	const credential = "ghp_int009bSentinelCredential0123456789"
	escapedCred := ""
	for _, ch := range credential {
		escapedCred += fmt.Sprintf(`\u%04x`, ch)
	}
	issue := recordedIssue(t)
	// Place copies of the credential densely across 30 KiB so at least one
	// straddles a slice boundary (asserted below), and encode one with JSON escapes.
	rawBody := strings.Repeat("prefix "+credential+" middle ", 600)
	redactedBody := strings.ReplaceAll(rawBody, credential, strings.Repeat("\n", len(credential)))
	issue["body"] = rawBody
	encoded := strings.Replace(encodeIssue(t, issue), credential, escapedCred, 1)
	server := readServer(roundTripFunc(func(*http.Request) (*http.Response, error) {
		return githubAnswer(http.StatusOK, encoded, nil), nil
	}))
	reassembled, slicesRead, framed := followBodySlices(t, server, listArgs(map[string]any{"issue_number": float64(1347)}), credential)
	if len(slicesRead) < 2 {
		t.Fatalf("expected multiple slices, got %d", len(slicesRead))
	}
	if reassembled != redactedBody {
		t.Fatalf("reassembled body did not match redacted body (got %d bytes, want %d)", len(reassembled), len(redactedBody))
	}
	wantRevision := sha256Hex(redactedBody)
	if wantRevision == sha256Hex(rawBody) {
		t.Fatal("fixture failed to distinguish raw and redacted hashes")
	}
	for index, result := range framed {
		assertNoPartOf(t, framedContent(t, result), credential)
		if slicesRead[index].BodyRevision != wantRevision {
			t.Fatalf("slice %d body_revision = %q, want sha256 of redacted body %q", index, slicesRead[index].BodyRevision, wantRevision)
		}
	}
	// Prove at least one slice boundary actually split a redacted credential run.
	straddled := false
	for index := 0; index+1 < len(slicesRead); index++ {
		if strings.HasSuffix(slicesRead[index].Body, "\n") && strings.HasPrefix(slicesRead[index+1].Body, "\n") {
			straddled = true
			break
		}
	}
	if !straddled {
		t.Fatal("fixture never placed a credential copy across a slice boundary")
	}
}

func TestGetIssueRefusesMidRuneOffsetAndCompletesAtOrPastEnd(t *testing.T) {
	issue := recordedIssue(t)
	issue["body"] = "ééé"
	answer := encodeIssue(t, issue)
	revision := sha256Hex("ééé")
	server := readServer(roundTripFunc(func(*http.Request) (*http.Response, error) {
		return githubAnswer(http.StatusOK, answer, nil), nil
	}))
	// Offset 1 lands inside the two-byte rune 'é'.
	if result, err := server.callGitHub(context.Background(), "github.get_issue", listArgs(map[string]any{
		"issue_number": float64(1347), "body_offset": float64(1), "body_revision": revision,
	}), nil); err == nil || result != "" || errors.Is(err, ErrBodyChanged) || !strings.Contains(err.Error(), "UTF-8 character boundary") {
		t.Fatalf("mid-rune offset: result=%q err=%v, want UTF-8 boundary refusal (not ErrBodyChanged) with no body", result, err)
	}
	// Offset at or past the end with a valid revision answers complete with empty body.
	for _, offset := range []int{len("ééé"), len("ééé") + 50} {
		result, err := server.callGitHub(context.Background(), "github.get_issue", listArgs(map[string]any{
			"issue_number": float64(1347), "body_offset": float64(offset), "body_revision": revision,
		}), nil)
		if err != nil {
			t.Fatalf("offset %d: %v", offset, err)
		}
		got := issueResult(t, result)
		if got.Body != "" || got.BodyOffset != offset || got.BodyTotalBytes != len("ééé") || !got.Complete || got.Next != nil {
			t.Fatalf("offset %d got=%+v, want empty complete slice", offset, got)
		}
	}
}

func TestGetIssueSchemaMatchesContinuationAndServerBounds(t *testing.T) {
	tool, ok := lookupIntegrationTool("github.get_issue")
	if !ok {
		t.Fatal("github.get_issue is not a tool")
	}
	properties := tool.schema["properties"].(map[string]any)
	offsetSchema, ok := properties["body_offset"].(map[string]any)
	if !ok || offsetSchema["type"] != "integer" {
		t.Fatalf("body_offset schema = %v, want integer", properties["body_offset"])
	}
	minimum, hasMin := offsetSchema["minimum"].(int)
	maximum, hasMax := offsetSchema["maximum"].(int)
	if !hasMin || !hasMax || minimum != 0 {
		t.Fatalf("body_offset bounds = [%v, %v], want [0, max]", offsetSchema["minimum"], offsetSchema["maximum"])
	}
	revSchema, ok := properties["body_revision"].(map[string]any)
	if !ok || revSchema["type"] != "string" {
		t.Fatalf("body_revision schema = %v, want string", properties["body_revision"])
	}
	encodedContinuation, err := json.Marshal(issueBodyContinuation{BodyOffset: maximum, BodyRevision: sha256Hex("sample")})
	if err != nil {
		t.Fatal(err)
	}
	var continuation map[string]any
	if err := json.Unmarshal(encodedContinuation, &continuation); err != nil {
		t.Fatal(err)
	}
	for name, value := range continuation {
		declared, ok := properties[name].(map[string]any)
		if !ok {
			t.Fatalf("continuation field %q is not declared in github.get_issue schema", name)
		}
		switch declared["type"] {
		case "integer":
			number, ok := value.(float64)
			if !ok || number < float64(minimum) || number > float64(maximum) {
				t.Fatalf("continuation %s=%v outside [%d, %d]", name, value, minimum, maximum)
			}
		case "string":
			if text, ok := value.(string); !ok || text == "" {
				t.Fatalf("continuation %s=%v is not a non-empty string", name, value)
			}
		default:
			t.Fatalf("unexpected continuation schema type %v for %q", declared["type"], name)
		}
	}
	for _, test := range []struct {
		name     string
		extra    map[string]any
		accepted bool
	}{
		{name: "below minimum", extra: map[string]any{"body_offset": float64(minimum - 1), "body_revision": "rev"}, accepted: false},
		{name: "at minimum without revision", extra: map[string]any{"body_offset": float64(minimum)}, accepted: true},
		{name: "at maximum with revision", extra: map[string]any{"body_offset": float64(maximum), "body_revision": "rev"}, accepted: true},
		{name: "above maximum", extra: map[string]any{"body_offset": float64(maximum + 1), "body_revision": "rev"}, accepted: false},
		{name: "fractional offset", extra: map[string]any{"body_offset": 1.5, "body_revision": "rev"}, accepted: false},
		{name: "NaN offset", extra: map[string]any{"body_offset": math.NaN(), "body_revision": "rev"}, accepted: false},
		{name: "+Inf offset", extra: map[string]any{"body_offset": math.Inf(1), "body_revision": "rev"}, accepted: false},
		{name: "-Inf offset", extra: map[string]any{"body_offset": math.Inf(-1), "body_revision": "rev"}, accepted: false},
		{name: "string offset", extra: map[string]any{"body_offset": "10", "body_revision": "rev"}, accepted: false},
		{name: "offset past int64", extra: map[string]any{"body_offset": 1e19, "body_revision": "rev"}, accepted: false},
		{name: "non-string revision", extra: map[string]any{"body_revision": float64(7)}, accepted: false},
		{name: "empty revision at offset 0", extra: map[string]any{"body_offset": float64(0), "body_revision": ""}, accepted: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := githubRequest("github.get_issue", listArgs(withArgs(map[string]any{"issue_number": float64(1)}, test.extra)))
			if (err == nil) != test.accepted {
				t.Fatalf("extra=%v err=%v, want accepted=%v", test.extra, err, test.accepted)
			}
		})
	}
}
