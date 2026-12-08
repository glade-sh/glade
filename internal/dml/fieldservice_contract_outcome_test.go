package dml

import (
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// R5G3-17 captures these results from partial inserts at both API endpoints.
func TestNeighborR5G3ContractLineOutcome(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = api
			for _, object := range []string{
				"Account", "Product2", "Pricebook2", "PricebookEntry", "ServiceContract",
				"ContractLineItem", "ContractLineOutcome", "RecordsetFilterCriteria", "RecordsetFilterCriteriaRule",
			} {
				storage.EnsureStandardObject(&org, object)
			}
			engine := NewEngine(&org)
			const book storage.ID = "01s000000000001"
			books := org.Objects["Pricebook2"]
			books.PutRecord(book, storage.Record{ID: book, Object: "Pricebook2", Fields: map[string]storage.Value{
				"Name": storage.StringValue("Standard Price Book"), "IsActive": storage.BooleanValue(true),
				"IsStandard": storage.BooleanValue(true),
			}})
			org.Objects["Pricebook2"] = books
			account := scopeInsert(t, &engine, "Account", map[string]storage.Value{"Name": storage.StringValue("Service customer")})
			product := scopeInsert(t, &engine, "Product2", map[string]storage.Value{
				"Name": storage.StringValue("Spring"), "IsActive": storage.BooleanValue(true),
			})
			entry := scopeInsert(t, &engine, "PricebookEntry", map[string]storage.Value{
				"Pricebook2Id": storage.IDValue(book), "Product2Id": storage.IDValue(product),
				"UnitPrice": storage.DecimalValue("1"), "IsActive": storage.BooleanValue(true),
			})
			agreement := scopeInsert(t, &engine, "ServiceContract", map[string]storage.Value{
				"Name": storage.StringValue("Service agreement"), "AccountId": storage.IDValue(account),
				"Pricebook2Id": storage.IDValue(book),
			})

			startOnly := storage.Record{Object: "ContractLineItem", Fields: map[string]storage.Value{
				"ServiceContractId": storage.IDValue(agreement), "PricebookEntryId": storage.IDValue(entry),
				"Quantity": storage.DecimalValue("1"), "UnitPrice": storage.DecimalValue("1"),
				"StartDate": storage.DateValue("2027-01-04"),
			}}
			both := startOnly.Clone()
			both.Fields["EndDate"] = storage.DateValue("2027-02-03")
			endOnly := both.Clone()
			endOnly.Fields["StartDate"] = storage.NullValue()
			parents := engine.Insert([]storage.Record{startOnly, endOnly, both})
			if !parents[0].Success || !parents[2].Success {
				t.Fatalf("valid parent setup failed: %+v", parents)
			}
			assertFieldServiceErrors(t, parents[1], Error{
				StatusCode: "FIELD_INTEGRITY_EXCEPTION", Fields: []string{"StartDate"},
				Message: "If you set an end date, you must also set a start date.",
			})

			filter := scopeInsert(t, &engine, "RecordsetFilterCriteria", map[string]storage.Value{
				"Name": storage.StringValue("Asset filter"), "SourceObject": storage.StringValue("MaintenanceWorkRule"),
				"FilteredObject": storage.StringValue("Asset"),
			})
			scopeInsert(t, &engine, "RecordsetFilterCriteriaRule", map[string]storage.Value{
				"RecordsetFilterCriteriaId": storage.IDValue(filter), "Index": storage.DecimalValue("1"),
				"CriteriaField": storage.StringValue("Asset.Status"), "Value": storage.StringValue("Installed"),
			})
			activated := engine.Update([]storage.Record{{Object: "RecordsetFilterCriteria", ID: filter, Fields: map[string]storage.Value{
				"IsActive": storage.BooleanValue(true),
			}}})
			if !activated[0].Success {
				t.Fatalf("activate filter: %+v", activated)
			}

			outcome := storage.Record{Object: "ContractLineOutcome", Fields: map[string]storage.Value{
				"Name": storage.StringValue("Service outcome"), "ContractLineItemId": storage.IDValue(parents[0].ID),
				"StartDate": storage.DateTimeValue("2027-01-04T00:00:00.000Z"), "EndDate": storage.DateTimeValue("2027-02-02T00:00:00.000Z"),
				"CaptureFrequency": storage.StringValue("Daily"), "CalculationMethod": storage.StringValue("Average"),
			}}
			assertFieldServiceErrors(t, engine.Insert([]storage.Record{outcome})[0],
				Error{
					StatusCode: "INVALID_INPUT", Fields: []string{"ContractLineItemId"},
					Message: "The selected Contract Line Item is missing this information: End Date, Asset Name",
				},
				Error{
					StatusCode: "FIELD_INTEGRITY_EXCEPTION", Fields: []string{"RecordsetFilterCriteriaId"},
					Message: "The Recordset Filter Criteria field is required.",
				},
			)
			outcome.Fields["ContractLineItemId"] = storage.IDValue(parents[2].ID)
			outcome.Fields["RecordsetFilterCriteriaId"] = storage.IDValue(filter)
			assertFieldServiceErrors(t, engine.Insert([]storage.Record{outcome})[0], Error{
				StatusCode: "FIELD_INTEGRITY_EXCEPTION", Fields: []string{"RecordsetFilterCriteriaId"},
				Message: "The filter criteria isn't available for Contract Line Outcomes. Enter a different filter criteria, or remove it.",
			})
		})
	}
}

func assertFieldServiceErrors(t *testing.T, result Result, want ...Error) {
	t.Helper()
	if result.Success || !reflect.DeepEqual(result.Errors, want) {
		t.Errorf("got success=%v errors=%+v, want errors=%+v", result.Success, result.Errors, want)
	}
}
