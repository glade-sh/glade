package apextest

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

const eventBusGateDir = "testdata/conformance/g2p_eventbus"

// The capture uses disjoint class names for every source version. Build the
// project reachable from the captured entry, including its paired trigger.
var eventBusGateIdentifier = regexp.MustCompile(`[A-Za-z_]\w*`)

type eventBusGateSource struct {
	kind, name, api, body string
	saved                 bool
}

func eventBusGateRows(t *testing.T, path, header string) [][]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(eventBusGateDir, path))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(lines) < 2 || lines[0] != header {
		t.Fatalf("invalid capture header or empty table in %s", path)
	}
	result := make([][]string, len(lines)-1)
	for i, line := range lines[1:] {
		result[i] = strings.Split(line, "\t")
		if len(result[i]) != strings.Count(header, "\t")+1 {
			t.Fatalf("invalid capture column count at %s:%d", path, i+2)
		}
	}
	return result
}

type eventBusGateSources map[string][]eventBusGateSource

// project follows references to the captured classes. Trigger fixtures use
// their unique names as Contact markers, linking the matching trigger as well.
func (s eventBusGateSources) project(t *testing.T, api string, roots []string, rejected string) typesys.Index {
	t.Helper()
	files, provider := map[string]string{}, map[string]string{}
	seen := map[string]bool{}
	for len(roots) > 0 {
		name := roots[len(roots)-1]
		roots = roots[:len(roots)-1]
		if seen[name] {
			continue
		}
		seen[name] = true
		for _, u := range s[name] {
			if !u.saved && u.name != rejected {
				continue
			}
			switch u.kind {
			case "trigger":
				if api != u.api {
					t.Fatalf("unexpected trigger version %s in project %s", u.api, api)
				}
				path := "triggers/" + name + ".trigger"
				files[path], files[path+"-meta.xml"] = u.body, gapTriggerMeta(u.api)
			case "cls":
				path := "classes/" + name + ".cls"
				files[path], files[path+"-meta.xml"] = u.body, gapClassMeta(u.api)
			case "VARS":
				path := "classes/" + name + ".cls"
				provider[path], provider[path+"-meta.xml"] = u.body, gapClassMeta(u.api)
			default:
				t.Fatalf("unknown source kind %s", u.kind)
			}
			roots = append(roots, eventBusGateIdentifier.FindAllString(u.body, -1)...)
		}
	}
	root := gapNeighborProject(t, api, files)
	if len(provider) > 0 {
		writeFile(t, filepath.Join(root, "glade.yml"), "project:\n  managedPackageDependencies: [\"VARS:provider\"]\n")
		writeFile(t, filepath.Join(root, "provider/sfdx-project.json"), `{"namespace":"VARS","sourceApiVersion":"45.0","packageDirectories":[{"path":"force-app","default":true}]}`)
		for path, text := range provider {
			writeFile(t, filepath.Join(root, "provider/force-app/main/default", path), text)
		}
	}
	return loadTestIndex(t, root)
}

