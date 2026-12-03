// SPDX-FileCopyrightText: 2025 DENIC eG and OpenPAQ contributors
// SPDX-License-Identifier: AGPL-3.0-only

package normalization

import "strings"

// The transliteration tables reproduce the ICU transform "Any-Latin; Latin-ASCII" that
// Nominatim's ICU tokenizer applies to all names and search terms (settings/icu_tokenizer.yaml).
// Normalized values are also used as Nominatim search terms, so they must match the tokens
// Nominatim builds for names written in Cyrillic or Greek script. Latin input is left untouched,
// so romanized input still matches name:en, name:sr-Latn or int_name tokens.
// The tables were generated with uconv (ICU 77) and only contain lowercase letters, so the
// input must be lowercased first.

// cyrillicToLatin transliterates lowercase Cyrillic letters like ICU "Any-Latin; Latin-ASCII".
// It covers the letters of the European languages written in Cyrillic (Belarusian, Bulgarian,
// Macedonian, Moldovan, Russian, Serbian, Ukrainian). Hard and soft signs are removed, as
// Nominatim removes the resulting modifier letters.
var cyrillicToLatin = strings.NewReplacer(
	"а", "a", "б", "b", "в", "v", "г", "g", "д", "d", "е", "e", "ж", "z", "з", "z", "и", "i",
	"й", "j", "к", "k", "л", "l", "м", "m", "н", "n", "о", "o", "п", "p", "р", "r", "с", "s",
	"т", "t", "у", "u", "ф", "f", "х", "h", "ц", "c", "ч", "c", "ш", "s", "щ", "s", "ъ", "", "ы", "y",
	"ь", "", "э", "e", "ю", "u", "я", "a", "ѐ", "e", "ё", "e", "ђ", "d", "ѓ", "g", "є", "e", "ѕ", "z",
	"і", "i", "ї", "i", "ј", "j", "љ", "l", "њ", "n", "ћ", "c", "ќ", "k", "ѝ", "i", "ў", "u",
	"џ", "d", "ґ", "g", "ӂ", "z",
)

// greekToLatin transliterates lowercase Greek letters like ICU "Any-Latin; Latin-ASCII", incl. the
// context dependent nasal γ before γ, κ, ξ and χ and υ written as u after an unaccented α, ε,
// ο, ι or υ. Accents and diaeresis are removed.
var greekToLatin = strings.NewReplacer(
	"γγ", "ng", "γκ", "nk", "γξ", "nx", "γχ", "nch",
	"αυ", "au", "αύ", "au", "αϋ", "au", "ευ", "eu", "εύ", "eu", "εϋ", "eu", "ου", "ou", "ού", "ou", "οϋ", "ou",
	"ιυ", "iu", "ιύ", "iu", "ιϋ", "iu", "υυ", "yu", "υύ", "yu", "ά", "a", "έ", "e", "ή", "e", "ί", "i",
	"α", "a", "β", "b", "γ", "g", "δ", "d", "ε", "e", "ζ", "z", "η", "e", "θ", "th", "ι", "i",
	"κ", "k", "λ", "l", "μ", "m", "ν", "n", "ξ", "x", "ο", "o", "π", "p", "ρ", "r", "ς", "s",
	"σ", "s", "τ", "t", "υ", "y", "φ", "ph", "χ", "ch", "ψ", "ps", "ω", "o", "ϊ", "i", "ϋ", "y",
	"ό", "o", "ύ", "y", "ώ", "o", "ΐ", "i", "ΰ", "y",
)
