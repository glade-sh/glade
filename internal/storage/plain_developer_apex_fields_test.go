package storage

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSavedFieldInventoryProjectProvenance(t *testing.T) {
	// The field inventory always includes Id and excludes Category on the
	// unconfigured org. A captured org shape can explicitly supply Category.
	d := ObjectDefinition{APIName: "TimeSheetEntry"}
	RecordConfiguredSavedLookupInputs(&d, []string{"Id", "Custom__c", "Category", "category"})
	if got := d.Metadata[configuredSavedLookupInputs]; got != ",category," {
		t.Fatalf("configured fields = %q, want Category only", got)
	}
	loaded := reloadSavedFieldDefinition(t, d)
	if !SavedLookupFieldIsConfigured(loaded, "Category") || SavedLookupFieldIsConfigured(loaded, "ReferenceRecordId") {
		t.Fatal("persisted declared field or its undeclared control has incorrect provenance")
	}
	for _, control := range []ObjectDefinition{
		{APIName: "NoCapturedFieldInventory"},
		{APIName: "Account"},
		{APIName: "TimeSheetEntry", Metadata: map[string]string{standardConfiguredPolicyFields: "Category"}},
	} {
		field := "Category"
		if control.APIName == "Account" {
			field = "Id"
		}
		RecordConfiguredSavedLookupInputs(&control, []string{field})
		if _, added := control.Metadata[configuredSavedLookupInputs]; added {
			t.Errorf("%s.%s unexpectedly received saved field provenance", control.APIName, field)
		}
	}
}

func TestSavedFieldInventoryRecordTypeFixtureProvenance(t *testing.T) {
	for _, declared := range [][]string{nil, {"IsPersonType"}} {
		configured := len(declared) != 0
		org := NewOrgState()
		if configured {
			org.Objects["RecordType"] = ObjectState{Definition: ObjectDefinition{
				APIName: "RecordType", Fields: map[string]Field{"IsPersonType": {APIName: "IsPersonType", Type: FieldBoolean}},
			}}
		}
		ensureRecordTypeObject(&org)
		ensureRecordTypeObject(&org)
		d := org.Objects["RecordType"].Definition
		EnsureStandardObjectFields(&d)
		if _, marked := d.Metadata[configuredRecordTypePersonField]; marked || !StandardFieldPolicyPreservesConfiguredField(d, "IsPersonType") {
			t.Fatal("the shared fixture changed the historical RecordType field policy")
		}
		RecordConfiguredSavedLookupInputs(&d, declared)
		loaded := reloadSavedFieldDefinition(t, d)
		if got := SavedLookupFieldIsConfigured(loaded, "IsPersonType"); got != configured {
			t.Errorf("persisted RecordType.IsPersonType configured = %t, want %t", got, configured)
		}
	}
	for _, control := range []struct {
		fields      string
		personField string
		want        bool
	}{
		{"Name,IsPersonType", "", true},
		{"Name,DeveloperName,NamespacePrefix,SobjectType,IsActive,IsPersonType,Description", "false", false},
		{"Name,DeveloperName,NamespacePrefix,SobjectType,IsActive,IsPersonType,Description", "", true},
	} {
		org := NewOrgState()
		ensureRecordTypeObject(&org)
		d := ObjectDefinition{APIName: "RecordType", Metadata: map[string]string{standardConfiguredPolicyFields: control.fields}}
		if control.personField != "" {
			d.Metadata[configuredRecordTypePersonField] = control.personField
		}
		d.Fields = map[string]Field{}
		for _, name := range strings.Split(control.fields, ",") {
			d.Fields[name] = org.Objects["RecordType"].Definition.Fields[name]
		}
		org.Objects["RecordType"] = ObjectState{Definition: reloadSavedFieldDefinition(t, d)}
		ensureRecordTypeObject(&org)
		if got := SavedLookupFieldIsConfigured(org.Objects["RecordType"].Definition, "IsPersonType"); got != control.want {
			t.Errorf("snapshot %q, person field provenance %q: configured = %t, want %t", control.fields, control.personField, got, control.want)
		}
	}
}

func reloadSavedFieldDefinition(t *testing.T, d ObjectDefinition) ObjectDefinition {
	t.Helper()
	raw, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	var loaded ObjectDefinition
	if err := json.Unmarshal(raw, &loaded); err != nil {
		t.Fatal(err)
	}
	return loaded
}

func TestRecordTypeConfiguredSeedFieldsSurviveRefresh(t *testing.T) {
	d := ObjectDefinition{APIName: "RecordType", Fields: map[string]Field{}}
	for _, name := range []string{"Name", "DeveloperName", "NamespacePrefix", "SobjectType", "Description"} {
		d.Fields[name] = Field{APIName: name, Type: FieldString}
	}
	d.Fields["IsActive"] = Field{APIName: "IsActive", Type: FieldBoolean}
	d.Fields["IsPersonType"] = Field{APIName: "IsPersonType", Type: FieldBoolean, Label: "Account family"}
	EnsureStandardObjectFields(&d)
	EnsureStandardObjectFieldsForFeatures(&d, []string{"PersonAccounts"})
	if got := d.Fields["IsPersonType"].Label; got != "Account family" {
		t.Fatalf("configured label after refresh = %q", got)
	}
}
