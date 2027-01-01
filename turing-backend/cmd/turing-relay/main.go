// Command turing-relay runs Turing's optional opaque-envelope blind relay
// (MOB-002) and generates out-of-band Ed25519+X25519 identity bundles.
//
// The relay never holds X25519 private keys, never decrypts envelopes, and
// never mints credentials or device identities.
package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/blindrelay"
)

const (
	defaultListenAddr = "127.0.0.1:3004"
)

type multiFlag []string

func (m *multiFlag) String() string { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error {
	*m = append(*m, v)
	return nil
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr, nil))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer, onListen func(net.Addr)) int {
	if len(args) == 0 {
		return runServe(ctx, nil, stdout, stderr, onListen)
	}
	switch args[0] {
	case "serve":
		return runServe(ctx, args[1:], stdout, stderr, onListen)
	case "keygen":
		return runKeygen(args[1:], stdout, stderr)
	case "export-pub":
		return runExportPub(args[1:], stdout, stderr)
	case "status":
		return runRelayStatus(ctx, args[1:], stdout, stderr)
	case "register-peer":
		return runRegisterPeer(ctx, args[1:], stdout, stderr)
	case "revoke-peer":
		return runRevokePeer(ctx, args[1:], stdout, stderr)
	case "edge-proxy":
		return runEdgeProxy(ctx, args[1:], stdout, stderr, onListen)
	case "webhook-ingress":
		return runWebhookIngress(ctx, args[1:], stdout, stderr, onListen)
	case "-h", "--help", "help":
		printUsage(stdout)
		return 0
	default:
		if strings.HasPrefix(args[0], "-") {
			return runServe(ctx, args, stdout, stderr, onListen)
		}
		_, _ = fmt.Fprintf(stderr, "turing-relay: unknown subcommand %q\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func printUsage(w io.Writer) {
	_, _ = fmt.Fprintln(w, "Usage:")
	_, _ = fmt.Fprintln(w, "  turing-relay serve --hub-id <id> --hub-ed25519-pub <b64> [--revocation-state <path>] [flags]")
	_, _ = fmt.Fprintln(w, "  turing-relay keygen --id <actor-id> [--out <path>] [--public-only]")
	_, _ = fmt.Fprintln(w, "  turing-relay export-pub --in <private-key-file> [--out <path>]")
	_, _ = fmt.Fprintln(w, "  turing-relay status --relay <url> --hub-key-file <path>")
	_, _ = fmt.Fprintln(w, "  turing-relay register-peer --relay <url> --hub-key-file <path> --peer-id <id> --peer-ed25519-pub <b64> [--expires-at <RFC3339>]")
	_, _ = fmt.Fprintln(w, "  turing-relay revoke-peer --relay <url> --hub-key-file <path> --peer-id <id>")
	_, _ = fmt.Fprintln(w, "  turing-relay edge-proxy --relay <url> --peer-key-file <path> --hub-pub-file <path> [--target mcp|a2a|both] [flags]")
	_, _ = fmt.Fprintln(w, "  turing-relay webhook-ingress --relay <url> --peer-key-file <path> --hub-pub-file <path> [vendor flags]")
}

func buildHubClient(relayURL, hubKeyFile string, allowInsecureLoopback bool) (*blindrelay.Client, error) {
	if strings.TrimSpace(relayURL) == "" {
		return nil, errors.New("--relay is required")
	}
	if strings.TrimSpace(hubKeyFile) == "" {
		return nil, errors.New("--hub-key-file is required")
	}
	hubID, err := blindrelay.LoadIdentityFile(hubKeyFile)
	if err != nil {
		return nil, err
	}
	return blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               relayURL,
		Identity:              hubID,
		AllowInsecureLoopback: allowInsecureLoopback,
	})
}

func runRelayStatus(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var relayURL, hubKeyFile string
	var allowInsecureLoopback bool
	fs.StringVar(&relayURL, "relay", os.Getenv("TURING_RELAY_URL"), "blind relay base URL (https://...)")
	fs.StringVar(&hubKeyFile, "hub-key-file", os.Getenv("TURING_RELAY_HUB_KEY_FILE"), "path to home hub private identity JSON")
	fs.BoolVar(&allowInsecureLoopback, "allow-insecure-loopback", false, "allow http:// only for loopback relay addresses")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "turing-relay status: unexpected arguments: %v\n", fs.Args())
		return 2
	}
	client, err := buildHubClient(relayURL, hubKeyFile, allowInsecureLoopback)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay status: %v\n", err)
		return 2
	}
	st, err := client.RelayStatus(ctx)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay status: %v\n", err)
		return 1
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(st)
	return 0
}

