package apextest

import (
	"encoding/csv"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/soql"
)

func TestNullsOrderRequiredLookupClassification(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata/conformance/nulls_order_required_lookup", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	type counts struct{ observed, classified int }
	want := map[string]counts{
		"50.0": {273, 11},
		"51.0": {273, 13},
		"52.0": {273, 13},
		"53.0": {273, 13},
		"54.0": {273, 11},
		"55.0": {272, 11},
		"56.0": {272, 11},
		"57.0": {272, 11},
		"58.0": {271, 11},
		"59.0": {271, 11},
		"60.0": {271, 11},
		"61.0": {271, 11},
		"62.0": {267, 11},
		"63.0": {271, 11},
		"64.0": {271, 12},
		"65.0": {271, 15},
		"66.0": {271, 15},
		"67.0": {267, 15},
		"68.0": {271, 15},
	}
	got := map[string]counts{}
	seen := map[[3]string]bool{}
	for _, row := range rows[1:] {
		key := [3]string{row[0], row[1], row[2]}
		if seen[key] {
			t.Fatalf("duplicate native observation for %s %s.%s", row[0], row[1], row[2])
		}
		seen[key] = true
		count := got[row[0]]
		count.observed++
		got[row[0]] = count
		var obs map[string]any
		if err := json.Unmarshal([]byte(row[3]), &obs); err != nil {
			t.Fatal(err)
		}
		if _, skip := obs["skip"]; skip {
			continue
		}
		count.classified++
		got[row[0]] = count
		order := nullsOrderOf(obs)
		ignored := nullsOrderEqual(order, nullsOrderIgnored)
		if !ignored && !nullsOrderEqual(order, nullsOrderHonoured) {
			t.Errorf("%s %s.%s unclassified order %v", row[0], row[1], row[2], order)
			continue
		}
		if got := soql.StandardLookupIgnoresNullsClause(row[1], row[2]); got != ignored {
			t.Errorf("%s %s.%s native ignores NULLS=%v; Glade=%v", row[0], row[1], row[2], ignored, got)
		}
	}
	if !maps.Equal(got, want) {
		t.Fatalf("native observation and classification counts by API = %v, want %v", got, want)
	}
}
