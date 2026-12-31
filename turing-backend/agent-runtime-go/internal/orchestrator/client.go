package orchestrator

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/memory"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type Client struct {
	conn         *grpc.ClientConn
	token        string
	runtime      turingv1.RuntimeServiceClient
	sessions     turingv1.SessionServiceClient
	approvals    turingv1.ApprovalServiceClient
	mcp          turingv1.McpRegistryServiceClient
	integrations turingv1.IntegrationServiceClient
	webhooks     turingv1.WebhookServiceClient
	xtools       turingv1.XToolServiceClient
	memory       turingv1.MemoryServiceClient
	skills       turingv1.SkillServiceClient
	team         turingv1.TeamServiceClient
	web          turingv1.WebServiceClient
	a2a          turingv1.A2AServiceClient
	attachments  turingv1.AttachmentServiceClient
}

const defaultApprovalWaitTimeout = 71 * time.Second

// Dial builds the orchestrator client. The dial is lazy: the connection is
// established on the first RPC, and the worker loop already retries, so no
// blocking wait is needed here.
//
// "passthrough:///" preserves DialContext's resolver behaviour — addr is the
// Docker service name in ORCHESTRATOR_GRPC_ADDR and must reach the dialer
// verbatim rather than going through NewClient's default DNS resolver.
func Dial(_ context.Context, addr string, token string) (*Client, error) {
	conn, err := grpc.NewClient("passthrough:///"+addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	// NewClient starts the channel IDLE; DialContext connected eagerly in the
	// background. Connect() keeps startup behaviour unchanged so the first RPC
	// does not also pay for the handshake.
	conn.Connect()
	return New(conn, token), nil
}

func New(conn *grpc.ClientConn, token string) *Client {
	return &Client{
		conn:         conn,
		token:        token,
		runtime:      turingv1.NewRuntimeServiceClient(conn),
		sessions:     turingv1.NewSessionServiceClient(conn),
		approvals:    turingv1.NewApprovalServiceClient(conn),
		mcp:          turingv1.NewMcpRegistryServiceClient(conn),
		integrations: turingv1.NewIntegrationServiceClient(conn),
		webhooks:     turingv1.NewWebhookServiceClient(conn),
		xtools:       turingv1.NewXToolServiceClient(conn),
		memory:       turingv1.NewMemoryServiceClient(conn),
		skills:       turingv1.NewSkillServiceClient(conn),
		team:         turingv1.NewTeamServiceClient(conn),
		web:          turingv1.NewWebServiceClient(conn),
		a2a:          turingv1.NewA2AServiceClient(conn),
		attachments:  turingv1.NewAttachmentServiceClient(conn),
	}
}

func (c *Client) FetchAttachmentForRuntime(ctx context.Context, runID, assignmentAttemptID, attachmentID string) (*turingv1.Attachment, []byte, error) {
	resp, err := c.attachments.FetchAttachmentForRuntime(c.withAuth(ctx), &turingv1.FetchAttachmentForRuntimeRequest{
		RunId:               runID,
		AssignmentAttemptId: assignmentAttemptID,
		AttachmentId:        attachmentID,
	})
	if err != nil {
		return nil, nil, err
	}
	return resp.GetAttachment(), resp.GetContent(), nil
}

func (c *Client) Close() error {
	if c == nil || c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

func (c *Client) ConnectWorker(ctx context.Context) (turingv1.RuntimeService_ConnectWorkerClient, error) {
	return c.runtime.ConnectWorker(c.withAuth(ctx))
}

func (c *Client) FetchMessages(ctx context.Context, sessionID string, beforeMessageID string) ([]llm.ChatMessage, error) {
	const historyLimit = 50
	resp, err := c.sessions.ListMessages(c.withAuth(ctx), &turingv1.ListMessagesRequest{
		SessionId:       sessionID,
		BeforeMessageId: beforeMessageID,
		Limit:           int32(historyLimit),
	})
	if err != nil {
		return nil, err
	}
	messages := messagesBeforeAnchor(resp.GetMessages(), beforeMessageID)
	out := make([]llm.ChatMessage, 0, len(messages))
	for _, message := range messages {
		mapped, ok, err := historyMessage(message)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, mapped)
		}
	}
	if len(out) > historyLimit {
		out = out[len(out)-historyLimit:]
	}
	return out, nil
}

