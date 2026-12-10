package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestDataWeaveScriptOutcomesNativeConformance(t *testing.T) {
	useNativeDataWeaveToolchain(t)
	dir := filepath.Join("testdata", "conformance", "dataweave_script_outcomes")
	body, err := os.ReadFile(filepath.Join(dir, "observe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	cases := readNativeTSV(t, filepath.Join(dir, "cases.tsv"))
	type key struct{ id, api, route string }
	rows := make(map[key]map[string]string)
	for _, row := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
		k := key{row["id"], row["api"], row["route"]}
		if rows[k] != nil {
			t.Fatalf("duplicate native row %v", k)
		}
		rows[k] = row
	}
	apis := []string{"50.0", "62.0", "67.0", "68.0"}
	expected := make(map[key]bool)
	for _, c := range cases {
		for _, api := range strings.Split(c["apis"], ",") {
			for _, route := range strings.Split(c["routes"], ",") {
				k := key{c["id"], api, route}
				if expected[k] || rows[k] == nil || !slices.Contains(apis, api) {
					t.Fatalf("duplicate, missing or untested native row %v", k)
				}
				expected[k] = true
			}
		}
	}
	if len(rows) != len(expected) {
		t.Fatalf("got %d native rows for %d cases and routes", len(rows), len(expected))
	}
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			base := filepath.Join(root, "force-app", "main", "default")
			var methods []string
			type probe struct{ id, source string }
			var anonymous []probe
			for _, c := range cases {
				id := c["id"]
				if !slices.Contains(strings.Split(c["apis"], ","), api) {
					continue
				}
				rejected := false
				for _, route := range strings.Split(c["routes"], ",") {
					k := key{id, api, route}
					row := rows[k]
					value, err := strconv.Unquote(row["value"])
					if err != nil {
						t.Fatalf("%v: %v", k, err)
					}
					outcome := row["outcome"]
					if route == "deploy" {
						if outcome != "reject" || value == "" {
							t.Fatalf("unexpected deployment outcome %v: %s %q", k, outcome, value)
						}
						rejected = true
						continue
					}
					if outcome != "return" && outcome != "throw" {
						t.Fatalf("unexpected execution outcome %v: %q", k, outcome)
					}
					check := fmt.Sprintf("String resourceName = %s;\n%s\nSystem.assertEquals(new List<String>{%s, %s}, observation, resourceName);",
						reApexLiteral(id), body, reApexLiteral(outcome), reApexLiteral(value))
					switch route {
					case "anonymous":
						anonymous = append(anonymous, probe{id, check})
					case "istest":
						methods = append(methods, fmt.Sprintf("@IsTest static void %s() {\n%s\n}", id, check))
					default:
						t.Fatalf("unexpected native route %v", k)
					}
				}
				// Only resources accepted by the Metadata API existed for the Apex calls.
				if !rejected {
					source, err := strconv.Unquote(c["source"])
					if err != nil {
						t.Fatalf("%s: %v", id, err)
					}
					path := filepath.Join(base, "dw", id+".dwl")
					writeFile(t, path, source)
					writeFile(t, path+"-meta.xml", fmt.Sprintf(`<DataWeaveResource xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><isGlobal>false</isGlobal></DataWeaveResource>`, api))
				}
			}
			path := filepath.Join(base, "classes", "TransformObservationTest.cls")
			writeFile(t, path, "@IsTest private class TransformObservationTest {\n"+strings.Join(methods, "\n")+"\n}")
			writeFile(t, path+"-meta.xml", fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
			index := loadTestIndex(t, root)
			org := orgFromIndex(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			for _, probe := range anonymous {
				t.Run("anonymous/"+probe.id, func(t *testing.T) {
					if _, err := runAnonymousObservation(t, runner, index, probe.source, api); err != nil {
						t.Fatal(err)
					}
				})
			}
			run := Run(index, Options{})
			if got := run.Summary(); len(methods) == 0 || got.Total != len(methods) || got.Passed != len(methods) {
				for _, suite := range run.Suites {
					for _, c := range suite.Cases {
						if c.Problem != nil {
							t.Errorf("%s: %s", c.MethodName, c.Problem.Message)
						}
					}
				}
				t.Fatalf("saved methods: %+v, want %d passes", got, len(methods))
			}
		})
	}
}
