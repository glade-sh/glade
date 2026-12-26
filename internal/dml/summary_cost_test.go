package dml

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func allocatedBytes(f func()) uint64 {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	f()
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

// The rows that ask for the update of one parent cost the same each, however many
// there are.
func TestSummaryUpdateRowsAreLinear(t *testing.T) {
	record := func(count int) uint64 {
		org := testOrg()
		engine := Engine{Org: &org}
		parent := storage.Record{Object: "Account", ID: "001000000000001"}
		return allocatedBytes(func() {
			for i := range count {
				row := storage.Record{ID: storage.ID(fmt.Sprintf("a00%012d", i))}
				engine.recordSummaryUpdate("Account", parent, parent, "Line__c", &summaryRowChange{after: &row}, "")
				engine.recordSummaryUpdate("Account", parent, parent, "Line__c", &summaryRowChange{after: &row}, "")
			}
			if updates := engine.PeekSummaryUpdates(); len(updates) != 1 || len(updates[0].causes) != count {
				t.Errorf("%d rows are not noted for one parent", count)
			}
		})
	}
	record(10)
	if few, many := record(1000), record(10000); many > 15*few {
		t.Errorf("1,000 rows take %d bytes, 10,000 take %d", few, many)
	}
}

func summaryCostOrg() storage.OrgState {
	org := testOrg()
	account := org.Objects["Account"]
	account.Definition.Fields["Lines__c"] = storage.Field{APIName: "Lines__c", Type: storage.FieldSummary, SummaryOperation: "count", SummaryForeignKey: "Line__c.Account__c"}
	org.Objects["Account"] = account
	for _, name := range []string{"Line__c", "Plain__c"} {
		org.Objects[name] = storage.ObjectState{
			Definition: storage.ObjectDefinition{
				APIName: name, KeyPrefix: map[string]string{"Line__c": "a00", "Plain__c": "a01"}[name],
				Fields: map[string]storage.Field{
					"Name":       {APIName: "Name", Type: storage.FieldString},
					"Account__c": {APIName: "Account__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}},
				},
			},
			Records: map[storage.ID]storage.Record{},
		}
	}
	return org
}

func TestSummarySaveMemoryIsLinear(t *testing.T) {
	save := func(count int) uint64 {
		org := summaryCostOrg()
		engine := NewEngine(&org)
		saved := engine.Insert([]storage.Record{{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("p")}}})[0]
		if !saved.Success {
			t.Fatal(saved.Error)
		}
		rows := make([]storage.Record, count)
		for i := range rows {
			rows[i] = storage.Record{Object: "Line__c", Fields: map[string]storage.Value{"Account__c": storage.IDValue(saved.ID)}}
		}
		return allocatedBytes(func() {
			for _, result := range engine.Insert(rows) {
				if !result.Success {
					t.Fatal(result.Error)
				}
			}
		})
	}
	save(10)
	if few, many := save(500), save(2000); many > 6*few {
		t.Errorf("500 rows take %d bytes, 2,000 take %d", few, many)
	}
}

// A row of an object that no roll-up counts costs the search for one, no more.
func TestRollUpWithoutSummaryDoesNotAllocate(t *testing.T) {
	org := summaryCostOrg()
	engine := Engine{Org: &org}
	row := storage.Record{Object: "Plain__c", ID: "a01000000000001", Fields: map[string]storage.Value{"Name": storage.StringValue("x")}}
	engine.rollUp("Plain__c", row, row, false)
	search := testing.AllocsPerRun(100, func() {
		name, _ := storage.ResolveObjectName(org, "Plain__c")
		engine.summaryRelationsForChild(name)
	})
	if allocations := testing.AllocsPerRun(100, func() { engine.rollUp("Plain__c", row, row, false) }); allocations > search {
		t.Errorf("%v allocations, %v for the search", allocations, search)
	}
}

// A roll-up over an empty roll-up finds out once what an empty one counts as.
func TestEmptyLowerSummaryIsResolvedOnce(t *testing.T) {
	cost := func(count int) float64 {
		org := summaryCostOrg()
		account := org.Objects["Account"]
		account.Definition.Fields["Least__c"] = storage.Field{APIName: "Least__c", Type: storage.FieldSummary, SummaryOperation: "min", SummarizedField: "Line__c.Parts__c", SummaryForeignKey: "Line__c.Account__c"}
		account.Records = map[storage.ID]storage.Record{"001000000000001": {ID: "001000000000001", Object: "Account"}}
		org.Objects["Account"] = account
		line := org.Objects["Line__c"]
		line.Definition.Fields["Parts__c"] = storage.Field{APIName: "Parts__c", Type: storage.FieldSummary, SummaryOperation: "sum", SummarizedField: "Plain__c.Amount__c", SummaryForeignKey: "Plain__c.Line__c"}
		for i := range count {
			id := storage.ID(fmt.Sprintf("a00%012d", i))
			line.Records[id] = storage.Record{ID: id, Object: "Line__c", Fields: map[string]storage.Value{"Account__c": storage.IDValue("001000000000001")}}
		}
		org.Objects["Line__c"] = line
		engine := NewEngine(&org)
		var least summaryRelation
		for _, relation := range engine.summaryRelationsForChild("Line__c") {
			if relation.parentField == "Least__c" {
				least = relation
			}
		}
		parents := map[storage.ID]bool{"001000000000001": true}
		if values, ok := engine.evaluateSummaryFieldBatch(least, parents); !ok || !summaryValuesEqual(values["001000000000001"], storage.IntegerValue(0)) {
			t.Fatalf("least %v %v", values, ok)
		}
		return testing.AllocsPerRun(20, func() { engine.evaluateSummaryFieldBatch(least, parents) })
	}
	if few, many := cost(10), cost(500); many > few+20 {
		t.Errorf("%v allocations for 10 rows, %v for 500", few, many)
	}
}

// A filter over an empty roll-up reads it like that, too.
func TestEmptyLowerSummaryInAFilterIsResolvedOnce(t *testing.T) {
	cost := func(count int) float64 {
		org := summaryCostOrg()
		line := org.Objects["Line__c"]
		line.Definition.Fields["Parts__c"] = storage.Field{APIName: "Parts__c", Type: storage.FieldSummary, SummaryOperation: "sum", SummarizedField: "Plain__c.Amount__c", SummaryForeignKey: "Plain__c.Line__c"}
		for i := range count {
			id := storage.ID(fmt.Sprintf("a00%012d", i))
			line.Records[id] = storage.Record{ID: id, Object: "Line__c", Fields: map[string]storage.Value{"Account__c": storage.IDValue("001000000000001")}}
		}
		org.Objects["Line__c"] = line
		account := org.Objects["Account"]
		field := account.Definition.Fields["Lines__c"]
		field.SummaryFilterItems = []storage.SummaryFilterItem{{Field: "Line__c.Parts__c", Operation: "equals", Value: "0"}}
		account.Definition.Fields["Lines__c"] = field
		account.Records = map[storage.ID]storage.Record{"001000000000001": {ID: "001000000000001", Object: "Account"}}
		org.Objects["Account"] = account
		engine := NewEngine(&org)
		relation := engine.summaryRelationsForChild("Line__c")[0]
		parents := map[storage.ID]bool{"001000000000001": true}
		if values, ok := engine.evaluateSummaryFieldBatch(relation, parents); !ok || !summaryValuesEqual(values["001000000000001"], storage.IntegerValue(int64(count))) {
			t.Fatalf("%v rows counted %v, %d are there", values, ok, count)
		}
		return testing.AllocsPerRun(20, func() { engine.evaluateSummaryFieldBatch(relation, parents) })
	}
	// Reading a zero as text costs some allocations for each row.
	if few, many := cost(10), cost(500); many-few > 490*4 {
		t.Errorf("%v allocations for 10 rows, %v for 500", few, many)
	}
}

// A row that the engine takes back by itself leaves no parent in the queue, and a
// row that stays keeps its own.
func TestRolledBackRowLeavesNoParentUpdate(t *testing.T) {
	org := summaryCostOrg()
	account := org.Objects["Account"]
	account.Definition.Fields["Total__c"] = storage.Field{APIName: "Total__c", Type: storage.FieldSummary, SummaryOperation: "sum", SummarizedField: "Line__c.Amount__c", SummaryForeignKey: "Line__c.Account__c"}
	delete(account.Definition.Fields, "Lines__c")
	account.Records = map[storage.ID]storage.Record{}
	for _, id := range []storage.ID{"001000000000001", "001000000000002"} {
		account.Records[id] = storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{"Total__c": storage.IntegerValue(0)}}
	}
	org.Objects["Account"] = account
	line := org.Objects["Line__c"]
	line.Definition.Fields["Amount__c"] = storage.Field{APIName: "Amount__c", Type: storage.FieldDecimal}
	org.Objects["Line__c"] = line
	for _, amount := range []int64{0, 5} {
		engine := NewEngine(&org)
		insert := func(parent storage.ID) {
			if result := engine.Insert([]storage.Record{{Object: "Line__c", Fields: map[string]storage.Value{"Account__c": storage.IDValue(parent), "Amount__c": storage.IntegerValue(amount)}}})[0]; !result.Success {
				t.Fatal(result.Error)
			}
		}
		insert("001000000000001")
		point := engine.beginRollbackPoint(true)
		insert("001000000000002")
		if err := engine.restoreRollbackPoint(point); err != nil {
			t.Fatal(err)
		}
		if updates := engine.TakeSummaryUpdates(); len(updates) != 1 || updates[0].After.ID != "001000000000001" {
			t.Errorf("amount %d: %d updates", amount, len(updates))
		}
	}
}

