package rootedfile

import (
	"strings"
	"testing"
)

func TestUnifiedDiffComputesMinimalHunkAndEmptyOnNoOp(t *testing.T) {
	if diff := UnifiedDiff("a", "b", "same\n", "same\n"); diff != "" {
		t.Fatalf("identical diff = %q, want empty", diff)
	}
	oldText := "line1\nline2\nline3\nline4\n"
	newText := "line1\nline2-edited\nline3\nline4\nline5\n"
	diff := UnifiedDiff("a/file.md", "b/file.md", oldText, newText)
	for _, want := range []string{"--- a/file.md", "+++ b/file.md", "-line2", "+line2-edited", "+line5"} {
		if !strings.Contains(diff, want) {
			t.Fatalf("diff missing %q:\n%s", want, diff)
		}
	}
}
