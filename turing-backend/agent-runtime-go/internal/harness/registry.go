package harness

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

// RegistryOption customizes a harness Registry's runtime behavior.
type RegistryOption func(*ClientOptions)

func WithHTTPClient(client *http.Client) RegistryOption {
	return func(o *ClientOptions) { o.HTTPClient = client }
}

func WithLookupIP(lookup egress.LookupIP) RegistryOption {
	return func(o *ClientOptions) { o.LookupIP = lookup }
}

func WithLookPath(lookPath LookPathFunc) RegistryOption {
	return func(o *ClientOptions) { o.LookPath = lookPath }
}

func WithEnvLookup(lookup EnvLookup) RegistryOption {
	return func(o *ClientOptions) { o.EnvLookup = lookup }
}

func WithGracePeriod(d time.Duration) RegistryOption {
	return func(o *ClientOptions) { o.GracePeriod = d }
}

func WithPostExitDrain(d time.Duration) RegistryOption {
	return func(o *ClientOptions) { o.PostExitDrain = d }
}

func WithMaxLineBytes(n int) RegistryOption {
	return func(o *ClientOptions) { o.MaxLineBytes = n }
}

func WithMaxTotalOutputBytes(n int64) RegistryOption {
	return func(o *ClientOptions) { o.MaxTotalOutputBytes = n }
}

func WithSetupTimeout(d time.Duration) RegistryOption {
	return func(o *ClientOptions) { o.SetupTimeout = d }
}

// Registry maps configured profile IDs to validated harness Profiles and
// dispatches RunRequests to the matching vendor Executor.
type Registry struct {
	profiles  map[string]Profile
	executors map[Vendor]Executor
}

// NewRegistry validates all profiles, rejects duplicates (case-insensitively),
// and wires the closed set of vendor executors.
func NewRegistry(profiles []Profile, opts ...RegistryOption) (*Registry, error) {
	var clientOpts ClientOptions
	for _, opt := range opts {
		if opt != nil {
			opt(&clientOpts)
		}
	}

	byID := make(map[string]Profile, len(profiles))
	seenLower := make(map[string]string, len(profiles))
	for _, raw := range profiles {
		p := raw.Clone()
		if p.Timeout == 0 && p.TimeoutMS > 0 {
			p.Timeout = time.Duration(p.TimeoutMS) * time.Millisecond
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		lower := strings.ToLower(p.ProfileID)
		if existing, dup := seenLower[lower]; dup {
			return nil, fmt.Errorf("duplicate harness profile_id %q (conflicts with %q)", p.ProfileID, existing)
		}
		seenLower[lower] = p.ProfileID
		byID[p.ProfileID] = p
	}

	executors := map[Vendor]Executor{
		VendorClaude:      NewClaudeAdapter(clientOpts),
		VendorCodex:       NewCodexAdapter(clientOpts),
		VendorCopilot:     NewCopilotAdapter(clientOpts),
		VendorAntigravity: NewAntigravityAdapter(clientOpts),
		VendorACPCustom:   NewACPCustomAdapter(clientOpts),
	}

	return &Registry{
		profiles:  byID,
		executors: executors,
	}, nil
}

// Profiles returns defensive copies of all registered profiles sorted by
// ProfileID.
func (r *Registry) Profiles() []Profile {
	if r == nil {
		return nil
	}
	ids := make([]string, 0, len(r.profiles))
	for id := range r.profiles {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]Profile, 0, len(ids))
	for _, id := range ids {
		out = append(out, r.profiles[id].Clone())
	}
	return out
}

// Get returns a defensive copy of the registered Profile for profileID.
func (r *Registry) Get(profileID string) (Profile, bool) {
	if r == nil {
		return Profile{}, false
	}
	p, ok := r.profiles[profileID]
	if !ok {
		return Profile{}, false
	}
	return p.Clone(), true
}

// ValidateRunRequest resolves req.ProfileID and enforces request and governance
// constraints before execution.
func (r *Registry) ValidateRunRequest(req RunRequest) (Profile, error) {
	if r == nil {
		return Profile{}, fmt.Errorf("harness registry is nil")
	}
	if err := req.Validate(); err != nil {
		return Profile{}, err
	}
	p, ok := r.profiles[req.ProfileID]
	if !ok {
		return Profile{}, fmt.Errorf("unknown harness profile %q", req.ProfileID)
	}
	mode, err := NormalizeGovernanceMode(req.GovernanceMode)
	if err != nil {
		return Profile{}, err
	}
	if mode == GovernanceTuringMCPOnly && !p.SupportsTuringMCPOnly {
		return Profile{}, fmt.Errorf("profile %q does not support %s governance mode", p.ProfileID, GovernanceTuringMCPOnly)
	}
	return p.Clone(), nil
}

// Execute resolves req.ProfileID and dispatches execution to the matching
// vendor adapter.
func (r *Registry) Execute(ctx context.Context, req RunRequest) (<-chan RunEvent, error) {
	profile, err := r.ValidateRunRequest(req)
	if err != nil {
		return nil, err
	}
	exec, ok := r.executors[profile.Vendor]
	if !ok {
		return nil, fmt.Errorf("no executor registered for vendor %q", profile.Vendor)
	}
	return exec.Execute(ctx, profile, req)
}
