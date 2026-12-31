package tests

import (
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	orchestratortestkit "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/testkit"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
)

type testPKI struct {
	caCert     *x509.Certificate
	caKey      *ecdsa.PrivateKey
	caPEM      []byte
	caCertPath string
}

func newTestCA(t *testing.T, dir, name string) *testPKI {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: name},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	caPath := filepath.Join(dir, name+".pem")
	if err := os.WriteFile(caPath, caPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	return &testPKI{caCert: cert, caKey: key, caPEM: caPEM, caCertPath: caPath}
}

func (p *testPKI) issueLeaf(t *testing.T, dir, name string, serial int64, extUsage x509.ExtKeyUsage) (string, string, tls.Certificate) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(serial),
		Subject:               pkix.Name{CommonName: name},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{extUsage},
		BasicConstraintsValid: true,
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1")},
		DNSNames:              []string{"localhost"},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, p.caCert, &key.PublicKey, p.caKey)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	certPath := filepath.Join(dir, name+".crt")
	keyPath := filepath.Join(dir, name+".key")
	if err := os.WriteFile(certPath, certPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	tlsCert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		t.Fatal(err)
	}
	return certPath, keyPath, tlsCert
}

func (p *testPKI) certPool(t *testing.T) *x509.CertPool {
	t.Helper()
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(p.caPEM) {
		t.Fatal("append CA PEM failed")
	}
	return pool
}

func signPairingTranscript(challengeID string, nonce []byte, pub ed25519.PublicKey, priv ed25519.PrivateKey) []byte {
	payload := fmt.Sprintf("turing.device.pair.v1\n%s\n%x\n%x", challengeID, nonce, pub)
	return ed25519.Sign(priv, []byte(payload))
}

func signRefreshTranscript(deviceID, challengeID string, nonce []byte, pub ed25519.PublicKey, priv ed25519.PrivateKey) []byte {
	payload := fmt.Sprintf("turing.device.refresh.v1\n%s\n%s\n%x\n%x", deviceID, challengeID, nonce, pub)
	return ed25519.Sign(priv, []byte(payload))
}

func bearerCtx(token string) context.Context {
	return metadata.NewOutgoingContext(context.Background(), metadata.Pairs("authorization", "Bearer "+token))
}

func startTCPPublicApp(t *testing.T, certFile, keyFile, clientCAFile string) (*orchestratortestkit.App, string) {
	t.Helper()
	app, err := orchestratortestkit.NewApp(orchestratortestkit.Config{
		ClientAPIKey:          integrationClientKey,
		RuntimeToken:          integrationRuntimeToken,
		ApprovalConsumerToken: integrationApprovalConsumerToken,
		ApprovalJWTSecret:     integrationApprovalKey,
		EgressSigningSecret:   "tls-test-egress-secret",
		DatabasePath:          filepath.Join(t.TempDir(), "turing.db"),
		LocalModel:            "qwen2.5:7b",
		PublicTLSCertFile:     certFile,
		PublicTLSKeyFile:      keyFile,
		PublicTLSClientCAFile: clientCAFile,
	})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		app.Stop()
		t.Fatal(err)
	}
	go func() { _ = app.PublicServer.Serve(lis) }()
	t.Cleanup(func() {
		app.Stop()
		_ = lis.Close()
	})
	return app, lis.Addr().String()
}

