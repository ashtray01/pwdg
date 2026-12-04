package pkcert

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/mlkem"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func decodePEMBlock(t *testing.T, data []byte, wantType string) []byte {
	t.Helper()
	block, rest := pem.Decode(data)
	if block == nil {
		t.Fatalf("no PEM block found in %q", data)
	}
	if len(bytes.TrimSpace(rest)) != 0 {
		t.Fatalf("unexpected trailing data after %s PEM block: %q", wantType, rest)
	}
	if block.Type != wantType {
		t.Fatalf("PEM type = %q, want %q", block.Type, wantType)
	}
	return block.Bytes
}

func parseCertPEM(t *testing.T, certPEM []byte) *x509.Certificate {
	t.Helper()
	der := decodePEMBlock(t, certPEM, "CERTIFICATE")
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("x509.ParseCertificate: %v", err)
	}
	return cert
}

func TestSelfSignedCertEd25519(t *testing.T) {
	const days = 30
	certPEM, keyPEM, err := SelfSignedCert(CertOptions{
		CommonName:   "pwdg.local",
		Organization: "pwdg",
		Days:         days,
		Algorithm:    "ed25519",
		DNSNames:     []string{"www.pwdg.local"},
	})
	if err != nil {
		t.Fatalf("SelfSignedCert: %v", err)
	}

	cert := parseCertPEM(t, certPEM)
	if cert.Subject.CommonName != "pwdg.local" {
		t.Errorf("CommonName = %q, want %q", cert.Subject.CommonName, "pwdg.local")
	}
	if want := []string{"pwdg"}; !reflect.DeepEqual(cert.Subject.Organization, want) {
		t.Errorf("Organization = %v, want %v", cert.Subject.Organization, want)
	}
	if !cert.IsCA || !cert.BasicConstraintsValid {
		t.Errorf("IsCA = %v, BasicConstraintsValid = %v, want both true", cert.IsCA, cert.BasicConstraintsValid)
	}
	if cert.KeyUsage&x509.KeyUsageDigitalSignature == 0 {
		t.Error("KeyUsage is missing KeyUsageDigitalSignature")
	}
	if cert.KeyUsage&x509.KeyUsageCertSign == 0 {
		t.Error("KeyUsage is missing KeyUsageCertSign")
	}
	if !containsExtKeyUsage(cert.ExtKeyUsage, x509.ExtKeyUsageServerAuth) {
		t.Errorf("ExtKeyUsage = %v, want server auth", cert.ExtKeyUsage)
	}
	wantSANs := []string{"www.pwdg.local", "pwdg.local"}
	if !reflect.DeepEqual(cert.DNSNames, wantSANs) {
		t.Errorf("DNSNames = %v, want %v", cert.DNSNames, wantSANs)
	}

	validity := cert.NotAfter.Sub(cert.NotBefore)
	if validity < days*24*time.Hour-time.Minute || validity > days*24*time.Hour+time.Minute {
		t.Errorf("validity = %v, want about %d days", validity, days)
	}
	if remaining := time.Until(cert.NotAfter); remaining < (days-1)*24*time.Hour || remaining > (days+1)*24*time.Hour {
		t.Errorf("NotAfter is %v from now, want about %d days", remaining, days)
	}

	keyDER := decodePEMBlock(t, keyPEM, "PRIVATE KEY")
	parsedKey, err := x509.ParsePKCS8PrivateKey(keyDER)
	if err != nil {
		t.Fatalf("x509.ParsePKCS8PrivateKey: %v", err)
	}
	priv, ok := parsedKey.(ed25519.PrivateKey)
	if !ok {
		t.Fatalf("private key type = %T, want ed25519.PrivateKey", parsedKey)
	}
	pub, ok := cert.PublicKey.(ed25519.PublicKey)
	if !ok {
		t.Fatalf("certificate public key type = %T, want ed25519.PublicKey", cert.PublicKey)
	}
	if !bytes.Equal(pub, priv.Public().(ed25519.PublicKey)) {
		t.Error("certificate public key does not match the private key")
	}
	if err := cert.CheckSignatureFrom(cert); err != nil {
		t.Errorf("CheckSignatureFrom(cert) = %v, want nil", err)
	}
}

func TestSelfSignedCertECDSA(t *testing.T) {
	certPEM, keyPEM, err := SelfSignedCert(CertOptions{
		CommonName: "ecdsa.example",
		Days:       7,
		Algorithm:  "ecdsa256",
	})
	if err != nil {
		t.Fatalf("SelfSignedCert: %v", err)
	}

	cert := parseCertPEM(t, certPEM)
	if cert.Subject.CommonName != "ecdsa.example" {
		t.Errorf("CommonName = %q, want %q", cert.Subject.CommonName, "ecdsa.example")
	}
	if want := []string{"ecdsa.example"}; !reflect.DeepEqual(cert.DNSNames, want) {
		t.Errorf("DNSNames = %v, want %v", cert.DNSNames, want)
	}

	keyDER := decodePEMBlock(t, keyPEM, "PRIVATE KEY")
	parsedKey, err := x509.ParsePKCS8PrivateKey(keyDER)
	if err != nil {
		t.Fatalf("x509.ParsePKCS8PrivateKey: %v", err)
	}
	priv, ok := parsedKey.(*ecdsa.PrivateKey)
	if !ok {
		t.Fatalf("private key type = %T, want *ecdsa.PrivateKey", parsedKey)
	}
	if priv.Curve != elliptic.P256() {
		t.Errorf("curve = %v, want P-256", priv.Curve.Params().Name)
	}
	pub, ok := cert.PublicKey.(*ecdsa.PublicKey)
	if !ok {
		t.Fatalf("certificate public key type = %T, want *ecdsa.PublicKey", cert.PublicKey)
	}
	if pub.X.Cmp(priv.PublicKey.X) != 0 || pub.Y.Cmp(priv.PublicKey.Y) != 0 {
		t.Error("certificate public key does not match the private key")
	}
	if err := cert.CheckSignatureFrom(cert); err != nil {
		t.Errorf("CheckSignatureFrom(cert) = %v, want nil", err)
	}
}

