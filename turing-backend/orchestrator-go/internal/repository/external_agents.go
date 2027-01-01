package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"strings"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
)

// Bounds are set here rather than in an editor, because the editor is one
// client of several and every one of these strings is copied into a job
// payload for each message sent to the agent.
const (
	maxExternalAgentNameRunes           = 120
	maxExternalAgentModelRunes          = 200
	maxExternalAgentBaseURLRunes        = 500
	maxExternalAgentCredentialRefRunes  = 64
	maxExternalAgentContextWindowTokens = 16 * 1024 * 1024
	maxExternalAgentMaxOutputTokens     = maxExternalAgentContextWindowTokens - 1
)

var (
	ErrExternalAgentNotFound             = errors.New("agent not found")
	ErrExternalAgentNameTaken            = errors.New("an agent with that name already exists")
	ErrExternalAgentNameEmpty            = errors.New("agent name is required")
	ErrExternalAgentNameTooLong          = errors.New("agent name is too long")
	ErrExternalAgentModelEmpty           = errors.New("agent model is required")
	ErrExternalAgentModelTooLong         = errors.New("agent model is too long")
	ErrExternalAgentBaseURLEmpty         = errors.New("agent base URL is required")
	ErrExternalAgentBaseURLInvalid       = errors.New("agent base URL must be an absolute http or https URL with no query or fragment")
	ErrExternalAgentBaseURLTooLong       = errors.New("agent base URL is too long")
	ErrExternalAgentBaseURLInsecure      = errors.New("a base URL that is not on this machine must use https")
	ErrExternalAgentBaseURLCredentials   = errors.New("agent base URL must not carry a username or password")
	ErrExternalAgentCredentialRefEmpty   = errors.New("agent credential name is required")
	ErrExternalAgentCredentialRefFormat  = errors.New("agent credential name may only contain letters, digits, dot, dash and underscore")
	ErrExternalAgentCredentialRefLong    = errors.New("agent credential name is too long")
	ErrExternalAgentProviderInvalid      = errors.New("agent provider is unsupported")
	ErrExternalAgentWireProtocolInvalid  = errors.New("agent wire protocol is unsupported")
	ErrExternalAgentContextWindowInvalid = errors.New("agent context window tokens must be 0 or between 2 and 16777216")
	ErrExternalAgentMaxOutputInvalid     = errors.New("agent max output tokens must be 0 or between 1 and 16777215")
	ErrExternalAgentTokenBudgetInvalid   = errors.New("agent max output tokens requires a larger context window")
)

// externalAgentProviders is the closed set the column accepts. Kept as strings
// rather than integers so a row read by a human, or by a build that predates a
// new vendor, still says what it means.
var externalAgentProviders = map[string]struct{}{
	"anthropic": {},
	"openai":    {},
	"google":    {},
	"xai":       {},
	"other":     {},
}

var externalAgentWireProtocols = map[string]struct{}{
	"auto":                    {},
	"openai_chat_completions": {},
	"openai_responses":        {},
	"anthropic_messages":      {},
	"google_gemini":           {},
}

// ExternalAgent is an assistant that does not run on this machine.
//
// There is no API key field, and that is the point: CredentialRef names a key
// the backend resolves from its own environment. See 0007_agents.sql.
type ExternalAgent struct {
	AgentID             string
	DisplayName         string
	Provider            string
	BaseURL             string
	Model               string
	CredentialRef       string
	WireProtocol        string
	ContextWindowTokens int
	MaxOutputTokens     int
	SupportsVision      bool
	Capabilities        *ProviderCapabilityRecord
	CreatedAt           string
	UpdatedAt           string
}

// externalAgentColumns is the one place the column list lives. Every read below
// selects exactly this and scans it with scanExternalAgent, so adding a column
// is one edit rather than four that must agree.
const externalAgentColumns = `id, display_name, provider, base_url, model, credential_ref, wire_protocol, context_window_tokens, max_output_tokens, supports_vision, capabilities_json, created_at, updated_at`

// scanRow is what *sql.Row and *sql.Rows have in common, so one scan serves
// single-row reads inside and outside a transaction as well as list reads.
type scanRow interface {
	Scan(dest ...any) error
}

