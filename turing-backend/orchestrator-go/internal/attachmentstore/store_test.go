package attachmentstore

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

func makeTestPNG(t *testing.T, withTextChunk bool) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 3))
	img.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	raw := buf.Bytes()
	if !withTextChunk {
		return raw
	}
	// Inject a tEXt chunk carrying secret GPS/comment text right before IEND.
	iendIdx := len(raw) - 12
	chunkData := []byte("Comment\x00SECRET_GPS_42_EXIF")
	var chunk bytes.Buffer
	_ = binary.Write(&chunk, binary.BigEndian, uint32(len(chunkData)))
	chunk.WriteString("tEXt")
	chunk.Write(chunkData)
	crc := crc32.ChecksumIEEE(append([]byte("tEXt"), chunkData...))
	_ = binary.Write(&chunk, binary.BigEndian, crc)

	var out bytes.Buffer
	out.Write(raw[:iendIdx])
	out.Write(chunk.Bytes())
	out.Write(raw[iendIdx:])
	return out.Bytes()
}

func makeTestJPEG(t *testing.T, withEXIF bool) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 3))
	img.Set(0, 0, color.RGBA{R: 0, G: 255, B: 0, A: 255})
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
		t.Fatal(err)
	}
	raw := buf.Bytes()
	if !withEXIF {
		return raw
	}
	// Insert an APP1 (0xFFE1) EXIF segment directly after SOI (0xFFD8).
	payload := []byte("Exif\x00\x00GPS_SECRET_LOCATION")
	segLen := uint16(len(payload) + 2)
	var out bytes.Buffer
	out.Write(raw[:2])
	out.Write([]byte{0xff, 0xe1})
	_ = binary.Write(&out, binary.BigEndian, segLen)
	out.Write(payload)
	out.Write(raw[2:])
	return out.Bytes()
}

