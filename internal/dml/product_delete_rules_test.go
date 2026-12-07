package dml

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

func TestProductDeleteDiagnosticsWithImportedFieldCasing(t *testing.T) {
	const productID storage.ID = "01t000000000001"
	const entryID storage.ID = "01u000000000001"
	const orderID storage.ID = "801000000000001"
	const firstOpportunityID storage.ID = "006000000000001"
	const secondOpportunityID storage.ID = "006000000000002"

	for _, casing := range []struct {
		name string
		key  func(string) string
	}{
		{"canonical", func(key string) string { return key }},
		{"lowercase", strings.ToLower},
	} {
		t.Run(casing.name, func(t *testing.T) {
			key := casing.key
			org := storage.NewOrgState()
			fixture := storage.NewFixture()
			fixture.Org.APIVersion = "67.0"
			fixture.Objects = []storage.FixtureObject{
				{Name: "Product2", Records: []storage.FixtureRecord{
					{ID: productID, Fields: map[string]storage.Value{key("Name"): storage.StringValue("Imported product")}},
				}},
				{Name: "PricebookEntry", Records: []storage.FixtureRecord{
					{ID: entryID, Fields: map[string]storage.Value{key("Product2Id"): storage.IDValue(productID)}},
				}},
				{Name: "Opportunity", Records: []storage.FixtureRecord{
					{ID: firstOpportunityID, Fields: map[string]storage.Value{key("Name"): storage.StringValue("First opportunity")}},
					{ID: secondOpportunityID, Fields: map[string]storage.Value{key("Name"): storage.StringValue("Second opportunity")}},
				}},
				{Name: "Order", Records: []storage.FixtureRecord{
					{ID: orderID, Fields: map[string]storage.Value{key("OrderNumber"): storage.StringValue("00000001")}},
				}},
				{Name: "OpportunityLineItem", Records: []storage.FixtureRecord{
					{ID: "00k000000000001", Fields: map[string]storage.Value{
						key("PricebookEntryId"): storage.IDValue(entryID), key("OpportunityId"): storage.IDValue(secondOpportunityID),
					}},
					{ID: "00k000000000002", Fields: map[string]storage.Value{
						key("PricebookEntryId"): storage.IDValue(entryID), key("OpportunityId"): storage.IDValue(firstOpportunityID),
					}},
				}},
				{Name: "OrderItem", Records: []storage.FixtureRecord{
					{ID: "802000000000001", Fields: map[string]storage.Value{
						key("PricebookEntryId"): storage.IDValue(entryID), key("OrderId"): storage.IDValue(orderID),
						key("OrderItemNumber"): storage.StringValue("0000100001"),
					}},
				}},
			}
			if err := storage.ApplyFixture(&org, fixture); err != nil {
				t.Fatal(err)
			}
			engine := NewEngine(&org)
			for _, test := range []struct {
				object string
				id     storage.ID
				want   string
			}{
				{"Product2", productID, "Your attempt to delete Imported product could not be completed because it is associated with the following opportunity products.: Second opportunity, First opportunity\n" +
					"Your attempt to delete Imported product could not be completed because it is associated with the following order products.: 0000100001\n"},
				{"PricebookEntry", entryID, "Products will not be deleted from opportunities. The archived record is still visible from these opportunity products: First opportunity, Second opportunity\n" +
					"Products will not be deleted from orders. The archived record is still visible from these orders.: 00000001\n"},
			} {
				result := engine.Delete([]storage.Record{{Object: test.object, ID: test.id}})[0]
				if result.Success || len(result.Errors) != 1 || result.Errors[0].StatusCode != "DELETE_FAILED" {
					t.Fatalf("%s delete: %+v", test.object, result)
				}
				if got := result.Errors[0].Message; got != test.want {
					t.Errorf("%s message:\n got %q\nwant %q", test.object, got, test.want)
				}
			}
		})
	}
}

func TestProductDeleteIndexesLegacyLineReferences(t *testing.T) {
	for _, test := range []struct {
		name, entryField, productField string
		normalizedEntryID              bool
		directProductLookup            bool
	}{
		{name: "canonical", entryField: "PricebookEntryId", productField: "Product2Id", normalizedEntryID: true},
		{name: "imported", entryField: "pricebookentryid", productField: "product2id"},
		{name: "imported normalized ID", entryField: "PriceBookEntryID", productField: "PRODUCT2ID", normalizedEntryID: true},
		{name: "imported direct product", entryField: "PricebookEntryId", productField: "product2id", directProductLookup: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			testProductDeleteIndexesLegacyLineReferences(t, test.entryField, test.productField, test.normalizedEntryID, test.directProductLookup)
		})
	}
}

