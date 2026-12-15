package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/soql"
)

func TestNullsOrderRemainingLookupClassification(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata/conformance/nulls_order_remaining_lookup", "org.tsv"))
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
	if len(rows) == 0 {
		t.Fatal("missing native observations")
	}
	type counts struct{ rows, ordered int }
	want := map[string]counts{
		"50.0": {201, 8},
		"51.0": {201, 8},
		"52.0": {201, 7},
		"53.0": {201, 8},
		"54.0": {201, 8},
		"55.0": {201, 8},
		"56.0": {201, 8},
		"57.0": {201, 8},
		"58.0": {201, 8},
		"59.0": {201, 9},
		"60.0": {201, 9},
		"61.0": {201, 9},
		"62.0": {188, 8},
		"63.0": {201, 9},
		"64.0": {201, 10},
		"65.0": {201, 13},
		"66.0": {201, 15},
		"67.0": {188, 14},
		"68.0": {201, 15},
	}
	seen := make(map[string]counts)
	for _, row := range rows[1:] {
		api := row[0]
		count := seen[api]
		count.rows++
		seen[api] = count
		var obs map[string]any
		if err := json.Unmarshal([]byte(row[3]), &obs); err != nil {
			t.Fatal(err)
		}
		if _, skip := obs["skip"]; skip {
			continue
		}
		count.ordered++
		seen[api] = count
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
	for api, count := range seen {
		if _, ok := want[api]; !ok {
			t.Errorf("unexpected API %s with %d observations", api, count.rows)
		}
	}
	for api, expected := range want {
		if actual := seen[api]; actual != expected {
			t.Errorf("API %s observations=%d (%d classified), want %d (%d classified)",
				api, actual.rows, actual.ordered, expected.rows, expected.ordered)
		}
	}
}
