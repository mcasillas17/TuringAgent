package webhooksign

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testWhsecSecret(length int) string {
	raw := bytes.Repeat([]byte{0x42}, length)
	return SecretPrefix + base64.StdEncoding.EncodeToString(raw)
}

func TestParseSecretBounds(t *testing.T) {
	for _, length := range []int{24, 32, 64} {
		key, err := ParseSecret(testWhsecSecret(length))
		if err != nil {
			t.Fatalf("ParseSecret(%d bytes) failed: %v", length, err)
		}
		if len(key) != length {
			t.Fatalf("len(key) = %d, want %d", len(key), length)
		}
	}
	for name, bad := range map[string]string{
		"missing prefix": base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32)),
		"too short":      testWhsecSecret(23),
		"too long":       testWhsecSecret(65),
		"bad base64":     "whsec_not-valid-base64!!!",
		"whitespace":     testWhsecSecret(32) + "\n",
	} {
		if _, err := ParseSecret(bad); !errors.Is(err, ErrInvalidSecret) {
			t.Errorf("%s: err = %v, want ErrInvalidSecret", name, err)
		}
	}
}

func TestSignVerifyAndMultiSign(t *testing.T) {
	k1, err := ParseSecret(testWhsecSecret(32))
	if err != nil {
		t.Fatal(err)
	}
	k2 := bytes.Repeat([]byte{0x99}, 32)
	body := []byte(`{"eventId":"evt_1","name":"run.completed"}`)
	sig := Sign(k1, "evt_1", 1735689600, body)
	if !strings.HasPrefix(sig, "v1,") {
		t.Fatalf("signature = %q, want v1, prefix", sig)
	}
	if !Verify(k1, "evt_1", 1735689600, body, sig) {
		t.Fatal("Verify rejected valid signature")
	}
	if Verify(k1, "evt_2", 1735689600, body, sig) {
		t.Fatal("Verify accepted mismatched webhook id")
	}
	if Verify(k1, "evt_1", 1735689601, body, sig) {
		t.Fatal("Verify accepted mismatched timestamp")
	}
	if Verify(k1, "evt_1", 1735689600, []byte(`{}`), sig) {
		t.Fatal("Verify accepted tampered body")
	}
	if Verify(k2, "evt_1", 1735689600, body, sig) {
		t.Fatal("Verify accepted wrong key")
	}

	multi := SignMultiple([][]byte{k1, k2}, "evt_1", 1735689600, body)
	if !Verify(k1, "evt_1", 1735689600, body, multi) || !Verify(k2, "evt_1", 1735689600, body, multi) {
		t.Fatalf("Verify failed for rotated multi-signature: %q", multi)
	}
}

func TestParseWebhookURL(t *testing.T) {
	valid, err := ParseWebhookURL("https://API.X.AI:443/v1/routines/rt_1/trigger/", false)
	if err != nil {
		t.Fatalf("ParseWebhookURL failed: %v", err)
	}
	if valid.Canonical != "https://api.x.ai/v1/routines/rt_1/trigger" || valid.Host != "api.x.ai" {
		t.Fatalf("got %+v", valid)
	}

	withQuery, err := ParseWebhookURL("https://receiver.example.com/mcp/?token=abc", true)
	if err != nil {
		t.Fatalf("ParseWebhookURL(allowQuery=true) failed: %v", err)
	}
	if withQuery.Canonical != "https://receiver.example.com/mcp/?token=abc" {
		t.Fatalf("Canonical = %q, want trailing slash preserved", withQuery.Canonical)
	}
	if withQuery.RedactedDisplay != "https://receiver.example.com/mcp/" {
		t.Fatalf("RedactedDisplay leaked query or dropped trailing slash: %q", withQuery.RedactedDisplay)
	}
	withTrailingSlash, err := ParseWebhookURL("https://receiver.example.com/hooks/", true)
	if err != nil || withTrailingSlash.Canonical != "https://receiver.example.com/hooks/" {
		t.Fatalf("trailing slash callback = %+v, %v", withTrailingSlash, err)
	}

	for name, bad := range map[string]struct {
		url        string
		allowQuery bool
	}{
		"http":          {"http://api.x.ai/hook", false},
		"http loopback": {"http://127.0.0.1:8080/hook", false},
		"https private": {"https://10.0.0.5/hook", false},
		"https loop ip": {"https://127.0.0.1/hook", true},
		"https local":   {"https://localhost/hook", true},
		"userinfo":      {"https://user:pass@api.x.ai/hook", true},
		"fragment":      {"https://api.x.ai/hook#frag", true},
		"query banned":  {"https://api.x.ai/hook?secret=1", false},
		"control char":  {"https://api.x.ai/hook\r\n", false},
	} {
		if _, err := ParseWebhookURL(bad.url, bad.allowQuery); !errors.Is(err, ErrInvalidWebhookURL) {
			t.Errorf("%s (%q): err = %v, want ErrInvalidWebhookURL", name, bad.url, err)
		}
	}
}

func TestNewSafeHTTPClientBlocksPrivateDNSAndRedirects(t *testing.T) {
	t.Run("private DNS refused", func(t *testing.T) {
		client := NewSafeHTTPClient(func(context.Context, string) ([]net.IPAddr, error) {
			return []net.IPAddr{{IP: net.ParseIP("10.0.0.1")}}, nil
		}, 5*time.Second)
		req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "https://hooks.example.com/trigger", nil)
		_, err := client.Do(req)
		if err == nil || !strings.Contains(err.Error(), "public addresses") {
			t.Fatalf("err = %v, want public-address refusal", err)
		}
	})

	t.Run("redirects blocked", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://other.example.com/steal", http.StatusFound)
		}))
		defer server.Close()
		client := NewSafeHTTPClient(nil, 5*time.Second)
		client.Transport = server.Client().Transport
		req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, server.URL, nil)
		_, err := client.Do(req)
		if err == nil || !strings.Contains(err.Error(), "redirect") {
			t.Fatalf("err = %v, want redirect refusal", err)
		}
	})
}

func TestRedactionHelpers(t *testing.T) {
	secret := testWhsecSecret(32)
	body := []byte("echoed " + secret + " and suffix " + strings.TrimPrefix(secret, SecretPrefix))
	RedactSecretBytes(body, []byte(secret))
	if strings.Contains(string(body), secret) || strings.Contains(string(body), strings.TrimPrefix(secret, SecretPrefix)) {
		t.Fatalf("secret survived RedactSecretBytes: %q", string(body))
	}

	redacted := RedactError(errors.New("failed sending "+secret), secret)
	if strings.Contains(redacted.Error(), secret) || !strings.Contains(redacted.Error(), "[REDACTED]") {
		t.Fatalf("secret survived RedactError: %v", redacted)
	}
}
