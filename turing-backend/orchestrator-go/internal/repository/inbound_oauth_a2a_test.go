package repository

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/runoutcome"
)

func TestEnqueueWithExternalMemoryDestinationEnforcesAgentShareableAndToolSkillCeilings(t *testing.T) {
	repo, ctx := newBridgeTestRepo(t)
	vaultDir := filepath.Join(t.TempDir(), "memory")
	if err := os.MkdirAll(filepath.Join(vaultDir, "inbox"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(vaultDir, "beliefs"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vaultDir, "persona.md"), []byte("Default remote_ok persona"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vaultDir, "profile.md"), []byte("---\nsensitivity: agent_shareable\n---\n\nShareable profile"), 0o600); err != nil {
		t.Fatal(err)
	}
	vault, err := memoryfiles.Open(vaultDir)
	if err != nil {
		t.Fatal(err)
	}
	repo.SetMemoryVault(vault)

	session, err := repo.CreateSession(ctx, "A2A Isolated")
	if err != nil {
		t.Fatal(err)
	}

	falseVal := false
	res, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID:            session.SessionID,
		Content:              "hello peer task",
		ContentType:          "text",
		AgentID:              "general_assistant",
		ModelProvider:        backendegress.LocalProvider,
		Model:                "qwen2.5:7b",
		SelectedTools:        []string{"files/files.read"},
		EnforceSelectedTools: true,
		EnforceAllowedSkills: true,
		AllowedSkillFolders:  nil,
		MemoryControl:        &MemoryControl{RecallEnabled: &falseVal},
		MemoryDestination: &RunMemoryDestination{
			DestinationKind: backendegress.DestinationA2A,
			Destination:     "a2ain_peer_1",
		},
	})
	if err != nil {
		t.Fatalf("EnqueueUserMessage: %v", err)
	}

	dest, err := repo.RunMemoryDestination(ctx, res.RunID)
	if err != nil {
		t.Fatalf("RunMemoryDestination: %v", err)
	}
	if dest.DestinationKind != backendegress.DestinationA2A || dest.Destination != "a2ain_peer_1" {
		t.Fatalf("RunMemoryDestination = %+v, want a2a/a2ain_peer_1", dest)
	}

	selection, err := repo.RunToolSelection(ctx, res.RunID)
	if err != nil {
		t.Fatalf("RunToolSelection: %v", err)
	}
	if !selection.Enforced || !selection.Allows("files/files.read") || selection.Allows("system/system.time") {
		t.Fatalf("unexpected tool selection = %+v", selection)
	}

	var payloadJSON string
	if err := repo.db.QueryRowContext(ctx, `SELECT payload_json FROM jobs WHERE id = ?`, res.JobID).Scan(&payloadJSON); err != nil {
		t.Fatal(err)
	}
	var payload queuedJobPayload
	if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
		t.Fatal(err)
	}
	if !payload.EnforceSelectedTools || !payload.SkipAutomaticRecall || payload.MinimumTeamProtocolVersion != 1 {
		t.Fatalf("payload contract flags = enforce:%v skipRecall:%v proto:%d", payload.EnforceSelectedTools, payload.SkipAutomaticRecall, payload.MinimumTeamProtocolVersion)
	}
	// persona.md defaults to remote_ok -> MUST be withheld for a2a destination!
	if payload.PinnedPersona == nil || !payload.PinnedPersona.Withheld || payload.PinnedPersona.Body != "" {
		t.Fatalf("expected remote_ok persona to be withheld for a2a, got %+v", payload.PinnedPersona)
	}
	// profile.md is agent_shareable -> allowed!
	if payload.PinnedProfile == nil || payload.PinnedProfile.Withheld || !strings.Contains(payload.PinnedProfile.Body, "Shareable profile") {
		t.Fatalf("expected agent_shareable profile to be included for a2a, got %+v", payload.PinnedProfile)
	}

	// Explicit override for persona.md to a2a/a2ain_peer_1 admits it and audits override_used.
	if _, err := repo.SetMemorySensitivityOverride(ctx,
		MemorySensitivityTargetPersona, memoryfiles.PersonaFileName,
		backendegress.DestinationA2A, "a2ain_peer_1", true,
	); err != nil {
		t.Fatalf("SetMemorySensitivityOverride: %v", err)
	}
	res2, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID:            session.SessionID,
		Content:              "hello with override",
		ContentType:          "text",
		AgentID:              "general_assistant",
		ModelProvider:        backendegress.LocalProvider,
		Model:                "qwen2.5:7b",
		EnforceSelectedTools: true,
		EnforceAllowedSkills: true,
		MemoryControl:        &MemoryControl{RecallEnabled: &falseVal},
		MemoryDestination: &RunMemoryDestination{
			DestinationKind: backendegress.DestinationA2A,
			Destination:     "a2ain_peer_1",
		},
	})
	if err != nil {
		t.Fatalf("EnqueueUserMessage with override: %v", err)
	}
	var auditCount int
	if err := repo.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM audit_logs
		WHERE correlation_id = ? AND action = 'memory.sensitivity.override_used' AND target = 'persona.md'
	`, res2.RunID).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount != 1 {
		t.Fatalf("expected 1 memory.sensitivity.override_used audit row for persona.md, got %d", auditCount)
	}
}

func TestInboundMCPOAuthCodeReplayRefreshReuseAndLiveScopeNarrowing(t *testing.T) {
	repo, ctx := newBridgeTestRepo(t)
	base := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)

	client, err := repo.CreateInboundMCPOAuthClient(
		ctx,
		"Claude Duet",
		InboundMCPAuthModeOAuthPublic,
		[]string{"https://claude.ai/api/mcp/auth_callback"},
		"",
		"claude_duet",
	)
	if err != nil {
		t.Fatalf("CreateInboundMCPOAuthClient: %v", err)
	}
	if client.EgressGranted || len(client.Scopes) != 0 || len(client.AllowedSessionIDs) != 0 {
		t.Fatalf("DCR client must start zero-capability and egress_granted=false: %+v", client)
	}

	// Unregistered redirect URI is refused.
	if _, err := repo.CreateInboundMCPOAuthAuthRequest(ctx, NewInboundMCPOAuthAuthRequest{
		ClientID:        client.ClientID,
		RedirectURI:     "https://evil.example/cb",
		RequestedScopes: []string{InboundMCPScopeMemoryRead},
		CodeChallenge:   strings.Repeat("a", 43),
		ExpiresAt:       FormatTimestamp(base.Add(10 * time.Minute)),
	}); !errors.Is(err, ErrInboundMCPRedirectURIInvalid) {
		t.Fatalf("unregistered redirect err = %v, want ErrInboundMCPRedirectURIInvalid", err)
	}

	authReq, err := repo.CreateInboundMCPOAuthAuthRequest(ctx, NewInboundMCPOAuthAuthRequest{
		ClientID:        client.ClientID,
		RedirectURI:     "https://claude.ai/api/mcp/auth_callback",
		RequestedScopes: []string{InboundMCPScopeMemoryRead, InboundMCPScopeTasksSubmit},
		CodeChallenge:   strings.Repeat("b", 43),
		Resource:        "https://mcp.example.com/mcp",
		State:           "st-1",
		ExpiresAt:       FormatTimestamp(base.Add(10 * time.Minute)),
	})
	if err != nil {
		t.Fatalf("CreateInboundMCPOAuthAuthRequest: %v", err)
	}

	codeHash := HashInboundMCPToken("code-secret-1")
	approved, err := repo.ApproveInboundMCPOAuthAuthRequest(ctx, ApproveInboundMCPOAuthInput{
		RequestID:         authReq.RequestID,
		ApprovedScopes:    []string{InboundMCPScopeMemoryRead, InboundMCPScopeTasksSubmit},
		AllowedSessionIDs: []string{"sess_1"},
		EgressGranted:     true,
		MaxResponseBytes:  8192,
		CodeHash:          codeHash,
		CodeExpiresAt:     FormatTimestamp(base.Add(5 * time.Minute)),
		Now:               base,
	})
	if err != nil {
		t.Fatalf("ApproveInboundMCPOAuthAuthRequest: %v", err)
	}
	if approved.Status != InboundMCPOAuthRequestApproved {
		t.Fatalf("approved status = %q", approved.Status)
	}

	access1Hash := HashInboundMCPToken("access-1")
	refresh1Hash := HashInboundMCPToken("refresh-1")
	issued, err := repo.ConsumeInboundMCPOAuthAuthCodeAndIssueTokens(ctx, ConsumeInboundMCPOAuthCodeInput{
		CodeHash:         codeHash,
		ClientID:         client.ClientID,
		RedirectURI:      "https://claude.ai/api/mcp/auth_callback",
		Resource:         "https://mcp.example.com/mcp",
		VerifyPKCE:       func(ch string) bool { return ch == strings.Repeat("b", 43) },
		AccessTokenID:    "tok_acc_1",
		AccessTokenHash:  access1Hash,
		AccessExpiresAt:  FormatTimestamp(base.Add(time.Hour)),
		RefreshTokenID:   "tok_ref_1",
		RefreshTokenHash: refresh1Hash,
		RefreshExpiresAt: FormatTimestamp(base.Add(24 * time.Hour)),
		Now:              base,
	})
	if err != nil {
		t.Fatalf("ConsumeInboundMCPOAuthAuthCodeAndIssueTokens: %v", err)
	}
	if !reflect.DeepEqual(issued.Scopes, []string{InboundMCPScopeMemoryRead, InboundMCPScopeTasksSubmit}) {
		t.Fatalf("issued scopes = %v", issued.Scopes)
	}

	// Live scope narrowing immediately shrinks already-minted access token scopes.
	if _, err := repo.UpdateInboundMCPClientScopes(ctx, client.ClientID, []string{InboundMCPScopeMemoryRead}, []string{"sess_1"}); err != nil {
		t.Fatalf("UpdateInboundMCPClientScopes: %v", err)
	}
	authed, tokID, err := repo.AuthenticateInboundMCPToken(ctx, access1Hash, base.Add(time.Minute))
	if err != nil || tokID != "tok_acc_1" {
		t.Fatalf("AuthenticateInboundMCPToken = %+v, %q, %v", authed, tokID, err)
	}
	if !reflect.DeepEqual(authed.Scopes, []string{InboundMCPScopeMemoryRead}) {
		t.Fatalf("expected narrowed live scopes [memory:read], got %v", authed.Scopes)
	}

	// Rotate refresh1 -> access2 + refresh2.
	access2Hash := HashInboundMCPToken("access-2")
	refresh2Hash := HashInboundMCPToken("refresh-2")
	refreshed, err := repo.RotateInboundMCPOAuthRefreshToken(ctx, RotateInboundMCPOAuthRefreshInput{
		RefreshTokenHash:    refresh1Hash,
		ClientID:            client.ClientID,
		NewAccessTokenID:    "tok_acc_2",
		NewAccessTokenHash:  access2Hash,
		NewAccessExpiresAt:  FormatTimestamp(base.Add(2 * time.Hour)),
		NewRefreshTokenID:   "tok_ref_2",
		NewRefreshTokenHash: refresh2Hash,
		NewRefreshExpiresAt: FormatTimestamp(base.Add(48 * time.Hour)),
		Now:                 base.Add(5 * time.Minute),
	})
	if err != nil {
		t.Fatalf("RotateInboundMCPOAuthRefreshToken: %v", err)
	}
	if !reflect.DeepEqual(refreshed.Scopes, []string{InboundMCPScopeMemoryRead}) {
		t.Fatalf("refreshed scopes = %v, want [memory:read]", refreshed.Scopes)
	}

	// Reusing rotated refresh1 MUST return ErrInboundMCPOAuthTokenReused AND revoke access2 + refresh2!
	if _, err := repo.RotateInboundMCPOAuthRefreshToken(ctx, RotateInboundMCPOAuthRefreshInput{
		RefreshTokenHash:    refresh1Hash,
		ClientID:            client.ClientID,
		NewAccessTokenID:    "tok_acc_3",
		NewAccessTokenHash:  HashInboundMCPToken("access-3"),
		NewAccessExpiresAt:  FormatTimestamp(base.Add(3 * time.Hour)),
		NewRefreshTokenID:   "tok_ref_3",
		NewRefreshTokenHash: HashInboundMCPToken("refresh-3"),
		NewRefreshExpiresAt: FormatTimestamp(base.Add(72 * time.Hour)),
		Now:                 base.Add(6 * time.Minute),
	}); !errors.Is(err, ErrInboundMCPOAuthTokenReused) {
		t.Fatalf("refresh reuse err = %v, want ErrInboundMCPOAuthTokenReused", err)
	}
	if _, _, err := repo.AuthenticateInboundMCPToken(ctx, access2Hash, base.Add(7*time.Minute)); !errors.Is(err, ErrInboundMCPClientNotFound) {
		t.Fatalf("access2 must be revoked after family reuse detection, got err=%v", err)
	}

	// Replaying an auth code also revokes its family.
	authReq2, err := repo.CreateInboundMCPOAuthAuthRequest(ctx, NewInboundMCPOAuthAuthRequest{
		ClientID:        client.ClientID,
		RedirectURI:     "https://claude.ai/api/mcp/auth_callback",
		RequestedScopes: []string{InboundMCPScopeMemoryRead},
		CodeChallenge:   strings.Repeat("c", 43),
		ExpiresAt:       FormatTimestamp(base.Add(20 * time.Minute)),
	})
	if err != nil {
		t.Fatal(err)
	}
	code2Hash := HashInboundMCPToken("code-secret-2")
	if _, err := repo.ApproveInboundMCPOAuthAuthRequest(ctx, ApproveInboundMCPOAuthInput{
		RequestID:      authReq2.RequestID,
		ApprovedScopes: []string{InboundMCPScopeMemoryRead},
		EgressGranted:  true,
		CodeHash:       code2Hash,
		CodeExpiresAt:  FormatTimestamp(base.Add(25 * time.Minute)),
		Now:            base.Add(10 * time.Minute),
	}); err != nil {
		t.Fatal(err)
	}
	access4Hash := HashInboundMCPToken("access-4")
	if _, err := repo.ConsumeInboundMCPOAuthAuthCodeAndIssueTokens(ctx, ConsumeInboundMCPOAuthCodeInput{
		CodeHash:         code2Hash,
		ClientID:         client.ClientID,
		RedirectURI:      "https://claude.ai/api/mcp/auth_callback",
		VerifyPKCE:       func(string) bool { return true },
		AccessTokenID:    "tok_acc_4",
		AccessTokenHash:  access4Hash,
		AccessExpiresAt:  FormatTimestamp(base.Add(2 * time.Hour)),
		RefreshTokenID:   "tok_ref_4",
		RefreshTokenHash: HashInboundMCPToken("refresh-4"),
		RefreshExpiresAt: FormatTimestamp(base.Add(48 * time.Hour)),
		Now:              base.Add(11 * time.Minute),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.ConsumeInboundMCPOAuthAuthCodeAndIssueTokens(ctx, ConsumeInboundMCPOAuthCodeInput{
		CodeHash:         code2Hash,
		ClientID:         client.ClientID,
		RedirectURI:      "https://claude.ai/api/mcp/auth_callback",
		VerifyPKCE:       func(string) bool { return true },
		AccessTokenID:    "tok_acc_5",
		AccessTokenHash:  HashInboundMCPToken("access-5"),
		AccessExpiresAt:  FormatTimestamp(base.Add(2 * time.Hour)),
		RefreshTokenID:   "tok_ref_5",
		RefreshTokenHash: HashInboundMCPToken("refresh-5"),
		RefreshExpiresAt: FormatTimestamp(base.Add(48 * time.Hour)),
		Now:              base.Add(12 * time.Minute),
	}); !errors.Is(err, ErrInboundMCPOAuthCodeReplayed) {
		t.Fatalf("code replay err = %v, want ErrInboundMCPOAuthCodeReplayed", err)
	}
	if _, _, err := repo.AuthenticateInboundMCPToken(ctx, access4Hash, base.Add(13*time.Minute)); !errors.Is(err, ErrInboundMCPClientNotFound) {
		t.Fatalf("access4 must be revoked on auth-code replay, got err=%v", err)
	}
}

func TestInboundTaskIsolationCancelAndCascade(t *testing.T) {
	repo, ctx := newBridgeTestRepo(t)
	nowTS := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)

	sess, err := repo.CreateSession(ctx, "Task Session")
	if err != nil {
		t.Fatal(err)
	}
	clientA, err := repo.CreateInboundMCPClient(ctx, NewInboundMCPClient{
		Name:      "Client A",
		TokenHash: HashInboundMCPToken("tok-a"),
	})
	if err != nil {
		t.Fatal(err)
	}
	clientB, err := repo.CreateInboundMCPClient(ctx, NewInboundMCPClient{
		Name:      "Client B",
		TokenHash: HashInboundMCPToken("tok-b"),
	})
	if err != nil {
		t.Fatal(err)
	}
	enq, err := repo.EnqueueUserMessage(ctx, EnqueueUserMessageInput{
		SessionID:     sess.SessionID,
		Content:       "run task",
		ContentType:   "text",
		AgentID:       "general_assistant",
		ModelProvider: backendegress.LocalProvider,
		Model:         "qwen2.5:7b",
	})
	if err != nil {
		t.Fatal(err)
	}
	task, err := repo.CreateOrGetInboundMCPTask(ctx, "mcptask_1", clientA.ClientID, enq.RunID, sess.SessionID, FormatTimestamp(nowTS.Add(time.Hour)))
	if err != nil {
		t.Fatal(err)
	}
	// Cross-client lookup fails closed.
	if _, err := repo.GetInboundMCPTaskForClient(ctx, clientB.ClientID, task.TaskID, nowTS); !errors.Is(err, ErrInboundMCPTaskNotFound) {
		t.Fatalf("cross-client task lookup = %v, want ErrInboundMCPTaskNotFound", err)
	}
	// External cancel uses AbandonedCancellation (not user_cancelled) and is idempotent.
	cancelRes, err := repo.CancelExternalTaskRun(ctx, sess.SessionID, enq.RunID, "mcp", clientA.ClientID, "inbound_mcp.task.cancelled")
	if err != nil || !cancelRes.Accepted || cancelRes.State.OutcomeReason != string(runoutcome.ReasonAbandoned) {
		t.Fatalf("CancelExternalTaskRun = %+v, err=%v", cancelRes, err)
	}
	secondCancel, err := repo.CancelExternalTaskRun(ctx, sess.SessionID, enq.RunID, "mcp", clientA.ClientID, "inbound_mcp.task.cancelled")
	if err != nil || secondCancel.Accepted {
		t.Fatalf("second CancelExternalTaskRun = %+v, err=%v; want Accepted=false", secondCancel, err)
	}
	// Inbound A2A peer rejects forbidden remote-egress tool servers.
	if _, err := repo.CreateInboundA2APeer(ctx, NewInboundA2APeer{
		Name:         "Bad Peer",
		TokenHash:    HashInboundMCPToken("a2a-tok"),
		AllowedTools: []string{"a2a/other-peer"},
	}); !errors.Is(err, ErrInboundMCPAllowedToolsInvalid) {
		t.Fatalf("forbidden a2a tool = %v, want ErrInboundMCPAllowedToolsInvalid", err)
	}
}

func TestOAuthDCRCapReclamationExpiryAndClientRevocation(t *testing.T) {
	repo, ctx := newBridgeTestRepo(t)
	base := time.Date(2026, 12, 31, 15, 0, 0, 0, time.UTC)
	redirect := []string{"https://claude.ai/api/mcp/auth_callback"}

	// Fill all 64 DCR slots with unapproved clients -> 65th fails with ErrInboundMCPOAuthClientCapReached.
	for i := range MaxInboundMCPOAuthDCRClients {
		if _, err := repo.CreateInboundMCPOAuthClientAt(ctx, "DCR Client", InboundMCPAuthModeOAuthPublic, redirect, "", "claude_duet", base); err != nil {
			t.Fatalf("DCR %d: %v", i, err)
		}
	}
	if _, err := repo.CreateInboundMCPOAuthClientAt(ctx, "Overflow", InboundMCPAuthModeOAuthPublic, redirect, "", "claude_duet", base.Add(10*time.Minute)); !errors.Is(err, ErrInboundMCPOAuthClientCapReached) {
		t.Fatalf("65th DCR err = %v, want ErrInboundMCPOAuthClientCapReached", err)
	}
	// After UnapprovedOAuthClientTTL (>1h), stale unapproved DCR clients are reclaimed automatically!
	fresh, err := repo.CreateInboundMCPOAuthClientAt(ctx, "Fresh After TTL", InboundMCPAuthModeOAuthPublic, redirect, "", "claude_duet", base.Add(2*time.Hour))
	if err != nil {
		t.Fatalf("DCR after TTL reclamation: %v", err)
	}

	// Approve fresh client, issue tokens, test expiry + RevokeInboundMCPClient invalidation.
	req, err := repo.CreateInboundMCPOAuthAuthRequest(ctx, NewInboundMCPOAuthAuthRequest{
		ClientID:        fresh.ClientID,
		RedirectURI:     redirect[0],
		RequestedScopes: []string{InboundMCPScopeMemoryRead, InboundMCPScopeEventsSubscribe},
		CodeChallenge:   strings.Repeat("d", 43),
		ExpiresAt:       FormatTimestamp(base.Add(2*time.Hour + 10*time.Minute)),
		Now:             base.Add(2 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	codeHash := HashInboundMCPToken("exp-code")
	if _, err := repo.ApproveInboundMCPOAuthAuthRequest(ctx, ApproveInboundMCPOAuthInput{
		RequestID:      req.RequestID,
		ApprovedScopes: []string{InboundMCPScopeMemoryRead, InboundMCPScopeEventsSubscribe},
		EgressGranted:  true,
		CodeHash:       codeHash,
		CodeExpiresAt:  FormatTimestamp(base.Add(2*time.Hour + 5*time.Minute)),
		Now:            base.Add(2 * time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	// Expired auth code fails closed.
	if _, err := repo.ConsumeInboundMCPOAuthAuthCodeAndIssueTokens(ctx, ConsumeInboundMCPOAuthCodeInput{
		CodeHash:         codeHash,
		ClientID:         fresh.ClientID,
		RedirectURI:      redirect[0],
		VerifyPKCE:       func(string) bool { return true },
		AccessTokenID:    "at_exp",
		AccessTokenHash:  HashInboundMCPToken("at-exp"),
		AccessExpiresAt:  FormatTimestamp(base.Add(4 * time.Hour)),
		RefreshTokenID:   "rt_exp",
		RefreshTokenHash: HashInboundMCPToken("rt-exp"),
		RefreshExpiresAt: FormatTimestamp(base.Add(5 * time.Hour)),
		Now:              base.Add(2*time.Hour + 6*time.Minute),
	}); !errors.Is(err, ErrInboundMCPOAuthCodeInvalid) {
		t.Fatalf("expired auth code err = %v, want ErrInboundMCPOAuthCodeInvalid", err)
	}

	// Issue live tokens before expiry, then test expired access/refresh + RevokeInboundMCPClient.
	accHash := HashInboundMCPToken("live-acc")
	refHash := HashInboundMCPToken("live-ref")
	if _, err := repo.ConsumeInboundMCPOAuthAuthCodeAndIssueTokens(ctx, ConsumeInboundMCPOAuthCodeInput{
		CodeHash:         codeHash,
		ClientID:         fresh.ClientID,
		RedirectURI:      redirect[0],
		VerifyPKCE:       func(string) bool { return true },
		AccessTokenID:    "at_live",
		AccessTokenHash:  accHash,
		AccessExpiresAt:  FormatTimestamp(base.Add(3 * time.Hour)),
		RefreshTokenID:   "rt_live",
		RefreshTokenHash: refHash,
		RefreshExpiresAt: FormatTimestamp(base.Add(4 * time.Hour)),
		Now:              base.Add(2*time.Hour + time.Minute),
	}); err != nil {
		t.Fatal(err)
	}
	// Expired access token fails closed.
	if _, _, err := repo.AuthenticateInboundMCPToken(ctx, accHash, base.Add(3*time.Hour+time.Second)); !errors.Is(err, ErrInboundMCPClientNotFound) {
		t.Fatalf("expired access token err = %v, want ErrInboundMCPClientNotFound", err)
	}
	// Expired refresh token fails closed.
	if _, err := repo.RotateInboundMCPOAuthRefreshToken(ctx, RotateInboundMCPOAuthRefreshInput{
		RefreshTokenHash:    refHash,
		ClientID:            fresh.ClientID,
		NewAccessTokenID:    "at_n",
		NewAccessTokenHash:  HashInboundMCPToken("at-n"),
		NewAccessExpiresAt:  FormatTimestamp(base.Add(6 * time.Hour)),
		NewRefreshTokenID:   "rt_n",
		NewRefreshTokenHash: HashInboundMCPToken("rt-n"),
		NewRefreshExpiresAt: FormatTimestamp(base.Add(7 * time.Hour)),
		Now:                 base.Add(4*time.Hour + time.Second),
	}); !errors.Is(err, ErrInboundMCPOAuthTokenInvalid) {
		t.Fatalf("expired refresh token err = %v, want ErrInboundMCPOAuthTokenInvalid", err)
	}

	// Event subscription stops delivery immediately when egress_granted becomes false!
	sub, err := repo.UpsertInboundMCPEventSubscription(ctx, UpsertInboundMCPEventSubscription{
		SubscriptionID:   "sub_egress_test",
		ClientID:         fresh.ClientID,
		EventName:        MCPEventAttentionChanged,
		ArgumentsJSON:    "{}",
		CallbackURL:      "https://cb.example.com/hook",
		SecretCiphertext: []byte("sealed"),
		VerifiedAt:       FormatTimestamp(base.Add(2 * time.Hour)),
	})
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := repo.InboundMCPEventSubscriptionDeliverable(ctx, sub.SubscriptionID, base.Add(2*time.Hour)); err != nil || !ok {
		t.Fatalf("expected deliverable before egress disable, got %v %v", ok, err)
	}
	if _, err := repo.UpdateInboundMCPClientEgressPolicy(ctx, fresh.ClientID, UpdateInboundMCPClientEgressPolicyInput{
		EgressGranted: false,
	}); err != nil {
		t.Fatal(err)
	}
	if ok, err := repo.InboundMCPEventSubscriptionDeliverable(ctx, sub.SubscriptionID, base.Add(2*time.Hour)); err != nil || ok {
		t.Fatalf("expected NOT deliverable when egress_granted=false, got %v %v", ok, err)
	}

	// Revoking client immediately invalidates still-unexpired access token.
	if _, err := repo.RevokeInboundMCPClient(ctx, fresh.ClientID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := repo.AuthenticateInboundMCPToken(ctx, accHash, base.Add(2*time.Hour+2*time.Minute)); !errors.Is(err, ErrInboundMCPClientNotFound) {
		t.Fatalf("revoked client access token err = %v, want ErrInboundMCPClientNotFound", err)
	}
}
