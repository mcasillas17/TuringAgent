package repository

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

const (
	OAuthClientStatusActive  = "active"
	OAuthClientStatusRevoked = "revoked"

	OAuthAuthSessionPending   = "pending"
	OAuthAuthSessionCompleted = "completed"
	OAuthAuthSessionExpired   = "expired"
	OAuthAuthSessionCancelled = "cancelled"

	maxOAuthDisplayNameRunes = 120
	maxOAuthClientIDBytes    = 512
	maxOAuthURLBytes         = 1024
	maxOAuthScopes           = 32
	maxOAuthScopeBytes       = 256
)

var (
	ErrOAuthClientNotFound       = errors.New("OAuth client registration not found")
	ErrOAuthClientAlreadyRevoked = errors.New("OAuth client registration is already revoked")
	ErrOAuthClientNameTaken      = errors.New("an OAuth client registration with that name already exists")
	ErrOAuthClientInvalid        = errors.New("OAuth client registration is invalid")
	ErrOAuthAuthSessionNotFound  = errors.New("OAuth authorization session not found")
	ErrOAuthAuthSessionExpired   = errors.New("OAuth authorization session has expired")
	ErrOAuthAuthSessionConsumed  = errors.New("OAuth authorization session was already used")
	ErrOAuthAuthStateMismatch    = errors.New("OAuth state or nonce mismatch")
)

// OAuthClientRegistration is the metadata-only read model for a user-owned
// OAuth 2.0/2.1 client registration (INT-002). The sealed client secret is
// never included; only its 5-byte key-fingerprint header is read to report
// credential_unreadable without decrypting.
type OAuthClientRegistration struct {
	RegistrationID      string
	Provider            string
	DisplayName         string
	ClientID            string
	HasClientSecret     bool
	ClientSecretHint    string
	ClientSecretHeader  []byte
	AuthURL             string
	TokenURL            string
	RevokeURL           string
	RedirectURI         string
	Scopes              []string
	Status              string
	ProviderRevokeLimit string
	RevokedAt           string
	CreatedAt           string
	UpdatedAt           string
}

type NewOAuthClientRegistration struct {
	RegistrationID         string
	Provider               string
	DisplayName            string
	ClientID               string
	ClientSecretCiphertext []byte
	ClientSecretHint       string
	AuthURL                string
	TokenURL               string
	RevokeURL              string
	RedirectURI            string
	Scopes                 []string
	ProviderRevokeLimit    string
}

type SealedOAuthClientSecret struct {
	RegistrationID string
	Provider       string
	ClientID       string
	AuthURL        string
	TokenURL       string
	RevokeURL      string
	RedirectURI    string
	Status         string
	Ciphertext     []byte
}

type OAuthAuthSession struct {
	SessionID              string
	RegistrationID         string
	Provider               string
	ConnectionID           string
	StateHash              string
	NonceHash              string
	PKCEVerifierCiphertext []byte
	RedirectURI            string
	RequestedScopes        []string
	DisplayName            string
	AccountLabel           string
	Endpoint               string
	ConsentAcknowledged    bool
	Status                 string
	ExpiresAt              string
	CompletedAt            string
	CreatedAt              string
}

func normalizeOAuthScopes(scopes []string) ([]string, error) {
	if len(scopes) == 0 || len(scopes) > maxOAuthScopes {
		return nil, ErrOAuthClientInvalid
	}
	clean := make([]string, 0, len(scopes))
	for _, raw := range scopes {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || len(trimmed) > maxOAuthScopeBytes || strings.ContainsAny(trimmed, " \t\r\n") {
			return nil, ErrOAuthClientInvalid
		}
		clean = append(clean, trimmed)
	}
	slices.Sort(clean)
	return slices.Compact(clean), nil
}

