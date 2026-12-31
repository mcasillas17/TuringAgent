package a2a

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

const (
	a2aVersionHeader       = "A2A-Version"
	a2aProtocolVersion     = "1.0"
	a2aUserAgent           = "TuringAgent-A2A/1.0"
	maxAgentCardBytes      = 256 * 1024
	maxTaskResponseBytes   = 1024 * 1024
	maxCardNameRunes       = 200
	maxCardDescRunes       = 2000
	maxCardVersionRunes    = 64
	maxCardSkills          = 32
	maxSkillTags           = 16
	maxTaskIDBytes         = 128
	maxTaskArtifacts       = 16
	maxTaskParts           = 64
	defaultPollInterval    = 500 * time.Millisecond
	maxPollAttempts        = 60
	maxTransientPollErrors = 2
	cancelTaskTimeout      = 5 * time.Second
)

type peerAuth struct {
	scheme string
	header string
	secret []byte
}

func (a peerAuth) apply(req *http.Request) {
	req.Header.Set(a2aVersionHeader, a2aProtocolVersion)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", a2aUserAgent)
	if len(a.secret) == 0 {
		return
	}
	switch a.scheme {
	case "bearer":
		req.Header.Set("Authorization", "Bearer "+string(a.secret))
	case "api_key":
		header := a.header
		if header == "" {
			header = repository.DefaultA2AAPIKeyHeader
		}
		req.Header.Set(header, string(a.secret))
	}
}

type rawAgentCard struct {
	Name                string                  `json:"name"`
	Description         string                  `json:"description"`
	Version             string                  `json:"version"`
	URL                 string                  `json:"url"`
	SupportedInterfaces []rawSupportedInterface `json:"supportedInterfaces"`
	Skills              []rawAgentCardSkill     `json:"skills"`
}

type rawSupportedInterface struct {
	URL             string `json:"url"`
	ProtocolBinding string `json:"protocolBinding"`
	ProtocolVersion string `json:"protocolVersion"`
	Tenant          string `json:"tenant"`
}

type rawAgentCardSkill struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
}

type validatedAgentCard struct {
	DisplayName     string
	InterfaceURL    string
	EndpointHost    string
	Description     string
	Version         string
	ProtocolVersion string
	CardSHA256      string
	Skills          []repository.A2APeerSkill
}

// fetchAgentCard fetches and validates the peer's A2A v1.0 Agent Card from
// /.well-known/agent-card.json, falling back to /v1/card on 404/405.
// The resolved interface URL is strictly pinned to HTTPS and the same origin
// as baseEndpoint so an untrusted card cannot redirect traffic or credentials
// to another host.
func (s *Server) fetchAgentCard(ctx context.Context, baseEndpoint backendegress.Endpoint, auth peerAuth) (validatedAgentCard, error) {
	paths := []string{"/.well-known/agent-card.json", "/v1/card"}
	var lastErr error
	for index, path := range paths {
		raw, statusCode, err := s.doJSON(ctx, http.MethodGet, baseEndpoint.Canonical+path, nil, auth, maxAgentCardBytes)
		if err != nil {
			lastErr = err
			if (statusCode == http.StatusNotFound || statusCode == http.StatusMethodNotAllowed) && index == 0 {
				continue
			}
			return validatedAgentCard{}, err
		}
		return validateAgentCard(raw, baseEndpoint, auth.secret)
	}
	if lastErr == nil {
		lastErr = errors.New("could not fetch A2A Agent Card")
	}
	return validatedAgentCard{}, lastErr
}

