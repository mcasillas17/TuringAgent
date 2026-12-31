// Package dbsecurity implements TUR-022's public-only DatabaseSecurityService,
// lifecycle state machine (OPEN / LOCKED / MIGRATING / RETIRING / RETIRED),
// gRPC lifecycle gate interceptors, automation lock failure ledger, and
// fail-closed cryptographic database retirement ceremony.
//
// Key hygiene (gate G3): raw DEK bytes are held strictly in memory inside
// dbkey.Key, never placed in env vars, DSNs, logs, audit payloads, or error
// text, and zeroed immediately on unlock completion, close, or retirement.
package dbsecurity

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/backupformat"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/dbkey"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/auth"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/db"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

// LifecycleState mirrors DatabaseLifecycleState for internal Go callers.
type LifecycleState int32

const (
	StateOpen LifecycleState = iota + 1
	StateLocked
	StateMigrating
	StateRetiring
	StateRetired
)

func (s LifecycleState) String() string {
	switch s {
	case StateOpen:
		return "open"
	case StateLocked:
		return "locked"
	case StateMigrating:
		return "migrating"
	case StateRetiring:
		return "retiring"
	case StateRetired:
		return "retired"
	default:
		return "unknown"
	}
}

func (s LifecycleState) toProto() turingv1.DatabaseLifecycleState {
	switch s {
	case StateOpen:
		return turingv1.DatabaseLifecycleState_DATABASE_LIFECYCLE_STATE_OPEN
	case StateLocked:
		return turingv1.DatabaseLifecycleState_DATABASE_LIFECYCLE_STATE_LOCKED
	case StateMigrating:
		return turingv1.DatabaseLifecycleState_DATABASE_LIFECYCLE_STATE_MIGRATING
	case StateRetiring:
		return turingv1.DatabaseLifecycleState_DATABASE_LIFECYCLE_STATE_RETIRING
	case StateRetired:
		return turingv1.DatabaseLifecycleState_DATABASE_LIFECYCLE_STATE_RETIRED
	default:
		return turingv1.DatabaseLifecycleState_DATABASE_LIFECYCLE_STATE_UNSPECIFIED
	}
}

// BootInspection describes the deterministic startup state decided BEFORE any
// database file is opened for writing or creation (TUR-022 gates G5 & G7).
type BootInspection struct {
	State        LifecycleState
	LockedReason turingv1.DatabaseLockedReason
}

// InspectBootState examines durable sentinels, swap-intent markers, wrapper
// files, and database headers read-only to decide startup state cleanly.
func InspectBootState(dbPath string, mode dbkey.EncryptionMode) (BootInspection, error) {
	if dbPath == "" || dbPath == ":memory:" {
		if mode == dbkey.ModeKeystore {
			return BootInspection{
				State:        StateLocked,
				LockedReason: turingv1.DatabaseLockedReason_DATABASE_LOCKED_REASON_AWAITING_UNLOCK,
			}, nil
		}
		return BootInspection{
			State:        StateOpen,
			LockedReason: turingv1.DatabaseLockedReason_DATABASE_LOCKED_REASON_NONE,
		}, nil
	}

	dataDir := filepath.Dir(dbPath)
	// 1. Durable retirement sentinel ALWAYS wins on restart so
	// `restart: unless-stopped` can never resurrect a key holder (G7/G11).
	if sentinel, err := readRetirementSentinel(dbkey.RetirementSentinelPath(dataDir)); err == nil {
		if sentinel.State == "retired" {
			return BootInspection{
				State:        StateRetired,
				LockedReason: turingv1.DatabaseLockedReason_DATABASE_LOCKED_REASON_NONE,
			}, nil
		}
		return BootInspection{
			State:        StateRetiring,
			LockedReason: turingv1.DatabaseLockedReason_DATABASE_LOCKED_REASON_NONE,
		}, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		// Unreadable sentinel fails closed into RETIRING.
		return BootInspection{
			State:        StateRetiring,
			LockedReason: turingv1.DatabaseLockedReason_DATABASE_LOCKED_REASON_NONE,
		}, nil
	}

	// 2. Check for an interrupted swap-intent marker. Fail closed if the
	// marker is unreadable or malformed so a corrupted swap cannot be ignored.
	if raw, err := os.ReadFile(db.SwapIntentPath(dbPath)); err == nil {
		var marker db.SwapIntentMarker
		if unmarshalErr := json.Unmarshal(raw, &marker); unmarshalErr != nil {
			return BootInspection{}, fmt.Errorf("corrupt swap-intent marker: %w", unmarshalErr)
		}
		switch marker.Direction {
		case db.MigrationDirectionRollback:
			if _, recErr := db.RecoverPendingSwapIntent(dbPath, nil); recErr != nil {
				return BootInspection{}, fmt.Errorf("recover interrupted rollback swap: %w", recErr)
			}
		case db.MigrationDirectionEncrypt, db.MigrationDirectionRotateDEK:
			if _, recErr := db.RecoverPendingSwapIntent(dbPath, nil); recErr != nil {
				return BootInspection{}, fmt.Errorf("recover interrupted encryption swap: %w", recErr)
			}
			return BootInspection{
				State:        StateLocked,
				LockedReason: classifyLockedReason(dataDir, dbPath),
			}, nil
		default:
			return BootInspection{}, fmt.Errorf("corrupt swap-intent marker: unknown direction %q", marker.Direction)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return BootInspection{}, fmt.Errorf("read swap-intent marker: %w", err)
	}

	// 2b. Check for an interrupted staged migration sentinel (TUR-022 G7):
	// restart during MIGRATING boots back into MIGRATING so the source DB
	// stays fenced until the operator explicitly cancels or resumes.
	if _, err := os.Lstat(dbkey.MigrationSentinelPath(dataDir)); err == nil {
		return BootInspection{
			State:        StateMigrating,
			LockedReason: turingv1.DatabaseLockedReason_DATABASE_LOCKED_REASON_NONE,
		}, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return BootInspection{
			State:        StateMigrating,
			LockedReason: turingv1.DatabaseLockedReason_DATABASE_LOCKED_REASON_NONE,
		}, nil
	}

	// 3. Explicit keystore encryption mode boots LOCKED without opening DB.
	if mode == dbkey.ModeKeystore {
		return BootInspection{
			State:        StateLocked,
			LockedReason: classifyLockedReason(dataDir, dbPath),
		}, nil
	}

	// 4. ModeOff: guard against silently opening an encrypted DB without a key
	// (prevents corruption or false empty-DB creation).
	if info, err := os.Lstat(dbPath); err == nil && info.Mode().IsRegular() && info.Size() > 0 {
		if plain, pErr := db.FileHeaderIsPlaintextSQLite(dbPath); pErr == nil && !plain {
			return BootInspection{
				State:        StateLocked,
				LockedReason: classifyLockedReason(dataDir, dbPath),
			}, nil
		}
	}

	return BootInspection{
		State:        StateOpen,
		LockedReason: turingv1.DatabaseLockedReason_DATABASE_LOCKED_REASON_NONE,
	}, nil
}

func classifyLockedReason(dataDir, dbPath string) turingv1.DatabaseLockedReason {
	wrapperPath := dbkey.PrimaryWrapperPath(dataDir)
	_, err := dbkey.ReadEnvelope(wrapperPath)
	switch {
	case err == nil:
		return turingv1.DatabaseLockedReason_DATABASE_LOCKED_REASON_AWAITING_UNLOCK
	case errors.Is(err, os.ErrNotExist):
		if info, statErr := os.Lstat(dbPath); statErr == nil && info.Mode().IsRegular() && info.Size() > 0 {
			if plain, pErr := db.FileHeaderIsPlaintextSQLite(dbPath); pErr == nil && !plain {
				return turingv1.DatabaseLockedReason_DATABASE_LOCKED_REASON_KEY_LOSS
			}
		}
		return turingv1.DatabaseLockedReason_DATABASE_LOCKED_REASON_AWAITING_UNLOCK
	default:
		return turingv1.DatabaseLockedReason_DATABASE_LOCKED_REASON_WRAPPER_CORRUPT
	}
}

// Options configures DatabaseSecurityService.
type Options struct {
	DatabasePath      string
	SkillsRoot        string
	EncryptionMode    dbkey.EncryptionMode
	IntegrationKeyHex string
	PublicTLSEnabled  bool
	InitialState      LifecycleState
	InitialReason     turingv1.DatabaseLockedReason

	// OnAttachDatabase is called under the exclusive lifecycle write lock when
	// UnlockDatabase, StartEncryptionMigration, or RecoverFromKeyLoss opens a
	// database handle that should become live in the orchestrator.
	OnAttachDatabase func(ctx context.Context, database *db.DB) error
	// OnQuiesceLoops is called before closing the database for migration or
	// retirement so background loops stop touching SQLite.
	OnQuiesceLoops func()
	// OnResumeLoops restarts background loops after a migration or recovery
	// returns to OPEN.
	OnResumeLoops func()
}

type retirementSentinel struct {
	State                      string             `json:"state"`
	UpdatedAt                  string             `json:"updated_at"`
	VerifiedEligibility        bool               `json:"verified_eligibility,omitempty"`
	CustodyClass               dbkey.CustodyClass `json:"custody_class,omitempty"`
	RetiredManagedArtifacts    []string           `json:"retired_managed_artifacts,omitempty"`
	DisclosedExternalArtifacts []string           `json:"disclosed_external_artifacts,omitempty"`
	EncryptedFilePaths         []string           `json:"encrypted_file_paths,omitempty"`
	ResidualStorageBytes       int64              `json:"residual_storage_bytes,omitempty"`
}

const (
	// maxLockFailureLedgerLines bounds automation-locked-failures.jsonl so a
	// long lock window never grows disk unboundedly.
	maxLockFailureLedgerLines = 1000
)

// AutomationLockFailureRecord is one content-free durable failure entry written
// when a scheduled automation fires while LOCKED, MIGRATING, or RETIRING (G6).
type AutomationLockFailureRecord struct {
	Timestamp  string `json:"timestamp"`
	State      string `json:"state"`
	ReasonCode string `json:"reason_code"`
}

// Server implements turingv1.DatabaseSecurityServiceServer and owns the
// lifecycle gate interceptors and active in-memory DEK.
type Server struct {
	turingv1.UnimplementedDatabaseSecurityServiceServer

	repo              *repository.Repository
	dbPath            string
	dataDir           string
	skillsRoot        string
	backupsRoot       string
	encryptionMode    dbkey.EncryptionMode
	integrationKeyHex string
	publicTLSEnabled  bool
	inContainer       bool
	cipherVersion     string

	onAttachDatabase func(ctx context.Context, database *db.DB) error
	onQuiesceLoops   func()
	onResumeLoops    func()

	// transitionMu serializes lifecycle state transitions (unlock, migration,
	// key-loss recovery, retirement) so two transitions never interleave.
	transitionMu sync.Mutex

	// gateMu serializes database detach/swap/close transitions (write lock)
	// against all ordinary gRPC/HTTP/scheduler data handlers (read lock).
	// fencing is set before cancelling active streams so no new stream can
	// re-acquire gateMu.RLock() while a transition waits for gateMu.Lock().
	gateMu  sync.RWMutex
	fencing atomic.Bool
	state   atomic.Int32

	streamMu      sync.Mutex
	streamSeq     atomic.Uint64
	activeStreams map[uint64]context.CancelFunc

	mu                sync.Mutex
	lockedReason      turingv1.DatabaseLockedReason
	activeKey         *dbkey.Key
	migProgress       *db.MigrationProgressSnapshot
	migCancel         context.CancelFunc
	migLastError      string
	migBatchHook      func(batchIndex int64, tableName string, rowsInBatch int) error
	migBudget         time.Duration
	migMaxRows        int
	migMaxBytes       int
	lockFailMu        sync.Mutex
	lockFailCount     atomic.Int64
	lastLockFailState string
	lastLockFailAt    time.Time
	now               func() time.Time
}

func New(repo *repository.Repository, opts Options) *Server {
	dataDir := ""
	if opts.DatabasePath != "" && opts.DatabasePath != ":memory:" {
		dataDir = filepath.Dir(opts.DatabasePath)
	}
	backupsRoot := ""
	if dataDir != "" {
		backupsRoot = filepath.Join(dataDir, "backups")
	}
	mode := opts.EncryptionMode
	if mode == "" {
		mode = dbkey.ModeOff
	}
	initialState := opts.InitialState
	if initialState == 0 {
		initialState = StateOpen
	}
	initialReason := opts.InitialReason
	if initialReason == turingv1.DatabaseLockedReason_DATABASE_LOCKED_REASON_UNSPECIFIED {
		initialReason = turingv1.DatabaseLockedReason_DATABASE_LOCKED_REASON_NONE
	}
	cipherVer, _ := db.SQLCipherCompiledIn()
	s := &Server{
		repo:              repo,
		dbPath:            opts.DatabasePath,
		dataDir:           dataDir,
		skillsRoot:        opts.SkillsRoot,
		backupsRoot:       backupsRoot,
		encryptionMode:    mode,
		integrationKeyHex: opts.IntegrationKeyHex,
		publicTLSEnabled:  opts.PublicTLSEnabled,
		inContainer:       isRunningInContainer(),
		cipherVersion:     cipherVer,
		onAttachDatabase:  opts.OnAttachDatabase,
		onQuiesceLoops:    opts.OnQuiesceLoops,
		onResumeLoops:     opts.OnResumeLoops,
		activeStreams:     make(map[uint64]context.CancelFunc),
		lockedReason:      initialReason,
		now:               func() time.Time { return time.Now().UTC() },
	}
	s.state.Store(int32(initialState))
	if dataDir != "" {
		s.lockFailCount.Store(countExistingLockFailures(dbkey.AutomationLockFailuresPath(dataDir)))
	}
	return s
}

// SetInContainerForTest overrides container detection for deterministic unit
// tests of Docker Compose bridge-peer validation vs native host rejection.
func (s *Server) SetInContainerForTest(v bool) {
	s.inContainer = v
}

// State returns the current lifecycle state.
func (s *Server) State() LifecycleState {
	return LifecycleState(s.state.Load())
}

// ZeroKeys zeroes any in-memory database DEK held by this server.
func (s *Server) ZeroKeys() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.activeKey != nil {
		s.activeKey.Zero()
		s.activeKey = nil
	}
}

