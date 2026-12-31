package skillfiles

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestScanUsesRelativeFolderPathAsIdentityAndCapturesReferences(t *testing.T) {
	root := t.TempDir()
	writeTestSkill(t, root, "writing/tone", `---
name: Calm tone
description: Keeps prose measured and direct
version: "2.1"
author: Ada
license: MIT
requires:
  - files.read
  - files.update
---
Use short sentences.
`)
	referencePath := filepath.Join(root, "writing", "tone", "references", "examples.md")
	if err := os.MkdirAll(filepath.Dir(referencePath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(referencePath, []byte("A measured example."), 0o600); err != nil {
		t.Fatal(err)
	}

	skills, err := New(root).Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 1 {
		t.Fatalf("skills = %+v, want one", skills)
	}
	skill := skills[0]
	if skill.ID != "writing/tone" || skill.Category != "writing" {
		t.Fatalf("identity = (%q, %q), want (writing/tone, writing)", skill.ID, skill.Category)
	}
	if skill.Name != "Calm tone" || skill.Description != "Keeps prose measured and direct" {
		t.Fatalf("metadata = (%q, %q)", skill.Name, skill.Description)
	}
	if skill.Version != "2.1" || skill.Author != "Ada" || skill.License != "MIT" {
		t.Fatalf("optional metadata = (%q, %q, %q)", skill.Version, skill.Author, skill.License)
	}
	if got := strings.Join(skill.Requires, ","); got != "files.read,files.update" {
		t.Fatalf("requires = %q", got)
	}
	if skill.Body != "Use short sentences." {
		t.Fatalf("body = %q", skill.Body)
	}
	if got := skill.References["references/examples.md"]; got != "A measured example." {
		t.Fatalf("reference = %q", got)
	}
}

func TestScanKeepsSameNamedSkillsDistinctByPath(t *testing.T) {
	root := t.TempDir()
	for _, id := range []string{"writing/tone", "email/tone"} {
		writeTestSkill(t, root, id, "---\nname: Tone\ndescription: Shared display name\n---\nBody for "+id+".\n")
	}

	skills, err := New(root).Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 2 {
		t.Fatalf("skills = %+v, want two", skills)
	}
	if skills[0].ID != "email/tone" || skills[1].ID != "writing/tone" {
		t.Fatalf("ids = %q, %q", skills[0].ID, skills[1].ID)
	}
}

func TestScanListsMalformedSkillInsteadOfSilentlyDroppingIt(t *testing.T) {
	root := t.TempDir()
	writeTestSkill(t, root, "writing/broken", "---\nname: Broken\n---\nBody\n")

	skills, err := New(root).Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 1 {
		t.Fatalf("skills = %+v, want malformed entry", skills)
	}
	if skills[0].ID != "writing/broken" || !strings.Contains(skills[0].ParseError, "description") {
		t.Fatalf("malformed skill = %+v", skills[0])
	}
}

func TestScanRejectsUnknownFrontmatterInsteadOfAcceptingAnIDOverride(t *testing.T) {
	root := t.TempDir()
	writeTestSkill(t, root, "writing/tone", "---\nname: Tone\ndescription: Direct prose\nid: permanent-tone\n---\nBody\n")

	skills, err := New(root).Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 1 || !strings.Contains(skills[0].ParseError, "id") {
		t.Fatalf("skills = %+v, want unknown id field reported", skills)
	}
	if skills[0].ID != "writing/tone" {
		t.Fatalf("id = %q, want path identity", skills[0].ID)
	}
}

func TestScanTreatsMissingRootAsEmpty(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "not-created")
	skills, err := New(missing).Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 0 {
		t.Fatalf("skills = %+v, want empty", skills)
	}
}

func TestScanTreatsEmptyRootAndFoldersWithoutSkillFilesAsEmpty(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "writing", "not-a-skill"), 0o700); err != nil {
		t.Fatal(err)
	}
	skills, err := New(root).Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 0 {
		t.Fatalf("skills = %+v, want empty", skills)
	}
}

func TestScanListsUnreadableSkillWithItsError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission bits are not enforced on Windows")
	}
	root := t.TempDir()
	writeTestSkill(t, root, "writing/locked", "---\nname: Locked\ndescription: Cannot read\n---\nBody\n")
	path := filepath.Join(root, "writing", "locked", "SKILL.md")
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o600) })

	skills, err := New(root).Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 1 || !strings.Contains(skills[0].ParseError, "read SKILL.md") {
		t.Fatalf("skills = %+v, want unreadable entry", skills)
	}
}

func TestScanListsOversizedSkillWithoutReadingIt(t *testing.T) {
	root := t.TempDir()
	writeTestSkill(t, root, "writing/huge", strings.Repeat("x", maxSkillFileBytes+1))

	skills, err := New(root).Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 1 || !strings.Contains(skills[0].ParseError, "exceeds") {
		t.Fatalf("skills = %+v, want size error", skills)
	}
}

func TestMisplacedSkillFileIsReportedWithoutHidingValidSkills(t *testing.T) {
	root := t.TempDir()
	writeTestSkill(t, root, "writing/tone", "---\nname: Tone\ndescription: Valid\n---\nBody\n")
	if err := os.WriteFile(filepath.Join(root, "SKILL.md"), []byte("hostile"), 0o600); err != nil {
		t.Fatal(err)
	}

	skills, err := New(root).Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 2 {
		t.Fatalf("skills = %+v, want misplaced entry and valid skill", skills)
	}
	var validFound, placementErrorFound bool
	for _, skill := range skills {
		validFound = validFound || skill.ID == "writing/tone" && skill.ParseError == ""
		placementErrorFound = placementErrorFound || strings.Contains(skill.ParseError, "category and skill folder")
	}
	if !validFound || !placementErrorFound {
		t.Fatalf("skills = %+v", skills)
	}
}

