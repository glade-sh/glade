package server_test

import (
	"encoding/json"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The P0 and P1 REST archives include literal null for independent picklist
// validity at both source APIs. PU records the same facet for Name.Type.
func TestRESTIndependentPicklistFacetsNativeConformance(t *testing.T) {
	for _, tc := range []struct{ profile, object, field string }{
		{"P0", "Name", "Type"},
		{"P0", "ListView", "SobjectType"},
		{"P0", "RecordType", "SobjectType"},
		{"P0", "Account", "Type"},
		{"P0", "RecentlyViewed", "Type"},
		{"P0", "FieldPermissions", "SobjectType"},
		{"P0", "Case", "Origin"},
		{"P0", "Case", "Status"},
		{"P0", "Contact", "LeadSource"},
		{"P0", "Lead", "Status"},
		{"P0", "Opportunity", "StageName"},
		{"P0", "Task", "Status"},
		{"P1", "ListView", "SobjectType"},
		{"P1", "RecordType", "SobjectType"},
		{"PU", "Name", "Type"},
	} {
		t.Run(tc.profile+"/"+tc.object+"."+tc.field, func(t *testing.T) {
			org := restDescribeProfileOrg(t, tc.profile)
			storage.EnsureStandardObject(&org, tc.object)
			// Materialize the captured Account entry where the cold
			// catalog lacks the entity choices. These rows exercise
			// the REST facets of entries already in the definition.
			switch tc.object {
			case "ListView", "RecentlyViewed", "FieldPermissions":
				state := org.Objects[tc.object]
				field := state.Definition.Fields[tc.field]
				if len(field.PicklistValues) == 0 {
					entry := storage.PicklistValue{Value: "Account", Active: true}
					if tc.object == "FieldPermissions" {
						entry.Label = "Account"
					}
					field.PicklistValues = []storage.PicklistValue{entry}
					state.Definition = state.Definition.Clone()
					state.Definition.Fields[tc.field] = field
					org.Objects[tc.object] = state
				}
			}
			for _, api := range []string{"62", "67"} {
				t.Run(api, func(t *testing.T) {
					var actual restDescribeFields
					readRESTDescribe(t, &org, api, tc.object, &actual)
					var entries []map[string]json.RawMessage
					if err := json.Unmarshal(actual.field(t, tc.field)["picklistValues"], &entries); err != nil || len(entries) == 0 {
						t.Fatalf("missing picklist entries: %v", err)
					}
					for _, entry := range entries {
						if got := string(entry["validFor"]); got != "null" {
							t.Errorf("validFor = %q for %s, want null", got, entry["value"])
							break
						}
					}
					if tc.profile == "P0" && tc.object == "Name" {
						found := false
						for _, entry := range entries {
							if string(entry["value"]) == `"Account"` {
								found = true
								if got := string(entry["label"]); got != "null" {
									t.Errorf("Account label = %q, want null", got)
								}
							}
						}
						if !found {
							t.Error("missing Account entry")
						}
					}
				})
			}
		})
	}
}