func scanExternalAgent(row scanRow) (ExternalAgent, error) {
	var agent ExternalAgent
	var supportsVision int
	var capabilitiesJSON string
	err := row.Scan(&agent.AgentID, &agent.DisplayName, &agent.Provider, &agent.BaseURL,
		&agent.Model, &agent.CredentialRef, &agent.WireProtocol,
		&agent.ContextWindowTokens, &agent.MaxOutputTokens, &supportsVision, &capabilitiesJSON,
		&agent.CreatedAt, &agent.UpdatedAt)
	if err == nil {
		agent.SupportsVision = supportsVision != 0
		agent.Capabilities = unmarshalProviderCapabilitiesJSON(capabilitiesJSON)
	}
	return agent, err
}

// ExternalAgentInput is what a caller supplies for a create or an update.
type ExternalAgentInput struct {
	DisplayName         string
	Provider            string
	BaseURL             string
	Model               string
	CredentialRef       string
	WireProtocol        string
	ContextWindowTokens int
	MaxOutputTokens     int
	SupportsVision      bool
	Capabilities        *ProviderCapabilityRecord
}

// ExternalAgentTarget is what a queued job carries: enough to reach the agent
// and to name it in the transcript, and nothing else.
//
// The json tags are load-bearing. This struct is written into
// jobs.payload_json and read back when the job is claimed, possibly by a
// different build; adding tags later would silently decode every already
// queued job's target to empty strings, which would route a run that was meant
// for a cloud agent at an empty base URL.
type ExternalAgentTarget struct {
	AgentID             string                    `json:"agentId"`
	DisplayName         string                    `json:"displayName"`
	BaseURL             string                    `json:"baseUrl"`
	CredentialRef       string                    `json:"credentialRef"`
	Provider            string                    `json:"provider,omitempty"`
	WireProtocol        string                    `json:"wireProtocol,omitempty"`
	ContextWindowTokens int                       `json:"contextWindowTokens,omitempty"`
	MaxOutputTokens     int                       `json:"maxOutputTokens,omitempty"`
	SupportsVision      bool                      `json:"supportsVision,omitempty"`
	Capabilities        *ProviderCapabilityRecord `json:"capabilities,omitempty"`
}

