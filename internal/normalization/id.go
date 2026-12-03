// SPDX-FileCopyrightText: 2025 DENIC eG and OpenPAQ contributors
// SPDX-License-Identifier: AGPL-3.0-only

package normalization

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// ID normalizes Indonesian addresses.
//
// OSM road names are written out ("Jalan Jenderal Sudirman"), while users abbreviate them
// ("Jl. Jend. Sudirman"). Street type words, titles and initials are therefore removed instead
// of expanded: both forms become "sudirman", which Nominatim also accepts as search term.
// Nominatim returns cities and regencies without "Kota"/"Kabupaten" ("Bogor"), so these prefixes
// are removed from the input. Words in the spelling used until 1972 ("Soerabaja", "Tjilatjap")
// are converted to the current spelling.
type ID struct {
	fold              *strings.Replacer
	foreignWords      map[string]string
	streetMarkers     map[string]bool
	streetTypes       map[string]bool
	streetTitles      map[string]bool
	numberWords       map[string]bool
	valueDesignators  map[string]bool
	adminWords        map[string]bool
	cutWords          map[string]bool
	romanNumerals     map[string]bool
	spellingKept      map[string]bool
	cityAbbreviations map[string]string
	kotaNames         map[string]bool
	cityPrefixes      map[string]bool
	citySuffixes      map[string]bool
	directions        map[string]string
	regions           map[string]bool
	cityAliases       map[string]string
}

// idFold removes apostrophes, Jum'at and Jumat are the same word.
var idFold = strings.NewReplacer(
	"'", "", "’", "", "‘", "", "`", "", "´", "", "ʻ", "", "ʼ", "",
)

// idForeignWords maps English and German names of islands and provinces to the Indonesian ones.
var idForeignWords = map[string]string{
	"java": "jawa", "sumatra": "sumatera", "celebes": "sulawesi", "borneo": "kalimantan",
	"moluccas": "maluku",
	"westjava": "jawa barat", "zentraljava": "jawa tengah", "ostjava": "jawa timur",
	"westsumatra": "sumatera barat", "nordsumatra": "sumatera utara", "sudsumatra": "sumatera selatan",
}

// idStreetMarkers identify the part of the street field that holds the street ("Jl.", "Gang").
var idStreetMarkers = map[string]bool{
	"jalan": true, "jln": true, "jl": true, "djalan": true, "gang": true, "gg": true,
	"lorong": true, "lr": true, "lrg": true, "jalur": true,
}

// idStreetTypes are removed from street lines: street types, housing estates, settlements and
// English type words of name:en. Words
// without a vowel (jl, gg, rt, rw, hj, dr, kh, mh) are removed in general, see idHasVowel.
var idStreetTypes = map[string]bool{
	// street types
	"jalan": true, "djalan": true, "gang": true, "lorong": true, "jalur": true, "raya": true,
	"bypass": true,
	"pass":   true, "street": true, "road": true, "avenue": true, "alley": true, "lane": true,
	// housing estates and buildings
	"komplek": true, "kompleks": true, "komp": true, "kompl": true, "perumahan": true, "perum": true,
	"ruko": true, "apartemen": true, "apartement": true, "apt": true, "gedung": true,
	// settlements
	"kampung": true, "dusun": true, "lingkungan": true, "ling": true, "lingk": true,
}

// idStreetTitles are titles of the persons streets are named after. They are removed like type
// words, except as last word, where they are part of the name ("Jalan Raja Ali Haji").
var idStreetTitles = map[string]bool{
	"jenderal": true, "jendral": true, "jend": true, "letnan": true, "let": true, "letjen": true,
	"letjend": true, "mayor": true, "mayjen": true, "mayjend": true, "brigadir": true,
	"brigjen": true, "brigjend": true, "kolonel": true, "kol": true, "letkol": true,
	"kapten": true, "kapt": true, "laksamana": true, "laks": true, "laksda": true, "laksma": true,
	"marsekal": true, "marsda": true, "marsma": true, "haji": true, "hajjah": true, "kyai": true,
	"kiai": true, "ir": true, "prof": true, "profesor": true, "doktor": true, "dra": true,
	"insinyur": true, "raden": true, "teuku": true, "teungku": true, "tengku": true,
	"tuanku": true, "cut": true, "andi": true, "pangeran": true, "pendeta": true, "ki": true,
	"nyi": true, "nyai": true,
	"ajeng": true,
}

