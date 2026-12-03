// SPDX-FileCopyrightText: 2025 DENIC eG and OpenPAQ contributors
// SPDX-License-Identifier: AGPL-3.0-only

package normalization

import (
	"slices"
	"testing"
)

func TestGetCountryCodeUA(t *testing.T) {
	uaNormalizer, _ := newUA()

	if countryCode := uaNormalizer.GetCountryCode(); countryCode != "ua" {
		t.Errorf("got %s, want ua", countryCode)
	}
}

func TestPostalCodeUA(t *testing.T) {
	uaNormalizer, _ := newUA()

	tests := []struct {
		name      string
		input     string
		expect    string
		expectErr bool
	}{
		{name: "Five digits", input: "01001", expect: "01001"},
		{name: "Lost leading zero", input: "1001", expect: "01001"},
		{name: "Country prefix", input: "UA-61003", expect: "61003"},
		{name: "With space", input: "61 003", expect: "61003"},
		{name: "Empty postal code", input: "", expect: ""},
		{name: "Six digits", input: "610030", expect: "610030", expectErr: true},
		{name: "Crimea", input: "295000", expect: "295000"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res, err := uaNormalizer.PostalCode(test.input)
			if test.expectErr && err == nil {
				t.Errorf("got nil, want error")
			}
			if !test.expectErr && err != nil {
				t.Errorf("got error %v, want nil", err)
			}
			if res != test.expect {
				t.Errorf("got %s, want %s", res, test.expect)
			}
		})
	}
}

