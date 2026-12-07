package storage

import (
	"reflect"
	"testing"
)

func TestEnsureStandardObjectKeepsRuntimeSchemaStampOnlyForNoop(t *testing.T) {
	ensured := func() OrgState {
		org := NewOrgState()
		EnsureStandardObject(&org, "PermissionSetAssignment")
		return org
	}

	org := ensured()
	org.RuntimeSchemaStamp = "trusted"
	generation := org.RuntimeGenerationID()
	schemaGeneration := org.SchemaGeneration()
	before := org.Objects["PermissionSetAssignment"].Definition.Clone()
	EnsureStandardObject(&org, "PermissionSetAssignment")
	if org.RuntimeSchemaStamp != "trusted" {
		t.Fatal("no-op EnsureStandardObject dropped the runtime schema stamp")
	}
	if org.RuntimeGenerationID() != generation || org.SchemaGeneration() != schemaGeneration {
		t.Fatal("no-op EnsureStandardObject changed the runtime schema generation")
	}
	if after := org.Objects["PermissionSetAssignment"].Definition; !reflect.DeepEqual(after, before) {
		t.Fatal("EnsureStandardObject changed a definition it reported as a no-op")
	}

	cases := []struct {
		name   string
		mutate func(*OrgState) string
	}{
		{"new object", func(org *OrgState) string { return "Lead" }},
		{"definition repair", func(org *OrgState) string {
			psa := org.Objects["PermissionSetAssignment"]
			psa.Definition = psa.Definition.Clone()
			psa.Definition.PluralLabel = ""
			org.Objects["PermissionSetAssignment"] = psa
			return "PermissionSetAssignment"
		}},
		{"field overlay refresh", func(org *OrgState) string {
			psa := org.Objects["PermissionSetAssignment"]
			psa.Definition = psa.Definition.Clone()
			psa.Definition.Metadata = map[string]string{standardFieldsOverlayMarker: "PersonAccounts"}
			org.Objects["PermissionSetAssignment"] = psa
			return "PermissionSetAssignment"
		}},
		{"record types", func(org *OrgState) string {
			psa := org.Objects["PermissionSetAssignment"]
			psa.Definition = psa.Definition.Clone()
			psa.Definition.RecordTypes = []RecordTypeInfo{{DeveloperName: "Partner", Name: "Partner", Active: true, Available: true}}
			org.Objects["PermissionSetAssignment"] = psa
			return "PermissionSetAssignment"
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			org := ensured()
			name := tc.mutate(&org)
			org.RuntimeSchemaStamp = "trusted"
			EnsureStandardObject(&org, name)
			if org.RuntimeSchemaStamp != "" {
				t.Fatalf("EnsureStandardObject(%s) kept the runtime schema stamp", name)
			}
		})
	}
}

func TestEnsureMessagingEndUserWithLowercaseOptInFieldKeepsSchemaStamp(t *testing.T) {
	const object = "MessagingEndUser"
	org := NewOrgState()
	org.APIVersion = "67.0"
	EnsureStandardObject(&org, object)
	state := org.Objects[object]
	state.Definition = state.Definition.Clone()
	field := state.Definition.Fields["IsFullyOptedIn"]
	delete(state.Definition.Fields, "IsFullyOptedIn")
	field.APIName = "isfullyoptedin"
	field.DefaultValue = ""
	field.DefaultedOnCreate = nil
	field.Nillable = nil
	state.Definition.Fields[field.APIName] = field
	org.Objects[object] = state
	EnsureStandardObject(&org, object)

	org.RuntimeSchemaStamp = "trusted"
	generation := org.SchemaGeneration()
	EnsureStandardObject(&org, object)
	if org.RuntimeSchemaStamp != "trusted" || org.SchemaGeneration() != generation {
		t.Fatal("second EnsureStandardObject invalidated the schema of the repaired definition")
	}
}

func TestMessagingEndUserOptInSchemaMatchesProductBaseline(t *testing.T) {
	org := NewOrgState()
	org.APIVersion = "67.0"
	EnsureStandardObject(&org, "MessagingEndUser")
	definition := org.Objects["MessagingEndUser"].Definition
	name, ok := ResolveFieldName(definition, "", "IsFullyOptedIn")
	if !ok {
		t.Fatal("MessagingEndUser.IsFullyOptedIn missing from the baseline schema")
	}
	field := definition.Fields[name]
	if field.DefaultValue != "" || field.DefaultedOnCreate != nil || field.Nillable != nil {
		t.Fatalf("opt-in schema changed: default %q, defaultedOnCreate %v, nillable %v", field.DefaultValue, field.DefaultedOnCreate, field.Nillable)
	}
}
