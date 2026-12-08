package dml

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Synthetic record pairs in duplicate_fuzzy_matching/org.tsv. Entries contain
// inputs only. Both directions can occur in several rows, including different
// blank policies, follow-up panels and API versions. Each observation supplies
// its own verdict and confidence.
var duplicateNamePairs = map[string][][2]string{
	"FirstName": {
		{"Robert", "Bob"},
		{"Robert", "Bobby"},
		{"Jonathan", "Jon"},
		{"Jonathan", "John"},
		{"Elizabeth", "Liz"},
		{"Elizabeth", "Beth"},
		{"Michael", "Mike"},
		{"William", "Bill"},
		{"Catherine", "Cathy"},
		{"Catherine", "Katherine"},
		{"Joseph", "Josef"},
		{"Jose", "Josef"},
		{"Steven", "Stephen"},
		{"Zoe", "Zoë"},
		{"Maria", "Maira"},
		{"Michael", "Micheal"},
		{"John", "Jonh"},
		{"Jeffery", "Jeffrey"},
		{"Kristen", "Kirsten"},
		{"Tamsin", "Tamsni"},
		{"Vamsin", "Vasmin"},
		{"Vorkel", "Vorpel"},
		{"Vorkelina", "Forkelina"},
		{"Zathor", "Zator"},
		{"Qorvath", "Qorvat"},
		{"Zeo", "Zeon"},
		{"Kai", "Kay"},
		{"J", "Jo"},
		{"J", "Jonathan"},
		{"", "J"},
		{"Oluwaseun", "Oluwasen"},
		{"Ravindra", "Ravindar"},
		{"Luis", "Luisa"},
		{"Ana", "Anna"},
		{"Sofia", "Sophia"},
	},
	"LastName": {
		{"Smith", "Smyth"},
		{"Smith", "Smth"},
		{"Smith", "Simth"},
		{"Smith", "Smiht"},
		{"Schmidt", "Schmitt"},
		{"Johnson", "Jonson"},
		{"Johnson", "Jhonson"},
		{"O'Brien", "OBrien"},
		{"Müller", "Muller"},
		{"Müller", "Mueller"},
		{"Garcia", "García"},
		{"Garcia", "Gracia"},
		{"Nguyen", "Nguyn"},
		{"Brown", "Braun"},
		{"Lee", "Li"},
		{"Lee", "Leigh"},
		{"Kowalski", "Kowalsky"},
		{"Kowalski", "Kovalski"},
		{"Muñoz", "Munoz"},
		{"Nuñez", "Nunez"},
		{"Lévesque", "Levesque"},
		{"Søren", "Soren"},
		{"Björk", "Bjork"},
		{"Campbell", "Cambell"},
		{"Martinez", "Martinpz"},
		{"Walker", "Wallker"},
		{"Frost", "Frosr"},
		{"Lynch", "Lymch"},
		{"Hoffman", "Hoffmann"},
		{"Harris", "Harriss"},
	},
	"CompanyName": {
		{"Department of Energy", "Department of Labor"},
		{"Hewlett Packard", "Hewlett Packard Enterprise"},
		{"Zorblat Quantum Widgets", "Zorblat Quantum Widgets International"},
		{"ZQW", "Zorblat Quantum Widgets"},
		{"Redwood Dental", "Redwood Capital Partners"},
		{"Lumina Analytics", "Lumen Analytics Group Holdings"},
		{"Acme", "Acme Inc"},
		{"Acme Horizon", "Acme Harizan"},
	},
}

func TestDuplicateNamePairNativeConfidences(t *testing.T) {
	t.Run("Company.Syllable.SY2.05", func(t *testing.T) {
		raw, err := os.ReadFile(filepath.Join(standardRulesFixture, "org.tsv"))
		if err != nil {
			t.Fatal(err)
		}
		const rowPrefix = "67.0\tanonymous\tCompany.Syllable.SY2.05\t"
		for _, line := range strings.Split(string(raw), "\n") {
			data, ok := strings.CutPrefix(line, rowPrefix)
			if !ok {
				continue
			}
			var row standardNativeRow
			if err := json.Unmarshal([]byte(data), &row); err != nil {
				t.Fatal(err)
			}
			got, engine := standardRowMatches(t, row)
			if len(got) != len(row.Matches) {
				t.Errorf("got %d matches via %s, native has %d", len(got), engine, len(row.Matches))
			}
			for _, match := range row.Matches {
				i, j := int(match[0]), int(match[1])
				if confidence, found := got[[2]int{i, j}]; !found || confidence != match[2] {
					t.Errorf("%q -> %q: got matched %t at %.0f, native match at %.0f", row.Candidates[i]["Name"], row.Existing[j]["Name"], found, confidence, match[2])
				}
			}
			return
		}
		t.Fatal("missing API 67.0 anonymous native syllable alignment row")
	})

	raw, err := os.ReadFile(filepath.Join(fuzzyFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	// Require evidence at each API independently. A nil first name can be a
	// candidate, but its stored record has no self-match under NullNotAllowed.
	type observation struct {
		api, method, candidate, existing string
	}
	observed := map[observation]bool{}
	for method, pairs := range duplicateNamePairs {
		for _, pair := range pairs {
			for _, api := range []string{"62", "67"} {
				observed[observation{api, method, pair[0], pair[1]}] = false
				if pair[0] != "" {
					observed[observation{api, method, pair[1], pair[0]}] = false
				}
			}
		}
	}
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		cells := strings.SplitN(line, "\t", 4)
		if len(cells) != 4 {
			t.Fatal("invalid native row")
		}
		var row fuzzyNativeRow
		if err := json.Unmarshal([]byte(cells[3]), &row); err != nil {
			t.Fatal(err)
		}
		if len(duplicateNamePairs[row.Method]) == 0 {
			continue
		}
		native := make(map[[2]int]float64, len(row.Matches))
		for _, match := range row.Matches {
			native[[2]int{int(match[0]), int(match[1])}] = match[2]
		}
		rule := fuzzyRule(row).MatchRules[0]
		names := make([]string, len(row.Values))
		for i, value := range row.Values {
			if value != nil {
				names[i] = *value
			}
		}
		for j, existing := range names {
			// The capture establishes non-matches only against indexed
			// records. A self-match confirms indexing.
			if _, indexed := native[[2]int{j, j}]; !indexed {
				continue
			}
			for i, candidate := range names {
				key := observation{cells[0], row.Method, candidate, existing}
				if _, selected := observed[key]; !selected {
					continue
				}
				want, found := native[[2]int{i, j}]
				got, supported, confidence := customDuplicateMatch(rule, nil, fuzzyRecord(row, row.Values[i]), fuzzyRecord(row, row.Values[j]))
				if !supported || got != found || (found && math.Round(confidence) != want) {
					t.Errorf("API %s %s %q -> %q: got %v %.2f (supported %v), native %v %.0f", cells[0], cells[2], candidate, existing, got, confidence, supported, found, want)
				}
				observed[key] = true
			}
		}
	}
	for key, seen := range observed {
		if !seen {
			t.Errorf("missing native observation at API %s for %s %q -> %q", key.api, key.method, key.candidate, key.existing)
		}
	}
}
