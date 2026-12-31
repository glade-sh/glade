package dml

import (
	"fmt"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

func summaryBatchOrg(enabled bool) storage.OrgState {
	org := summaryCostOrg()
	org.Now = func() time.Time { return time.Unix(1700000000, 0).UTC() }
	line := org.Objects["Line__c"]
	line.Definition.Fields["Amount__c"] = storage.Field{APIName: "Amount__c", Type: storage.FieldDecimal, DisplayType: "CURRENCY", Scale: 2, ScaleSpecified: true}
	line.Definition.Fields["State__c"] = storage.Field{APIName: "State__c", Type: storage.FieldString}
	parent := org.Objects["Account"]
	delete(parent.Definition.Fields, "Lines__c")
	if enabled {
		parent.Definition.Fields["Total__c"] = storage.Field{APIName: "Total__c", Type: storage.FieldSummary, SummaryOperation: "sum", SummaryForeignKey: "Line__c.Account__c", SummarizedField: "Line__c.Amount__c"}
	}
	return org
}

func summaryBatchRows(tb testing.TB, n int, enabled bool) (*Engine, storage.ID, []storage.Record) {
	tb.Helper()
	org := summaryBatchOrg(enabled)
	storage.TrackOrgRecords(&org)
	e := NewEngine(&org)
	parent := e.Insert([]storage.Record{{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("p")}}})[0]
	if !parent.Success {
		tb.Fatal(parent.Error)
	}
	rows := make([]storage.Record, n)
	for i := range rows {
		rows[i] = storage.Record{Object: "Line__c", Fields: map[string]storage.Value{
			"Account__c": storage.IDValue(parent.ID), "Amount__c": storage.DecimalValue("1.25"),
		}}
	}
	return &e, parent.ID, rows
}

func checkSummarySaves(tb testing.TB, results []Result) {
	tb.Helper()
	for i, result := range results {
		if !result.Success {
			tb.Fatalf("row %d: %s", i, result.Error)
		}
	}
}

func TestSummaryBatchWork(t *testing.T) {
	const n = 401
	e, id, rows := summaryBatchRows(t, n, true)
	visits := 0
	e.summaryScan = func(_ string, count int) { visits += count }
	for _, op := range []string{"insert", "update", "delete", "undelete"} {
		visits = 0
		version := e.Org.Objects["Account"].RecordsVersion()
		want := "902.25"
		switch op {
		case "insert":
			saved := e.Insert(rows)
			checkSummarySaves(t, saved)
			for i := range rows {
				rows[i].ID = saved[i].ID
				rows[i].Fields["Amount__c"] = storage.DecimalValue("2.25")
			}
			want = "501.25"
		case "update":
			checkSummarySaves(t, e.Update(rows))
		case "delete":
			checkSummarySaves(t, e.Delete(rows))
			want = "0"
		case "undelete":
			checkSummarySaves(t, e.Undelete(rows))
		}
		table := e.Org.Objects["Account"]
		if got := table.Records[id].Fields["Total__c"].Decimal; got != want {
			t.Fatalf("%s total %q, want %q", op, got, want)
		}
		if writes := table.RecordsVersion() - version; writes != 1 || visits > n {
			t.Errorf("%s: %d writes and %d visits, want one write and at most %d visits", op, writes, visits, n)
		}
		if updates := e.TakeSummaryUpdates(); len(updates) != 1 || len(updates[0].causes) != n {
			t.Fatalf("%s lost parent or child causes", op)
		}
	}
}

func TestSummaryBatchObserver(t *testing.T) {
	e, id, rows := summaryBatchRows(t, 4, true)
	var seen []string
	e.ChangeObserver = func(_ string, _, _ storage.Record) {
		seen = append(seen, e.Org.Objects["Account"].Records[id].Fields["Total__c"].Decimal)
	}
	checkSummarySaves(t, e.Insert(rows))
	if !slices.Equal(seen, []string{"1.25", "2.5", "3.75", "5"}) {
		t.Fatalf("observed %q", seen)
	}
}

