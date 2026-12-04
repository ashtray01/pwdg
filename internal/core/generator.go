package core

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"strings"
)

const (
	// randomWordSize is the size of the space drawn by randIndex.
	randomWordSize = 1 << 32

	// maxGenerateAttempts bounds the rejection sampling in Generate. Even the
	// least favourable valid policy (four classes at the minimum length)
	// accepts better than one draw in a hundred, so exhausting this budget is
	// practically impossible; the constructive fallback keeps the guarantee
	// deterministic anyway.
	maxGenerateAttempts = 10000
)

// randIndex returns a uniformly distributed integer in [0, n) using
// crypto/rand. Rejection sampling discards the incomplete tail of the 32-bit
// space, so no modulo bias leaks into the generated characters.
func randIndex(n int) (int, error) {
	if n <= 0 {
		return 0, fmt.Errorf("core: random bound must be positive, got %d", n)
	}
	if n == 1 {
		return 0, nil
	}
	if uint64(n) > uint64(randomWordSize) {
		return 0, fmt.Errorf("core: random bound %d exceeds 2^32", n)
	}
	limit := uint64(randomWordSize) - uint64(randomWordSize)%uint64(n)
	var buf [4]byte
	for {
		if _, err := rand.Read(buf[:]); err != nil {
			return 0, fmt.Errorf("core: read crypto/rand: %w", err)
		}
		value := uint64(binary.BigEndian.Uint32(buf[:]))
		if value < limit {
			return int(value % uint64(n)), nil
		}
	}
}

// Generate returns a password drawn from the policy's enabled classes. Every
// enabled class is guaranteed to contribute at least one character.
//
// The password is sampled uniformly from the set of valid passwords with
// rejection sampling: a candidate is drawn uniformly from the de-duplicated
// pool and accepted only once it contains a character of every enabled class.
// Candidates come from crypto/rand only. If a policy were ever to reject an
// implausible number of candidates, a constructive placement followed by a
// CSPRNG shuffle is used as a fallback; it still satisfies the class
// guarantee.
func Generate(p Policy) (string, error) {
	if err := p.Validate(); err != nil {
		return "", fmt.Errorf("core: generate: %w", err)
	}

	classes := p.EnabledClasses()
	alphabets := make([]string, len(classes))
	for i, class := range classes {
		alphabets[i] = p.Alphabet(class)
	}
	pool := distinctPool(p)

	for attempt := 0; attempt < maxGenerateAttempts; attempt++ {
		candidate, err := draw(pool, p.Length)
		if err != nil {
			return "", fmt.Errorf("core: generate: %w", err)
		}
		if containsEveryClass(alphabets, candidate) {
			return string(candidate), nil
		}
	}
	return placeConstructively(p, classes)
}

// distinctPool returns the enabled characters in canonical class order with
// duplicates removed, so each character is equally likely to be drawn.
func distinctPool(p Policy) []rune {
	seen := make(map[rune]bool)
	var pool []rune
	for _, class := range p.EnabledClasses() {
		for _, r := range p.Alphabet(class) {
			if seen[r] {
				continue
			}
			seen[r] = true
			pool = append(pool, r)
		}
	}
	return pool
}

// draw samples length characters uniformly from pool.
func draw(pool []rune, length int) ([]rune, error) {
	out := make([]rune, length)
	for i := range out {
		index, err := randIndex(len(pool))
		if err != nil {
			return nil, err
		}
		out[i] = pool[index]
	}
	return out, nil
}

// containsEveryClass reports whether candidate holds at least one character
// from each of the given alphabets.
func containsEveryClass(alphabets []string, candidate []rune) bool {
	for _, alphabet := range alphabets {
		found := false
		for _, r := range candidate {
			if strings.ContainsRune(alphabet, r) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// placeConstructively forces one character per class, fills the remaining
// positions from the pool and shuffles the result. It cannot fail for a policy
// that passed Validate.
func placeConstructively(p Policy, classes []Class) (string, error) {
	out := make([]rune, p.Length)
	for i, class := range classes {
		alphabet := []rune(p.Alphabet(class))
		index, err := randIndex(len(alphabet))
		if err != nil {
			return "", fmt.Errorf("core: generate: %w", err)
		}
		out[i] = alphabet[index]
	}

	pool := distinctPool(p)
	for i := len(classes); i < len(out); i++ {
		index, err := randIndex(len(pool))
		if err != nil {
			return "", fmt.Errorf("core: generate: %w", err)
		}
		out[i] = pool[index]
	}

	// Fisher-Yates shuffle so the forced characters do not stay at the front.
	for i := len(out) - 1; i > 0; i-- {
		j, err := randIndex(i + 1)
		if err != nil {
			return "", fmt.Errorf("core: generate: %w", err)
		}
		out[i], out[j] = out[j], out[i]
	}
	return string(out), nil
}