// idNumberWords are removed when they start the name ("Jalan Tujuh Belas Agustus" vs
// "Jl. 17 Agustus", digits are removed anyway), but kept elsewhere ("Mangga Dua").
var idNumberWords = map[string]bool{
	"satu": true, "dua": true, "tiga": true, "empat": true, "lima": true, "enam": true,
	"tujuh": true, "delapan": true, "sembilan": true, "sepuluh": true, "sebelas": true,
	"belas": true, "puluh": true, "ratus": true,
}

// idValueDesignators are removed together with a following value: a token with a digit or a
// single letter ("No. 12A", "Kav. 52-53", "Lt. 3"), after "blok" also two letters ("Blok AB").
var idValueDesignators = map[string]bool{
	"no": true, "nomor": true, "nomer": true, "blok": true, "kav": true, "kaveling": true,
	"kavling": true, "lt": true, "lantai": true, "unit": true, "tower": true,
}

// idAdminWords start lines of the street field that hold an administrative level
// ("Kel. Cempaka Putih", "Kec. Kuta", "DKI Jakarta").
var idAdminWords = map[string]bool{
	"kel": true, "kelurahan": true, "kec": true, "kecamatan": true, "desa": true, "ds": true,
	"dki": true, "dkj": true, "daerah": true, "kab": true, "kabupaten": true, "kota": true,
	"kotamadya": true, "kodya": true, "prov": true, "provinsi": true, "propinsi": true,
	"kode": true, "kodepos": true,
}

// idCutWords end the street when they follow the street name in a one line address
// ("Jl. Mawar No 5 RT 2 Kel. Sukamaju", "Jl. Mawar Perum Griya Indah").
var idCutWords = map[string]bool{
	"rt": true, "rw": true, "kel": true, "kelurahan": true, "kec": true, "kecamatan": true,
	"desa": true, "ds": true, "kab": true, "kabupaten": true, "kota": true, "kotamadya": true,
	"prov": true, "provinsi": true, "dki": true,
	"perum": true, "perumahan": true, "komplek": true, "kompleks": true, "komp": true,
	"ruko": true, "apartemen": true,
}

// idRomanNumerals are removed from streets ("Gang Mawar II").
var idRomanNumerals = map[string]bool{
	"ii": true, "iii": true, "iv": true, "vi": true, "vii": true, "viii": true, "ix": true,
	"xi": true, "xii": true, "xiii": true, "xiv": true, "xv": true, "xvi": true, "xvii": true,
	"xviii": true, "xix": true, "xx": true,
}

// idSpellingKept are words that contain "oe", "dj" or "tj" in their current spelling.
var idSpellingKept = map[string]bool{
	"nanggroe": true, "soe": true,
}

// idCityAbbreviations are expanded before words without a vowel are removed from the city.
var idCityAbbreviations = map[string]string{
	"jkt": "jakarta", "bdg": "bandung", "sby": "surabaya", "smg": "semarang", "mlg": "malang",
	"dps": "denpasar", "mks": "makassar", "plg": "palembang", "jogja": "yogyakarta",
	"tj": "tanjung", "tg": "tanjung", "tjg": "tanjung", "sel": "selatan",
	"kep": "kepulauan", "sg": "sungai",
	"ntb": "nusa tenggara barat", "ntt": "nusa tenggara timur", "nad": "aceh",
}

// idKotaNames form a name with a preceding "kota" instead of it meaning "city of" ("Kota Baru",
// "Kota Agung"). Names OSM writes as one word (true: Kotabaru, Kotagede, Kotawaringin, Kotabumi,
// Kotamobagu) are joined, the others keep "kota" as a separate word.
var idKotaNames = map[string]bool{
	"baru": true, "gede": true, "waringin": true, "bumi": true, "mobagu": true,
	"agung": false, "bambu": false, "pinang": false, "bangun": false, "besi": false,
	"fajar": false, "juang": false, "raja": false,
}

