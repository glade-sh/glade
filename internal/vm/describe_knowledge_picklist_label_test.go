package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE internal/storage/testdata/knowledge_entity_picklists/org.tsv:2-9: a
// Knowledge-enabled org returns a null label for ListView entity entries and
// "Knowledge" for ObjectPermissions entries.
func TestDescribeKnowledgePicklistNullLabel(t *testing.T) {
	org := testDataOrg()
	for _, object := range []string{"ListView", "ObjectPermissions"} {
		definition := storage.ObjectDefinition{APIName: object}
		storage.EnsureStandardObjectFieldsForFeatures(&definition, []string{"Knowledge", "KnowledgeEnabled"})
		org.Objects[object] = storage.ObjectState{Definition: definition}
	}
	machine := New(nil)
	machine.SetOrg(&org)
	program, err := CompileAnonymousWithOptions(`
Integer seen = 0;
for (Schema.PicklistEntry e : Schema.SObjectType.ListView.fields.getMap().get('SobjectType').getDescribe().getPicklistValues()) {
  if (e.getValue() == 'Knowledge__kav' || e.getValue() == 'Knowledge__ka') { System.assertEquals(null, e.getLabel()); seen++; }
}
for (Schema.PicklistEntry e : Schema.SObjectType.ObjectPermissions.fields.getMap().get('SobjectType').getDescribe().getPicklistValues()) {
  if (e.getValue() == 'Knowledge__kav') { System.assertEquals('Knowledge', e.getLabel()); seen++; }
}
System.assertEquals(3, seen);
`, CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}
