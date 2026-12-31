package slack

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"
)

const slackSignatureReplayWindow = 5 * time.Minute

var (
	ErrSlackSignatureMissing = errors.New("slack signature or timestamp missing")
	ErrSlackSignatureReplay  = errors.New("slack request timestamp is outside the 5-minute replay window")
	ErrSlackSignatureInvalid = errors.New("slack signature verification failed")
)

// VerifySlackSignature verifies Slack's v0 HMAC-SHA256 request signature
// (`v0=<hex(HMAC-SHA256(secret, "v0:" + ts + ":" + body))>`) with a strict
// 5-minute replay window (CHN-SL-001). Never includes the signing secret or
// expected signature in returned errors.
func VerifySlackSignature(signingSecret, timestampHeader, signatureHeader string, body []byte, now time.Time) error {
	if signingSecret == "" || strings.TrimSpace(timestampHeader) == "" || strings.TrimSpace(signatureHeader) == "" {
		return ErrSlackSignatureMissing
	}
	ts, err := strconv.ParseInt(strings.TrimSpace(timestampHeader), 10, 64)
	if err != nil || ts <= 0 {
		return ErrSlackSignatureInvalid
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	diff := now.UTC().Sub(time.Unix(ts, 0).UTC())
	if diff < 0 {
		diff = -diff
	}
	if diff > slackSignatureReplayWindow {
		return ErrSlackSignatureReplay
	}
	sig := strings.TrimSpace(signatureHeader)
	if !strings.HasPrefix(sig, "v0=") {
		return ErrSlackSignatureInvalid
	}
	gotHex := strings.TrimPrefix(sig, "v0=")
	gotBytes, err := hex.DecodeString(gotHex)
	if err != nil || len(gotBytes) != sha256.Size {
		return ErrSlackSignatureInvalid
	}
	mac := hmac.New(sha256.New, []byte(signingSecret))
	mac.Write([]byte("v0:"))
	mac.Write([]byte(strings.TrimSpace(timestampHeader)))
	mac.Write([]byte(":"))
	mac.Write(body)
	want := mac.Sum(nil)
	if !hmac.Equal(gotBytes, want) {
		return ErrSlackSignatureInvalid
	}
	return nil
}
