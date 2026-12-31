package integrations

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/mail"
	"net/url"
	"strconv"
	"strings"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/integrations/boundedjson"
)

const (
	maxDraftSubjectBytes = 256
	maxDraftAddressBytes = 512
	maxDraftBodyBytes    = 32 * 1024
)

type gmailListResponse struct {
	Messages           []gmailMessageRef `json:"messages"`
	NextPageToken      string            `json:"nextPageToken"`
	ResultSizeEstimate int64             `json:"resultSizeEstimate"`
}

type gmailMessageRef struct {
	ID       string `json:"id"`
	ThreadID string `json:"threadId"`
}

type gmailHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type gmailMessageBody struct {
	Size int64  `json:"size"`
	Data string `json:"data"`
}

type gmailMessagePart struct {
	MimeType string             `json:"mimeType"`
	Headers  []gmailHeader      `json:"headers"`
	Body     *gmailMessageBody  `json:"body"`
	Parts    []gmailMessagePart `json:"parts"`
}

type gmailMessage struct {
	ID       string            `json:"id"`
	ThreadID string            `json:"threadId"`
	LabelIDs []string          `json:"labelIds"`
	Snippet  string            `json:"snippet"`
	Payload  *gmailMessagePart `json:"payload"`
}

type gmailDraftResponse struct {
	ID      string `json:"id"`
	Message struct {
		ID       string `json:"id"`
		ThreadID string `json:"threadId"`
	} `json:"message"`
}

func (s *Server) gmailBaseURL() string {
	if s.gmailAPIBaseURL != "" {
		return strings.TrimRight(s.gmailAPIBaseURL, "/")
	}
	return repository.GmailIntegrationEndpoint
}

type preparedGmailList struct {
	limit   int
	listURL string
}

type preparedGmailGet struct {
	msgURL string
}

type preparedGmailDraft struct {
	draftURL string
	reqBytes []byte
}

func (s *Server) prepareGmailList(args map[string]any) (preparedGmailList, error) {
	limit, present, err := optionalPositiveInt(args, "limit")
	if err != nil {
		return preparedGmailList{}, err
	}
	if !present {
		limit = min(10, mailRowsPerFrame)
	}
	if limit > mailRowsPerFrame {
		limit = mailRowsPerFrame
	}

	values := url.Values{}
	values.Set("maxResults", strconv.Itoa(limit))
	if q, ok, err := optionalString(args, "query"); err != nil {
		return preparedGmailList{}, err
	} else if ok {
		if len(q) > maxMailQueryBytes {
			return preparedGmailList{}, fmt.Errorf("query must not exceed %d bytes", maxMailQueryBytes)
		}
		values.Set("q", q)
	}
	if token, ok, err := optionalString(args, "page_token"); err != nil {
		return preparedGmailList{}, err
	} else if ok {
		if len(token) > maxMailListPageToken {
			return preparedGmailList{}, fmt.Errorf("page_token must not exceed %d bytes", maxMailListPageToken)
		}
		values.Set("pageToken", token)
	}
	if rawLabels, ok := args["label_ids"]; ok {
		slice, ok := rawLabels.([]any)
		if !ok || len(slice) > maxMailListedLabels {
			return preparedGmailList{}, fmt.Errorf("label_ids must be an array of at most %d strings", maxMailListedLabels)
		}
		for _, item := range slice {
			lbl, ok := item.(string)
			if !ok || strings.TrimSpace(lbl) == "" || len(lbl) > 64 {
				return preparedGmailList{}, errors.New("each label_id must be a non-empty string up to 64 bytes")
			}
			values.Add("labelIds", strings.TrimSpace(lbl))
		}
	}
	return preparedGmailList{
		limit:   limit,
		listURL: s.gmailBaseURL() + "/gmail/v1/users/me/messages?" + values.Encode(),
	}, nil
}

func (s *Server) prepareGmailGet(args map[string]any) (preparedGmailGet, error) {
	messageID, err := requiredPathSegment(args, "message_id")
	if err != nil {
		return preparedGmailGet{}, err
	}
	return preparedGmailGet{
		msgURL: s.gmailBaseURL() + "/gmail/v1/users/me/messages/" + url.PathEscape(messageID) + "?format=full",
	}, nil
}

