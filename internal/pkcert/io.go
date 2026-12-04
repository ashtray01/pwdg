package pkcert

import (
	"fmt"
	"os"
	"path/filepath"
)

// File names written by WriteKeyPair.
const (
	CertFileName = "cert.pem"
	KeyFileName  = "key.pem"
)

// WriteKeyPair writes certPEM as cert.pem and keyPEM as key.pem inside dir,
// creating dir when needed. The key file is created with mode 0o600 and the
// certificate with mode 0o644, which matters on platforms that honor Unix
// permissions; Windows protects the files through its own ACLs.
func WriteKeyPair(dir string, certPEM, keyPEM []byte) (certPath, keyPath string, err error) {
	if dir == "" {
		dir = "."
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", fmt.Errorf("pkcert: create output directory %q: %w", dir, err)
	}

	certPath = filepath.Join(dir, CertFileName)
	keyPath = filepath.Join(dir, KeyFileName)
	if err := os.WriteFile(certPath, certPEM, 0o644); err != nil {
		return "", "", fmt.Errorf("pkcert: write certificate %q: %w", certPath, err)
	}
	if err := os.Chmod(certPath, 0o644); err != nil {
		return certPath, "", fmt.Errorf("pkcert: set certificate permissions on %q: %w", certPath, err)
	}
	if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
		return certPath, "", fmt.Errorf("pkcert: write private key %q: %w", keyPath, err)
	}
	if err := os.Chmod(keyPath, 0o600); err != nil {
		return certPath, keyPath, fmt.Errorf("pkcert: set private key permissions on %q: %w", keyPath, err)
	}
	return certPath, keyPath, nil
}
