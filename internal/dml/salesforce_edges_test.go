package dml

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Native changeOrClearPricebookEntry and incompatiblePricebookOnUpdate in
// nulls_order_field_service_validation/FieldServiceValidationTest.cls.
func TestWorkOrderLinePricebookUpdateFailures(t *testing.T) {
	org := testOrg()
	for _, name := range []string{"WorkOrder", "WorkOrderLineItem", "PricebookEntry"} {
		storage.EnsureStandardObject(&org, name)
	}
	orderID := storage.ID("0WO000000000001")
	lineID := storage.ID("1WL000000000001")
	firstEntry := storage.ID("01u000000000001")
	foreignEntry := storage.ID("01u000000000002")
	orderPricebook := storage.ID("01s000000000001")
	foreignPricebook := storage.ID("01s000000000002")
	product := storage.ID("01t000000000001")
	orders := org.Objects["WorkOrder"]
	orders.PutRecord(orderID, storage.Record{ID: orderID, Object: "WorkOrder", Fields: map[string]storage.Value{
		"Pricebook2Id": storage.IDValue(orderPricebook),
	}})
	org.Objects["WorkOrder"] = orders
	entries := org.Objects["PricebookEntry"]
	entries.PutRecord(firstEntry, storage.Record{ID: firstEntry, Object: "PricebookEntry", Fields: map[string]storage.Value{
		"Pricebook2Id": storage.IDValue(orderPricebook), "Product2Id": storage.IDValue(product),
	}})
	entries.PutRecord(foreignEntry, storage.Record{ID: foreignEntry, Object: "PricebookEntry", Fields: map[string]storage.Value{
		"Pricebook2Id": storage.IDValue(foreignPricebook),
	}})
	org.Objects["PricebookEntry"] = entries
	lines := org.Objects["WorkOrderLineItem"]
	lines.PutRecord(lineID, storage.Record{ID: lineID, Object: "WorkOrderLineItem", Fields: map[string]storage.Value{
		"WorkOrderId": storage.IDValue(orderID), "PricebookEntryId": storage.IDValue(firstEntry),
		"Product2Id": storage.IDValue(product), "Quantity": storage.DecimalValue("1"), "UnitPrice": storage.DecimalValue("10"),
	}})
	org.Objects["WorkOrderLineItem"] = lines
	engine := NewEngine(&org)

	const mismatch = "The pricebook entry you selected belongs to a different pricebook than the one specified on the parent work order, or the parent work order doesn’t list a pricebook. Correct the issue and try again."
	for _, tc := range []struct {
		name  string
		entry storage.Value
		want  []Error
	}{
		{
			name: "foreign pricebook", entry: storage.IDValue(foreignEntry),
			want: []Error{
				{StatusCode: "FIELD_INTEGRITY_EXCEPTION", Message: mismatch, Fields: []string{"PricebookEntryId"}},
				{StatusCode: "FIELD_INTEGRITY_EXCEPTION", Message: mismatch, Fields: []string{"PricebookEntryId"}},
			},
		},
		{
			name: "clear only the entry", entry: storage.NullValue(),
			want: []Error{
				{StatusCode: "FIELD_INTEGRITY_EXCEPTION", Message: "You can only add a Quantity if the work order line item has a product assigned to it.", Fields: []string{"Quantity"}},
				{StatusCode: "FIELD_INTEGRITY_EXCEPTION", Message: "You can only add a Unit Price if the work order line item has a product assigned to it.", Fields: []string{"UnitPrice"}},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := engine.Update([]storage.Record{{ID: lineID, Object: "WorkOrderLineItem", Fields: map[string]storage.Value{"PricebookEntryId": tc.entry}}})[0]
			assertSalesforceRowErrors(t, got, tc.want)
			saved := org.Objects["WorkOrderLineItem"].Records[lineID]
			savedEntry, _ := saved.GetField("PricebookEntryId")
			savedProduct, _ := saved.GetField("Product2Id")
			if !storage.IDsEqual(savedEntry.ID, firstEntry) || !storage.IDsEqual(savedProduct.ID, product) {
				t.Fatalf("failed update stored entry or product changes: entry=%q product=%q", savedEntry.ID, savedProduct.ID)
			}
		})
	}
}