func TestProductLineReferenceIndexRefreshesAfterRecordWrites(t *testing.T) {
	const productA storage.ID = "01t000000000001"
	const productB storage.ID = "01t000000000002"
	const entryID storage.ID = "01u000000000001"
	const lineID storage.ID = "802000000000001"
	org := storage.NewOrgState()
	write := func(object string, record storage.Record) {
		state := org.Objects[object]
		state.PutRecord(record.ID, record)
		org.Objects[object] = state
	}
	entry := storage.Record{ID: entryID, Fields: map[string]storage.Value{"Product2Id": storage.IDValue(productA)}}
	line := storage.Record{ID: lineID, Fields: map[string]storage.Value{"PricebookEntryId": storage.IDValue(entryID)}}
	write("PricebookEntry", entry)
	write("OrderItem", line)
	engine := NewEngine(&org)
	ctx := &deleteContext{}
	relation := deleteRelation{childObject: "OrderItem", field: "Product2Id"}
	assertOnly := func(want storage.ID) {
		t.Helper()
		got := engine.productLineReferenceIndex(ctx, relation).byParent
		if want == "" {
			if len(got) != 0 {
				t.Fatalf("expected no live references, got %v", got)
			}
		} else if len(got) != 1 || len(got[want]) != 1 || got[want][0].childID != lineID {
			t.Fatalf("indexed targets %v, want %s", got, want)
		}
	}
	assertOnly(productA)
	entry = entry.Clone()
	entry.Fields["Product2Id"] = storage.IDValue(productB)
	write("PricebookEntry", entry)
	assertOnly(productB)
	line = line.Clone()
	line.Fields["Product2Id"] = storage.IDValue(productA)
	write("OrderItem", line)
	assertOnly(productA)
	line.System.IsDeleted = true
	write("OrderItem", line)
	assertOnly("")
	line = line.Clone()
	line.System.IsDeleted = false
	delete(line.Fields, "Product2Id")
	state := org.Objects["OrderItem"]
	state.SetRecords(map[storage.ID]storage.Record{lineID: line})
	org.Objects["OrderItem"] = state
	assertOnly(productB)
}

func testProductDeleteIndexesLegacyLineReferences(t *testing.T, entryField, productField string, normalizedEntryID, directProductLookup bool) {
	t.Helper()
	org := storage.NewOrgState()
	product := storage.Record{Object: "Product2", ID: "01t00000000Abcd"}
	unrelated := storage.Record{Object: "Product2", ID: "01t00000000abcd"}
	entry := storage.Record{Object: "PricebookEntry", ID: "01u00000000Abcd", Fields: map[string]storage.Value{
		productField: storage.StringValue(storage.ID18(string(product.ID))),
	}}
	entryID := string(entry.ID)
	if normalizedEntryID {
		entryID = storage.ID18(entryID)
	}
	line := storage.Record{Object: "OrderItem", ID: "802000000000001", Fields: map[string]storage.Value{
		entryField:        storage.StringValue(entryID),
		"OrderItemNumber": storage.StringValue("0000000001"),
	}}
	if directProductLookup {
		line.Fields[productField] = entry.Fields[productField]
		delete(entry.Fields, productField)
	}
	putRecord := func(record storage.Record) {
		object := org.Objects[record.Object]
		object.Definition.APIName = record.Object
		object.PutRecord(record.ID, record)
		org.Objects[record.Object] = object
	}
	for _, record := range []storage.Record{product, unrelated, entry, line} {
		putRecord(record)
	}
	engine := NewEngine(&org)
	results := engine.Delete([]storage.Record{unrelated, product, entry, line, product, entry})
	for i, result := range results {
		switch i {
		case 1, 2:
			if result.Success || len(result.Errors) != 1 || result.Errors[0].StatusCode != "DELETE_FAILED" {
				t.Errorf("referenced record %d: %+v", i, result)
			}
		default:
			if !result.Success {
				t.Errorf("unreferenced record %d: %+v", i, result)
			}
		}
	}
}

// Native Order.Pricebook2Id prevents a book with order products from reaching
// its entry cascade. A schema without that restriction can reach the cascade
// even when a line still references the entry.
func TestPricebookEntryDirectDeleteAndPricebookCascade(t *testing.T) {
	org := storage.NewOrgState()
	book := storage.Record{Object: "Pricebook2", ID: "01s000000000001"}
	entry := storage.Record{Object: "PricebookEntry", ID: "01u000000000001", Fields: map[string]storage.Value{
		"Pricebook2Id": storage.IDValue(book.ID),
	}}
	line := storage.Record{Object: "OrderItem", ID: "802000000000001", Fields: map[string]storage.Value{
		"PricebookEntryId": storage.IDValue(storage.ID(storage.ID18(string(entry.ID)))),
	}}
	for _, record := range []storage.Record{book, entry, line} {
		object := storage.ObjectState{Definition: storage.ObjectDefinition{APIName: record.Object}}
		if record.Object == entry.Object {
			object.Definition.Relations = []storage.Relationship{
				{Field: "Pricebook2Id", ParentObjects: []string{"Pricebook2"}, CascadeDelete: true},
			}
		}
		object.PutRecord(record.ID, record)
		org.Objects[record.Object] = object
	}

	engine := NewEngine(&org)
	direct := engine.Delete([]storage.Record{entry})[0]
	if direct.Success || len(direct.Errors) != 1 || direct.Errors[0].StatusCode != "DELETE_FAILED" {
		t.Fatalf("direct entry delete: %+v", direct)
	}
	if org.Objects[entry.Object].Records[entry.ID].System.IsDeleted {
		t.Fatal("rejected direct delete removed the entry")
	}

	cascade := engine.Delete([]storage.Record{book})[0]
	if !cascade.Success || !org.Objects[book.Object].Records[book.ID].System.IsDeleted {
		t.Fatalf("book delete: %+v", cascade)
	}
	deleted := org.Objects[entry.Object].Records[entry.ID]
	if !deleted.System.IsDeleted || deleted.System.CascadeDeletedByObject != book.Object || deleted.System.CascadeDeletedByID != book.ID {
		t.Fatalf("entry cascade state: %+v", deleted.System)
	}
	saved := org.Objects[line.Object].Records[line.ID]
	if saved.System.IsDeleted || saved.Fields["PricebookEntryId"].ID != line.Fields["PricebookEntryId"].ID {
		t.Fatalf("order item changed: %+v", saved)
	}
}

