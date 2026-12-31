package curatedcatalog

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/skillfiles"
)

func TestBundledCatalogLoadsAndVerifiesEveryPinnedDigest(t *testing.T) {
	cat, err := NewLoader("").Load()
	if err != nil {
		t.Fatalf("Load bundled catalog: %v", err)
	}
	if cat.CatalogVersion == "" || len(cat.ManifestSHA256) != 64 {
		t.Fatalf("unexpected catalog metadata: version=%q sha=%q", cat.CatalogVersion, cat.ManifestSHA256)
	}
	if cat.RefreshPolicy != RefreshPolicyManualLocalOnly {
		t.Fatalf("refresh policy = %q, want %q", cat.RefreshPolicy, RefreshPolicyManualLocalOnly)
	}
	if len(cat.Warnings) != 0 {
		t.Fatalf("unexpected bundled warnings: %v", cat.Warnings)
	}
	if len(cat.MCPServers) < 4 {
		t.Fatalf("expected at least 4 bundled MCP entries, got %d", len(cat.MCPServers))
	}
	if len(cat.Skills) < 4 {
		t.Fatalf("expected at least 4 bundled skill entries, got %d", len(cat.Skills))
	}
	for _, entry := range cat.MCPServers {
		if entry.SourceOrigin != OriginBundled {
			t.Fatalf("MCP %q origin = %q", entry.EntryID, entry.SourceOrigin)
		}
		if entry.TrustNote == "" {
			t.Fatalf("MCP %q missing trust note", entry.EntryID)
		}
		got, err := cat.LookupMCP(entry.EntryID, entry.SHA256)
		if err != nil || got.EntryID != entry.EntryID {
			t.Fatalf("LookupMCP(%q) = %+v, %v", entry.EntryID, got, err)
		}
		if _, err := cat.LookupMCP(entry.EntryID, strings.Repeat("f", 64)); !errors.Is(err, ErrDigestMismatch) {
			t.Fatalf("LookupMCP mismatched sha = %v, want ErrDigestMismatch", err)
		}
	}
	for _, entry := range cat.Skills {
		if entry.SourceOrigin != OriginBundled {
			t.Fatalf("Skill %q origin = %q", entry.EntryID, entry.SourceOrigin)
		}
		if entry.TrustNote == "" {
			t.Fatalf("Skill %q missing trust note", entry.EntryID)
		}
		got, err := cat.LookupSkill(entry.EntryID, entry.BundleSHA256)
		if err != nil || got.EntryID != entry.EntryID {
			t.Fatalf("LookupSkill(%q) = %+v, %v", entry.EntryID, got, err)
		}
		if _, err := cat.LookupSkill(entry.EntryID, strings.Repeat("f", 64)); !errors.Is(err, ErrDigestMismatch) {
			t.Fatalf("LookupSkill mismatched sha = %v, want ErrDigestMismatch", err)
		}
	}
	if _, err := cat.LookupMCP("mcp:official/does-not-exist", strings.Repeat("a", 64)); !errors.Is(err, ErrEntryNotFound) {
		t.Fatalf("missing MCP lookup = %v, want ErrEntryNotFound", err)
	}
	if _, err := cat.LookupSkill("skill:official/missing/skill", strings.Repeat("a", 64)); !errors.Is(err, ErrEntryNotFound) {
		t.Fatalf("missing skill lookup = %v, want ErrEntryNotFound", err)
	}
}

func TestCatalogFilteringByQueryNamespaceAndCategory(t *testing.T) {
	cat, err := NewLoader("").Load()
	if err != nil {
		t.Fatal(err)
	}
	official := cat.FilterMCP("", "official")
	if len(official) == 0 {
		t.Fatal("expected official MCP entries")
	}
	for _, e := range official {
		if e.Namespace != "official" {
			t.Fatalf("FilterMCP returned non-official entry %+v", e)
		}
	}
	github := cat.FilterMCP("github", "")
	if len(github) != 1 || github[0].Name != "github-remote" {
		t.Fatalf("FilterMCP(github) = %+v", github)
	}
	eng := cat.FilterSkills("", "engineering")
	if len(eng) < 2 {
		t.Fatalf("FilterSkills(engineering) = %+v", eng)
	}
	brief := cat.FilterSkills("decision brief", "")
	if len(brief) != 1 || brief[0].SkillID != "writing/concise-brief" {
		t.Fatalf("FilterSkills(decision brief) = %+v", brief)
	}
}