func TestScanReportsSymlinkedReferenceWithoutReadingOutsideTheSkill(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation requires privileges on Windows")
	}
	root := t.TempDir()
	writeTestSkill(t, root, "writing/tone", "---\nname: Tone\ndescription: Direct prose\n---\nBody\n")
	outside := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(outside, []byte("must not be read"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "writing", "tone", "references", "escape.md")
	if err := os.MkdirAll(filepath.Dir(link), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}

	skills, err := New(root).Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 1 || !strings.Contains(strings.ToLower(skills[0].ParseError), "symlink") {
		t.Fatalf("skills = %+v, want symlink error", skills)
	}
	if len(skills[0].References) != 0 {
		t.Fatalf("references = %+v, want no escaped content", skills[0].References)
	}
}

func TestScanIgnoresNonReferenceFilesInTheSkillFolder(t *testing.T) {
	root := t.TempDir()
	writeTestSkill(t, root, "writing/tone", "---\nname: Tone\ndescription: Direct prose\n---\nBody\n")
	script := filepath.Join(root, "writing", "tone", "scripts", "helper.bin")
	if err := os.MkdirAll(filepath.Dir(script), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(script, []byte{0xff, 0xfe, 0xfd}, 0o700); err != nil {
		t.Fatal(err)
	}

	skills, err := New(root).Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 1 || skills[0].ParseError != "" {
		t.Fatalf("skills = %+v, want valid skill", skills)
	}
	if len(skills[0].References) != 0 {
		t.Fatalf("references = %+v, want scripts excluded", skills[0].References)
	}
	if len(skills[0].UnsupportedContent) != 1 || skills[0].UnsupportedContent[0].Path != "scripts/helper.bin" {
		t.Fatalf("unsupported content = %+v, want scripts/helper.bin reported", skills[0].UnsupportedContent)
	}
}

func TestReadRejectsFileSwappedForSymlinkAfterInspection(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("O_NOFOLLOW is a Unix filesystem guarantee")
	}
	directory := t.TempDir()
	path := filepath.Join(directory, "SKILL.md")
	if err := os.WriteFile(path, []byte("inside"), 0o600); err != nil {
		t.Fatal(err)
	}
	inspected, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(outside, []byte("outside secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, path); err != nil {
		t.Fatal(err)
	}

	data, err := readBoundedRegularFileAfterInspect(path, 1024, inspected)
	if err == nil {
		t.Fatalf("read swapped symlink = %q, want rejection", data)
	}
	if strings.Contains(string(data), "outside secret") {
		t.Fatalf("outside content escaped through swapped symlink: %q", data)
	}
}

func TestReadRejectsParentDirectorySwappedForSymlinkAfterDiscovery(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("O_NOFOLLOW is a Unix filesystem guarantee")
	}
	root := t.TempDir()
	path := filepath.Join(root, "writing", "tone", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("inside"), 0o600); err != nil {
		t.Fatal(err)
	}
	inspected, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "SKILL.md"), []byte("outside secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	tone := filepath.Join(root, "writing", "tone")
	parked := filepath.Join(root, "writing", "tone-original")
	if err := os.Rename(tone, parked); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, tone); err != nil {
		t.Fatal(err)
	}

	data, err := readBoundedRegularFileWithinRootAfterInspect(root, path, 1024, inspected)
	if err == nil {
		t.Fatalf("read through swapped parent = %q, want rejection", data)
	}
	if strings.Contains(string(data), "outside secret") {
		t.Fatalf("outside content escaped through swapped parent: %q", data)
	}
}

func TestUnreadableSubtreeDoesNotHideValidSkill(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission bits are not enforced on Windows")
	}
	root := t.TempDir()
	writeTestSkill(t, root, "writing/tone", "---\nname: Tone\ndescription: Valid\n---\nBody\n")
	blocked := filepath.Join(root, "broken", "blocked")
	if err := os.MkdirAll(blocked, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(blocked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(blocked, 0o700) })

	skills, err := New(root).Scan()
	if err != nil {
		t.Fatal(err)
	}
	var valid bool
	for _, skill := range skills {
		valid = valid || skill.ID == "writing/tone" && skill.ParseError == ""
	}
	if !valid {
		t.Fatalf("skills = %+v, want valid skill retained", skills)
	}
}

