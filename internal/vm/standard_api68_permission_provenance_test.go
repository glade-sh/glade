package vm

import (
	"maps"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// A schema imported without a provenance snapshot cannot prove that a
// permission field is a generated baseline member, so describe keeps it.
func TestAPI68PermissionInventoryKeepsUnrecordedSchemaFields(t *testing.T) {
	checkPermissionInventoryKeepsUnrecordedSchemaFields(t, "68.0", "permissionsaccesssubscriber")
}

func TestDeveloperPermissionInventoryKeepsUnrecordedSchemaFields(t *testing.T) {
	for _, api := range []string{"51.0", "66.0"} {
		t.Run(api, func(t *testing.T) {
			checkPermissionInventoryKeepsUnrecordedSchemaFields(t, api, "permissionsactivateorder")
		})
	}
}

func checkPermissionInventoryKeepsUnrecordedSchemaFields(t *testing.T, api, capturedField string) {
	t.Helper()
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper})
	storage.EnsureDeterministicPlatformData(&org)
	profile := org.Objects["Profile"]
	profile.Definition.Metadata = maps.Clone(profile.Definition.Metadata)
	delete(profile.Definition.Metadata, "__glade_standard_configured_policy_fields")
	profile.Definition.Fields = maps.Clone(profile.Definition.Fields)
	profile.Definition.Fields["PermissionsDebugApex"] = storage.Field{APIName: "PermissionsDebugApex", Type: storage.FieldBoolean}
	org.Objects["Profile"] = profile
	body, err := CompileAnonymousWithOptions(`
		System.assert(Schema.SObjectType.Profile.fields.getMap().containsKey('permissionsdebugapex'), 'imported field hidden');
		System.assert(Schema.SObjectType.Profile.fields.getMap().containsKey('`+capturedField+`'), 'captured field hidden');
	`, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	anonymous := New(nil)
	anonymous.SetOrg(&org)
	if _, err := anonymous.Execute(body); err != nil {
		t.Errorf("anonymous describe: %v", err)
	}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	if err := machine.RegisterClass(Class{
		Name:   "PermissionInventoryProbe",
		IsTest: true,
		Methods: map[string]Method{
			"probe": {
				Name: "PermissionInventoryProbe.probe", ClassName: "PermissionInventoryProbe",
				IsStatic: true, APIVersion: api, Program: body,
			},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := machine.CallStatic("PermissionInventoryProbe.probe", nil); err != nil {
		t.Fatal(err)
	}
}
