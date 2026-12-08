package dml

import (
	"errors"
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestOrderItemInsertNumberAvoidsImportedCollisions(t *testing.T) {
	const orderID storage.ID = "801000000000010"
	const entryID storage.ID = "01u000000000010"
	const importedID storage.ID = "802000000000010"
	const secondImportedID storage.ID = "802000000000011"

	org := storage.NewOrgState()
	fixture := storage.NewFixture()
	fixture.Org.APIVersion = "67.0"
	fixture.Objects = []storage.FixtureObject{
		{Name: "Order", Records: []storage.FixtureRecord{{ID: orderID}}},
		{Name: "PricebookEntry", Records: []storage.FixtureRecord{{ID: entryID}}},
		{Name: "OrderItem", Records: []storage.FixtureRecord{
			{ID: importedID, Fields: map[string]storage.Value{"OrderItemNumber": storage.StringValue("0000100001")}},
			{ID: secondImportedID, Fields: map[string]storage.Value{"orderitemnumber": storage.StringValue("0000100003")}},
		}},
	}
	if err := storage.ApplyFixture(&org, fixture); err != nil {
		t.Fatal(err)
	}
	engine := NewEngine(&org)
	line := storage.Record{Object: "OrderItem", Fields: map[string]storage.Value{
		"OrderId":          storage.IDValue(orderID),
		"PricebookEntryId": storage.IDValue(entryID),
		"Quantity":         storage.DecimalValue("1"),
		"UnitPrice":        storage.DecimalValue("1"),
	}}

	single := engine.Insert([]storage.Record{line})
	bulk := engine.Insert([]storage.Record{line, line})
	for i, result := range append(single, bulk...) {
		if !result.Success {
			t.Fatalf("insert %d: %+v", i, result)
		}
		number, _ := org.Objects[line.Object].Records[result.ID].GetField("OrderItemNumber")
		if want := []string{"0000100002", "0000100004", "0000100005"}[i]; number.String != want {
			t.Errorf("insert %d number = %q, want %q", i, number.String, want)
		}
	}
	for id, want := range map[storage.ID]string{importedID: "0000100001", secondImportedID: "0000100003"} {
		number, _ := org.Objects[line.Object].Records[id].GetField("OrderItemNumber")
		if number.String != want {
			t.Errorf("imported number = %q, want %q", number.String, want)
		}
	}
	// An imported-number change must invalidate the existing index before
	// the next allocation, and upsert inserts must reserve each new number.
	items := org.Objects[line.Object]
	changed := items.Records[secondImportedID].Clone()
	changed.Fields["OrderItemNumber"] = storage.StringValue("0000100006")
	items.PutRecord(secondImportedID, changed)
	for i, result := range engine.Upsert([]storage.Record{line, line}) {
		if !result.Success || !result.Created {
			t.Fatalf("upsert %d: %+v", i, result)
		}
		number, _ := org.Objects[line.Object].Records[result.ID].GetField("OrderItemNumber")
		if want := []string{"0000100007", "0000100008"}[i]; number.String != want {
			t.Errorf("upsert %d number = %q, want %q", i, number.String, want)
		}
	}
}

func TestOrderItemNumberIndexChecksDeletedRecordsAndRollback(t *testing.T) {
	const id storage.ID = "802000000000010"
	org := storage.NewOrgState()
	item := storage.Record{ID: id, Object: "OrderItem", Fields: map[string]storage.Value{
		"orderitemnumber": storage.StringValue("0000100001"),
	}}
	item.System.IsDeleted = true
	state := storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "OrderItem"}}
	state.PutRecord(id, item)
	org.Objects[item.Object] = state
	engine := NewEngine(&org)
	check := func(want string) {
		t.Helper()
		if got := engine.nextOrderItemNumber(org.Objects[item.Object], 1); got != want {
			t.Fatalf("number %q, want %q", got, want)
		}
	}
	check("0000100002")
	rollback := errors.New("restore imported OrderItem")
	if err := engine.WithTransaction(func(_ *Engine) error {
		changed := item.Clone()
		changed.Fields["orderitemnumber"] = storage.StringValue("0000100002")
		updates := org.Objects[item.Object]
		updates.SetRecords(map[storage.ID]storage.Record{id: changed})
		org.Objects[item.Object] = updates
		check("0000100001")
		return rollback
	}); !errors.Is(err, rollback) {
		t.Fatalf("rollback result: %v", err)
	}
	check("0000100002")
}

func BenchmarkOrderItemBulkInsert(b *testing.B) {
	const orderID storage.ID = "801000000000010"
	const entryID storage.ID = "01u000000000010"
	fixture := storage.NewFixture()
	fixture.Org.APIVersion = "67.0"
	fixture.Objects = []storage.FixtureObject{
		{Name: "Order", Records: []storage.FixtureRecord{{ID: orderID}}},
		{Name: "PricebookEntry", Records: []storage.FixtureRecord{{ID: entryID}}},
		{Name: "OrderItem"},
	}
	for i := 0; i < 10000; i++ {
		fixture.Objects[2].Records = append(fixture.Objects[2].Records, storage.FixtureRecord{
			ID: storage.ID(fmt.Sprintf("802%012d", i+10000)),
			Fields: map[string]storage.Value{
				"OrderItemNumber":  storage.StringValue(fmt.Sprintf("%010d", i+200000)),
				"OrderId":          storage.IDValue(orderID),
				"PricebookEntryId": storage.IDValue(entryID),
			},
		})
	}

	batch := make([]storage.Record, 200)
	for i := range batch {
		batch[i] = storage.Record{Object: "OrderItem", Fields: map[string]storage.Value{
			"OrderId":          storage.IDValue(orderID),
			"PricebookEntryId": storage.IDValue(entryID),
			"Quantity":         storage.DecimalValue("1"),
			"UnitPrice":        storage.DecimalValue("1"),
		}}
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		org := storage.NewOrgState()
		if err := storage.ApplyFixture(&org, fixture); err != nil {
			b.Fatal(err)
		}
		engine := NewEngine(&org)
		b.StartTimer()
		results := engine.Insert(batch)
		b.StopTimer()
		for _, result := range results {
			if !result.Success {
				b.Fatalf("insert: %+v", result)
			}
		}
	}
}

func TestOrderItemNumberContiguousImportLookupBudget(t *testing.T) {
	const imported = 20000
	org := storage.NewOrgState()
	object := storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "OrderItem"}}
	object.SetRecords(make(map[storage.ID]storage.Record, imported))
	for i := range imported {
		id := storage.ID(fmt.Sprintf("802%012d", i))
		object.PutRecord(id, storage.Record{ID: id, Fields: map[string]storage.Value{
			"OrderItemNumber": storage.StringValue(fmt.Sprintf("%010d", 100001+i)),
		}})
	}
	engine := NewEngine(&org)
	const want = "0000120001"
	if got := engine.nextOrderItemNumber(object, 1); got != want {
		t.Fatalf("first available number = %s, want %s", got, want)
	}
	sequence := uint64(1)
	// Each formatted candidate allocates. Keep warm lookups below a small
	// candidate budget even when their starting sequences differ.
	if allocations := testing.AllocsPerRun(20, func() {
		sequence++
		if got := engine.nextOrderItemNumber(object, sequence); got != want {
			t.Fatalf("sequence %d: number = %s, want %s", sequence, got, want)
		}
	}); allocations > 4 {
		t.Fatalf("warm allocation budget exceeded: %.0f allocations per number, want <= 4", allocations)
	}
}