func runRegisterPeer(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("register-peer", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var relayURL, hubKeyFile, peerID, peerPubB64, expiresAtStr string
	var allowInsecureLoopback bool
	fs.StringVar(&relayURL, "relay", os.Getenv("TURING_RELAY_URL"), "blind relay base URL (https://...)")
	fs.StringVar(&hubKeyFile, "hub-key-file", os.Getenv("TURING_RELAY_HUB_KEY_FILE"), "path to home hub private identity JSON")
	fs.StringVar(&peerID, "peer-id", "", "paired peer ID to register")
	fs.StringVar(&peerPubB64, "peer-ed25519-pub", "", "base64 32-byte Ed25519 public key of the paired peer")
	fs.StringVar(&expiresAtStr, "expires-at", "", "optional RFC3339 expiry timestamp for the peer registration")
	fs.BoolVar(&allowInsecureLoopback, "allow-insecure-loopback", false, "allow http:// only for loopback relay addresses")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "turing-relay register-peer: unexpected arguments: %v\n", fs.Args())
		return 2
	}
	pub, err := blindrelay.ParseEd25519PublicKey(peerPubB64)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay register-peer: --peer-ed25519-pub: %v\n", err)
		return 2
	}
	var exp *time.Time
	if strings.TrimSpace(expiresAtStr) != "" {
		parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(expiresAtStr))
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "turing-relay register-peer: --expires-at: %v\n", err)
			return 2
		}
		utc := parsed.UTC()
		exp = &utc
	}
	client, err := buildHubClient(relayURL, hubKeyFile, allowInsecureLoopback)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay register-peer: %v\n", err)
		return 2
	}
	rec, err := client.RegisterPeer(ctx, strings.TrimSpace(peerID), pub, exp)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay register-peer: %v\n", err)
		return 1
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(rec)
	return 0
}

func runRevokePeer(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("revoke-peer", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var relayURL, hubKeyFile, peerID string
	var allowInsecureLoopback bool
	fs.StringVar(&relayURL, "relay", os.Getenv("TURING_RELAY_URL"), "blind relay base URL (https://...)")
	fs.StringVar(&hubKeyFile, "hub-key-file", os.Getenv("TURING_RELAY_HUB_KEY_FILE"), "path to home hub private identity JSON")
	fs.StringVar(&peerID, "peer-id", "", "paired peer ID to permanently revoke")
	fs.BoolVar(&allowInsecureLoopback, "allow-insecure-loopback", false, "allow http:// only for loopback relay addresses")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "turing-relay revoke-peer: unexpected arguments: %v\n", fs.Args())
		return 2
	}
	client, err := buildHubClient(relayURL, hubKeyFile, allowInsecureLoopback)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay revoke-peer: %v\n", err)
		return 2
	}
	purged, err := client.RevokePeer(ctx, strings.TrimSpace(peerID))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay revoke-peer: %v\n", err)
		return 1
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(map[string]any{
		"peer_id":          strings.TrimSpace(peerID),
		"status":           blindrelay.PeerStatusRevoked,
		"purged_envelopes": purged,
	})
	return 0
}

func runKeygen(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("keygen", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var actorID string
	var outPath string
	var publicOnly bool
	fs.StringVar(&actorID, "id", "", "actor identifier (e.g. hub-home or phone-1)")
	fs.StringVar(&outPath, "out", "", "optional output file path (created 0600; fails if file already exists)")
	fs.BoolVar(&publicOnly, "public-only", false, "omit private keys from output")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "turing-relay keygen: unexpected arguments: %v\n", fs.Args())
		return 2
	}
	id, err := blindrelay.GenerateIdentity(strings.TrimSpace(actorID))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay keygen: %v\n", err)
		return 2
	}
	doc, err := id.ExportJSON(!publicOnly)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay keygen: %v\n", err)
		return 1
	}
	encoded, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay keygen: %v\n", err)
		return 1
	}
	encoded = append(encoded, '\n')

	if strings.TrimSpace(outPath) != "" {
		f, err := os.OpenFile(outPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "turing-relay keygen: write %s: %v\n", outPath, err)
			return 1
		}
		if _, err := f.Write(encoded); err != nil {
			_ = f.Close()
			_, _ = fmt.Fprintf(stderr, "turing-relay keygen: write %s: %v\n", outPath, err)
			return 1
		}
		if err := f.Close(); err != nil {
			_, _ = fmt.Fprintf(stderr, "turing-relay keygen: close %s: %v\n", outPath, err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "wrote identity %s (fingerprint %s) to %s\n", doc.ID, doc.KeyFingerprint, outPath)
		return 0
	}
	_, _ = stdout.Write(encoded)
	return 0
}

