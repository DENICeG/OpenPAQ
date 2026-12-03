// SPDX-FileCopyrightText: 2025 DENIC eG and OpenPAQ contributors
// SPDX-License-Identifier: AGPL-3.0-only

package normalization

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// UA normalizes Ukrainian addresses.
//
// OSM names are Ukrainian Cyrillic and contain the street type word, before nouns and after
// adjectives ("вулиця Хрещатик", "Сумська вулиця"). Cyrillic is transliterated like Nominatim does
// (see transliteration.go). Latin input mostly follows the official romanization of 2010, whose
// digraphs are folded to the same form: "Khreshchatyk" and "Хрещатик" both become "hresatik",
// "Kyiv" and "Київ" both become "kiiv".
type UA struct {
	fold         *strings.Replacer
	latinFold    *strings.Replacer
	streetTokens map[string]string
	streetTypes  map[string]bool
	// genericStreetTypes and countryNames are filled by newUA
	genericStreetTypes map[string]bool
	countryNames       map[string]bool
	cityTokens         map[string]string
	cityAliases        map[string]string
}

// uaLatinFold folds the official romanization (Cabinet of Ministers resolution 55/2010) and
// common Russian style spellings to the result of the ICU transliteration. Longer digraphs come
// first. German transliterations of ш, ч and щ ("sch", "tsch", "schtsch", as in the name:de
// "Chreschtschatyk") come before them; the official romanization never produces "sch".
// The romanization writes х as "kh", so a remaining "h" stands for г, which ICU writes
// as "g". The romanization writes и as "y", ICU writes "i". "yi" and "ie" are not folded,
// they are ambiguous ("Kyiv" is и + ї, "Kiev" has no є). The romanized й is handled before by
// uaFoldShortI. "Mariupol" is kept as it is, because its "iu" is і + у. "x" only occurs in
// German and English spellings ("Alexandra") and stands for "ks".
var uaLatinFold = strings.NewReplacer(
	"mariupol", "mariupol",
	"schtsch", "s", "tsch", "c", "sch", "s",
	"shch", "s", "zgh", "zg", "iia", "ia", "iiu", "iu",
	"kh", "h", "zh", "z", "ch", "c", "sh", "s", "ts", "c",
	"ye", "e", "yu", "u", "ya", "a", "ia", "a", "iu", "u",
	"h", "g", "y", "i", "w", "v", "x", "ks",
)

// uaStreetTokens maps abbreviations (transliterated) to their full form. Empty values remove
// building, block, flat, office, entrance, floor, room, section, letter and PO box designators,
// also in their Russian form. Latin keys are written in their folded form. Abbreviations are
// also listed without the dot, because users often leave it out ("kv 5", "Shevchenka St").
//
// "пр." stands for проспект in everyday use, while ДСТУ 3582 assigns it to проїзд. Both are
// street type words and get removed, so the ambiguity does not change the result. "б." is not
// listed, it stands for будинок as often as for бульвар.
var uaStreetTokens = map[string]string{
	"vul.": "vulica", "vul": "vulica", "ul.": "vulica", "ul": "vulica", "ulica": "vulica",
	"st.": "vulica", "st": "vulica",
	"prosp.": "prospekt", "prosp": "prospekt", "pr-t": "prospekt", "pr-kt": "prospekt", "pr.": "prospekt", "pr": "prospekt",
	"ave.": "prospekt", "ave": "prospekt", "rd.": "vulica", "rd": "vulica",
	"bul.": "bulvar", "bul": "bulvar", "bulv.": "bulvar", "bulv": "bulvar", "b-r": "bulvar",
	"blvd.": "bulvar", "blvd": "bulvar", "bd.": "bulvar", "bd": "bulvar",
	"pl.": "plosa", "pl": "plosa", "plosad": "plosa", "sq.": "plosa", "sq": "plosa",
	"prov.": "provulok", "prov": "provulok", "per.": "provulok", "per": "provulok", "pereulok": "provulok",
	"nab.": "naberezna", "nab": "naberezna", "nabereznaa": "naberezna",
	"spusk": "uzviz", "uz.": "uzviz", "uzv.": "uzviz", "uzv": "uzviz",
	"s.": "sose", "sosse": "sose",
	"pr-d": "proizd", "proezd": "proizd",
	"tup.": "tupik", "tup": "tupik",
	"allea": "alea", "allei": "alea", "al.": "alea",
	"maidan": "majdan", "majd.": "majdan", "maid.": "majdan",
	"mkr.": "mikrorajon", "mkr": "mikrorajon", "mkrn.": "mikrorajon", "mkrn": "mikrorajon",
	"m-n": "mikrorajon", "mikroraion": "mikrorajon",
	"z/m": "masiv", "zitlovij": "masiv", "kv-l": "kvartal",
	// designators, Ukrainian and Russian
	"bud.": "", "bud": "", "budinok": "", "d.": "", "dom": "",
	"korp.": "", "korp": "", "korpus": "", "k.": "", "str.": "", "str": "", "stroenie": "",
	"kv.": "", "kv": "", "kvartira": "", "of.": "", "of": "", "ofis": "", "office": "",
	"pid.": "", "pid'izd": "", "pod.": "", "podezd": "", "pov.": "", "poverh": "", "et.": "", "etaz": "",
	"kim.": "", "kimnata": "", "prim.": "", "primisenna": "", "pom.": "", "komn.": "",
	"sekc.": "", "sekcia": "", "lit.": "", "litera": "",
	"a/s": "", "a/a": "",
}

