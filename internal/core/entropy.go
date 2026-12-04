package core

import (
	"math"
	"math/bits"
)

// guessesPerSecond is the brute-force rate assumed by CrackTimeSeconds.
const guessesPerSecond = 1e12

// EntropyBits returns log2 of the number of distinct passwords the policy
// allows: exact-length strings over the enabled characters that contain at
// least one character of every enabled class.
//
// The count is computed with inclusion-exclusion over the enabled classes.
// Factoring out the largest power of the pool size keeps the calculation
// numerically stable for long passwords. Because the guarantee of one
// character per class rules out some strings, the result is slightly below
// length*log2(pool size), which is what a naive estimate would report. The
// function returns 0 for policies that cannot produce a password.
func EntropyBits(p Policy) float64 {
	classes := p.EnabledClasses()
	if p.Length < 1 || p.Length < len(classes) || len(classes) == 0 {
		return 0
	}

	alphabets := make([]map[rune]bool, len(classes))
	pool := make(map[rune]bool)
	for i, class := range classes {
		set := make(map[rune]bool)
		for _, r := range p.Alphabet(class) {
			set[r] = true
			pool[r] = true
		}
		alphabets[i] = set
	}
	if len(pool) == 0 {
		return 0
	}

	// Inclusion-exclusion: a mask marks the classes treated as missing, and a
	// term counts the strings that avoid the union of those alphabets. The
	// whole count is divided by poolSize^length so that no factor overflows.
	poolSize := float64(len(pool))
	var sum float64
	for mask := 0; mask < 1<<len(classes); mask++ {
		removed := make(map[rune]bool)
		for i := range alphabets {
			if mask&(1<<i) == 0 {
				continue
			}
			for r := range alphabets[i] {
				removed[r] = true
			}
		}
		remaining := len(pool) - len(removed)
		ratio := math.Pow(float64(remaining)/poolSize, float64(p.Length))
		if bits.OnesCount(uint(mask))%2 == 1 {
			sum -= ratio
		} else {
			sum += ratio
		}
	}
	if sum <= 0 || math.IsNaN(sum) {
		return 0
	}
	return float64(p.Length)*math.Log2(poolSize) + math.Log2(sum)
}

// CrackTimeSeconds converts an entropy value into the time needed to try the
// whole keyspace at guessesPerSecond (1e12) guesses per second. The result is
// in seconds and may be +Inf when the keyspace exceeds the float64 range.
func CrackTimeSeconds(bits float64) float64 {
	return math.Pow(2, bits) / guessesPerSecond
}
