package team

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	toolpolicy "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/tools"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

const (
	serverName       = "team"
	delegateToolName = "team.delegate"
	askToolName      = "team.ask"
	// The brief is all a specialist sees, so its two parts are bounded.
	maxTaskBytes    = backendegress.DelegationBriefMaxTaskBytes
	maxContextBytes = backendegress.DelegationBriefMaxContextBytes
	// maxLength counts characters, so the byte budget travels in the same
	// vendor keyword memory's tools use, and each description names the unit.
	schemaMaxBytesKeyword = "x-turing-maxBytes"
)

const delegateDescription = "Delegate a task to a specialist on your team. Answer directly whenever you can; " +
	"delegate only work that belongs to a specialist. The result arrives later, " +
	"in a follow-up turn, not in this one. After calling this, tell the user briefly what you " +
	"delegated and to whom. The specialist sees only `task`, optional `context`, any read-only " +
	"sandbox `files` you hand off, and optionally the owner's triggering message when " +
	"`include_user_message` is true — not this conversation — so put everything it needs in them."

const askDescription = "Ask another specialist on the team for bounded help via Turing's orchestrator. " +
	"Answer directly whenever you can; ask a peer only when their expertise is needed. The peer's " +
	"result arrives in a follow-up continuation of your own task, not in this turn, so finish this " +
	"turn briefly after calling this. The peer runs only with its own granted profile and tools, " +
	"and sees only `task` and optional `context` — put everything it needs in them."

// ListTeamTools renders the roster frozen onto the run's job as either
// team.delegate (for an attended chat run) or team.ask (for an eligible local
// specialist run). A run that was not offered the team gets nothing, and so
// does every run while the team is off, a name collides with `team`, or the
// tool's policy disables it.
func (s *Server) ListTeamTools(ctx context.Context, req *turingv1.ListTeamToolsRequest) (*turingv1.ListTeamToolsResponse, error) {
	runID, err := requireField("run_id", req.GetRunId())
	if err != nil {
		return nil, err
	}
	sessionKind, roster, selection, err := s.repo.RunTeamToolContext(ctx, runID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "run not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "list team tools failed")
	}
	response := &turingv1.ListTeamToolsResponse{}
	if !s.Enabled() || len(roster) == 0 {
		return response, nil
	}
	// A user's server or tool named `team` would otherwise be shadowed by, or
	// captured beside, this one: the collision turns delegation off.
	collision, err := s.repo.TeamNameCollision(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "list team tools failed")
	}
	if collision != "" {
		return response, nil
	}
	if sessionKind == "delegation" {
		return s.listAskTool(ctx, runID, roster, selection)
	}
	policy, found, err := s.repo.PseudoServerToolPolicy(ctx, serverName, delegateToolName)
	if err != nil {
		return nil, status.Error(codes.Internal, "list team tools failed")
	}
	if !found {
		policy = string(toolpolicy.DefaultPolicyFor(serverName, delegateToolName))
	}
	toolPolicy := toolpolicy.ProtoFor(policy)
	if toolPolicy == turingv1.ToolPolicy_TOOL_POLICY_DISABLED {
		return response, nil
	}
	schema, err := structpb.NewStruct(delegateSchema(roster))
	if err != nil {
		return nil, status.Error(codes.Internal, "build team tool schema failed")
	}
	response.Tools = append(response.Tools, &turingv1.TeamToolDescriptor{
		ToolName: delegateToolName, Policy: toolPolicy, Schema: schema, Enabled: true, Description: delegateDescription,
	})
	return response, nil
}

