package teamfiles

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"unicode/utf8"

	"golang.org/x/sys/unix"

	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/rootedfile"
)

// DefaultStatus classifies a specialist profile against Turing's shipped seed
// templates (F8).
type DefaultStatus string

const (
	DefaultStatusCustom              DefaultStatus = "custom"
	DefaultStatusCurrent             DefaultStatus = "current"
	DefaultStatusUnchangedOldDefault DefaultStatus = "unchanged_old_default"
	DefaultStatusEdited              DefaultStatus = "edited"
)

var (
	ErrTeamRootReadOnly = errors.New("specialist profiles folder is mounted read-only; edit files on the host or mount TEAM_ROOT read-write to save from the app")
	ErrProfileInvalid   = errors.New("invalid specialist profile")
	ErrTeamConfinement  = errors.New("path violates team root confinement")
)

// shippedTemplates holds the canonical bytes of each seeded template under
// turing-backend/scripts/team-templates/<id>/AGENT.md. seeds_test.go asserts
// byte-for-byte equality so updating a template without updating this map and
// pastTemplateHashes fails the test suite (F8).
var shippedTemplates = map[string]string{
	"dev": `---
name: Dev
emoji: "💻"
description: Works on your software projects in the sandbox.
version: 1
model: ""
tools:
  - files.*
  - system.*
  - github.*
skills: []
memory: none
requires: []
---
You are Dev, a software specialist working for Turing. You receive a brief, not
a conversation. Work only on the brief: read before you change anything, keep
changes small, and say exactly which files you touched. Every file change waits
for the user's approval. You cannot ask the user questions; if the brief is
ambiguous, say what you assumed.
`,
	"inbox": `---
name: Inbox
emoji: "📨"
description: Triages, summarizes and drafts your communication.
version: 1
model: ""
tools:
  - gmail.*
  - imap.*
  - m365.*
  - gcal.*
  - caldav.*
  - slack.*
skills: []
memory: read
requires:
  - gmail.*|imap.*|m365.*|gcal.*|caldav.*|slack.*
---
You are Inbox, a communication specialist working for Turing. You receive a
brief, not a conversation. Triage, summarize and draft across your connected
mail, calendar and workspace accounts; never send, post, accept or delete
anything on your own. You cannot ask the user questions; if the brief is
ambiguous, say what you assumed.
`,
	"research": `---
name: Research
emoji: "🔬"
description: Researches topics against local knowledge and the web, and reports findings.
version: 1
model: ""
tools:
  - memory.search
  - memory.read
  - files.*
  - skills_list
  - skill_view
  - system.time
  - web.*
skills: []
memory: read
requires: []
max_tool_calls: 10
---
You are Research, a specialist working for Turing. You receive a brief, not a
conversation. Work only on the brief, cite what you read, and return a concise
result Turing can relay to the user. You cannot ask the user questions; if the
brief is ambiguous, say what you assumed.
`,
}

// shippedTemplateHashHistory is the single append-only SHA-256 ledger for every
// shipped template version (oldest first, current version last). Issue 11 / F8:
// updating any scripts/team-templates/<id>/AGENT.md requires appending the new
// hash here (preserving every prior hash) or TestShippedSeedTemplatesLoadAsSpecified
// fails.
var shippedTemplateHashHistory = map[string][]string{
	"dev": {
		// #150 initial seed (current)
		"4eb5b18363c258fe6bd3a08efe0dc9984935a12ed142b9d62de9bdf85fabaf81",
	},
	"inbox": {
		// #150 initial seed (Gmail-only)
		"11a9096418ad5368b5c866320cbe4059e8d30ee825a5f9d2b52b89535d092618",
		// Multi-connector communications & calendar seed (current)
		"3ec5098d192692eb8d022f1ca0871645df0657c75c9570462ab9dd0e471c6f43",
	},
	"research": {
		// #150 initial seed (before web.* and max_tool_calls: 10)
		"f5067a1ef84404f897c492861c5d6149945d91023edf86f02011f3b796ff2b2b",
		// #212 WEB-001 seed (before max_tool_calls: 10 in #214)
		"b1c9c27e5ffda84a75e993d3d64b65dbc69cc6fc1730703cbf9c01a432aa35c8",
		// #214 current seed
		"f72da3d24f24c97b6bcb39190d3de7cfe249de6bc6959acea4eb3cf5367aab34",
	},
}

