package core

import "fmt"

const (
	minPINLength = 4
	maxPINLength = 12

	// pinAttempts bounds the rejection sampling in PIN. Weak values are rare
	// enough that reaching this limit is practically impossible.
	pinAttempts = 1000
)

// commonPINs are the trivially guessable values listed by the product spec.
var commonPINs = map[string]bool{
	"0000": true,
	"1111": true,
	"1234": true,
	"4321": true,
	"1212": true,
	"2580": true,
}

// PIN returns a cryptographically random numeric PIN whose length is between
// 4 and 12. Values that are trivially weak are never returned: all digits
// equal, strictly ascending or descending runs (1234, 9876, ...), and the
// common PINs from commonPINs.
func PIN(length int) (string, error) {
	if length < minPINLength || length > maxPINLength {
		return "", fmt.Errorf("core: PIN length must be between %d and %d, got %d",
			minPINLength, maxPINLength, length)
	}

	for attempt := 0; attempt < pinAttempts; attempt++ {
		digits := make([]byte, length)
		for i := range digits {
			index, err := randIndex(10)
			if err != nil {
				return "", fmt.Errorf("core: PIN: %w", err)
			}
			digits[i] = byte('0' + index)
		}
		pin := string(digits)
		if !isWeakPIN(pin) {
			return pin, nil
		}
	}
	return "", fmt.Errorf("core: PIN: could not avoid a weak value within %d attempts", pinAttempts)
}

// isWeakPIN reports whether pin is trivially guessable: a single repeated
// digit, a run of consecutive digits in either direction, or one of the common
// PINs.
func isWeakPIN(pin string) bool {
	if pin == "" {
		return true
	}
	if commonPINs[pin] {
		return true
	}

	allSame := true
	for i := 1; i < len(pin); i++ {
		if pin[i] != pin[0] {
			allSame = false
			break
		}
	}
	if allSame {
		return true
	}

	ascending, descending := true, true
	for i := 1; i < len(pin); i++ {
		if pin[i] != pin[i-1]+1 {
			ascending = false
		}
		if pin[i] != pin[i-1]-1 {
			descending = false
		}
	}
	return ascending || descending
}
