// SPDX-FileCopyrightText: 2025 DENIC eG and OpenPAQ contributors
// SPDX-License-Identifier: AGPL-3.0-only

package normalization

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type US struct {
	rePostalCode          *regexp.Regexp
	reSpacedOrdinal       *regexp.Regexp
	reSpecialCharacters   *regexp.Regexp
	reNumbers             *regexp.Regexp
	reNonNumbers          *regexp.Regexp
	reNorth               *regexp.Regexp
	reSouth               *regexp.Regexp
	reWest                *regexp.Regexp
	reEast                *regexp.Regexp
	reNorthEast           *regexp.Regexp
	reNorthWest           *regexp.Regexp
	reSouthEast           *regexp.Regexp
	reSouthWest           *regexp.Regexp
	reUnitDesignators     *regexp.Regexp
	reNumberRange         *regexp.Regexp
	reInterstate          *regexp.Regexp
	reStreetSuffix        *regexp.Regexp
	streetSuffixExpansion map[string]string
	reStreetNumberPersist *regexp.Regexp
	reUnitNumber          *regexp.Regexp
	reCityWord            *regexp.Regexp
}

var directionalWords = map[string]bool{
	"north":     true,
	"south":     true,
	"east":      true,
	"west":      true,
	"northeast": true,
	"northwest": true,
	"southeast": true,
	"southwest": true,
}

// USDirectionalWords returns the normalized directional words (sorted). They can be
// missing on one side when comparing US streets ("bowerman drive" vs "southwest bowerman drive").
func USDirectionalWords() []string {
	words := make([]string, 0, len(directionalWords))
	for w := range directionalWords {
		words = append(words, w)
	}
	sort.Strings(words)
	return words
}

var usStreetSuffixes = map[string]string{
	"rd":   "road",
	"dr":   "drive",
	"ave":  "avenue",
	"blvd": "boulevard",
	"hwy":  "highway",
	"pkwy": "parkway",
	"ln":   "lane",
	"ct":   "court",
	"pl":   "place",
	"cir":  "circle",
	"ter":  "terrace",
	"terr": "terrace",
	"trl":  "trail",
	"sq":   "square",
	"xing": "crossing",
	"jct":  "junction",
	"rte":  "route",
	"mnr":  "manor",
	"vlg":  "village",
	"vly":  "valley",
	"hts":  "heights",
	"grn":  "green",
	"holw": "hollow",
	"knl":  "knoll",
	"lndg": "landing",
	"mdws": "meadows",
	"plz":  "plaza",
	"pt":   "point",
	"rdg":  "ridge",
	"riv":  "river",
	"shrs": "shores",
	"spg":  "spring",
	"sta":  "station",
	"trce": "trace",
	"cv":   "cove",
	"byp":  "bypass",
	"expy": "expressway",
	"fwy":  "freeway",
	"crk":  "creek",
	"grv":  "grove",
	"hbr":  "harbor",
	"lk":   "lake",
	"mtn":  "mountain",
}

// usStreetNameWords are abbreviations that appear inside street names
// (e.g. "Mt Vernon Ave") but are not street types.
var usStreetNameWords = map[string]string{
	"mt": "mount",
	"ft": "fort",
}

// usStreetTypes returns all full street type words (sorted, deduplicated),
// used to recognise ordinal street names such as "21st way".
func usStreetTypes() []string {
	seen := map[string]bool{"street": true, "way": true}
	for _, v := range usStreetSuffixes {
		seen[v] = true
	}
	types := make([]string, 0, len(seen))
	for v := range seen {
		types = append(types, v)
	}
	sort.Strings(types)
	return types
}

// ordinalSuffix returns the English ordinal suffix for n (1 -> "st", 12 -> "th", 23 -> "rd").
func ordinalSuffix(n int) string {
	if n%100 >= 11 && n%100 <= 13 {
		return "th"
	}
	switch n % 10 {
	case 1:
		return "st"
	case 2:
		return "nd"
	case 3:
		return "rd"
	default:
		return "th"
	}
}

