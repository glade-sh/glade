package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/soql"
)

func TestNullsOrderStaffLookupClassification(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata/conformance/nulls_order_staff_lookup", "org.tsv"))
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
	if len(rows) != 381 {
		t.Fatalf("native observations=%d, want 380", len(rows)-1)
	}
	checked := 0
	for _, row := range rows[1:] {
		var obs map[string]any
		if err := json.Unmarshal([]byte(row[3]), &obs); err != nil {
			t.Fatal(err)
		}
		if _, skip := obs["skip"]; skip {
			continue
		}
		checked++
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
	if checked != 173 {
		t.Fatalf("classified observations=%d, want 173", checked)
	}
}

// Replay the generic and configured Shift filters from the two org.tsv fixtures.
func TestShiftRecordsetFilterCriteriaInsert(t *testing.T) {
	for _, tc := range []struct{ api, fixture, assertion string }{
		{"51.0", "nulls_order_staff_lookup/project", "System.assertEquals('NLH', row.get('ASC'));"},
		{"52.0", "nulls_order_staff_lookup/project", "System.assert(String.valueOf(row.get('skip')).contains('row 1; first error: FIELD_INTEGRITY_EXCEPTION, The filter criteria isn\\'t available for Shifts'));"},
		{"62.0", "nulls_order_criteria_retry_lookup", "System.assertEquals('NLH', row.get('ASC'));"},
		{"67.0", "nulls_order_criteria_retry_lookup", "System.assertEquals('NLH', row.get('ASC'));"},
	} {
		t.Run(tc.api, func(t *testing.T) {
			runFieldServiceLookupTest(t, tc.api, "Map<String,Object> row = NullCore67.probeField('Shift','RecordsetFilterCriteriaId');"+tc.assertion,
				"testdata/conformance/"+tc.fixture+"/force-app/main/default/classes/NullCore67.cls")
		})
	}
}
