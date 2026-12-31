package attachmentstore

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image/gif"
	"image/jpeg"
	"image/png"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

const (
	MaxImageBytes                = 2 * 1024 * 1024
	MaxAudioBytes                = 2 * 1024 * 1024
	MaxPDFBytes                  = 2 * 1024 * 1024
	MaxTextFileBytes             = 512 * 1024
	MaxAnyAttachmentBytes        = 2 * 1024 * 1024
	MaxImageDimension            = 8192
	MaxImagePixels               = 25 * 1000 * 1000
	MaxAttachmentsPerMessage     = 4
	MaxAttachmentBytesPerMessage = 4 * 1024 * 1024
	MaxAttachmentsPerSession     = 32
	MaxAttachmentBytesPerSession = 32 * 1024 * 1024
	MaxDisplayNameRunes          = 120
)

var (
	ErrEmptyAttachment       = errors.New("attachment content is empty")
	ErrAttachmentTooLarge    = errors.New("attachment exceeds size limit")
	ErrUnsupportedMediaType  = errors.New("attachment media type is not supported")
	ErrMIMETypeMismatch      = errors.New("declared MIME type does not match content")
	ErrUnsafeAttachment      = errors.New("attachment failed media safety checks")
	ErrInvalidImageDimension = errors.New("image dimensions exceed safe limits")
)

// ValidatedMedia is the sanitized, verified output of ValidateAndSanitize.
type ValidatedMedia struct {
	Kind             string
	MIMEType         string
	DisplayName      string
	Content          []byte
	SizeBytes        int64
	SHA256           string
	Width            int
	Height           int
	MetadataStripped bool
}

// ValidateAndSanitize inspects raw bytes using magic-byte and format checks,
// strips EXIF/ancillary image metadata when applicable, rejects active content
// and oversized/malformed media, and normalizes the display filename.
func ValidateAndSanitize(displayName, declaredMIME string, raw []byte) (ValidatedMedia, error) {
	if len(raw) == 0 {
		return ValidatedMedia{}, ErrEmptyAttachment
	}
	if len(raw) > MaxAnyAttachmentBytes {
		return ValidatedMedia{}, fmt.Errorf("%w: maximum size is %d bytes", ErrAttachmentTooLarge, MaxAnyAttachmentBytes)
	}
	normalizedDeclared := normalizeMIME(declaredMIME)
	if normalizedDeclared != "" && !isAllowedMIME(normalizedDeclared) {
		return ValidatedMedia{}, fmt.Errorf("%w: %s", ErrUnsupportedMediaType, normalizedDeclared)
	}

	kind, detectedMIME, width, height, sanitized, stripped, err := inspectAndSanitize(raw, displayName, normalizedDeclared)
	if err != nil {
		return ValidatedMedia{}, err
	}
	if normalizedDeclared != "" && normalizedDeclared != detectedMIME {
		return ValidatedMedia{}, fmt.Errorf("%w: declared %s but content is %s", ErrMIMETypeMismatch, normalizedDeclared, detectedMIME)
	}
	if err := checkKindSize(kind, detectedMIME, len(sanitized)); err != nil {
		return ValidatedMedia{}, err
	}
	sum := sha256.Sum256(sanitized)
	return ValidatedMedia{
		Kind:             kind,
		MIMEType:         detectedMIME,
		DisplayName:      SanitizeDisplayName(displayName, detectedMIME),
		Content:          sanitized,
		SizeBytes:        int64(len(sanitized)),
		SHA256:           hex.EncodeToString(sum[:]),
		Width:            width,
		Height:           height,
		MetadataStripped: stripped,
	}, nil
}

func checkKindSize(kind, mimeType string, size int) error {
	var limit int
	switch kind {
	case backendegress.AttachmentKindImage:
		limit = MaxImageBytes
	case backendegress.AttachmentKindAudio:
		limit = MaxAudioBytes
	case backendegress.AttachmentKindFile:
		if mimeType == "application/pdf" {
			limit = MaxPDFBytes
		} else {
			limit = MaxTextFileBytes
		}
	default:
		return ErrUnsupportedMediaType
	}
	if size <= 0 {
		return ErrEmptyAttachment
	}
	if size > limit {
		return fmt.Errorf("%w: %s limit is %d bytes", ErrAttachmentTooLarge, mimeType, limit)
	}
	return nil
}

