package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/blindrelay"
)

func TestKeygenWritesRestrictedFileAndRefusesOverwrite(t *testing.T) {
	outPath := filepath.Join(t.TempDir(), "hub.json")
	var stdout, stderr bytes.Buffer
	code := run(context.Background(), []string{"keygen", "--id", "hub-home", "--out", outPath}, &stdout, &stderr, nil)
	if code != 0 {
		t.Fatalf("keygen exited %d: %s", code, stderr.String())
	}
	info, err := os.Stat(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("key file mode = %04o, want 0600", perm)
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	var doc blindrelay.IdentityFile
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("unmarshal keygen output: %v", err)
	}
	if doc.ID != "hub-home" || doc.Ed25519Public == "" || doc.Ed25519Private == "" || doc.X25519Public == "" || doc.X25519Private == "" {
		t.Fatalf("incomplete keygen output: %+v", doc)
	}
	if _, err := blindrelay.ParseEd25519PublicKey(doc.Ed25519Public); err != nil {
		t.Fatalf("ParseEd25519PublicKey: %v", err)
	}

	// Refuses silently clobbering an existing key file.
	stdout.Reset()
	stderr.Reset()
	if code := run(context.Background(), []string{"keygen", "--id", "hub-home", "--out", outPath}, &stdout, &stderr, nil); code == 0 {
		t.Fatalf("expected overwrite refusal, got exit 0")
	}
}

func TestServeValidationRefusesUnsafeBindingsAndUnknownCommands(t *testing.T) {
	hub, _ := blindrelay.GenerateIdentity("hub-home")
	hubPub := base64.StdEncoding.EncodeToString(hub.SignPub)

	var stdout, stderr bytes.Buffer
	if code := run(context.Background(), []string{"bogus"}, &stdout, &stderr, nil); code != 2 {
		t.Fatalf("unknown subcommand exit = %d, want 2", code)
	}

	stderr.Reset()
	if code := run(context.Background(), []string{
		"serve", "--listen", "0.0.0.0:3004", "--hub-id", "hub-home", "--hub-ed25519-pub", hubPub,
	}, &stdout, &stderr, nil); code != 2 || !strings.Contains(stderr.String(), "refusing plaintext HTTP") {
		t.Fatalf("non-loopback plaintext exit = %d stderr=%q, want 2 with TLS refusal", code, stderr.String())
	}

	stderr.Reset()
	if code := run(context.Background(), []string{
		"serve", "--hub-id", "hub-home", "--hub-ed25519-pub", hubPub, "--tls-cert", "/tmp/only-cert.pem",
	}, &stdout, &stderr, nil); code != 2 || !strings.Contains(stderr.String(), "must be configured together") {
		t.Fatalf("half-TLS exit = %d stderr=%q, want 2", code, stderr.String())
	}
}

