package integrations

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

func runFakeIMAPServerWithExists(t *testing.T, serverConn net.Conn, wantUser, wantPass string, existsCount int, commands *[]string, mu *sync.Mutex) {
	t.Helper()
	defer func() { _ = serverConn.Close() }()
	_, _ = io.WriteString(serverConn, "* OK [CAPABILITY IMAP4rev1] Fake IMAPS ready\r\n")
	br := bufio.NewReader(serverConn)

	hdr1 := "From: Bob <bob@example.com>\r\nTo: Owner <owner@example.com>\r\nSubject: Invoice " + wantPass + "\r\nDate: Thu, 31 Dec 2026 08:00:00 +0000\r\nMessage-ID: <imap1@example.com>\r\n"
	full1 := hdr1 + "Content-Type: text/plain; charset=\"utf-8\"\r\n\r\nPlease review invoice #99. Secret echo: " + wantPass + "\r\n"

	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		parts := strings.SplitN(line, " ", 2)
		if len(parts) < 2 {
			continue
		}
		tag, cmd := parts[0], parts[1]
		mu.Lock()
		*commands = append(*commands, cmd)
		mu.Unlock()
		upper := strings.ToUpper(cmd)
		switch {
		case strings.HasPrefix(upper, "LOGIN "):
			if strings.Contains(cmd, wantUser) && strings.Contains(cmd, wantPass) {
				_, _ = io.WriteString(serverConn, tag+" OK LOGIN completed\r\n")
			} else {
				_, _ = io.WriteString(serverConn, tag+" NO invalid credentials\r\n")
			}
		case strings.HasPrefix(upper, "EXAMINE "):
			_, _ = fmt.Fprintf(serverConn, "* %d EXISTS\r\n%s OK [READ-ONLY] EXAMINE completed\r\n", existsCount, tag)
		case strings.HasPrefix(upper, "FETCH ") && strings.Contains(upper, "BODY.PEEK[HEADER"):
			_, _ = fmt.Fprintf(serverConn, "* %d FETCH (UID 101 BODY[HEADER.FIELDS (FROM TO SUBJECT DATE MESSAGE-ID)] {%d}\r\n%s)\r\n%s OK FETCH completed\r\n", existsCount, len(hdr1), hdr1, tag)
		case strings.HasPrefix(upper, "UID SEARCH"):
			_, _ = io.WriteString(serverConn, "* SEARCH 101\r\n"+tag+" OK SEARCH completed\r\n")
		case strings.HasPrefix(upper, "UID FETCH 101 (BODY.PEEK[HEADER"):
			_, _ = fmt.Fprintf(serverConn, "* 1 FETCH (UID 101 BODY[HEADER.FIELDS (FROM TO SUBJECT DATE MESSAGE-ID)] {%d}\r\n%s)\r\n%s OK FETCH completed\r\n", len(hdr1), hdr1, tag)
		case strings.HasPrefix(upper, "UID FETCH 101 (BODY.PEEK[]"):
			_, _ = fmt.Fprintf(serverConn, "* 1 FETCH (UID 101 BODY[]<0> {%d}\r\n%s)\r\n%s OK FETCH completed\r\n", len(full1), full1, tag)
		case upper == "LOGOUT":
			_, _ = io.WriteString(serverConn, "* BYE logging out\r\n"+tag+" OK LOGOUT completed\r\n")
			return
		default:
			_, _ = io.WriteString(serverConn, tag+" BAD unsupported command\r\n")
		}
	}
}

func runFakeIMAPServer(t *testing.T, serverConn net.Conn, wantUser, wantPass string, commands *[]string, mu *sync.Mutex) {
	runFakeIMAPServerWithExists(t, serverConn, wantUser, wantPass, 1, commands, mu)
}

