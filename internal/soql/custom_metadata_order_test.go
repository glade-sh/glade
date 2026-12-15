package soql

import (
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Native rows (docs/native-evidence/share_mdt_native_fixtures): ORDER BY
// MasterLabel and Label on a custom metadata type keep the default order.
// DeveloperName, custom fields and every other object order as before.
func TestCustomMetadataOrderDropsOnlyLabelSpecs(t *testing.T) {
	mdt := storage.ObjectDefinition{APIName: "Synth__mdt"}
	other := storage.ObjectDefinition{APIName: "Synth__c"}
	order := []OrderSpec{{Field: "MasterLabel", Desc: true}, {Field: "label"}, {Field: "DeveloperName", Desc: true}, {Field: "Val__c"}}
	if got, want := customMetadataOrder(mdt, order), []OrderSpec{{Field: "DeveloperName", Desc: true}, {Field: "Val__c"}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("custom metadata order = %+v, want %+v", got, want)
	}
	if got := customMetadataOrder(other, order); !reflect.DeepEqual(got, order) {
		t.Fatalf("ordinary object order changed: %+v", got)
	}
	only := []OrderSpec{{Field: "DeveloperName"}}
	if got := customMetadataOrder(mdt, only); !reflect.DeepEqual(got, only) {
		t.Fatalf("DeveloperName order changed: %+v", got)
	}
	if got := customMetadataOrder(mdt, nil); got != nil {
		t.Fatalf("empty order changed: %+v", got)
	}
}

func TestCustomMetadataIgnoredLabelsPreserveDeveloperNameOrder(t *testing.T) {
	org := storage.NewOrgState()
	org.Objects["Synth__mdt"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "Synth__mdt"},
		Records: map[storage.ID]storage.Record{
			"a01000000000001": {ID: "a01000000000001", Fields: map[string]storage.Value{"DeveloperName": storage.StringValue("amber")}},
			"a01000000000002": {ID: "a01000000000002", Fields: map[string]storage.Value{"DeveloperName": storage.StringValue("Birch")}},
		},
	}
	for _, tc := range []struct {
		order string
		want  []string
	}{
		{"", []string{"Birch", "amber"}},
		{" ORDER BY Label ASC", []string{"Birch", "amber"}},
		{" ORDER BY Label DESC", []string{"Birch", "amber"}},
		{" ORDER BY MasterLabel ASC", []string{"Birch", "amber"}},
		{" ORDER BY MasterLabel DESC", []string{"Birch", "amber"}},
		{" ORDER BY Label, MasterLabel DESC", []string{"Birch", "amber"}},
		{" ORDER BY MasterLabel DESC, DeveloperName ASC", []string{"amber", "Birch"}},
	} {
		query := "SELECT DeveloperName FROM Synth__mdt" + tc.order
		result, err := ParseAndExecute(org, query)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, record := range result.Records {
			got = append(got, record.Fields["DeveloperName"].String)
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s = %v, want %v", query, got, tc.want)
		}
	}
}
