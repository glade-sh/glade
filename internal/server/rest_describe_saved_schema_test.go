package server_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
)

// Captured REST shapes replace only catalog-generated values. Saved project
// declarations must keep their own fields, types, targets and labels.

func TestRESTOutgoingEmailRelationKeepsDeclaredFields(t *testing.T) {
	org := storage.NewOrgState()
	org.EnableStandardSpreadSource()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper})
	storage.EnsureStandardObject(&org, "OutgoingEmailRelation")
	state := org.Objects["OutgoingEmailRelation"]
	state.Definition = state.Definition.Clone()
	for name, label := range map[string]string{
		"CreatedById": "Sender", "LastModifiedById": "Editor",
		"CreatedDate": "Sent On", "LastModifiedDate": "Edited On", "SystemModstamp": "Stamp",
		"OutgoingEmailId": "Email",
	} {
		field := state.Definition.Fields[name]
		field.Label = label
		state.Definition.Fields[name] = field
	}
	org.Objects["OutgoingEmailRelation"] = state
	for _, api := range []string{"62", "67"} {
		t.Run(api, func(t *testing.T) {
			var got struct {
				Fields []struct{ Name, Type, Label string }
			}
			readRESTDescribe(t, &org, api, "OutgoingEmailRelation", &got)
			types := make(map[string]string)
			for _, field := range got.Fields {
				types[field.Name] = field.Type
			}
			for _, name := range []string{"CreatedById", "LastModifiedById", "CreatedDate", "LastModifiedDate", "SystemModstamp"} {
				if _, ok := types[name]; !ok {
					t.Errorf("declared field %s omitted", name)
				}
			}
			if types["OutgoingEmailId"] != "reference" {
				t.Errorf("OutgoingEmailId type = %q, want reference", types["OutgoingEmailId"])
			}
		})
	}
}

func TestRESTFilesTargetsKeepLegacySavedList(t *testing.T) {
	for _, tc := range []struct{ object, field string }{
		{"ContentDocumentLink", "LinkedEntityId"},
		{"ContentVersion", "FirstPublishLocationId"},
	} {
		t.Run(tc.object, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper})
			storage.EnsureStandardObject(&org, tc.object)
			state := org.Objects[tc.object]
			state.Definition = state.Definition.Clone()
			// Older saved schemas carry no field-origin markers.
			delete(state.Definition.Metadata, "__glade_standard_configured_policy_fields")
			delete(state.Definition.Metadata, "__glade_standard_rest_configured_fields")
			saved := slices.Clone(state.Definition.Fields[tc.field].ReferenceTo)
			org.Objects[tc.object] = state
			var actual restDescribeFields
			readRESTDescribe(t, &org, "62", tc.object, &actual)
			var got []string
			if err := json.Unmarshal(actual.field(t, tc.field)["referenceTo"], &got); err != nil {
				t.Fatal(err)
			}
			slices.Sort(got)
			slices.Sort(saved)
			if !slices.Equal(got, saved) {
				t.Errorf("reference targets = %d, want saved %d", len(got), len(saved))
			}
		})
	}
}

func TestRESTNameTypeKeepsSavedLabelBeforeCatalogEntry(t *testing.T) {
	org := restDescribeProfileOrg(t, "P0")
	storage.EnsureStandardObject(&org, "Name")
	state := org.Objects["Name"]
	state.Definition = state.Definition.Clone()
	field := state.Definition.Fields["Type"]
	field.PicklistValuesConfigured = false
	field.PicklistValues = append([]storage.PicklistValue{{Value: "Account", Label: "Client", Active: true}}, field.PicklistValues...)
	state.Definition.Fields["Type"] = field
	org.Objects["Name"] = state
	saved := reloadRESTDescribeOrg(t, org)
	for _, api := range []string{"62", "67"} {
		t.Run(api, func(t *testing.T) {
			var actual restDescribeFields
			readRESTDescribe(t, &org, api, "Name", &actual)
			fields := importRESTDescribeFields(t, &saved, api, "Name")
			choices := fields["Type"].PicklistValues
			first := slices.IndexFunc(choices, func(choice schema.PicklistValue) bool { return choice.FullName == "Account" })
			if first < 0 || choices[first].Label != "Client" {
				t.Error("imported Name.Type lost the saved Account label")
			}
			var entries []map[string]json.RawMessage
			if err := json.Unmarshal(actual.field(t, "Type")["picklistValues"], &entries); err != nil {
				t.Fatal(err)
			}
			for _, entry := range entries {
				if string(entry["value"]) == `"Account"` {
					if got := string(entry["label"]); got != `"Client"` {
						t.Errorf("Account label = %s, want \"Client\"", got)
					}
					return
				}
			}
			t.Error("missing Account entry")
		})
	}
}