func validateAgentCard(raw []byte, baseEndpoint backendegress.Endpoint, secret []byte) (validatedAgentCard, error) {
	if !utf8.Valid(raw) {
		return validatedAgentCard{}, errors.New("A2A Agent Card must be valid UTF-8 JSON")
	}
	var card rawAgentCard
	if err := json.Unmarshal(raw, &card); err != nil {
		return validatedAgentCard{}, errors.New("A2A Agent Card is not valid JSON")
	}
	displayName := sanitizeCardText(redactSecret(card.Name, secret), maxCardNameRunes)
	if displayName == "" {
		return validatedAgentCard{}, errors.New("A2A Agent Card is missing required name")
	}
	interfaceURL, protocolVersion, err := resolvePinnedInterface(card, baseEndpoint)
	if err != nil {
		return validatedAgentCard{}, err
	}
	skills := make([]repository.A2APeerSkill, 0, min(len(card.Skills), maxCardSkills))
	for _, skill := range card.Skills {
		if len(skills) >= maxCardSkills {
			break
		}
		skillID := sanitizeCardText(redactSecret(skill.ID, secret), 128)
		skillName := sanitizeCardText(redactSecret(skill.Name, secret), 128)
		if skillID == "" && skillName == "" {
			continue
		}
		if skillName == "" {
			skillName = skillID
		}
		if skillID == "" {
			skillID = skillName
		}
		tags := make([]string, 0, min(len(skill.Tags), maxSkillTags))
		for _, tag := range skill.Tags {
			if len(tags) >= maxSkillTags {
				break
			}
			if cleaned := sanitizeCardText(redactSecret(tag, secret), 64); cleaned != "" {
				tags = append(tags, cleaned)
			}
		}
		skills = append(skills, repository.A2APeerSkill{
			ID:          skillID,
			Name:        skillName,
			Description: sanitizeCardText(redactSecret(skill.Description, secret), 500),
			Tags:        tags,
		})
	}
	sum := sha256.Sum256(raw)
	return validatedAgentCard{
		DisplayName:     displayName,
		InterfaceURL:    interfaceURL.Canonical,
		EndpointHost:    interfaceURL.Host,
		Description:     sanitizeCardText(redactSecret(card.Description, secret), maxCardDescRunes),
		Version:         sanitizeCardText(redactSecret(card.Version, secret), maxCardVersionRunes),
		ProtocolVersion: protocolVersion,
		CardSHA256:      hex.EncodeToString(sum[:]),
		Skills:          skills,
	}, nil
}

func resolvePinnedInterface(card rawAgentCard, baseEndpoint backendegress.Endpoint) (backendegress.Endpoint, string, error) {
	if len(card.SupportedInterfaces) == 0 {
		return backendegress.Endpoint{}, "", errors.New("A2A v1.0 Agent Card must declare supportedInterfaces")
	}
	for _, iface := range card.SupportedInterfaces {
		binding := strings.ToUpper(strings.TrimSpace(iface.ProtocolBinding))
		if binding != "HTTP+JSON" && binding != "HTTP/JSON" {
			continue
		}
		version := strings.TrimSpace(iface.ProtocolVersion)
		if version != "" && version != "1.0" && !strings.HasPrefix(version, "1.") {
			continue
		}
		if version == "" {
			version = a2aProtocolVersion
		}
		if strings.TrimSpace(iface.Tenant) != "" {
			return backendegress.Endpoint{}, "", errors.New("A2A Agent Card multi-tenant interface is not supported")
		}
		rawURL := strings.TrimSpace(iface.URL)
		if rawURL == "" {
			return baseEndpoint, version, nil
		}
		parsed, err := parseA2AEndpoint(rawURL)
		if err != nil {
			return backendegress.Endpoint{}, "", fmt.Errorf("A2A Agent Card interface URL is invalid: %w", err)
		}
		if !strings.EqualFold(parsed.Host, baseEndpoint.Host) {
			return backendegress.Endpoint{}, "", errors.New("A2A Agent Card interface URL must stay on the registered origin")
		}
		return parsed, version, nil
	}
	return backendegress.Endpoint{}, "", errors.New("A2A Agent Card does not advertise a compatible A2A v1.0 HTTP+JSON interface")
}

func sanitizeCardText(raw string, maxRunes int) string {
	var builder strings.Builder
	for _, r := range strings.ToValidUTF8(raw, "\uFFFD") {
		switch {
		case unicode.IsSpace(r):
			builder.WriteRune(' ')
		case unicode.IsControl(r), unicode.In(r, unicode.Cf):
			continue
		default:
			builder.WriteRune(r)
		}
	}
	cleaned := strings.Join(strings.Fields(builder.String()), " ")
	runes := []rune(cleaned)
	if len(runes) > maxRunes {
		return string(runes[:maxRunes-1]) + "…"
	}
	return cleaned
}

type a2aSendMessageRequest struct {
	Message       a2aMessage            `json:"message"`
	Configuration *a2aSendMessageConfig `json:"configuration,omitempty"`
}

type a2aSendMessageConfig struct {
	AcceptedOutputModes []string `json:"acceptedOutputModes,omitempty"`
	ReturnImmediately   bool     `json:"returnImmediately"`
}