// HasLiveKeyMaterial reports whether the orchestrator currently holds a live
// DEK in memory (used by tests and retirement zero-live-holders checks).
func (s *Server) HasLiveKeyMaterial() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.activeKey != nil && s.activeKey.Valid()
}

// SetMigrationTestTuning configures optional batch budgets and hooks for tests
// (gate G4). Never called in production.
func (s *Server) SetMigrationTestTuning(budget time.Duration, maxRows, maxBytes int, batchHook func(int64, string, int) error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.migBudget = budget
	s.migMaxRows = maxRows
	s.migMaxBytes = maxBytes
	s.migBatchHook = batchHook
}

// AllowScheduledAutomation reports whether scheduled automations are currently
// allowed without acquiring a gate lock (prefer AcquireScheduledAutomation in
// the scheduler tick loop).
func (s *Server) AllowScheduledAutomation() (bool, string, string) {
	st := s.State()
	if s.fencing.Load() {
		return false, "migrating", "automation_blocked_database_migrating"
	}
	switch st {
	case StateOpen:
		return true, st.String(), ""
	case StateLocked:
		return false, st.String(), "automation_blocked_database_locked"
	case StateMigrating:
		return false, st.String(), "automation_blocked_database_migrating"
	case StateRetiring, StateRetired:
		return false, st.String(), "automation_blocked_database_retiring"
	default:
		return false, st.String(), "automation_blocked_database_unavailable"
	}
}

// AcquireScheduledAutomation implements automations.LifecycleGate (TUR-022 G6)
// by holding gateMu.RLock() for the duration of one Tick so DetachDB/Close can
// never race with scheduler SQLite queries.
func (s *Server) AcquireScheduledAutomation() (func(), bool, string, string) {
	s.gateMu.RLock()
	allowed, st, reason := s.AllowScheduledAutomation()
	if !allowed {
		s.gateMu.RUnlock()
		return nil, false, st, reason
	}
	return s.gateMu.RUnlock, true, st, ""
}

