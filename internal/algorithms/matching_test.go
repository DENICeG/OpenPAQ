// SPDX-FileCopyrightText: 2025 DENIC eG and OpenPAQ contributors
// SPDX-License-Identifier: AGPL-3.0-only

package algorithms

import (
	"github.com/hbollon/go-edlib"
	"reflect"
	"slices"
	"testing"
)

func TestGetMatches(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		compareTo []string
		config    MatchSeverityConfig
		expected  []MatchResult
		shouldErr bool
	}{
		{
			name:      "Simple Match",
			input:     "word",
			compareTo: []string{"word"},
			config: MatchSeverityConfig{
				Algorithm:          edlib.DamerauLevenshtein,
				AlgorithmThreshold: 1,
			},
			expected: []MatchResult{
				{
					Value:      "word",
					Similarity: 1,
					WasPartial: false,
				},
			},
			shouldErr: false,
		},
		// next test
		{
			name:      "No Match",
			input:     "stuff",
			compareTo: []string{"word"},
			config: MatchSeverityConfig{
				Algorithm:          edlib.DamerauLevenshtein,
				AlgorithmThreshold: 1,
			},
			expected:  nil,
			shouldErr: true,
		},
		// next test
		{
			name:      "No matches - threshold to high",
			input:     "wordz",
			compareTo: []string{"word"},
			config: MatchSeverityConfig{
				Algorithm:          edlib.DamerauLevenshtein,
				AlgorithmThreshold: 1,
			},
			expected:  nil,
			shouldErr: true,
		},
		// next test
		{
			name:      "Almost the right word",
			input:     "wordz",
			compareTo: []string{"word"},
			config: MatchSeverityConfig{
				Algorithm:          edlib.DamerauLevenshtein,
				AlgorithmThreshold: 0.8,
			},
			expected: []MatchResult{
				{
					Value:      "word",
					Similarity: 0.8,
					WasPartial: false,
				},
			},
			shouldErr: false,
		},
		// next test
		{
			name:      "Multiple response",
			input:     "word",
			compareTo: []string{"word", "word2", "word33"},
			config: MatchSeverityConfig{
				Algorithm:          edlib.DamerauLevenshtein,
				AlgorithmThreshold: 0.6,
			},
			expected: []MatchResult{
				{
					Value:      "word",
					Similarity: 1,
					WasPartial: false,
				},
				{
					Value:      "word2",
					Similarity: 0.8,
					WasPartial: false,
				},
				{
					Value:      "word33",
					Similarity: 0.6666667,
					WasPartial: false,
				},
			},
			shouldErr: false,
		},
		// next test
		{
			name:      "Simple Match - Allow partial match",
			input:     "word",
			compareTo: []string{"word"},
			config: MatchSeverityConfig{
				Algorithm:          edlib.DamerauLevenshtein,
				AlgorithmThreshold: 1,
				AllowPartialMatch:  true,
			},
			expected: []MatchResult{
				{
					Value:      "word",
					Similarity: 1,
					WasPartial: false,
				},
			},
			shouldErr: false,
		},
		// next test
		{
			name:      "Simple Match - Allow partial match",
			input:     "word asdf",
			compareTo: []string{"word", "word asdfg"},
			config: MatchSeverityConfig{
				Algorithm:                 edlib.DamerauLevenshtein,
				AlgorithmThreshold:        1,
				PartialAlgorithmThreshold: 1,
				AllowPartialMatch:         true,
			},
			expected: []MatchResult{
				{
					Value:      "word",
					Similarity: 0.44444445,
					WasPartial: true,
				},
			},
			shouldErr: false,
		},
		// next test
		{
			name:      "Multiple Match - Allow partial match",
			input:     "word asdf",
			compareTo: []string{"word", "word asdf"},
			config: MatchSeverityConfig{
				Algorithm:          edlib.DamerauLevenshtein,
				AlgorithmThreshold: 1,
				AllowPartialMatch:  true,
			},
			expected: []MatchResult{
				{
					Value:      "word asdf",
					Similarity: 1,
					WasPartial: false,
				},
				{
					Value:      "word",
					Similarity: 0.44444445,
					WasPartial: true,
				},
			},
			shouldErr: false,
		},
		// next test
		{
			name:      "Single Match - Allow partial match",
			input:     "word asdf",
			compareTo: []string{"word1"},
			config: MatchSeverityConfig{
				Algorithm:                 edlib.DamerauLevenshtein,
				AlgorithmThreshold:        1,
				AllowPartialMatch:         true,
				PartialAlgorithm:          edlib.DamerauLevenshtein,
				PartialAlgorithmThreshold: 0.5,
			},
			expected: []MatchResult{
				{
					Value:      "word1",
					Similarity: 0.44444445,
					WasPartial: true,
				},
			},
			shouldErr: false,
		},
		// next test
		{
			name:      "Partial Match - AllowPartialCompareListMatch",
			input:     "word",
			compareTo: []string{"stuff before word1", "word two"},
			config: MatchSeverityConfig{
				Algorithm:                    edlib.DamerauLevenshtein,
				AlgorithmThreshold:           0.9,
				PartialAlgorithm:             edlib.DamerauLevenshtein,
				PartialAlgorithmThreshold:    0.8,
				AllowPartialMatch:            true,
				AllowPartialCompareListMatch: true,
			},
			expected: []MatchResult{
				{
					Value:      "word two",
					Similarity: 0.5,
					WasPartial: true,
				},
				{
					Value:      "stuff before word1",
					Similarity: 0.22222222,
					WasPartial: true,
				},
			},
			shouldErr: false,
		},
		// next test
		{
			name:      "Partial Match-AllowPartialCompareListMatch-1",
			input:     "word",
			compareTo: []string{"stuff before word1", "word two"},
			config: MatchSeverityConfig{
				Algorithm:                    edlib.DamerauLevenshtein,
				AlgorithmThreshold:           0.9,
				PartialAlgorithm:             edlib.DamerauLevenshtein,
				PartialAlgorithmThreshold:    1,
				AllowPartialMatch:            true,
				AllowPartialCompareListMatch: true,
			},
			expected: []MatchResult{
				{
					Value:      "word two",
					Similarity: 0.5,
					WasPartial: true,
				},
			},
			shouldErr: false,
		},
		// next test
		{
			name:      "Partial Match-AllowPartialCompareListMatch-2",
			input:     "stuff word",
			compareTo: []string{"stuff before word1", "word two"},
			config: MatchSeverityConfig{
				Algorithm:                    edlib.DamerauLevenshtein,
				AlgorithmThreshold:           0.9,
				PartialAlgorithm:             edlib.DamerauLevenshtein,
				PartialAlgorithmThreshold:    0.8,
				AllowPartialMatch:            true,
				AllowPartialCompareListMatch: true,
			},
			expected: []MatchResult{
				{
					Value:      "stuff before word1",
					Similarity: 0.5555556,
					WasPartial: true,
				},
				{
					Value:      "word two",
					Similarity: 0.2,
					WasPartial: true,
				},
			},
			shouldErr: false,
		},
		// next test
		{
			name:      "Partial Match-AllowPartialCompareListMatch-3",
			input:     "stuff word",
			compareTo: []string{"stuff before word1", "word1 two"},
			config: MatchSeverityConfig{
				Algorithm:                    edlib.DamerauLevenshtein,
				AlgorithmThreshold:           0.9,
				PartialAlgorithm:             edlib.DamerauLevenshtein,
				PartialAlgorithmThreshold:    1,
				AllowPartialMatch:            true,
				AllowPartialCompareListMatch: true,
			},
			expected: []MatchResult{
				{
					Value:      "stuff before word1",
					Similarity: 0.5555556,
					WasPartial: true,
				},
			},
			shouldErr: false,
		},
		// next test
		{
			name:      "Partial Match-AllowPartialCompareListMatch-4",
			input:     "stuff word",
			compareTo: []string{"stuff before word1", "word two"},
			config: MatchSeverityConfig{
				Algorithm:                    edlib.DamerauLevenshtein,
				AlgorithmThreshold:           0.9,
				PartialAlgorithm:             edlib.DamerauLevenshtein,
				PartialAlgorithmThreshold:    1,
				AllowPartialMatch:            true,
				AllowPartialCompareListMatch: true,
				PartialExcludeWords:          []string{"stuff"},
			},
			expected: []MatchResult{
				{
					Value:      "word two",
					Similarity: 0.2,
					WasPartial: true,
				},
			},
			shouldErr: false,
		},
		// next test
		{
			name:      "Partial Match-AllowPartialCompareListMatch",
			input:     "stuff before word stuff behind",
			compareTo: []string{"word stuff"},
			config: MatchSeverityConfig{
				Algorithm:                          edlib.DamerauLevenshtein,
				AlgorithmThreshold:                 0.9,
				PartialAlgorithm:                   edlib.DamerauLevenshtein,
				PartialAlgorithmThreshold:          1,
				AllowPartialMatch:                  true,
				AllowCombineAllForwardCombinations: true,
			},
			expected: []MatchResult{
				{
					Value:      "word stuff",
					Similarity: 0.33333334,
					WasPartial: true,
				},
			},
			shouldErr: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			res, err := GetMatches(test.input, test.compareTo, test.config)

			if err != nil && !test.shouldErr {
				t.Errorf("got unexpected error: %s", err)
			}

			if !reflect.DeepEqual(test.expected, res) {
				t.Errorf("GetMatches() got: %v, expected %v", res, test.expected)
			}
		})
	}
}

