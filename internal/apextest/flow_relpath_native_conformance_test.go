package apextest

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

var (
	flowRelPathIDPattern    = regexp.MustCompile(`\b00[0-9A-Za-z]{13}(?:[0-9A-Za-z]{3})?\b|\b0[0-9A-Za-z]{2}[0-9A-Za-z]{12}(?:[0-9A-Za-z]{3})?\b`)
	flowRelPathErrorIDRegex = regexp.MustCompile(` Error ID: [0-9]+-[0-9]+ \(-?[0-9]+\)`)
	flowRelPathAnchorRegex  = regexp.MustCompile(`<a href='[^']*'>(SOAP API Developer Guide)</a>`)
)

// normalizeFlowRelPathRow applies the normalization used by the native probe.
func normalizeFlowRelPathRow(row string) string {
	row = flowRelPathIDPattern.ReplaceAllString(row, "<ID>")
	row = flowRelPathErrorIDRegex.ReplaceAllString(row, "")
	return flowRelPathAnchorRegex.ReplaceAllString(row, "$1")
}

// flowRelPathRepeatRows pairs each repeated transaction with the email balance
// sampled before the two inserts.
func flowRelPathRepeatRows(t *testing.T, lines []string, original map[[2]string][]string, balances map[[2]string]*int) map[[2]string][]string {
	t.Helper()
	if len(lines)%2 != 0 {
		t.Fatal("incomplete repeated Customer/Other pair")
	}
	repeats := make(map[[2]string][]string)
	for i := 0; i < len(lines); i += 2 {
		customer := strings.SplitN(lines[i], "\t", 4)
		other := strings.SplitN(lines[i+1], "\t", 4)
		if len(customer) != 4 || len(other) != 4 || !slices.Equal(customer[:3], other[:3]) ||
			!strings.HasPrefix(customer[3], "Customer|") || !strings.HasPrefix(other[3], "Other|") {
			t.Fatalf("invalid repeated Customer/Other pair %q", lines[i:i+2])
		}
		key := [2]string{customer[0], customer[1] + "/" + customer[2]}
		rows := []string{customer[3], other[3]}
		previous := original[key]
		if len(previous) != 2 || strings.HasPrefix(previous[0], "Customer|DEPLOY_ERROR: ") || slices.Equal(previous, rows) {
			t.Fatalf("repeat has no distinct original transaction for %v", key)
		}
		if _, ok := balances[key]; !ok || repeats[key] != nil {
			t.Fatalf("missing capacity sample or duplicate repeated transaction for %v", key)
		}
		repeats[key] = rows
	}
	if len(repeats) != len(balances) {
		t.Fatal("repeat capacity sample without a repeated transaction")
	}
	return repeats
}