// RecordLockedAutomationFailure durably records a content-free failure entry
// when a scheduled automation fires during LOCKED, MIGRATING, or RETIRING
// without touching the locked database or buffering work (TUR-022 G6).
// Retired databases stop appending forever, and consecutive identical-state
// entries are bounded so long lock windows never grow disk unboundedly.
func (s *Server) RecordLockedAutomationFailure(at time.Time, state, reason string) error {
	if s.State() == StateRetired || state == StateRetired.String() {
		return nil
	}
	if at.IsZero() {
		at = s.now()
	}
	s.lockFailCount.Add(1)
	if s.dataDir == "" {
		return nil
	}

	s.lockFailMu.Lock()
	defer s.lockFailMu.Unlock()
	if s.lastLockFailState == state && !s.lastLockFailAt.IsZero() && at.Sub(s.lastLockFailAt) < time.Minute {
		return nil
	}
	s.lastLockFailState = state
	s.lastLockFailAt = at

	rec := AutomationLockFailureRecord{
		Timestamp:  at.UTC().Format(time.RFC3339Nano),
		State:      state,
		ReasonCode: reason,
	}
	line, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	line = append(line, '\n')

	if err := os.MkdirAll(s.dataDir, 0o700); err != nil {
		return err
	}
	path := dbkey.AutomationLockFailuresPath(s.dataDir)
	// Keep the ledger bounded at maxLockFailureLedgerLines.
	if existing := countExistingLockFailures(path); existing >= maxLockFailureLedgerLines {
		if err := trimLockFailureLedger(path, maxLockFailureLedgerLines/2); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(line)
	syncErr := f.Sync()
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if syncErr != nil {
		return syncErr
	}
	return closeErr
}

// HTTPGateMiddleware guards non-gRPC HTTP surfaces (Inbound MCP, Inbound A2A)
// with the same database lifecycle gate as gRPC interceptors (finding #12).
func (s *Server) HTTPGateMiddleware(next http.Handler) http.Handler {
	if next == nil {
		return http.NotFoundHandler()
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.gateMu.RLock()
		defer s.gateMu.RUnlock()
		if s.fencing.Load() || s.State() != StateOpen {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"error": "database_unavailable",
				"state": s.State().String(),
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// cancellableServerStream wraps a gRPC server stream with a cancellable
// context so lifecycle transitions (migration, retirement) actively terminate
// long-lived streams (ConnectWorker, SubscribeSessionEvents) BEFORE acquiring
// gateMu.Lock(), including handlers blocked in SendMsg or RecvMsg.
type cancellableServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (c *cancellableServerStream) Context() context.Context {
	return c.ctx
}

func (c *cancellableServerStream) SendMsg(m any) error {
	if err := c.ctx.Err(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() {
		done <- c.ServerStream.SendMsg(m)
	}()
	select {
	case err := <-done:
		return err
	case <-c.ctx.Done():
		return c.ctx.Err()
	}
}

func (c *cancellableServerStream) RecvMsg(m any) error {
	if err := c.ctx.Err(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() {
		done <- c.ServerStream.RecvMsg(m)
	}()
	select {
	case err := <-done:
		return err
	case <-c.ctx.Done():
		return c.ctx.Err()
	}
}

func (s *Server) registerActiveStream(cancel context.CancelFunc) uint64 {
	id := s.streamSeq.Add(1)
	s.streamMu.Lock()
	s.activeStreams[id] = cancel
	s.streamMu.Unlock()
	return id
}

func (s *Server) unregisterActiveStream(id uint64) {
	s.streamMu.Lock()
	delete(s.activeStreams, id)
	s.streamMu.Unlock()
}

func (s *Server) cancelActiveStreams() {
	s.streamMu.Lock()
	cancels := make([]context.CancelFunc, 0, len(s.activeStreams))
	for _, cancel := range s.activeStreams {
		cancels = append(cancels, cancel)
	}
	s.streamMu.Unlock()
	for _, cancel := range cancels {
		cancel()
	}
}

// acquireExclusiveGate sets the fence flag, cancels every active long-lived
// gRPC stream so they release gateMu.RLock() promptly, and acquires the
// exclusive write lock. Callers MUST invoke release() when done.
func (s *Server) acquireExclusiveGate() func() {
	s.fencing.Store(true)
	s.cancelActiveStreams()
	s.gateMu.Lock()
	return func() {
		s.fencing.Store(false)
		s.gateMu.Unlock()
	}
}

// UnaryGateInterceptor blocks all non-status/non-security RPCs whenever the
// database is not OPEN and holds a shared read lock for the duration of data
// handlers so migration/retirement quiesces in-flight calls cleanly.
func (s *Server) UnaryGateInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if isLifecycleBypassMethod(info.FullMethod) {
			return handler(ctx, req)
		}
		s.gateMu.RLock()
		defer s.gateMu.RUnlock()
		if err := s.requireOpenRPCError(); err != nil {
			return nil, err
		}
		return handler(ctx, req)
	}
}

// StreamGateInterceptor is the streaming counterpart to UnaryGateInterceptor,
// wrapping each data stream in a cancellable context tracked by the lifecycle
// gate so transitions never deadlock behind ConnectWorker or event streams.
func (s *Server) StreamGateInterceptor() grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		if isLifecycleBypassMethod(info.FullMethod) {
			return handler(srv, ss)
		}
		s.gateMu.RLock()
		defer s.gateMu.RUnlock()
		if err := s.requireOpenRPCError(); err != nil {
			return err
		}
		streamCtx, cancel := context.WithCancel(ss.Context())
		streamID := s.registerActiveStream(cancel)
		defer func() {
			s.unregisterActiveStream(streamID)
			cancel()
		}()
		// Close the race window where acquireExclusiveGate set fencing and ran
		// cancelActiveStreams() between requireOpenRPCError() and registerActiveStream().
		if s.fencing.Load() || s.State() != StateOpen {
			cancel()
			return s.requireOpenRPCError()
		}
		return handler(srv, &cancellableServerStream{ServerStream: ss, ctx: streamCtx})
	}
}

func isLifecycleBypassMethod(fullMethod string) bool {
	if fullMethod == turingv1.HealthService_Check_FullMethodName ||
		fullMethod == turingv1.HealthService_Version_FullMethodName {
		return true
	}
	return strings.HasPrefix(fullMethod, "/turing.v1.DatabaseSecurityService/")
}

func (s *Server) requireOpenRPCError() error {
	if s.fencing.Load() {
		return status.Error(codes.FailedPrecondition, "database lifecycle transition in progress")
	}
	switch s.State() {
	case StateOpen:
		return nil
	case StateLocked:
		return status.Error(codes.FailedPrecondition, "database locked: encryption key unavailable")
	case StateMigrating:
		return status.Error(codes.FailedPrecondition, "database migrating: encryption migration in progress")
	case StateRetiring, StateRetired:
		return status.Error(codes.FailedPrecondition, "database retiring: cryptographic retirement active")
	default:
		return status.Error(codes.FailedPrecondition, "database unavailable")
	}
}

// requireLocalOwnerPeer enforces TUR-022 gate G3: mutating database security
// RPCs are restricted to the local owner client — never paired devices, never
// LAN/public peers, and strictly loopback whenever public TLS is enabled.
// When running without TLS behind Docker Compose's host-loopback port mapping
// (127.0.0.1:3000:3000), connections arrive from the Docker bridge gateway
// authenticated with PrincipalLoopbackClient; those are accepted while LAN
// and public IPs remain refused.
func (s *Server) requireLocalOwnerPeer(ctx context.Context, op string) error {
	principal, hasPrincipal := auth.PrincipalFromContext(ctx)
	if hasPrincipal && principal.Kind == auth.PrincipalDevice {
		return status.Errorf(codes.PermissionDenied, "%s is not permitted for paired remote devices", op)
	}
	if auth.IsLoopbackPeer(ctx) {
		return nil
	}
	if s.publicTLSEnabled {
		return status.Errorf(codes.PermissionDenied, "%s is restricted to loopback clients", op)
	}
	if !s.publicTLSEnabled && s.inContainer && hasPrincipal && principal.Kind == auth.PrincipalLoopbackClient && isContainerBridgePeer(ctx) {
		return nil
	}
	return status.Errorf(codes.PermissionDenied, "%s is restricted to local owner clients", op)
}

func isRunningInContainer() bool {
	_, err := os.Stat("/.dockerenv")
	return err == nil
}

// isContainerBridgePeer reports whether ctx's remote peer belongs to this
// container's own local bridge subnet (or Docker Desktop's host gateway
// 192.168.65.0/24). Only consulted when running inside a container without
// public TLS so a native host install never accepts RFC1918 LAN peers.
func isContainerBridgePeer(ctx context.Context) bool {
	remote, ok := peer.FromContext(ctx)
	if !ok || remote == nil || remote.Addr == nil {
		return false
	}
	var ip net.IP
	switch addr := remote.Addr.(type) {
	case *net.TCPAddr:
		ip = addr.IP
	case *net.UDPAddr:
		ip = addr.IP
	default:
		host, _, err := net.SplitHostPort(addr.String())
		if err != nil {
			host = addr.String()
		}
		ip = net.ParseIP(host)
	}
	if ip == nil {
		return false
	}
	if addrs, err := net.InterfaceAddrs(); err == nil {
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok || ipNet.IP == nil || ipNet.IP.IsLoopback() {
				continue
			}
			if ipNet.Contains(ip) {
				return true
			}
		}
	}
	if ip4 := ip.To4(); ip4 != nil {
		// Docker Desktop macOS userland proxy forwards host loopback through
		// 192.168.65.0/24 or the default Docker bridge 172.16.0.0/12.
		if ip4[0] == 192 && ip4[1] == 168 && ip4[2] == 65 {
			return true
		}
		if ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31 {
			return true
		}
	}
	return false
}

// --- DatabaseSecurityService RPC handlers ---

func (s *Server) GetDatabaseSecurityStatus(ctx context.Context, _ *turingv1.GetDatabaseSecurityStatusRequest) (*turingv1.DatabaseSecurityStatus, error) {
	return s.buildStatus(ctx), nil
}

func (s *Server) FetchWrapper(_ context.Context, _ *turingv1.FetchWrapperRequest) (*turingv1.FetchWrapperResponse, error) {
	if s.dataDir == "" {
		return &turingv1.FetchWrapperResponse{Present: false}, nil
	}
	env, err := dbkey.ReadEnvelope(dbkey.PrimaryWrapperPath(s.dataDir))
	if errors.Is(err, os.ErrNotExist) {
		return &turingv1.FetchWrapperResponse{Present: false}, nil
	}
	if err != nil {
		return nil, status.Error(codes.DataLoss, "database key wrapper is unreadable or corrupt")
	}
	return &turingv1.FetchWrapperResponse{
		Present:  true,
		Envelope: envelopeToProto(env),
	}, nil
}

func (s *Server) StoreWrapper(ctx context.Context, req *turingv1.StoreWrapperRequest) (*turingv1.StoreWrapperResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	if err := s.requireLocalOwnerPeer(ctx, "key wrapper storage"); err != nil {
		return nil, err
	}
	s.gateMu.RLock()
	defer s.gateMu.RUnlock()

	if st := s.State(); st == StateMigrating || st == StateRetiring || st == StateRetired {
		return nil, status.Error(codes.FailedPrecondition, "wrapper updates are forbidden while migrating or retiring")
	}
	if s.dataDir == "" {
		return nil, status.Error(codes.FailedPrecondition, "file-backed database path is required for key wrappers")
	}

	// KEK rotation commit-only step: atomically promote turing.db.dek.next ->
	// turing.db.dek without touching turing.db (TUR-022 gate G9).
	if req.GetCommitRotation() && req.GetEnvelope() == nil {
		stagedEnv, readErr := dbkey.ReadEnvelope(dbkey.RotationWrapperPath(s.dataDir))
		if readErr != nil {
			return nil, status.Error(codes.FailedPrecondition, "no valid staged key wrapper to commit")
		}
		if err := s.verifyWrapperMatchesActiveKey(stagedEnv); err != nil {
			return nil, err
		}
		if err := dbkey.CommitRotationWrapper(s.dataDir); err != nil {
			return nil, status.Error(codes.FailedPrecondition, "commit rotated key wrapper failed")
		}
		s.recordAuditBestEffort("database.key.rotated", "kek", "committed", "KEK wrapper rotation committed without touching database")
		return &turingv1.StoreWrapperResponse{Stored: true, Committed: true}, nil
	}

	env, err := protoToEnvelope(req.GetEnvelope())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := s.verifyWrapperMatchesActiveKey(env); err != nil {
		return nil, err
	}
	if req.GetStagingRotation() {
		if err := dbkey.WriteEnvelopeAtomic(dbkey.RotationWrapperPath(s.dataDir), env); err != nil {
			return nil, status.Error(codes.Internal, "stage rotated key wrapper failed")
		}
		if req.GetCommitRotation() {
			if err := dbkey.CommitRotationWrapper(s.dataDir); err != nil {
				return nil, status.Error(codes.Internal, "commit rotated key wrapper failed")
			}
			s.recordAuditBestEffort("database.key.rotated", "kek", "committed", "KEK wrapper staged and committed without touching database")
			return &turingv1.StoreWrapperResponse{Stored: true, Committed: true}, nil
		}
		return &turingv1.StoreWrapperResponse{Stored: true, Committed: false}, nil
	}

	if err := dbkey.WriteEnvelopeAtomic(dbkey.PrimaryWrapperPath(s.dataDir), env); err != nil {
		return nil, status.Error(codes.Internal, "store key wrapper failed")
	}
	return &turingv1.StoreWrapperResponse{Stored: true, Committed: true}, nil
}

// verifyWrapperMatchesActiveKey prevents overwriting a live or existing
// primary wrapper with an envelope bound to a different DEK (finding #7),
// including while LOCKED when no DEK is currently in memory.
func (s *Server) verifyWrapperMatchesActiveKey(env dbkey.Envelope) error {
	s.mu.Lock()
	var activeFP string
	if s.activeKey != nil && s.activeKey.Valid() {
		activeFP = s.activeKey.Fingerprint()
	}
	s.mu.Unlock()
	if activeFP != "" && env.DEKFingerprint != activeFP {
		return status.Error(codes.InvalidArgument, "wrapper dek_fingerprint does not match the active database encryption key")
	}
	if activeFP == "" && s.dataDir != "" {
		if existing, err := dbkey.ReadEnvelope(dbkey.PrimaryWrapperPath(s.dataDir)); err == nil && existing.DEKFingerprint != "" {
			if env.DEKFingerprint != existing.DEKFingerprint {
				return status.Error(codes.InvalidArgument, "wrapper dek_fingerprint does not match the existing primary key wrapper")
			}
		}
	}
	return nil
}

func (s *Server) UnlockDatabase(ctx context.Context, req *turingv1.UnlockDatabaseRequest) (*turingv1.UnlockDatabaseResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	// Immediately zero the incoming protobuf DEK byte slice when done (G3).
	defer dbkey.ZeroBytes(req.Dek)

	// Gate G3: Unlock RPC is strictly bound to local owner clients.
	if err := s.requireLocalOwnerPeer(ctx, "database unlock"); err != nil {
		return nil, err
	}

	st := s.State()
	if st == StateRetiring || st == StateRetired {
		return nil, status.Error(codes.FailedPrecondition, "database retiring: unlock refused")
	}
	if st == StateMigrating {
		return nil, status.Error(codes.FailedPrecondition, "database migrating: cannot unlock while migration is active")
	}

	key, err := dbkey.NewKey(req.GetDek())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid database encryption key")
	}
	keyOwned := false
	defer func() {
		if !keyOwned {
			key.Zero()
		}
	}()

	// Enforce TUR-022 key-domain separation (gate G3).
	if s.integrationKeyHex != "" && key.EqualsCredentialKeyHex(s.integrationKeyHex) {
		return nil, status.Error(codes.InvalidArgument, dbkey.ErrKeyDomainCollision.Error())
	}

	// Already open: verify the supplied key matches if currently encrypted (finding #21).
	if st == StateOpen {
		s.mu.Lock()
		var activeFP string
		if s.activeKey != nil && s.activeKey.Valid() {
			activeFP = s.activeKey.Fingerprint()
		}
		s.mu.Unlock()
		if activeFP != "" && key.Fingerprint() != activeFP {
			return nil, status.Error(codes.FailedPrecondition, db.ErrWrongDatabaseKey.Error())
		}
		return &turingv1.UnlockDatabaseResponse{Status: s.buildStatus(ctx)}, nil
	}

	s.transitionMu.Lock()
	defer s.transitionMu.Unlock()
	releaseGate := s.acquireExclusiveGate()
	defer releaseGate()

	if s.State() != StateLocked {
		return nil, status.Error(codes.FailedPrecondition, "database is not locked")
	}

	// Complete any pending swap-intent forward before opening (G4).
	if s.dbPath != "" && s.dbPath != ":memory:" {
		if _, recErr := db.RecoverPendingSwapIntent(s.dbPath, nil); recErr != nil {
			return nil, status.Error(codes.Internal, "failed to recover interrupted migration swap")
		}
	}

	// Distinguish a still-plaintext database awaiting first encryption from an
	// already-encrypted database awaiting unlock.
	var database *db.DB
	isPlaintext := false
	if s.dbPath != "" && s.dbPath != ":memory:" {
		info, statErr := os.Lstat(s.dbPath)
		switch {
		case errors.Is(statErr, os.ErrNotExist):
			// Gate G5: NEVER create an empty database over a missing encrypted DB!
			s.setLockedReason(turingv1.DatabaseLockedReason_DATABASE_LOCKED_REASON_KEY_LOSS)
			return nil, status.Error(codes.FailedPrecondition, "database locked: encrypted database file is missing")
		case statErr != nil:
			return nil, status.Error(codes.Internal, "database locked: unable to inspect database file")
		case info.Size() > 0:
			plain, pErr := db.FileHeaderIsPlaintextSQLite(s.dbPath)
			if pErr == nil && plain {
				isPlaintext = true
			}
		}
	}

	if isPlaintext {
		database, err = db.OpenExisting(s.dbPath)
	} else {
		database, err = db.OpenWithOptions(s.dbPath, db.OpenOptions{
			Key:               key,
			Create:            false,
			JournalMode:       "WAL",
			IntegrationKeyHex: s.integrationKeyHex,
		})
	}
	if err != nil {
		if errors.Is(err, db.ErrCipherUnavailable) {
			return nil, status.Error(codes.FailedPrecondition, db.ErrCipherUnavailable.Error())
		}
		if errors.Is(err, db.ErrWrongDatabaseKey) {
			s.setLockedReason(turingv1.DatabaseLockedReason_DATABASE_LOCKED_REASON_WRONG_KEY)
			return nil, status.Error(codes.FailedPrecondition, db.ErrWrongDatabaseKey.Error())
		}
		return nil, status.Error(codes.FailedPrecondition, "database locked: unable to open database with supplied key")
	}

	if s.onAttachDatabase != nil {
		if err := s.onAttachDatabase(ctx, database); err != nil {
			_ = database.Close()
			return nil, status.Error(codes.Internal, "initialize unlocked database failed")
		}
	} else if s.repo != nil {
		s.repo.AttachDB(database)
	}

	s.mu.Lock()
	if s.activeKey != nil {
		s.activeKey.Zero()
	}
	if !isPlaintext {
		s.activeKey = key
		keyOwned = true
	}
	s.lockedReason = turingv1.DatabaseLockedReason_DATABASE_LOCKED_REASON_NONE
	s.mu.Unlock()

	s.state.Store(int32(StateOpen))
	if s.onResumeLoops != nil {
		s.onResumeLoops()
	}
	return &turingv1.UnlockDatabaseResponse{Status: s.buildStatus(ctx)}, nil
}

