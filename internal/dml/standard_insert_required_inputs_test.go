package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// missingAppDefinition in user-app-required-definition/org.tsv records both
// errors from the same partial insert, in this order, at API 62 and 67.
func TestUserAppInfoMissingDefinitionErrors(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "User")
	storage.EnsureStandardObject(&org, "UserAppInfo")
	const actor = "005000000000001"
	users := org.Objects["User"]
	users.PutRecord(actor, storage.Record{ID: actor, Object: "User"})
	org.Objects["User"] = users

	engine := NewEngine(&org)
	result := engine.Insert([]storage.Record{{Object: "UserAppInfo", Fields: map[string]storage.Value{
		"UserId": storage.IDValue(actor), "FormFactor": storage.StringValue("Large"),
	}}})[0]
	assertSalesforceRowErrors(t, result, []Error{
		{StatusCode: "MISSING_ARGUMENT", Message: "The AppDefinition ID is not specified.", Fields: []string{"AppDefinitionId"}},
		{StatusCode: "INVALID_ARGUMENT_TYPE", Message: "The app ID value null isn't an app's ID.", Fields: []string{"AppDefinitionId"}},
	})
}

// location-visitor-address-validation/org.tsv, addressBelongsToDifferentLocation.
func TestLocationInsertRejectsAnotherLocationsVisitorAddress(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Location")
	storage.EnsureStandardObject(&org, "Address")
	locations, addresses := org.Objects["Location"], org.Objects["Address"]
	locationID := storage.ID(locations.Definition.KeyPrefix + "000000000001")
	addressID := storage.ID(addresses.Definition.KeyPrefix + "000000000001")
	locations.PutRecord(locationID, storage.Record{Object: "Location", ID: locationID, Fields: map[string]storage.Value{
		"Name": storage.StringValue("Existing location"), "VisitorAddressId": storage.IDValue(addressID),
	}})
	addresses.PutRecord(addressID, storage.Record{Object: "Address", ID: addressID, Fields: map[string]storage.Value{
		"ParentId": storage.IDValue(locationID), "Street": storage.StringValue("Synthetic Street"),
	}})
	org.Objects["Location"], org.Objects["Address"] = locations, addresses

	engine := NewEngine(&org)
	result := engine.Insert([]storage.Record{{Object: "Location", Fields: map[string]storage.Value{
		"Name": storage.StringValue("Other location"), "VisitorAddressId": storage.IDValue(addressID),
	}}})[0]
	assertSalesforceRowErrors(t, result, []Error{{
		StatusCode: "INVALID_INPUT", Message: "The visitor address's parent must match this location.",
	}})
}

// l1_payment_transactions/org.tsv records both partial insert errors at
// API 62 and 67. finance_entity_inactive.apex includes the successful control.
func TestFinanceTransactionReferenceTypePrecedence(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = api
			storage.EnsureStandardObject(&org, "FinanceTransaction")
			engine := NewEngine(&org)
			engine.FlowFaultInTest = func() bool { return true }
			insert := func(fields map[string]storage.Value) Result {
				return engine.Insert([]storage.Record{{Object: "FinanceTransaction", Fields: fields}})[0]
			}
			assertSalesforceRowErrors(t, insert(nil), []Error{{
				StatusCode: "REQUIRED_FIELD_MISSING", Message: "These required fields must be completed: Reference Entity Type",
			}})
			assertSalesforceRowErrors(t, insert(map[string]storage.Value{"ReferenceEntityType": storage.StringValue("Order")}), []Error{{
				StatusCode: "FIELD_INTEGRITY_EXCEPTION", Message: "Inactive picklist value: Order", Fields: []string{"ReferenceEntityType"},
			}})
			date := storage.DateTimeValue("2024-01-01T00:00:00.000Z")
			result := insert(map[string]storage.Value{
				"ReferenceEntityType": storage.StringValue("Other"), "TotalAmountWithTax": storage.DecimalValue("1"),
				"TransactionDate": date, "EffectiveDate": date,
			})
			if !result.Success {
				t.Fatalf("insert with active reference type: %+v", result)
			}
		})
	}
}
