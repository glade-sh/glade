package vm

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The native probe round-trips a one-record envelope in an unnamespaced
// EinsteinVisits org. Serialization exposes the concrete child even at API
// 62, where getSObjects("Histories") rejects the relationship on User.
func TestJSONStandardChildTypeNativeConformance(t *testing.T) {
	raw, err := os.ReadFile("testdata/conformance/json_standard_child_type/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 99 || lines[0] != "api\troute\tparent\trelationship\tresult" {
		t.Fatal("incomplete child type capture")
	}

	complete := completeShapedOrg([]string{"EinsteinVisits"})
	for _, line := range lines[1:] {
		cols := strings.Split(line, "\t")
		if len(cols) != 5 {
			t.Fatalf("invalid observation %q", line)
		}
		api, route, parent, alias, child := cols[0], cols[1], cols[2], cols[3], cols[4]
		states := []string{"lazy", "complete"}
		if parent == "User" {
			states = []string{"miss-on-User", "miss-on-Account", "complete"}
		}
		for _, state := range states {
			t.Run(strings.Join([]string{api, route, parent, alias, state}, "/"), func(t *testing.T) {
				org := &complete
				if state != "complete" {
					lazy := shapedLazyOrg([]string{"EinsteinVisits"})
					org = &lazy
					loaded := "Note"
					if parent == "User" {
						loaded = "ProdtAttrScopeHistory"
					}
					storage.EnsureStandardObject(org, parent)
					storage.EnsureStandardObject(org, loaded)
				}
				org.APIVersion = api
				machine := New(nil)
				machine.SetOrg(org)
				if route == "istest" {
					machine.EnableTestContext()
				}
				run := func(source string) {
					t.Helper()
					program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					if route == "istest" {
						_, err = machine.ExecuteTestInClass(program, "ChildTypeProbeTest")
					} else {
						_, err = machine.Execute(program)
					}
					if err != nil {
						t.Fatal(err)
					}
				}
				if missParent, ok := strings.CutPrefix(state, "miss-on-"); ok {
					run(fmt.Sprintf(`Boolean caught = false;
try { JSON.deserializeStrict('{"F22UnknownField":1}', %s.class); }
catch (JSONException expected) { caught = true; }
System.assert(caught);`, missParent))
					if !org.LazyStandardSpreadEnabled() {
						t.Fatal("unknown field completed the catalog")
					}
					if _, cached := machine.jsonChildRelTypeCache.loadParent("user"); cached != (missParent == "User") {
						t.Fatalf("User index cached after miss on %s = %v", missParent, cached)
					}
				}
				if child == "System.JSONException" {
					run(fmt.Sprintf(`try {
    JSON.deserialize('{"%[1]s":{"totalSize":1,"done":true,"records":[{}]}}', %[2]s.class);
    System.assert(false, 'Accepted %[2]s.%[1]s');
} catch (JSONException e) {
    System.assertEquals('No field name specified on column for sobject of type %[2]s', e.getMessage());
}`, alias, parent))
					return
				}
				run(fmt.Sprintf(`SObject row = (SObject)JSON.deserialize('{"%[1]s":{"totalSize":1,"done":true,"records":[{}]}}', %[2]s.class);
Map<String,Object> fields = (Map<String,Object>)JSON.deserializeUntyped(JSON.serialize(row));
Map<String,Object> envelope = (Map<String,Object>)fields.get('%[1]s');
List<Object> records = (List<Object>)envelope.get('records');
Map<String,Object> record = (Map<String,Object>)records[0];
Map<String,Object> attrs = (Map<String,Object>)record.get('attributes');
System.assertEquals('%[3]s', attrs.get('type'));`, alias, parent, child))
			})
		}
	}
}

// Both parents name Note in their describe. Only Note's shaped definition
// targets Account, so only Account can displace the preloaded derived match.
func TestChildRelationshipFilterDeclaredChildMustMatchParent(t *testing.T) {
	for _, tc := range []struct{ parent, want string }{
		{"Account", "List<Note>"},
		{"Assessment", "List<AttachedContentNote>"},
	} {
		t.Run(tc.parent, func(t *testing.T) {
			org := shapedLazyOrg([]string{"EinsteinVisits"})
			storage.EnsureStandardObject(&org, tc.parent)
			storage.EnsureStandardObject(&org, "AttachedContentNote")
			machine := candidatePlanMachine(&org)
			if got, ok := machine.jsonSObjectChildRelationshipType(tc.parent, "Notes"); !ok || got != tc.want {
				t.Fatalf("partial %s.Notes = %q, %v; want %q", tc.parent, got, ok, tc.want)
			}
			storage.MaterializeStandardObjectSpread(&org)
			machine.SetOrg(&org)
			if got, ok := machine.jsonSObjectChildRelationshipType(tc.parent, "Notes"); !ok || got != tc.want {
				t.Fatalf("complete %s.Notes = %q, %v; want %q", tc.parent, got, ok, tc.want)
			}
		})
	}
}

func TestChildRelationshipFilterMissAfterPositiveIndexRebuild(t *testing.T) {
	org := shapedLazyOrg([]string{"EinsteinVisits"})
	storage.EnsureStandardObject(&org, "User")
	storage.EnsureStandardObject(&org, "UserHistory")
	machine := candidatePlanMachine(&org)
	if got, ok := machine.jsonSObjectChildRelationshipType("User", "Histories"); !ok || got != "List<UserHistory>" {
		t.Fatalf("User.Histories = %q, %v", got, ok)
	}
	index, cached := machine.jsonChildRelTypeCache.loadParent("user")
	if !org.LazyStandardSpreadEnabled() || !cached {
		t.Fatal("positive lookup did not leave a cached partial User index")
	}
	if _, present := index["groupmemberships"]; present {
		t.Fatal("GroupMemberships already present before the second lookup")
	}
	if got, ok := machine.jsonSObjectChildRelationshipType("User", "GroupMemberships"); !ok || got != "List<CollaborationGroupMember>" {
		t.Fatalf("User.GroupMemberships = %q, %v", got, ok)
	}
}
