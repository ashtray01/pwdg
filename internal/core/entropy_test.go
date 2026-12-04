package core

import (
	"math"
	"testing"
)

func checkApprox(t *testing.T, got, want, tolerance float64, label string) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Fatalf("%s = %.10f, want %.10f (+/- %g)", label, got, want, tolerance)
	}
}

func TestEntropyBitsTwelveCharacters(t *testing.T) {
	// 12 characters over 26 upper + 26 lower + 10 digits. The one-per-class
	// guarantee removes some strings, so the exact count (inclusion-exclusion)
	// is 2.82618e21, i.e. 71.2593 bits, just below 12*log2(62) = 71.4504.
	p := makePolicy(12, false, ClassUpper, ClassLower, ClassDigits)
	checkApprox(t, EntropyBits(p), 71.2593044747, 1e-6, "12 chars / 62 pool")
}

func TestEntropyBitsSpecReference(t *testing.T) {
	// docs/SPEC.md section 6 quotes about 65.4 bits for "12 characters x
	// (26+26+10)". No 12-character keyspace can be that small: 12*log2(62) is
	// already 71.45 bits and the class guarantee only lowers it to 71.26.
	// 65.4 bits is what an 11-character policy yields (65.2628), so the spec
	// figure is treated as a length typo and the correct values are asserted.
	// See the deviation note in the task report.
	eleven := makePolicy(11, false, ClassUpper, ClassLower, ClassDigits)
	checkApprox(t, EntropyBits(eleven), 65.2627608705, 1e-6, "11 chars / 62 pool")
	if got := EntropyBits(eleven); math.Abs(got-65.4) > 0.2 {
		t.Fatalf("11-character entropy %.4f is not within 0.2 of the spec's 65.4", got)
	}

	twelve := makePolicy(12, false, ClassUpper, ClassLower, ClassDigits)
	if got := EntropyBits(twelve); got < 71 {
		t.Fatalf("12-character entropy = %.4f bits, want at least 71", got)
	}
}

func TestEntropyBitsKnownPolicies(t *testing.T) {
	cases := []struct {
		name string
		p    Policy
		want float64
		tol  float64
	}{
		{"default policy (lookalikes excluded)", DefaultPolicy(), 69.4373817748, 1e-6},
		{"upper only 8", makePolicy(8, false, ClassUpper), 37.6035177451, 1e-6},
		{"upper and lower 12", makePolicy(12, false, ClassUpper, ClassLower), 68.4045720047, 1e-6},
		{"special, lower and digits 12", makePolicy(12, false, ClassLower, ClassDigits, ClassSpecial), 67.2420768741, 1e-6},
		{"all four classes 16", makePolicy(16, false, ClassUpper, ClassLower, ClassDigits, ClassSpecial), 99.4297704485, 1e-6},
		{"all four classes at minimum length", makePolicy(4, false, ClassUpper, ClassLower, ClassDigits, ClassSpecial), 21.0082097500, 1e-6},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkApprox(t, EntropyBits(tc.p), tc.want, tc.tol, tc.name)
		})
	}
}

func TestEntropyBitsOverlappingAlphabets(t *testing.T) {
	// The special class repeats an upper-case letter, so the two classes
	// overlap. Two-character strings over 26 letters that contain "A" and at
	// least one upper-case letter number 26^2 - 25^2 = 51.
	p := Policy{
		Length:       2,
		Enabled:      map[Class]bool{ClassUpper: true, ClassSpecial: true},
		SpecialChars: "A",
	}
	checkApprox(t, EntropyBits(p), math.Log2(51), 1e-9, "overlapping classes")
}

func TestEntropyBitsBelowNaiveEstimate(t *testing.T) {
	p := makePolicy(12, true, ClassUpper, ClassLower, ClassDigits)
	pool := float64(len([]rune(p.Pool())))
	naive := float64(p.Length) * math.Log2(pool)
	got := EntropyBits(p)
	if got >= naive {
		t.Fatalf("entropy %.6f >= naive estimate %.6f; the class guarantee must reduce it", got, naive)
	}
	if naive-got > 0.5 {
		t.Fatalf("entropy %.6f differs from the naive estimate %.6f by more than 0.5 bits", got, naive)
	}
}

func TestEntropyBitsMonotonicInLength(t *testing.T) {
	previous := 0.0
	for length := 4; length <= 24; length++ {
		got := EntropyBits(makePolicy(length, false, ClassUpper, ClassLower, ClassDigits))
		if got <= previous {
			t.Fatalf("entropy did not grow from length %d to %d: %.6f -> %.6f",
				length-1, length, previous, got)
		}
		previous = got
	}
}

func TestEntropyBitsImpossiblePolicies(t *testing.T) {
	cases := []struct {
		name string
		p    Policy
	}{
		{"zero length", Policy{Length: 0, Enabled: map[Class]bool{ClassUpper: true}}},
		{"no classes", Policy{Length: 8, Enabled: map[Class]bool{}}},
		{"length below class count", makePolicy(2, false, ClassUpper, ClassLower, ClassDigits)},
		{"empty special alphabet", Policy{Length: 8, Enabled: map[Class]bool{ClassSpecial: true}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := EntropyBits(tc.p); got != 0 {
				t.Fatalf("EntropyBits(%+v) = %v, want 0", tc.p, got)
			}
		})
	}
}

func TestCrackTimeSeconds(t *testing.T) {
	cases := []struct {
		bits float64
		want float64
	}{
		{0, 1e-12},
		{40, 1.099511627776},
		{80, 1208925819614.6292},
	}
	for _, tc := range cases {
		got := CrackTimeSeconds(tc.bits)
		checkApprox(t, got/tc.want, 1, 1e-9, "crack time ratio")
	}
}

func TestCrackTimeSecondsOverflow(t *testing.T) {
	if got := CrackTimeSeconds(2000); !math.IsInf(got, 1) {
		t.Fatalf("CrackTimeSeconds(2000) = %v, want +Inf", got)
	}
}
