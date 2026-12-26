package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func savedPermissionTestMachine(t *testing.T, api string) *VM {
	t.Helper()
	machine := New(nil)
	machine.EnableTestContext()
	registerAll(t, machine, []Class{{Name: "Ordinary", APIVersion: api}, {Name: "SavedTest", APIVersion: api, IsTest: true}})
	machine.currentMethod = Method{APIVersion: api}
	machine.currentClass = "SavedTest"
	return machine
}

// NATIVE an ordinary class sees the token as a test class does
// internal/apextest/testdata/conformance/permission_fields_by_shape/ordinary-class.tsv tok2 50.0
func TestPermissionTokenDescribeCacheIsolatesSavedRoutes(t *testing.T) {
	const field = "PermissionsAcceptInboundBundling"
	stock := storage.Field{APIName: field, Label: "Accept Inbound Bundling", Type: storage.FieldBoolean, Accessible: storage.BoolFlag(true)}
	checkbox := storage.Field{APIName: field, Label: "Configured Bundling", Type: storage.FieldBoolean, Nillable: storage.BoolFlag(true), Accessible: storage.BoolFlag(true)}
	text := storage.Field{APIName: field, Label: "Configured Bundling", Type: storage.FieldString, DisplayType: "STRING"}
	for _, tc := range []struct {
		name, object string
		declared     storage.Field
		configured   bool
		classes      []string
	}{
		{"OrdinaryFirst", "PermissionSet", stock, false, []string{"Ordinary", "SavedTest"}},
		{"SavedTestFirst", "PermissionSet", stock, false, []string{"SavedTest", "Ordinary"}},
		{"ConfiguredString", "PermissionSet", text, true, []string{"SavedTest"}},
		{"ConfiguredProfile", "Profile", checkbox, true, []string{"SavedTest"}},
		{"ConfiguredPermissionSet", "PermissionSet", checkbox, true, []string{"SavedTest"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper})
			storage.EnsureDeterministicPlatformData(&org)
			object := org.Objects[tc.object]
			object.Definition.Metadata = nil // Legacy schema without a provenance snapshot.
			object.Definition.Fields[field] = tc.declared
			org.Objects[tc.object] = object
			machine := savedPermissionTestMachine(t, "50.0")
			machine.SetOrg(&org)
			fields := machine.describeSObjectValue(tc.object, object.Definition).Fields["fields"].Fields["map"].currentMapKeySet()
			if _, present := fields.Coll.GetMap()[mapKey(String(field))]; present != tc.configured {
				t.Errorf("describe map contains %s = %t, want %t", field, present, tc.configured)
			}
			for _, class := range tc.classes {
				machine.currentClass = class
				value, err := machine.describeFieldValue(tc.object, field)
				if err != nil {
					t.Fatal(err)
				}
				want := map[string]Value{"localName": String(field), "byteLength": Int(0), "accessible": Bool(tc.configured)}
				if tc.declared.Type == storage.FieldString {
					want = map[string]Value{"type": schemaDisplayTypeValue("STRING")}
				} else if tc.configured {
					want["nillable"] = Bool(true)
				}
				for facet, expected := range want {
					if got := value.Fields[facet]; got.Kind != expected.Kind || !got.Equal(expected) {
						t.Errorf("%s %s = %v, want %v", class, facet, got, expected)
					}
				}
			}
			if tc.configured {
				machine.currentMethod.APIVersion = "62.0"
				machine.dynamicSOQLBindRoute = "Database.query"
				if _, err := machine.executeSOQLQuery("SELECT "+field+" FROM "+tc.object+" LIMIT 1", &Result{}); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
	t.Run("WithoutOrg", func(t *testing.T) {
		machine := savedPermissionTestMachine(t, "68.0")
		value, err := machine.describeFieldValue("Profile", "PermissionsApiEnabled")
		if err != nil || value.Fields["name"].Text != "PermissionsApiEnabled" {
			t.Fatalf("known field = %q, err = %v", value.Fields["name"].Text, err)
		}
		_, err = machine.describeFieldValue("Profile", "PermissionsUnknownProbe")
		if err == nil || err.Error() != "Schema field describe unknown field Profile.PermissionsUnknownProbe" {
			t.Errorf("unknown field error = %v", err)
		}
	})
}

func TestDeveloperPermissionInventoryWithLegacyMetadata(t *testing.T) {
	const headless = "PermissionsHeadlessPlatformInteractions"
	t.Log("NATIVE InventoryDefault.observe internal/apextest/testdata/conformance/g2p_permission_inventory/org.tsv:87 istest 67.0")
	for _, name := range []string{"Profile", "PermissionSet"} {
		for _, variant := range []string{"stock", "configured"} {
			t.Run(name+"/"+variant, func(t *testing.T) {
				org := storage.NewOrgState()
				storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper})
				storage.EnsureDeterministicPlatformData(&org)
				object := org.Objects[name]
				object.Definition.Metadata = nil
				stock, found := storage.CapturedApexDescribeField(name, headless)
				if !found {
					_, stock, found = storage.ResolveFieldDefinition(storage.ObjectDefinition{Fields: storage.StandardAPI68DescribeFields("P0", name, true)}, "", headless)
				}
				if !found || stock.Type != storage.FieldBoolean {
					t.Fatal("missing stock checkbox metadata")
				}
				if variant == "configured" {
					stock.Label = "Configured Headless Interactions"
				}
				object.Definition.Fields[headless] = stock
				org.Objects[name] = object
				machine := savedPermissionTestMachine(t, "67.0")
				machine.SetOrg(&org)
				fields := machine.describeSObjectValue(name, object.Definition).Fields["fields"].Fields["map"].currentMapKeySet()
				if _, present := fields.Coll.GetMap()[mapKey(String(headless))]; present != (variant == "configured") {
					t.Errorf("%s membership = %t for %s metadata", headless, present, variant)
				}
				if _, present := fields.Coll.GetMap()[mapKey(String(bundlingPermissionField))]; !present {
					t.Errorf("API 67 inventory omits %s", bundlingPermissionField)
				}
			})
		}
	}
}