type a2aMessage struct {
	MessageID string    `json:"messageId"`
	Role      string    `json:"role"`
	Parts     []a2aPart `json:"parts"`
}

type a2aPart struct {
	Text string `json:"text,omitempty"`
	Data any    `json:"data,omitempty"`
	URL  string `json:"url,omitempty"`
}

type a2aSendMessageResponse struct {
	Task    *a2aTask    `json:"task,omitempty"`
	Message *a2aMessage `json:"message,omitempty"`
	// Bare Task fallback for peers returning Task directly at top level.
	ID        string         `json:"id,omitempty"`
	Status    *a2aTaskStatus `json:"status,omitempty"`
	Artifacts []a2aArtifact  `json:"artifacts,omitempty"`
}

type a2aTask struct {
	ID        string         `json:"id"`
	Status    *a2aTaskStatus `json:"status,omitempty"`
	Artifacts []a2aArtifact  `json:"artifacts,omitempty"`
}

type a2aTaskStatus struct {
	State   string      `json:"state"`
	Message *a2aMessage `json:"message,omitempty"`
}

type a2aArtifact struct {
	ArtifactID string    `json:"artifactId,omitempty"`
	Name       string    `json:"name,omitempty"`
	Parts      []a2aPart `json:"parts,omitempty"`
}

type a2aCallOutcome struct {
	TaskID string
	State  string
	Text   string
}

func (s *Server) sendA2ATask(
	ctx context.Context,
	interfaceURL string,
	auth peerAuth,
	messageText string,
	briefContext string,
) (a2aCallOutcome, error) {
	parts := []a2aPart{{Text: messageText}}
	if strings.TrimSpace(briefContext) != "" {
		parts = append(parts, a2aPart{Text: "Context:\n" + briefContext})
	}
	payload, err := json.Marshal(a2aSendMessageRequest{
		Message: a2aMessage{
			MessageID: ids.New("a2amsg"),
			Role:      "ROLE_USER",
			Parts:     parts,
		},
		Configuration: &a2aSendMessageConfig{
			AcceptedOutputModes: []string{"text/plain", "application/json"},
			ReturnImmediately:   true,
		},
	})
	if err != nil {
		return a2aCallOutcome{}, errors.New("encode A2A request failed")
	}

	raw, _, err := s.doJSON(ctx, http.MethodPost, interfaceURL+"/message:send", payload, auth, maxTaskResponseBytes)
	if err != nil {
		return a2aCallOutcome{}, err
	}
	var resp a2aSendMessageResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return a2aCallOutcome{}, errors.New("A2A peer returned invalid JSON")
	}
	if resp.Message != nil && resp.Task == nil && resp.ID == "" {
		text := extractMessageText(resp.Message, auth.secret)
		return a2aCallOutcome{State: "completed", Text: text}, nil
	}
	task := resp.Task
	if task == nil && resp.ID != "" {
		task = &a2aTask{ID: resp.ID, Status: resp.Status, Artifacts: resp.Artifacts}
	}
	if task == nil {
		return a2aCallOutcome{}, errors.New("A2A peer response contained neither a task nor a message")
	}
	if err := validateTaskID(task.ID); err != nil {
		return a2aCallOutcome{}, err
	}

	pollInterval := s.pollInterval
	if pollInterval <= 0 {
		pollInterval = defaultPollInterval
	}
	transientErrors := 0
	for attempt := 0; ; attempt++ {
		safeTaskID := redactSecret(task.ID, auth.secret)
		state := normalizeTaskState(task.Status)
		switch state {
		case "TASK_STATE_COMPLETED":
			return a2aCallOutcome{TaskID: safeTaskID, State: "completed", Text: extractTaskText(task, auth.secret)}, nil
		case "TASK_STATE_FAILED":
			return a2aCallOutcome{TaskID: safeTaskID, State: "failed", Text: extractTaskText(task, auth.secret)}, nil
		case "TASK_STATE_CANCELED":
			return a2aCallOutcome{TaskID: safeTaskID, State: "canceled", Text: extractTaskText(task, auth.secret)}, nil
		case "TASK_STATE_REJECTED":
			return a2aCallOutcome{TaskID: safeTaskID, State: "rejected", Text: extractTaskText(task, auth.secret)}, nil
		case "TASK_STATE_INPUT_REQUIRED":
			// A peer cannot demand interactive input outside Turing's approval
			// and egress controls. Cancel best-effort and return a framed
			// non-completed outcome so the model sees why it stopped.
			s.cancelA2ATaskBestEffort(interfaceURL, auth, task.ID)
			return a2aCallOutcome{TaskID: safeTaskID, State: "input_required", Text: extractTaskText(task, auth.secret)}, nil
		case "TASK_STATE_AUTH_REQUIRED":
			s.cancelA2ATaskBestEffort(interfaceURL, auth, task.ID)
			return a2aCallOutcome{TaskID: safeTaskID, State: "auth_required", Text: extractTaskText(task, auth.secret)}, nil
		case "TASK_STATE_SUBMITTED", "TASK_STATE_WORKING":
			if attempt >= maxPollAttempts {
				s.cancelA2ATaskBestEffort(interfaceURL, auth, task.ID)
				return a2aCallOutcome{}, errors.New("A2A peer task timed out waiting for completion")
			}
			timer := time.NewTimer(pollInterval)
			select {
			case <-ctx.Done():
				timer.Stop()
				s.cancelA2ATaskBestEffort(interfaceURL, auth, task.ID)
				return a2aCallOutcome{}, ctx.Err()
			case <-timer.C:
			}
			polled, statusCode, pollErr := s.getA2ATask(ctx, interfaceURL, auth, task.ID)
			if pollErr != nil {
				if ctx.Err() == nil && isTransientPollFailure(statusCode) && transientErrors < maxTransientPollErrors {
					transientErrors++
					continue
				}
				s.cancelA2ATaskBestEffort(interfaceURL, auth, task.ID)
				return a2aCallOutcome{}, pollErr
			}
			transientErrors = 0
			task = polled
		default:
			s.cancelA2ATaskBestEffort(interfaceURL, auth, task.ID)
			return a2aCallOutcome{}, errors.New("A2A peer task returned an unrecognized state")
		}
	}
}

