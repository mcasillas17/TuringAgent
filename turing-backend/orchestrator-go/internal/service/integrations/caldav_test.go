package integrations

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

type stubIntegrationApprover struct {
	err error
}

func (a *stubIntegrationApprover) ConsumeApprovalForThirdParty(context.Context, string, string, string, string, string, map[string]any) error {
	return a.err
}

func TestCalDAVToolsCRUDETagConflictsPrivateEventSensitivityAndApprovals(t *testing.T) {
	ctx := context.Background()
	const (
		calUser = "owner@example.com"
		calPass = "caldav-app-secret-9182"
	)
	wantBasic := "Basic " + base64.StdEncoding.EncodeToString([]byte(calUser+":"+calPass))

	var mu sync.Mutex
	currentETag := `"etag-v1"`
	eventsByHref := map[string]string{
		"/dav/work/public-1.ics":  "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:public-1\r\nDTSTART:20261231T100000Z\r\nDTEND:20261231T110000Z\r\nSUMMARY:Team Standup " + calPass + "\r\nDESCRIPTION:Review sprint notes. Echo: " + wantBasic + "\r\nLOCATION:Room 4A\r\nCLASS:PUBLIC\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n",
		"/dav/work/private-1.ics": "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:private-1\r\nDTSTART:20261231T140000Z\r\nDTEND:20261231T150000Z\r\nSUMMARY:Medical Appointment\r\nDESCRIPTION:Confidential doctor details\r\nLOCATION:Clinic Suite 200\r\nCLASS:PRIVATE\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n",
	}

	fakeCalDAV := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != wantBasic {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		mu.Lock()
		defer mu.Unlock()

		switch {
		case r.Method == "PROPFIND":
			w.WriteHeader(http.StatusMultiStatus)
			_, _ = io.WriteString(w, `<?xml version="1.0" encoding="utf-8"?>
<D:multistatus xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:caldav" xmlns:CS="http://calendarserver.org/ns/">
  <D:response>
    <D:href>/dav/work/</D:href>
    <D:propstat><D:prop>
      <D:resourcetype><D:collection/><C:calendar/></D:resourcetype>
      <D:displayname>Work Calendar</D:displayname>
      <CS:getctag>ctag-100</CS:getctag>
    </D:prop></D:propstat>
  </D:response>
</D:multistatus>`)

		case r.Method == "REPORT" && r.URL.Path == "/dav/work/":
			w.WriteHeader(http.StatusMultiStatus)
			_, _ = io.WriteString(w, `<?xml version="1.0" encoding="utf-8"?>
<D:multistatus xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:caldav">
  <D:response>
    <D:href>/dav/work/public-1.ics</D:href>
    <D:propstat><D:prop><D:getetag>`+currentETag+`</D:getetag><C:calendar-data>`+eventsByHref["/dav/work/public-1.ics"]+`</C:calendar-data></D:prop></D:propstat>
  </D:response>
  <D:response>
    <D:href>/dav/work/private-1.ics</D:href>
    <D:propstat><D:prop><D:getetag>"etag-priv"</D:getetag><C:calendar-data>`+eventsByHref["/dav/work/private-1.ics"]+`</C:calendar-data></D:prop></D:propstat>
  </D:response>
</D:multistatus>`)

		case r.Method == http.MethodGet:
			body, ok := eventsByHref[r.URL.Path]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
			if r.URL.Path == "/dav/work/private-1.ics" {
				w.Header().Set("ETag", `"etag-priv"`)
			} else {
				w.Header().Set("ETag", currentETag)
			}
			_, _ = io.WriteString(w, body)

		case r.Method == http.MethodPut:
			raw, _ := io.ReadAll(r.Body)
			if r.Header.Get("If-None-Match") == "*" {
				if _, exists := eventsByHref[r.URL.Path]; exists {
					w.WriteHeader(http.StatusPreconditionFailed)
					return
				}
				eventsByHref[r.URL.Path] = string(raw)
				w.Header().Set("ETag", `"etag-created"`)
				w.WriteHeader(http.StatusCreated)
				return
			}
			ifMatch := r.Header.Get("If-Match")
			if ifMatch == "" || ifMatch != currentETag {
				w.WriteHeader(http.StatusPreconditionFailed)
				return
			}
			eventsByHref[r.URL.Path] = string(raw)
			currentETag = `"etag-v2"`
			w.Header().Set("ETag", currentETag)
			w.WriteHeader(http.StatusNoContent)

		case r.Method == http.MethodDelete:
			ifMatch := r.Header.Get("If-Match")
			if ifMatch == "" || ifMatch != currentETag {
				w.WriteHeader(http.StatusPreconditionFailed)
				return
			}
			delete(eventsByHref, r.URL.Path)
			w.WriteHeader(http.StatusNoContent)

		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	t.Cleanup(fakeCalDAV.Close)

	server, repo, database, runID, _ := integrationCallHarness(t, "synthetic-github-token")
	approver := &stubIntegrationApprover{}
	server.SetApprovalEnforcer(approver)
	server.SetHTTPClient(fakeCalDAV.Client())
	server.SetCalDAVTestEndpoint(fakeCalDAV.URL)

	// Refuses plaintext http:// endpoint.
	if _, err := server.ConnectAccount(ctx, &turingv1.ConnectAccountRequest{
		Provider:            turingv1.IntegrationProvider_INTEGRATION_PROVIDER_CALDAV,
		DisplayName:         "Insecure CalDAV",
		AccountLabel:        calUser,
		Endpoint:            "http://caldav.example.com/dav",
		Credential:          calPass,
		ConsentAcknowledged: true,
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("http:// CalDAV err = %v, want InvalidArgument", err)
	}

	conn, err := server.ConnectAccount(ctx, &turingv1.ConnectAccountRequest{
		Provider:            turingv1.IntegrationProvider_INTEGRATION_PROVIDER_CALDAV,
		DisplayName:         "Fastmail Calendar",
		AccountLabel:        calUser,
		Endpoint:            "https://caldav.example.com/dav/",
		Credential:          calPass,
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatalf("ConnectAccount CalDAV: %v", err)
	}
	if conn.GetEndpoint() != "https://caldav.example.com/dav" {
		t.Fatalf("canonical CalDAV endpoint = %q", conn.GetEndpoint())
	}

	// Verify all 6 caldav.* tools are advertised with proper readOnly flags.
	listed, err := server.ListIntegrationTools(ctx, &turingv1.ListIntegrationToolsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	calTools := map[string]*turingv1.IntegrationToolDescriptor{}
	for _, td := range listed.GetTools() {
		if strings.HasPrefix(td.GetToolName(), "caldav.") {
			calTools[td.GetToolName()] = td
		}
	}
	if len(calTools) != 6 {
		t.Fatalf("expected 6 CalDAV tools, got %d", len(calTools))
	}
	if !calTools["caldav.list_calendars"].GetReadOnly() || !calTools["caldav.list_events"].GetReadOnly() || !calTools["caldav.get_event"].GetReadOnly() ||
		calTools["caldav.create_event"].GetReadOnly() || calTools["caldav.update_event"].GetReadOnly() || calTools["caldav.delete_event"].GetReadOnly() {
		t.Fatalf("unexpected CalDAV readOnly flags: %+v", calTools)
	}

	allCalDAV := []string{
		"caldav.list_calendars", "caldav.list_events", "caldav.get_event",
		"caldav.create_event", "caldav.update_event", "caldav.delete_event",
	}
	qualified := make([]string, len(allCalDAV))
	for i, name := range allCalDAV {
		qualified[i] = "integrations/" + name
		policy := "approval_required"
		if i < 3 {
			policy = "safe"
		}
		if err := repo.UpsertTools(ctx, []repository.DiscoveredTool{{
			ServerName: "integrations", ToolName: name, SchemaJSON: `{}`, Policy: policy,
		}}); err != nil {
			t.Fatal(err)
		}
		if err := repo.SetToolPolicyByName(ctx, "integrations", name, policy); err != nil {
			t.Fatal(err)
		}
	}
	endpoints, err := repo.IntegrationEndpointsForTools(ctx, qualified)
	if err != nil || len(endpoints) != 1 || endpoints[0].Endpoint != "https://caldav.example.com/dav" {
		t.Fatalf("CalDAV endpoints = %+v, err=%v", endpoints, err)
	}
	configureHarnessTool(t, repo, database, runID, "caldav.list_calendars", endpoints)
	if _, err := database.ExecContext(ctx, `
		UPDATE run_egress_decisions
		SET selected_tools_json = '["integrations/caldav.list_calendars","integrations/caldav.list_events","integrations/caldav.get_event","integrations/caldav.create_event","integrations/caldav.update_event","integrations/caldav.delete_event"]'
		WHERE run_id = ?
	`, runID); err != nil {
		t.Fatal(err)
	}

	// 1. list_calendars
	listCalArgs, _ := structpb.NewStruct(map[string]any{"connection_id": conn.GetConnectionId()})
	listCalRes, err := server.CallIntegrationTool(ctx, &turingv1.CallIntegrationToolRequest{
		RunId: runID, ToolName: "caldav.list_calendars", Args: listCalArgs,
	})
	if err != nil {
		t.Fatalf("caldav.list_calendars: %v", err)
	}
	if out := listCalRes.GetResult().GetFields()["content"].GetStringValue(); !strings.Contains(out, "CALDAV_EVENT") || !strings.Contains(out, "Work Calendar") {
		t.Fatalf("unexpected caldav.list_calendars output: %s", out)
	}

	// 2. Same-origin href refusal prevents SSRF.
	badHrefArgs, _ := structpb.NewStruct(map[string]any{"connection_id": conn.GetConnectionId(), "calendar_href": "https://evil.example/dav/"})
	if _, err := server.CallIntegrationTool(ctx, &turingv1.CallIntegrationToolRequest{
		RunId: runID, ToolName: "caldav.list_events", Args: badHrefArgs,
	}); status.Code(err) != codes.Unavailable {
		t.Fatalf("cross-origin calendar_href err = %v", err)
	}

	// 3. list_events on local-model run: redacts password, flags CLASS:PRIVATE as local_only.
	listEvArgs, _ := structpb.NewStruct(map[string]any{"connection_id": conn.GetConnectionId(), "calendar_href": "/dav/work/"})
	listEvRes, err := server.CallIntegrationTool(ctx, &turingv1.CallIntegrationToolRequest{
		RunId: runID, ToolName: "caldav.list_events", Args: listEvArgs,
	})
	if err != nil {
		t.Fatalf("caldav.list_events: %v", err)
	}
	listEvOut := listEvRes.GetResult().GetFields()["content"].GetStringValue()
	if strings.Contains(listEvOut, calPass) || strings.Contains(listEvOut, wantBasic) {
		t.Fatalf("caldav.list_events leaked secret: %s", listEvOut)
	}
	if !strings.Contains(listEvOut, `"private":true`) || !strings.Contains(listEvOut, `"memory_sensitivity":"local_only"`) || !strings.Contains(listEvOut, "Medical Appointment") {
		t.Fatalf("unexpected local caldav.list_events output: %s", listEvOut)
	}

	// 4. get_event on local-model run redacts password & Basic auth header.
	getPubArgs, _ := structpb.NewStruct(map[string]any{"connection_id": conn.GetConnectionId(), "event_href": "/dav/work/public-1.ics"})
	getPubRes, err := server.CallIntegrationTool(ctx, &turingv1.CallIntegrationToolRequest{
		RunId: runID, ToolName: "caldav.get_event", Args: getPubArgs,
	})
	if err != nil {
		t.Fatalf("caldav.get_event: %v", err)
	}
	getPubOut := getPubRes.GetResult().GetFields()["content"].GetStringValue()
	if strings.Contains(getPubOut, calPass) || strings.Contains(getPubOut, wantBasic) || !strings.Contains(getPubOut, "Review sprint notes") {
		t.Fatalf("unexpected caldav.get_event output: %s", getPubOut)
	}

	// 5. Private event content is WITHHELD on a remote-model run (memory sensitivity & egress policy!).
	if _, err := database.ExecContext(ctx, `
		UPDATE run_egress_decisions
		SET provider = 'openai_compatible', endpoint = 'https://api.openai.com/v1', endpoint_host = 'api.openai.com'
		WHERE run_id = ?
	`, runID); err != nil {
		t.Fatal(err)
	}
	getPrivArgs, _ := structpb.NewStruct(map[string]any{"connection_id": conn.GetConnectionId(), "event_href": "/dav/work/private-1.ics"})
	getPrivRes, err := server.CallIntegrationTool(ctx, &turingv1.CallIntegrationToolRequest{
		RunId: runID, ToolName: "caldav.get_event", Args: getPrivArgs,
	})
	if err != nil {
		t.Fatalf("remote caldav.get_event private: %v", err)
	}
	privOut := getPrivRes.GetResult().GetFields()["content"].GetStringValue()
	if strings.Contains(privOut, "Medical Appointment") || strings.Contains(privOut, "Confidential doctor details") || strings.Contains(privOut, "Clinic Suite 200") {
		t.Fatalf("private CalDAV event leaked on remote-model run: %s", privOut)
	}
	if !strings.Contains(privOut, privateEventWithheldMarker) {
		t.Fatalf("missing withheld marker for private event on remote run: %s", privOut)
	}

	// 6. Argument-bound approval renders for create/update/delete.
	createMap := map[string]any{
		"connection_id": conn.GetConnectionId(),
		"calendar_href": "/dav/work/",
		"uid":           "new-evt-1",
		"summary":       "Design Review",
		"start":         "2027-01-02T16:00:00Z",
		"end":           "2027-01-02T17:00:00Z",
		"description":   "Discuss Wave 3 architecture",
	}
	if render, err := repo.IntegrationApprovalRender(ctx, "caldav.create_event", createMap); err != nil || !strings.Contains(render, "If-None-Match: *") || !strings.Contains(render, "Design Review") {
		t.Fatalf("create_event approval render = %q, err=%v", render, err)
	}

	// 7. create_event, update_event (valid ETag + stale ETag 412 conflict!), and delete_event under approval.
	approver.err = nil
	createArgs, _ := structpb.NewStruct(createMap)
	createRes, err := server.CallIntegrationTool(ctx, &turingv1.CallIntegrationToolRequest{
		RunId: runID, ApprovalId: "appr_cal_create", ToolName: "caldav.create_event", Args: createArgs,
	})
	if err != nil || !strings.Contains(createRes.GetResult().GetFields()["content"].GetStringValue(), `"created":true`) {
		t.Fatalf("caldav.create_event = %v, err=%v", createRes, err)
	}

	// Stale ETag update fails safely with FailedPrecondition (ErrETagConflict)!
	staleUpdateArgs, _ := structpb.NewStruct(map[string]any{
		"connection_id": conn.GetConnectionId(),
		"event_href":    "/dav/work/public-1.ics",
		"etag":          `"stale-etag"`,
		"summary":       "Overwrite Attempt",
		"start":         "2026-12-31T10:00:00Z",
		"end":           "2026-12-31T11:00:00Z",
	})
	if _, err := server.CallIntegrationTool(ctx, &turingv1.CallIntegrationToolRequest{
		RunId: runID, ApprovalId: "appr_cal_stale", ToolName: "caldav.update_event", Args: staleUpdateArgs,
	}); status.Code(err) != codes.FailedPrecondition || !strings.Contains(err.Error(), "ETag conflict") {
		t.Fatalf("stale ETag update err = %v, want FailedPrecondition ETag conflict", err)
	}

	// Matching ETag update succeeds!
	validUpdateArgs, _ := structpb.NewStruct(map[string]any{
		"connection_id": conn.GetConnectionId(),
		"event_href":    "/dav/work/public-1.ics",
		"etag":          `"etag-v1"`,
		"summary":       "Updated Standup",
		"start":         "2026-12-31T10:30:00Z",
		"end":           "2026-12-31T11:30:00Z",
	})
	updRes, err := server.CallIntegrationTool(ctx, &turingv1.CallIntegrationToolRequest{
		RunId: runID, ApprovalId: "appr_cal_upd", ToolName: "caldav.update_event", Args: validUpdateArgs,
	})
	if err != nil || !strings.Contains(updRes.GetResult().GetFields()["content"].GetStringValue(), `"updated":true`) {
		t.Fatalf("caldav.update_event = %v, err=%v", updRes, err)
	}

	// Delete with old ETag fails with ETag conflict; delete with new ETag succeeds!
	staleDelArgs, _ := structpb.NewStruct(map[string]any{
		"connection_id": conn.GetConnectionId(),
		"event_href":    "/dav/work/public-1.ics",
		"etag":          `"etag-v1"`,
	})
	if _, err := server.CallIntegrationTool(ctx, &turingv1.CallIntegrationToolRequest{
		RunId: runID, ApprovalId: "appr_cal_del_stale", ToolName: "caldav.delete_event", Args: staleDelArgs,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("stale delete err = %v, want FailedPrecondition", err)
	}
	validDelArgs, _ := structpb.NewStruct(map[string]any{
		"connection_id": conn.GetConnectionId(),
		"event_href":    "/dav/work/public-1.ics",
		"etag":          `"etag-v2"`,
	})
	delRes, err := server.CallIntegrationTool(ctx, &turingv1.CallIntegrationToolRequest{
		RunId: runID, ApprovalId: "appr_cal_del_ok", ToolName: "caldav.delete_event", Args: validDelArgs,
	})
	if err != nil || !strings.Contains(delRes.GetResult().GetFields()["content"].GetStringValue(), `"deleted":true`) {
		t.Fatalf("caldav.delete_event = %v, err=%v", delRes, err)
	}
}

func TestCalDAVUpdatePreservesMetadataAutoUIDAtPathsDiscoveryValarmAndFlowTaint(t *testing.T) {
	ctx := context.Background()
	const (
		calUser = "owner@example.com"
		calPass = "caldav-secret-5432"
	)

	var mu sync.Mutex
	events := map[string]string{
		"/dav/user@example.com/cal/rich-1.ics": "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:rich-1\r\nDTSTART;TZID=America/Los_Angeles:20270105T090000\r\nDTEND;TZID=America/Los_Angeles:20270105T100000\r\nSUMMARY:Doctor Visit\r\nDESCRIPTION:Original private event details\r\nLOCATION:Suite 10\r\nCLASS:X-CUSTOM-CONFIDENTIAL\r\nRRULE:FREQ=WEEKLY;COUNT=4\r\nORGANIZER:mailto:doc@clinic.example\r\nATTENDEE:mailto:owner@example.com\r\nBEGIN:VALARM\r\nACTION:DISPLAY\r\nDESCRIPTION:Alarm reminder text should not overwrite event\r\nTRIGGER:-PT15M\r\nEND:VALARM\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n",
		"/dav/user@example.com/cal/allday.ics": "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:allday-1\r\nDTSTART;VALUE=DATE:20270110\r\nDTEND;VALUE=DATE:20270111\r\nSUMMARY:Holiday\r\nCLASS:PUBLIC\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n",
	}
	etags := map[string]string{
		"/dav/user@example.com/cal/rich-1.ics": `"etag-rich-1"`,
		"/dav/user@example.com/cal/allday.ics": `"etag-allday-1"`,
	}

	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.Method == "PROPFIND" && r.URL.Path == "/":
			raw, _ := io.ReadAll(r.Body)
			w.WriteHeader(http.StatusMultiStatus)
			if strings.Contains(string(raw), "current-user-principal") {
				_, _ = io.WriteString(w, `<D:multistatus xmlns:D="DAV:"><D:response><D:href>/</D:href><D:propstat><D:prop><D:current-user-principal><D:href>/principals/user@example.com/</D:href></D:current-user-principal></D:prop></D:propstat></D:response></D:multistatus>`)
				return
			}
			// Bare root returns no calendars directly, triggering standard discovery.
			_, _ = io.WriteString(w, `<D:multistatus xmlns:D="DAV:"><D:response><D:href>/</D:href><D:propstat><D:prop><D:resourcetype><D:collection/></D:resourcetype></D:prop></D:propstat></D:response></D:multistatus>`)
		case r.Method == "PROPFIND" && r.URL.Path == "/principals/user@example.com/":
			w.WriteHeader(http.StatusMultiStatus)
			_, _ = io.WriteString(w, `<D:multistatus xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:caldav"><D:response><D:href>/principals/user@example.com/</D:href><D:propstat><D:prop><C:calendar-home-set><D:href>/dav/user@example.com/</D:href></C:calendar-home-set></D:prop></D:propstat></D:response></D:multistatus>`)
		case r.Method == "PROPFIND" && r.URL.Path == "/dav/user@example.com/":
			w.WriteHeader(http.StatusMultiStatus)
			_, _ = io.WriteString(w, `<D:multistatus xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:caldav"><D:response><D:href>/dav/user@example.com/cal/</D:href><D:propstat><D:prop><D:resourcetype><D:collection/><C:calendar/></D:resourcetype><D:displayname>Discovered Calendar</D:displayname></D:prop></D:propstat></D:response></D:multistatus>`)
		case r.Method == "REPORT" && r.URL.Path == "/dav/user@example.com/cal/":
			w.WriteHeader(http.StatusMultiStatus)
			_, _ = io.WriteString(w, `<D:multistatus xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:caldav"><D:response><D:href>/dav/user@example.com/cal/rich-1.ics</D:href><D:propstat><D:prop><D:getetag>`+etags["/dav/user@example.com/cal/rich-1.ics"]+`</D:getetag><C:calendar-data>`+events["/dav/user@example.com/cal/rich-1.ics"]+`</C:calendar-data></D:prop></D:propstat></D:response><D:response><D:href>/dav/user@example.com/cal/allday.ics</D:href><D:propstat><D:prop><D:getetag>`+etags["/dav/user@example.com/cal/allday.ics"]+`</D:getetag><C:calendar-data>`+events["/dav/user@example.com/cal/allday.ics"]+`</C:calendar-data></D:prop></D:propstat></D:response></D:multistatus>`)
		case r.Method == http.MethodGet:
			body, ok := events[r.URL.Path]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("ETag", etags[r.URL.Path])
			_, _ = io.WriteString(w, body)
		case r.Method == http.MethodPut:
			raw, _ := io.ReadAll(r.Body)
			if r.Header.Get("If-None-Match") == "*" {
				events[r.URL.Path] = string(raw)
				etags[r.URL.Path] = `"etag-auto-1"`
				w.Header().Set("ETag", `"etag-auto-1"`)
				w.WriteHeader(http.StatusCreated)
				return
			}
			if r.Header.Get("If-Match") != etags[r.URL.Path] {
				w.WriteHeader(http.StatusPreconditionFailed)
				return
			}
			events[r.URL.Path] = string(raw)
			etags[r.URL.Path] = `"etag-updated"`
			w.Header().Set("ETag", `"etag-updated"`)
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete:
			if r.Header.Get("If-Match") != etags[r.URL.Path] {
				w.WriteHeader(http.StatusPreconditionFailed)
				return
			}
			delete(events, r.URL.Path)
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	t.Cleanup(fake.Close)

	server, repo, database, runID, _ := integrationCallHarness(t, "synthetic-github-token")
	server.SetApprovalEnforcer(&stubIntegrationApprover{})
	server.SetHTTPClient(fake.Client())
	server.SetCalDAVTestEndpoint(fake.URL)

	// Endpoint with email '@' and '%40' in path canonicalizes cleanly.
	if canon, _, _, err := repository.CanonicalCalDAVEndpoint("https://caldav.example.com/dav/user%40example.com/"); err != nil || !strings.Contains(canon, "user%40example.com") {
		t.Fatalf("CanonicalCalDAVEndpoint with %%40 = (%q, %v)", canon, err)
	}
	conn, err := server.ConnectAccount(ctx, &turingv1.ConnectAccountRequest{
		Provider:            turingv1.IntegrationProvider_INTEGRATION_PROVIDER_CALDAV,
		DisplayName:         "Discovery CalDAV",
		AccountLabel:        calUser,
		Endpoint:            "https://caldav.example.com/dav/user@example.com",
		Credential:          calPass,
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatalf("ConnectAccount CalDAV with '@' path: %v", err)
	}

	allCalDAV := []string{
		"caldav.list_calendars", "caldav.list_events", "caldav.get_event",
		"caldav.create_event", "caldav.update_event", "caldav.delete_event",
	}
	qualified := make([]string, len(allCalDAV))
	for i, name := range allCalDAV {
		qualified[i] = "integrations/" + name
		policy := "approval_required"
		if i < 3 {
			policy = "safe"
		}
		_ = repo.UpsertTools(ctx, []repository.DiscoveredTool{{ServerName: "integrations", ToolName: name, SchemaJSON: `{}`, Policy: policy}})
		_ = repo.SetToolPolicyByName(ctx, "integrations", name, policy)
	}
	endpoints, err := repo.IntegrationEndpointsForTools(ctx, qualified)
	if err != nil || len(endpoints) != 1 {
		t.Fatalf("endpoints = %+v, err=%v", endpoints, err)
	}
	configureHarnessTool(t, repo, database, runID, "caldav.list_calendars", endpoints)
	_, _ = database.ExecContext(ctx, `UPDATE run_egress_decisions SET selected_tools_json = '["integrations/caldav.list_calendars","integrations/caldav.list_events","integrations/caldav.get_event","integrations/caldav.create_event","integrations/caldav.update_event","integrations/caldav.delete_event"]' WHERE run_id = ?`, runID)

	// 1. Standard CalDAV discovery finds calendar under calendar-home-set!
	listCalArgs, _ := structpb.NewStruct(map[string]any{"connection_id": conn.GetConnectionId()})
	calRes, err := server.CallIntegrationTool(ctx, &turingv1.CallIntegrationToolRequest{
		RunId: runID, ToolName: "caldav.list_calendars", Args: listCalArgs,
	})
	if err != nil || !strings.Contains(calRes.GetResult().GetFields()["content"].GetStringValue(), "Discovered Calendar") {
		t.Fatalf("CalDAV discovery failed: %v %v", calRes, err)
	}

	// 2. VALARM does not clobber event description; TZID & all_day parsed; unknown CLASS treated as private + records flow taint!
	getRichArgs, _ := structpb.NewStruct(map[string]any{"connection_id": conn.GetConnectionId(), "event_href": "/dav/user@example.com/cal/rich-1.ics"})
	richRes, err := server.CallIntegrationTool(ctx, &turingv1.CallIntegrationToolRequest{
		RunId: runID, ToolName: "caldav.get_event", Args: getRichArgs,
	})
	if err != nil {
		t.Fatalf("get rich event: %v", err)
	}
	richOut := richRes.GetResult().GetFields()["content"].GetStringValue()
	if !strings.Contains(richOut, "Original private event details") || strings.Contains(richOut, "Alarm reminder text") ||
		!strings.Contains(richOut, `"timezone":"America/Los_Angeles"`) || !strings.Contains(richOut, `"private":true`) {
		t.Fatalf("unexpected rich event output: %s", richOut)
	}
	taints, err := repo.EffectiveRunFlowTaints(ctx, runID)
	if err != nil || !slices.Contains(taints, "local_only_memory") {
		t.Fatalf("expected local_only_memory flow taint after reading private CalDAV event: taints=%v err=%v", taints, err)
	}

	getAllDayArgs, _ := structpb.NewStruct(map[string]any{"connection_id": conn.GetConnectionId(), "event_href": "/dav/user@example.com/cal/allday.ics"})
	allDayRes, err := server.CallIntegrationTool(ctx, &turingv1.CallIntegrationToolRequest{
		RunId: runID, ToolName: "caldav.get_event", Args: getAllDayArgs,
	})
	if err != nil || !strings.Contains(allDayRes.GetResult().GetFields()["content"].GetStringValue(), `"all_day":true`) {
		t.Fatalf("unexpected all-day event output: %v %v", allDayRes, err)
	}

	// 3. update_event WITHOUT optional fields preserves RRULE, ATTENDEE, ORGANIZER, VALARM, DESCRIPTION, LOCATION, and CLASS!
	updArgs, _ := structpb.NewStruct(map[string]any{
		"connection_id": conn.GetConnectionId(),
		"event_href":    "/dav/user@example.com/cal/rich-1.ics",
		"etag":          `"etag-rich-1"`,
		"summary":       "Rescheduled Doctor Visit",
		"start":         "2027-01-05T11:00:00Z",
		"end":           "2027-01-05T12:00:00Z",
	})
	if _, err := server.CallIntegrationTool(ctx, &turingv1.CallIntegrationToolRequest{
		RunId: runID, ApprovalId: "appr_patch", ToolName: "caldav.update_event", Args: updArgs,
	}); err != nil {
		t.Fatalf("update_event patch: %v", err)
	}
	mu.Lock()
	patchedICS := events["/dav/user@example.com/cal/rich-1.ics"]
	mu.Unlock()
	for _, mustKeep := range []string{
		"SUMMARY:Rescheduled Doctor Visit",
		"CLASS:X-CUSTOM-CONFIDENTIAL",
		"RRULE:FREQ=WEEKLY;COUNT=4",
		"ORGANIZER:mailto:doc@clinic.example",
		"ATTENDEE:mailto:owner@example.com",
		"BEGIN:VALARM",
		"Original private event details",
		"LOCATION:Suite 10",
	} {
		if !strings.Contains(patchedICS, mustKeep) {
			t.Fatalf("update_event lost %q in patched ICS:\n%s", mustKeep, patchedICS)
		}
	}

	// 4. create_event WITHOUT uid generates @turing.local href, which get/update/delete all accept!
	autoCreateArgs, _ := structpb.NewStruct(map[string]any{
		"connection_id": conn.GetConnectionId(),
		"calendar_href": "/dav/user@example.com/cal/",
		"summary":       "Auto UID Event",
		"start":         "2027-01-06T10:00:00Z",
		"end":           "2027-01-06T11:00:00Z",
	})
	autoRes, err := server.CallIntegrationTool(ctx, &turingv1.CallIntegrationToolRequest{
		RunId: runID, ApprovalId: "appr_auto_create", ToolName: "caldav.create_event", Args: autoCreateArgs,
	})
	if err != nil {
		t.Fatalf("auto create_event: %v", err)
	}
	autoOut := autoRes.GetResult().GetFields()["content"].GetStringValue()
	idx := strings.Index(autoOut, `"/dav/user@example.com/cal/`)
	if idx < 0 {
		t.Fatalf("missing href in auto create output: %s", autoOut)
	}
	endIdx := strings.Index(autoOut[idx+1:], `"`)
	autoHref := autoOut[idx+1 : idx+1+endIdx]
	if !strings.Contains(autoHref, "@turing.local.ics") {
		t.Fatalf("expected @turing.local.ics href, got %q", autoHref)
	}
	getAutoArgs, _ := structpb.NewStruct(map[string]any{"connection_id": conn.GetConnectionId(), "event_href": autoHref})
	if _, err := server.CallIntegrationTool(ctx, &turingv1.CallIntegrationToolRequest{
		RunId: runID, ToolName: "caldav.get_event", Args: getAutoArgs,
	}); err != nil {
		t.Fatalf("get_event on auto-created @turing.local href %q failed: %v", autoHref, err)
	}
	delAutoArgs, _ := structpb.NewStruct(map[string]any{"connection_id": conn.GetConnectionId(), "event_href": autoHref, "etag": `"etag-auto-1"`})
	if _, err := server.CallIntegrationTool(ctx, &turingv1.CallIntegrationToolRequest{
		RunId: runID, ApprovalId: "appr_auto_del", ToolName: "caldav.delete_event", Args: delAutoArgs,
	}); err != nil {
		t.Fatalf("delete_event on auto-created @turing.local href %q failed: %v", autoHref, err)
	}

	// 5. Remote-model list_events withholds private event titles too!
	_, _ = database.ExecContext(ctx, `UPDATE run_egress_decisions SET provider = 'openai_compatible', endpoint = 'https://api.openai.com/v1', endpoint_host = 'api.openai.com' WHERE run_id = ?`, runID)
	listEvArgs, _ := structpb.NewStruct(map[string]any{"connection_id": conn.GetConnectionId(), "calendar_href": "/dav/user@example.com/cal/"})
	remListRes, err := server.CallIntegrationTool(ctx, &turingv1.CallIntegrationToolRequest{
		RunId: runID, ToolName: "caldav.list_events", Args: listEvArgs,
	})
	if err != nil {
		t.Fatalf("remote list_events: %v", err)
	}
	remOut := remListRes.GetResult().GetFields()["content"].GetStringValue()
	if strings.Contains(remOut, "Rescheduled Doctor Visit") || !strings.Contains(remOut, privateEventWithheldMarker) || !strings.Contains(remOut, "Holiday") {
		t.Fatalf("remote list_events did not withhold private title properly: %s", remOut)
	}
}