func TestProductDeleteKeepsDistinctImportedLongIDs(t *testing.T) {
	const referenced storage.ID = "01t000000000001AAA"
	const unrelated storage.ID = "01t000000000001AAB"
	const lineID storage.ID = "802000000000001"
	org := storage.NewOrgState()
	for _, name := range []string{"Product2", "OrderItem"} {
		storage.EnsureStandardObject(&org, name)
	}
	products := org.Objects["Product2"]
	for _, id := range []storage.ID{referenced, unrelated} {
		products.PutRecord(id, storage.Record{ID: id, Object: "Product2", Fields: map[string]storage.Value{"Name": storage.StringValue("Imported product")}})
	}
	org.Objects["Product2"] = products
	lines := org.Objects["OrderItem"]
	lines.PutRecord(lineID, storage.Record{ID: lineID, Object: "OrderItem", Fields: map[string]storage.Value{
		"Product2Id": storage.IDValue(referenced), "OrderItemNumber": storage.StringValue("0000100001"),
	}})
	org.Objects["OrderItem"] = lines

	engine := NewEngine(&org)
	results := engine.Delete([]storage.Record{{Object: "Product2", ID: unrelated}, {Object: "Product2", ID: referenced}})
	if !results[0].Success || results[1].StatusCode != "DELETE_FAILED" {
		t.Fatalf("delete results = %+v, want only the referenced product protected", results)
	}
}

func TestProductDeleteRejectsImportedShortOrderItemReference(t *testing.T) {
	const short storage.ID = "01t000000000001"
	const full storage.ID = short + "AAB"
	for _, deleteID := range []storage.ID{full, short} {
		t.Run(string(deleteID), func(t *testing.T) {
			org := storage.NewOrgState()
			for _, name := range []string{"Product2", "OrderItem"} {
				storage.EnsureStandardObject(&org, name)
			}
			product := storage.Record{ID: full, Object: "Product2", Fields: map[string]storage.Value{
				"Name": storage.StringValue("Imported product"),
			}}
			products := org.Objects["Product2"]
			products.PutRecord(full, product)
			org.Objects["Product2"] = products
			line := storage.Record{ID: "802000000000001", Object: "OrderItem", Fields: map[string]storage.Value{
				"Product2Id": storage.IDValue(short), "OrderItemNumber": storage.StringValue("0000100001"),
			}}
			lines := org.Objects["OrderItem"]
			lines.PutRecord(line.ID, line)
			org.Objects["OrderItem"] = lines

			engine := NewEngine(&org)
			result := engine.Delete([]storage.Record{{Object: "Product2", ID: deleteID}})[0]
			if result.Success || result.StatusCode != "DELETE_FAILED" {
				t.Fatalf("product delete = %+v, want DELETE_FAILED", result)
			}
			if saved, exists := org.Objects["Product2"].Records[full]; !exists || saved.System.IsDeleted {
				t.Fatal("rejected delete did not preserve the product")
			}
		})
	}
}

func TestProductDeleteRejectsShortReferenceToImportedPricebookEntry(t *testing.T) {
	const short storage.ID = "01u000000000001"
	org := storage.NewOrgState()
	product := storage.Record{Object: "Product2", ID: "01t000000000001"}
	entry := storage.Record{Object: "PricebookEntry", ID: short + "AAB", Fields: map[string]storage.Value{
		"Product2Id": storage.IDValue(product.ID),
	}}
	line := storage.Record{Object: "OrderItem", ID: "802000000000001", Fields: map[string]storage.Value{
		"PricebookEntryId": storage.IDValue(short), "OrderItemNumber": storage.StringValue("0000100001"),
	}}
	for _, record := range []storage.Record{product, entry, line} {
		storage.EnsureStandardObject(&org, record.Object)
		state := org.Objects[record.Object]
		state.PutRecord(record.ID, record)
		org.Objects[record.Object] = state
	}

	engine := NewEngine(&org)
	result := engine.Delete([]storage.Record{product})[0]
	if result.Success || result.StatusCode != "DELETE_FAILED" {
		t.Fatalf("product delete returned success=%t, code=%q, want DELETE_FAILED", result.Success, result.StatusCode)
	}
	for _, record := range []storage.Record{product, entry, line} {
		if saved, ok := org.Objects[record.Object].Records[record.ID]; !ok || saved.System.IsDeleted {
			t.Errorf("rejected product delete removed %s", record.Object)
		}
	}
}

