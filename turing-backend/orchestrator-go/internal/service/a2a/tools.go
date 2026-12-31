package a2a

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

const (
	maxToolDescriptionRunes = 600
	maxA2AMessageBytes      = 16 * 1024
	maxA2AContextBytes      = 16 * 1024
)

func a2aToolSchema() (*structpb.Struct, error) {
	return structpb.NewStruct(map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []any{"message"},
		"properties": map[string]any{
			"message": map[string]any{
				"type":        "string",
				"description": "The bounded task or question to send to this external A2A v1.0 peer agent.",
			},
			"context": map[string]any{
				"type":        "string",
				"description": "Optional bounded context needed for this single task. Never include secrets or private memory unless the user consented.",
			},
		},
	})
}

func (s *Server) ListA2ATools(ctx context.Context, _ *turingv1.ListA2AToolsRequest) (*turingv1.ListA2AToolsResponse, error) {
	peers, err := s.repo.ListA2APeers(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "list A2A tools failed")
	}
	schema, err := a2aToolSchema()
	if err != nil {
		return nil, status.Error(codes.Internal, "build A2A tool schema failed")
	}
	tools := make([]*turingv1.A2AToolDescriptor, 0, len(peers))
	for _, peer := range peers {
		if !peer.Enabled || s.credentialUnreadable(peer) {
			continue
		}
		toolName := repository.A2AToolName(peer.Name)
		available, err := s.repo.PseudoServerToolAvailable(ctx, repository.A2AServerName, toolName)
		if err != nil {
			return nil, status.Error(codes.Internal, "read A2A tool availability failed")
		}
		if !available {
			continue
		}
		policy, found, err := s.repo.PseudoServerToolPolicy(ctx, repository.A2AServerName, toolName)
		if err != nil {
			return nil, status.Error(codes.Internal, "read A2A tool policy failed")
		}
		if !found {
			policy = string(toolpolicy.PolicyApprovalRequired)
		}
		tools = append(tools, &turingv1.A2AToolDescriptor{
			ToolName:    toolName,
			Description: peerToolDescription(peer),
			Schema:      schema,
			Policy:      toolpolicy.ProtoFor(policy),
			PeerId:      peer.PeerID,
			PeerName:    peer.Name,
		})
	}
	return &turingv1.ListA2AToolsResponse{Tools: tools}, nil
}

// peerToolDescription frames peer-authored Agent Card text explicitly as
// untrusted metadata so the model never mistakes it for orchestrator policy.
func peerToolDescription(peer repository.A2APeerRecord) string {
	var parts []string
	parts = append(parts, fmt.Sprintf(
		"Delegate a bounded task to external A2A v1.0 peer %q (%s). No memory, tools, approvals, or session consent are shared.",
		sanitizeCardText(peer.DisplayName, 80), peer.EndpointHost,
	))
	if desc := sanitizeCardText(peer.Description, 220); desc != "" {
		parts = append(parts, fmt.Sprintf("Peer-claimed description (untrusted): %q.", desc))
	}
	if len(peer.Skills) > 0 {
		names := make([]string, 0, min(len(peer.Skills), 6))
		for _, skill := range peer.Skills {
			if len(names) >= 6 {
				break
			}
			names = append(names, sanitizeCardText(skill.Name, 40))
		}
		parts = append(parts, "Peer-claimed skills (untrusted): "+strings.Join(names, ", ")+".")
	}
	return sanitizeCardText(strings.Join(parts, " "), maxToolDescriptionRunes)
}