func inspectAndSanitize(
	raw []byte,
	displayName string,
	normalizedDeclared string,
) (kind, mimeType string, width, height int, out []byte, stripped bool, err error) {
	switch {
	case hasPNGMagic(raw):
		cfg, decodeErr := png.DecodeConfig(bytes.NewReader(raw))
		if decodeErr != nil {
			return "", "", 0, 0, nil, false, fmt.Errorf("%w: invalid PNG header", ErrUnsafeAttachment)
		}
		if err := validateImageDimensions(cfg.Width, cfg.Height); err != nil {
			return "", "", 0, 0, nil, false, err
		}
		cleaned, didStrip, stripErr := stripPNGMetadata(raw)
		if stripErr != nil {
			return "", "", 0, 0, nil, false, fmt.Errorf("%w: malformed PNG chunks", ErrUnsafeAttachment)
		}
		return backendegress.AttachmentKindImage, "image/png", cfg.Width, cfg.Height, cleaned, didStrip, nil

	case hasJPEGMagic(raw):
		cfg, decodeErr := jpeg.DecodeConfig(bytes.NewReader(raw))
		if decodeErr != nil {
			return "", "", 0, 0, nil, false, fmt.Errorf("%w: invalid JPEG header", ErrUnsafeAttachment)
		}
		if err := validateImageDimensions(cfg.Width, cfg.Height); err != nil {
			return "", "", 0, 0, nil, false, err
		}
		cleaned, didStrip, stripErr := stripJPEGMetadata(raw)
		if stripErr != nil {
			return "", "", 0, 0, nil, false, fmt.Errorf("%w: malformed JPEG segments", ErrUnsafeAttachment)
		}
		return backendegress.AttachmentKindImage, "image/jpeg", cfg.Width, cfg.Height, cleaned, didStrip, nil

	case hasGIFMagic(raw):
		cfg, decodeErr := gif.DecodeConfig(bytes.NewReader(raw))
		if decodeErr != nil {
			return "", "", 0, 0, nil, false, fmt.Errorf("%w: invalid GIF header", ErrUnsafeAttachment)
		}
		if err := validateImageDimensions(cfg.Width, cfg.Height); err != nil {
			return "", "", 0, 0, nil, false, err
		}
		cleaned, didStrip, stripErr := stripGIFMetadata(raw)
		if stripErr != nil {
			return "", "", 0, 0, nil, false, fmt.Errorf("%w: malformed GIF blocks", ErrUnsafeAttachment)
		}
		return backendegress.AttachmentKindImage, "image/gif", cfg.Width, cfg.Height, cleaned, didStrip, nil

	case hasWebPMagic(raw):
		w, h, dimErr := decodeWebPDimensions(raw)
		if dimErr != nil {
			return "", "", 0, 0, nil, false, fmt.Errorf("%w: invalid WebP header", ErrUnsafeAttachment)
		}
		if err := validateImageDimensions(w, h); err != nil {
			return "", "", 0, 0, nil, false, err
		}
		cleaned, didStrip, stripErr := stripWebPMetadata(raw)
		if stripErr != nil {
			return "", "", 0, 0, nil, false, fmt.Errorf("%w: malformed WebP chunks", ErrUnsafeAttachment)
		}
		return backendegress.AttachmentKindImage, "image/webp", w, h, cleaned, didStrip, nil

	case hasWAVMagic(raw):
		return backendegress.AttachmentKindAudio, "audio/wav", 0, 0, append([]byte(nil), raw...), false, nil

	case hasOGGMagic(raw):
		return backendegress.AttachmentKindAudio, "audio/ogg", 0, 0, append([]byte(nil), raw...), false, nil

	case hasMP3Magic(raw):
		return backendegress.AttachmentKindAudio, "audio/mpeg", 0, 0, append([]byte(nil), raw...), false, nil

	case hasMP4AudioMagic(raw):
		return backendegress.AttachmentKindAudio, "audio/mp4", 0, 0, append([]byte(nil), raw...), false, nil

	case hasPDFMagic(raw):
		if containsActivePDFContent(raw) {
			return "", "", 0, 0, nil, false, fmt.Errorf("%w: PDF contains active script or launch actions", ErrUnsafeAttachment)
		}
		return backendegress.AttachmentKindFile, "application/pdf", 0, 0, append([]byte(nil), raw...), false, nil
	}

	if hasDangerousBinaryMagic(raw) {
		return "", "", 0, 0, nil, false, fmt.Errorf("%w: executable or archive content is not permitted", ErrUnsafeAttachment)
	}
	if !utf8.Valid(raw) || bytes.IndexByte(raw, 0) >= 0 {
		return "", "", 0, 0, nil, false, ErrUnsupportedMediaType
	}
	if looksLikeActiveMarkup(raw) {
		return "", "", 0, 0, nil, false, fmt.Errorf("%w: HTML/SVG active markup is not permitted", ErrUnsafeAttachment)
	}
	textMIME := resolveTextMIME(raw, displayName, normalizedDeclared)
	if textMIME == "" {
		return "", "", 0, 0, nil, false, ErrUnsupportedMediaType
	}
	if textMIME == "application/json" && !json.Valid(raw) {
		return "", "", 0, 0, nil, false, fmt.Errorf("%w: invalid JSON document", ErrUnsafeAttachment)
	}
	return backendegress.AttachmentKindFile, textMIME, 0, 0, append([]byte(nil), raw...), false, nil
}

