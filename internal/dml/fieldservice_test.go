package dml

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestFieldServiceWorkOrderLineProductTracksPricebook(t *testing.T) {
	org := testOrg()
	for _, name := range []string{"WorkOrderLineItem", "PricebookEntry"} {
		storage.EnsureStandardObject(&org, name)
	}
	lines := org.Objects["WorkOrderLineItem"]
	entries := org.Objects["PricebookEntry"]
	lineID := storage.ID("1WL000000000001")
	oldEntry := storage.ID("01u000000000001")
	nextEntry := storage.ID("01u000000000002")
	oldProduct := storage.ID("01t000000000001")
	nextProduct := storage.ID("01t000000000002")
	lines.PutRecord(lineID, storage.Record{ID: lineID, Object: "WorkOrderLineItem", Fields: map[string]storage.Value{
		"PricebookEntryId": storage.IDValue(oldEntry), "Product2Id": storage.IDValue(oldProduct),
	}})
	entries.PutRecord(nextEntry, storage.Record{ID: nextEntry, Object: "PricebookEntry", Fields: map[string]storage.Value{
		"Product2Id": storage.IDValue(nextProduct),
	}})
	org.Objects["WorkOrderLineItem"] = lines
	org.Objects["PricebookEntry"] = entries
	engine := NewEngine(&org)

	for _, step := range []struct {
		name    string
		fields  map[string]storage.Value
		product storage.ID
	}{
		{"unrelated update", map[string]storage.Value{"Subject": storage.StringValue("Changed")}, oldProduct},
		{"entry update", map[string]storage.Value{"PricebookEntryId": storage.IDValue(nextEntry)}, nextProduct},
		{"entry cleared", map[string]storage.Value{"PricebookEntryId": storage.NullValue()}, ""},
	} {
		t.Run(step.name, func(t *testing.T) {
			result := engine.Update([]storage.Record{{Object: "WorkOrderLineItem", ID: lineID, Fields: step.fields}})[0]
			if !result.Success {
				t.Fatal(result)
			}
			line := org.Objects["WorkOrderLineItem"].Records[lineID]
			if got := fieldServiceReference(line, "Product2Id"); got != step.product {
				t.Fatalf("saved Product2Id = %q, want %q", got, step.product)
			}
		})
	}
}

func TestFieldServiceWorkOrderLinesRetainOtherOrdersWithNullEntry(t *testing.T) {
	org := testOrg()
	for _, name := range []string{"WorkOrder", "WorkOrderLineItem", "PricebookEntry"} {
		storage.EnsureStandardObject(&org, name)
	}
	orders := org.Objects["WorkOrder"]
	orderID := storage.ID(orders.Definition.KeyPrefix + "000000000001")
	otherID := storage.ID(orders.Definition.KeyPrefix + "000000000002")
	orders.PutRecord(orderID, storage.Record{ID: orderID, Object: "WorkOrder"})
	orders.PutRecord(otherID, storage.Record{ID: otherID, Object: "WorkOrder"})
	org.Objects["WorkOrder"] = orders
	entries := org.Objects["PricebookEntry"]
	entryID := storage.ID(entries.Definition.KeyPrefix + "000000000001")
	entries.PutRecord(entryID, storage.Record{ID: entryID, Object: "PricebookEntry"})
	org.Objects["PricebookEntry"] = entries
	engine := NewEngine(&org)

	results := engine.Insert([]storage.Record{
		{Object: "WorkOrderLineItem", Fields: map[string]storage.Value{
			"WorkOrderId": storage.IDValue(otherID), "PricebookEntryId": storage.NullValue(),
		}},
		{Object: "WorkOrderLineItem", Fields: map[string]storage.Value{
			"WorkOrderId": storage.IDValue(orderID), "PricebookEntryId": storage.IDValue(entryID),
		}},
	})
	if !results[0].Success {
		t.Fatalf("insert for the other work order failed: %+v", results[0].Errors)
	}
}

