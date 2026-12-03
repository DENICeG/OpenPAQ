// SPDX-FileCopyrightText: 2025 DENIC eG and OpenPAQ contributors
// SPDX-License-Identifier: AGPL-3.0-only

package normalization

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// countryNormalizerFactories holds the constructors of country normalizers that register
// themselves with registerCountryNormalizer. NewNormalizer creates and registers all of them.
var countryNormalizerFactories []func() (Normalize, error)

// registerCountryNormalizer is meant to be called from an init function of a country normalizer
// file, so adding a country does not require changes to NewNormalizer.
func registerCountryNormalizer(factory func() (Normalize, error)) {
	countryNormalizerFactories = append(countryNormalizerFactories, factory)
}

// latinFolder folds lowercase Latin letters with diacritics to their ASCII base letters.
// Combining marks (decomposed input) are removed. Country normalizers apply their own
// country specific folding (e.g. "ä" to "ae") before this generic one.
var latinFolder = strings.NewReplacer(
	"à", "a", "á", "a", "â", "a", "ã", "a", "ä", "a", "å", "a", "ā", "a", "ă", "a", "ą", "a",
	"æ", "ae",
	"ç", "c", "ć", "c", "ĉ", "c", "ċ", "c", "č", "c",
	"ď", "d", "đ", "d", "ð", "d",
	"è", "e", "é", "e", "ê", "e", "ë", "e", "ē", "e", "ĕ", "e", "ė", "e", "ę", "e", "ě", "e",
	"ĝ", "g", "ğ", "g", "ġ", "g", "ģ", "g",
	"ĥ", "h", "ħ", "h",
	"ì", "i", "í", "i", "î", "i", "ï", "i", "ĩ", "i", "ī", "i", "ĭ", "i", "į", "i", "ı", "i",
	"ĳ", "ij", "ĵ", "j", "ķ", "k",
	"ĺ", "l", "ļ", "l", "ľ", "l", "ŀ", "l", "ł", "l",
	"ñ", "n", "ń", "n", "ņ", "n", "ň", "n", "ŉ", "n", "ŋ", "n",
	"ò", "o", "ó", "o", "ô", "o", "õ", "o", "ö", "o", "ø", "o", "ō", "o", "ŏ", "o", "ő", "o",
	"œ", "oe",
	"ŕ", "r", "ŗ", "r", "ř", "r",
	"ś", "s", "ŝ", "s", "ş", "s", "š", "s", "ș", "s", "ß", "ss",
	"ţ", "t", "ť", "t", "ŧ", "t", "ț", "t", "þ", "th",
	"ù", "u", "ú", "u", "û", "u", "ü", "u", "ũ", "u", "ū", "u", "ŭ", "u", "ů", "u", "ű", "u", "ų", "u",
	"ŵ", "w", "ý", "y", "ÿ", "y", "ŷ", "y",
	"ź", "z", "ż", "z", "ž", "z",
	"·", "",
	"̀", "", "́", "", "̂", "", "̃", "", "̄", "", "̆", "", "̇", "",
	"̈", "", "̊", "", "̋", "", "̌", "", "̦", "", "̧", "", "̨", "",
)

// splitAddressLines splits an address into its lines. Line breaks, commas, semicolons and
// pipes separate lines. Empty lines are dropped.
func splitAddressLines(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return r == '\n' || r == '\r' || r == ',' || r == ';' || r == '|'
	})
}

// replaceTokens splits s into whitespace separated tokens and replaces every token contained in
// tokens by its value. An empty value removes the token. A space is inserted behind every dot
// before splitting, so abbreviations written without a space ("str.5", "ul.Lipowa") become
// separate tokens. Dictionary keys must therefore end at the dot ("str.").
func replaceTokens(s string, tokens map[string]string) string {
	if strings.IndexByte(s, '.') >= 0 {
		s = strings.ReplaceAll(s, ".", ". ")
	}

	var b strings.Builder
	b.Grow(len(s))
	for _, token := range strings.Fields(s) {
		if replacement, ok := tokens[token]; ok {
			token = replacement
		}
		if token == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(token)
	}
	return b.String()
}

// lettersOnly replaces every rune that is not a letter by a space.
func lettersOnly(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) {
			return r
		}
		return ' '
	}, s)
}

// joinWords joins the words of s with single spaces and drops words that consist of a single
// character, like the other normalizers do with house number suffixes and initials.
func joinWords(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, word := range strings.Fields(s) {
		if utf8.RuneCountInString(word) < 2 {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(word)
	}
	return b.String()
}

// removeWords returns s without the words contained in words.
func removeWords(s string, words map[string]bool) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, word := range strings.Fields(s) {
		if words[word] {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(word)
	}
	return b.String()
}

// digitsOnly returns the ASCII digits of s.
func digitsOnly(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// streetVariants normalizes every line of a lowercased and folded street input: tokens are
// replaced using the dictionary, everything that is not a letter is removed and single
// character words are dropped. Street type words contained in typeWords are removed as well,
// so "rua augusta", "r. augusta" and a plain "augusta" become the same value. If a line
// consists of type words only, they are kept. Every line results in at most one value,
// because every value triggers its own Nominatim requests. Lines with less than two
// characters are dropped and duplicates are removed.
func streetVariants(s string, tokens map[string]string, typeWords map[string]bool) []string {
	var variants []string
	for _, line := range splitAddressLines(s) {
		line = joinWords(lettersOnly(replaceTokens(line, tokens)))

		if len(typeWords) > 0 {
			if core := removeWords(line, typeWords); utf8.RuneCountInString(core) > 1 {
				line = core
			}
		}

		if utf8.RuneCountInString(line) < 2 {
			continue
		}
		variants = append(variants, line)
	}
	return removeDuplicate(variants)
}

// cityName normalizes a lowercased and folded city: tokens are replaced using the dictionary,
// everything that is not a letter is removed and single character words are dropped.
func cityName(s string, tokens map[string]string) string {
	return joinWords(lettersOnly(replaceTokens(s, tokens)))
}