func validateImageDimensions(width, height int) error {
	if width <= 0 || height <= 0 || width > MaxImageDimension || height > MaxImageDimension {
		return fmt.Errorf("%w: %dx%d", ErrInvalidImageDimension, width, height)
	}
	if int64(width)*int64(height) > MaxImagePixels {
		return fmt.Errorf("%w: %dx%d exceeds pixel limit", ErrInvalidImageDimension, width, height)
	}
	return nil
}

func normalizeMIME(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if base, _, found := strings.Cut(trimmed, ";"); found {
		trimmed = base
	}
	lower := strings.ToLower(strings.TrimSpace(trimmed))
	switch lower {
	case "image/jpg":
		return "image/jpeg"
	case "audio/x-wav", "audio/wave", "audio/vnd.wave":
		return "audio/wav"
	case "audio/mp3":
		return "audio/mpeg"
	case "audio/x-m4a", "audio/m4a":
		return "audio/mp4"
	default:
		return lower
	}
}

func isAllowedMIME(mime string) bool {
	switch mime {
	case "image/png", "image/jpeg", "image/webp", "image/gif",
		"audio/wav", "audio/ogg", "audio/mpeg", "audio/mp4",
		"application/pdf", "text/plain", "text/markdown", "application/json", "text/csv":
		return true
	default:
		return false
	}
}

