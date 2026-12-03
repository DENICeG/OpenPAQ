// SPDX-FileCopyrightText: 2025 DENIC eG and OpenPAQ contributors
// SPDX-License-Identifier: AGPL-3.0-only

package normalization

import "testing"

// The expected values were produced with: uconv -x 'Any-Latin; Latin-ASCII; Lower'
func TestCyrillicToLatinMatchesICU(t *testing.T) {
	tests := []struct {
		input  string
		expect string
	}{
		{input: "хрещатик", expect: "hresatik"},
		{input: "київ", expect: "kiiv"},
		{input: "юрій", expect: "urij"},
		{input: "покровская", expect: "pokrovskaa"},
		{input: "щёлково", expect: "selkovo"},
		{input: "москва", expect: "moskva"},
		{input: "тверская", expect: "tverskaa"},
		{input: "ђурђевдан", expect: "durdevdan"},
		{input: "љубљана", expect: "lublana"},
		{input: "џамија", expect: "damija"},
		{input: "ѓорче", expect: "gorce"},
		{input: "ќумановска", expect: "kumanovska"},
		{input: "ѕвезда", expect: "zvezda"},
		{input: "ўздзенне", expect: "uzdzenne"},
		{input: "гродна", expect: "grodna"},
		{input: "шипка", expect: "sipka"},
		{input: "цар", expect: "car"},
		{input: "освободител", expect: "osvoboditel"},
		{input: "чишинэу", expect: "cisineu"},
		{input: "ӂорӂ", expect: "zorz"},
	}
	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			if res := cyrillicToLatin.Replace(test.input); res != test.expect {
				t.Errorf("got %s, want %s", res, test.expect)
			}
		})
	}
}

func TestGreekToLatinMatchesICU(t *testing.T) {
	tests := []struct {
		input  string
		expect string
	}{
		{input: "θεσσαλονίκη", expect: "thessalonike"},
		{input: "ευαγγελίστρια", expect: "euangelistria"},
		{input: "μπουμπουλίνας", expect: "mpoumpoulinas"},
		{input: "κηφισίας", expect: "kephisias"},
		{input: "λευκωσία", expect: "leukosia"},
		{input: "αθήνα", expect: "athena"},
		{input: "σταδίου", expect: "stadiou"},
		{input: "ερμού", expect: "ermou"},
		{input: "πανεπιστημίου", expect: "panepistemiou"},
		{input: "αγγελάκη", expect: "angelake"},
		{input: "ευρώπη", expect: "europe"},
		{input: "αύρα", expect: "aura"},
		{input: "ηύρα", expect: "eyra"},
		{input: "ρόδου", expect: "rodou"},
		{input: "καραϊσκάκη", expect: "karaiskake"},
		{input: "βουλιαγμένης", expect: "bouliagmenes"},
		{input: "φιλελλήνων", expect: "philellenon"},
		{input: "ψυχικό", expect: "psychiko"},
		{input: "χαλάνδρι", expect: "chalandri"},
	}
	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			if res := greekToLatin.Replace(test.input); res != test.expect {
				t.Errorf("got %s, want %s", res, test.expect)
			}
		})
	}
}