func (r *Repository) CreateOAuthClientRegistration(ctx context.Context, input NewOAuthClientRegistration) (OAuthClientRegistration, error) {
	input.RegistrationID = strings.TrimSpace(input.RegistrationID)
	input.Provider = strings.TrimSpace(input.Provider)
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	input.ClientID = strings.TrimSpace(input.ClientID)
	input.AuthURL = strings.TrimSpace(input.AuthURL)
	input.TokenURL = strings.TrimSpace(input.TokenURL)
	input.RevokeURL = strings.TrimSpace(input.RevokeURL)
	input.RedirectURI = strings.TrimSpace(input.RedirectURI)
	input.ProviderRevokeLimit = strings.TrimSpace(input.ProviderRevokeLimit)

	if input.RegistrationID == "" || input.Provider == "" || input.DisplayName == "" ||
		len([]rune(input.DisplayName)) > maxOAuthDisplayNameRunes ||
		input.ClientID == "" || len(input.ClientID) > maxOAuthClientIDBytes ||
		input.AuthURL == "" || len(input.AuthURL) > maxOAuthURLBytes ||
		input.TokenURL == "" || len(input.TokenURL) > maxOAuthURLBytes ||
		len(input.RevokeURL) > maxOAuthURLBytes ||
		input.RedirectURI == "" || len(input.RedirectURI) > maxOAuthURLBytes {
		return OAuthClientRegistration{}, ErrOAuthClientInvalid
	}
	scopes, err := normalizeOAuthScopes(input.Scopes)
	if err != nil {
		return OAuthClientRegistration{}, err
	}
	scopesJSON, err := json.Marshal(scopes)
	if err != nil {
		return OAuthClientRegistration{}, err
	}
	createdAt := now()
	var secretArg any
	if len(input.ClientSecretCiphertext) > 0 {
		secretArg = input.ClientSecretCiphertext
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO oauth_client_registrations (
			id, provider, display_name, client_id,
			client_secret_ciphertext, client_secret_hint,
			auth_url, token_url, revoke_url, redirect_uri,
			scopes_json, status, provider_revoke_limit,
			revoked_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, ?, ?)
	`,
		input.RegistrationID, input.Provider, input.DisplayName, input.ClientID,
		secretArg, input.ClientSecretHint,
		input.AuthURL, input.TokenURL, input.RevokeURL, input.RedirectURI,
		string(scopesJSON), OAuthClientStatusActive, input.ProviderRevokeLimit,
		createdAt, createdAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return OAuthClientRegistration{}, ErrOAuthClientNameTaken
		}
		return OAuthClientRegistration{}, err
	}
	return OAuthClientRegistration{
		RegistrationID:      input.RegistrationID,
		Provider:            input.Provider,
		DisplayName:         input.DisplayName,
		ClientID:            input.ClientID,
		HasClientSecret:     len(input.ClientSecretCiphertext) > 0,
		ClientSecretHint:    input.ClientSecretHint,
		ClientSecretHeader:  credentialHeader(input.ClientSecretCiphertext),
		AuthURL:             input.AuthURL,
		TokenURL:            input.TokenURL,
		RevokeURL:           input.RevokeURL,
		RedirectURI:         input.RedirectURI,
		Scopes:              scopes,
		Status:              OAuthClientStatusActive,
		ProviderRevokeLimit: input.ProviderRevokeLimit,
		CreatedAt:           createdAt,
		UpdatedAt:           createdAt,
	}, nil
}

func (r *Repository) ListOAuthClientRegistrations(ctx context.Context) ([]OAuthClientRegistration, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, provider, display_name, client_id,
		       CASE WHEN client_secret_ciphertext IS NOT NULL THEN 1 ELSE 0 END,
		       client_secret_hint, substr(client_secret_ciphertext, 1, ?),
		       auth_url, token_url, revoke_url, redirect_uri,
		       scopes_json, status, provider_revoke_limit,
		       revoked_at, created_at, updated_at
		FROM oauth_client_registrations
		ORDER BY CASE status WHEN 'active' THEN 0 ELSE 1 END,
		         display_name COLLATE NOCASE, id
	`, credentialHeaderBytes)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []OAuthClientRegistration
	for rows.Next() {
		reg, err := scanOAuthClientRegistration(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, reg)
	}
	return out, rows.Err()
}

