package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/blindrelay"
)

func TestEdgeProxyValidationRefusesUnsafeBindingsAndBadConfig(t *testing.T) {
	dir := t.TempDir()
	hubFile := filepath.Join(dir, "hub.json")
	hubPubFile := filepath.Join(dir, "hub-pub.json")
	peerFile := filepath.Join(dir, "peer.json")

	var out, errBuf bytes.Buffer
	if code := run(context.Background(), []string{"keygen", "--id", "hub-home", "--out", hubFile}, &out, &errBuf, nil); code != 0 {
		t.Fatalf("hub keygen: %s", errBuf.String())
	}
	hubID, err := blindrelay.LoadIdentityFile(hubFile)
	if err != nil {
		t.Fatal(err)
	}
	hubPubDoc, _ := hubID.ExportJSON(false)
	rawHubPub, _ := json.Marshal(hubPubDoc)
	if err := os.WriteFile(hubPubFile, rawHubPub, 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	if code := run(context.Background(), []string{"keygen", "--id", "edge-1", "--out", peerFile}, &out, &errBuf, nil); code != 0 {
		t.Fatalf("peer keygen: %s", errBuf.String())
	}

	// Non-loopback plaintext refused.
	errBuf.Reset()
	if code := run(context.Background(), []string{
		"edge-proxy",
		"--listen", "0.0.0.0:3005",
		"--relay", "https://relay.example.com",
		"--peer-key-file", peerFile,
		"--hub-pub-file", hubPubFile,
	}, &out, &errBuf, nil); code != 2 || !strings.Contains(errBuf.String(), "refusing plaintext HTTP") {
		t.Fatalf("non-loopback plaintext = (%d, %q), want 2", code, errBuf.String())
	}

	// Same identity for peer and hub refused.
	errBuf.Reset()
	if code := run(context.Background(), []string{
		"edge-proxy",
		"--relay", "https://relay.example.com",
		"--peer-key-file", hubFile,
		"--hub-pub-file", hubPubFile,
	}, &out, &errBuf, nil); code != 2 || !strings.Contains(errBuf.String(), "must be distinct") {
		t.Fatalf("identical peer/hub = (%d, %q), want 2", code, errBuf.String())
	}

	// Passing a private identity file as --hub-pub-file MUST be refused fail-closed!
	errBuf.Reset()
	if code := run(context.Background(), []string{
		"edge-proxy",
		"--relay", "https://relay.example.com",
		"--peer-key-file", peerFile,
		"--hub-pub-file", hubFile,
	}, &out, &errBuf, nil); code != 2 || !strings.Contains(errBuf.String(), "private keys") {
		t.Fatalf("private file as --hub-pub-file = (%d, %q), want 2 refusing private keys", code, errBuf.String())
	}

	// export-pub produces a valid public-only bundle with zero private key fields.
	exportedPub := filepath.Join(dir, "exported-hub-pub.json")
	out.Reset()
	errBuf.Reset()
	if code := run(context.Background(), []string{"export-pub", "--in", hubFile, "--out", exportedPub}, &out, &errBuf, nil); code != 0 {
		t.Fatalf("export-pub exited %d: %s", code, errBuf.String())
	}
	rawExported, err := os.ReadFile(exportedPub)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rawExported), "private") {
		t.Fatalf("export-pub leaked private key field: %s", string(rawExported))
	}
	if loaded, err := blindrelay.LoadPublicIdentityFile(exportedPub); err != nil || loaded.ID != "hub-home" {
		t.Fatalf("LoadPublicIdentityFile(exported) = (%+v, %v)", loaded, err)
	}

	// Useless below-minimum --max-payload-bytes (4096) is refused.
	errBuf.Reset()
	if code := run(context.Background(), []string{
		"edge-proxy",
		"--relay", "https://relay.example.com",
		"--peer-key-file", peerFile,
		"--hub-pub-file", exportedPub,
		"--max-payload-bytes", "4096",
	}, &out, &errBuf, nil); code != 2 || !strings.Contains(errBuf.String(), "--max-payload-bytes") {
		t.Fatalf("4096 max-payload-bytes = (%d, %q), want 2", code, errBuf.String())
	}

	// Invalid target refused.
	errBuf.Reset()
	if code := run(context.Background(), []string{
		"edge-proxy",
		"--relay", "https://relay.example.com",
		"--peer-key-file", peerFile,
		"--hub-pub-file", hubPubFile,
		"--target", "grpc",
	}, &out, &errBuf, nil); code != 2 || !strings.Contains(errBuf.String(), "mcp, a2a, or both") {
		t.Fatalf("invalid target = (%d, %q), want 2", code, errBuf.String())
	}
}