func TestRESTDescribeKeepsSavedSingleSelectOverCatalogMultiselect(t *testing.T) {
	const object = "ApptBundleConfig"
	const name = "BundleStatusesToPropagate"
	for _, api := range []string{"62", "67"} {
		t.Run(api, func(t *testing.T) {
			var native restDescribeFields
			readNativeRESTDescribe(t, "P0", api, object, &native)
			catalogType := string(native.field(t, name)["type"])
			if catalogType != `"multipicklist"` {
				t.Fatalf("native %s type = %s, want multipicklist", name, catalogType)
			}

			org := restDescribeProfileOrg(t, "P0")
			storage.EnsureStandardObject(&org, object)
			if got := org.Objects[object].Definition.Fields[name].DisplayType; got != "MULTIPICKLIST" {
				t.Fatalf("catalog %s display type = %q, want MULTIPICKLIST", name, got)
			}

			org.Objects[object] = storage.ObjectState{Definition: storage.ObjectDefinition{
				APIName: object,
				Fields: map[string]storage.Field{
					name: {
						APIName: name, Type: storage.FieldPicklist,
						PicklistValues:           []storage.PicklistValue{{Value: "Scheduled", Label: "Scheduled", Active: true}},
						PicklistValuesConfigured: true,
					},
				},
			}}
			saved := reloadRESTDescribeOrg(t, org)
			storage.EnsureStandardObject(&saved, object)
			saved = reloadRESTDescribeOrg(t, saved)
			if got := saved.Objects[object].Definition.Fields[name].DisplayType; got != "PICKLIST" {
				t.Errorf("saved %s display type = %q, want PICKLIST", name, got)
			}
			var actual restDescribeFields
			readRESTDescribe(t, &saved, api, object, &actual)
			if got := string(actual.field(t, name)["type"]); !strings.EqualFold(got, `"picklist"`) {
				t.Errorf("saved %s type = %s, want picklist", name, got)
			}
		})
	}
}

func TestRESTDescribeKeepsEditedGeneratedFieldTypesAfterReload(t *testing.T) {
	// P0 api62 and api67 default/describes.json.gz: the generated shapes are
	// multipicklist, picklist and string, respectively.
	// See g3fix_058_field_names/discovery/org.tsv:32–33 for bundle field membership
	// and standard_field_supplement/org.tsv:524,2078 for BillingCity.
	for _, tc := range []struct {
		object, name string
		fieldType    storage.FieldType
	}{
		{"ApptBundleConfig", "BundleStatusesToPropagate", storage.FieldPicklist},
		{"ApptBundleConfig", "StatusOnRemovalFromBundle", storage.FieldMultiPicklist},
		{"Account", "BillingCity", storage.FieldDate},
	} {
		t.Run(tc.object+"."+tc.name, func(t *testing.T) {
			org := restDescribeProfileOrg(t, "P0")
			storage.EnsureStandardObject(&org, tc.object)
			state := org.Objects[tc.object]
			state.Definition = state.Definition.Clone()
			field, ok := state.Definition.Fields[tc.name]
			if !ok {
				t.Fatalf("generated schema omitted %s", tc.name)
			}
			field.Type = tc.fieldType
			field.DisplayType = string(tc.fieldType)
			state.Definition.Fields[tc.name] = field
			org.Objects[tc.object] = state
			saved := reloadRESTDescribeOrg(t, org)

			for _, api := range []string{"62", "67"} {
				t.Run(api, func(t *testing.T) {
					var actual restDescribeFields
					readRESTDescribe(t, &saved, api, tc.object, &actual)
					if got, want := string(actual.field(t, tc.name)["type"]), `"`+string(tc.fieldType)+`"`; !strings.EqualFold(got, want) {
						t.Errorf("saved type = %s, want %s", got, want)
					}
				})
			}
		})
	}
}

func TestRESTFilesTargetsKeepEditedGeneratedTargetAfterReload(t *testing.T) {
	// P0 api62 default/describes.json.gz: both field rows have 151 targets.
	// Related native lookup rows: custom_platform_describe/org.tsv:1832 and
	// nulls_order_contentversion_retry/org.tsv:2.
	for _, tc := range []struct{ object, name string }{
		{"ContentDocumentLink", "LinkedEntityId"},
		{"ContentVersion", "FirstPublishLocationId"},
	} {
		t.Run(tc.object, func(t *testing.T) {
			org := restDescribeProfileOrg(t, "P0")
			storage.EnsureStandardObject(&org, tc.object)
			state := org.Objects[tc.object]
			state.Definition = state.Definition.Clone()
			field, ok := state.Definition.Fields[tc.name]
			if !ok {
				t.Fatalf("generated schema omitted %s", tc.name)
			}
			field.ReferenceTo = []string{"Account"}
			state.Definition.Fields[tc.name] = field
			org.Objects[tc.object] = state
			saved := reloadRESTDescribeOrg(t, org)

			var actual restDescribeFields
			readRESTDescribe(t, &saved, "62", tc.object, &actual)
			got := actual.field(t, tc.name)
			var targets []string
			if err := json.Unmarshal(got["referenceTo"], &targets); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(targets, []string{"Account"}) {
				t.Errorf("referenceTo has %d targets, want [Account]", len(targets))
			}
			var infos []struct{ APIName string }
			if err := json.Unmarshal(got["referenceToInfos"], &infos); err != nil {
				t.Fatal(err)
			}
			if len(infos) != 1 || infos[0].APIName != "Account" {
				t.Errorf("referenceToInfos has %d targets, want one entry for Account", len(infos))
			}
			if string(got["polymorphicForeignKey"]) != "false" {
				t.Errorf("polymorphicForeignKey = %s, want false", got["polymorphicForeignKey"])
			}
		})
	}
}
