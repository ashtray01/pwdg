package core

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// makePolicy builds a test policy: the product default special set is used
// and classes are enabled as given.
func makePolicy(length int, excludeLookalikes bool, classes ...Class) Policy {
	enabled := make(map[Class]bool, len(classes))
	for _, class := range classes {
		enabled[class] = true
	}
	return Policy{
		Length:            length,
		Enabled:           enabled,
		SpecialChars:      defaultSpecialChars,
		ExcludeLookalikes: excludeLookalikes,
	}
}

func mustGenerate(t *testing.T, p Policy) string {
	t.Helper()
	password, err := Generate(p)
	if err != nil {
		t.Fatalf("Generate(%+v): %v", p, err)
	}
	return password
}

// checkPassword asserts the invariants every generated password must satisfy.
func checkPassword(t *testing.T, p Policy, password string) {
	t.Helper()

	if got := utf8.RuneCountInString(password); got != p.Length {
		t.Fatalf("password %q has %d runes, want %d", password, got, p.Length)
	}

	pool := p.Pool()
	for _, r := range password {
		if !strings.ContainsRune(pool, r) {
			t.Fatalf("password %q contains %q outside the enabled alphabet %q", password, r, pool)
		}
	}

	for _, class := range p.EnabledClasses() {
		alphabet := p.Alphabet(class)
		found := false
		for _, r := range password {
			if strings.ContainsRune(alphabet, r) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("password %q has no %s character", password, class.Name())
		}
	}
}

func findPreset(t *testing.T, id string) Preset {
	t.Helper()
	for _, preset := range Presets {
		if preset.ID == id {
			return preset
		}
	}
	t.Fatalf("preset %q not found", id)
	return Preset{}
}

func TestGenerateLengthAlwaysExact(t *testing.T) {
	for length := 1; length <= 64; length++ {
		p := makePolicy(length, false, ClassUpper)
		checkPassword(t, p, mustGenerate(t, p))
	}
	for length := 4; length <= 64; length++ {
		p := makePolicy(length, false, ClassUpper, ClassLower, ClassDigits, ClassSpecial)
		checkPassword(t, p, mustGenerate(t, p))
	}
}

func TestGenerateEveryEnabledClassPresent(t *testing.T) {
	cases := []struct {
		name    string
		classes []Class
	}{
		{"all four", []Class{ClassUpper, ClassLower, ClassDigits, ClassSpecial}},
		{"upper", []Class{ClassUpper}},
		{"lower", []Class{ClassLower}},
		{"digits", []Class{ClassDigits}},
		{"special", []Class{ClassSpecial}},
		{"upper and digits", []Class{ClassUpper, ClassDigits}},
		{"lower and special", []Class{ClassLower, ClassSpecial}},
	}
	for _, tc := range cases {
		lengths := []int{len(tc.classes), len(tc.classes) + 3, 32}
		for _, length := range lengths {
			p := makePolicy(length, false, tc.classes...)
			for i := 0; i < 100; i++ {
				checkPassword(t, p, mustGenerate(t, p))
			}
		}
	}
}

func TestGenerateExcludesLookalikes(t *testing.T) {
	p := makePolicy(16, true, ClassUpper, ClassLower, ClassDigits, ClassSpecial)
	for i := 0; i < 300; i++ {
		password := mustGenerate(t, p)
		checkPassword(t, p, password)
		for _, r := range password {
			if strings.ContainsRune(LookalikeChars, r) {
				t.Fatalf("password %q contains lookalike %q", password, r)
			}
		}
	}

	def := DefaultPolicy()
	for i := 0; i < 100; i++ {
		password := mustGenerate(t, def)
		checkPassword(t, def, password)
		for _, r := range password {
			if strings.ContainsRune(LookalikeChars, r) {
				t.Fatalf("password %q from DefaultPolicy contains lookalike %q", password, r)
			}
		}
	}
}

