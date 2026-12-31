package config

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const maxPublicTLSCABytes = 1 << 20 // 1 MiB

// PublicTLSConfig builds and validates the opt-in TLS/mTLS configuration for
// the public gRPC server. When all three TLS fields are empty, it returns
// (nil, nil) so the server preserves its plain loopback default. Any partial
// or invalid configuration fails closed.
func (c Config) PublicTLSConfig() (*tls.Config, error) {
	return BuildPublicTLSConfig(c.PublicTLSCertFile, c.PublicTLSKeyFile, c.PublicTLSClientCAFile)
}

// BuildPublicTLSConfig validates public TLS/mTLS settings and loads the
// certificate/key pair (plus optional client CA bundle for mTLS). It touches
// no files on disk when all three paths are empty.
func BuildPublicTLSConfig(certFile, keyFile, clientCAFile string) (*tls.Config, error) {
	if certFile == "" && keyFile == "" && clientCAFile == "" {
		return nil, nil
	}
	if certFile == "" {
		return nil, fmt.Errorf("TURING_PUBLIC_TLS_CERT_FILE must be set when enabling public TLS")
	}
	if keyFile == "" {
		return nil, fmt.Errorf("TURING_PUBLIC_TLS_KEY_FILE must be set when enabling public TLS")
	}
	for _, item := range []struct {
		name string
		path string
	}{
		{"TURING_PUBLIC_TLS_CERT_FILE", certFile},
		{"TURING_PUBLIC_TLS_KEY_FILE", keyFile},
		{"TURING_PUBLIC_TLS_CLIENT_CA_FILE", clientCAFile},
	} {
		if item.path == "" {
			continue
		}
		if !filepath.IsAbs(item.path) || filepath.Clean(item.path) != item.path {
			return nil, fmt.Errorf("%s must be a clean absolute path", item.name)
		}
	}

	certificate, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, fmt.Errorf("invalid public TLS certificate/key pair (TURING_PUBLIC_TLS_CERT_FILE / TURING_PUBLIC_TLS_KEY_FILE): %w", err)
	}
	if len(certificate.Certificate) == 0 {
		return nil, fmt.Errorf("TURING_PUBLIC_TLS_CERT_FILE contains no certificate")
	}
	leaf, err := x509.ParseCertificate(certificate.Certificate[0])
	if err != nil {
		return nil, fmt.Errorf("parse TURING_PUBLIC_TLS_CERT_FILE leaf certificate: %w", err)
	}
	now := time.Now().UTC()
	if now.Before(leaf.NotBefore) {
		return nil, fmt.Errorf("TURING_PUBLIC_TLS_CERT_FILE certificate is not yet valid")
	}
	if now.After(leaf.NotAfter) {
		return nil, fmt.Errorf("TURING_PUBLIC_TLS_CERT_FILE certificate has expired")
	}

	tlsCfg := &tls.Config{
		MinVersion:   tls.VersionTLS13,
		Certificates: []tls.Certificate{certificate},
		ClientAuth:   tls.NoClientCert,
	}

	if clientCAFile != "" {
		info, err := os.Stat(clientCAFile)
		if err != nil {
			return nil, fmt.Errorf("stat TURING_PUBLIC_TLS_CLIENT_CA_FILE: %w", err)
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("TURING_PUBLIC_TLS_CLIENT_CA_FILE must be a regular file")
		}
		if info.Size() > maxPublicTLSCABytes {
			return nil, fmt.Errorf("TURING_PUBLIC_TLS_CLIENT_CA_FILE exceeds %d bytes", maxPublicTLSCABytes)
		}
		caPEM, err := os.ReadFile(clientCAFile)
		if err != nil {
			return nil, fmt.Errorf("read TURING_PUBLIC_TLS_CLIENT_CA_FILE: %w", err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(caPEM) {
			return nil, fmt.Errorf("TURING_PUBLIC_TLS_CLIENT_CA_FILE contains no valid PEM CA certificates")
		}
		tlsCfg.ClientCAs = pool
		tlsCfg.ClientAuth = tls.RequireAndVerifyClientCert
	}

	return tlsCfg, nil
}