func (r *Repository) GetOAuthClientRegistration(ctx context.Context, registrationID string) (OAuthClientRegistration, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, provider, display_name, client_id,
		       CASE WHEN client_secret_ciphertext IS NOT NULL THEN 1 ELSE 0 END,
		       client_secret_hint, substr(client_secret_ciphertext, 1, ?),
		       auth_url, token_url, revoke_url, redirect_uri,
		       scopes_json, status, provider_revoke_limit,
		       revoked_at, created_at, updated_at
		FROM oauth_client_registrations
		WHERE id = ?
	`, credentialHeaderBytes, strings.TrimSpace(registrationID))
	reg, err := scanOAuthClientRegistration(row)
	if errors.Is(err, sql.ErrNoRows) {
		return OAuthClientRegistration{}, ErrOAuthClientNotFound
	}
	return reg, err
}

func (r *Repository) GetSealedOAuthClientSecret(ctx context.Context, registrationID string) (SealedOAuthClientSecret, error) {
	var out SealedOAuthClientSecret
	var ciphertext []byte
	err := r.db.QueryRowContext(ctx, `
		SELECT id, provider, client_id, auth_url, token_url, revoke_url, redirect_uri,
		       status, client_secret_ciphertext
		FROM oauth_client_registrations
		WHERE id = ?
	`, strings.TrimSpace(registrationID)).Scan(
		&out.RegistrationID, &out.Provider, &out.ClientID,
		&out.AuthURL, &out.TokenURL, &out.RevokeURL, &out.RedirectURI,
		&out.Status, &ciphertext,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return SealedOAuthClientSecret{}, ErrOAuthClientNotFound
	}
	if err != nil {
		return SealedOAuthClientSecret{}, err
	}
	if out.Status != OAuthClientStatusActive {
		return SealedOAuthClientSecret{}, ErrOAuthClientAlreadyRevoked
	}
	if len(ciphertext) > 0 {
		out.Ciphertext = append([]byte(nil), ciphertext...)
	}
	return out, nil
}

func (r *Repository) RevokeOAuthClientRegistration(ctx context.Context, registrationID string) (OAuthClientRegistration, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return OAuthClientRegistration{}, err
	}
	defer func() { _ = tx.Rollback() }()

	revokedAt := now()
	res, err := tx.ExecContext(ctx, `
		UPDATE oauth_client_registrations
		SET client_secret_ciphertext = NULL, client_secret_hint = '',
		    status = ?, revoked_at = ?, updated_at = ?
		WHERE id = ? AND status <> ?
	`, OAuthClientStatusRevoked, revokedAt, revokedAt, strings.TrimSpace(registrationID), OAuthClientStatusRevoked)
	if err != nil {
		return OAuthClientRegistration{}, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return OAuthClientRegistration{}, err
	}
	// Cancel any pending authorization sessions for this client registration.
	if _, err := tx.ExecContext(ctx, `
		UPDATE oauth_auth_sessions
		SET status = ?, completed_at = ?
		WHERE registration_id = ? AND status = ?
	`, OAuthAuthSessionCancelled, revokedAt, strings.TrimSpace(registrationID), OAuthAuthSessionPending); err != nil {
		return OAuthClientRegistration{}, err
	}
	row := tx.QueryRowContext(ctx, `
		SELECT id, provider, display_name, client_id,
		       CASE WHEN client_secret_ciphertext IS NOT NULL THEN 1 ELSE 0 END,
		       client_secret_hint, substr(client_secret_ciphertext, 1, ?),
		       auth_url, token_url, revoke_url, redirect_uri,
		       scopes_json, status, provider_revoke_limit,
		       revoked_at, created_at, updated_at
		FROM oauth_client_registrations
		WHERE id = ?
	`, credentialHeaderBytes, strings.TrimSpace(registrationID))
	reg, err := scanOAuthClientRegistration(row)
	if errors.Is(err, sql.ErrNoRows) {
		return OAuthClientRegistration{}, ErrOAuthClientNotFound
	}
	if err != nil {
		return OAuthClientRegistration{}, err
	}
	if affected == 0 {
		return OAuthClientRegistration{}, ErrOAuthClientAlreadyRevoked
	}
	if err := tx.Commit(); err != nil {
		return OAuthClientRegistration{}, err
	}
	return reg, nil
}

func (r *Repository) DeleteOAuthClientRegistration(ctx context.Context, registrationID string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM oauth_client_registrations WHERE id = ?`, strings.TrimSpace(registrationID))
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrOAuthClientNotFound
	}
	return nil
}