func TestSelfSignedCertDefaults(t *testing.T) {
	certPEM, keyPEM, err := SelfSignedCert(CertOptions{CommonName: "defaults.local"})
	if err != nil {
		t.Fatalf("SelfSignedCert: %v", err)
	}
	cert := parseCertPEM(t, certPEM)
	validity := cert.NotAfter.Sub(cert.NotBefore)
	if validity < DefaultDays*24*time.Hour-time.Minute || validity > DefaultDays*24*time.Hour+time.Minute {
		t.Errorf("default validity = %v, want about %d days", validity, DefaultDays)
	}

	parsedKey, err := x509.ParsePKCS8PrivateKey(decodePEMBlock(t, keyPEM, "PRIVATE KEY"))
	if err != nil {
		t.Fatalf("x509.ParsePKCS8PrivateKey: %v", err)
	}
	if _, ok := parsedKey.(ed25519.PrivateKey); !ok {
		t.Fatalf("default key type = %T, want ed25519.PrivateKey", parsedKey)
	}
}

func TestSelfSignedCertValidation(t *testing.T) {
	cases := []struct {
		name string
		opts CertOptions
	}{
		{name: "negative days", opts: CertOptions{CommonName: "x.local", Days: -1}},
		{name: "too many days", opts: CertOptions{CommonName: "x.local", Days: MaxDays + 1}},
		{name: "unknown algorithm", opts: CertOptions{CommonName: "x.local", Days: 1, Algorithm: "rsa"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			certPEM, keyPEM, err := SelfSignedCert(tc.opts)
			if err == nil {
				t.Fatalf("SelfSignedCert(%+v) succeeded, want an error", tc.opts)
			}
			if certPEM != nil || keyPEM != nil {
				t.Errorf("certPEM or keyPEM is non-nil on error")
			}
		})
	}
}

func TestMLKEMKeyPair(t *testing.T) {
	decPEM, encPEM, err := MLKEMKeyPair()
	if err != nil {
		t.Fatalf("MLKEMKeyPair: %v", err)
	}
	if len(decPEM) == 0 || len(encPEM) == 0 {
		t.Fatal("MLKEMKeyPair returned empty PEM data")
	}

	decRaw := decodePEMBlock(t, decPEM, MLKEMDecapsulationPEMType)
	encRaw := decodePEMBlock(t, encPEM, MLKEMEncapsulationPEMType)
	dec, err := mlkem.NewDecapsulationKey768(decRaw)
	if err != nil {
		t.Fatalf("mlkem.NewDecapsulationKey768: %v", err)
	}
	enc, err := mlkem.NewEncapsulationKey768(encRaw)
	if err != nil {
		t.Fatalf("mlkem.NewEncapsulationKey768: %v", err)
	}

	sharedEnc, ciphertext := enc.Encapsulate()
	sharedDec, err := dec.Decapsulate(ciphertext)
	if err != nil {
		t.Fatalf("Decapsulate: %v", err)
	}
	if !bytes.Equal(sharedEnc, sharedDec) {
		t.Error("encapsulated and decapsulated shared keys differ")
	}
}

func TestWriteKeyPair(t *testing.T) {
	certPEM, keyPEM, err := SelfSignedCert(CertOptions{CommonName: "io.local", Days: 1})
	if err != nil {
		t.Fatalf("SelfSignedCert: %v", err)
	}

	dir := filepath.Join(t.TempDir(), "certs")
	certPath, keyPath, err := WriteKeyPair(dir, certPEM, keyPEM)
	if err != nil {
		t.Fatalf("WriteKeyPair: %v", err)
	}
	if want := filepath.Join(dir, CertFileName); certPath != want {
		t.Errorf("certPath = %q, want %q", certPath, want)
	}
	if want := filepath.Join(dir, KeyFileName); keyPath != want {
		t.Errorf("keyPath = %q, want %q", keyPath, want)
	}

	gotCert, err := os.ReadFile(certPath)
	if err != nil {
		t.Fatalf("read certificate: %v", err)
	}
	if !bytes.Equal(gotCert, certPEM) {
		t.Error("certificate bytes changed during the round trip")
	}
	gotKey, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatalf("read private key: %v", err)
	}
	if !bytes.Equal(gotKey, keyPEM) {
		t.Error("private key bytes changed during the round trip")
	}

	if runtime.GOOS != "windows" {
		info, err := os.Stat(keyPath)
		if err != nil {
			t.Fatalf("stat private key: %v", err)
		}
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Errorf("private key mode = %o, want 600", perm)
		}
	}
}

func containsExtKeyUsage(usages []x509.ExtKeyUsage, want x509.ExtKeyUsage) bool {
	for _, usage := range usages {
		if usage == want {
			return true
		}
	}
	return false
}
