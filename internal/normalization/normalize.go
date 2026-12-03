// SPDX-FileCopyrightText: 2025 DENIC eG and OpenPAQ contributors
// SPDX-License-Identifier: AGPL-3.0-only

package normalization

type Normalize interface {
	GetCountryCode() string
	City(string) (string, error)
	PostalCode(string) (string, error)
	Street(string) ([]string, error)
}

type Normalizer struct {
	availableCountries []Normalize
	fallback           Normalize
}

func NewNormalizer(fallback string) *Normalizer {
	n := &Normalizer{}

	for _, factory := range countryNormalizerFactories {
		countryNormalizer, err := factory()
		if err != nil {
			panic(err)
		}
		n.register(countryNormalizer)
	}

	for i := range n.availableCountries {
		if fallback == n.availableCountries[i].GetCountryCode() {
			n.fallback = n.availableCountries[i]
		}
	}

	return n
}

func (n *Normalizer) register(n2 Normalize) {
	for _, v := range n.availableCountries {
		if v.GetCountryCode() == n2.GetCountryCode() {
			return
		}
	}

	n.availableCountries = append(n.availableCountries, n2)
}

func (n *Normalizer) Get(countryCode string) Normalize {
	for _, v := range n.availableCountries {
		if v.GetCountryCode() == countryCode {
			return v
		}
	}

	return n.fallback
}

func removeDuplicate(sliceList []string) []string {
	allKeys := make(map[string]bool)
	var list []string
	for _, item := range sliceList {
		if item == "" {
			continue
		}
		if _, value := allKeys[item]; !value {
			allKeys[item] = true
			list = append(list, item)
		}
	}
	return list
}
