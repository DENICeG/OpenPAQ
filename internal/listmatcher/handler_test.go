// SPDX-FileCopyrightText: 2025 DENIC eG and OpenPAQ contributors
// SPDX-License-Identifier: AGPL-3.0-only

package listmatcher

import (
	"context"
	"openPAQ/internal/algorithms"
	types2 "openPAQ/internal/listmatcher/types"
	"openPAQ/internal/normalization"
	"openPAQ/internal/types"
	"reflect"
	"testing"
	"time"

	"github.com/hbollon/go-edlib"
)

// fakeChecker returns preconfigured results. A nil result means the channel never delivers.
type fakeChecker struct {
	countryCode      string
	cityStreet       *types.PairMatching
	postalCodeStreet *types.PairMatching
	postalCodeCity   *types.PairMatching
	gotInput         chan types.NormalizeInput
}

func respond(res *types.PairMatching) chan types.PairMatching {
	c := make(chan types.PairMatching, 1)
	if res != nil {
		c <- *res
	}
	return c
}

func (f *fakeChecker) CityStreetCheck(input types.NormalizeInput) chan types.PairMatching {
	if f.gotInput != nil {
		f.gotInput <- input
	}
	return respond(f.cityStreet)
}

func (f *fakeChecker) PostalCodeStreetCheck(types.NormalizeInput) chan types.PairMatching {
	return respond(f.postalCodeStreet)
}

func (f *fakeChecker) PostalCodeCityCheck(types.NormalizeInput) chan types.PairMatching {
	return respond(f.postalCodeCity)
}

func (f *fakeChecker) GetCountryCode() string {
	return f.countryCode
}

func deInput(t *testing.T) types.Input {
	t.Helper()
	deNormalizer, err := normalization.NewDE()
	if err != nil {
		t.Fatal(err)
	}
	return types.Input{
		Street:      "Hauptstraße 1",
		City:        "Frankfurt am Main",
		PostalCode:  "60313",
		CountryCode: "de",
		Normalizer:  deNormalizer,
	}
}

var (
	cityStreetResult = types.PairMatching{
		StreetCityMatch:   true,
		StreetCityMatches: []types.CityStreetPostalCode{{City: "frankfurt am main", Street: "hauptstrasse", CountryCode: "de", WasListMatch: true}},
	}
	postalCodeStreetResult = types.PairMatching{
		PostalCodeStreetMatch:   true,
		PostalCodeStreetMatches: []types.PostalCodeStreet{{PostalCode: "60313", Street: "hauptstrasse", CountryCode: "de", WasListMatch: true}},
	}
	postalCodeCityResult = types.PairMatching{
		CityPostalCodeMatch:   true,
		CityPostalCodeMatches: []types.CityPostalCode{{City: "frankfurt am main", PostalCode: "60313", CountryCode: "de", WasListMatch: true}},
	}
)

func TestNewMatcherGetConfig(t *testing.T) {
	config := algorithms.MatchSeverityConfig{
		Algorithm:          edlib.DamerauLevenshtein,
		AlgorithmThreshold: 0.8,
	}

	lm := NewMatcher(config)

	if !reflect.DeepEqual(lm.GetConfig(), config) {
		t.Errorf("GetConfig() = %+v, want %+v", lm.GetConfig(), config)
	}
}

func TestRegisterUnsupportedCountryIsIgnored(t *testing.T) {
	lm := NewMatcher(algorithms.MatchSeverityConfig{})

	if err := lm.Register("us", types2.DatabaseConfig{}, algorithms.MatchSeverityConfig{}); err != nil {
		t.Fatalf("Register() error = %v, want nil", err)
	}
	if lm.Possible("us") {
		t.Error("Possible(us) = true, want false for a country without list matcher")
	}
}

func TestPossible(t *testing.T) {
	lm := NewMatcher(algorithms.MatchSeverityConfig{})

	if lm.Possible("de") {
		t.Error("Possible(de) = true before registering a checker")
	}

	lm.RegisterChecker(&fakeChecker{countryCode: "de"})

	tests := []struct {
		countryCode string
		want        bool
	}{
		{countryCode: "de", want: true},
		{countryCode: "at", want: false},
		{countryCode: "", want: false},
		{countryCode: "DE", want: false},
	}
	for _, test := range tests {
		t.Run(test.countryCode, func(t *testing.T) {
			if got := lm.Possible(test.countryCode); got != test.want {
				t.Errorf("Possible(%q) = %v, want %v", test.countryCode, got, test.want)
			}
		})
	}
}

