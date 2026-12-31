package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/webhooksign"
)

const (
	WebhookAuthModeBearer               = "bearer"
	WebhookAuthModeStandardWebhooksHMAC = "standard_webhooks_hmac"

	WebhookStatusActive  = "active"
	WebhookStatusRevoked = "revoked"

	maxWebhookDisplayNameRunes = 64
)

var webhookNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)

var (
	ErrWebhookNotFound         = errors.New("outbound webhook not found")
	ErrWebhookNameTaken        = errors.New("an outbound webhook with that name already exists")
	ErrWebhookNameInvalid      = errors.New("webhook name must be lowercase alphanumerics, '.', '_' or '-', 1 to 64 characters")
	ErrWebhookDisplayInvalid   = errors.New("webhook display name is invalid")
	ErrWebhookEndpointInvalid  = errors.New("webhook endpoint must be a public HTTPS URL without query, fragment, or credentials")
	ErrWebhookAuthModeInvalid  = errors.New("webhook auth mode is invalid")
	ErrWebhookSecretRequired   = errors.New("sealed webhook credential is required")
	ErrWebhookConsentRequired  = errors.New("webhook consent grants are required")
	ErrWebhookAlreadyRevoked   = errors.New("outbound webhook is already revoked")
	ErrWebhookNotUsable        = errors.New("outbound webhook credential is unavailable")
	ErrWebhookCapReached       = errors.New("maximum active outbound webhooks reached; revoke an existing webhook first")
	ErrWebhookEndpointTooLarge = errors.New("webhook destination metadata exceeds the remote egress disclosure size limit; use a shorter endpoint or display name")
)

// OutboundWebhook is the metadata-only read model. Full ciphertext is read only
// via GetSealedWebhookByName during a single authorized dispatch.
type OutboundWebhook struct {
	WebhookID        string
	Name             string
	DisplayName      string
	Endpoint         string
	EndpointHost     string
	AuthMode         string
	CredentialHint   string
	CredentialHeader []byte
	Status           string
	GrantedScopes    []string
	ConsentGrantedAt string
	RevokedAt        string
	CreatedAt        string
	UpdatedAt        string
}

type SealedWebhookCredential struct {
	WebhookID    string
	Name         string
	DisplayName  string
	Endpoint     string
	EndpointHost string
	AuthMode     string
	Status       string
	Ciphertext   []byte
}

type NewOutboundWebhook struct {
	WebhookID            string
	Name                 string
	DisplayName          string
	Endpoint             string
	AuthMode             string
	CredentialCiphertext []byte
	CredentialHint       string
	GrantedScopes        []string
}

func validateNewOutboundWebhook(input NewOutboundWebhook) (NewOutboundWebhook, string, error) {
	input.WebhookID = strings.TrimSpace(input.WebhookID)
	input.Name = strings.ToLower(strings.TrimSpace(input.Name))
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	input.Endpoint = strings.TrimSpace(input.Endpoint)
	input.AuthMode = strings.TrimSpace(input.AuthMode)

	if input.WebhookID == "" {
		return NewOutboundWebhook{}, "", errors.New("webhook id is required")
	}
	if !webhookNamePattern.MatchString(input.Name) {
		return NewOutboundWebhook{}, "", ErrWebhookNameInvalid
	}
	if input.DisplayName == "" || utf8.RuneCountInString(input.DisplayName) > maxWebhookDisplayNameRunes {
		return NewOutboundWebhook{}, "", ErrWebhookDisplayInvalid
	}
	parsed, err := webhooksign.ParseWebhookURL(input.Endpoint, false)
	if err != nil {
		return NewOutboundWebhook{}, "", ErrWebhookEndpointInvalid
	}
	input.Endpoint = parsed.Canonical
	if input.AuthMode != WebhookAuthModeBearer && input.AuthMode != WebhookAuthModeStandardWebhooksHMAC {
		return NewOutboundWebhook{}, "", ErrWebhookAuthModeInvalid
	}
	if len(input.CredentialCiphertext) == 0 {
		return NewOutboundWebhook{}, "", ErrWebhookSecretRequired
	}
	if len(input.GrantedScopes) == 0 {
		return NewOutboundWebhook{}, "", ErrWebhookConsentRequired
	}
	return input, parsed.Host, nil
}

