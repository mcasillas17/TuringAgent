package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/project-turing/mcp-files/internal/approval"
	"github.com/project-turing/mcp-files/internal/auth"
	"github.com/project-turing/mcp-files/internal/jsonrpc"
	"github.com/project-turing/mcp-files/internal/tools"
)

const maxMCPRequestBytes = 6*tools.MaxMutationContentBytes + 64*1024
const maxMCPResponseBytes = 1024 * 1024
const healthcheckTimeout = time.Second

type serverConfig struct {
	filesToken            string
	approvalJwtSecret     string
	orchestratorGRPCAddr  string
	approvalConsumerToken string
	cleanupToken          string
	sandboxRoot           string
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "healthcheck" {
		ctx, cancel := context.WithTimeout(context.Background(), healthcheckTimeout)
		defer cancel()
		if err := checkHealth(ctx, "http://127.0.0.1:7110/healthz"); err != nil {
			log.Fatal(err)
		}
		return
	}

	cfg, err := loadConfig()
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(cfg.sandboxRoot, 0700); err != nil {
		log.Fatal(err)
	}

	addr := ":7110"
	log.Printf("starting mcp-files on %s", addr)
	if err := newHTTPServer(addr, newHandler(cfg)).ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func newHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      2 * time.Minute,
		IdleTimeout:       60 * time.Second,
	}
}

func loadConfig() (serverConfig, error) {
	approvalJWTSecret := os.Getenv("TURING_APPROVAL_JWT_SECRET")
	if approvalJWTSecret == "" {
		return serverConfig{}, errors.New("TURING_APPROVAL_JWT_SECRET is required")
	}
	cleanupToken := os.Getenv("TURING_MCP_FILES_CLEANUP_TOKEN")
	if cleanupToken == "" {
		return serverConfig{}, errors.New("TURING_MCP_FILES_CLEANUP_TOKEN is required")
	}
	if cleanupToken == os.Getenv("MCP_FILES_TOKEN_GENERAL") || cleanupToken == os.Getenv("TURING_APPROVAL_CONSUMER_TOKEN") {
		return serverConfig{}, errors.New("TURING_MCP_FILES_CLEANUP_TOKEN must differ from mcp and approval-consumer tokens")
	}
	return serverConfig{
		filesToken:            os.Getenv("MCP_FILES_TOKEN_GENERAL"),
		approvalJwtSecret:     approvalJWTSecret,
		orchestratorGRPCAddr:  envOrDefault("ORCHESTRATOR_GRPC_ADDR", "turing-orchestrator:3001"),
		approvalConsumerToken: os.Getenv("TURING_APPROVAL_CONSUMER_TOKEN"),
		cleanupToken:          cleanupToken,
		sandboxRoot:           envOrDefault("FILES_SANDBOX_ROOT", "/sandbox"),
	}, nil
}

func newHandler(cfg serverConfig) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	consumer := approval.Consumer{
		OrchestratorGRPCAddr:  cfg.orchestratorGRPCAddr,
		ApprovalConsumerToken: cfg.approvalConsumerToken,
		JWTSecret:             cfg.approvalJwtSecret,
	}
	// Both are configured: the guard makes a server-issued capability mandatory
	// for every file tool call, and the approval validator remains the decision
	// gate for mutations inside it.
	filesTools := tools.NewFilesTools(cfg.sandboxRoot).
		WithApprovalValidator(consumer).
		WithProvenanceGuard(provenanceGuard{consumer: consumer})
	mux.HandleFunc("/internal/approval-preview", func(w http.ResponseWriter, r *http.Request) {
		handleApprovalPreview(w, r, filesTools, consumer)
	})
	mux.Handle("/internal/session-cleanup", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handleInternalSessionCleanup(w, r, filesTools, cfg.cleanupToken)
	}))
	mux.Handle("/internal/artifact-copy", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handleInternalArtifactCopy(w, r, filesTools, cfg.cleanupToken)
	}))
	// One registry per handler, so a cancellation can only ever reach a request
	// this same server process is currently running.
	inflight := newInflightRegistry(maxInflightCancellableRequests)
	mux.Handle("/mcp", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		agentID, err := auth.AgentFromBearer(r, cfg.filesToken)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		handleMCP(w, r, filesTools, agentID, inflight)
	}))
	return mux
}

