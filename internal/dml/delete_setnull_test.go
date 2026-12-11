package dml

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

func TestDeleteSetNullPreservesSnapshotAndRollback(t *testing.T) {
	for _, withContext := range []bool{false, true} {
		t.Run(map[bool]string{false: "single", true: "batch"}[withContext], func(t *testing.T) {
			org := testOrg()
			org.Objects["Borrower__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Borrower__c", KeyPrefix: "a00", Fields: map[string]storage.Field{
				"Parent__c":      {APIName: "Parent__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}},
				"Unspecified__c": {APIName: "Unspecified__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}},
			}, Relations: []storage.Relationship{{Field: "Parent__c", ParentObjects: []string{"Account"}, SetNullOnDelete: true}, {Field: "Unspecified__c", ParentObjects: []string{"Account"}}}}, Records: map[storage.ID]storage.Record{}}
			// Stored relationship metadata survives the same JSON representation used by org snapshots.
			encoded, err := json.Marshal(org.Objects["Borrower__c"].Definition)
			if err != nil {
				t.Fatal(err)
			}
			var definition storage.ObjectDefinition
			if err = json.Unmarshal(encoded, &definition); err != nil {
				t.Fatal(err)
			}
			if !definition.Relations[0].SetNullOnDelete || definition.Relations[1].SetNullOnDelete {
				t.Fatal("relationship metadata changed")
			}
			engine := NewEngine(&org)
			parents := engine.Insert([]storage.Record{{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("first")}}, {Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("second")}}})
			for _, r := range parents {
				if !r.Success {
					t.Fatal(r)
				}
			}
			// Reference normalization must treat15/18-character forms as the same existing ID.
			ref := storage.ID(string(parents[0].ID) + "AAA")
			children := engine.Insert([]storage.Record{{Object: "Borrower__c", Fields: map[string]storage.Value{"Parent__c": storage.IDValue(ref), "Unspecified__c": storage.IDValue(ref)}}, {Object: "Borrower__c", Fields: map[string]storage.Value{"Parent__c": storage.IDValue(parents[1].ID)}}})
			for _, r := range children {
				if !r.Success {
					t.Fatal(r)
				}
			}
			before := org.Objects["Borrower__c"].Records[children[0].ID].Clone()
			snapshot := storage.SnapshotRuntimeOrg(&org)
			engine.IsolationJournal = storage.NewIsolationJournal(&org)
			mark := engine.IsolationJournal.Mark()
			input := storage.Record{Object: "Account", ID: parents[0].ID}
			if withContext {
				if result := engine.Delete([]storage.Record{input})[0]; !result.Success {
					t.Fatal(result)
				}
			} else if err := engine.deleteOne(input); err != nil {
				t.Fatal(err)
			}
			changed := org.Objects["Borrower__c"].Records[children[0].ID]
			if _, present := changed.GetField("Parent__c"); present || !changed.HasExplicitNull("Parent__c") {
				t.Fatalf("lookup not cleared: %#v", changed)
			}
			if v, _ := changed.GetField("Unspecified__c"); !storage.IDsEqual(v.ID, ref) {
				t.Fatal("unspecified relationship was changed")
			}
			if v, _ := org.Objects["Borrower__c"].Records[children[1].ID].GetField("Parent__c"); v.ID != parents[1].ID {
				t.Fatal("unrelated parent reference changed")
			}
			if v, _ := snapshot.Objects["Borrower__c"].Records[children[0].ID].GetField("Parent__c"); v.ID != ref {
				t.Fatal("shared snapshot mutated")
			}
			if v, _ := before.GetField("Parent__c"); v.ID != ref {
				t.Fatal("previous record view mutated")
			}
			if err := engine.IsolationJournal.Rollback(mark); err != nil {
				t.Fatal(err)
			}
			restored := org.Objects["Borrower__c"].Records[children[0].ID]
			if v, _ := restored.GetField("Parent__c"); v.ID != ref || restored.HasExplicitNull("Parent__c") {
				t.Fatal("rollback did not restore lookup")
			}
			if org.Objects["Account"].Records[parents[0].ID].System.IsDeleted {
				t.Fatal("rollback did not restore parent")
			}
		})
	}
}

func setNullBorrowerOrg() storage.OrgState {
	org := storage.NewOrgState()
	org.Objects["Account"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "Account", KeyPrefix: "001", Fields: map[string]storage.Field{
			"Name": {APIName: "Name", Type: storage.FieldString},
		}}, Records: map[storage.ID]storage.Record{},
	}
	org.Objects["Borrower__c"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "Borrower__c", KeyPrefix: "a00", Fields: map[string]storage.Field{
			"Parent__c": {APIName: "Parent__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}},
		}, Relations: []storage.Relationship{{Field: "Parent__c", ParentObjects: []string{"Account"}, SetNullOnDelete: true}}},
		Records: map[storage.ID]storage.Record{},
	}
	return org
}