func (s *Server) listAskTool(
	ctx context.Context,
	runID string,
	roster []repository.TeamRosterEntry,
	selection repository.ToolSelection,
) (*turingv1.ListTeamToolsResponse, error) {
	response := &turingv1.ListTeamToolsResponse{}
	if !selection.Allows(repository.TeamAskTool) {
		return response, nil
	}
	parentInfo, err := s.repo.ParentDelegationContext(ctx, runID)
	if err != nil {
		return nil, status.Error(codes.Internal, "read delegation context failed")
	}
	if !parentInfo.IsDelegation || parentInfo.IsRemote || parentInfo.Depth >= s.effectiveMaxDelegationDepth() {
		return response, nil
	}
	policy, found, err := s.repo.PseudoServerToolPolicy(ctx, serverName, askToolName)
	if err != nil {
		return nil, status.Error(codes.Internal, "list team tools failed")
	}
	if !found {
		policy = string(toolpolicy.DefaultPolicyFor(serverName, askToolName))
	}
	toolPolicy := toolpolicy.ProtoFor(policy)
	if toolPolicy == turingv1.ToolPolicy_TOOL_POLICY_DISABLED {
		return response, nil
	}
	taints, err := s.repo.EffectiveRunFlowTaints(ctx, runID)
	if err != nil {
		return nil, status.Error(codes.Internal, "read flow taint failed")
	}
	eligible := make([]repository.TeamRosterEntry, 0, len(roster))
	for _, entry := range roster {
		if slices.Contains(parentInfo.AncestorProfileIDs, entry.ProfileID) {
			continue
		}
		if (len(taints) > 0 || parentInfo.RootExternalAgent) && entry.HasEgress {
			continue
		}
		eligible = append(eligible, entry)
	}
	if len(eligible) == 0 {
		return response, nil
	}
	schema, err := structpb.NewStruct(askSchema(eligible))
	if err != nil {
		return nil, status.Error(codes.Internal, "build team tool schema failed")
	}
	response.Tools = append(response.Tools, &turingv1.TeamToolDescriptor{
		ToolName: askToolName, Policy: toolPolicy, Schema: schema, Enabled: true, Description: askDescription,
	})
	return response, nil
}

func askSchema(roster []repository.TeamRosterEntry) map[string]any {
	return teamToolSchema(roster, "The peer specialist to ask:", "What the peer specialist should do, self-contained.", "Optional background the peer needs for this request.", false)
}

// delegateSchema is team.delegate's argument schema for one roster. Turing
// learns who is on the team from the agent enum and its description, with no
// prompt channel of its own.
func delegateSchema(roster []repository.TeamRosterEntry) map[string]any {
	return teamToolSchema(roster, "The specialist to delegate to:", "What the specialist should do, self-contained.", "Optional background the specialist needs from this conversation.", true)
}

func teamToolSchema(roster []repository.TeamRosterEntry, agentHeader, taskDesc, contextDesc string, includeDelegateFields bool) map[string]any {
	ids := make([]any, 0, len(roster))
	var team strings.Builder
	team.WriteString(agentHeader)
	for _, entry := range roster {
		ids = append(ids, entry.ProfileID)
		fmt.Fprintf(&team, "\n- %s (%s %s): %s", entry.ProfileID, entry.Emoji, entry.Name, entry.Description)
	}
	props := map[string]any{
		"agent": map[string]any{"type": "string", "enum": ids, "description": team.String()},
		"task": map[string]any{
			"type": "string", "maxLength": maxTaskBytes, schemaMaxBytesKeyword: maxTaskBytes,
			"description": fmt.Sprintf("%s At most %d bytes of UTF-8.", taskDesc, maxTaskBytes),
		},
		"context": map[string]any{
			"type": "string", "maxLength": maxContextBytes, schemaMaxBytesKeyword: maxContextBytes,
			"description": fmt.Sprintf("%s At most %d bytes of UTF-8.", contextDesc, maxContextBytes),
		},
	}
	if includeDelegateFields {
		props["files"] = map[string]any{
			"type":     "array",
			"maxItems": backendegress.DelegationHandoffMaxFiles,
			"items": map[string]any{
				"type":                "string",
				"maxLength":           backendegress.DelegationHandoffMaxPathBytes,
				schemaMaxBytesKeyword: backendegress.DelegationHandoffMaxPathBytes,
			},
			"description": fmt.Sprintf(
				"Optional sandbox file paths created in this conversation to copy read-only into the specialist's workspace (at most %d paths). The specialist can read them at the same paths.",
				backendegress.DelegationHandoffMaxFiles,
			),
		}
		props["include_user_message"] = map[string]any{
			"type": "boolean",
			"description": fmt.Sprintf(
				"Optional. When true, attaches the owner's own triggering message from this turn as a separate framed data block (at most %d bytes) below the brief to preserve exact phrasing and constraints.",
				backendegress.DelegationOwnerRequestMaxBytes,
			),
		}
	}
	return map[string]any{
		"type":                 "object",
		"properties":           props,
		"required":             []any{"agent", "task"},
		"additionalProperties": false,
	}
}
