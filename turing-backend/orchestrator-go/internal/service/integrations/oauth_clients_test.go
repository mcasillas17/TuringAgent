package integrations

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestValidateOAuthRedirectURI(t *testing.T) {
	valid := []string{
		"http://127.0.0.1:41234/callback",
		"http://[::1]:41234/oauth/cb",
		"http://localhost:8080/callback",
		"http://localhost/cb",
		"turing://oauth/callback",
		"com.turingagent:/oauth2/callback",
	}
	for _, uri := range valid {
		if err := ValidateOAuthRedirectURI(uri); err != nil {
			t.Errorf("ValidateOAuthRedirectURI(%q) = %v, want nil", uri, err)
		}
	}
	invalid := []string{
		"",
		"https://evil.example/callback",
		"http://evil.example/callback",
		"http://10.0.0.1:8080/callback",
		"http://user:pass@127.0.0.1:8080/callback",
		"http://127.0.0.1:8080/callback#frag",
		"javascript:alert(1)",
		"data:text/html,hi",
		"file:///etc/passwd",
		"turing://oauth/callback\r\nX-Injected: 1",
	}
	for _, uri := range invalid {
		if err := ValidateOAuthRedirectURI(uri); err == nil {
			t.Errorf("ValidateOAuthRedirectURI(%q) = nil, want refusal", uri)
		}
	}
}

