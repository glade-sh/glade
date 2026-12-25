package dml

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// deleteOrderOrg holds a master with details of two objects. The details point
// at each other through lookups that a delete clears.
func deleteOrderOrg(t *testing.T) (storage.OrgState, storage.ID) {
	t.Helper()
	org := storage.NewOrgState()
	name := map[string]storage.Field{"Name": {APIName: "Name", Type: storage.FieldString}}
	org.Objects["Batch__c"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "Batch__c", KeyPrefix: "a00", Fields: name}, Records: map[storage.ID]storage.Record{},
	}
	detail := func(object, prefix, other string) {
		org.Objects[object] = storage.ObjectState{
			Definition: storage.ObjectDefinition{APIName: object, KeyPrefix: prefix, Fields: map[string]storage.Field{
				"Name":     {APIName: "Name", Type: storage.FieldString},
				"Batch__c": {APIName: "Batch__c", Type: storage.FieldReference, ReferenceTo: []string{"Batch__c"}},
				"Peer__c":  {APIName: "Peer__c", Type: storage.FieldReference, ReferenceTo: []string{object}},
				"Other__c": {APIName: "Other__c", Type: storage.FieldReference, ReferenceTo: []string{other}},
			}, Relations: []storage.Relationship{
				{Field: "Batch__c", ParentObjects: []string{"Batch__c"}, CascadeDelete: true},
				{Field: "Peer__c", ParentObjects: []string{object}, SetNullOnDelete: true},
				{Field: "Other__c", ParentObjects: []string{other}, SetNullOnDelete: true},
			}},
			Records: map[storage.ID]storage.Record{},
		}
	}
	detail("Step__c", "a01", "Tool__c")
	detail("Tool__c", "a02", "Step__c")
	engine := NewEngine(&org)
	insert := func(object string, fields map[string]storage.Value) storage.ID {
		result := engine.Insert([]storage.Record{{Object: object, Fields: fields}})[0]
		if !result.Success {
			t.Fatal(result)
		}
		return result.ID
	}
	batch := insert("Batch__c", map[string]storage.Value{"Name": storage.StringValue("batch")})
	ids := map[string][]storage.ID{}
	for _, object := range []string{"Step__c", "Tool__c"} {
		for i := range 4 {
			ids[object] = append(ids[object], insert(object, map[string]storage.Value{
				"Name": storage.StringValue(fmt.Sprintf("%s %d", object, i)), "Batch__c": storage.IDValue(batch),
			}))
		}
	}
	link := func(object string, i int, field string, target storage.ID) {
		result := engine.Update([]storage.Record{{Object: object, ID: ids[object][i], Fields: map[string]storage.Value{field: storage.IDValue(target)}}})[0]
		if !result.Success {
			t.Fatal(result)
		}
	}
	for i := range 4 {
		link("Step__c", i, "Peer__c", ids["Step__c"][3-i])
		link("Tool__c", i, "Peer__c", ids["Tool__c"][3-i])
		link("Step__c", i, "Other__c", ids["Tool__c"][i])
		link("Tool__c", i, "Other__c", ids["Step__c"][i])
	}
	return org, batch
}

// keptLookups names the lookups that the details hold.
func keptLookups(org storage.OrgState) string {
	var kept []string
	for _, object := range []string{"Step__c", "Tool__c"} {
		for _, record := range org.Objects[object].Records {
			for _, field := range []string{"Peer__c", "Other__c"} {
				if value, ok := record.GetField(field); ok && value.Kind != storage.ValueNull {
					kept = append(kept, record.Fields["Name"].String+"."+field)
				}
			}
		}
	}
	slices.Sort(kept)
	return strings.Join(kept, ", ")
}

// Every lookup to a deleted record reads null, also between two records of one
// cascade, and has its value again after the undelete. The order of the cascade
// does not show.
//
// NATIVE cascade_delete_lookups/org.tsv, CasRows.crossed and CasRows.sameObject.
func TestCascadeDeleteLeavesTheSameRowsEveryTime(t *testing.T) {
	seed, batch := deleteOrderOrg(t)
	all := keptLookups(seed)
	if strings.Count(all, ".Peer__c") != 8 || strings.Count(all, ".Other__c") != 8 {
		t.Fatalf("the org starts with %s", all)
	}
	for run := range 60 {
		org := storage.SnapshotRuntimeOrg(&seed)
		engine := NewEngine(&org)
		record := storage.Record{Object: "Batch__c", ID: batch}
		if run%2 == 0 {
			if result := engine.Delete([]storage.Record{record})[0]; !result.Success {
				t.Fatal(result)
			}
		} else if err := engine.deleteOne(record); err != nil {
			t.Fatal(err)
		}
		if got := keptLookups(org); got != "" {
			t.Fatalf("run %d left %s, want no lookup", run, got)
		}
		if result := engine.Undelete([]storage.Record{record})[0]; !result.Success {
			t.Fatal(result)
		}
		if got := keptLookups(org); got != all {
			t.Fatalf("run %d: after the undelete\n%s\nwant\n%s", run, got, all)
		}
	}
}

