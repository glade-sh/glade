package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSummaryDeletePreservesLookupHistory(t *testing.T) {
	e, id, rows := summaryBatchRows(t, 2, true)
	parent := e.Org.Objects["Account"]
	parent.Definition.Fields["Pick__c"] = storage.Field{APIName: "Pick__c", Type: storage.FieldReference, ReferenceTo: []string{"Line__c"}}
	parent.Definition.Relations = append(parent.Definition.Relations, storage.Relationship{Field: "Pick__c", ParentObjects: []string{"Line__c"}, SetNullOnDelete: true})
	e.Org.Objects["Account"] = parent
	saved := e.Insert(rows)
	checkSummarySaves(t, saved)
	for i := range rows {
		rows[i].ID = saved[i].ID
	}
	checkSummarySaves(t, e.Update([]storage.Record{{Object: "Account", ID: id, Fields: map[string]storage.Value{"Pick__c": storage.IDValue(saved[0].ID)}}}))
	e.TakeSummaryUpdates()
	checkSummarySaves(t, e.Delete(rows))
	check := func(row storage.Record) {
		t.Helper()
		if _, present := row.Fields["Pick__c"]; present || !row.HasExplicitNull("Pick__c") || row.ClearedReferences["Pick__c"].ParentID != saved[0].ID || row.Fields["Total__c"].Decimal != "0" {
			t.Errorf("delete lost the clear, restoration history or total")
		}
	}
	check(e.Org.Objects["Account"].Records[id])
	updates := e.TakeSummaryUpdates()
	if len(updates) != 1 {
		t.Fatalf("parent updates = %d", len(updates))
	}
	check(updates[0].After)
	checkSummarySaves(t, e.Undelete(rows))
	if row := e.Org.Objects["Account"].Records[id]; row.Fields["Pick__c"].ID != saved[0].ID || row.Fields["Total__c"].Decimal != "2.5" {
		t.Error("undelete did not restore the lookup and total")
	}
}

func TestSummaryBatchAlternatingBlanks(t *testing.T) {
	e, id, rows := summaryBatchRows(t, 401, true)
	for i := 1; i < len(rows); i += 2 {
		delete(rows[i].Fields, "Account__c")
	}
	visits := 0
	e.summaryScan = func(_ string, n int) { visits += n }
	checkSummarySaves(t, e.Insert(rows))
	if got := e.Org.Objects["Account"].Records[id].Fields["Total__c"].Decimal; got != "251.25" || visits != 1 {
		t.Fatalf("sum %s, visited %d children, want 251.25 and one seed", got, visits)
	}
}

func summaryCountGraph(t *testing.T, self bool) (*Engine, []storage.ID) {
	t.Helper()
	org := summaryCostOrg()
	fields := org.Objects["Account"].Definition.Fields
	top := "Plain__c"
	if self {
		top = "Account"
	}
	fields["Top__c"] = storage.Field{APIName: "Top__c", Type: storage.FieldReference, ReferenceTo: []string{top}, RelationshipName: "Top__r"}
	upper := org.Objects[top].Definition.Fields
	upper["Children__c"] = storage.Field{APIName: "Children__c", Type: storage.FieldSummary, SummaryOperation: "sum", SummaryForeignKey: "Account.Top__c", SummarizedField: "Account.Lines__c"}
	amount := "Children__c"
	if !self {
		fields["Echo__c"] = storage.Field{APIName: "Echo__c", Type: storage.FieldCalculated, DisplayType: "DOUBLE", Formula: "Top__r.Children__c"}
		amount = "Echo__c"
	}
	upper["Indirect__c"] = storage.Field{APIName: "Indirect__c", Type: storage.FieldSummary, SummaryOperation: "sum", SummaryForeignKey: "Account.Top__c", SummarizedField: "Account." + amount}
	storage.TrackOrgRecords(&org)
	e := NewEngine(&org)
	var ids []storage.ID
	objects := []string{top, "Account"}
	if self {
		objects = append(objects, "Account")
	}
	for i, name := range objects {
		row := storage.Record{Object: name, Fields: map[string]storage.Value{"Name": storage.StringValue("node")}}
		if i > 0 {
			row.Fields["Top__c"] = storage.IDValue(ids[i-1])
		}
		result := e.Insert([]storage.Record{row})
		checkSummarySaves(t, result)
		ids = append(ids, result[0].ID)
	}
	e.TakeSummaryUpdates()
	return &e, ids
}