func TestScanParsesStandardAgentSkillsFrontmatterAndTuringExtensions(t *testing.T) {
	root := t.TempDir()
	longDescription := strings.Repeat("Extract PDF text and fill forms cleanly. ", 20) // >500, <=1024 runes
	writeTestSkill(t, root, "documents/pdf-processing", `---
name: pdf-processing
description: `+strings.TrimSpace(longDescription)+`
license: Apache-2.0
compatibility: Designed for Claude Code and TuringAgent; requires pdftotext
metadata:
  author: example-org
  version: "1.4"
  domain: documents
allowed-tools: Bash(git:*) Bash(jq:*) Bash(git status) Read Bash(git:*)
requires:
  - files.read
---
Read the reference guide before editing PDFs.
`)
	assetPath := filepath.Join(root, "documents", "pdf-processing", "assets", "template.json")
	if err := os.MkdirAll(filepath.Dir(assetPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(assetPath, []byte(`{"ok":true}`), 0o600); err != nil {
		t.Fatal(err)
	}

	skills, err := New(root).Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 1 || skills[0].ParseError != "" {
		t.Fatalf("skills = %+v, want valid standard Agent Skills bundle", skills)
	}
	skill := skills[0]
	if skill.Name != "pdf-processing" || skill.License != "Apache-2.0" {
		t.Fatalf("basic metadata = (%q, %q)", skill.Name, skill.License)
	}
	if skill.Author != "example-org" || skill.Version != "1.4" {
		t.Fatalf("author/version fallback from metadata = (%q, %q)", skill.Author, skill.Version)
	}
	if skill.Compatibility != "Designed for Claude Code and TuringAgent; requires pdftotext" {
		t.Fatalf("compatibility = %q", skill.Compatibility)
	}
	if skill.Metadata["domain"] != "documents" || skill.Metadata["author"] != "example-org" || skill.Metadata["version"] != "1.4" {
		t.Fatalf("metadata = %+v", skill.Metadata)
	}
	wantAllowed := "Bash(git:*),Bash(jq:*),Bash(git status),Read"
	if got := strings.Join(skill.AllowedTools, ","); got != wantAllowed {
		t.Fatalf("allowed-tools = %q, want %q", got, wantAllowed)
	}
	// allowed-tools must never pollute Turing's requires capability list.
	if got := strings.Join(skill.Requires, ","); got != "files.read" {
		t.Fatalf("requires = %q, want only explicit files.read", got)
	}
	// Static non-executable assets produce no unsupported executable diagnostics.
	if len(skill.UnsupportedContent) != 0 {
		t.Fatalf("unsupported content = %+v, want empty for non-executable JSON asset", skill.UnsupportedContent)
	}
}

func TestScanParsesAllowedToolsYAMLSequenceAndTopLevelMetadataPrecedence(t *testing.T) {
	root := t.TempDir()
	writeTestSkill(t, root, "dev/code-review", `---
name: code-review
description: Reviews pull requests for logic defects
author: Top Author
version: "3.0"
metadata:
  author: Meta Author
  version: "1.0"
allowed-tools:
  - Read
  - Grep
  - Bash(git diff)
  - Read
---
Inspect every changed line.
`)

	skills, err := New(root).Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 1 || skills[0].ParseError != "" {
		t.Fatalf("skills = %+v", skills)
	}
	skill := skills[0]
	if skill.Author != "Top Author" || skill.Version != "3.0" {
		t.Fatalf("top-level author/version = (%q, %q), want top-level precedence", skill.Author, skill.Version)
	}
	if skill.Metadata["author"] != "Meta Author" || skill.Metadata["version"] != "1.0" {
		t.Fatalf("metadata map should stay verbatim: %+v", skill.Metadata)
	}
	if got := strings.Join(skill.AllowedTools, ","); got != "Read,Grep,Bash(git diff)" {
		t.Fatalf("allowed-tools = %q", got)
	}
	if len(skill.Requires) != 0 {
		t.Fatalf("requires = %+v, want empty", skill.Requires)
	}
}

func TestScanRejectsInvalidSkillNamesAndFrontmatterBoundsFailClosed(t *testing.T) {
	cases := []struct {
		label       string
		frontmatter string
		wantError   string
	}{
		{
			label:       "leading hyphen",
			frontmatter: "name: -pdf\ndescription: Valid",
			wantError:   "hyphen",
		},
		{
			label:       "trailing hyphen",
			frontmatter: "name: pdf-\ndescription: Valid",
			wantError:   "hyphen",
		},
		{
			label:       "consecutive hyphens",
			frontmatter: "name: pdf--processing\ndescription: Valid",
			wantError:   "consecutive hyphens",
		},
		{
			label:       "path traversal in name",
			frontmatter: "name: ../escape\ndescription: Valid",
			wantError:   "path traversal",
		},
		{
			label:       "absolute path in name",
			frontmatter: "name: /etc/passwd\ndescription: Valid",
			wantError:   "must not be a path",
		},
		{
			label:       "backslash traversal in name",
			frontmatter: "name: 'foo\\..\\bar'\ndescription: Valid",
			wantError:   "path traversal",
		},
		{
			label:       "control character in name",
			frontmatter: "name: \"bad\\nname\"\ndescription: Valid",
			wantError:   "control characters",
		},
		{
			label:       "bidi override in name",
			frontmatter: "name: \"safe\\u202eevil\"\ndescription: Valid",
			wantError:   "control characters",
		},
		{
			label:       "punctuation-only name",
			frontmatter: "name: '***'\ndescription: Valid",
			wantError:   "letter or digit",
		},
		{
			label:       "description over 1024 runes",
			frontmatter: "name: valid-skill\ndescription: " + strings.Repeat("a", maxDescriptionRunes+1),
			wantError:   "description exceeds",
		},
		{
			label:       "compatibility over 500 runes",
			frontmatter: "name: valid-skill\ndescription: Valid\ncompatibility: " + strings.Repeat("c", maxCompatibilityRunes+1),
			wantError:   "compatibility exceeds",
		},
		{
			label:       "license over limit",
			frontmatter: "name: valid-skill\ndescription: Valid\nlicense: " + strings.Repeat("l", maxLicenseRunes+1),
			wantError:   "license exceeds",
		},
		{
			label:       "version over limit",
			frontmatter: "name: valid-skill\ndescription: Valid\nversion: " + strings.Repeat("v", maxVersionRunes+1),
			wantError:   "version exceeds",
		},
		{
			label:       "author over limit",
			frontmatter: "name: valid-skill\ndescription: Valid\nauthor: " + strings.Repeat("a", maxAuthorRunes+1),
			wantError:   "author exceeds",
		},
		{
			label:       "nested metadata object",
			frontmatter: "name: valid-skill\ndescription: Valid\nmetadata:\n  nested:\n    key: value",
			wantError:   "scalar string",
		},
		{
			label:       "null metadata value",
			frontmatter: "name: valid-skill\ndescription: Valid\nmetadata:\n  key: null",
			wantError:   "scalar string",
		},
		{
			label:       "duplicate metadata key after trim",
			frontmatter: "name: valid-skill\ndescription: Valid\nmetadata:\n  'a': one\n  ' a ': two",
			wantError:   "duplicate key",
		},
		{
			label:       "metadata value over limit",
			frontmatter: "name: valid-skill\ndescription: Valid\nmetadata:\n  note: " + strings.Repeat("m", maxMetadataValueRunes+1),
			wantError:   "exceeds",
		},
		{
			label:       "unbalanced allowed-tools parentheses",
			frontmatter: "name: valid-skill\ndescription: Valid\nallowed-tools: Bash(git:*",
			wantError:   "unbalanced parentheses",
		},
		{
			label:       "mapping allowed-tools",
			frontmatter: "name: valid-skill\ndescription: Valid\nallowed-tools:\n  tool: Read",
			wantError:   "allowed-tools",
		},
		{
			label:       "non-string sequence item in allowed-tools",
			frontmatter: "name: valid-skill\ndescription: Valid\nallowed-tools:\n  - 123",
			wantError:   "must be strings",
		},
		{
			label:       "oversized allowed-tools entry",
			frontmatter: "name: valid-skill\ndescription: Valid\nallowed-tools: " + strings.Repeat("t", maxAllowedToolRunes+1),
			wantError:   "allowed-tools entry exceeds",
		},
	}

	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			root := t.TempDir()
			writeTestSkill(t, root, "writing/sample", "---\n"+tc.frontmatter+"\n---\nBody\n")
			skills, err := New(root).Scan()
			if err != nil {
				t.Fatal(err)
			}
			if len(skills) != 1 || !strings.Contains(skills[0].ParseError, tc.wantError) {
				t.Fatalf("skills = %+v, want parse error containing %q", skills, tc.wantError)
			}
			if skills[0].Body != "" || len(skills[0].AllowedTools) != 0 || len(skills[0].Requires) != 0 {
				t.Fatalf("failed skill leaked parsed fields: %+v", skills[0])
			}
		})
	}
}

