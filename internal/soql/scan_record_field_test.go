package soql

import (
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestScanRecordFieldMatchesRecordValue(t *testing.T) {
	org := storage.NewOrgState()
	org.Namespace = "pkg"
	definition := storage.ObjectDefinition{APIName: "Account", Fields: map[string]storage.Field{
		"Name":          {Type: storage.FieldString},
		"IsPartner":     {Type: storage.FieldBoolean},
		"pkg__Link__c":  {Type: storage.FieldReference},
		"Score__c":      {Type: storage.FieldInteger},
		"pkg__Score__c": {Type: storage.FieldCalculated, Formula: "7"},
	}}
	contact := storage.ObjectDefinition{APIName: "Contact", Fields: map[string]storage.Field{
		"Name":      {Type: storage.FieldString},
		"AccountId": {APIName: "AccountId", Type: storage.FieldReference, ReferenceTo: []string{"Account"}},
	}}
	aliasedID := storage.ObjectDefinition{APIName: "Account", Fields: map[string]storage.Field{
		"id": {Type: storage.FieldInteger},
		"Id": {Type: storage.FieldCalculated, Formula: "7"},
	}}
	accountID := storage.ID("001000000000001")
	org.Objects["Account"] = storage.ObjectState{Definition: definition, Records: map[storage.ID]storage.Record{
		accountID: {ID: accountID, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Parent")}},
	}}
	org.Objects["Contact"] = storage.ObjectState{Definition: contact}
	for _, tc := range []struct {
		name    string
		field   string
		schema  storage.ObjectDefinition
		record  storage.Record
		planned bool
	}{
		{"qualified mixed case", "Account.nAmE", definition, storage.Record{
			Fields: map[string]storage.Value{"NAME": storage.StringValue("Legacy")},
		}, true},
		{"explicit null beats storage", "Name", definition, storage.Record{
			Fields:        map[string]storage.Value{"Name": storage.StringValue("Legacy")},
			ExplicitNulls: map[string]bool{"name": true},
		}, true},
		{"id beats storage", "iD", definition, storage.Record{
			ID:     accountID,
			Fields: map[string]storage.Value{"Id": storage.StringValue("Ignored")},
		}, true},
		{"id alias resolves calculated field", "pkg__id", aliasedID, storage.Record{
			Fields: map[string]storage.Value{"id": storage.IntegerValue(2)},
		}, false},
		{"namespace preference and reference coercion", "Link__c", definition, storage.Record{
			Fields: map[string]storage.Value{"PKG__LINK__C": storage.StringValue(string(accountID)), "Link__c": storage.StringValue("Other")},
		}, true},
		{"legacy unqualified reference", "Link__c", definition, storage.Record{
			Fields: map[string]storage.Value{"Link__c": storage.StringValue(string(accountID))},
		}, true},
		{"missing account flag", "IsPartner", definition, storage.Record{Object: "Account"}, true},
		{"formula namespace shadow", "foreign__Score__c", definition, storage.Record{
			Fields: map[string]storage.Value{"Score__c": storage.IntegerValue(2)},
		}, false},
		{"missing synthesized name", "Name", contact, storage.Record{Object: "Contact", Fields: map[string]storage.Value{
			"FirstName": storage.StringValue("A"), "LastName": storage.StringValue("B"),
		}}, true},
		{"relationship", "Account.Name", contact, storage.Record{Object: "Contact", Fields: map[string]storage.Value{
			"AccountId": storage.IDValue(accountID),
		}}, false},
		{"system field", "OwnerId", definition, storage.Record{System: storage.SystemFields{OwnerID: accountID}}, false},
		{"empty namespace becomes null", "NamespacePrefix", storage.ObjectDefinition{}, storage.Record{
			Fields: map[string]storage.Value{"NamespacePrefix": storage.StringValue(" ")},
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var cache scanFieldCache
			for _, path := range []string{tc.field, "Id", "Name", tc.field} {
				plan := cache.lookup(org, tc.schema, path)
				if path == tc.field && (plan.name != "") != tc.planned {
					t.Fatalf("planned %q = %t, want %t", path, plan.name != "", tc.planned)
				}
				got, gotOK := plan.value(org, tc.schema, tc.record, path)
				want, wantOK := recordValue(org, tc.schema, tc.record, path)
				if gotOK != wantOK || !reflect.DeepEqual(got, want) {
					t.Fatalf("%q = (%#v, %t), want (%#v, %t)", path, got, gotOK, want, wantOK)
				}
			}
		})
	}
}

func TestScanRecordFieldLeavesAmbiguousSchemaUnplanned(t *testing.T) {
	definition := storage.ObjectDefinition{Fields: map[string]storage.Field{
		"NAME": {Type: storage.FieldString},
		"Name": {Type: storage.FieldInteger},
	}}
	if plan := prepareScanRecordField(storage.NewOrgState(), definition, "name"); plan.name != "" {
		t.Fatalf("ambiguous field was resolved to %q", plan.name)
	}
}