// Storage resolves a PricebookEntry reference by exact ID, then by the
// 15-character prefix. The deletion index must protect the product through
// every reference shape storage.LookupRecordByID resolves.
func TestProductDeleteRejectsPrefixResolvedPricebookEntryReferences(t *testing.T) {
	const short storage.ID = "01u000000000001"
	canonical := storage.ID(storage.ID18(string(short)))
	for _, test := range []struct {
		name      string
		reference storage.ID
		entries   []storage.ID
	}{
		{"long reference to stored short entry", short + "AAB", []storage.ID{short}},
		{"canonical long reference to imported entry", canonical, []storage.ID{short + "AAB"}},
		{"short reference to same-product imported entries", short, []storage.ID{short + "AAB", short + "AAC"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			org := storage.NewOrgState()
			product := storage.Record{Object: "Product2", ID: "01t000000000001"}
			unrelated := storage.Record{Object: "Product2", ID: "01t000000000002"}
			line := storage.Record{Object: "OrderItem", ID: "802000000000001", Fields: map[string]storage.Value{
				"PricebookEntryId": storage.IDValue(test.reference), "OrderItemNumber": storage.StringValue("0000100001"),
			}}
			records := []storage.Record{product, unrelated, line}
			for _, id := range test.entries {
				records = append(records, storage.Record{Object: "PricebookEntry", ID: id, Fields: map[string]storage.Value{
					"Product2Id": storage.IDValue(product.ID),
				}})
			}
			for _, record := range records {
				storage.EnsureStandardObject(&org, record.Object)
				state := org.Objects[record.Object]
				state.PutRecord(record.ID, record)
				org.Objects[record.Object] = state
			}
			if _, _, ok := storage.LookupRecordByID(org.Objects["PricebookEntry"].Records, test.reference); !ok {
				t.Fatal("storage does not resolve the reference; the case is not a reproduction")
			}

			engine := NewEngine(&org)
			results := engine.Delete([]storage.Record{unrelated, product})
			if !results[0].Success {
				t.Errorf("unrelated product delete = %+v, want success", results[0])
			}
			if results[1].Success || results[1].StatusCode != "DELETE_FAILED" {
				t.Fatalf("product delete returned success=%t, code=%q, want DELETE_FAILED", results[1].Success, results[1].StatusCode)
			}
			for _, record := range records {
				if record.ID == unrelated.ID {
					continue
				}
				if saved, ok := org.Objects[record.Object].Records[record.ID]; !ok || saved.System.IsDeleted {
					t.Errorf("rejected product delete removed %s %s", record.Object, record.ID)
				}
			}
		})
	}
}

// Same-prefix entries can name one stored product by its 15- and 18-character
// IDs. The line resolves to that product once and is reported once.
func TestProductDeleteReportsLineOnceForMixedLengthEntryProducts(t *testing.T) {
	const short storage.ID = "01u000000000001"
	org := storage.NewOrgState()
	product := storage.Record{Object: "Product2", ID: "01t000000000001", Fields: map[string]storage.Value{
		"Name": storage.StringValue("Imported product"),
	}}
	records := []storage.Record{product,
		{Object: "PricebookEntry", ID: short + "AAB", Fields: map[string]storage.Value{"Product2Id": storage.IDValue(product.ID)}},
		{Object: "PricebookEntry", ID: short + "AAC", Fields: map[string]storage.Value{
			"Product2Id": storage.IDValue(storage.ID(storage.ID18(string(product.ID)))),
		}},
		{Object: "OrderItem", ID: "802000000000001", Fields: map[string]storage.Value{
			"PricebookEntryId": storage.IDValue(short), "OrderItemNumber": storage.StringValue("0000100001"),
		}},
	}
	for _, record := range records {
		storage.EnsureStandardObject(&org, record.Object)
		state := org.Objects[record.Object]
		state.PutRecord(record.ID, record)
		org.Objects[record.Object] = state
	}
	engine := NewEngine(&org)
	result := engine.Delete([]storage.Record{product})[0]
	if result.Success || len(result.Errors) != 1 || result.Errors[0].StatusCode != "DELETE_FAILED" {
		t.Fatalf("product delete: %+v", result)
	}
	want := "Your attempt to delete Imported product could not be completed because it is associated with the following order products.: 0000100001\n"
	if got := result.Errors[0].Message; got != want {
		t.Errorf("message:\n got %q\nwant %q", got, want)
	}
}