func (s *Server) StartEncryptionMigration(ctx context.Context, req *turingv1.StartEncryptionMigrationRequest) (*turingv1.StartEncryptionMigrationResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	defer dbkey.ZeroBytes(req.NewDek)

	if err := s.requireLocalOwnerPeer(ctx, "encryption migration"); err != nil {
		return nil, err
	}
	if s.dbPath == "" || s.dbPath == ":memory:" {
		return nil, status.Error(codes.FailedPrecondition, "encryption migration requires a file-backed database")
	}

	var dir db.MigrationDirection
	switch req.GetDirection() {
	case turingv1.EncryptionMigrationDirection_ENCRYPTION_MIGRATION_DIRECTION_ENCRYPT:
		dir = db.MigrationDirectionEncrypt
	case turingv1.EncryptionMigrationDirection_ENCRYPTION_MIGRATION_DIRECTION_ROTATE_DEK:
		dir = db.MigrationDirectionRotateDEK
	case turingv1.EncryptionMigrationDirection_ENCRYPTION_MIGRATION_DIRECTION_ROLLBACK:
		dir = db.MigrationDirectionRollback
	default:
		return nil, status.Error(codes.InvalidArgument, "migration direction is required")
	}

	var newKey *dbkey.Key
	var newWrapper *dbkey.Envelope
	if dir == db.MigrationDirectionEncrypt || dir == db.MigrationDirectionRotateDEK {
		var err error
		newKey, err = dbkey.NewKey(req.GetNewDek())
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid new database encryption key")
		}
		if s.integrationKeyHex != "" && newKey.EqualsCredentialKeyHex(s.integrationKeyHex) {
			newKey.Zero()
			return nil, status.Error(codes.InvalidArgument, dbkey.ErrKeyDomainCollision.Error())
		}
		// Require a matching wrapped-key envelope so the swap-intent marker
		// atomically commits the wrapper beside the encrypted DB (finding #7).
		if req.GetNewWrapper() == nil {
			newKey.Zero()
			return nil, status.Error(codes.InvalidArgument, "new_wrapper envelope is required for encrypt and rotate_dek migrations")
		}
		env, envErr := protoToEnvelope(req.GetNewWrapper())
		if envErr != nil {
			newKey.Zero()
			return nil, status.Error(codes.InvalidArgument, envErr.Error())
		}
		if env.DEKFingerprint != newKey.Fingerprint() {
			newKey.Zero()
			return nil, status.Error(codes.InvalidArgument, "new_wrapper dek_fingerprint does not match new_dek")
		}
		newWrapper = &env
	}

	// Finding #16: rotating the DEK or rolling back leaves any existing
	// encrypted backups bound to the old DEK; require explicit acknowledgement.
	if (dir == db.MigrationDirectionRotateDEK || dir == db.MigrationDirectionRollback) && !req.GetAcknowledgeExistingEncryptedBackups() {
		if count := s.countEncryptedManagedBackups(); count > 0 {
			if newKey != nil {
				newKey.Zero()
			}
			return nil, status.Errorf(
				codes.FailedPrecondition,
				"%d existing encrypted backup(s) remain bound to the previous database key; set acknowledge_existing_encrypted_backups=true or take a fresh backup after migrating",
				count,
			)
		}
	}

	s.transitionMu.Lock()
	defer s.transitionMu.Unlock()

	releaseGate := s.acquireExclusiveGate()
	if s.State() != StateOpen {
		releaseGate()
		if newKey != nil {
			newKey.Zero()
		}
		return nil, status.Error(codes.FailedPrecondition, "database must be open before starting encryption migration")
	}

	// Capture source key (if currently encrypted).
	var srcKey *dbkey.Key
	s.mu.Lock()
	if s.activeKey != nil && s.activeKey.Valid() {
		var err error
		srcKey, err = s.activeKey.Clone()
		if err != nil {
			s.mu.Unlock()
			releaseGate()
			if newKey != nil {
				newKey.Zero()
			}
			return nil, status.Error(codes.Internal, "clone active key failed")
		}
	}
	budget := s.migBudget
	maxRows := s.migMaxRows
	maxBytes := s.migMaxBytes
	batchHook := s.migBatchHook
	migCtx, migCancel := context.WithCancel(context.Background())
	s.migCancel = migCancel
	s.migLastError = ""
	s.migProgress = &db.MigrationProgressSnapshot{Direction: dir}
	s.mu.Unlock()

	s.state.Store(int32(StateMigrating))
	if s.onQuiesceLoops != nil {
		s.onQuiesceLoops()
	}
	// Close live DB handle cleanly before staged copy & finalize.
	if s.repo != nil {
		if prev := s.repo.DetachDB(); prev != nil {
			_ = prev.Close()
		}
	}
	releaseGate()

	defer func() {
		migCancel()
		if srcKey != nil {
			srcKey.Zero()
		}
	}()

	res, migErr := db.RunEncryptionMigration(migCtx, db.EncryptionMigrationOptions{
		Direction:         dir,
		DBPath:            s.dbPath,
		SourceKey:         srcKey,
		TargetKey:         newKey,
		TargetWrapper:     newWrapper,
		IntegrationKeyHex: s.integrationKeyHex,
		BatchBudget:       budget,
		BatchMaxRows:      maxRows,
		BatchMaxBytes:     maxBytes,
		BatchHook:         batchHook,
		OnProgress: func(snap db.MigrationProgressSnapshot) {
			s.mu.Lock()
			copied := snap
			s.migProgress = &copied
			s.mu.Unlock()
		},
	})

	// Re-acquire exclusive gate to reopen the authoritative database (new key
	// on success, original key on cancel/failure) and restore OPEN.
	releaseReopen := s.acquireExclusiveGate()
	defer releaseReopen()

	s.mu.Lock()
	s.migCancel = nil
	s.migProgress = nil
	if migErr != nil {
		s.migLastError = migErr.Error()
	}
	s.mu.Unlock()

	var reopenKey *dbkey.Key
	if migErr == nil {
		reopenKey = newKey
	} else {
		if newKey != nil {
			newKey.Zero()
		}
		reopenKey = srcKey
	}

	var reopened *db.DB
	var openErr error
	if reopenKey != nil && reopenKey.Valid() {
		reopened, openErr = db.OpenEncryptedExisting(s.dbPath, reopenKey)
	} else {
		reopened, openErr = db.OpenExisting(s.dbPath)
	}
	if openErr != nil {
		s.state.Store(int32(StateLocked))
		s.setLockedReason(turingv1.DatabaseLockedReason_DATABASE_LOCKED_REASON_AWAITING_UNLOCK)
		if newKey != nil {
			newKey.Zero()
		}
		return nil, status.Error(codes.Internal, "reopen database after migration failed")
	}

	// Finding #20: detach reattach from the caller's RPC cancellation context
	// so a client disconnect mid-migration never strands the reopened DB.
	reattachCtx, cancelReattach := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancelReattach()
	if s.onAttachDatabase != nil {
		if err := s.onAttachDatabase(reattachCtx, reopened); err != nil {
			_ = reopened.Close()
			s.state.Store(int32(StateLocked))
			if newKey != nil {
				newKey.Zero()
			}
			return nil, status.Error(codes.Internal, "reattach database after migration failed")
		}
	} else if s.repo != nil {
		s.repo.AttachDB(reopened)
	}

	if migErr == nil {
		s.mu.Lock()
		if s.activeKey != nil {
			s.activeKey.Zero()
		}
		s.activeKey = newKey
		if dir == db.MigrationDirectionRollback {
			s.encryptionMode = dbkey.ModeOff
		} else {
			s.encryptionMode = dbkey.ModeKeystore
		}
		s.mu.Unlock()
	} else if s.dataDir != "" {
		// Original DB reopened cleanly after a failed/cancelled migration;
		// clear the migration sentinel unless a swap-intent marker exists so
		// the next restart does not boot fenced into MIGRATING.
		if _, swapErr := os.Lstat(db.SwapIntentPath(s.dbPath)); errors.Is(swapErr, os.ErrNotExist) {
			_ = os.Remove(dbkey.MigrationSentinelPath(s.dataDir))
			_ = syncDirPath(s.dataDir)
		}
	}

	s.state.Store(int32(StateOpen))
	if s.onResumeLoops != nil {
		s.onResumeLoops()
	}

	if migErr != nil {
		if errors.Is(migErr, db.ErrMigrationCancelled) {
			return nil, status.Error(codes.Canceled, "encryption migration cancelled; original database preserved")
		}
		if errors.Is(migErr, db.ErrPredecessorAlreadyPresent) {
			return nil, status.Error(codes.FailedPrecondition, migErr.Error())
		}
		if errors.Is(migErr, db.ErrCipherUnavailable) {
			return nil, status.Error(codes.FailedPrecondition, db.ErrCipherUnavailable.Error())
		}
		return nil, status.Error(codes.Internal, "encryption migration failed; original database preserved")
	}

	switch dir {
	case db.MigrationDirectionEncrypt:
		s.recordAuditBestEffort("database.encryption.migrated", "encrypt", "completed", fmt.Sprintf("tables=%d rows=%d", res.TablesCopied, res.RowsCopied))
	case db.MigrationDirectionRotateDEK:
		s.recordAuditBestEffort("database.key.rotated", "dek", "completed", fmt.Sprintf("tables=%d rows=%d", res.TablesCopied, res.RowsCopied))
	case db.MigrationDirectionRollback:
		s.recordAuditBestEffort("database.encryption.rolled_back", "rollback", "completed", fmt.Sprintf("tables=%d rows=%d", res.TablesCopied, res.RowsCopied))
	}

	return &turingv1.StartEncryptionMigrationResponse{Status: s.buildStatus(ctx)}, nil
}