func summaryLine(id storage.ID) storage.Record {
	return storage.Record{Object: "Line__c", Fields: map[string]storage.Value{"Account__c": storage.IDValue(id)}}
}

func TestSummaryBatchUpperFormula(t *testing.T) {
	e, ids := summaryCountGraph(t, false)
	checkSummarySaves(t, e.Insert([]storage.Record{summaryLine(ids[1]), summaryLine(ids[1])}))
	row := e.Org.Objects["Plain__c"].Records[ids[0]]
	if row.Fields["Children__c"].Decimal != "2" || row.Fields["Indirect__c"].Decimal != "2" {
		t.Fatalf("upper sums %s and %s, want 2 and 2", row.Fields["Children__c"].Decimal, row.Fields["Indirect__c"].Decimal)
	}
}

func TestSummaryBatchUpperSelfLookup(t *testing.T) {
	e, ids := summaryCountGraph(t, true)
	checkSummarySaves(t, e.Insert([]storage.Record{summaryLine(ids[1]), summaryLine(ids[2]), summaryLine(ids[1])}))
	root := e.Org.Objects["Account"].Records[ids[0]]
	if root.Fields["Children__c"].Decimal != "2" || root.Fields["Indirect__c"].Decimal != "1" {
		t.Fatalf("upper sums %s and %s, want 2 and 1", root.Fields["Children__c"].Decimal, root.Fields["Indirect__c"].Decimal)
	}
}

func TestSummaryBatchCycleRecountsOnlySiblings(t *testing.T) {
	org := summaryCostOrg()
	org.Objects["Account"].Definition.Fields["Top__c"] = storage.Field{APIName: "Top__c", Type: storage.FieldReference, ReferenceTo: []string{"Plain__c"}}
	org.Objects["Plain__c"].Definition.Fields["All__c"] = storage.Field{APIName: "All__c", Type: storage.FieldSummary, SummaryOperation: "sum", SummaryForeignKey: "Account.Top__c", SummarizedField: "Account.Lines__c"}
	org.Objects["Account"].Definition.Fields["Back__c"] = storage.Field{APIName: "Back__c", Type: storage.FieldSummary, SummaryOperation: "count", SummaryForeignKey: "Plain__c.Account__c"}
	storage.TrackOrgRecords(&org)
	e := NewEngine(&org)
	parents := e.Insert([]storage.Record{
		{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("one")}},
		{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("two")}},
	})
	checkSummarySaves(t, parents)
	other := summaryLine(parents[1].ID)
	checkSummarySaves(t, e.Insert([]storage.Record{other, other, other, other}))
	visits := 0
	e.summaryScan = func(name string, n int) {
		if name == "Line__c" {
			visits += n
		}
	}
	row := summaryLine(parents[0].ID)
	checkSummarySaves(t, e.Insert([]storage.Record{row, row, row}))
	if got := e.Org.Objects["Account"].Records[parents[0].ID].Fields["Lines__c"].Integer; got != 3 || visits != 1+2+3 {
		t.Fatalf("count %d after %d visits, want 3 after three indexed recounts", got, visits)
	}
}

func TestSummaryBatchReadsLatestParent(t *testing.T) {
	e, id, rows := summaryBatchRows(t, 2, true)
	outer := e.beginSummaryBatch(rows)
	if e.summaryBatch == nil || e.summaryBatch.pending == nil {
		t.Fatal("expected deferred terminal writes")
	}
	line := e.Org.Objects["Line__c"]
	for i, row := range rows {
		row.ID = storage.ID([]string{"one", "two"}[i])
		line.PutRecord(row.ID, row)
		e.rollUp(row.Object, storage.Record{}, row, false)
		table := e.Org.Objects["Account"]
		parent := table.Records[id].Clone()
		fresh := NewEngine(e.Org)
		got, ok := fresh.evaluateSummaryField(parent, table.Definition.Fields["Total__c"])
		if !ok || got.Decimal != []string{"1.25", "2.5"}[i] {
			t.Fatalf("fresh engine read %q at row %d", got.Decimal, i)
		}
		parent.Fields["Name"] = storage.StringValue("updated")
		parent.System.SystemModstamp = []string{"first", "last"}[i]
		table.PutRecord(id, parent)
	}
	e.endSummaryBatch(outer)
	row := e.Org.Objects["Account"].Records[id]
	if row.Fields["Name"].String != "updated" || row.System.SystemModstamp != "last" || row.Fields["Total__c"].Decimal != "2.5" {
		t.Fatal("flush replaced a later parent write")
	}
}

