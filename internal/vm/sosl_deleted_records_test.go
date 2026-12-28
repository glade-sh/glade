package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSearchLeavesOutDeletedRecords(t *testing.T) {
	const id = storage.ID("001000000000001AAA")
	for name, source := range map[string]string{
		"query":   "System.assertEquals(0, Search.query('FIND {Tombstone} RETURNING Account(Id)')[0].size());",
		"inline":  "List<List<SObject>> found = [FIND 'Tombstone' RETURNING Account(Id)]; System.assertEquals(0, found[0].size());",
		"find":    "System.assertEquals(0, Search.find('FIND {Tombstone} RETURNING Account(Id)').get('Account').size());",
		"suggest": "System.assertEquals(0, Search.suggest('Tombstone', 'Account', new Search.SuggestionOption()).getSuggestionResults().size());",
	} {
		t.Run(name, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "62.0"})
			if err != nil {
				t.Fatal(err)
			}
			org := testDataOrg()
			object := org.Objects["Account"]
			row := storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Tombstone")}}
			row.System.IsDeleted = true
			object.PutRecord(id, row)
			org.Objects["Account"] = object
			machine := New(nil)
			machine.SetOrg(&org)
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
