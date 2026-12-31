package webhooks

import (
	"context"
	"fmt"
	"strings"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	toolpolicy "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/tools"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

func (s *Server) ListWebhookTools(ctx context.Context, _ *turingv1.ListWebhookToolsRequest) (*turingv1.ListWebhookToolsResponse, error) {
	if s.sealer == nil {
		return &turingv1.ListWebhookToolsResponse{Tools: []*turingv1.WebhookToolDescriptor{}}, nil
	}
	collision, err := s.repo.WebhookNameCollision(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "list webhook tools failed")
	}
	if collision {
		return &turingv1.ListWebhookToolsResponse{Tools: []*turingv1.WebhookToolDescriptor{}}, nil
	}
	hooks, err := s.repo.ListOutboundWebhooks(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "list webhook tools failed")
	}
	live := make([]repository.OutboundWebhook, 0, len(hooks))
	for _, hook := range hooks {
		if hook.Status == repository.WebhookStatusActive && s.sealer.SealedWithThisKey(hook.CredentialHeader) {
			live = append(live, hook)
		}
	}
	if len(live) == 0 {
		return &turingv1.ListWebhookToolsResponse{Tools: []*turingv1.WebhookToolDescriptor{}}, nil
	}
	available, err := s.repo.PseudoServerToolAvailable(ctx, ServerName, ToolTrigger)
	if err != nil {
		return nil, status.Error(codes.Internal, "list webhook tools failed")
	}
	if !available {
		return &turingv1.ListWebhookToolsResponse{Tools: []*turingv1.WebhookToolDescriptor{}}, nil
	}
	policy, found, err := s.repo.PseudoServerToolPolicy(ctx, ServerName, ToolTrigger)
	if err != nil {
		return nil, status.Error(codes.Internal, "list webhook tools failed")
	}
	if !found {
		policy = "approval_required"
	}

	names := make([]any, len(live))
	targets := make([]string, len(live))
	for i, hook := range live {
		names[i] = hook.Name
		targets[i] = fmt.Sprintf("(%s, %s, %s)", hook.Name, hook.DisplayName, hook.EndpointHost)
	}
	schemaMap := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []any{"webhook_name", "payload"},
		"properties": map[string]any{
			"webhook_name": map[string]any{
				"type":        "string",
				"enum":        names,
				"description": "Registered outbound webhook target name",
			},
			"payload": map[string]any{
				"type":        "object",
				"description": "JSON object payload to send in the HTTPS POST body (max 64 KiB serialized)",
			},
			"event_type": map[string]any{
				"type":        "string",
				"description": "Optional event type label sent in X-Turing-Event-Type header",
			},
			"idempotency_key": map[string]any{
				"type":        "string",
				"description": "Optional idempotency key sent as Idempotency-Key and webhook-id header",
			},
		},
	}
	schema, err := structpb.NewStruct(schemaMap)
	if err != nil {
		return nil, status.Error(codes.Internal, "build webhook tool schema failed")
	}
	description := "Trigger a user-registered remote outbound webhook destination via signed or bearer-authenticated HTTPS POST. " +
		"Available targets: " + strings.Join(targets, ", ")
	return &turingv1.ListWebhookToolsResponse{
		Tools: []*turingv1.WebhookToolDescriptor{{
			ToolName:    ToolTrigger,
			Description: description,
			Schema:      schema,
			ReadOnly:    toolpolicy.ToolReadOnly(ServerName, ToolTrigger),
			Policy:      toolpolicy.ProtoFor(policy),
		}},
	}, nil
}
