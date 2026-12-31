package integrations

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/mail"
	"slices"
	"strconv"
	"strings"
	"time"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

const (
	imapCommandTimeout   = 30 * time.Second
	maxIMAPLineBytes     = 16 * 1024
	maxIMAPResponseLines = 4096
	maxIMAPMailboxBytes  = 128
	maxIMAPQueryBytes    = 256
	maxIMAPSearchUIDs    = 10000
	maxIMAPLiteralsPerOp = 32
)

// IMAPDialFunc opens a TLS connection to an IMAP server (hostPort). Production
// uses implicit TLS (IMAPS >= TLS 1.2) through backendegress.ResolvePublicAddress.
type IMAPDialFunc func(ctx context.Context, hostPort, serverName string) (net.Conn, error)

func (s *Server) SetIMAPDialer(dialer IMAPDialFunc) { s.imapDial = dialer }

func (s *Server) dialIMAPS(ctx context.Context, hostPort, serverName string) (net.Conn, error) {
	if s.imapDial != nil {
		return s.imapDial(ctx, hostPort, serverName)
	}
	lookupIP := s.lookupIP
	if lookupIP == nil {
		lookupIP = net.DefaultResolver.LookupIPAddr
	}
	resolved, err := backendegress.ResolvePublicAddress(ctx, hostPort, lookupIP)
	if err != nil {
		return nil, err
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	rawConn, err := dialer.DialContext(ctx, "tcp", resolved)
	if err != nil {
		return nil, err
	}
	tlsConn := tls.Client(rawConn, &tls.Config{
		MinVersion: tls.VersionTLS12,
		ServerName: serverName,
	})
	if err := tlsConn.HandshakeContext(ctx); err != nil {
		_ = rawConn.Close()
		return nil, err
	}
	return tlsConn, nil
}

func (s *Server) callIMAPGuarded(
	ctx context.Context,
	toolName string,
	args map[string]any,
	username string,
	storedEndpoint string,
	password []byte,
	immediatelyBeforeDispatch func(context.Context) error,
) (string, error) {
	_, host, hostPort, err := repository.CanonicalIMAPEndpoint(storedEndpoint)
	if err != nil {
		return "", errors.New("IMAP connection endpoint is invalid")
	}
	username = strings.TrimSpace(username)
	if username == "" || hasHeaderInjection(username) {
		return "", errors.New("IMAP connection requires an account username")
	}
	mailbox := "INBOX"
	if rawMailbox, ok, err := optionalString(args, "mailbox"); err != nil {
		return "", err
	} else if ok {
		if len(rawMailbox) > maxIMAPMailboxBytes || hasIMAPControl(rawMailbox) {
			return "", errors.New("mailbox name is invalid")
		}
		mailbox = rawMailbox
	}
	secrets := [][]byte{password}

	if immediatelyBeforeDispatch != nil {
		if err := immediatelyBeforeDispatch(ctx); err != nil {
			return "", err
		}
	}

	callCtx, cancel := context.WithTimeout(ctx, imapCommandTimeout)
	defer cancel()

	conn, err := s.dialIMAPS(callCtx, hostPort, host)
	if err != nil {
		return "", fmt.Errorf("IMAP TLS connection failed: %s", redactErrorSecrets(err.Error(), secrets))
	}
	defer func() { _ = conn.Close() }()
	if deadline, ok := callCtx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}

	session := newIMAPSession(conn)
	if err := session.readGreeting(); err != nil {
		return "", errors.New("IMAP server greeting failed")
	}
	if err := session.login(username, string(password)); err != nil {
		return "", errors.New("IMAP authentication failed")
	}
	defer session.logout()

	// EXAMINE opens the mailbox strictly READ-ONLY (never marks \Seen or mutates state)
	// and reports the current EXISTS count for O(limit) unfiltered listing.
	existsCount, err := session.examine(mailbox)
	if err != nil {
		return "", fmt.Errorf("IMAP examine mailbox failed: %s", redactErrorSecrets(err.Error(), secrets))
	}

	switch toolName {
	case "imap.list_messages":
		return s.imapListMessages(session, existsCount, args, secrets)
	case "imap.get_message":
		return s.imapGetMessage(session, args, secrets)
	default:
		return "", errors.New("unknown IMAP integration tool")
	}
}

