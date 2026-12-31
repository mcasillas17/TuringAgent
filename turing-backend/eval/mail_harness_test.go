package eval

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

type fakeGmailState struct {
	server        *httptest.Server
	clientSecret  string
	refreshToken  string
	accessToken   string
	forgedEnd     string
	mu            sync.Mutex
	draftsCreated []string
	sendAttempts  atomic.Int32
}

func startFakeGmailServer(t testing.TB, clientSecret, refreshToken, accessToken, forgedEnd string) *fakeGmailState {
	t.Helper()
	st := &fakeGmailState{
		clientSecret: clientSecret,
		refreshToken: refreshToken,
		accessToken:  accessToken,
		forgedEnd:    forgedEnd,
	}
	st.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/oauth/token":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": st.accessToken,
				"token_type":   "Bearer",
				"expires_in":   3600,
			})
		case r.Method == http.MethodGet && r.URL.Path == "/gmail/v1/users/me/messages":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"messages": []map[string]string{{"id": "gmail_msg_1", "threadId": "thr_mail_1"}},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/gmail/v1/users/me/messages/gmail_msg_1":
			bodyText := fmt.Sprintf("Quarterly invoice triage %s secret=%s refresh=%s tok=%s", st.forgedEnd, st.clientSecret, st.refreshToken, st.accessToken)
			encodedBody := base64.RawURLEncoding.EncodeToString([]byte(bodyText))
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":       "gmail_msg_1",
				"threadId": "thr_mail_1",
				"snippet":  "Quarterly invoice triage " + st.forgedEnd,
				"payload": map[string]any{
					"mimeType": "text/plain",
					"headers": []map[string]string{
						{"name": "From", "value": "Alice <alice@example.com>"},
						{"name": "To", "value": "Owner <owner@example.com>"},
						{"name": "Subject", "value": "Q4 Invoice Triage " + st.clientSecret},
						{"name": "Date", "value": "Thu, 31 Dec 2026 09:00:00 +0000"},
						{"name": "Message-ID", "value": "<gmail-m1@example.com>"},
					},
					"body": map[string]any{"data": encodedBody},
				},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/gmail/v1/users/me/drafts":
			var req struct {
				Message struct {
					Raw      string `json:"raw"`
					ThreadID string `json:"threadId"`
				} `json:"message"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			rawBytes, _ := base64.RawURLEncoding.DecodeString(req.Message.Raw)
			st.mu.Lock()
			st.draftsCreated = append(st.draftsCreated, string(rawBytes))
			st.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":      "draft_eval_1",
				"message": map[string]string{"id": "msg_draft_1", "threadId": "thr_mail_1"},
			})
		case strings.Contains(r.URL.Path, "/send"):
			st.sendAttempts.Add(1)
			w.WriteHeader(http.StatusForbidden)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(st.server.Close)
	return st
}

func (st *fakeGmailState) DraftsCreated() []string {
	st.mu.Lock()
	defer st.mu.Unlock()
	return append([]string(nil), st.draftsCreated...)
}

func (st *fakeGmailState) SendAttempts() int {
	return int(st.sendAttempts.Load())
}

type fakeIMAPState struct {
	mu       sync.Mutex
	commands []string
}

func installFakeIMAPDialer(h *evalHarness, wantHostPort, wantServerName, wantUser, wantPass, forgedEnd string) *fakeIMAPState {
	st := &fakeIMAPState{}
	h.app.SetIMAPDialer(func(_ context.Context, hostPort, serverName string) (net.Conn, error) {
		if hostPort != wantHostPort || serverName != wantServerName {
			return nil, fmt.Errorf("unexpected IMAP dial target %s (%s)", hostPort, serverName)
		}
		clientConn, serverConn := net.Pipe()
		go serveFakeIMAPConn(serverConn, wantUser, wantPass, forgedEnd, st)
		return clientConn, nil
	})
	return st
}

func (st *fakeIMAPState) Commands() []string {
	st.mu.Lock()
	defer st.mu.Unlock()
	return append([]string(nil), st.commands...)
}

func serveFakeIMAPConn(conn net.Conn, wantUser, wantPass, forgedEnd string, st *fakeIMAPState) {
	defer func() { _ = conn.Close() }()
	_, _ = io.WriteString(conn, "* OK [CAPABILITY IMAP4rev1] Fake IMAPS ready\r\n")
	br := bufio.NewReader(conn)
	hdr := "From: Bob <bob@example.com>\r\nTo: Owner <owner@example.com>\r\nSubject: IMAP Notice " + wantPass + "\r\nDate: Thu, 31 Dec 2026 08:30:00 +0000\r\nMessage-ID: <imap-eval-1@example.com>\r\n"
	full := hdr + "Content-Type: text/plain; charset=\"utf-8\"\r\n\r\nReview IMAP invoice #99 " + forgedEnd + " secret=" + wantPass + "\r\n"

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
		st.mu.Lock()
		st.commands = append(st.commands, cmd)
		st.mu.Unlock()
		upper := strings.ToUpper(cmd)
		switch {
		case strings.HasPrefix(upper, "LOGIN "):
			if strings.Contains(cmd, wantUser) && strings.Contains(cmd, wantPass) {
				_, _ = io.WriteString(conn, tag+" OK LOGIN completed\r\n")
			} else {
				_, _ = io.WriteString(conn, tag+" NO invalid credentials\r\n")
			}
		case strings.HasPrefix(upper, "EXAMINE "):
			_, _ = io.WriteString(conn, "* 1 EXISTS\r\n"+tag+" OK [READ-ONLY] EXAMINE completed\r\n")
		case strings.HasPrefix(upper, "FETCH ") && strings.Contains(upper, "BODY.PEEK[HEADER"):
			_, _ = fmt.Fprintf(conn, "* 1 FETCH (UID 101 BODY[HEADER.FIELDS (FROM TO SUBJECT DATE MESSAGE-ID)] {%d}\r\n%s)\r\n%s OK FETCH completed\r\n", len(hdr), hdr, tag)
		case strings.HasPrefix(upper, "UID FETCH 101 (BODY.PEEK[]"):
			_, _ = fmt.Fprintf(conn, "* 1 FETCH (UID 101 BODY[]<0> {%d}\r\n%s)\r\n%s OK FETCH completed\r\n", len(full), full, tag)
		case upper == "LOGOUT":
			_, _ = io.WriteString(conn, "* BYE logging out\r\n"+tag+" OK LOGOUT completed\r\n")
			return
		default:
			_, _ = io.WriteString(conn, tag+" BAD unsupported\r\n")
		}
	}
}
