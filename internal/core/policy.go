// Package core holds the password generator. It must stay free of UI,
// filesystem and network dependencies so the GUI, the CLI and the tests can
// all reuse it.
package core

import (
	"errors"
	"fmt"
	"strings"
)

// Class is a character class.
type Class uint8

const (
	ClassUpper Class = iota
	ClassLower
	ClassDigits
	ClassSpecial
)

// AllClasses is the canonical order used by the UI, settings and tests.
var AllClasses = []Class{ClassUpper, ClassLower, ClassDigits, ClassSpecial}

// LookalikeChars are excluded when Policy.ExcludeLookalikes is set.
const LookalikeChars = "Il1|0oO"

// Alphabet returns the characters of c, filtered when excludeLookalikes is set.
func (c Class) Alphabet(excludeLookalikes bool) string {
	var src string
	switch c {
	case ClassUpper:
		src = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	case ClassLower:
		src = "abcdefghijklmnopqrstuvwxyz"
	case ClassDigits:
		src = "0123456789"
	case ClassSpecial:
		return "" // special chars are user supplied, see Policy.Pool
	default:
		return ""
	}
	if !excludeLookalikes {
		return src
	}
	var b strings.Builder
	for _, r := range src {
		if strings.ContainsRune(LookalikeChars, r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Name is the short UI label of the class.
func (c Class) Name() string {
	switch c {
	case ClassUpper:
		return "A-Z"
	case ClassLower:
		return "a-z"
	case ClassDigits:
		return "0-9"
	case ClassSpecial:
		return "Special"
	}
	return "?"
}

// Policy describes one password request.
type Policy struct {
	Length            int
	Enabled           map[Class]bool
	SpecialChars      string
	ExcludeLookalikes bool
}

// DefaultPolicy mirrors the historic 5.x defaults: 12 chars, upper+lower+digits.
func DefaultPolicy() Policy {
	return Policy{
		Length: 12,
		Enabled: map[Class]bool{
			ClassUpper:  true,
			ClassLower:  true,
			ClassDigits: true,
		},
		SpecialChars:      "!@#$%^&*()_+-",
		ExcludeLookalikes: true,
	}
}

// Clone returns a deep copy of the policy.
func (p Policy) Clone() Policy {
	cp := p
	cp.Enabled = make(map[Class]bool, len(p.Enabled))
	for k, v := range p.Enabled {
		cp.Enabled[k] = v
	}
	return cp
}

// EnabledClasses lists the enabled classes in canonical order.
func (p Policy) EnabledClasses() []Class {
	var out []Class
	for _, c := range AllClasses {
		if p.Enabled[c] {
			out = append(out, c)
		}
	}
	return out
}

// SpecialAlphabet returns the de-duplicated, non-blank special characters.
func (p Policy) SpecialAlphabet() string {
	seen := make(map[rune]bool)
	var b strings.Builder
	for _, r := range p.SpecialChars {
		if seen[r] {
			continue
		}
		seen[r] = true
		b.WriteRune(r)
	}
	return b.String()
}

// Alphabet returns the alphabet of a single enabled class.
func (p Policy) Alphabet(c Class) string {
	if c == ClassSpecial {
		return p.SpecialAlphabet()
	}
	return c.Alphabet(p.ExcludeLookalikes)
}

// Pool returns the union of all enabled class alphabets.
func (p Policy) Pool() string {
	var b strings.Builder
	for _, c := range p.EnabledClasses() {
		b.WriteString(p.Alphabet(c))
	}
	return b.String()
}

// Validate reports whether the policy can produce a password.
func (p Policy) Validate() error {
	if p.Length < 1 {
		return errors.New("length must be positive")
	}
	classes := p.EnabledClasses()
	if len(classes) == 0 {
		return errors.New("select at least one character class")
	}
	for _, c := range classes {
		if p.Alphabet(c) == "" {
			return fmt.Errorf("class %s has an empty alphabet", c.Name())
		}
	}
	if p.Length < len(classes) {
		return fmt.Errorf("length must be at least %d to fit every class", len(classes))
	}
	return nil
}
