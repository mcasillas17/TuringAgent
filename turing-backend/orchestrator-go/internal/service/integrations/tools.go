package integrations

import (
	"context"
	"fmt"
	"strings"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	toolpolicy "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/tools"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

type integrationTool struct {
	provider    string
	name        string
	description string
	readOnly    bool
	schema      map[string]any
}

var githubTools = []integrationTool{
	{provider: "github", name: "github.list_issues", description: fmt.Sprintf("List the issues and pull requests in a GitHub repository, one page per call: at most %d rows, each a summary without its body (read a body with github.get_issue). "+
		"A result ends with either next, the page and limit to call with to read the following page, or complete when there is no next page. "+
		"The limit in next is the page size this call actually used, and page counts pages of that size, so pass both unchanged", rowsPerFrame), readOnly: true, schema: objectSchema([]string{"connection_id", "owner", "repo"}, map[string]any{
		"connection_id": stringSchema("Connected GitHub account id"), "owner": stringSchema("Repository owner"), "repo": stringSchema("Repository name"),
		"state": map[string]any{"type": "string", "enum": []any{"open", "closed", "all"}},
		"limit": map[string]any{"type": "integer", "minimum": 1, "maximum": maxListLimit, "description": fmt.Sprintf("Rows per page, default %d; a call returns at most %d, so a larger limit is read as %d", rowsPerFrame, rowsPerFrame, rowsPerFrame)},
		"page":  map[string]any{"type": "integer", "minimum": 1, "maximum": maxListPage, "description": "Page to read, counted in pages of limit rows, default 1"},
	})},
	{provider: "github", name: "github.get_issue", description: "Get one GitHub issue or pull request: the fields a list shows and one bounded slice of its body starting at body_offset (default 0). " +
		"A result includes body_offset, body_total_bytes, and body_revision, and ends with either next (body_offset and body_revision to pass to read the following slice, also named by next_body_offset) or complete when no body bytes remain. " +
		"Any call with a nonzero body_offset must pass the body_revision from the first slice; if the body changed between slices, the call returns body_changed and you must read again from body_offset 0", readOnly: true, schema: objectSchema([]string{"connection_id", "owner", "repo", "issue_number"}, map[string]any{
		"connection_id": stringSchema("Connected GitHub account id"),
		"owner":         stringSchema("Repository owner"),
		"repo":          stringSchema("Repository name"),
		"issue_number":  map[string]any{"type": "integer", "minimum": 1},
		"body_offset":   map[string]any{"type": "integer", "minimum": 0, "maximum": maxBodyOffset, "description": "Raw UTF-8 byte offset in the body to start this slice from, default 0"},
		"body_revision": stringSchema("SHA-256 body_revision returned by the first slice; required when body_offset is nonzero"),
	})},
	{provider: "github", name: "github.get_file", description: "Get a file from a GitHub repository", readOnly: true, schema: objectSchema([]string{"connection_id", "owner", "repo", "path"}, map[string]any{
		"connection_id": stringSchema("Connected GitHub account id"), "owner": stringSchema("Repository owner"), "repo": stringSchema("Repository name"), "path": stringSchema("Repository-relative path"), "ref": stringSchema("Optional branch, tag, or commit"),
	})},
	{provider: "github", name: "github.create_comment", description: "Create a comment on a GitHub issue", schema: objectSchema([]string{"connection_id", "owner", "repo", "issue_number", "body"}, map[string]any{
		"connection_id": stringSchema("Connected GitHub account id"), "owner": stringSchema("Repository owner"), "repo": stringSchema("Repository name"), "issue_number": map[string]any{"type": "integer", "minimum": 1}, "body": stringSchema("Complete comment body"),
	})},
}

var gmailTools = []integrationTool{
	{provider: "google_workspace", name: "gmail.list_messages", description: fmt.Sprintf("List Gmail messages in a connected Google account, one bounded page per call (at most %d header/snippet summaries without full bodies; read a message body with gmail.get_message)", mailRowsPerFrame), readOnly: true, schema: objectSchema([]string{"connection_id"}, map[string]any{
		"connection_id": stringSchema("Connected Google (Gmail) account id"),
		"query":         stringSchema("Optional Gmail search query (for example 'is:unread in:inbox')"),
		"label_ids":     map[string]any{"type": "array", "maxItems": maxMailListedLabels, "items": map[string]any{"type": "string"}, "description": "Optional Gmail label IDs to filter by (for example ['INBOX'])"},
		"limit":         map[string]any{"type": "integer", "minimum": 1, "maximum": mailRowsPerFrame, "description": fmt.Sprintf("Messages per page (1..%d)", mailRowsPerFrame)},
		"page_token":    stringSchema("Optional next_page_token returned by a prior gmail.list_messages call"),
	})},
	{provider: "google_workspace", name: "gmail.get_message", description: "Read one Gmail message by message_id: headers and decoded text body, framed as untrusted data and cut visibly where it does not fit", readOnly: true, schema: objectSchema([]string{"connection_id", "message_id"}, map[string]any{
		"connection_id": stringSchema("Connected Google (Gmail) account id"),
		"message_id":    stringSchema("Gmail message id returned by gmail.list_messages"),
	})},
	{provider: "google_workspace", name: "gmail.create_draft", description: "Create a Gmail draft reply or email without sending it (requires approval; never auto-sends)", readOnly: false, schema: objectSchema([]string{"connection_id", "to", "subject", "body"}, map[string]any{
		"connection_id": stringSchema("Connected Google (Gmail) account id"),
		"to":            stringSchema("Recipient email address(es) in RFC 5322 format"),
		"cc":            stringSchema("Optional CC recipient email address(es)"),
		"subject":       stringSchema("Email subject line"),
		"body":          stringSchema("Plain-text draft message body"),
		"thread_id":     stringSchema("Optional Gmail thread_id to attach the draft to"),
		"in_reply_to":   stringSchema("Optional Message-ID header of the message being replied to"),
	})},
}

var imapTools = []integrationTool{
	{provider: "imap", name: "imap.list_messages", description: fmt.Sprintf("List messages in a connected IMAP mailbox read-only over TLS (at most %d header summaries per page, newest first; read a body with imap.get_message)", mailRowsPerFrame), readOnly: true, schema: objectSchema([]string{"connection_id"}, map[string]any{
		"connection_id": stringSchema("Connected Mail (IMAP) account id"),
		"mailbox":       stringSchema("Optional mailbox folder name, default INBOX"),
		"query":         stringSchema("Optional IMAP text search filter"),
		"limit":         map[string]any{"type": "integer", "minimum": 1, "maximum": mailRowsPerFrame, "description": fmt.Sprintf("Messages per page (1..%d)", mailRowsPerFrame)},
		"page":          map[string]any{"type": "integer", "minimum": 1, "description": "Page number starting at 1"},
	})},
	{provider: "imap", name: "imap.get_message", description: "Read one IMAP message by UID read-only over TLS (BODY.PEEK[]): headers and decoded text body, framed as untrusted data", readOnly: true, schema: objectSchema([]string{"connection_id", "uid"}, map[string]any{
		"connection_id": stringSchema("Connected Mail (IMAP) account id"),
		"uid":           map[string]any{"type": "integer", "minimum": 1, "description": "IMAP message UID returned by imap.list_messages"},
		"mailbox":       stringSchema("Optional mailbox folder name, default INBOX"),
	})},
}

var caldavTools = []integrationTool{
	{provider: "caldav", name: "caldav.list_calendars", description: "List calendars in a connected CalDAV account over HTTPS (href, display_name, ctag, read_only)", readOnly: true, schema: objectSchema([]string{"connection_id"}, map[string]any{
		"connection_id":  stringSchema("Connected Calendar (CalDAV) account id"),
		"principal_path": stringSchema("Optional same-origin CalDAV home-set path (starts with '/')"),
	})},
	{provider: "caldav", name: "caldav.list_events", description: fmt.Sprintf("List calendar events in a connected CalDAV calendar over HTTPS (at most %d bounded summaries per call without full descriptions; read full details with caldav.get_event)", caldavRowsPerFrame), readOnly: true, schema: objectSchema([]string{"connection_id", "calendar_href"}, map[string]any{
		"connection_id": stringSchema("Connected Calendar (CalDAV) account id"),
		"calendar_href": stringSchema("Same-origin calendar href returned by caldav.list_calendars"),
		"start":         stringSchema("Optional RFC 3339 start bound (UTC, for example 2026-12-31T00:00:00Z)"),
		"end":           stringSchema("Optional RFC 3339 end bound (UTC, for example 2027-01-07T00:00:00Z)"),
		"limit":         map[string]any{"type": "integer", "minimum": 1, "maximum": caldavRowsPerFrame, "description": fmt.Sprintf("Events to return (1..%d)", caldavRowsPerFrame)},
	})},
	{provider: "caldav", name: "caldav.get_event", description: "Read one CalDAV event by event_href with its ETag and full details, framed as untrusted data (private CLASS:PRIVATE/CONFIDENTIAL events respect local_only sensitivity)", readOnly: true, schema: objectSchema([]string{"connection_id", "event_href"}, map[string]any{
		"connection_id": stringSchema("Connected Calendar (CalDAV) account id"),
		"event_href":    stringSchema("Same-origin event href returned by caldav.list_events"),
	})},
	{provider: "caldav", name: "caldav.create_event", description: "Create a new CalDAV event with If-None-Match: * precondition (requires explicit approval with argument-bound preview)", readOnly: false, schema: objectSchema([]string{"connection_id", "calendar_href", "summary", "start", "end"}, map[string]any{
		"connection_id": stringSchema("Connected Calendar (CalDAV) account id"),
		"calendar_href": stringSchema("Same-origin calendar href returned by caldav.list_calendars"),
		"uid":           stringSchema("Optional stable event UID (server generates one when omitted)"),
		"summary":       stringSchema("Event title/summary"),
		"start":         stringSchema("Event start timestamp in RFC 3339 format"),
		"end":           stringSchema("Event end timestamp in RFC 3339 format"),
		"description":   stringSchema("Optional event description"),
		"location":      stringSchema("Optional event location"),
		"class":         map[string]any{"type": "string", "enum": []any{"PUBLIC", "PRIVATE", "CONFIDENTIAL"}, "description": "Optional RFC 5545 event visibility class"},
	})},
	{provider: "caldav", name: "caldav.update_event", description: "Update an existing CalDAV event guarded by If-Match ETag precondition (requires approval; ETag conflict fails safely without overwriting)", readOnly: false, schema: objectSchema([]string{"connection_id", "event_href", "etag", "summary", "start", "end"}, map[string]any{
		"connection_id": stringSchema("Connected Calendar (CalDAV) account id"),
		"event_href":    stringSchema("Same-origin event href returned by caldav.list_events or caldav.get_event"),
		"etag":          stringSchema("Exact ETag returned by caldav.get_event / caldav.list_events; sent as If-Match"),
		"uid":           stringSchema("Optional event UID (derived from existing/href when omitted)"),
		"summary":       stringSchema("Updated event title/summary"),
		"start":         stringSchema("Updated start timestamp in RFC 3339 format"),
		"end":           stringSchema("Updated end timestamp in RFC 3339 format"),
		"description":   stringSchema("Optional updated event description"),
		"location":      stringSchema("Optional updated event location"),
		"class":         map[string]any{"type": "string", "enum": []any{"PUBLIC", "PRIVATE", "CONFIDENTIAL"}, "description": "Optional RFC 5545 event visibility class"},
	})},
	{provider: "caldav", name: "caldav.delete_event", description: "Delete an existing CalDAV event guarded by If-Match ETag precondition (requires approval; ETag conflict fails safely)", readOnly: false, schema: objectSchema([]string{"connection_id", "event_href", "etag"}, map[string]any{
		"connection_id": stringSchema("Connected Calendar (CalDAV) account id"),
		"event_href":    stringSchema("Same-origin event href returned by caldav.list_events or caldav.get_event"),
		"etag":          stringSchema("Exact ETag returned by caldav.get_event / caldav.list_events; sent as If-Match"),
	})},
}

var notionTools = []integrationTool{
	{provider: "notion", name: "notion.search", description: fmt.Sprintf("Search Notion pages and databases explicitly shared with your integration (at most %d bounded rows per call; unshared content is unreachable)", notionRowsPerFrame), readOnly: true, schema: objectSchema([]string{"connection_id"}, map[string]any{
		"connection_id": stringSchema("Connected Notion account id"),
		"query":         stringSchema("Optional search text"),
		"filter":        map[string]any{"type": "string", "enum": []any{"page", "database"}, "description": "Optional object type filter"},
		"limit":         map[string]any{"type": "integer", "minimum": 1, "maximum": notionRowsPerFrame, "description": fmt.Sprintf("Rows per page (1..%d)", notionRowsPerFrame)},
		"start_cursor":  stringSchema("Optional pagination cursor returned by a prior notion.search call"),
	})},
	{provider: "notion", name: "notion.get_page", description: "Read one shared Notion page and a bounded slice of its blocks by page_id, framed as untrusted data (unshared pages fail closed)", readOnly: true, schema: objectSchema([]string{"connection_id", "page_id"}, map[string]any{
		"connection_id": stringSchema("Connected Notion account id"),
		"page_id":       stringSchema("Shared Notion page UUID returned by notion.search"),
		"start_cursor":  stringSchema("Optional block pagination cursor"),
		"max_blocks":    map[string]any{"type": "integer", "minimum": 1, "maximum": maxNotionBlocksPerCall, "description": fmt.Sprintf("Blocks to read (1..%d)", maxNotionBlocksPerCall)},
	})},
	{provider: "notion", name: "notion.create_page", description: "Create a new child Notion page under an explicitly shared parent_page_id (requires approval with argument-bound preview)", readOnly: false, schema: objectSchema([]string{"connection_id", "parent_page_id", "title"}, map[string]any{
		"connection_id":  stringSchema("Connected Notion account id"),
		"parent_page_id": stringSchema("Shared parent Notion page UUID"),
		"title":          stringSchema("Title for the new Notion page"),
		"content":        stringSchema("Optional plain-text body paragraphs for the new page"),
	})},
	{provider: "notion", name: "notion.update_page", description: "Update a shared Notion page's title or archived state (requires approval with argument-bound preview)", readOnly: false, schema: objectSchema([]string{"connection_id", "page_id"}, map[string]any{
		"connection_id": stringSchema("Connected Notion account id"),
		"page_id":       stringSchema("Shared Notion page UUID"),
		"title":         stringSchema("Optional replacement page title"),
		"archived":      map[string]any{"type": "boolean", "description": "Optional archive toggle"},
	})},
	{provider: "notion", name: "notion.append_blocks", description: "Append bounded content blocks to a shared Notion page (requires approval with argument-bound preview)", readOnly: false, schema: objectSchema([]string{"connection_id", "page_id", "blocks"}, map[string]any{
		"connection_id": stringSchema("Connected Notion account id"),
		"page_id":       stringSchema("Shared Notion page UUID"),
		"blocks": map[string]any{
			"type":     "array",
			"minItems": 1,
			"maxItems": maxNotionAppendBlocks,
			"items": map[string]any{
				"type":                 "object",
				"additionalProperties": false,
				"required":             []any{"type", "text"},
				"properties": map[string]any{
					"type": map[string]any{"type": "string", "enum": []any{"paragraph", "heading_1", "heading_2", "heading_3", "bulleted_list_item", "numbered_list_item", "to_do", "quote"}},
					"text": stringSchema("Plain-text block content"),
				},
			},
			"description": fmt.Sprintf("1..%d blocks to append", maxNotionAppendBlocks),
		},
	})},
}

var providerToolSets = []struct {
	provider string
	tools    []integrationTool
}{
	{provider: "github", tools: githubTools},
	{provider: "google_workspace", tools: gmailTools},
	{provider: "imap", tools: imapTools},
	{provider: "caldav", tools: caldavTools},
	{provider: "notion", tools: notionTools},
}

func objectSchema(required []string, properties map[string]any) map[string]any {
	requiredValues := make([]any, len(required))
	for index, value := range required {
		requiredValues[index] = value
	}
	return map[string]any{"type": "object", "additionalProperties": false, "required": requiredValues, "properties": properties}
}
func stringSchema(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

func lookupIntegrationTool(name string) (integrationTool, bool) {
	for _, set := range providerToolSets {
		for _, tool := range set.tools {
			if tool.name == name {
				return tool, true
			}
		}
	}
	return integrationTool{}, false
}

func (s *Server) ListIntegrationTools(ctx context.Context, _ *turingv1.ListIntegrationToolsRequest) (*turingv1.ListIntegrationToolsResponse, error) {
	// Keyless installs are the modal case. Discovery must remain available.
	if s.sealer == nil {
		return &turingv1.ListIntegrationToolsResponse{Tools: []*turingv1.IntegrationToolDescriptor{}}, nil
	}
	connections, err := s.repo.ListConnections(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "list integration tools failed")
	}
	liveByProvider := map[string][]repository.Connection{}
	for _, connection := range connections {
		if connection.Status != repository.ConnectionStatusConnected || !s.sealer.SealedWithThisKey(connection.CredentialHeader) {
			continue
		}
		allowed, err := s.repo.ConnectorAllowsDispatch(ctx, connection.ConnectionID)
		if err != nil {
			return nil, status.Error(codes.Internal, "list integration tools failed")
		}
		if !allowed {
			continue
		}
		switch connection.Provider {
		case "imap":
			if !repository.IMAPConnectionHasToolConsent(connection.GrantedScopes) {
				continue
			}
			if _, _, _, epErr := repository.CanonicalIMAPEndpoint(connection.Endpoint); epErr != nil {
				continue
			}
		case "caldav":
			if !repository.CalDAVConnectionHasToolConsent(connection.GrantedScopes) {
				continue
			}
			if _, _, _, epErr := repository.CanonicalCalDAVEndpoint(connection.Endpoint); epErr != nil {
				continue
			}
		case "notion":
			if !repository.NotionConnectionHasToolConsent(connection.GrantedScopes) {
				continue
			}
		}
		liveByProvider[connection.Provider] = append(liveByProvider[connection.Provider], connection)
	}
	response := &turingv1.ListIntegrationToolsResponse{Tools: make([]*turingv1.IntegrationToolDescriptor, 0)}
	for _, set := range providerToolSets {
		live := liveByProvider[set.provider]
		if len(live) == 0 {
			continue
		}
		pairs := make([]string, len(live))
		for index, connection := range live {
			pairs[index] = fmt.Sprintf("(%s, %s)", connection.ConnectionID, connection.DisplayName)
		}
		suffix := ". Available connections: " + strings.Join(pairs, ", ")
		for _, tool := range set.tools {
			available, err := s.repo.PseudoServerToolAvailable(ctx, "integrations", tool.name)
			if err != nil {
				return nil, status.Error(codes.Internal, "list integration tools failed")
			}
			if !available {
				continue
			}
			schema, err := structpb.NewStruct(tool.schema)
			if err != nil {
				return nil, status.Error(codes.Internal, "build integration tool schema failed")
			}
			policy, found, err := s.repo.PseudoServerToolPolicy(ctx, "integrations", tool.name)
			if err != nil {
				return nil, status.Error(codes.Internal, "list integration tools failed")
			}
			if !found {
				policy = "approval_required"
			}
			response.Tools = append(response.Tools, &turingv1.IntegrationToolDescriptor{
				ToolName: tool.name, Description: tool.description + suffix, Schema: schema,
				ReadOnly: toolpolicy.ToolReadOnly("integrations", tool.name), Policy: toolpolicy.ProtoFor(policy),
			})
		}
	}
	return response, nil
}
