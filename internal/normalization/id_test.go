// SPDX-FileCopyrightText: 2025 DENIC eG and OpenPAQ contributors
// SPDX-License-Identifier: AGPL-3.0-only

package normalization

import (
	"slices"
	"testing"
)

func TestGetCountryCodeID(t *testing.T) {
	idNormalizer, _ := newID()

	if countryCode := idNormalizer.GetCountryCode(); countryCode != "id" {
		t.Errorf("got %s, want id", countryCode)
	}
}

func TestPostalCodeID(t *testing.T) {
	idNormalizer, _ := newID()

	tests := []struct {
		name      string
		input     string
		expect    string
		expectErr bool
	}{
		{name: "Five digits", input: "12190", expect: "12190"},
		{name: "Prefix", input: "Kode Pos 12190", expect: "12190"},
		{name: "With space", input: "12 190", expect: "12190"},
		{name: "With dot", input: "12.190", expect: "12190"},
		{name: "Empty postal code", input: "", expect: ""},
		{name: "Four digits", input: "1219", expect: "1219", expectErr: true},
		{name: "Leading zero", input: "01234", expect: "01234", expectErr: true},
		{name: "Six digits", input: "121900", expect: "121900", expectErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res, err := idNormalizer.PostalCode(test.input)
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

func TestCityID(t *testing.T) {
	idNormalizer, _ := newID()

	tests := []struct {
		name   string
		input  string
		expect string
	}{
		{name: "Plain", input: "Bandung", expect: "bandung"},
		{name: "Kota", input: "Kota Bandung", expect: "bandung"},
		{name: "Kabupaten", input: "Kabupaten Bogor", expect: "bogor"},
		{name: "Kab.", input: "Kab. Bogor", expect: "bogor"},
		{name: "English suffix", input: "Bandung City", expect: "bandung"},
		{name: "Regency", input: "Bogor Regency", expect: "bogor"},
		{name: "Only the prefix", input: "Kota", expect: "kota"},
		{name: "Kota Batu", input: "Kota Batu", expect: "batu"},
		{name: "Jakarta district", input: "Kota Jakarta Selatan", expect: "jakarta selatan"},
		{name: "Kota Administrasi", input: "Kota Adm. Jakarta Pusat", expect: "jakarta pusat"},
		{name: "Kepulauan Seribu", input: "Kabupaten Administrasi Kepulauan Seribu", expect: "kepulauan seribu"},
		{name: "Jakarta abbreviation", input: "Jaksel", expect: "jakarta selatan"},
		{name: "Jakarta in English", input: "South Jakarta", expect: "jakarta selatan"},
		{name: "DKI", input: "DKI Jakarta", expect: "jakarta"},
		{name: "Province of Jakarta", input: "Daerah Khusus Ibukota Jakarta", expect: "jakarta"},
		{name: "Province of Jakarta in English", input: "Special Capital Region of Jakarta", expect: "jakarta"},
		{name: "Yogyakarta province", input: "Daerah Istimewa Yogyakarta", expect: "yogyakarta"},
		{name: "DI Yogyakarta", input: "DI Yogyakarta", expect: "yogyakarta"},
		{name: "DIY", input: "DIY", expect: "yogyakarta"},
		{name: "Yogyakarta in English", input: "Special Region of Yogyakarta", expect: "yogyakarta"},
		{name: "Jogja", input: "Jogja", expect: "yogyakarta"},
		{name: "Old spelling", input: "Soerabaja", expect: "surabaya"},
		{name: "Old spelling tj", input: "Tjilatjap", expect: "cilacap"},
		{name: "Old spelling oe", input: "Bandoeng", expect: "bandung"},
		{name: "Old spelling dj", input: "Bandjarmasin", expect: "banjarmasin"},
		{name: "Old spelling Djokjakarta", input: "Djokjakarta", expect: "yogyakarta"},
		{name: "Old spelling and alias", input: "Koetaradja", expect: "banda aceh"},
		{name: "Modern j", input: "Jayapura", expect: "jayapura"},
		{name: "Historic name", input: "Ujung Pandang", expect: "makassar"},
		{name: "Province in English", input: "West Java", expect: "jawa barat"},
		{name: "Province in German", input: "Westjava", expect: "jawa barat"},
		{name: "Province direction", input: "Southeast Sulawesi", expect: "sulawesi tenggara"},
		{name: "Province", input: "Provinsi Jawa Barat", expect: "jawa barat"},
		{name: "With postal code", input: "Jakarta 10110", expect: "jakarta"},
		{name: "Several parts", input: "Kec. Kebayoran Baru, Kota Jakarta Selatan", expect: "kebayoran baru"},
		{name: "Province first", input: "Jawa Barat, Bandung", expect: "bandung"},
		{name: "Province and Jakarta district", input: "DKI Jakarta, Jakarta Selatan", expect: "jakarta selatan"},
		{name: "Country last", input: "Bandung, Indonesia", expect: "bandung"},
		{name: "Kota at the end", input: "Kabupaten Lima Puluh Kota", expect: "lima puluh kota"},
		{name: "Kota as part of the name", input: "Kabupaten Kota Baru", expect: "kotabaru"},
		{name: "Kotabaru", input: "Kotabaru", expect: "kotabaru"},
		{name: "Kotagede", input: "Kota Gede", expect: "kotagede"},
		{name: "Abbreviation Jkt", input: "Jkt Selatan", expect: "jakarta selatan"},
		{name: "Abbreviation Bdg", input: "Kota Bdg", expect: "bandung"},
		{name: "Abbreviation Tj.", input: "Tj. Priok", expect: "tanjung priok"},
		{name: "Abbreviation Sel.", input: "Jakarta Sel.", expect: "jakarta selatan"},
		{name: "Province abbreviation", input: "NTB", expect: "nusa tenggara barat"},
		{name: "Acehnese spelling kept", input: "Nanggroe Aceh Darussalam", expect: "aceh"},
		{name: "Kota in English", input: "City of Medan", expect: "medan"},
		{name: "Jakarta in German", input: "Besondere Hauptstadtregion Jakarta", expect: "jakarta"},
		{name: "Yogyakarta in German", input: "Sonderregion Yogyakarta", expect: "yogyakarta"},
		{name: "Province in German with hyphen", input: "Ost-Java", expect: "jawa timur"},
		{name: "Province in German", input: "Nord-Sumatra", expect: "sumatera utara"},
		{name: "Regency in German", input: "Kab Bogor", expect: "bogor"},
		{name: "Jakarta district in English", input: "Central Jakarta", expect: "jakarta pusat"},
		{name: "Current name with oe", input: "SoE", expect: "soe"},
		{name: "Kota Agung", input: "Kota Agung", expect: "kota agung"},
		{name: "Kota Pinang", input: "Kota Pinang", expect: "kota pinang"},
		{name: "Kepulauan abbreviated", input: "Kep. Seribu", expect: "kepulauan seribu"},
		{name: "Sungai abbreviated", input: "Sg. Penuh", expect: "sungai penuh"},
		{name: "Two direction words", input: "South West Papua", expect: "papua barat daya"},
		{name: "Islands", input: "Riau Islands", expect: "kepulauan riau"},
		{name: "Thousand Islands", input: "Thousand Islands", expect: "kepulauan seribu"},
		{name: "Highland Papua", input: "Highland Papua", expect: "papua pegunungan"},
		{name: "Administrative city", input: "South Jakarta Administrative City", expect: "jakarta selatan"},
		{name: "Administrative city prefix", input: "Administrative City of South Jakarta", expect: "jakarta selatan"},
		{name: "Country first", input: "Indonesia, Jakarta", expect: "jakarta"},
		{name: "Trailing Kota", input: "Bogor Kota", expect: "bogor"},
		{name: "Trailing Kabupaten", input: "Bogor Kabupaten", expect: "bogor"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res, err := idNormalizer.City(test.input)
			if err != nil {
				t.Errorf("got error %v, want nil", err)
			}
			if res != test.expect {
				t.Errorf("got %s, want %s", res, test.expect)
			}
		})
	}
}

func TestStreetID(t *testing.T) {
	idNormalizer, _ := newID()

	tests := []struct {
		name   string
		input  string
		expect []string
	}{
		{name: "OSM name", input: "Jalan Jenderal Sudirman", expect: []string{"sudirman"}},
		{name: "Abbreviated", input: "Jl. Jend. Sudirman No. 5", expect: []string{"sudirman"}},
		{name: "Without space", input: "Jl.Sudirman No.5", expect: []string{"sudirman"}},
		{name: "Full address", input: "Jl. Jend. Sudirman Kav. 52-53, RT.5/RW.3, Senayan, Kec. Kebayoran Baru, Kota Jakarta Selatan, DKI Jakarta 12190", expect: []string{"sudirman"}},
		{name: "Initials with dots", input: "Jalan M.H. Thamrin", expect: []string{"thamrin"}},
		{name: "Initials without dots", input: "Jl MH Thamrin 1", expect: []string{"thamrin"}},
		{name: "Titles", input: "Jl. Ir. H. Juanda 12", expect: []string{"juanda"}},
		{name: "Titles in OSM", input: "Jalan Ir. H. Juanda", expect: []string{"juanda"}},
		{name: "Kyai Haji", input: "Jl. K.H. Hasyim Asyari", expect: []string{"hasyim asyari"}},
		{name: "Kyai Haji written out", input: "Jalan Kyai Haji Hasyim Asyari", expect: []string{"hasyim asyari"}},
		{name: "Teuku", input: "Jl. T. Umar", expect: []string{"umar"}},
		{name: "Teuku written out", input: "Jalan Teuku Umar", expect: []string{"umar"}},
		{name: "Jalan Raya", input: "Jalan Raya Darmo", expect: []string{"darmo"}},
		{name: "Jalan Raya abbreviated", input: "Jl. Raya Darmo No. 36, RW.13", expect: []string{"darmo"}},
		{name: "Gang with Roman numeral", input: "Gg. Mawar II No. 3", expect: []string{"mawar"}},
		{name: "Old spelling", input: "Jl. Soedirman", expect: []string{"sudirman", "soedirman"}},
		{name: "Old spelling in OSM", input: "Jalan Prof. Dr. Moestopo", expect: []string{"mustopo", "moestopo"}},
		{name: "Old spelling tj", input: "Djalan Tjokroaminoto", expect: []string{"cokroaminoto", "tjokroaminoto"}},
		{name: "Old spelling of a title", input: "Jl. Letjen S. Parman", expect: []string{"parman"}},
		{name: "Title variants", input: "Jl. Let. Jend. Suprapto", expect: []string{"suprapto"}},
		{name: "Title variant Mayjend", input: "Jl. Mayjend Sungkono", expect: []string{"sungkono"}},
		{name: "Title Andi", input: "Jalan Andi Pangeran Pettarani", expect: []string{"pettarani"}},
		{name: "Initials without dots", input: "Jl. RA Kartini", expect: []string{"kartini"}},
		{name: "Initials with dots", input: "Jl. R.A. Kartini", expect: []string{"kartini"}},
		{name: "Three letter initials", input: "Jl. HOS Cokroaminoto", expect: []string{"cokroaminoto"}},
		{name: "Bypass after the name", input: "Jl. Ngurah Rai Bypass", expect: []string{"ngurah rai"}},
		{name: "Bypass before the name", input: "Jalan Bypass Ngurah Rai", expect: []string{"ngurah rai"}},
		{name: "By pass", input: "Jl. By Pass Ngurah Rai No. 11A", expect: []string{"ngurah rai"}},
		{name: "One line address", input: "Jl. Nusa Indah 3 No.5 Rt.2 Rw.3 Kel.Sukamaju Kec.Cibinong Kab.Bogor", expect: []string{"nusa indah"}},
		{name: "Village before the street", input: "Desa Sukamaju Jl. Raya Bogor No 5", expect: []string{"bogor"}},
		{name: "Housing estate after the street", input: "Jl. Mawar Perum Griya Indah Blok C5 No 7", expect: []string{"mawar"}},
		{name: "Admin word as name", input: "Jl. Kota Baru", expect: []string{"kota baru"}},
		{name: "Number word inside the name", input: "Jl. Mangga Dua Raya", expect: []string{"mangga dua"}},
		{name: "Name of i and v", input: "Jl. Vivi", expect: []string{"vivi"}},
		{name: "Tower as name word", input: "Jl. Tower Hijau", expect: []string{"tower hijau"}},
		{name: "Modern spelling kept", input: "Jl. Masjid Agung", expect: []string{"masjid agung"}},
		{name: "Number", input: "Jl. 17 Agustus", expect: []string{"agustus"}},
		{name: "Number words", input: "Jalan Tujuh Belas Agustus", expect: []string{"agustus"}},
		{name: "Apostrophe", input: "Jl. Jum'at 4", expect: []string{"jumat"}},
		{name: "Typographic apostrophe", input: "Jalan Jum’at", expect: []string{"jumat"}},
		{name: "Hyphen", input: "Jl. Raya Jakarta-Bogor KM 40", expect: []string{"jakarta bogor"}},
		{name: "Housing estate", input: "Komplek Griya Asri Blok C2 No. 5", expect: []string{"griya asri"}},
		{name: "Block with letters", input: "Perum Taman Sari Blok AB 12", expect: []string{"taman sari"}},
		{name: "Village", input: "Dusun Krajan RT 02 RW 01", expect: []string{"krajan"}},
		{name: "Building and floor", input: "Jl. Gatot Subroto Kav. 18, Lt. 5", expect: []string{"gatot subroto"}},
		{name: "Building name line", input: "Gedung Sate, Jl. Diponegoro No.22", expect: []string{"diponegoro"}},
		{name: "Only a type word", input: "Jl. Jalan", expect: []string{"jalan"}},
		{name: "Diacritics", input: "Jl. Pémuda", expect: []string{"pemuda"}},
		{name: "Full name in OSM", input: "Jalan Mohammad Husni Thamrin", expect: []string{"mohammad husni thamrin"}},
		{name: "Name of name:en", input: "Asia Africa Avenue", expect: []string{"asia africa"}},
		{name: "Cut word at the end", input: "Jalan Taman Kota", expect: []string{"taman kota"}},
		{name: "Cut word forming a name", input: "Jl. Raya Kota Baru", expect: []string{"kota baru"}},
		{name: "Second street marker", input: "Jl. Raya Bogor Gg. Mawar", expect: []string{"bogor"}},
		{name: "Old spelling of a title", input: "Jl Djend. Achmad Yani", expect: []string{"achmad yani"}},
		{name: "Old spelling of Cut", input: "Jl. Tjut Meutia", expect: []string{"meutia"}},
		{name: "Old spelling of Ajeng", input: "Jl. Raden Adjeng Kartini", expect: []string{"kartini"}},
		{name: "Jalan Raya", input: "Jalan Raya", expect: []string{"raya"}},
		{name: "Jl. Raya", input: "Jl. Raya", expect: []string{"raya"}},
		{name: "Tower without value", input: "Jalan Tower", expect: []string{"tower"}},
		{name: "Tower with value", input: "Jl. Sudirman Tower A Lt. 5", expect: []string{"sudirman"}},
		{name: "Title as last word", input: "Jalan Raja Ali Haji", expect: []string{"raja ali haji"}},
		{name: "Title as last word abbreviated", input: "Jl. Raja Ali Haji No. 3", expect: []string{"raja ali haji"}},
		{name: "Short name word", input: "Jalan Air Mancur", expect: []string{"air mancur"}},
		{name: "Short name word Gus", input: "Jl. Gus Dur", expect: []string{"gus dur"}},
		{name: "Empty", input: "", expect: nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res, err := idNormalizer.Street(test.input)
			if err != nil {
				t.Errorf("got error %v, want nil", err)
			}
			if !slices.Equal(res, test.expect) {
				t.Errorf("got %v, want %v", res, test.expect)
			}
		})
	}
}

func TestModernSpellingID(t *testing.T) {
	tests := []struct {
		input  string
		expect string
	}{
		{input: "soerabaja", expect: "surabaya"},
		{input: "tjiandjoer", expect: "cianjur"},
		{input: "djakarta", expect: "jakarta"},
		{input: "soekarno", expect: "sukarno"},
		{input: "jakarta", expect: "jakarta"},
		{input: "banjar", expect: "banjar"},
		{input: "masjid", expect: "masjid"},
		{input: "letjen", expect: "lecen"},
	}
	for _, test := range tests {
		if res := idModernSpelling(test.input); res != test.expect {
			t.Errorf("idModernSpelling(%q) = %q, want %q", test.input, res, test.expect)
		}
	}
}