func makeTestGIF(t *testing.T) []byte {
	t.Helper()
	img := image.NewPaletted(image.Rect(0, 0, 2, 2), color.Palette{color.Black, color.White})
	var buf bytes.Buffer
	if err := gif.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func makeTestWAV() []byte {
	// Minimal 44-byte RIFF/WAVE header + 4 silent PCM bytes.
	b := make([]byte, 48)
	copy(b[0:4], "RIFF")
	binary.LittleEndian.PutUint32(b[4:8], 40)
	copy(b[8:12], "WAVE")
	copy(b[12:16], "fmt ")
	binary.LittleEndian.PutUint32(b[16:20], 16)
	binary.LittleEndian.PutUint16(b[20:22], 1)
	binary.LittleEndian.PutUint16(b[22:24], 1)
	binary.LittleEndian.PutUint32(b[24:28], 16000)
	binary.LittleEndian.PutUint32(b[28:32], 32000)
	binary.LittleEndian.PutUint16(b[32:34], 2)
	binary.LittleEndian.PutUint16(b[34:36], 16)
	copy(b[36:40], "data")
	binary.LittleEndian.PutUint32(b[40:44], 4)
	return b
}

func TestValidateAndSanitizeStripsPNGAndJPEGMetadataAndVerifiesMagic(t *testing.T) {
	pngWithMeta := makeTestPNG(t, true)
	res, err := ValidateAndSanitize("/Users/alice/secret/../photo.png", "image/png", pngWithMeta)
	if err != nil {
		t.Fatalf("ValidateAndSanitize PNG: %v", err)
	}
	if res.Kind != backendegress.AttachmentKindImage || res.MIMEType != "image/png" {
		t.Fatalf("got kind=%q mime=%q", res.Kind, res.MIMEType)
	}
	if res.Width != 4 || res.Height != 3 {
		t.Fatalf("dimensions = %dx%d, want 4x3", res.Width, res.Height)
	}
	if !res.MetadataStripped {
		t.Fatal("expected PNG tEXt metadata chunk to be stripped")
	}
	if bytes.Contains(res.Content, []byte("SECRET_GPS_42_EXIF")) {
		t.Fatal("stripped PNG still contains tEXt metadata bytes")
	}
	if res.DisplayName != "photo.png" {
		t.Fatalf("DisplayName = %q, want photo.png (no host path)", res.DisplayName)
	}

	jpgWithExif := makeTestJPEG(t, true)
	jpgRes, err := ValidateAndSanitize(`C:\Users\bob\pic.jpg`, "image/jpg", jpgWithExif)
	if err != nil {
		t.Fatalf("ValidateAndSanitize JPEG: %v", err)
	}
	if jpgRes.MIMEType != "image/jpeg" || !jpgRes.MetadataStripped {
		t.Fatalf("JPEG result = %+v, want image/jpeg with MetadataStripped=true", jpgRes)
	}
	if bytes.Contains(jpgRes.Content, []byte("GPS_SECRET_LOCATION")) {
		t.Fatal("stripped JPEG still contains APP1 EXIF bytes")
	}
	if jpgRes.DisplayName != "pic.jpg" {
		t.Fatalf("DisplayName = %q, want pic.jpg", jpgRes.DisplayName)
	}

	if _, err := ValidateAndSanitize("anim.gif", "image/gif", makeTestGIF(t)); err != nil {
		t.Fatalf("GIF failed: %v", err)
	}
	wavRes, err := ValidateAndSanitize("clip.wav", "audio/x-wav", makeTestWAV())
	if err != nil || wavRes.Kind != backendegress.AttachmentKindAudio || wavRes.MIMEType != "audio/wav" {
		t.Fatalf("WAV result = (%+v, %v)", wavRes, err)
	}
	pdfRes, err := ValidateAndSanitize("report.pdf", "application/pdf", []byte("%PDF-1.7\n1 0 obj\n<<>>\nendobj\n%%EOF\n"))
	if err != nil || pdfRes.Kind != backendegress.AttachmentKindFile || pdfRes.MIMEType != "application/pdf" {
		t.Fatalf("PDF result = (%+v, %v)", pdfRes, err)
	}
	jsonRes, err := ValidateAndSanitize("data.json", "application/json", []byte(`{"ok":true}`))
	if err != nil || jsonRes.MIMEType != "application/json" {
		t.Fatalf("JSON result = (%+v, %v)", jsonRes, err)
	}
}

func TestValidateAndSanitizeRejectsUnsafeTypesAndMismatches(t *testing.T) {
	cases := []struct {
		name    string
		file    string
		mime    string
		data    []byte
		wantErr error
	}{
		{"empty", "a.txt", "text/plain", nil, ErrEmptyAttachment},
		{"svg", "x.svg", "image/svg+xml", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), ErrUnsupportedMediaType},
		{"svg_disguised_as_txt", "x.txt", "text/plain", []byte(`<svg onload="alert(1)"></svg>`), ErrUnsafeAttachment},
		{"html_disguised_as_txt", "x.txt", "", []byte(`<!DOCTYPE html><script>evil()</script>`), ErrUnsafeAttachment},
		{"elf_binary", "bin", "", []byte{0x7f, 'E', 'L', 'F', 2, 1, 1, 0}, ErrUnsafeAttachment},
		{"zip_archive", "a.zip", "", []byte{'P', 'K', 0x03, 0x04, 0, 0}, ErrUnsafeAttachment},
		{"pdf_javascript", "bad.pdf", "application/pdf", []byte("%PDF-1.7\n/OpenAction << /S /JavaScript /JS (app.alert(1)) >>\n%%EOF"), ErrUnsafeAttachment},
		{"mime_mismatch", "fake.png", "image/png", makeTestJPEG(t, false), ErrMIMETypeMismatch},
		{"invalid_json", "bad.json", "application/json", []byte(`{not valid`), ErrUnsafeAttachment},
		{"oversized_text", "big.txt", "text/plain", bytes.Repeat([]byte("a"), MaxTextFileBytes+1), ErrAttachmentTooLarge},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ValidateAndSanitize(tc.file, tc.mime, tc.data)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got err=%v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestStoreConfinesPathsDetectsTamperAndRefusesSymlinkRoot(t *testing.T) {
	base := t.TempDir()
	realDir := filepath.Join(base, "real")
	if err := os.Mkdir(realDir, 0o700); err != nil {
		t.Fatal(err)
	}
	linkDir := filepath.Join(base, "link")
	if err := os.Symlink(realDir, linkDir); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(linkDir); err == nil {
		t.Fatal("expected symlinked attachment root to be refused")
	}

	store, err := Open(filepath.Join(base, "attachments"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer func() { _ = store.Close() }()

	if _, err := store.Write("../escape", []byte("hi")); !errors.Is(err, ErrInvalidAttachmentID) {
		t.Fatalf("Write traversal = %v, want ErrInvalidAttachmentID", err)
	}
	validated, err := ValidateAndSanitize("note.txt", "text/plain", []byte("hello world"))
	if err != nil {
		t.Fatal(err)
	}
	rel, err := store.Write("att_123", validated.Content)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	got, err := store.Read(rel, validated.SHA256, 1024)
	if err != nil || string(got) != "hello world" {
		t.Fatalf("Read = (%q, %v)", string(got), err)
	}
	if _, err := store.Read(rel, strings.Repeat("0", 64), 1024); !errors.Is(err, ErrAttachmentCorrupted) {
		t.Fatalf("tamper check = %v, want ErrAttachmentCorrupted", err)
	}
	if err := store.Remove(rel); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if err := store.Remove(rel); err != nil {
		t.Fatalf("idempotent second Remove: %v", err)
	}

	// SweepOrphans removes unreferenced .bin and stray .tmp files while preserving referenced blobs.
	keptRel, err := store.Write("att_kept", []byte("keep"))
	if err != nil {
		t.Fatal(err)
	}
	orphanRel, err := store.Write("att_orphan", []byte("drop"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "attachments", "stray.tmp"), []byte("partial"), 0o600); err != nil {
		t.Fatal(err)
	}
	swept, err := store.SweepOrphans(map[string]struct{}{keptRel: {}})
	if err != nil {
		t.Fatalf("SweepOrphans: %v", err)
	}
	if swept != 2 {
		t.Fatalf("swept = %d, want 2", swept)
	}
	if _, err := os.Stat(filepath.Join(base, "attachments", orphanRel)); !os.IsNotExist(err) {
		t.Fatalf("orphan blob survived SweepOrphans: err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(base, "attachments", "stray.tmp")); !os.IsNotExist(err) {
		t.Fatalf("stray tmp survived SweepOrphans: err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(base, "attachments", keptRel)); err != nil {
		t.Fatalf("referenced blob missing after SweepOrphans: %v", err)
	}
}

func TestStripMetadataHandlesJPEGTrailingOrientationAPP14WebPAndGIF(t *testing.T) {
	// 1. JPEG with EXIF Orientation=6 + GPS secret + APP14 Adobe + trailing motion-photo payload.
	baseJPG := makeTestJPEG(t, false)
	var exifPayload bytes.Buffer
	exifPayload.WriteString("Exif\x00\x00")
	// Little-endian TIFF header + 2 IFD0 tags: Orientation (0x0112)=6 and Make (0x010F)="SECRET_CAM"
	exifPayload.Write([]byte{'I', 'I', 0x2a, 0x00, 0x08, 0x00, 0x00, 0x00})
	exifPayload.Write([]byte{0x02, 0x00}) // 2 entries
	// Entry 1: Orientation = 6
	exifPayload.Write([]byte{0x12, 0x01, 0x03, 0x00, 0x01, 0x00, 0x00, 0x00, 0x06, 0x00, 0x00, 0x00})
	// Entry 2: Make = "SECRET_CAM" at offset 38
	exifPayload.Write([]byte{0x0f, 0x01, 0x02, 0x00, 0x0b, 0x00, 0x00, 0x00, 0x26, 0x00, 0x00, 0x00})
	exifPayload.Write([]byte{0x00, 0x00, 0x00, 0x00}) // next IFD = 0
	exifPayload.WriteString("SECRET_CAM\x00")

	var app14 bytes.Buffer
	app14Payload := []byte("Adobe\x00\x64\x00\x00\x00\x00\x01")
	app14.Write([]byte{0xff, 0xee})
	_ = binary.Write(&app14, binary.BigEndian, uint16(len(app14Payload)+2))
	app14.Write(app14Payload)

	var craftedJPG bytes.Buffer
	craftedJPG.Write(baseJPG[:2]) // SOI
	craftedJPG.Write([]byte{0xff, 0xe1})
	_ = binary.Write(&craftedJPG, binary.BigEndian, uint16(exifPayload.Len()+2))
	craftedJPG.Write(exifPayload.Bytes())
	craftedJPG.Write(app14.Bytes())
	craftedJPG.Write(baseJPG[2:])
	craftedJPG.WriteString("TRAILING_MOTION_PHOTO_SECRET_MP4")

	jpgRes, err := ValidateAndSanitize("portrait.jpg", "image/jpeg", craftedJPG.Bytes())
	if err != nil {
		t.Fatalf("ValidateAndSanitize crafted JPEG: %v", err)
	}
	if !jpgRes.MetadataStripped {
		t.Fatal("expected crafted JPEG MetadataStripped=true")
	}
	if bytes.Contains(jpgRes.Content, []byte("SECRET_CAM")) {
		t.Fatal("camera EXIF tag survived JPEG stripping")
	}
	if bytes.Contains(jpgRes.Content, []byte("TRAILING_MOTION_PHOTO_SECRET_MP4")) {
		t.Fatal("trailing data after EOI survived JPEG stripping")
	}
	if !bytes.Contains(jpgRes.Content, []byte("Adobe")) {
		t.Fatal("APP14 Adobe color marker was unexpectedly stripped")
	}
	if !bytes.Contains(jpgRes.Content, []byte("Exif\x00\x00")) {
		t.Fatal("synthetic orientation-only EXIF APP1 was not preserved")
	}
	// Verify Orientation=6 was preserved inside the synthetic APP1.
	if idx := bytes.Index(jpgRes.Content, []byte("Exif\x00\x00")); idx < 0 || parseEXIFOrientation(jpgRes.Content[idx:idx+32]) != 6 {
		t.Fatalf("expected Orientation=6 in sanitized JPEG")
	}

	// 2. GIF with Comment Extension (0x21 0xFE) and XMP Application Extension.
	baseGIF := makeTestGIF(t)
	trailerIdx := len(baseGIF) - 1
	var craftedGIF bytes.Buffer
	craftedGIF.Write(baseGIF[:trailerIdx])
	// Comment extension
	comment := []byte("GIF_SECRET_GPS")
	craftedGIF.Write([]byte{0x21, 0xfe, byte(len(comment))})
	craftedGIF.Write(comment)
	craftedGIF.WriteByte(0x00)
	// XMP Application extension
	craftedGIF.Write([]byte{0x21, 0xff, 0x0b})
	craftedGIF.WriteString("XMP DataXMP")
	xmp := []byte("XMP_SECRET_TAG")
	craftedGIF.WriteByte(byte(len(xmp)))
	craftedGIF.Write(xmp)
	craftedGIF.WriteByte(0x00)
	craftedGIF.WriteByte(0x3b) // trailer

	gifRes, err := ValidateAndSanitize("anim.gif", "image/gif", craftedGIF.Bytes())
	if err != nil {
		t.Fatalf("ValidateAndSanitize crafted GIF: %v", err)
	}
	if !gifRes.MetadataStripped {
		t.Fatal("expected crafted GIF MetadataStripped=true")
	}
	if bytes.Contains(gifRes.Content, []byte("GIF_SECRET_GPS")) || bytes.Contains(gifRes.Content, []byte("XMP_SECRET_TAG")) {
		t.Fatal("GIF comment/XMP metadata survived stripping")
	}

	// 3. WebP RIFF container with VP8X + VP8L (minimal 1x1 lossless) + EXIF + XMP chunks.
	// Build a minimal VP8X + EXIF + XMP + VP8  chunk container and test stripWebPMetadata directly.
	var webpBuf bytes.Buffer
	var chunks bytes.Buffer
	// VP8X (10 bytes): flags with EXIF (0x08) | XMP (0x04) set
	chunks.WriteString("VP8X")
	_ = binary.Write(&chunks, binary.LittleEndian, uint32(10))
	chunks.Write([]byte{0x0c, 0, 0, 0, 0, 0, 0, 0, 0, 0})
	// EXIF chunk
	chunks.WriteString("EXIF")
	_ = binary.Write(&chunks, binary.LittleEndian, uint32(12))
	chunks.WriteString("WEBP_GPS_SEC")
	// XMP chunk
	chunks.WriteString("XMP ")
	_ = binary.Write(&chunks, binary.LittleEndian, uint32(12))
	chunks.WriteString("WEBP_XMP_SEC")
	// Minimal VP8 payload chunk
	chunks.WriteString("VP8 ")
	_ = binary.Write(&chunks, binary.LittleEndian, uint32(4))
	chunks.Write([]byte{1, 2, 3, 4})

	webpBuf.WriteString("RIFF")
	_ = binary.Write(&webpBuf, binary.LittleEndian, uint32(4+chunks.Len()))
	webpBuf.WriteString("WEBP")
	webpBuf.Write(chunks.Bytes())

	cleanedWebP, strippedWebP, err := stripWebPMetadata(webpBuf.Bytes())
	if err != nil || !strippedWebP {
		t.Fatalf("expected stripWebPMetadata to report stripped=true, got (%v, %v)", strippedWebP, err)
	}
	if bytes.Contains(cleanedWebP, []byte("WEBP_GPS_SEC")) || bytes.Contains(cleanedWebP, []byte("WEBP_XMP_SEC")) {
		t.Fatal("WebP EXIF/XMP chunks survived stripping")
	}
	// VP8X EXIF/XMP flags (0x0c) must be cleared.
	if cleanedWebP[20]&0x0c != 0 {
		t.Fatalf("VP8X EXIF/XMP flags not cleared: 0x%02x", cleanedWebP[20])
	}
}