// Ambiguous entry references index every candidate product, in time linear in
// lines plus entries rather than rescanning the prefix group per line.
func TestProductLineReferenceIndexAmbiguousEntryBudget(t *testing.T) {
	const lineCount, entryCount = 100, 1500
	const short storage.ID = "01u000000000001"
	org := storage.NewOrgState()
	entries := make(map[storage.ID]storage.Record, entryCount)
	for i := 0; i < entryCount; i++ {
		id := storage.ID(fmt.Sprintf("%s%03x", short, i))
		entries[id] = storage.Record{Object: "PricebookEntry", ID: id, Fields: map[string]storage.Value{
			"Product2Id": storage.IDValue(storage.ID(fmt.Sprintf("01t%012d", i))),
		}}
	}
	lines := make(map[storage.ID]storage.Record, lineCount)
	for i := 0; i < lineCount; i++ {
		id := storage.ID(fmt.Sprintf("802%012d", i))
		lines[id] = storage.Record{Object: "OrderItem", ID: id, Fields: map[string]storage.Value{
			"PricebookEntryId": storage.IDValue(short),
		}}
	}
	for name, records := range map[string]map[storage.ID]storage.Record{"PricebookEntry": entries, "OrderItem": lines} {
		state := org.Objects[name]
		state.SetRecords(records)
		org.Objects[name] = state
	}
	engine := NewEngine(&org)
	start := time.Now()
	index := engine.productLineReferenceIndex(&deleteContext{}, deleteRelation{childObject: "OrderItem", field: "Product2Id"})
	elapsed := time.Since(start)
	if len(index.candidates) != entryCount {
		t.Fatalf("indexed %d candidate products, want %d", len(index.candidates), entryCount)
	}
	if refs := len(index.byEntryPrefix[short]); refs != lineCount || len(index.byParent) != 0 {
		t.Fatalf("indexed %d prefix references and %d direct keys, want %d and 0", refs, len(index.byParent), lineCount)
	}
	for i := 0; i < entryCount; i += 499 {
		product, listed := storage.ID(fmt.Sprintf("01t%012d", i)), 0
		index.entryLines(product, &storage.ObjectState{}, storage.RecordsToken{}, func(storage.ID) { listed++ })
		if listed != lineCount {
			t.Fatalf("product %s lists %d lines, want %d", product, listed, lineCount)
		}
	}
	if budget := 2 * time.Second; elapsed > budget {
		t.Errorf("index build took %s, budget %s", elapsed, budget)
	}
}

// Entries sharing a prefix can spell one stored product many ways. Each line
// keeps one reference to that product however many spellings resolve to it.
func TestProductLineReferenceIndexProductSpellingBudget(t *testing.T) {
	const lineCount, spellingCount = 1000, 1500
	const short storage.ID = "01u000000000001"
	const productPrefix storage.ID = "01t000000000001"
	product := storage.Record{Object: "Product2", ID: productPrefix + "AAA", Fields: map[string]storage.Value{
		"Name": storage.StringValue("Imported product"),
	}}
	unrelated := storage.Record{Object: "Product2", ID: "01t000000000002AAA"}
	org := storage.NewOrgState()
	entries := make(map[storage.ID]storage.Record, spellingCount)
	for i := 0; i < spellingCount; i++ {
		id := storage.ID(fmt.Sprintf("%s%03x", short, i))
		entries[id] = storage.Record{Object: "PricebookEntry", ID: id, Fields: map[string]storage.Value{
			"Product2Id": storage.IDValue(storage.ID(fmt.Sprintf("%s%03x", productPrefix, i))),
		}}
	}
	lines := make(map[storage.ID]storage.Record, lineCount)
	for i := 0; i < lineCount; i++ {
		id := storage.ID(fmt.Sprintf("802%012d", i))
		lines[id] = storage.Record{Object: "OrderItem", ID: id, Fields: map[string]storage.Value{
			"PricebookEntryId": storage.IDValue(short), "OrderItemNumber": storage.StringValue(fmt.Sprintf("%010d", i)),
		}}
	}
	for name, records := range map[string]map[storage.ID]storage.Record{
		"Product2":       {product.ID: product, unrelated.ID: unrelated},
		"PricebookEntry": entries, "OrderItem": lines,
	} {
		storage.EnsureStandardObject(&org, name)
		state := org.Objects[name]
		state.SetRecords(records)
		org.Objects[name] = state
	}
	engine := NewEngine(&org)
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	index := engine.productLineReferenceIndex(&deleteContext{}, deleteRelation{childObject: "OrderItem", field: "Product2Id"})
	runtime.ReadMemStats(&after)
	references := 0
	for _, refs := range index.byParent {
		references += len(refs)
	}
	for _, refs := range index.byEntryPrefix {
		references += len(refs)
	}
	if references != lineCount {
		t.Errorf("index built %d references, want %d", references, lineCount)
	}
	allocated, budget := after.TotalAlloc-before.TotalAlloc, uint64(2<<20)
	t.Logf("index built %d references in %d bytes", references, allocated)
	if allocated > budget {
		t.Errorf("index build allocated %d bytes, budget %d", allocated, budget)
	}

	results := engine.Delete([]storage.Record{unrelated, product})
	if !results[0].Success {
		t.Errorf("unrelated product delete = %+v, want success", results[0])
	}
	if results[1].Success || len(results[1].Errors) != 1 || results[1].Errors[0].StatusCode != "DELETE_FAILED" {
		t.Fatalf("product delete: success=%t, errors=%d", results[1].Success, len(results[1].Errors))
	}
	if labels := strings.Count(results[1].Errors[0].Message, ", ") + 1; labels != lineCount {
		t.Errorf("diagnostic lists %d lines, want %d", labels, lineCount)
	}
}