// Native product-attribute-validation/org.tsv, API 62.0 and 67.0.
func TestAttributeDefinitionSelectionFailures(t *testing.T) {
	org := testOrg()
	for _, name := range []string{"AttributeDefinition", "AttributePicklist", "UnitOfMeasure"} {
		storage.EnsureStandardObject(&org, name)
	}
	picklists := org.Objects["AttributePicklist"]
	picklist := storage.ID(picklists.Definition.KeyPrefix + "000000000001")
	picklists.PutRecord(picklist, storage.Record{ID: picklist, Object: "AttributePicklist"})
	org.Objects["AttributePicklist"] = picklists
	units := org.Objects["UnitOfMeasure"]
	unit := storage.ID(units.Definition.KeyPrefix + "000000000001")
	units.PutRecord(unit, storage.Record{ID: unit, Object: "UnitOfMeasure"})
	org.Objects["UnitOfMeasure"] = units
	engine := NewEngine(&org)

	for _, tc := range []struct {
		name, dataType, field string
		id                    storage.ID
		want                  Error
	}{
		{"MissingPicklist", "Picklist", "", "", Error{StatusCode: "INVALID_INPUT", Message: "Select a picklist.", Fields: []string{"PicklistId"}}},
		{"UnexpectedPicklist", "Text", "PicklistId", picklist, Error{StatusCode: "INVALID_INPUT", Message: "Select a picklist only if you selected the picklist data type.", Fields: []string{"PicklistId"}}},
		{"UnexpectedUnit", "Text", "UnitOfMeasureId", unit, Error{StatusCode: "INVALID_FIELD_FOR_INSERT_UPDATE", Message: "Select a unit only for the Number data type.", Fields: []string{"UnitOfMeasureId"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fields := map[string]storage.Value{
				"Name": storage.StringValue(tc.name), "Label": storage.StringValue(tc.name),
				"DeveloperName": storage.StringValue(tc.name), "DataType": storage.StringValue(tc.dataType),
			}
			if tc.field != "" {
				fields[tc.field] = storage.IDValue(tc.id)
			}
			got := engine.Insert([]storage.Record{{Object: "AttributeDefinition", Fields: fields}})[0]
			assertSalesforceRowErrors(t, got, []Error{tc.want})
		})
	}
}

func assertSalesforceRowErrors(t *testing.T, result Result, want []Error) {
	t.Helper()
	if result.Success || len(result.Errors) != len(want) {
		t.Fatalf("expected %d row errors, got %+v", len(want), result)
	}
	for i, expected := range want {
		got := result.Errors[i]
		if got.StatusCode != expected.StatusCode || got.Message != expected.Message || !slices.Equal(got.Fields, expected.Fields) {
			t.Errorf("row error %d = %+v, want %+v", i, got, expected)
		}
	}
}

func TestActiveAttributeDefinitionAcceptsActivePicklist(t *testing.T) {
	org := testOrg()
	storage.EnsureStandardObject(&org, "AttributeDefinition")
	storage.EnsureStandardObject(&org, "AttributePicklist")
	picklists := org.Objects["AttributePicklist"]
	id := storage.ID(picklists.Definition.KeyPrefix + "000000000001")
	picklists.PutRecord(id, storage.Record{ID: id, Object: "AttributePicklist", Fields: map[string]storage.Value{
		"Status": storage.StringValue("Active"),
	}})
	org.Objects["AttributePicklist"] = picklists

	engine := NewEngine(&org)
	engine.ApexSourceVersion = "67.0"
	result := engine.Insert([]storage.Record{{Object: "AttributeDefinition", Fields: map[string]storage.Value{
		"Name":          storage.StringValue("Size"),
		"DeveloperName": storage.StringValue("Size"),
		"Label":         storage.StringValue("Size"),
		"IsActive":      storage.BooleanValue(true),
		"DataType":      storage.StringValue("Picklist"),
		"PicklistId":    storage.IDValue(id),
	}}})[0]
	if !result.Success {
		t.Fatalf("active picklist rejected: %v", result.Errors)
	}
}
