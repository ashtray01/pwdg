package cli

import (
	"bytes"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/ashtray01/pwdg/internal/pkcert"
)

func runCLI(t *testing.T, args ...string) (string, int) {
	t.Helper()
	var stdout bytes.Buffer
	code := Run(args, &stdout)
	return stdout.String(), code
}

func outputLines(output string) []string {
	output = strings.TrimSuffix(output, "\n")
	if output == "" {
		return nil
	}
	return strings.Split(output, "\n")
}

func TestRunGeneration(t *testing.T) {
	cases := []struct {
		name  string
		args  []string
		check func(t *testing.T, stdout string)
	}{
		{
			name: "default generation has length 12",
			check: func(t *testing.T, stdout string) {
				lines := outputLines(stdout)
				if len(lines) != 1 {
					t.Fatalf("got %d output lines, want 1: %q", len(lines), stdout)
				}
				if got := utf8.RuneCountInString(lines[0]); got != 12 {
					t.Errorf("password length = %d, want 12: %q", got, lines[0])
				}
			},
		},
		{
			name: "length 20",
			args: []string{"--length", "20"},
			check: func(t *testing.T, stdout string) {
				lines := outputLines(stdout)
				if len(lines) != 1 {
					t.Fatalf("got %d output lines, want 1: %q", len(lines), stdout)
				}
				if got := utf8.RuneCountInString(lines[0]); got != 20 {
					t.Errorf("password length = %d, want 20: %q", got, lines[0])
				}
			},
		},
		{
			name: "count 3 prints three lines",
			args: []string{"--count", "3"},
			check: func(t *testing.T, stdout string) {
				lines := outputLines(stdout)
				if len(lines) != 3 {
					t.Fatalf("got %d output lines, want 3: %q", len(lines), stdout)
				}
				for i, line := range lines {
					if line == "" {
						t.Errorf("line %d is empty", i+1)
					}
				}
			},
		},
		{
			name: "json is a valid array",
			args: []string{"--json"},
			check: func(t *testing.T, stdout string) {
				if trimmed := strings.TrimSpace(stdout); !strings.HasPrefix(trimmed, "[") {
					t.Fatalf("JSON output is not an array: %q", stdout)
				}
				var entries []passwordEntry
				if err := json.Unmarshal([]byte(stdout), &entries); err != nil {
					t.Fatalf("json.Unmarshal(%q): %v", stdout, err)
				}
				if len(entries) != 1 {
					t.Fatalf("got %d JSON entries, want 1: %q", len(entries), stdout)
				}
				if got := utf8.RuneCountInString(entries[0].Password); got != 12 {
					t.Errorf("JSON password length = %d, want 12", got)
				}
				if entries[0].EntropyBits <= 0 {
					t.Errorf("entropy_bits = %v, want a positive number", entries[0].EntropyBits)
				}
			},
		},
		{
			name: "pin 6 returns six digits",
			args: []string{"--pin", "6"},
			check: func(t *testing.T, stdout string) {
				lines := outputLines(stdout)
				if len(lines) != 1 {
					t.Fatalf("got %d output lines, want 1: %q", len(lines), stdout)
				}
				if len(lines[0]) != 6 {
					t.Fatalf("PIN = %q, want 6 digits", lines[0])
				}
				for _, r := range lines[0] {
					if r < '0' || r > '9' {
						t.Fatalf("PIN = %q, want only digits", lines[0])
					}
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stdout, code := runCLI(t, tc.args...)
			if code != 0 {
				t.Fatalf("Run(%v) = %d, want 0; stdout = %q", tc.args, code, stdout)
			}
			tc.check(t, stdout)
		})
	}
}

func TestRunInvalidInput(t *testing.T) {
	oldStderr := stderr
	var errOutput bytes.Buffer
	stderr = &errOutput
	defer func() { stderr = oldStderr }()

	cases := []struct {
		name string
		args []string
	}{
		{name: "length 3 cannot fit every class", args: []string{"--length", "3"}},
		{name: "count zero", args: []string{"--count", "0"}},
		{name: "unknown class", args: []string{"--classes", "upper,emoji"}},
		{name: "no classes", args: []string{"--classes", " , "}},
		{name: "negative pin", args: []string{"--pin", "-1"}},
		{name: "passphrase and pin together", args: []string{"--passphrase", "--pin", "6"}},
		{name: "unknown flag", args: []string{"--no-such-flag"}},
		{name: "positional argument", args: []string{"unexpected"}},
		{name: "cert days out of range", args: []string{"--cert", "--cert-days", "4000", "--out", t.TempDir()}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			errOutput.Reset()
			stdout, code := runCLI(t, tc.args...)
			if code != 2 {
				t.Fatalf("Run(%v) = %d, want 2; stdout = %q", tc.args, code, stdout)
			}
			if !strings.Contains(errOutput.String(), "pwdg:") {
				t.Errorf("stderr = %q, want a message prefixed with %q", errOutput.String(), "pwdg:")
			}
		})
	}
}

func TestRunCertMaterial(t *testing.T) {
	dir := t.TempDir()
	stdout, code := runCLI(t,
		"--cert",
		"--pq",
		"--cert-cn", "cli.local",
		"--cert-days", "1",
		"--out", dir,
	)
	if code != 0 {
		t.Fatalf("Run(--cert --pq) = %d, want 0; stdout = %q", code, stdout)
	}

	certData, err := os.ReadFile(filepath.Join(dir, pkcert.CertFileName))
	if err != nil {
		t.Fatalf("read cert.pem: %v", err)
	}
	block, _ := pem.Decode(certData)
	if block == nil || block.Type != "CERTIFICATE" {
		t.Fatalf("cert.pem has no CERTIFICATE block")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatalf("x509.ParseCertificate: %v", err)
	}
	if cert.Subject.CommonName != "cli.local" {
		t.Errorf("CommonName = %q, want %q", cert.Subject.CommonName, "cli.local")
	}
	if !cert.IsCA {
		t.Error("certificate IsCA = false, want true")
	}
	if len(cert.DNSNames) != 1 || cert.DNSNames[0] != "cli.local" {
		t.Errorf("DNSNames = %v, want [cli.local]", cert.DNSNames)
	}

	keyData, err := os.ReadFile(filepath.Join(dir, pkcert.KeyFileName))
	if err != nil {
		t.Fatalf("read key.pem: %v", err)
	}
	if len(keyData) == 0 {
		t.Error("key.pem is empty")
	}

	for _, name := range []string{mlkemDecapsulationFileName, mlkemEncapsulationFileName} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if block, _ := pem.Decode(data); block == nil {
			t.Errorf("%s has no PEM block", name)
		}
	}
	if !strings.Contains(stdout, "certificate:") {
		t.Errorf("stdout = %q, want a certificate path line", stdout)
	}
}

func TestRunPresets(t *testing.T) {
	stdout, code := runCLI(t, "--presets")
	if code != 0 {
		t.Fatalf("Run(--presets) = %d, want 0", code)
	}
	if strings.TrimSpace(stdout) == "" {
		t.Fatal("Run(--presets) printed nothing")
	}
}
