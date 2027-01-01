package harness

import (
	"context"
	"fmt"
)

// AntigravityAdapter executes turns against an Antigravity ACP bridge
// (TransportACPStdio or TransportHTTPACP). Direct `cli_exec` invocation against
// the `agy` binary is deliberately refused fail-closed until its non-interactive
// stdin/JSONL contract and tool-isolation controls are verified.
type AntigravityAdapter struct {
	acp *ACPClient
}

var _ Executor = (*AntigravityAdapter)(nil)

// NewAntigravityAdapter creates an AntigravityAdapter sharing opts.
func NewAntigravityAdapter(opts ClientOptions) *AntigravityAdapter {
	return &AntigravityAdapter{
		acp: NewACPClient(opts),
	}
}

// Execute runs an Antigravity turn over TransportACPStdio or TransportHTTPACP.
func (a *AntigravityAdapter) Execute(ctx context.Context, profile Profile, req RunRequest) (<-chan RunEvent, error) {
	if profile.Vendor != VendorAntigravity {
		return nil, fmt.Errorf("AntigravityAdapter requires vendor %q, got %q", VendorAntigravity, profile.Vendor)
	}
	switch profile.Transport {
	case TransportACPStdio, TransportHTTPACP:
		return a.acp.Execute(ctx, profile, req)
	default:
		return nil, fmt.Errorf("AntigravityAdapter requires acp_stdio or http_acp transport (got %q): direct cli_exec is not supported", profile.Transport)
	}
}
