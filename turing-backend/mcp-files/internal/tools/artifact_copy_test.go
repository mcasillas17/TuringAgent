package tools

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"golang.org/x/sys/unix"
)

func copyRequest(sourceSessionID, targetSessionID, targetRunID string, files ...map[string]any) map[string]any {
	raw := make([]any, len(files))
	for i, f := range files {
		raw[i] = f
	}
	return map[string]any{
		"sourceSessionId": sourceSessionID,
		"targetSessionId": targetSessionID,
		"targetRunId":     targetRunID,
		"files":           raw,
	}
}

func TestCopySessionArtifactsInstallsReadOnlyAndEnforcesChildToolBoundaries(t *testing.T) {
	guard := &fakeGuard{}
	tools, sandbox := guardedTools(t, guard)

	sourceRel := "sessions/sess_parent/runs/run_p1/files/notes/draft.md"
	content := "# Draft\n\nImportant context for the specialist.\n"
	writeSandboxFile(t, sandbox, sourceRel, content)

	result, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest(
		"sess_parent",
		"sess_child",
		"run_c1",
		map[string]any{
			"logicalPath":        "notes/draft.md",
			"sourcePhysicalPath": sourceRel,
		},
	))
	if err != nil {
		t.Fatalf("CopySessionArtifactsContext: %v", err)
	}

	copied, ok := result["copied"].([]map[string]any)
	if !ok || len(copied) != 1 {
		t.Fatalf("copied = %#v, want 1 entry", result["copied"])
	}
	wantPhysical := "sessions/sess_child/runs/run_c1/files/notes/draft.md"
	if copied[0]["logicalPath"] != "notes/draft.md" ||
		copied[0]["targetLogicalPath"] != "notes/draft.md" ||
		copied[0]["physicalPath"] != wantPhysical ||
		copied[0]["sha256"] != contentHash(content) ||
		copied[0]["bytes"] != len(content) {
		t.Fatalf("copied[0] = %#v", copied[0])
	}

	targetFull := filepath.Join(sandbox, filepath.FromSlash(wantPhysical))
	info, err := os.Lstat(targetFull)
	if err != nil {
		t.Fatalf("lstat copied file: %v", err)
	}
	if !info.Mode().IsRegular() {
		t.Fatalf("copied file mode = %v, want regular file", info.Mode())
	}
	if perm := info.Mode().Perm(); perm != 0400 {
		t.Fatalf("copied file perm = %04o, want 0400", perm)
	}
	gotBytes, err := os.ReadFile(targetFull)
	if err != nil || string(gotBytes) != content {
		t.Fatalf("copied content = %q (err=%v), want %q", gotBytes, err, content)
	}

	// Child files.read succeeds on the 0400 handed-off file.
	guard.provenance = Provenance{SessionID: "sess_child", RunID: "run_c1", LogicalPath: "notes/draft.md"}
	readRes, err := guardedCall(t, tools, "files.read", map[string]any{"path": "notes/draft.md"})
	if err != nil {
		t.Fatalf("child files.read failed: %v", err)
	}
	if readRes["content"] != content {
		t.Fatalf("child files.read content = %q, want %q", readRes["content"], content)
	}

	// Child files.update FAILS on the read-only 0400 file.
	if _, err := guardedCall(t, tools, "files.update", map[string]any{
		"path":    "notes/draft.md",
		"content": "tampered",
	}); err == nil {
		t.Fatal("child files.update succeeded on 0400 copied file, want failure")
	}
	if gotAfter, err := os.ReadFile(targetFull); err != nil || string(gotAfter) != content {
		t.Fatalf("read-only file changed after rejected update: %q (err=%v)", gotAfter, err)
	}

	// Approval preview also refuses files.update on the 0400 file.
	preview, err := tools.PreparePreview(context.Background(), CallRequest{
		Name:            "files.update",
		Args:            map[string]any{"path": "notes/draft.md", "content": "tampered"},
		ProvenanceToken: "capability",
		AgentID:         "general_assistant",
	})
	if err != nil {
		t.Fatalf("PreparePreview: %v", err)
	}
	if preview.State != turingv1.ApprovalPreviewState_APPROVAL_PREVIEW_STATE_UNAVAILABLE {
		t.Fatalf("preview state = %v, want UNAVAILABLE for 0400 file", preview.State)
	}

	// Child files.create at the same path FAILS.
	if _, err := guardedCall(t, tools, "files.create", map[string]any{
		"path":    "notes/draft.md",
		"content": "overwrite",
	}); err == nil {
		t.Fatal("child files.create succeeded at existing copied path, want failure")
	}

	// Child files.create at a new path SUCCEEDS.
	guard.provenance = Provenance{SessionID: "sess_child", RunID: "run_c1", LogicalPath: "notes/findings.md"}
	if _, err := guardedCall(t, tools, "files.create", map[string]any{
		"path":    "notes/findings.md",
		"content": "specialist findings",
	}); err != nil {
		t.Fatalf("child files.create at new path failed: %v", err)
	}

	// Parent source file remains intact.
	srcBytes, err := os.ReadFile(filepath.Join(sandbox, filepath.FromSlash(sourceRel)))
	if err != nil || string(srcBytes) != content {
		t.Fatalf("source file changed: %q (err=%v)", srcBytes, err)
	}
}

