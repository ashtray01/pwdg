package core

import (
	_ "embed"
	"errors"
	"fmt"
	"strings"
	"sync"
	"unicode"
)

// effWordlistRaw is the EFF large wordlist: 7776 tab-separated
// "dice-number<TAB>word" lines.
//
//go:embed wordlists/eff_large_wordlist.txt
var effWordlistRaw string

// PassphrasePolicy describes one diceware passphrase request.
type PassphrasePolicy struct {
	Words      int
	Separator  string
	Capitalize bool
	AddDigit   bool
}

const (
	minPassphraseWords = 1
	maxPassphraseWords = 12
	defaultSeparator   = "-"
)

var (
	effWordlistOnce sync.Once
	effWordlist     []string
)

// loadEffWordlist parses the embedded EFF wordlist once and returns its
// words. Lines that do not follow the "number<TAB>word" shape are skipped.
func loadEffWordlist() []string {
	effWordlistOnce.Do(func() {
		lines := strings.Split(effWordlistRaw, "\n")
		effWordlist = make([]string, 0, len(lines))
		for _, line := range lines {
			line = strings.TrimSuffix(line, "\r")
			if line == "" {
				continue
			}
			_, word, ok := strings.Cut(line, "\t")
			if !ok {
				continue
			}
			word = strings.TrimSpace(word)
			if word == "" {
				continue
			}
			effWordlist = append(effWordlist, word)
		}
	})
	return effWordlist
}

// Passphrase builds a diceware passphrase from the embedded EFF large
// wordlist using crypto/rand. Words must be between 1 and 12; an empty
// separator falls back to "-". Capitalize upper-cases the first letter of
// every word, and AddDigit appends one random decimal digit to the end of the
// phrase.
func Passphrase(pp PassphrasePolicy) (string, error) {
	if pp.Words < minPassphraseWords || pp.Words > maxPassphraseWords {
		return "", fmt.Errorf("core: passphrase: words must be between %d and %d, got %d",
			minPassphraseWords, maxPassphraseWords, pp.Words)
	}
	separator := pp.Separator
	if separator == "" {
		separator = defaultSeparator
	}

	words := loadEffWordlist()
	if len(words) == 0 {
		return "", errors.New("core: passphrase: embedded wordlist is empty")
	}

	parts := make([]string, pp.Words)
	for i := range parts {
		index, err := randIndex(len(words))
		if err != nil {
			return "", fmt.Errorf("core: passphrase: %w", err)
		}
		word := words[index]
		if pp.Capitalize {
			word = capitalize(word)
		}
		parts[i] = word
	}

	phrase := strings.Join(parts, separator)
	if pp.AddDigit {
		index, err := randIndex(10)
		if err != nil {
			return "", fmt.Errorf("core: passphrase: %w", err)
		}
		phrase += string(rune('0' + index))
	}
	return phrase, nil
}

// capitalize upper-cases the first rune of word and leaves the rest as is.
func capitalize(word string) string {
	runes := []rune(word)
	if len(runes) == 0 {
		return word
	}
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}
