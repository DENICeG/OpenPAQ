// SPDX-FileCopyrightText: 2025 DENIC eG and OpenPAQ contributors
// SPDX-License-Identifier: AGPL-3.0-only

package algorithms

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/hbollon/go-edlib"
)

type MatchResult struct {
	Value      string
	Similarity float32
	WasPartial bool
}

func GetMatches(input string, compareTo []string, config MatchSeverityConfig) ([]MatchResult, error) {
	var result []MatchResult

	matches, err := calculateSimilarity(input, compareTo, config.Algorithm, config.AlgorithmThreshold)
	if err == nil {
		result = append(result, matches...)
	}

	if config.AllowPartialMatch {
		matches, err = getPartialMatches(input, compareTo, config)
		if err == nil {
			result = append(result, matches...)
		}
	}

	if len(config.OptionalTokens) > 0 {
		result = append(result, getOptionalTokenMatches(input, compareTo, config)...)
		result = removeOptionalTokenConflicts(input, result, config.OptionalTokens)
	}

	if len(result) > 0 {
		cleanedResults := cleanMatchResults(result)
		return cleanedResults, nil
	}

	return result, errors.New("no matches found")
}

func getPartialMatches(input string, compareTo []string, config MatchSeverityConfig) ([]MatchResult, error) {
	var result []MatchResult

	var splitInputs []string

	if len(config.PartialInputSeparators) == 0 {
		config.PartialInputSeparators = []string{" "}
	}

	if config.AllowCombineAllForwardCombinations {
		splitInputs = combineAllForwardCombinations(input, config.PartialInputSeparators)
	} else {
		splitInputs = splitString(input, config.PartialInputSeparators)
	}

	splitInputs = filterList(splitInputs, config.PartialExcludeWords)
	compareTo = filterList(compareTo, config.PartialExcludeWords)

	for _, splitInput := range splitInputs {

		res, _ := calculateSimilarity(splitInput, compareTo, config.PartialAlgorithm, config.PartialAlgorithmThreshold)

		if len(res) > 0 {
			for _, item := range res {

				var err error
				item.Similarity, err = edlib.StringsSimilarity(input, item.Value, config.PartialAlgorithm)
				if err == nil {
					item.WasPartial = true
					result = append(result, item)
				}
			}
		}
	}

	if config.AllowPartialCompareListMatch {

		var splitCompareTo []string
		if len(config.PartialCompareListSeparators) == 0 {
			config.PartialCompareListSeparators = []string{" "}
		}

		for _, splitInput := range splitInputs {
			for _, compareItem := range compareTo {
				splitCompareTo = splitString(compareItem, config.PartialCompareListSeparators)
				splitCompareTo = filterList(splitCompareTo, config.PartialExcludeWords)

				res, _ := calculateSimilarity(splitInput, splitCompareTo, config.PartialAlgorithm, config.PartialAlgorithmThreshold)

				if len(res) > 0 {
					for _, item := range res {

						var err error
						item.Similarity, err = edlib.StringsSimilarity(input, compareItem, config.PartialAlgorithm)
						if err == nil {
							item.WasPartial = true
							item.Value = compareItem
							result = append(result, item)
						}
					}
				}

			}
		}

	}

	if len(result) > 0 {
		return result, nil
	}

	return nil, fmt.Errorf("no match found")

}

// minRemainingTokens is the number of words that must remain after removing
// optional tokens, so "west broadway" is not reduced to "broadway" (a different street).
const minRemainingTokens = 2

// getOptionalTokenMatches compares input and candidates after removing optional
// tokens (e.g. US directionals) at the start and end of both strings. A token may be
// missing on one side, but if both sides have optional tokens they must be the same,
// so "paces ferry road southeast" never matches "paces ferry road northwest".
// Similarities are multiplied by OptionalTokensPenalty and marked as partial.
func getOptionalTokenMatches(input string, compareTo []string, config MatchSeverityConfig) []MatchResult {
	penalty := config.OptionalTokensPenalty
	if penalty <= 0 {
		penalty = 1
	}

	inputCore, inputTokens := splitOptionalTokens(input, config.OptionalTokens)
	if len(strings.Fields(inputCore)) < minRemainingTokens {
		return nil
	}

	var result []MatchResult
	for _, candidate := range compareTo {
		candidateCore, candidateTokens := splitOptionalTokens(candidate, config.OptionalTokens)
		if len(strings.Fields(candidateCore)) < minRemainingTokens {
			continue
		}
		if len(inputTokens) == 0 && len(candidateTokens) == 0 {
			continue
		}
		if optionalTokensConflict(inputTokens, candidateTokens) {
			continue
		}

		similarity, err := edlib.StringsSimilarity(inputCore, candidateCore, config.Algorithm)
		if err != nil || similarity < config.AlgorithmThreshold {
			continue
		}

		result = append(result, MatchResult{
			Value:      candidate,
			Similarity: similarity * penalty,
			WasPartial: true,
		})
	}

	return result
}