// FetchLatestSessionSummary loads the newest durable MEM-014 summary strictly
// preceding beforeMessageID, or nil when none exists.
func (c *Client) FetchLatestSessionSummary(ctx context.Context, sessionID string, beforeMessageID string) (*turingv1.SessionSummary, error) {
	resp, err := c.sessions.ListSessionSummaries(c.withAuth(ctx), &turingv1.ListSessionSummariesRequest{
		SessionId:       sessionID,
		BeforeMessageId: beforeMessageID,
		Limit:           1,
	})
	if err != nil {
		return nil, err
	}
	summaries := resp.GetSummaries()
	if len(summaries) == 0 {
		return nil, nil
	}
	return summaries[0], nil
}

// SaveSessionSummary persists one source-linked MEM-014 summary through the
// internal RuntimeService RPC.
func (c *Client) SaveSessionSummary(ctx context.Context, req *turingv1.SaveSessionSummaryRequest) (*turingv1.SessionSummary, error) {
	return c.runtime.SaveSessionSummary(c.withAuth(ctx), req)
}

// cmd/runtime passes this client as the recaller's Searcher. Asserted here so a
// change to either side is caught at compile time in this package, rather than
// only where they are wired together.
var (
	_ memory.Searcher           = (*Client)(nil)
	_ memory.StructuredRecaller = (*Client)(nil)
)

// RecallMessages runs a single structured, server-ranked recall RPC (MEM-004,
// MEM-016, MEM-013), replacing per-term SearchMessages fan-out.
func (c *Client) RecallMessages(ctx context.Context, req memory.RecallRequest) ([]memory.RecalledHit, error) {
	mode := turingv1.RecallMatchMode_RECALL_MATCH_MODE_TERMS
	if req.MatchMode == "phrase" {
		mode = turingv1.RecallMatchMode_RECALL_MATCH_MODE_PHRASE
	}
	resp, err := c.sessions.RecallMessages(c.withAuth(ctx), &turingv1.RecallMessagesRequest{
		Terms:               req.Terms,
		MatchMode:           mode,
		IncludeSessionId:    req.IncludeSessionID,
		ExcludeSessionId:    req.ExcludeSessionID,
		CurrentSessionId:    req.CurrentSessionID,
		SemanticQuery:       req.SemanticQuery,
		Limit:               int32(req.Limit),
		RunId:               req.RunID,
		ExcludeToolEvidence: req.ExcludeToolEvidence,
	})
	if err != nil {
		return nil, err
	}
	hits := resp.GetHits()
	out := make([]memory.RecalledHit, 0, len(hits))
	for _, hit := range hits {
		message := hit.GetMessage()
		if ev := hit.GetToolEvidence(); ev != nil {
			createdAt := message.GetCreatedAt().AsTime()
			if ev.GetCreatedAt() != nil {
				createdAt = ev.GetCreatedAt().AsTime()
			}
			out = append(out, memory.RecalledHit{
				Excerpt: memory.Excerpt{
					MessageID:   ev.GetEvidenceId(),
					SessionID:   ev.GetSessionId(),
					Role:        "tool",
					ContentType: backendegress.ToolEvidenceContentType,
					Content:     message.GetContent(),
					CreatedAt:   createdAt,
					ToolEvidence: &memory.ToolEvidenceMeta{
						EvidenceID:  ev.GetEvidenceId(),
						RunID:       ev.GetRunId(),
						ToolCallID:  ev.GetToolCallId(),
						ServerName:  ev.GetServerName(),
						ToolName:    ev.GetToolName(),
						SourceLabel: ev.GetSourceLabel(),
						TrustClass:  ev.GetTrustClass(),
					},
					PrimarySource: "tool_evidence",
					Score:         hit.GetScore(),
				},
				Score:        hit.GetScore(),
				MatchedTerms: int(hit.GetMatchedTerms()),
				Snippet:      hit.GetSnippet(),
				MatchSources: append([]string(nil), hit.GetMatchSources()...),
			})
			continue
		}
		role, ok := chatRole(message.GetRole())
		if !ok {
			continue
		}
		out = append(out, memory.RecalledHit{
			Excerpt: memory.Excerpt{
				MessageID:   message.GetMessageId(),
				SessionID:   message.GetSessionId(),
				Role:        role,
				ContentType: message.GetContentType(),
				Content:     message.GetContent(),
				CreatedAt:   message.GetCreatedAt().AsTime(),
				Score:       hit.GetScore(),
			},
			Score:        hit.GetScore(),
			MatchedTerms: int(hit.GetMatchedTerms()),
			Snippet:      hit.GetSnippet(),
			MatchSources: append([]string(nil), hit.GetMatchSources()...),
		})
	}
	return out, nil
}