func TestCityUA(t *testing.T) {
	uaNormalizer, _ := newUA()

	tests := []struct {
		name   string
		input  string
		expect string
	}{
		{name: "Cyrillic", input: "Київ", expect: "kiiv"},
		{name: "Official romanization", input: "Kyiv", expect: "kiiv"},
		{name: "Prefix", input: "м. Київ", expect: "kiiv"},
		{name: "Russian exonym", input: "Kiev", expect: "kiiv"},
		{name: "German exonym", input: "Kiew", expect: "kiiv"},
		{name: "Polish exonym", input: "Kijów", expect: "kiiv"},
		{name: "Kharkiv", input: "Kharkiv", expect: "harkiv"},
		{name: "Kharkiv in Cyrillic", input: "Харків", expect: "harkiv"},
		{name: "Kharkiv in Russian", input: "Kharkov", expect: "harkiv"},
		{name: "Lviv", input: "Lviv", expect: "lviv"},
		{name: "Lviv in Cyrillic", input: "Львів", expect: "lviv"},
		{name: "Lviv in German", input: "Lemberg", expect: "lviv"},
		{name: "Lviv in Russian", input: "Lvov", expect: "lviv"},
		{name: "Odesa", input: "Odessa", expect: "odesa"},
		{name: "Odesa in Cyrillic", input: "Одеса", expect: "odesa"},
		{name: "Zaporizhzhia", input: "Zaporizhzhia", expect: "zaporizza"},
		{name: "Zaporizhzhia in Cyrillic", input: "Запоріжжя", expect: "zaporizza"},
		{name: "Chernihiv", input: "Chernihiv", expect: "cernigiv"},
		{name: "Chernihiv in Cyrillic", input: "Чернігів", expect: "cernigiv"},
		{name: "Mykolaiv", input: "Mykolaiv", expect: "mikolaiv"},
		{name: "With region", input: "Бровари, Київська обл.", expect: "brovari"},
		{name: "City suffix", input: "Kyiv city", expect: "kiiv"},
		{name: "Prefix without space", input: "м.Київ", expect: "kiiv"},
		{name: "Hamlet prefix", input: "хут. Вишневий", expect: "visnevij"},
		{name: "Adjective ending", input: "Kryvyi Rih", expect: "krivij rig"},
		{name: "Adjective ending in Cyrillic", input: "Кривий Ріг", expect: "krivij rig"},
		{name: "Adjective ending older romanization", input: "Kryvyy Rih", expect: "krivij rig"},
		{name: "Khmelnytskyi", input: "Khmelnytskyi", expect: "hmelnickij"},
		{name: "Khmelnytskyi in Cyrillic", input: "Хмельницький", expect: "hmelnickij"},
		{name: "Kropyvnytskyi", input: "Kropyvnytskyi", expect: "kropivnickij"},
		{name: "Kropyvnytskyi in Cyrillic", input: "Кропивницький", expect: "kropivnickij"},
		{name: "Chernivtsi in Russian", input: "Черновцы", expect: "cernivci"},
		{name: "Chernivtsi in Russian romanized", input: "Chernovtsy", expect: "cernivci"},
		{name: "Kryvyi Rih in Russian", input: "Кривой Рог", expect: "krivij rig"},
		{name: "Bila Tserkva in Russian", input: "Белая Церковь", expect: "bila cerkva"},
		{name: "Ternopil in Russian", input: "Тернополь", expect: "ternopil"},
		{name: "Sumy in Russian", input: "Сумы", expect: "sumi"},
		{name: "Kamianske", input: "Кам'янське", expect: "kam anske"},
		{name: "Kamianske romanized", input: "Kamianske", expect: "kam anske"},
		{name: "Renamed 2016", input: "Dniprodzerzhynsk", expect: "kam anske"},
		{name: "Renamed 2016 in Cyrillic", input: "Артемівськ", expect: "bahmut"},
		{name: "Renamed 2016 in Russian", input: "Красноармейск", expect: "pokrovsk"},
		{name: "Renamed 2016 Illichivsk", input: "Illichivsk", expect: "cornomorsk"},
		{name: "Renamed 2016 Kirovohrad", input: "Кіровоград", expect: "kropivnickij"},
		{name: "Renamed 2022", input: "Новоград-Волинський", expect: "zvagel"},
		{name: "Renamed 2024", input: "Chervonohrad", expect: "septickij"},
		{name: "Renamed 2024 Yuzhne", input: "Южне", expect: "pivdenne"},
		{name: "Renamed 2024 Novomoskovsk", input: "Новомосковськ", expect: "samar"},
		{name: "Country first", input: "Ukraine, Kyiv", expect: "kiiv"},
		{name: "Country in Cyrillic", input: "Україна, Київ", expect: "kiiv"},
		{name: "District in parentheses", input: "Київ (Печерськ)", expect: "kiiv"},
		{name: "Czech exonym", input: "Kyjev", expect: "kiiv"},
		{name: "Mariupol", input: "Mariupol", expect: "mariupol"},
		{name: "Mariupol in Cyrillic", input: "Маріуполь", expect: "mariupol"},
		{name: "Apostrophe dropped by romanization", input: "Sloviansk", expect: "slov ansk"},
		{name: "Apostrophe in Cyrillic", input: "Слов'янськ", expect: "slov ansk"},
		{name: "German Chernihiv", input: "Tschernihiw", expect: "cernigiv"},
		{name: "Renamed 2024 Sievierodonetsk", input: "Северодонецк", expect: "siverskodoneck"},
		{name: "Renamed 2024 Sievierodonetsk romanized", input: "Sievierodonetsk", expect: "siverskodoneck"},
		{name: "Renamed 2016 Krasnyi Lyman", input: "Krasnyi Lyman", expect: "liman"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res, err := uaNormalizer.City(test.input)
			if err != nil {
				t.Errorf("got error %v, want nil", err)
			}
			if res != test.expect {
				t.Errorf("got %s, want %s", res, test.expect)
			}
		})
	}
}