func TestFieldServiceContractOutcomeErrorFieldsAreIndependent(t *testing.T) {
	insertOutcome := func() Result {
		org := testOrg()
		storage.EnsureStandardObject(&org, "ContractLineItem")
		storage.EnsureStandardObject(&org, "ContractLineOutcome")
		lines := org.Objects["ContractLineItem"]
		lineID := storage.ID(lines.Definition.KeyPrefix + "000000000001")
		lines.PutRecord(lineID, storage.Record{Object: "ContractLineItem", ID: lineID})
		org.Objects["ContractLineItem"] = lines
		engine := NewEngine(&org)
		return engine.Insert([]storage.Record{{Object: "ContractLineOutcome", Fields: map[string]storage.Value{
			"Name":               storage.StringValue("Measured outcome"),
			"ContractLineItemId": storage.IDValue(lineID),
			"StartDate":          storage.DateTimeValue("2026-01-01T00:00:00.000Z"),
			"EndDate":            storage.DateTimeValue("2026-01-30T00:00:00.000Z"),
			"CaptureFrequency":   storage.StringValue("Daily"),
			"CalculationMethod":  storage.StringValue("Average"),
		}}})[0]
	}
	check := func(result Result) []string {
		t.Helper()
		if result.Success || len(result.Errors) != 2 || result.Errors[0].StatusCode != "INVALID_INPUT" ||
			result.Errors[1].StatusCode != "FIELD_INTEGRITY_EXCEPTION" || len(result.Errors[1].Fields) != 1 {
			t.Fatalf("unexpected ContractLineOutcome insert result: %+v", result)
		}
		return result.Errors[1].Fields
	}
	const want = "RecordsetFilterCriteriaId"
	fields := check(insertOutcome())
	if fields[0] != want {
		t.Fatalf("first result error field = %q, want %q", fields[0], want)
	}
	t.Cleanup(func() { fields[0] = want })
	fields[0] = "ChangedByCaller"
	if got := check(insertOutcome())[0]; got != want {
		t.Fatalf("second org's result error field = %q, want %q", got, want)
	}
}