// Imported products can share a 15-character prefix. Deleting one must leave
// lookups that name its live sibling by that sibling's exact ID.
func TestProductDeleteKeepsLookupsToSamePrefixSibling(t *testing.T) {
	const short storage.ID = "01t000000000001"
	const live, sibling storage.ID = short + "AAA", short + "AAB"
	const lineID, exactID, siblingID storage.ID = "802000000000001", "a00000000000001", "a00000000000003"
	org := storage.NewOrgState()
	for _, name := range []string{"Product2", "OrderItem"} {
		storage.EnsureStandardObject(&org, name)
	}
	products := org.Objects["Product2"]
	for _, id := range []storage.ID{live, sibling} {
		products.PutRecord(id, storage.Record{ID: id, Object: "Product2", Fields: map[string]storage.Value{"Name": storage.StringValue("Imported product")}})
	}
	org.Objects["Product2"] = products
	lines := org.Objects["OrderItem"]
	lines.PutRecord(lineID, storage.Record{ID: lineID, Object: "OrderItem", Fields: map[string]storage.Value{
		"Product2Id": storage.IDValue(live), "OrderItemNumber": storage.StringValue("0000100001"),
	}})
	org.Objects["OrderItem"] = lines
	notes := storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Note__c", KeyPrefix: "a00", Fields: map[string]storage.Field{
		"Product__c": {APIName: "Product__c", Type: storage.FieldReference, ReferenceTo: []string{"Product2"}},
	}, Relations: []storage.Relationship{{Field: "Product__c", ParentObjects: []string{"Product2"}, SetNullOnDelete: true}}}, Records: map[storage.ID]storage.Record{}}
	for id, reference := range map[storage.ID]storage.ID{exactID: live, siblingID: sibling} {
		notes.PutRecord(id, storage.Record{ID: id, Object: "Note__c", Fields: map[string]storage.Value{"Product__c": storage.IDValue(reference)}})
	}
	org.Objects["Note__c"] = notes

	engine := NewEngine(&org)
	if result := engine.Delete([]storage.Record{{Object: "Product2", ID: sibling}})[0]; !result.Success {
		t.Fatalf("sibling delete = %+v, want success", result)
	}
	if saved := org.Objects["OrderItem"].Records[lineID]; saved.System.IsDeleted || saved.Fields["Product2Id"].ID != live {
		t.Errorf("order item changed: %+v", saved)
	}
	if got := org.Objects["Note__c"].Records[exactID].Fields["Product__c"].ID; got != live {
		t.Errorf("lookup to the live product = %q, want %q preserved", got, live)
	}
	if value, present := org.Objects["Note__c"].Records[siblingID].GetField("Product__c"); present && value.Kind != storage.ValueNull {
		t.Errorf("lookup to the deleted sibling = %+v, want cleared", value)
	}
	if saved := org.Objects["Product2"].Records[live]; saved.System.IsDeleted {
		t.Error("live product was deleted")
	}
}

// One line can reach many exactly stored products through an ambiguous entry
// prefix. Deleting them in one operation judges the shared spelling group in
// constant time per target, so the cost grows with the number of targets.
func TestProductDeleteSpellingGroupBudgetAcrossTargets(t *testing.T) {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	suffix := func(i int) string {
		return string([]byte{alphabet[i/676%26], alphabet[i/26%26], alphabet[i%26]})
	}
	reject := func(targetCount int) time.Duration {
		const short storage.ID = "01u000000000001"
		org := storage.NewOrgState()
		products := make(map[storage.ID]storage.Record, targetCount)
		entries := make(map[storage.ID]storage.Record, targetCount)
		targets := make([]storage.ID, 0, targetCount)
		for i := 0; i < targetCount; i++ {
			id := storage.ID("01t000000000001" + suffix(i))
			targets = append(targets, id)
			products[id] = storage.Record{Object: "Product2", ID: id, Fields: map[string]storage.Value{"Name": storage.StringValue("Imported product")}}
			entryID := short + storage.ID(suffix(i))
			entries[entryID] = storage.Record{Object: "PricebookEntry", ID: entryID, Fields: map[string]storage.Value{"Product2Id": storage.IDValue(id)}}
		}
		lines := map[storage.ID]storage.Record{"802000000000001": {Object: "OrderItem", ID: "802000000000001", Fields: map[string]storage.Value{
			"PricebookEntryId": storage.IDValue(short), "OrderItemNumber": storage.StringValue("0000100001"),
		}}}
		for name, records := range map[string]map[storage.ID]storage.Record{"Product2": products, "PricebookEntry": entries, "OrderItem": lines} {
			storage.EnsureStandardObject(&org, name)
			state := org.Objects[name]
			state.SetRecords(records)
			org.Objects[name] = state
		}
		engine := NewEngine(&org)
		ctx := engine.buildDeleteContext()
		start := time.Now()
		for _, id := range targets {
			if err := engine.validateProductDeleteChildren("Product2", id, ctx); err == nil {
				t.Fatalf("product %s delete was not rejected", id)
			}
		}
		return time.Since(start)
	}
	quarter, full := reject(2500), reject(10000)
	budget := 8*quarter + 50*time.Millisecond
	t.Logf("rejected 2500 targets in %s and 10000 in %s, budget %s", quarter, full, budget)
	if full > budget {
		t.Errorf("rejecting 10000 targets took %s, budget %s", full, budget)
	}
}