func checkHealth(ctx context.Context, endpoint string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusNoContent {
		return fmt.Errorf("MCP health endpoint returned %s", response.Status)
	}
	return nil
}

func handleMCP(w http.ResponseWriter, r *http.Request, filesTools tools.FilesTools, agentID string, inflight *inflightRegistry) {
	// GET (open a server-to-client SSE stream) and DELETE (terminate a session)
	// are both optional in the Streamable HTTP transport. This server offers
	// neither — it never pushes to a client and keeps no session — so 405 is
	// the answer the transport defines, and a stock client carries on.
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !checkTransportHeaders(w, r) {
		return
	}

	if r.ContentLength > maxMCPRequestBytes {
		writeJSONRPCStatus(w, http.StatusRequestEntityTooLarge, jsonrpc.Response{
			JSONRPC: "2.0",
			Error:   map[string]any{"code": -32600, "message": "request body too large"},
		})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxMCPRequestBytes)
	req, requestErr := jsonrpc.DecodeRequest(r.Body)
	if requestErr != nil {
		statusCode := http.StatusOK
		var maxBytesErr *http.MaxBytesError
		if errors.As(requestErr, &maxBytesErr) {
			statusCode = http.StatusRequestEntityTooLarge
			requestErr = &jsonrpc.RequestError{
				Code:    -32600,
				Message: "request body too large",
			}
		}
		writeJSONRPCStatus(w, statusCode, jsonrpc.Response{
			JSONRPC: "2.0",
			ID:      requestErr.ID,
			Error:   map[string]any{"code": requestErr.Code, "message": requestErr.Message},
		})
		return
	}

	if req.Notification {
		if failure := validateNotificationHeaders(r, req); failure != nil {
			writeJSONRPCStatus(w, failure.status, failure.response(nil))
			return
		}
		if !notificationAllowed(req.Method) {
			// A request that is not one of the lifecycle notifications, sent
			// without an id, is dropped without doing any work. The transport
			// answers every notification 202 with no body, so serving it would
			// perform the method and discard both its result and its error.
			w.WriteHeader(http.StatusAccepted)
			return
		}
	}

	var (
		modern bool
		meta   map[string]any
	)
	if !req.Notification {
		var failure *rpcFailure
		modern, meta, failure = validateCallProtocol(r, req)
		if failure != nil {
			writeJSONRPCStatus(w, failure.status, failure.response(req.ID))
			return
		}
		if notificationAllowed(req.Method) {
			// And the inverse: a `notifications/*` method has no request form, so
			// an id-bearing one is an unsupported shape and gets the same
			// -32601 every other unsupported method gets. Answering it with a
			// result would let a caller drive the cancellation through a shape the
			// protocol does not define.
			writeJSONRPC(w, jsonrpc.Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   map[string]any{"code": -32601, "message": "method not found"},
			})
			return
		}
	}

	switch req.Method {
	case methodServerDiscover:
		if !modern {
			writeJSONRPC(w, jsonrpc.Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   map[string]any{"code": -32601, "message": "method not found"},
			})
			return
		}
		if paramsErr := validateDiscoverParams(req, meta); paramsErr != nil {
			writeJSONRPC(w, jsonrpc.Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   map[string]any{"code": paramsErr.Code, "message": paramsErr.Message},
			})
			return
		}
		writeJSONRPC(w, jsonrpc.Response{JSONRPC: "2.0", ID: req.ID, Result: discoverResult()})
	case "initialize":
		if modern {
			writeJSONRPC(w, jsonrpc.Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   map[string]any{"code": -32601, "message": "method not found"},
			})
			return
		}
		if paramsErr := validateInitializeParams(req); paramsErr != nil {
			writeJSONRPC(w, jsonrpc.Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   map[string]any{"code": paramsErr.Code, "message": paramsErr.Message},
			})
			return
		}
		writeJSONRPC(w, jsonrpc.Response{JSONRPC: "2.0", ID: req.ID, Result: initializeResult()})
	case "notifications/initialized":
		// Nothing to record: this server keeps no session, so the operation
		// phase needs no state to enter. The 202 is the whole answer.
		acceptNotification(w)
	case "notifications/cancelled":
		// Scoped to the authenticated caller: a cancellation can only ever
		// reach a request that same identity issued. An unknown or already
		// finished request is ignored, which the specification allows and the
		// transport answers with the same 202.
		if id, named := cancelledRequestID(req); named {
			inflight.cancel(agentID, id)
		}
		acceptNotification(w)
	case "ping":
		if modern {
			writeJSONRPC(w, jsonrpc.Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   map[string]any{"code": -32601, "message": "method not found"},
			})
			return
		}
		if paramsErr := rejectUnknownParams(req, "_meta"); paramsErr != nil {
			writeJSONRPC(w, jsonrpc.Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   map[string]any{"code": paramsErr.Code, "message": paramsErr.Message},
			})
			return
		}
		writeJSONRPC(w, jsonrpc.Response{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}})
	case "tools/list":
		if paramsErr := validateToolsListParams(req, modern, meta); paramsErr != nil {
			writeJSONRPC(w, jsonrpc.Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   map[string]any{"code": paramsErr.Code, "message": paramsErr.Message},
			})
			return
		}
		if modern {
			writeJSONRPC(w, jsonrpc.Response{JSONRPC: "2.0", ID: req.ID, Result: modernToolsListResult(listTools())})
			return
		}
		writeJSONRPC(w, jsonrpc.Response{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{"tools": listTools()}})
	case "tools/call":
		call, paramsErr := parseToolCallParams(req, modern, meta)
		if paramsErr != nil {
			writeJSONRPC(w, jsonrpc.Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   map[string]any{"code": paramsErr.Code, "message": paramsErr.Message},
			})
			return
		}
		call.AgentID = agentID
		if call.Name == tools.SessionCleanupTool {
			writeJSONRPC(w, jsonrpc.Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   map[string]any{"code": -32602, "message": "unknown tool"},
			})
			return
		}
		// Register before dispatching so a cancellation that arrives on
		// another connection can reach this call. Releasing on the way out
		// keeps a finished request from being "cancelled" later, and the
		// registry's own sequence check keeps this release from evicting a
		// later request that reused the same id.
		callCtx, cancelCall := context.WithCancel(r.Context())
		release, _ := inflight.add(agentID, req.ID, cancelCall)
		result, err := filesTools.CallRequestContext(callCtx, call)
		release()
		cancelCall()
		if err != nil {
			code := -32000
			if tools.IsInvalidParams(err) {
				code = -32602
			}
			writeJSONRPC(w, jsonrpc.Response{JSONRPC: "2.0", ID: req.ID, Error: map[string]any{"code": code, "message": err.Error()}})
			return
		}
		out := callToolResult(result)
		if modern {
			attachModernResultMeta(out)
		}
		writeJSONRPC(w, jsonrpc.Response{JSONRPC: "2.0", ID: req.ID, Result: out})
	default:
		writeJSONRPC(w, jsonrpc.Response{JSONRPC: "2.0", ID: req.ID, Error: map[string]any{"code": -32601, "message": "method not found"}})
	}
}

