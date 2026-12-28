package vm

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// Time one statement. Prepare the earlier writes outside the timed region.
func BenchmarkSummarySave(b *testing.B) {
	for _, size := range []int{1, 200, 1000, 10000} {
		for _, sum := range []bool{false, true} {
			for k, op := range []string{"insert", "update", "delete"} {
				b.Run(fmt.Sprintf("%d/sum%t/%s", size, sum, op), func(b *testing.B) {
					b.ReportAllocs()
					for trial := 0; trial < b.N; trial++ {
						b.StopTimer()
						benchmarkSummaryStatement(b, size, sum, k)
					}
				})
			}
		}
	}
}

func benchmarkSummaryStatement(b *testing.B, n int, total bool, target int) {
	org := testDataOrg()
	account := org.Objects["Account"]
	if total {
		account.Definition.Fields["Total__c"] = storage.Field{APIName: "Total__c", Type: storage.FieldSummary, DisplayType: "DECIMAL", SummarizedField: "Line__c.Amount__c", SummaryForeignKey: "Line__c.Account__c", SummaryOperation: "sum"}
	}
	org.Objects["Account"] = account
	org.Objects["Line__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Line__c", KeyPrefix: "a01", Fields: map[string]storage.Field{
		"Amount__c":  {APIName: "Amount__c", Type: storage.FieldDecimal},
		"Account__c": {APIName: "Account__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "Account__r", MasterDetail: true},
	}}, Records: make(map[storage.ID]storage.Record)}
	p := dml.NewEngine(&org)
	saved := p.Insert([]storage.Record{{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Parent")}}})
	if len(saved) != 1 || !saved[0].Success {
		b.Fatal("parent insert")
	}
	id := saved[0].ID
	var inserted []dml.Result
	for k, op := range []string{"insert", "update", "delete"} {
		machine := New(nil)
		machine.SetOrg(&org)
		rows := make([]Value, n)
		for i := range rows {
			row := Object("Line__c")
			if k == 0 {
				row.Fields["Account__c"] = String(string(id))
			} else {
				row.Fields["Id"] = String(string(inserted[n-1-i].ID))
			}
			if k < 2 {
				row.Fields["Amount__c"] = Int(int64(k + 1))
			}
			rows[i] = row
		}
		input := List(rows...)
		if k == target {
			b.StartTimer()
		}
		out, err := machine.applyDML(op, input, true, "", dml.Options{}, &Result{})
		if k == target {
			b.StopTimer()
		}
		if err != nil || len(out) != n || hasDMLFailures(out) {
			b.Fatalf("%s failed err=%v rows=%d", op, err, len(out))
		}
		if k == 0 {
			inserted = out
		}
		for i, r := range out {
			if r.ID == "" || k != 0 && r.ID != inserted[n-1-i].ID {
				b.Fatal("wrong result position")
			}
			record, ok := org.Objects["Line__c"].Records[r.ID]
			if !ok || record.System.IsDeleted != (k == 2) {
				b.Fatal("wrong storage")
			}
		}
		if total {
			amount := org.Objects["Account"].Records[id].Fields["Total__c"].Decimal
			if amount != strconv.Itoa([]int{n, 2 * n, 0}[k]) {
				b.Fatalf("%s total %q", op, amount)
			}
		}
		if k == target {
			return
		}
	}
}