func TestSummaryQuotePublication(t *testing.T) {
	for _, bulk := range []bool{false, true} {
		org := summaryCostOrg()
		org.Objects["Line__c"].Definition.Fields["Quote__c"] = storage.Field{APIName: "Quote__c", Type: storage.FieldReference, ReferenceTo: []string{"Quote"}}
		storage.ApplyProjectOrgShape(&org, []string{"Quotes"})
		parent := org.Objects["Quote"]
		parent.Definition.Fields["N__c"] = storage.Field{APIName: "N__c", Type: storage.FieldSummary, DisplayType: "INTEGER", SummaryOperation: "count", SummaryForeignKey: "Line__c.Quote__c"}
		const id storage.ID = "0Q0000000000001"
		parent.PutRecord(id, storage.Record{Object: "Quote", ID: id, Fields: map[string]storage.Value{
			"Subtotal": storage.DecimalValue("20"), "TotalPrice": storage.DecimalValue("15"),
			"Tax": storage.DecimalValue("5"), "ShippingHandling": storage.DecimalValue("2"), "GrandTotal": storage.DecimalValue("0"),
		}})
		org.Objects["Quote"] = parent
		storage.TrackOrgRecords(&org)
		e := NewEngine(&org)
		line := storage.Record{Object: "Line__c", Fields: map[string]storage.Value{"Quote__c": storage.IDValue(id)}}
		if bulk {
			checkSummarySaves(t, e.Insert([]storage.Record{line, line}))
		} else {
			checkSummarySaves(t, e.Insert([]storage.Record{line}))
			checkSummarySaves(t, e.Insert([]storage.Record{line}))
		}
		updates := e.TakeSummaryUpdates()
		if len(updates) != 1 || updates[0].Before.Fields["GrandTotal"].Decimal != "0" {
			t.Fatalf("bulk=%t: missing original trigger image", bulk)
		}
		for _, row := range []storage.Record{org.Objects["Quote"].Records[id], updates[0].After} {
			f := row.Fields
			if f["N__c"].Integer != 2 || f["GrandTotal"].Decimal != "22.00" || f["Subtotal"].Decimal != "20.00" || f["TotalPrice"].Decimal != "15.00" || f["Discount"].Decimal != "25.00000000" || f["LineItemCount"].Kind != storage.ValueInteger {
				t.Errorf("bulk=%t: count %d, grand total %q, discount %q", bulk, f["N__c"].Integer, f["GrandTotal"].Decimal, f["Discount"].Decimal)
			}
		}
		if bulk && parent.RecordsVersion() != 2 {
			t.Errorf("bulk wrote the quote %d times", parent.RecordsVersion()-1)
		}
	}
}

func TestSummaryBatchUpperMultipleFields(t *testing.T) {
	org := summaryBatchOrg(true)
	fields := org.Objects["Account"].Definition.Fields
	fields["Lines__c"] = storage.Field{APIName: "Lines__c", Type: storage.FieldSummary, SummaryOperation: "count", SummaryForeignKey: "Line__c.Account__c"}
	fields["Top__c"] = storage.Field{APIName: "Top__c", Type: storage.FieldReference, ReferenceTo: []string{"Plain__c"}}
	org.Objects["Plain__c"].Definition.Fields["All__c"] = storage.Field{APIName: "All__c", Type: storage.FieldSummary, SummaryOperation: "sum", SummaryForeignKey: "Account.Top__c", SummarizedField: "Account.Lines__c"}
	storage.TrackOrgRecords(&org)
	e := NewEngine(&org)
	top := e.Insert([]storage.Record{{Object: "Plain__c"}})
	checkSummarySaves(t, top)
	const n = 200
	parents := make([]storage.Record, n)
	for i := range parents {
		parents[i] = storage.Record{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("p"), "Top__c": storage.IDValue(top[0].ID)}}
	}
	saved := e.Insert(parents)
	checkSummarySaves(t, saved)
	rows := make([]storage.Record, n)
	for i := range rows {
		rows[i] = summaryLine(saved[i].ID)
		rows[i].Fields["Amount__c"] = storage.DecimalValue("1")
	}
	visits := 0
	e.summaryScan = func(name string, count int) {
		if name == "Account" {
			visits += count
		}
	}
	checkSummarySaves(t, e.Insert(rows))
	if got := org.Objects["Plain__c"].Records[top[0].ID].Fields["All__c"].Decimal; got != "200" || visits != n {
		t.Fatalf("upper total %s, visited %d parents, want 200 and one seed of 200", got, visits)
	}
}