// idCityPrefixes are removed from the start of the city as long as a name remains ("Kota
// Bogor", "Kab. Bandung", "DKI Jakarta", "Daerah Istimewa Yogyakarta", "Special Capital Region
// of Jakarta"). They are not removed elsewhere, "Lima Puluh Kota" is a regency.
var idCityPrefixes = map[string]bool{
	"kota": true, "kotamadya": true, "kodya": true, "kab": true, "kabupaten": true,
	"administrasi": true, "adm": true, "kec": true, "kecamatan": true, "kel": true,
	"kelurahan": true, "desa": true, "ds": true, "prov": true, "provinsi": true, "propinsi": true,
	"dki": true, "dkj": true, "dk": true, "di": true, "daerah": true, "khusus": true,
	"ibukota": true, "ibu": true, "istimewa": true,
	"special": true, "capital": true, "region": true, "of": true, "province": true, "city": true,
	"administrative": true,
	// German names of the de pass ("Besondere Hauptstadtregion Jakarta", "Sonderregion Yogyakarta")
	"besondere": true, "hauptstadtregion": true, "sonderregion": true,
}

// idCitySuffixes are removed from the end of the city ("Bandung City", "Bogor Regency").
var idCitySuffixes = map[string]bool{
	"city": true, "regency": true, "province": true, "administrative": true, "kabupaten": true,
	"kab": true,
}

// idDirections maps English and German direction words. In English and German they precede the
// name ("South Jakarta", "Ost-Java"), in Indonesian they follow it ("Jakarta Selatan").
var idDirections = map[string]string{
	"north": "utara", "south": "selatan", "east": "timur", "west": "barat", "central": "tengah",
	"southeast": "tenggara", "northeast": "timur laut", "southwest": "barat daya",
	"northwest": "barat laut",
	"nord":      "utara", "sud": "selatan", "ost": "timur", "zentral": "tengah", "mittel": "tengah",
}

// idRegions are provinces and the country. A city part holding one of them is skipped if
// another part follows ("Jawa Barat, Bandung").
var idRegions = map[string]bool{
	"indonesia": true, "aceh": true, "sumatera utara": true, "sumatera barat": true, "riau": true,
	"kepulauan riau": true, "jambi": true, "bengkulu": true, "sumatera selatan": true,
	"kepulauan bangka belitung": true, "bangka belitung": true, "lampung": true, "banten": true,
	"jakarta": true, "jawa barat": true, "jawa tengah": true, "yogyakarta": true,
	"jawa timur": true, "bali": true, "nusa tenggara barat": true, "nusa tenggara timur": true,
	"kalimantan barat": true, "kalimantan tengah": true, "kalimantan selatan": true,
	"kalimantan timur": true, "kalimantan utara": true, "sulawesi utara": true,
	"sulawesi tengah": true, "sulawesi selatan": true, "sulawesi tenggara": true,
	"sulawesi barat": true, "gorontalo": true, "maluku": true, "maluku utara": true,
	"papua": true, "papua barat": true, "papua barat daya": true, "papua selatan": true,
	"papua tengah": true, "papua pegunungan": true,
}

// idCityAliases maps nicknames, abbreviations and historic names (in their normalized form) to
// the name Nominatim returns. Names in the old spelling are converted by idModernSpelling first
// and only need an entry if the result still differs.
var idCityAliases = map[string]string{
	"jakpus": "jakarta pusat", "jaksel": "jakarta selatan", "jaktim": "jakarta timur",
	"jakbar": "jakarta barat", "jakut": "jakarta utara", "jakarta tengah": "jakarta pusat", "batavia": "jakarta",
	"jakarta raya": "jakarta", "thousand islands": "kepulauan seribu",
	"jogjakarta": "yogyakarta", "yogya": "yogyakarta", "jokyakarta": "yogyakarta",
	"jokya": "yogyakarta", "ngayogyakarta": "yogyakarta", "diy": "yogyakarta",
	"solo": "surakarta", "buitenzorg": "bogor",
	"ujung pandang": "makassar", "makasar": "makassar", "macassar": "makassar",
	"menado": "manado", "hollandia": "jayapura", "sukarnapura": "jayapura",
	"sukarnopura": "jayapura", "kutaraja": "banda aceh", "amboina": "ambon",
	"fort de kock": "bukittinggi", "pakanbaru": "pekanbaru", "pekan baru": "pekanbaru",
	"tanjungkarang": "bandar lampung", "tanjung karang": "bandar lampung",
	"telukbetung": "bandar lampung", "teluk betung": "bandar lampung",
	"tanjung karang telukbetung": "bandar lampung", "tanjungkarang telukbetung": "bandar lampung",
	"tangsel": "tangerang selatan", "kepulauan thousand": "kepulauan seribu",
	"highland papua":           "papua pegunungan",
	"nanggroe aceh darussalam": "aceh", "kepri": "kepulauan riau",
}

