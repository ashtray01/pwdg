// Package pkcert creates self-signed X.509 certificates and post-quantum
// ML-KEM key material for the pwdg Tools menu. It uses only the standard
// library and never touches the network.
package pkcert

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"strings"
	"time"
)

// Supported key algorithms.
const (
	AlgorithmEd25519  = "ed25519"
	AlgorithmECDSA256 = "ecdsa256"
)

// Certificate validity bounds in days.
const (
	DefaultDays = 365
	MinDays     = 1
	MaxDays     = 3650
)

// CertOptions describes a self-signed certificate request.
type CertOptions struct {
	CommonName   string
	Organization string
	Days         int
	// Algorithm is either AlgorithmEd25519 (the default when empty) or
	// AlgorithmECDSA256.
	Algorithm string
	DNSNames  []string
}

// SelfSignedCert creates a self-signed X.509 certificate and its PKCS#8
// private key, both PEM encoded.
//
// The certificate is a CA (IsCA is true) usable for server authentication.
// Its subject alternative names are DNSNames plus CommonName when CommonName
// looks like a hostname. Days defaults to DefaultDays when zero and must
// otherwise be between MinDays and MaxDays.
func SelfSignedCert(opts CertOptions) (certPEM, keyPEM []byte, err error) {
	days := opts.Days
	if days == 0 {
		days = DefaultDays
	}
	if days < MinDays || days > MaxDays {
		return nil, nil, fmt.Errorf("pkcert: certificate validity must be between %d and %d days, got %d", MinDays, MaxDays, days)
	}

	algorithm := strings.ToLower(strings.TrimSpace(opts.Algorithm))
	if algorithm == "" {
		algorithm = AlgorithmEd25519
	}
	priv, err := generateKey(algorithm)
	if err != nil {
		return nil, nil, err
	}

	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, nil, fmt.Errorf("pkcert: generate serial number: %w", err)
	}
	serial.Add(serial, big.NewInt(1))

	commonName := strings.TrimSpace(opts.CommonName)
	subject := pkix.Name{CommonName: commonName}
	if org := strings.TrimSpace(opts.Organization); org != "" {
		subject.Organization = []string{org}
	}

	notBefore := time.Now().UTC().Add(-time.Minute)
	template := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               subject,
		NotBefore:             notBefore,
		NotAfter:              notBefore.AddDate(0, 0, days),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
		DNSNames:              subjectAltNames(opts.DNSNames, commonName),
	}

	der, err := x509.CreateCertificate(rand.Reader, template, template, priv.Public(), priv)
	if err != nil {
		return nil, nil, fmt.Errorf("pkcert: create certificate: %w", err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return nil, nil, fmt.Errorf("pkcert: marshal private key: %w", err)
	}

	certPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM = pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})
	return certPEM, keyPEM, nil
}

// generateKey returns a new private key for the normalized algorithm name.
func generateKey(algorithm string) (crypto.Signer, error) {
	switch algorithm {
	case AlgorithmEd25519:
		_, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return nil, fmt.Errorf("pkcert: generate ed25519 key: %w", err)
		}
		return priv, nil
	case AlgorithmECDSA256:
		priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			return nil, fmt.Errorf("pkcert: generate ecdsa P-256 key: %w", err)
		}
		return priv, nil
	default:
		return nil, fmt.Errorf("pkcert: unsupported algorithm %q (want %q or %q)", algorithm, AlgorithmEd25519, AlgorithmECDSA256)
	}
}

// subjectAltNames merges the explicit DNS names with the common name when the
// latter looks like a hostname, dropping blanks and case-insensitive
// duplicates while preserving input order.
func subjectAltNames(names []string, commonName string) []string {
	seen := make(map[string]bool, len(names)+1)
	out := make([]string, 0, len(names)+1)
	add := func(name string) {
		name = strings.TrimSpace(name)
		name = strings.TrimSuffix(name, ".")
		if name == "" {
			return
		}
		key := strings.ToLower(name)
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, name)
	}
	for _, name := range names {
		add(name)
	}
	if looksLikeHostname(commonName) {
		add(commonName)
	}
	return out
}

// looksLikeHostname reports whether s has the shape of a DNS hostname.
func looksLikeHostname(s string) bool {
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, ".")
	if s == "" || len(s) > 253 {
		return false
	}
	for _, label := range strings.Split(s, ".") {
		if label == "" || len(label) > 63 {
			return false
		}
		if label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for i := 0; i < len(label); i++ {
			c := label[i]
			if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' {
				continue
			}
			return false
		}
	}
	return true
}