func (s *Server) prepareGmailDraft(args map[string]any) (preparedGmailDraft, error) {
	toRaw, err := requiredString(args, "to")
	if err != nil {
		return preparedGmailDraft{}, err
	}
	if len(toRaw) > maxDraftAddressBytes || hasHeaderInjection(toRaw) {
		return preparedGmailDraft{}, errors.New("to header is invalid or too long")
	}
	toAddrs, err := mail.ParseAddressList(toRaw)
	if err != nil || len(toAddrs) == 0 {
		return preparedGmailDraft{}, errors.New("to must be a valid RFC 5322 email address list")
	}

	subject, err := requiredString(args, "subject")
	if err != nil {
		return preparedGmailDraft{}, err
	}
	if len(subject) > maxDraftSubjectBytes || hasHeaderInjection(subject) {
		return preparedGmailDraft{}, errors.New("subject is invalid or too long")
	}

	bodyText, err := requiredString(args, "body")
	if err != nil {
		return preparedGmailDraft{}, err
	}
	if len(bodyText) > maxDraftBodyBytes {
		return preparedGmailDraft{}, fmt.Errorf("body must not exceed %d bytes", maxDraftBodyBytes)
	}

	var ccHeader string
	if ccRaw, ok, err := optionalString(args, "cc"); err != nil {
		return preparedGmailDraft{}, err
	} else if ok {
		if len(ccRaw) > maxDraftAddressBytes || hasHeaderInjection(ccRaw) {
			return preparedGmailDraft{}, errors.New("cc header is invalid or too long")
		}
		ccAddrs, err := mail.ParseAddressList(ccRaw)
		if err != nil || len(ccAddrs) == 0 {
			return preparedGmailDraft{}, errors.New("cc must be a valid RFC 5322 email address list")
		}
		ccHeader = formatAddressList(ccAddrs)
	}

	var inReplyTo string
	if raw, ok, err := optionalString(args, "in_reply_to"); err != nil {
		return preparedGmailDraft{}, err
	} else if ok {
		if len(raw) > maxDraftSubjectBytes || hasHeaderInjection(raw) {
			return preparedGmailDraft{}, errors.New("in_reply_to is invalid")
		}
		inReplyTo = strings.TrimSpace(raw)
	}

	var threadID string
	if raw, ok, err := optionalString(args, "thread_id"); err != nil {
		return preparedGmailDraft{}, err
	} else if ok {
		if len(raw) > 128 || hasHeaderInjection(raw) || strings.ContainsAny(raw, "/\\?#") {
			return preparedGmailDraft{}, errors.New("thread_id is invalid")
		}
		threadID = strings.TrimSpace(raw)
	}

	encodedSubject := encodeRFC2047Subject(subject)
	normalizedBody := strings.ReplaceAll(strings.ReplaceAll(bodyText, "\r\n", "\n"), "\n", "\r\n")
	encodedBody := wrapBase64MIME(base64.StdEncoding.EncodeToString([]byte(normalizedBody)))

	var mimeMsg strings.Builder
	mimeMsg.WriteString("To: " + formatAddressList(toAddrs) + "\r\n")
	if ccHeader != "" {
		mimeMsg.WriteString("Cc: " + ccHeader + "\r\n")
	}
	mimeMsg.WriteString("Subject: " + encodedSubject + "\r\n")
	if inReplyTo != "" {
		mimeMsg.WriteString("In-Reply-To: " + inReplyTo + "\r\n")
		mimeMsg.WriteString("References: " + inReplyTo + "\r\n")
	}
	mimeMsg.WriteString("MIME-Version: 1.0\r\n")
	mimeMsg.WriteString("Content-Type: text/plain; charset=\"utf-8\"\r\n")
	mimeMsg.WriteString("Content-Transfer-Encoding: base64\r\n")
	mimeMsg.WriteString("\r\n")
	mimeMsg.WriteString(encodedBody)

	messagePayload := map[string]any{
		"raw": base64.RawURLEncoding.EncodeToString([]byte(mimeMsg.String())),
	}
	if threadID != "" {
		messagePayload["threadId"] = threadID
	}
	reqBytes, err := json.Marshal(map[string]any{"message": messagePayload})
	if err != nil {
		return preparedGmailDraft{}, errors.New("encode Gmail draft payload failed")
	}
	return preparedGmailDraft{
		draftURL: s.gmailBaseURL() + "/gmail/v1/users/me/drafts",
		reqBytes: reqBytes,
	}, nil
}