func (r *Repository) CreateOutboundWebhook(ctx context.Context, input NewOutboundWebhook) (OutboundWebhook, error) {
	validated, endpointHost, err := validateNewOutboundWebhook(input)
	if err != nil {
		return OutboundWebhook{}, err
	}
	scopesJSON, err := json.Marshal(validated.GrantedScopes)
	if err != nil {
		return OutboundWebhook{}, err
	}
	createdAt := now()
	hook := OutboundWebhook{
		WebhookID:        validated.WebhookID,
		Name:             validated.Name,
		DisplayName:      validated.DisplayName,
		Endpoint:         validated.Endpoint,
		EndpointHost:     endpointHost,
		AuthMode:         validated.AuthMode,
		CredentialHint:   validated.CredentialHint,
		CredentialHeader: credentialHeader(validated.CredentialCiphertext),
		Status:           WebhookStatusActive,
		GrantedScopes:    append([]string(nil), validated.GrantedScopes...),
		ConsentGrantedAt: createdAt,
		CreatedAt:        createdAt,
		UpdatedAt:        createdAt,
	}
	// Enforce the remote egress disclosure entry-size limit at registration
	// time so a newly registered webhook can never block subsequent chat sends.
	entrySize, err := WebhookEndpointEntrySize(WebhookEndpointEgress{
		WebhookID:    hook.WebhookID,
		Name:         hook.Name,
		DisplayName:  integrationDisplayName(hook.DisplayName, hook.WebhookID),
		Endpoint:     hook.Endpoint,
		EndpointHost: hook.EndpointHost,
		Tools:        []string{"webhooks.trigger"},
	})
	if err != nil || entrySize > MaxWebhookEndpointEntryBytes {
		return OutboundWebhook{}, ErrWebhookEndpointTooLarge
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return OutboundWebhook{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var activeCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM outbound_webhooks WHERE status = 'active'`).Scan(&activeCount); err != nil {
		return OutboundWebhook{}, err
	}
	if activeCount >= MaxWebhookEndpoints {
		return OutboundWebhook{}, ErrWebhookCapReached
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO outbound_webhooks (
			id, name, display_name, endpoint, endpoint_host, auth_mode,
			credential_ciphertext, credential_hint, status, granted_scopes_json,
			consent_granted_at, revoked_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, ?, ?)
	`,
		hook.WebhookID, hook.Name, hook.DisplayName, hook.Endpoint, hook.EndpointHost,
		hook.AuthMode, validated.CredentialCiphertext, hook.CredentialHint,
		hook.Status, string(scopesJSON), createdAt, createdAt, createdAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return OutboundWebhook{}, ErrWebhookNameTaken
		}
		return OutboundWebhook{}, err
	}
	if err := tx.Commit(); err != nil {
		return OutboundWebhook{}, err
	}
	return hook, nil
}

func (r *Repository) ListOutboundWebhooks(ctx context.Context) ([]OutboundWebhook, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, display_name, endpoint, endpoint_host, auth_mode,
		       credential_hint, substr(credential_ciphertext, 1, ?), status,
		       granted_scopes_json, consent_granted_at, COALESCE(revoked_at, ''),
		       created_at, updated_at
		FROM outbound_webhooks
		ORDER BY CASE status WHEN 'active' THEN 0 ELSE 1 END, name COLLATE NOCASE, id
	`, credentialHeaderBytes)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var hooks []OutboundWebhook
	for rows.Next() {
		hook, err := scanOutboundWebhook(rows)
		if err != nil {
			return nil, err
		}
		hooks = append(hooks, hook)
	}
	return hooks, rows.Err()
}

func (r *Repository) GetOutboundWebhook(ctx context.Context, webhookID string) (OutboundWebhook, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, name, display_name, endpoint, endpoint_host, auth_mode,
		       credential_hint, substr(credential_ciphertext, 1, ?), status,
		       granted_scopes_json, consent_granted_at, COALESCE(revoked_at, ''),
		       created_at, updated_at
		FROM outbound_webhooks
		WHERE id = ?
	`, credentialHeaderBytes, webhookID)
	hook, err := scanOutboundWebhook(row)
	if errors.Is(err, sql.ErrNoRows) {
		return OutboundWebhook{}, ErrWebhookNotFound
	}
	return hook, err
}