var testDirectionals = []string{"east", "north", "northeast", "northwest", "south", "southeast", "southwest", "west"}

func TestSplitOptionalTokens(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantCore    string
		wantRemoved []string
	}{
		{name: "leading", input: "southwest bowerman drive", wantCore: "bowerman drive", wantRemoved: []string{"southwest"}},
		{name: "trailing", input: "paces ferry road northwest", wantCore: "paces ferry road", wantRemoved: []string{"northwest"}},
		{name: "leading and trailing sorted", input: "west main street north", wantCore: "main street", wantRemoved: []string{"north", "west"}},
		{name: "middle is kept", input: "old north church road", wantCore: "old north church road", wantRemoved: nil},
		{name: "none", input: "main street", wantCore: "main street", wantRemoved: nil},
		{name: "single word left", input: "west broadway", wantCore: "broadway", wantRemoved: []string{"west"}},
		{name: "only directionals are kept", input: "north", wantCore: "north", wantRemoved: nil},
		{name: "empty", input: "", wantCore: "", wantRemoved: nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			core, removed := splitOptionalTokens(test.input, testDirectionals)
			if core != test.wantCore {
				t.Errorf("core: got %q, want %q", core, test.wantCore)
			}
			if !slices.Equal(removed, test.wantRemoved) {
				t.Errorf("removed: got %q, want %q", removed, test.wantRemoved)
			}
		})
	}
}

