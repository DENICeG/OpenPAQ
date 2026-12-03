// SPDX-FileCopyrightText: 2025 DENIC eG and OpenPAQ contributors
// SPDX-License-Identifier: AGPL-3.0-only

package normalization

import (
	"slices"
	"testing"
)

func TestLatinFolder(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		expect string
	}{
		{name: "Precomposed diacritics", input: "àáâãäåāăą çčć ďđ éěęė ğģ ħ íīı ł ñňń óöøő řŕ śšșş ţțť úůűü ýÿ žźż", expect: "aaaaaaaaa ccc dd eeee gg h iii l nnn oooo rr ssss ttt uuuu yy zzz"},
		{name: "Ligatures and special letters", input: "æ œ ß þ ð ĳ", expect: "ae oe ss th d ij"},
		{name: "Decomposed diacritics", input: "école škola", expect: "ecole skola"},
		{name: "Catalan middle dot", input: "col·legi", expect: "collegi"},
		{name: "ASCII is unchanged", input: "main street 1", expect: "main street 1"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if res := latinFolder.Replace(test.input); res != test.expect {
				t.Errorf("got %s, want %s", res, test.expect)
			}
		})
	}
}

func TestSplitAddressLines(t *testing.T) {
	res := splitAddressLines("a street 1,\nsecond line;third|fourth\r\n,,")
	expect := []string{"a street 1", "second line", "third", "fourth"}
	if !slices.Equal(res, expect) {
		t.Errorf("got %v, want %v", res, expect)
	}
}

func TestReplaceTokens(t *testing.T) {
	tokens := map[string]string{"str.": "strasse", "ul.": "", "av": "avenida"}
	tests := []struct {
		name   string
		input  string
		expect string
	}{
		{name: "Replace abbreviation", input: "haupt str. 5", expect: "haupt strasse 5"},
		{name: "Replace abbreviation without space", input: "ul.lipowa 3", expect: "lipowa 3"},
		{name: "Remove token", input: "ul. lipowa", expect: "lipowa"},
		{name: "Replace token without dot", input: "av liberdade", expect: "avenida liberdade"},
		{name: "Only whole tokens are replaced", input: "avenue", expect: "avenue"},
		{name: "Collapse whitespace", input: "  a   b  ", expect: "a b"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if res := replaceTokens(test.input, tokens); res != test.expect {
				t.Errorf("got %s, want %s", res, test.expect)
			}
		})
	}
}

func TestLettersOnlyAndJoinWords(t *testing.T) {
	if res := joinWords(lettersOnly("o'connell st. 12a-14, 3/4 x")); res != "connell st" {
		t.Errorf("got %s, want connell st", res)
	}
	if res := joinWords("ж ул тверская"); res != "ул тверская" {
		t.Errorf("got %s, want ул тверская", res)
	}
}

func TestRemoveWords(t *testing.T) {
	if res := removeWords("rua da prata", map[string]bool{"rua": true}); res != "da prata" {
		t.Errorf("got %s, want da prata", res)
	}
}

func TestDigitsOnly(t *testing.T) {
	if res := digitsOnly("LV-1050 ١٢"); res != "1050" {
		t.Errorf("got %s, want 1050", res)
	}
}

func TestStreetVariants(t *testing.T) {
	tokens := map[string]string{"r.": "rua", "r": "rua", "apt.": ""}
	typeWords := map[string]bool{"rua": true}

	tests := []struct {
		name   string
		input  string
		expect []string
	}{
		{name: "Abbreviation is expanded and type word removed", input: "r. augusta 24", expect: []string{"augusta"}},
		{name: "Same result for full form", input: "rua augusta, 24", expect: []string{"augusta"}},
		{name: "Same result without type word", input: "augusta 24", expect: []string{"augusta"}},
		{name: "Lines are kept separately", input: "r augusta 24\napt. 3\nlargo do carmo", expect: []string{"augusta", "largo do carmo"}},
		{name: "Type word only is kept", input: "rua 5", expect: []string{"rua"}},
		{name: "Empty input", input: "", expect: nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if res := streetVariants(test.input, tokens, typeWords); !slices.Equal(res, test.expect) {
				t.Errorf("got %v, want %v", res, test.expect)
			}
		})
	}
}

func TestCityName(t *testing.T) {
	if res := cityName("praha 4 - nusle", nil); res != "praha nusle" {
		t.Errorf("got %s, want praha nusle", res)
	}
}

func TestCountryNormalizersAreRegistered(t *testing.T) {
	n := NewNormalizer("generic")
	for _, factory := range countryNormalizerFactories {
		countryNormalizer, err := factory()
		if err != nil {
			t.Fatalf("got error %v, want nil", err)
		}
		cc := countryNormalizer.GetCountryCode()
		if n.Get(cc).GetCountryCode() != cc {
			t.Errorf("normalizer for %s is not registered", cc)
		}
	}
}