func TestPairedDeviceAuthenticatesOverTLSAndLoopbackClientUnchanged(t *testing.T) {
	// 1. Plain loopback default (no TLS configured) continues working unchanged.
	plainApp, plainAddr := startTCPPublicApp(t, "", "", "")
	_ = plainApp
	plainConn, err := grpc.NewClient(plainAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = plainConn.Close() })
	if res, err := turingv1.NewHealthServiceClient(plainConn).Check(bearerCtx(integrationClientKey), &turingv1.HealthCheckRequest{}); err != nil || !res.GetOk() {
		t.Fatalf("plain loopback Check = %v, %v", res, err)
	}

	// 2. Real TCP TLS endpoint.
	pkiDir := t.TempDir()
	serverCA := newTestCA(t, pkiDir, "server-ca")
	rogueCA := newTestCA(t, pkiDir, "rogue-ca")
	serverCert, serverKey, _ := serverCA.issueLeaf(t, pkiDir, "server", 10, x509.ExtKeyUsageServerAuth)

	tlsApp, tlsAddr := startTCPPublicApp(t, serverCert, serverKey, "")
	var clockMu sync.Mutex
	now := time.Now().UTC()
	tlsApp.SetDeviceClock(func() time.Time {
		clockMu.Lock()
		defer clockMu.Unlock()
		return now
	})
	tlsApp.SetDeviceTokenTTL(5 * time.Minute)

	// Plaintext client against TLS endpoint must fail.
	insecureConn, err := grpc.NewClient(tlsAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = insecureConn.Close() })
	if _, err := turingv1.NewHealthServiceClient(insecureConn).Check(bearerCtx(integrationClientKey), &turingv1.HealthCheckRequest{}); err == nil {
		t.Fatal("plaintext client succeeded against TLS server")
	}

	// Client trusting an untrusted CA fails TLS handshake.
	untrustedConn, err := grpc.NewClient(tlsAddr, grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{
		MinVersion: tls.VersionTLS13,
		RootCAs:    rogueCA.certPool(t),
		ServerName: "127.0.0.1",
	})))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = untrustedConn.Close() })
	if _, err := turingv1.NewHealthServiceClient(untrustedConn).Check(bearerCtx(integrationClientKey), &turingv1.HealthCheckRequest{}); err == nil {
		t.Fatal("client trusting wrong CA succeeded against TLS server")
	}

	// Trusted TLS connection.
	trustedConn, err := grpc.NewClient(tlsAddr, grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{
		MinVersion: tls.VersionTLS13,
		RootCAs:    serverCA.certPool(t),
		ServerName: "127.0.0.1",
	})))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = trustedConn.Close() })

	healthClient := turingv1.NewHealthServiceClient(trustedConn)
	sessionClient := turingv1.NewSessionServiceClient(trustedConn)
	eventClient := turingv1.NewEventServiceClient(trustedConn)
	deviceClient := turingv1.NewDeviceServiceClient(trustedConn)
	auditClient := turingv1.NewAuditServiceClient(trustedConn)
	automationClient := turingv1.NewAutomationServiceClient(trustedConn)

	// Network/TLS reachability alone grants zero access.
	if _, err := healthClient.Check(context.Background(), &turingv1.HealthCheckRequest{}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("unauthenticated TLS Check = %v, want Unauthenticated", err)
	}

	// Loopback API key works over TLS too.
	ownerCtx := bearerCtx(integrationClientKey)
	if res, err := healthClient.Check(ownerCtx, &turingv1.HealthCheckRequest{}); err != nil || !res.GetOk() {
		t.Fatalf("loopback key over TLS Check = %v, %v", res, err)
	}

	// Owner creates a one-time pairing challenge with READ + CHAT scopes only.
	ch, err := deviceClient.CreatePairingChallenge(ownerCtx, &turingv1.CreatePairingChallengeRequest{
		DisplayName: "Remote MacBook",
		Scopes: []turingv1.DeviceScope{
			turingv1.DeviceScope_DEVICE_SCOPE_READ,
			turingv1.DeviceScope_DEVICE_SCOPE_CHAT,
		},
		TtlSeconds: 180,
	})
	if err != nil {
		t.Fatalf("CreatePairingChallenge: %v", err)
	}

	// Remote device pairs without any bearer key by presenting pairing code + Ed25519 signature.
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pairSig := signPairingTranscript(ch.GetChallengeId(), ch.GetChallengeNonce(), pub, priv)
	paired, err := deviceClient.CompletePairing(context.Background(), &turingv1.CompletePairingRequest{
		ChallengeId: ch.GetChallengeId(),
		PairingCode: ch.GetPairingCode(),
		PublicKey:   pub,
		Signature:   pairSig,
	})
	if err != nil {
		t.Fatalf("CompletePairing over TLS: %v", err)
	}
	deviceID := paired.GetDevice().GetDeviceId()
	token1 := paired.GetAccessToken()

	// Challenge is single-use: replaying it fails closed.
	if _, err := deviceClient.CompletePairing(context.Background(), &turingv1.CompletePairingRequest{
		ChallengeId: ch.GetChallengeId(),
		PairingCode: ch.GetPairingCode(),
		PublicKey:   pub,
		Signature:   pairSig,
	}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("replayed CompletePairing = %v, want Unauthenticated", err)
	}

	// Paired device authenticates over TLS for in-scope unary & streaming RPCs.
	devCtx1 := bearerCtx(token1)
	if res, err := healthClient.Check(devCtx1, &turingv1.HealthCheckRequest{}); err != nil || !res.GetOk() {
		t.Fatalf("paired device Check over TLS = %v, %v", res, err)
	}
	createdSession, err := sessionClient.CreateSession(devCtx1, &turingv1.CreateSessionRequest{Title: "Remote TLS chat"})
	if err != nil || createdSession.GetSessionId() == "" {
		t.Fatalf("paired device CreateSession = %v, %v", createdSession, err)
	}
	streamCtx, cancelStream := context.WithTimeout(devCtx1, 2*time.Second)
	stream, err := eventClient.SubscribeSessionUpdates(streamCtx, &turingv1.SubscribeSessionUpdatesRequest{})
	if err != nil {
		cancelStream()
		t.Fatalf("paired device SubscribeSessionUpdates: %v", err)
	}
	streamRecv := make(chan error, 1)
	go func() {
		_, recvErr := stream.Recv()
		streamRecv <- recvErr
	}()
	if _, err := sessionClient.RenameSession(devCtx1, &turingv1.RenameSessionRequest{
		SessionId: createdSession.GetSessionId(),
		Title:     "Remote TLS chat active",
	}); err != nil {
		cancelStream()
		t.Fatalf("paired device RenameSession: %v", err)
	}
	select {
	case recvErr := <-streamRecv:
		if recvErr != nil {
			cancelStream()
			t.Fatalf("paired device stream Recv: %v", recvErr)
		}
	case <-time.After(2 * time.Second):
		cancelStream()
		t.Fatal("timed out waiting for paired device stream event")
	}
	cancelStream()

	// Out-of-scope calls fail closed with PermissionDenied.
	if _, err := deviceClient.CreatePairingChallenge(devCtx1, &turingv1.CreatePairingChallengeRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("out-of-scope CreatePairingChallenge = %v, want PermissionDenied", err)
	}
	if _, err := automationClient.CreateAutomation(devCtx1, &turingv1.CreateAutomationRequest{Name: "nope"}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("out-of-scope CreateAutomation = %v, want PermissionDenied", err)
	}

	// Stolen expired token fails closed on unary & stream.
	clockMu.Lock()
	now = now.Add(6 * time.Minute)
	clockMu.Unlock()

	if _, err := healthClient.Check(devCtx1, &turingv1.HealthCheckRequest{}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expired device token Check = %v, want Unauthenticated", err)
	}
	expStream, err := eventClient.SubscribeSessionUpdates(devCtx1, &turingv1.SubscribeSessionUpdatesRequest{})
	if err == nil {
		_, err = expStream.Recv()
	}
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expired device token stream = %v, want Unauthenticated", err)
	}

	// Device rotates token via Ed25519 signed refresh challenge.
	refreshCh, err := deviceClient.RequestTokenRefreshChallenge(context.Background(), &turingv1.RequestTokenRefreshChallengeRequest{
		DeviceId: deviceID,
	})
	if err != nil {
		t.Fatalf("RequestTokenRefreshChallenge: %v", err)
	}
	refreshSig := signRefreshTranscript(deviceID, refreshCh.GetChallengeId(), refreshCh.GetChallengeNonce(), pub, priv)
	refreshed, err := deviceClient.RefreshDeviceToken(context.Background(), &turingv1.RefreshDeviceTokenRequest{
		DeviceId:             deviceID,
		ChallengeId:          refreshCh.GetChallengeId(),
		Signature:            refreshSig,
		RevokePreviousTokens: true,
	})
	if err != nil {
		t.Fatalf("RefreshDeviceToken: %v", err)
	}
	token2 := refreshed.GetAccessToken()
	devCtx2 := bearerCtx(token2)
	if res, err := healthClient.Check(devCtx2, &turingv1.HealthCheckRequest{}); err != nil || !res.GetOk() {
		t.Fatalf("rotated token Check = %v, %v", res, err)
	}

	// Open a live server stream with the rotated token, prove it actively
	// delivers events over TLS, then immediately revoke the device and prove
	// the open stream is terminated with Unauthenticated.
	liveStreamCtx, cancelLiveStream := context.WithTimeout(devCtx2, 5*time.Second)
	defer cancelLiveStream()
	liveStream, err := eventClient.SubscribeSessionUpdates(liveStreamCtx, &turingv1.SubscribeSessionUpdatesRequest{})
	if err != nil {
		t.Fatalf("open live stream: %v", err)
	}
	liveReceived := make(chan error, 1)
	go func() {
		_, recvErr := liveStream.Recv()
		liveReceived <- recvErr
	}()
	// Trigger a live session.updated event so we prove the stream is open and
	// delivering before revocation (gRPC delays headers until first Send).
	go func() {
		time.Sleep(50 * time.Millisecond)
		_, _ = sessionClient.RenameSession(devCtx2, &turingv1.RenameSessionRequest{
			SessionId: createdSession.GetSessionId(),
			Title:     "Remote TLS chat renamed",
		})
	}()
	select {
	case recvErr := <-liveReceived:
		if recvErr != nil {
			t.Fatalf("initial live stream Recv = %v, want event", recvErr)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for initial live event on device stream")
	}
	liveStreamErr := make(chan error, 1)
	go func() {
		_, recvErr := liveStream.Recv()
		liveStreamErr <- recvErr
	}()

	// Immediate revocation kills the open stream, the active rotated token, and blocks refresh.
	if rev, err := deviceClient.RevokeDevice(ownerCtx, &turingv1.RevokeDeviceRequest{
		DeviceId: deviceID,
		Reason:   "compromised",
	}); err != nil || rev.GetDevice().GetStatus() != turingv1.DeviceStatus_DEVICE_STATUS_REVOKED {
		t.Fatalf("RevokeDevice = %v, %v", rev, err)
	}
	select {
	case recvErr := <-liveStreamErr:
		if status.Code(recvErr) != codes.Unauthenticated {
			t.Fatalf("open stream after RevokeDevice = %v, want Unauthenticated", recvErr)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("open device stream survived RevokeDevice")
	}
	if _, err := healthClient.Check(devCtx2, &turingv1.HealthCheckRequest{}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("revoked device token Check = %v, want Unauthenticated", err)
	}
	if _, err := deviceClient.RequestTokenRefreshChallenge(context.Background(), &turingv1.RequestTokenRefreshChallengeRequest{
		DeviceId: deviceID,
	}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("revoked device refresh = %v, want Unauthenticated", err)
	}

	// Open stream also terminates with Unauthenticated when a short-lived token
	// expires on the wall clock, and a DEVICES_MANAGE-only device cannot escalate
	// scopes when creating a pairing challenge.
	tlsApp.SetDeviceClock(nil) // real wall clock for timer expiry test
	tlsApp.SetDeviceTokenTTL(200 * time.Millisecond)
	mgrCh, err := deviceClient.CreatePairingChallenge(ownerCtx, &turingv1.CreatePairingChallengeRequest{
		DisplayName: "Scoped Manager",
		Scopes: []turingv1.DeviceScope{
			turingv1.DeviceScope_DEVICE_SCOPE_READ,
			turingv1.DeviceScope_DEVICE_SCOPE_DEVICES_MANAGE,
			turingv1.DeviceScope_DEVICE_SCOPE_APPROVALS,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	mgrPub, mgrPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	mgrPaired, err := deviceClient.CompletePairing(context.Background(), &turingv1.CompletePairingRequest{
		ChallengeId: mgrCh.GetChallengeId(),
		PairingCode: mgrCh.GetPairingCode(),
		PublicKey:   mgrPub,
		Signature:   signPairingTranscript(mgrCh.GetChallengeId(), mgrCh.GetChallengeNonce(), mgrPub, mgrPriv),
	})
	if err != nil {
		t.Fatal(err)
	}
	mgrCtx := bearerCtx(mgrPaired.GetAccessToken())
	if _, err := deviceClient.CreatePairingChallenge(mgrCtx, &turingv1.CreatePairingChallengeRequest{
		DisplayName: "Illegal Escalation",
		Scopes:      []turingv1.DeviceScope{turingv1.DeviceScope_DEVICE_SCOPE_WORKSPACE},
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("scope escalation over TLS = %v, want PermissionDenied", err)
	}
	// Approval decision by a paired device is audited with actor_type='device' and device ID.
	fileApproval, err := tlsApp.CreateFileApproval(context.Background(), "files.create", map[string]any{"path": "demo.txt", "content": "hi"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := turingv1.NewApprovalServiceClient(trustedConn).DenyApproval(mgrCtx, &turingv1.DenyApprovalRequest{
		ApprovalId: fileApproval.ApprovalID,
		Reason:     "denied remotely",
	}); err != nil {
		t.Fatalf("device DenyApproval: %v", err)
	}

	// Open stream with the 200ms token expires automatically and returns Unauthenticated.
	expLiveCtx, cancelExpLive := context.WithTimeout(mgrCtx, 3*time.Second)
	defer cancelExpLive()
	expLiveStream, err := eventClient.SubscribeSessionUpdates(expLiveCtx, &turingv1.SubscribeSessionUpdatesRequest{})
	for err == nil {
		_, err = expLiveStream.Recv()
	}
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("open stream after token expiry = %v, want Unauthenticated", err)
	}

	// Verify the approval.denied audit entry carries actor_type='device' and actor_id=mgrDeviceID.
	approvalAudits, err := auditClient.ListAuditEntries(ownerCtx, &turingv1.ListAuditEntriesRequest{
		Action: func() *string { s := "approval.denied"; return &s }(),
	})
	if err != nil {
		t.Fatal(err)
	}
	foundDeviceApproval := false
	for _, entry := range approvalAudits.GetEntries() {
		if entry.GetActorType() == "device" && entry.GetActorId() == mgrPaired.GetDevice().GetDeviceId() {
			foundDeviceApproval = true
		}
	}
	if !foundDeviceApproval {
		t.Fatalf("approval.denied audit missing device attribution for %s: %+v", mgrPaired.GetDevice().GetDeviceId(), approvalAudits.GetEntries())
	}

	// Content-free device audit entries are readable and leak zero secrets.
	// auth.failed is persisted asynchronously by AsyncFailureRecorder, so wait
	// briefly for at least one auth.failed record alongside the synchronous
	// device lifecycle rows.
	var auditResp *turingv1.ListAuditEntriesResponse
	seenActions := map[string]bool{}
	deadline := time.Now().Add(2 * time.Second)
	for {
		var err error
		auditResp, err = auditClient.ListAuditEntries(ownerCtx, &turingv1.ListAuditEntriesRequest{})
		if err != nil {
			t.Fatalf("ListAuditEntries: %v", err)
		}
		clear(seenActions)
		for _, entry := range auditResp.GetEntries() {
			seenActions[entry.GetAction()] = true
		}
		if seenActions["auth.failed"] || !time.Now().Before(deadline) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	for _, want := range []string{"device.paired", "device.token.issued", "device.revoked", "auth.failed"} {
		if !seenActions[want] {
			t.Errorf("missing expected audit action %q (saw %v)", want, seenActions)
		}
	}
	rawAudit, err := protojson.Marshal(auditResp)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{ch.GetPairingCode(), token1, token2, integrationClientKey} {
		if strings.Contains(string(rawAudit), secret) {
			t.Fatalf("audit trail leaked secret %q", secret)
		}
	}
}

func TestPublicMTLSEnforcesClientCertificateAndDeviceToken(t *testing.T) {
	pkiDir := t.TempDir()
	serverCA := newTestCA(t, pkiDir, "mtls-server-ca")
	clientCA := newTestCA(t, pkiDir, "mtls-client-ca")
	rogueClientCA := newTestCA(t, pkiDir, "mtls-rogue-client-ca")

	serverCert, serverKey, _ := serverCA.issueLeaf(t, pkiDir, "mtls-server", 10, x509.ExtKeyUsageServerAuth)
	_, _, validClientCert := clientCA.issueLeaf(t, pkiDir, "trusted-client", 20, x509.ExtKeyUsageClientAuth)
	_, _, rogueClientCert := rogueClientCA.issueLeaf(t, pkiDir, "rogue-client", 30, x509.ExtKeyUsageClientAuth)

	_, mtlsAddr := startTCPPublicApp(t, serverCert, serverKey, clientCA.caCertPath)

	// 1. Peer without client cert fails TLS handshake.
	noCertConn, err := grpc.NewClient(mtlsAddr, grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{
		MinVersion: tls.VersionTLS13,
		RootCAs:    serverCA.certPool(t),
		ServerName: "127.0.0.1",
	})))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = noCertConn.Close() })
	if _, err := turingv1.NewHealthServiceClient(noCertConn).Check(bearerCtx(integrationClientKey), &turingv1.HealthCheckRequest{}); err == nil {
		t.Fatal("mTLS server accepted peer without a client certificate")
	}

	// 2. Peer with client cert from rogue CA fails TLS handshake.
	rogueConn, err := grpc.NewClient(mtlsAddr, grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{
		MinVersion:   tls.VersionTLS13,
		RootCAs:      serverCA.certPool(t),
		Certificates: []tls.Certificate{rogueClientCert},
		ServerName:   "127.0.0.1",
	})))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = rogueConn.Close() })
	if _, err := turingv1.NewHealthServiceClient(rogueConn).Check(bearerCtx(integrationClientKey), &turingv1.HealthCheckRequest{}); err == nil {
		t.Fatal("mTLS server accepted peer with rogue client certificate")
	}

	// 3. Trusted mTLS peer connects...
	mtlsConn, err := grpc.NewClient(mtlsAddr, grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{
		MinVersion:   tls.VersionTLS13,
		RootCAs:      serverCA.certPool(t),
		Certificates: []tls.Certificate{validClientCert},
		ServerName:   "127.0.0.1",
	})))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = mtlsConn.Close() })

	healthClient := turingv1.NewHealthServiceClient(mtlsConn)
	deviceClient := turingv1.NewDeviceServiceClient(mtlsConn)

	// ...still gets ZERO access without a valid bearer credential.
	if _, err := healthClient.Check(context.Background(), &turingv1.HealthCheckRequest{}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("mTLS client without bearer token = %v, want Unauthenticated", err)
	}

	// ...pairs and authenticates with its paired device token over mTLS.
	ch, err := deviceClient.CreatePairingChallenge(bearerCtx(integrationClientKey), &turingv1.CreatePairingChallengeRequest{
		DisplayName: "mTLS Device",
		Scopes:      []turingv1.DeviceScope{turingv1.DeviceScope_DEVICE_SCOPE_READ},
	})
	if err != nil {
		t.Fatalf("mTLS CreatePairingChallenge: %v", err)
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	paired, err := deviceClient.CompletePairing(context.Background(), &turingv1.CompletePairingRequest{
		ChallengeId: ch.GetChallengeId(),
		PairingCode: ch.GetPairingCode(),
		PublicKey:   pub,
		Signature:   signPairingTranscript(ch.GetChallengeId(), ch.GetChallengeNonce(), pub, priv),
	})
	if err != nil {
		t.Fatalf("mTLS CompletePairing: %v", err)
	}
	if res, err := healthClient.Check(bearerCtx(paired.GetAccessToken()), &turingv1.HealthCheckRequest{}); err != nil || !res.GetOk() {
		t.Fatalf("mTLS paired device Check = %v, %v", res, err)
	}
}