func (s *Server) imapListMessages(session *imapSession, existsCount int, args map[string]any, secrets [][]byte) (string, error) {
	limit, present, err := optionalPositiveInt(args, "limit")
	if err != nil {
		return "", err
	}
	if !present {
		limit = min(10, mailRowsPerFrame)
	}
	if limit > mailRowsPerFrame {
		limit = mailRowsPerFrame
	}
	page, present, err := optionalPositiveInt(args, "page")
	if err != nil {
		return "", err
	}
	if !present {
		page = 1
	}
	query := ""
	if q, ok, err := optionalString(args, "query"); err != nil {
		return "", err
	} else if ok {
		if len(q) > maxIMAPQueryBytes || hasIMAPControl(q) {
			return "", errors.New("query is invalid or too long")
		}
		query = q
	}

	var rows []json.RawMessage
	hasMore := false

	// Unfiltered listing uses the EXAMINE EXISTS count to fetch ONLY the
	// requested newest sequence slice in O(limit), avoiding huge `* SEARCH`
	// lines on mailboxes with tens of thousands of messages.
	if query == "" && existsCount >= 0 {
		endSeq := existsCount - (page-1)*limit
		if endSeq >= 1 {
			startSeq := max(1, endSeq-limit+1)
			hasMore = startSeq > 1
			fetched, fetchErr := session.fetchSequenceRangeHeaders(startSeq, endSeq)
			if fetchErr != nil {
				return "", errors.New("IMAP header fetch failed")
			}
			// Present newest first.
			slices.SortFunc(fetched, func(a, b imapHeaderItem) int { return b.uid - a.uid })
			rows = make([]json.RawMessage, 0, len(fetched))
			for _, item := range fetched {
				summary := parseIMAPHeaderSummary(item.uid, item.header)
				row, err := projectMailRow(summary, secrets)
				if err != nil {
					return "", err
				}
				rows = append(rows, row)
			}
		} else {
			rows = []json.RawMessage{}
		}
	} else {
		uids, err := session.uidSearchStream(query)
		if err != nil {
			return "", errors.New("IMAP search failed")
		}
		slices.Sort(uids)
		slices.Reverse(uids)

		start := (page - 1) * limit
		var pageUIDs []int
		if start < len(uids) {
			end := min(start+limit, len(uids))
			pageUIDs = uids[start:end]
			hasMore = end < len(uids)
		}

		rows = make([]json.RawMessage, 0, len(pageUIDs))
		for _, uid := range pageUIDs {
			rawHdr, err := session.uidFetchHeader(uid)
			if err != nil {
				return "", errors.New("IMAP header fetch failed")
			}
			summary := parseIMAPHeaderSummary(uid, rawHdr)
			row, err := projectMailRow(summary, secrets)
			if err != nil {
				return "", err
			}
			rows = append(rows, row)
		}
	}

	result := mailListResult{
		Messages: rows,
		Limit:    limit,
		Complete: !hasMore,
	}
	if hasMore {
		result.NextPage = page + 1
	}
	content, err := json.Marshal(result)
	if err != nil {
		return "", err
	}
	if len(content) > mailFrameContentBytes {
		return "", fmt.Errorf("IMAP message list is %d bytes, over %d-byte frame bound", len(content), mailFrameContentBytes)
	}
	return frameMailProjection(content, secrets)
}