// Earlier releases cleared a lookup to a live same-prefix sibling and recorded
// it against the deleted parent. Undeleting that parent still restores it.
func TestUndeleteRestoresLookupClearedForSamePrefixSibling(t *testing.T) {
	const live, deleted storage.ID = "001000000000001AAA", "001000000000001AAB"
	const childID storage.ID = "a00000000000001"
	org := setNullBorrowerOrg()
	accounts := org.Objects["Account"]
	accounts.PutRecord(live, storage.Record{ID: live, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Live")}})
	accounts.PutRecord(deleted, storage.Record{ID: deleted, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Deleted")},
		System: storage.SystemFields{IsDeleted: true}})
	org.Objects["Account"] = accounts
	children := org.Objects["Borrower__c"]
	children.PutRecord(childID, storage.Record{ID: childID, Object: "Borrower__c", Fields: map[string]storage.Value{},
		ExplicitNulls:     map[string]bool{"Parent__c": true},
		ClearedReferences: map[string]storage.ClearedReference{"Parent__c": {ParentObject: "Account", ParentID: live}}})
	org.Objects["Borrower__c"] = children

	engine := NewEngine(&org)
	if result := engine.Undelete([]storage.Record{{Object: "Account", ID: deleted}})[0]; !result.Success {
		t.Fatalf("undelete = %+v, want success", result)
	}
	saved := org.Objects["Borrower__c"].Records[childID]
	if value, present := saved.GetField("Parent__c"); !present || value.ID != live {
		t.Errorf("lookup after undelete = %+v (present %t), want %s restored", value, present, live)
	}
	if len(saved.ClearedReferences) != 0 {
		t.Errorf("cleared reference provenance remains: %+v", saved.ClearedReferences)
	}
}

// Children that spell their parent with the canonical 18-character ID are
// cleared without rescanning the parent table for every deleted row, so the
// cost stays close to clearing exactly spelled lookups.
func TestDeleteSetNullAlternateSpellingBudget(t *testing.T) {
	const parentCount = 10000
	clear := func(spell func(storage.ID) storage.ID) time.Duration {
		org := setNullBorrowerOrg()
		accounts := make(map[storage.ID]storage.Record, parentCount)
		children := make(map[storage.ID]storage.Record, parentCount)
		parents := make([]storage.ID, 0, parentCount)
		for i := 0; i < parentCount; i++ {
			id := storage.ID(fmt.Sprintf("001%012d", i))
			parents = append(parents, id)
			accounts[id] = storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Parent")}}
			childID := storage.ID(fmt.Sprintf("a00%012d", i))
			children[childID] = storage.Record{ID: childID, Object: "Borrower__c", Fields: map[string]storage.Value{
				"Parent__c": storage.IDValue(spell(id)),
			}}
		}
		for name, records := range map[string]map[storage.ID]storage.Record{"Account": accounts, "Borrower__c": children} {
			state := org.Objects[name]
			state.SetRecords(records)
			org.Objects[name] = state
		}
		engine := NewEngine(&org)
		ctx := engine.buildDeleteContext()
		start := time.Now()
		for _, id := range parents {
			engine.clearDeletedParentReferences("Account", id, ctx)
		}
		elapsed := time.Since(start)
		for childID, child := range org.Objects["Borrower__c"].Records {
			if value, present := child.GetField("Parent__c"); present && value.Kind != storage.ValueNull {
				t.Fatalf("lookup on %s = %+v, want cleared", childID, value)
			}
		}
		return elapsed
	}
	exact := clear(func(id storage.ID) storage.ID { return id })
	alternate := clear(func(id storage.ID) storage.ID { return storage.ID(storage.ID18(string(id))) })
	budget := 4*exact + 50*time.Millisecond
	t.Logf("cleared %d lookups: exact %s, alternate spelling %s, budget %s", parentCount, exact, alternate, budget)
	if alternate > budget {
		t.Errorf("clearing %d alternate spellings took %s, budget %s", parentCount, alternate, budget)
	}
}

func TestDeleteRelationshipsResolveImportedLookupIDs(t *testing.T) {
	const short storage.ID = "001000000000061"
	long := storage.ID(storage.ID18(string(short)))
	for _, tc := range []struct {
		name           string
		field          string
		parentID       storage.ID
		referenceID    storage.ID
		hasExactParent bool
		wantRelated    bool
	}{
		{"lowercase stored field", "parent__c", short, short, false, true},
		{"checksum reference to short parent", "Parent__c", short, long, false, true},
		{"short reference to checksum parent", "Parent__c", long, short, false, true},
		{"reference belongs to another exact parent", "parent__c", short, long, true, false},
		{"different checksum suffix", "Parent__c", short, short + "555", false, false},
	} {
		for _, cascade := range []bool{false, true} {
			name := "restriction"
			if cascade {
				name = "cascade"
			}
			t.Run(tc.name+"/"+name, func(t *testing.T) {
				org := setNullBorrowerOrg()
				parents := org.Objects["Account"]
				for _, id := range []storage.ID{tc.parentID, tc.referenceID} {
					if id != tc.parentID && !tc.hasExactParent {
						continue
					}
					parents.PutRecord(id, storage.Record{Object: "Account", ID: id, Fields: map[string]storage.Value{
						"Name": storage.StringValue("Imported account"),
					}})
				}
				org.Objects["Account"] = parents
				children := org.Objects["Borrower__c"]
				children.Definition.Relations = []storage.Relationship{{
					Field: "Parent__c", ParentObjects: []string{"Account"},
					RestrictedDelete: !cascade, CascadeDelete: cascade,
				}}
				const childID storage.ID = "a00000000000061"
				children.PutRecord(childID, storage.Record{Object: "Borrower__c", ID: childID, Fields: map[string]storage.Value{
					tc.field: storage.IDValue(tc.referenceID),
				}})
				org.Objects["Borrower__c"] = children
				engine := NewEngine(&org)
				result := engine.Delete([]storage.Record{{Object: "Account", ID: tc.parentID}})[0]
				if tc.wantRelated && !cascade {
					if result.Success || result.StatusCode != "DELETE_FAILED" {
						t.Errorf("restricted delete = %+v, want DELETE_FAILED", result)
					}
				} else if !result.Success {
					t.Errorf("delete = %+v, want success", result)
				}
				if got := org.Objects["Borrower__c"].Records[childID].System.IsDeleted; got != (tc.wantRelated && cascade) {
					t.Errorf("child deleted=%t, want %t", got, tc.wantRelated && cascade)
				}
			})
		}
	}
}
