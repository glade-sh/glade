package vm

import "testing"

func TestMethodReturnRefreshesDirectAndNestedListAlias(t *testing.T) {
	machine := New(nil)
	original := testTypedList("List<String>")
	unrelated := testTypedList("List<String>")
	container := Map()
	container.Type = "Map<String,List<String>>"
	key := mapKey(String("ladder"))
	container.Coll.GetMap()[key] = original
	container.Coll.GetMapKeys()[key] = String("ladder")
	scope := map[string]Value{"direct": original, "nested": container, "unrelated": unrelated}
	updated := original
	updated.SetList([]Value{String("first")})
	machine.propagateMethodReturnAliasSnapshotMutationToScope(scope, snapshotAlias(original), original, updated, true)
	if len(scope["direct"].Coll.GetList()) != 1 || len(scope["nested"].Coll.GetMap()[key].Coll.GetList()) != 1 {
		t.Fatal("method return refreshed only one of the direct/nested aliases")
	}
	if scope["direct"].Ref != original.Ref || scope["nested"].Coll.GetMap()[key].Ref != original.Ref || len(scope["unrelated"].Coll.GetList()) != 0 {
		t.Fatal("reference identity or unrelated collection changed")
	}
}
