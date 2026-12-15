package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestIndexedSOSLParentNativeConformance(t *testing.T) {
	const folder = "testdata/conformance/sosl_fidelity/r3g5-31/"
	read := func(name string) string {
		t.Helper()
		raw, err := os.ReadFile(folder + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	seed := read("seed.apex")
	search := read("search.apex")
	for _, line := range strings.Split(strings.TrimSpace(read("org.tsv")), "\n")[1:] {
		row := strings.Split(line, "\t")
		saved := row[0] == "r3g5_31_search_saved"
		if !saved && row[0] != "r3g5_31_search_anonymous" {
			continue
		}
		name := row[1]
		if saved {
			name = "saved/" + name
		}
		t.Run(name, func(t *testing.T) {
			index := typesys.Index{}
			org := orgFromIndex(index)
			machine := vm.New(nil)
			machine.SetOrg(&org)
			if _, err := runSOSLAnonymous(t, machine, index, row[1], seed); err != nil {
				t.Fatal(err)
			}
			searchMachine := vm.New(nil)
			searchMachine.SetOrg(machine.Org)
			body := search + "\nSystem.debug(observed);"
			if saved {
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row[6]))
				class := filepath.Join(root, "force-app/main/default/classes/GladeCapIndexedSearch.cls")
				writeFile(t, class, "public class GladeCapIndexedSearch { public static String observe() {\n"+search+"\nreturn observed; } }")
				writeFile(t, class+"-meta.xml", "<ApexClass><apiVersion>"+row[6]+"</apiVersion></ApexClass>")
				index = loadTestIndex(t, root)
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: machine.Org})
				searchMachine = runner.newMachine()
				body = "System.debug(GladeCapIndexedSearch.observe());"
			}
			result, err := runSOSLAnonymous(t, searchMachine, index, row[1], body)
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Debug) != 1 || result.Debug[0] != row[5] {
				t.Fatalf("got %q, native %q", result.Debug, row[5])
			}
		})
	}
}

const indexedSOSLParentSeed = "Account a = new Account(Name='Ivory Alder'); insert a; Contact c = new Contact(LastName='Lornwick', AccountId=a.Id); insert c;"

var indexedSOSLParentSearches = []struct{ name, search string }{
	{"extra_field", "List<List<SObject>> g = [FIND 'Lornwick*' IN ALL FIELDS RETURNING Contact(Id, LastName, Account.Name)];"},
	{"leading_parent", "List<List<SObject>> g = [FIND 'Lornwick*' IN ALL FIELDS RETURNING Contact(Account.Name, Id)];"},
	{"name_fields", "List<List<SObject>> g = [FIND 'Lornwick*' IN NAME FIELDS RETURNING Contact(Id, Account.Name)];"},
}

// Exercise the relationship projection across the supported source versions.
func TestIndexedSOSLParentGenericPathCompaction(t *testing.T) {
	for _, tc := range indexedSOSLParentSearches {
		for _, api := range []string{"50.0", "58.0", "62.0", "68.0"} {
			t.Run(tc.name+"/"+api, func(t *testing.T) {
				index := typesys.Index{}
				org := orgFromIndex(index)
				machine := vm.New(nil)
				machine.SetOrg(&org)
				if _, err := runSOSLAnonymous(t, machine, index, api, indexedSOSLParentSeed); err != nil {
					t.Fatal(err)
				}
				searchMachine := vm.New(nil)
				searchMachine.SetOrg(machine.Org)
				body := tc.search + "\nSystem.debug(((Contact) g[0][0]).Account.Name);"
				result, err := runSOSLAnonymous(t, searchMachine, index, api, body)
				if err != nil {
					t.Fatal(err)
				}
				if len(result.Debug) != 1 || result.Debug[0] != "Ivory Alder" {
					t.Fatalf("got %q", result.Debug)
				}
			})
		}
	}
}

func TestIndexedSOSLParentPathsNativeConformance(t *testing.T) {
	raw, err := os.ReadFile("testdata/conformance/sosl_fidelity/r3g5-31/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	const parentName = "((Contact) g[0][0]).Account.Name"
	nativeParent := func(t *testing.T, name, route string) string {
		t.Helper()
		prefix := "r3g5_31_" + name + "\t68.0\t" + route + "\t"
		for _, line := range strings.Split(string(raw), "\n") {
			if strings.HasPrefix(line, prefix) {
				row := strings.Split(line, "\t")
				if len(row) <= 5 || row[5] == "" {
					t.Fatalf("missing native observation for %s/%s", name, route)
				}
				return row[5]
			}
		}
		t.Fatalf("missing native observation for %s/%s", name, route)
		return ""
	}
	runAnonymous := func(t *testing.T, body string) vm.Result {
		t.Helper()
		index := typesys.Index{}
		org := orgFromIndex(index)
		machine := vm.New(nil)
		machine.SetOrg(&org)
		if _, err := runSOSLAnonymous(t, machine, index, "68.0", indexedSOSLParentSeed); err != nil {
			t.Fatal(err)
		}
		search := vm.New(nil)
		search.SetOrg(machine.Org)
		got, err := runSOSLAnonymous(t, search, index, "68.0", body)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	for _, tc := range indexedSOSLParentSearches {
		t.Run(tc.name+"/explicit_user_mode", func(t *testing.T) {
			// API 68 defaults to user mode in these captures. Select it
			// explicitly and inspect the relationship before Apex reads it.
			query := strings.TrimSuffix(tc.search, "];") + " WITH USER_MODE];"
			got := runAnonymous(t, query+"Contact hit = (Contact) g[0][0];")
			name := got.Vars["hit"].Fields["Account"].Fields["Name"]
			want := nativeParent(t, tc.name, "anonymous")
			if name.Kind != vm.ValueString || name.Text != want {
				t.Fatalf("projected Account.Name = %v, native %q", name, want)
			}
		})
		for _, route := range []string{"anonymous", "istest"} {
			t.Run(tc.name+"/"+route, func(t *testing.T) {
				want := nativeParent(t, tc.name, route)
				if route == "anonymous" {
					got := runAnonymous(t, tc.search+"System.debug("+parentName+");")
					if len(got.Debug) != 1 || got.Debug[0] != want {
						t.Fatalf("got %q, native %q", got.Debug, want)
					}
					return
				}
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
				class := filepath.Join(root, "force-app/main/default/classes/GladeInt6SOSLReview.cls")
				source := fmt.Sprintf(`@IsTest private class GladeInt6SOSLReview {
					@IsTest static void observe() {
						%s
						Test.setFixedSearchResults(new List<Id>{c.Id});
						%s
						System.assertEquals('%s', %s);
					}
				}`, indexedSOSLParentSeed, tc.search, want, parentName)
				writeFile(t, class, source)
				writeFile(t, class+"-meta.xml", "<ApexClass><apiVersion>68.0</apiVersion></ApexClass>")
				run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
				if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
					t.Fatalf("native parent %q, got %+v", want, run)
				}
			})
		}
	}
}