var uaStreetTypes = map[string]bool{
	"vulica": true, "prospekt": true, "bulvar": true, "plosa": true, "provulok": true,
	"naberezna": true, "uzviz": true, "sose": true, "tupik": true, "proizd": true, "alea": true,
	"majdan": true, "linia": true, "masiv": true, "kvartal": true, "mikrorajon": true,
}

var uaCityTokens = map[string]string{
	"m.": "", "misto": "", "citi": "", "smt": "", "s-se": "", "sel.": "", "selise": "", "s.": "",
	"selo": "", "hut.": "", "hutir": "",
	"g.": "", "gorod": "", "pos.": "", "pgt": "", "of": "",
}

// uaCityAliases maps Russian, German, Polish and English names and the names of renamed cities
// (in their folded form) to the transliterated current Ukrainian name. OSM keeps former names
// only in old_name, which Nominatim does not return in the address.
var uaCityAliases = map[string]string{
	// Russian, German, Polish and English names
	"kiev": "kiiv", "kijev": "kiiv", "kiew": "kiiv", "kijov": "kiiv", "kijiv": "kiiv",
	"harkov": "harkiv", "carkiv": "harkiv", "carkov": "harkiv",
	"lvov": "lviv", "lvuv": "lviv", "lemberg": "lviv", "leopolis": "lviv",
	"odessa":   "odesa",
	"dnepr":    "dnipro",
	"zaporoze": "zaporizza", "zaporiza": "zaporizza", "zaporoge": "zaporizza",
	"nikolaev": "mikolaiv",
	"cernigov": "cernigiv",
	"rovno":    "rivne",
	"cernovci": "cernivci", "cernovcy": "cernivci", "czernovitz": "cernivci",
	"ternopol":        "ternopil",
	"ivano frankovsk": "ivano frankivsk",
	"sumy":            "sumi",
	"cerkassy":        "cerkasi", "cerkassi": "cerkasi",
	"hmelnicki":  "hmelnickij",
	"krivoj rog": "krivij rig", "krivoi rog": "krivij rig", "krivoi rig": "krivij rig",
	"belaa cerkov": "bila cerkva",
	"kamenskoe":    "kam anske",
	// The official romanization drops the apostrophe, ICU splits the word at it.
	"kamanske": "kam anske", "slovansk": "slov ansk", "kamanec podilskij": "kam anec podilskij",
	// Renamed in 2016 (decommunization)
	"dnipropetrovsk": "dnipro", "dnepropetrovsk": "dnipro",
	"kirovograd":      "kropivnickij",
	"dniprodzerzinsk": "kam anske", "dneprodzerzinsk": "kam anske",
	"illicivsk": "cornomorsk", "ilicevsk": "cornomorsk", "iliicevsk": "cornomorsk",
	"kotovsk":    "podilsk",
	"komsomolsk": "gorisni plavni",
	"artemivsk":  "bahmut", "artemovsk": "bahmut",
	"krasnoarmijsk": "pokrovsk", "krasnoarmejsk": "pokrovsk", "krasnoarmiisk": "pokrovsk",
	"kuznecovsk":    "varas",
	"curupinsk":     "oleski",
	"dimitrov":      "mirnograd",
	"dzerzinsk":     "toreck",
	"krasnij liman": "liman", "krasni liman": "liman", "krasnyj liman": "liman",
	"stahanov":    "kadiivka",
	"sverdlovsk":  "dovzansk",
	"krasnij luc": "hrustalnij", "krasni luc": "hrustalnij", "krasnyj luc": "hrustalnij",
	"krasnodon":      "sorokine",
	"unokomunarivsk": "bunge", "unokommunarovsk": "bunge",
	"sors": "snovsk",
	// Renamed in 2019 and later
	"pereaslav hmelnickij": "pereaslav",
	"novograd volinskij":   "zvagel", "novograd volynskij": "zvagel",
	"cervonograd": "septickij",
	"uzne":        "pivdenne", "uznyj": "pivdenne", "uznij": "pivdenne", "uzni": "pivdenne",
	"uznoukrainsk": "pivdennoukrainsk",
	"vatutine":     "bagaceve", "vatutino": "bagaceve",
	"novomoskovsk": "samar",
	"severodoneck": "siverskodoneck", "sievierodoneck": "siverskodoneck",
	"krasnograd":      "berestin",
	"persotravensk":   "sahtarske",
	"molodogvardijsk": "otamanivka", "molodogvardejsk": "otamanivka",
	"molodogvardiisk": "otamanivka",
}

