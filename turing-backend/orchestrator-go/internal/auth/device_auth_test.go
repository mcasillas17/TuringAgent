package auth

import (
	"context"
	"errors"
	"net"
	"sync/atomic"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

func TestPublicInterceptorsAuthenticateLoopbackAndPairedDevices(t *testing.T) {
	const (
		loopbackKey  = "loopback-master-key"
		deviceToken  = "tdt_valid-device"
		revokedToken = "tdt_revoked-device"
		readMethod   = "/turing.v1.HealthService/Check"
		adminMethod  = "/turing.v1.DeviceService/RevokeDevice"
		pairMethod   = "/turing.v1.DeviceService/CompletePairing"
	)

	var failures []Failure
	options := InterceptorOptions{
		ActorType: "client",
		FailureRecorder: func(_ context.Context, failure Failure) error {
			failures = append(failures, failure)
			return nil
		},
		UnauthenticatedMethods: map[string]struct{}{
			pairMethod: {},
		},
		DeviceAuthenticator: func(_ context.Context, token string, fullMethod string) DeviceAuthResult {
			switch token {
			case deviceToken:
				if fullMethod == adminMethod {
					return DeviceAuthResult{
						Status:    DeviceAuthPermissionDenied,
						Principal: Principal{Kind: PrincipalDevice, DeviceID: "dev_1", TokenID: "dtok_1", Scopes: []string{"read"}},
						Reason:    "scope_denied",
					}
				}
				return DeviceAuthResult{
					Status:    DeviceAuthOK,
					Principal: Principal{Kind: PrincipalDevice, DeviceID: "dev_1", TokenID: "dtok_1", Scopes: []string{"read"}},
				}
			case revokedToken:
				return DeviceAuthResult{
					Status:    DeviceAuthUnauthenticated,
					Principal: Principal{Kind: PrincipalDevice, DeviceID: "dev_revoked", TokenID: "dtok_revoked"},
					Reason:    "device_revoked",
				}
			default:
				return DeviceAuthResult{
					Status: DeviceAuthUnauthenticated,
					Reason: "token_unknown",
				}
			}
		},
	}

	unary := UnaryInterceptor(loopbackKey, options)
	stream := StreamInterceptor(loopbackKey, options)

	// 1. Loopback master key still succeeds and sets PrincipalLoopbackClient.
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Bearer "+loopbackKey))
	var gotPrincipal Principal
	if _, err := unary(ctx, nil, &grpc.UnaryServerInfo{FullMethod: adminMethod}, func(ctx context.Context, _ any) (any, error) {
		gotPrincipal, _ = PrincipalFromContext(ctx)
		return "ok", nil
	}); err != nil {
		t.Fatalf("loopback key unary = %v", err)
	}
	if gotPrincipal.Kind != PrincipalLoopbackClient {
		t.Fatalf("loopback principal = %+v", gotPrincipal)
	}

	// 2. Valid device token succeeds on in-scope unary & stream calls.
	devCtx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Bearer "+deviceToken))
	if _, err := unary(devCtx, nil, &grpc.UnaryServerInfo{FullMethod: readMethod}, func(ctx context.Context, _ any) (any, error) {
		gotPrincipal, _ = PrincipalFromContext(ctx)
		return "ok", nil
	}); err != nil {
		t.Fatalf("device unary = %v", err)
	}
	if gotPrincipal.Kind != PrincipalDevice || gotPrincipal.DeviceID != "dev_1" {
		t.Fatalf("device principal = %+v", gotPrincipal)
	}
	if err := stream(nil, &fakeServerStream{ctx: devCtx}, &grpc.StreamServerInfo{FullMethod: readMethod}, func(_ any, s grpc.ServerStream) error {
		gotPrincipal, _ = PrincipalFromContext(s.Context())
		return nil
	}); err != nil {
		t.Fatalf("device stream = %v", err)
	}
	if gotPrincipal.Kind != PrincipalDevice || gotPrincipal.DeviceID != "dev_1" {
		t.Fatalf("stream device principal = %+v", gotPrincipal)
	}

	// 3. Out-of-scope device token fails closed with PermissionDenied and audits actor_type='device'.
	failures = nil
	if _, err := unary(devCtx, nil, &grpc.UnaryServerInfo{FullMethod: adminMethod}, func(context.Context, any) (any, error) {
		t.Fatal("out-of-scope device reached handler")
		return nil, nil
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("out-of-scope err = %v, want PermissionDenied", err)
	}
	if len(failures) != 1 || failures[0].ActorType != "device" || failures[0].DeviceID != "dev_1" || failures[0].Reason != "scope_denied" {
		t.Fatalf("scope failure audit = %+v", failures)
	}

	// 4. Revoked device token fails closed with Unauthenticated and audits actor_type='device'.
	failures = nil
	revCtx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Bearer "+revokedToken))
	if err := stream(nil, &fakeServerStream{ctx: revCtx}, &grpc.StreamServerInfo{FullMethod: readMethod}, func(any, grpc.ServerStream) error {
		t.Fatal("revoked device reached stream handler")
		return nil
	}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("revoked stream err = %v, want Unauthenticated", err)
	}
	if len(failures) != 1 || failures[0].ActorType != "device" || failures[0].DeviceID != "dev_revoked" || failures[0].Reason != "device_revoked" {
		t.Fatalf("revoked failure audit = %+v", failures)
	}

	// 5. Missing bearer is rejected everywhere except explicit self-authenticated pairing methods.
	failures = nil
	if _, err := unary(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: readMethod}, func(context.Context, any) (any, error) {
		t.Fatal("unauthenticated caller reached read method")
		return nil, nil
	}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("missing bearer err = %v, want Unauthenticated", err)
	}
	if len(failures) != 1 || failures[0].ActorType != "client" || failures[0].Reason != "missing_bearer" {
		t.Fatalf("missing bearer audit = %+v", failures)
	}

	// 6. Self-authenticated method bypasses bearer check so handler can verify cryptographic proof.
	called := false
	if _, err := unary(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: pairMethod}, func(context.Context, any) (any, error) {
		called = true
		return "paired", nil
	}); err != nil || !called {
		t.Fatalf("self-authed pairing method = %v, called=%v", err, called)
	}
}