func TestSessionCleanupRemovesReadOnlyCopiedArtifactsCleanly(t *testing.T) {
	tools, sandbox := cleanupTools(t)
	sourceRel := "sessions/sess_parent/runs/run_p1/files/sub/draft.md"
	writeSandboxFile(t, sandbox, sourceRel, "read-only handoff")

	if _, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest(
		"sess_parent",
		"sess_child",
		"run_c1",
		map[string]any{
			"logicalPath":        "sub/draft.md",
			"targetLogicalPath":  "inputs/sub/draft.md",
			"sourcePhysicalPath": sourceRel,
		},
	)); err != nil {
		t.Fatalf("CopySessionArtifactsContext: %v", err)
	}

	cleanupRes, err := tools.SessionCleanupContext(context.Background(), cleanupArgs("sess_child"))
	if err != nil {
		t.Fatalf("SessionCleanupContext failed on 0400 copied artifacts: %v", err)
	}
	if removed, _ := cleanupRes["namespaceRemoved"].(bool); !removed {
		t.Fatalf("cleanup result = %#v, want namespaceRemoved=true", cleanupRes)
	}
	if cleanupRes["removedFiles"] != 1 {
		t.Fatalf("removedFiles = %v, want 1", cleanupRes["removedFiles"])
	}
	if _, err := os.Stat(filepath.Join(sandbox, "sessions", "sess_child")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("child namespace still exists after cleanup: %v", err)
	}
	if _, err := os.Stat(filepath.Join(sandbox, filepath.FromSlash(sourceRel))); err != nil {
		t.Fatalf("parent source file was affected by child cleanup: %v", err)
	}
}

func TestCopySessionArtifactsSupportsTargetLogicalPathForReturnHandoff(t *testing.T) {
	guard := &fakeGuard{}
	tools, sandbox := guardedTools(t, guard)

	childRel := "sessions/sess_child/runs/run_c1/files/findings.md"
	childContent := "Key finding: zero regressions.\n"
	writeSandboxFile(t, sandbox, childRel, childContent)

	result, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest(
		"sess_child",
		"sess_parent",
		"run_p2",
		map[string]any{
			"logicalPath":        "findings.md",
			"targetLogicalPath":  "delegations/dlg_1/findings.md",
			"sourcePhysicalPath": childRel,
		},
	))
	if err != nil {
		t.Fatalf("CopySessionArtifactsContext return handoff: %v", err)
	}

	copied := result["copied"].([]map[string]any)
	wantPhysical := "sessions/sess_parent/runs/run_p2/files/delegations/dlg_1/findings.md"
	if copied[0]["logicalPath"] != "findings.md" ||
		copied[0]["targetLogicalPath"] != "delegations/dlg_1/findings.md" ||
		copied[0]["physicalPath"] != wantPhysical {
		t.Fatalf("copied[0] = %#v", copied[0])
	}

	// Empty targetLogicalPath defaults to logicalPath.
	resultDefault, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest(
		"sess_child",
		"sess_parent",
		"run_p3",
		map[string]any{
			"logicalPath":        "findings.md",
			"targetLogicalPath":  "",
			"sourcePhysicalPath": childRel,
		},
	))
	if err != nil {
		t.Fatalf("CopySessionArtifactsContext empty targetLogicalPath: %v", err)
	}
	copiedDefault := resultDefault["copied"].([]map[string]any)
	if copiedDefault[0]["targetLogicalPath"] != "findings.md" ||
		copiedDefault[0]["physicalPath"] != "sessions/sess_parent/runs/run_p3/files/findings.md" {
		t.Fatalf("copiedDefault[0] = %#v", copiedDefault[0])
	}

	// Parent continuation can read the promoted file, cannot update it.
	guard.provenance = Provenance{SessionID: "sess_parent", RunID: "run_p2", LogicalPath: "delegations/dlg_1/findings.md"}
	readRes, err := guardedCall(t, tools, "files.read", map[string]any{"path": "delegations/dlg_1/findings.md"})
	if err != nil || readRes["content"] != childContent {
		t.Fatalf("parent read of returned artifact = %#v, err=%v", readRes, err)
	}
	if _, err := guardedCall(t, tools, "files.update", map[string]any{
		"path":    "delegations/dlg_1/findings.md",
		"content": "changed",
	}); err == nil {
		t.Fatal("parent files.update succeeded on 0400 returned artifact")
	}
}