func runExportPub(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("export-pub", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var inPath, outPath string
	fs.StringVar(&inPath, "in", "", "path to existing private identity JSON file (mode 0600)")
	fs.StringVar(&outPath, "out", "", "optional output file path for public-only bundle (created 0644; fails if file already exists)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "turing-relay export-pub: unexpected arguments: %v\n", fs.Args())
		return 2
	}
	if strings.TrimSpace(inPath) == "" {
		_, _ = fmt.Fprintln(stderr, "turing-relay export-pub: --in is required")
		return 2
	}
	id, err := blindrelay.LoadIdentityFile(strings.TrimSpace(inPath))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay export-pub: %v\n", err)
		return 2
	}
	doc, err := id.ExportJSON(false)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay export-pub: %v\n", err)
		return 1
	}
	encoded, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay export-pub: %v\n", err)
		return 1
	}
	encoded = append(encoded, '\n')
	if strings.TrimSpace(outPath) != "" {
		f, err := os.OpenFile(outPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "turing-relay export-pub: write %s: %v\n", outPath, err)
			return 1
		}
		if _, err := f.Write(encoded); err != nil {
			_ = f.Close()
			_, _ = fmt.Fprintf(stderr, "turing-relay export-pub: write %s: %v\n", outPath, err)
			return 1
		}
		if err := f.Close(); err != nil {
			_, _ = fmt.Fprintf(stderr, "turing-relay export-pub: close %s: %v\n", outPath, err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "wrote public identity %s (fingerprint %s) to %s\n", doc.ID, doc.KeyFingerprint, outPath)
		return 0
	}
	_, _ = stdout.Write(encoded)
	return 0
}