var usUnitDesignators = []string{
	"floor", "fl", "suite", "ste", "apt", "apartment", "unit",
	"bldg", "building", "dept", "hngr", "lbby", "lot", "ofc",
	"office", "ph", "pier", "rm", "room", "slip", "spc", "space",
	"stop", "trlr", "trailer",
}

func newUS() (*US, error) {
	// first run of at least 5 digits (ZIP or ZIP+4 without dash)
	rePostalCode, err := regexp.Compile(`\d{5,}`)
	if err != nil {
		return nil, err
	}

	// ordinal written with a space, e.g. "3 rd"
	reSpacedOrdinal, err := regexp.Compile(`\b(\d+)\s+(st|nd|rd|th)\b`)
	if err != nil {
		return nil, err
	}

	reSpecialCharacters, err := regexp.Compile(`[+/(){}\[\]<>!§'$%&=?*#€¿_".:;]`)
	if err != nil {
		return nil, err
	}

	reNumbers, err := regexp.Compile(`(\d+)`)
	if err != nil {
		return nil, err
	}

	reNonNumbers, err := regexp.Compile(`(\D+)`)
	if err != nil {
		return nil, err
	}

	reNorth, err := regexp.Compile(`\bn\b`)
	if err != nil {
		return nil, err
	}

	reSouth, err := regexp.Compile(`\bs\b`)
	if err != nil {
		return nil, err
	}

	reWest, err := regexp.Compile(`\bw\b`)
	if err != nil {
		return nil, err
	}

	reEast, err := regexp.Compile(`\be\b`)
	if err != nil {
		return nil, err
	}

	reNorthEast, err := regexp.Compile(`\bne\b`)
	if err != nil {
		return nil, err
	}

	reNorthWest, err := regexp.Compile(`\bnw\b`)
	if err != nil {
		return nil, err
	}

	reSouthEast, err := regexp.Compile(`\bse\b`)
	if err != nil {
		return nil, err
	}

	reSouthWest, err := regexp.Compile(`\bsw\b`)
	if err != nil {
		return nil, err
	}

	// unit designator together with an optional identifier ("apt 5b", "suite 100", "unit b", "unit 2-b"),
	// or an ordinal floor ("2nd floor", "3rd fl")
	reUnitDesignators, err := regexp.Compile(`\b\d+(?:st|nd|rd|th)\s+(?:floor|fl)\b|\b(?:` + strings.Join(usUnitDesignators, "|") + `)\b(?:\s+(?:\d+(?:-?[a-z]|-\d+)?|[a-z](?:-?\d+)?)\b)?`)
	if err != nil {
		return nil, err
	}

	// hyphenated house numbers as used in Queens ("123-45 queens blvd")
	reNumberRange, err := regexp.Compile(`\b(\d+)-(\d+)\b`)
	if err != nil {
		return nil, err
	}

	// interstate shorthand ("i-95", "i95")
	reInterstate, err := regexp.Compile(`\bi-?(\d+)\b`)
	if err != nil {
		return nil, err
	}

	expansion := make(map[string]string, len(usStreetSuffixes)+len(usStreetNameWords))
	for k, v := range usStreetSuffixes {
		expansion[k] = v
	}
	for k, v := range usStreetNameWords {
		expansion[k] = v
	}
	suffixKeys := make([]string, 0, len(expansion))
	for k := range expansion {
		suffixKeys = append(suffixKeys, k)
	}
	sort.Strings(suffixKeys)
	reStreetSuffix, err := regexp.Compile(`\b(` + strings.Join(suffixKeys, "|") + `)\b`)
	if err != nil {
		return nil, err
	}

	reStreetNumberPersist, err := regexp.Compile(`(\d+\s?)(st|nd|rd|th)\s?(` + strings.Join(usStreetTypes(), "|") + `)\b`)
	if err != nil {
		return nil, err
	}

	reUnitNumber, err := regexp.Compile(`\b\d+[a-z]\b`)
	if err != nil {
		return nil, err
	}

	reCityWord, err := regexp.Compile(`\b(st|mt|ft)\b`)
	if err != nil {
		return nil, err
	}

	return &US{
		rePostalCode:          rePostalCode,
		reSpacedOrdinal:       reSpacedOrdinal,
		reSpecialCharacters:   reSpecialCharacters,
		reNumbers:             reNumbers,
		reNonNumbers:          reNonNumbers,
		reNorth:               reNorth,
		reSouth:               reSouth,
		reWest:                reWest,
		reEast:                reEast,
		reNorthEast:           reNorthEast,
		reNorthWest:           reNorthWest,
		reSouthEast:           reSouthEast,
		reSouthWest:           reSouthWest,
		reUnitDesignators:     reUnitDesignators,
		reNumberRange:         reNumberRange,
		reInterstate:          reInterstate,
		reStreetSuffix:        reStreetSuffix,
		streetSuffixExpansion: expansion,
		reStreetNumberPersist: reStreetNumberPersist,
		reUnitNumber:          reUnitNumber,
		reCityWord:            reCityWord,
	}, nil
}