// acceptNotification is the whole answer to a notification: 202, no body. The
// two id-shape guards at the top of handleMCP are what make this correct
// without a per-call check — a notification reaches the switch only for a
// method notificationAllowed permits, and such a method never reaches it
// carrying an id. Any method added to notificationAllowed must answer here.
func acceptNotification(w http.ResponseWriter) {
	w.WriteHeader(http.StatusAccepted)
}

func listTools() []map[string]any {
	return []map[string]any{
		{
			"name":        "files.list",
			"description": "List files and directories at a sandbox-relative path.",
			"inputSchema": objectSchema(map[string]any{
				"path":  pathStringSchema(),
				"limit": integerSchema(1, 1000),
			}, []any{}),
			"policy":      "safe",
			"annotations": readOnlyAnnotations(),
		},
		{
			"name":        "files.search",
			"description": "Search UTF-8 files for a query within a sandbox-relative path.",
			"inputSchema": objectSchema(map[string]any{
				"path":  pathStringSchema(),
				"query": nonBlankStringSchema("Nonblank text to find."),
				"limit": integerSchema(1, 200),
			}, []any{"query"}),
			"policy":      "safe",
			"annotations": readOnlyAnnotations(),
		},
		{
			"name":        "files.read",
			"description": "Read a UTF-8 file from a sandbox-relative path.",
			"inputSchema": objectSchema(map[string]any{
				"path":     pathStringSchema(),
				"maxBytes": integerSchema(1, tools.MaxReadBytes),
			}, []any{"path"}),
			"policy":      "safe",
			"annotations": readOnlyAnnotations(),
		},
		{
			"name":        "files.create",
			"description": "Create a UTF-8 file at a sandbox-relative path. Requires an inspectable approval preview: before and after content must each fit within 64 KiB (65536 bytes); oversized previews cannot be approved.",
			"inputSchema": objectSchema(map[string]any{"path": pathStringSchema(), "content": contentStringSchema()}, []any{"path", "content"}),
			"policy":      "approval_required",
			"annotations": mutatingAnnotations(false),
		},
		{
			"name":        "files.update",
			"description": "Replace a UTF-8 file, optionally requiring its current SHA-256 hash. Requires an inspectable approval preview: before and after content must each fit within 64 KiB (65536 bytes); oversized previews cannot be approved.",
			"inputSchema": objectSchema(map[string]any{
				"path":         pathStringSchema(),
				"content":      contentStringSchema(),
				"expectedHash": expectedHashStringSchema(),
			}, []any{"path", "content"}),
			"policy":      "approval_required",
			"annotations": mutatingAnnotations(true),
		},
	}
}