func (r *Repository) GetSealedWebhookByName(ctx context.Context, name string) (SealedWebhookCredential, error) {
	normalized := strings.ToLower(strings.TrimSpace(name))
	if normalized == "" {
		return SealedWebhookCredential{}, ErrWebhookNotFound
	}
	var result SealedWebhookCredential
	var ciphertext []byte
	err := r.db.QueryRowContext(ctx, `
		SELECT id, name, display_name, endpoint, endpoint_host, auth_mode, status, credential_ciphertext
		FROM outbound_webhooks
		WHERE name = ?
	`, normalized).Scan(
		&result.WebhookID, &result.Name, &result.DisplayName,
		&result.Endpoint, &result.EndpointHost, &result.AuthMode,
		&result.Status, &ciphertext,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return SealedWebhookCredential{}, ErrWebhookNotFound
	}
	if err != nil {
		return SealedWebhookCredential{}, err
	}
	if result.Status != WebhookStatusActive || len(ciphertext) == 0 {
		return SealedWebhookCredential{}, ErrWebhookNotUsable
	}
	result.Ciphertext = append([]byte(nil), ciphertext...)
	return result, nil
}

func (r *Repository) RevokeOutboundWebhook(ctx context.Context, webhookID string) (OutboundWebhook, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return OutboundWebhook{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var status string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM outbound_webhooks WHERE id = ?`, webhookID).Scan(&status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return OutboundWebhook{}, ErrWebhookNotFound
		}
		return OutboundWebhook{}, err
	}
	if status == WebhookStatusRevoked {
		return OutboundWebhook{}, ErrWebhookAlreadyRevoked
	}
	revokedAt := now()
	if _, err := tx.ExecContext(ctx, `
		UPDATE outbound_webhooks
		SET status = 'revoked', credential_ciphertext = NULL, credential_hint = '',
		    revoked_at = ?, updated_at = ?
		WHERE id = ?
	`, revokedAt, revokedAt, webhookID); err != nil {
		return OutboundWebhook{}, err
	}
	if err := tx.Commit(); err != nil {
		return OutboundWebhook{}, err
	}
	return r.GetOutboundWebhook(ctx, webhookID)
}

func (r *Repository) DeleteOutboundWebhook(ctx context.Context, webhookID string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM outbound_webhooks WHERE id = ?`, webhookID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrWebhookNotFound
	}
	return nil
}

func scanOutboundWebhook(scanner interface{ Scan(...any) error }) (OutboundWebhook, error) {
	var hook OutboundWebhook
	var scopesJSON string
	var header []byte
	if err := scanner.Scan(
		&hook.WebhookID, &hook.Name, &hook.DisplayName, &hook.Endpoint, &hook.EndpointHost,
		&hook.AuthMode, &hook.CredentialHint, &header, &hook.Status,
		&scopesJSON, &hook.ConsentGrantedAt, &hook.RevokedAt,
		&hook.CreatedAt, &hook.UpdatedAt,
	); err != nil {
		return OutboundWebhook{}, err
	}
	if len(header) > 0 {
		hook.CredentialHeader = append([]byte(nil), header...)
	}
	if err := json.Unmarshal([]byte(scopesJSON), &hook.GrantedScopes); err != nil {
		return OutboundWebhook{}, err
	}
	return hook, nil
}
