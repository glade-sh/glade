package soql

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The labels and the answers of LIKE are those of picklist_like/org.tsv: Alpha is
// labelled Zoo, Beta Bee, Gamma Ant, and the inactive Old Former. Free has no
// entry.
func TestLikeOnAPicklistComparesTheLabel(t *testing.T) {
	org := storage.NewOrgState()
	pick := func(name string, kind storage.FieldType, labels ...string) storage.Field {
		field := storage.Field{APIName: name, Type: kind}
		for i := 0; i < len(labels); i += 2 {
			field.PicklistValues = append(field.PicklistValues, storage.PicklistValue{Value: labels[i], Label: labels[i+1], Active: true})
		}
		return field
	}
	id := storage.Field{APIName: "Id", Type: storage.FieldID}
	item := storage.ObjectDefinition{APIName: "Item__c", KeyPrefix: "a01", Fields: map[string]storage.Field{
		"Id": id, "Name": {APIName: "Name", Type: storage.FieldString},
		"Pck__c": pick("Pck__c", storage.FieldPicklist, "Alpha", "Zoo", "Beta", "Bee", "Gamma", "Ant"),
		"Type":   pick("Type", storage.FieldPicklist, "Alpha", "Zoo"),
		"Txt__c": {APIName: "Txt__c", Type: storage.FieldString},
		"Up__c":  {APIName: "Up__c", Type: storage.FieldReference, ReferenceTo: []string{"Item__c"}, RelationshipName: "Up__r"},
	}}
	retired := item.Fields["Pck__c"]
	retired.PicklistValues = append(retired.PicklistValues, storage.PicklistValue{Value: "Old", Label: "Former"})
	item.Fields["Pck__c"] = retired
	records := map[storage.ID]storage.Record{}
	for i, value := range []string{"Alpha", "Beta", "Gamma", "", "Old", "Free"} {
		key := storage.ID("a0100000000000" + string(rune('1'+i)))
		fields := map[string]storage.Value{"Name": storage.StringValue("r" + string(rune('1'+i)))}
		if value != "" {
			fields["Pck__c"], fields["Txt__c"], fields["Type"] = storage.StringValue(value), storage.StringValue(value), storage.StringValue(value)
		}
		if i == 3 {
			fields["Up__c"] = storage.IDValue("a01000000000001")
		}
		records[key] = storage.Record{ID: key, Object: "Item__c", Fields: fields}
	}
	org.Objects["Item__c"] = storage.ObjectState{Definition: item, Records: records}
	for _, tc := range []struct{ where, want string }{
		{"Pck__c LIKE 'Zo%'", "r1"},
		{"Pck__c LIKE 'zo%'", "r1"},
		{"Pck__c LIKE 'Al%'", ""},
		{"Pck__c LIKE '%lpha%'", ""},
		{"Pck__c LIKE 'Be%'", "r2"},
		{"Pck__c LIKE 'Beta'", ""},
		{"Pck__c LIKE 'Ant'", "r3"},
		{"Pck__c LIKE '%'", "r1 r2 r3 r5 r6"},
		{"Pck__c LIKE 'For%'", "r5"},
		{"Pck__c LIKE 'Ol%'", ""},
		{"Pck__c LIKE 'Fr%'", "r6"},
		{"(NOT Pck__c LIKE 'Zo%')", "r2 r3 r4 r5 r6"},
		{"Type LIKE 'Zo%'", "r1"},
		{"Type LIKE 'Al%'", ""},
		{"Item__c.Pck__c LIKE 'Zo%'", "r1"},
		{"Up__r.Pck__c LIKE 'Zo%'", "r4"},
		{"toLabel(Pck__c) LIKE 'Zo%'", "r1"},
		{"Pck__c LIKE 'Zo%' OR Pck__c LIKE 'An%'", "r1 r3"},
		// Every other operator goes by the value, and so does a text field.
		{"Pck__c = 'Alpha'", "r1"},
		{"Pck__c = 'Zoo'", ""},
		{"Pck__c IN ('Alpha','Ant')", "r1"},
		{"Txt__c LIKE 'Al%'", "r1"},
		{"Txt__c LIKE 'Zo%'", ""},
	} {
		query, err := Parse("SELECT Name FROM Item__c WHERE " + tc.where + " ORDER BY Name")
		if err != nil {
			t.Fatal(err)
		}
		result, err := Execute(org, query)
		if err != nil {
			t.Fatalf("%s: %v", tc.where, err)
		}
		var names []string
		for _, row := range result.Records {
			names = append(names, row.Fields["Name"].String)
		}
		if got := strings.Join(names, " "); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.where, got, tc.want)
		}
	}
}