func BenchmarkSummaryBatch(b *testing.B) {
	for _, n := range []int{1, 200, 1000, 10000} {
		for _, enabled := range []bool{false, true} {
			for _, op := range []string{"insert", "update", "delete"} {
				b.Run(fmt.Sprintf("%d/rollup=%t/%s", n, enabled, op), func(b *testing.B) {
					b.ReportAllocs()
					visits := 0
					for i := 0; i < b.N; i++ {
						b.StopTimer()
						e, id, rows := summaryBatchRows(b, n, enabled)
						save := e.Insert
						if op != "insert" {
							table := e.Org.Objects["Line__c"]
							for j := range rows {
								rows[j].ID = storage.ID(fmt.Sprintf("a00%012d", j+1))
								table.PutRecord(rows[j].ID, rows[j].Clone())
								rows[j].Fields["Amount__c"] = storage.DecimalValue("2.25")
							}
							if enabled {
								e.recalculateSummaryFieldsForChildren("Line__c", rows[0])
								e.TakeSummaryUpdates()
							}
							save = e.Update
							if op == "delete" {
								save = e.Delete
							}
						}
						e.summaryScan = func(_ string, count int) { visits += count }
						b.StartTimer()
						results := save(rows)
						b.StopTimer()
						checkSummarySaves(b, results)
						if enabled {
							factor := map[string]int{"insert": 125, "update": 225, "delete": 0}[op]
							want := storage.DecimalValue(fmt.Sprintf("%d.%02d", factor*n/100, factor*n%100))
							if !summaryValuesEqual(e.Org.Objects["Account"].Records[id].Fields["Total__c"], want) {
								b.Fatal("wrong total")
							}
						}
					}
					b.ReportMetric(float64(visits)/float64(b.N), "visits/op")
				})
			}
		}
	}
}

func TestSummaryRecountVisitsOnlyLiveSiblings(t *testing.T) {
	e, id, rows := summaryBatchRows(t, 100, true)
	other := e.Insert([]storage.Record{{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("other")}}})[0]
	if !other.Success {
		t.Fatal(other.Error)
	}
	rows[1].Fields["Account__c"] = storage.IDValue(storage.ID(storage.ID18(string(id))))
	for i := 2; i < len(rows); i++ {
		rows[i].Fields["Account__c"] = storage.IDValue(other.ID)
	}
	saved := e.Insert(rows)
	checkSummarySaves(t, saved)
	checkSummarySaves(t, e.Delete([]storage.Record{{Object: "Line__c", ID: saved[0].ID}}))
	visits := 0
	e.summaryScan = func(_ string, n int) { visits += n }
	relation := e.summaryRelationsForChild("Line__c")[0]
	values, ok := e.evaluateSummaryFieldBatch(relation, map[storage.ID]bool{id: true})
	if !ok || values[id].Decimal != "1.25" || visits != 1 {
		t.Fatalf("recount returned %v after %d visits", values[id], visits)
	}
}

func TestSummaryBatchExtrema(t *testing.T) {
	for _, op := range []string{"min", "max"} {
		t.Run(op, func(t *testing.T) {
			e, id, rows := summaryBatchRows(t, 200, true)
			fields := e.Org.Objects["Account"].Definition.Fields
			field := fields["Total__c"]
			field.SummaryOperation = op
			fields["Total__c"] = field
			e.SummaryByChild = nil
			saved := e.Insert(rows)
			checkSummarySaves(t, saved)
			for i := range rows {
				rows[i].ID = saved[i].ID
			}
			visits := 0
			e.summaryScan = func(_ string, n int) { visits += n }
			checkSummarySaves(t, e.Delete(rows[:199]))
			if visits > 200 {
				t.Errorf("losing tied %s rows visited %d children", op, visits)
			}
			if got := e.Org.Objects["Account"].Records[id].Fields["Total__c"]; got.Decimal != "1.25" {
				t.Fatalf("last %s: %v", op, got)
			}
			checkSummarySaves(t, e.Delete(rows[199:]))
			if got := e.Org.Objects["Account"].Records[id].Fields["Total__c"]; got.Kind != storage.ValueNull {
				t.Fatalf("empty %s: %v", op, got)
			}
		})
	}
}

