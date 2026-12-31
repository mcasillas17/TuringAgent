package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/servicecmd"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/app"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/config"
	"google.golang.org/grpc"
)

// checks are the subcommands that run offline operational checks without
// serving. The Dockerfile's org.turing.checks label must list exactly these;
// a test enforces it.
var checks = []servicecmd.Check{
	{Name: "config", Run: checkConfig},
	{Name: "database", Success: "database check passed", RunWithIO: checkDatabase},
	{Name: "backup", Success: "backup operation completed", RunWithIO: checkBackup},
	{Name: "restore", Success: "database restored and verified", RunWithIO: checkRestore},
	{Name: "export", Success: "export completed", RunWithIO: checkExport},
}

func main() {
	os.Exit(servicecmd.MainWithIO(os.Args[1:], os.Environ(), checks, run, os.Stdin, os.Stdout, os.Stderr))
}

// checkConfig is the configuration validation half of startup: the same loader
// run() starts with, and nothing after it. When TURING_PUBLIC_TLS_* paths are
// unset and TURING_BLIND_RELAY_ENABLED is false it touches nothing on disk;
// when TLS or blind-relay hub bridging is enabled it validates the referenced
// PEM certificates/keys or Ed25519+X25519 identity and peers files fail-closed.
// app.New's other refusals need the database, the files under the mounted
// roots, or concern generated secrets, so they surface when the change is
// applied, not here.
func checkConfig(environ []string, _ io.Writer) ([]string, error) {
	cfg, err := config.LoadFromMap(servicecmd.EnvMap(environ))
	if err != nil {
		return nil, err
	}
	return cfg.DeprecatedKeys, nil
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	orchestrator, err := app.New(cfg)
	if err != nil {
		return err
	}
	defer orchestrator.Stop()

	publicLis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.PublicPort))
	if err != nil {
		return fmt.Errorf("listen public: %w", err)
	}
	internalLis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.InternalPort))
	if err != nil {
		_ = publicLis.Close()
		return fmt.Errorf("listen internal: %w", err)
	}

	errCh := make(chan error, 4)
	log.Printf("public gRPC listening on :%d (%s)", cfg.PublicPort, publicTransportMode(cfg))
	go serve(errCh, "public", orchestrator.PublicServer, publicLis)
	go serve(errCh, "internal", orchestrator.InternalServer, internalLis)

	var mcpHTTPServer *http.Server
	if cfg.MCPServerEnabled {
		mcpAddr := inboundMCPListenAddr(cfg.MCPServerPort)
		mcpLis, err := net.Listen("tcp", mcpAddr)
		if err != nil {
			_ = publicLis.Close()
			_ = internalLis.Close()
			return fmt.Errorf("listen inbound mcp: %w", err)
		}
		mcpHTTPServer = &http.Server{
			Handler:           orchestrator.DatabaseSecurityService.HTTPGateMiddleware(orchestrator.InboundMCPService.Handler()),
			ReadHeaderTimeout: 10 * time.Second,
			ReadTimeout:       30 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
			MaxHeaderBytes:    64 * 1024,
		}
		log.Printf("inbound Turing MCP server listening strictly on %s", mcpAddr)
		go func() {
			if err := mcpHTTPServer.Serve(mcpLis); err != nil && !errors.Is(err, http.ErrServerClosed) {
				errCh <- fmt.Errorf("serve inbound mcp: %w", err)
			}
		}()
	}

	var a2aHTTPServer *http.Server
	if cfg.InboundA2AEnabled {
		a2aAddr := inboundA2AListenAddr(cfg.InboundA2APort)
		a2aLis, err := net.Listen("tcp", a2aAddr)
		if err != nil {
			if mcpHTTPServer != nil {
				_ = mcpHTTPServer.Close()
			}
			_ = publicLis.Close()
			_ = internalLis.Close()
			return fmt.Errorf("listen inbound a2a: %w", err)
		}
		a2aHTTPServer = &http.Server{
			Handler:           orchestrator.DatabaseSecurityService.HTTPGateMiddleware(orchestrator.InboundA2AService.Handler()),
			ReadHeaderTimeout: 10 * time.Second,
			ReadTimeout:       30 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
			MaxHeaderBytes:    64 * 1024,
		}
		log.Printf("inbound Turing A2A v1.0 server listening strictly on %s", a2aAddr)
		go func() {
			if err := a2aHTTPServer.Serve(a2aLis); err != nil && !errors.Is(err, http.ErrServerClosed) {
				errCh <- fmt.Errorf("serve inbound a2a: %w", err)
			}
		}()
	}

	if cfg.BlindRelayEnabled && orchestrator.RelayBridge != nil {
		log.Printf("blind-relay hub bridge active (hub=%s, outbound-only HTTPS polling)", orchestrator.RelayBridge.HubID())
	}

	stopHTTP := func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if mcpHTTPServer != nil {
			_ = mcpHTTPServer.Shutdown(shutdownCtx)
		}
		if a2aHTTPServer != nil {
			_ = a2aHTTPServer.Shutdown(shutdownCtx)
		}
	}

	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signalCh)

	select {
	case sig := <-signalCh:
		log.Printf("received %s, shutting down", sig)
		stopHTTP()
		orchestrator.Stop()
		return nil
	case err := <-errCh:
		stopHTTP()
		orchestrator.Stop()
		return err
	}
}

func publicTransportMode(cfg config.Config) string {
	if cfg.PublicTLSCertFile == "" {
		return "plaintext loopback default"
	}
	if cfg.PublicTLSClientCAFile != "" {
		return "mTLS"
	}
	return "TLS"
}

// inboundMCPListenAddr binds the opt-in inbound MCP server strictly to IPv4
// loopback so it is never exposed directly on 0.0.0.0.
func inboundMCPListenAddr(port int) string {
	return fmt.Sprintf("127.0.0.1:%d", port)
}

// inboundA2AListenAddr binds the opt-in inbound A2A v1.0 server strictly to
// IPv4 loopback so it is never exposed directly on 0.0.0.0.
func inboundA2AListenAddr(port int) string {
	return fmt.Sprintf("127.0.0.1:%d", port)
}

func serve(errCh chan<- error, name string, server *grpc.Server, lis net.Listener) {
	if err := server.Serve(lis); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
		errCh <- fmt.Errorf("serve %s: %w", name, err)
	}
}
