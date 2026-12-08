package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestDeleteOpportunityProductReferences(t *testing.T) {
	org := storage.NewOrgState()
	engine := NewEngine(&org)
	seed := func(objectName string, fields map[string]storage.Value) storage.Record {
		t.Helper()
		storage.EnsureStandardObject(&org, objectName)
		id, err := engine.IDs.Next(objectName)
		if err != nil {
			t.Fatal(err)
		}
		record := storage.Record{Object: objectName, ID: id, Fields: fields}
		state := org.Objects[objectName]
		state.PutRecord(id, record)
		org.Objects[objectName] = state
		return record
	}
	opportunity := seed("Opportunity", map[string]storage.Value{"Name": storage.StringValue("Renewal")})
	product := seed("Product2", map[string]storage.Value{"Name": storage.StringValue("Widget")})
	entry := seed("PricebookEntry", map[string]storage.Value{"Product2Id": storage.IDValue(product.ID)})
	unused := seed("PricebookEntry", map[string]storage.Value{"Product2Id": storage.IDValue(product.ID)})
	// Seed a line item created before Product2Id was materialized on write.
	line := seed("OpportunityLineItem", map[string]storage.Value{
		"OpportunityId":    storage.IDValue(opportunity.ID),
		"PricebookEntryId": storage.IDValue(storage.ID(storage.ID18(string(entry.ID)))),
	})

	initial := engine.Delete([]storage.Record{product, unused, entry})
	if initial[0].StatusCode != "DELETE_FAILED" || !initial[1].Success || initial[2].StatusCode != "DELETE_FAILED" {
		t.Fatalf("delete with live line item: %+v", initial)
	}
	after := engine.Delete([]storage.Record{line, entry, product})
	for _, result := range after {
		if !result.Success {
			t.Fatalf("delete after removing the line item: %+v", after)
		}
	}
}

func TestPartialDeleteWithConfiguredProductCascade(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Product2")
	storage.EnsureStandardObject(&org, "OpportunityLineItem")
	const parentObject = "Catalog__c"
	const parentField = "Catalog__c"
	parent := storage.Record{Object: parentObject, ID: "a01000000000001"}
	independent := storage.Record{Object: parentObject, ID: "a01000000000002"}
	product := storage.Record{
		Object: "Product2", ID: "01t000000000001",
		Fields: map[string]storage.Value{"Name": storage.StringValue("Widget"), parentField: storage.IDValue(parent.ID)},
	}
	line := storage.Record{
		Object: "OpportunityLineItem", ID: "00k000000000001",
		Fields: map[string]storage.Value{"Product2Id": storage.IDValue(product.ID)},
	}
	org.Objects[parentObject] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: parentObject, KeyPrefix: "a01"},
		Records:    map[storage.ID]storage.Record{parent.ID: parent, independent.ID: independent},
	}
	products := org.Objects["Product2"]
	products.Definition.Relations = append(products.Definition.Relations, storage.Relationship{
		Field: parentField, ParentObjects: []string{parentObject}, CascadeDelete: true,
	})
	products.PutRecord(product.ID, product)
	org.Objects["Product2"] = products
	lines := org.Objects["OpportunityLineItem"]
	lines.PutRecord(line.ID, line)
	org.Objects["OpportunityLineItem"] = lines

	engine := NewEngine(&org)
	if result := engine.Delete([]storage.Record{product})[0]; result.StatusCode != "DELETE_FAILED" {
		t.Fatalf("direct product delete: %+v", result)
	}
	results := engine.Delete([]storage.Record{parent, independent})
	if !results[0].Success || !results[1].Success {
		t.Errorf("partial delete: %+v", results)
	}
	for _, record := range []storage.Record{parent, product, independent} {
		if !org.Objects[record.Object].Records[record.ID].System.IsDeleted {
			t.Errorf("%s %s still live", record.Object, record.ID)
		}
	}
	if org.Objects[line.Object].Records[line.ID].System.IsDeleted {
		t.Error("opportunity line item was deleted")
	}
}
