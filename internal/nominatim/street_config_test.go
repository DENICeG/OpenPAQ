// SPDX-FileCopyrightText: 2025 DENIC eG and OpenPAQ contributors
// SPDX-License-Identifier: AGPL-3.0-only

package nominatim

import (
	"openPAQ/internal/algorithms"
	"openPAQ/internal/normalization"
	"strings"
	"testing"

	"github.com/hbollon/go-edlib"
)

func TestStreetMatchConfigUSDirectionals(t *testing.T) {
	base := algorithms.MatchSeverityConfig{
		Algorithm:                 edlib.DamerauLevenshtein,
		AlgorithmThreshold:        0.8,
		PartialAlgorithm:          edlib.DamerauLevenshtein,
		PartialAlgorithmThreshold: 0.8,
	}
	us := normalization.NewNormalizer("generic").Get("us")

	// input street vs. road names returned by the public Nominatim
	tests := []struct {
		name      string
		input     string
		roads     []string
		wantMatch bool
	}{
		{name: "Nike", input: "One Bowerman Drive", roads: []string{"Southwest Bowerman Drive"}, wantMatch: true},
		{name: "Home Depot without directional", input: "2455 Paces Ferry Rd", roads: []string{"Paces Ferry Road Northwest", "Paces Ferry Road Southeast"}, wantMatch: true},
		{name: "Home Depot with directional", input: "2455 Paces Ferry Rd SE", roads: []string{"Paces Ferry Road Southeast"}, wantMatch: true},
		{name: "conflicting directional", input: "2455 Paces Ferry Rd SE", roads: []string{"Paces Ferry Road Northwest"}, wantMatch: false},
		{name: "Bank of America", input: "100 N Tryon St", roads: []string{"North Tryon Street"}, wantMatch: true},
		{name: "West Broadway is not Broadway", input: "477 Broadway", roads: []string{"West Broadway"}, wantMatch: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input, _ := us.Street(test.input)
			var roads []string
			for _, r := range test.roads {
				s, _ := us.Street(strings.ToLower(r))
				roads = append(roads, s...)
			}

			_, err := algorithms.GetMatches(input[0], roads, streetMatchConfig(base, "us"))
			if (err == nil) != test.wantMatch {
				t.Errorf("match = %v, want %v (input %q, roads %q)", err == nil, test.wantMatch, input, roads)
			}
		})
	}
}

func TestStreetMatchConfigOtherCountriesUnchanged(t *testing.T) {
	base := algorithms.MatchSeverityConfig{}
	if c := streetMatchConfig(base, "de"); !c.AllowPartialMatch || len(c.OptionalTokens) > 0 {
		t.Errorf("de: got %+v", c)
	}
	if c := streetMatchConfig(base, "fr"); c.AllowPartialMatch || len(c.OptionalTokens) > 0 {
		t.Errorf("fr: got %+v", c)
	}
	if c := streetMatchConfig(base, "us"); c.AllowPartialMatch || len(c.OptionalTokens) == 0 {
		t.Errorf("us: got %+v", c)
	}
}