func TestCopySessionArtifactsIdempotencyAndConflictHandling(t *testing.T) {
	t.Run("identical 0400 target succeeds without rewriting inode", func(t *testing.T) {
		tools, sandbox := cleanupTools(t)
		sourceRel := "sessions/sess_src/runs/run_1/files/a.txt"
		writeSandboxFile(t, sandbox, sourceRel, "hello world")

		req := copyRequest("sess_src", "sess_dst", "run_2", map[string]any{
			"logicalPath":        "a.txt",
			"sourcePhysicalPath": sourceRel,
		})
		first, err := tools.CopySessionArtifactsContext(context.Background(), req)
		if err != nil {
			t.Fatalf("first copy: %v", err)
		}
		targetFull := filepath.Join(sandbox, "sessions/sess_dst/runs/run_2/files/a.txt")
		var beforeStat unix.Stat_t
		if err := unix.Lstat(targetFull, &beforeStat); err != nil {
			t.Fatal(err)
		}

		second, err := tools.CopySessionArtifactsContext(context.Background(), req)
		if err != nil {
			t.Fatalf("idempotent retry failed: %v", err)
		}
		var afterStat unix.Stat_t
		if err := unix.Lstat(targetFull, &afterStat); err != nil {
			t.Fatal(err)
		}
		if beforeStat.Ino != afterStat.Ino {
			t.Fatalf("idempotent retry replaced inode %d -> %d", beforeStat.Ino, afterStat.Ino)
		}
		if first["copied"].([]map[string]any)[0]["sha256"] != second["copied"].([]map[string]any)[0]["sha256"] {
			t.Fatalf("digests differ across retry: %#v vs %#v", first, second)
		}
	})

	t.Run("empty file copies and retries idempotently", func(t *testing.T) {
		tools, sandbox := cleanupTools(t)
		sourceRel := "sessions/sess_src/runs/run_1/files/empty.txt"
		writeSandboxFile(t, sandbox, sourceRel, "")

		req := copyRequest("sess_src", "sess_dst", "run_2", map[string]any{
			"logicalPath":        "empty.txt",
			"sourcePhysicalPath": sourceRel,
		})
		res, err := tools.CopySessionArtifactsContext(context.Background(), req)
		if err != nil {
			t.Fatalf("copy empty file: %v", err)
		}
		if res["copied"].([]map[string]any)[0]["bytes"] != 0 {
			t.Fatalf("bytes = %v, want 0", res["copied"].([]map[string]any)[0]["bytes"])
		}
		if _, err := tools.CopySessionArtifactsContext(context.Background(), req); err != nil {
			t.Fatalf("retry empty file: %v", err)
		}
	})

	t.Run("partial prior batch completes cleanly on retry", func(t *testing.T) {
		tools, sandbox := cleanupTools(t)
		srcA := "sessions/sess_src/runs/run_1/files/a.txt"
		srcB := "sessions/sess_src/runs/run_1/files/b.txt"
		writeSandboxFile(t, sandbox, srcA, "alpha")
		writeSandboxFile(t, sandbox, srcB, "beta")

		if _, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest(
			"sess_src", "sess_dst", "run_2",
			map[string]any{"logicalPath": "a.txt", "sourcePhysicalPath": srcA},
		)); err != nil {
			t.Fatal(err)
		}
		res, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest(
			"sess_src", "sess_dst", "run_2",
			map[string]any{"logicalPath": "a.txt", "sourcePhysicalPath": srcA},
			map[string]any{"logicalPath": "b.txt", "sourcePhysicalPath": srcB},
		))
		if err != nil {
			t.Fatalf("retry batch failed: %v", err)
		}
		if len(res["copied"].([]map[string]any)) != 2 {
			t.Fatalf("copied count = %d, want 2", len(res["copied"].([]map[string]any)))
		}
	})

	t.Run("fails when target has different content and leaves zero partial writes", func(t *testing.T) {
		tools, sandbox := cleanupTools(t)
		srcA := "sessions/sess_src/runs/run_1/files/a.txt"
		srcB := "sessions/sess_src/runs/run_1/files/b.txt"
		writeSandboxFile(t, sandbox, srcA, "alpha")
		writeSandboxFile(t, sandbox, srcB, "beta-new")

		existingB := filepath.Join(sandbox, "sessions/sess_dst/runs/run_2/files/b.txt")
		if err := os.MkdirAll(filepath.Dir(existingB), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(existingB, []byte("beta-old"), 0400); err != nil {
			t.Fatal(err)
		}

		_, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest(
			"sess_src", "sess_dst", "run_2",
			map[string]any{"logicalPath": "a.txt", "sourcePhysicalPath": srcA},
			map[string]any{"logicalPath": "b.txt", "sourcePhysicalPath": srcB},
		))
		if err == nil || !strings.Contains(err.Error(), "target artifact already exists") {
			t.Fatalf("err = %v, want target artifact already exists", err)
		}
		// Zero partial writes: a.txt must not have been written.
		if _, statErr := os.Stat(filepath.Join(sandbox, "sessions/sess_dst/runs/run_2/files/a.txt")); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("partial write left a.txt behind: %v", statErr)
		}
	})

	t.Run("fails when target has identical content but writable mode", func(t *testing.T) {
		tools, sandbox := cleanupTools(t)
		src := "sessions/sess_src/runs/run_1/files/a.txt"
		writeSandboxFile(t, sandbox, src, "same content")
		writeSandboxFile(t, sandbox, "sessions/sess_dst/runs/run_2/files/a.txt", "same content") // 0600

		_, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest(
			"sess_src", "sess_dst", "run_2",
			map[string]any{"logicalPath": "a.txt", "sourcePhysicalPath": src},
		))
		if err == nil || !strings.Contains(err.Error(), "target artifact already exists") {
			t.Fatalf("err = %v, want target artifact already exists for 0600 target", err)
		}
	})

	t.Run("fails when target is a directory", func(t *testing.T) {
		tools, sandbox := cleanupTools(t)
		src := "sessions/sess_src/runs/run_1/files/a.txt"
		writeSandboxFile(t, sandbox, src, "hello")
		if err := os.MkdirAll(filepath.Join(sandbox, "sessions/sess_dst/runs/run_2/files/a.txt"), 0700); err != nil {
			t.Fatal(err)
		}

		_, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest(
			"sess_src", "sess_dst", "run_2",
			map[string]any{"logicalPath": "a.txt", "sourcePhysicalPath": src},
		))
		if err == nil || !strings.Contains(err.Error(), "target artifact already exists") {
			t.Fatalf("err = %v, want target artifact already exists for directory target", err)
		}
	})
}

