package auth

import (
	"context"
	"net"
	"time"

	"google.golang.org/grpc/peer"
)

// PrincipalKind distinguishes the loopback desktop bearer key from a paired
// remote device credential.
type PrincipalKind string

const (
	PrincipalLoopbackClient PrincipalKind = "client"
	PrincipalDevice         PrincipalKind = "device"
)

// Principal describes the authenticated caller on the public gRPC server.
type Principal struct {
	Kind      PrincipalKind
	DeviceID  string
	TokenID   string
	Scopes    []string
	ExpiresAt time.Time
}

type principalContextKey struct{}

// WithPrincipal attaches an authenticated Principal to ctx.
func WithPrincipal(ctx context.Context, principal Principal) context.Context {
	return context.WithValue(ctx, principalContextKey{}, principal)
}

// PrincipalFromContext retrieves the authenticated Principal set by the public
// auth interceptor, if any.
func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	if ctx == nil {
		return Principal{}, false
	}
	principal, ok := ctx.Value(principalContextKey{}).(Principal)
	return principal, ok
}

// ActorFromContext returns the audit actor_type and actor_id for the caller:
// ("device", deviceID) for a paired device principal, or ("client", "") for
// the loopback desktop key (or an unattributed in-process caller).
func ActorFromContext(ctx context.Context) (string, string) {
	if principal, ok := PrincipalFromContext(ctx); ok && principal.Kind == PrincipalDevice && principal.DeviceID != "" {
		return string(PrincipalDevice), principal.DeviceID
	}
	return string(PrincipalLoopbackClient), ""
}

// IsLoopbackPeer reports whether the incoming gRPC peer originates from the
// local loopback interface (127.0.0.1, ::1, or an in-process bufconn/unix
// socket). Non-loopback TCP/UDP addresses (LAN, tailnet, public IPs) return
// false.
func IsLoopbackPeer(ctx context.Context) bool {
	remote, ok := peer.FromContext(ctx)
	if !ok || remote == nil || remote.Addr == nil {
		return false
	}
	switch addr := remote.Addr.(type) {
	case *net.TCPAddr:
		return addr.IP != nil && addr.IP.IsLoopback()
	case *net.UDPAddr:
		return addr.IP != nil && addr.IP.IsLoopback()
	case *net.UnixAddr:
		return true
	default:
		if addr.Network() == "bufconn" {
			return true
		}
		host, _, err := net.SplitHostPort(addr.String())
		if err != nil {
			host = addr.String()
		}
		ip := net.ParseIP(host)
		return ip != nil && ip.IsLoopback()
	}
}
