package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

const foreignApprovalFixture = "testdata/conformance/g2p_approval_foreign"

func TestForeignApprovalRoutingNative(t *testing.T) {
	testForeignApprovalCases(t, foreignApprovalFixture+"/routing", "GateRouting")
}

func testForeignApprovalCases(t *testing.T, dir, classPrefix string) {
	t.Helper()
	rows := readReleaseGateTSV(t, dir+"/org.tsv", "api,route,group,variant,mode,observation")
	groups := readReleaseGateTSV(t, dir+"/cases.tsv", "ledger_row,group,variants,modes")
	body, err := os.ReadFile(dir + "/body.apex")
	if err != nil {
		t.Fatal(err)
	}
	type observation struct {
		line  int
		value string
	}
	byVersion := map[string]map[string]observation{}
	for i, r := range rows {
		if byVersion[r[0]] == nil {
			byVersion[r[0]] = map[string]observation{}
		}
		key := strings.Join(r[1:5], "/")
		if _, ok := byVersion[r[0]][key]; ok {
			t.Fatalf("duplicate observation at line %d", i+2)
		}
		byVersion[r[0]][key] = observation{i + 2, r[5]}
	}
	if len(byVersion) != 19 {
		t.Fatalf("captured %d APIs, want 19", len(byVersion))
	}
	for version := 50; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(foreignApprovalFixture+"/project")); err != nil {
				t.Fatal(err)
			}
			projectFile := filepath.Join(root, "sfdx-project.json")
			metadata, err := os.ReadFile(projectFile)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, projectFile, strings.ReplaceAll(string(metadata), "68.0", api))
			class := classPrefix + strings.TrimSuffix(api, ".0") + "Test"
			apexList := func(values []string) string { return "new List<String>{'" + strings.Join(values, "','") + "'}" }
			var classSource strings.Builder
			fmt.Fprintf(&classSource, "@IsTest private class %s { static List<String> observe(List<String> variants,List<String> modes) {\n%s\nreturn observed;\n}\n", class, body)
			type group struct {
				name, declarations string
				probes             []string
			}
			var batches []group
			methodKeys := map[string]string{}
			for _, g := range groups {
				variants, modes := strings.Fields(g[2]), strings.Fields(g[3])
				batch := group{name: g[1], declarations: "List<String> variants=" + apexList(variants) + "; List<String> modes=" + apexList(modes) + ";"}
				for i, variant := range variants {
					for j, mode := range modes {
						method := fmt.Sprintf("%s_%d_%d", g[1], i, j)
						key := strings.Join([]string{g[1], variant, mode}, "/")
						fmt.Fprintf(&classSource, "@IsTest static void %s() { System.assert(false, 'GATEOBS|'+observe(%s,%s)[0]+'|ENDGATE'); }\n", method, apexList([]string{variant}), apexList([]string{mode}))
						batch.probes = append(batch.probes, key)
						methodKeys[method] = key
					}
				}
				batches = append(batches, batch)
			}
			path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
			writeFile(t, path, classSource.String()+"}")
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			index := loadTestIndex(t, root)
			if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native fixture compiled at %s: %v %v", api, index.Diagnostics, analysis.Diagnostics)
			}
			if len(byVersion[api]) != 2*len(methodKeys) {
				t.Fatalf("API %s has %d observations, expected %d", api, len(byVersion[api]), 2*len(methodKeys))
			}
			compare := func(t *testing.T, route, key, payload string) {
				t.Helper()
				row, ok := byVersion[api][route+"/"+key]
				if !ok {
					t.Fatal("missing native observation")
				}
				t.Logf("NATIVE approval %s internal/apextest/%s/org.tsv:%d %s %s", key, dir, row.line, route, api)
				var got, want any
				if err := json.Unmarshal([]byte(row.value), &want); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal([]byte(payload), &got); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("Glade %v\nSalesforce %v", got, want)
				}
			}
			// Each anonymous group shares the transaction that Salesforce used for these variants and modes.
			t.Run("anonymous", func(t *testing.T) {
				org := orgFromIndex(index)
				org.APIVersion = api
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				for _, batch := range batches {
					t.Run(batch.name, func(t *testing.T) {
						source := batch.declarations + "\n" + string(body) + "\nSystem.debug('GATEOBS|'+JSON.serialize(observed)+'|ENDGATE');"
						program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
						if err != nil {
							t.Fatal(err)
						}
						result, err := runner.execute(program)
						if err != nil {
							t.Fatal(err)
						}
						if len(result.Debug) != 1 {
							t.Fatalf("got %d debug messages, expected one observation group", len(result.Debug))
						}
						var payloads []string
						if err := json.Unmarshal([]byte(foreignApprovalPayload(t, result.Debug[0])), &payloads); err != nil {
							t.Fatal(err)
						}
						if len(payloads) != len(batch.probes) {
							t.Fatalf("got %d observations, expected %d", len(payloads), len(batch.probes))
						}
						for i, key := range batch.probes {
							t.Run(strings.TrimPrefix(key, batch.name+"/"), func(t *testing.T) { compare(t, "anonymous", key, payloads[i]) })
						}
					})
				}
			})
			// The scratch org runs the current platform release. The class metadata selects
			// the saved source API for each method transaction.
			t.Run("istest", func(t *testing.T) {
				report := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
				if len(report.Suites) != 1 || len(report.Suites[0].Cases) != len(methodKeys) {
					t.Fatalf("unexpected saved test selection: %+v", report.Summary())
				}
				seen := map[string]bool{}
				for _, c := range report.Suites[0].Cases {
					key, ok := methodKeys[c.MethodName]
					if !ok || seen[c.MethodName] || c.ClassName != class {
						t.Fatalf("unexpected or duplicate test %s.%s", c.ClassName, c.MethodName)
					}
					seen[c.MethodName] = true
					t.Run(key, func(t *testing.T) {
						if c.Status != testreport.StatusFail || c.Problem == nil || !strings.HasSuffix(c.Problem.Type, "AssertException") {
							t.Fatalf("saved test did not report its observation: status=%s problem=%+v", c.Status, c.Problem)
						}
						compare(t, "istest", key, foreignApprovalPayload(t, c.Problem.Message))
					})
				}
			})
		})
	}
}

func foreignApprovalPayload(t *testing.T, message string) string {
	t.Helper()
	_, payload, ok := strings.Cut(message, "GATEOBS|")
	if !ok || !strings.HasSuffix(payload, "|ENDGATE") {
		t.Fatal("incomplete observation")
	}
	return strings.TrimSuffix(payload, "|ENDGATE")
}
