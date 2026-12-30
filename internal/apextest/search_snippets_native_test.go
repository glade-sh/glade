package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// The snippet of a Case joins the marked text of each field with the term that
// the search may use, and getSnippet(field) is empty for every name. A custom
// object has none. Anonymous Apex and user mode leave out an unreadable field.
//
// NATIVE search_snippets/org.tsv anonymous, saved 50.0, 62.0, 67.0, 68.0
func TestSearchSnippetsNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/search_snippets"
	want := map[[2]string]map[string]string{}
	for _, row := range readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,outcome") {
		key := [2]string{row[1], row[2]}
		if want[key] == nil {
			want[key] = map[string]string{}
		}
		want[key][row[0]] = row[3]
	}
	anonymous, err := os.ReadFile(filepath.Join(dir, "anonymous/snippet.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for key, rows := range want {
		t.Run(key[1]+"/"+key[0], func(t *testing.T) {
			index := loadTestIndex(t, capturedProject(t, dir+"/force-app/main/default", key[0]))
			org := orgFromIndex(index)
			text := storage.StringValue
			// In the org nobody reads Hidden__c. Glade lets an administrator read a
			// custom field of a standard object without a grant, so the user who asks
			// is a Standard User with the same permission set.
			const user = storage.ID("005000000000902")
			put := func(object string, id storage.ID, fields map[string]storage.Value) {
				storage.EnsureStandardObject(&org, object)
				table := org.Objects[object]
				table.PutRecord(id, storage.Record{ID: id, Object: object, Fields: fields, System: storage.SystemFields{OwnerID: user, CreatedDate: "2026-12-28T12:00:00Z"}})
				org.Objects[object] = table
			}
			find := func(object, name string) storage.ID {
				for id, record := range org.Objects[object].Records {
					if record.Fields["Name"].String == name || object == "Profile" && storage.ProfileName(record) == name {
						return id
					}
				}
				t.Fatalf("no %s %s", object, name)
				return ""
			}
			put("User", user, map[string]storage.Value{"LastName": text("Asker"), "Username": text("asker@example.invalid"), "UserType": text("Standard"),
				"IsActive": storage.BooleanValue(true), "ProfileId": storage.IDValue(find("Profile", "Standard User"))})
			put("PermissionSetAssignment", "0Pa000000000902", map[string]storage.Value{"AssigneeId": storage.IDValue(user), "PermissionSetId": storage.IDValue(find("PermissionSet", "Snip"))})
			for object, records := range map[string][]map[string]storage.Value{
				"Case": {
					{"Subject": text("copper qzx"), "Description": text("plain"), "Hidden__c": text("copper hidden")},
					{"Subject": text("zinc qzx"), "Description": text("copper text"), "Hidden__c": text("copper hidden")},
					{"Subject": text("onlyhidden qzx"), "Hidden__c": text("copper hidden")},
				},
				"Snip__c": {
					{"Name": text("s1"), "Hidden__c": text("copper hidden"), "Shown__c": text("copper shown")},
					{"Name": text("s2"), "Hidden__c": text("copper hidden")},
				},
			} {
				prefix := map[string]string{"Case": "500", "Snip__c": org.Objects["Snip__c"].Definition.KeyPrefix}[object]
				for i, fields := range records {
					put(object, storage.ID(fmt.Sprintf("%s%012d", prefix, i+901)), fields)
				}
			}
			source, api := string(anonymous), key[0]
			if key[1] == "saved" {
				source, api = "for (String s : SnipAsk.ask()) System.debug('ROW|' + s);", "62.0"
			}
			org.APIVersion = api
			program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org}).execute(program, func(machine *vm.VM) {
				machine.SetCurrentUser(org.Objects["User"].Records[user])
			})
			if err != nil {
				t.Fatal(err)
			}
			var got, expected []string
			for _, line := range result.Debug {
				got = append(got, strings.TrimPrefix(line, "ROW|"))
			}
			for _, outcome := range rows {
				expected = append(expected, outcome)
			}
			slices.Sort(got)
			slices.Sort(expected)
			for i := range max(len(got), len(expected)) {
				if i >= len(got) || i >= len(expected) || got[i] != expected[i] {
					t.Fatalf("got\n%s\nNATIVE\n%s", strings.Join(got, "\n"), strings.Join(expected, "\n"))
				}
			}
		})
	}
}
