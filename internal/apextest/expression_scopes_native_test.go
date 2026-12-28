package apextest

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// NATIVE expression_scopes/org.tsv anonymous, istest 50.0, 62.0, 67.0, 68.0
// NATIVE trigger_variable_access/org.tsv istest 50.0, 62.0, 67.0, 68.0
// NATIVE trigger_qualified_operands/org.tsv anonymous, istest 50.0, 62.0, 67.0, 68.0
// NATIVE trigger_field_receiver/org.tsv istest 50.0, 62.0, 67.0, 68.0
// NATIVE shadowed_names/org.tsv anonymous, istest 50.0, 62.0, 67.0, 68.0
func TestExpressionScopesNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) {
		for _, family := range []string{"expression_scopes", "trigger_variable_access", "trigger_qualified_operands", "trigger_field_receiver", "shadowed_names"} {
			dir := filepath.Join("testdata", "conformance", family)
			cases := readNativeTSV(t, filepath.Join(dir, "cases.tsv"))
			rows := readRouteRows(t, dir)
			gaps := map[string]string{}
			gapPath := filepath.Join(dir, "gaps.tsv")
			if _, err := os.Stat(gapPath); !os.IsNotExist(err) {
				for _, gap := range readNativeTSV(t, gapPath) {
					for _, api := range strings.Fields(gap["apis"]) {
						gaps[gap["id"]+"/"+api] = gap["glade"]
					}
				}
			}
			seen := map[string]bool{}
			for _, api := range triggerMethodsAPIs {
				t.Run(family+"/"+api, func(t *testing.T) {
					f := newRouteRowsFixture(t, dir, api)
					if errs := f.projectErrors(); len(errs) != 0 {
						t.Errorf("native saved the project: %+v", errs)
					}
					for _, c := range cases {
						id := c["id"]
						row := routeRowFor(t, rows, id, api)
						cite := row.cite(id, dir)
						for _, other := range rows {
							r := other.fields
							if r["id"] != id || r["api"] != api {
								continue
							}
							key := id + "/" + api + "/" + r["run"]
							first := maps.Clone(row.fields)
							first["run"] = r["run"]
							if seen[key] || (r["run"] != "one" && r["run"] != "two") ||
								r["route"] != c["route"] || r["trigger_api"] != api || !maps.Equal(first, r) {
								t.Fatalf("%s: duplicate or conflicting observation %s", cite, key)
							}
							seen[key] = true
						}
						if !seen[id+"/"+api+"/one"] || !seen[id+"/"+api+"/two"] {
							t.Fatalf("%s: missing repeat", cite)
						}
						want := row.fields["outcome"]
						if c["route"] == "anonymous" {
							if row.fields["residue"] != "0" {
								t.Fatalf("%s: unexpected residue", cite)
							}
							got := turnAnonymousAnswer(t, f, c["file"])
							switch {
							case strings.Contains(want, "apex.bytecodeinterpreter.InterpreterRuntimeException:") && strings.Contains(want, "List.setBytecode("):
								// SOAP reports the failed list write as an interpreter fault.
								want = "System.RuntimeError: Internal Salesforce Error"
							case want == "ok":
								want = ""
							}
							if got != want {
								t.Errorf("%s: got %q, want %q", cite, got, want)
							}
							continue
						}
						if row.fields["compiled"] != "true" || row.fields["class_api"] != api || row.fields["residue"] != "n/a" {
							t.Fatalf("%s: invalid saved test row", cite)
						}
						actual, expected := f.istest(c["file"]), nativeTestMethods(want)
						if len(expected) == 0 || len(actual) != len(expected) {
							t.Errorf("%s: got %v, want %v", cite, actual, expected)
						}
						for method, answer := range expected {
							key := id + "." + method + "/" + api
							got := triggerIncident.ReplaceAllString(actual[method], "Fail Internal Salesforce Error: <id> ")
							if gap, ok := gaps[key]; ok {
								delete(gaps, key)
								if got == answer {
									t.Errorf("%s: remove matched gap %s", cite, key)
								}
								answer = gap
							}
							if got != answer {
								t.Errorf("%s %s: got %q, want %q", cite, method, got, answer)
							}
						}
					}
				})
			}
			if len(seen) != len(rows) || len(gaps) != 0 {
				t.Errorf("%s: replayed %d of %d, unused gaps %v", family, len(seen), len(rows), gaps)
			}
		}
	})
}

// Only addition has a captured fault for temporal values. Check that a
// subtraction updates the element and still yields the assigned value.
func TestTemporalCompoundSubtraction(t *testing.T) {
	inBothTiers(t, func(t *testing.T) {
		root := t.TempDir()
		writeTriggerMethodsSource(t, root, "DateChanges.cls", `@IsTest private class DateChanges {
			@IsTest static void subtract() {
				Date today = Date.today();
				List<Date> dates = new List<Date>{today};
				Date read = dates[0] -= 1;
				System.assertEquals(today.addDays(-1), read);
				System.assertEquals(read, dates[0]);
				Datetime stamp = Datetime.newInstanceGmt(2020, 1, 1, 1, 0, 0);
				List<Datetime> times = new List<Datetime>{stamp};
				Datetime changed = times[0] -= 1;
				System.assertEquals(stamp.addDays(-1), changed);
				System.assertEquals(changed, times[0]);
			}
		}`, "62.0")
		checkSingleMethodRun(t, root)
	})
}