func TestGetMatchesOptionalTokens(t *testing.T) {
	config := MatchSeverityConfig{
		Algorithm:             edlib.DamerauLevenshtein,
		AlgorithmThreshold:    0.8,
		OptionalTokens:        testDirectionals,
		OptionalTokensPenalty: 0.9,
	}

	tests := []struct {
		name           string
		input          string
		compareTo      []string
		wantValue      string
		wantSimilarity float32
		wantPartial    bool
	}{
		{name: "missing leading directional in input", input: "bowerman drive", compareTo: []string{"southwest bowerman drive"}, wantValue: "southwest bowerman drive", wantSimilarity: 0.9, wantPartial: true},
		{name: "missing trailing directional in input", input: "paces ferry road", compareTo: []string{"paces ferry road northwest"}, wantValue: "paces ferry road northwest", wantSimilarity: 0.9, wantPartial: true},
		{name: "missing directional in compare list", input: "north tryon street", compareTo: []string{"tryon street"}, wantValue: "tryon street", wantSimilarity: 0.9, wantPartial: true},
		{name: "prefix vs suffix with same directional", input: "north main street", compareTo: []string{"main street north"}, wantValue: "main street north", wantSimilarity: 0.9, wantPartial: true},
		{name: "exact match keeps full similarity", input: "southwest bowerman drive", compareTo: []string{"southwest bowerman drive"}, wantValue: "southwest bowerman drive", wantSimilarity: 1, wantPartial: false},
		{name: "picks the matching directional", input: "paces ferry road southeast", compareTo: []string{"paces ferry road northwest", "paces ferry road southeast"}, wantValue: "paces ferry road southeast", wantSimilarity: 1, wantPartial: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res, err := GetMatches(test.input, test.compareTo, config)
			if err != nil {
				t.Fatalf("got error %v, want nil", err)
			}
			if res[0].Value != test.wantValue || res[0].WasPartial != test.wantPartial {
				t.Errorf("got %+v, want value %q partial %v", res[0], test.wantValue, test.wantPartial)
			}
			if diff := res[0].Similarity - test.wantSimilarity; diff > 0.001 || diff < -0.001 {
				t.Errorf("similarity: got %v, want %v", res[0].Similarity, test.wantSimilarity)
			}
		})
	}
}

func TestGetMatchesOptionalTokensNoMatch(t *testing.T) {
	config := MatchSeverityConfig{
		Algorithm:             edlib.DamerauLevenshtein,
		AlgorithmThreshold:    0.8,
		OptionalTokens:        testDirectionals,
		OptionalTokensPenalty: 0.9,
	}

	tests := []struct {
		name      string
		input     string
		compareTo []string
	}{
		{name: "conflicting directionals", input: "paces ferry road southeast", compareTo: []string{"paces ferry road northwest"}},
		{name: "north vs south", input: "north main street", compareTo: []string{"south main street"}},
		{name: "single word left is a different street", input: "broadway", compareTo: []string{"west broadway"}},
		{name: "conflicting directionals with single word left", input: "west broadway", compareTo: []string{"east broadway"}},
		{name: "different street after removing directional", input: "bowerman drive", compareTo: []string{"southwest murray boulevard"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res, err := GetMatches(test.input, test.compareTo, config)
			if err == nil {
				t.Errorf("got %+v, want no match", res)
			}
		})
	}
}

func TestGetMatchesWithoutOptionalTokensUnchanged(t *testing.T) {
	config := MatchSeverityConfig{
		Algorithm:          edlib.DamerauLevenshtein,
		AlgorithmThreshold: 0.8,
	}
	if res, err := GetMatches("bowerman drive", []string{"southwest bowerman drive"}, config); err == nil {
		t.Errorf("got %+v, want no match without optional tokens", res)
	}
}
