package auth

import (
	"context"
	"crypto/subtle"
	"log"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

const (
	maxRequestIDLength = 128
	maxMetadataLength  = 256
	authAuditTimeout   = time.Second
)

type Failure struct {
	ActorType string
	DeviceID  string
	Reason    string
	Method    string
	RequestID string
	UserAgent string
	Peer      string
}

type FailureRecorder func(context.Context, Failure) error

// DeviceAuthStatus is the outcome of evaluating a presented bearer token
// against paired device credentials and the invoked method's scope policy.
type DeviceAuthStatus int

const (
	DeviceAuthUnauthenticated DeviceAuthStatus = iota
	DeviceAuthPermissionDenied
	DeviceAuthUnavailable
	DeviceAuthOK
)

// DeviceAuthResult carries the decision and closed content-free reason from a
// DeviceAuthenticator. Never place raw tokens or secrets in Reason.
type DeviceAuthResult struct {
	Status    DeviceAuthStatus
	Principal Principal
	Reason    string
	Err       error
}

// DeviceAuthenticator validates a bearer token that did not match the loopback
// client API key against paired device credentials and checks method scope.
type DeviceAuthenticator func(ctx context.Context, token string, fullMethod string) DeviceAuthResult

// DeviceStreamTracker tracks an active device-authenticated server stream so
// that token expiry, device revocation, or token rotation cancels the stream
// immediately and surfaces an auth-termination reason to the interceptor.
type DeviceStreamTracker func(ctx context.Context, principal Principal) (streamCtx context.Context, release func(), authTerminated func() bool)

type InterceptorOptions struct {
	ActorType           string
	FailureRecorder     FailureRecorder
	DeviceAuthenticator DeviceAuthenticator
	TrackDeviceStream   DeviceStreamTracker
	// RestrictClientKeyToLoopback, when true (enabled automatically when TLS
	// is active on the public listener), rejects TURING_CLIENT_API_KEY from
	// non-loopback network peers so the desktop key cannot become a
	// network-wide master key over LAN or tailnet.
	RestrictClientKeyToLoopback bool
	// UnauthenticatedMethods lists exact full gRPC method names that perform
	// their own cryptographic authentication (for example Ed25519 challenge
	// verification during pairing or token refresh).
	UnauthenticatedMethods map[string]struct{}
}

func TokenFromMetadata(ctx context.Context) (string, bool) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", false
	}
	values := md.Get("authorization")
	if len(values) == 0 {
		return "", false
	}
	raw := values[0]
	if !strings.HasPrefix(raw, "Bearer ") {
		return "", false
	}
	token := strings.TrimPrefix(raw, "Bearer ")
	return token, token != ""
}

func TokenMatches(got, want string) bool {
	if got == "" || want == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

func UnaryInterceptor(requiredToken string, configured ...InterceptorOptions) grpc.UnaryServerInterceptor {
	options := interceptorOptions(configured)
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if _, selfAuthed := options.UnauthenticatedMethods[info.FullMethod]; selfAuthed {
			return handler(ctx, req)
		}
		token, ok := TokenFromMetadata(ctx)
		if !ok {
			recordDetailedFailure(ctx, info.FullMethod, options.ActorType, "", "missing_bearer", options)
			return nil, status.Error(codes.Unauthenticated, "invalid bearer token")
		}
		if TokenMatches(token, requiredToken) {
			if options.RestrictClientKeyToLoopback && !IsLoopbackPeer(ctx) {
				recordDetailedFailure(ctx, info.FullMethod, options.ActorType, "", "client_key_non_loopback", options)
				return nil, status.Error(codes.Unauthenticated, "invalid bearer token")
			}
			return handler(WithPrincipal(ctx, Principal{Kind: PrincipalLoopbackClient}), req)
		}
		nextCtx, _, err := authenticateDevice(ctx, token, info.FullMethod, options)
		if err != nil {
			return nil, err
		}
		return handler(nextCtx, req)
	}
}