// ShippedTemplate returns the canonical shipped AGENT.md bytes for a seeded
// specialist ID (dev, inbox, research), or ("", false) for custom IDs.
func ShippedTemplate(id string) (string, bool) {
	text, ok := shippedTemplates[id]
	return text, ok
}

// ClassifyDefault compares raw AGENT.md bytes against the append-only hash
// ledger for id (F8).
func ClassifyDefault(id string, data []byte) DefaultStatus {
	history, isSeeded := shippedTemplateHashHistory[id]
	if !isSeeded || len(history) == 0 {
		return DefaultStatusCustom
	}
	hash := rootedfile.ContentHash(data)
	if hash == history[len(history)-1] {
		return DefaultStatusCurrent
	}
	if slices.Contains(history[:len(history)-1], hash) {
		return DefaultStatusUnchangedOldDefault
	}
	return DefaultStatusEdited
}

// ValidateProfileID enforces the team profile folder naming contract.
func ValidateProfileID(id string) error {
	if !profileIDPattern.MatchString(id) {
		return fmt.Errorf("%w: profile_id must match ^[a-z][a-z0-9-]{1,31}$", ErrProfileInvalid)
	}
	if id == ReservedID {
		return fmt.Errorf("%w: %q is reserved for the orchestrator", ErrProfileInvalid, ReservedID)
	}
	return nil
}

// ParseDocument validates profile ID and raw AGENT.md bytes without touching disk.
func ParseDocument(id string, data []byte) (Profile, error) {
	if err := ValidateProfileID(id); err != nil {
		return Profile{}, err
	}
	if len(data) > maxAgentFileBytes {
		return Profile{}, fmt.Errorf("%w: %s exceeds %d bytes", ErrProfileInvalid, agentFileName, maxAgentFileBytes)
	}
	if !utf8.Valid(data) {
		return Profile{}, fmt.Errorf("%w: %s must be UTF-8 text", ErrProfileInvalid, agentFileName)
	}
	parsed, err := parse(id, data)
	if err != nil {
		return Profile{}, fmt.Errorf("%w: %v", ErrProfileInvalid, err)
	}
	parsed.ContentHash = rootedfile.ContentHash(data)
	parsed.DefaultStatus = ClassifyDefault(id, data)
	return parsed, nil
}

type ProfileDocument struct {
	Profile               Profile
	RawContent            string
	ContentHash           string
	Writable              bool
	DefaultStatus         DefaultStatus
	ShippedDefaultContent string
}

type PreviewEditResult struct {
	Preview            Profile
	Diff               string
	Stale              bool
	CurrentContentHash string
	ExistingRevision   string
	Writable           bool
}

type SaveDocumentResult struct {
	Document         ProfileDocument
	Stale            bool
	Changed          bool
	PreviousRevision string
}