func runServe(ctx context.Context, args []string, stdout, stderr io.Writer, onListen func(net.Addr)) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		listenAddr          string
		hubID               string
		hubPubB64           string
		tlsCertFile         string
		tlsKeyFile          string
		revocationStateFile string
		allowInsecureHTTP   bool
		maxQueueDepth       int
		maxPayloadBytes     int
		maxTotalBytes       int
		maxTTL              time.Duration
		sweepInterval       time.Duration
		peerSpecs           multiFlag
	)

	fs.StringVar(&listenAddr, "listen", envOrDefault("TURING_RELAY_LISTEN", defaultListenAddr), "listen address (default 127.0.0.1:3004)")
	fs.StringVar(&hubID, "hub-id", os.Getenv("TURING_RELAY_HUB_ID"), "paired home Turing hub ID")
	fs.StringVar(&hubPubB64, "hub-ed25519-pub", os.Getenv("TURING_RELAY_HUB_ED25519_PUB"), "base64 32-byte Ed25519 public key of the home Turing hub")
	fs.Var(&peerSpecs, "peer", "static paired peer spec: peer_id=<base64_ed25519_pub>[@RFC3339_expiry] (repeatable)")
	fs.StringVar(&revocationStateFile, "revocation-state", os.Getenv("TURING_RELAY_REVOCATION_STATE_FILE"), "optional durable 0600 JSON file persisting revoked peer IDs and keys across restarts")
	fs.StringVar(&tlsCertFile, "tls-cert", os.Getenv("TURING_RELAY_TLS_CERT_FILE"), "PEM server TLS certificate path")
	fs.StringVar(&tlsKeyFile, "tls-key", os.Getenv("TURING_RELAY_TLS_KEY_FILE"), "PEM server TLS private key path")
	fs.BoolVar(&allowInsecureHTTP, "allow-insecure-http", false, "permit plaintext HTTP on non-loopback addresses (only behind a TLS-terminating reverse proxy)")
	fs.IntVar(&maxQueueDepth, "max-queue-depth", blindrelay.DefaultMaxQueueDepthPerRecipient, "maximum queued envelopes per recipient")
	fs.IntVar(&maxPayloadBytes, "max-payload-bytes", blindrelay.DefaultMaxPayloadBytes, "maximum ciphertext bytes per envelope (capped at 262144)")
	fs.IntVar(&maxTotalBytes, "max-total-bytes", blindrelay.DefaultMaxTotalQueuedBytes, "maximum total queued ciphertext bytes across the relay")
	fs.DurationVar(&maxTTL, "max-ttl", blindrelay.DefaultMaxEnvelopeTTL, "maximum envelope TTL before automatic purge")
	fs.DurationVar(&sweepInterval, "sweep-interval", 15*time.Second, "expired-envelope background purge interval")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "turing-relay serve: unexpected arguments: %v\n", fs.Args())
		return 2
	}

	hubPub, err := blindrelay.ParseEd25519PublicKey(hubPubB64)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay serve: --hub-ed25519-pub: %v\n", err)
		return 2
	}

	hasCert := strings.TrimSpace(tlsCertFile) != ""
	hasKey := strings.TrimSpace(tlsKeyFile) != ""
	if hasCert != hasKey {
		_, _ = fmt.Fprintln(stderr, "turing-relay serve: --tls-cert and --tls-key must be configured together")
		return 2
	}
	host, _, err := net.SplitHostPort(listenAddr)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay serve: invalid --listen address %q: %v\n", listenAddr, err)
		return 2
	}
	if !hasCert && !isLoopbackListenHost(host) && !allowInsecureHTTP {
		_, _ = fmt.Fprintf(stderr, "turing-relay serve: refusing plaintext HTTP on non-loopback address %q without --tls-cert/--tls-key (or explicit --allow-insecure-http behind a TLS proxy)\n", listenAddr)
		return 2
	}

	store, err := blindrelay.NewStore(blindrelay.StoreConfig{
		HubID:                     strings.TrimSpace(hubID),
		HubSignPub:                hubPub,
		MaxQueueDepthPerRecipient: maxQueueDepth,
		MaxPayloadBytes:           maxPayloadBytes,
		MaxTotalQueuedBytes:       maxTotalBytes,
		MaxEnvelopeTTL:            maxTTL,
		RevocationStatePath:       strings.TrimSpace(revocationStateFile),
	})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay serve: %v\n", err)
		return 2
	}

	for _, spec := range peerSpecs {
		peerID, peerPub, exp, err := parsePeerSpec(spec)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "turing-relay serve: --peer %q: %v\n", spec, err)
			return 2
		}
		if _, err := store.RegisterPeer(peerID, peerPub, exp); err != nil {
			_, _ = fmt.Fprintf(stderr, "turing-relay serve: register peer %q: %v\n", peerID, err)
			return 2
		}
	}

	relayServer := blindrelay.NewServer(store, blindrelay.ServerOptions{})
	relayServer.StartSweeper(ctx, sweepInterval)
	defer relayServer.StopSweeper()

	lis, err := net.Listen("tcp", listenAddr)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay serve: listen %s: %v\n", listenAddr, err)
		return 1
	}
	defer func() { _ = lis.Close() }()

	httpServer := &http.Server{
		Handler:           relayServer.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 * 1024,
	}
	if hasCert {
		cert, err := tls.LoadX509KeyPair(tlsCertFile, tlsKeyFile)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "turing-relay serve: load TLS keypair: %v\n", err)
			return 2
		}
		httpServer.TLSConfig = &tls.Config{
			MinVersion:   tls.VersionTLS12,
			Certificates: []tls.Certificate{cert},
		}
		lis = tls.NewListener(lis, httpServer.TLSConfig)
	}

	if onListen != nil {
		onListen(lis.Addr())
	}
	logger := log.New(stdout, "turing-relay: ", log.LstdFlags|log.LUTC)
	logger.Printf("listening on %s (tls=%v hub=%s fingerprint=%s peers=%d max_payload=%d max_depth=%d max_ttl=%s)",
		lis.Addr().String(), hasCert, strings.TrimSpace(hubID), blindrelay.PublicKeyFingerprint(hubPub),
		len(peerSpecs), store.MaxPayloadBytes(), maxQueueDepth, maxTTL)

	errCh := make(chan error, 1)
	go func() {
		errCh <- httpServer.Serve(lis)
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
		<-errCh
		return 0
	case serveErr := <-errCh:
		if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			_, _ = fmt.Fprintf(stderr, "turing-relay serve: %v\n", serveErr)
			return 1
		}
		return 0
	}
}

func parsePeerSpec(spec string) (string, []byte, *time.Time, error) {
	peerID, rest, ok := strings.Cut(strings.TrimSpace(spec), "=")
	if !ok || strings.TrimSpace(peerID) == "" || strings.TrimSpace(rest) == "" {
		return "", nil, nil, errors.New("expected peer_id=<base64_ed25519_pub>[@RFC3339_expiry]")
	}
	pubStr := rest
	var exp *time.Time
	if before, after, hasAt := strings.Cut(rest, "@"); hasAt {
		pubStr = before
		parsedExp, err := time.Parse(time.RFC3339, strings.TrimSpace(after))
		if err != nil {
			return "", nil, nil, fmt.Errorf("invalid expiry timestamp: %w", err)
		}
		utc := parsedExp.UTC()
		exp = &utc
	}
	pub, err := blindrelay.ParseEd25519PublicKey(pubStr)
	if err != nil {
		return "", nil, nil, err
	}
	return strings.TrimSpace(peerID), pub, exp, nil
}

func isLoopbackListenHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
