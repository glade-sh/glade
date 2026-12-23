package storage

import "testing"

// A declared standard field remains project-owned even if it is in every
// version of the saved describe and byte-for-byte equal to the catalog.
func TestSavedLookupCommonFieldOrigin(t *testing.T) {
	for object, field := range map[string]string{
		"CampaignMember": "HasResponded", "ProductTransfer": "ShipmentStatus", "FeedComment": "IsVerified",
		"Event": "IsGroupEvent", "WorkOrder": "StatusCategory", "ProductItem": "IsProduct2Serialized",
	} {
		t.Run(object, func(t *testing.T) {
			d := ObjectDefinition{APIName: object}
			EnsureStandardObjectFields(&d)
			stock := reloadSavedFieldDefinition(t, d)
			RecordConfiguredSavedLookupInputs(&d, []string{field})
			d = reloadSavedFieldDefinition(t, d)
			if !SavedLookupFieldIsConfigured(d, field) {
				t.Fatalf("lost explicit %s.%s", object, field)
			}
			if SavedLookupFieldIsConfigured(stock, field) {
				t.Fatalf("stock %s.%s became configured", object, field)
			}
			if SavedLookupFieldIsConfigured(d, "Id") {
				t.Fatal("generated Id became configured")
			}
		})
	}
}
