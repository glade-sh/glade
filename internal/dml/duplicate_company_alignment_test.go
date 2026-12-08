package dml

import (
	"math"
	"testing"
)

// Custom Account names from duplicate_standard_rules and duplicate_fuzzy_matching.
// The two directions have separate native observations.
func TestDuplicateCompanySecondWordVowels(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want bool
	}{
		{"Western Silverline", "Western Silverlane", true},       // SY2.05
		{"Ridgeline Homestead", "Ridgeline Homestiad", true},     // SY4.02
		{"Ridgeline Hummingbird", "Ridgeline Hummingburd", true}, // SY4.04
		{"Ridgeline Glenwood", "Ridgeline Glenwoid", true},       // SY4.04
		{"Ironbridge Kingfisher", "Ironbridge Kingfishur", true}, // SY4.06
		{"Bayside Stillwater", "Bayside Stillwatur", true},       // SY4.07
		{"Acme Momentum", "Acme Momentem", true},                 // Probe3 CompanyName
		{"Acme Momentum", "Acme Momentom", true},
		{"Acme Momentem", "Acme Momentom", true},
		{"Harley Davidson", "Harley Davidsan", true},
		{"Evertrue Stonegate", "Evertrue Stinegate", false},     // SY4.04
		{"Ironbridge Westbrook", "Ironbridge Westrbook", false}, // SY4.02
	} {
		for _, pair := range [][2]string{{tc.a, tc.b}, {tc.b, tc.a}} {
			ok, score := FuzzyScore("CompanyName", pair[0], pair[1], false)
			if ok != tc.want || ok && math.Round(score) != 100 {
				t.Errorf("%q -> %q: matched %t at %.2f, want matched %t (100 on match)", pair[0], pair[1], ok, score, tc.want)
			}
			hits, engine := standardRowMatches(t, standardNativeRow{
				Object: "Account", Rule: "FzName",
				Candidates: []map[string]string{{"Name": pair[0]}},
				Existing:   []map[string]string{{"Name": pair[1]}},
			})
			confidence, matched := hits[[2]int{0, 0}]
			if hits == nil || matched != tc.want || matched && confidence != 100 {
				t.Errorf("FzName %q -> %q: matched %t at %v, engine %q", pair[0], pair[1], matched, confidence, engine)
			}
		}
	}
}