func (s *Server) CancelEncryptionMigration(ctx context.Context, _ *turingv1.CancelEncryptionMigrationRequest) (*turingv1.CancelEncryptionMigrationResponse, error) {
	if err := s.requireLocalOwnerPeer(ctx, "cancel encryption migration"); err != nil {
		return nil, err
	}
	s.mu.Lock()
	cancel := s.migCancel
	s.mu.Unlock()
	if cancel != nil {
		cancel()
		return &turingv1.CancelEncryptionMigrationResponse{
			Cancelled: true,
			Status:    s.buildStatus(ctx),
		}, nil
	}

	// If the process restarted mid-migration (G7) and booted into MIGRATING
	// with no live goroutine, clean up the interrupted staging files + sentinel
	// and transition cleanly back to LOCKED (or OPEN if plaintext in ModeOff).
	if s.State() == StateMigrating && s.dataDir != "" {
		s.transitionMu.Lock()
		defer s.transitionMu.Unlock()
		releaseGate := s.acquireExclusiveGate()
		defer releaseGate()
		if s.State() == StateMigrating {
			for _, p := range []string{
				db.EncryptionStagingPath(s.dbPath),
				db.RollbackStagingPath(s.dbPath),
				dbkey.RotationWrapperPath(s.dataDir),
				dbkey.MigrationSentinelPath(s.dataDir),
			} {
				_ = os.Remove(p)
				_ = os.Remove(p + "-wal")
				_ = os.Remove(p + "-shm")
				_ = os.Remove(p + "-journal")
			}
			_ = syncDirPath(s.dataDir)
			plain, pErr := db.FileHeaderIsPlaintextSQLite(s.dbPath)
			if s.encryptionMode == dbkey.ModeOff && pErr == nil && plain {
				if opened, oErr := db.OpenExisting(s.dbPath); oErr == nil {
					reattachCtx, cancelReattach := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
					defer cancelReattach()
					attachErr := error(nil)
					if s.onAttachDatabase != nil {
						attachErr = s.onAttachDatabase(reattachCtx, opened)
					} else if s.repo != nil {
						s.repo.AttachDB(opened)
					}
					if attachErr == nil {
						s.state.Store(int32(StateOpen))
						if s.onResumeLoops != nil {
							s.onResumeLoops()
						}
						return &turingv1.CancelEncryptionMigrationResponse{
							Cancelled: true,
							Status:    s.buildStatus(ctx),
						}, nil
					}
					_ = opened.Close()
				}
			}
			s.setLockedReason(classifyLockedReason(s.dataDir, s.dbPath))
			s.state.Store(int32(StateLocked))
			return &turingv1.CancelEncryptionMigrationResponse{
				Cancelled: true,
				Status:    s.buildStatus(ctx),
			}, nil
		}
	}

	return &turingv1.CancelEncryptionMigrationResponse{
		Cancelled: false,
		Status:    s.buildStatus(ctx),
	}, nil
}

func (s *Server) GetArtifactInventory(ctx context.Context, _ *turingv1.GetArtifactInventoryRequest) (*turingv1.GetArtifactInventoryResponse, error) {
	var openDB *db.DB
	if s.State() == StateOpen && s.repo != nil {
		openDB = s.repo.CurrentDB()
	}
	inv, err := db.BuildArtifactInventory(ctx, s.dataDir, s.dbPath, s.skillsRoot, openDB)
	if err != nil {
		return nil, status.Error(codes.Internal, "build artifact inventory failed")
	}
	entries := make([]*turingv1.ManagedArtifactEntry, 0, len(inv.Entries))
	for _, e := range inv.Entries {
		entries = append(entries, &turingv1.ManagedArtifactEntry{
			ArtifactClass:     artifactClassToProto(e.Class),
			Category:          e.Category,
			DisplayPath:       e.DisplayPath,
			SizeBytes:         e.SizeBytes,
			Encrypted:         e.Encrypted,
			PlaintextReadable: e.PlaintextReadable,
			RetiresWithDek:    e.RetiresWithDEK,
			Note:              e.Note,
		})
	}
	return &turingv1.GetArtifactInventoryResponse{
		Entries:                         entries,
		Disclosures:                     inv.Disclosures,
		LegacySkillRecoveryRows:         int32(inv.LegacySkillRecoveryRows),
		HasReadablePlaintextPredecessor: inv.HasReadablePlaintextPredecessor,
	}, nil
}

func (s *Server) DropLegacySkillRecovery(ctx context.Context, req *turingv1.DropLegacySkillRecoveryRequest) (*turingv1.DropLegacySkillRecoveryResponse, error) {
	if req == nil || !req.GetConfirmed() {
		return nil, status.Error(codes.InvalidArgument, "explicit operator confirmation is required")
	}
	if err := s.requireLocalOwnerPeer(ctx, "drop legacy skill recovery"); err != nil {
		return nil, err
	}
	if req.GetExpectedRowCount() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "expected_row_count must be positive")
	}
	s.gateMu.RLock()
	defer s.gateMu.RUnlock()
	if err := s.requireOpenRPCError(); err != nil {
		return nil, err
	}
	if s.repo == nil || s.repo.CurrentDB() == nil {
		return nil, status.Error(codes.FailedPrecondition, "database is not open")
	}
	res, err := db.DropVerifiedLegacySkillRecovery(
		ctx,
		s.repo.CurrentDB(),
		s.skillsRoot,
		s.backupsRoot,
		int(req.GetExpectedRowCount()),
		db.DefaultLegacyRecoveryBackupMaxAge,
		s.now(),
	)
	if err != nil {
		if errors.Is(err, db.ErrLegacySkillRecoveryPrecondition) {
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		}
		return nil, status.Error(codes.Internal, "drop legacy skill recovery failed")
	}
	s.recordAuditBestEffort("database.legacy_skill_recovery.dropped", "cleanup", "completed", fmt.Sprintf("rows=%d backup=%s", res.DroppedRows, res.VerifiedBackupID))
	return &turingv1.DropLegacySkillRecoveryResponse{
		DroppedRows:      int32(res.DroppedRows),
		VerifiedBackupId: res.VerifiedBackupID,
	}, nil
}

