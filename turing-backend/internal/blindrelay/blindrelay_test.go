package blindrelay

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRelayCompromiseRevealsZeroPlaintextAndDetectsTampering(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	hub, err := GenerateIdentity("hub-home")
	if err != nil {
		t.Fatal(err)
	}
	peer, err := GenerateIdentity("phone-ios-1")
	if err != nil {
		t.Fatal(err)
	}
	attacker, err := GenerateIdentity("compromised-relay")
	if err != nil {
		t.Fatal(err)
	}

	const secretPrompt = "SECRET_PROMPT_MEMORY_BELIEF_AND_API_CREDENTIAL_998877"
	env, err := SealEnvelope(peer, hub.Public(), []byte(secretPrompt), 60*time.Second, now)
	if err != nil {
		t.Fatalf("SealEnvelope: %v", err)
	}

	// 1. Wire JSON & stored ciphertext must reveal zero plaintext.
	wire, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(wire, []byte("SECRET_PROMPT")) || bytes.Contains(env.Ciphertext, []byte("CREDENTIAL")) {
		t.Fatalf("envelope leaked plaintext on the wire")
	}

	// 2. Relay store accepts opaque envelope using ONLY Ed25519 public keys (no X25519 private keys).
	store, err := NewStore(StoreConfig{
		HubID:      hub.ID,
		HubSignPub: hub.SignPub,
		Now:        func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.RegisterPeer(peer.ID, peer.SignPub, nil); err != nil {
		t.Fatal(err)
	}
	if err := store.Enqueue(peer.ID, env); err != nil {
		t.Fatalf("Enqueue: %v", err)
	}
	stored, err := store.Poll(hub.ID, 10)
	if err != nil || len(stored) != 1 {
		t.Fatalf("Poll = (%d, %v), want 1", len(stored), err)
	}

	// 3. Legitimate recipient opens cleanly.
	got, err := OpenEnvelope(hub, peer.Public(), stored[0], now.Add(10*time.Second))
	if err != nil {
		t.Fatalf("OpenEnvelope: %v", err)
	}
	if string(got) != secretPrompt {
		t.Fatalf("decrypted = %q, want %q", got, secretPrompt)
	}

	// 4. Compromised relay cannot read with its own X25519 key.
	if _, err := OpenEnvelope(attacker, peer.Public(), stored[0], now); !errors.Is(err, ErrEnvelopeRecipientMatch) {
		t.Fatalf("attacker OpenEnvelope = %v, want ErrEnvelopeRecipientMatch", err)
	}

	// 5. Compromised relay tampering with ciphertext, expiry, sender, recipient, or ephemeral key fails closed.
	t.Run("tampered ciphertext", func(t *testing.T) {
		bad := stored[0].Clone()
		bad.Ciphertext[0] ^= 0xff
		if _, err := OpenEnvelope(hub, peer.Public(), bad, now); !errors.Is(err, ErrEnvelopeSignature) {
			t.Fatalf("got %v, want ErrEnvelopeSignature", err)
		}
	})
	t.Run("extended expiry", func(t *testing.T) {
		bad := stored[0].Clone()
		bad.ExpiresAtUnix += 3600
		if _, err := OpenEnvelope(hub, peer.Public(), bad, now); !errors.Is(err, ErrEnvelopeSignature) {
			t.Fatalf("got %v, want ErrEnvelopeSignature", err)
		}
	})
	t.Run("rerouted recipient", func(t *testing.T) {
		bad := stored[0].Clone()
		bad.RecipientID = "other-hub"
		if _, err := OpenEnvelope(hub, peer.Public(), bad, now); !errors.Is(err, ErrEnvelopeRecipientMatch) {
			t.Fatalf("got %v, want ErrEnvelopeRecipientMatch", err)
		}
	})
	t.Run("ephemeral key swap", func(t *testing.T) {
		bad := stored[0].Clone()
		bad.EphemeralX25519[0] ^= 0x01
		if _, err := OpenEnvelope(hub, peer.Public(), bad, now); !errors.Is(err, ErrEnvelopeSignature) {
			t.Fatalf("got %v, want ErrEnvelopeSignature", err)
		}
	})
	t.Run("forged by relay", func(t *testing.T) {
		forged, err := SealEnvelope(attacker, hub.Public(), []byte("fake approval"), 60*time.Second, now)
		if err != nil {
			t.Fatal(err)
		}
		forged.SenderID = peer.ID
		if _, err := OpenEnvelope(hub, peer.Public(), forged, now); !errors.Is(err, ErrEnvelopeSignature) {
			t.Fatalf("got %v, want ErrEnvelopeSignature", err)
		}
	})
	t.Run("expired envelope held and replayed by relay", func(t *testing.T) {
		if _, err := OpenEnvelope(hub, peer.Public(), stored[0], now.Add(61*time.Second)); !errors.Is(err, ErrEnvelopeExpired) {
			t.Fatalf("got %v, want ErrEnvelopeExpired", err)
		}
	})
	t.Run("replay guard rejects duplicate envelope ID", func(t *testing.T) {
		guard := NewReplayGuard(8)
		if err := guard.CheckAndRecord(peer.ID, stored[0].ID, stored[0].ExpiresAtUnix, now); err != nil {
			t.Fatalf("first record: %v", err)
		}
		if err := guard.CheckAndRecord(peer.ID, stored[0].ID, stored[0].ExpiresAtUnix, now.Add(5*time.Second)); !errors.Is(err, ErrEnvelopeReplayed) {
			t.Fatalf("second record = %v, want ErrEnvelopeReplayed", err)
		}
	})
	t.Run("envelope wipe zeroes ciphertext bytes", func(t *testing.T) {
		wiped := stored[0].Clone()
		backing := wiped.Ciphertext
		wiped.Wipe()
		for i, b := range backing {
			if b != 0 {
				t.Fatalf("ciphertext byte %d not zeroed after Wipe(): %x", i, b)
			}
		}
	})
}

func TestStoreEnforcesBoundedQueuesPayloadCapsExpiryAndExplicitDelete(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }

	hub, _ := GenerateIdentity("hub-home")
	peer, _ := GenerateIdentity("peer-1")

	store, err := NewStore(StoreConfig{
		HubID:                     hub.ID,
		HubSignPub:                hub.SignPub,
		MaxQueueDepthPerRecipient: 2,
		MaxQueueDepthPerSender:    2,
		MaxPayloadBytes:           128,
		MaxTotalQueuedBytes:       200,
		MaxEnvelopeTTL:            2 * time.Minute,
		Now:                       clock,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.RegisterPeer(peer.ID, peer.SignPub, nil); err != nil {
		t.Fatal(err)
	}

	// Oversize payload rejected before queueing.
	big, err := SealEnvelope(peer, hub.Public(), bytes.Repeat([]byte("A"), 200), 30*time.Second, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Enqueue(peer.ID, big); !errors.Is(err, ErrPayloadTooLarge) {
		t.Fatalf("oversize Enqueue = %v, want ErrPayloadTooLarge", err)
	}

	// TTL above MaxEnvelopeTTL rejected.
	longTTL, err := SealEnvelope(peer, hub.Public(), []byte("ok"), 10*time.Minute, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Enqueue(peer.ID, longTTL); !errors.Is(err, ErrTTLOutOfBounds) {
		t.Fatalf("excess TTL Enqueue = %v, want ErrTTLOutOfBounds", err)
	}

	// Fill queue to depth 2; 3rd fails with ErrQueueFull cleanly.
	env1, _ := SealEnvelope(peer, hub.Public(), []byte("msg-1"), 30*time.Second, now)
	env2, _ := SealEnvelope(peer, hub.Public(), []byte("msg-2"), 30*time.Second, now)
	env3, _ := SealEnvelope(peer, hub.Public(), []byte("msg-3"), 30*time.Second, now)
	if err := store.Enqueue(peer.ID, env1); err != nil {
		t.Fatalf("env1: %v", err)
	}
	if err := store.Enqueue(peer.ID, env2); err != nil {
		t.Fatalf("env2: %v", err)
	}
	if err := store.Enqueue(peer.ID, env3); !errors.Is(err, ErrQueueFull) {
		t.Fatalf("env3 = %v, want ErrQueueFull", err)
	}

	// Peer cannot delete an envelope addressed to the hub.
	if err := store.Delete(peer.ID, env1.ID); !errors.Is(err, ErrRouteForbidden) {
		t.Fatalf("peer deleting hub inbox = %v, want ErrRouteForbidden", err)
	}

	// Hub explicitly deletes env1, freeing a slot.
	if err := store.Delete(hub.ID, env1.ID); err != nil {
		t.Fatalf("hub Delete env1: %v", err)
	}
	if err := store.Enqueue(peer.ID, env3); err != nil {
		t.Fatalf("env3 after delete: %v", err)
	}

	// Advance clock past TTL: expired entries are wiped and purged automatically.
	now = now.Add(35 * time.Second)
	polled, err := store.Poll(hub.ID, 10)
	if err != nil {
		t.Fatalf("Poll after expiry: %v", err)
	}
	if len(polled) != 0 {
		t.Fatalf("expected 0 envelopes after expiry, got %d", len(polled))
	}
	st := store.Status()
	if st.TotalQueuedEnvelopes != 0 || st.TotalQueuedBytes != 0 {
		t.Fatalf("expected empty store after expiry, got %+v", st)
	}
	if st.TotalExpiredPurged != 2 || st.TotalExplicitlyDeleted != 1 {
		t.Fatalf("unexpected counters: %+v", st)
	}
}

func TestRevokedAndExpiredPeersFailClosedAndPurgeQueues(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }

	hub, _ := GenerateIdentity("hub-home")
	peer1, _ := GenerateIdentity("peer-revoke")
	peer2, _ := GenerateIdentity("peer-expire")

	store, err := NewStore(StoreConfig{
		HubID:      hub.ID,
		HubSignPub: hub.SignPub,
		Now:        clock,
	})
	if err != nil {
		t.Fatal(err)
	}
	expTime := now.Add(45 * time.Second)
	if _, err := store.RegisterPeer(peer1.ID, peer1.SignPub, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := store.RegisterPeer(peer2.ID, peer2.SignPub, &expTime); err != nil {
		t.Fatal(err)
	}

	// Queue traffic both directions for peer1.
	toHub, _ := SealEnvelope(peer1, hub.Public(), []byte("from-peer1"), 60*time.Second, now)
	toPeer, _ := SealEnvelope(hub, peer1.Public(), []byte("to-peer1"), 60*time.Second, now)
	if err := store.Enqueue(peer1.ID, toHub); err != nil {
		t.Fatal(err)
	}
	if err := store.Enqueue(hub.ID, toPeer); err != nil {
		t.Fatal(err)
	}

	// Revoke peer1: both envelopes immediately purged.
	purged, err := store.RevokePeer(peer1.ID)
	if err != nil || purged != 2 {
		t.Fatalf("RevokePeer = (%d, %v), want (2, nil)", purged, err)
	}

	// Revoked peer cannot poll or send; hub cannot send to revoked peer; key cannot be re-registered.
	if _, err := store.Poll(peer1.ID, 10); !errors.Is(err, ErrActorRevoked) {
		t.Fatalf("revoked Poll = %v, want ErrActorRevoked", err)
	}
	afterRevoke, _ := SealEnvelope(peer1, hub.Public(), []byte("blocked"), 60*time.Second, now)
	if err := store.Enqueue(peer1.ID, afterRevoke); !errors.Is(err, ErrActorRevoked) {
		t.Fatalf("revoked Enqueue = %v, want ErrActorRevoked", err)
	}
	hubToRevoked, _ := SealEnvelope(hub, peer1.Public(), []byte("blocked"), 60*time.Second, now)
	if err := store.Enqueue(hub.ID, hubToRevoked); !errors.Is(err, ErrActorRevoked) {
		t.Fatalf("hub->revoked Enqueue = %v, want ErrActorRevoked", err)
	}
	if _, err := store.RegisterPeer("peer-reincarnated", peer1.SignPub, nil); !errors.Is(err, ErrPeerAlreadyRevoked) {
		t.Fatalf("re-register revoked key = %v, want ErrPeerAlreadyRevoked", err)
	}

	// Expired peer2 fails closed after expiry.
	now = now.Add(50 * time.Second)
	if _, err := store.Poll(peer2.ID, 10); !errors.Is(err, ErrActorExpired) {
		t.Fatalf("expired peer Poll = %v, want ErrActorExpired", err)
	}
}

func TestRoundTripHubPeerDeliveryHTTPAuthAndVisibleOutageOverLoopbackTLS(t *testing.T) {
	var nowMu sync.Mutex
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time {
		nowMu.Lock()
		defer nowMu.Unlock()
		return now
	}

	hub, _ := GenerateIdentity("hub-home")
	peer, _ := GenerateIdentity("mobile-pixel")
	otherPeer, _ := GenerateIdentity("mobile-other")

	store, err := NewStore(StoreConfig{
		HubID:      hub.ID,
		HubSignPub: hub.SignPub,
		Now:        clock,
	})
	if err != nil {
		t.Fatal(err)
	}
	srv := NewServer(store, ServerOptions{Now: clock})

	var forceOutage atomic.Bool
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if forceOutage.Load() {
			writeRelayError(w, http.StatusServiceUnavailable, "relay_unavailable", "simulated outage")
			return
		}
		srv.Handler().ServeHTTP(w, r)
	}))
	defer ts.Close()

	// Refuse non-loopback HTTP URLs.
	if _, err := NewClient(ClientOptions{BaseURL: "http://relay.example.com", Identity: hub}); !errors.Is(err, ErrInsecureRelayURL) {
		t.Fatalf("expected ErrInsecureRelayURL for public http://, got %v", err)
	}

	var stateMu sync.Mutex
	var transitions []ConnectionState
	peerClient, err := NewClient(ClientOptions{
		BaseURL:         ts.URL,
		Identity:        peer,
		HTTPClient:      ts.Client(),
		MinBackoff:      10 * time.Millisecond,
		MaxBackoff:      80 * time.Millisecond,
		OutageThreshold: 2,
		Now:             clock,
		OnStateChange: func(st ClientStatus) {
			stateMu.Lock()
			transitions = append(transitions, st.State)
			stateMu.Unlock()
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	hubClient, err := NewClient(ClientOptions{
		BaseURL:    ts.URL,
		Identity:   hub,
		HTTPClient: ts.Client(),
		Now:        clock,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	// Hub registers both peers over authenticated TLS.
	if _, err := hubClient.RegisterPeer(ctx, peer.ID, peer.SignPub, nil); err != nil {
		t.Fatalf("RegisterPeer peer: %v", err)
	}
	if _, err := hubClient.RegisterPeer(ctx, otherPeer.ID, otherPeer.SignPub, nil); err != nil {
		t.Fatalf("RegisterPeer otherPeer: %v", err)
	}

	// Peer cannot send to another peer (hub-and-spoke enforced).
	if _, err := peerClient.Send(ctx, otherPeer.Public(), []byte("peer-to-peer"), 30*time.Second); err == nil {
		t.Fatalf("expected peer-to-peer Send to be rejected")
	}

	// Peer sends encrypted prompt to hub; hub receives & explicitly deletes it.
	sentEnv, err := peerClient.Send(ctx, hub.Public(), []byte("Approve deploy?"), 60*time.Second)
	if err != nil {
		t.Fatalf("peer Send: %v", err)
	}
	receivedByHub, err := hubClient.Receive(ctx, map[string]PublicIdentity{peer.ID: peer.Public()}, 10)
	if err != nil || len(receivedByHub) != 1 || string(receivedByHub[0].Plaintext) != "Approve deploy?" {
		t.Fatalf("hub Receive = (%+v, %v)", receivedByHub, err)
	}
	if receivedByHub[0].EnvelopeID != sentEnv.ID {
		t.Fatalf("envelope id mismatch: got %s want %s", receivedByHub[0].EnvelopeID, sentEnv.ID)
	}

	// Hub replies to peer; peer receives & explicitly deletes it.
	if _, err := hubClient.Send(ctx, peer.Public(), []byte("Approved in native app"), 60*time.Second); err != nil {
		t.Fatalf("hub Send: %v", err)
	}
	receivedByPeer, err := peerClient.Receive(ctx, map[string]PublicIdentity{hub.ID: hub.Public()}, 10)
	if err != nil || len(receivedByPeer) != 1 || string(receivedByPeer[0].Plaintext) != "Approved in native app" {
		t.Fatalf("peer Receive = (%+v, %v)", receivedByPeer, err)
	}

	// Relay queue is now completely empty after explicit deletion.
	st, err := hubClient.RelayStatus(ctx)
	if err != nil {
		t.Fatalf("RelayStatus: %v", err)
	}
	if st.TotalQueuedEnvelopes != 0 || st.TotalExplicitlyDeleted != 2 {
		t.Fatalf("unexpected relay status after round-trip: %+v", st)
	}

	// HTTP nonce replay & browser Origin refusal.
	rawReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/v1/status", nil)
	if err := SignHTTPRequest(rawReq, hub, nil, clock()); err != nil {
		t.Fatal(err)
	}
	resp1, err := ts.Client().Do(rawReq)
	if err != nil || resp1.StatusCode != http.StatusOK {
		t.Fatalf("first signed req = (%v, %v), want 200", resp1, err)
	}
	_ = resp1.Body.Close()

	replayReq := rawReq.Clone(ctx)
	resp2, err := ts.Client().Do(replayReq)
	if err != nil || resp2.StatusCode != http.StatusUnauthorized {
		t.Fatalf("replayed signed req = (%d, %v), want 401", resp2.StatusCode, err)
	}
	_ = resp2.Body.Close()

	originReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/healthz", nil)
	originReq.Header.Set("Origin", "https://evil.example")
	respOrigin, err := ts.Client().Do(originReq)
	if err != nil || respOrigin.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-origin request = (%d, %v), want 403", respOrigin.StatusCode, err)
	}
	_ = respOrigin.Body.Close()

	// Outage visibility: 1st failure -> degraded, 2nd failure -> outage, recovery -> connected.
	forceOutage.Store(true)
	if _, err := peerClient.Receive(ctx, map[string]PublicIdentity{hub.ID: hub.Public()}, 10); err == nil {
		t.Fatalf("expected error during outage")
	}
	if s := peerClient.Status(); s.State != StateDegraded || s.ConsecutiveFailures != 1 {
		t.Fatalf("after 1st failure = %+v, want degraded/1", s)
	}
	if _, err := peerClient.Receive(ctx, map[string]PublicIdentity{hub.ID: hub.Public()}, 10); err == nil {
		t.Fatalf("expected error during outage")
	}
	if s := peerClient.Status(); s.State != StateOutage || s.ConsecutiveFailures != 2 || s.NextRetryAt == nil {
		t.Fatalf("after 2nd failure = %+v, want outage/2 with NextRetryAt", s)
	}

	forceOutage.Store(false)
	if _, err := peerClient.Receive(ctx, map[string]PublicIdentity{hub.ID: hub.Public()}, 10); err != nil {
		t.Fatalf("recovery Receive: %v", err)
	}
	if s := peerClient.Status(); s.State != StateConnected || s.ConsecutiveFailures != 0 {
		t.Fatalf("after recovery = %+v, want connected/0", s)
	}

	// Revocation transitions client visibly to StateRevoked.
	if _, err := hubClient.RevokePeer(ctx, peer.ID); err != nil {
		t.Fatalf("RevokePeer: %v", err)
	}
	if _, err := peerClient.Receive(ctx, map[string]PublicIdentity{hub.ID: hub.Public()}, 10); err == nil {
		t.Fatalf("expected revoked peer Receive to fail")
	}
	if s := peerClient.Status(); s.State != StateRevoked || !strings.Contains(s.LastErrorCode, "revoked") {
		t.Fatalf("after revocation = %+v, want StateRevoked", s)
	}

	stateMu.Lock()
	gotTransitions := append([]ConnectionState(nil), transitions...)
	stateMu.Unlock()
	if len(gotTransitions) < 4 {
		t.Fatalf("expected full outage/recovery/revocation transitions, got %v", gotTransitions)
	}
}

func TestConcurrentHubAndPeersRaceFree(t *testing.T) {
	hub, _ := GenerateIdentity("hub-race")
	peerA, _ := GenerateIdentity("peer-a")
	peerB, _ := GenerateIdentity("peer-b")

	store, err := NewStore(StoreConfig{
		HubID:                     hub.ID,
		HubSignPub:                hub.SignPub,
		MaxQueueDepthPerRecipient: 32,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = store.RegisterPeer(peerA.ID, peerA.SignPub, nil)
	_, _ = store.RegisterPeer(peerB.ID, peerB.SignPub, nil)

	srv := NewServer(store, ServerOptions{})
	ctx, cancel := context.WithCancel(context.Background())
	srv.StartSweeper(ctx, 5*time.Millisecond)
	defer srv.StopSweeper()
	defer cancel()

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	hubClient, err := NewClient(ClientOptions{BaseURL: ts.URL, Identity: hub, AllowInsecureLoopback: true})
	if err != nil {
		t.Fatal(err)
	}
	clientA, err := NewClient(ClientOptions{BaseURL: ts.URL, Identity: peerA, AllowInsecureLoopback: true})
	if err != nil {
		t.Fatal(err)
	}
	clientB, err := NewClient(ClientOptions{BaseURL: ts.URL, Identity: peerB, AllowInsecureLoopback: true})
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	wg.Add(4)
	go func() {
		defer wg.Done()
		for i := range 20 {
			_, _ = clientA.Send(ctx, hub.Public(), []byte("msg-from-a"), 30*time.Second)
			if i == 10 {
				_, _ = hubClient.RevokePeer(ctx, peerB.ID)
			}
		}
	}()
	go func() {
		defer wg.Done()
		for range 20 {
			_, _ = clientB.Send(ctx, hub.Public(), []byte("msg-from-b"), 30*time.Second)
		}
	}()
	go func() {
		defer wg.Done()
		allowed := map[string]PublicIdentity{peerA.ID: peerA.Public(), peerB.ID: peerB.Public()}
		for range 25 {
			_, _ = hubClient.Receive(ctx, allowed, 8)
		}
	}()
	go func() {
		defer wg.Done()
		for range 20 {
			_, _ = hubClient.RelayStatus(ctx)
		}
	}()
	wg.Wait()
}

func TestHardenedSecurityInvariantsAndBounds(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }

	hub, _ := GenerateIdentity("hub-hardened")
	peerA, _ := GenerateIdentity("peer-alpha")
	peerB, _ := GenerateIdentity("peer-beta")
	peerExp, _ := GenerateIdentity("peer-expiring")

	t.Run("key alias rejected, expired peer renewable, MaxPeers counts active only", func(t *testing.T) {
		store, err := NewStore(StoreConfig{
			HubID:      hub.ID,
			HubSignPub: hub.SignPub,
			MaxPeers:   2,
			Now:        clock,
		})
		if err != nil {
			t.Fatal(err)
		}
		// Hub key cannot be registered as a peer.
		if _, err := store.RegisterPeer("hub-alias", hub.SignPub, nil); !errors.Is(err, ErrInvalidIdentity) {
			t.Fatalf("hub key alias = %v, want ErrInvalidIdentity", err)
		}
		if _, err := store.RegisterPeer(peerA.ID, peerA.SignPub, nil); err != nil {
			t.Fatal(err)
		}
		// Same peer key cannot be aliased under a second peer ID.
		if _, err := store.RegisterPeer("peer-alpha-alias", peerA.SignPub, nil); !errors.Is(err, ErrInvalidIdentity) {
			t.Fatalf("peer key alias = %v, want ErrInvalidIdentity", err)
		}
		exp1 := now.Add(30 * time.Second)
		if _, err := store.RegisterPeer(peerExp.ID, peerExp.SignPub, &exp1); err != nil {
			t.Fatal(err)
		}
		// At MaxPeers=2 active, a 3rd peer fails.
		if _, err := store.RegisterPeer(peerB.ID, peerB.SignPub, nil); !errors.Is(err, ErrPeerLimitReached) {
			t.Fatalf("3rd active peer = %v, want ErrPeerLimitReached", err)
		}
		// Once peerExp expires, it no longer occupies an active slot and peerB succeeds.
		now = now.Add(40 * time.Second)
		if _, err := store.RegisterPeer(peerB.ID, peerB.SignPub, nil); err != nil {
			t.Fatalf("peerB after peerExp expired: %v", err)
		}
		// Renewing peerExp with same key succeeds once an active slot is freed via revocation.
		if _, err := store.RevokePeer(peerB.ID); err != nil {
			t.Fatal(err)
		}
		exp2 := now.Add(60 * time.Second)
		if _, err := store.RegisterPeer(peerExp.ID, peerExp.SignPub, &exp2); err != nil {
			t.Fatalf("renew expired peerExp: %v", err)
		}
		if _, err := store.Poll(peerExp.ID, 5); err != nil {
			t.Fatalf("renewed peerExp Poll: %v", err)
		}
	})

	t.Run("global byte cap enforced with queue depth to spare", func(t *testing.T) {
		store, _ := NewStore(StoreConfig{
			HubID:                     hub.ID,
			HubSignPub:                hub.SignPub,
			MaxQueueDepthPerRecipient: 16,
			MaxQueueDepthPerSender:    16,
			MaxPayloadBytes:           128,
			MaxTotalQueuedBytes:       120,
			Now:                       clock,
		})
		_, _ = store.RegisterPeer(peerA.ID, peerA.SignPub, nil)
		e1, _ := SealEnvelope(peerA, hub.Public(), bytes.Repeat([]byte("x"), 60), 30*time.Second, now)
		e2, _ := SealEnvelope(peerA, hub.Public(), bytes.Repeat([]byte("y"), 60), 30*time.Second, now)
		if err := store.Enqueue(peerA.ID, e1); err != nil {
			t.Fatalf("e1: %v", err)
		}
		// e1 ciphertext = 60+16=76 bytes; e2 adds 76 -> 152 > 120 even though depth 1 < 16!
		if err := store.Enqueue(peerA.ID, e2); !errors.Is(err, ErrQueueFull) {
			t.Fatalf("e2 exceeding global byte cap = %v, want ErrQueueFull", err)
		}
	})

	t.Run("replay guards fail closed at capacity without evicting live entries", func(t *testing.T) {
		guard := NewPartitionedReplayGuard(4, 2)
		exp := now.Add(60 * time.Second).Unix()
		if err := guard.CheckAndRecord("peer-a", "env_1", exp, now); err != nil {
			t.Fatal(err)
		}
		if err := guard.CheckAndRecord("peer-a", "env_2", exp, now); err != nil {
			t.Fatal(err)
		}
		// Partition for peer-a is full -> fails closed, never evicts env_1!
		if err := guard.CheckAndRecord("peer-a", "env_3", exp, now); !errors.Is(err, ErrReplayCapacity) {
			t.Fatalf("peer-a 3rd entry = %v, want ErrReplayCapacity", err)
		}
		if err := guard.CheckAndRecord("peer-a", "env_1", exp, now); !errors.Is(err, ErrEnvelopeReplayed) {
			t.Fatalf("env_1 must remain protected from replay, got %v", err)
		}
		// peer-b still has its own independent partition!
		if err := guard.CheckAndRecord("peer-b", "env_b1", exp, now); err != nil {
			t.Fatalf("peer-b should not be starved by peer-a: %v", err)
		}

		nc := NewRequestNonceCache(60*time.Second, 2)
		req1, _ := http.NewRequest(http.MethodGet, "https://relay.example/v1/status", nil)
		_ = SignHTTPRequest(req1, hub, nil, now)
		lookup := func(actor string) (ed25519.PublicKey, bool, error, bool) {
			return hub.SignPub, true, nil, actor == hub.ID
		}
		if _, _, err := nc.verifyAndConsume(req1, nil, now, lookup); err != nil {
			t.Fatalf("req1: %v", err)
		}
		req2, _ := http.NewRequest(http.MethodGet, "https://relay.example/v1/status", nil)
		_ = SignHTTPRequest(req2, hub, nil, now)
		if _, _, err := nc.verifyAndConsume(req2, nil, now, lookup); err != nil {
			t.Fatalf("req2: %v", err)
		}
		req3, _ := http.NewRequest(http.MethodGet, "https://relay.example/v1/status", nil)
		_ = SignHTTPRequest(req3, hub, nil, now)
		if _, _, err := nc.verifyAndConsume(req3, nil, now, lookup); !errors.Is(err, ErrAuthReplayCapacity) {
			t.Fatalf("req3 at capacity = %v, want ErrAuthReplayCapacity", err)
		}
		// req1 nonce must still be rejected as replay (not evicted!).
		if _, _, err := nc.verifyAndConsume(req1, nil, now, lookup); !errors.Is(err, ErrAuthReplay) {
			t.Fatalf("req1 replay after capacity = %v, want ErrAuthReplay", err)
		}
	})

	t.Run("hub-only auth, signature-first probing defense, skew, body tamper, redirects, and 4xx non-outage", func(t *testing.T) {
		store, _ := NewStore(StoreConfig{
			HubID:                     hub.ID,
			HubSignPub:                hub.SignPub,
			MaxQueueDepthPerRecipient: 4,
			MaxQueueDepthPerSender:    2,
			MaxPayloadBytes:           256,
			Now:                       clock,
		})
		_, _ = store.RegisterPeer(peerA.ID, peerA.SignPub, nil)
		_, _ = store.RegisterPeer(peerB.ID, peerB.SignPub, nil)
		_, _ = store.RevokePeer(peerB.ID)

		srv := NewServer(store, ServerOptions{Now: clock})
		var redirectNext atomic.Bool
		ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if redirectNext.Load() {
				http.Redirect(w, r, "https://evil.example/steal", http.StatusFound)
				return
			}
			srv.Handler().ServeHTTP(w, r)
		}))
		defer ts.Close()

		ctx := context.Background()
		clientA, _ := NewClient(ClientOptions{BaseURL: ts.URL, Identity: peerA, HTTPClient: ts.Client(), Now: clock})

		// 1. Authenticated peer gets 403 hub_only on all 3 hub-only endpoints.
		for _, tc := range []struct {
			name   string
			method string
			path   string
			body   []byte
		}{
			{"status", http.MethodGet, "/v1/status", nil},
			{"register", http.MethodPost, "/v1/peers", []byte(`{"peer_id":"evil","ed25519_public":"` + "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=" + `"}`)},
			{"revoke", http.MethodPost, "/v1/peers/" + peerA.ID + "/revoke", nil},
		} {
			req, _ := http.NewRequestWithContext(ctx, tc.method, ts.URL+tc.path, bytes.NewReader(tc.body))
			if len(tc.body) > 0 {
				req.Header.Set("Content-Type", "application/json")
			}
			_ = SignHTTPRequest(req, peerA, tc.body, now)
			resp, err := ts.Client().Do(req)
			if err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}
			var errResp struct{ Error string }
			_ = json.NewDecoder(resp.Body).Decode(&errResp)
			_ = resp.Body.Close()
			if resp.StatusCode != http.StatusForbidden || errResp.Error != "hub_only" {
				t.Fatalf("peer calling %s = (%d, %q), want (403, hub_only)", tc.name, resp.StatusCode, errResp.Error)
			}
		}

		// 2. Unauthenticated probe with wrong signature gets identical 401 for unknown, active, and revoked actors.
		for _, probeActor := range []string{"unknown-peer", peerA.ID, peerB.ID} {
			req, _ := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/v1/envelopes/poll", nil)
			_ = SignHTTPRequest(req, peerA, nil, now)
			req.Header.Set(HeaderActor, probeActor)
			req.Header.Set(HeaderSignature, "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA==")
			resp, err := ts.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			var errResp struct {
				Error   string `json:"error"`
				Message string `json:"message"`
			}
			_ = json.NewDecoder(resp.Body).Decode(&errResp)
			_ = resp.Body.Close()
			if resp.StatusCode != http.StatusUnauthorized || errResp.Message != ErrAuthUnauthorized.Error() {
				t.Fatalf("probe %q leaked state: (%d, %+v)", probeActor, resp.StatusCode, errResp)
			}
		}

		// 3. Skewed timestamp & tampered body rejected with 401.
		skewReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/v1/envelopes/poll", nil)
		_ = SignHTTPRequest(skewReq, peerA, nil, now.Add(-5*time.Minute))
		if resp, err := ts.Client().Do(skewReq); err != nil || resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("skewed req = (%v, %v), want 401", resp, err)
		} else {
			_ = resp.Body.Close()
		}

		origBody := []byte(`{"version":1}`)
		tamperReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, ts.URL+"/v1/envelopes", bytes.NewReader([]byte(`{"version":2}`)))
		tamperReq.Header.Set("Content-Type", "application/json")
		_ = SignHTTPRequest(tamperReq, peerA, origBody, now)
		if resp, err := ts.Client().Do(tamperReq); err != nil || resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("tampered body req = (%v, %v), want 401", resp, err)
		} else {
			_ = resp.Body.Close()
		}

		// 4. Ordinary 4xx (404, 413, 429) do NOT falsely mark the relay as degraded/outage.
		if _, err := clientA.Send(ctx, hub.Public(), []byte("ok-1"), 30*time.Second); err != nil {
			t.Fatal(err)
		}
		if clientA.Status().State != StateConnected {
			t.Fatalf("expected StateConnected, got %+v", clientA.Status())
		}
		if err := clientA.Delete(ctx, "env_missing_1234"); err == nil {
			t.Fatal("expected 404 on missing delete")
		}
		if _, err := clientA.Send(ctx, hub.Public(), bytes.Repeat([]byte("Z"), 500), 30*time.Second); err == nil {
			t.Fatal("expected 413 on oversize send")
		}
		_, _ = clientA.Send(ctx, hub.Public(), []byte("ok-2"), 30*time.Second)
		if _, err := clientA.Send(ctx, hub.Public(), []byte("ok-3-over-sender-quota"), 30*time.Second); err == nil {
			t.Fatal("expected 429 on sender quota exceeded")
		}
		if st := clientA.Status(); st.State != StateConnected || st.ConsecutiveFailures != 0 {
			t.Fatalf("4xx errors falsely tripped outage: %+v", st)
		}

		// 5. Redirect refused without following.
		redirectNext.Store(true)
		if _, err := clientA.Receive(ctx, map[string]PublicIdentity{hub.ID: hub.Public()}, 4); err == nil || !strings.Contains(err.Error(), "redirect_refused") {
			t.Fatalf("expected redirect_refused, got %v", err)
		}
	})

	t.Run("poison envelopes deleted, per-sender quota protects peer B, full 256 KiB queue fits client cap, PollLoop exits on revocation", func(t *testing.T) {
		store, _ := NewStore(StoreConfig{
			HubID:                     hub.ID,
			HubSignPub:                hub.SignPub,
			MaxQueueDepthPerRecipient: 20,
			MaxQueueDepthPerSender:    16,
			MaxPayloadBytes:           HardMaxPayloadBytes,
			MaxTotalQueuedBytes:       16 * 1024 * 1024,
			Now:                       clock,
		})
		_, _ = store.RegisterPeer(peerA.ID, peerA.SignPub, nil)
		_, _ = store.RegisterPeer(peerB.ID, peerB.SignPub, nil)
		wrongKey, _ := GenerateIdentity("wrong-recipient")

		// Peer A floods 16 signed envelopes encrypted to the wrong X25519 key (poison envelopes!).
		for range 16 {
			bad, err := SealEnvelope(peerA, PublicIdentity{ID: hub.ID, SignPub: hub.SignPub, BoxPub: wrongKey.BoxPub}, []byte("poison"), 60*time.Second, now)
			if err != nil {
				t.Fatal(err)
			}
			if err := store.Enqueue(peerA.ID, bad); err != nil {
				t.Fatalf("enqueue poison: %v", err)
			}
		}
		// Peer A's 17th envelope is refused by per-sender quota, leaving room for Peer B!
		extraA, _ := SealEnvelope(peerA, hub.Public(), []byte("extra-a"), 60*time.Second, now)
		if err := store.Enqueue(peerA.ID, extraA); !errors.Is(err, ErrQueueFull) {
			t.Fatalf("17th from peerA = %v, want ErrQueueFull", err)
		}
		goodB, _ := SealEnvelope(peerB, hub.Public(), []byte("legit-from-peer-b"), 60*time.Second, now)
		if err := store.Enqueue(peerB.ID, goodB); err != nil {
			t.Fatalf("peerB should still enqueue: %v", err)
		}

		srv := NewServer(store, ServerOptions{Now: clock})
		ts := httptest.NewTLSServer(srv.Handler())
		defer ts.Close()

		ctx := context.Background()
		hubClient, _ := NewClient(ClientOptions{BaseURL: ts.URL, Identity: hub, HTTPClient: ts.Client(), Now: clock})
		allowed := map[string]PublicIdentity{peerA.ID: peerA.Public(), peerB.ID: peerB.Public()}

		// First Receive(16) rejects and DELETES all 16 poison envelopes so second Receive delivers Peer B!
		msgs1, err1 := hubClient.Receive(ctx, allowed, 16)
		if len(msgs1) != 0 || err1 == nil {
			t.Fatalf("first Receive = (%d msgs, %v), want 0 msgs + decrypt errors", len(msgs1), err1)
		}
		msgs2, err2 := hubClient.Receive(ctx, allowed, 16)
		if err2 != nil || len(msgs2) != 1 || string(msgs2[0].Plaintext) != "legit-from-peer-b" {
			t.Fatalf("second Receive after poison cleanup = (%+v, %v), want peer B message", msgs2, err2)
		}

		// Queue 12 maximal ~256 KiB envelopes; Poll bounds response below 4 MiB client cap!
		maxPlain := bytes.Repeat([]byte("M"), HardMaxPayloadBytes-16)
		for range 12 {
			bigEnv, err := SealEnvelope(peerB, hub.Public(), maxPlain, 60*time.Second, now)
			if err != nil {
				t.Fatal(err)
			}
			if err := store.Enqueue(peerB.ID, bigEnv); err != nil {
				t.Fatalf("enqueue max-size env: %v", err)
			}
		}
		totalRecv := 0
		for range 4 {
			batch, err := hubClient.Receive(ctx, allowed, 16)
			if err != nil {
				t.Fatalf("Receive max-size batch failed: %v", err)
			}
			totalRecv += len(batch)
			if totalRecv == 12 {
				break
			}
		}
		if totalRecv != 12 {
			t.Fatalf("received %d of 12 maximal envelopes", totalRecv)
		}

		// PollLoop exits cleanly when peer is revoked.
		peerBClient, _ := NewClient(ClientOptions{
			BaseURL: ts.URL, Identity: peerB, HTTPClient: ts.Client(),
			MinBackoff: 5 * time.Millisecond, MaxBackoff: 20 * time.Millisecond, Now: clock,
		})
		_, _ = hubClient.RevokePeer(ctx, peerB.ID)
		loopCtx, loopCancel := context.WithTimeout(ctx, time.Second)
		defer loopCancel()
		if err := peerBClient.PollLoop(loopCtx, 5*time.Millisecond, map[string]PublicIdentity{hub.ID: hub.Public()}, nil); err == nil {
			t.Fatalf("expected PollLoop to exit with revocation error")
		}
		if peerBClient.Status().State != StateRevoked {
			t.Fatalf("PollLoop final state = %s, want StateRevoked", peerBClient.Status().State)
		}
	})
}