// A lookup of a record that was deleted earlier is cleared too when its target
// goes, and comes back with the target while the record is still deleted.
func TestDeletedRecordLosesAndRegainsALookup(t *testing.T) {
	org, _ := deleteOrderOrg(t)
	engine := NewEngine(&org)
	id := func(object, name string) storage.Record {
		for id, record := range org.Objects[object].Records {
			if record.Fields["Name"].String == name {
				return storage.Record{Object: object, ID: id}
			}
		}
		t.Fatalf("no %s", name)
		return storage.Record{}
	}
	step, tool := id("Step__c", "Step__c 0"), id("Tool__c", "Tool__c 0")
	other := func() storage.ID {
		value, _ := org.Objects["Step__c"].Records[step.ID].GetField("Other__c")
		return idFromStorageValue(value)
	}
	for _, act := range []struct {
		name string
		do   func([]storage.Record) []Result
		on   storage.Record
		want storage.ID
	}{
		{"the record is deleted", engine.Delete, step, tool.ID},
		{"its target is deleted", engine.Delete, tool, ""},
		{"its target is back", engine.Undelete, tool, tool.ID},
		{"the record is back", engine.Undelete, step, tool.ID},
	} {
		if result := act.do([]storage.Record{act.on})[0]; !result.Success {
			t.Fatalf("%s: %+v", act.name, result)
		}
		if got := other(); got != act.want {
			t.Errorf("%s: the lookup is %q, want %q", act.name, got, act.want)
		}
	}
}

// A lookup that restricts the delete of its target restricts it inside a cascade
// too, whichever of the two records the cascade reaches first.
//
// NATIVE cascade_delete_lookups/org.tsv, CasRows.restricted.
func TestRestrictingLookupInsideACascade(t *testing.T) {
	for _, holder := range []string{"Step__c", "Tool__c"} {
		org, batch := deleteOrderOrg(t)
		state := org.Objects[holder]
		for i := range state.Definition.Relations {
			if relation := &state.Definition.Relations[i]; relation.Field == "Other__c" {
				relation.SetNullOnDelete, relation.RestrictedDelete = false, true
			}
		}
		org.Objects[holder] = state
		all := keptLookups(org)
		engine := NewEngine(&org)
		record := storage.Record{Object: "Batch__c", ID: batch}
		if result := engine.Delete([]storage.Record{record})[0]; result.Success || result.StatusCode != "DELETE_FAILED" {
			t.Errorf("%s restricts: %+v", holder, result)
		}
		if err := engine.deleteOne(record); err == nil {
			t.Errorf("%s restricts, but a single delete works", holder)
		}
		if got := keptLookups(org); got != all {
			t.Errorf("%s restricts: the failed delete left\n%s\nwant\n%s", holder, got, all)
		}
	}
}

// A record that restricts the delete of its own detail, or of a detail further
// down, is deleted with it as before. No captured row has this case.
func TestParentRestrictsTheDeleteOfItsOwnDetail(t *testing.T) {
	for _, target := range []string{"Step__c", "Part__c"} {
		org, batch := deleteOrderOrg(t)
		name := storage.Field{APIName: "Name", Type: storage.FieldString}
		org.Objects["Part__c"] = storage.ObjectState{
			Definition: storage.ObjectDefinition{APIName: "Part__c", KeyPrefix: "a03", Fields: map[string]storage.Field{
				"Name": name, "Step__c": {APIName: "Step__c", Type: storage.FieldReference, ReferenceTo: []string{"Step__c"}},
			}, Relations: []storage.Relationship{{Field: "Step__c", ParentObjects: []string{"Step__c"}, CascadeDelete: true}}},
			Records: map[storage.ID]storage.Record{},
		}
		state := org.Objects["Batch__c"]
		state.Definition.Fields = map[string]storage.Field{"Name": name, "Only__c": {APIName: "Only__c", Type: storage.FieldReference, ReferenceTo: []string{target}}}
		state.Definition.Relations = []storage.Relationship{{Field: "Only__c", ParentObjects: []string{target}, RestrictedDelete: true}}
		org.Objects["Batch__c"] = state
		engine := NewEngine(&org)
		var held storage.ID
		for id, record := range org.Objects["Step__c"].Records {
			if record.Fields["Name"].String == "Step__c 0" {
				held = id
			}
		}
		if target == "Part__c" {
			result := engine.Insert([]storage.Record{{Object: "Part__c", Fields: map[string]storage.Value{"Name": storage.StringValue("part"), "Step__c": storage.IDValue(held)}}})[0]
			if !result.Success {
				t.Fatal(result)
			}
			held = result.ID
		}
		if result := engine.Update([]storage.Record{{Object: "Batch__c", ID: batch, Fields: map[string]storage.Value{"Only__c": storage.IDValue(held)}}})[0]; !result.Success {
			t.Fatal(result)
		}
		if result := engine.Delete([]storage.Record{{Object: "Batch__c", ID: batch}})[0]; !result.Success {
			t.Errorf("a lookup of the parent to its %s refuses the delete: %+v", target, result)
		}
	}
}

// Without a fixed order the object named in the error is a matter of chance.
func TestRestrictedDeleteNamesTheSameObjectEveryTime(t *testing.T) {
	seed, batch := deleteOrderOrg(t)
	for _, object := range []string{"Step__c", "Tool__c"} {
		state := seed.Objects[object]
		state.Definition.Relations[0].CascadeDelete, state.Definition.Relations[0].RestrictedDelete = false, true
		seed.Objects[object] = state
	}
	for range 60 {
		org := storage.SnapshotRuntimeOrg(&seed)
		engine := NewEngine(&org)
		result := engine.Delete([]storage.Record{{Object: "Batch__c", ID: batch}})[0]
		if result.Success || !strings.Contains(result.Error, "Step__c records reference it") {
			t.Fatalf("%+v", result)
		}
	}
}