// flowRelPathNativeConformance replays synthetic after-save Contact flows whose
// decisions, filters, assignments and Create Records read a relationship path
// through the triggering record or a Get Records output. Rows come from the
// native org.tsv on the anonymous and @IsTest routes.
func flowRelPathNativeConformance(t *testing.T, prefix string) {
	fixture := filepath.Join("testdata/conformance/flow_relpath_decisions")
	data, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	balances := flowNativeEmailBalances(t, fixture)
	want := map[[2]string][]string{}
	rejected := map[string]map[string]string{}
	var apis []string
	cases := map[string]map[string][]string{}
	capturedKeys := map[string]bool{}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")[1:]
	// The first capture has two inserts per transaction, two routes, 23 cases and 19 APIs.
	const originalRows = 2 * 2 * 23 * 19
	if len(lines) < originalRows {
		t.Fatalf("incomplete original native matrix: got %d rows", len(lines))
	}
	for _, line := range lines[:originalRows] {
		cell := strings.SplitN(line, "\t", 4)
		if len(cell) != 4 {
			t.Fatalf("invalid native row %q", line)
		}
		if _, message, ok := strings.Cut(cell[3], "|DEPLOY_ERROR: "); ok {
			if rejected[cell[0]] == nil {
				rejected[cell[0]] = make(map[string]string)
			}
			rejected[cell[0]][cell[2]] = message
		}
		key := [2]string{cell[0], cell[1] + "/" + cell[2]}
		want[key] = append(want[key], cell[3])
		if !strings.HasPrefix(cell[2], prefix) {
			continue
		}
		if cases[cell[0]] == nil {
			apis = append(apis, cell[0])
			cases[cell[0]] = map[string][]string{}
		}
		if len(want[key]) == 1 {
			cases[cell[0]][cell[1]] = append(cases[cell[0]][cell[1]], cell[2])
		}
		capturedKeys[cell[2]] = true
	}
	repeatBalances := flowNativeRepeatEmailBalances(t, fixture)
	repeats := flowRelPathRepeatRows(t, lines[originalRows:], want, repeatBalances)
	if len(cases) == 0 {
		t.Fatalf("no native cases with prefix %s", prefix)
	}
	// Every supported version has a Customer/Other pair on both routes.
	for key := range capturedKeys {
		for version := 50; version <= 68; version++ {
			api := fmt.Sprintf("%d.0", version)
			for _, route := range []string{"anonymous", "istest"} {
				if len(want[[2]string{api, route + "/" + key}]) != 2 {
					t.Fatalf("incomplete native rows for %s/%s/%s", api, route, key)
				}
			}
		}
	}
	for group, rows := range want {
		if len(rows) != 2 || !strings.HasPrefix(rows[0], "Customer|") || !strings.HasPrefix(rows[1], "Other|") {
			t.Fatalf("incomplete Customer/Other observations for %v", group)
		}
	}
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			err := filepath.Walk(filepath.Join(fixture, "project"), func(path string, info os.FileInfo, err error) error {
				if err != nil || info.IsDir() {
					return err
				}
				rel, _ := filepath.Rel(filepath.Join(fixture, "project"), path)
				source, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				text := string(source)
				if strings.HasSuffix(path, ".xml") {
					text = strings.ReplaceAll(text, "<apiVersion>67.0</apiVersion>", "<apiVersion>"+api+"</apiVersion>")
				}
				if filepath.Base(path) == "sfdx-project.json" {
					text = strings.ReplaceAll(text, `"sourceApiVersion":"67.0"`, `"sourceApiVersion":"`+api+`"`)
				}
				writeFile(t, filepath.Join(root, rel), text)
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			index := loadTestIndex(t, root)
			// Each relpath case has a dedicated flow. Compare native deployment
			// diagnostics before replaying the independently deployable remainder.
			failed := map[string]string{}
			if len(rejected[api]) > 0 {
				for _, d := range index.Diagnostics {
					if d.Severity != diagnostic.Error {
						continue
					}
					flow := strings.TrimSuffix(filepath.Base(d.File), ".flow-meta.xml")
					key := strings.TrimPrefix(flow, "Rel_")
					if _, dup := failed[key]; dup {
						t.Fatalf("duplicate deployment error for %s: %v", key, d)
					}
					failed[key] = "Flow " + flow + ": " + d.NativeMessage
				}
				if !maps.Equal(failed, rejected[api]) {
					t.Fatalf("native rejected %v; Glade rejected %v", rejected[api], failed)
				}
				for key := range failed {
					path := filepath.Join(root, "force-app/main/default/flows", "Rel_"+key+".flow-meta.xml")
					if err := os.Remove(path); err != nil {
						t.Fatal(err)
					}
				}
				index = loadTestIndex(t, root)
			}
			if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native declarations accepted; Glade rejected: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			for _, route := range []string{"anonymous", "istest"} {
				for _, key := range cases[api][route] {
					group := [2]string{api, route + "/" + key}
					replay := func(t *testing.T, expected []string, remaining *int) {
						t.Helper()
						if failure, ok := failed[key]; ok {
							actual := "Customer|DEPLOY_ERROR: " + failure + "\nOther|DEPLOY_ERROR: " + failure
							if wantDiagnostic := strings.Join(expected, "\n"); actual != wantDiagnostic {
								t.Fatalf("native %s; Glade %s", wantDiagnostic, actual)
							}
							return
						}
						var message string
						if route == "anonymous" {
							org := orgFromIndex(index)
							org.APIVersion = api
							org.SingleEmailRemaining = remaining
							runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
							script := fmt.Sprintf("List<String> out = new List<String>(); for (String t : new List<String>{'Customer','Other'}) { out.add(t + '|' + RelProbe.run('%s', t, t)); } System.assert(false, 'ROWS\\n' + String.join(out, '\\n'));", key)
							program, err := vm.CompileAnonymousWithOptions(script, vm.CompileOptions{APIVersion: api})
							if err != nil {
								t.Fatal(err)
							}
							_, err = runner.newMachine().Execute(program)
							var runtimeErr *vm.RuntimeError
							if !errors.As(err, &runtimeErr) {
								t.Fatalf("missing observation assertion: %v", err)
							}
							if flowRefsExceptionType(runtimeErr.Type) != "System.AssertException" {
								t.Fatalf("native observed rows; Glade failed: %v", err)
							}
							message = runtimeErr.ExceptionMessage()
						} else {
							result := Run(index, Options{SingleEmailRemaining: remaining, SelectedClasses: []string{"RelProbeTest"}, SelectedMethod: "t" + key, NoDiskCache: true, Parallelism: 1})
							if result.Summary().Total != 1 || len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
								t.Fatalf("unexpected test selection: %#v", result.Summary())
							}
							observed := result.Suites[0].Cases[0]
							if observed.Problem == nil || flowRefsExceptionType(observed.Problem.Type) != "System.AssertException" {
								t.Fatalf("native observed rows; Glade failed: %#v", observed.Problem)
							}
							message = observed.Problem.Message
						}
						_, rows, found := strings.Cut(message, "ROWS\n")
						if !found {
							t.Fatalf("missing observation envelope: %s", message)
						}
						customer, other, found := strings.Cut(normalizeFlowRelPathRow(strings.TrimSpace(rows)), "\nOther|")
						if !found || !strings.HasPrefix(customer, "Customer|") {
							t.Fatalf("missing Customer/Other observations: %s", rows)
						}
						got := []string{strings.ReplaceAll(customer, "\n", `\n`), "Other|" + strings.ReplaceAll(other, "\n", `\n`)}
						if strings.Join(got, "\n") != strings.Join(expected, "\n") {
							t.Errorf("\n native %q\n Glade  %q", expected, got)
						}
					}
					t.Run(route+"/"+key, func(t *testing.T) {
						replay(t, want[group], balances[group])
					})
					if rows, ok := repeats[group]; ok {
						t.Run(route+"/"+key+"/repeat", func(t *testing.T) {
							replay(t, rows, repeatBalances[group])
						})
					}
				}
			}
		})
	}
}

func TestFlowRelationshipPathDecisionsNativeConformance(t *testing.T) {
	flowRelPathNativeConformance(t, "D")
}

func TestFlowRelationshipPathLookupFilterNativeConformance(t *testing.T) {
	flowRelPathNativeConformance(t, "L")
}

func TestFlowRelationshipPathValuesNativeConformance(t *testing.T) {
	flowRelPathNativeConformance(t, "V")
}

func TestFlowReadOnlyFieldUpdateNativeConformance(t *testing.T) {
	flowRelPathNativeConformance(t, "RO")
}

func TestFlowRelationshipPathCreateNativeConformance(t *testing.T) {
	flowRelPathNativeConformance(t, "C1")
}

func TestFlowCreateRecordsIDTypeNativeConformance(t *testing.T) {
	flowRelPathNativeConformance(t, "CR")
}

func TestFlowEmailRelationshipPathInputNativeConformance(t *testing.T) {
	flowRelPathNativeConformance(t, "EM")
}