// optionalTokensConflict reports whether both sides carry optional tokens that differ
// (e.g. "southeast" vs "northwest").
func optionalTokensConflict(a, b []string) bool {
	return len(a) > 0 && len(b) > 0 && !slices.Equal(a, b)
}

// removeOptionalTokenConflicts drops matches whose optional tokens contradict the
// input. This also applies to regular matches: "north main street" and
// "south main street" are similar enough to pass the threshold, but are different streets.
func removeOptionalTokenConflicts(input string, matches []MatchResult, optional []string) []MatchResult {
	_, inputTokens := splitOptionalTokens(input, optional)
	if len(inputTokens) == 0 {
		return matches
	}

	var result []MatchResult
	for _, m := range matches {
		_, valueTokens := splitOptionalTokens(m.Value, optional)
		if optionalTokensConflict(inputTokens, valueTokens) {
			continue
		}
		result = append(result, m)
	}
	return result
}

// splitOptionalTokens removes optional tokens from the start and end of s and returns
// the remaining string and the removed tokens (sorted). Optional tokens in the middle
// are part of the name and kept. If s consists only of optional tokens, nothing is removed.
func splitOptionalTokens(s string, optional []string) (core string, removed []string) {
	words := strings.Fields(s)

	start := 0
	for start < len(words) && slices.Contains(optional, words[start]) {
		removed = append(removed, words[start])
		start++
	}
	end := len(words)
	for end > start && slices.Contains(optional, words[end-1]) {
		removed = append(removed, words[end-1])
		end--
	}

	if end == start {
		return s, nil
	}

	sort.Strings(removed)
	return strings.Join(words[start:end], " "), removed
}

func filterList(input, filter []string) []string {
	var result []string

	for _, candidate := range input {
		if slices.Contains(filter, candidate) {
			continue
		}
		result = append(result, candidate)

	}

	return result
}

func calculateSimilarity(valueToTest string, allowedValues []string, algorithm edlib.Algorithm, threshold float32) ([]MatchResult, error) {
	res, err := edlib.FuzzySearchSet(valueToTest, allowedValues, 10, algorithm)

	if err != nil || res == nil {
		return nil, errors.New("no match found")
	}

	var cleanedList []string

	for _, item := range res {
		if item != "" {
			cleanedList = append(cleanedList, item)
		}
	}

	var result []MatchResult

	for _, candidate := range cleanedList {

		similarity, err := edlib.StringsSimilarity(valueToTest, candidate, algorithm)

		if err != nil {
			continue
		}

		if similarity >= threshold {

			result = append(result, MatchResult{
				Value:      candidate,
				Similarity: similarity,
			})
		}

	}

	return result, nil

}

func cleanMatchResults(input []MatchResult) []MatchResult {
	var cleanedResults []MatchResult
	knownResults := make(map[string]MatchResult)

	for _, res := range input {

		knownResult, ok := knownResults[res.Value]

		if !ok {
			knownResults[res.Value] = res
		}

		if knownResult.Similarity < res.Similarity {
			knownResults[res.Value] = res
		}
	}

	for _, res := range knownResults {
		cleanedResults = append(cleanedResults, res)
	}

	sort.Slice(cleanedResults, func(i, j int) bool {
		return cleanedResults[i].Similarity > cleanedResults[j].Similarity
	})

	return cleanedResults
}

func combineAllForwardCombinations(input string, separators []string) []string {

	var listOfSingleWords []string
	for _, sep := range separators {

		listOfSingleWords = append(listOfSingleWords, strings.Split(input, sep)...)
	}

	result := make([]string, 0)

	for i := 0; i < len(listOfSingleWords); i++ {
		var temp []string
		for j, word := range listOfSingleWords {
			if i <= j {
				temp = append(temp, word)
				result = append(result, strings.Join(temp, " "))
			}
		}
	}

	return result
}

func splitString(input string, separators []string) []string {

	var result []string
	for _, sep := range separators {
		result = append(result, strings.Split(input, sep)...)
	}

	return result
}

type MatchSeverityConfig struct {
	Algorithm                          edlib.Algorithm `json:"matching_algorithm"`
	AlgorithmThreshold                 float32         `json:"matching_threshold"`
	AllowPartialMatch                  bool
	AllowPartialCompareListMatch       bool
	PartialAlgorithm                   edlib.Algorithm `json:"partial_matching_algorithm"`
	PartialAlgorithmThreshold          float32         `json:"partial_matching_threshold"`
	DeListMatchAlgorithmThreshold      float32         `json:"de_list_matching_algorithm_threshold"`
	PartialInputSeparators             []string
	PartialExcludeWords                []string
	PartialCompareListSeparators       []string
	AllowCombineAllForwardCombinations bool
	AllowedAmountOfChangedChars        int `json:"allowed_amount_of_changed_chars"`
	// OptionalTokens may be missing on one side of a comparison (e.g. US directionals).
	OptionalTokens []string
	// OptionalTokensPenalty is multiplied with the similarity of matches that needed
	// OptionalTokens to be ignored (0 means no penalty).
	OptionalTokensPenalty float32
}
