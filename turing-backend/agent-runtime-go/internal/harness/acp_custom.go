package harness

import (
	"context"
	"fmt"
)

// ACPCustomAdapter executes turns against any third-party Agent Client Protocol
// (ACP) harness speaking JSON-RPC 2.0 over stdio or HTTP/SSE.
type ACPCustomAdapter struct {
	acp *ACPClient
}

var _ Executor = (*ACPCustomAdapter)(nil)

// NewACPCustomAdapter creates a generic outbound ACP adapter sharing opts.
func NewACPCustomAdapter(opts ClientOptions) *ACPCustomAdapter {
	return &ACPCustomAdapter{
		acp: NewACPClient(opts),
	}
}

// Execute delegates to ACPClient for TransportACPStdio and TransportHTTPACP.
func (a *ACPCustomAdapter) Execute(ctx context.Context, profile Profile, req RunRequest) (<-chan RunEvent, error) {
	if profile.Vendor != VendorACPCustom {
		return nil, fmt.Errorf("ACPCustomAdapter requires vendor %q, got %q", VendorACPCustom, profile.Vendor)
	}
	switch profile.Transport {
	case TransportACPStdio, TransportHTTPACP:
		return a.acp.Execute(ctx, profile, req)
	default:
		return nil, fmt.Errorf("ACPCustomAdapter requires acp_stdio or http_acp transport, got %q", profile.Transport)
	}
}