func TestGenerateOmitsDisabledClasses(t *testing.T) {
	digitsOnly := makePolicy(20, false, ClassDigits)
	for i := 0; i < 50; i++ {
		password := mustGenerate(t, digitsOnly)
		for _, r := range password {
			if r < '0' || r > '9' {
				t.Fatalf("digits-only password %q contains %q", password, r)
			}
		}
	}

	upperAndDigits := makePolicy(12, false, ClassUpper, ClassDigits)
	allowed := "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	for i := 0; i < 100; i++ {
		password := mustGenerate(t, upperAndDigits)
		for _, r := range password {
			if !strings.ContainsRune(allowed, r) {
				t.Fatalf("password %q contains %q from a disabled class", password, r)
			}
		}
	}
}

func TestGenerateOneCharacterPerClassAtMinimumLength(t *testing.T) {
	p := makePolicy(4, false, ClassUpper, ClassLower, ClassDigits, ClassSpecial)
	for i := 0; i < 300; i++ {
		password := mustGenerate(t, p)
		checkPassword(t, p, password)

		counts := make(map[Class]int)
		for _, r := range password {
			for _, class := range p.EnabledClasses() {
				if strings.ContainsRune(p.Alphabet(class), r) {
					counts[class]++
				}
			}
		}
		for _, class := range p.EnabledClasses() {
			if counts[class] != 1 {
				t.Fatalf("password %q has %d %s characters, want exactly 1",
					password, counts[class], class.Name())
			}
		}
	}
}

func TestGenerateUnicodeSpecialCharacters(t *testing.T) {
	p := Policy{
		Length:            8,
		Enabled:           map[Class]bool{ClassLower: true, ClassSpecial: true},
		SpecialChars:      "äöüß",
		ExcludeLookalikes: false,
	}
	allowed := "abcdefghijklmnopqrstuvwxyzäöüß"
	for i := 0; i < 100; i++ {
		password := mustGenerate(t, p)
		checkPassword(t, p, password)
		for _, r := range password {
			if !strings.ContainsRune(allowed, r) {
				t.Fatalf("password %q contains unexpected rune %q", password, r)
			}
		}
	}
}

func TestGenerateInvalidPolicy(t *testing.T) {
	cases := []struct {
		name string
		p    Policy
		want string
	}{
		{
			name: "zero length",
			p:    Policy{Length: 0, Enabled: map[Class]bool{ClassUpper: true}},
			want: "length must be positive",
		},
		{
			name: "negative length",
			p:    Policy{Length: -3, Enabled: map[Class]bool{ClassUpper: true}},
			want: "length must be positive",
		},
		{
			name: "no classes",
			p:    Policy{Length: 8, Enabled: map[Class]bool{}},
			want: "select at least one character class",
		},
		{
			name: "empty special alphabet",
			p:    Policy{Length: 8, Enabled: map[Class]bool{ClassSpecial: true}},
			want: "empty alphabet",
		},
		{
			name: "too short for all classes",
			p: Policy{Length: 2, Enabled: map[Class]bool{
				ClassUpper: true, ClassLower: true, ClassDigits: true,
			}},
			want: "at least 3",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			password, err := Generate(tc.p)
			if err == nil {
				t.Fatalf("Generate(%+v) = %q, want an error", tc.p, password)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not mention %q", err, tc.want)
			}
			if !strings.Contains(err.Error(), "generate") {
				t.Fatalf("error %q is not wrapped with generation context", err)
			}
			if password != "" {
				t.Fatalf("Generate returned %q together with an error", password)
			}
		})
	}
}

func TestGenerateProducesDistinctPasswords(t *testing.T) {
	p := makePolicy(24, false, ClassUpper, ClassLower, ClassDigits, ClassSpecial)
	seen := make(map[string]bool)
	for i := 0; i < 50; i++ {
		password := mustGenerate(t, p)
		if seen[password] {
			t.Fatalf("duplicate password %q in 50 draws", password)
		}
		seen[password] = true
	}
}