func newID() (*ID, error) {
	return &ID{
		fold:              idFold,
		foreignWords:      idForeignWords,
		streetMarkers:     idStreetMarkers,
		streetTypes:       idStreetTypes,
		streetTitles:      idStreetTitles,
		numberWords:       idNumberWords,
		valueDesignators:  idValueDesignators,
		adminWords:        idAdminWords,
		cutWords:          idCutWords,
		romanNumerals:     idRomanNumerals,
		spellingKept:      idSpellingKept,
		cityAbbreviations: idCityAbbreviations,
		kotaNames:         idKotaNames,
		cityPrefixes:      idCityPrefixes,
		citySuffixes:      idCitySuffixes,
		directions:        idDirections,
		regions:           idRegions,
		cityAliases:       idCityAliases,
	}, nil
}

func init() {
	registerCountryNormalizer(func() (Normalize, error) { return newID() })
}

func (id *ID) GetCountryCode() string {
	return "id"
}

// tokens lowercases a line, removes apostrophes and diacritics, splits it at everything that is
// neither a letter nor a digit and translates English and German names. The spelling is not
// converted yet, so abbreviations like "Letjen" or "Tj." are still recognized.
func (id *ID) tokens(line string) []string {
	line = latinFolder.Replace(id.fold.Replace(strings.ToLower(line)))
	fields := strings.FieldsFunc(line, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	tokens := make([]string, 0, len(fields))
	for _, field := range fields {
		if translated, ok := id.foreignWords[field]; ok {
			tokens = append(tokens, strings.Fields(translated)...)
			continue
		}
		tokens = append(tokens, field)
	}
	return tokens
}

// idModernSpelling converts a word in the spelling used until 1972 to the current one: oe to u,
// dj to j, tj to c, nj to ny, sj to sy, ch to kh and j to y ("Soerabaja" to "surabaya",
// "Tjiandjoer" to "cianjur"). Only words that contain "oe", "dj" or "tj" are converted. These
// don't occur in the current spelling, while j, nj, sj and ch do ("Banjar", "masjid").
func idModernSpelling(word string) string {
	if !strings.Contains(word, "oe") && !strings.Contains(word, "dj") && !strings.Contains(word, "tj") {
		return word
	}
	// dj should become j, but the replace command below turns j into y
	// We protect dj by temporarily setting it to \x00
	// example: tjiandjoer -> tjian\x00oer -> cian\x00ur -> cianjur
	word = strings.ReplaceAll(word, "dj", "\x00")
	word = strings.NewReplacer("oe", "u", "tj", "c", "nj", "ny", "sj", "sy", "ch", "kh", "j", "y").Replace(word)
	return strings.ReplaceAll(word, "\x00", "j")
}

// modernSpelling converts every word except the ones that keep their spelling.
func (id *ID) modernSpelling(words []string) []string {
	converted := make([]string, len(words))
	for i, word := range words {
		if id.spellingKept[word] {
			converted[i] = word
			continue
		}
		converted[i] = idModernSpelling(word)
	}
	return converted
}

// idHasVowel reports whether word contains a vowel. Indonesian words always do, so words without
// one are abbreviations (jl, gg, rt, rw, hj, dr, kh, mh, hr, mt).
func idHasVowel(word string) bool {
	return strings.ContainsAny(word, "aeiouy")
}

func idHasDigit(word string) bool {
	return strings.ContainsAny(word, "0123456789")
}

// PostalCode returns the five digit postal code. Indonesian codes don't start with 0, so there
// is no leading zero to restore.
func (id *ID) PostalCode(s string) (string, error) {
	digits := digitsOnly(s)
	if digits == "" && strings.TrimSpace(s) == "" {
		return "", nil
	}
	if len(digits) != 5 || digits[0] == '0' {
		return digits, fmt.Errorf("not valid postalcode")
	}
	return digits, nil
}

// Street returns the street names of the lines of s.
//
// If a line contains a street marker (Jalan, Gang, Lorong), it starts there and ends before the
// next RT/RW, administrative or housing estate word, and lines without a marker are dropped. A
// full address in the street field ("Desa Sukamaju, Jl. Mawar No 5 RT 2 Kel. Sukamaju") thus
// only results in the street. Without any marker, lines starting with an administrative word
// are dropped.
//
// A line yields its name in the current spelling. If that differs from the spelling of the
// input, the name in the input spelling is added: OSM keeps the old spelling in some names
// ("Jalan Prof. Dr. Moestopo") and has the current one in others ("Jalan Jenderal Sudirman"),
// and Nominatim only finds the spelling OSM uses. The OSM name yields the same two values.
func (id *ID) Street(s string) ([]string, error) {
	type line struct {
		tokens []string
		marked bool
	}
	var lines []line
	anyMarked := false
	for _, text := range splitAddressLines(s) {
		tokens := id.tokens(text)
		if len(tokens) == 0 {
			continue
		}
		marker := -1
		for i, token := range tokens {
			if id.streetMarkers[token] {
				marker = i
				break
			}
		}
		if marker < 0 {
			if id.adminWords[tokens[0]] {
				continue
			}
			lines = append(lines, line{tokens: tokens})
			continue
		}
		tokens = tokens[marker:]
		for i := 2; i < len(tokens); i++ {
			if id.isCut(tokens, i) {
				tokens = tokens[:i]
				break
			}
		}
		lines = append(lines, line{tokens: tokens, marked: true})
		anyMarked = true
	}

	var variants []string
	for _, l := range lines {
		if anyMarked && !l.marked {
			continue
		}
		words := id.streetWords(l.tokens)
		if len(words) == 0 {
			continue
		}
		modern := strings.Join(id.modernSpelling(words), " ")
		variants = append(variants, modern)
		if original := strings.Join(words, " "); original != modern {
			variants = append(variants, original)
		}
	}
	return removeDuplicate(variants), nil
}

// isCut reports whether the street ends before tokens[i], which is a following street marker
// ("Jl. Raya Bogor Gg. Mawar") or an RT/RW, administrative or housing estate word. The marker and
// the first name word are never cut ("Jl. Desa Sukamaju"), and neither is a final word ("Jalan
// Taman Kota") or "kota" forming a name ("Jl. Raya Kota Baru").
func (id *ID) isCut(tokens []string, i int) bool {
	token := tokens[i]
	if id.streetMarkers[token] {
		return true
	}
	if !id.cutWords[token] || i == len(tokens)-1 {
		return false
	}
	if _, ok := id.kotaNames[tokens[i+1]]; ok && token == "kota" {
		return false
	}
	return true
}

// isTypeOrTitle reports whether word is a type word, or a title that is not the last word. The
// current spelling is checked as well ("Djend", "Tjut", "Adjeng").
func (id *ID) isTypeOrTitle(word string, last bool) bool {
	modern := idModernSpelling(word)
	if id.streetTypes[word] || id.streetTypes[modern] {
		return true
	}
	return !last && (id.streetTitles[word] || id.streetTitles[modern])
}

// streetWords returns the name words of a street line: designators with their values, numbers,
// single letters, words without a vowel, Roman numerals, type words and titles, leading number
// words and short initials ("RA Kartini", "HOS Cokroaminoto") are removed.
func (id *ID) streetWords(tokens []string) []string {
	var words []string
	for i := 0; i < len(tokens); i++ {
		token := tokens[i]
		if id.valueDesignators[token] {
			if next := i + 1; next < len(tokens) {
				value := tokens[next]
				if idHasDigit(value) || len(value) == 1 || (token == "blok" && len(value) == 2) {
					i = next
					continue
				}
			}
			// "Tower" and "Unit" without a value are words ("Jalan Tower").
			if token != "tower" && token != "unit" {
				continue
			}
		}
		if idHasDigit(token) || len(token) < 2 || !idHasVowel(token) || id.romanNumerals[token] {
			continue
		}
		words = append(words, token)
	}

	var core []string
	for i, word := range words {
		if !id.isTypeOrTitle(word, i == len(words)-1) {
			core = append(core, word)
		}
	}
	if len(core) > 0 {
		words = core
	} else if named := idRemoveWords(words, id.streetMarkers); len(named) > 0 {
		// A street of type words only: "Jalan Raya" and "Jl. Raya" both become "raya".
		words = named
	}
	for len(words) > 1 && id.numberWords[words[0]] {
		words = words[1:]
	}
	// Initials written without dots ("RA Kartini", "DI Panjaitan", "HOS Cokroaminoto") are
	// removed before the last word, with dots they are single letters. Words of two letters are
	// initials, words of three letters only if known, others are names ("Ali", "Air", "Gus").
	if len(words) > 1 {
		last := words[len(words)-1]
		var kept []string
		for _, word := range words[:len(words)-1] {
			if len(word) > 3 || (len(word) == 3 && !idInitials[word]) {
				kept = append(kept, word)
			}
		}
		words = append(kept, last)
	}
	return words
}

// idInitials are initials of three letters that contain a vowel and are written without dots.
var idInitials = map[string]bool{
	"hos": true, "kha": true, "abd": true,
}

// City returns the city without administrative words. English direction words and island names
// are translated and known aliases are replaced. The first part of s is used, unless it is a
// province or the country and another part follows.
func (id *ID) City(s string) (string, error) {
	if i := strings.IndexByte(s, '('); i > 0 {
		s = s[:i]
	}
	region := ""
	for _, part := range splitAddressLines(s) {
		city := id.cityName(part)
		if city == "" {
			continue
		}
		if id.regions[city] {
			if region == "" || region == "indonesia" {
				region = city
			}
			continue
		}
		return city, nil
	}
	return region, nil
}

func (id *ID) cityName(part string) string {
	var words []string
	for _, token := range id.tokens(part) {
		if expanded, ok := id.cityAbbreviations[token]; ok {
			words = append(words, strings.Fields(expanded)...)
			continue
		}
		if idHasDigit(token) || len(token) < 2 || !idHasVowel(token) {
			continue
		}
		words = append(words, token)
	}

	for i := 0; i+1 < len(words); i++ {
		if joined, ok := id.kotaNames[words[i+1]]; ok && joined && words[i] == "kota" {
			words = slices.Replace(words, i, i+2, "kota"+words[i+1])
		}
	}
	for len(words) > 1 && id.cityPrefixes[words[0]] {
		if _, ok := id.kotaNames[words[1]]; ok && words[0] == "kota" {
			break
		}
		words = words[1:]
	}
	for len(words) > 1 {
		last, before := words[len(words)-1], words[len(words)-2]
		// "Bogor Kota", but not the regency "Lima Puluh Kota".
		if !id.citySuffixes[last] && (last != "kota" || before == "puluh") {
			break
		}
		words = words[:len(words)-1]
	}
	// "Riau Islands" is "Kepulauan Riau".
	if len(words) > 1 && words[len(words)-1] == "islands" {
		words = append([]string{"kepulauan"}, words[:len(words)-1]...)
	}
	// "South West Papua" is "Papua Barat Daya".
	if len(words) > 2 && (words[0] == "north" || words[0] == "south") && (words[1] == "east" || words[1] == "west") {
		words = append([]string{words[0] + words[1]}, words[2:]...)
	}
	if len(words) > 1 {
		if direction, ok := id.directions[words[0]]; ok {
			words = words[1:]
			words = append(words, strings.Fields(direction)...)
		}
	}

	city := strings.Join(id.modernSpelling(words), " ")
	if alias, ok := id.cityAliases[city]; ok {
		return alias
	}
	return city
}

// idRemoveWords returns words without the ones contained in remove.
func idRemoveWords(words []string, remove map[string]bool) []string {
	var kept []string
	for _, word := range words {
		if !remove[word] {
			kept = append(kept, word)
		}
	}
	return kept
}