func TestStreetUA(t *testing.T) {
	uaNormalizer, _ := newUA()

	tests := []struct {
		name   string
		input  string
		expect []string
	}{
		{name: "OSM name", input: "вулиця Хрещатик", expect: []string{"hresatik"}},
		{name: "Abbreviation, building and flat", input: "вул. Хрещатик, буд. 22, кв. 5", expect: []string{"hresatik"}},
		{name: "Official romanization", input: "vul. Khreshchatyk 22", expect: []string{"hresatik"}},
		{name: "English name", input: "Khreshchatyk Street", expect: []string{"hresatik"}},
		{name: "Type after adjective", input: "Сумська вулиця", expect: []string{"sumska"}},
		{name: "Romanized adjective", input: "Sumska vulytsia 25", expect: []string{"sumska"}},
		{name: "Prospect", input: "просп. Свободи, 28", expect: []string{"svobodi"}},
		{name: "English prospect", input: "Svobody Avenue 28", expect: []string{"svobodi"}},
		{name: "Square", input: "площа Ринок, 1", expect: []string{"rinok"}},
		{name: "Romanized square", input: "ploshcha Rynok 1", expect: []string{"rinok"}},
		{name: "Descent with apostrophe free name", input: "Андріївський узвіз", expect: []string{"andriivskij"}},
		{name: "Apostrophe", input: "вул. Знам'янська", expect: []string{"znam anska"}},
		{name: "Typographic apostrophe", input: "вул. Знам’янська", expect: []string{"znam anska"}},
		{name: "Entrance with apostrophe", input: "вул. Хрещатик 22, під'їзд 3", expect: []string{"hresatik"}},
		{name: "Maidan", input: "Maidan Nezalezhnosti", expect: []string{"nezaleznosti"}},
		{name: "Maidan in Cyrillic", input: "майдан Незалежності", expect: []string{"nezaleznosti"}},
		{name: "Boulevard bul.", input: "бул. Шевченка, 5", expect: []string{"sevcenka"}},
		{name: "Romanized boulevard bul.", input: "bul. Shevchenka 5", expect: []string{"sevcenka"}},
		{name: "Boulevard bulv.", input: "бульв. Лесі Українки", expect: []string{"lesi ukrainki"}},
		{name: "Boulevard b-r", input: "б-р Лесі Українки", expect: []string{"lesi ukrainki"}},
		{name: "Prospect pr.", input: "пр. Перемоги, 10", expect: []string{"peremogi"}},
		{name: "Romanized prospect pr.", input: "pr. Peremohy 10", expect: []string{"peremogi"}},
		{name: "Prospect without space", input: "просп.Перемоги", expect: []string{"peremogi"}},
		{name: "Lane prov.", input: "prov. Shevchenka 3", expect: []string{"sevcenka"}},
		{name: "Russian street and flat", input: "ул. Крещатик, д. 22, кв. 5", expect: []string{"kresatik"}},
		{name: "Flat without dot", input: "вул. Хрещатик 22, кв 5", expect: []string{"hresatik"}},
		{name: "Romanized flat without dot", input: "vul Khreshchatyk 22 kv 5", expect: []string{"hresatik"}},
		{name: "Flat without space", input: "вул. Хрещатик 22 кв.5", expect: []string{"hresatik"}},
		{name: "Building without dot", input: "вул. Хрещатик буд 22", expect: []string{"hresatik"}},
		{name: "Street without dot", input: "Velyka Vasylkivska St 72", expect: []string{"velika vasilkivska"}},
		{name: "Dead end", input: "туп. Шевченка 4", expect: []string{"sevcenka"}},
		{name: "Maidan abbreviated", input: "майд. Незалежності", expect: []string{"nezaleznosti"}},
		{name: "Residential area", input: "ж/м Сокіл", expect: []string{"sokil"}},
		{name: "Residential area in full", input: "житловий масив Сокіл", expect: []string{"sokil"}},
		{name: "Romanized residential area", input: "zhytlovyi masyv Sokil", expect: []string{"sokil"}},
		{name: "Microdistrict", input: "мкрн Перемога, 5", expect: []string{"peremoga"}},
		{name: "Section and letter", input: "вул. Хрещатик 22, секц. 2, літ. А", expect: []string{"hresatik"}},
		{name: "Adjective ending romanized", input: "Andriivskyi Descent", expect: []string{"andriivskij"}},
		{name: "English highway", input: "Kyivske Highway 12", expect: []string{"kiivske"}},
		{name: "German transliteration", input: "Chreschtschatyk Straße", expect: []string{"cresatik"}},
		{name: "Romanized short i", input: "Heroiv Maidanu Street", expect: []string{"geroiv majdanu"}},
		{name: "Short i in Cyrillic", input: "вулиця Героїв Майдану", expect: []string{"geroiv majdanu"}},
		{name: "Romanized short i before consonant", input: "vul. Mykhailivska 5", expect: []string{"mihajlivska"}},
		{name: "Short i before consonant in Cyrillic", input: "Михайлівська вулиця", expect: []string{"mihajlivska"}},
		{name: "Romanized initial short i", input: "Yosypa Slipoho St", expect: []string{"josipa slipogo"}},
		{name: "Initial short i in Cyrillic", input: "вулиця Йосипа Сліпого", expect: []string{"josipa slipogo"}},
		{name: "Decomposed short i", input: "вулиця Бои\u0306ка", expect: []string{"bojka"}},
		{name: "Lesi Ukrainky", input: "Lesi Ukrainky Blvd 5", expect: []string{"lesi ukrainki"}},
		{name: "Name equal to type word", input: "Набережна", expect: []string{"naberezna"}},
		{name: "Name equal to type word after type", input: "вулиця Набережна", expect: []string{"naberezna"}},
		{name: "Name equal to type word before type", input: "Набережна вулиця", expect: []string{"naberezna"}},
		{name: "Name equal to type word in English", input: "Naberezhna Street", expect: []string{"naberezna"}},
		{name: "Str without dot", input: "Shevchenka Str 5", expect: []string{"sevcenka"}},
		{name: "Road abbreviation", input: "Kyivske Rd 12", expect: []string{"kiivske"}},
		{name: "Descent abbreviation", input: "узв. Андріївський", expect: []string{"andriivskij"}},
		{name: "English designators", input: "Lesi Ukrainky 5, flat 10", expect: []string{"lesi ukrainki"}},
		{name: "English house", input: "Lesi Ukrainky, house 5, apt 10", expect: []string{"lesi ukrainki"}},
		{name: "German transliteration of ch", input: "Schewtschenko-Boulevard", expect: []string{"sevcenko"}},
		{name: "Adjective ending older romanization", input: "Andriivskyy uzviz", expect: []string{"andriivskij"}},
		{name: "Adjective ending Russian style", input: "Andreevskiy spusk", expect: []string{"andreevskij"}},
		{name: "Adjective ending in Cyrillic", input: "Соборний проспект", expect: []string{"sobornij"}},
		{name: "Adjective ending romanized prospect", input: "Sobornyi prospekt", expect: []string{"sobornij"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res, err := uaNormalizer.Street(test.input)
			if err != nil {
				t.Errorf("got error %v, want nil", err)
			}
			if !slices.Equal(res, test.expect) {
				t.Errorf("got %v, want %v", res, test.expect)
			}
		})
	}
}

