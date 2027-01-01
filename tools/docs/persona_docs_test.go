package docs

import (
	"strings"
	"testing"
)

// The default persona is active prose, pinned into every run exactly as
// written, not a commented-out placeholder the user must uncomment. This guard
// lives in tools/docs so it runs unconditionally on documentation-only changes.
func TestDocsDoNotClaimPersonaIsCommented(t *testing.T) {
	for _, relPath := range []string{"README.md", "CLAUDE.md"} {
		lower := strings.ToLower(repoFile(t, relPath))
		for _, forbidden := range []string{"commented default", "uncomment"} {
			if strings.Contains(lower, forbidden) {
				t.Fatalf("%s falsely describes the default persona as a commented-out placeholder (found %q); "+
					"it must instead say init.sh writes an active starter persona.md, pinned exactly as written, "+
					"only when the file is absent", relPath, forbidden)
			}
		}
	}
}