// A spelling group's "every spelling is exact" answer is only good until the
// next product write. Purging the named product and inserting another between
// two targets keeps the row count and still makes the spelling ambiguous.
func TestProductDeleteRejudgesSpellingGroupAfterProductWrites(t *testing.T) {
	const prefix, short storage.ID = "01t000000000001", "01u000000000001"
	const first, second, named, inserted storage.ID = prefix + "AAA", prefix + "AAB", prefix + "AAC", prefix + "AAD"
	org := storage.NewOrgState()
	records := []storage.Record{
		{Object: "PricebookEntry", ID: short + "AAB", Fields: map[string]storage.Value{"Product2Id": storage.IDValue(named)}},
		{Object: "OrderItem", ID: "802000000000001", Fields: map[string]storage.Value{
			"PricebookEntryId": storage.IDValue(short), "OrderItemNumber": storage.StringValue("0000100001"),
		}},
	}
	for _, id := range []storage.ID{first, second, named} {
		records = append(records, storage.Record{Object: "Product2", ID: id, Fields: map[string]storage.Value{"Name": storage.StringValue("Imported product")}})
	}
	for _, record := range records {
		storage.EnsureStandardObject(&org, record.Object)
		state := org.Objects[record.Object]
		state.PutRecord(record.ID, record)
		org.Objects[record.Object] = state
	}
	engine := NewEngine(&org)
	engine.ChangeObserver = func(_ string, before, _ storage.Record) {
		if before.Object != "Product2" || before.ID != first {
			return
		}
		products := org.Objects["Product2"]
		count := len(products.Records)
		products.DeleteRecord(named)
		products.PutRecord(inserted, storage.Record{Object: "Product2", ID: inserted})
		org.Objects["Product2"] = products
		if len(products.Records) != count {
			t.Errorf("product count changed from %d to %d", count, len(products.Records))
		}
	}
	results := engine.Delete([]storage.Record{{Object: "Product2", ID: first}, {Object: "Product2", ID: second}})
	if !results[0].Success {
		t.Fatalf("first delete = %+v, want success", results[0])
	}
	if _, purged := org.Objects["Product2"].Records[named]; purged {
		t.Fatal("the named product was not purged between targets; the case is not a reproduction")
	}
	if results[1].Success || results[1].StatusCode != "DELETE_FAILED" {
		t.Fatalf("second delete = %+v, want DELETE_FAILED", results[1])
	}
}

// Lines sharing an ambiguous entry prefix are indexed once however many
// product prefixes that prefix's entries name, and an unrelated product
// resolves none of them.
func TestProductLineReferenceIndexAmbiguousPrefixBudget(t *testing.T) {
	const count = 3000
	const short storage.ID = "01u000000000001"
	org := storage.NewOrgState()
	entries := make(map[storage.ID]storage.Record, count)
	lines := make(map[storage.ID]storage.Record, count)
	for i := 0; i < count; i++ {
		id := storage.ID(fmt.Sprintf("%s%03x", short, i))
		entries[id] = storage.Record{Object: "PricebookEntry", ID: id, Fields: map[string]storage.Value{
			"Product2Id": storage.IDValue(storage.ID(fmt.Sprintf("01t%012d", i))),
		}}
		lineID := storage.ID(fmt.Sprintf("802%012d", i))
		lines[lineID] = storage.Record{Object: "OrderItem", ID: lineID, Fields: map[string]storage.Value{
			"PricebookEntryId": storage.IDValue(short),
		}}
	}
	for name, records := range map[string]map[storage.ID]storage.Record{"PricebookEntry": entries, "OrderItem": lines} {
		state := org.Objects[name]
		state.SetRecords(records)
		org.Objects[name] = state
	}
	engine := NewEngine(&org)
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	index := engine.productLineReferenceIndex(&deleteContext{}, deleteRelation{childObject: "OrderItem", field: "Product2Id"})
	runtime.ReadMemStats(&after)
	if refs := len(index.byEntryPrefix[short]); refs != count || len(index.byParent) != 0 || len(index.candidates) != count {
		t.Errorf("indexed %d prefix references, %d direct keys and %d candidates, want %d, 0 and %d", refs, len(index.byParent), len(index.candidates), count, count)
	}
	allocated, budget := after.TotalAlloc-before.TotalAlloc, uint64(1<<20)
	t.Logf("index of %d lines and %d candidate products built in %d bytes", count, count, allocated)
	if allocated > budget {
		t.Errorf("index build allocated %d bytes, budget %d", allocated, budget)
	}
	listed := 0
	index.entryLines("01t999999999999", &storage.ObjectState{}, storage.RecordsToken{}, func(storage.ID) { listed++ })
	if listed != 0 {
		t.Errorf("unrelated product lists %d lines, want 0", listed)
	}
}

