package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestStandardPicklistValuesNativeCatalogAndOverlayRoutes(t *testing.T) {
	for _, api := range []string{"62", "67"} {
		data, err := os.ReadFile(filepath.Join("..", "apextest", "testdata", "conformance", "standard_picklist_values", "native", "api"+api, "org.tsv"))
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
			row := strings.SplitN(line, "\t", 4)
			if len(row) != 4 {
				t.Fatal("invalid native row")
			}
			if row[1] != "anonymous" {
				continue
			}
			object, field := "", ""
			switch row[2] {
			case "opportunity":
				object, field = "Opportunity", "Type"
			case "lead":
				object, field = "Lead", "LeadSource"
			case "account":
				object, field = "Account", "Industry"
			default:
				continue
			}
			var want struct {
				Entries    [][]any `json:"entries"`
				Restricted bool    `json:"restricted"`
			}
			if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
				t.Fatal(err)
			}
			if len(want.Entries) == 0 {
				t.Fatal("empty native list")
			}
			routes := []string{"catalog", "packedDescribe", "bareOverlay", "persistedOverlay", "deterministicSeed"}
			for _, route := range routes {
				t.Run(api+"/"+object+"."+field+"/"+route, func(t *testing.T) {
					entry, ok := standardObjectCatalogEntryForName(object)
					if !ok {
						t.Fatal("missing standard catalog entry")
					}
					got := entry.Definition.Fields[field]
					if route == "packedDescribe" {
						packed, found, err := lookupStandardDescribeCatalogV2(object)
						if err != nil || !found {
							t.Fatalf("missing packed describe: %v", err)
						}
						fieldFound := false
						for _, candidate := range packed.Fields {
							if candidate.Name == field {
								got = describeField(candidate)
								fieldFound = true
							}
						}
						if !fieldFound {
							t.Fatal("missing packed field: " + field)
						}
					}
					if route == "deterministicSeed" {
						org := NewOrgState()
						EnsureDeterministicPlatformData(&org)
						EnsureStandardObject(&org, object)
						got = org.Objects[object].Definition.Fields[field]
					}
					if route == "bareOverlay" || route == "persistedOverlay" {
						definition := ObjectDefinition{APIName: object}
						EnsureStandardObjectFields(&definition)
						if route == "persistedOverlay" {
							existing := definition.Fields[field]
							existing.PicklistValues = nil
							existing.PicklistValuesConfigured = false
							definition.Fields[field] = existing
							if !RefreshStandardObjectFieldOverlay(&definition) {
								t.Fatal("stale persisted picklist was not repaired")
							}
						}
						got = definition.Fields[field]
					}
					entries := make([][]any, 0, len(got.PicklistValues))
					for _, value := range got.PicklistValues {
						entries = append(entries, []any{value.Value, value.Label, value.Active, value.Default})
					}
					if !reflect.DeepEqual(entries, want.Entries) || got.RestrictedPicklist != want.Restricted {
						t.Errorf("native=%v restricted=%v; Glade=%v restricted=%v", want.Entries, want.Restricted, entries, got.RestrictedPicklist)
					}
				})
			}
		}
	}
}

func TestAccountIndustryLegacySnapshotPreservesConfiguredValues(t *testing.T) {
	// Older importers could persist the configured entries without a
	// picklistValuesConfigured marker, even when they matched the old seed.
	const snapshot = `{
		"apiName": "Account",
		"fields": {
			"Industry": {
				"apiName": "Industry",
				"type": "picklist",
				"picklistValues": [
					{"value": "Technology", "label": "Technology", "active": true},
					{"value": "Finance", "label": "Finance", "active": true},
					{"value": "Healthcare", "label": "Healthcare", "active": true}
				]
			}
		}
	}`
	var imported ObjectDefinition
	if err := json.Unmarshal([]byte(snapshot), &imported); err != nil {
		t.Fatal(err)
	}
	want := imported.Fields["Industry"].PicklistValues

	t.Run("overlay", func(t *testing.T) {
		definition := imported.Clone()
		EnsureStandardObjectFields(&definition)
		if got := definition.Fields["Industry"].PicklistValues; !reflect.DeepEqual(got, want) {
			t.Errorf("Industry entries = %v, want %v", got, want)
		}
	})

	t.Run("refresh", func(t *testing.T) {
		definition := ObjectDefinition{APIName: "Account"}
		EnsureStandardObjectFields(&definition)
		definition.Fields["Industry"] = imported.Clone().Fields["Industry"]
		delete(definition.Fields, "DunsNumber")
		if !RefreshStandardObjectFieldOverlay(&definition) {
			t.Fatal("stale overlay was not refreshed")
		}
		if got := definition.Fields["Industry"].PicklistValues; !reflect.DeepEqual(got, want) {
			t.Errorf("Industry entries = %v, want %v", got, want)
		}
	})
}