// uaGermanCityNames maps German spellings of cities (as written) to the Ukrainian name. German
// transliteration writes ц as "z" and й, я, ю as "j", "ja", "ju", which the fold cannot tell apart
// from the romanization. Both sides are folded by newUA.
var uaGermanCityNames = map[string]string{
	"Saporischschja": "Запоріжжя", "Winnyzja": "Вінниця", "Chmelnyzkyj": "Хмельницький",
	"Kropywnyzkyj": "Кропивницький", "Mykolajiw": "Миколаїв", "Schytomyr": "Житомир",
	"Luzk": "Луцьк", "Uschhorod": "Ужгород", "Tscherniwzi": "Чернівці", "Cherson": "Херсон",
	"Donezk": "Донецьк", "Slowjansk": "Слов'янськ", "Kamjanske": "Кам'янське",
	"Kamjanez-Podilskyj": "Кам'янець-Подільський", "Bila Zerkwa": "Біла Церква",
	"Krementschuk": "Кременчук", "Melitopol": "Мелітополь", "Berdjansk": "Бердянськ",
	"Sewerodonezk": "Сєвєродонецьк", "Tscherkassy": "Черкаси", "Tschernihiw": "Чернігів",
	"Iwano-Frankiwsk": "Івано-Франківськ", "Charkiw": "Харків", "Lwiw": "Львів",
}

// uaForeignStreetTypes are the English and German street type words of the name:en and name:de
// values Nominatim returns in the en and de passes. They are written as they are spelled, because
// the romanization fold changes them ("Highway" becomes "giggvai"); newUA folds them the same way.
// They are removed as type words after the line is split at hyphens, so compounds like
// "Bankowa-Straße" are covered as well.
var uaForeignStreetTypes = []string{
	"street", "avenue", "prospect", "boulevard", "square", "lane", "embankment", "descent",
	"highway", "passage", "alley", "road", "quay",
	"straße", "prospekt", "platz", "gasse", "ufer", "steig", "allee", "chaussee", "weg",
}