func TestCopySessionArtifactsRejectsInvalidParamsAndConfinementViolations(t *testing.T) {
	tools, sandbox := cleanupTools(t)
	writeSandboxFile(t, sandbox, "sessions/sess_src/runs/run_1/files/draft.md", "ok")
	writeSandboxFile(t, sandbox, "sessions/sess_other/runs/run_9/files/secret.md", "secret")

	validFile := map[string]any{
		"logicalPath":        "draft.md",
		"sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/draft.md",
	}

	nineFiles := make([]any, MaxArtifactHandoffFiles+1)
	for i := range nineFiles {
		name := fmt.Sprintf("f%d.md", i)
		nineFiles[i] = map[string]any{
			"logicalPath":        name,
			"sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/" + name,
		}
	}

	tooDeepComponents := make([]string, MaxSandboxPathDepth-ownedPathPrefixDepth+1)
	for i := range tooDeepComponents {
		tooDeepComponents[i] = "d"
	}
	tooDeepTarget := strings.Join(tooDeepComponents, "/")

	cases := map[string]map[string]any{
		"nil args":            nil,
		"unknown top field":   {"sourceSessionId": "sess_src", "targetSessionId": "sess_dst", "targetRunId": "run_2", "files": []any{validFile}, "extra": true},
		"missing source":      {"targetSessionId": "sess_dst", "targetRunId": "run_2", "files": []any{validFile}},
		"missing target":      {"sourceSessionId": "sess_src", "targetRunId": "run_2", "files": []any{validFile}},
		"missing targetRun":   {"sourceSessionId": "sess_src", "targetSessionId": "sess_dst", "files": []any{validFile}},
		"same session exact":  copyRequest("sess_src", "sess_src", "run_2", validFile),
		"same session case":   copyRequest("sess_src", "SESS_SRC", "run_2", validFile),
		"unsafe source id /":  copyRequest("sess/src", "sess_dst", "run_2", validFile),
		"unsafe target id \\": copyRequest("sess_src", `sess\dst`, "run_2", validFile),
		"unsafe run id ..":    copyRequest("sess_src", "sess_dst", "..", validFile),
		"unsafe id dot":       copyRequest(".sess_src", "sess_dst", "run_2", validFile),
		"unsafe id null":      copyRequest("sess\x00src", "sess_dst", "run_2", validFile),
		"unsafe id ctrl":      copyRequest("sess\nsrc", "sess_dst", "run_2", validFile),
		"unsafe id long":      copyRequest(strings.Repeat("a", 129), "sess_dst", "run_2", validFile),
		"unsafe id staging":   copyRequest(".turing-create-1", "sess_dst", "run_2", validFile),
		"empty files":         copyRequest("sess_src", "sess_dst", "run_2"),
		"too many files": {
			"sourceSessionId": "sess_src",
			"targetSessionId": "sess_dst",
			"targetRunId":     "run_2",
			"files":           nineFiles,
		},
		"non-array files": {
			"sourceSessionId": "sess_src",
			"targetSessionId": "sess_dst",
			"targetRunId":     "run_2",
			"files":           "draft.md",
		},
		"unknown file field": copyRequest("sess_src", "sess_dst", "run_2", map[string]any{
			"logicalPath":        "draft.md",
			"sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/draft.md",
			"mode":               "0600",
		}),
		"cross-session sourcePhysicalPath": copyRequest("sess_src", "sess_dst", "run_2", map[string]any{
			"logicalPath":        "secret.md",
			"sourcePhysicalPath": "sessions/sess_other/runs/run_9/files/secret.md",
		}),
		"sourcePhysicalPath outside sessions": copyRequest("sess_src", "sess_dst", "run_2", map[string]any{
			"logicalPath":        "draft.md",
			"sourcePhysicalPath": "draft.md",
		}),
		"sourcePhysicalPath traversal in run id": copyRequest("sess_src", "sess_dst", "run_2", map[string]any{
			"logicalPath":        "draft.md",
			"sourcePhysicalPath": "sessions/sess_src/runs/../sess_other/runs/run_9/files/draft.md",
		}),
		"sourcePhysicalPath mismatched logicalPath": copyRequest("sess_src", "sess_dst", "run_2", map[string]any{
			"logicalPath":        "draft.md",
			"sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/other.md",
		}),
		"sourcePhysicalPath missing files segment": copyRequest("sess_src", "sess_dst", "run_2", map[string]any{
			"logicalPath":        "draft.md",
			"sourcePhysicalPath": "sessions/sess_src/runs/run_1/draft.md",
		}),
		"sourcePhysicalPath trailing slash": copyRequest("sess_src", "sess_dst", "run_2", map[string]any{
			"logicalPath":        "draft.md",
			"sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/draft.md/",
		}),
		"logicalPath traversal": copyRequest("sess_src", "sess_dst", "run_2", map[string]any{
			"logicalPath":        "../draft.md",
			"sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/draft.md",
		}),
		"logicalPath inner dotdot": copyRequest("sess_src", "sess_dst", "run_2", map[string]any{
			"logicalPath":        "a/../draft.md",
			"sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/draft.md",
		}),
		"targetLogicalPath traversal": copyRequest("sess_src", "sess_dst", "run_2", map[string]any{
			"logicalPath":        "draft.md",
			"targetLogicalPath":  "../escape.md",
			"sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/draft.md",
		}),
		"logicalPath dot": copyRequest("sess_src", "sess_dst", "run_2", map[string]any{
			"logicalPath":        ".",
			"sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/.",
		}),
		"targetLogicalPath dot": copyRequest("sess_src", "sess_dst", "run_2", map[string]any{
			"logicalPath":        "draft.md",
			"targetLogicalPath":  ".",
			"sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/draft.md",
		}),
		"logicalPath sessions prefix": copyRequest("sess_src", "sess_dst", "run_2", map[string]any{
			"logicalPath":        "sessions/foo.md",
			"sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/sessions/foo.md",
		}),
		"targetLogicalPath SESSIONS prefix": copyRequest("sess_src", "sess_dst", "run_2", map[string]any{
			"logicalPath":        "draft.md",
			"targetLogicalPath":  "SESSIONS/foo.md",
			"sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/draft.md",
		}),
		"staging prefix in logicalPath": copyRequest("sess_src", "sess_dst", "run_2", map[string]any{
			"logicalPath":        ".turing-create-abc",
			"sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/.turing-create-abc",
		}),
		"staging prefix in targetLogicalPath": copyRequest("sess_src", "sess_dst", "run_2", map[string]any{
			"logicalPath":        "draft.md",
			"targetLogicalPath":  "sub/.TURING-UPDATE-xyz",
			"sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/draft.md",
		}),
		"blank whitespace targetLogicalPath": copyRequest("sess_src", "sess_dst", "run_2", map[string]any{
			"logicalPath":        "draft.md",
			"targetLogicalPath":  "   ",
			"sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/draft.md",
		}),
		"non-string targetLogicalPath": copyRequest("sess_src", "sess_dst", "run_2", map[string]any{
			"logicalPath":        "draft.md",
			"targetLogicalPath":  42,
			"sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/draft.md",
		}),
		"duplicate targetLogicalPath exact": copyRequest("sess_src", "sess_dst", "run_2",
			map[string]any{"logicalPath": "draft.md", "targetLogicalPath": "same.md", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/draft.md"},
			map[string]any{"logicalPath": "draft.md", "targetLogicalPath": "same.md", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/draft.md"},
		),
		"duplicate targetLogicalPath case-folded": copyRequest("sess_src", "sess_dst", "run_2",
			map[string]any{"logicalPath": "draft.md", "targetLogicalPath": "Draft.md", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/draft.md"},
			map[string]any{"logicalPath": "draft.md", "targetLogicalPath": "draft.md", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/draft.md"},
		),
		"duplicate targetLogicalPath NFC vs NFD": copyRequest("sess_src", "sess_dst", "run_2",
			map[string]any{"logicalPath": "draft.md", "targetLogicalPath": "caf\u00e9.md", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/draft.md"},
			map[string]any{"logicalPath": "draft.md", "targetLogicalPath": "cafe\u0301.md", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/draft.md"},
		),
		"conflicting target file and directory": copyRequest("sess_src", "sess_dst", "run_2",
			map[string]any{"logicalPath": "draft.md", "targetLogicalPath": "Notes", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/draft.md"},
			map[string]any{"logicalPath": "draft.md", "targetLogicalPath": "notes/sub.md", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/draft.md"},
		),
		"target path exceeds mapped depth": copyRequest("sess_src", "sess_dst", "run_2", map[string]any{
			"logicalPath":        "draft.md",
			"targetLogicalPath":  tooDeepTarget,
			"sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/draft.md",
		}),
	}

	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := tools.CopySessionArtifactsContext(context.Background(), args)
			if err == nil {
				t.Fatalf("expected invalid params error, got nil")
			}
			if !IsInvalidParams(err) {
				t.Fatalf("err = %v, want IsInvalidParams=true", err)
			}
		})
	}

	if _, err := os.Stat(filepath.Join(sandbox, "sessions", "sess_dst")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("rejected requests created target directory: %v", err)
	}
}

func TestCopySessionArtifactsRejectsSymlinksNonUTF8AndOverBudgetWithZeroPartialWrites(t *testing.T) {
	t.Run("source symlink", func(t *testing.T) {
		tools, sandbox := cleanupTools(t)
		writeSandboxFile(t, sandbox, "outside.txt", "secret")
		writeSandboxFile(t, sandbox, "sessions/sess_src/runs/run_1/files/good.txt", "ok")
		linkPath := filepath.Join(sandbox, "sessions/sess_src/runs/run_1/files/link.txt")
		if err := os.Symlink(filepath.Join(sandbox, "outside.txt"), linkPath); err != nil {
			t.Fatal(err)
		}

		_, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest(
			"sess_src", "sess_dst", "run_2",
			map[string]any{"logicalPath": "good.txt", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/good.txt"},
			map[string]any{"logicalPath": "link.txt", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/link.txt"},
		))
		if err == nil {
			t.Fatal("accepted source symlink")
		}
		if _, statErr := os.Stat(filepath.Join(sandbox, "sessions/sess_dst")); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("source symlink failure left partial target: %v", statErr)
		}
	})

	t.Run("source parent symlink", func(t *testing.T) {
		tools, sandbox := cleanupTools(t)
		writeSandboxFile(t, sandbox, "outside/secret.txt", "secret")
		filesDir := filepath.Join(sandbox, "sessions/sess_src/runs/run_1/files")
		if err := os.MkdirAll(filesDir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(sandbox, "outside"), filepath.Join(filesDir, "sub")); err != nil {
			t.Fatal(err)
		}

		_, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest(
			"sess_src", "sess_dst", "run_2",
			map[string]any{"logicalPath": "sub/secret.txt", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/sub/secret.txt"},
		))
		if err == nil {
			t.Fatal("accepted source parent symlink")
		}
	})

	t.Run("target leaf symlink", func(t *testing.T) {
		tools, sandbox := cleanupTools(t)
		writeSandboxFile(t, sandbox, "outside.txt", "keep-me")
		writeSandboxFile(t, sandbox, "sessions/sess_src/runs/run_1/files/a.txt", "alpha")
		writeSandboxFile(t, sandbox, "sessions/sess_src/runs/run_1/files/b.txt", "beta")

		dstFiles := filepath.Join(sandbox, "sessions/sess_dst/runs/run_2/files")
		if err := os.MkdirAll(dstFiles, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(sandbox, "outside.txt"), filepath.Join(dstFiles, "b.txt")); err != nil {
			t.Fatal(err)
		}

		_, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest(
			"sess_src", "sess_dst", "run_2",
			map[string]any{"logicalPath": "a.txt", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/a.txt"},
			map[string]any{"logicalPath": "b.txt", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/b.txt"},
		))
		if err == nil {
			t.Fatal("accepted target leaf symlink")
		}
		if data, readErr := os.ReadFile(filepath.Join(sandbox, "outside.txt")); readErr != nil || string(data) != "keep-me" {
			t.Fatalf("symlink target was modified: %q (err=%v)", data, readErr)
		}
		if _, statErr := os.Stat(filepath.Join(dstFiles, "a.txt")); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("target symlink failure left partial write a.txt: %v", statErr)
		}
	})

	t.Run("target parent symlink valid and broken", func(t *testing.T) {
		for _, broken := range []bool{false, true} {
			name := "valid"
			if broken {
				name = "broken"
			}
			t.Run(name, func(t *testing.T) {
				tools, sandbox := cleanupTools(t)
				writeSandboxFile(t, sandbox, "sessions/sess_src/runs/run_1/files/a.txt", "alpha")
				writeSandboxFile(t, sandbox, "sessions/sess_src/runs/run_1/files/b.txt", "beta")

				linkTarget := filepath.Join(sandbox, "outside_dir")
				if !broken {
					if err := os.MkdirAll(linkTarget, 0700); err != nil {
						t.Fatal(err)
					}
				}
				dstFiles := filepath.Join(sandbox, "sessions/sess_dst/runs/run_2/files")
				if err := os.MkdirAll(dstFiles, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(linkTarget, filepath.Join(dstFiles, "sub")); err != nil {
					t.Fatal(err)
				}

				_, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest(
					"sess_src", "sess_dst", "run_2",
					map[string]any{"logicalPath": "a.txt", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/a.txt"},
					map[string]any{"logicalPath": "b.txt", "targetLogicalPath": "sub/b.txt", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/b.txt"},
				))
				if err == nil {
					t.Fatalf("accepted %s target parent symlink", name)
				}
				if _, statErr := os.Stat(filepath.Join(dstFiles, "a.txt")); !errors.Is(statErr, os.ErrNotExist) {
					t.Fatalf("target parent symlink failure left partial write a.txt: %v", statErr)
				}
			})
		}
	})

	t.Run("non-UTF-8 binary source", func(t *testing.T) {
		tools, sandbox := cleanupTools(t)
		writeSandboxFile(t, sandbox, "sessions/sess_src/runs/run_1/files/good.txt", "valid utf-8")
		binPath := filepath.Join(sandbox, "sessions/sess_src/runs/run_1/files/bin.dat")
		if err := os.WriteFile(binPath, []byte{0xff, 0xfe, 0x00, 0x80}, 0600); err != nil {
			t.Fatal(err)
		}

		_, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest(
			"sess_src", "sess_dst", "run_2",
			map[string]any{"logicalPath": "good.txt", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/good.txt"},
			map[string]any{"logicalPath": "bin.dat", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/bin.dat"},
		))
		if err == nil {
			t.Fatal("accepted non-UTF-8 binary file")
		}
		if _, statErr := os.Stat(filepath.Join(sandbox, "sessions/sess_dst")); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("binary failure left partial target: %v", statErr)
		}
	})

	t.Run("missing source returns ENOENT and leaves zero partial writes", func(t *testing.T) {
		tools, sandbox := cleanupTools(t)
		writeSandboxFile(t, sandbox, "sessions/sess_src/runs/run_1/files/good.txt", "ok")

		_, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest(
			"sess_src", "sess_dst", "run_2",
			map[string]any{"logicalPath": "good.txt", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/good.txt"},
			map[string]any{"logicalPath": "missing.txt", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/missing.txt"},
		))
		if err == nil || (!errors.Is(err, unix.ENOENT) && !errors.Is(err, os.ErrNotExist)) {
			t.Fatalf("err = %v, want ENOENT/ErrNotExist", err)
		}
		if _, statErr := os.Stat(filepath.Join(sandbox, "sessions/sess_dst")); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("missing source failure left partial target: %v", statErr)
		}
	})

	t.Run("source file size boundary (512 KiB allowed, 512 KiB + 1 rejected)", func(t *testing.T) {
		tools, sandbox := cleanupTools(t)
		exact := strings.Repeat("a", MaxArtifactHandoffFileBytes)
		over := exact + "b"
		writeSandboxFile(t, sandbox, "sessions/sess_src/runs/run_1/files/exact.txt", exact)
		writeSandboxFile(t, sandbox, "sessions/sess_src/runs/run_1/files/over.txt", over)

		if _, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest(
			"sess_src", "sess_dst_ok", "run_2",
			map[string]any{"logicalPath": "exact.txt", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/exact.txt"},
		)); err != nil {
			t.Fatalf("512 KiB boundary rejected: %v", err)
		}

		_, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest(
			"sess_src", "sess_dst_fail", "run_2",
			map[string]any{"logicalPath": "exact.txt", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/exact.txt"},
			map[string]any{"logicalPath": "over.txt", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/over.txt"},
		))
		if err == nil {
			t.Fatal("accepted file over 512 KiB")
		}
		if _, statErr := os.Stat(filepath.Join(sandbox, "sessions/sess_dst_fail")); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("oversized file failure left partial target: %v", statErr)
		}
	})

	t.Run("total bytes boundary (2 MiB allowed, 2 MiB + 1 rejected with zero partial writes)", func(t *testing.T) {
		tools, sandbox := cleanupTools(t)
		chunk := strings.Repeat("x", MaxArtifactHandoffFileBytes)
		var four []map[string]any
		for i := 0; i < 4; i++ {
			name := "part" + strconv.Itoa(i) + ".txt"
			rel := "sessions/sess_src/runs/run_1/files/" + name
			writeSandboxFile(t, sandbox, rel, chunk)
			four = append(four, map[string]any{"logicalPath": name, "sourcePhysicalPath": rel})
		}
		extraRel := "sessions/sess_src/runs/run_1/files/extra.txt"
		writeSandboxFile(t, sandbox, extraRel, "!")

		if _, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest("sess_src", "sess_dst_exact", "run_2", four...)); err != nil {
			t.Fatalf("exact 2 MiB total rejected: %v", err)
		}

		overFive := append(four, map[string]any{"logicalPath": "extra.txt", "sourcePhysicalPath": extraRel})
		if _, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest("sess_src", "sess_dst_over", "run_2", overFive...)); err == nil {
			t.Fatal("accepted total > 2 MiB")
		}
		if _, statErr := os.Stat(filepath.Join(sandbox, "sessions/sess_dst_over")); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("over-budget total left partial target: %v", statErr)
		}
	})

	t.Run("source is a directory", func(t *testing.T) {
		tools, sandbox := cleanupTools(t)
		if err := os.MkdirAll(filepath.Join(sandbox, "sessions/sess_src/runs/run_1/files/adir"), 0700); err != nil {
			t.Fatal(err)
		}
		_, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest(
			"sess_src", "sess_dst", "run_2",
			map[string]any{"logicalPath": "adir", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/adir"},
		))
		if err == nil {
			t.Fatal("accepted directory as source")
		}
	})

	t.Run("nested files segment inside logicalPath succeeds", func(t *testing.T) {
		tools, sandbox := cleanupTools(t)
		rel := "sessions/sess_src/runs/run_1/files/sub/files/nested.md"
		writeSandboxFile(t, sandbox, rel, "nested")
		res, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest(
			"sess_src", "sess_dst", "run_2",
			map[string]any{"logicalPath": "sub/files/nested.md", "sourcePhysicalPath": rel},
		))
		if err != nil {
			t.Fatalf("nested files/ path rejected: %v", err)
		}
		if res["copied"].([]map[string]any)[0]["physicalPath"] != "sessions/sess_dst/runs/run_2/files/sub/files/nested.md" {
			t.Fatalf("unexpected physicalPath: %#v", res)
		}
	})

	t.Run("exact 8 files succeeds", func(t *testing.T) {
		tools, sandbox := cleanupTools(t)
		files := make([]map[string]any, MaxArtifactHandoffFiles)
		for i := 0; i < MaxArtifactHandoffFiles; i++ {
			name := fmt.Sprintf("f%d.md", i)
			rel := "sessions/sess_src/runs/run_1/files/" + name
			writeSandboxFile(t, sandbox, rel, "content-"+strconv.Itoa(i))
			files[i] = map[string]any{"logicalPath": name, "sourcePhysicalPath": rel}
		}
		res, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest("sess_src", "sess_dst", "run_2", files...))
		if err != nil {
			t.Fatalf("8 files rejected: %v", err)
		}
		if len(res["copied"].([]map[string]any)) != MaxArtifactHandoffFiles {
			t.Fatalf("copied = %d, want %d", len(res["copied"].([]map[string]any)), MaxArtifactHandoffFiles)
		}
	})
}

func TestCopySessionArtifactsConcurrentCallsDoNotDeadlock(t *testing.T) {
	tools, sandbox := cleanupTools(t)
	writeSandboxFile(t, sandbox, "sessions/sess_a/runs/run_1/files/x.md", "from-a")
	writeSandboxFile(t, sandbox, "sessions/sess_b/runs/run_1/files/y.md", "from-b")

	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for i := 0; i < 4; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			_, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest(
				"sess_a", "sess_b", "run_2",
				map[string]any{"logicalPath": "x.md", "sourcePhysicalPath": "sessions/sess_a/runs/run_1/files/x.md"},
			))
			errs <- err
		}()
		go func() {
			defer wg.Done()
			_, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest(
				"sess_b", "sess_a", "run_2",
				map[string]any{"logicalPath": "y.md", "sourcePhysicalPath": "sessions/sess_b/runs/run_1/files/y.md"},
			))
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent copy failed: %v", err)
		}
	}
}

