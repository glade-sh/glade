package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE parent_key_access/org.tsv, anonymous and saved Apex.
func TestParentKeyAccess(t *testing.T) {
	const dir = "testdata/conformance/parent_key_access"
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue,run")
	type gapKey struct{ id, api string }
	gaps := map[gapKey][2]string{}
	var listed [][]string // no gaps.tsv: every row answers like Salesforce
	if _, err := os.Stat(filepath.Join(dir, "gaps.tsv")); err == nil {
		listed = readReleaseGateTSV(t, filepath.Join(dir, "gaps.tsv"), "id,apis,native,glade")
	}
	for _, entry := range listed {
		for _, api := range strings.Fields(entry[1]) {
			key := gapKey{entry[0], api}
			if _, found := gaps[key]; found || entry[2] == entry[3] {
				t.Fatalf("invalid gap: %v", entry)
			}
			gaps[key] = [2]string{entry[2], entry[3]}
		}
	}
	byAPI := map[string][][]string{}
	for _, row := range rows {
		byAPI[row[1]] = append(byAPI[row[1]], row)
	}
	if len(byAPI) != 4 || len(rows) != 180 {
		t.Fatalf("got %d APIs, %d rows", len(byAPI), len(rows))
	}
	checked := map[gapKey]int{}
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		for _, bound := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/bound=%v", api, bound), func(t *testing.T) {
				defer vm.SetBoundTier(bound)()
				f := newRouteRowsFixture(t, dir, api)
				answers := map[string]string{}
				for _, suite := range Run(f.index, Options{NoDiskCache: true, Parallelism: 1}).Suites {
					for _, c := range suite.Cases {
						id := c.ClassName + "." + c.MethodName
						if c.Problem == nil {
							t.Fatalf("%s returned without an observation", id)
						}
						answers[id] = c.Problem.Type + ": " + c.Problem.ResultMessage()
					}
				}
				if len(answers) != 8 {
					t.Fatalf("got %d saved methods", len(answers))
				}
				seen := map[[2]string]bool{}
				for _, row := range byAPI[api] {
					id, run := row[0], row[9]
					key := [2]string{id, run}
					if seen[key] || (run != "one" && run != "two") || (strings.HasPrefix(id, "direct") && run != "two") || row[7] != "n/a" {
						t.Fatalf("bad capture %v", row)
					}
					seen[key] = true
					switch row[2] {
					case "anonymous":
						if row[8] != "0" || (row[6] != "n/a" && row[6] != api) || (row[3] != "True" && row[3] != "False") || row[4] != "False" {
							t.Fatalf("bad anonymous capture %v", row)
						}
						if _, ok := answers[id]; !ok {
							compiled, answer := f.anonymous(id + ".apex")
							if !compiled {
								answer = "compile: " + answer
							}
							answers[id] = answer
						}
					case "istest":
						if row[3] != "true" || row[8] != "n/a" || row[6] != api || row[4] != "Fail" {
							t.Fatalf("bad saved capture %v", row)
						}
					default:
						t.Fatalf("bad route %v", row)
					}
					want := row[5]
					if row[3] == "False" {
						want = "compile: " + want
					}
					got := answers[id]
					if expected, ok := gaps[gapKey{id, api}]; ok {
						if [2]string{want, got} != expected {
							t.Errorf("%s gap changed: native %q, Glade %q", id, want, got)
						}
						if run == "two" {
							checked[gapKey{id, api}]++
						}
					} else if got != want {
						t.Errorf("DIFFERS\t%s\t%s\t%s\t%v\t%s\t%s", id, api, run, bound, want, got)
					}
				}
				if len(answers) != 29 || len(seen) != 45 {
					t.Fatalf("%d answers and %d rows", len(answers), len(seen))
				}
			})
		}
	}
	for key := range gaps {
		if checked[key] != 2 {
			t.Errorf("unreplayed gap %v", key)
		}
	}
}

// Granting the field restores a dynamic write. A different field's grant
// does not. Check both sides of the change in default DML mode.
func TestAnonymousParentKeyGrant(t *testing.T) {
	for _, api := range []string{"57.0", "58.0", "66.0", "67.0"} {
		f := newRouteRowsFixture(t, "testdata/conformance/parent_key_access", api)
		for _, bound := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/bound=%v", api, bound), func(t *testing.T) {
				defer vm.SetBoundTier(bound)()
				machine, release := f.rowMachine()
				defer release()
				machine.SetSOAPExecuteAnonymous(true)
				grantAdminFieldAccess(machine.Org, "Account", "SingleKey__c")
				program, err := vm.CompileAnonymousWithOptions(`
Account row=new Account();
row.put('SingleKey__c','granted');
System.assertEquals('granted',row.get('SingleKey__c'));
Boolean denied=false;
try { row.put('SharedKey__c','hidden'); }
catch(SObjectException e) { denied=true; }
System.assert(denied);
`, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := machine.Execute(program); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