func encodeRFC2047Subject(subject string) string {
	for i := range len(subject) {
		if subject[i] >= 0x80 {
			return mime.BEncoding.Encode("utf-8", subject)
		}
	}
	return subject
}

func wrapBase64MIME(encoded string) string {
	const lineLen = 76
	if len(encoded) <= lineLen {
		return encoded + "\r\n"
	}
	var b strings.Builder
	for i := 0; i < len(encoded); i += lineLen {
		end := min(i+lineLen, len(encoded))
		b.WriteString(encoded[i:end])
		b.WriteString("\r\n")
	}
	return b.String()
}

func (s *Server) callGmailGuarded(
	ctx context.Context,
	toolName string,
	args map[string]any,
	rawCredential []byte,
	immediatelyBeforeDispatch func(context.Context) error,
) (string, error) {
	// Validate and construct the Gmail request BEFORE refreshing any OAuth
	// token so invalid arguments never send client secrets over the network.
	var listPlan preparedGmailList
	var getPlan preparedGmailGet
	var draftPlan preparedGmailDraft
	var err error
	switch toolName {
	case "gmail.list_messages":
		listPlan, err = s.prepareGmailList(args)
	case "gmail.get_message":
		getPlan, err = s.prepareGmailGet(args)
	case "gmail.create_draft":
		draftPlan, err = s.prepareGmailDraft(args)
	default:
		return "", errors.New("unknown Gmail integration tool")
	}
	if err != nil {
		return "", err
	}

	client := s.githubClient() // shared SSRF-pinned NoRedirectClient
	if immediatelyBeforeDispatch != nil {
		if err := immediatelyBeforeDispatch(ctx); err != nil {
			return "", err
		}
	}
	accessToken, secrets, err := s.resolveGoogleAccessToken(ctx, client, rawCredential)
	if err != nil {
		return "", err
	}
	defer zeroSecrets(secrets)

	// Re-run the dispatch gate AFTER token refresh, immediately before the
	// actual Gmail API request, so a connection revoked during refresh never
	// executes a read or creates a draft.
	if immediatelyBeforeDispatch != nil {
		if err := immediatelyBeforeDispatch(ctx); err != nil {
			return "", err
		}
	}

	switch toolName {
	case "gmail.list_messages":
		return s.gmailListMessages(ctx, client, listPlan, accessToken, secrets)
	case "gmail.get_message":
		return s.gmailGetMessage(ctx, client, getPlan, accessToken, secrets)
	case "gmail.create_draft":
		return s.gmailCreateDraft(ctx, client, draftPlan, accessToken, secrets)
	default:
		return "", errors.New("unknown Gmail integration tool")
	}
}

type gmailHTTPError struct {
	statusCode int
}

func (e gmailHTTPError) Error() string {
	return fmt.Sprintf("gmail request failed with HTTP status %d", e.statusCode)
}

func (s *Server) gmailDoJSON(
	ctx context.Context,
	client *http.Client,
	method string,
	endpoint string,
	body io.Reader,
	accessToken []byte,
	secrets [][]byte,
) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, errors.New("build Gmail request failed")
	}
	req.Header.Set("Authorization", "Bearer "+string(accessToken))
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gmail request failed: %s", redactErrorSecrets(backendegress.RedactRedirectError(err).Error(), secrets))
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
		return nil, gmailHTTPError{statusCode: resp.StatusCode}
	}
	return resp, nil
}