func validateExternalAgent(input ExternalAgentInput) (ExternalAgentInput, error) {
	wireProtocol := strings.TrimSpace(strings.ToLower(input.WireProtocol))
	if wireProtocol == "" {
		wireProtocol = "auto"
	}
	cleaned := ExternalAgentInput{
		DisplayName:         strings.TrimSpace(input.DisplayName),
		Provider:            strings.TrimSpace(strings.ToLower(input.Provider)),
		BaseURL:             strings.TrimSpace(input.BaseURL),
		Model:               strings.TrimSpace(input.Model),
		CredentialRef:       strings.TrimSpace(input.CredentialRef),
		WireProtocol:        wireProtocol,
		ContextWindowTokens: input.ContextWindowTokens,
		MaxOutputTokens:     input.MaxOutputTokens,
		SupportsVision:      input.SupportsVision,
	}
	if input.Capabilities != nil {
		caps, err := NormalizeProviderCapabilities(input.Capabilities)
		if err != nil {
			return ExternalAgentInput{}, err
		}
		if cleaned.ContextWindowTokens == 0 && caps.ContextWindowTokens > 0 {
			cleaned.ContextWindowTokens = caps.ContextWindowTokens
		} else if cleaned.ContextWindowTokens > 0 && caps.ContextWindowTokens == 0 {
			caps.ContextWindowTokens = cleaned.ContextWindowTokens
		} else if cleaned.ContextWindowTokens > 0 && caps.ContextWindowTokens > 0 && cleaned.ContextWindowTokens != caps.ContextWindowTokens {
			return ExternalAgentInput{}, ErrProviderCapabilityInvalid
		}
		if cleaned.MaxOutputTokens == 0 && caps.MaxOutputTokens > 0 {
			cleaned.MaxOutputTokens = caps.MaxOutputTokens
		} else if cleaned.MaxOutputTokens > 0 && caps.MaxOutputTokens == 0 {
			caps.MaxOutputTokens = cleaned.MaxOutputTokens
		} else if cleaned.MaxOutputTokens > 0 && caps.MaxOutputTokens > 0 && cleaned.MaxOutputTokens != caps.MaxOutputTokens {
			return ExternalAgentInput{}, ErrProviderCapabilityInvalid
		}
		cleaned.Capabilities = caps
	}
	switch {
	case cleaned.DisplayName == "":
		return ExternalAgentInput{}, ErrExternalAgentNameEmpty
	case len([]rune(cleaned.DisplayName)) > maxExternalAgentNameRunes:
		return ExternalAgentInput{}, ErrExternalAgentNameTooLong
	case cleaned.Model == "":
		return ExternalAgentInput{}, ErrExternalAgentModelEmpty
	case len([]rune(cleaned.Model)) > maxExternalAgentModelRunes:
		return ExternalAgentInput{}, ErrExternalAgentModelTooLong
	}
	if _, ok := externalAgentProviders[cleaned.Provider]; !ok {
		return ExternalAgentInput{}, ErrExternalAgentProviderInvalid
	}
	if _, ok := externalAgentWireProtocols[cleaned.WireProtocol]; !ok {
		return ExternalAgentInput{}, ErrExternalAgentWireProtocolInvalid
	}
	if cleaned.ContextWindowTokens < 0 || cleaned.ContextWindowTokens == 1 || cleaned.ContextWindowTokens > maxExternalAgentContextWindowTokens {
		return ExternalAgentInput{}, ErrExternalAgentContextWindowInvalid
	}
	if cleaned.MaxOutputTokens < 0 || cleaned.MaxOutputTokens > maxExternalAgentMaxOutputTokens {
		return ExternalAgentInput{}, ErrExternalAgentMaxOutputInvalid
	}
	if cleaned.MaxOutputTokens > 0 && (cleaned.ContextWindowTokens == 0 || cleaned.MaxOutputTokens >= cleaned.ContextWindowTokens) {
		return ExternalAgentInput{}, ErrExternalAgentTokenBudgetInvalid
	}
	canonicalBaseURL, err := validateExternalAgentBaseURL(cleaned.BaseURL)
	if err != nil {
		return ExternalAgentInput{}, err
	}
	cleaned.BaseURL = canonicalBaseURL
	if err := validateCredentialRef(cleaned.CredentialRef); err != nil {
		return ExternalAgentInput{}, err
	}
	return cleaned, nil
}

// validateExternalAgentBaseURL rejects anything that is not a plain absolute
// http(s) endpoint, and refuses plaintext http to anywhere but this machine.
//
// The https rule is not pedantry. Everything routed to one of these carries
// the whole conversation, and an http endpoint on someone else's network would
// carry it in the clear — a privacy hole no wording in the client could
// honestly warn about. Exact localhost and loopback IP literals stay allowed
// for local development. The Docker host alias is not a loopback identity and
// therefore requires HTTPS when keyed.
func validateExternalAgentBaseURL(baseURL string) (string, error) {
	if baseURL == "" {
		return "", ErrExternalAgentBaseURLEmpty
	}
	if len([]rune(baseURL)) > maxExternalAgentBaseURLRunes {
		return "", ErrExternalAgentBaseURLTooLong
	}
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return "", ErrExternalAgentBaseURLInvalid
	}
	scheme := strings.ToLower(parsed.Scheme)
	if !parsed.IsAbs() || parsed.Hostname() == "" ||
		(scheme != "http" && scheme != "https") ||
		parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" {
		return "", ErrExternalAgentBaseURLInvalid
	}
	// https://user:sk-secret@host/v1 passes every check above — it is absolute,
	// https, has a hostname, and carries no query or fragment — and Go's HTTP
	// client turns that userinfo into an Authorization header. It IS a
	// credential. Accepting it would put a third-party secret in the one place
	// this whole design exists to keep clean: the base_url column, from which it
	// would be copied into every job payload, sent over the runtime stream, and
	// handed back to any client that lists agents. Refused here, at the only
	// door into that column.
	if parsed.User != nil {
		return "", ErrExternalAgentBaseURLCredentials
	}
	endpoint, err := egress.ParseKeyedEndpoint(baseURL)
	if err != nil {
		if scheme == "http" {
			return "", ErrExternalAgentBaseURLInsecure
		}
		return "", ErrExternalAgentBaseURLInvalid
	}
	return endpoint.Canonical, nil
}