func TestIMAPReadOnlyToolsExaminePeekRedactionAndEgressDisclosure(t *testing.T) {
	ctx := context.Background()
	const (
		imapUser = "owner@example.com"
		imapPass = "app-pass-imap-secret-5555"
	)

	server, repo, database, runID, _ := integrationCallHarness(t, "synthetic-github-token")

	// Connecting IMAP without account_label or endpoint fails cleanly.
	if _, err := server.ConnectAccount(ctx, &turingv1.ConnectAccountRequest{
		Provider:            turingv1.IntegrationProvider_INTEGRATION_PROVIDER_IMAP,
		DisplayName:         "Bad IMAP",
		Credential:          imapPass,
		ConsentAcknowledged: true,
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("IMAP without account/endpoint err = %v, want InvalidArgument", err)
	}

	conn, err := server.ConnectAccount(ctx, &turingv1.ConnectAccountRequest{
		Provider:            turingv1.IntegrationProvider_INTEGRATION_PROVIDER_IMAP,
		DisplayName:         "Fastmail IMAP",
		AccountLabel:        imapUser,
		Endpoint:            "imap.example.com",
		Credential:          imapPass,
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatalf("ConnectAccount IMAP: %v", err)
	}
	if conn.GetEndpoint() != "imap.example.com:993" {
		t.Fatalf("canonical IMAP endpoint = %q, want imap.example.com:993", conn.GetEndpoint())
	}

	var mu sync.Mutex
	var commands []string
	server.SetIMAPDialer(func(_ context.Context, hostPort, serverName string) (net.Conn, error) {
		if hostPort != "imap.example.com:993" || serverName != "imap.example.com" {
			return nil, fmt.Errorf("unexpected IMAP dial target %s (%s)", hostPort, serverName)
		}
		clientConn, serverConn := net.Pipe()
		go runFakeIMAPServer(t, serverConn, imapUser, imapPass, &commands, &mu)
		return clientConn, nil
	})

	for _, toolName := range []string{"imap.list_messages", "imap.get_message"} {
		if err := repo.UpsertTools(ctx, []repository.DiscoveredTool{{
			ServerName: "integrations", ToolName: toolName, SchemaJSON: `{}`, Policy: "safe",
		}}); err != nil {
			t.Fatal(err)
		}
	}
	endpoints, err := repo.IntegrationEndpointsForTools(ctx, []string{"integrations/imap.list_messages", "integrations/imap.get_message"})
	if err != nil || len(endpoints) != 1 || endpoints[0].Endpoint != "imaps://imap.example.com:993" || endpoints[0].EndpointHost != "imap.example.com" {
		t.Fatalf("IMAP egress endpoints = %+v, err=%v", endpoints, err)
	}
	configureHarnessTool(t, repo, database, runID, "imap.list_messages", endpoints)
	if _, err := database.ExecContext(ctx, `
		UPDATE run_egress_decisions
		SET selected_tools_json = '["integrations/imap.list_messages","integrations/imap.get_message"]'
		WHERE run_id = ?
	`, runID); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetToolPolicyByName(ctx, "integrations", "imap.list_messages", "safe"); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetToolPolicyByName(ctx, "integrations", "imap.get_message", "safe"); err != nil {
		t.Fatal(err)
	}

	// 1. imap.list_messages
	listArgs, _ := structpb.NewStruct(map[string]any{"connection_id": conn.GetConnectionId(), "limit": 5})
	listRes, err := server.CallIntegrationTool(ctx, &turingv1.CallIntegrationToolRequest{
		RunId: runID, ToolName: "imap.list_messages", Args: listArgs,
	})
	if err != nil {
		t.Fatalf("imap.list_messages: %v", err)
	}
	listOut := listRes.GetResult().GetFields()["content"].GetStringValue()
	if !strings.Contains(listOut, "MAIL_MESSAGE") || !strings.Contains(listOut, `"id":"101"`) || !strings.Contains(listOut, "Bob") {
		t.Fatalf("unexpected imap.list_messages output: %s", listOut)
	}
	if strings.Contains(listOut, imapPass) {
		t.Fatalf("imap.list_messages leaked app password: %s", listOut)
	}

	// 2. imap.get_message
	getArgs, _ := structpb.NewStruct(map[string]any{"connection_id": conn.GetConnectionId(), "uid": 101})
	getRes, err := server.CallIntegrationTool(ctx, &turingv1.CallIntegrationToolRequest{
		RunId: runID, ToolName: "imap.get_message", Args: getArgs,
	})
	if err != nil {
		t.Fatalf("imap.get_message: %v", err)
	}
	getOut := getRes.GetResult().GetFields()["content"].GetStringValue()
	if !strings.Contains(getOut, "MAIL_MESSAGE") || !strings.Contains(getOut, "Please review invoice #99.") {
		t.Fatalf("unexpected imap.get_message output: %s", getOut)
	}
	if strings.Contains(getOut, imapPass) {
		t.Fatalf("imap.get_message leaked app password: %s", getOut)
	}

	// Verify strictly read-only IMAP commands (EXAMINE + BODY.PEEK; never SELECT/STORE/EXPUNGE/DELETE).
	mu.Lock()
	cmds := append([]string(nil), commands...)
	mu.Unlock()
	var sawExamine bool
	for _, cmd := range cmds {
		upper := strings.ToUpper(cmd)
		if strings.HasPrefix(upper, "EXAMINE ") {
			sawExamine = true
		}
		for _, forbidden := range []string{"SELECT ", "STORE ", "EXPUNGE", "DELETE ", "APPEND "} {
			if strings.HasPrefix(upper, forbidden) {
				t.Fatalf("IMAP issued mutating command %q", cmd)
			}
		}
	}
	if !sawExamine {
		t.Fatalf("expected read-only EXAMINE command, got %v", cmds)
	}
}

func TestIMAPListHandlesTenThousandMessagesWithoutUIDSearchAll(t *testing.T) {
	ctx := context.Background()
	const (
		imapUser = "owner@example.com"
		imapPass = "app-pass-large-mailbox-1234"
	)
	server, repo, database, runID, _ := integrationCallHarness(t, "synthetic-github-token")
	conn, err := server.ConnectAccount(ctx, &turingv1.ConnectAccountRequest{
		Provider:            turingv1.IntegrationProvider_INTEGRATION_PROVIDER_IMAP,
		DisplayName:         "Large IMAP",
		AccountLabel:        imapUser,
		Endpoint:            "imap.large.example",
		Credential:          imapPass,
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var commands []string
	server.SetIMAPDialer(func(context.Context, string, string) (net.Conn, error) {
		c, s := net.Pipe()
		go runFakeIMAPServerWithExists(t, s, imapUser, imapPass, 10000, &commands, &mu)
		return c, nil
	})
	_ = repo.UpsertTools(ctx, []repository.DiscoveredTool{{
		ServerName: "integrations", ToolName: "imap.list_messages", SchemaJSON: `{}`, Policy: "safe",
	}})
	endpoints, _ := repo.IntegrationEndpointsForTools(ctx, []string{"integrations/imap.list_messages"})
	configureHarnessTool(t, repo, database, runID, "imap.list_messages", endpoints)
	_ = repo.SetToolPolicyByName(ctx, "integrations", "imap.list_messages", "safe")

	listArgs, _ := structpb.NewStruct(map[string]any{"connection_id": conn.GetConnectionId(), "limit": 5, "page": 1})
	res, err := server.CallIntegrationTool(ctx, &turingv1.CallIntegrationToolRequest{
		RunId: runID, ToolName: "imap.list_messages", Args: listArgs,
	})
	if err != nil {
		t.Fatalf("large mailbox imap.list_messages: %v", err)
	}
	out := res.GetResult().GetFields()["content"].GetStringValue()
	if !strings.Contains(out, `"next_page":2`) {
		t.Fatalf("expected next_page:2 on 10,000-message mailbox, got %s", out)
	}
	mu.Lock()
	defer mu.Unlock()
	var sawRangeFetch bool
	for _, cmd := range commands {
		upper := strings.ToUpper(cmd)
		if strings.HasPrefix(upper, "UID SEARCH ALL") {
			t.Fatalf("unfiltered list must not issue UID SEARCH ALL on large mailbox: %v", commands)
		}
		if strings.HasPrefix(upper, "FETCH 9996:10000 ") {
			sawRangeFetch = true
		}
	}
	if !sawRangeFetch {
		t.Fatalf("expected FETCH 9996:10000 sequence range, got %v", commands)
	}
}

func TestLegacyIMAPRowWithoutCurrentConsentStaysInert(t *testing.T) {
	ctx := context.Background()
	server, _, _ := newIntegrationServer(t)
	sealed, err := server.sealer.Seal([]byte(testCredential), []byte("legacy_imap_1"))
	if err != nil {
		t.Fatal(err)
	}
	// Seed an earlier-release IMAP row whose recorded consent predates imap.list_messages.
	if _, err := server.repo.CreateConnection(ctx, repository.NewConnection{
		ConnectionID:         "legacy_imap_1",
		Provider:             "imap",
		DisplayName:          "Legacy Mail",
		AccountLabel:         "old@example.com",
		Endpoint:             "imap.legacy.example:993",
		CredentialCiphertext: sealed,
		CredentialHint:       redact(testCredential),
		GrantedScopes:        []string{"Historical grant from an earlier release."},
	}); err != nil {
		t.Fatal(err)
	}
	tools, err := server.ListIntegrationTools(ctx, &turingv1.ListIntegrationToolsRequest{})
	if err != nil || len(tools.GetTools()) != 0 {
		t.Fatalf("legacy IMAP row without current consent must not activate tools: %+v, err=%v", tools, err)
	}
	endpoints, err := server.repo.IntegrationEndpointsForTools(ctx, []string{"integrations/imap.list_messages"})
	if err != nil || len(endpoints) != 0 {
		t.Fatalf("legacy IMAP row without current consent must not enter egress endpoints: %+v, err=%v", endpoints, err)
	}
	// Explicit local cleanup (Revoke + Delete) remains available.
	if _, err := server.RevokeConnection(ctx, &turingv1.RevokeConnectionRequest{ConnectionId: "legacy_imap_1"}); err != nil {
		t.Fatalf("revoke legacy IMAP: %v", err)
	}
	if _, err := server.DeleteConnection(ctx, &turingv1.DeleteConnectionRequest{ConnectionId: "legacy_imap_1"}); err != nil {
		t.Fatalf("delete legacy IMAP: %v", err)
	}
}