func TestServeEndToEndLoopbackRoundTripAndCleanShutdown(t *testing.T) {
	hub, err := blindrelay.GenerateIdentity("hub-home")
	if err != nil {
		t.Fatal(err)
	}
	peer, err := blindrelay.GenerateIdentity("phone-1")
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	addrCh := make(chan string, 1)
	doneCh := make(chan int, 1)
	var stdout, stderr bytes.Buffer
	go func() {
		code := run(ctx, []string{
			"serve",
			"--listen", "127.0.0.1:0",
			"--hub-id", hub.ID,
			"--hub-ed25519-pub", base64.StdEncoding.EncodeToString(hub.SignPub),
			"--peer", peer.ID + "=" + base64.StdEncoding.EncodeToString(peer.SignPub),
			"--sweep-interval", "50ms",
		}, &stdout, &stderr, func(addr net.Addr) {
			addrCh <- addr.String()
		})
		doneCh <- code
	}()

	var listenAddr string
	select {
	case listenAddr = <-addrCh:
	case code := <-doneCh:
		t.Fatalf("turing-relay exited prematurely with %d: %s", code, stderr.String())
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for turing-relay to listen")
	}

	baseURL := "http://" + listenAddr
	peerClient, err := blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               baseURL,
		Identity:              peer,
		AllowInsecureLoopback: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	hubClient, err := blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               baseURL,
		Identity:              hub,
		AllowInsecureLoopback: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := peerClient.Send(ctx, hub.Public(), []byte("hello through turing-relay"), 30*time.Second); err != nil {
		t.Fatalf("peer Send: %v", err)
	}
	msgs, err := hubClient.Receive(ctx, map[string]blindrelay.PublicIdentity{peer.ID: peer.Public()}, 10)
	if err != nil || len(msgs) != 1 || string(msgs[0].Plaintext) != "hello through turing-relay" {
		t.Fatalf("hub Receive = (%+v, %v)", msgs, err)
	}

	cancel()
	select {
	case code := <-doneCh:
		if code != 0 {
			t.Fatalf("shutdown exit = %d, want 0 (stderr=%s)", code, stderr.String())
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for turing-relay shutdown")
	}
}

func TestRevocationStatePersistsAcrossRestartsAndCLIOperatorSubcommands(t *testing.T) {
	dir := t.TempDir()
	hubKeyFile := filepath.Join(dir, "hub.json")
	peerKeyFile := filepath.Join(dir, "peer.json")
	revStateFile := filepath.Join(dir, "revocations.json")

	var stdout, stderr bytes.Buffer
	if code := run(context.Background(), []string{"keygen", "--id", "hub-home", "--out", hubKeyFile}, &stdout, &stderr, nil); code != 0 {
		t.Fatalf("hub keygen failed (%d): %s", code, stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := run(context.Background(), []string{"keygen", "--id", "phone-1", "--out", peerKeyFile}, &stdout, &stderr, nil); code != 0 {
		t.Fatalf("peer keygen failed (%d): %s", code, stderr.String())
	}

	hubID, err := blindrelay.LoadIdentityFile(hubKeyFile)
	if err != nil {
		t.Fatalf("LoadIdentityFile(hub): %v", err)
	}
	peerID, err := blindrelay.LoadIdentityFile(peerKeyFile)
	if err != nil {
		t.Fatalf("LoadIdentityFile(peer): %v", err)
	}
	hubPub := base64.StdEncoding.EncodeToString(hubID.SignPub)
	peerPub := base64.StdEncoding.EncodeToString(peerID.SignPub)

	// Start relay #1 with --revocation-state.
	ctx1, cancel1 := context.WithCancel(context.Background())
	addrCh1 := make(chan string, 1)
	doneCh1 := make(chan int, 1)
	var srvOut1, srvErr1 bytes.Buffer
	go func() {
		doneCh1 <- run(ctx1, []string{
			"serve",
			"--listen", "127.0.0.1:0",
			"--hub-id", hubID.ID,
			"--hub-ed25519-pub", hubPub,
			"--revocation-state", revStateFile,
		}, &srvOut1, &srvErr1, func(a net.Addr) { addrCh1 <- a.String() })
	}()
	addr1 := <-addrCh1
	relayURL := "http://" + addr1

	// Use CLI subcommands: register-peer, status, revoke-peer!
	stdout.Reset()
	stderr.Reset()
	futureExp := time.Now().UTC().Add(time.Hour).Format(time.RFC3339)
	if code := run(context.Background(), []string{
		"register-peer", "--relay", relayURL, "--hub-key-file", hubKeyFile,
		"--peer-id", peerID.ID, "--peer-ed25519-pub", peerPub, "--expires-at", futureExp,
		"--allow-insecure-loopback",
	}, &stdout, &stderr, nil); code != 0 {
		t.Fatalf("register-peer failed (%d): %s", code, stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run(context.Background(), []string{
		"status", "--relay", relayURL, "--hub-key-file", hubKeyFile, "--allow-insecure-loopback",
	}, &stdout, &stderr, nil); code != 0 || !strings.Contains(stdout.String(), `"active_peers": 1`) {
		t.Fatalf("status = (%d, %q, %q)", code, stdout.String(), stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run(context.Background(), []string{
		"revoke-peer", "--relay", relayURL, "--hub-key-file", hubKeyFile,
		"--peer-id", peerID.ID, "--allow-insecure-loopback",
	}, &stdout, &stderr, nil); code != 0 || !strings.Contains(stdout.String(), `"revoked"`) {
		t.Fatalf("revoke-peer = (%d, %q, %q)", code, stdout.String(), stderr.String())
	}

	// Shut down relay #1 cleanly.
	cancel1()
	if code := <-doneCh1; code != 0 {
		t.Fatalf("relay #1 exit = %d: %s", code, srvErr1.String())
	}

	// Restart relay #2 with the SAME --revocation-state and the revoked --peer flag: MUST FAIL CLOSED!
	var srvOut2, srvErr2 bytes.Buffer
	code2 := run(context.Background(), []string{
		"serve",
		"--listen", "127.0.0.1:0",
		"--hub-id", hubID.ID,
		"--hub-ed25519-pub", hubPub,
		"--revocation-state", revStateFile,
		"--peer", peerID.ID + "=" + peerPub,
	}, &srvOut2, &srvErr2, nil)
	if code2 != 2 || !strings.Contains(srvErr2.String(), "previously revoked") {
		t.Fatalf("restart with revoked --peer = (%d, %q), want exit 2 refusing revoked peer", code2, srvErr2.String())
	}
}