// Each source version shares one project containing its successfully deployed
// components. Tests retain separate transactions and anonymous requests clone
// the frozen VM. A rejected deployment gets its own project to avoid changing
// the state visible to later requests.
func TestEventBusGateNativeRows(t *testing.T) {
	units := eventBusGateSources{}
	for _, f := range eventBusGateRows(t, "sources.tsv", "kind\tname\tapi\tsaved\tsource") {
		units[f[1]] = append(units[f[1]], eventBusGateSource{kind: f[0], name: f[1], api: f[2], body: f[4], saved: f[3] == "true"})
	}
	type capture struct {
		line                                         int
		ledger, name, api, route, outcome, op, input string
		success                                      bool
	}
	groups := map[string][]capture{}
	var runs []string
	rows := eventBusGateRows(t, "org.tsv", "ledger\tcase\tapi\troute\toutcome\tsuccess\toperation\tinput")
	for i, r := range rows {
		run := r[2]
		if r[0] == "1843" && r[6] != "inventory" {
			run = "all/" + run // Replay the separate namespace capture under the inventory check.
		}
		if _, ok := groups[run]; !ok {
			runs = append(runs, run)
		}
		if r[5] != "true" && r[5] != "false" {
			t.Fatalf("invalid success field on line %d", i+2)
		}
		groups[run] = append(groups[run], capture{i + 2, r[0], r[1], r[2], r[3], r[4], r[6], r[7], r[5] == "true"})
	}
	for _, run := range runs {
		t.Run(run, func(t *testing.T) {
			records := groups[run]
			api := records[0].api
			t.Cleanup(InvalidateRuntimeCaches)
			if api == "all" {
				if len(records) != 1 || records[0].ledger != "1843" || records[0].op != "inventory" || records[0].input != "SELECT Name, NamespacePrefix FROM ApexClass WHERE NamespacePrefix != null" {
					t.Fatal("unexpected namespace inventory capture")
				}
				want := []string{
					"lexical_vs_packaged_inherited/anonymous", "lexical_vs_packaged_inherited/isTest", "lexical_vs_packaged_inherited/named",
					"lexical_vs_packaged_wrong_return/named", "qualified_provider_control/anonymous",
				}
				for _, version := range []string{"62.0", "67.0"} {
					var got []string
					for _, row := range groups["all/"+version] {
						got = append(got, row.name+"/"+row.route)
					}
					slices.Sort(got)
					if !slices.Equal(got, want) {
						t.Fatalf("ledger 1843 at API %s: got %v, want %v", version, got, want)
					}
				}
				return
			}
			var roots, tests []string
			for _, row := range records {
				if row.op == "anon" || row.success {
					roots = append(roots, eventBusGateIdentifier.FindAllString(row.input, -1)...)
				}
				if row.op == "test" {
					class, _, ok := strings.Cut(row.input, ".")
					if !ok {
						t.Fatalf("invalid saved test %s", row.input)
					}
					tests = append(tests, class)
				}
			}
			index := units.project(t, api, roots, "")
			acceptedErrors := eventBusGateErrors(index, sema.Analyze(index).Diagnostics)
			var runner *conformanceRunner
			testCases := map[string]testreport.Case{}
			for _, row := range records {
				t.Run(row.ledger+"/"+row.name+"/"+row.route, func(t *testing.T) {
					t.Logf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", row.outcome, eventBusGateDir, row.line, row.route, api)
					var failures []string
					switch row.op {
					case "cls", "trigger":
						sources, ok := units[row.input]
						found := false
						for _, u := range sources {
							if u.kind == row.op && u.api == api && u.saved == row.success {
								found = true
								break
							}
						}
						if !ok || !found {
							t.Fatalf("missing captured source %s", row.input)
						}
						if row.success {
							failures = acceptedErrors
						} else {
							rejected := units.project(t, api, []string{row.input}, row.input)
							failures = eventBusGateErrors(rejected, sema.Analyze(rejected).Diagnostics)
						}
					case "test":
						if len(testCases) == 0 {
							out := Run(index, Options{SelectedClasses: tests, NoDiskCache: true, Parallelism: 1})
							for _, suite := range out.Suites {
								for _, item := range suite.Cases {
									testCases[item.ClassName+"."+item.MethodName] = item
								}
							}
						}
						item, ok := testCases[row.input]
						if !ok {
							t.Fatalf("test discovery missed %s", row.input)
						}
						if item.Status != testreport.StatusPass {
							if item.Problem == nil {
								t.Fatalf("unexpected test status %s", item.Status)
							}
							failures = []string{item.Problem.Type + ": " + item.Problem.Message}
						}
					case "anon":
						failures = eventBusGateErrors(index, sema.AnalyzeAnonymous(index, row.input, api).Diagnostics)
						if len(failures) == 0 {
							p, err := vm.CompileAnonymousWithOptions(row.input, vm.CompileOptions{APIVersion: api})
							if err == nil {
								if runner == nil {
									org, orgErr := orgFromIndexWithError(index)
									if orgErr != nil {
										t.Fatal(orgErr)
									}
									org.APIVersion = api
									runner = newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
									triggers, errs := compileProjectTriggers(index)
									if len(errs) > 0 {
										t.Fatal(errs)
									}
									for _, trigger := range triggers {
										if err := runner.base.RegisterTrigger(trigger); err != nil {
											t.Fatal(err)
										}
									}
								}
								_, err = runner.execute(p)
							}
							if err != nil {
								var re *vm.RuntimeError
								if errors.As(err, &re) {
									failures = []string{re.Type + ": " + re.ExceptionMessage()}
								} else {
									failures = []string{err.Error()}
								}
							}
						}
					default:
						t.Fatalf("unexpected operation %s", row.op)
					}
					if row.success && len(failures) != 0 {
						t.Fatalf("native succeeded (%s), Glade reported %v", row.outcome, failures)
					}
					if !row.success && (len(failures) == 0 || failures[0] != row.outcome) {
						t.Fatalf("native diagnostic %q, Glade diagnostics %v", row.outcome, failures)
					}
				})
			}
		})
	}
}

func eventBusGateErrors(index typesys.Index, diagnostics []diagnostic.Diagnostic) []string {
	var failures []string
	all := append(append([]diagnostic.Diagnostic{}, index.Diagnostics...), diagnostics...)
	for _, d := range sema.NativeLifecycleDiagnostics(index, all) {
		if d.Severity == diagnostic.Error {
			message := d.NativeMessage
			if message == "" {
				message = d.Message
			}
			failures = append(failures, message)
		}
	}
	return failures
}
