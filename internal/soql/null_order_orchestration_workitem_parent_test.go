package soql

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Each native row supplies five orderings for a null and two parent IDs.
// Build an owned local object so this checks query ordering, not just the
// classification table. Native setup skips are not treated as results; the capture verifies all three stored values.
func TestOrchestrationWorkItemParentLookupNullsNativeOrdering(t *testing.T) {
	f, err := os.Open("../apextest/testdata/conformance/nulls_order_orchestration_workitem_parent/org.tsv")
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
	tails := []string{"NULLS FIRST", "NULLS LAST", "ASC", "DESC", "DESC NULLS LAST"}
	checked, absent, rejected := 0, 0, 0
	for _, row := range rows[1:] {
		if row[1] != "FlowOrchestrationWorkItem" || row[2] != "ParentWorkItemId" {
			continue
		}
		row := row
		var obs map[string]any
		if err := json.Unmarshal([]byte(row[3]), &obs); err != nil {
			t.Fatal(err)
		}
		if obs["compileError"] != nil {
			rejected++
			if row[0] >= "54.0" {
				t.Fatalf("unexpected compile error at %s", row[0])
			}
			continue
		}
		filter, known := storage.StandardApexSystemModeLookupFilter(row[1], row[2], row[0])
		visible := filter.Available
		if !known || visible == (obs["absentFromDescribe"] == true) {
			t.Fatalf("API %s field visibility=%t (known=%t), native=%v", row[0], visible, known, obs)
		}
		if !visible {
			absent++
			continue
		}
		if _, skip := obs["skip"]; skip {
			t.Fatalf("native setup skipped: %v", obs["skip"])
		}
		if obs["savedShape"] != true {
			t.Fatalf("native saved shape was not verified: %v", obs)
		}
		checked++
		t.Run(strings.Join(row[:3], "/"), func(t *testing.T) {
			object, field := row[1], row[2]
			org := storage.NewOrgState()
			definition := storage.ObjectDefinition{APIName: object, Fields: map[string]storage.Field{"Id": {APIName: "Id", Type: storage.FieldID}, "Marker__c": {APIName: "Marker__c", Type: storage.FieldString}, field: {APIName: field, Type: storage.FieldReference, ReferenceTo: []string{"Account"}}}}
			state := storage.ObjectState{Definition: definition, Records: map[storage.ID]storage.Record{}}
			for i, label := range []string{"N", "L", "H"} {
				id := storage.ID(fmt.Sprintf("a00%012d", i+1))
				fields := map[string]storage.Value{"Marker__c": storage.StringValue(label)}
				if i > 0 {
					fields[field] = storage.IDValue(storage.ID(fmt.Sprintf("001%012d", i)))
				}
				state.Records[id] = storage.Record{ID: id, Object: object, Fields: fields}
			}
			org.Objects[object] = state
			for _, tail := range tails {
				result, err := ParseAndExecute(org, "SELECT Marker__c FROM "+object+" ORDER BY "+field+" "+tail)
				if err != nil {
					t.Fatal(err)
				}
				var got strings.Builder
				for _, record := range result.Records {
					got.WriteString(record.Fields["Marker__c"].String)
				}
				if got.String() != obs[tail] {
					t.Errorf("%s order=%s native=%v", tail, got.String(), obs[tail])
				}
			}
		})
	}
	if checked != 2 || absent != 13 || rejected != 4 {
		t.Fatalf("classified=%d, absent=%d, rejected=%d, want 2, 13, 4", checked, absent, rejected)
	}
}