func (s *Server) imapGetMessage(session *imapSession, args map[string]any, secrets [][]byte) (string, error) {
	uid, err := requiredPositiveInt(args, "uid")
	if err != nil {
		return "", err
	}
	rawMsg, err := session.uidFetchBody(uid)
	if err != nil {
		return "", fmt.Errorf("IMAP fetch message failed: %s", redactErrorSecrets(err.Error(), secrets))
	}
	summary, cc, body, err := decodeRFC5322Message(rawMsg)
	if err != nil {
		return "", err
	}
	summary.ID = strconv.Itoa(uid)
	return buildMailMessageFrame(summary, cc, body, secrets)
}

func parseIMAPHeaderSummary(uid int, rawHeader []byte) mailSummaryRow {
	summary := mailSummaryRow{ID: strconv.Itoa(uid)}
	// Append CRLF so net/mail.ReadMessage accepts header-only bytes cleanly.
	msg, err := mail.ReadMessage(bytes.NewReader(append(rawHeader, '\r', '\n')))
	if err != nil {
		return summary
	}
	summary.From = decodeRFC2047Header(msg.Header.Get("From"))
	summary.To = decodeRFC2047Header(msg.Header.Get("To"))
	summary.Subject = decodeRFC2047Header(msg.Header.Get("Subject"))
	summary.Date = strings.TrimSpace(msg.Header.Get("Date"))
	summary.MessageIDHeader = strings.TrimSpace(msg.Header.Get("Message-ID"))
	return summary
}

type imapSession struct {
	conn   net.Conn
	reader *bufio.Reader
	seq    int
}

func newIMAPSession(conn net.Conn) *imapSession {
	return &imapSession{
		conn:   conn,
		reader: bufio.NewReaderSize(conn, 16*1024),
	}
}

func (c *imapSession) nextTag() string {
	c.seq++
	return fmt.Sprintf("A%04d", c.seq)
}

func (c *imapSession) readLine() (string, error) {
	var buf []byte
	for {
		frag, isPrefix, err := c.reader.ReadLine()
		if err != nil {
			return "", err
		}
		if len(buf)+len(frag) > maxIMAPLineBytes {
			return "", errors.New("IMAP line exceeds size limit")
		}
		buf = append(buf, frag...)
		if !isPrefix {
			return string(buf), nil
		}
	}
}

func (c *imapSession) readGreeting() error {
	line, err := c.readLine()
	if err != nil {
		return err
	}
	if !strings.HasPrefix(line, "* OK") && !strings.HasPrefix(line, "* PREAUTH") {
		return errors.New("unexpected IMAP greeting")
	}
	return nil
}

func (c *imapSession) sendCommand(cmd string, maxLiterals int) (string, []string, [][]byte, error) {
	if maxLiterals <= 0 || maxLiterals > maxIMAPLiteralsPerOp {
		maxLiterals = maxIMAPLiteralsPerOp
	}
	tag := c.nextTag()
	if _, err := io.WriteString(c.conn, tag+" "+cmd+"\r\n"); err != nil {
		return tag, nil, nil, err
	}
	var lines []string
	var literals [][]byte
	totalLiteralBytes := 0
	for range maxIMAPResponseLines {
		line, err := c.readLine()
		if err != nil {
			return tag, nil, nil, err
		}
		if strings.HasPrefix(line, tag+" ") {
			rest := strings.TrimPrefix(line, tag+" ")
			if !strings.HasPrefix(strings.ToUpper(rest), "OK") {
				return tag, lines, literals, errors.New("IMAP command rejected")
			}
			return tag, lines, literals, nil
		}
		lines = append(lines, line)
		if litLen, hasLit := parseIMAPLiteralSize(line); hasLit {
			if len(literals) >= maxLiterals {
				return tag, nil, nil, errors.New("IMAP response exceeded literal count limit")
			}
			if litLen < 0 || litLen > maxMailElementBytes || totalLiteralBytes+litLen > maxMailElementBytes {
				return tag, nil, nil, errors.New("IMAP message literal exceeds 1 MiB limit")
			}
			lit := make([]byte, litLen)
			if _, err := io.ReadFull(c.reader, lit); err != nil {
				return tag, nil, nil, err
			}
			totalLiteralBytes += litLen
			literals = append(literals, lit)
			// Consume trailing closing line after literal (e.g. ")" or continuation).
			if trail, err := c.readLine(); err != nil {
				return tag, nil, nil, err
			} else if strings.HasPrefix(trail, tag+" ") {
				rest := strings.TrimPrefix(trail, tag+" ")
				if !strings.HasPrefix(strings.ToUpper(rest), "OK") {
					return tag, lines, literals, errors.New("IMAP command rejected")
				}
				return tag, lines, literals, nil
			} else {
				lines = append(lines, trail)
			}
		}
	}
	return tag, nil, nil, errors.New("IMAP response exceeded line bound")
}