func StreamInterceptor(requiredToken string, configured ...InterceptorOptions) grpc.StreamServerInterceptor {
	options := interceptorOptions(configured)
	return func(srv any, stream grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		ctx := stream.Context()
		if _, selfAuthed := options.UnauthenticatedMethods[info.FullMethod]; selfAuthed {
			return handler(srv, stream)
		}
		token, ok := TokenFromMetadata(ctx)
		if !ok {
			recordDetailedFailure(ctx, info.FullMethod, options.ActorType, "", "missing_bearer", options)
			return status.Error(codes.Unauthenticated, "invalid bearer token")
		}
		if TokenMatches(token, requiredToken) {
			if options.RestrictClientKeyToLoopback && !IsLoopbackPeer(ctx) {
				recordDetailedFailure(ctx, info.FullMethod, options.ActorType, "", "client_key_non_loopback", options)
				return status.Error(codes.Unauthenticated, "invalid bearer token")
			}
			return handler(srv, &principalServerStream{
				ServerStream: stream,
				ctx:          WithPrincipal(ctx, Principal{Kind: PrincipalLoopbackClient}),
			})
		}
		nextCtx, principal, err := authenticateDevice(ctx, token, info.FullMethod, options)
		if err != nil {
			return err
		}
		var authTerminated func() bool
		if options.TrackDeviceStream != nil {
			var release func()
			nextCtx, release, authTerminated = options.TrackDeviceStream(nextCtx, principal)
			defer release()
		}
		err = handler(srv, &principalServerStream{ServerStream: stream, ctx: nextCtx})
		if authTerminated != nil && authTerminated() {
			return status.Error(codes.Unauthenticated, "device credential is no longer valid")
		}
		return err
	}
}

type principalServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (s *principalServerStream) Context() context.Context {
	return s.ctx
}

func authenticateDevice(ctx context.Context, token string, fullMethod string, options InterceptorOptions) (context.Context, Principal, error) {
	if options.DeviceAuthenticator != nil {
		res := options.DeviceAuthenticator(ctx, token, fullMethod)
		switch res.Status {
		case DeviceAuthOK:
			principal := res.Principal
			principal.Kind = PrincipalDevice
			return WithPrincipal(ctx, principal), principal, nil
		case DeviceAuthPermissionDenied:
			actorType := string(PrincipalDevice)
			if res.Principal.DeviceID == "" && options.ActorType != "" {
				actorType = options.ActorType
			}
			recordDetailedFailure(ctx, fullMethod, actorType, res.Principal.DeviceID, res.Reason, options)
			return nil, Principal{}, status.Errorf(codes.PermissionDenied, "device is not authorized to call %s", fullMethod)
		case DeviceAuthUnavailable:
			// Infrastructure or context cancellation failure during credential
			// lookup: do not emit a bogus auth.failed security event or tell
			// the client its credential is invalid.
			log.Printf("device authentication temporarily unavailable for %s: %v", fullMethod, res.Err)
			return nil, Principal{}, status.Error(codes.Unavailable, "authentication temporarily unavailable")
		default:
			actorType := options.ActorType
			if res.Principal.DeviceID != "" {
				actorType = string(PrincipalDevice)
			}
			recordDetailedFailure(ctx, fullMethod, actorType, res.Principal.DeviceID, res.Reason, options)
			return nil, Principal{}, status.Error(codes.Unauthenticated, "invalid bearer token")
		}
	}
	recordDetailedFailure(ctx, fullMethod, options.ActorType, "", "invalid_bearer", options)
	return nil, Principal{}, status.Error(codes.Unauthenticated, "invalid bearer token")
}

func interceptorOptions(configured []InterceptorOptions) InterceptorOptions {
	if len(configured) == 0 {
		return InterceptorOptions{}
	}
	return configured[0]
}

func recordFailure(ctx context.Context, method string, options InterceptorOptions) {
	RecordFailure(ctx, options.FailureRecorder, method, options.ActorType, "", "")
}

func recordDetailedFailure(ctx context.Context, method string, actorType string, deviceID string, reason string, options InterceptorOptions) {
	RecordFailure(ctx, options.FailureRecorder, method, actorType, deviceID, reason)
}

// RecordFailure extracts bounded request/peer metadata from ctx and hands a
// content-free Failure record to recorder. Shared by auth interceptors and
// self-authenticated cryptographic handlers (such as DeviceService).
func RecordFailure(ctx context.Context, recorder FailureRecorder, method string, actorType string, deviceID string, reason string) {
	if recorder == nil {
		return
	}
	failure := Failure{
		ActorType: actorType,
		DeviceID:  bounded(deviceID, maxMetadataLength),
		Reason:    bounded(reason, maxMetadataLength),
		Method:    bounded(method, maxMetadataLength),
		RequestID: metadataValue(ctx, "x-request-id", maxRequestIDLength),
		UserAgent: metadataValue(ctx, "user-agent", maxMetadataLength),
	}
	if remote, ok := peer.FromContext(ctx); ok && remote.Addr != nil {
		failure.Peer = bounded(remote.Addr.String(), maxMetadataLength)
	}
	auditCtx, cancel := context.WithTimeout(context.Background(), authAuditTimeout)
	defer cancel()
	if err := recorder(auditCtx, failure); err != nil {
		log.Printf("record authentication failure for %s: %v", failure.Method, err)
	}
}

func metadataValue(ctx context.Context, key string, limit int) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}
	values := md.Get(key)
	if len(values) == 0 {
		return ""
	}
	return bounded(values[0], limit)
}

func bounded(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	return value[:limit]
}
