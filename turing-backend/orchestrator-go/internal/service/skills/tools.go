package skills

import (
	"context"
	"fmt"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	toolpolicy "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/tools"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

const (
	ServerName = "skills"

	ToolGetRevision        = "skills.get_revision"
	ToolProposeCandidate   = "skills.propose_candidate"
	ToolProposeImprovement = "skills.propose_improvement"
)

type skillToolDef struct {
	name        string
	description string
	arguments   []string
	required    []string
	schema      map[string]any
}

var skillToolDefs = []skillToolDef{
	{
		name: ToolGetRevision,
		description: "Read the raw SKILL.md document and exact base_revision_sha256 of one enabled, " +
			"capability-granted skill before proposing an improvement with skills.propose_improvement. " +
			"Disabled or withheld skills are refused.",
		arguments: []string{"skill_id"},
		required:  []string{"skill_id"},
		schema: objectSchema([]string{"skill_id"}, map[string]any{
			"skill_id": map[string]any{
				"type":        "string",
				"description": "Exact installed skill id in <category>/<skill> form.",
				"minLength":   3,
				"maxLength":   241,
			},
		}),
	},
	{
		name: ToolProposeCandidate,
		description: "Stage a new self-authored SKILL.md candidate into SKL-002 quarantine for owner review. " +
			"Never writes to active skills/, never enables the skill, and never grants capabilities. " +
			"Only the owner can install, grant, and enable the staged draft.",
		arguments: []string{"skill_id", "skill_md", "references", "rationale", "evidence_summary", "source_message_ids", "repeated_workflow_runs"},
		required:  []string{"skill_id", "skill_md", "rationale"},
		schema: objectSchema([]string{"skill_id", "skill_md", "rationale"}, map[string]any{
			"skill_id": map[string]any{
				"type":        "string",
				"description": "Proposed new skill id in <category>/<skill> form (must not already be installed).",
				"minLength":   3,
				"maxLength":   241,
			},
			"skill_md": map[string]any{
				"type":        "string",
				"description": "Complete SKL-001 SKILL.md content (YAML frontmatter + markdown instructions). Must not include scripts.",
				"minLength":   1,
			},
			"references": map[string]any{
				"type":                 "object",
				"description":          "Optional map of relative paths under references/*.md to UTF-8 markdown text.",
				"additionalProperties": map[string]any{"type": "string"},
			},
			"rationale": map[string]any{
				"type":        "string",
				"description": fmt.Sprintf("Why this reusable skill draft helps the owner (<= %d characters).", repository.MaxSkillProposalRationaleRunes),
				"minLength":   1,
				"maxLength":   repository.MaxSkillProposalRationaleRunes,
			},
			"evidence_summary": map[string]any{
				"type":        "string",
				"description": fmt.Sprintf("Explicit teach request or repeated workflow evidence (<= %d characters).", repository.MaxSkillProposalEvidenceRunes),
				"maxLength":   repository.MaxSkillProposalEvidenceRunes,
			},
			"source_message_ids": map[string]any{
				"type":        "array",
				"description": "Optional message IDs from the current conversation linking evidence to this draft.",
				"items":       map[string]any{"type": "string"},
				"maxItems":    repository.MaxSkillProposalSourceMessages,
			},
			"repeated_workflow_runs": map[string]any{
				"type":        "integer",
				"description": "Optional count of repeated successful workflow occurrences supporting this draft.",
				"minimum":     0,
				"maximum":     repository.MaxSkillProposalRepeatedRunHint,
			},
		}),
	},
	{
		name: ToolProposeImprovement,
		description: "Stage a hash-bound revision proposal against an existing installed skill into SKL-002 quarantine. " +
			"Requires exact base_revision_sha256 from skills.get_revision (compare-and-set). Active bytes never change " +
			"before owner approval; capability changes require re-granting.",
		arguments: []string{"skill_id", "base_revision_sha256", "proposed_skill_md", "references", "rationale", "usage_evidence", "regression_examples", "source_message_ids"},
		required:  []string{"skill_id", "base_revision_sha256", "proposed_skill_md", "rationale", "usage_evidence"},
		schema: objectSchema([]string{"skill_id", "base_revision_sha256", "proposed_skill_md", "rationale", "usage_evidence"}, map[string]any{
			"skill_id": map[string]any{
				"type":        "string",
				"description": "Exact existing installed skill id in <category>/<skill> form.",
				"minLength":   3,
				"maxLength":   241,
			},
			"base_revision_sha256": map[string]any{
				"type":        "string",
				"description": "Exact 64-char lowercase hex SHA-256 of the currently installed SKILL.md (from skills.get_revision).",
				"minLength":   64,
				"maxLength":   64,
			},
			"proposed_skill_md": map[string]any{
				"type":        "string",
				"description": "Complete proposed SKL-001 SKILL.md content replacing the base revision.",
				"minLength":   1,
			},
			"references": map[string]any{
				"type":                 "object",
				"description":          "Optional updated or added references/*.md UTF-8 text files; existing references are preserved unless replaced.",
				"additionalProperties": map[string]any{"type": "string"},
			},
			"rationale": map[string]any{
				"type":        "string",
				"description": fmt.Sprintf("What improves and why (<= %d characters).", repository.MaxSkillProposalRationaleRunes),
				"minLength":   1,
				"maxLength":   repository.MaxSkillProposalRationaleRunes,
			},
			"usage_evidence": map[string]any{
				"type":        "string",
				"description": fmt.Sprintf("Observed usage evidence or failure modes motivating this revision (<= %d characters).", repository.MaxSkillProposalEvidenceRunes),
				"minLength":   1,
				"maxLength":   repository.MaxSkillProposalEvidenceRunes,
			},
			"regression_examples": map[string]any{
				"type":        "array",
				"description": "Optional concrete regression examples demonstrating expected behavior vs observed issue.",
				"maxItems":    repository.MaxSkillProposalExamples,
				"items": map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"required":             []any{"input", "expected_behavior"},
					"properties": map[string]any{
						"input":             map[string]any{"type": "string", "minLength": 1, "maxLength": repository.MaxSkillProposalExampleRunes},
						"expected_behavior": map[string]any{"type": "string", "minLength": 1, "maxLength": repository.MaxSkillProposalExampleRunes},
						"observed_issue":    map[string]any{"type": "string", "maxLength": repository.MaxSkillProposalExampleRunes},
					},
				},
			},
			"source_message_ids": map[string]any{
				"type":        "array",
				"description": "Optional message IDs from the current conversation linking evidence to this revision.",
				"items":       map[string]any{"type": "string"},
				"maxItems":    repository.MaxSkillProposalSourceMessages,
			},
		}),
	},
}