// uaGenericStreetTypes are the type words that never are the name of a street. If a street
// consists of type words only ("вулиця Набережна", "Naberezhna Street"), only these are removed,
// so all spellings of the street result in "naberezna".
var uaGenericStreetTypes = []string{
	"vulica", "prospekt", "bulvar", "plosa", "provulok",
	"street", "avenue", "prospect", "boulevard", "square", "lane", "road",
	"straße", "platz", "gasse", "weg",
}

// uaForeignDesignators are English designators, removed like the Ukrainian ones. They are
// written as they are spelled and folded by newUA ("house" becomes "gouse").
var uaForeignDesignators = []string{
	"flat", "apt", "apartment", "building", "bldg", "unit", "suite", "floor", "room", "house",
	"entrance",
}

// uaCountryNames are skipped in the city ("Ukraine, Kyiv").
var uaCountryNames = []string{"ukraine", "ukraina", "україна", "украина", "ua"}

// uaOrdinal matches a number with a grammatical suffix ("1-го Травня", "2-га лінія").
var uaOrdinal = regexp.MustCompile(`\b[0-9]+-[a-z]{1,3}\b`)

func newUA() (*UA, error) {
	ua := &UA{
		// Apostrophes are unified. Decomposed й, ї and ё are composed, otherwise latinFolder
		// would remove their combining mark.
		fold: strings.NewReplacer("’", "'", "ʼ", "'", "`", "'", "ʹ", "'", "ʺ", "'",
			"и\u0306", "й", "і\u0308", "ї", "е\u0308", "ё"),
		latinFold: uaLatinFold,
	}
	ua.streetTokens = make(map[string]string, len(uaStreetTokens)+len(uaForeignDesignators))
	for key, value := range uaStreetTokens {
		ua.streetTokens[key] = value
	}
	for _, word := range uaForeignDesignators {
		ua.streetTokens[ua.prepare(word)] = ""
	}
	uaAddDottedKeys(ua.streetTokens)
	ua.cityTokens = make(map[string]string, len(uaCityTokens))
	for key, value := range uaCityTokens {
		ua.cityTokens[key] = value
	}
	uaAddDottedKeys(ua.cityTokens)
	ua.cityAliases = make(map[string]string, len(uaCityAliases)+len(uaGermanCityNames))
	for key, value := range uaCityAliases {
		ua.cityAliases[key] = value
	}
	for name, ukrainian := range uaGermanCityNames {
		if key, value := cityName(ua.prepare(name), nil), cityName(ua.prepare(ukrainian), nil); key != value {
			ua.cityAliases[key] = value
		}
	}
	ua.streetTypes = make(map[string]bool, len(uaStreetTypes)+len(uaForeignStreetTypes))
	for word := range uaStreetTypes {
		ua.streetTypes[word] = true
	}
	for _, word := range uaForeignStreetTypes {
		ua.streetTypes[ua.prepare(word)] = true
	}
	ua.genericStreetTypes = make(map[string]bool, len(uaGenericStreetTypes))
	for _, word := range uaGenericStreetTypes {
		ua.genericStreetTypes[ua.prepare(word)] = true
	}
	ua.countryNames = make(map[string]bool, len(uaCountryNames))
	for _, name := range uaCountryNames {
		ua.countryNames[ua.prepare(name)] = true
	}
	return ua, nil
}

// uaAddDottedKeys adds every key without a trailing dot also with one, because replaceTokens
// keeps the dot on abbreviations like "пр-т." or "смт.".
func uaAddDottedKeys(tokens map[string]string) {
	for key, value := range tokens {
		if !strings.HasSuffix(key, ".") {
			if _, ok := tokens[key+"."]; !ok {
				tokens[key+"."] = value
			}
		}
	}
}

func init() {
	registerCountryNormalizer(func() (Normalize, error) { return newUA() })
}

func (ua *UA) GetCountryCode() string {
	return "ua"
}