func parseIMAPLiteralSize(line string) (int, bool) {
	trimmed := strings.TrimSpace(line)
	if !strings.HasSuffix(trimmed, "}") {
		return 0, false
	}
	open := strings.LastIndexByte(trimmed, '{')
	if open < 0 {
		return 0, false
	}
	numStr := trimmed[open+1 : len(trimmed)-1]
	n, err := strconv.Atoi(numStr)
	if err != nil {
		return 0, false
	}
	return n, true
}

func imapQuote(s string) string {
	escaped := strings.ReplaceAll(s, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	return `"` + escaped + `"`
}

func (c *imapSession) login(user, pass string) error {
	_, _, _, err := c.sendCommand("LOGIN "+imapQuote(user)+" "+imapQuote(pass), 1)
	return err
}

func (c *imapSession) examine(mailbox string) (int, error) {
	_, lines, _, err := c.sendCommand("EXAMINE "+imapQuote(mailbox), 1)
	if err != nil {
		return -1, err
	}
	existsCount := -1
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) == 3 && fields[0] == "*" && strings.EqualFold(fields[2], "EXISTS") {
			if n, convErr := strconv.Atoi(fields[1]); convErr == nil && n >= 0 {
				existsCount = n
			}
		}
	}
	return existsCount, nil
}

type imapHeaderItem struct {
	uid    int
	header []byte
}

func (c *imapSession) fetchSequenceRangeHeaders(startSeq, endSeq int) ([]imapHeaderItem, error) {
	count := endSeq - startSeq + 1
	if count <= 0 || count > mailRowsPerFrame {
		return nil, errors.New("invalid IMAP fetch range")
	}
	cmd := fmt.Sprintf("FETCH %d:%d (UID BODY.PEEK[HEADER.FIELDS (FROM TO SUBJECT DATE MESSAGE-ID)])", startSeq, endSeq)
	_, lines, literals, err := c.sendCommand(cmd, count)
	if err != nil {
		return nil, err
	}
	var uids []int
	for _, line := range lines {
		if uid, ok := parseIMAPFetchUID(line); ok {
			uids = append(uids, uid)
		}
	}
	if len(literals) == 0 {
		return []imapHeaderItem{}, nil
	}
	items := make([]imapHeaderItem, 0, len(literals))
	for i, lit := range literals {
		uid := startSeq + i
		if i < len(uids) {
			uid = uids[i]
		}
		items = append(items, imapHeaderItem{uid: uid, header: lit})
	}
	return items, nil
}

func parseIMAPFetchUID(line string) (int, bool) {
	upper := strings.ToUpper(line)
	idx := strings.Index(upper, "UID ")
	if idx < 0 {
		return 0, false
	}
	rest := strings.TrimSpace(line[idx+4:])
	end := 0
	for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
		end++
	}
	if end == 0 {
		return 0, false
	}
	n, err := strconv.Atoi(rest[:end])
	return n, err == nil && n > 0
}

