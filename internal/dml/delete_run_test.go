package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A trigger between runs can add references, even to a different parent.
// Another run can see the original table again after a rollback.
func TestDeleteRunsRefreshChildLookups(t *testing.T) {
	for _, mode := range []string{"restrict", "cascade", "clear"} {
		t.Run(mode, func(t *testing.T) {
			org := setNullBorrowerOrg()
			children := org.Objects["Borrower__c"]
			children.Definition.Relations = []storage.Relationship{{
				Field: "Parent__c", ParentObjects: []string{"Account"},
				RestrictedDelete: mode == "restrict", CascadeDelete: mode == "cascade", SetNullOnDelete: mode == "clear",
			}}
			children.TrackRecords()
			org.Objects["Borrower__c"] = children
			engine := NewEngine(&org)
			inserted := engine.Insert([]storage.Record{
				{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("first")}},
				{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("second")}},
			})
			if !inserted[0].Success || !inserted[1].Success {
				t.Fatal(inserted)
			}
			runs := &SaveRuns{}
			remove := func(id storage.ID) Result {
				run := NewEngine(&org)
				return run.DeleteRun([]storage.Record{{Object: "Account", ID: id}}, runs)[0]
			}
			if first := remove(inserted[0].ID); !first.Success {
				t.Fatal(first)
			}
			child := engine.Insert([]storage.Record{{Object: "Borrower__c", Fields: map[string]storage.Value{
				"Parent__c": storage.IDValue(inserted[1].ID),
			}}})[0]
			if !child.Success {
				t.Fatal(child)
			}
			last := remove(inserted[1].ID)
			stored := org.Objects["Borrower__c"].Records[child.ID]
			switch mode {
			case "restrict":
				if last.Success || last.StatusCode != "DELETE_FAILED" {
					t.Fatalf("missing restriction: %+v", last)
				}
				// Restore the empty table. No stale child may block a retry.
				children.SetRecords(make(map[storage.ID]storage.Record))
				org.Objects["Borrower__c"] = children
				if retry := remove(inserted[1].ID); !retry.Success {
					t.Fatal(retry)
				}
			case "cascade":
				if !last.Success || !stored.System.IsDeleted {
					t.Fatalf("missing cascade: %+v", last)
				}
			case "clear":
				if !last.Success || !stored.HasExplicitNull("Parent__c") {
					t.Fatalf("lookup still set: %+v", last)
				}
			}
		})
	}
}
