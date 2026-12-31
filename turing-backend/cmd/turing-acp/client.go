package main

import (
	"context"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

// ChatEventStream receives streaming events for one ChatService.SendMessage RPC.
type ChatEventStream interface {
	Recv() (*turingv1.ChatStreamEvent, error)
}

// SessionEventStream receives durable session events from EventService.SubscribeSessionEvents.
type SessionEventStream interface {
	Recv() (*turingv1.TuringEvent, error)
}

// Backend abstracts Turing's authenticated public gRPC services so the ACP
// adapter can be tested against both in-memory fakes and real loopback gRPC
// servers.
type Backend interface {
	CheckHealth(ctx context.Context) (*turingv1.HealthCheckResponse, error)
	CreateSession(ctx context.Context, req *turingv1.CreateSessionRequest) (*turingv1.CreateSessionResponse, error)
	GetSession(ctx context.Context, req *turingv1.GetSessionRequest) (*turingv1.Session, error)
	ListSessions(ctx context.Context, req *turingv1.ListSessionsRequest) (*turingv1.ListSessionsResponse, error)
	ListMessages(ctx context.Context, req *turingv1.ListMessagesRequest) (*turingv1.ListMessagesResponse, error)
	PrepareRemoteEgress(ctx context.Context, req *turingv1.PrepareRemoteEgressRequest) (*turingv1.PrepareRemoteEgressResponse, error)
	SendMessage(ctx context.Context, req *turingv1.SendMessageRequest) (ChatEventStream, error)
	CancelRun(ctx context.Context, req *turingv1.CancelRunRequest) (*turingv1.CancelRunResponse, error)
	GetApprovalDetails(ctx context.Context, req *turingv1.GetApprovalDetailsRequest) (*turingv1.ApprovalDetails, error)
	ApproveApproval(ctx context.Context, req *turingv1.ApproveApprovalRequest) (*turingv1.ApprovalResponse, error)
	DenyApproval(ctx context.Context, req *turingv1.DenyApprovalRequest) (*turingv1.ApprovalResponse, error)
	ListAttention(ctx context.Context, req *turingv1.ListAttentionRequest) (*turingv1.ListAttentionResponse, error)
	ListDelegations(ctx context.Context, req *turingv1.ListDelegationsRequest) (*turingv1.ListDelegationsResponse, error)
	SubscribeSessionEvents(ctx context.Context, req *turingv1.SubscribeSessionEventsRequest) (SessionEventStream, error)
	Close() error
}

// GRPCBackend speaks to Turing's public loopback gRPC listener with a bearer
// credential (owner API key or SEC-001 scoped device token) on every RPC.
type GRPCBackend struct {
	conn      *grpc.ClientConn
	token     string
	health    turingv1.HealthServiceClient
	sessions  turingv1.SessionServiceClient
	chat      turingv1.ChatServiceClient
	approvals turingv1.ApprovalServiceClient
	attention turingv1.AttentionServiceClient
	team      turingv1.TeamServiceClient
	events    turingv1.EventServiceClient
}

// NewGRPCBackend connects to a validated loopback Turing gRPC endpoint.
func NewGRPCBackend(loopbackAddr, bearerToken string) (*GRPCBackend, error) {
	conn, err := grpc.NewClient(loopbackAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &GRPCBackend{
		conn:      conn,
		token:     bearerToken,
		health:    turingv1.NewHealthServiceClient(conn),
		sessions:  turingv1.NewSessionServiceClient(conn),
		chat:      turingv1.NewChatServiceClient(conn),
		approvals: turingv1.NewApprovalServiceClient(conn),
		attention: turingv1.NewAttentionServiceClient(conn),
		team:      turingv1.NewTeamServiceClient(conn),
		events:    turingv1.NewEventServiceClient(conn),
	}, nil
}

func (b *GRPCBackend) withAuth(ctx context.Context) context.Context {
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+b.token)
}

func (b *GRPCBackend) Close() error {
	if b.conn == nil {
		return nil
	}
	return b.conn.Close()
}

func (b *GRPCBackend) CheckHealth(ctx context.Context) (*turingv1.HealthCheckResponse, error) {
	return b.health.Check(b.withAuth(ctx), &turingv1.HealthCheckRequest{})
}

func (b *GRPCBackend) CreateSession(ctx context.Context, req *turingv1.CreateSessionRequest) (*turingv1.CreateSessionResponse, error) {
	return b.sessions.CreateSession(b.withAuth(ctx), req)
}

func (b *GRPCBackend) GetSession(ctx context.Context, req *turingv1.GetSessionRequest) (*turingv1.Session, error) {
	return b.sessions.GetSession(b.withAuth(ctx), req)
}

func (b *GRPCBackend) ListSessions(ctx context.Context, req *turingv1.ListSessionsRequest) (*turingv1.ListSessionsResponse, error) {
	return b.sessions.ListSessions(b.withAuth(ctx), req)
}

func (b *GRPCBackend) ListMessages(ctx context.Context, req *turingv1.ListMessagesRequest) (*turingv1.ListMessagesResponse, error) {
	return b.sessions.ListMessages(b.withAuth(ctx), req)
}

func (b *GRPCBackend) PrepareRemoteEgress(ctx context.Context, req *turingv1.PrepareRemoteEgressRequest) (*turingv1.PrepareRemoteEgressResponse, error) {
	return b.chat.PrepareRemoteEgress(b.withAuth(ctx), req)
}

func (b *GRPCBackend) SendMessage(ctx context.Context, req *turingv1.SendMessageRequest) (ChatEventStream, error) {
	return b.chat.SendMessage(b.withAuth(ctx), req)
}

func (b *GRPCBackend) CancelRun(ctx context.Context, req *turingv1.CancelRunRequest) (*turingv1.CancelRunResponse, error) {
	return b.chat.CancelRun(b.withAuth(ctx), req)
}

func (b *GRPCBackend) GetApprovalDetails(ctx context.Context, req *turingv1.GetApprovalDetailsRequest) (*turingv1.ApprovalDetails, error) {
	return b.approvals.GetApprovalDetails(b.withAuth(ctx), req)
}

func (b *GRPCBackend) ApproveApproval(ctx context.Context, req *turingv1.ApproveApprovalRequest) (*turingv1.ApprovalResponse, error) {
	return b.approvals.ApproveApproval(b.withAuth(ctx), req)
}

func (b *GRPCBackend) DenyApproval(ctx context.Context, req *turingv1.DenyApprovalRequest) (*turingv1.ApprovalResponse, error) {
	return b.approvals.DenyApproval(b.withAuth(ctx), req)
}

func (b *GRPCBackend) ListAttention(ctx context.Context, req *turingv1.ListAttentionRequest) (*turingv1.ListAttentionResponse, error) {
	return b.attention.ListAttention(b.withAuth(ctx), req)
}

func (b *GRPCBackend) ListDelegations(ctx context.Context, req *turingv1.ListDelegationsRequest) (*turingv1.ListDelegationsResponse, error) {
	return b.team.ListDelegations(b.withAuth(ctx), req)
}

func (b *GRPCBackend) SubscribeSessionEvents(ctx context.Context, req *turingv1.SubscribeSessionEventsRequest) (SessionEventStream, error) {
	return b.events.SubscribeSessionEvents(b.withAuth(ctx), req)
}