// prepare lowercases s, folds the Latin romanization, transliterates Cyrillic and folds the
// remaining diacritics. Latin diacritics are folded first, so Polish and Czech style input
// ("Kijów", "Charkiw") reaches the romanization fold as plain ASCII.
func (ua *UA) prepare(s string) string {
	s = uaFoldShortI(uaDropSoftSign(latinFolder.Replace(ua.fold.Replace(strings.ToLower(s)))))
	return cyrillicToLatin.Replace(ua.latinFold.Replace(s))
}

// uaDropSoftSign removes apostrophes that stand for the soft sign in Latin input ("Sums'ka",
// "L'vivska", "Mariupol'"): an apostrophe behind a Latin letter that is followed by a consonant or
// ends the word. The apostrophe before a vowel ("Kam'ianske") is kept; in Cyrillic it is always
// followed by a vowel.
func uaDropSoftSign(s string) string {
	if strings.IndexByte(s, '\'') < 0 {
		return s
	}
	b := []byte(s)
	out := make([]byte, 0, len(b))
	for i := 0; i < len(b); i++ {
		if b[i] == '\'' && i > 0 && b[i-1] >= 'a' && b[i-1] <= 'z' &&
			(i+1 == len(b) || !uaIsWordByte(b[i+1]) || uaIsConsonant(b[i+1]) && b[i+1] != 'j') {
			continue
		}
		out = append(out, b[i])
	}
	return string(out)
}

// uaFoldShortI writes the romanized й as "j", the way ICU transliterates it. The official
// romanization writes й as "i" ("y" at the start of a word) and ї as "i" as well ("yi" at the
// start of a word), so Latin input has to be disambiguated by position. s must be lowercase.
//
//   - A word final "yi", "yy" or "iy" is the adjective ending "ий" (official, older and Russian
//     style romanization): "Kryvyi Rih" becomes "kryvij rih", like "Кривий Ріг" ("krivij rig").
//   - "i" between a vowel and a consonant is й ("Maidan", "Boiko", "Mykhailivska"), except before
//     "v", "n" and "z", where ї is more frequent ("Kyiv", "Heroiv", "Mykolaiv", "Ukrainky",
//     "proizd"). "i" between a vowel and "o" is й as well ("Maiora", "raion").
//   - "y" between "a", "e", "o", "u" and a consonant, "o" or the end of the word is й (BGN/PCGN
//     and English style: "Boyko", "Haydamatska", "Mayora", "Nikolay").
//   - A word initial "yo" is "йо" ("Yosypa" becomes "josypa"), a word initial "yi" is ї ("Yizhak"
//     becomes "izhak").
//
// "yi" inside a word is left alone, it stands for "иї" ("Kyiv").
func uaFoldShortI(s string) string {
	if strings.IndexByte(s, 'i') < 0 && strings.IndexByte(s, 'y') < 0 {
		return s
	}
	b := []byte(s)
	changed := false
	for i := 0; i < len(b); i++ {
		if b[i] != 'i' && b[i] != 'y' {
			continue
		}
		wordStart := i == 0 || !uaIsWordByte(b[i-1])
		if wordStart && b[i] == 'y' && i+1 < len(b) && (b[i+1] == 'o' || b[i+1] == 'i') {
			if b[i+1] == 'o' {
				b[i] = 'j'
			} else {
				b = append(b[:i], b[i+1:]...)
			}
			changed = true
			continue
		}
		if b[i] == 'y' && !wordStart && uaIsFullVowel(b[i-1]) &&
			(i+1 >= len(b) || !uaIsWordByte(b[i+1]) || b[i+1] == 'o' || uaIsConsonant(b[i+1])) {
			b[i] = 'j'
			changed = true
			continue
		}
		if wordStart || i+1 >= len(b) {
			continue
		}
		pair := string(b[i : i+2])
		wordEnd := i+2 >= len(b) || !uaIsWordByte(b[i+2])
		if wordEnd && (pair == "yi" || pair == "yy" || pair == "iy") {
			b[i], b[i+1] = 'i', 'j'
			changed = true
			i++
			continue
		}
		if b[i] == 'i' && uaIsVowel(b[i-1]) && (b[i+1] == 'o' ||
			uaIsConsonant(b[i+1]) && b[i+1] != 'v' && b[i+1] != 'n' && b[i+1] != 'z') {
			b[i] = 'j'
			changed = true
		}
	}
	if !changed {
		return s
	}
	return string(b)
}