func TestRestrictClientKeyToLoopbackBlocksNonLoopbackPeers(t *testing.T) {
	const (
		loopbackKey = "loopback-master-key"
		deviceToken = "tdt_remote-device"
		readMethod  = "/turing.v1.HealthService/Check"
	)
	var failures []Failure
	options := InterceptorOptions{
		ActorType:                   "client",
		RestrictClientKeyToLoopback: true,
		FailureRecorder: func(_ context.Context, failure Failure) error {
			failures = append(failures, failure)
			return nil
		},
		DeviceAuthenticator: func(_ context.Context, token string, _ string) DeviceAuthResult {
			if token == deviceToken {
				return DeviceAuthResult{
					Status:    DeviceAuthOK,
					Principal: Principal{Kind: PrincipalDevice, DeviceID: "dev_remote", TokenID: "dtok_1", Scopes: []string{"read"}},
				}
			}
			return DeviceAuthResult{Status: DeviceAuthUnauthenticated, Reason: "token_unknown"}
		},
	}
	unary := UnaryInterceptor(loopbackKey, options)
	stream := StreamInterceptor(loopbackKey, options)

	withPeer := func(token string, ip string) context.Context {
		ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Bearer "+token))
		return peer.NewContext(ctx, &peer.Peer{Addr: &net.TCPAddr{IP: net.ParseIP(ip), Port: 54321}})
	}

	// Non-loopback peers (tailnet & LAN) CANNOT use TURING_CLIENT_API_KEY.
	for _, remoteIP := range []string{"100.64.0.12", "192.168.1.50"} {
		failures = nil
		if _, err := unary(withPeer(loopbackKey, remoteIP), nil, &grpc.UnaryServerInfo{FullMethod: readMethod}, func(context.Context, any) (any, error) {
			t.Fatalf("non-loopback peer %s used client API key on unary", remoteIP)
			return nil, nil
		}); status.Code(err) != codes.Unauthenticated {
			t.Fatalf("remote %s client key unary = %v, want Unauthenticated", remoteIP, err)
		}
		if len(failures) != 1 || failures[0].Reason != "client_key_non_loopback" {
			t.Fatalf("remote %s failure = %+v", remoteIP, failures)
		}
		if err := stream(nil, &fakeServerStream{ctx: withPeer(loopbackKey, remoteIP)}, &grpc.StreamServerInfo{FullMethod: readMethod}, func(any, grpc.ServerStream) error {
			t.Fatalf("non-loopback peer %s used client API key on stream", remoteIP)
			return nil
		}); status.Code(err) != codes.Unauthenticated {
			t.Fatalf("remote %s client key stream = %v, want Unauthenticated", remoteIP, err)
		}
	}

	// Loopback peers (IPv4 & IPv6) CAN still use TURING_CLIENT_API_KEY.
	for _, localIP := range []string{"127.0.0.1", "::1"} {
		if _, err := unary(withPeer(loopbackKey, localIP), nil, &grpc.UnaryServerInfo{FullMethod: readMethod}, func(context.Context, any) (any, error) {
			return "ok", nil
		}); err != nil {
			t.Fatalf("loopback %s client key = %v", localIP, err)
		}
	}

	// Non-loopback peers CAN authenticate using paired device tokens.
	if _, err := unary(withPeer(deviceToken, "100.64.0.12"), nil, &grpc.UnaryServerInfo{FullMethod: readMethod}, func(context.Context, any) (any, error) {
		return "ok", nil
	}); err != nil {
		t.Fatalf("remote paired device token = %v", err)
	}
}