func objectSchema(required []string, properties map[string]any) map[string]any {
	reqVals := make([]any, len(required))
	for i, name := range required {
		reqVals[i] = name
	}
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             reqVals,
		"properties":           properties,
	}
}

func lookupSkillTool(name string) (skillToolDef, bool) {
	for _, tool := range skillToolDefs {
		if tool.name == name {
			return tool, true
		}
	}
	return skillToolDef{}, false
}

// ListSkillTools exposes the orchestrator's internal skill proposal tools to
// connected runtime workers when SKILLS_ROOT is writable.
func (s *Server) ListSkillTools(ctx context.Context, _ *turingv1.ListSkillToolsRequest) (*turingv1.ListSkillToolsResponse, error) {
	resp := &turingv1.ListSkillToolsResponse{Tools: make([]*turingv1.SkillToolDescriptor, 0, len(skillToolDefs))}
	if !s.repo.SkillsRootWritable() {
		return resp, nil
	}
	for _, tool := range skillToolDefs {
		available, err := s.repo.PseudoServerToolAvailable(ctx, ServerName, tool.name)
		if err != nil {
			return nil, status.Error(codes.Internal, "list skill tools failed")
		}
		if !available {
			continue
		}
		policy, found, err := s.repo.PseudoServerToolPolicy(ctx, ServerName, tool.name)
		if err != nil {
			return nil, status.Error(codes.Internal, "list skill tools failed")
		}
		if !found {
			policy = string(toolpolicy.DefaultPolicyFor(ServerName, tool.name))
		}
		schema, err := structpb.NewStruct(tool.schema)
		if err != nil {
			return nil, status.Error(codes.Internal, "build skill tool schema failed")
		}
		resp.Tools = append(resp.Tools, &turingv1.SkillToolDescriptor{
			ToolName:    tool.name,
			Policy:      toolpolicy.ProtoFor(policy),
			Schema:      schema,
			Enabled:     true,
			Description: tool.description,
		})
	}
	return resp, nil
}