func uaIsVowel(c byte) bool {
	return c == 'a' || c == 'e' || c == 'o' || c == 'u' || c == 'y'
}

// uaIsFullVowel reports whether c is a vowel that is never part of a romanized digraph with "y".
func uaIsFullVowel(c byte) bool {
	return c == 'a' || c == 'e' || c == 'o' || c == 'u'
}

func uaIsConsonant(c byte) bool {
	return c >= 'a' && c <= 'z' && !uaIsVowel(c) && c != 'i'
}

// uaIsWordByte reports whether c belongs to a word. Bytes of multi byte runes count as letters.
func uaIsWordByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 0x80
}

// PostalCode returns the five digit postal code. Kyiv codes start with 0, so a four digit code
// gets the lost leading zero back.
func (ua *UA) PostalCode(s string) (string, error) {
	digits := digitsOnly(s)
	if digits == "" && strings.TrimSpace(s) == "" {
		return "", nil
	}
	if len(digits) == 4 {
		digits = "0" + digits
	}
	// Crimea uses six digit Russian codes (29xxxx) since 2014.
	if len(digits) == 6 && strings.HasPrefix(digits, "29") {
		return digits, nil
	}
	if len(digits) != 5 {
		return digits, fmt.Errorf("not valid postalcode")
	}
	return digits, nil
}

// City returns the first part of the city without locality prefixes like "м." or "с.".
func (ua *UA) City(s string) (string, error) {
	// "Київ (Печерськ)": the part in parentheses is a district.
	if i := strings.IndexByte(s, '('); i > 0 {
		s = s[:i]
	}
	for _, part := range splitAddressLines(ua.prepare(s)) {
		part = cityName(part, ua.cityTokens)
		if part == "" || ua.countryNames[part] {
			continue
		}
		if alias, ok := ua.cityAliases[part]; ok {
			return alias, nil
		}
		return part, nil
	}
	return "", nil
}

// Street works like streetVariants, but a street that consists of type words only keeps the
// specific ones: "вулиця Набережна", "Набережна вулиця" and "Naberezhna Street" all become
// "naberezna". Parts in parentheses (former names) and ordinal numbers ("1-го") are removed.
func (ua *UA) Street(s string) ([]string, error) {
	var variants []string
	for _, line := range splitAddressLines(ua.prepare(uaRemoveParentheses(s))) {
		line = uaOrdinal.ReplaceAllString(line, " ")
		line = joinWords(lettersOnly(replaceTokens(line, ua.streetTokens)))
		if core := removeWords(line, ua.streetTypes); utf8.RuneCountInString(core) > 1 {
			line = core
		} else if core := removeWords(line, ua.genericStreetTypes); utf8.RuneCountInString(core) > 1 {
			line = core
		}
		if utf8.RuneCountInString(line) < 2 {
			continue
		}
		variants = append(variants, line)
	}
	return removeDuplicate(variants), nil
}

// uaRemoveParentheses removes the parts of s in parentheses. An unclosed part ends at the end of
// the line.
func uaRemoveParentheses(s string) string {
	if strings.IndexByte(s, '(') < 0 {
		return s
	}
	var b strings.Builder
	depth := 0
	for _, r := range s {
		switch {
		case r == '(':
			depth++
		case r == ')' && depth > 0:
			depth--
			b.WriteByte(' ')
		case r == '\n' || r == '\r' || r == ',' || r == ';' || r == '|':
			depth = 0
			b.WriteRune(r)
		case depth == 0:
			b.WriteRune(r)
		}
	}
	return b.String()
}
