package memoryfiles

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"golang.org/x/sys/unix"
)

// ExportFile is one memory vault file yielded during a confined streaming
// export pass. Content holds the file's full raw UTF-8 Markdown bytes so
// user-owned notes round-trip without prompt-budget truncation.
type ExportFile struct {
	Area        string
	RelPath     string
	NoteID      string
	Title       string
	Kind        NoteKind
	Sensitivity NoteSensitivity
	Content     string
	ContentHash string
	SizeBytes   int64
	ModTimeUnix int64
}

// SkippedExportFile records a vault file skipped during export (for example,
// a single note exceeding the read limit) so one oversized file does not abort
// the entire session and memory export.
type SkippedExportFile struct {
	RelPath string
	Reason  string
}

// WalkExportFiles streams user-owned memory vault files one at a time through
// descriptor-relative openat/O_NOFOLLOW confinement. It always visits pinned
// documents (persona.md, profile.md if present) followed by beliefs/**/*.md,
// and visits inbox/**/*.md only when includeInbox is true.
//
// Symlinks, hidden/dot files (including .env, .obsidian, and staging files),
// and non-Markdown files are never followed or yielded. Oversized files
// exceeding the per-file read limit are reported via onSkip (when non-nil) and
// skipped rather than aborting the export.
func (v *Vault) WalkExportFiles(ctx context.Context, includeInbox bool, visit func(ExportFile) error, onSkip func(SkippedExportFile)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if visit == nil {
		return errors.New("export visitor is required")
	}

	// 1. Pinned documents at vault root.
	for _, pinned := range []string{PersonaFileName, ProfileFileName} {
		if err := ctx.Err(); err != nil {
			return err
		}
		content, stat, err := v.readConfinedFile(ctx, pinned, MaxPinnedSourceBytes)
		if err != nil {
			if errors.Is(err, unix.ENOENT) || errors.Is(err, os.ErrNotExist) {
				continue
			}
			if errors.Is(err, ErrTooLarge) {
				if onSkip != nil {
					onSkip(SkippedExportFile{RelPath: pinned, Reason: err.Error()})
				}
				continue
			}
			return fmt.Errorf("read pinned document %s: %w", pinned, err)
		}
		sensitivity := SensitivityRemoteOK
		var title string
		if parsed, parseErr := ParseNote(pinned, content); parseErr == nil {
			sensitivity = parsed.Sensitivity
			title = parsed.Title
		}
		if err := visit(ExportFile{
			Area:        "pinned",
			RelPath:     pinned,
			Title:       title,
			Sensitivity: sensitivity,
			Content:     content,
			ContentHash: ContentHash(content),
			SizeBytes:   stat.Size,
			ModTimeUnix: stat.Mtim.Sec,
		}); err != nil {
			return err
		}
	}

	// 2. Beliefs (and optionally inbox) walked strictly under O_NOFOLLOW.
	areas := []string{BeliefsDirName}
	if includeInbox {
		areas = append(areas, InboxDirName)
	}
	for _, area := range areas {
		if err := v.walkExportArea(ctx, area, visit, onSkip); err != nil {
			return err
		}
	}
	return nil
}

func (v *Vault) walkExportArea(ctx context.Context, area string, visit func(ExportFile) error, onSkip func(SkippedExportFile)) error {
	queue := []string{area}
	for len(queue) > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		relDir := queue[0]
		queue = queue[1:]

		components := strings.Split(relDir, "/")
		directory, err := v.openDirectory(ctx, components, false)
		if err != nil {
			if relDir == area && (errors.Is(err, unix.ENOENT) || errors.Is(err, os.ErrNotExist)) {
				return nil
			}
			return fmt.Errorf("open vault directory %s: %w", relDir, err)
		}

		var subdirs []string
		err = v.streamDirectoryNotes(ctx, directory, area, relDir, &subdirs, visit, onSkip)
		_ = directory.Close()
		if err != nil {
			return err
		}
		sort.Strings(subdirs)
		queue = append(queue, subdirs...)
	}
	return nil
}

func (v *Vault) streamDirectoryNotes(
	ctx context.Context,
	directory *os.File,
	area string,
	relDir string,
	subdirs *[]string,
	visit func(ExportFile) error,
	onSkip func(SkippedExportFile),
) error {
	for {
		names, readErr := v.listDirectoryBatch(directory)
		if len(names) > 0 {
			sort.Strings(names)
			for _, name := range names {
				if err := ctx.Err(); err != nil {
					return err
				}
				if strings.HasPrefix(name, ".") {
					continue
				}
				relPath := relDir + "/" + name
				var stat unix.Stat_t
				if err := unix.Fstatat(int(directory.Fd()), name, &stat, unix.AT_SYMLINK_NOFOLLOW); err != nil {
					if errors.Is(err, unix.ENOENT) {
						continue
					}
					return fmt.Errorf("inspect vault entry %s: %w", relPath, err)
				}
				mode := stat.Mode & unix.S_IFMT
				if mode == unix.S_IFLNK {
					// Never follow or export symlinks planted inside the vault.
					continue
				}
				if mode == unix.S_IFDIR {
					if descentRefusal(relPath) != "" {
						continue
					}
					*subdirs = append(*subdirs, relPath)
					continue
				}
				if mode != unix.S_IFREG || !strings.HasSuffix(name, noteFileExtension) {
					continue
				}
				content, fileStat, err := v.readConfinedFile(ctx, relPath, MaxNoteBytes)
				if err != nil {
					if errors.Is(err, unix.ENOENT) || errors.Is(err, os.ErrNotExist) {
						continue
					}
					if errors.Is(err, ErrTooLarge) {
						if onSkip != nil {
							onSkip(SkippedExportFile{RelPath: relPath, Reason: err.Error()})
						}
						continue
					}
					return fmt.Errorf("read vault note %s: %w", relPath, err)
				}
				record := ExportFile{
					Area:        area,
					RelPath:     relPath,
					Content:     content,
					ContentHash: ContentHash(content),
					SizeBytes:   fileStat.Size,
					ModTimeUnix: fileStat.Mtim.Sec,
				}
				if parsed, parseErr := ParseNote(relPath, content); parseErr == nil {
					record.NoteID = parsed.ID
					record.Title = parsed.Title
					record.Kind = parsed.Kind
					if area == BeliefsDirName {
						record.Sensitivity = parsed.Sensitivity.EffectiveForBelief()
					} else {
						record.Sensitivity = parsed.Sensitivity
					}
				}
				if err := visit(record); err != nil {
					return err
				}
			}
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				return nil
			}
			return fmt.Errorf("list vault directory %s: %w", relDir, readErr)
		}
		if len(names) == 0 {
			return nil
		}
	}
}