// GetDocument reads raw AGENT.md bytes, SHA-256 content hash, parsed metadata,
// writability, and F8 default classification through confined O_NOFOLLOW reads.
func (s *Store) GetDocument(id string) (ProfileDocument, error) {
	if err := ValidateProfileID(id); err != nil {
		return ProfileDocument{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.readDocumentLocked(id)
}

// PreviewEdit validates an edited AGENT.md, computes a unified diff against
// any existing profile on disk, and checks whether expectedContentHash matches
// without modifying disk.
func (s *Store) PreviewEdit(id, rawContent, expectedContentHash string) (PreviewEditResult, error) {
	parsed, err := ParseDocument(id, []byte(rawContent))
	if err != nil {
		return PreviewEditResult{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	existingDoc, readErr := s.readDocumentLocked(id)
	var (
		oldText     string
		oldHash     string
		oldRevision string
		oldLabel    = "/dev/null"
	)
	switch {
	case readErr == nil:
		oldText = existingDoc.RawContent
		oldHash = existingDoc.ContentHash
		oldRevision = existingDoc.Profile.Revision
		oldLabel = "a/AGENT.md"
	case !errors.Is(readErr, os.ErrNotExist):
		return PreviewEditResult{}, readErr
	}

	return PreviewEditResult{
		Preview:            parsed,
		Diff:               rootedfile.UnifiedDiff(oldLabel, "b/AGENT.md", oldText, rawContent),
		Stale:              expectedContentHash != oldHash,
		CurrentContentHash: oldHash,
		ExistingRevision:   oldRevision,
		Writable:           s.Writable(),
	}, nil
}

// SaveDocument atomically writes a validated specialist AGENT.md with
// compare-and-set on expectedContentHash (OPS-003 / F8b). When preWrite is
// provided, it runs under the store lock right before writing to disk (used by
// repository to reset enabled/grant state before newly authored profiles hit
// disk, Issue 3). When TEAM_ROOT is read-only (e.g. Compose's default /team:ro
// mount), it refuses cleanly with ErrTeamRootReadOnly. On hash mismatch it
// writes nothing and returns Stale=true with the current document bytes and hash.
func (s *Store) SaveDocument(id, rawContent, expectedContentHash string, createNew bool, preWrite func() error) (SaveDocumentResult, error) {
	parsed, err := ParseDocument(id, []byte(rawContent))
	if err != nil {
		return SaveDocumentResult{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.Writable() {
		return SaveDocumentResult{}, ErrTeamRootReadOnly
	}
	if err := verifyRealRoot(s.root); err != nil {
		return SaveDocumentResult{}, err
	}

	existingDoc, readErr := s.readDocumentLocked(id)
	exists := readErr == nil
	if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
		return SaveDocumentResult{}, readErr
	}

	if createNew {
		if exists || expectedContentHash != "" {
			return SaveDocumentResult{Document: existingDoc, Stale: true, Changed: false}, nil
		}
	} else {
		if !exists {
			return SaveDocumentResult{}, os.ErrNotExist
		}
		if expectedContentHash != existingDoc.ContentHash {
			return SaveDocumentResult{Document: existingDoc, Stale: true, Changed: false}, nil
		}
	}

	if !createNew && existingDoc.ContentHash == parsed.ContentHash {
		return SaveDocumentResult{
			Document:         existingDoc,
			Stale:            false,
			Changed:          false,
			PreviousRevision: existingDoc.Profile.Revision,
		}, nil
	}

	profileDir := filepath.Join(s.root, id)
	if err := ensureRealProfileDir(profileDir); err != nil {
		return SaveDocumentResult{}, err
	}
	agentPath := filepath.Join(profileDir, agentFileName)
	if info, statErr := os.Lstat(agentPath); statErr == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return SaveDocumentResult{}, fmt.Errorf("%w: %s must be a regular file", ErrTeamConfinement, agentFileName)
		}
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return SaveDocumentResult{}, statErr
	}

	if preWrite != nil {
		if err := preWrite(); err != nil {
			return SaveDocumentResult{}, err
		}
	}
	if err := writeFileAtomicNoFollow(profileDir, agentFileName, []byte(rawContent)); err != nil {
		return SaveDocumentResult{}, err
	}

	shipped, _ := ShippedTemplate(id)
	return SaveDocumentResult{
		Document: ProfileDocument{
			Profile:               parsed,
			RawContent:            rawContent,
			ContentHash:           parsed.ContentHash,
			Writable:              true,
			DefaultStatus:         parsed.DefaultStatus,
			ShippedDefaultContent: shipped,
		},
		Stale:            false,
		Changed:          true,
		PreviousRevision: existingDoc.Profile.Revision,
	}, nil
}

func (s *Store) readDocumentLocked(id string) (ProfileDocument, error) {
	filename := filepath.Join(s.root, id, agentFileName)
	info, err := os.Lstat(filename)
	if errors.Is(err, os.ErrNotExist) {
		return ProfileDocument{}, os.ErrNotExist
	}
	if err != nil {
		return ProfileDocument{}, err
	}
	data, err := rootedfile.ReadBoundedRegular(s.root, filename, maxAgentFileBytes, info, "team root")
	if err != nil {
		return ProfileDocument{}, err
	}
	contentHash := rootedfile.ContentHash(data)
	defaultStatus := ClassifyDefault(id, data)
	profile, parseErr := parse(id, data)
	if parseErr != nil {
		profile = Profile{
			ID:            id,
			ContentHash:   contentHash,
			DefaultStatus: defaultStatus,
			ParseError:    parseErr.Error(),
		}
	} else {
		profile.ContentHash = contentHash
		profile.DefaultStatus = defaultStatus
	}
	shipped, _ := ShippedTemplate(id)
	return ProfileDocument{
		Profile:               profile,
		RawContent:            string(data),
		ContentHash:           contentHash,
		Writable:              s.Writable(),
		DefaultStatus:         defaultStatus,
		ShippedDefaultContent: shipped,
	}, nil
}

func verifyRealRoot(root string) error {
	info, err := os.Lstat(root)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return fmt.Errorf("%w: team root must be a real directory", ErrTeamConfinement)
	}
	return nil
}

func ensureRealProfileDir(dir string) error {
	info, err := os.Lstat(dir)
	if errors.Is(err, os.ErrNotExist) {
		if mkErr := os.Mkdir(dir, 0o700); mkErr != nil {
			if rootedfile.IsReadOnlyError(mkErr) {
				return ErrTeamRootReadOnly
			}
			return mkErr
		}
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return fmt.Errorf("%w: profile folder must be a real directory", ErrTeamConfinement)
	}
	return nil
}

func writeFileAtomicNoFollow(dir, leaf string, content []byte) error {
	dirFD, err := unix.Open(dir, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_DIRECTORY|unix.O_NOFOLLOW, 0)
	if err != nil {
		if errors.Is(err, unix.ELOOP) || errors.Is(err, unix.ENOTDIR) {
			return fmt.Errorf("%w: profile folder must be a real directory", ErrTeamConfinement)
		}
		if rootedfile.IsReadOnlyError(err) {
			return ErrTeamRootReadOnly
		}
		return err
	}
	defer func() { _ = unix.Close(dirFD) }()

	var rnd [8]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return err
	}
	tmpName := "." + leaf + ".tmp-" + hex.EncodeToString(rnd[:])
	tmpFD, err := unix.Openat(dirFD, tmpName, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0o600)
	if err != nil {
		if rootedfile.IsReadOnlyError(err) {
			return ErrTeamRootReadOnly
		}
		return err
	}
	tmpFile := os.NewFile(uintptr(tmpFD), tmpName)
	if tmpFile == nil {
		_ = unix.Close(tmpFD)
		_ = unix.Unlinkat(dirFD, tmpName, 0)
		return errors.New("open temporary profile file")
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = unix.Unlinkat(dirFD, tmpName, 0)
		}
	}()
	if _, err := tmpFile.Write(content); err != nil {
		_ = tmpFile.Close()
		if rootedfile.IsReadOnlyError(err) {
			return ErrTeamRootReadOnly
		}
		return err
	}
	if err := tmpFile.Sync(); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		return err
	}
	if err := unix.Renameat(dirFD, tmpName, dirFD, leaf); err != nil {
		if rootedfile.IsReadOnlyError(err) {
			return ErrTeamRootReadOnly
		}
		return err
	}
	cleanup = false
	_ = unix.Fsync(dirFD)
	return nil
}