// validateCredentialRef bounds the one string that crosses into an
// environment lookup. Restricting it to an obvious identifier alphabet keeps a
// crafted name from becoming anything but a failed lookup.
func validateCredentialRef(ref string) error {
	if ref == "" {
		return ErrExternalAgentCredentialRefEmpty
	}
	if len([]rune(ref)) > maxExternalAgentCredentialRefRunes {
		return ErrExternalAgentCredentialRefLong
	}
	for _, character := range ref {
		switch {
		case character >= 'a' && character <= 'z',
			character >= 'A' && character <= 'Z',
			character >= '0' && character <= '9',
			character == '_', character == '-', character == '.':
			continue
		default:
			return ErrExternalAgentCredentialRefFormat
		}
	}
	return nil
}

func (r *Repository) CreateExternalAgent(ctx context.Context, input ExternalAgentInput) (ExternalAgent, error) {
	cleaned, err := validateExternalAgent(input)
	if err != nil {
		return ExternalAgent{}, err
	}
	capabilitiesJSON, err := marshalProviderCapabilitiesJSON(cleaned.Capabilities)
	if err != nil {
		return ExternalAgent{}, err
	}
	createdAt := now()
	agent := ExternalAgent{
		AgentID:             ids.New("agent"),
		DisplayName:         cleaned.DisplayName,
		Provider:            cleaned.Provider,
		BaseURL:             cleaned.BaseURL,
		Model:               cleaned.Model,
		CredentialRef:       cleaned.CredentialRef,
		WireProtocol:        cleaned.WireProtocol,
		ContextWindowTokens: cleaned.ContextWindowTokens,
		MaxOutputTokens:     cleaned.MaxOutputTokens,
		SupportsVision:      cleaned.SupportsVision,
		Capabilities:        cleaned.Capabilities.Clone(),
		CreatedAt:           createdAt,
		UpdatedAt:           createdAt,
	}
	supportsVision := 0
	if agent.SupportsVision {
		supportsVision = 1
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO external_agents (id, display_name, provider, base_url, model, credential_ref, wire_protocol, context_window_tokens, max_output_tokens, supports_vision, capabilities_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		agent.AgentID, agent.DisplayName, agent.Provider, agent.BaseURL, agent.Model, agent.CredentialRef,
		agent.WireProtocol, agent.ContextWindowTokens, agent.MaxOutputTokens, supportsVision, capabilitiesJSON, createdAt, createdAt)
	if err != nil {
		if isUniqueViolation(err) {
			return ExternalAgent{}, ErrExternalAgentNameTaken
		}
		return ExternalAgent{}, err
	}
	return agent, nil
}

func (r *Repository) UpdateExternalAgent(ctx context.Context, agentID string, input ExternalAgentInput) (ExternalAgent, error) {
	cleaned, err := validateExternalAgent(input)
	if err != nil {
		return ExternalAgent{}, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ExternalAgent{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var existingCapsJSON string
	if err := tx.QueryRowContext(ctx, `SELECT capabilities_json FROM external_agents WHERE id = ?`, agentID).Scan(&existingCapsJSON); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ExternalAgent{}, ErrExternalAgentNotFound
		}
		return ExternalAgent{}, err
	}

	// Preserve an operator's previously declared capabilities when an update
	// omits the capabilities field (for example, edits from clients that only
	// expose display name, model, or token ceilings), while unconditionally
	// synchronizing the top-level token ceilings (including 0 = inherit
	// default) so clearing a limit never leaves a stale or invalid pair behind.
	effectiveCaps := cleaned.Capabilities
	if effectiveCaps == nil && strings.TrimSpace(existingCapsJSON) != "" {
		if existingCaps := unmarshalProviderCapabilitiesJSON(existingCapsJSON); existingCaps != nil {
			existingCaps.ContextWindowTokens = cleaned.ContextWindowTokens
			existingCaps.MaxOutputTokens = cleaned.MaxOutputTokens
			normalized, normErr := NormalizeProviderCapabilities(existingCaps)
			if normErr != nil {
				return ExternalAgent{}, normErr
			}
			effectiveCaps = normalized
		}
	}
	capabilitiesJSON, err := marshalProviderCapabilitiesJSON(effectiveCaps)
	if err != nil {
		return ExternalAgent{}, err
	}
	supportsVision := 0
	if cleaned.SupportsVision {
		supportsVision = 1
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE external_agents
		SET display_name = ?, provider = ?, base_url = ?, model = ?, credential_ref = ?, wire_protocol = ?, context_window_tokens = ?, max_output_tokens = ?, supports_vision = ?, capabilities_json = ?, updated_at = ?
		WHERE id = ?`,
		cleaned.DisplayName, cleaned.Provider, cleaned.BaseURL, cleaned.Model, cleaned.CredentialRef,
		cleaned.WireProtocol, cleaned.ContextWindowTokens, cleaned.MaxOutputTokens, supportsVision, capabilitiesJSON, now(), agentID)
	if err != nil {
		if isUniqueViolation(err) {
			return ExternalAgent{}, ErrExternalAgentNameTaken
		}
		return ExternalAgent{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return ExternalAgent{}, err
	}
	if affected == 0 {
		return ExternalAgent{}, ErrExternalAgentNotFound
	}
	updated, err := scanExternalAgent(tx.QueryRowContext(ctx,
		`SELECT `+externalAgentColumns+` FROM external_agents WHERE id = ?`, agentID))
	if err != nil {
		return ExternalAgent{}, err
	}
	if err := tx.Commit(); err != nil {
		return ExternalAgent{}, err
	}
	return updated, nil
}

func (r *Repository) GetExternalAgent(ctx context.Context, agentID string) (ExternalAgent, error) {
	agent, err := scanExternalAgent(r.db.QueryRowContext(ctx,
		`SELECT `+externalAgentColumns+` FROM external_agents WHERE id = ?`, agentID))
	if errors.Is(err, sql.ErrNoRows) {
		return ExternalAgent{}, ErrExternalAgentNotFound
	}
	return agent, err
}

// ResolveExternalAgent looks up a configured ExternalAgent by its exact ID
// first, then by case-insensitive display name (unique in SQLite).
func (r *Repository) ResolveExternalAgent(ctx context.Context, ref string) (ExternalAgent, error) {
	trimmed := strings.TrimSpace(ref)
	if trimmed == "" {
		return ExternalAgent{}, ErrExternalAgentNotFound
	}
	agent, err := r.GetExternalAgent(ctx, trimmed)
	if err == nil || !errors.Is(err, ErrExternalAgentNotFound) {
		return agent, err
	}
	agent, err = scanExternalAgent(r.db.QueryRowContext(ctx,
		`SELECT `+externalAgentColumns+` FROM external_agents WHERE display_name = ? COLLATE NOCASE`, trimmed))
	if errors.Is(err, sql.ErrNoRows) {
		return ExternalAgent{}, ErrExternalAgentNotFound
	}
	return agent, err
}

// DeleteExternalAgent removes an agent, which also returns every conversation
// routed to it to the local assistant (ON DELETE CASCADE). Failing towards
// "stays on this machine" is the only safe direction.
func (r *Repository) DeleteExternalAgent(ctx context.Context, agentID string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM external_agents WHERE id = ?`, agentID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrExternalAgentNotFound
	}
	return nil
}

// ListExternalAgents orders by name so the list reads the same way every
// visit. A list that reorders itself between visits is one nobody can learn.
func (r *Repository) ListExternalAgents(ctx context.Context) ([]ExternalAgent, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+externalAgentColumns+` FROM external_agents ORDER BY display_name COLLATE NOCASE, id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var agents []ExternalAgent
	for rows.Next() {
		agent, err := scanExternalAgent(rows)
		if err != nil {
			return nil, err
		}
		agents = append(agents, agent)
	}
	return agents, rows.Err()
}

// SetSessionAgent routes a conversation to an agent, replacing wherever it was
// going before. Idempotent: choosing the same destination twice is what a
// double tap looks like and it means the same as choosing it once.
func (r *Repository) SetSessionAgent(ctx context.Context, sessionID string, agentID string) (ExternalAgent, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ExternalAgent{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := requireChatSessionTx(ctx, tx, sessionID); err != nil {
		return ExternalAgent{}, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO session_external_agent (session_id, agent_id, routed_at) VALUES (?, ?, ?)
		ON CONFLICT(session_id) DO UPDATE SET agent_id = excluded.agent_id, routed_at = excluded.routed_at`,
		sessionID, agentID, now()); err != nil {
		if isForeignKeyViolation(err) {
			// The constraint does not say which side is missing, and telling
			// someone their agent is gone when it is the conversation that
			// went stale sends them to look in the wrong place.
			//
			// Probed on tx, NOT on the pool. The connection pool is capped at
			// one connection (db.Open), so a read issued through r.db while
			// this transaction still holds that connection waits for a
			// connection the transaction will not release until the read
			// returns — a deadlock that only shows up on the error path.
			return ExternalAgent{}, missingRouteSideTx(ctx, tx, sessionID)
		}
		return ExternalAgent{}, err
	}
	clearedLocal, err := tx.ExecContext(ctx, `DELETE FROM session_local_engine WHERE session_id = ?`, sessionID)
	if err != nil {
		return ExternalAgent{}, err
	}
	if localAffected, err := clearedLocal.RowsAffected(); err != nil {
		return ExternalAgent{}, err
	} else if localAffected > 0 {
		if err := recordAuditTx(ctx, tx, "", "client", "", "session.local_engine.cleared", sessionID, "{}"); err != nil {
			return ExternalAgent{}, err
		}
	}
	clearedHarness, err := tx.ExecContext(ctx, `DELETE FROM session_agent_harnesses WHERE session_id = ?`, sessionID)
	if err != nil {
		return ExternalAgent{}, err
	}
	if affected, err := clearedHarness.RowsAffected(); err != nil {
		return ExternalAgent{}, err
	} else if affected > 0 {
		if err := recordAuditTx(ctx, tx, "", "client", "", "session.agent_harness.cleared", sessionID, "{}"); err != nil {
			return ExternalAgent{}, err
		}
	}
	agent, err := scanExternalAgent(tx.QueryRowContext(ctx,
		`SELECT `+externalAgentColumns+` FROM external_agents WHERE id = ?`, agentID))
	if errors.Is(err, sql.ErrNoRows) {
		return ExternalAgent{}, ErrExternalAgentNotFound
	}
	if err != nil {
		return ExternalAgent{}, err
	}
	// Pointing a conversation at a third party is the most consequential thing
	// this app lets someone do, so it leaves a record — in the same
	// transaction as the routing itself, or the record could disagree with
	// reality. The endpoint host, not the full URL: enough to say who the
	// recipient is without copying a string a user might have pasted anything
	// into.
	if err := recordAuditTx(ctx, tx, "", "client", "", "session.routed", sessionID,
		auditPayload(map[string]any{
			"agentId":  agent.AgentID,
			"agent":    agent.DisplayName,
			"endpoint": ExternalAgentEndpointHost(agent.BaseURL),
			"model":    agent.Model,
		})); err != nil {
		return ExternalAgent{}, err
	}
	if err := tx.Commit(); err != nil {
		return ExternalAgent{}, err
	}
	return agent, nil
}

