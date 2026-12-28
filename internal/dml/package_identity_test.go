package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Flows, formulas and DML must use the same schema as direct field access.
func TestPackageFieldIdentity(t *testing.T) {
	def := storage.ObjectDefinition{APIName: "Note__c", Fields: map[string]storage.Field{"Code__c": {APIName: "Code__c", Type: storage.FieldString}}}
	row := storage.Record{Object: def.APIName, Fields: map[string]storage.Value{"Code__c": storage.StringValue("local")}}
	if _, ok := formulaRecordField(row, "lib__Code__c"); ok {
		t.Error("formula read a local value")
	}
	outputs := map[string]flowLookupOutput{"Note": {record: row, definition: def}}
	for _, tc := range []struct {
		prefix string
		want   bool
	}{{"", true}, {"own__", true}, {"lib__", false}} {
		parser := formulaParser{org: &storage.OrgState{Namespace: "own"}, definition: def, namespace: "own"}
		for _, object := range []string{def.APIName, ""} {
			got := parser.valueForRecordField(storage.Record{Object: object, Fields: row.Fields}, tc.prefix+"Code__c")
			if (got.kind == formulaString && got.text == "local") != tc.want || !tc.want && got.kind != formulaNull {
				t.Errorf("formula %q on %q = %+v", tc.prefix, object, got)
			}
		}
		value, _, ok := flowLookupSourceValue("Note."+tc.prefix+"Code__c", outputs, "own")
		if ok != tc.want || ok && value.String != "local" {
			t.Errorf("flow %q = %v, %t", tc.prefix, value, ok)
		}
		if got := dmlParentRelationshipNameMatches("own", "Link__c", tc.prefix+"Link__r"); got != tc.want {
			t.Errorf("DML relationship %q = %t", tc.prefix, got)
		}
		if got := formulaRelationshipNameEqual("own", "Link__r", tc.prefix+"Link__r"); got != tc.want {
			t.Errorf("formula relationship %q = %t", tc.prefix, got)
		}
	}
}
