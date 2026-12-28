package dml

import (
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Untracked tables must always recount from the records themselves.
func summaryDifferentialEngine(t *testing.T, tracked, journal bool) (*Engine, []storage.ID) {
	t.Helper()
	org := summaryBatchOrg(true)
	fields := org.Objects["Account"].Definition.Fields
	base := fields["Total__c"]
	for _, op := range []string{"count", "min", "max", "sum"} {
		field := base
		field.APIName, field.SummaryOperation = op+"__c", op
		if op == "count" {
			field.SummarizedField = ""
		}
		field.SummaryFilterItems = []storage.SummaryFilterItem{{Field: "Line__c.State__c", Operation: "equals", Value: "on"}}
		fields[field.APIName] = field
	}
	fields["Top__c"] = storage.Field{APIName: "Top__c", Type: storage.FieldReference, ReferenceTo: []string{"Plain__c"}, RelationshipName: "Top__r"}
	fields["Echo__c"] = storage.Field{APIName: "Echo__c", Type: storage.FieldCalculated, DisplayType: "DOUBLE", Formula: "Top__r.All__c"}
	org.Objects["Plain__c"].Definition.Fields["All__c"] = storage.Field{APIName: "All__c", Type: storage.FieldSummary, SummaryOperation: "sum", SummaryForeignKey: "Account.Top__c", SummarizedField: "Account.sum__c"}
	if tracked {
		storage.TrackOrgRecords(&org)
	}
	e := NewEngine(&org)
	if journal {
		e.IsolationJournal = storage.NewIsolationJournal(&org)
	}
	tops := e.Insert([]storage.Record{{Object: "Plain__c"}, {Object: "Plain__c"}})
	checkSummarySaves(t, tops)
	var ids []storage.ID
	for i := range 7 {
		result := e.Insert([]storage.Record{{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue(fmt.Sprint(i)), "Top__c": storage.IDValue(tops[i%2].ID)}}})
		checkSummarySaves(t, result)
		ids = append(ids, result[0].ID)
	}
	e.TakeSummaryUpdates()
	return &e, ids
}

func compareSummarySaves(fast, full *Engine) error {
	for _, name := range []string{"Line__c", "Account", "Plain__c"} {
		got, want := fast.Org.Objects[name].Records, full.Org.Objects[name].Records
		if len(got) != len(want) {
			return fmt.Errorf("%s has %d rows, want %d", name, len(got), len(want))
		}
		for id, row := range want {
			if !reflect.DeepEqual(got[id], row) {
				return fmt.Errorf("%s row %s differs from recount", name, id)
			}
		}
	}
	return nil
}

// RunSummaryBatchDifferential lets the external test query both stores with SOQL.
func RunSummaryBatchDifferential(t *testing.T, read func(*testing.T, storage.OrgState) []storage.Record) {
	for _, journal := range []bool{false, true} {
		t.Run(fmt.Sprintf("journal=%t", journal), func(t *testing.T) {
			fast, parents := summaryDifferentialEngine(t, true, journal)
			full, _ := summaryDifferentialEngine(t, false, journal)
			var fastVisits, fullVisits int
			fast.summaryScan = func(_ string, n int) { fastVisits += n }
			full.summaryScan = func(_ string, n int) { fullVisits += n }
			rng := rand.New(rand.NewSource(71429))
			compare := func(step int, op string) {
				t.Helper()
				if err := compareSummarySaves(fast, full); err != nil {
					t.Fatalf("step %d %s: %v", step, op, err)
				}
				if !reflect.DeepEqual(read(t, *fast.Org), read(t, *full.Org)) {
					t.Fatalf("step %d %s: parent queries differ", step, op)
				}
				got, want := fast.TakeSummaryUpdates(), full.TakeSummaryUpdates()
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("step %d %s: queued updates differ (%d vs %d)", step, op, len(got), len(want))
				}
			}
			var a, b *SaveAttempt
			for step, op := range []string{"insert", "insert", "savepoint", "move", "delete", "undelete", "rollback", "partial", "update", "delete", "savepoint", "undelete", "insert", "rollback", "undelete", "move", "partial", "delete", "update", "insert", "move", "delete", "undelete", "upsert"} {
				switch op {
				case "savepoint":
					a, b = fast.beginRollbackPoint(true), full.beginRollbackPoint(true)
					compare(step, op)
					continue
				case "rollback":
					if err := fast.restoreRollbackPoint(a); err != nil {
						t.Fatal(err)
					}
					if err := full.restoreRollbackPoint(b); err != nil {
						t.Fatal(err)
					}
					compare(step, op)
					continue
				}
				var ids []storage.ID
				for id, row := range full.Org.Objects["Line__c"].Records {
					if row.System.IsDeleted == (op == "undelete") {
						ids = append(ids, id)
					}
				}
				slices.Sort(ids)
				rng.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
				n := 1 + rng.Intn(401)
				if step == 0 {
					n = 1
				}
				if step == 1 {
					n = 401
				}
				if op != "insert" {
					n = min(n, len(ids))
				}
				if n == 0 {
					t.Fatalf("step %d: no %s rows", step, op)
				}
				rows := make([]storage.Record, n)
				for i := range rows {
					row := storage.Record{Object: "Line__c", Fields: map[string]storage.Value{}}
					if op != "insert" {
						row.ID = ids[i]
					}
					if op == "partial" && i%5 == 0 || op == "upsert" && i%3 == 0 {
						row.ID = ""
					}
					if op == "insert" || op == "move" || op == "upsert" {
						parent := parents[rng.Intn(len(parents))]
						if i%4 == 0 {
							parent = storage.ID(storage.ID18(string(parent)))
						}
						row.Fields["Account__c"] = storage.IDValue(parent)
					}
					if op != "delete" && op != "undelete" {
						row.Fields["State__c"] = storage.StringValue([]string{"on", "off"}[rng.Intn(2)])
						switch rng.Intn(9) {
						case 0:
							row.ExplicitNulls = map[string]bool{"Amount__c": true}
						case 1: // Leave the old amount alone.
						default:
							row.Fields["Amount__c"] = storage.DecimalValue(fmt.Sprintf("%d.%02d", rng.Intn(200)-100, rng.Intn(100)))
						}
					}
					rows[i] = row
				}
				run := func(e *Engine) []Result {
					input := make([]storage.Record, n)
					for i := range rows {
						input[i] = rows[i].Clone()
					}
					switch op {
					case "insert":
						return e.Insert(input)
					case "upsert":
						return e.Upsert(input)
					case "delete":
						return e.Delete(input)
					case "undelete":
						return e.Undelete(input)
					default:
						return e.Update(input)
					}
				}
				got, want := run(fast), run(full)
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("step %d %s: save results differ", step, op)
				}
				for i, result := range got {
					if result.Success == (op == "partial" && i%5 == 0) {
						t.Fatalf("step %d %s row %d: success=%t %s", step, op, i, result.Success, result.Error)
					}
				}
				compare(step, op)
			}
			if fastVisits == 0 || fastVisits >= fullVisits {
				t.Fatalf("expected indexed and full recount paths, visited %d and %d rows", fastVisits, fullVisits)
			}
			t.Logf("indexed %d, full %d child visits", fastVisits, fullVisits)
			// A deliberately wrong stored total must fail the same comparison.
			parent := fast.Org.Objects["Account"]
			row := parent.Records[parents[0]].Clone()
			row.Fields["Total__c"] = storage.DecimalValue("999999999.99")
			parent.PutRecord(row.ID, row)
			if compareSummarySaves(fast, full) == nil {
				t.Fatal("missed a corrupted total")
			}
		})
	}
}