func TestSummaryBatchNestedSave(t *testing.T) {
	e, id, rows := summaryBatchRows(t, 5, true)
	var seen []string
	e.ChangeObserver = func(_ string, _, _ storage.Record) {
		seen = append(seen, e.Org.Objects["Account"].Records[id].Fields["Total__c"].Decimal)
		if len(seen) == 2 {
			checkSummarySaves(t, e.Insert(rows[3:]))
		}
	}
	checkSummarySaves(t, e.Insert(rows[:3]))
	if !slices.Equal(seen, []string{"1.25", "2.5", "3.75", "5", "6.25"}) {
		t.Fatalf("nested totals %q", seen)
	}
}

func TestSummaryBatchExactCarry(t *testing.T) {
	e, id, rows := summaryBatchRows(t, 4, true)
	for i, n := range []string{"92233720368547758.08", "-92233720368547758.08", "0.000000000000000000000001", "-.03"} {
		rows[i].Fields["Amount__c"] = storage.DecimalValue(n)
	}
	saved := e.Insert(rows)
	checkSummarySaves(t, saved)
	if got := e.Org.Objects["Account"].Records[id].Fields["Total__c"].Decimal; got != "-0.029999999999999999999999" {
		t.Fatalf("sum = %q", got)
	}
	for i := range rows {
		rows[i].ID = saved[i].ID
	}
	checkSummarySaves(t, e.Delete([]storage.Record{rows[3], rows[1], rows[0]}))
	if got := e.Org.Objects["Account"].Records[id].Fields["Total__c"].Decimal; got != "0.000000000000000000000001" {
		t.Fatalf("remainder = %q", got)
	}
}

// The parts of a large save hand their totals on. A write of anybody else in
// between, or a part that is taken back, makes the next part count again.
func TestPartsOfASaveKeepTheTotals(t *testing.T) {
	e, id, rows := summaryBatchRows(t, 1000, true)
	kept, visits := new(KeptTotals), 0
	part := func(from, to int, save func(*Engine, []storage.Record) []Result) int {
		engine := NewEngine(e.Org)
		engine.KeptTotals, visits = kept, 0
		engine.summaryScan = func(_ string, n int) { visits += n }
		for i, result := range save(&engine, rows[from:to]) {
			if !result.Success {
				t.Fatal(result.Error)
			}
			rows[from+i].ID = result.ID
		}
		return visits
	}
	insert := func(engine *Engine, rows []storage.Record) []Result { return engine.Insert(rows) }
	update := func(engine *Engine, rows []storage.Record) []Result { return engine.Update(rows) }
	check := func(step string) {
		t.Helper()
		full := NewEngine(e.Org)
		master := e.Org.Objects["Account"].Records[id]
		want, ok := full.evaluateSummaryField(master, e.Org.Objects["Account"].Definition.Fields["Total__c"])
		if got := master.Fields["Total__c"]; !ok || got.Decimal != want.Decimal {
			t.Errorf("%s: total %q, want %q", step, got.Decimal, want.Decimal)
		}
	}
	part(0, 200, insert)
	for from := 200; from < 800; from += 200 {
		if n := part(from, from+200, insert); n > 200 {
			t.Errorf("part from %d looks at %d details", from, n)
		}
		check("insert")
	}
	for i := range rows {
		rows[i].Fields = maps.Clone(rows[i].Fields)
		rows[i].Fields["Amount__c"] = storage.DecimalValue("7.5")
	}
	part(0, 200, update)
	check("update")

	other := NewEngine(e.Org)
	foreign := rows[300]
	foreign.Fields = map[string]storage.Value{"Amount__c": storage.DecimalValue("1000")}
	checkSummarySaves(t, other.Update([]storage.Record{foreign}))
	part(200, 300, update)
	check("after a write of another save")

	guard := NewEngine(e.Org)
	point := guard.beginRollbackPoint(true)
	part(400, 600, update)
	if err := guard.restoreRollbackPoint(point); err != nil {
		t.Fatal(err)
	}
	part(600, 800, update)
	check("after a part was taken back")
	part(800, 1000, insert)
	check("last insert")
}