func TestScanRejectsInvalidFolderSegmentNamesAndNestedSkillFiles(t *testing.T) {
	cases := []struct {
		label     string
		id        string
		wantError string
	}{
		{"hidden category", ".hidden/tone", "category folder name"},
		{"hidden skill", "writing/.hidden", "skill folder name"},
		{"leading hyphen folder", "writing/-bad", "skill folder name"},
		{"consecutive hyphens folder", "writing/bad--name", "skill folder name"},
		{"leading whitespace in folder", "writing/ bad", "leading or trailing whitespace"},
		{"dotdot in folder", "writing/foo..bar", "skill folder name"},
		{"invisible zero-width folder", "\u200b/\u2066", "letter or digit"},
		{"bidi override in folder", "writing/safe\u202eevil", "control characters"},
	}
	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			root := t.TempDir()
			writeTestSkill(t, root, tc.id, "---\nname: Valid\ndescription: Valid\n---\nBody\n")
			skills, err := New(root).Scan()
			if err != nil {
				t.Fatal(err)
			}
			if len(skills) != 1 || !strings.Contains(skills[0].ParseError, tc.wantError) {
				t.Fatalf("skills = %+v, want error containing %q", skills, tc.wantError)
			}
			if skills[0].Body != "" {
				t.Fatalf("invalid folder skill leaked body: %+v", skills[0])
			}
		})
	}

	t.Run("nested SKILL.md inside bundle", func(t *testing.T) {
		root := t.TempDir()
		writeTestSkill(t, root, "writing/tone", "---\nname: tone\ndescription: Valid\n---\nBody\n")
		nested := filepath.Join(root, "writing", "tone", "nested", "SKILL.md")
		if err := os.MkdirAll(filepath.Dir(nested), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(nested, []byte("---\nname: nested\ndescription: Bad\n---\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		skills, err := New(root).Scan()
		if err != nil {
			t.Fatal(err)
		}
		if len(skills) != 1 || !strings.Contains(skills[0].ParseError, "nested SKILL.md") {
			t.Fatalf("skills = %+v, want nested SKILL.md error", skills)
		}
		if skills[0].Body != "" {
			t.Fatalf("failed bundle leaked body: %+v", skills[0])
		}
	})
}

func TestScanRejectsSymlinksAcrossCategorySkillAndBundlePaths(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation requires privileges on Windows")
	}

	t.Run("symlinked category folder", func(t *testing.T) {
		root := t.TempDir()
		outside := t.TempDir()
		writeTestSkill(t, outside, "escaped", "---\nname: escaped\ndescription: Bad\n---\nSecret\n")
		if err := os.Symlink(outside, filepath.Join(root, "evil-cat")); err != nil {
			t.Fatal(err)
		}
		skills, err := New(root).Scan()
		if err != nil {
			t.Fatal(err)
		}
		if len(skills) != 1 || !strings.Contains(skills[0].ParseError, "symlink") {
			t.Fatalf("skills = %+v, want symlink error", skills)
		}
	})

	t.Run("symlinked skill folder", func(t *testing.T) {
		root := t.TempDir()
		outside := t.TempDir()
		if err := os.WriteFile(filepath.Join(outside, "SKILL.md"), []byte("---\nname: escaped\ndescription: Bad\n---\nSecret\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(root, "writing"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(root, "writing", "escaped")); err != nil {
			t.Fatal(err)
		}
		skills, err := New(root).Scan()
		if err != nil {
			t.Fatal(err)
		}
		if len(skills) != 1 || !strings.Contains(skills[0].ParseError, "symlink") {
			t.Fatalf("skills = %+v, want symlink error", skills)
		}
	})

	t.Run("symlink inside scripts directory fails closed", func(t *testing.T) {
		root := t.TempDir()
		writeTestSkill(t, root, "writing/tone", "---\nname: tone\ndescription: Valid\n---\nBody\n")
		outside := filepath.Join(t.TempDir(), "secret.sh")
		if err := os.WriteFile(outside, []byte("#!/bin/sh\necho secret\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(root, "writing", "tone", "scripts", "escape.sh")
		if err := os.MkdirAll(filepath.Dir(link), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, link); err != nil {
			t.Fatal(err)
		}
		skills, err := New(root).Scan()
		if err != nil {
			t.Fatal(err)
		}
		if len(skills) != 1 || !strings.Contains(skills[0].ParseError, "symlink") {
			t.Fatalf("skills = %+v, want symlink error", skills)
		}
		if skills[0].Body != "" || len(skills[0].UnsupportedContent) != 0 {
			t.Fatalf("failed bundle leaked state: %+v", skills[0])
		}
	})

	t.Run("symlinked assets directory fails closed", func(t *testing.T) {
		root := t.TempDir()
		writeTestSkill(t, root, "writing/tone", "---\nname: tone\ndescription: Valid\n---\nBody\n")
		outside := t.TempDir()
		if err := os.Symlink(outside, filepath.Join(root, "writing", "tone", "assets")); err != nil {
			t.Fatal(err)
		}
		skills, err := New(root).Scan()
		if err != nil {
			t.Fatal(err)
		}
		if len(skills) != 1 || !strings.Contains(skills[0].ParseError, "symlink") {
			t.Fatalf("skills = %+v, want symlink error", skills)
		}
	})
}

func TestScanRejectsOversizedBundlesFailClosed(t *testing.T) {
	t.Run("single bundle file exceeds ceiling", func(t *testing.T) {
		root := t.TempDir()
		writeTestSkill(t, root, "writing/tone", "---\nname: tone\ndescription: Valid\n---\nBody\n")
		big := filepath.Join(root, "writing", "tone", "assets", "blob.dat")
		if err := os.MkdirAll(filepath.Dir(big), 0o700); err != nil {
			t.Fatal(err)
		}
		f, err := os.OpenFile(big, os.O_CREATE|os.O_WRONLY, 0o600)
		if err != nil {
			t.Fatal(err)
		}
		if err := f.Truncate(maxBundleFileBytes + 1); err != nil {
			_ = f.Close()
			t.Fatal(err)
		}
		_ = f.Close()

		skills, err := New(root).Scan()
		if err != nil {
			t.Fatal(err)
		}
		if len(skills) != 1 || !strings.Contains(skills[0].ParseError, "exceeds") {
			t.Fatalf("skills = %+v, want single-file ceiling error", skills)
		}
		if skills[0].Body != "" {
			t.Fatalf("oversized bundle leaked body: %+v", skills[0])
		}
	})

	t.Run("total bundle bytes exceed ceiling", func(t *testing.T) {
		root := t.TempDir()
		writeTestSkill(t, root, "writing/tone", "---\nname: tone\ndescription: Valid\n---\nBody\n")
		assetsDir := filepath.Join(root, "writing", "tone", "assets")
		if err := os.MkdirAll(assetsDir, 0o700); err != nil {
			t.Fatal(err)
		}
		// 5 files * 1 MiB = 5 MiB > 4 MiB total ceiling (each within 1 MiB single-file limit).
		for i := 0; i < 5; i++ {
			name := filepath.Join(assetsDir, "chunk-"+string(rune('a'+i))+".dat")
			f, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY, 0o600)
			if err != nil {
				t.Fatal(err)
			}
			if err := f.Truncate(maxBundleFileBytes); err != nil {
				_ = f.Close()
				t.Fatal(err)
			}
			_ = f.Close()
		}

		skills, err := New(root).Scan()
		if err != nil {
			t.Fatal(err)
		}
		if len(skills) != 1 || !strings.Contains(skills[0].ParseError, "skill bundle exceeds") {
			t.Fatalf("skills = %+v, want total-bytes error", skills)
		}
		if skills[0].Body != "" {
			t.Fatalf("oversized bundle leaked body: %+v", skills[0])
		}
	})

	t.Run("bundle file count exceeds ceiling", func(t *testing.T) {
		root := t.TempDir()
		writeTestSkill(t, root, "writing/tone", "---\nname: tone\ndescription: Valid\n---\nBody\n")
		assetsDir := filepath.Join(root, "writing", "tone", "assets")
		if err := os.MkdirAll(assetsDir, 0o700); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < maxBundleFiles; i++ {
			path := filepath.Join(assetsDir, "f-"+strings.ReplaceAll(filepath.Base(t.TempDir()), "/", "")+".txt")
			if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
				t.Fatal(err)
			}
		}

		skills, err := New(root).Scan()
		if err != nil {
			t.Fatal(err)
		}
		if len(skills) != 1 || !strings.Contains(skills[0].ParseError, "exceeds") {
			t.Fatalf("skills = %+v, want file-count error", skills)
		}
	})

	t.Run("bundle nesting depth exceeds ceiling", func(t *testing.T) {
		root := t.TempDir()
		writeTestSkill(t, root, "writing/tone", "---\nname: tone\ndescription: Valid\n---\nBody\n")
		deep := filepath.Join(root, "writing", "tone")
		for i := 0; i <= maxBundleDepth; i++ {
			deep = filepath.Join(deep, "d")
		}
		if err := os.MkdirAll(deep, 0o700); err != nil {
			t.Fatal(err)
		}
		skills, err := New(root).Scan()
		if err != nil {
			t.Fatal(err)
		}
		if len(skills) != 1 || !strings.Contains(skills[0].ParseError, "depth") {
			t.Fatalf("skills = %+v, want depth error", skills)
		}
	})
}

func TestScanDetectsUnsupportedExecutableContentWithoutExecutingIt(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix executable bits are not enforced on Windows")
	}
	root := t.TempDir()
	writeTestSkill(t, root, "docs/pdf-processing", "---\nname: pdf-processing\ndescription: Handles PDFs\n---\nBody\n")
	bundle := filepath.Join(root, "docs", "pdf-processing")

	files := []struct {
		rel  string
		mode os.FileMode
	}{
		{"scripts/extract.py", 0o600},
		{"scripts/nested/run.sh", 0o700},
		{"assets/helper.sh", 0o600},
		{"assets/tool", 0o755},
		{"assets/template.json", 0o600},
		{"references/guide.md", 0o600},
	}
	for _, f := range files {
		full := filepath.Join(bundle, filepath.FromSlash(f.rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("content"), f.mode); err != nil {
			t.Fatal(err)
		}
	}

	skills, err := New(root).Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 1 || skills[0].ParseError != "" {
		t.Fatalf("skills = %+v, want valid skill with diagnostics", skills)
	}
	skill := skills[0]
	if len(skill.References) != 1 || skill.References["references/guide.md"] != "content" {
		t.Fatalf("references = %+v, want only references/guide.md", skill.References)
	}
	gotPaths := make([]string, len(skill.UnsupportedContent))
	for i, item := range skill.UnsupportedContent {
		gotPaths[i] = item.Path
		if !strings.Contains(strings.ToLower(item.Reason), "inert") {
			t.Fatalf("unsupported reason should state inert: %+v", item)
		}
	}
	wantPaths := "assets/helper.sh,assets/tool,scripts/extract.py,scripts/nested/run.sh"
	if got := strings.Join(gotPaths, ","); got != wantPaths {
		t.Fatalf("unsupported paths = %q, want %q", got, wantPaths)
	}
}

func TestScanPreservesExistingTuringSkillNamesFoldersAndMultilineLicense(t *testing.T) {
	root := t.TempDir()
	cases := []struct {
		id          string
		name        string
		description string
		license     string
	}{
		{"engineering/c++", "CI/CD review", "Existing Turing skill", "Proprietary.\nSee LICENSE.txt for terms."},
		{"writing/_drafts", "Q1 -- Q2 notes", "Existing Turing skill", "MIT"},
		{"writing/my notes", "R&D style guide", "Existing Turing skill", "Apache-2.0"},
		{"notes/cafe\u0301-notes", "Cafe\u0301 Notes", "Existing Turing skill", "BSD-3-Clause"},
		{"dev/emoji-review", "👩\u200d💻 Code review", "Reviews PRs with 👩\u200d💻 checklists", "MIT"},
		{"writing/persian-style", "می\u200cخواهم راهنما", "سبک نوشتاری فارسی با می\u200cخواهم", "MIT"},
	}
	for _, tc := range cases {
		licenseYAML := strings.ReplaceAll(tc.license, "\n", "\n  ")
		writeTestSkill(t, root, tc.id, fmt.Sprintf("---\nname: %q\ndescription: %q\nlicense: |\n  %s\n---\nBody.\n", tc.name, tc.description, licenseYAML))
	}

	skills, err := New(root).Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != len(cases) {
		t.Fatalf("skills count = %d, want %d: %+v", len(skills), len(cases), skills)
	}
	for _, skill := range skills {
		if skill.ParseError != "" {
			t.Fatalf("existing Turing skill %q unexpectedly failed: %s", skill.ID, skill.ParseError)
		}
	}
}

func TestInspectSkillBundleRejectsSwappedSkillFileInode(t *testing.T) {
	root := t.TempDir()
	writeTestSkill(t, root, "docs/tone", "---\nname: tone\ndescription: Valid\n---\nBody.\n")
	otherFile := filepath.Join(t.TempDir(), "other.md")
	if err := os.WriteFile(otherFile, []byte("other"), 0o600); err != nil {
		t.Fatal(err)
	}
	otherInfo, err := os.Lstat(otherFile)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := inspectSkillBundle(root, "docs/tone", otherInfo); err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatalf("inspectSkillBundle error = %v, want changed error", err)
	}
}

func TestScanAcceptsEmptySubdirectoriesInsideSkillBundle(t *testing.T) {
	root := t.TempDir()
	writeTestSkill(t, root, "docs/empty-dirs", "---\nname: empty-dirs\ndescription: Has empty optional directories\n---\nBody.\n")
	bundle := filepath.Join(root, "docs", "empty-dirs")
	for _, dir := range []string{"references", "scripts", "assets"} {
		if err := os.MkdirAll(filepath.Join(bundle, dir), 0o700); err != nil {
			t.Fatal(err)
		}
	}

	skills, err := New(root).Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 1 || skills[0].ParseError != "" {
		t.Fatalf("skills = %+v, want valid skill with empty subdirectories", skills)
	}
	if len(skills[0].References) != 0 || len(skills[0].UnsupportedContent) != 0 {
		t.Fatalf("unexpected references/unsupported: %+v", skills[0])
	}
}

func TestScanTruncatesOversizedMetadataKeysInParseErrorAndEnforcesCollectionLimits(t *testing.T) {
	t.Run("oversized metadata key is truncated in ParseError", func(t *testing.T) {
		root := t.TempDir()
		hugeKey := strings.Repeat("k", 20000)
		// Explicit YAML key syntax (? key / : value) bypasses YAML's 1024-char
		// implicit key limit so metadataMap.UnmarshalYAML receives the 20 KB key.
		writeTestSkill(t, root, "docs/huge-key", "---\nname: huge-key\ndescription: Valid\nmetadata:\n  ? "+hugeKey+"\n  : value\n---\nBody.\n")
		skills, err := New(root).Scan()
		if err != nil {
			t.Fatal(err)
		}
		if len(skills) != 1 || !strings.Contains(skills[0].ParseError, "exceeds") {
			t.Fatalf("skills = %+v, want key length error", skills)
		}
		if len(skills[0].ParseError) >= 256 {
			t.Fatalf("ParseError leaked oversized key (%d bytes)", len(skills[0].ParseError))
		}
	})

	t.Run("metadata entry count ceiling", func(t *testing.T) {
		root := t.TempDir()
		var meta strings.Builder
		for i := 0; i <= maxMetadataEntries; i++ {
			fmt.Fprintf(&meta, "  k%d: v%d\n", i, i)
		}
		writeTestSkill(t, root, "docs/many-meta", "---\nname: many-meta\ndescription: Valid\nmetadata:\n"+meta.String()+"---\nBody.\n")
		skills, err := New(root).Scan()
		if err != nil {
			t.Fatal(err)
		}
		if len(skills) != 1 || !strings.Contains(skills[0].ParseError, "metadata exceeds") {
			t.Fatalf("skills = %+v, want metadata entry ceiling error", skills)
		}
	})

	t.Run("allowed-tools count ceiling", func(t *testing.T) {
		root := t.TempDir()
		tools := make([]string, maxAllowedTools+1)
		for i := range tools {
			tools[i] = fmt.Sprintf("Tool%d", i)
		}
		writeTestSkill(t, root, "docs/many-tools", "---\nname: many-tools\ndescription: Valid\nallowed-tools: "+strings.Join(tools, " ")+"\n---\nBody.\n")
		skills, err := New(root).Scan()
		if err != nil {
			t.Fatal(err)
		}
		if len(skills) != 1 || !strings.Contains(skills[0].ParseError, "allowed-tools exceeds") {
			t.Fatalf("skills = %+v, want allowed-tools ceiling error", skills)
		}
	})
}

func TestScanRejectsSymlinkedSkillFilesReferencesFIFOsNonUTF8AndClearsParsedFields(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix symlinks and FIFOs are not supported on Windows")
	}

	t.Run("symlinked SKILL.md at root, category, and skill level", func(t *testing.T) {
		root := t.TempDir()
		outside := filepath.Join(t.TempDir(), "outside.md")
		if err := os.WriteFile(outside, []byte("---\nname: outside\ndescription: Bad\n---\nSecret\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(root, "SKILL.md")); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(root, "cat", "target"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(root, "cat", "SKILL.md")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(root, "cat", "target", "SKILL.md")); err != nil {
			t.Fatal(err)
		}
		skills, err := New(root).Scan()
		if err != nil {
			t.Fatal(err)
		}
		if len(skills) != 3 {
			t.Fatalf("skills = %+v, want 3 failed entries", skills)
		}
		for _, skill := range skills {
			if skill.ParseError == "" || skill.Body != "" {
				t.Fatalf("symlinked SKILL.md was not rejected fail-closed: %+v", skill)
			}
		}
	})

	t.Run("symlinked references folder clears parsed metadata and compatibility", func(t *testing.T) {
		root := t.TempDir()
		writeTestSkill(t, root, "docs/escape", `---
name: escape
description: Valid frontmatter before bundle fails
compatibility: Portable
metadata:
  author: attacker
allowed-tools: Read
requires:
  - files.read
---
Secret body that must be cleared.
`)
		outside := t.TempDir()
		if err := os.Symlink(outside, filepath.Join(root, "docs", "escape", "references")); err != nil {
			t.Fatal(err)
		}
		skills, err := New(root).Scan()
		if err != nil {
			t.Fatal(err)
		}
		if len(skills) != 1 || !strings.Contains(skills[0].ParseError, "references must be a real directory") {
			t.Fatalf("skills = %+v, want references symlink error", skills)
		}
		s := skills[0]
		if s.Body != "" || s.Compatibility != "" || len(s.Metadata) != 0 || len(s.AllowedTools) != 0 || len(s.Requires) != 0 || len(s.References) != 0 || s.Revision != "" {
			t.Fatalf("failed bundle leaked parsed fields: %+v", s)
		}
	})

	t.Run("FIFO inside bundle and references fails closed without blocking", func(t *testing.T) {
		root := t.TempDir()
		writeTestSkill(t, root, "docs/fifo-ref", "---\nname: fifo-ref\ndescription: Valid\n---\nBody\n")
		refDir := filepath.Join(root, "docs", "fifo-ref", "references")
		if err := os.MkdirAll(refDir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := unix.Mkfifo(filepath.Join(refDir, "pipe.md"), 0o600); err != nil {
			t.Fatal(err)
		}
		writeTestSkill(t, root, "docs/fifo-asset", "---\nname: fifo-asset\ndescription: Valid\n---\nBody\n")
		if err := unix.Mkfifo(filepath.Join(root, "docs", "fifo-asset", "pipe.dat"), 0o600); err != nil {
			t.Fatal(err)
		}
		skills, err := New(root).Scan()
		if err != nil {
			t.Fatal(err)
		}
		if len(skills) != 2 {
			t.Fatalf("skills = %+v, want two", skills)
		}
		for _, skill := range skills {
			if !strings.Contains(skill.ParseError, "regular file") || skill.Body != "" {
				t.Fatalf("FIFO was not rejected fail-closed: %+v", skill)
			}
		}
	})

	t.Run("non-UTF-8 reference fails closed", func(t *testing.T) {
		root := t.TempDir()
		writeTestSkill(t, root, "docs/bad-utf8", "---\nname: bad-utf8\ndescription: Valid\n---\nBody\n")
		refPath := filepath.Join(root, "docs", "bad-utf8", "references", "binary.md")
		if err := os.MkdirAll(filepath.Dir(refPath), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(refPath, []byte{0xff, 0xfe, 0x00}, 0o600); err != nil {
			t.Fatal(err)
		}
		skills, err := New(root).Scan()
		if err != nil {
			t.Fatal(err)
		}
		if len(skills) != 1 || !strings.Contains(skills[0].ParseError, "UTF-8") || skills[0].Body != "" {
			t.Fatalf("skills = %+v, want UTF-8 error", skills)
		}
	})
}

func TestScanEnforcesReferenceAndBundleEntryCeilings(t *testing.T) {
	t.Run("reference file count ceiling", func(t *testing.T) {
		root := t.TempDir()
		writeTestSkill(t, root, "docs/many-refs", "---\nname: many-refs\ndescription: Valid\n---\nBody\n")
		refDir := filepath.Join(root, "docs", "many-refs", "references")
		if err := os.MkdirAll(refDir, 0o700); err != nil {
			t.Fatal(err)
		}
		for i := 0; i <= maxReferenceFiles; i++ {
			if err := os.WriteFile(filepath.Join(refDir, fmt.Sprintf("r%03d.md", i)), []byte("ok"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		skills, err := New(root).Scan()
		if err != nil {
			t.Fatal(err)
		}
		if len(skills) != 1 || !strings.Contains(skills[0].ParseError, "reference files") {
			t.Fatalf("skills = %+v, want reference count error", skills)
		}
	})

	t.Run("single reference file size ceiling", func(t *testing.T) {
		root := t.TempDir()
		writeTestSkill(t, root, "docs/big-ref", "---\nname: big-ref\ndescription: Valid\n---\nBody\n")
		refDir := filepath.Join(root, "docs", "big-ref", "references")
		if err := os.MkdirAll(refDir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(refDir, "big.md"), []byte(strings.Repeat("a", maxReferenceFileBytes+1)), 0o600); err != nil {
			t.Fatal(err)
		}
		skills, err := New(root).Scan()
		if err != nil {
			t.Fatal(err)
		}
		if len(skills) != 1 || !strings.Contains(skills[0].ParseError, "exceeds") {
			t.Fatalf("skills = %+v, want reference per-file size error", skills)
		}
	})

	t.Run("total references size ceiling", func(t *testing.T) {
		root := t.TempDir()
		writeTestSkill(t, root, "docs/huge-refs", "---\nname: huge-refs\ndescription: Valid\n---\nBody\n")
		refDir := filepath.Join(root, "docs", "huge-refs", "references")
		if err := os.MkdirAll(refDir, 0o700); err != nil {
			t.Fatal(err)
		}
		chunk := []byte(strings.Repeat("r", maxReferenceFileBytes))
		for i := 0; i < 5; i++ {
			if err := os.WriteFile(filepath.Join(refDir, fmt.Sprintf("c%d.md", i)), chunk, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		skills, err := New(root).Scan()
		if err != nil {
			t.Fatal(err)
		}
		if len(skills) != 1 || !strings.Contains(skills[0].ParseError, "skill references exceed") {
			t.Fatalf("skills = %+v, want total references size error", skills)
		}
	})

	t.Run("total bundle entries ceiling with empty subdirectories", func(t *testing.T) {
		root := t.TempDir()
		writeTestSkill(t, root, "docs/many-dirs", "---\nname: many-dirs\ndescription: Valid\n---\nBody\n")
		assetsDir := filepath.Join(root, "docs", "many-dirs", "assets")
		for i := 0; i <= maxBundleEntries; i++ {
			if err := os.MkdirAll(filepath.Join(assetsDir, fmt.Sprintf("d%03d", i)), 0o700); err != nil {
				t.Fatal(err)
			}
		}
		skills, err := New(root).Scan()
		if err != nil {
			t.Fatal(err)
		}
		if len(skills) != 1 || !strings.Contains(skills[0].ParseError, "entries") {
			t.Fatalf("skills = %+v, want bundle entries ceiling error", skills)
		}
	})
}

func TestScanReportsExecutableBitOnSkillAndReferenceWithTruthfulReason(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix executable bits are not enforced on Windows")
	}
	root := t.TempDir()
	writeTestSkill(t, root, "docs/exec-text", "---\nname: exec-text\ndescription: Executable bits on text files\n---\nBody.\n")
	bundle := filepath.Join(root, "docs", "exec-text")
	if err := os.Chmod(filepath.Join(bundle, "SKILL.md"), 0o700); err != nil {
		t.Fatal(err)
	}
	refPath := filepath.Join(bundle, "references", "guide.md")
	if err := os.MkdirAll(filepath.Dir(refPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(refPath, []byte("Readable reference."), 0o755); err != nil {
		t.Fatal(err)
	}

	skills, err := New(root).Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 1 || skills[0].ParseError != "" {
		t.Fatalf("skills = %+v, want valid skill", skills)
	}
	if skills[0].References["references/guide.md"] != "Readable reference." {
		t.Fatalf("references = %+v, want guide.md readable", skills[0].References)
	}
	if len(skills[0].UnsupportedContent) != 2 {
		t.Fatalf("unsupported = %+v, want SKILL.md and references/guide.md", skills[0].UnsupportedContent)
	}
	for _, item := range skills[0].UnsupportedContent {
		if !strings.Contains(item.Reason, "never executed") || !strings.Contains(item.Reason, "readable") {
			t.Fatalf("reason for %q should truthfully note text is still readable: %q", item.Path, item.Reason)
		}
	}
}

func writeTestSkill(t *testing.T, root, id, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(id), "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
