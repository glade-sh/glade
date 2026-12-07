package project_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSetupAdviceFieldMetadataNativeCatalogRoutes(t *testing.T) {
	data, err := os.ReadFile("org_setup_field_metadata.json")
	if err != nil {
		t.Fatal(err)
	}
	var features map[string]map[string][]string
	if err := json.Unmarshal(data, &features); err != nil {
		t.Fatal(err)
	}
	if len(features) != 2 {
		t.Fatalf("feature metadata count=%d", len(features))
	}
	nameSettings := map[string]string{"MiddleName": "MiddleNameEnabled", "Suffix": "NameSuffixEnabled"}
	for feature, objects := range features {
		for object, fields := range objects {
			t.Run(feature+"/"+object, func(t *testing.T) {
				definition := func(features ...string) storage.ObjectDefinition {
					def := storage.ObjectDefinition{APIName: object}
					// Keep the independent address-picklist gate enabled on both sides.
					storage.EnsureStandardObjectFieldsForFeatures(&def, append([]string{"StateAndCountryPicklist"}, features...))
					return def
				}
				base, enabled := definition(), definition(feature)
				for _, field := range fields {
					fieldBase, fieldEnabled := base, enabled
					if setting := nameSettings[field]; feature == "PersonAccounts" && object == "Account" && setting != "" {
						// Salesforce requires the corresponding name setting in
						// addition to Person Accounts. Toggle the feature while
						// holding that setting fixed, as for address picklists.
						if _, exists := storage.ResolveFieldName(enabled, "", field); exists {
							t.Errorf("%s.%s unexpectedly exposed without %s", object, field, setting)
						}
						fieldBase, fieldEnabled = definition(setting), definition(feature, setting)
					}
					_, without := storage.ResolveFieldName(fieldBase, "", field)
					_, with := storage.ResolveFieldName(fieldEnabled, "", field)
					if without || !with {
						t.Errorf("%s.%s metadata differs from the native-backed catalog: disabled=%v enabled=%v", object, field, without, with)
					}
				}
			})
		}
	}
}