func isTransientPollFailure(statusCode int) bool {
	return statusCode == 0 || statusCode == http.StatusTooManyRequests || statusCode >= 500
}

func (s *Server) getA2ATask(ctx context.Context, interfaceURL string, auth peerAuth, taskID string) (*a2aTask, int, error) {
	if err := validateTaskID(taskID); err != nil {
		return nil, 0, err
	}
	raw, statusCode, err := s.doJSON(ctx, http.MethodGet, interfaceURL+"/tasks/"+url.PathEscape(taskID), nil, auth, maxTaskResponseBytes)
	if err != nil {
		return nil, statusCode, err
	}
	var wrapper struct {
		Task      *a2aTask       `json:"task,omitempty"`
		ID        string         `json:"id,omitempty"`
		Status    *a2aTaskStatus `json:"status,omitempty"`
		Artifacts []a2aArtifact  `json:"artifacts,omitempty"`
	}
	if err := json.Unmarshal(raw, &wrapper); err != nil {
		return nil, statusCode, errors.New("A2A peer returned invalid task JSON")
	}
	if wrapper.Task != nil {
		if wrapper.Task.ID == "" {
			wrapper.Task.ID = taskID
		}
		return wrapper.Task, statusCode, nil
	}
	id := wrapper.ID
	if id == "" {
		id = taskID
	}
	return &a2aTask{ID: id, Status: wrapper.Status, Artifacts: wrapper.Artifacts}, statusCode, nil
}

func (s *Server) cancelA2ATask(ctx context.Context, interfaceURL string, auth peerAuth, taskID string) error {
	if err := validateTaskID(taskID); err != nil {
		return err
	}
	_, _, err := s.doJSON(ctx, http.MethodPost, interfaceURL+"/tasks/"+url.PathEscape(taskID)+":cancel", []byte("{}"), auth, maxTaskResponseBytes)
	return err
}

func (s *Server) cancelA2ATaskBestEffort(interfaceURL string, auth peerAuth, taskID string) {
	cancelCtx, cancel := context.WithTimeout(context.Background(), cancelTaskTimeout)
	defer cancel()
	_ = s.cancelA2ATask(cancelCtx, interfaceURL, auth, taskID)
}

