package config

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeTestCertPair(t *testing.T, dir, prefix string, notBefore, notAfter time.Time, isCA bool) (string, string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: prefix},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
		IsCA:                  isCA,
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1")},
		DNSNames:              []string{"localhost"},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	certPath := filepath.Join(dir, prefix+".crt")
	keyPath := filepath.Join(dir, prefix+".key")
	if err := os.WriteFile(certPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyPath, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0o600); err != nil {
		t.Fatal(err)
	}
	return certPath, keyPath
}

func TestLoadFromMapValidatesPublicTLSConfigurationFailClosed(t *testing.T) {
	dir := t.TempDir()
	now := time.Now().UTC()
	certPath, keyPath := writeTestCertPair(t, dir, "server", now.Add(-time.Hour), now.Add(time.Hour), false)
	otherCert, otherKey := writeTestCertPair(t, dir, "other", now.Add(-time.Hour), now.Add(time.Hour), false)
	caPath, _ := writeTestCertPair(t, dir, "ca", now.Add(-time.Hour), now.Add(time.Hour), true)
	expiredCert, expiredKey := writeTestCertPair(t, dir, "expired", now.Add(-2*time.Hour), now.Add(-time.Hour), false)
	badCAPath := filepath.Join(dir, "bad-ca.pem")
	if err := os.WriteFile(badCAPath, []byte("not-a-pem-cert"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Default unset preserves plain loopback mode.
	cfg, err := LoadFromMap(requiredEnv())
	if err != nil {
		t.Fatalf("default LoadFromMap: %v", err)
	}
	if tlsCfg, err := cfg.PublicTLSConfig(); err != nil || tlsCfg != nil {
		t.Fatalf("default PublicTLSConfig = %v, %v; want nil, nil", tlsCfg, err)
	}

	// Valid TLS (without client CA) produces TLS 1.3 with NoClientCert.
	envTLS := requiredEnv()
	envTLS["TURING_PUBLIC_TLS_CERT_FILE"] = certPath
	envTLS["TURING_PUBLIC_TLS_KEY_FILE"] = keyPath
	cfg, err = LoadFromMap(envTLS)
	if err != nil {
		t.Fatalf("valid TLS LoadFromMap: %v", err)
	}
	tlsCfg, err := cfg.PublicTLSConfig()
	if err != nil || tlsCfg == nil || tlsCfg.MinVersion != tls.VersionTLS13 || tlsCfg.ClientAuth != tls.NoClientCert {
		t.Fatalf("valid TLS config = %+v, err = %v", tlsCfg, err)
	}

	// Valid mTLS (with client CA) requires and verifies client certificates.
	envMTLS := requiredEnv()
	envMTLS["TURING_PUBLIC_TLS_CERT_FILE"] = certPath
	envMTLS["TURING_PUBLIC_TLS_KEY_FILE"] = keyPath
	envMTLS["TURING_PUBLIC_TLS_CLIENT_CA_FILE"] = caPath
	cfg, err = LoadFromMap(envMTLS)
	if err != nil {
		t.Fatalf("valid mTLS LoadFromMap: %v", err)
	}
	tlsCfg, err = cfg.PublicTLSConfig()
	if err != nil || tlsCfg == nil || tlsCfg.ClientAuth != tls.RequireAndVerifyClientCert || tlsCfg.ClientCAs == nil {
		t.Fatalf("valid mTLS config = %+v, err = %v", tlsCfg, err)
	}

	// Refusal matrix: partial, relative, mismatched, expired, invalid CA.
	for _, tc := range []struct {
		name      string
		overrides map[string]string
		wantSub   string
	}{
		{
			name:      "cert without key",
			overrides: map[string]string{"TURING_PUBLIC_TLS_CERT_FILE": certPath},
			wantSub:   "TURING_PUBLIC_TLS_KEY_FILE",
		},
		{
			name:      "key without cert",
			overrides: map[string]string{"TURING_PUBLIC_TLS_KEY_FILE": keyPath},
			wantSub:   "TURING_PUBLIC_TLS_CERT_FILE",
		},
		{
			name:      "client CA without cert and key",
			overrides: map[string]string{"TURING_PUBLIC_TLS_CLIENT_CA_FILE": caPath},
			wantSub:   "TURING_PUBLIC_TLS_CERT_FILE",
		},
		{
			name: "relative path",
			overrides: map[string]string{
				"TURING_PUBLIC_TLS_CERT_FILE": "relative/server.crt",
				"TURING_PUBLIC_TLS_KEY_FILE":  keyPath,
			},
			wantSub: "TURING_PUBLIC_TLS_CERT_FILE",
		},
		{
			name: "mismatched cert and key",
			overrides: map[string]string{
				"TURING_PUBLIC_TLS_CERT_FILE": otherCert,
				"TURING_PUBLIC_TLS_KEY_FILE":  keyPath,
			},
			wantSub: "TURING_PUBLIC_TLS_CERT_FILE",
		},
		{
			name: "mismatched key",
			overrides: map[string]string{
				"TURING_PUBLIC_TLS_CERT_FILE": certPath,
				"TURING_PUBLIC_TLS_KEY_FILE":  otherKey,
			},
			wantSub: "TURING_PUBLIC_TLS_KEY_FILE",
		},
		{
			name: "expired leaf cert",
			overrides: map[string]string{
				"TURING_PUBLIC_TLS_CERT_FILE": expiredCert,
				"TURING_PUBLIC_TLS_KEY_FILE":  expiredKey,
			},
			wantSub: "expired",
		},
		{
			name: "invalid client CA PEM",
			overrides: map[string]string{
				"TURING_PUBLIC_TLS_CERT_FILE":      certPath,
				"TURING_PUBLIC_TLS_KEY_FILE":       keyPath,
				"TURING_PUBLIC_TLS_CLIENT_CA_FILE": badCAPath,
			},
			wantSub: "TURING_PUBLIC_TLS_CLIENT_CA_FILE",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := requiredEnv()
			for k, v := range tc.overrides {
				env[k] = v
			}
			if _, err := LoadFromMap(env); err == nil || !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("LoadFromMap(%s) err = %v, want substring %q", tc.name, err, tc.wantSub)
			}
		})
	}
}