func TestFoldShortIUA(t *testing.T) {
	tests := []struct {
		input  string
		expect string
	}{
		{input: "kryvyi rih", expect: "kryvij rih"},
		{input: "kryvyy", expect: "kryvij"},
		{input: "khmelnitskiy, 29000", expect: "khmelnitskij, 29000"},
		{input: "maidan", expect: "majdan"},
		{input: "boiko", expect: "bojko"},
		{input: "mykhailivska", expect: "mykhajlivska"},
		{input: "yosypa", expect: "josypa"},
		{input: "yizhakevycha", expect: "izhakevycha"},
		{input: "kyiv", expect: "kyiv"},
		{input: "heroiv", expect: "heroiv"},
		{input: "mykolaiv", expect: "mykolaiv"},
		{input: "ukrainky", expect: "ukrainky"},
		{input: "ukrainskoi", expect: "ukrainskoi"},
		{input: "yi", expect: "i"},
		{input: "vulytsia", expect: "vulytsia"},
		{input: "вулиця", expect: "вулиця"},
	}
	for _, test := range tests {
		if res := uaFoldShortI(test.input); res != test.expect {
			t.Errorf("uaFoldShortI(%q) = %q, want %q", test.input, res, test.expect)
		}
	}
}

func TestForeignStreetTypesUA(t *testing.T) {
	uaNormalizer, _ := newUA()

	for _, word := range uaForeignStreetTypes {
		input := "Bankova " + word + " 11"
		if res, _ := uaNormalizer.Street(input); !slices.Equal(res, []string{"bankova"}) {
			t.Errorf("Street(%q) = %v, want [bankova]", input, res)
		}
		input = "Bankowa-" + word
		if res, _ := uaNormalizer.Street(input); !slices.Equal(res, []string{"bankova"}) {
			t.Errorf("Street(%q) = %v, want [bankova]", input, res)
		}
	}
}