// Note the orchestrator treats the query as an exact phrase, so callers should
// pass a single term rather than a sentence (see the memory package).
func (c *Client) SearchMessages(
	ctx context.Context,
	query string,
	sessionID string,
	excludedSessionID string,
	limit int,
) ([]memory.Excerpt, error) {
	resp, err := c.sessions.SearchMessages(c.withAuth(ctx), &turingv1.SearchMessagesRequest{
		Query:            query,
		SessionId:        sessionID,
		Limit:            int32(limit),
		ExcludeSessionId: excludedSessionID,
	})
	if err != nil {
		return nil, err
	}
	messages := resp.GetMessages()
	out := make([]memory.Excerpt, 0, len(messages))
	for _, message := range messages {
		role, ok := chatRole(message.GetRole())
		if !ok {
			continue
		}
		out = append(out, memory.Excerpt{
			// Carry the row id through: recall dedupes on it, and two distinct rows
			// can share a session, a timestamp and a body.
			MessageID:   message.GetMessageId(),
			SessionID:   message.GetSessionId(),
			Role:        role,
			ContentType: message.GetContentType(),
			Content:     message.GetContent(),
			CreatedAt:   message.GetCreatedAt().AsTime(),
		})
	}
	return out, nil
}

func messagesBeforeAnchor(messages []*turingv1.Message, beforeMessageID string) []*turingv1.Message {
	if beforeMessageID == "" {
		return messages
	}
	for index, message := range messages {
		if message.GetMessageId() == beforeMessageID {
			return messages[:index]
		}
	}
	return messages
}

func (c *Client) GetApprovalState(ctx context.Context, approvalID string) (*turingv1.RuntimeApprovalState, error) {
	return c.approvals.GetApprovalForRuntime(c.withAuth(ctx), &turingv1.GetApprovalForRuntimeRequest{ApprovalId: approvalID})
}

func (c *Client) WaitForApprovalToken(ctx context.Context, approvalID string, pollInterval time.Duration, timeout time.Duration) (string, error) {
	if pollInterval <= 0 {
		pollInterval = time.Second
	}
	if timeout <= 0 {
		timeout = defaultApprovalWaitTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		state, err := c.GetApprovalState(ctx, approvalID)
		if err != nil {
			if !isTransientApprovalPollError(ctx, err) {
				return "", err
			}
		} else {
			switch state.GetStatus() {
			case turingv1.ApprovalStatus_APPROVAL_STATUS_APPROVED:
				if state.GetApprovalToken() == "" {
					return "", errors.New("approval token is missing")
				}
				return state.GetApprovalToken(), nil
			case turingv1.ApprovalStatus_APPROVAL_STATUS_DENIED:
				return "", terminalApprovalError{message: "approval denied"}
			case turingv1.ApprovalStatus_APPROVAL_STATUS_EXPIRED:
				return "", terminalApprovalError{message: "approval expired"}
			case turingv1.ApprovalStatus_APPROVAL_STATUS_CONSUMED:
				return "", errors.New("approval already consumed")
			}
		}
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("approval timed out: %w", ctx.Err())
		case <-ticker.C:
		}
	}
}

func isTransientApprovalPollError(ctx context.Context, err error) bool {
	switch status.Code(err) {
	case codes.Unavailable, codes.ResourceExhausted, codes.Aborted:
		return true
	case codes.DeadlineExceeded:
		return ctx.Err() == nil
	default:
		return false
	}
}

type terminalApprovalError struct {
	message string
}

func (e terminalApprovalError) Error() string     { return e.message }
func (e terminalApprovalError) RunTerminal() bool { return true }

func (c *Client) ConsumeApproval(ctx context.Context, approvalID string) error {
	_, err := c.approvals.ConsumeApproval(c.withAuth(ctx), &turingv1.ConsumeApprovalRequest{ApprovalId: approvalID})
	return err
}