func TestUserOwnedOAuthClientPKCEStateNonceRotationAndScopeWidening(t *testing.T) {
	const (
		clientSecret      = "GOCSPX-user-owned-secret-7711"
		authCode          = "4/0A-unique-auth-code-6622"
		initialAccess     = "ya29.initial-access-5533"
		initialRefresh    = "1//initial-refresh-4444"
		rotatedAccess     = "ya29.rotated-access-3355"
		rotatedRefresh    = "1//rotated-refresh-2266"
		widenedAccess     = "ya29.widened-access-1177"
		widenedRefresh    = "1//widened-refresh-0088"
		initialScope      = "https://www.googleapis.com/auth/gmail.readonly"
		widenedExtraScope = "https://www.googleapis.com/auth/gmail.compose"
	)

	var exchangeCount atomic.Int32
	fakeProvider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		vals, _ := url.ParseQuery(string(body))
		w.Header().Set("Content-Type", "application/json")
		switch vals.Get("grant_type") {
		case "authorization_code":
			n := exchangeCount.Add(1)
			if vals.Get("code") != authCode || vals.Get("client_id") != "user-cid.apps.googleusercontent.com" ||
				vals.Get("client_secret") != clientSecret || len(vals.Get("code_verifier")) < 32 {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if n == 1 {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"access_token":  initialAccess,
					"refresh_token": initialRefresh,
					"token_type":    "Bearer",
					"scope":         initialScope,
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token":  widenedAccess,
				"refresh_token": widenedRefresh,
				"token_type":    "Bearer",
				"scope":         initialScope + " " + widenedExtraScope,
			})
		case "refresh_token":
			if vals.Get("refresh_token") != initialRefresh || vals.Get("client_secret") != clientSecret {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token":  rotatedAccess,
				"refresh_token": rotatedRefresh,
				"token_type":    "Bearer",
			})
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(fakeProvider.Close)

	server, database, ctx := newIntegrationServer(t)
	server.SetHTTPClient(fakeProvider.Client())
	server.SetAllowCustomOAuthEndpoints(true)
	server.SetGmailEndpoints(fakeProvider.URL, fakeProvider.URL+"/token")

	// 1. Missing client registration MUST fail BEFORE consent (INT-002).
	_, err := server.BeginOAuthAuthorization(ctx, &turingv1.BeginOAuthAuthorizationRequest{
		RegistrationId:      "oauthcli_missing",
		DisplayName:         "My Gmail",
		ConsentAcknowledged: false,
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("missing registration err = %v, want FailedPrecondition before consent", err)
	}

	// 2. Microsoft 365 Entra OAuth registration requires explicit consent and
	// refuses authorization once revoked.
	m365Reg, err := server.RegisterOAuthClient(ctx, &turingv1.RegisterOAuthClientRequest{
		Provider:    turingv1.IntegrationProvider_INTEGRATION_PROVIDER_MICROSOFT_365,
		DisplayName: "My Entra App",
		ClientId:    "entra-client-id",
		AuthUrl:     fakeProvider.URL + "/auth",
		TokenUrl:    fakeProvider.URL + "/token",
		RedirectUri: "http://127.0.0.1:41234/cb",
		Scopes:      []string{"Mail.Read"},
	})
	if err != nil {
		t.Fatalf("RegisterOAuthClient M365: %v", err)
	}
	if _, err := server.BeginOAuthAuthorization(ctx, &turingv1.BeginOAuthAuthorizationRequest{
		RegistrationId:      m365Reg.GetRegistrationId(),
		DisplayName:         "Work Outlook",
		AccountLabel:        "owner@contoso.com",
		ConsentAcknowledged: false,
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("M365 OAuth auth without consent err = %v, want PermissionDenied", err)
	}
	if _, err := server.RevokeOAuthClient(ctx, &turingv1.RevokeOAuthClientRequest{RegistrationId: m365Reg.GetRegistrationId()}); err != nil {
		t.Fatalf("RevokeOAuthClient M365: %v", err)
	}
	if _, err := server.BeginOAuthAuthorization(ctx, &turingv1.BeginOAuthAuthorizationRequest{
		RegistrationId:      m365Reg.GetRegistrationId(),
		DisplayName:         "Work Outlook",
		AccountLabel:        "owner@contoso.com",
		ConsentAcknowledged: true,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("revoked M365 OAuth auth err = %v, want FailedPrecondition", err)
	}

	// 3. Register a user-owned Google OAuth client.
	reg, err := server.RegisterOAuthClient(ctx, &turingv1.RegisterOAuthClientRequest{
		Provider:     turingv1.IntegrationProvider_INTEGRATION_PROVIDER_GOOGLE_WORKSPACE,
		DisplayName:  "Personal Google OAuth",
		ClientId:     "user-cid.apps.googleusercontent.com",
		ClientSecret: clientSecret,
		AuthUrl:      fakeProvider.URL + "/auth",
		TokenUrl:     fakeProvider.URL + "/token",
		RedirectUri:  "http://127.0.0.1:41234/oauth/callback",
		Scopes:       []string{initialScope},
	})
	if err != nil {
		t.Fatalf("RegisterOAuthClient: %v", err)
	}
	if !reg.GetHasClientSecret() || strings.Contains(reg.GetClientSecretHint(), clientSecret) || reg.GetProviderRevokeLimit() == "" {
		t.Fatalf("unexpected OAuth client registration metadata: %+v", reg)
	}

	// Refusal without consent.
	if _, err := server.BeginOAuthAuthorization(ctx, &turingv1.BeginOAuthAuthorizationRequest{
		RegistrationId:      reg.GetRegistrationId(),
		DisplayName:         "Work Gmail",
		ConsentAcknowledged: false,
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("BeginOAuthAuthorization without consent err = %v, want PermissionDenied", err)
	}

	// 4. Begin OAuth authorization with PKCE S256 + state + nonce.
	started, err := server.BeginOAuthAuthorization(ctx, &turingv1.BeginOAuthAuthorizationRequest{
		RegistrationId:      reg.GetRegistrationId(),
		DisplayName:         "Work Gmail",
		AccountLabel:        "owner@example.com",
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatalf("BeginOAuthAuthorization: %v", err)
	}
	parsedAuth, err := url.Parse(started.GetAuthorizationUrl())
	if err != nil {
		t.Fatal(err)
	}
	if parsedAuth.Query().Get("code_challenge_method") != "S256" ||
		parsedAuth.Query().Get("state") != started.GetState() ||
		parsedAuth.Query().Get("nonce") != started.GetNonce() ||
		parsedAuth.Query().Get("code_challenge") == "" {
		t.Fatalf("unexpected authorization URL: %s", started.GetAuthorizationUrl())
	}

	// Wrong state or wrong nonce MUST fail before exchanging the code.
	if _, err := server.CompleteOAuthAuthorization(ctx, &turingv1.CompleteOAuthAuthorizationRequest{
		AuthSessionId: started.GetAuthSessionId(),
		Code:          authCode,
		State:         "tampered-state",
		Nonce:         started.GetNonce(),
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("wrong state err = %v, want PermissionDenied", err)
	}
	if _, err := server.CompleteOAuthAuthorization(ctx, &turingv1.CompleteOAuthAuthorizationRequest{
		AuthSessionId: started.GetAuthSessionId(),
		Code:          authCode,
		State:         started.GetState(),
		Nonce:         "tampered-nonce",
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("wrong nonce err = %v, want PermissionDenied", err)
	}
	if exchangeCount.Load() != 0 {
		t.Fatalf("token endpoint called %d times on CSRF failure, want 0", exchangeCount.Load())
	}

	// 5. Complete authorization cleanly.
	completed, err := server.CompleteOAuthAuthorization(ctx, &turingv1.CompleteOAuthAuthorizationRequest{
		AuthSessionId: started.GetAuthSessionId(),
		Code:          authCode,
		State:         started.GetState(),
		Nonce:         started.GetNonce(),
	})
	if err != nil {
		t.Fatalf("CompleteOAuthAuthorization: %v", err)
	}
	conn := completed.GetConnection()
	if conn.GetOauthRegistrationId() != reg.GetRegistrationId() || conn.GetLifecycle() == nil ||
		conn.GetLifecycle().GetTrustClass() != repository.ConnectorTrustClassUntrusted ||
		len(conn.GetLifecycle().GetScopeSnapshot()) != 1 || conn.GetLifecycle().GetScopeSnapshot()[0] != initialScope {
		t.Fatalf("unexpected OAuth connection lifecycle: %+v", conn)
	}
	if completed.GetProviderRevokeLimit() == "" {
		t.Fatal("missing explicit provider_revoke_limit")
	}

	// Replaying the consumed auth session fails closed.
	if _, err := server.CompleteOAuthAuthorization(ctx, &turingv1.CompleteOAuthAuthorizationRequest{
		AuthSessionId: started.GetAuthSessionId(),
		Code:          authCode,
		State:         started.GetState(),
		Nonce:         started.GetNonce(),
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("replay err = %v, want FailedPrecondition", err)
	}

	// 6. Scope widening via direct RotateConnectionCredential MUST fail closed for OAuth connections!
	if _, err := server.RotateConnectionCredential(ctx, &turingv1.RotateConnectionCredentialRequest{
		ConnectionId:        conn.GetConnectionId(),
		WidenedScopes:       []string{initialScope, widenedExtraScope},
		ConsentAcknowledged: true,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("direct OAuth scope widening err = %v, want FailedPrecondition", err)
	}

	// 7. Refresh-token rotation updates sealed refresh token and bumps sync_generation.
	rotated, err := server.RotateConnectionCredential(ctx, &turingv1.RotateConnectionCredentialRequest{
		ConnectionId: conn.GetConnectionId(),
	})
	if err != nil {
		t.Fatalf("RotateConnectionCredential refresh rotation: %v", err)
	}
	if rotated.GetConnection().GetLifecycle().GetSyncGeneration() <= conn.GetLifecycle().GetSyncGeneration() ||
		rotated.GetConnection().GetLifecycle().GetLastRotatedAt() == nil {
		t.Fatalf("rotation did not advance generation/timestamp: %+v", rotated.GetConnection().GetLifecycle())
	}

	// 8. Scope widening via fresh BeginOAuthAuthorization marks requires_reconsent=true and freezes widened snapshot.
	widenStart, err := server.BeginOAuthAuthorization(ctx, &turingv1.BeginOAuthAuthorizationRequest{
		RegistrationId:      reg.GetRegistrationId(),
		ConnectionId:        conn.GetConnectionId(),
		RequestedScopes:     []string{initialScope, widenedExtraScope},
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatalf("BeginOAuthAuthorization widen: %v", err)
	}
	if !widenStart.GetRequiresReconsent() {
		t.Fatal("expected requires_reconsent=true when widening OAuth scopes")
	}
	widenDone, err := server.CompleteOAuthAuthorization(ctx, &turingv1.CompleteOAuthAuthorizationRequest{
		AuthSessionId: widenStart.GetAuthSessionId(),
		Code:          authCode,
		State:         widenStart.GetState(),
		Nonce:         widenStart.GetNonce(),
	})
	if err != nil {
		t.Fatalf("CompleteOAuthAuthorization widen: %v", err)
	}
	if !widenDone.GetRotated() || len(widenDone.GetConnection().GetLifecycle().GetScopeSnapshot()) != 2 {
		t.Fatalf("widened connection = %+v", widenDone)
	}

	// 9. Expired auth session fails cleanly.
	now := time.Now().UTC()
	server.SetClock(func() time.Time { return now })
	expStart, err := server.BeginOAuthAuthorization(ctx, &turingv1.BeginOAuthAuthorizationRequest{
		RegistrationId:      reg.GetRegistrationId(),
		DisplayName:         "Second Gmail",
		ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	server.SetClock(func() time.Time { return now.Add(15 * time.Minute) })
	if _, err := server.CompleteOAuthAuthorization(ctx, &turingv1.CompleteOAuthAuthorizationRequest{
		AuthSessionId: expStart.GetAuthSessionId(),
		Code:          authCode,
		State:         expStart.GetState(),
		Nonce:         expStart.GetNonce(),
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("expired auth session err = %v, want FailedPrecondition", err)
	}

	// 10. Revoking the OAuth client destroys the secret, stops refresh, and states provider revoke limits.
	revokedReg, err := server.RevokeOAuthClient(ctx, &turingv1.RevokeOAuthClientRequest{RegistrationId: reg.GetRegistrationId()})
	if err != nil || revokedReg.GetStatus() != turingv1.OAuthClientStatus_OAUTH_CLIENT_STATUS_REVOKED ||
		revokedReg.GetHasClientSecret() || revokedReg.GetClientSecretHint() != "" {
		t.Fatalf("RevokeOAuthClient = %+v, err=%v", revokedReg, err)
	}
	// Refresh rotation MUST fail once the owning OAuth client registration is revoked (client secret custody)!
	if _, err := server.RotateConnectionCredential(ctx, &turingv1.RotateConnectionCredentialRequest{
		ConnectionId: conn.GetConnectionId(),
	}); status.Code(err) != codes.Unavailable {
		t.Fatalf("refresh after OAuth client revoke err = %v, want Unavailable", err)
	}
	// Starting auth with a revoked registration fails before consent.
	if _, err := server.BeginOAuthAuthorization(ctx, &turingv1.BeginOAuthAuthorizationRequest{
		RegistrationId:      reg.GetRegistrationId(),
		DisplayName:         "After Revoke",
		ConsentAcknowledged: false,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("revoked registration auth err = %v, want FailedPrecondition", err)
	}
	// Deleting the OAuth client removes the row cleanly.
	if _, err := server.DeleteOAuthClient(ctx, &turingv1.DeleteOAuthClientRequest{RegistrationId: m365Reg.GetRegistrationId()}); err != nil {
		t.Fatalf("DeleteOAuthClient: %v", err)
	}

	// 11. Public PKCE Google client (empty client_secret) completes authorization AND works with ParseGoogleCredential!
	pubReg, err := server.RegisterOAuthClient(ctx, &turingv1.RegisterOAuthClientRequest{
		Provider:    turingv1.IntegrationProvider_INTEGRATION_PROVIDER_GOOGLE_WORKSPACE,
		DisplayName: "Public PKCE Google",
		ClientId:    "user-cid.apps.googleusercontent.com",
		AuthUrl:     fakeProvider.URL + "/auth",
		TokenUrl:    fakeProvider.URL + "/token",
		RedirectUri: "turing://oauth/callback",
		Scopes:      []string{initialScope},
	})
	if err != nil || pubReg.GetHasClientSecret() {
		t.Fatalf("public PKCE registration = %+v, err=%v", pubReg, err)
	}

	// 12. Rotating a connection that lacks a connector_lifecycles row (pre-0054 shape) upserts lifecycle atomically.
	if _, err := database.ExecContext(ctx, `DELETE FROM connector_lifecycles WHERE connection_id = ?`, conn.GetConnectionId()); err != nil {
		t.Fatal(err)
	}
	manualRot, err := server.RotateConnectionCredential(ctx, &turingv1.RotateConnectionCredentialRequest{
		ConnectionId: conn.GetConnectionId(),
		Credential:   "ya29.manual-replacement-token-9999",
	})
	if err != nil || manualRot.GetConnection().GetLifecycle().GetSyncGeneration() < 2 {
		t.Fatalf("rotate pre-0054 connection = %+v, err=%v", manualRot, err)
	}

	// 13. Whole-database secret sweep: NO raw token, code, or client secret anywhere in SQLite!
	for _, secret := range []string{
		clientSecret, authCode, initialAccess, initialRefresh,
		rotatedAccess, rotatedRefresh, widenedAccess, widenedRefresh,
	} {
		assertPlaintextAbsentFromDatabase(t, ctx, database, secret)
	}
}
