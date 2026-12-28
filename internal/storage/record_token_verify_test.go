package storage

import (
	"strings"
	"testing"
)

func tokenFaults(object ObjectState) string {
	return strings.Join(RecordsTokenFaultsIn(func() { object.RecordsToken() }), "; ")
}

// While the check is on, a token never says "unchanged" about rows that did.
func TestTokenCheckNoticesAWriteBesideTheTable(t *testing.T) {
	defer SetRecordsTokenVerification(true)()
	for name, change := range map[string]func(row Record, rows map[ID]Record){
		"a lock": func(row Record, rows map[ID]Record) {
			row.System.Locked = true
			rows[row.ID] = row
		},
		"a field":         func(row Record, _ map[ID]Record) { row.Fields["Name"] = StringValue("two") },
		"another field":   func(row Record, _ map[ID]Record) { row.Fields["Site"] = StringValue("one") },
		"a missing field": func(row Record, _ map[ID]Record) { delete(row.Fields, "Name") },
		"a null":          func(row Record, _ map[ID]Record) { row.ExplicitNulls["Name"] = true },
		"a number":        func(row Record, _ map[ID]Record) { row.Fields["Count"] = IntegerValue(2) },
		"a missing row":   func(_ Record, rows map[ID]Record) { delete(rows, "a01000000000002") },
		"another row":     func(_ Record, rows map[ID]Record) { rows["a01000000000003"] = Record{} },
		"rows that switch": func(_ Record, rows map[ID]Record) {
			rows["a01000000000001"], rows["a01000000000002"] = rows["a01000000000002"], rows["a01000000000001"]
		},
	} {
		table := NewObjectState(ObjectDefinition{APIName: "Thing__c"})
		for _, id := range []ID{"a01000000000001", "a01000000000002"} {
			table.PutRecord(id, Record{ID: id, Fields: map[string]Value{"Name": StringValue(string(id)), "Count": IntegerValue(1)}, ExplicitNulls: map[string]bool{}})
		}
		if message := tokenFaults(table) + tokenFaults(table); message != "" {
			t.Fatalf("%s: before the change: %s", name, message)
		}
		change(table.Records["a01000000000001"], table.Records)
		if message := tokenFaults(table); !strings.Contains(message, "Thing__c") {
			t.Errorf("%s went unnoticed", name)
		}
		table.TouchRecords()
		if message := tokenFaults(table); message != "" {
			t.Errorf("%s, announced: %s", name, message)
		}
	}
}

// Every table that storage builds counts its writes, and so does every clone.
func TestTablesCountTheirWritesFromTheStart(t *testing.T) {
	restored := ObjectState{Definition: ObjectDefinition{APIName: "Restored__c"}, Records: map[ID]Record{"a02000000000001": {}}}
	org := OrgState{Objects: map[string]ObjectState{
		"Thing__c": ProjectObjectState(ObjectDefinition{APIName: "Thing__c"}), "Other__c": NewObjectState(ObjectDefinition{APIName: "Other__c"}), "Restored__c": restored,
	}}
	TrackOrgRecords(&org)
	for turn, objects := range []map[string]ObjectState{org.Objects, org.CloneRuntime().Objects, NewRuntimeTemplate(org).CloneRuntimeOrg().Objects} {
		for name, state := range objects {
			before, ok := state.RecordsToken()
			if !ok {
				t.Fatalf("turn %d: %s has no token", turn, name)
			}
			state.PutRecord("a01000000000009", Record{ID: "a01000000000009"})
			if after, _ := state.RecordsToken(); !after.FollowsOne(before) {
				t.Fatalf("turn %d: a write to %s was not counted once", turn, name)
			}
		}
	}
	before, _ := org.Objects["Thing__c"].RecordsToken()
	TrackOrgRecords(&org)
	if after, _ := org.Objects["Thing__c"].RecordsToken(); after != before {
		t.Fatal("a table with a counter got another one")
	}
}