func TestDeviceAuthUnavailableReturnsUnavailableWithoutAuthFailureAudit(t *testing.T) {
	var failures []Failure
	unary := UnaryInterceptor("loopback-key", InterceptorOptions{
		ActorType: "client",
		FailureRecorder: func(_ context.Context, failure Failure) error {
			failures = append(failures, failure)
			return nil
		},
		DeviceAuthenticator: func(context.Context, string, string) DeviceAuthResult {
			return DeviceAuthResult{Status: DeviceAuthUnavailable, Err: errors.New("sqlite busy")}
		},
	})
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Bearer tdt_valid"))
	if _, err := unary(ctx, nil, &grpc.UnaryServerInfo{FullMethod: "/turing.v1.HealthService/Check"}, func(context.Context, any) (any, error) {
		t.Fatal("handler called on unavailable auth")
		return nil, nil
	}); status.Code(err) != codes.Unavailable {
		t.Fatalf("err = %v, want Unavailable", err)
	}
	if len(failures) != 0 {
		t.Fatalf("infra error must not record auth.failed audit, got %+v", failures)
	}
}

func TestStreamInterceptorReturnsUnauthenticatedWhenDeviceStreamTerminated(t *testing.T) {
	var terminated atomic.Bool
	stream := StreamInterceptor("loopback-key", InterceptorOptions{
		ActorType: "client",
		DeviceAuthenticator: func(context.Context, string, string) DeviceAuthResult {
			return DeviceAuthResult{
				Status:    DeviceAuthOK,
				Principal: Principal{Kind: PrincipalDevice, DeviceID: "dev_1", TokenID: "dtok_1"},
			}
		},
		TrackDeviceStream: func(ctx context.Context, _ Principal) (context.Context, func(), func() bool) {
			cctx, cancel := context.WithCancel(ctx)
			return cctx, cancel, terminated.Load
		},
	})
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Bearer tdt_live"))
	err := stream(nil, &fakeServerStream{ctx: ctx}, &grpc.StreamServerInfo{FullMethod: "/turing.v1.EventService/SubscribeSessionUpdates"}, func(_ any, _ grpc.ServerStream) error {
		terminated.Store(true)
		return nil
	})
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("terminated stream err = %v, want Unauthenticated", err)
	}
}