func (s *Server) RecoverFromKeyLoss(ctx context.Context, req *turingv1.RecoverFromKeyLossRequest) (*turingv1.RecoverFromKeyLossResponse, error) {
	if req == nil || !req.GetConfirmed() {
		return nil, status.Error(codes.InvalidArgument, "explicit confirmation is required for key-loss recovery")
	}
	if err := s.requireLocalOwnerPeer(ctx, "key-loss recovery"); err != nil {
		return nil, err
	}
	if s.dbPath == "" || s.dbPath == ":memory:" {
		return nil, status.Error(codes.FailedPrecondition, "file-backed database is required")
	}

	s.transitionMu.Lock()
	defer s.transitionMu.Unlock()
	releaseGate := s.acquireExclusiveGate()
	defer releaseGate()

	if s.State() != StateLocked {
		return nil, status.Error(codes.FailedPrecondition, "key-loss recovery is only permitted while the database is locked")
	}

	// Finding #10: refuse key-loss recovery if the canonical database is
	// already a readable plaintext SQLite database (no key was lost!).
	if info, statErr := os.Lstat(s.dbPath); statErr == nil && info.Mode().IsRegular() && info.Size() > 0 {
		if plain, pErr := db.FileHeaderIsPlaintextSQLite(s.dbPath); pErr == nil && plain {
			return nil, status.Error(codes.FailedPrecondition, "canonical database is already readable plaintext; unlock normally instead of running key-loss recovery")
		}
	}

	var archived string
	var err error
	switch req.GetAction() {
	case turingv1.KeyLossRecoveryAction_KEY_LOSS_RECOVERY_ACTION_PROMOTE_PREDECESSOR:
		if !req.GetAcknowledgedDataLossWindow() {
			return nil, status.Error(codes.InvalidArgument, "promoting the plaintext predecessor requires acknowledging the data-loss window since encryption")
		}
		archived, err = db.PromotePredecessorForKeyLoss(ctx, s.dbPath, s.skillsRoot)
	case turingv1.KeyLossRecoveryAction_KEY_LOSS_RECOVERY_ACTION_CREATE_FRESH_DATABASE:
		archived, err = db.CreateFreshDatabaseForKeyLoss(ctx, s.dbPath, s.skillsRoot)
	default:
		return nil, status.Error(codes.InvalidArgument, "valid recovery action is required")
	}
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}

	opened, err := db.OpenExisting(s.dbPath)
	if err != nil {
		return nil, status.Error(codes.Internal, "open recovered database failed")
	}
	if s.onAttachDatabase != nil {
		if err := s.onAttachDatabase(ctx, opened); err != nil {
			_ = opened.Close()
			return nil, status.Error(codes.Internal, "attach recovered database failed")
		}
	} else if s.repo != nil {
		s.repo.AttachDB(opened)
	}

	s.mu.Lock()
	if s.activeKey != nil {
		s.activeKey.Zero()
		s.activeKey = nil
	}
	s.encryptionMode = dbkey.ModeOff
	s.lockedReason = turingv1.DatabaseLockedReason_DATABASE_LOCKED_REASON_NONE
	s.mu.Unlock()
	s.state.Store(int32(StateOpen))
	if s.onResumeLoops != nil {
		s.onResumeLoops()
	}

	s.recordAuditBestEffort("database.key_loss.recovered", req.GetAction().String(), "completed", "archived unreadable database aside")
	archivedDisp := ""
	if archived != "" {
		archivedDisp = filepath.Join("data", filepath.Base(archived))
	}
	return &turingv1.RecoverFromKeyLossResponse{
		ArchivedUnreadablePath: archivedDisp,
		Status:                 s.buildStatus(ctx),
	}, nil
}

// CreateManagedBackup creates an in-process TUR-016b backup (encrypted with
// the active DEK when the database is encrypted) using the live database
// connection, avoiding EXCLUSIVE-lock contention with external containers
// (finding #15).
func (s *Server) CreateManagedBackup(ctx context.Context, _ *turingv1.CreateManagedBackupRequest) (*turingv1.CreateManagedBackupResponse, error) {
	if err := s.requireLocalOwnerPeer(ctx, "managed backup"); err != nil {
		return nil, err
	}
	if s.dbPath == "" || s.dbPath == ":memory:" || s.backupsRoot == "" {
		return nil, status.Error(codes.FailedPrecondition, "file-backed database is required for managed backups")
	}

	s.gateMu.RLock()
	defer s.gateMu.RUnlock()
	if err := s.requireOpenRPCError(); err != nil {
		return nil, err
	}
	curDB := s.repo.CurrentDB()
	if curDB == nil {
		return nil, status.Error(codes.FailedPrecondition, "database is not open")
	}

	var keyCopy *dbkey.Key
	s.mu.Lock()
	if s.activeKey != nil && s.activeKey.Valid() {
		cloned, err := s.activeKey.Clone()
		if err != nil {
			s.mu.Unlock()
			return nil, status.Error(codes.Internal, "clone active key for backup failed")
		}
		keyCopy = cloned
	}
	s.mu.Unlock()
	if keyCopy != nil {
		defer keyCopy.Zero()
	}

	res, err := db.CreateBackupWithOptions(ctx, s.dbPath, s.backupsRoot, db.BackupOptions{
		Key:      keyCopy,
		SourceDB: curDB,
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "create managed backup failed: %v", err)
	}
	backupID := res.Manifest.BackupID
	if backupID == "" {
		backupID = filepath.Base(res.Dir)
	}
	s.recordAuditBestEffort("database.backup.created", backupID, "completed", fmt.Sprintf("encrypted=%t", res.Manifest.Encrypted))
	return &turingv1.CreateManagedBackupResponse{
		BackupId:          backupID,
		Encrypted:         res.Manifest.Encrypted,
		DatabaseSizeBytes: res.Manifest.DatabaseSizeBytes,
		DatabaseSha256:    res.Manifest.DatabaseSHA256,
		SchemaVersion:     res.Manifest.SchemaVersion,
	}, nil
}

// DestroyPlaintextPredecessors removes legacy plaintext predecessor files
// (turing.db.pre-encryption* and superseded rollback archives) once the live
// database is verified encrypted, unblocking retirement without requiring shell
// access (finding #24).
func (s *Server) DestroyPlaintextPredecessors(ctx context.Context, req *turingv1.DestroyPlaintextPredecessorsRequest) (*turingv1.DestroyPlaintextPredecessorsResponse, error) {
	if req == nil || !req.GetConfirmed() {
		return nil, status.Error(codes.InvalidArgument, "explicit confirmation is required to destroy plaintext predecessors")
	}
	if err := s.requireLocalOwnerPeer(ctx, "destroy plaintext predecessors"); err != nil {
		return nil, err
	}
	if s.dbPath == "" || s.dbPath == ":memory:" || s.dataDir == "" {
		return nil, status.Error(codes.FailedPrecondition, "file-backed database is required")
	}

	s.gateMu.RLock()
	defer s.gateMu.RUnlock()
	if err := s.requireOpenRPCError(); err != nil {
		return nil, err
	}
	if !s.HasLiveKeyMaterial() {
		return nil, status.Error(codes.FailedPrecondition, "cannot remove plaintext predecessors while the live database is not encrypted")
	}
	if plain, err := db.FileHeaderIsPlaintextSQLite(s.dbPath); err != nil || plain {
		return nil, status.Error(codes.FailedPrecondition, "canonical database is not encrypted; preserving plaintext predecessors")
	}

	dbBase := filepath.Base(s.dbPath)
	entries, err := os.ReadDir(s.dataDir)
	if err != nil {
		return nil, status.Error(codes.Internal, "inspect data directory failed")
	}
	var removed []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if name == dbBase+".pre-encryption" ||
			strings.HasPrefix(name, dbBase+".pre-encryption-") ||
			strings.HasPrefix(name, dbBase+".pre-encryption.") {
			full := filepath.Join(s.dataDir, name)
			if rmErr := os.Remove(full); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
				return nil, status.Errorf(codes.Internal, "remove predecessor %s failed", name)
			}
			removed = append(removed, filepath.Join("data", name))
		}
	}
	_ = syncDirPath(s.dataDir)
	if len(removed) > 0 {
		s.recordAuditBestEffort("database.predecessor.destroyed", "predecessor", "completed", fmt.Sprintf("removed=%d", len(removed)))
	}
	return &turingv1.DestroyPlaintextPredecessorsResponse{
		RemovedPaths: removed,
		Status:       s.buildStatus(ctx),
	}, nil
}