func resolveTextMIME(raw []byte, displayName, normalizedDeclared string) string {
	switch normalizedDeclared {
	case "text/plain", "text/markdown", "application/json", "text/csv":
		return normalizedDeclared
	case "":
		ext := strings.ToLower(path.Ext(strings.ReplaceAll(strings.TrimSpace(displayName), `\`, "/")))
		switch ext {
		case ".md", ".markdown":
			return "text/markdown"
		case ".json":
			if json.Valid(raw) {
				return "application/json"
			}
			return "text/plain"
		case ".csv":
			return "text/csv"
		default:
			return "text/plain"
		}
	default:
		return "text/plain"
	}
}

// SanitizeDisplayName produces a safe, path-free filename bounded in runes.
func SanitizeDisplayName(raw, mimeType string) string {
	cleaned := strings.ReplaceAll(strings.TrimSpace(raw), `\`, "/")
	cleaned = path.Base(cleaned)
	var b strings.Builder
	for _, r := range cleaned {
		switch {
		case r == '/' || r == '\\' || r == 0:
			continue
		case unicode.IsControl(r) || unicode.In(r, unicode.Cf):
			continue
		default:
			b.WriteRune(r)
		}
	}
	name := strings.TrimSpace(strings.TrimLeft(b.String(), "."))
	if name == "" || name == "." || name == ".." {
		name = "attachment" + defaultExtensionForMIME(mimeType)
	}
	runes := []rune(name)
	if len(runes) > MaxDisplayNameRunes {
		ext := path.Ext(name)
		extRunes := []rune(ext)
		if len(extRunes) > 0 && len(extRunes) < MaxDisplayNameRunes/2 {
			stemLen := MaxDisplayNameRunes - len(extRunes)
			name = string(runes[:stemLen]) + ext
		} else {
			name = string(runes[:MaxDisplayNameRunes])
		}
	}
	return name
}

func defaultExtensionForMIME(mimeType string) string {
	switch mimeType {
	case "image/png":
		return ".png"
	case "image/jpeg":
		return ".jpg"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	case "audio/wav":
		return ".wav"
	case "audio/ogg":
		return ".ogg"
	case "audio/mpeg":
		return ".mp3"
	case "audio/mp4":
		return ".m4a"
	case "application/pdf":
		return ".pdf"
	case "text/markdown":
		return ".md"
	case "application/json":
		return ".json"
	case "text/csv":
		return ".csv"
	default:
		return ".txt"
	}
}

func hasPNGMagic(raw []byte) bool {
	return len(raw) >= 8 && bytes.Equal(raw[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
}

func hasJPEGMagic(raw []byte) bool {
	return len(raw) >= 3 && raw[0] == 0xff && raw[1] == 0xd8 && raw[2] == 0xff
}

func hasGIFMagic(raw []byte) bool {
	return len(raw) >= 6 && (bytes.Equal(raw[:6], []byte("GIF87a")) || bytes.Equal(raw[:6], []byte("GIF89a")))
}

func hasWebPMagic(raw []byte) bool {
	return len(raw) >= 12 && bytes.Equal(raw[:4], []byte("RIFF")) && bytes.Equal(raw[8:12], []byte("WEBP"))
}

func hasWAVMagic(raw []byte) bool {
	return len(raw) >= 12 && bytes.Equal(raw[:4], []byte("RIFF")) && bytes.Equal(raw[8:12], []byte("WAVE"))
}

func hasOGGMagic(raw []byte) bool {
	return len(raw) >= 4 && bytes.Equal(raw[:4], []byte("OggS"))
}

func hasMP3Magic(raw []byte) bool {
	if len(raw) >= 3 && bytes.Equal(raw[:3], []byte("ID3")) {
		return true
	}
	if len(raw) >= 4 && raw[0] == 0xff && (raw[1]&0xe0) == 0xe0 {
		version := (raw[1] >> 3) & 0x03
		layer := (raw[1] >> 1) & 0x03
		bitrate := (raw[2] >> 4) & 0x0f
		sampleRate := (raw[2] >> 2) & 0x03
		return version != 0x01 && layer != 0x00 && bitrate != 0x0f && sampleRate != 0x03
	}
	return false
}

func hasMP4AudioMagic(raw []byte) bool {
	if len(raw) < 12 || !bytes.Equal(raw[4:8], []byte("ftyp")) {
		return false
	}
	brand := string(raw[8:12])
	switch brand {
	case "M4A ", "M4B ", "mp41", "mp42", "isom", "dash":
		return true
	default:
		return false
	}
}

func hasPDFMagic(raw []byte) bool {
	return len(raw) >= 5 && bytes.Equal(raw[:5], []byte("%PDF-"))
}

func hasDangerousBinaryMagic(raw []byte) bool {
	switch {
	case len(raw) >= 4 && bytes.Equal(raw[:4], []byte{0x7f, 'E', 'L', 'F'}):
		return true
	case len(raw) >= 2 && bytes.Equal(raw[:2], []byte{'M', 'Z'}):
		return true
	case len(raw) >= 4 && (bytes.Equal(raw[:4], []byte{0xfe, 0xed, 0xfa, 0xce}) ||
		bytes.Equal(raw[:4], []byte{0xfe, 0xed, 0xfa, 0xcf}) ||
		bytes.Equal(raw[:4], []byte{0xce, 0xfa, 0xed, 0xfe}) ||
		bytes.Equal(raw[:4], []byte{0xcf, 0xfa, 0xed, 0xfe}) ||
		bytes.Equal(raw[:4], []byte{0xca, 0xfe, 0xba, 0xbe})):
		return true
	case len(raw) >= 4 && bytes.Equal(raw[:4], []byte{'P', 'K', 0x03, 0x04}):
		return true
	case len(raw) >= 2 && bytes.Equal(raw[:2], []byte{'#', '!'}):
		return true
	default:
		return false
	}
}

func looksLikeActiveMarkup(raw []byte) bool {
	sampleLen := min(len(raw), 512)
	sample := strings.ToLower(strings.TrimSpace(string(raw[:sampleLen])))
	if strings.HasPrefix(sample, "\ufeff") {
		sample = strings.TrimSpace(strings.TrimPrefix(sample, "\ufeff"))
	}
	for _, prefix := range []string{"<!doctype html", "<html", "<svg", "<script", "<?xml"} {
		if strings.HasPrefix(sample, prefix) {
			if prefix == "<?xml" && !strings.Contains(sample, "<svg") && !strings.Contains(sample, "<html") && !strings.Contains(sample, "<script") {
				continue
			}
			return true
		}
	}
	return false
}

func containsActivePDFContent(raw []byte) bool {
	lower := bytes.ToLower(raw)
	for _, marker := range [][]byte{
		[]byte("/javascript"),
		[]byte("/js"),
		[]byte("/launch"),
		[]byte("/openaction"),
		[]byte("/richmedia"),
		[]byte("/embeddedfile"),
	} {
		idx := 0
		for {
			pos := bytes.Index(lower[idx:], marker)
			if pos < 0 {
				break
			}
			end := idx + pos + len(marker)
			if end >= len(lower) || !isPDFNameChar(lower[end]) {
				return true
			}
			idx = end
		}
	}
	return false
}

func isPDFNameChar(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') || b == '_' || b == '-'
}

func decodeWebPDimensions(raw []byte) (int, int, error) {
	if len(raw) < 30 {
		return 0, 0, errors.New("webp truncated")
	}
	chunk := string(raw[12:16])
	switch chunk {
	case "VP8X":
		w := 1 + (int(raw[24]) | (int(raw[25]) << 8) | (int(raw[26]) << 16))
		h := 1 + (int(raw[27]) | (int(raw[28]) << 8) | (int(raw[29]) << 16))
		return w, h, nil
	case "VP8L":
		if len(raw) < 25 || raw[20] != 0x2f {
			return 0, 0, errors.New("vp8l invalid signature")
		}
		bits := binary.LittleEndian.Uint32(raw[21:25])
		w := int(bits&0x3fff) + 1
		h := int((bits>>14)&0x3fff) + 1
		return w, h, nil
	case "VP8 ":
		if len(raw) < 30 || raw[23] != 0x9d || raw[24] != 0x01 || raw[25] != 0x2a {
			return 0, 0, errors.New("vp8 invalid start code")
		}
		w := int(binary.LittleEndian.Uint16(raw[26:28]) & 0x3fff)
		h := int(binary.LittleEndian.Uint16(raw[28:30]) & 0x3fff)
		return w, h, nil
	default:
		return 0, 0, errors.New("unsupported webp chunk")
	}
}

func stripPNGMetadata(raw []byte) ([]byte, bool, error) {
	if !hasPNGMagic(raw) {
		return nil, false, errors.New("not a PNG")
	}
	var out bytes.Buffer
	out.Grow(len(raw))
	out.Write(raw[:8])
	pos := 8
	stripped := false
	sawIEND := false
	for pos < len(raw) {
		if pos+12 > len(raw) {
			return nil, false, errors.New("truncated PNG chunk")
		}
		chunkLen := int(binary.BigEndian.Uint32(raw[pos : pos+4]))
		if chunkLen < 0 || pos+12+chunkLen > len(raw) {
			return nil, false, errors.New("invalid PNG chunk length")
		}
		chunkType := string(raw[pos+4 : pos+8])
		end := pos + 12 + chunkLen
		switch chunkType {
		case "eXIf", "tEXt", "zTXt", "iTXt", "tIME":
			stripped = true
		default:
			out.Write(raw[pos:end])
		}
		pos = end
		if chunkType == "IEND" {
			sawIEND = true
			break
		}
	}
	if !sawIEND {
		return nil, false, errors.New("missing PNG IEND chunk")
	}
	return out.Bytes(), stripped, nil
}

// stripJPEGMetadata removes APP1..APP13/APP15 (EXIF/XMP/IPTC/GPS) and COM
// comment segments while preserving APP0 (JFIF), APP14 (Adobe color transform),
// a minimal orientation-only APP1 header when EXIF orientation is 2..8, and
// stopping strictly at the first true EOI marker (0xFFD9) so trailing embedded
// images or motion-photo video payloads cannot survive.
func stripJPEGMetadata(raw []byte) ([]byte, bool, error) {
	if len(raw) < 4 || raw[0] != 0xff || raw[1] != 0xd8 {
		return nil, false, errors.New("not a JPEG")
	}
	var out bytes.Buffer
	out.Grow(len(raw))
	out.Write(raw[:2])
	pos := 2
	stripped := false
	orientation := uint16(0)
	for pos < len(raw) {
		if raw[pos] != 0xff {
			return nil, false, errors.New("expected JPEG marker")
		}
		for pos < len(raw) && raw[pos] == 0xff {
			pos++
		}
		if pos >= len(raw) {
			return nil, false, errors.New("truncated JPEG marker")
		}
		marker := raw[pos]
		pos++
		if marker == 0xd9 {
			out.Write([]byte{0xff, marker})
			if pos < len(raw) {
				stripped = true
			}
			return out.Bytes(), stripped, nil
		}
		if marker == 0x01 || (marker >= 0xd0 && marker <= 0xd7) {
			out.Write([]byte{0xff, marker})
			continue
		}
		if pos+2 > len(raw) {
			return nil, false, errors.New("truncated JPEG segment length")
		}
		segLen := int(binary.BigEndian.Uint16(raw[pos : pos+2]))
		if segLen < 2 || pos+segLen > len(raw) {
			return nil, false, errors.New("invalid JPEG segment length")
		}
		if marker == 0xda {
			if orientation >= 2 && orientation <= 8 {
				out.Write(minimalOrientationAPP1(orientation))
			}
			// Copy SOS header, then scan entropy-coded data up to true EOI (0xFFD9).
			out.Write([]byte{0xff, marker})
			out.Write(raw[pos : pos+segLen])
			scanStart := pos + segLen
			eoiEnd, foundEOI := findJPEGEOI(raw, scanStart)
			if !foundEOI {
				return nil, false, errors.New("missing JPEG EOI marker")
			}
			out.Write(raw[scanStart:eoiEnd])
			if eoiEnd < len(raw) {
				stripped = true
			}
			return out.Bytes(), stripped, nil
		}
		if marker == 0xe1 && orientation == 0 {
			if o := parseEXIFOrientation(raw[pos+2 : pos+segLen]); o >= 2 && o <= 8 {
				orientation = o
			}
		}
		// Keep APP0 (JFIF) and APP14 (Adobe color transform); strip other APPn & COM.
		if (marker >= 0xe1 && marker <= 0xef && marker != 0xee) || marker == 0xfe {
			stripped = true
			pos += segLen
			continue
		}
		out.Write([]byte{0xff, marker})
		out.Write(raw[pos : pos+segLen])
		pos += segLen
	}
	return nil, false, errors.New("missing JPEG EOI marker")
}

// findJPEGEOI scans entropy-coded JPEG data starting at start (skipping byte
// stuffing 0xFF 0x00 and restart markers 0xFFD0..0xFFD7, as well as any
// subsequent progressive SOS scans) and returns the index immediately after
// the terminating 0xFFD9 EOI marker.
func findJPEGEOI(raw []byte, start int) (int, bool) {
	pos := start
	for pos < len(raw) {
		if raw[pos] != 0xff {
			pos++
			continue
		}
		for pos < len(raw) && raw[pos] == 0xff {
			pos++
		}
		if pos >= len(raw) {
			return 0, false
		}
		marker := raw[pos]
		pos++
		switch {
		case marker == 0x00:
			// Stuffed literal 0xFF byte inside entropy stream.
			continue
		case marker >= 0xd0 && marker <= 0xd7, marker == 0x01:
			// Restart marker or TEM inside entropy stream.
			continue
		case marker == 0xd9:
			// True EOI! Discard anything trailing after this position.
			return pos, true
		default:
			// Another segment inside a multi-scan / progressive JPEG (e.g. DHT, SOS).
			if pos+2 > len(raw) {
				return 0, false
			}
			segLen := int(binary.BigEndian.Uint16(raw[pos : pos+2]))
			if segLen < 2 || pos+segLen > len(raw) {
				return 0, false
			}
			pos += segLen
		}
	}
	return 0, false
}

// parseEXIFOrientation extracts TIFF tag 0x0112 (Orientation, 1..8) from an
// APP1 EXIF payload without retaining any other metadata.
func parseEXIFOrientation(payload []byte) uint16 {
	if len(payload) < 14 || !bytes.Equal(payload[:6], []byte("Exif\x00\x00")) {
		return 0
	}
	tiff := payload[6:]
	var bo binary.ByteOrder
	switch string(tiff[:2]) {
	case "MM":
		bo = binary.BigEndian
	case "II":
		bo = binary.LittleEndian
	default:
		return 0
	}
	if bo.Uint16(tiff[2:4]) != 42 {
		return 0
	}
	ifdOffset := int(bo.Uint32(tiff[4:8]))
	if ifdOffset < 8 || ifdOffset+2 > len(tiff) {
		return 0
	}
	numEntries := int(bo.Uint16(tiff[ifdOffset : ifdOffset+2]))
	for i := 0; i < numEntries; i++ {
		entry := ifdOffset + 2 + i*12
		if entry+12 > len(tiff) {
			break
		}
		tag := bo.Uint16(tiff[entry : entry+2])
		typ := bo.Uint16(tiff[entry+2 : entry+4])
		count := bo.Uint32(tiff[entry+4 : entry+8])
		if tag == 0x0112 && typ == 3 && count == 1 {
			return bo.Uint16(tiff[entry+8 : entry+10])
		}
	}
	return 0
}

// minimalOrientationAPP1 builds a 34-byte synthetic APP1 EXIF segment carrying
// ONLY the 2-byte TIFF orientation tag (zero GPS, camera, date, or thumbnail).
func minimalOrientationAPP1(orientation uint16) []byte {
	var body bytes.Buffer
	body.WriteString("Exif\x00\x00")
	body.Write([]byte{'M', 'M', 0x00, 0x2a, 0x00, 0x00, 0x00, 0x08})
	_ = binary.Write(&body, binary.BigEndian, uint16(1))
	_ = binary.Write(&body, binary.BigEndian, uint16(0x0112))
	_ = binary.Write(&body, binary.BigEndian, uint16(3))
	_ = binary.Write(&body, binary.BigEndian, uint32(1))
	_ = binary.Write(&body, binary.BigEndian, orientation)
	_ = binary.Write(&body, binary.BigEndian, uint16(0))
	_ = binary.Write(&body, binary.BigEndian, uint32(0))

	var seg bytes.Buffer
	seg.Write([]byte{0xff, 0xe1})
	_ = binary.Write(&seg, binary.BigEndian, uint16(body.Len()+2))
	seg.Write(body.Bytes())
	return seg.Bytes()
}

// stripWebPMetadata removes EXIF and XMP RIFF subchunks and clears their VP8X
// flags while updating the outer RIFF payload length cleanly.
func stripWebPMetadata(raw []byte) ([]byte, bool, error) {
	if len(raw) < 12 || !hasWebPMagic(raw) {
		return nil, false, errors.New("not a WebP")
	}
	var payload bytes.Buffer
	payload.Grow(len(raw))
	payload.WriteString("WEBP")
	pos := 12
	stripped := false
	for pos < len(raw) {
		if pos+8 > len(raw) {
			return nil, false, errors.New("truncated WebP chunk")
		}
		fourCC := string(raw[pos : pos+4])
		chunkSize := int(binary.LittleEndian.Uint32(raw[pos+4 : pos+8]))
		padded := chunkSize + (chunkSize & 1)
		if chunkSize < 0 || pos+8+chunkSize > len(raw) {
			return nil, false, errors.New("invalid WebP chunk size")
		}
		end := pos + 8 + padded
		if end > len(raw) {
			end = pos + 8 + chunkSize
		}
		switch fourCC {
		case "EXIF", "XMP ":
			stripped = true
		case "VP8X":
			chunk := append([]byte(nil), raw[pos:end]...)
			if len(chunk) >= 9 {
				// Clear EXIF (bit 3 = 0x08) and XMP (bit 2 = 0x04) feature flags.
				chunk[8] &^= 0x0c
			}
			payload.Write(chunk)
		default:
			payload.Write(raw[pos:end])
		}
		pos = end
	}
	var out bytes.Buffer
	out.Grow(8 + payload.Len())
	out.WriteString("RIFF")
	_ = binary.Write(&out, binary.LittleEndian, uint32(payload.Len()))
	out.Write(payload.Bytes())
	return out.Bytes(), stripped, nil
}

// stripGIFMetadata removes GIF Comment Extension blocks (0x21 0xFE) and XMP
// Application Extensions (0x21 0xFF "XMP DataXMP") while preserving frames.
func stripGIFMetadata(raw []byte) ([]byte, bool, error) {
	if len(raw) < 13 || !hasGIFMagic(raw) {
		return nil, false, errors.New("not a GIF")
	}
	pos := 13
	packed := raw[10]
	if packed&0x80 != 0 {
		gctSize := 3 * (1 << ((packed & 0x07) + 1))
		if pos+gctSize > len(raw) {
			return nil, false, errors.New("truncated GIF global color table")
		}
		pos += gctSize
	}
	var out bytes.Buffer
	out.Grow(len(raw))
	out.Write(raw[:pos])
	stripped := false
	for pos < len(raw) {
		intro := raw[pos]
		switch intro {
		case 0x3b: // Trailer
			out.WriteByte(0x3b)
			if pos+1 < len(raw) {
				stripped = true
			}
			return out.Bytes(), stripped, nil
		case 0x2c: // Image Descriptor
			start := pos
			if pos+10 > len(raw) {
				return nil, false, errors.New("truncated GIF image descriptor")
			}
			imgPacked := raw[pos+9]
			pos += 10
			if imgPacked&0x80 != 0 {
				lctSize := 3 * (1 << ((imgPacked & 0x07) + 1))
				if pos+lctSize > len(raw) {
					return nil, false, errors.New("truncated GIF local color table")
				}
				pos += lctSize
			}
			if pos >= len(raw) {
				return nil, false, errors.New("truncated GIF image data")
			}
			pos++ // LZW minimum code size
			nextPos, err := skipGIFSubBlocks(raw, pos)
			if err != nil {
				return nil, false, err
			}
			pos = nextPos
			out.Write(raw[start:pos])
		case 0x21: // Extension
			start := pos
			if pos+2 > len(raw) {
				return nil, false, errors.New("truncated GIF extension")
			}
			label := raw[pos+1]
			if label == 0xfe { // Comment Extension
				nextPos, err := skipGIFSubBlocks(raw, pos+2)
				if err != nil {
					return nil, false, err
				}
				stripped = true
				pos = nextPos
				continue
			}
			if label == 0xff && pos+14 <= len(raw) && raw[pos+2] == 11 &&
				bytes.Equal(raw[pos+3:pos+14], []byte("XMP DataXMP")) {
				nextPos, err := skipGIFSubBlocks(raw, pos+14)
				if err != nil {
					return nil, false, err
				}
				stripped = true
				pos = nextPos
				continue
			}
			if pos+3 > len(raw) {
				return nil, false, errors.New("truncated GIF extension block")
			}
			blockSize := int(raw[pos+2])
			nextPos, err := skipGIFSubBlocks(raw, pos+3+blockSize)
			if err != nil {
				return nil, false, err
			}
			pos = nextPos
			out.Write(raw[start:pos])
		default:
			return nil, false, errors.New("unexpected GIF block introducer")
		}
	}
	return out.Bytes(), stripped, nil
}

func skipGIFSubBlocks(raw []byte, pos int) (int, error) {
	for {
		if pos >= len(raw) {
			return 0, errors.New("unterminated GIF sub-block")
		}
		n := int(raw[pos])
		pos++
		if n == 0 {
			return pos, nil
		}
		if pos+n > len(raw) {
			return 0, errors.New("truncated GIF sub-block")
		}
		pos += n
	}
}
