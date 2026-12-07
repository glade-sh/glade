package storage

import (
	"reflect"
	"testing"
)

func TestApexTestOrgCloneEmptyIndexIsolation(t *testing.T) {
	emptyIndexes := map[string]IndexSet{}
	seed := NewOrgState()
	seed.Objects["Account"] = ObjectState{
		Definition: ObjectDefinition{
			APIName: "Account",
			Fields:  map[string]Field{"Name": {APIName: "Name", Label: "Name", Type: FieldString}},
			Indexes: []IndexDefinition{{Name: "byName", Object: "Account", Fields: []string{"Name"}}},
		},
		Records: map[ID]Record{},
		Indexes: emptyIndexes,
	}
	seed.Objects["Contact"] = ObjectState{Definition: ObjectDefinition{APIName: "Contact"}}
	seed.Objects["Populated__c"] = ObjectState{
		Definition: ObjectDefinition{APIName: "Populated__c"},
		Indexes: map[string]IndexSet{
			"byName": {Definition: IndexDefinition{Fields: []string{"Name"}}, Entries: map[string][]ID{"fixture": {"a00000000000001"}}},
		},
	}
	want := seed.CloneRuntimeFrozenShared()
	for _, name := range []string{"first", "second"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			clone := seed.CloneRuntimeForApexTest()
			if !reflect.DeepEqual(clone.Objects, want.Objects) {
				t.Fatal("cloned objects differ from the eager clone")
			}
			account := clone.Objects["Account"]
			if reflect.ValueOf(account.Indexes).UnsafePointer() != reflect.ValueOf(emptyIndexes).UnsafePointer() {
				t.Error("test org clone did not reuse the seed's empty Account index map")
			}
			id := ID("001000000000001")
			account.PutRecord(id, Record{ID: id, Object: "Account", Fields: map[string]Value{"Name": StringValue(name)}})
			clone.Objects["Account"] = account
			RebuildObjectIndexes(&clone, "Account")
			if ids, ok := LookupIndex(clone.Objects["Account"], "Name", StringValue(name)); !ok || len(ids) != 1 || ids[0] != id {
				t.Fatal("rebuilt index did not see its private record")
			}
			other := "first"
			if name == other {
				other = "second"
			}
			if ids, _ := LookupIndex(clone.Objects["Account"], "Name", StringValue(other)); len(ids) != 0 {
				t.Fatal("rebuilt index saw the other clone's record")
			}
			definition, ok := EnsureMutableObjectDefinition(&clone, "Account")
			if !ok {
				t.Fatal("could not detach the Account definition")
			}
			field := definition.Fields["Name"]
			field.Label = name
			definition.Fields["Name"] = field

			populated := clone.Objects["Populated__c"].Indexes["byName"]
			populated.Entries["fixture"][0] = id
			if !reflect.DeepEqual(seed.Objects, want.Objects) {
				t.Fatal("a test clone changed the seed")
			}
		})
	}
	t.Cleanup(func() {
		if next := seed.CloneRuntimeForApexTest(); !reflect.DeepEqual(next.Objects, want.Objects) {
			t.Fatal("a subsequent test clone inherited index or record changes")
		}
	})
}
