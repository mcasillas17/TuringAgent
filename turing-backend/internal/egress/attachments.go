package egress

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
)

// DirectLocalHTTPClient clones base and clears Transport.Proxy so
// HTTP_PROXY/HTTPS_PROXY (which Go honors for host.docker.internal) can never
// route strictly local traffic (embeddings, voice STT/TTS) off-machine.
func DirectLocalHTTPClient(base *http.Client) *http.Client {
	var cloned http.Client
	if base != nil {
		cloned = *base
	}
	if cloned.Transport == nil {
		if def, ok := http.DefaultTransport.(*http.Transport); ok {
			t := def.Clone()
			t.Proxy = nil
			cloned.Transport = t
		}
	} else if t, ok := cloned.Transport.(*http.Transport); ok {
		ct := t.Clone()
		ct.Proxy = nil
		cloned.Transport = ct
	}
	return &cloned
}

const (
	AttachmentKindImage = "image"
	AttachmentKindAudio = "audio"
	AttachmentKindFile  = "file"

	AttachmentRetentionSession   = "session"
	AttachmentRetentionEphemeral = "ephemeral"
)

// AttachmentBinding is the canonical, content-free tuple that binds a run's
// frozen attachment snapshot into an egress decision and runtime verification.
type AttachmentBinding struct {
	AttachmentID     string `json:"attachment_id"`
	Kind             string `json:"kind"`
	MIMEType         string `json:"mime_type"`
	SHA256           string `json:"sha256"`
	SizeBytes        int64  `json:"size_bytes"`
	TranscriptSHA256 string `json:"transcript_sha256,omitempty"`
}

// HashAttachmentTranscript returns the lowercase SHA-256 hex digest of a
// trimmed audio transcript, or "" when the transcript is empty.
func HashAttachmentTranscript(transcript string) string {
	trimmed := strings.TrimSpace(transcript)
	if trimmed == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(trimmed))
	return hex.EncodeToString(sum[:])
}

// AttachmentSnapshotFingerprint returns the deterministic SHA-256 digest of
// items sorted by (attachment_id, sha256), or "" when items is empty.
func AttachmentSnapshotFingerprint(items []AttachmentBinding) (string, error) {
	if len(items) == 0 {
		return "", nil
	}
	canonical := append([]AttachmentBinding(nil), items...)
	slices.SortFunc(canonical, func(left, right AttachmentBinding) int {
		if cmp := strings.Compare(left.AttachmentID, right.AttachmentID); cmp != 0 {
			return cmp
		}
		return strings.Compare(left.SHA256, right.SHA256)
	})
	encoded, err := json.Marshal(canonical)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:]), nil
}

// CountAttachmentKinds returns (images, audio, files) across items.
func CountAttachmentKinds(items []AttachmentBinding) (images, audio, files int) {
	for _, item := range items {
		switch item.Kind {
		case AttachmentKindImage:
			images++
		case AttachmentKindAudio:
			audio++
		case AttachmentKindFile:
			files++
		}
	}
	return images, audio, files
}
