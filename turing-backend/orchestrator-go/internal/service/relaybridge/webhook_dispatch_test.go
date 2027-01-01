package relaybridge

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/blindrelay"
)

func TestWebhookBurstFIFONoDropsAndLockedDB503Retry(t *testing.T) {
	ctx := context.Background()
	hubID, err := blindrelay.GenerateIdentity("hub-whk-fifo")
	if err != nil {
		t.Fatal(err)
	}
	edgeID, err := blindrelay.GenerateIdentity("edge-whk-fifo")
	if err != nil {
		t.Fatal(err)
	}

	store, err := blindrelay.NewStore(blindrelay.StoreConfig{
		HubID:                     hubID.ID,
		HubSignPub:                hubID.SignPub,
		MaxQueueDepthPerRecipient: 32,
		MaxQueueDepthPerSender:    32,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.RegisterPeer(edgeID.ID, edgeID.SignPub, nil); err != nil {
		t.Fatal(err)
	}
	relaySrv := httptest.NewServer(blindrelay.NewServer(store, blindrelay.ServerOptions{}).Handler())
	t.Cleanup(relaySrv.Close)

	edgeClient, err := blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               relaySrv.URL,
		Identity:              edgeID,
		HTTPClient:            relaySrv.Client(),
		AllowInsecureLoopback: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Simulate locked DB returning 503 for the first 2 attempts on the 1st
	// webhook, then 200 OK thereafter, while verifying all 12 burst webhooks
	// from one peer arrive in exact FIFO order with zero hub_busy drops!
	var lockedAttempts atomic.Int32
	var mu sync.Mutex
	var gotOrder []string

	webhookHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if string(body) == "msg-0" && lockedAttempts.Add(1) <= 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"database_locked"}`))
			return
		}
		mu.Lock()
		gotOrder = append(gotOrder, string(body))
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	bridge, err := New(Options{
		RelayURL:              relaySrv.URL,
		HubIdentity:           hubID,
		Peers:                 []blindrelay.ParsedPeer{{Public: edgeID.Public(), AllowedTargets: []string{blindrelay.TunnelTargetWebhook}}},
		WebhookHandler:        webhookHandler,
		HTTPClient:            relaySrv.Client(),
		AllowInsecureLoopback: true,
		MaxConcurrentCalls:    4,
		MaxPerPeerCalls:       2, // Intentionally lower than burst size 12!
		WebhookRetryDelay:     10 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}

	const burstCount = 12
	for i := range burstCount {
		payload, err := blindrelay.EncodeTunnelRequest(blindrelay.TunnelRequest{
			RequestID: fmt.Sprintf("whk_%d", i),
			Target:    blindrelay.TunnelTargetWebhook,
			Method:    http.MethodPost,
			Path:      "/webhooks/whatsapp",
			Body:      []byte(fmt.Sprintf("msg-%d", i)),
		}, blindrelay.DefaultMaxPayloadBytes)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := edgeClient.Send(ctx, hubID.Public(), payload, time.Minute); err != nil {
			t.Fatalf("send burst %d: %v", i, err)
		}
	}

	if err := bridge.PollOnce(ctx); err != nil {
		t.Fatalf("PollOnce: %v", err)
	}
	// Stop waits cleanly for the self-draining per-peer FIFO worker to finish!
	bridge.Stop()

	if lockedAttempts.Load() != 3 {
		t.Fatalf("locked DB attempts for msg-0 = %d, want 3 (2x 503 + 1x 200)", lockedAttempts.Load())
	}
	mu.Lock()
	defer mu.Unlock()
	if len(gotOrder) != burstCount {
		t.Fatalf("processed %d webhooks, want %d (got %v)", len(gotOrder), burstCount, gotOrder)
	}
	for i := range burstCount {
		want := fmt.Sprintf("msg-%d", i)
		if gotOrder[i] != want {
			t.Fatalf("webhook[%d] = %q, want %q (full order: %v)", i, gotOrder[i], want, gotOrder)
		}
	}
}
