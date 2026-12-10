package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestG2PSubscriberQueryOptions(t *testing.T) {
	const dir = "testdata/conformance/g2p_subscriber_query_options"
	const table = dir + "/org.tsv"
	f, err := os.Open(table)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	cases := []string{"plain", "nullOption", "explicitTrue"}
	routes := map[string]string{"saved": "saved-test", "helper": "subscriber-helper", "triggerRoute": "subscriber-trigger"}
	if len(rows) != 1+19*len(cases)*len(routes) || !slices.Equal(rows[0], []string{"api", "route", "case", "outcome"}) {
		t.Fatal("incomplete subscriber query options matrix")
	}
	type key struct{ api, route, mode string }
	byKey := make(map[key]int)
	for i, row := range rows[1:] {
		k := key{row[0], row[1], row[2]}
		if _, exists := byKey[k]; exists {
			t.Fatalf("duplicate oracle row %v", row)
		}
		byKey[k] = i + 1
	}
	for api := 50; api <= 68; api++ {
		v := strconv.Itoa(api)
		t.Run(v, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			for _, template := range []string{"G2BDirectZAPI.cls", "G2BCallerZAPI.cls", "G2BHelpZAPI.cls", "G2BTriggerZAPI.trigger"} {
				body, err := os.ReadFile(filepath.Join(dir, template))
				if err != nil {
					t.Fatal(err)
				}
				kind, folder := "ApexClass", "classes"
				if strings.HasSuffix(template, ".trigger") {
					kind, folder = "ApexTrigger", "triggers"
				}
				version := api
				if template == "G2BCallerZAPI.cls" {
					version = 68
					if api == 68 {
						version = 67
					}
				}
				name := strings.ReplaceAll(template, "ZAPI", v)
				path := filepath.Join(root, "force-app/main/default", folder, name)
				writeFile(t, path, strings.ReplaceAll(string(body), "ZAPI", v))
				writeFile(t, path+"-meta.xml", fmt.Sprintf(`<%[1]s xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%[2]d.0</apiVersion><status>Active</status></%[1]s>`, kind, version))
			}
			run := Run(loadTestIndex(t, root), Options{
				NoDiskCache: true, Parallelism: 1, SelectedClasses: []string{"G2BDirect" + v, "G2BCaller" + v},
			})
			if len(run.Suites) != 2 {
				t.Fatalf("expected both saved test classes, got %+v", run.Summary())
			}
			seen := make(map[string]bool)
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					route := routes[result.MethodName]
					if route == "" || seen[route] || result.Problem == nil || result.Problem.Type != "System.AssertException" {
						t.Fatalf("missing or duplicate observation for %s: %+v", result.MethodName, result)
					}
					seen[route] = true
					raw, ok := strings.CutPrefix(result.Problem.ResultMessage(), "Assertion Failed: G2B|")
					var actual []string
					if !ok || json.Unmarshal([]byte(raw), &actual) != nil || len(actual) != len(cases) {
						t.Fatalf("invalid observation for %s: %s", route, result.Problem.ResultMessage())
					}
					for i, mode := range cases {
						line, found := byKey[key{v + ".0", route, mode}]
						if !found {
							t.Fatalf("missing native %s %s %s", v, route, mode)
						}
						want := rows[line][3]
						t.Run(route+"/"+mode, func(t *testing.T) {
							t.Logf("NATIVE %s %s:%d %s %s.0", want, table, line+1, route, v)
							if actual[i] != want {
								t.Fatalf("queryWithBinds(%s): native %q, Glade %q", mode, want, actual[i])
							}
						})
					}
				}
			}
			if len(seen) != len(routes) {
				t.Fatal("missing subscriber route")
			}
		})
	}
}