func TestCopySessionArtifactsIsNotReachableViaToolDispatch(t *testing.T) {
	guard := &fakeGuard{provenance: Provenance{SessionID: "sess_1", RunID: "run_1", LogicalPath: ""}}
	tools, _ := guardedTools(t, guard)

	for _, name := range []string{"files.artifact_copy", "files.copy_session_artifacts", "artifact-copy"} {
		if _, err := tools.CallRequestContext(context.Background(), CallRequest{
			Name:            name,
			Args:            map[string]any{},
			ProvenanceToken: "capability",
			AgentID:         "general_assistant",
		}); err == nil || !IsInvalidParams(err) {
			t.Fatalf("CallRequestContext(%q) err = %v, want invalid params unknown tool", name, err)
		}
	}
}

// Issue 5: Receiving returned delegation files in a later run (e.g. a
// continuation run) must not hide artifacts written by earlier runs of the
// same session from files.list or files.search on ".".
func TestListAndSearchMergeEarlierRunsWithReturnedDelegationFiles(t *testing.T) {
	guard := &fakeGuard{provenance: Provenance{SessionID: "sess_parent", RunID: "run_1", LogicalPath: "notes.md"}}
	tools, sandbox := guardedTools(t, guard)

	if _, err := guardedCall(t, tools, "files.create", map[string]any{"path": "notes.md", "content": "parent alpha needle"}); err != nil {
		t.Fatal(err)
	}
	writeSandboxFile(t, sandbox, "sessions/sess_child/runs/run_c1/files/review.md", "specialist beta needle")
	if _, err := tools.CopySessionArtifactsContext(context.Background(), copyRequest(
		"sess_child", "sess_parent", "run_2",
		map[string]any{
			"logicalPath":        "review.md",
			"targetLogicalPath":  "delegations/dlg_1/review.md",
			"sourcePhysicalPath": "sessions/sess_child/runs/run_c1/files/review.md",
		},
	)); err != nil {
		t.Fatalf("return copy: %v", err)
	}

	// List "." from run_2 sees both delegations/ (run_2) and notes.md (run_1).
	guard.provenance = Provenance{SessionID: "sess_parent", RunID: "run_2", LogicalPath: ""}
	listRes, err := guardedCall(t, tools, "files.list", map[string]any{})
	if err != nil {
		t.Fatalf("files.list: %v", err)
	}
	items := listRes["items"].([]map[string]any)
	names := make([]string, 0, len(items))
	for _, item := range items {
		names = append(names, item["name"].(string))
	}
	if !equalStrings(names, []string{"delegations", "notes.md"}) {
		t.Fatalf("files.list names = %v, want [delegations notes.md]", names)
	}

	// Search "." from run_2 finds matches in BOTH run_1's notes.md and run_2's delegations/dlg_1/review.md.
	searchRes, err := guardedCall(t, tools, "files.search", map[string]any{"query": "needle"})
	if err != nil {
		t.Fatalf("files.search: %v", err)
	}
	matches := searchRes["matches"].([]map[string]any)
	if len(matches) != 2 {
		t.Fatalf("files.search matches = %+v, want 2 matches across runs", matches)
	}

	// Newer run shadowing: creating a newer notes.md in run_2 shadows run_1's notes.md in search.
	guard.provenance = Provenance{SessionID: "sess_parent", RunID: "run_2", LogicalPath: "notes.md"}
	if _, err := guardedCall(t, tools, "files.create", map[string]any{"path": "notes.md", "content": "updated without keyword"}); err != nil {
		t.Fatal(err)
	}
	guard.provenance = Provenance{SessionID: "sess_parent", RunID: "run_2", LogicalPath: ""}
	afterShadow, err := guardedCall(t, tools, "files.search", map[string]any{"query": "alpha"})
	if err != nil {
		t.Fatalf("files.search after shadow: %v", err)
	}
	if got := afterShadow["matches"].([]map[string]any); len(got) != 0 {
		t.Fatalf("older run's shadowed file leaked into search: %+v", got)
	}
}

