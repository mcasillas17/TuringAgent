package app

import (
	"context"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	attentionsvc "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/service/attention"
)

func TestAppWiresXToolServiceAcrossPublicInternalAndAttention(t *testing.T) {
	ctx := context.Background()
	a := newTestApp(t)
	if _, ok := a.PublicServer.GetServiceInfo()["turing.v1.XToolService"]; !ok {
		t.Fatal("PublicServer missing turing.v1.XToolService")
	}
	if _, ok := a.InternalServer.GetServiceInfo()["turing.v1.XToolService"]; !ok {
		t.Fatal("InternalServer missing turing.v1.XToolService")
	}
	if a.XToolService.RuntimeEnabled() {
		t.Fatal("XToolService must be disabled by default")
	}

	created, err := a.XToolService.CreateToolCandidate(ctx, &turingv1.CreateToolCandidateRequest{
		Name:            "app_smoke",
		DisplayName:     "App Smoke",
		Description:     "Smoke tests Needs-you wiring",
		Runtime:         turingv1.XToolRuntime_XTOOL_RUNTIME_POSIX_SH,
		InputSchemaJson: `{"type":"object","properties":{}}`,
		SourceCode:      "echo smoke\n",
	})
	if err != nil {
		t.Fatalf("CreateToolCandidate: %v", err)
	}
	attSvc := attentionsvc.New(a.Repository, a.EventBus)
	att, err := attSvc.ListAttention(ctx, &turingv1.ListAttentionRequest{})
	if err != nil {
		t.Fatalf("ListAttention: %v", err)
	}
	found := false
	for _, row := range att.GetRows() {
		if row.GetKind() == turingv1.AttentionSourceKind_ATTENTION_SOURCE_KIND_TOOL_CANDIDATE &&
			row.GetToolCandidateId() == created.GetCandidateId() &&
			row.GetToolCandidateSha256() == created.GetSourceSha256() {
			found = true
		}
	}
	if !found {
		t.Fatalf("pending tool candidate missing from AttentionService: %+v", att.GetRows())
	}
}
