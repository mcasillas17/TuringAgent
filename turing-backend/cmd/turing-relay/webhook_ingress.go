package main

import (
	"context"
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/blindrelay"
)

const (
	defaultWebhookIngressListenAddr  = "127.0.0.1:3006"
	defaultWebhookIngressTTL         = 5 * time.Minute
	minWebhookIngressTTL             = 10 * time.Second
	defaultWebhookIngressSendTimeout = 10 * time.Second
	maxWebhookSecretFileBytes        = 4096
)

func runWebhookIngress(ctx context.Context, args []string, stdout, stderr io.Writer, onListen func(net.Addr)) int {
	fs := flag.NewFlagSet("webhook-ingress", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		listenAddr              string
		relayURL                string
		peerKeyFile             string
		hubPubFile              string
		whatsAppEnabled         bool
		whatsAppAppSecretFile   string
		whatsAppVerifyTokenFile string
		teamsEnabled            bool
		teamsAppID              string
		teamsOpenIDConfigURL    string
		tlsCertFile             string
		tlsKeyFile              string
		allowInsecureHTTP       bool
		allowInsecureLoopback   bool
		envelopeTTL             time.Duration
		sendTimeout             time.Duration
		maxPayloadBytes         int
		maxInflight             int
	)

	fs.StringVar(&listenAddr, "listen", envOrDefault("TURING_WEBHOOK_INGRESS_LISTEN", defaultWebhookIngressListenAddr), "listen address (default 127.0.0.1:3006)")
	fs.StringVar(&relayURL, "relay", os.Getenv("TURING_RELAY_URL"), "blind relay base URL (https://...)")
	fs.StringVar(&peerKeyFile, "peer-key-file", os.Getenv("TURING_WEBHOOK_INGRESS_PEER_KEY_FILE"), "path to this ingress peer's private Ed25519+X25519 identity JSON (0600)")
	fs.StringVar(&hubPubFile, "hub-pub-file", os.Getenv("TURING_WEBHOOK_INGRESS_HUB_PUB_FILE"), "path to the home hub's public-only Ed25519+X25519 identity JSON")
	fs.BoolVar(&whatsAppEnabled, "whatsapp", false, "enable WhatsApp Cloud webhook termination at /webhooks/whatsapp")
	fs.StringVar(&whatsAppAppSecretFile, "whatsapp-app-secret-file", os.Getenv("TURING_WHATSAPP_APP_SECRET_FILE"), "path to 0600 file containing Meta App Secret (or set TURING_WHATSAPP_APP_SECRET)")
	fs.StringVar(&whatsAppVerifyTokenFile, "whatsapp-verify-token-file", os.Getenv("TURING_WHATSAPP_VERIFY_TOKEN_FILE"), "path to 0600 file containing Meta hub.verify_token (or set TURING_WHATSAPP_VERIFY_TOKEN)")
	fs.BoolVar(&teamsEnabled, "teams", false, "enable Microsoft Teams Bot Framework webhook termination at /webhooks/teams")
	fs.StringVar(&teamsAppID, "teams-app-id", os.Getenv("TURING_TEAMS_APP_ID"), "Microsoft Teams Bot Entra Application/Client ID (JWT audience)")
	fs.StringVar(&teamsOpenIDConfigURL, "teams-openid-url", os.Getenv("TURING_TEAMS_OPENID_CONFIG_URL"), "optional override for Bot Framework OpenID discovery URL")
	fs.StringVar(&tlsCertFile, "tls-cert", os.Getenv("TURING_WEBHOOK_INGRESS_TLS_CERT_FILE"), "PEM server TLS certificate path")
	fs.StringVar(&tlsKeyFile, "tls-key", os.Getenv("TURING_WEBHOOK_INGRESS_TLS_KEY_FILE"), "PEM server TLS private key path")
	fs.BoolVar(&allowInsecureHTTP, "allow-insecure-http", false, "permit plaintext HTTP on non-loopback addresses (only behind a TLS-terminating reverse proxy)")
	fs.BoolVar(&allowInsecureLoopback, "allow-insecure-loopback", false, "allow http:// only for loopback relay addresses (testing)")
	fs.DurationVar(&envelopeTTL, "envelope-ttl", defaultWebhookIngressTTL, "encrypted webhook envelope TTL (10s..5m)")
	fs.DurationVar(&sendTimeout, "send-timeout", defaultWebhookIngressSendTimeout, "timeout for forwarding encrypted envelopes to the blind relay")
	fs.IntVar(&maxPayloadBytes, "max-payload-bytes", blindrelay.DefaultMaxPayloadBytes, fmt.Sprintf("maximum ciphertext bytes per envelope (%d..%d)", blindrelay.MinTunnelPayloadBytes, blindrelay.HardMaxPayloadBytes))
	fs.IntVar(&maxInflight, "max-inflight", 32, "maximum concurrent in-flight webhook requests (1..256)")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "turing-relay webhook-ingress: unexpected arguments: %v\n", fs.Args())
		return 2
	}

	if strings.TrimSpace(relayURL) == "" {
		_, _ = fmt.Fprintln(stderr, "turing-relay webhook-ingress: --relay is required")
		return 2
	}
	if strings.TrimSpace(peerKeyFile) == "" {
		_, _ = fmt.Fprintln(stderr, "turing-relay webhook-ingress: --peer-key-file is required")
		return 2
	}
	if strings.TrimSpace(hubPubFile) == "" {
		_, _ = fmt.Fprintln(stderr, "turing-relay webhook-ingress: --hub-pub-file is required")
		return 2
	}
	if !whatsAppEnabled && !teamsEnabled {
		_, _ = fmt.Fprintln(stderr, "turing-relay webhook-ingress: enable at least one vendor (--whatsapp and/or --teams)")
		return 2
	}
	if envelopeTTL < minWebhookIngressTTL || envelopeTTL > blindrelay.DefaultMaxEnvelopeTTL {
		_, _ = fmt.Fprintf(stderr, "turing-relay webhook-ingress: --envelope-ttl must be between %s and %s\n", minWebhookIngressTTL, blindrelay.DefaultMaxEnvelopeTTL)
		return 2
	}
	if maxPayloadBytes < blindrelay.MinTunnelPayloadBytes || maxPayloadBytes > blindrelay.HardMaxPayloadBytes {
		_, _ = fmt.Fprintf(stderr, "turing-relay webhook-ingress: --max-payload-bytes must be between %d and %d\n", blindrelay.MinTunnelPayloadBytes, blindrelay.HardMaxPayloadBytes)
		return 2
	}
	if maxInflight < 1 || maxInflight > 256 {
		_, _ = fmt.Fprintln(stderr, "turing-relay webhook-ingress: --max-inflight must be between 1 and 256")
		return 2
	}

	hasCert := strings.TrimSpace(tlsCertFile) != ""
	hasKey := strings.TrimSpace(tlsKeyFile) != ""
	if hasCert != hasKey {
		_, _ = fmt.Fprintln(stderr, "turing-relay webhook-ingress: --tls-cert and --tls-key must be configured together")
		return 2
	}
	host, _, err := net.SplitHostPort(listenAddr)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay webhook-ingress: invalid --listen address %q: %v\n", listenAddr, err)
		return 2
	}
	if !hasCert && !isLoopbackListenHost(host) && !allowInsecureHTTP {
		_, _ = fmt.Fprintf(stderr, "turing-relay webhook-ingress: refusing plaintext HTTP on non-loopback address %q without --tls-cert/--tls-key (or explicit --allow-insecure-http behind a TLS proxy)\n", listenAddr)
		return 2
	}

	peerID, err := blindrelay.LoadIdentityFile(peerKeyFile)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay webhook-ingress: --peer-key-file: %v\n", err)
		return 2
	}
	hubPub, err := blindrelay.LoadPublicIdentityFile(hubPubFile)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay webhook-ingress: --hub-pub-file: %v\n", err)
		return 2
	}
	if peerID.ID == hubPub.ID || peerID.SignPub.Equal(hubPub.SignPub) || peerID.BoxPub.Equal(hubPub.BoxPub) {
		_, _ = fmt.Fprintln(stderr, "turing-relay webhook-ingress: peer identity and hub public identity must be distinct")
		return 2
	}

	var waSecret, waVerify string
	if whatsAppEnabled {
		waSecret, err = readSecretFromFileOrEnv(whatsAppAppSecretFile, "TURING_WHATSAPP_APP_SECRET")
		if err != nil || waSecret == "" {
			_, _ = fmt.Fprintf(stderr, "turing-relay webhook-ingress: WhatsApp app secret required (--whatsapp-app-secret-file or TURING_WHATSAPP_APP_SECRET): %v\n", err)
			return 2
		}
		waVerify, err = readSecretFromFileOrEnv(whatsAppVerifyTokenFile, "TURING_WHATSAPP_VERIFY_TOKEN")
		if err != nil || waVerify == "" {
			_, _ = fmt.Fprintf(stderr, "turing-relay webhook-ingress: WhatsApp verify token required (--whatsapp-verify-token-file or TURING_WHATSAPP_VERIFY_TOKEN): %v\n", err)
			return 2
		}
	}

	var teamsVerifier blindrelay.TeamsJWTVerifier
	if teamsEnabled {
		if strings.TrimSpace(teamsAppID) == "" {
			_, _ = fmt.Fprintln(stderr, "turing-relay webhook-ingress: --teams-app-id (or TURING_TEAMS_APP_ID) is required when --teams is enabled")
			return 2
		}
		jwksOpts := blindrelay.BotFrameworkJWKSOptions{
			OpenIDConfigURL: strings.TrimSpace(teamsOpenIDConfigURL),
		}
		if allowInsecureLoopback && strings.HasPrefix(strings.ToLower(strings.TrimSpace(teamsOpenIDConfigURL)), "http://") {
			jwksOpts.HTTPClient = &http.Client{Timeout: 10 * time.Second}
		}
		jwks, err := blindrelay.NewBotFrameworkJWKSSource(jwksOpts)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "turing-relay webhook-ingress: Teams JWKS source: %v\n", err)
			return 2
		}
		teamsVerifier, err = blindrelay.NewRS256TeamsJWTVerifier(blindrelay.RS256TeamsJWTVerifierOptions{
			Keys: jwks,
		})
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "turing-relay webhook-ingress: Teams JWT verifier: %v\n", err)
			return 2
		}
	}

	relayHTTPClient := blindrelay.NewHardenedHTTPClient(20 * time.Second)
	client, err := blindrelay.NewClient(blindrelay.ClientOptions{
		BaseURL:               relayURL,
		Identity:              peerID,
		HTTPClient:            relayHTTPClient,
		AllowInsecureLoopback: allowInsecureLoopback,
	})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay webhook-ingress: %v\n", err)
		return 2
	}

	ingress, err := blindrelay.NewWebhookIngress(blindrelay.WebhookIngressConfig{
		Client:              client,
		HubPub:              hubPub,
		WhatsAppEnabled:     whatsAppEnabled,
		WhatsAppAppSecret:   waSecret,
		WhatsAppVerifyToken: waVerify,
		TeamsEnabled:        teamsEnabled,
		TeamsAppID:          strings.TrimSpace(teamsAppID),
		TeamsJWTVerifier:    teamsVerifier,
		MaxPayloadBytes:     maxPayloadBytes,
		EnvelopeTTL:         envelopeTTL,
		SendTimeout:         sendTimeout,
		MaxInflight:         maxInflight,
	})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay webhook-ingress: %v\n", err)
		return 2
	}

	lis, err := net.Listen("tcp", listenAddr)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "turing-relay webhook-ingress: listen %s: %v\n", listenAddr, err)
		return 1
	}
	defer func() { _ = lis.Close() }()

	httpServer := &http.Server{
		Handler:           ingress.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      sendTimeout + 5*time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    32 * 1024,
	}
	if hasCert {
		cert, err := tls.LoadX509KeyPair(tlsCertFile, tlsKeyFile)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "turing-relay webhook-ingress: load TLS keypair: %v\n", err)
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
	logger := log.New(stdout, "turing-relay webhook-ingress: ", log.LstdFlags|log.LUTC)
	logger.Printf("listening on %s (tls=%v peer=%s hub=%s whatsapp=%v teams=%v max_payload=%d ttl=%s)",
		lis.Addr().String(), hasCert, peerID.ID, hubPub.ID, whatsAppEnabled, teamsEnabled, maxPayloadBytes, envelopeTTL)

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
			_, _ = fmt.Fprintf(stderr, "turing-relay webhook-ingress: %v\n", serveErr)
			return 1
		}
		return 0
	}
}

func readSecretFromFileOrEnv(path, envKey string) (string, error) {
	path = strings.TrimSpace(path)
	if path != "" {
		info, err := os.Lstat(path)
		if err != nil {
			return "", err
		}
		if !info.Mode().IsRegular() {
			return "", errors.New("secret file must be a regular non-symlink file")
		}
		if info.Mode().Perm()&0o077 != 0 {
			return "", errors.New("secret file permissions must be 0600 or stricter")
		}
		if info.Size() > maxWebhookSecretFileBytes {
			return "", errors.New("secret file is too large")
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(raw)), nil
	}
	return strings.TrimSpace(os.Getenv(envKey)), nil
}
