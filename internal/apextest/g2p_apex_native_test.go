package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

const gate2ApexRoot = "testdata/conformance/g2p_apex"

// The captured component names contain their source API. The capture used the
// same source text at every version apart from these names and their references.
var gate2ApexName = regexp.MustCompile(`(G2P\w*V)50\b`)

func TestGate2ApexNeighborsNative(t *testing.T) {
	f, err := os.Open(filepath.Join(gate2ApexRoot, "org-g2p-022.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 353 || strings.Join(rows[0], "\t") != "ledger_row\tapi\troute\tsource\tobservation" {
		t.Fatal("invalid native row table")
	}
	entries, err := os.ReadDir(filepath.Join(gate2ApexRoot, "source"))
	if err != nil {
		t.Fatal(err)
	}
	behaviors := map[string]string{
		"575": "Profile field createability", "576": "runAs Profile field createability",
		"577": "String to Id conversion", "578": "Id coercion", "579": "legacy Id characters",
		"580": "dynamic FIELDS(STANDARD)", "581": "FIELDS diagnostic precedence",
		"582": "explicit namespace nested lookup", "583": "mixed version Type.forName",
	}
	byAPI := make(map[string][]int)
	var versions []string
	for i, row := range rows[1:] {
		if _, ok := byAPI[row[1]]; !ok {
			versions = append(versions, row[1])
		}
		byAPI[row[1]] = append(byAPI[row[1]], i+1)
	}
	for _, api := range versions {
		t.Run(api, func(t *testing.T) {
			major := strings.TrimSuffix(api, ".0")
			version, err := strconv.Atoi(major)
			if err != nil {
				t.Fatal(err)
			}
			materialize := func(s string) string { return gate2ApexName.ReplaceAllString(s, "${1}"+major) }
			classes, triggers := map[string]string{}, map[string]string{}
			overrides := map[string]string{}
			scripts := map[string]string{}
			for _, entry := range entries {
				filename := entry.Name()
				if version < 50 && !strings.Contains(filename, "580") && filepath.Ext(filename) != ".apex" {
					continue
				}
				text, err := os.ReadFile(filepath.Join(gate2ApexRoot, "source", filename))
				if err != nil {
					t.Fatal(err)
				}
				ext := filepath.Ext(filename)
				name := materialize(strings.TrimSuffix(filename, ext))
				switch ext {
				case ".trigger":
					triggers[name] = materialize(string(text))
				case ".cls":
					classes[name] = materialize(string(text))
					for _, v := range []string{"59", "60"} {
						if name == "G2P583Helper"+v+"V"+major {
							overrides[name] = v + ".0"
						}
					}
				case ".apex":
					scripts[name] = materialize(string(text))
				default:
					t.Fatalf("unexpected source %s", filename)
				}
			}
			index := nativeBoundaryIndexWithClassAPIs(t, api, classes, nil, overrides, nativeBoundaryMetadata{triggers: triggers})
			var tests []string
			for _, i := range byAPI[api] {
				if row := rows[i]; row[2] == "saved-test" && !slices.Contains(tests, row[3]) {
					tests = append(tests, row[3])
				}
			}
			observed := map[string]string{}
			if len(tests) > 0 {
				report := Run(index, Options{SelectedClasses: tests, SelectedMethod: "probe", Parallelism: 1, NoDiskCache: true})
				for _, suite := range report.Suites {
					for _, result := range suite.Cases {
						problem := result.Problem
						if problem == nil {
							observed[result.ClassName] = "unexpected pass"
							continue
						}
						if problem.Type == "System.AssertException" {
							if _, tail, ok := strings.Cut(problem.Message, "G2P|"); ok {
								observed[result.ClassName] = tail
								continue
							}
						}
						observed[result.ClassName] = problem.Type + ": " + problem.Message
					}
				}
			}
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			compiled, failures := compileProjectTriggers(index)
			if len(failures) > 0 {
				t.Fatalf("trigger compilation: %v", failures)
			}
			for _, trigger := range compiled {
				if err := runner.base.RegisterTrigger(trigger); err != nil {
					t.Fatal(err)
				}
			}
			for _, i := range byAPI[api] {
				row := rows[i]
				cite := fmt.Sprintf("NATIVE %s internal/apextest/%s/org-g2p-022.tsv:%d %s %s", behaviors[row[0]], gate2ApexRoot, i+1, row[2], api)
				t.Run(cite, func(t *testing.T) {
					got := observed[row[3]]
					if row[2] != "saved-test" {
						source, ok := scripts[row[3]]
						if !ok {
							t.Fatalf("%s missing source %s", cite, row[3])
						}
						requestAPI := api
						if row[2] != "anonymous" {
							requestAPI = "68.0"
						}
						analysis := sema.AnalyzeAnonymous(index, source, requestAPI)
						if analysis.HasErrors() {
							t.Fatalf("%s anonymous compile: %v", cite, analysis.Diagnostics)
						}
						prog, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: requestAPI})
						if err != nil {
							t.Fatalf("%s anonymous compile: %v", cite, err)
						}
						_, err = runner.execute(prog, func(m *vm.VM) { m.SetToolingExecuteAnonymous(true) })
						message := anonymousAssertionMessage(t, err)
						var found bool
						_, got, found = strings.Cut(message, "G2P|")
						if !found {
							t.Fatalf("%s expected assertion observation, got %s", cite, message)
						}
					}
					var actual, expected map[string]string
					if err := json.Unmarshal([]byte(row[4]), &expected); err != nil || expected == nil {
						t.Fatalf("%s invalid native record %s", cite, row[4])
					}
					if err := json.Unmarshal([]byte(got), &actual); err != nil {
						t.Fatalf("%s expected JSON, got %q", cite, got)
					}
					if !reflect.DeepEqual(actual, expected) {
						for key, want := range expected {
							if value, ok := actual[key]; !ok || value != want {
								t.Errorf("%s %s: want %q got %q", cite, key, want, value)
							}
						}
						for key := range actual {
							if _, ok := expected[key]; !ok {
								t.Errorf("%s unexpected key %s", cite, key)
							}
						}
					}
				})
			}
		})
	}
}
