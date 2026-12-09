package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
)

func TestSavedPaginationReaderNeighbors(t *testing.T) {
	const dir = "testdata/conformance/g2p_pagination_readers"
	path := filepath.Join(dir, "org.tsv")
	rows := readReleaseGateTSV(t, path, "ledger,case,api,route,outcome")
	type capture struct {
		line                         int
		ledger, name, route, outcome string
	}
	byAPI := map[string][]capture{}
	for i, row := range rows {
		if len(row) != 5 {
			t.Fatalf("invalid capture at %s:%d", path, i+2)
		}
		byAPI[row[2]] = append(byAPI[row[2]], capture{i + 2, row[0], row[1], row[3], row[4]})
	}
	fixture := func(name string) string {
		body, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	positive := map[string]string{"G2CReaders": fixture("G2CReaders.cls"), "G2CChecks": fixture("G2CChecks.cls")}
	invalid := map[string]string{"G2CWrong": fixture("G2CWrong.cls")}
	for version := 50; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		t.Run(api, func(t *testing.T) {
			group := byAPI[api]
			if len(group) != 31 {
				t.Fatalf("captured %d of 31 route and case rows", len(group))
			}
			index := namespaceFamilyProject(t, "", api, positive)
			checked := sema.Analyze(index)
			rejected := sema.Analyze(namespaceFamilyProject(t, "", api, invalid))
			run := Run(index, Options{SelectedClasses: []string{"G2CChecks"}, NoDiskCache: true, Parallelism: 1})
			methods := map[string]testreport.Case{}
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					methods[strings.ToLower(c.MethodName)] = c
				}
			}
			org := orgFromIndex(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
			seen := map[string]bool{}
			for _, row := range group {
				key := row.ledger + "/" + row.route + "/" + row.name
				if seen[key] {
					t.Fatalf("duplicate row for %s", key)
				}
				seen[key] = true
				t.Run(key, func(t *testing.T) {
					citation := fmt.Sprintf("NATIVE %s internal/apextest/%s:%d %s %s", row.outcome, path, row.line, row.route, api)
					t.Log(citation)
					if row.route == "named-deploy" {
						if row.name != "wrongReaderArity" {
							t.Fatal("unexpected control", row.name)
						}
						for _, d := range rejected.Diagnostics {
							if nativeDiagnosticText(d) == row.outcome {
								return
							}
						}
						t.Fatalf("%s; Glade diagnostics %v", citation, rejected.Diagnostics)
					}
					if row.outcome != "counts=1,0" {
						t.Fatalf("unexpected cursor observation %q", row.outcome)
					}
					if checked.HasErrors() {
						t.Fatalf("%s; Glade diagnostics %v", citation, checked.Diagnostics)
					}
					switch row.route {
					case "anonymous":
						_, err := runAnonymousObservation(t, runner, index, fixture(row.name+".apex"), api)
						if err != nil {
							t.Fatalf("%s; Glade: %v", citation, err)
						}
					case "saved-test":
						method, ok := methods[strings.ToLower("t"+row.name)]
						if !ok || method.Status != testreport.StatusPass {
							t.Fatalf("%s; Glade method found=%t status=%s problem=%v", citation, ok, method.Status, method.Problem)
						}
					default:
						t.Fatal("unexpected route", row.route)
					}
				})
			}
		})
	}
}
