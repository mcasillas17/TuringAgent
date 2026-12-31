package team

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestProfileEditorAuthorityInvalidationPreservesGrantOnInstructionEditAndHandlesReadOnlyRoot(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t)
	pub := NewPublicServer(h.server)
	internal := NewInternalServer(h.server)

	// Internal facet must refuse all profile editor RPCs.
	if _, err := internal.GetAgentProfileDocument(ctx, &turingv1.GetAgentProfileDocumentRequest{ProfileId: "planner"}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal GetAgentProfileDocument = %v, want PermissionDenied", err)
	}
	if _, err := internal.PreviewAgentProfileEdit(ctx, &turingv1.PreviewAgentProfileEditRequest{ProfileId: "planner"}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal PreviewAgentProfileEdit = %v, want PermissionDenied", err)
	}
	if _, err := internal.SaveAgentProfileDocument(ctx, &turingv1.SaveAgentProfileDocumentRequest{ProfileId: "planner"}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("internal SaveAgentProfileDocument = %v, want PermissionDenied", err)
	}

	// Create a new specialist via OPS-003 editor -> starts DISABLED with no grant.
	v1 := "---\nname: Planner\nemoji: \"🗺️\"\ndescription: Plans work\ntools: [system.time]\nmemory: none\n---\nKeep plans concise.\n"
	created, err := pub.SaveAgentProfileDocument(ctx, &turingv1.SaveAgentProfileDocumentRequest{
		ProfileId:  "planner",
		RawContent: v1,
		CreateNew:  true,
	})
	if err != nil || created.GetStale() || !created.GetChanged() {
		t.Fatalf("create planner = %+v, %v", created, err)
	}
	if created.GetDocument().GetProfile().GetState() != turingv1.AgentProfileState_AGENT_PROFILE_STATE_DISABLED {
		t.Fatalf("new profile state = %v, want DISABLED", created.GetDocument().GetProfile().GetState())
	}

	// Grant and enable -> becomes ACTIVE.
	if _, err := pub.GrantAgentProfile(ctx, &turingv1.GrantAgentProfileRequest{
		ProfileId: "planner",
		Revision:  created.GetDocument().GetProfile().GetRevision(),
	}); err != nil {
		t.Fatal(err)
	}
	active, err := pub.SetAgentProfileEnabled(ctx, &turingv1.SetAgentProfileEnabledRequest{
		ProfileId: "planner",
		Enabled:   true,
	})
	if err != nil || active.GetState() != turingv1.AgentProfileState_AGENT_PROFILE_STATE_ACTIVE {
		t.Fatalf("enabled profile = %+v, %v", active, err)
	}

	// Instruction-only edit preserves authority revision and keeps ACTIVE state.
	v2 := "---\nname: Planner\nemoji: \"🗺️\"\ndescription: Plans work clearly\ntools: [system.time]\nmemory: none\n---\nKeep plans ultra concise.\n"
	instrPreview, err := pub.PreviewAgentProfileEdit(ctx, &turingv1.PreviewAgentProfileEditRequest{
		ProfileId:           "planner",
		RawContent:          v2,
		ExpectedContentHash: created.GetDocument().GetContentHash(),
	})
	if err != nil || instrPreview.GetAuthorityChanged() || instrPreview.GetStale() {
		t.Fatalf("instruction preview = %+v, %v", instrPreview, err)
	}
	instrSaved, err := pub.SaveAgentProfileDocument(ctx, &turingv1.SaveAgentProfileDocumentRequest{
		ProfileId:           "planner",
		RawContent:          v2,
		ExpectedContentHash: created.GetDocument().GetContentHash(),
	})
	if err != nil || instrSaved.GetAuthorityChanged() || instrSaved.GetDocument().GetProfile().GetState() != turingv1.AgentProfileState_AGENT_PROFILE_STATE_ACTIVE {
		t.Fatalf("instruction save = %+v, %v", instrSaved, err)
	}

	// Authority-field edit (adding files.*) MUST invalidate the grant and move to NEEDS_GRANT.
	v3 := "---\nname: Planner\nemoji: \"🗺️\"\ndescription: Plans work clearly\ntools: [system.time, files.*]\nmemory: none\n---\nKeep plans ultra concise.\n"
	authPreview, err := pub.PreviewAgentProfileEdit(ctx, &turingv1.PreviewAgentProfileEditRequest{
		ProfileId:           "planner",
		RawContent:          v3,
		ExpectedContentHash: instrSaved.GetDocument().GetContentHash(),
	})
	if err != nil || !authPreview.GetAuthorityChanged() {
		t.Fatalf("authority preview = %+v, %v", authPreview, err)
	}
	authSaved, err := pub.SaveAgentProfileDocument(ctx, &turingv1.SaveAgentProfileDocumentRequest{
		ProfileId:           "planner",
		RawContent:          v3,
		ExpectedContentHash: instrSaved.GetDocument().GetContentHash(),
	})
	if err != nil || !authSaved.GetAuthorityChanged() {
		t.Fatalf("authority save = %+v, %v", authSaved, err)
	}
	if authSaved.GetDocument().GetProfile().GetState() != turingv1.AgentProfileState_AGENT_PROFILE_STATE_NEEDS_GRANT {
		t.Fatalf("post-authority-edit state = %v, want NEEDS_GRANT", authSaved.GetDocument().GetProfile().GetState())
	}

	// Read-only TEAM_ROOT surfaces team_root_writable=false and returns FailedPrecondition on save.
	if err := os.Chmod(h.root, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(h.root, 0o700) })

	listed, err := pub.ListAgentProfiles(ctx, &turingv1.ListAgentProfilesRequest{})
	if err != nil || listed.GetTeamRootWritable() {
		t.Fatalf("read-only ListAgentProfiles = %+v, %v", listed, err)
	}
	doc, err := pub.GetAgentProfileDocument(ctx, &turingv1.GetAgentProfileDocumentRequest{ProfileId: "planner"})
	if err != nil || doc.GetWritable() {
		t.Fatalf("read-only GetAgentProfileDocument = %+v, %v", doc, err)
	}
	if _, err := pub.SaveAgentProfileDocument(ctx, &turingv1.SaveAgentProfileDocumentRequest{
		ProfileId:           "planner",
		RawContent:          v2,
		ExpectedContentHash: authSaved.GetDocument().GetContentHash(),
	}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("read-only SaveAgentProfileDocument = %v, want FailedPrecondition", err)
	}
	// Restore before cleanup removes temp dir.
	_ = os.Chmod(h.root, 0o700)
	_ = filepath.Clean(h.root)
}
