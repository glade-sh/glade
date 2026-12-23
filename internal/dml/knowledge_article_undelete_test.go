package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE an article that comes back brings the versions it took with it
// internal/apextest/testdata/conformance/knowledge_access_by_user/org.tsv istest N1NbUnd, N1NbUndP 50.0, 62.0, 67.0, 68.0
func TestUndeleteKnowledgeArticleRestoresVersions(t *testing.T) {
	const first, second = storage.ID("kA0000000000001AAA"), storage.ID("kA0000000000002AAA")
	const missing = storage.ID("kA0000000000009AAA")
	versions := map[storage.ID]storage.ID{
		"ka0000000000001AAA": first,
		"ka0000000000002AAA": first,
		"ka0000000000003AAA": second,
	}
	const alone = storage.ID("ka0000000000002AAA")
	for name, tc := range map[string]struct {
		ids     []storage.ID
		partial bool
	}{
		"single":  {ids: []storage.ID{first}},
		"list":    {ids: []storage.ID{first, second}},
		"partial": {ids: []storage.ID{first, missing, second}, partial: true},
	} {
		t.Run(name, func(t *testing.T) {
			org := testOrg()
			storage.ApplyOrgShape(&org, []string{"Knowledge", "KnowledgeEnabled"})
			storage.EnsureStandardObject(&org, "Knowledge__kav")
			storage.EnsureStandardObject(&org, "Knowledge__ka")
			for _, id := range []storage.ID{first, second} {
				org.Objects["Knowledge__ka"].Records[id] = storage.Record{ID: id, Object: "Knowledge__ka", Fields: map[string]storage.Value{}}
			}
			for id, article := range versions {
				org.Objects["Knowledge__kav"].Records[id] = storage.Record{ID: id, Object: "Knowledge__kav", Fields: map[string]storage.Value{"KnowledgeArticleId": storage.IDValue(article)}}
			}
			// This version was dropped before the article went.
			dropped := org.Objects["Knowledge__kav"].Records[alone]
			dropped.System.IsDeleted = true
			org.Objects["Knowledge__kav"].Records[alone] = dropped

			engine := NewEngine(&org)
			var rows []storage.Record
			taken := map[storage.ID]bool{}
			for _, id := range tc.ids {
				rows = append(rows, storage.Record{Object: "Knowledge__ka", ID: id})
				taken[id] = true
			}
			run := func(verb string, dml func([]storage.Record) []Result) {
				for i, result := range dml(rows) {
					if result.Success != (tc.ids[i] != missing) {
						t.Fatalf("%s %s = %+v", verb, tc.ids[i], result)
					}
				}
			}
			state := func(when string, gone bool) {
				t.Helper()
				for id, article := range versions {
					want := id == alone || gone && taken[article]
					if got := org.Objects["Knowledge__kav"].Records[id].System.IsDeleted; got != want {
						t.Errorf("%s: version %s deleted = %t, want %t", when, id, got, want)
					}
				}
			}
			run("delete", engine.Delete)
			state("after delete", true)
			run("undelete", engine.Undelete)
			state("after undelete", false)
		})
	}
}
