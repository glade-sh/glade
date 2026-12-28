package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const qualifiedMembers = "testdata/conformance/qualified_members"

func qualifiedFixture(t *testing.T, api string, namespaced bool) *routeRowsFixture {
	t.Helper()
	return newRouteRowsFixture(t, qualifiedMembers, api, func(root string) {
		if namespaced {
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`","namespace":"sample"}`)
			// Exercise the same typed arguments from a saved test body.
			path := filepath.Join(root, "force-app", "main", "default", "classes", "ChildInputTest.cls")
			writeFile(t, path, `@IsTest private class ChildInputTest {
                @IsTest static void childNames() {
                    TimeSheetEntry entry = new TimeSheetEntry();
                    String payload = '{"TimeSheetEntries":{"records":[]}}';
                    try {
                        JSON.deserializeStrict(payload,Shift.class);
                        System.assert(false, 'accepted an unnamed relationship');
                    } catch (JSONException e) {
                        System.assertEquals('No such column \'TimeSheetEntries\' on sobject of type Shift',e.getMessage());
                    }
                    System.assertNotEquals(null,JSON.deserializeStrict(payload,TimeSheet.class));
                }
            }`)
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
		}
		// The capture driver deployed each helper at each API.
		dir := filepath.Join(root, "force-app", "main", "default", "classes")
		for _, base := range []string{"EntryFields", "EventMap"} {
			body, err := os.ReadFile(filepath.Join(dir, base+".cls"))
			if err != nil {
				t.Fatal(err)
			}
			for _, version := range []string{"65", "66"} {
				name := base + "_" + version
				path := filepath.Join(dir, name+".cls")
				writeFile(t, path, strings.ReplaceAll(string(body), base, name))
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+version+".0</apiVersion></ApexClass>")
			}
		}
	})
}

// NATIVE qualified_members/org.tsv:2-41 saved and anonymous, including the
// API 65 and 66 callers in both orders in one transaction.
func TestQualifiedMemberRoutes(t *testing.T) {
	rows := readRouteRows(t, qualifiedMembers)
	if len(rows) != 40 {
		t.Fatalf("got %d observations, want 40", len(rows))
	}
	inBothTiers(t, func(t *testing.T) {
		fixtures := map[string]*routeRowsFixture{}
		for _, row := range rows {
			id, api := row.fields["id"], row.fields["api"]
			if fixtures[api] == nil {
				fixtures[api] = qualifiedFixture(t, api, false)
			}
			t.Run(id+"/"+api, func(t *testing.T) {
				got := declaredTypeAnonymous(fixtures[api], id+".apex")
				if want := row.fields["outcome"]; got != want || want == "" {
					t.Errorf("%s\ngot %q, want %q", row.cite(id, qualifiedMembers), got, want)
				}
			})
		}
	})
}

// NATIVE qualified_members/org.tsv:2-5. Both methods are viable. Check the
// instance call independently of writes and static calls.
func TestInheritedStaticMethodReceiver(t *testing.T) {
	classes := map[string]string{}
	for _, name := range []string{"RelayRoot", "RelayWorker", "RelayService", "RelayCaller"} {
		data, err := os.ReadFile(filepath.Join(qualifiedMembers, "project", "force-app", "main", "default", "classes", name+".cls"))
		if err != nil {
			t.Fatal(err)
		}
		classes[name] = string(data)
	}
	checkApexStatements(t, "68.0", classes, nil, `
        RelayCaller c = new RelayCaller();
        for (Integer i = 0; i < 3; i++) {
            System.assertEquals('field',c.instanceCall());
            System.assertEquals('field',RelayRoot.relayService.run());
            System.assertEquals('type',RelayService.run());
        }
    `)
}

// NATIVE qualified_members/org.tsv:10-13 and namespaced.tsv:2-5.
// Load the child before resolving its plural on named and unnamed parents.
func TestNamespacedStandardChildJSON(t *testing.T) {
	plain := readRouteRows(t, qualifiedMembers)
	rows := readNativeTSV(t, filepath.Join(qualifiedMembers, "namespaced.tsv"))
	if len(rows) != 4 {
		t.Fatalf("got %d observations, want 4", len(rows))
	}
	inBothTiers(t, func(t *testing.T) {
		for _, row := range rows {
			api := row["api"]
			t.Run(api, func(t *testing.T) {
				f := qualifiedFixture(t, api, true)
				if f.index.Project.Namespace == "" {
					t.Fatal("missing namespace")
				}
				t.Run("saved", func(t *testing.T) {
					if got := f.istest("ChildInputTest")["childNames"]; got != "Pass" {
						t.Errorf("saved strict JSON: %q", got)
					}
				})
				for id, want := range map[string]string{"children": routeRowFor(t, plain, "children", api).fields["outcome"], "contact": strings.ReplaceAll(row["outcome"], "&#124;", "|")} {
					t.Run(id, func(t *testing.T) {
						if got := declaredTypeAnonymous(f, id+".apex"); got != want || want == "" {
							t.Errorf("got %q, want %q", got, want)
						}
					})
				}
			})
		}
	})
}