// R5G3-1 and R5G3-3: with an entry from a different pricebook than its priced
// order, a line with an explicit null entry fails alongside it.
// The padded-key batch uses the native capture in
// apextest/testdata/conformance/nulls_order_field_service_validation/padded_key.
func TestFieldServiceWorkOrderLinesFailExplicitNullWithPricedMismatch(t *testing.T) {
	org := testOrg()
	org.APIVersion = "62.0"
	for _, name := range []string{"WorkOrder", "WorkOrderLineItem", "PricebookEntry"} {
		storage.EnsureStandardObject(&org, name)
	}
	orders := org.Objects["WorkOrder"]
	orderID := storage.ID(orders.Definition.KeyPrefix + "000000000001")
	orders.PutRecord(orderID, storage.Record{ID: orderID, Object: "WorkOrder", Fields: map[string]storage.Value{
		"Pricebook2Id": storage.IDValue("01s000000000001"),
	}})
	otherID := storage.ID(orders.Definition.KeyPrefix + "000000000002")
	orders.PutRecord(otherID, storage.Record{ID: otherID, Object: "WorkOrder", Fields: map[string]storage.Value{
		"Pricebook2Id": storage.IDValue("01s000000000002"),
	}})
	org.Objects["WorkOrder"] = orders
	entries := org.Objects["PricebookEntry"]
	entryID := storage.ID(entries.Definition.KeyPrefix + "000000000001")
	entries.PutRecord(entryID, storage.Record{ID: entryID, Object: "PricebookEntry", Fields: map[string]storage.Value{
		"Pricebook2Id": storage.IDValue("01s000000000002"),
	}})
	org.Objects["PricebookEntry"] = entries
	lines := org.Objects["WorkOrderLineItem"]
	lines.Definition.Fields["Token__c"] = storage.Field{APIName: "Token__c", Type: storage.FieldString, Length: 5, ExternalID: true}
	org.Objects["WorkOrderLineItem"] = lines
	for _, tc := range []struct {
		name, key, siblingStatus, conflictStatus string
		saved                                    int
		defaulted                                bool
	}{
		{"explicit null entry", "", "FIELD_INTEGRITY_EXCEPTION", "FIELD_INTEGRITY_EXCEPTION", 0, false},
		{"padded external ID fits", "one🚀 ", "FIELD_INTEGRITY_EXCEPTION", "FIELD_INTEGRITY_EXCEPTION", 0, false},
		{"padded external ID too long", "four🚀 ", "", "STRING_TOO_LONG", 1, false},
		{"defaulted line break fits", "abcd\n", "FIELD_INTEGRITY_EXCEPTION", "FIELD_INTEGRITY_EXCEPTION", 0, true},
		{"defaulted line break too long", "abcde\n", "", "STRING_TOO_LONG", 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := org.Clone()
			engine := NewEngine(&org)
			engine.Options.UTF16ExternalIDInsert = true // Database.insert(lines, false) at API 62.
			sibling := storage.Record{Object: "WorkOrderLineItem", Fields: map[string]storage.Value{
				"WorkOrderId": storage.IDValue(orderID),
			}}
			conflict := storage.Record{Object: "WorkOrderLineItem", Fields: map[string]storage.Value{
				"WorkOrderId": storage.IDValue(orderID), "PricebookEntryId": storage.IDValue(entryID),
			}}
			if tc.key == "" {
				sibling.Fields["PricebookEntryId"] = storage.NullValue()
			} else {
				sibling.Fields["WorkOrderId"] = storage.IDValue(otherID)
				conflict.Fields["Token__c"] = storage.StringValue(tc.key)
			}
			if tc.defaulted {
				conflict.MarkDefaultedLineBreak("Token__c")
			}
			results := engine.Insert([]storage.Record{sibling, conflict})
			for i, want := range []string{tc.siblingStatus, tc.conflictStatus} {
				result := results[i]
				if result.Success != (want == "") || result.StatusCode != want {
					t.Errorf("row %d: got %+v, want %s", i, result, want)
				} else if want == "FIELD_INTEGRITY_EXCEPTION" && len(result.Errors) != 2 {
					t.Errorf("row %d: got %+v, want two pricebook errors", i, result)
				}
			}
			if got := len(org.Objects["WorkOrderLineItem"].Records); got != tc.saved {
				t.Errorf("persisted %d rows, want %d", got, tc.saved)
			}
		})
	}
}

func TestFieldServiceNestedUpsertPricebookConflictsAreStatementLocal(t *testing.T) {
	for _, nestedSize := range []int{1, 2} {
		t.Run(fmt.Sprintf("nested size %d", nestedSize), func(t *testing.T) {
			org := testOrg()
			for _, name := range []string{"WorkOrder", "WorkOrderLineItem", "PricebookEntry"} {
				storage.EnsureStandardObject(&org, name)
			}
			orders, entries := org.Objects["WorkOrder"], org.Objects["PricebookEntry"]
			orderID := storage.ID(orders.Definition.KeyPrefix + "000000000001")
			entryID := storage.ID(entries.Definition.KeyPrefix + "000000000001")
			orders.PutRecord(orderID, storage.Record{ID: orderID, Object: "WorkOrder"})
			entries.PutRecord(entryID, storage.Record{ID: entryID, Object: "PricebookEntry"})
			org.Objects["WorkOrder"], org.Objects["PricebookEntry"] = orders, entries

			engine := NewEngine(&org)
			account := engine.Insert([]storage.Record{{Object: "Account", Fields: map[string]storage.Value{
				"Name": storage.StringValue("Before"),
			}}})[0]
			if !account.Success {
				t.Fatal(account)
			}
			line := storage.Record{Object: "WorkOrderLineItem", Fields: map[string]storage.Value{"WorkOrderId": storage.IDValue(orderID)}}
			conflict := line.Clone()
			conflict.Fields["PricebookEntryId"] = storage.IDValue(entryID)
			var nested []Result
			engine.ChangeObserver = func(operation string, _, saved storage.Record) {
				if operation == "UPDATE" && saved.Object == "Account" {
					lines := make([]storage.Record, nestedSize)
					for i := range lines {
						lines[i] = line
					}
					nested = engine.Upsert(lines)
				}
			}
			outer := engine.Upsert([]storage.Record{
				{Object: "Account", ID: account.ID, Fields: map[string]storage.Value{"Name": storage.StringValue("After")}},
				line, conflict,
			})
			if len(nested) != nestedSize {
				t.Fatalf("nested upsert did not run: %+v", outer)
			}
			for i, row := range nested {
				if !row.Success {
					t.Errorf("nested row %d inherited the outer conflict: %+v", i, row)
				}
			}
			if !outer[0].Success || outer[1].StatusCode != "FIELD_INTEGRITY_EXCEPTION" || outer[2].StatusCode != "FIELD_INTEGRITY_EXCEPTION" {
				t.Errorf("outer upsert lost its pricebook failures: %+v", outer)
			}
		})
	}
}