func (r *Repository) CreateOAuthAuthSession(ctx context.Context, sess OAuthAuthSession) error {
	scopes, err := normalizeOAuthScopes(sess.RequestedScopes)
	if err != nil {
		return err
	}
	scopesJSON, err := json.Marshal(scopes)
	if err != nil {
		return err
	}
	createdAt := now()
	var connID any
	if strings.TrimSpace(sess.ConnectionID) != "" {
		connID = strings.TrimSpace(sess.ConnectionID)
	}
	consentInt := 0
	if sess.ConsentAcknowledged {
		consentInt = 1
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO oauth_auth_sessions (
			id, registration_id, provider, connection_id,
			state_hash, nonce_hash, pkce_verifier_ciphertext,
			redirect_uri, requested_scopes_json,
			display_name, account_label, endpoint,
			consent_acknowledged, status, expires_at, completed_at, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, ?)
	`,
		sess.SessionID, sess.RegistrationID, sess.Provider, connID,
		sess.StateHash, sess.NonceHash, sess.PKCEVerifierCiphertext,
		sess.RedirectURI, string(scopesJSON),
		sess.DisplayName, sess.AccountLabel, sess.Endpoint,
		consentInt, OAuthAuthSessionPending, sess.ExpiresAt, createdAt,
	)
	return err
}

// ConsumeOAuthAuthSession verifies CSRF state + nonce hashes in constant time,
// checks expiry, and atomically marks the session completed so authorization
// codes and callbacks cannot be replayed.
func (r *Repository) ConsumeOAuthAuthSession(
	ctx context.Context,
	sessionID string,
	stateHash string,
	nonceHash string,
	nowTime time.Time,
) (OAuthAuthSession, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return OAuthAuthSession{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var sess OAuthAuthSession
	var connID sql.NullString
	var completedAt sql.NullString
	var scopesJSON string
	var consentInt int
	err = tx.QueryRowContext(ctx, `
		SELECT id, registration_id, provider, connection_id,
		       state_hash, nonce_hash, pkce_verifier_ciphertext,
		       redirect_uri, requested_scopes_json,
		       display_name, account_label, endpoint,
		       consent_acknowledged, status, expires_at, completed_at, created_at
		FROM oauth_auth_sessions
		WHERE id = ?
	`, strings.TrimSpace(sessionID)).Scan(
		&sess.SessionID, &sess.RegistrationID, &sess.Provider, &connID,
		&sess.StateHash, &sess.NonceHash, &sess.PKCEVerifierCiphertext,
		&sess.RedirectURI, &scopesJSON,
		&sess.DisplayName, &sess.AccountLabel, &sess.Endpoint,
		&consentInt, &sess.Status, &sess.ExpiresAt, &completedAt, &sess.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return OAuthAuthSession{}, ErrOAuthAuthSessionNotFound
	}
	if err != nil {
		return OAuthAuthSession{}, err
	}
	sess.ConnectionID = connID.String
	sess.CompletedAt = completedAt.String
	sess.ConsentAcknowledged = consentInt == 1
	if err := json.Unmarshal([]byte(scopesJSON), &sess.RequestedScopes); err != nil {
		return OAuthAuthSession{}, err
	}
	if sess.Status != OAuthAuthSessionPending {
		return OAuthAuthSession{}, ErrOAuthAuthSessionConsumed
	}
	exp, err := time.Parse(time.RFC3339Nano, sess.ExpiresAt)
	if err != nil || !nowTime.Before(exp) {
		ts := FormatTimestamp(nowTime)
		_, _ = tx.ExecContext(ctx, `UPDATE oauth_auth_sessions SET status = ?, completed_at = ? WHERE id = ? AND status = ?`,
			OAuthAuthSessionExpired, ts, sess.SessionID, OAuthAuthSessionPending)
		_ = tx.Commit()
		return OAuthAuthSession{}, ErrOAuthAuthSessionExpired
	}
	if subtle.ConstantTimeCompare([]byte(sess.StateHash), []byte(stateHash)) != 1 {
		return OAuthAuthSession{}, ErrOAuthAuthStateMismatch
	}
	if nonceHash != "" && subtle.ConstantTimeCompare([]byte(sess.NonceHash), []byte(nonceHash)) != 1 {
		return OAuthAuthSession{}, ErrOAuthAuthStateMismatch
	}
	completedTS := FormatTimestamp(nowTime)
	res, err := tx.ExecContext(ctx, `
		UPDATE oauth_auth_sessions
		SET status = ?, completed_at = ?
		WHERE id = ? AND status = ?
	`, OAuthAuthSessionCompleted, completedTS, sess.SessionID, OAuthAuthSessionPending)
	if err != nil {
		return OAuthAuthSession{}, err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return OAuthAuthSession{}, ErrOAuthAuthSessionConsumed
	}
	if err := tx.Commit(); err != nil {
		return OAuthAuthSession{}, err
	}
	sess.Status = OAuthAuthSessionCompleted
	sess.CompletedAt = completedTS
	return sess, nil
}

func scanOAuthClientRegistration(row connectionScanner) (OAuthClientRegistration, error) {
	var reg OAuthClientRegistration
	var hasSecret int
	var scopesJSON string
	var revokedAt sql.NullString
	if err := row.Scan(
		&reg.RegistrationID, &reg.Provider, &reg.DisplayName, &reg.ClientID,
		&hasSecret, &reg.ClientSecretHint, &reg.ClientSecretHeader,
		&reg.AuthURL, &reg.TokenURL, &reg.RevokeURL, &reg.RedirectURI,
		&scopesJSON, &reg.Status, &reg.ProviderRevokeLimit,
		&revokedAt, &reg.CreatedAt, &reg.UpdatedAt,
	); err != nil {
		return OAuthClientRegistration{}, err
	}
	reg.HasClientSecret = hasSecret == 1
	reg.RevokedAt = revokedAt.String
	if err := json.Unmarshal([]byte(scopesJSON), &reg.Scopes); err != nil {
		return OAuthClientRegistration{}, err
	}
	return reg, nil
}