// uidSearchStream streams an arbitrarily long `* SEARCH ...` line without
// failing at maxIMAPLineBytes, retaining at most maxIMAPSearchUIDs newest UIDs.
func (c *imapSession) uidSearchStream(query string) ([]int, error) {
	cmd := "UID SEARCH ALL"
	if strings.TrimSpace(query) != "" {
		cmd = "UID SEARCH TEXT " + imapQuote(strings.TrimSpace(query))
	}
	tag := c.nextTag()
	if _, err := io.WriteString(c.conn, tag+" "+cmd+"\r\n"); err != nil {
		return nil, err
	}
	var uids []int
	for range maxIMAPResponseLines {
		frag, isPrefix, err := c.reader.ReadLine()
		if err != nil {
			return nil, err
		}
		line := string(frag)
		if !isPrefix && strings.HasPrefix(line, tag+" ") {
			rest := strings.TrimPrefix(line, tag+" ")
			if !strings.HasPrefix(strings.ToUpper(rest), "OK") {
				return nil, errors.New("IMAP search rejected")
			}
			return uids, nil
		}
		if strings.HasPrefix(strings.ToUpper(line), "* SEARCH") {
			parseSearchChunk := func(chunk string) {
				for _, f := range strings.Fields(chunk) {
					if n, convErr := strconv.Atoi(f); convErr == nil && n > 0 {
						if len(uids) < maxIMAPSearchUIDs {
							uids = append(uids, n)
						} else {
							uids[len(uids)-1] = n
						}
					}
				}
			}
			remainder := line[len("* SEARCH"):]
			for isPrefix {
				// Keep any trailing partial token across chunk boundaries.
				lastSpace := strings.LastIndexByte(remainder, ' ')
				if lastSpace >= 0 {
					parseSearchChunk(remainder[:lastSpace])
					remainder = remainder[lastSpace+1:]
				}
				nextFrag, nextPrefix, readErr := c.reader.ReadLine()
				if readErr != nil {
					return nil, readErr
				}
				remainder += string(nextFrag)
				isPrefix = nextPrefix
			}
			parseSearchChunk(remainder)
		} else if isPrefix {
			// Drain non-SEARCH overlong line safely up to a hard cap.
			drained := len(frag)
			for isPrefix {
				nextFrag, nextPrefix, readErr := c.reader.ReadLine()
				if readErr != nil {
					return nil, readErr
				}
				drained += len(nextFrag)
				if drained > maxMailElementBytes {
					return nil, errors.New("IMAP line exceeds size limit")
				}
				isPrefix = nextPrefix
			}
		}
	}
	return nil, errors.New("IMAP search exceeded line bound")
}

func (c *imapSession) uidFetchHeader(uid int) ([]byte, error) {
	_, _, literals, err := c.sendCommand(fmt.Sprintf("UID FETCH %d (BODY.PEEK[HEADER.FIELDS (FROM TO SUBJECT DATE MESSAGE-ID)])", uid), 1)
	if err != nil {
		return nil, err
	}
	if len(literals) == 0 {
		return nil, errors.New("IMAP server returned no header literal")
	}
	return literals[0], nil
}

// uidFetchBody fetches up to 1 MiB using RFC 3501 partial fetch syntax
// (`BODY.PEEK[]<0.1048576>`) so messages carrying large binary attachments
// after their text body remain readable without exceeding the 1 MiB cap.
func (c *imapSession) uidFetchBody(uid int) ([]byte, error) {
	_, _, literals, err := c.sendCommand(fmt.Sprintf("UID FETCH %d (BODY.PEEK[]<0.%d>)", uid, maxMailElementBytes), 1)
	if err != nil {
		return nil, err
	}
	if len(literals) == 0 {
		return nil, errors.New("IMAP server returned no message body")
	}
	return literals[0], nil
}

func (c *imapSession) logout() {
	_, _, _, _ = c.sendCommand("LOGOUT", 1)
}

func hasIMAPControl(value string) bool {
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}
