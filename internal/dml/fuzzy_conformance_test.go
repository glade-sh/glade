package dml

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const fuzzyFixture = "../apextest/testdata/conformance/duplicate_fuzzy_matching"

type fuzzyNativeRow struct {
	Object  string            `json:"object"`
	Field   string            `json:"field"`
	Method  string            `json:"method"`
	Blank   string            `json:"blank"`
	Const   map[string]string `json:"const"`
	Values  []*string         `json:"values"`
	Matches [][3]float64      `json:"matches"`
}

type fuzzyBound struct {
	// MinRecall is the least share of native matching pairs Glade must match.
	MinRecall float64 `json:"min_recall"`
	// MaxExtra is the most pairs Glade may match that native did not.
	MaxExtra int `json:"max_extra"`
	// MaxConfidenceError is the largest mean absolute difference allowed
	// between Glade's rounded match confidence and the native confidence over
	// the pairs both match.
	MaxConfidenceError float64 `json:"max_conf_mae"`
	// LegacyMaxConfidenceError is the bound origin/main ad1577dbc6 held, kept
	// for a Last Name row whose max_conf_mae rose with newly recovered pairs.
	// It applies to the pairs the origin/main scorer matches
	// (lastNameLegacyMatch), so their error cannot grow under the wider bound.
	LegacyMaxConfidenceError *float64 `json:"legacy_max_conf_mae"`
}

// lastNameLegacyMatch is the Last Name membership of origin/main ad1577dbc6:
// exact, match key, Metaphone 3, then the base keyboard scorer.
func lastNameLegacyMatch(a, b string) bool {
	x, y := foldText(a), foldText(b)
	if x == y {
		return true
	}
	if lastNameWordKey(x) != lastNameWordKey(y) {
		return false
	}
	x, y = lastNameApostrophes.Replace(x), lastNameApostrophes.Replace(y)
	if x == y || lastNameMetaphone3(x) == lastNameMetaphone3(y) {
		return true
	}
	matched, _ := lastNameKeyboard(x, y)
	return matched
}

type fuzzyCases struct {
	Bounds map[string]fuzzyBound `json:"bounds"`
}

func fuzzyRequiredField(object string) string {
	if object == "Account" {
		return "Name"
	}
	return "LastName"
}

// fuzzyRecord builds one probe record. Values with no text stay absent, and the
// object's required field takes a placeholder only when the probe leaves it
// out, as the native capture did. A row whose field is "A+B" varies two fields
// and separates their values with "|".
func fuzzyRecord(row fuzzyNativeRow, value *string) storage.Record {
	record := storage.Record{Object: row.Object, Fields: map[string]storage.Value{}}
	for field, constant := range row.Const {
		record.Fields[field] = storage.StringValue(constant)
	}
	if value != nil {
		fields := strings.Split(row.Field, "+")
		values := []string{*value}
		if len(fields) > 1 {
			values = strings.Split(*value, "|")
		}
		for i, field := range fields {
			record.Fields[field] = storage.StringValue(values[i])
		}
	}
	if _, ok := record.Fields[fuzzyRequiredField(row.Object)]; !ok {
		record.Fields[fuzzyRequiredField(row.Object)] = storage.StringValue("Blankrow")
	}
	return record
}

func fuzzyRule(row fuzzyNativeRow) storage.DuplicateRule {
	matching := storage.MatchingRule{Object: row.Object, Name: "Probe", Status: "Active"}
	fields, methods := strings.Split(row.Field, "+"), strings.Split(row.Method, "+")
	for i, field := range fields {
		matching.Items = append(matching.Items, storage.MatchingRuleItem{Field: field, Method: methods[i], BlankBehavior: row.Blank})
	}
	if len(fields) > 1 {
		matching.BooleanFilter = "1 AND 2"
	}
	if row.Field == "Title" {
		matching.BooleanFilter = "1 AND 2"
		matching.Items = append(matching.Items, storage.MatchingRuleItem{Field: "LastName", Method: "Exact", BlankBehavior: "NullNotAllowed"})
	}
	return storage.DuplicateRule{Name: "ProbeRule", Object: row.Object, Active: true, MatchRules: []storage.MatchingRule{matching}}
}

// fuzzyGladeMatches returns the (candidate, existing) index pairs Glade
// reports through the shared duplicate-rule path with their match
// confidences.
func fuzzyGladeMatches(t *testing.T, row fuzzyNativeRow) (map[[2]int]float64, string) {
	t.Helper()
	return fuzzyGladeMatchesAtVersion(t, "67", row)
}

func fuzzyGladeMatchesAtVersion(t *testing.T, api string, row fuzzyNativeRow) (map[[2]int]float64, string) {
	t.Helper()
	org := storage.OrgState{APIVersion: api + ".0", Objects: map[string]storage.ObjectState{}}
	storage.EnsureStandardObject(&org, row.Object)
	state := org.Objects[row.Object]
	if state.Records == nil {
		state.Records = map[storage.ID]storage.Record{}
	}
	index := map[storage.ID]int{}
	for i, value := range row.Values {
		record := fuzzyRecord(row, value)
		record.ID = storage.ID(fmt.Sprintf("%s%012d", map[string]string{"Account": "001", "Contact": "003"}[row.Object], i+1))
		state.Records[record.ID] = record
		index[record.ID] = i
	}
	org.Objects[row.Object] = state
	rule := fuzzyRule(row)
	got := map[[2]int]float64{}
	engine := ""
	for b, value := range row.Values {
		result, supported := FindDuplicateMatches(&org, rule, fuzzyRecord(row, value), nil)
		if !supported {
			return nil, "unsupported"
		}
		for _, match := range result.Matches {
			engine = match.Engine
			for i, record := range match.Records {
				got[[2]int{b, index[record.ID]}] = math.Floor(match.Confidences[i] + 0.5)
			}
		}
	}
	return got, engine
}

