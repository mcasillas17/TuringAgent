package blindrelay

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	httpAuthDomain = "turing.blind-relay.http.v1"

	HeaderActor     = "X-Turing-Relay-Actor"
	HeaderTimestamp = "X-Turing-Relay-Timestamp"
	HeaderNonce     = "X-Turing-Relay-Nonce"
	HeaderSignature = "X-Turing-Relay-Signature"

	defaultAuthClockSkew = 60 * time.Second
	defaultMaxAuthNonces = 16384
	maxAuthNonceBytes    = 128
	authNonceRandomBytes = 16
)

var (
	ErrAuthMissing        = errors.New("missing relay authentication headers")
	ErrAuthMalformed      = errors.New("malformed relay authentication headers")
	ErrAuthExpired        = errors.New("relay authentication timestamp outside allowed skew window")
	ErrAuthReplay         = errors.New("relay authentication nonce was already used")
	ErrAuthReplayCapacity = errors.New("relay authentication nonce cache capacity reached")
	ErrAuthUnauthorized   = errors.New("relay authentication failed")
)

func httpAuthTranscript(method, pathAndQuery, actor, timestamp, nonce string, body []byte) []byte {
	bodySum := sha256.Sum256(body)
	var b strings.Builder
	b.Grow(192)
	b.WriteString(httpAuthDomain)
	b.WriteByte('\n')
	b.WriteString(strings.ToUpper(method))
	b.WriteByte('\n')
	b.WriteString(pathAndQuery)
	b.WriteByte('\n')
	b.WriteString(actor)
	b.WriteByte('\n')
	b.WriteString(timestamp)
	b.WriteByte('\n')
	b.WriteString(nonce)
	b.WriteByte('\n')
	b.WriteString(hex.EncodeToString(bodySum[:]))
	return []byte(b.String())
}

// SignHTTPRequest attaches Ed25519 request-authentication headers to req.
func SignHTTPRequest(req *http.Request, id *Identity, body []byte, now time.Time) error {
	if req == nil || id == nil || id.validate() != nil {
		return ErrInvalidIdentity
	}
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}
	var nonceRaw [authNonceRandomBytes]byte
	if _, err := io.ReadFull(rand.Reader, nonceRaw[:]); err != nil {
		return err
	}
	nonce := hex.EncodeToString(nonceRaw[:])
	ts := strconv.FormatInt(now.Unix(), 10)
	target := req.URL.RequestURI()
	sig := ed25519.Sign(id.SignPriv, httpAuthTranscript(req.Method, target, id.ID, ts, nonce, body))

	req.Header.Set(HeaderActor, id.ID)
	req.Header.Set(HeaderTimestamp, ts)
	req.Header.Set(HeaderNonce, nonce)
	req.Header.Set(HeaderSignature, base64.StdEncoding.EncodeToString(sig))
	return nil
}

// RequestNonceCache is a bounded, fail-closed single-use nonce cache preventing
// HTTP replay attacks within the allowed clock-skew window.
type RequestNonceCache struct {
	maxSkew time.Duration
	set     *expiringSet
}

func NewRequestNonceCache(maxSkew time.Duration, maxEntries int) *RequestNonceCache {
	if maxSkew <= 0 {
		maxSkew = defaultAuthClockSkew
	}
	if maxEntries <= 0 {
		maxEntries = defaultMaxAuthNonces
	}
	perActor := maxEntries / 4
	if perActor < 1 {
		perActor = maxEntries
	}
	return &RequestNonceCache{
		maxSkew: maxSkew,
		set:     newExpiringSet(maxEntries, perActor),
	}
}

// ActorAuthLookup returns the actor's Ed25519 public key (even when revoked or
// expired) so verifyAndConsume ALWAYS verifies the Ed25519 signature BEFORE
// disclosing whether an actor is revoked or expired. Unauthenticated callers
// probing unknown, active, revoked, or expired IDs receive the exact same
// ErrAuthUnauthorized response.
type ActorAuthLookup func(actorID string) (pub ed25519.PublicKey, isHub bool, postAuthErr error, found bool)

func (c *RequestNonceCache) verifyAndConsume(req *http.Request, body []byte, now time.Time, lookup ActorAuthLookup) (string, bool, error) {
	actor := strings.TrimSpace(req.Header.Get(HeaderActor))
	tsStr := strings.TrimSpace(req.Header.Get(HeaderTimestamp))
	nonce := strings.TrimSpace(req.Header.Get(HeaderNonce))
	sigStr := strings.TrimSpace(req.Header.Get(HeaderSignature))
	if actor == "" || tsStr == "" || nonce == "" || sigStr == "" {
		return "", false, ErrAuthMissing
	}
	if err := validateActorID(actor); err != nil {
		return "", false, ErrAuthMalformed
	}
	if len(nonce) < 8 || len(nonce) > maxAuthNonceBytes || strings.IndexFunc(nonce, isForbiddenHeaderRune) >= 0 {
		return "", false, ErrAuthMalformed
	}
	tsUnix, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil || tsUnix <= 0 {
		return "", false, ErrAuthMalformed
	}
	sig, err := base64.StdEncoding.DecodeString(sigStr)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return "", false, ErrAuthMalformed
	}

	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}
	skewSec := int64(c.maxSkew.Seconds())
	if skewSec < 1 {
		skewSec = 1
	}
	nowUnix := now.Unix()
	diff := nowUnix - tsUnix
	if diff < 0 {
		diff = -diff
	}
	if diff > skewSec {
		return "", false, ErrAuthExpired
	}

	pubKey, isHub, postAuthErr, found := lookup(actor)
	if !found || len(pubKey) != ed25519.PublicKeySize {
		return "", false, ErrAuthUnauthorized
	}
	target := req.URL.RequestURI()
	if !ed25519.Verify(pubKey, httpAuthTranscript(req.Method, target, actor, tsStr, nonce, body), sig) {
		return "", false, ErrAuthUnauthorized
	}
	if postAuthErr != nil {
		return "", false, postAuthErr
	}

	// Only consume the nonce AFTER signature & active-status checks pass so
	// unauthenticated or revoked callers cannot fill the nonce cache.
	expUnix := tsUnix + skewSec + 1
	if err := c.set.checkAndRecord(actor, nonce, expUnix, nowUnix, ErrAuthReplay, ErrAuthReplayCapacity); err != nil {
		return "", false, err
	}
	return actor, isHub, nil
}