func TestLocalOverlayManifestVerifiesDigestsRefusesTamperingDuplicatesAndSymlinks(t *testing.T) {
	dir := t.TempDir()

	validMCP := MCPEntry{
		EntryID:      "mcp:community-reviewed/custom-docs",
		Namespace:    "community-reviewed",
		Name:         "custom-docs",
		DisplayName:  "Custom Docs",
		Description:  "Verified local catalog entry",
		Category:     "docs",
		Version:      "1.2.3",
		SourceURL:    "https://example.com/custom-docs",
		HomepageURL:  "https://example.com/custom-docs",
		License:      "MIT",
		Tier:         "remote_url",
		EndpointURL:  "https://docs.example.com/mcp",
		AuthHint:     "Optional bearer token.",
		TrustNote:    "Registry listing is not trust. Registers disabled with approval-required tool policies.",
		Capabilities: []string{"search"},
	}
	mcpDigest, err := ComputeMCPEntryDigest(validMCP)
	if err != nil {
		t.Fatal(err)
	}

	skillMD := "---\nname: Release Notes\ndescription: Draft concise release notes\nlicense: MIT\nrequires: []\n---\nSummarize user-visible changes.\n"
	skillDigest, err := skillfiles.ComputeBundleHash([]skillfiles.BundleFile{
		{Path: "SKILL.md", Content: []byte(skillMD)},
	})
	if err != nil {
		t.Fatal(err)
	}

	scriptFiles := []skillfiles.BundleFile{
		{Path: "SKILL.md", Content: []byte(skillMD)},
		{Path: "scripts/run.sh", Content: []byte("#!/bin/sh\necho hi\n")},
	}
	scriptDigest, err := skillfiles.ComputeBundleHash(scriptFiles)
	if err != nil {
		t.Fatal(err)
	}

	overlay := rawCatalogFile{
		CatalogVersion: "local-1",
		RefreshPolicy:  RefreshPolicyManualLocalOnly,
		MCPServers: []rawMCPEntry{
			{
				EntryID:      validMCP.EntryID,
				Namespace:    validMCP.Namespace,
				Name:         validMCP.Name,
				DisplayName:  validMCP.DisplayName,
				Description:  validMCP.Description,
				Category:     validMCP.Category,
				Version:      validMCP.Version,
				SHA256:       mcpDigest,
				SourceURL:    validMCP.SourceURL,
				HomepageURL:  validMCP.HomepageURL,
				License:      validMCP.License,
				Tier:         validMCP.Tier,
				EndpointURL:  validMCP.EndpointURL,
				AuthHint:     validMCP.AuthHint,
				TrustNote:    validMCP.TrustNote,
				Capabilities: validMCP.Capabilities,
			},
			{
				// Local overlay claiming reserved "official" namespace must be refused.
				EntryID:     "mcp:official/local-pretender",
				Namespace:   "official",
				Name:        "local-pretender",
				Version:     "1.0.0",
				SHA256:      mcpDigest,
				SourceURL:   "https://example.com/pretender",
				Tier:        "remote_url",
				EndpointURL: "https://pretender.example.com/mcp",
			},
			{
				// Non-HTTPS remote endpoint or embedded credentials must be refused.
				EntryID:     "mcp:community-reviewed/bad-url",
				Namespace:   "community-reviewed",
				Name:        "bad-url",
				Version:     "1.0.0",
				SHA256:      mcpDigest,
				SourceURL:   "https://example.com/bad",
				Tier:        "remote_url",
				EndpointURL: "https://user:pass@bad.example.com/mcp",
			},
			{
				// Non-semver version must be refused.
				EntryID:     "mcp:community-reviewed/bad-ver",
				Namespace:   "community-reviewed",
				Name:        "bad-ver",
				Version:     "latest",
				SHA256:      mcpDigest,
				SourceURL:   "https://example.com/ver",
				Tier:        "remote_url",
				EndpointURL: "https://ver.example.com/mcp",
			},
			{
				// Tampered digest must be refused.
				EntryID:     "mcp:community-reviewed/tampered",
				Namespace:   "community-reviewed",
				Name:        "tampered",
				Version:     "1.0.0",
				SHA256:      strings.Repeat("a", 64),
				SourceURL:   "https://example.com/tampered",
				Tier:        "remote_url",
				EndpointURL: "https://tampered.example.com/mcp",
			},
			{
				// Disallowed namespace must be refused.
				EntryID:     "mcp:rogue/evil",
				Namespace:   "rogue",
				Name:        "evil",
				Version:     "1.0.0",
				SHA256:      strings.Repeat("b", 64),
				SourceURL:   "https://example.com/evil",
				Tier:        "remote_url",
				EndpointURL: "https://evil.example.com/mcp",
			},
			{
				// Shadowing bundled entry must be refused.
				EntryID:     "mcp:official/github-remote",
				Namespace:   "official",
				Name:        "github-remote",
				Version:     "9.9.9",
				SHA256:      mcpDigest,
				SourceURL:   "https://example.com/shadow",
				Tier:        "remote_url",
				EndpointURL: "https://shadow.example.com/mcp",
			},
		},
		Skills: []rawSkillEntry{
			{
				EntryID:      "skill:community-reviewed/writing/release-notes",
				Namespace:    "community-reviewed",
				SkillID:      "writing/release-notes",
				Version:      "1.0.0",
				BundleSHA256: skillDigest,
				SourceURL:    "https://example.com/release-notes",
				Files: []rawSkillBundleFile{
					{Path: "SKILL.md", Content: skillMD},
				},
			},
			{
				// Skill with mismatched bundle_sha256 must be refused.
				EntryID:      "skill:community-reviewed/writing/tampered-skill",
				Namespace:    "community-reviewed",
				SkillID:      "writing/tampered-skill",
				Version:      "1.0.0",
				BundleSHA256: strings.Repeat("d", 64),
				SourceURL:    "https://example.com/tampered-skill",
				Files: []rawSkillBundleFile{
					{Path: "SKILL.md", Content: skillMD},
				},
			},
			{
				// Script inside curated bundle must be refused.
				EntryID:      "skill:community-reviewed/writing/has-script",
				Namespace:    "community-reviewed",
				SkillID:      "writing/has-script",
				Version:      "1.0.0",
				BundleSHA256: scriptDigest,
				SourceURL:    "https://example.com/has-script",
				Files: []rawSkillBundleFile{
					{Path: "SKILL.md", Content: skillMD},
					{Path: "scripts/run.sh", Content: "#!/bin/sh\necho hi\n"},
				},
			},
		},
	}
	encoded, err := json.Marshal(overlay)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, DefaultLocalManifestName), encoded, 0o600); err != nil {
		t.Fatal(err)
	}

	cat, err := NewLoader(dir).Load()
	if err != nil {
		t.Fatalf("Load with local overlay: %v", err)
	}
	gotMCP, err := cat.LookupMCP(validMCP.EntryID, mcpDigest)
	if err != nil || gotMCP.SourceOrigin != OriginLocalManifest {
		t.Fatalf("expected valid local MCP entry, got %+v, %v", gotMCP, err)
	}
	gotSkill, err := cat.LookupSkill("skill:community-reviewed/writing/release-notes", skillDigest)
	if err != nil || gotSkill.SourceOrigin != OriginLocalManifest {
		t.Fatalf("expected valid local skill entry, got %+v, %v", gotSkill, err)
	}
	for _, rejectedID := range []string{"mcp:community-reviewed/tampered", "mcp:rogue/evil"} {
		if _, err := cat.LookupMCP(rejectedID, strings.Repeat("a", 64)); !errors.Is(err, ErrEntryNotFound) {
			t.Fatalf("rejected MCP %q should not be present: %v", rejectedID, err)
		}
	}
	if _, err := cat.LookupSkill("skill:community-reviewed/writing/has-script", scriptDigest); !errors.Is(err, ErrEntryNotFound) {
		t.Fatalf("script skill should not be present: %v", err)
	}
	if len(cat.Warnings) != 8 {
		t.Fatalf("warnings = %v (count=%d), want 8 refusals", cat.Warnings, len(cat.Warnings))
	}

	// Symlink local manifest must fail closed with warning while keeping bundled catalog working.
	symDir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.json")
	if err := os.WriteFile(outside, encoded, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(symDir, DefaultLocalManifestName)); err != nil {
		t.Fatal(err)
	}
	symCat, err := NewLoader(symDir).Load()
	if err != nil {
		t.Fatalf("Load with symlink manifest: %v", err)
	}
	if len(symCat.Warnings) == 0 {
		t.Fatal("expected symlink refusal warning")
	}
	if _, err := symCat.LookupMCP(validMCP.EntryID, mcpDigest); !errors.Is(err, ErrEntryNotFound) {
		t.Fatalf("symlink entry must not load: %v", err)
	}

	// Unknown JSON field must fail closed with warning.
	badDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(badDir, DefaultLocalManifestName), []byte(`{"catalog_version":"1","unexpected":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	badCat, err := NewLoader(badDir).Load()
	if err != nil {
		t.Fatalf("Load with invalid JSON: %v", err)
	}
	if len(badCat.Warnings) == 0 {
		t.Fatal("expected invalid JSON warning")
	}
}