func init() {
	registerCountryNormalizer(func() (Normalize, error) { return newUS() })
}

func (us *US) GetCountryCode() string {
	return "us"
}

func (us *US) City(s string) (string, error) {
	normalizedCity := strings.ToLower(s)
	normalizedCity = strings.TrimSpace(normalizedCity)
	normalizedCity = us.reSpecialCharacters.ReplaceAllString(normalizedCity, "")
	normalizedCity = us.reNumbers.ReplaceAllString(normalizedCity, "")

	normalizedCity = us.reCityWord.ReplaceAllStringFunc(normalizedCity, func(m string) string {
		switch m {
		case "st":
			return "saint"
		case "mt":
			return "mount"
		case "ft":
			return "fort"
		default:
			return m
		}
	})

	normalizedCity = strings.Join(strings.Fields(normalizedCity), " ")

	return normalizedCity, nil
}

func (us *US) PostalCode(s string) (string, error) {
	normalizedPostalCode := us.rePostalCode.FindString(s)
	if normalizedPostalCode == "" {
		// no 5-digit block found: fall back to all digits
		normalizedPostalCode = us.reNonNumbers.ReplaceAllString(s, "")
	}
	if len(normalizedPostalCode) > 5 {
		normalizedPostalCode = normalizedPostalCode[:5]
	}

	return normalizedPostalCode, nil
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// usSpelledHouseNumbers are house numbers written as words ("One Apple Park Way").
// OSM keeps the house number separate from the road name, so they are dropped.
var usSpelledHouseNumbers = map[string]bool{
	"one": true, "two": true, "three": true, "four": true, "five": true,
	"six": true, "seven": true, "eight": true, "nine": true, "ten": true,
}

// stripSpelledHouseNumber removes a spelled house number at the start of an
// address line, but only if something follows it. Number words elsewhere in
// the line are kept ("NE One Microsoft Way" is the actual OSM road name).
func stripSpelledHouseNumber(line string) string {
	tokens := strings.Fields(line)
	if len(tokens) > 1 && usSpelledHouseNumbers[tokens[0]] {
		tokens = tokens[1:]
	}
	return strings.Join(tokens, " ")
}

func disambiguateSaint(line string) string {
	tokens := strings.Fields(line)
	for i, tok := range tokens {
		if tok != "st" {
			continue
		}

		isStreet := true
		for _, rest := range tokens[i+1:] {
			if directionalWords[rest] || isAllDigits(rest) || len(rest) == 1 {
				continue
			}
			isStreet = false
			break
		}

		if isStreet {
			tokens[i] = "street"
		} else {
			tokens[i] = "saint"
		}
	}
	return strings.Join(tokens, " ")
}

func (us *US) Street(s string) ([]string, error) {
	normalizedStreet := strings.ToLower(s)
	normalizedStreet = strings.TrimSpace(normalizedStreet)

	normalizedStreet = strings.ReplaceAll(normalizedStreet, "\n", "|")
	normalizedStreet = strings.ReplaceAll(normalizedStreet, ",", "|")

	normalizedStreet = us.reSpecialCharacters.ReplaceAllString(normalizedStreet, "")

	normalizedStreet = us.reInterstate.ReplaceAllString(normalizedStreet, "interstate $1")

	// "3 rd" -> "3rd", but only if the suffix fits the number ("100 st charles" stays)
	normalizedStreet = us.reSpacedOrdinal.ReplaceAllStringFunc(normalizedStreet, func(m string) string {
		sub := us.reSpacedOrdinal.FindStringSubmatch(m)
		n, err := strconv.Atoi(sub[1])
		if err != nil || ordinalSuffix(n) != sub[2] {
			return m
		}
		return sub[1] + sub[2]
	})

	// remove units before expanding directions, so "apt e" does not become "east"
	normalizedStreet = us.reUnitDesignators.ReplaceAllString(normalizedStreet, "")
	normalizedStreet = us.reNumberRange.ReplaceAllString(normalizedStreet, "$1 $2")
	normalizedStreet = us.reUnitNumber.ReplaceAllString(normalizedStreet, "")

	normalizedStreet = us.reNorth.ReplaceAllString(normalizedStreet, "north")
	normalizedStreet = us.reSouth.ReplaceAllString(normalizedStreet, "south")
	normalizedStreet = us.reWest.ReplaceAllString(normalizedStreet, "west")
	normalizedStreet = us.reEast.ReplaceAllString(normalizedStreet, "east")
	normalizedStreet = us.reNorthEast.ReplaceAllString(normalizedStreet, "northeast")
	normalizedStreet = us.reNorthWest.ReplaceAllString(normalizedStreet, "northwest")
	normalizedStreet = us.reSouthEast.ReplaceAllString(normalizedStreet, "southeast")
	normalizedStreet = us.reSouthWest.ReplaceAllString(normalizedStreet, "southwest")

	normalizedStreet = us.reStreetSuffix.ReplaceAllStringFunc(normalizedStreet, func(m string) string {
		return us.streetSuffixExpansion[m]
	})

	segments := strings.Split(normalizedStreet, "|")
	for i, seg := range segments {
		segments[i] = disambiguateSaint(stripSpelledHouseNumber(seg))
	}
	normalizedStreet = strings.Join(segments, "|")

	numberPersistIndex := us.reStreetNumberPersist.FindAllIndex([]byte(normalizedStreet), -1)
	numberIndex := us.reNumbers.FindAllIndex([]byte(normalizedStreet), -1)

	tempNormalizedStreet := ""
	tempKeepStart := 0

	if len(numberIndex) > 0 {
		for numDropIdx, numDropValue := range numberIndex {
			tempKeepEnd := numDropValue[0]

			if tempKeepEnd > tempKeepStart {
				tempNormalizedStreet = tempNormalizedStreet + normalizedStreet[tempKeepStart:tempKeepEnd]
			}

			if len(numberPersistIndex) == 0 {
				tempKeepStart = numDropValue[1]
			}

			for _, numIndexPersist := range numberPersistIndex {
				if numIndexPersist[0] == numDropValue[0] {
					tempKeepStart = numIndexPersist[0]
					break
				}
				tempKeepStart = numDropValue[1]
			}

			if numDropIdx == len(numberIndex)-1 {
				tempNormalizedStreet = tempNormalizedStreet + normalizedStreet[tempKeepStart:]
			}
		}
		normalizedStreet = tempNormalizedStreet
	}

	addressSlice := strings.Split(normalizedStreet, "|")
	var cleanAddressSlice []string
	for _, v := range addressSlice {
		var cleanedParts []string
		addressPartSlices := strings.Split(v, " ")
		for _, p := range addressPartSlices {
			// leftover dashes, e.g. from a removed house number
			if strings.Trim(p, "-") == "" {
				continue
			}
			if len(p) > 2 || len(p) == 1 {
				cleanedParts = append(cleanedParts, p)
			}
		}
		// leading article: OSM has "The American Road", addresses often "American Road".
		// Done after the house number is removed, so "1 The American Road" is covered too.
		if len(cleanedParts) > 1 && cleanedParts[0] == "the" {
			cleanedParts = cleanedParts[1:]
		}
		cleanPart := strings.Join(cleanedParts, " ")
		if len(cleanPart) > 1 {
			cleanAddressSlice = append(cleanAddressSlice, cleanPart)
		}
	}

	return cleanAddressSlice, nil
}