func TestGetCheckerPicksMatchingCountry(t *testing.T) {
	lm := NewMatcher(algorithms.MatchSeverityConfig{})
	at := &fakeChecker{countryCode: "at"}
	de := &fakeChecker{countryCode: "de"}
	lm.RegisterChecker(at)
	lm.RegisterChecker(de)

	got, err := lm.getChecker("de")
	if err != nil {
		t.Fatalf("getChecker(de) error = %v", err)
	}
	if got != de {
		t.Errorf("getChecker(de) returned checker for %q", got.GetCountryCode())
	}

	if _, err := lm.getChecker("fr"); err == nil {
		t.Error("getChecker(fr) error = nil, want error")
	}
}

func TestHandleCombinesAllChecks(t *testing.T) {
	lm := NewMatcher(algorithms.MatchSeverityConfig{})
	checker := &fakeChecker{
		countryCode:      "de",
		cityStreet:       &cityStreetResult,
		postalCodeStreet: &postalCodeStreetResult,
		postalCodeCity:   &postalCodeCityResult,
		gotInput:         make(chan types.NormalizeInput, 1),
	}
	lm.RegisterChecker(checker)

	got := <-lm.Handle(context.Background(), deInput(t))

	want := types.PairMatching{
		StreetCityMatch:         true,
		StreetCityMatches:       cityStreetResult.StreetCityMatches,
		PostalCodeStreetMatch:   true,
		PostalCodeStreetMatches: postalCodeStreetResult.PostalCodeStreetMatches,
		CityPostalCodeMatch:     true,
		CityPostalCodeMatches:   postalCodeCityResult.CityPostalCodeMatches,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Handle() = %+v, want %+v", got, want)
	}

	// the checker receives the normalized input
	normalized := <-checker.gotInput
	if normalized.CountryCode != "de" || normalized.PostalCode != "60313" || len(normalized.Streets) == 0 {
		t.Errorf("checker got input %+v, want normalized DE input", normalized)
	}
}

func TestHandleKeepsResultsOfFailedChecks(t *testing.T) {
	lm := NewMatcher(algorithms.MatchSeverityConfig{})
	lm.RegisterChecker(&fakeChecker{
		countryCode:      "de",
		cityStreet:       &types.PairMatching{},
		postalCodeStreet: &types.PairMatching{},
		postalCodeCity:   &postalCodeCityResult,
	})

	got := <-lm.Handle(context.Background(), deInput(t))

	if got.StreetCityMatch || got.PostalCodeStreetMatch {
		t.Errorf("street matches = %v/%v, want false", got.StreetCityMatch, got.PostalCodeStreetMatch)
	}
	if !got.CityPostalCodeMatch || len(got.CityPostalCodeMatches) != 1 {
		t.Errorf("city/postal code match = %+v, want one match", got)
	}
}

func TestHandleUnknownCountryReturnsEmptyResult(t *testing.T) {
	lm := NewMatcher(algorithms.MatchSeverityConfig{})
	lm.RegisterChecker(&fakeChecker{countryCode: "de"})

	input := deInput(t)
	input.CountryCode = "fr"

	c := lm.Handle(context.Background(), input)
	got, ok := <-c
	if !ok {
		t.Fatal("channel closed without result")
	}
	if !reflect.DeepEqual(got, types.PairMatching{}) {
		t.Errorf("Handle() = %+v, want empty result", got)
	}
	if _, ok := <-c; ok {
		t.Error("channel not closed after result")
	}
}

func TestHandleContextCancelledReturnsPartialResult(t *testing.T) {
	lm := NewMatcher(algorithms.MatchSeverityConfig{})
	// only the city/street check answers, the others never do
	lm.RegisterChecker(&fakeChecker{
		countryCode: "de",
		cityStreet:  &cityStreetResult,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	select {
	case got := <-lm.Handle(ctx, deInput(t)):
		if !got.StreetCityMatch {
			t.Errorf("Handle() = %+v, want the city/street result received before the timeout", got)
		}
		if got.PostalCodeStreetMatch || got.CityPostalCodeMatch {
			t.Errorf("Handle() = %+v, want no results from checks that did not answer", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Handle() did not return after the context was cancelled")
	}
}