// Issue 3: Concurrent CopySessionArtifactsContext and SessionCleanupContext on
// the same session namespace are strictly serialized via the namespace lock.
func TestCopySessionArtifactsAndSessionCleanupSerializeSafely(t *testing.T) {
	tools, sandbox := cleanupTools(t)
	writeSandboxFile(t, sandbox, "sessions/sess_src/runs/run_1/files/a.md", "hello")

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = tools.CopySessionArtifactsContext(context.Background(), copyRequest(
			"sess_src", "sess_target", "run_2",
			map[string]any{"logicalPath": "a.md", "sourcePhysicalPath": "sessions/sess_src/runs/run_1/files/a.md"},
		))
	}()
	go func() {
		defer wg.Done()
		if _, err := tools.SessionCleanupContext(context.Background(), map[string]any{
			"sessionId": "sess_target", "lifecycleVersion": float64(1),
		}); err != nil {
			t.Errorf("SessionCleanupContext: %v", err)
		}
	}()
	wg.Wait()

	// A follow-up cleanup always leaves the namespace completely absent.
	if _, err := tools.SessionCleanupContext(context.Background(), map[string]any{
		"sessionId": "sess_target", "lifecycleVersion": float64(2),
	}); err != nil {
		t.Fatalf("post-race SessionCleanupContext: %v", err)
	}
	if _, err := os.Stat(filepath.Join(sandbox, "sessions", "sess_target")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("sess_target still exists after cleanup: %v", err)
	}
}
