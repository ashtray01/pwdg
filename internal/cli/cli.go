// Package cli implements the pwdg command line interface. It reuses the
// pure generation logic from internal/core and the certificate helpers from
// internal/pkcert, and never touches the network.
package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/ashtray01/pwdg/internal/core"
	"github.com/ashtray01/pwdg/internal/pkcert"
)

// Command line defaults.
const (
	defaultLength  = 12
	defaultCount   = 1
	defaultWords   = 6
	defaultClasses = "upper,lower,digits,special"
	defaultSpecial = "!@#$%^&*()_+-"
	defaultCertCN  = "localhost"
	defaultCertAlg = pkcert.AlgorithmEd25519
	defaultOutDir  = "."

	passphraseSeparator = "-"
)

// Post-quantum output file names. X.509 support for ML-KEM is not
// standardized yet, so the keys are written next to, not inside, cert.pem.
const (
	mlkemDecapsulationFileName = "mlkem-decapsulation.pem"
	mlkemEncapsulationFileName = "mlkem-encapsulation.pem"
)

// stderr is replaceable so tests can keep expected errors out of the test log.
var stderr io.Writer = os.Stderr

// passwordEntry is one element of the --json output array.
type passwordEntry struct {
	Password    string  `json:"password"`
	EntropyBits float64 `json:"entropy_bits"`
}

// Run executes pwdg with the given command line arguments, writing normal
// output to stdout. It returns 0 on success and 2 on invalid input.
func Run(args []string, stdout io.Writer) int {
	fs := flag.NewFlagSet("pwdg", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var (
		length      = fs.Int("length", defaultLength, "password length")
		classes     = fs.String("classes", defaultClasses, "comma-separated character classes: upper,lower,digits,special")
		special     = fs.String("special", defaultSpecial, "special characters")
		count       = fs.Int("count", defaultCount, "number of passwords to generate")
		passphrase  = fs.Bool("passphrase", false, "generate an EFF wordlist passphrase")
		words       = fs.Int("words", defaultWords, "words per passphrase")
		pin         = fs.Int("pin", 0, "generate a numeric PIN of this length (0 = off)")
		asJSON      = fs.Bool("json", false, "print the generated passwords as a JSON array")
		showEntropy = fs.Bool("entropy", false, "print entropy in bits and crack time")
		listPresets = fs.Bool("presets", false, "list available policy presets and exit")
		makeCert    = fs.Bool("cert", false, "generate a self-signed certificate")
		certCN      = fs.String("cert-cn", defaultCertCN, "certificate common name")
		certDays    = fs.Int("cert-days", 0, "certificate validity in days (0 = 365)")
		certAlg     = fs.String("cert-alg", defaultCertAlg, "certificate key algorithm: ed25519 or ecdsa256")
		pq          = fs.Bool("pq", false, "additionally generate an ML-KEM-768 key pair")
		outDir      = fs.String("out", defaultOutDir, "output directory for certificates and keys")
	)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printUsage(fs, stdout)
			return 0
		}
		return fail("%v", err)
	}
	if fs.NArg() > 0 {
		return fail("unexpected argument %q", fs.Arg(0))
	}

	if *listPresets {
		listAvailablePresets(stdout)
		return 0
	}

	if *makeCert || *pq {
		opts := pkcert.CertOptions{
			CommonName: *certCN,
			Days:       *certDays,
			Algorithm:  *certAlg,
		}
		if err := writeCertificateMaterial(stdout, *outDir, opts, *makeCert, *pq); err != nil {
			return fail("%v", err)
		}
		return 0
	}

	if *passphrase && *pin > 0 {
		return fail("--passphrase and --pin are mutually exclusive")
	}
	if *count < 1 {
		return fail("--count must be at least 1")
	}
	if *pin < 0 {
		return fail("--pin must be 0 (off) or a positive number")
	}
	if *passphrase && *words < 1 {
		return fail("--words must be at least 1")
	}

	generate, bits, err := generationPlan(*length, *classes, *special, *passphrase, *words, *pin)
	if err != nil {
		return fail("%v", err)
	}

	entries := make([]passwordEntry, 0, *count)
	for i := 0; i < *count; i++ {
		password, err := generate()
		if err != nil {
			return fail("%v", err)
		}
		entries = append(entries, passwordEntry{Password: password, EntropyBits: bits})
	}

	if *asJSON {
		if err := json.NewEncoder(stdout).Encode(entries); err != nil {
			return fail("write JSON output: %v", err)
		}
	} else {
		for _, entry := range entries {
			fmt.Fprintln(stdout, entry.Password)
		}
		if *showEntropy {
			fmt.Fprintf(stdout, "Entropy: %.1f bits, crack time: %s\n", bits, formatCrackTime(core.CrackTimeSeconds(bits)))
		}
	}
	return 0
}

// generationPlan selects the generator for the requested mode and returns the
// entropy of one generated secret.
func generationPlan(length int, classes, special string, passphrase bool, words, pin int) (func() (string, error), float64, error) {
	switch {
	case passphrase:
		policy := core.PassphrasePolicy{
			Words:      words,
			Separator:  passphraseSeparator,
			Capitalize: true,
		}
		bits := float64(policy.Words) * math.Log2(7776)
		if policy.Capitalize {
			bits += float64(policy.Words)
		}
		return func() (string, error) { return core.Passphrase(policy) }, bits, nil
	case pin > 0:
		bits := float64(pin) * math.Log2(10)
		return func() (string, error) { return core.PIN(pin) }, bits, nil
	default:
		policy, err := policyFromFlags(length, classes, special)
		if err != nil {
			return nil, 0, err
		}
		bits := core.EntropyBits(policy)
		return func() (string, error) { return core.Generate(policy) }, bits, nil
	}
}