func (s *Server) gmailListMessages(
	ctx context.Context,
	client *http.Client,
	plan preparedGmailList,
	accessToken []byte,
	secrets [][]byte,
) (string, error) {
	resp, err := s.gmailDoJSON(ctx, client, http.MethodGet, plan.listURL, nil, accessToken, secrets)
	if err != nil {
		return "", err
	}
	listResp, decErr := boundedjson.DecodeValue[gmailListResponse](resp.Body, maxMailElementBytes)
	_ = resp.Body.Close()
	if decErr != nil {
		return "", errors.New("gmail returned an invalid or oversized message list")
	}
	if len(listResp.Messages) > plan.limit {
		listResp.Messages = listResp.Messages[:plan.limit]
	}

	rows := make([]json.RawMessage, 0, len(listResp.Messages))
	metaQuery := "format=metadata&metadataHeaders=From&metadataHeaders=To&metadataHeaders=Subject&metadataHeaders=Date&metadataHeaders=Message-ID"
	for _, ref := range listResp.Messages {
		if strings.TrimSpace(ref.ID) == "" || strings.ContainsAny(ref.ID, "/\\?#") {
			continue
		}
		metaURL := s.gmailBaseURL() + "/gmail/v1/users/me/messages/" + url.PathEscape(ref.ID) + "?" + metaQuery
		metaResp, err := s.gmailDoJSON(ctx, client, http.MethodGet, metaURL, nil, accessToken, secrets)
		if err != nil {
			var httpErr gmailHTTPError
			if errors.As(err, &httpErr) && httpErr.statusCode == http.StatusNotFound {
				// Message was deleted between list and metadata fetch: skip it
				// instead of poisoning the entire inbox page.
				continue
			}
			return "", err
		}
		msg, err := boundedjson.DecodeValue[gmailMessage](metaResp.Body, maxMailElementBytes)
		_ = metaResp.Body.Close()
		if err != nil {
			return "", errors.New("gmail returned an invalid or oversized message metadata payload")
		}
		summary, _ := gmailSummaryFromMessage(msg)
		row, err := projectMailRow(summary, secrets)
		if err != nil {
			return "", err
		}
		rows = append(rows, row)
	}

	nextToken := strings.TrimSpace(listResp.NextPageToken)
	if len(nextToken) > maxMailListPageToken {
		nextToken = ""
	}
	result := mailListResult{
		Messages:      rows,
		NextPageToken: nextToken,
		Limit:         plan.limit,
		Complete:      nextToken == "",
	}
	content, err := json.Marshal(result)
	if err != nil {
		return "", err
	}
	if len(content) > mailFrameContentBytes {
		return "", fmt.Errorf("gmail message list is %d bytes, over %d-byte frame bound", len(content), mailFrameContentBytes)
	}
	return frameMailProjection(content, secrets)
}

func (s *Server) gmailGetMessage(
	ctx context.Context,
	client *http.Client,
	plan preparedGmailGet,
	accessToken []byte,
	secrets [][]byte,
) (string, error) {
	resp, err := s.gmailDoJSON(ctx, client, http.MethodGet, plan.msgURL, nil, accessToken, secrets)
	if err != nil {
		return "", err
	}
	msg, decErr := boundedjson.DecodeValue[gmailMessage](resp.Body, maxMailElementBytes)
	_ = resp.Body.Close()
	if decErr != nil {
		return "", errors.New("gmail returned an invalid or oversized message")
	}
	summary, cc := gmailSummaryFromMessage(msg)
	body := extractGmailBody(msg.Payload)
	return buildMailMessageFrame(summary, cc, body, secrets)
}

