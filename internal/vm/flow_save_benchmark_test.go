package vm

import (
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// Measure one save, including the trigger dispatch and a Get Records element.
func BenchmarkRecordFlowSave(b *testing.B) {
	for _, size := range []int{200, 2000} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			base := testDataOrg()
			a := base.Objects["Account"]
			a.Definition.FlowRules = []storage.FlowRule{{
				Name: "ReadBack", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
				Steps: []storage.FlowStep{{Kind: "recordLookup", RecordLookup: storage.FlowRecordLookup{
					Name: "Saved", ObjectName: "Account", GetFirstRecordOnly: true, StoreOutputAutomatically: true,
					Criteria: []storage.WorkflowCriteriaItem{{Field: "Id", Operation: "equals", SourceField: "$Record.Id"}},
				}}},
			}}
			base.Objects["Account"] = a
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				org := base.Clone()
				m := New(nil)
				m.SetOrg(&org)
				list := typedList("List<Account>")
				rows := make([]Value, size)
				for j := range rows {
					rows[j] = flowRecordDMLValue(storage.Record{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue(strconv.Itoa(j))}})
				}
				list.SetList(rows)
				b.StartTimer()
				saved, err := m.applyDML("insert", list, true, "", dml.Options{}, &Result{})
				b.StopTimer()
				if err != nil || len(saved) != size || hasDMLFailures(saved) || len(m.Org.Objects["Account"].Records) != size {
					b.Fatalf("saved %d of %d: %v", len(saved), size, err)
				}
				b.StartTimer()
			}
		})
	}
}