// RetireDatabase executes TUR-022's 6-step fail-closed cryptographic database
// retirement ceremony (gates G7, G11, G12). Supports two-phase execution:
//   - prepare_only=true  (Phase 1): validates eligibility & predecessor sweep,
//     writes & fsyncs the retiring sentinel, cancels streams, quiesces loops,
//     closes SQLite, and zeroes the orchestrator DEK BEFORE the client destroys
//     the hardware KEK (finding #5).
//   - prepare_only=false (Phase 2 or direct single-shot): completes wrapper
//     destruction (resuming cleanly from a verified retiring sentinel even if
//     crashed mid-Phase-2, finding #9), writes & fsyncs the receipt, and
//     transitions to RETIRED.
func (s *Server) RetireDatabase(ctx context.Context, req *turingv1.RetireDatabaseRequest) (*turingv1.RetireDatabaseResponse, error) {
	if req == nil || !req.GetConfirmed() {
		return nil, status.Error(codes.InvalidArgument, "explicit operator confirmation is required to retire the database")
	}
	if err := s.requireLocalOwnerPeer(ctx, "database retirement"); err != nil {
		return nil, err
	}
	if !req.GetClientKeyHolderQuiesced() {
		return nil, status.Error(codes.FailedPrecondition, "retirement requires confirming the desktop unlock agent has zeroed its DEK buffer and quiesced")
	}
	if !req.GetPrepareOnly() && !req.GetKekDestroyedInKeystore() {
		return nil, status.Error(codes.FailedPrecondition, "retirement requires destroying the hardware-bound KEK in the host keystore")
	}
	if s.dataDir == "" {
		return nil, status.Error(codes.FailedPrecondition, "file-backed database is required for retirement")
	}

	s.transitionMu.Lock()
	defer s.transitionMu.Unlock()

	if st := s.State(); st == StateMigrating {
		return nil, status.Error(codes.FailedPrecondition, "database migrating: wait for or cancel the active migration before retiring")
	} else if st == StateRetired {
		return nil, status.Error(codes.FailedPrecondition, "database is already retired")
	}

	sentinelPath := dbkey.RetirementSentinelPath(s.dataDir)
	existingSentinel, sentinelErr := readRetirementSentinel(sentinelPath)
	hasPreparedSentinel := sentinelErr == nil && existingSentinel.State == "retiring" && existingSentinel.VerifiedEligibility

	// Validate eligibility BEFORE fencing/cancelling streams if we do not
	// already have a verified retiring sentinel from Phase 1.
	if !hasPreparedSentinel {
		env, envErr := dbkey.ReadEnvelope(dbkey.PrimaryWrapperPath(s.dataDir))
		if envErr != nil {
			return nil, status.Error(codes.FailedPrecondition, "retirement unavailable: primary managed key wrapper is missing or unreadable")
		}
		if env.CustodyClass != dbkey.CustodyRetirementEligible {
			return nil, status.Error(codes.FailedPrecondition, "retirement unavailable on this platform's key custody (encryption_only)")
		}
		if env.ExternalWrapperState != dbkey.ExternalWrapperNoneConfirmed {
			return nil, status.Error(codes.FailedPrecondition, "retirement blocked: external wrapper state is unknown or a recoverable external wrapper exists")
		}
	}

	// Acquire exclusive write lock (cancelling active streams first) to
	// quiesce every in-flight data handler cleanly (finding #1 + G11).
	releaseGate := s.acquireExclusiveGate()
	defer releaseGate()

	if st := s.State(); st == StateMigrating {
		return nil, status.Error(codes.FailedPrecondition, "database migrating: wait for or cancel the active migration before retiring")
	} else if st == StateRetired {
		return nil, status.Error(codes.FailedPrecondition, "database is already retired")
	}

	var custody dbkey.CustodyClass
	var retiredManaged []string
	var disclosedExternal []string
	var encryptedFilePaths []string
	var residualBytes int64

	if hasPreparedSentinel {
		// Resume Phase 2 cleanly from the verified Phase 1 sentinel even if a
		// crash occurred after primary wrapper destruction (finding #9).
		custody = existingSentinel.CustodyClass
		retiredManaged = append([]string(nil), existingSentinel.RetiredManagedArtifacts...)
		disclosedExternal = append([]string(nil), existingSentinel.DisclosedExternalArtifacts...)
		encryptedFilePaths = append([]string(nil), existingSentinel.EncryptedFilePaths...)
		residualBytes = existingSentinel.ResidualStorageBytes
	} else {
		// Step 1 & 2 re-verified under exclusive gateMu.
		env, envErr := dbkey.ReadEnvelope(dbkey.PrimaryWrapperPath(s.dataDir))
		if envErr != nil {
			return nil, status.Error(codes.FailedPrecondition, "retirement unavailable: primary managed key wrapper is missing or unreadable")
		}
		if env.CustodyClass != dbkey.CustodyRetirementEligible {
			return nil, status.Error(codes.FailedPrecondition, "retirement unavailable on this platform's key custody (encryption_only)")
		}
		if env.ExternalWrapperState != dbkey.ExternalWrapperNoneConfirmed {
			return nil, status.Error(codes.FailedPrecondition, "retirement blocked: external wrapper state is unknown or a recoverable external wrapper exists")
		}
		var openDB *db.DB
		if s.repo != nil {
			openDB = s.repo.CurrentDB()
		}
		inv, err := db.BuildArtifactInventory(ctx, s.dataDir, s.dbPath, s.skillsRoot, openDB)
		if err != nil {
			return nil, status.Error(codes.Internal, "inspect managed artifact inventory failed")
		}
		if inv.HasReadablePlaintextPredecessor {
			return nil, status.Error(codes.FailedPrecondition, "retirement blocked: a readable managed plaintext predecessor or plaintext backup remains in the inventory")
		}
		custody = env.CustodyClass
		for _, entry := range inv.Entries {
			switch entry.Class {
			case db.ArtifactClassManagedDatabase:
				if entry.RetiresWithDEK {
					retiredManaged = append(retiredManaged, entry.DisplayPath)
					encryptedFilePaths = append(encryptedFilePaths, entry.AbsPath)
					residualBytes += entry.SizeBytes
				}
			case db.ArtifactClassDisclosedExternal:
				disclosedExternal = append(disclosedExternal, entry.DisplayPath)
				residualBytes += entry.SizeBytes
			}
		}

		// Step 3: Fencing — write & fsync durable retirement sentinel (plus
		// parent dir fsync) BEFORE closing handles or destroying wrappers so
		// any restart lands in RETIRING and never resurrects a key holder.
		prepared := retirementSentinel{
			State:                      "retiring",
			UpdatedAt:                  s.now().UTC().Format(time.RFC3339Nano),
			VerifiedEligibility:        true,
			CustodyClass:               custody,
			RetiredManagedArtifacts:    retiredManaged,
			DisclosedExternalArtifacts: disclosedExternal,
			EncryptedFilePaths:         encryptedFilePaths,
			ResidualStorageBytes:       residualBytes,
		}
		if err := writeRetirementSentinelRecord(sentinelPath, prepared); err != nil {
			return nil, status.Error(codes.Internal, "write retirement sentinel failed")
		}
		s.state.Store(int32(StateRetiring))
	}

	// Step 4: Quiesce — stop background loops, checkpoint & close DB handles,
	// and zero orchestrator's in-memory DEK -> zero live key holders confirmed.
	if s.onQuiesceLoops != nil {
		s.onQuiesceLoops()
	}
	if s.repo != nil {
		if prev := s.repo.DetachDB(); prev != nil {
			_, _ = prev.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`)
			_ = prev.Close()
		}
	}
	s.ZeroKeys()

	// Phase 1 stops here so the desktop unlock agent can destroy the hardware
	// KEK only AFTER eligibility, predecessor sweep, fencing, and quiesce have
	// all succeeded (finding #5).
	if req.GetPrepareOnly() {
		return &turingv1.RetireDatabaseResponse{
			Status: s.buildStatus(ctx),
		}, nil
	}

	// Step 5: Destruction — destroy every managed wrapper (primary, rotation
	// staging, and any leftover temp files). Optionally delete encrypted DB
	// files as hygiene; unreachability comes from key destruction.
	destroyedWrappers, err := dbkey.DestroyManagedWrappers(s.dataDir)
	if err != nil {
		return nil, status.Error(codes.Internal, "destroy managed key wrappers failed")
	}

	if req.GetRemoveEncryptedFiles() {
		var remainingBytes int64
		for _, p := range encryptedFilePaths {
			if info, sErr := os.Lstat(p); sErr == nil {
				if rmErr := os.Remove(p); rmErr == nil {
					if residualBytes >= info.Size() {
						residualBytes -= info.Size()
					}
					continue
				}
				remainingBytes += info.Size()
			}
		}
		_ = syncDirPath(s.dataDir)
		_ = remainingBytes
	}

	// Step 6: Durable human-readable retirement receipt + finalize sentinel.
	retiredAt := s.now().UTC().Format(time.RFC3339)
	receipt := &turingv1.DatabaseRetirementReceipt{
		RetiredAt:                  retiredAt,
		CustodyClass:               custodyToProto(custody),
		ZeroLiveKeyHolders:         !s.HasLiveKeyMaterial() && req.GetClientKeyHolderQuiesced(),
		ClientKeyHolderQuiesced:    req.GetClientKeyHolderQuiesced(),
		DestroyedWrappers:          destroyedWrappers,
		RetiredManagedArtifacts:    retiredManaged,
		DisclosedExternalArtifacts: disclosedExternal,
		ResidualStorageBytes:       residualBytes,
		HonestyNotice:              dbkey.HonestyNotice,
	}
	if err := writeRetirementReceipt(dbkey.RetirementReceiptPath(s.dataDir), receipt); err != nil {
		return nil, status.Error(codes.Internal, "write retirement receipt failed")
	}
	finalSentinel := retirementSentinel{
		State:                      "retired",
		UpdatedAt:                  s.now().UTC().Format(time.RFC3339Nano),
		VerifiedEligibility:        true,
		CustodyClass:               custody,
		RetiredManagedArtifacts:    retiredManaged,
		DisclosedExternalArtifacts: disclosedExternal,
		ResidualStorageBytes:       residualBytes,
	}
	if err := writeRetirementSentinelRecord(sentinelPath, finalSentinel); err != nil {
		return nil, status.Error(codes.Internal, "finalize retirement sentinel failed")
	}
	s.state.Store(int32(StateRetired))

	return &turingv1.RetireDatabaseResponse{
		Receipt: receipt,
		Status:  s.buildStatus(ctx),
	}, nil
}

func (s *Server) countEncryptedManagedBackups() int {
	if s.backupsRoot == "" {
		return 0
	}
	entries, err := os.ReadDir(s.backupsRoot)
	if err != nil {
		return 0
	}
	count := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if manifest, err := backupformat.InspectBackupDir(filepath.Join(s.backupsRoot, entry.Name())); err == nil && manifest.Encrypted {
			count++
		}
	}
	return count
}

// --- Status & mapping helpers ---

func (s *Server) buildStatus(ctx context.Context) *turingv1.DatabaseSecurityStatus {
	st := s.State()
	s.mu.Lock()
	reason := s.lockedReason
	mode := s.encryptionMode
	hasActiveKey := s.activeKey != nil && s.activeKey.Valid()
	var progCopy *db.MigrationProgressSnapshot
	if s.migProgress != nil {
		c := *s.migProgress
		progCopy = &c
	}
	lastErr := s.migLastError
	s.mu.Unlock()

	// Finding #21: report plaintext DB unlocked under keystore mode honestly
	// as plaintext_pending_encryption rather than misrepresenting it as active.
	reportedMode := string(mode)
	if st == StateOpen && mode == dbkey.ModeKeystore && !hasActiveKey {
		reportedMode = "plaintext_pending_encryption"
	}

	custody := dbkey.CustodyEncryptionOnly
	extState := dbkey.ExternalWrapperUnknown
	wrapperPresent := false
	if s.dataDir != "" {
		if env, err := dbkey.ReadEnvelope(dbkey.PrimaryWrapperPath(s.dataDir)); err == nil {
			wrapperPresent = true
			custody = env.CustodyClass
			extState = env.ExternalWrapperState
		}
	}

	var openDB *db.DB
	if st == StateOpen && s.repo != nil {
		openDB = s.repo.CurrentDB()
	}
	inv, _ := db.BuildArtifactInventory(ctx, s.dataDir, s.dbPath, s.skillsRoot, openDB)

	var blockers []string
	if !wrapperPresent {
		blockers = append(blockers, "no managed database key wrapper present")
	}
	if custody != dbkey.CustodyRetirementEligible {
		blockers = append(blockers, "retirement unavailable on this platform's key custody (encryption_only)")
	}
	if extState != dbkey.ExternalWrapperNoneConfirmed {
		blockers = append(blockers, "external wrapper state is unknown or recoverable external copies may exist")
	}
	if inv.HasReadablePlaintextPredecessor {
		blockers = append(blockers, "readable managed plaintext predecessor or plaintext backup remains")
	}

	hasPredecessor := false
	predecessorDisplay := ""
	if s.dbPath != "" && s.dbPath != ":memory:" {
		pred := db.PredecessorPath(s.dbPath)
		if info, err := os.Lstat(pred); err == nil && info.Mode().IsRegular() {
			hasPredecessor = true
			predecessorDisplay = filepath.Join("data", filepath.Base(pred))
		}
	}

	var progProto *turingv1.EncryptionMigrationProgress
	if progCopy != nil || lastErr != "" {
		progProto = &turingv1.EncryptionMigrationProgress{
			Active:    progCopy != nil && st == StateMigrating,
			LastError: lastErr,
		}
		if progCopy != nil {
			progProto.Direction = directionToProto(progCopy.Direction)
			progProto.CurrentTable = progCopy.CurrentTable
			progProto.TablesCompleted = int32(progCopy.TablesCompleted)
			progProto.TablesTotal = int32(progCopy.TablesTotal)
			progProto.RowsCopied = progCopy.RowsCopied
			progProto.BatchesCompleted = progCopy.BatchesCompleted
			progProto.AdaptiveHalvings = progCopy.AdaptiveHalvings
		}
	}

	return &turingv1.DatabaseSecurityStatus{
		LifecycleState:              st.toProto(),
		EncryptionMode:              reportedMode,
		LockedReason:                reason,
		CustodyClass:                custodyToProto(custody),
		ExternalWrapperState:        externalStateToProto(extState),
		RetirementEligible:          len(blockers) == 0 && st != StateRetired,
		RetirementBlockers:          blockers,
		HasPlaintextPredecessor:     hasPredecessor,
		PredecessorDisplayName:      predecessorDisplay,
		CipherVersion:               s.cipherVersion,
		MigrationProgress:           progProto,
		LegacySkillRecoveryRowCount: int32(inv.LegacySkillRecoveryRows),
		LockedAutomationFailures:    s.lockFailCount.Load(),
		HonestyNotice:               dbkey.HonestyNotice,
	}
}

func (s *Server) setLockedReason(reason turingv1.DatabaseLockedReason) {
	s.mu.Lock()
	s.lockedReason = reason
	s.mu.Unlock()
}

func (s *Server) recordAuditBestEffort(action, target, st, reason string) {
	if s.repo == nil || s.repo.CurrentDB() == nil {
		return
	}
	payload, err := json.Marshal(map[string]any{
		"phase":  target,
		"status": st,
		"reason": reason,
	})
	if err != nil {
		return
	}
	_ = s.repo.RecordAudit(context.Background(), "", "client", "", action, target, string(payload))
}

func writeRetirementSentinelRecord(path string, rec retirementSentinel) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(dir, ".retiring-tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	committed = true
	return syncDirPath(dir)
}

func readRetirementSentinel(path string) (retirementSentinel, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return retirementSentinel{}, err
	}
	var s retirementSentinel
	if err := json.Unmarshal(raw, &s); err != nil {
		return retirementSentinel{}, err
	}
	return s, nil
}

func writeRetirementReceipt(path string, receipt *turingv1.DatabaseRetirementReceipt) error {
	dir := filepath.Dir(path)
	data, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(dir, ".receipt-tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	committed = true
	return syncDirPath(dir)
}

func syncDirPath(dir string) error {
	f, err := os.Open(dir)
	if err != nil {
		return err
	}
	syncErr := f.Sync()
	closeErr := f.Close()
	if syncErr != nil {
		return syncErr
	}
	return closeErr
}

func trimLockFailureLedger(path string, keepLines int) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
	if len(lines) <= keepLines {
		return nil
	}
	kept := strings.Join(lines[len(lines)-keepLines:], "\n") + "\n"
	tmp, err := os.CreateTemp(filepath.Dir(path), ".lockfail-tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.WriteString(kept); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	ok = true
	return syncDirPath(filepath.Dir(path))
}

func countExistingLockFailures(path string) int64 {
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer func() { _ = f.Close() }()
	var count int64
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if strings.TrimSpace(scanner.Text()) != "" {
			count++
		}
	}
	return count
}

func envelopeToProto(e dbkey.Envelope) *turingv1.WrappedKeyEnvelope {
	return &turingv1.WrappedKeyEnvelope{
		FormatVersion:        int32(e.FormatVersion),
		KekId:                e.KEKID,
		CustodyClass:         custodyToProto(e.CustodyClass),
		ExternalWrapperState: externalStateToProto(e.ExternalWrapperState),
		Algorithm:            e.Algorithm,
		WrappedDekB64:        e.WrappedDEKB64,
		DekFingerprint:       e.DEKFingerprint,
		CreatedAt:            e.CreatedAt,
		RotatedAt:            e.RotatedAt,
	}
}

func protoToEnvelope(p *turingv1.WrappedKeyEnvelope) (dbkey.Envelope, error) {
	if p == nil {
		return dbkey.Envelope{}, errors.New("wrapper envelope is required")
	}
	env := dbkey.Envelope{
		FormatVersion:        int(p.GetFormatVersion()),
		KEKID:                p.GetKekId(),
		CustodyClass:         protoToCustody(p.GetCustodyClass()),
		ExternalWrapperState: protoToExternalState(p.GetExternalWrapperState()),
		Algorithm:            p.GetAlgorithm(),
		WrappedDEKB64:        p.GetWrappedDekB64(),
		DEKFingerprint:       p.GetDekFingerprint(),
		CreatedAt:            p.GetCreatedAt(),
		RotatedAt:            p.GetRotatedAt(),
	}
	if env.FormatVersion == 0 {
		env.FormatVersion = dbkey.EnvelopeFormatVersion
	}
	if err := env.Validate(); err != nil {
		return dbkey.Envelope{}, err
	}
	return env, nil
}

func custodyToProto(c dbkey.CustodyClass) turingv1.KeyCustodyClass {
	if c == dbkey.CustodyRetirementEligible {
		return turingv1.KeyCustodyClass_KEY_CUSTODY_CLASS_RETIREMENT_ELIGIBLE
	}
	return turingv1.KeyCustodyClass_KEY_CUSTODY_CLASS_ENCRYPTION_ONLY
}

func protoToCustody(p turingv1.KeyCustodyClass) dbkey.CustodyClass {
	if p == turingv1.KeyCustodyClass_KEY_CUSTODY_CLASS_RETIREMENT_ELIGIBLE {
		return dbkey.CustodyRetirementEligible
	}
	return dbkey.CustodyEncryptionOnly
}

func externalStateToProto(e dbkey.ExternalWrapperState) turingv1.ExternalWrapperState {
	switch e {
	case dbkey.ExternalWrapperNoneConfirmed:
		return turingv1.ExternalWrapperState_EXTERNAL_WRAPPER_STATE_NONE_CONFIRMED
	case dbkey.ExternalWrapperRecoverableExists:
		return turingv1.ExternalWrapperState_EXTERNAL_WRAPPER_STATE_RECOVERABLE_EXTERNAL_EXISTS
	default:
		return turingv1.ExternalWrapperState_EXTERNAL_WRAPPER_STATE_UNKNOWN
	}
}

func protoToExternalState(p turingv1.ExternalWrapperState) dbkey.ExternalWrapperState {
	switch p {
	case turingv1.ExternalWrapperState_EXTERNAL_WRAPPER_STATE_NONE_CONFIRMED:
		return dbkey.ExternalWrapperNoneConfirmed
	case turingv1.ExternalWrapperState_EXTERNAL_WRAPPER_STATE_RECOVERABLE_EXTERNAL_EXISTS:
		return dbkey.ExternalWrapperRecoverableExists
	default:
		return dbkey.ExternalWrapperUnknown
	}
}

func directionToProto(d db.MigrationDirection) turingv1.EncryptionMigrationDirection {
	switch d {
	case db.MigrationDirectionEncrypt:
		return turingv1.EncryptionMigrationDirection_ENCRYPTION_MIGRATION_DIRECTION_ENCRYPT
	case db.MigrationDirectionRotateDEK:
		return turingv1.EncryptionMigrationDirection_ENCRYPTION_MIGRATION_DIRECTION_ROTATE_DEK
	case db.MigrationDirectionRollback:
		return turingv1.EncryptionMigrationDirection_ENCRYPTION_MIGRATION_DIRECTION_ROLLBACK
	default:
		return turingv1.EncryptionMigrationDirection_ENCRYPTION_MIGRATION_DIRECTION_UNSPECIFIED
	}
}

func artifactClassToProto(c db.ArtifactClass) turingv1.ArtifactInventoryClass {
	switch c {
	case db.ArtifactClassManagedDatabase:
		return turingv1.ArtifactInventoryClass_ARTIFACT_INVENTORY_CLASS_MANAGED_DATABASE
	case db.ArtifactClassManagedWrapper:
		return turingv1.ArtifactInventoryClass_ARTIFACT_INVENTORY_CLASS_MANAGED_WRAPPER
	case db.ArtifactClassDisclosedExternal:
		return turingv1.ArtifactInventoryClass_ARTIFACT_INVENTORY_CLASS_DISCLOSED_EXTERNAL
	default:
		return turingv1.ArtifactInventoryClass_ARTIFACT_INVENTORY_CLASS_UNSPECIFIED
	}
}
