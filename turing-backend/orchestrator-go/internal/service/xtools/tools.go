package xtools

import (
	"context"
	"encoding/json"
	"fmt"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	toolpolicy "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/tools"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

// ListXTools returns the sandboxed custom tools available to workers when
// TURING_XTOOLS_ENABLED=true and no user MCP server collides with "xtools".
//
// Pending or rejected candidates are NEVER listed as executable tools; only
// owner-approved, explicitly enabled candidates matching their exact approved
// SHA-256 revision are surfaced, always with Policy=APPROVAL_REQUIRED.
func (s *Server) ListXTools(ctx context.Context, _ *turingv1.ListXToolsRequest) (*turingv1.ListXToolsResponse, error) {
	if !s.enabled {
		return &turingv1.ListXToolsResponse{Tools: []*turingv1.XToolDescriptor{}}, nil
	}
	collision, err := s.repo.XToolNameCollision(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "list xtools failed")
	}
	if collision {
		return &turingv1.ListXToolsResponse{Tools: []*turingv1.XToolDescriptor{}}, nil
	}

	descriptors := make([]*turingv1.XToolDescriptor, 0)

	// 1. Model-accessible candidate staging tool (creates inert, disabled drafts only).
	proposeAvailable, err := s.repo.PseudoServerToolAvailable(ctx, ServerName, ToolProposeCandidate)
	if err != nil {
		return nil, status.Error(codes.Internal, "list xtools failed")
	}
	if proposeAvailable {
		proposePolicy, found, err := s.repo.PseudoServerToolPolicy(ctx, ServerName, ToolProposeCandidate)
		if err != nil {
			return nil, status.Error(codes.Internal, "list xtools failed")
		}
		if !found {
			proposePolicy = string(toolpolicy.PolicyApprovalRequired)
		}
		runtimeEnums := []any{"posix_sh"}
		if s.runner != nil {
			availableRuntimes := s.runner.AvailableRuntimes()
			if len(availableRuntimes) > 0 {
				runtimeEnums = make([]any, 0, len(availableRuntimes))
				for _, rt := range availableRuntimes {
					runtimeEnums = append(runtimeEnums, string(rt))
				}
			}
		}
		proposeSchema, err := structpb.NewStruct(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []any{"name", "description", "runtime", "source_code"},
			"properties": map[string]any{
				"name": map[string]any{
					"type":        "string",
					"description": "Unique lowercase snake_case tool identifier (exposed as xtools.<name> once approved and enabled)",
				},
				"display_name": map[string]any{
					"type":        "string",
					"description": "Short human-readable label for the tool candidate",
				},
				"description": map[string]any{
					"type":        "string",
					"description": "Concise description of what the tool does and its inputs",
				},
				"runtime": map[string]any{
					"type":        "string",
					"enum":        runtimeEnums,
					"description": "Out-of-process execution runtime installed on this host",
				},
				"input_schema_json": map[string]any{
					"type":        "string",
					"description": "Optional JSON Schema object describing declared tool inputs (supported keywords: type, properties, required, additionalProperties, enum, minLength, maxLength, minimum, maximum)",
				},
				"source_code": map[string]any{
					"type":        "string",
					"description": "Full script source staged inertly for owner review; validated JSON input is passed on stdin and at $TURING_XTOOL_INPUT_FILE, and writable scratch space is $TURING_XTOOL_WORKSPACE",
				},
				"declared_env": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "Optional non-secret NAME=VALUE environment variable entries allowed in the scrubbed child environment (F7)",
				},
				"timeout_ms": map[string]any{
					"type":        "integer",
					"description": "Optional execution timeout in milliseconds (1000..60000)",
				},
				"max_output_bytes": map[string]any{
					"type":        "integer",
					"description": "Optional output byte ceiling (1024..65536)",
				},
			},
		})
		if err != nil {
			return nil, status.Error(codes.Internal, "build propose_candidate schema failed")
		}
		descriptors = append(descriptors, &turingv1.XToolDescriptor{
			ToolName: ToolProposeCandidate,
			Description: "Propose a new custom executable tool candidate as an inert, disabled draft for owner review. " +
				"Runtime inputs arrive as JSON on stdin and at $TURING_XTOOL_INPUT_FILE with scratch dir $TURING_XTOOL_WORKSPACE. " +
				"Drafts cannot run until the owner reviews the SHA-256 source hash, approves, and explicitly enables them.",
			Schema:   proposeSchema,
			ReadOnly: false,
			Policy:   toolpolicy.ProtoFor(proposePolicy),
		})
	}

	// 2. Approved & explicitly enabled custom tools only.
	enabledCandidates, err := s.repo.ListEnabledApprovedXToolCandidates(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "list enabled xtools failed")
	}
	for _, candidate := range enabledCandidates {
		toolName := candidate.ToolName()
		available, err := s.repo.PseudoServerToolAvailable(ctx, ServerName, toolName)
		if err != nil {
			return nil, status.Error(codes.Internal, "list xtools failed")
		}
		if !available {
			continue
		}
		var schemaMap map[string]any
		if err := json.Unmarshal([]byte(candidate.InputSchemaJSON), &schemaMap); err != nil || schemaMap == nil {
			schemaMap = map[string]any{"type": "object", "properties": map[string]any{}}
		}
		schema, err := structpb.NewStruct(schemaMap)
		if err != nil {
			continue
		}
		shortHash := candidate.SourceSHA256
		if len(shortHash) > 12 {
			shortHash = shortHash[:12]
		}
		descriptors = append(descriptors, &turingv1.XToolDescriptor{
			ToolName:    toolName,
			Description: fmt.Sprintf("%s (sandboxed %s tool, sha256:%s; requires approval)", candidate.Description, candidate.Runtime, shortHash),
			Schema:      schema,
			ReadOnly:    false,
			Policy:      turingv1.ToolPolicy_TOOL_POLICY_APPROVAL_REQUIRED,
		})
	}

	return &turingv1.ListXToolsResponse{Tools: descriptors}, nil
}
