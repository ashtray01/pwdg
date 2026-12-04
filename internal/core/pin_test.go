package core

import "testing"

func TestPINLengthAndDigits(t *testing.T) {
	for length := 4; length <= 12; length++ {
		for i := 0; i < 20; i++ {
			pin, err := PIN(length)
			if err != nil {
				t.Fatalf("PIN(%d): %v", length, err)
			}
			if len(pin) != length {
				t.Fatalf("PIN(%d) = %q, length %d", length, pin, len(pin))
			}
			for _, r := range pin {
				if r < '0' || r > '9' {
					t.Fatalf("PIN %q contains non-digit %q", pin, r)
				}
			}
			if isWeakPIN(pin) {
				t.Fatalf("PIN(%d) returned a weak value %q", length, pin)
			}
		}
	}
}

func TestPINRejectsWeakValues(t *testing.T) {
	weak := []string{
		"0000", "1111", "2222", "9999", // repeated digit
		"1234", "4321", "9876", "0123", "3456", "6543", "6789", // runs
		"1212", "2580", // common values
		"000000", "111111", "123456", "654321", "987654", // longer weak values
	}
	for _, pin := range weak {
		if !isWeakPIN(pin) {
			t.Errorf("isWeakPIN(%q) = false, want true", pin)
		}
	}

	strong := []string{
		"0427", "9137", "2581", "7415", "0963", "1235", "5321", "8080",
	}
	for _, pin := range strong {
		if isWeakPIN(pin) {
			t.Errorf("isWeakPIN(%q) = true, want false", pin)
		}
	}

	if !isWeakPIN("") {
		t.Error("isWeakPIN(\"\") = false, want true")
	}
}

func TestPINGeneratedNeverWeak(t *testing.T) {
	for length := 4; length <= 8; length++ {
		for i := 0; i < 500; i++ {
			pin, err := PIN(length)
			if err != nil {
				t.Fatalf("PIN(%d): %v", length, err)
			}
			if isWeakPIN(pin) {
				t.Fatalf("PIN(%d) never returns weak values, got %q", length, pin)
			}
		}
	}
}

func TestPINLeadingZeroAllowed(t *testing.T) {
	found := false
	for i := 0; i < 500; i++ {
		pin, err := PIN(6)
		if err != nil {
			t.Fatalf("PIN(6): %v", err)
		}
		if pin[0] == '0' {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("no PIN started with a zero in 500 draws; leading zeros look suppressed")
	}
}

func TestPINInvalidLength(t *testing.T) {
	for _, length := range []int{-1, 0, 1, 3, 13, 100} {
		if pin, err := PIN(length); err == nil {
			t.Fatalf("PIN(%d) = %q, want an error", length, pin)
		}
	}
}

func TestPINDigitDistribution(t *testing.T) {
	counts := make(map[rune]int)
	const samples = 2000
	for i := 0; i < samples; i++ {
		pin, err := PIN(6)
		if err != nil {
			t.Fatalf("PIN(6): %v", err)
		}
		for _, r := range pin {
			counts[r]++
		}
	}
	for digit := '0'; digit <= '9'; digit++ {
		if counts[digit] == 0 {
			t.Fatalf("digit %q never appeared in %d six-digit PINs", digit, samples)
		}
	}
}
