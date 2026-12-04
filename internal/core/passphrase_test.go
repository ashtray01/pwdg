package core

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func effWordSet(t *testing.T) map[string]bool {
	t.Helper()
	words := loadEffWordlist()
	set := make(map[string]bool, len(words))
	for _, word := range words {
		set[word] = true
	}
	return set
}

func TestEffWordlist(t *testing.T) {
	words := loadEffWordlist()
	if len(words) != 7776 {
		t.Fatalf("wordlist has %d words, want 7776", len(words))
	}

	seen := make(map[string]bool, len(words))
	for _, word := range words {
		if word == "" {
			t.Fatal("wordlist contains an empty word")
		}
		if strings.ContainsAny(word, " \t\r\n") {
			t.Fatalf("word %q contains whitespace", word)
		}
		if seen[word] {
			t.Fatalf("wordlist contains duplicate word %q", word)
		}
		seen[word] = true
	}
	if !seen["abacus"] || !seen["zoom"] {
		t.Fatal("wordlist is missing expected EFF words")
	}
}

func TestPassphraseWordCountAndCustomSeparator(t *testing.T) {
	set := effWordSet(t)
	for i := 0; i < 100; i++ {
		phrase, err := Passphrase(PassphrasePolicy{Words: 6, Separator: "+"})
		if err != nil {
			t.Fatalf("Passphrase: %v", err)
		}
		parts := strings.Split(phrase, "+")
		if len(parts) != 6 {
			t.Fatalf("phrase %q has %d words, want 6", phrase, len(parts))
		}
		for _, word := range parts {
			if !set[word] {
				t.Fatalf("phrase %q contains %q which is not an EFF word", phrase, word)
			}
		}
	}
}

func TestPassphraseDefaultSeparator(t *testing.T) {
	for i := 0; i < 20; i++ {
		phrase, err := Passphrase(PassphrasePolicy{Words: 6})
		if err != nil {
			t.Fatalf("Passphrase: %v", err)
		}
		if got := strings.Count(phrase, "-"); got < 5 {
			t.Fatalf("phrase %q has %d hyphens, want at least the 5 default separators", phrase, got)
		}
	}
}

func TestPassphraseCapitalize(t *testing.T) {
	set := effWordSet(t)
	phrase, err := Passphrase(PassphrasePolicy{Words: 6, Separator: "+", Capitalize: true})
	if err != nil {
		t.Fatalf("Passphrase: %v", err)
	}
	parts := strings.Split(phrase, "+")
	if len(parts) != 6 {
		t.Fatalf("phrase %q has %d words, want 6", phrase, len(parts))
	}
	for _, part := range parts {
		first, _ := utf8.DecodeRuneInString(part)
		if !unicode.IsUpper(first) {
			t.Fatalf("word %q does not start with an upper-case letter", part)
		}
		if lowered := strings.ToLower(part); !set[lowered] {
			t.Fatalf("capitalized word %q does not map back to an EFF word", part)
		}
	}
}

func TestPassphraseAddDigit(t *testing.T) {
	set := effWordSet(t)
	for i := 0; i < 50; i++ {
		phrase, err := Passphrase(PassphrasePolicy{Words: 6, Separator: "+", AddDigit: true})
		if err != nil {
			t.Fatalf("Passphrase: %v", err)
		}
		last, _ := utf8.DecodeLastRuneInString(phrase)
		if !unicode.IsDigit(last) {
			t.Fatalf("phrase %q does not end with a digit", phrase)
		}
		parts := strings.Split(phrase, "+")
		if len(parts) != 6 {
			t.Fatalf("phrase %q has %d words, want 6", phrase, len(parts))
		}
		lastWord := strings.TrimRight(parts[5], "0123456789")
		if !set[lastWord] {
			t.Fatalf("phrase %q ends with %q which is not an EFF word plus a digit", phrase, parts[5])
		}
	}
}

func TestPassphraseValidation(t *testing.T) {
	for _, words := range []int{-1, 0, 13, 100} {
		if _, err := Passphrase(PassphrasePolicy{Words: words}); err == nil {
			t.Fatalf("Passphrase(Words: %d) succeeded, want an error", words)
		}
	}
	for _, words := range []int{1, 12} {
		phrase, err := Passphrase(PassphrasePolicy{Words: words, Separator: "+"})
		if err != nil {
			t.Fatalf("Passphrase(Words: %d): %v", words, err)
		}
		if got := len(strings.Split(phrase, "+")); got != words {
			t.Fatalf("phrase %q has %d words, want %d", phrase, got, words)
		}
	}
}

func TestPassphraseProducesDistinctPhrases(t *testing.T) {
	first, err := Passphrase(PassphrasePolicy{Words: 6})
	if err != nil {
		t.Fatalf("Passphrase: %v", err)
	}
	second, err := Passphrase(PassphrasePolicy{Words: 6})
	if err != nil {
		t.Fatalf("Passphrase: %v", err)
	}
	if first == second {
		t.Fatalf("two passphrases are identical: %q", first)
	}
}