// gmailCreateDraft creates a Gmail draft ONLY (POST /gmail/v1/users/me/drafts)
// and NEVER sends mail.
func (s *Server) gmailCreateDraft(
	ctx context.Context,
	client *http.Client,
	plan preparedGmailDraft,
	accessToken []byte,
	secrets [][]byte,
) (string, error) {
	resp, err := s.gmailDoJSON(ctx, client, http.MethodPost, plan.draftURL, bytes.NewReader(plan.reqBytes), accessToken, secrets)
	if err != nil {
		return "", err
	}
	draftResp, decErr := boundedjson.DecodeValue[gmailDraftResponse](resp.Body, 256*1024)
	_ = resp.Body.Close()
	if decErr != nil {
		return "", errors.New("gmail returned an invalid draft response")
	}
	out, err := json.Marshal(map[string]any{
		"draft_id":   shownMailText(draftResp.ID, secrets, maxMailIDBytes),
		"message_id": shownMailText(draftResp.Message.ID, secrets, maxMailIDBytes),
		"thread_id":  shownMailText(draftResp.Message.ThreadID, secrets, maxMailIDBytes),
		"status":     "draft_created",
	})
	if err != nil {
		return "", err
	}
	return frameMailProjection(out, secrets)
}

func gmailSummaryFromMessage(msg gmailMessage) (mailSummaryRow, string) {
	summary := mailSummaryRow{
		ID:       msg.ID,
		ThreadID: msg.ThreadID,
		Snippet:  msg.Snippet,
		Labels:   msg.LabelIDs,
	}
	var cc string
	if msg.Payload != nil {
		for _, hdr := range msg.Payload.Headers {
			switch strings.ToLower(strings.TrimSpace(hdr.Name)) {
			case "from":
				summary.From = decodeRFC2047Header(hdr.Value)
			case "to":
				summary.To = decodeRFC2047Header(hdr.Value)
			case "cc":
				cc = decodeRFC2047Header(hdr.Value)
			case "subject":
				summary.Subject = decodeRFC2047Header(hdr.Value)
			case "date":
				summary.Date = strings.TrimSpace(hdr.Value)
			case "message-id":
				summary.MessageIDHeader = strings.TrimSpace(hdr.Value)
			}
		}
	}
	return summary, cc
}

func extractGmailBody(root *gmailMessagePart) string {
	if root == nil {
		return ""
	}
	visited := 0
	plain, htmlBody := walkGmailPart(root, 0, &visited)
	if strings.TrimSpace(plain) != "" {
		return plain
	}
	if strings.TrimSpace(htmlBody) != "" {
		return stripHTMLTags(htmlBody)
	}
	return ""
}

func walkGmailPart(part *gmailMessagePart, depth int, visited *int) (plain string, htmlText string) {
	if part == nil || depth > maxMIMEDepth || *visited >= maxMIMEParts {
		return "", ""
	}
	*visited++
	mt := strings.ToLower(strings.TrimSpace(part.MimeType))
	if idx := strings.IndexByte(mt, ';'); idx >= 0 {
		mt = strings.TrimSpace(mt[:idx])
	}
	if (mt == "text/plain" || mt == "text/html") && part.Body != nil && part.Body.Data != "" {
		if decoded, err := decodeGmailBase64URL(part.Body.Data); err == nil {
			if mt == "text/plain" {
				return decoded, ""
			}
			return "", decoded
		}
	}
	for i := range part.Parts {
		if *visited >= maxMIMEParts {
			break
		}
		p, h := walkGmailPart(&part.Parts[i], depth+1, visited)
		if plain == "" && strings.TrimSpace(p) != "" {
			plain = p
		}
		if htmlText == "" && strings.TrimSpace(h) != "" {
			htmlText = h
		}
		if plain != "" {
			break
		}
	}
	return plain, htmlText
}

func decodeGmailBase64URL(data string) (string, error) {
	if len(data) > maxDecodedPartBytes*2 {
		data = data[:maxDecodedPartBytes*2]
	}
	decoded, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(data, "="))
	if err != nil {
		decoded, err = base64.URLEncoding.DecodeString(data)
		if err != nil {
			return "", err
		}
	}
	if len(decoded) > maxDecodedPartBytes {
		decoded = decoded[:maxDecodedPartBytes]
	}
	return string(decoded), nil
}

func hasHeaderInjection(value string) bool {
	return strings.ContainsAny(value, "\r\n\x00")
}

func formatAddressList(addrs []*mail.Address) string {
	parts := make([]string, len(addrs))
	for i, a := range addrs {
		parts[i] = a.String()
	}
	return strings.Join(parts, ", ")
}