func TestFieldServiceLineProductBatchIsCaseInsensitive(t *testing.T) {
	for _, object := range []string{"WorkOrderLineItem", "workorderlineitem"} {
		t.Run(object, func(t *testing.T) {
			org := testOrg()
			for _, name := range []string{"WorkOrder", "WorkOrderLineItem"} {
				storage.EnsureStandardObject(&org, name)
			}
			orders := org.Objects["WorkOrder"]
			orderID := storage.ID(orders.Definition.KeyPrefix + "000000000001")
			orders.PutRecord(orderID, storage.Record{ID: orderID, Object: "WorkOrder"})
			org.Objects["WorkOrder"] = orders
			engine := NewEngine(&org)
			rows := engine.Insert([]storage.Record{
				{Object: object, Fields: map[string]storage.Value{
					"WorkOrderId": storage.IDValue(orderID), "Product2Id": storage.IDValue("01t000000000001"),
				}},
				{Object: "WorkOrderLineItem", Fields: map[string]storage.Value{
					"WorkOrderId": storage.IDValue(orderID), "Product2Id": storage.NullValue(),
				}},
			})
			for i, row := range rows {
				if row.StatusCode != "FIELD_INTEGRITY_EXCEPTION" || len(row.Fields) != 1 || row.Fields[0] != "Product2Id" {
					t.Errorf("row %d: got %+v, want a Product2Id write error", i, row)
				}
			}
		})
	}
}

// The null child in nulls_order_staff_retry_lookup/org.tsv:100 was inserted
// at API 66 with PayGroupId explicitly null.
func TestFieldServicePayGroupLookupWrite(t *testing.T) {
	org := storage.NewOrgState()
	org.Features = []string{project.StandardFieldEditionDeveloper, "LiveAgent", "LiveAgentEnabled", "LiveMessage", "LiveMessageEnabled"}
	for _, object := range []string{"User", "ServiceResource"} {
		storage.EnsureStandardObject(&org, object)
	}
	users := org.Objects["User"]
	userID := storage.ID("005000000000001")
	users.PutRecord(userID, storage.Record{Object: "User", ID: userID})
	org.Objects["User"] = users
	engine := NewEngine(&org)
	engine.SourceAPIVersion = "66.0"
	engine.SavedApexTest = true
	resource := storage.Record{Object: "ServiceResource", Fields: map[string]storage.Value{
		"Name": storage.StringValue("Lookup probe"), "ResourceType": storage.StringValue("T"),
		"RelatedRecordId": storage.IDValue(userID), "IsActive": storage.BooleanValue(true),
	}, ExplicitNulls: map[string]bool{"PayGroupId": true}}
	for _, write := range []func([]storage.Record) []Result{engine.Insert, engine.Update, engine.Upsert} {
		result := write([]storage.Record{resource})[0]
		if !result.Success {
			t.Fatal(result.Error)
		}
		resource.ID = result.ID
	}
	current := org.Objects["ServiceResource"]
	if _, exists := current.Definition.Fields["PayGroupId"]; exists {
		t.Error("the saved class changed the shared object definition")
	}
	if _, found := current.Records[resource.ID]; !found {
		t.Error("missing inserted service resource")
	}
}