// The native Datacloud.FindDuplicates verdicts and match confidences for
// custom fuzzy matching rules are replayed through the shared duplicate-rule
// matcher at each row's API version. New API captures reuse the same case
// bounds from API 67.0. The bounds in cases.json are the measured agreement
// of the fitted scorers. See docs/DUPLICATE_FUZZY_MATCHING.md for unmeasured
// behavior. A keyboard row
// whose max_conf_mae rose with its newly recovered pairs keeps the
// origin/main bound over the pairs origin/main matched (legacy_max_conf_mae).
func TestFuzzyMatchingNativeRows(t *testing.T) {
	var cases fuzzyCases
	raw, err := os.ReadFile(filepath.Join(fuzzyFixture, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	raw, err = os.ReadFile(filepath.Join(fuzzyFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if lines[0] != "api\troute\tid\tvalue" {
		t.Fatal("invalid native row header")
	}
	explicitBoundsSeen := 0
	for _, line := range lines[1:] {
		cells := strings.SplitN(line, "\t", 4)
		if len(cells) != 4 {
			t.Fatalf("invalid native row: %q", line)
		}
		var row fuzzyNativeRow
		if err := json.Unmarshal([]byte(cells[3]), &row); err != nil {
			t.Fatalf("%s: %v", cells[2], err)
		}
		api, id := cells[0], cells[2]
		name := api + "/" + id
		version, err := strconv.Atoi(api)
		if err != nil || version < 50 || version > 68 || strconv.Itoa(version) != api {
			t.Fatalf("%s: invalid API version", name)
		}
		bound, ok := cases.Bounds[name]
		if ok {
			explicitBoundsSeen++
		} else if api != "62" && api != "67" {
			bound, ok = cases.Bounds["67/"+id]
		}
		if !ok {
			t.Errorf("%s: no bound in cases.json", name)
			continue
		}
		t.Run(name, func(t *testing.T) {
			got, engine := fuzzyGladeMatchesAtVersion(t, api, row)
			if got == nil {
				t.Fatalf("custom fuzzy rule is not enforced (%s)", engine)
			}
			native := map[[2]int]float64{}
			for _, m := range row.Matches {
				native[[2]int{int(m[0]), int(m[1])}] = m[2]
			}
			hit, extra, confidenceError := 0, 0, 0.0
			legacyHit, legacyError := 0, 0.0
			legacy := bound.LegacyMaxConfidenceError != nil
			if legacy && (row.Field != "LastName" || row.Method != "LastName") {
				t.Fatalf("legacy_max_conf_mae on a %s/%s row", row.Field, row.Method)
			}
			for pair, confidence := range got {
				if nativeConfidence, ok := native[pair]; ok {
					hit++
					confidenceError += math.Abs(confidence - nativeConfidence)
					if a, b := row.Values[pair[0]], row.Values[pair[1]]; legacy && a != nil && b != nil && lastNameLegacyMatch(*a, *b) {
						legacyHit++
						legacyError += math.Abs(confidence - nativeConfidence)
					}
				} else {
					extra++
				}
			}
			recall, mae := 1.0, 0.0
			if len(native) > 0 {
				recall = float64(hit) / float64(len(native))
			}
			if hit > 0 {
				mae = confidenceError / float64(hit)
			}
			t.Logf("recall=%.4f extra=%d conf_mae=%.3f native=%d glade=%d", recall, extra, mae, len(native), len(got))
			if recall+1e-9 < bound.MinRecall || extra > bound.MaxExtra || mae > bound.MaxConfidenceError+1e-9 {
				t.Errorf("recall=%.4f (min %.4f) extra=%d (max %d) conf_mae=%.3f (max %.3f); native=%d glade=%d", recall, bound.MinRecall, extra, bound.MaxExtra, mae, bound.MaxConfidenceError, len(native), len(got))
			}
			if legacy {
				if legacyHit == 0 || legacyHit >= hit {
					t.Fatalf("legacy pairs %d of %d: the row has no recovered pair", legacyHit, hit)
				}
				if legacyMAE := legacyError / float64(legacyHit); legacyMAE > *bound.LegacyMaxConfidenceError+1e-9 {
					t.Errorf("legacy conf_mae=%.4f over %d pairs (max %.3f)", legacyMAE, legacyHit, *bound.LegacyMaxConfidenceError)
				} else {
					t.Logf("legacy conf_mae=%.4f over %d of %d pairs", legacyMAE, legacyHit, hit)
				}
			}
			if engine != storage.StandardMatchEngine {
				t.Errorf("match engine %q; native reports %q for fuzzy custom rules", engine, storage.StandardMatchEngine)
			}
		})
	}
	if explicitBoundsSeen != len(cases.Bounds) {
		t.Errorf("native rows with explicit bounds %d; bounds %d", explicitBoundsSeen, len(cases.Bounds))
	}
}
