package audit

import (
	"context"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

func TestWave4SkillsAndCatalogAuditProjectionsAreContentFree(t *testing.T) {
	ctx := context.Background()
	database := openAuditTestDB(t)
	service := New(repository.New(database))

	const sentinel = "SENTINEL_SKILL_BODY_SECRET_12345"
	rows := []struct {
		id      string
		action  string
		target  string
		payload string
	}{
		{"w4_1", "skill.catalog.staged", "engineering/pr-review", `{"importId":"sklimp_1","skillId":"engineering/pr-review","isNew":true,"body":"` + sentinel + `"}`},
		{"w4_2", "skill.proposal.created", "engineering/pr-review", `{"proposalId":"sklprop_1","skillId":"engineering/pr-review","kind":"candidate","rationale":"` + sentinel + `"}`},
		{"w4_3", "skill.proposal.accepted", "engineering/pr-review", `{"proposalId":"sklprop_1","skillId":"engineering/pr-review","kind":"improvement","body":"` + sentinel + `"}`},
		{"w4_4", "skill.proposal.rejected", "engineering/pr-review", `{"proposalId":"sklprop_2","skillId":"engineering/pr-review","kind":"candidate","body":"` + sentinel + `"}`},
		{"w4_5", "skill.proposal.rolled_back", "engineering/pr-review", `{"proposalId":"sklprop_1","skillId":"engineering/pr-review","removed":false,"body":"` + sentinel + `"}`},
		{"w4_6", "mcp.catalog.imported", "mcp_1", `{"entryId":"mcp:official/github-remote","name":"github-remote","tier":"remote_url","registeredUrl":"https://api.githubcopilot.com/mcp/","token":"` + sentinel + `"}`},
	}
	for i, r := range rows {
		insertAuditRow(t, database, r.id, "corr_"+r.id, "client", "owner", r.action, r.target, r.payload, canonicalTime(i))
	}

	resp, err := service.ListAuditEntries(ctx, &turingv1.ListAuditEntriesRequest{})
	if err != nil {
		t.Fatalf("ListAuditEntries: %v", err)
	}
	byID := make(map[string]*turingv1.AuditEntry, len(resp.GetEntries()))
	for _, entry := range resp.GetEntries() {
		if strings.Contains(entry.String(), sentinel) {
			t.Fatalf("audit entry %s leaked sentinel: %s", entry.GetAuditId(), entry.String())
		}
		byID[entry.GetAuditId()] = entry
	}
	if got := byID["w4_1"].GetPayload(); got.GetDisplayName() != "engineering/pr-review" || got.GetRequestId() != "sklimp_1" || got.GetStatus() != "new" {
		t.Fatalf("skill.catalog.staged = %+v", got)
	}
	if got := byID["w4_2"].GetPayload(); got.GetDisplayName() != "engineering/pr-review" || got.GetRequestId() != "sklprop_1" || got.GetPhase() != "candidate" {
		t.Fatalf("skill.proposal.created = %+v", got)
	}
	if got := byID["w4_5"].GetPayload(); got.GetStatus() != "restored" || got.GetRequestId() != "sklprop_1" {
		t.Fatalf("skill.proposal.rolled_back = %+v", got)
	}
	if got := byID["w4_6"].GetPayload(); got.GetServerName() != "github-remote" || got.GetDisplayName() != "mcp:official/github-remote" || got.GetMcpServerTier() != "remote_url" || got.GetMcpServerUrl() != "https://api.githubcopilot.com/mcp/" {
		t.Fatalf("mcp.catalog.imported = %+v", got)
	}
}