// TestSpellingsUA checks that Latin spellings of a street or city normalize like the Cyrillic name.
func TestSpellingsUA(t *testing.T) {
	uaNormalizer, _ := newUA()

	streets := []struct{ input, cyrillic string }{
		{"Boyka", "Бойка"},
		{"Haydamatska", "Гайдамацька"},
		{"Chaykovskoho", "Чайковського"},
		{"Maiora Zhukova", "Майора Жукова"},
		{"Mayora Zhukova", "Майора Жукова"},
		{"Soborna proizd", "Соборна проїзд"},
		{"Zaizd", "Заїзд"},
		{"Mariupolska", "Маріупольська"},
		{"Heroiv Mariupolia", "Героїв Маріуполя"},
		{"Sums'ka", "Сумська"},
		{"L'vivska", "Львівська"},
		{"Lʹvivsʹka", "Львівська"},
		{"Kam'ianska", "Кам'янська"},
		{"Alexandra Nevskoho", "Александра Невського"},
	}
	for _, test := range streets {
		t.Run(test.input, func(t *testing.T) {
			got, _ := uaNormalizer.Street(test.input)
			want, _ := uaNormalizer.Street(test.cyrillic)
			if !slices.Equal(got, want) {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}

	cities := []struct{ input, cyrillic string }{
		{"Saporischschja", "Запоріжжя"},
		{"Winnyzja", "Вінниця"},
		{"Chmelnyzkyj", "Хмельницький"},
		{"Mykolajiw", "Миколаїв"},
		{"Schytomyr", "Житомир"},
		{"Tscherniwzi", "Чернівці"},
		{"смт. Гостомель", "Гостомель"},
		{"с-ще. Гостомель", "Гостомель"},
		{"пгт. Гостомель", "Гостомель"},
		{"City of Kyiv", "Київ"},
		{"Mariupol'", "Маріуполь"},
		{"Mariupolʹ", "Маріуполь"},
		{"Kyiv, UA", "Київ"},
	}
	for _, test := range cities {
		t.Run(test.input, func(t *testing.T) {
			got, _ := uaNormalizer.City(test.input)
			want, _ := uaNormalizer.City(test.cyrillic)
			if got != want || got == "" {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

func TestStreetCleanupUA(t *testing.T) {
	uaNormalizer, _ := newUA()

	tests := []struct{ input, expect string }{
		{"пр-т. Перемоги", "peremogi"},
		{"пр-д. Шевченка", "sevcenka"},
		{"пр-кт Перемоги", "peremogi"},
		{"кв-л. Сокіл", "sokil"},
		{"2-га лінія", "linia"},
		{"вул. 1-го Травня", "travna"},
		{"3-тя Кільцева", "kilceva"},
		{"вул. Шевченка (колишня Леніна)", "sevcenka"},
		{"вул. Шевченка (колишня Леніна", "sevcenka"},
	}
	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			got, _ := uaNormalizer.Street(test.input)
			if !slices.Equal(got, []string{test.expect}) {
				t.Errorf("got %v, want [%s]", got, test.expect)
			}
		})
	}
}
