package storage

import (
	"encoding/json"
	"testing"
)

func TestDecodedOrgTracksRowsBeforeCloning(t *testing.T) {
	src := NewOrgState()
	table := NewObjectState(ObjectDefinition{APIName: "Thing__c"})
	table.PutRecord("one", Record{ID: "one"})
	src.Objects["Thing__c"] = table
	data, err := json.Marshal(src)
	if err != nil {
		t.Fatal(err)
	}
	var org OrgState
	if err := json.Unmarshal(data, &org); err != nil {
		t.Fatal(err)
	}
	before, ok := org.Objects["Thing__c"].RecordsToken()
	if !ok {
		t.Fatal("decoded table has no clock")
	}
	copy := org.CloneCopyOnWrite()
	mutable, cloned := EnsureMutableObjectRecords(&copy, "Thing__c")
	if !cloned {
		t.Fatal("write did not detach the table")
	}
	start, ok := mutable.RecordsToken()
	if !ok || start == before {
		t.Fatal("detached table needs its own clock")
	}
	row := mutable.Records["one"]
	row.System.IsDeleted = true
	mutable.PutRecord(row.ID, row)
	if end, _ := mutable.RecordsToken(); !end.FollowsOne(start) {
		t.Fatal("deletion was not counted once")
	}
	if now, _ := org.Objects["Thing__c"].RecordsToken(); now != before || org.Objects["Thing__c"].Records["one"].System.IsDeleted {
		t.Fatal("deletion reached the original table")
	}
}

func TestPlatformSeedDoesNotEditAnotherTablesProfile(t *testing.T) {
	org := NewOrgState()
	EnsureDeterministicPlatformData(&org)
	profiles := org.Objects["Profile"]
	var id ID
	for key, row := range profiles.Records {
		if ProfileName(row) == "Chatter Free User" {
			id = key
			break
		}
	}
	if id == "" {
		t.Fatal("missing seeded profile")
	}
	const flag = "PermissionsManageUsers"
	row := profiles.Records[id].Clone()
	row.Fields[flag] = BooleanValue(true)
	profiles.PutRecord(id, row)
	var other ObjectState
	other.SetRecords(profiles.Records)
	before, _ := other.RecordsToken()
	EnsureDeterministicPlatformData(&org)
	if got := org.Objects["Profile"].Records[id].Fields[flag]; got.Kind != ValueBoolean || got.Boolean {
		t.Fatal("reseed did not restore the permission")
	}
	if now, _ := other.RecordsToken(); now != before || !other.Records[id].Fields[flag].Boolean {
		t.Fatal("reseed edited a row belonging to another table")
	}
}

func TestCanonicalTableDetachesRowsFromSnapshot(t *testing.T) {
	org := NewOrgState()
	table := NewObjectState(ObjectDefinition{APIName: "thing__c"})
	table.PutRecord("one", Record{ID: "one", Object: "thing__c", Fields: map[string]Value{"Name": StringValue("original")}})
	org.Objects["thing__c"] = table
	before, _ := table.RecordsToken()
	view := org.CloneCopyOnWrite()
	if !canonicalizeObjectKey(&view, "Thing__c") {
		t.Fatal("expected a renamed table")
	}
	mutable, _ := EnsureMutableObjectRecords(&view, "Thing__c")
	row := mutable.Records["one"]
	row.Fields["Name"] = StringValue("changed")
	mutable.PutRecord(row.ID, row)
	if now, _ := table.RecordsToken(); now != before || table.Records["one"].Fields["Name"].String != "original" {
		t.Fatal("editing the renamed table changed the snapshot")
	}
}
