package memory

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
)

type memoryStubEmbedder struct {
	model   string
	vectors map[string][]float32
}

func (m *memoryStubEmbedder) Model() string { return m.model }

func (m *memoryStubEmbedder) Embed(_ context.Context, texts []string) ([][]float32, error) {
	out := make([][]float32, len(texts))
	for i, text := range texts {
		if vec, ok := m.vectors[text]; ok {
			out[i] = vec
			continue
		}
		out[i] = []float32{0, 0, 1}
	}
	return out, nil
}

func TestMemorySearchToolUsesWiredLocalEmbedderAndEnforcesSensitivity(t *testing.T) {
	service, repo, vault, database, ctx := newMemoryServiceStack(t, filepath.Join(t.TempDir(), "turing.db"), newVaultRoot(t), nil)
	setPolicies(t, repo, ctx, "safe")

	// Write two accepted beliefs in the vault: one local_only, one remote_ok.
	writeBelief(t, vault, "beliefs/bike-local.md", "---\nid: mem_bike_local\nstatus: managed\nsensitivity: local_only\n---\nOwner keeps their bicycle in the cellar.\n")
	writeBelief(t, vault, "beliefs/bike-remote.md", "---\nid: mem_bike_remote\nstatus: managed\nsensitivity: remote_ok\n---\nOwner cycles on weekends.\n")
	if _, err := repo.RefreshMemoryIndex(ctx); err != nil {
		t.Fatal(err)
	}

	localNote, err := repo.MemoryNoteByID(ctx, "mem_bike_local")
	if err != nil {
		t.Fatal(err)
	}
	remoteNote, err := repo.MemoryNoteByID(ctx, "mem_bike_remote")
	if err != nil {
		t.Fatal(err)
	}
	vectors := map[string][]float32{
		"bike underground": {0.96, 0.28, 0},
		localNote.Content:  {0.95, 0.30, 0},
		remoteNote.Content: {0.85, 0.52, 0},
	}
	embedder := &memoryStubEmbedder{model: "local-mem-embed", vectors: vectors}
	if _, err := repo.SyncPendingEmbeddings(ctx, embedder, 16); err != nil {
		t.Fatal(err)
	}
	service.SetEmbedder(embedder)

	// Local run sees both paraphrased beliefs through CallMemoryTool(memory.search).
	localRunID, _ := newRun(t, repo, ctx)
	resp, err := service.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: localRunID, ToolName: ToolSearch, Args: callArgs(t, map[string]any{"query": "bike underground"}),
	})
	if err != nil {
		t.Fatalf("local CallMemoryTool(memory.search): %v", err)
	}
	localContent := frameBody(t, resp.GetResult())
	if !strings.Contains(localContent, "mem_bike_local") || !strings.Contains(localContent, "mem_bike_remote") {
		t.Fatalf("local hybrid memory.search missing paraphrased beliefs: %q", localContent)
	}

	// Remote run sees remote_ok belief only; local_only never leaks.
	remoteRunID, _ := newRun(t, repo, ctx)
	if _, err := database.ExecContext(ctx, `UPDATE agent_runs SET model_provider = 'openai_compatible' WHERE id = ?`, remoteRunID); err != nil {
		t.Fatal(err)
	}
	freezeDecision(t, database, remoteRunID, []string{ServerName + "/" + ToolSearch})
	remoteResp, err := service.CallMemoryTool(ctx, &turingv1.CallMemoryToolRequest{
		RunId: remoteRunID, ToolName: ToolSearch, Args: callArgs(t, map[string]any{"query": "bike underground"}),
	})
	if err != nil {
		t.Fatalf("remote CallMemoryTool(memory.search): %v", err)
	}
	remoteContent := frameBody(t, remoteResp.GetResult())
	if strings.Contains(remoteContent, "mem_bike_local") || !strings.Contains(remoteContent, "mem_bike_remote") {
		t.Fatalf("remote hybrid memory.search leaked local_only or missed remote_ok: %q", remoteContent)
	}
}