func (s *Server) doJSON(ctx context.Context, method, endpoint string, payload []byte, auth peerAuth, maxBytes int64) ([]byte, int, error) {
	var bodyReader *bytes.Reader
	var req *http.Request
	var err error
	if payload != nil {
		bodyReader = bytes.NewReader(payload)
		req, err = http.NewRequestWithContext(ctx, method, endpoint, bodyReader)
	} else {
		req, err = http.NewRequestWithContext(ctx, method, endpoint, nil)
	}
	if err != nil {
		return nil, 0, errors.New("build A2A HTTP request failed")
	}
	auth.apply(req)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := s.clientFor().Do(req)
	if err != nil {
		return nil, 0, redactError(err, auth.secret)
	}
	defer func() { _ = resp.Body.Close() }()
	body, readErr := readBoundedBody(resp.Body, maxBytes)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, resp.StatusCode, fmt.Errorf("A2A peer returned HTTP %d", resp.StatusCode)
	}
	if readErr != nil {
		return nil, resp.StatusCode, redactError(readErr, auth.secret)
	}
	return body, resp.StatusCode, nil
}

func validateTaskID(taskID string) error {
	if taskID == "" || len(taskID) > maxTaskIDBytes || taskID == "." || taskID == ".." {
		return errors.New("A2A peer returned an invalid task id")
	}
	for _, r := range taskID {
		if unicode.IsControl(r) || r == '/' || r == '\\' || r == '?' || r == '#' || r == ' ' {
			return errors.New("A2A peer returned an invalid task id")
		}
	}
	return nil
}

func normalizeTaskState(status *a2aTaskStatus) string {
	if status == nil {
		return ""
	}
	return strings.ToUpper(strings.TrimSpace(status.State))
}

func extractTaskText(task *a2aTask, secret []byte) string {
	if task == nil {
		return ""
	}
	var segments []string
	totalParts := 0
	for index, artifact := range task.Artifacts {
		if index >= maxTaskArtifacts || totalParts >= maxTaskParts {
			break
		}
		artifactText, used := extractPartsText(artifact.Parts, maxTaskParts-totalParts, secret)
		totalParts += used
		if artifactText == "" {
			continue
		}
		if name := sanitizeCardText(redactSecret(artifact.Name, secret), 120); name != "" {
			segments = append(segments, fmt.Sprintf("[%s]\n%s", name, artifactText))
		} else {
			segments = append(segments, artifactText)
		}
	}
	if task.Status != nil && task.Status.Message != nil && totalParts < maxTaskParts {
		statusText, _ := extractPartsText(task.Status.Message.Parts, maxTaskParts-totalParts, secret)
		if statusText != "" && (len(segments) == 0 || !strings.Contains(strings.Join(segments, "\n"), statusText)) {
			segments = append(segments, statusText)
		}
	}
	return redactSecret(strings.Join(segments, "\n\n"), secret)
}

func extractMessageText(message *a2aMessage, secret []byte) string {
	if message == nil {
		return ""
	}
	text, _ := extractPartsText(message.Parts, maxTaskParts, secret)
	return redactSecret(text, secret)
}

func extractPartsText(parts []a2aPart, budget int, secret []byte) (string, int) {
	var lines []string
	used := 0
	for _, part := range parts {
		if used >= budget {
			break
		}
		used++
		switch {
		case strings.TrimSpace(part.Text) != "":
			lines = append(lines, redactSecret(part.Text, secret))
		case part.Data != nil:
			redactedData := redactJSONValue(part.Data, secret)
			if encoded, err := json.Marshal(redactedData); err == nil {
				lines = append(lines, redactSecret(string(encoded), secret))
			}
		case strings.TrimSpace(part.URL) != "":
			lines = append(lines, "[external file URI omitted for safety]")
		}
	}
	return strings.Join(lines, "\n"), used
}

// redactJSONValue walks decoded JSON structures and redacts secret before
// json.Marshal escapes characters such as quotes, backslashes, or angle
// brackets.
func redactJSONValue(value any, secret []byte) any {
	if len(secret) == 0 || value == nil {
		return value
	}
	switch typed := value.(type) {
	case string:
		return redactSecret(typed, secret)
	case []any:
		out := make([]any, len(typed))
		for index, item := range typed {
			out[index] = redactJSONValue(item, secret)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(typed))
		for key, item := range typed {
			out[redactSecret(key, secret)] = redactJSONValue(item, secret)
		}
		return out
	default:
		return value
	}
}