// policyFromFlags builds and validates a password policy from CLI flags.
func policyFromFlags(length int, classes, special string) (core.Policy, error) {
	policy := core.DefaultPolicy()
	policy.Length = length
	policy.SpecialChars = special

	enabled, err := parseClasses(classes)
	if err != nil {
		return policy, err
	}
	policy.Enabled = enabled

	if err := policy.Validate(); err != nil {
		return policy, err
	}
	return policy, nil
}

// parseClasses converts the --classes list into enabled classes.
func parseClasses(classes string) (map[core.Class]bool, error) {
	enabled := make(map[core.Class]bool, len(core.AllClasses))
	for _, raw := range strings.Split(classes, ",") {
		name := strings.ToLower(strings.TrimSpace(raw))
		if name == "" {
			continue
		}
		switch name {
		case "upper":
			enabled[core.ClassUpper] = true
		case "lower":
			enabled[core.ClassLower] = true
		case "digits":
			enabled[core.ClassDigits] = true
		case "special":
			enabled[core.ClassSpecial] = true
		default:
			return nil, fmt.Errorf("unknown character class %q (want upper, lower, digits or special)", raw)
		}
	}
	if len(enabled) == 0 {
		return nil, errors.New("select at least one character class")
	}
	return enabled, nil
}

// writeCertificateMaterial writes the requested certificate and/or ML-KEM
// key pair into dir and reports the paths on stdout.
func writeCertificateMaterial(stdout io.Writer, dir string, opts pkcert.CertOptions, withCert, withPQ bool) error {
	if dir == "" {
		dir = defaultOutDir
	}

	if withCert {
		certPEM, keyPEM, err := pkcert.SelfSignedCert(opts)
		if err != nil {
			return err
		}
		certPath, keyPath, err := pkcert.WriteKeyPair(dir, certPEM, keyPEM)
		if err != nil {
			return err
		}
		fmt.Fprintf(stdout, "certificate: %s\n", certPath)
		fmt.Fprintf(stdout, "key: %s\n", keyPath)
	}

	if withPQ {
		decapsulationPEM, encapsulationPEM, err := pkcert.MLKEMKeyPair()
		if err != nil {
			return err
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create output directory %q: %w", dir, err)
		}
		decapsulationPath := filepath.Join(dir, mlkemDecapsulationFileName)
		encapsulationPath := filepath.Join(dir, mlkemEncapsulationFileName)
		if err := os.WriteFile(decapsulationPath, decapsulationPEM, 0o600); err != nil {
			return fmt.Errorf("write ML-KEM-768 decapsulation key %q: %w", decapsulationPath, err)
		}
		if err := os.WriteFile(encapsulationPath, encapsulationPEM, 0o644); err != nil {
			return fmt.Errorf("write ML-KEM-768 encapsulation key %q: %w", encapsulationPath, err)
		}
		fmt.Fprintf(stdout, "ML-KEM-768 decapsulation key: %s\n", decapsulationPath)
		fmt.Fprintf(stdout, "ML-KEM-768 encapsulation key: %s\n", encapsulationPath)
	}
	return nil
}

// listAvailablePresets prints the built-in policy presets.
func listAvailablePresets(stdout io.Writer) {
	for _, preset := range core.Presets {
		name := preset.Name
		if name == "" {
			name = preset.ID
		}
		if preset.Description == "" {
			fmt.Fprintln(stdout, name)
			continue
		}
		fmt.Fprintf(stdout, "%s - %s\n", name, preset.Description)
	}
}

// formatCrackTime renders a duration in seconds using a readable unit.
func formatCrackTime(seconds float64) string {
	if math.IsInf(seconds, 1) {
		return "practically forever"
	}
	if math.IsNaN(seconds) || seconds < 0 {
		return "unknown"
	}
	if seconds < 1 {
		return fmt.Sprintf("%.2g seconds", seconds)
	}

	units := []struct {
		name    string
		seconds float64
	}{
		{name: "years", seconds: 365.25 * 24 * 60 * 60},
		{name: "days", seconds: 24 * 60 * 60},
		{name: "hours", seconds: 60 * 60},
		{name: "minutes", seconds: 60},
		{name: "seconds", seconds: 1},
	}
	for _, unit := range units {
		if seconds < unit.seconds {
			continue
		}
		value := seconds / unit.seconds
		switch {
		case value >= 1e6:
			return fmt.Sprintf("%.2e %s", value, unit.name)
		case value >= 10:
			return fmt.Sprintf("%.0f %s", value, unit.name)
		default:
			return fmt.Sprintf("%.1f %s", value, unit.name)
		}
	}
	return fmt.Sprintf("%.2e seconds", seconds)
}

// printUsage writes a short usage summary and the flag defaults to stdout.
func printUsage(fs *flag.FlagSet, stdout io.Writer) {
	fmt.Fprintln(stdout, "Usage: pwdg [flags]")
	fmt.Fprintln(stdout, "Generate passwords, passphrases, PINs, certificates or ML-KEM key pairs.")
	fmt.Fprintln(stdout, "Flags:")
	fs.SetOutput(stdout)
	fs.PrintDefaults()
}

// fail reports an invalid input on stderr and returns exit code 2.
func fail(format string, args ...any) int {
	fmt.Fprintf(stderr, "pwdg: %s\n", fmt.Sprintf(format, args...))
	return 2
}