// auditPayload marshals an audit payload, degrading to an empty object rather
// than failing the change it describes. An unrecordable detail is worth less
// than the routing decision itself succeeding.
func auditPayload(fields map[string]any) string {
	encoded, err := json.Marshal(fields)
	if err != nil {
		return "{}"
	}
	return string(encoded)
}

// missingRouteSideTx probes which end of a failed route does not exist. Only
// reached on the error path, so the extra read costs nothing in the normal
// case. Takes the transaction rather than the repository because the pool
// holds a single connection — see the call site.
func missingRouteSideTx(ctx context.Context, tx *sql.Tx, sessionID string) error {
	var exists int
	err := tx.QueryRowContext(ctx, sessionExistsQuery, sessionID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrSessionNotFound
	}
	if err != nil {
		return err
	}
	// The conversation exists, so the other end of the constraint is what does
	// not.
	return ErrExternalAgentNotFound
}

// ClearSessionAgent returns a conversation to the local assistant. Clearing a
// conversation that was already local succeeds: the caller asked for a state,
// and that state is what it gets.
func (r *Repository) ClearSessionAgent(ctx context.Context, sessionID string) error {
	if err := r.requireSession(ctx, sessionID); err != nil {
		return err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := requireChatSessionTx(ctx, tx, sessionID); err != nil {
		return err
	}

	result, err := tx.ExecContext(ctx, `DELETE FROM session_external_agent WHERE session_id = ?`, sessionID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	// Only when something actually changed. Recording every no-op clear would
	// bury the routing decisions the log exists to show.
	if affected > 0 {
		if err := recordAuditTx(ctx, tx, "", "client", "", "session.unrouted", sessionID, "{}"); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// GetSessionAgent reports where a conversation's messages go. The boolean is
// false for the local assistant, which is not an absence of configuration but
// the default and the common case.
func (r *Repository) GetSessionAgent(ctx context.Context, sessionID string) (ExternalAgent, bool, error) {
	if err := r.requireSession(ctx, sessionID); err != nil {
		return ExternalAgent{}, false, err
	}
	agent, err := scanExternalAgent(r.db.QueryRowContext(ctx, sessionAgentQuery, sessionID))
	if errors.Is(err, sql.ErrNoRows) {
		return ExternalAgent{}, false, nil
	}
	if err != nil {
		return ExternalAgent{}, false, err
	}
	return agent, true, nil
}

// sessionAgentQuery is shared by the read-committed path and the one inside
// the enqueue transaction, so the two can never disagree about what a
// conversation's destination is.
const sessionAgentQuery = `
	SELECT a.id, a.display_name, a.provider, a.base_url, a.model, a.credential_ref, a.wire_protocol, a.context_window_tokens, a.max_output_tokens, a.supports_vision, a.capabilities_json, a.created_at, a.updated_at
	FROM session_external_agent r
	JOIN external_agents a ON a.id = r.agent_id
	WHERE r.session_id = ?`

const sessionExistsQuery = `SELECT 1 FROM sessions WHERE id = ?`

func (r *Repository) requireSession(ctx context.Context, sessionID string) error {
	var deletionState string
	err := r.db.QueryRowContext(ctx, `SELECT deletion_state FROM sessions WHERE id = ?`, sessionID).Scan(&deletionState)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrSessionNotFound
	}
	if err != nil {
		return err
	}
	if deletionState != "active" {
		return ErrSessionDeleting
	}
	return nil
}

// sessionExternalAgentTx reads the destination to freeze into a job payload.
// It runs inside the enqueue transaction so the snapshot matches the message
// the user actually sent: re-routing, editing or deleting the agent while the
// job waits in the queue must not change where an accepted message goes, and
// must not silently redirect a transcript to a different company.
func sessionExternalAgentTx(ctx context.Context, tx *sql.Tx, sessionID string) (ExternalAgent, bool, error) {
	agent, err := scanExternalAgent(tx.QueryRowContext(ctx, sessionAgentQuery, sessionID))
	if errors.Is(err, sql.ErrNoRows) {
		return ExternalAgent{}, false, nil
	}
	if err != nil {
		return ExternalAgent{}, false, err
	}
	return agent, true, nil
}

// ExternalAgentEndpointHost is what the "leaves your machine" notice names.
// The host alone, not the full URL: it is the part that identifies who
// received the conversation, and a path adds noise to a sentence that has to
// be read in a hurry.
func ExternalAgentEndpointHost(baseURL string) string {
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Host == "" {
		return baseURL
	}
	return parsed.Host
}
