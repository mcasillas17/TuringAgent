package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/blindrelay"
)

func TestWebhookIngressCLIEndToEndWhatsApp(t *testing.T) {
	dir := t.TempDir()

	hubKeyPath := filepath.Join(dir, "hub.json")
	hubPubPath := filepath.Join(dir, "hub-pub.json")
	peerKeyPath := filepath.Join(dir, "ingress.json")
	secretPath := filepath.Join(dir, "wa-secret")
	verifyPath := filepath.Join(dir, "wa-verify")

	var out, errBuf bytes.Buffer
	if code := run(context.Background(), []string{"keygen", "--id", "hub-home", "--out", hubKeyPath}, &out, &errBuf, nil); code != 0 {
		t.Fatalf("keygen hub = %d: %s", code, errBuf.String())
	}
	if code := run(context.Background(), []string{"export-pub", "--in", hubKeyPath, "--out", hubPubPath}, &out, &errBuf, nil); code != 0 {
		t.Fatalf("export-pub hub = %d: %s", code, errBuf.String())
	}
	if code := run(context.Background(), []string{"keygen", "--id", "edge-webhook", "--out", peerKeyPath}, &out, &errBuf, nil); code != 0 {
		t.Fatalf("keygen peer = %d: %s", code, errBuf.String())
	}
	if err := os.WriteFile(secretPath, []byte("meta-secret-cli-test-1234\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(verifyPath, []byte("meta-verify-cli-test-5678\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	hubID, err := blindrelay.LoadIdentityFile(hubKeyPath)
	if err != nil {
		t.Fatal(err)
	}
	peerID, err := blindrelay.LoadIdentityFile(peerKeyPath)
	if err != nil {
		t.Fatal(err)
	}

	store, err := blindrelay.NewStore(blindrelay.StoreConfig{
		HubID:      hubID.ID,
		HubSignPub: hubID.SignPub,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.RegisterPeer(peerID.ID, peerID.SignPub, nil); err != nil {
		t.Fatal(err)
	}
	relaySrv := httptest.NewServer(blindrelay.NewServer(store, blindrelay.ServerOptions{}).Handler())
	t.Cleanup(relaySrv.Close)

	// Non-loopback plaintext HTTP must fail closed without TLS or explicit override.
	errBuf.Reset()
	if code := run(context.Background(), []string{
		"webhook-ingress",
		"--listen", "0.0.0.0:3006",
		"--relay", relaySrv.URL,
		"--peer-key-file", peerKeyPath,
		"--hub-pub-file", hubPubPath,
		"--whatsapp",
		"--whatsapp-app-secret-file", secretPath,
		"--whatsapp-verify-token-file", verifyPath,
		"--allow-insecure-loopback",
	}, &out, &errBuf, nil); code != 2 {
		t.Fatalf("non-loopback plaintext exit code = %d, want 2 (%s)", code, errBuf.String())
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	addrCh := make(chan net.Addr, 1)
	doneCh := make(chan int, 1)
	go func() {
		var runOut, runErr bytes.Buffer
		doneCh <- run(ctx, []string{
			"webhook-ingress",
			"--listen", "127.0.0.1:0",
			"--relay", relaySrv.URL,
			"--peer-key-file", peerKeyPath,
			"--hub-pub-file", hubPubPath,
			"--whatsapp",
			"--whatsapp-app-secret-file", secretPath,
			"--whatsapp-verify-token-file", verifyPath,
			"--allow-insecure-loopback",
		}, &runOut, &runErr, func(addr net.Addr) {
			addrCh <- addr
		})
	}()

	var listenAddr string
	select {
	case addr := <-addrCh:
		listenAddr = addr.String()
	case <-time.After(5 * time.Second):
		t.Fatal("webhook-ingress did not start listening")
	}

	// Verify Meta challenge handshake.
	resp, err := http.Get("http://" + listenAddr + "/webhooks/whatsapp?hub.mode=subscribe&hub.verify_token=meta-verify-cli-test-5678&hub.challenge=chal_999")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("challenge status = %d, want 200", resp.StatusCode)
	}

	// Post signed WhatsApp webhook and confirm hub receives decrypted payload.
	body := []byte(`{"object":"whatsapp_business_account","entry":[{"id":"cli-entry"}]}`)
	req, err := http.NewRequest(http.MethodPost, "http://"+listenAddr+"/webhooks/whatsapp", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Hub-Signature-256", blindrelay.SignWhatsAppPayload("meta-secret-cli-test-1234", body))
	postResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var ack map[string]string
	_ = json.NewDecoder(postResp.Body).Decode(&ack)
	_ = postResp.Body.Close()
	if postResp.StatusCode != http.StatusOK || ack["status"] != "accepted" {
		t.Fatalf("POST webhook = %d %+v", postResp.StatusCode, ack)
	}

	hubClient, err := blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               relaySrv.URL,
		Identity:              hubID,
		AllowInsecureLoopback: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	msgs, err := hubClient.Receive(context.Background(), map[string]blindrelay.PublicIdentity{
		peerID.ID: peerID.Public(),
	}, 4)
	if err != nil || len(msgs) != 1 {
		t.Fatalf("hub Receive = %d err=%v, want 1", len(msgs), err)
	}
	env, err := blindrelay.DecodeTunnelEnvelope(msgs[0].Plaintext, blindrelay.DefaultMaxPayloadBytes)
	if err != nil || env.Request.Target != blindrelay.TunnelTargetWebhook || env.Request.Path != "/webhooks/whatsapp" {
		t.Fatalf("decoded envelope = %+v err=%v", env, err)
	}

	cancel()
	if code := <-doneCh; code != 0 {
		t.Fatalf("webhook-ingress shutdown code = %d, want 0", code)
	}
}
