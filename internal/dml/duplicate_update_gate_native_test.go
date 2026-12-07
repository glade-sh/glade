package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The RPT rows in duplicate_runtime_behavior/org.tsv start with an allowed
// duplicate. RPT_same and RPT_other run in one transaction. RPTM_1 through
// RPTM_5 commit between phases. Both API 62 and 67 observed these outcomes.
func TestDuplicateUpdateGateAfterAllowedInsert(t *testing.T) {
	type edit struct {
		field, value string
		blocked      bool
	}
	for _, tc := range []struct {
		name      string
		committed bool
		edits     []edit
	}{
		{"RPT_same", false, []edit{
			{"LastName", "Away", false}, {"LastName", "Smith", false},
			{"LastName", "Away", false}, {"LastName", "Smith", false},
		}},
		{"RPT_other", false, []edit{
			{"Description", "Changed", false}, {"LastName", "Jones", true}, {"LastName", "Smith", false},
		}},
		{"RPTM", true, []edit{
			{"LastName", "Away", false}, {"LastName", "Smith", true},
			{"LastName", "Away", false}, {"LastName", "Smith", true},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := storage.OrgState{APIVersion: "67.0", Objects: map[string]storage.ObjectState{}}
			storage.EnsureStandardObject(&org, "Contact")
			object := org.Objects["Contact"]
			object.Definition.DuplicateRules = []storage.DuplicateRule{{
				Name: "Gate", Object: "Contact", Active: true, ActionOnInsert: "Allow", ActionOnUpdate: "Block",
				MatchRules: []storage.MatchingRule{{
					Name: "ExactName", Object: "Contact", Status: "Active",
					Items: []storage.MatchingRuleItem{{Field: "LastName", Method: "Exact", BlankBehavior: "NullNotAllowed"}},
				}},
			}}
			org.Objects["Contact"] = object
			transaction := func() Engine {
				e := NewEngine(&org)
				e.Options.EnforceDuplicateRules = true
				return e
			}
			engine := transaction()
			insert := func(name string) storage.ID {
				t.Helper()
				return scopeInsert(t, &engine, "Contact", map[string]storage.Value{"LastName": storage.StringValue(name)})
			}
			owners := map[string]storage.ID{"Smith": insert("Smith"), "Jones": insert("Jones")}
			target := insert("Smith")
			for _, edit := range tc.edits {
				if tc.committed {
					engine = transaction()
				}
				row := storage.Record{Object: "Contact", ID: target, Fields: map[string]storage.Value{edit.field: storage.StringValue(edit.value)}}
				prior := org.Objects["Contact"].Records[target].Fields[edit.field]
				results := engine.Update([]storage.Record{row})
				if len(results) != 1 {
					t.Fatalf("update %s to %s: %+v", edit.field, edit.value, results)
				}
				got := results[0]
				wantStored := row.Fields[edit.field]
				if edit.blocked {
					if got.Success || got.StatusCode != "DUPLICATES_DETECTED" || len(got.Errors) != 1 || got.Errors[0].Duplicate == nil {
						t.Fatalf("update %s to %s: want duplicate error, got %+v", edit.field, edit.value, got)
					}
					dup := got.Errors[0].Duplicate
					if dup.Rule != "Gate" || len(dup.Matches) != 1 || len(dup.Matches[0].Records) != 1 || dup.Matches[0].Records[0].ID != owners[edit.value] {
						t.Fatalf("update %s to %s: unexpected matched record: %+v", edit.field, edit.value, dup)
					}
					wantStored = prior
				} else if !got.Success {
					t.Fatalf("update %s to %s: %+v", edit.field, edit.value, got)
				}
				if stored := org.Objects["Contact"].Records[target].Fields[edit.field]; stored.String != wantStored.String {
					t.Fatalf("stored %s after edit to %q = %q, want %q", edit.field, edit.value, stored.String, wantStored.String)
				}
			}
		})
	}
}