// Deleting many unreferenced products that share a prefix with exactly
// spelled entry products judges the spelling run once: soft deletes keep the
// stored product IDs, so they do not invalidate what the operation learned.
func TestProductDeleteSpellingRunBudgetAcrossSuccessfulDeletes(t *testing.T) {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ012345"
	suffix := func(i int) string {
		return string([]byte{alphabet[i/1024%32], alphabet[i/32%32], alphabet[i%32]})
	}
	remove := func(targetCount int) time.Duration {
		const short storage.ID = "01u000000000001"
		org := storage.NewOrgState()
		products := make(map[storage.ID]storage.Record, 2*targetCount)
		entries := make(map[storage.ID]storage.Record, targetCount)
		targets := make([]storage.Record, 0, targetCount)
		for i := 0; i < 2*targetCount; i++ {
			id := storage.ID("01t000000000001" + suffix(i))
			products[id] = storage.Record{Object: "Product2", ID: id, Fields: map[string]storage.Value{"Name": storage.StringValue("Imported product")}}
			if i < targetCount {
				entryID := short + storage.ID(suffix(i))
				entries[entryID] = storage.Record{Object: "PricebookEntry", ID: entryID, Fields: map[string]storage.Value{"Product2Id": storage.IDValue(id)}}
			} else {
				targets = append(targets, storage.Record{Object: "Product2", ID: id})
			}
		}
		lines := map[storage.ID]storage.Record{"802000000000001": {Object: "OrderItem", ID: "802000000000001", Fields: map[string]storage.Value{
			"PricebookEntryId": storage.IDValue(short), "OrderItemNumber": storage.StringValue("0000100001"),
		}}}
		for name, records := range map[string]map[storage.ID]storage.Record{"Product2": products, "PricebookEntry": entries, "OrderItem": lines} {
			storage.EnsureStandardObject(&org, name)
			state := org.Objects[name]
			state.SetRecords(records)
			org.Objects[name] = state
		}
		engine := NewEngine(&org)
		start := time.Now()
		results := engine.Delete(targets)
		elapsed := time.Since(start)
		for _, result := range results {
			if !result.Success {
				t.Fatalf("unreferenced product delete = %+v, want success", result)
			}
		}
		return elapsed
	}
	quarter, full := remove(2500), remove(10000)
	budget := 8*quarter + 100*time.Millisecond
	t.Logf("deleted 2500 targets in %s and 10000 in %s, budget %s", quarter, full, budget)
	if full > budget {
		t.Errorf("deleting 10000 targets took %s, budget %s", full, budget)
	}
}

// A SQLite reload must leave Product2 with a write token, or every bulk-delete
// target rescans its spelling group instead of reusing the operation's cache.
func TestProductDeleteSpellingRunBudgetAfterSQLiteReload(t *testing.T) {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ012345"
	suffix := func(i int) string {
		return string([]byte{alphabet[i/1024%32], alphabet[i/32%32], alphabet[i%32]})
	}
	remove := func(targetCount int) time.Duration {
		const short storage.ID = "01u000000000001"
		org := storage.NewOrgState()
		products := make(map[storage.ID]storage.Record, 2*targetCount)
		entries := make(map[storage.ID]storage.Record, targetCount)
		targets := make([]storage.Record, 0, targetCount)
		for i := 0; i < 2*targetCount; i++ {
			id := storage.ID("01t000000000001" + suffix(i))
			products[id] = storage.Record{Object: "Product2", ID: id, Fields: map[string]storage.Value{"Name": storage.StringValue("Imported product")}}
			if i < targetCount {
				entryID := short + storage.ID(suffix(i))
				entries[entryID] = storage.Record{Object: "PricebookEntry", ID: entryID, Fields: map[string]storage.Value{"Product2Id": storage.IDValue(id)}}
			} else {
				targets = append(targets, storage.Record{Object: "Product2", ID: id})
			}
		}
		lines := map[storage.ID]storage.Record{"802000000000001": {Object: "OrderItem", ID: "802000000000001", Fields: map[string]storage.Value{
			"PricebookEntryId": storage.IDValue(short), "OrderItemNumber": storage.StringValue("0000100001"),
		}}}
		for name, records := range map[string]map[storage.ID]storage.Record{"Product2": products, "PricebookEntry": entries, "OrderItem": lines} {
			storage.EnsureStandardObject(&org, name)
			state := org.Objects[name]
			state.SetRecords(records)
			org.Objects[name] = state
		}
		store, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "product.db"))
		if err != nil {
			t.Fatal(err)
		}
		defer store.Close()
		if err := store.Save(org); err != nil {
			t.Fatal(err)
		}
		loaded, err := store.Load()
		if err != nil {
			t.Fatal(err)
		}
		product := loaded.Objects["Product2"]
		if token, ok := product.RecordsToken(); !ok || !token.Valid() {
			t.Fatal("Product2 has no write token after SQLite reload")
		}
		engine := NewEngine(&loaded)
		start := time.Now()
		results := engine.Delete(targets)
		elapsed := time.Since(start)
		for _, result := range results {
			if !result.Success {
				t.Fatalf("unreferenced product delete after reload = %+v, want success", result)
			}
		}
		return elapsed
	}
	quarter, full := remove(2500), remove(10000)
	budget := 8*quarter + 100*time.Millisecond
	t.Logf("after reload deleted 2500 targets in %s and 10000 in %s, budget %s", quarter, full, budget)
	if full > budget {
		t.Errorf("deleting 10000 targets after reload took %s, budget %s", full, budget)
	}
}