func (c *Client) ListMCPServers(ctx context.Context) (*turingv1.ListMcpServersResponse, error) {
	return c.mcp.ListMcpServers(c.withAuth(ctx), &turingv1.ListMcpServersRequest{})
}

func (c *Client) CallRegisteredMCPTool(
	ctx context.Context,
	request *turingv1.CallRegisteredMcpToolRequest,
) (*turingv1.CallRegisteredMcpToolResponse, error) {
	return c.mcp.CallRegisteredMcpTool(c.withAuth(ctx), request)
}

func (c *Client) ListIntegrationTools(ctx context.Context) (*turingv1.ListIntegrationToolsResponse, error) {
	return c.integrations.ListIntegrationTools(c.withAuth(ctx), &turingv1.ListIntegrationToolsRequest{})
}

func (c *Client) CallIntegrationTool(ctx context.Context, request *turingv1.CallIntegrationToolRequest) (*turingv1.CallIntegrationToolResponse, error) {
	return c.integrations.CallIntegrationTool(c.withAuth(ctx), request)
}

func (c *Client) ListWebhookTools(ctx context.Context) (*turingv1.ListWebhookToolsResponse, error) {
	return c.webhooks.ListWebhookTools(c.withAuth(ctx), &turingv1.ListWebhookToolsRequest{})
}

func (c *Client) CallWebhookTool(ctx context.Context, request *turingv1.CallWebhookToolRequest) (*turingv1.CallWebhookToolResponse, error) {
	return c.webhooks.CallWebhookTool(c.withAuth(ctx), request)
}

func (c *Client) ListXTools(ctx context.Context) (*turingv1.ListXToolsResponse, error) {
	return c.xtools.ListXTools(c.withAuth(ctx), &turingv1.ListXToolsRequest{})
}

func (c *Client) CallXTool(ctx context.Context, request *turingv1.CallXToolRequest) (*turingv1.CallXToolResponse, error) {
	return c.xtools.CallXTool(c.withAuth(ctx), request)
}

// ListMemoryTools and CallMemoryTool are the memory service's internal facet.
// The identity layer refuses every other method on this connection, so these
// two are the whole of what a runtime can ask memory for: what exists, and run
// one of them. Reading the vault and deciding a proposal stay the user's.
func (c *Client) ListMemoryTools(ctx context.Context) (*turingv1.ListMemoryToolsResponse, error) {
	return c.memory.ListMemoryTools(c.withAuth(ctx), &turingv1.ListMemoryToolsRequest{})
}

func (c *Client) CallMemoryTool(ctx context.Context, request *turingv1.CallMemoryToolRequest) (*turingv1.CallMemoryToolResponse, error) {
	return c.memory.CallMemoryTool(c.withAuth(ctx), request)
}

func (c *Client) RecordMemoryTraces(ctx context.Context, request *turingv1.RecordMemoryTracesRequest) (*turingv1.RecordMemoryTracesResponse, error) {
	return c.memory.RecordMemoryTraces(c.withAuth(ctx), request)
}

func (c *Client) RecordToolEvidence(ctx context.Context, request *turingv1.RecordToolEvidenceRequest) (*turingv1.RecordToolEvidenceResponse, error) {
	return c.memory.RecordToolEvidence(c.withAuth(ctx), request)
}

// ListTeamTools and CallTeamTool are the team service's internal facet: the
// team tool one run was offered when it was enqueued, and a delegation through
// it. The identity layer refuses every profile method on this connection.
func (c *Client) ListTeamTools(ctx context.Context, runID string) (*turingv1.ListTeamToolsResponse, error) {
	return c.team.ListTeamTools(c.withAuth(ctx), &turingv1.ListTeamToolsRequest{RunId: runID})
}

func (c *Client) CallTeamTool(ctx context.Context, request *turingv1.CallTeamToolRequest) (*turingv1.CallTeamToolResponse, error) {
	return c.team.CallTeamTool(c.withAuth(ctx), request)
}

func (c *Client) ListWebTools(ctx context.Context) (*turingv1.ListWebToolsResponse, error) {
	return c.web.ListWebTools(c.withAuth(ctx), &turingv1.ListWebToolsRequest{})
}

func (c *Client) CallWebTool(ctx context.Context, request *turingv1.CallWebToolRequest) (*turingv1.CallWebToolResponse, error) {
	return c.web.CallWebTool(c.withAuth(ctx), request)
}