func TestEdgeProxyEndToEndTranslatesHTTPToBlindRelayAndEnforcesBounds(t *testing.T) {
	dir := t.TempDir()
	hubFile := filepath.Join(dir, "hub.json")
	hubPubFile := filepath.Join(dir, "hub-pub.json")
	peerFile := filepath.Join(dir, "edge.json")

	var out, errBuf bytes.Buffer
	if code := run(context.Background(), []string{"keygen", "--id", "hub-home", "--out", hubFile}, &out, &errBuf, nil); code != 0 {
		t.Fatalf("hub keygen: %s", errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := run(context.Background(), []string{"keygen", "--id", "edge-1", "--out", peerFile}, &out, &errBuf, nil); code != 0 {
		t.Fatalf("peer keygen: %s", errBuf.String())
	}
	hubID, err := blindrelay.LoadIdentityFile(hubFile)
	if err != nil {
		t.Fatal(err)
	}
	peerID, err := blindrelay.LoadIdentityFile(peerFile)
	if err != nil {
		t.Fatal(err)
	}
	hubPubDoc, _ := hubID.ExportJSON(false)
	rawHubPub, _ := json.Marshal(hubPubDoc)
	if err := os.WriteFile(hubPubFile, rawHubPub, 0o600); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 1. Start blind relay server.
	relayAddrCh := make(chan string, 1)
	relayDoneCh := make(chan int, 1)
	var relayOut, relayErr bytes.Buffer
	go func() {
		relayDoneCh <- run(ctx, []string{
			"serve",
			"--listen", "127.0.0.1:0",
			"--hub-id", hubID.ID,
			"--hub-ed25519-pub", base64.StdEncoding.EncodeToString(hubID.SignPub),
			"--peer", peerID.ID + "=" + base64.StdEncoding.EncodeToString(peerID.SignPub),
		}, &relayOut, &relayErr, func(a net.Addr) { relayAddrCh <- a.String() })
	}()
	relayURL := "http://" + <-relayAddrCh

	// 2. Start edge-proxy pointing at the blind relay.
	edgeAddrCh := make(chan string, 1)
	edgeDoneCh := make(chan int, 1)
	var edgeOut, edgeErr bytes.Buffer
	go func() {
		edgeDoneCh <- run(ctx, []string{
			"edge-proxy",
			"--listen", "127.0.0.1:0",
			"--relay", relayURL,
			"--peer-key-file", peerFile,
			"--hub-pub-file", hubPubFile,
			"--target", "both",
			"--poll-interval", "25ms",
			"--request-timeout", "5s",
			"--allow-insecure-loopback",
		}, &edgeOut, &edgeErr, func(a net.Addr) { edgeAddrCh <- a.String() })
	}()
	edgeURL := "http://" + <-edgeAddrCh

	// 3. Simulated home hub polling the blind relay and answering one MCP request.
	hubClient, err := blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               relayURL,
		Identity:              hubID,
		AllowInsecureLoopback: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	hubDone := make(chan struct{})
	go func() {
		defer close(hubDone)
		allowed := map[string]blindrelay.PublicIdentity{peerID.ID: peerID.Public()}
		for ctx.Err() == nil {
			msgs, _ := hubClient.Receive(ctx, allowed, 8)
			for _, m := range msgs {
				env, err := blindrelay.DecodeTunnelEnvelope(m.Plaintext, blindrelay.DefaultMaxPayloadBytes)
				if err != nil || env.Request == nil {
					continue
				}
				respBody := `{"jsonrpc":"2.0","id":1,"result":{"echo_auth":"` + env.Request.Headers["Authorization"][0] + `","target":"` + env.Request.Target + `"}}`
				encoded, err := blindrelay.EncodeTunnelResponse(blindrelay.TunnelResponse{
					RequestID:  env.Request.RequestID,
					Target:     env.Request.Target,
					StatusCode: http.StatusOK,
					Headers: map[string][]string{
						"Content-Type":         {"application/json"},
						"Mcp-Protocol-Version": {"2026-07-28"},
					},
					Body: []byte(respBody),
				}, blindrelay.DefaultMaxPayloadBytes)
				if err != nil {
					continue
				}
				_, _ = hubClient.Send(ctx, peerID.Public(), encoded, 30*time.Second)
			}
			time.Sleep(25 * time.Millisecond)
		}
	}()

	// 4. Send an allowed MCP request through edge-proxy.
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, edgeURL+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer tmcp_edge_token")
	req.Header.Set("X-Forwarded-For", "10.0.0.1")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST /mcp through edge-proxy: %v", err)
	}
	rawResp, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, body = %s", resp.StatusCode, string(rawResp))
	}
	if resp.Header.Get("Mcp-Protocol-Version") != "2026-07-28" {
		t.Fatalf("Mcp-Protocol-Version = %q, want 2026-07-28", resp.Header.Get("Mcp-Protocol-Version"))
	}
	if !strings.Contains(string(rawResp), `"echo_auth":"Bearer tmcp_edge_token"`) {
		t.Fatalf("unexpected response body: %s", string(rawResp))
	}

	// 5. Disallowed path is rejected at the edge immediately.
	badResp, err := http.Get(edgeURL + "/admin/secret")
	if err != nil {
		t.Fatal(err)
	}
	_ = badResp.Body.Close()
	if badResp.StatusCode != http.StatusNotFound {
		t.Fatalf("disallowed path status = %d, want 404", badResp.StatusCode)
	}

	// 6. Healthz reports healthy metadata-only JSON once connected.
	hzResp, err := http.Get(edgeURL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	hzBody, _ := io.ReadAll(hzResp.Body)
	_ = hzResp.Body.Close()
	if hzResp.StatusCode != http.StatusOK || !strings.Contains(string(hzBody), `"status":"ok"`) {
		t.Fatalf("healthz = (%d, %s)", hzResp.StatusCode, string(hzBody))
	}

	cancel()
	<-hubDone
	if code := <-edgeDoneCh; code != 0 {
		t.Fatalf("edge-proxy exit = %d: %s", code, edgeErr.String())
	}
	if code := <-relayDoneCh; code != 0 {
		t.Fatalf("relay exit = %d: %s", code, relayErr.String())
	}
}

func TestEdgeProxyBoundsErrorStatusesHealthzAndRealBridgeOAuthHeaders(t *testing.T) {
	dir := t.TempDir()
	hubFile := filepath.Join(dir, "hub.json")
	hubPubFile := filepath.Join(dir, "hub-pub.json")
	peerFile := filepath.Join(dir, "edge.json")

	var out, errBuf bytes.Buffer
	if code := run(context.Background(), []string{"keygen", "--id", "hub-home", "--out", hubFile}, &out, &errBuf, nil); code != 0 {
		t.Fatalf("hub keygen: %s", errBuf.String())
	}
	if code := run(context.Background(), []string{"export-pub", "--in", hubFile, "--out", hubPubFile}, &out, &errBuf, nil); code != 0 {
		t.Fatalf("export-pub: %s", errBuf.String())
	}
	if code := run(context.Background(), []string{"keygen", "--id", "edge-1", "--out", peerFile}, &out, &errBuf, nil); code != 0 {
		t.Fatalf("peer keygen: %s", errBuf.String())
	}
	hubID, _ := blindrelay.LoadIdentityFile(hubFile)
	peerID, _ := blindrelay.LoadIdentityFile(peerFile)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start relay WITHOUT registering edge-1 yet -> edge /healthz MUST report 503!
	relayAddrCh := make(chan string, 1)
	relayDoneCh := make(chan int, 1)
	var relayOut, relayErr bytes.Buffer
	go func() {
		relayDoneCh <- run(ctx, []string{
			"serve",
			"--listen", "127.0.0.1:0",
			"--hub-id", hubID.ID,
			"--hub-ed25519-pub", base64.StdEncoding.EncodeToString(hubID.SignPub),
		}, &relayOut, &relayErr, func(a net.Addr) { relayAddrCh <- a.String() })
	}()
	relayURL := "http://" + <-relayAddrCh

	edgeAddrCh := make(chan string, 1)
	edgeDoneCh := make(chan int, 1)
	var edgeOut, edgeErr bytes.Buffer
	go func() {
		edgeDoneCh <- run(ctx, []string{
			"edge-proxy",
			"--listen", "127.0.0.1:0",
			"--relay", relayURL,
			"--peer-key-file", peerFile,
			"--hub-pub-file", hubPubFile,
			"--target", "mcp",
			"--poll-interval", "25ms",
			"--request-timeout", "1s",
			"--max-payload-bytes", "16384",
			"--max-inflight", "1",
			"--allow-insecure-loopback",
		}, &edgeOut, &edgeErr, func(a net.Addr) { edgeAddrCh <- a.String() })
	}()
	edgeURL := "http://" + <-edgeAddrCh

	// 1. Unregistered edge peer -> /healthz MUST return 503 (never 200 ok!).
	hzUnreg, err := http.Get(edgeURL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	_ = hzUnreg.Body.Close()
	if hzUnreg.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("unregistered edge /healthz = %d, want 503", hzUnreg.StatusCode)
	}

	// 2. Register edge-1 via hub client and run a hub responder emitting OAuth
	//    Location + Set-Cookie headers, holding "Bearer hold" past timeout, and
	//    verifying expired envelopes never execute.
	hubClient, err := blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               relayURL,
		Identity:              hubID,
		AllowInsecureLoopback: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := hubClient.RegisterPeer(ctx, peerID.ID, peerID.SignPub, nil); err != nil {
		t.Fatalf("hub RegisterPeer: %v", err)
	}

	blockSlow := make(chan struct{})
	slowEntered := make(chan struct{}, 1)
	hubDone := make(chan struct{})
	go func() {
		defer close(hubDone)
		allowed := map[string]blindrelay.PublicIdentity{peerID.ID: peerID.Public()}
		for ctx.Err() == nil {
			msgs, _ := hubClient.Receive(ctx, allowed, 8)
			for _, m := range msgs {
				env, err := blindrelay.DecodeTunnelEnvelope(m.Plaintext, blindrelay.MinTunnelPayloadBytes)
				if err != nil || env.Request == nil {
					continue
				}
				req := env.Request
				if req.Path == "/oauth/authorize?response_type=code&client_id=c1" {
					enc, _ := blindrelay.EncodeTunnelResponse(blindrelay.TunnelResponse{
						RequestID:  req.RequestID,
						Target:     req.Target,
						StatusCode: http.StatusFound,
						Headers: map[string][]string{
							"Set-Cookie": {"turing_mcp_oauth=tok123; Path=/oauth; HttpOnly"},
							"Location":   {"https://claude.ai/api/mcp/auth_callback?code=abc"},
						},
					}, blindrelay.MinTunnelPayloadBytes)
					_, _ = hubClient.Send(ctx, peerID.Public(), enc, 30*time.Second)
					continue
				}
				if len(req.Headers["Authorization"]) > 0 && req.Headers["Authorization"][0] == "Bearer hold" {
					// Verify edge capped envelope TTL to <= requestTimeout (+1s rounding).
					if ttlSec := m.ExpiresAtUnix - m.CreatedAtUnix; ttlSec > 2 {
						t.Errorf("edge did not cap envelope TTL to request-timeout 1s: got %ds", ttlSec)
					}
					slowEntered <- struct{}{}
					<-blockSlow
					continue
				}
				enc, _ := blindrelay.EncodeTunnelResponse(blindrelay.TunnelResponse{
					RequestID:  req.RequestID,
					Target:     req.Target,
					StatusCode: http.StatusOK,
					Headers:    map[string][]string{"Content-Type": {"application/json"}},
					Body:       []byte(`{"ok":true}`),
				}, blindrelay.MinTunnelPayloadBytes)
				_, _ = hubClient.Send(ctx, peerID.Public(), enc, 30*time.Second)
			}
			time.Sleep(25 * time.Millisecond)
		}
	}()
	defer func() {
		close(blockSlow)
		<-hubDone
	}()

	// Wait for edge-1 registration + edge /healthz to become 200 ok.
	noRedirectClient := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	ready := false
	for deadline := time.Now().Add(4 * time.Second); time.Now().Before(deadline); {
		resp, err := noRedirectClient.Get(edgeURL + "/healthz")
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				ready = true
				break
			}
		}
		time.Sleep(30 * time.Millisecond)
	}
	if !ready {
		t.Fatal("edge /healthz never transitioned to 200 ok after hub registered peer")
	}

	// 3. Real edge-proxy -> relay -> relaybridge.Bridge preserves OAuth 302 Location + Set-Cookie!
	oauthResp, err := noRedirectClient.Get(edgeURL + "/oauth/authorize?response_type=code&client_id=c1")
	if err != nil {
		t.Fatal(err)
	}
	_ = oauthResp.Body.Close()
	if oauthResp.StatusCode != http.StatusFound ||
		oauthResp.Header.Get("Location") != "https://claude.ai/api/mcp/auth_callback?code=abc" ||
		!strings.Contains(oauthResp.Header.Get("Set-Cookie"), "turing_mcp_oauth=tok123") {
		t.Fatalf("OAuth response through real bridge = (%d, loc=%q, cookie=%q)",
			oauthResp.StatusCode, oauthResp.Header.Get("Location"), oauthResp.Header.Get("Set-Cookie"))
	}

	// 4. Oversized request body (> MaxTunnelBodyBytes(16384)) returns 413 payload_too_large.
	bigResp, err := noRedirectClient.Post(edgeURL+"/mcp", "application/json", strings.NewReader(strings.Repeat("A", 15000)))
	if err != nil {
		t.Fatal(err)
	}
	_ = bigResp.Body.Close()
	if bigResp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized POST /mcp = %d, want 413", bigResp.StatusCode)
	}

	// 5. Saturation (--max-inflight 1) returns 503 edge_busy, and held request times out with 504 hub_timeout!
	holdDone := make(chan int, 1)
	go func() {
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, edgeURL+"/mcp", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer hold")
		r, err := noRedirectClient.Do(req)
		if err != nil {
			holdDone <- 0
			return
		}
		_ = r.Body.Close()
		holdDone <- r.StatusCode
	}()
	select {
	case <-slowEntered:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for slow request to enter hub")
	}
	busyResp, err := noRedirectClient.Post(edgeURL+"/mcp", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	_ = busyResp.Body.Close()
	if busyResp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("over max-inflight status = %d, want 503", busyResp.StatusCode)
	}
	if holdStatus := <-holdDone; holdStatus != http.StatusGatewayTimeout {
		t.Fatalf("timed-out request status = %d, want 504", holdStatus)
	}

	// 6. Revoking edge-1 makes subsequent requests return 503 relay_peer_revoked!
	if _, err := hubClient.RevokePeer(ctx, peerID.ID); err != nil {
		t.Fatalf("RevokePeer: %v", err)
	}
	revResp, err := noRedirectClient.Post(edgeURL+"/mcp", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	revBody, _ := io.ReadAll(revResp.Body)
	_ = revResp.Body.Close()
	if revResp.StatusCode != http.StatusServiceUnavailable || !strings.Contains(string(revBody), "relay_peer_revoked") {
		t.Fatalf("revoked edge response = (%d, %s), want 503 relay_peer_revoked", revResp.StatusCode, string(revBody))
	}

	cancel()
	if code := <-edgeDoneCh; code != 0 {
		t.Fatalf("edge-proxy exit = %d: %s", code, edgeErr.String())
	}
	if code := <-relayDoneCh; code != 0 {
		t.Fatalf("relay exit = %d: %s", code, relayErr.String())
	}
}
