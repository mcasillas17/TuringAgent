package rootedfile

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/unix"
)

const (
	maxDiffLines = 2000
	maxDiffBytes = 64 * 1024
	diffContext  = 3
)

// ContentHash returns the lowercase hex SHA-256 digest of raw bytes.
func ContentHash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// DirWritable reports whether root is an existing real directory (not a
// symlink) that the current process has write permission on (rejecting
// read-only mounts such as Compose's /team:ro as well as mode-0500 dirs).
func DirWritable(root string) bool {
	info, err := os.Lstat(root)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return false
	}
	return unix.Access(root, unix.W_OK) == nil
}

// IsReadOnlyError reports whether err indicates a read-only filesystem or
// denied write permission on a confined root.
func IsReadOnlyError(err error) bool {
	return errors.Is(err, unix.EROFS) || errors.Is(err, unix.EACCES) || errors.Is(err, unix.EPERM) || errors.Is(err, os.ErrPermission)
}

// UnifiedDiff computes a bounded unified diff between oldText and newText with
// 3 lines of context. Returns "" when normalized inputs are identical.
func UnifiedDiff(oldLabel, newLabel, oldText, newText string) string {
	oldNorm := strings.ReplaceAll(oldText, "\r\n", "\n")
	newNorm := strings.ReplaceAll(newText, "\r\n", "\n")
	if oldNorm == newNorm {
		return ""
	}
	oldLines := splitDiffLines(oldNorm)
	newLines := splitDiffLines(newNorm)

	var ops []diffOp
	if len(oldLines) <= maxDiffLines && len(newLines) <= maxDiffLines && len(oldLines)*len(newLines) <= 2_000_000 {
		ops = computeLCSOps(oldLines, newLines)
	} else {
		ops = fallbackWholeDiffOps(oldLines, newLines)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "--- %s\n+++ %s\n", oldLabel, newLabel)

	hunks := buildDiffHunks(ops, diffContext)
	for _, h := range hunks {
		fmt.Fprintf(&b, "@@ -%d,%d +%d,%d @@\n", h.oldStart, h.oldCount, h.newStart, h.newCount)
		for _, op := range h.ops {
			line := fmt.Sprintf("%c%s\n", op.kind, op.text)
			if b.Len()+len(line) > maxDiffBytes-64 {
				b.WriteString("... (diff truncated)\n")
				return b.String()
			}
			b.WriteString(line)
		}
	}
	return b.String()
}

type diffOp struct {
	kind byte // ' ', '-', '+'
	text string
}

type diffHunk struct {
	oldStart int
	oldCount int
	newStart int
	newCount int
	ops      []diffOp
}

func splitDiffLines(text string) []string {
	if text == "" {
		return nil
	}
	trimmed := strings.TrimSuffix(text, "\n")
	return strings.Split(trimmed, "\n")
}

func computeLCSOps(a, b []string) []diffOp {
	m, n := len(a), len(b)
	// Strip common prefix and suffix to keep the DP table tiny on typical edits.
	prefix := 0
	for prefix < m && prefix < n && a[prefix] == b[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < m-prefix && suffix < n-prefix && a[m-1-suffix] == b[n-1-suffix] {
		suffix++
	}

	midA := a[prefix : m-suffix]
	midB := b[prefix : n-suffix]
	ma, mb := len(midA), len(midB)

	ops := make([]diffOp, 0, m+n)
	for i := 0; i < prefix; i++ {
		ops = append(ops, diffOp{kind: ' ', text: a[i]})
	}

	if ma*mb > 2_000_000 {
		for _, line := range midA {
			ops = append(ops, diffOp{kind: '-', text: line})
		}
		for _, line := range midB {
			ops = append(ops, diffOp{kind: '+', text: line})
		}
	} else {
		dp := make([][]int, ma+1)
		for i := range dp {
			dp[i] = make([]int, mb+1)
		}
		for i := ma - 1; i >= 0; i-- {
			for j := mb - 1; j >= 0; j-- {
				if midA[i] == midB[j] {
					dp[i][j] = dp[i+1][j+1] + 1
				} else if dp[i+1][j] >= dp[i][j+1] {
					dp[i][j] = dp[i+1][j]
				} else {
					dp[i][j] = dp[i][j+1]
				}
			}
		}
		i, j := 0, 0
		for i < ma && j < mb {
			switch {
			case midA[i] == midB[j]:
				ops = append(ops, diffOp{kind: ' ', text: midA[i]})
				i++
				j++
			case dp[i+1][j] >= dp[i][j+1]:
				ops = append(ops, diffOp{kind: '-', text: midA[i]})
				i++
			default:
				ops = append(ops, diffOp{kind: '+', text: midB[j]})
				j++
			}
		}
		for ; i < ma; i++ {
			ops = append(ops, diffOp{kind: '-', text: midA[i]})
		}
		for ; j < mb; j++ {
			ops = append(ops, diffOp{kind: '+', text: midB[j]})
		}
	}

	for i := m - suffix; i < m; i++ {
		ops = append(ops, diffOp{kind: ' ', text: a[i]})
	}
	return ops
}

func fallbackWholeDiffOps(a, b []string) []diffOp {
	ops := make([]diffOp, 0, len(a)+len(b))
	for _, line := range a {
		ops = append(ops, diffOp{kind: '-', text: line})
	}
	for _, line := range b {
		ops = append(ops, diffOp{kind: '+', text: line})
	}
	return ops
}

func buildDiffHunks(ops []diffOp, context int) []diffHunk {
	// Track 1-based line numbers before each op.
	oldLine := make([]int, len(ops)+1)
	newLine := make([]int, len(ops)+1)
	o, n := 1, 1
	for i, op := range ops {
		oldLine[i] = o
		newLine[i] = n
		switch op.kind {
		case ' ':
			o++
			n++
		case '-':
			o++
		case '+':
			n++
		}
	}
	oldLine[len(ops)] = o
	newLine[len(ops)] = n

	var hunks []diffHunk
	i := 0
	for i < len(ops) {
		if ops[i].kind == ' ' {
			i++
			continue
		}
		start := max(0, i-context)
		end := i
		for end < len(ops) {
			if ops[end].kind != ' ' {
				end++
				continue
			}
			// Extend through gaps up to 2*context unchanged lines if another change follows.
			nextChange := end
			for nextChange < len(ops) && ops[nextChange].kind == ' ' && nextChange-end <= 2*context {
				nextChange++
			}
			if nextChange < len(ops) && ops[nextChange].kind != ' ' {
				end = nextChange
				continue
			}
			end = min(len(ops), end+context)
			break
		}
		hOps := ops[start:end]
		oldCount, newCount := 0, 0
		for _, op := range hOps {
			switch op.kind {
			case ' ':
				oldCount++
				newCount++
			case '-':
				oldCount++
			case '+':
				newCount++
			}
		}
		hOldStart := oldLine[start]
		if oldCount == 0 {
			hOldStart = max(0, hOldStart-1)
		}
		hNewStart := newLine[start]
		if newCount == 0 {
			hNewStart = max(0, hNewStart-1)
		}
		hunks = append(hunks, diffHunk{
			oldStart: hOldStart,
			oldCount: oldCount,
			newStart: hNewStart,
			newCount: newCount,
			ops:      hOps,
		})
		i = end
	}
	return hunks
}