func objectSchema(properties map[string]any, required []any) map[string]any {
	return map[string]any{
		"type":                 "object",
		"properties":           properties,
		"required":             required,
		"additionalProperties": false,
	}
}

func nonBlankStringSchema(description string) map[string]any {
	return map[string]any{
		"type":        "string",
		"minLength":   1,
		"pattern":     `\S`,
		"description": description,
	}
}

func pathStringSchema() map[string]any {
	return nonBlankStringSchema(fmt.Sprintf(
		"Sandbox-relative path limited to %d bytes, %d bytes per component, and %d components; byte limits are enforced by the server because JSON Schema maxLength counts characters.",
		tools.MaxSandboxPathBytes,
		tools.MaxSandboxComponentBytes,
		tools.MaxSandboxPathDepth,
	))
}

func contentStringSchema() map[string]any {
	return map[string]any{
		"type":        "string",
		"description": fmt.Sprintf("UTF-8 content with a %d-byte server-enforced limit; maxLength is intentionally omitted because it counts characters.", tools.MaxMutationContentBytes),
	}
}

func expectedHashStringSchema() map[string]any {
	const encodedHashLength = len("sha256:") + 64
	return map[string]any{
		"type":        "string",
		"minLength":   encodedHashLength,
		"maxLength":   encodedHashLength,
		"pattern":     `^sha256:[0-9a-f]{64}$`,
		"description": "Exact lowercase sha256: digest of the expected current content.",
	}
}

func integerSchema(minimum, maximum int) map[string]any {
	return map[string]any{"type": "integer", "minimum": minimum, "maximum": maximum}
}

func writeJSONRPC(w http.ResponseWriter, res jsonrpc.Response) {
	writeJSONRPCStatus(w, http.StatusOK, res)
}

func writeJSONRPCStatus(w http.ResponseWriter, statusCode int, res jsonrpc.Response) {
	var payload bytes.Buffer
	if err := json.NewEncoder(&payload).Encode(res); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
	if payload.Len() > maxMCPResponseBytes {
		// Discard the result, but keep the id: a conforming client matches
		// responses by id, so a null one turns a bounded failure into a call
		// that never resolves. The id cannot be what overran the cap — decodeID
		// refuses anything over maxIDBytes — so it is only dropped if the error
		// envelope is somehow still too large, which needs an id that never
		// came off the wire.
		payload.Reset()
		res.Result = nil
		res.Error = map[string]any{"code": -32603, "message": "response body too large"}
		if err := json.NewEncoder(&payload).Encode(res); err != nil {
			http.Error(w, "failed to encode response", http.StatusInternalServerError)
			return
		}
		if payload.Len() > maxMCPResponseBytes {
			payload.Reset()
			res.ID = nil
			if err := json.NewEncoder(&payload).Encode(res); err != nil {
				http.Error(w, "failed to encode response", http.StatusInternalServerError)
				return
			}
		}
	}
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(statusCode)
	_, _ = w.Write(payload.Bytes())
}