// ListA2ATools and CallA2ATool are the outbound A2A service's internal facet:
// registered, enabled peer tools and orchestrator-governed dispatch.
func (c *Client) ListA2ATools(ctx context.Context) (*turingv1.ListA2AToolsResponse, error) {
	return c.a2a.ListA2ATools(c.withAuth(ctx), &turingv1.ListA2AToolsRequest{})
}

func (c *Client) CallA2ATool(ctx context.Context, request *turingv1.CallA2AToolRequest) (*turingv1.CallA2AToolResponse, error) {
	return c.a2a.CallA2ATool(c.withAuth(ctx), request)
}

// ListSkillTools and CallSkillTool are the SkillService internal facet for
// SKL-003/SKL-004 skill candidate and improvement proposal tools.
func (c *Client) ListSkillTools(ctx context.Context) (*turingv1.ListSkillToolsResponse, error) {
	return c.skills.ListSkillTools(c.withAuth(ctx), &turingv1.ListSkillToolsRequest{})
}

func (c *Client) CallSkillTool(ctx context.Context, request *turingv1.CallSkillToolRequest) (*turingv1.CallSkillToolResponse, error) {
	return c.skills.CallSkillTool(c.withAuth(ctx), request)
}

func (c *Client) withAuth(ctx context.Context) context.Context {
	if c.token == "" {
		return ctx
	}
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+c.token)
}

// historyMessage maps one stored message into model history. Role-system rows
// are written only by the orchestrator, and they never reach a model as system
// text: a join's results become a freshly framed user-role message, and any
// other — a stop notice, or a type this worker does not know — is omitted, so
// an unrecognized row fails closed. That mapping is part of team protocol 1.
func historyMessage(message *turingv1.Message) (llm.ChatMessage, bool, error) {
	rawSum := sha256.Sum256([]byte(message.GetContent()))
	rawHash := hex.EncodeToString(rawSum[:])
	if message.GetRole() == turingv1.MessageRole_MESSAGE_ROLE_SYSTEM {
		if message.GetContentType() != backendegress.DelegationResultsContentType {
			return llm.ChatMessage{}, false, nil
		}
		framed, err := backendegress.FrameRetrievedContent(backendegress.DelegationResultsFraming(), []byte(message.GetContent()))
		if err != nil {
			return llm.ChatMessage{}, false, fmt.Errorf("frame delegation results: %w", err)
		}
		return llm.ChatMessage{MessageID: message.GetMessageId(), Sequence: message.GetSequence(), RawContentSHA256: rawHash, Role: "user", Content: framed}, true, nil
	}
	role, ok := chatRole(message.GetRole())
	if !ok {
		return llm.ChatMessage{}, false, nil
	}
	content := message.GetContent()
	if message.GetRole() == turingv1.MessageRole_MESSAGE_ROLE_USER &&
		message.GetContentType() == backendegress.WatchEventContentType {
		framed, err := backendegress.FrameWatchEvent(content)
		if err != nil {
			return llm.ChatMessage{}, false, fmt.Errorf("frame watch event: %w", err)
		}
		content = framed
	}
	// Preserve lightweight metadata awareness for attachments on prior turns
	// without re-sending raw binary bytes, and ensure attachment-only user
	// turns never serialize as empty (which Anthropic drops).
	if len(message.GetAttachments()) > 0 {
		notes := make([]string, 0, len(message.GetAttachments()))
		for _, att := range message.GetAttachments() {
			notes = append(notes, fmt.Sprintf("[Attached %s: %s (%s)]", att.GetKind(), att.GetDisplayName(), att.GetMimeType()))
		}
		suffix := strings.Join(notes, " ")
		if strings.TrimSpace(content) == "" {
			content = suffix
		} else {
			content = content + "\n" + suffix
		}
	}
	return llm.ChatMessage{MessageID: message.GetMessageId(), Sequence: message.GetSequence(), RawContentSHA256: rawHash, Role: role, Content: content}, true, nil
}

func chatRole(role turingv1.MessageRole) (string, bool) {
	switch role {
	case turingv1.MessageRole_MESSAGE_ROLE_SYSTEM:
		return "system", true
	case turingv1.MessageRole_MESSAGE_ROLE_USER:
		return "user", true
	case turingv1.MessageRole_MESSAGE_ROLE_ASSISTANT:
		return "assistant", true
	default:
		return "", false
	}
}