func TestSummaryRowsTakenBackScanEachLevelOnce(t *testing.T) {
	org := summaryCostOrg()
	account := org.Objects["Account"]
	delete(account.Definition.Fields, "Lines__c")
	account.Definition.Fields["Total__c"] = storage.Field{APIName: "Total__c", Type: storage.FieldSummary, SummaryOperation: "sum", SummarizedField: "Line__c.Parts__c", SummaryForeignKey: "Line__c.Account__c"}
	line := org.Objects["Line__c"]
	line.Definition.Fields["Parts__c"] = storage.Field{APIName: "Parts__c", Type: storage.FieldSummary, SummaryOperation: "count", SummaryForeignKey: "Plain__c.Line__c"}
	org.Objects["Plain__c"].Definition.Fields["Line__c"] = storage.Field{APIName: "Line__c", Type: storage.FieldReference, ReferenceTo: []string{"Line__c"}}
	const count = 80
	var removed []storage.Record
	for i := range count {
		id := storage.ID(fmt.Sprintf("a00%012d", i))
		top := storage.ID(fmt.Sprintf("001%012d", i/2))
		account.Records[top] = storage.Record{Object: "Account", ID: top, Fields: map[string]storage.Value{"Total__c": storage.IntegerValue(2)}}
		line.Records[id] = storage.Record{Object: "Line__c", ID: id, Fields: map[string]storage.Value{"Account__c": storage.IDValue(top), "Parts__c": storage.IntegerValue(1)}}
		removed = append(removed, storage.Record{Object: "Plain__c", ID: storage.ID(fmt.Sprintf("a01%012d", i)), Fields: map[string]storage.Value{"Line__c": storage.IDValue(id)}})
	}
	engine := NewEngine(&org)
	visits := 0
	engine.summaryScan = func(object string, rows int) {
		if object == "Line__c" {
			visits += rows
		}
	}
	engine.RowsTakenBack("Plain__c", removed)
	for _, row := range org.Objects["Account"].Records {
		if !summaryValuesEqual(row.Fields["Total__c"], storage.IntegerValue(0)) {
			t.Fatal("grandparent still counts removed rows")
		}
	}
	if visits != count {
		t.Errorf("visited %d intermediate rows for %d parents", visits, count)
	}
}