func parseToolCallParams(req jsonrpc.Request, modern bool, meta map[string]any) (tools.CallRequest, *jsonrpc.RequestError) {
	if paramsErr := rejectUnknownParams(req, "name", "arguments", "_meta"); paramsErr != nil {
		return tools.CallRequest{}, paramsErr
	}
	name, valid := req.Params["name"].(string)
	if !valid || strings.TrimSpace(name) == "" {
		return tools.CallRequest{}, jsonrpc.InvalidParams(req.ID, "name must be a non-empty string")
	}
	args := map[string]any{}
	if value, present := req.Params["arguments"]; present {
		var object bool
		args, object = value.(map[string]any)
		if !object || args == nil {
			return tools.CallRequest{}, jsonrpc.InvalidParams(req.ID, "arguments must be an object")
		}
	}
	call := tools.CallRequest{Name: name, Args: args}
	if meta != nil {
		// The allowlist is fail-closed on purpose: a capability this server is
		// not issued must be refused, not silently ignored, which is what lets
		// the orchestrator decline to send a provenance capability to a server
		// that expects none and rely on the refusal. progressToken is the
		// protocol's own member and a stock client attaches it when it asks for
		// progress, so refusing it would fail an ordinary conforming call; it is
		// accepted and ignored, because progress notifications are not
		// implemented. Modern 2026-07-28 requests additionally allow the exact
		// three SEP-2575 reserved keys, never a wildcard.
		allowedMeta := []string{"approvalToken", "provenanceToken", "progressToken"}
		if modern {
			allowedMeta = append(allowedMeta,
				metaKeyProtocolVersion,
				metaKeyClientCapabilities,
				metaKeyClientInfo,
			)
		}
		if paramsErr := validateMetaKeys(req, meta, allowedMeta...); paramsErr != nil {
			return tools.CallRequest{}, paramsErr
		}
		token, paramsErr := metaString(req, meta, "approvalToken")
		if paramsErr != nil {
			return tools.CallRequest{}, paramsErr
		}
		call.ApprovalToken = token
		token, paramsErr = metaString(req, meta, "provenanceToken")
		if paramsErr != nil {
			return tools.CallRequest{}, paramsErr
		}
		call.ProvenanceToken = token
	}
	return call, nil
}

func metaString(req jsonrpc.Request, meta map[string]any, key string) (string, *jsonrpc.RequestError) {
	value, present := meta[key]
	if !present {
		return "", nil
	}
	text, isString := value.(string)
	if !isString {
		return "", jsonrpc.InvalidParams(req.ID, "_meta."+key+" must be a string")
	}
	return text, nil
}

func validateToolsListParams(req jsonrpc.Request, modern bool, meta map[string]any) *jsonrpc.RequestError {
	if paramsErr := rejectUnknownParams(req, "cursor", "_meta"); paramsErr != nil {
		return paramsErr
	}
	if cursor, present := req.Params["cursor"]; present {
		text, valid := cursor.(string)
		if !valid {
			return jsonrpc.InvalidParams(req.ID, "cursor must be a string")
		}
		// This server returns its whole tool list in one page and never emits a
		// nextCursor, so no client can hold a cursor this server issued.
		// Honouring one by silently returning the first page again would be an
		// unsupported protocol feature quietly succeeding.
		if text != "" {
			return jsonrpc.InvalidParams(req.ID, "cursor is not supported: this server returns a single page")
		}
	}
	if modern {
		if paramsErr := validateMetaKeys(req, meta,
			metaKeyProtocolVersion,
			metaKeyClientCapabilities,
			metaKeyClientInfo,
			"progressToken",
		); paramsErr != nil {
			return paramsErr
		}
	}
	return nil
}

func rejectUnknownParams(req jsonrpc.Request, allowed ...string) *jsonrpc.RequestError {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, key := range allowed {
		allowedSet[key] = struct{}{}
	}
	for key := range req.Params {
		if _, ok := allowedSet[key]; !ok {
			return jsonrpc.InvalidParams(req.ID, "unknown params key")
		}
	}
	return nil
}

func envOrDefault(name string, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
