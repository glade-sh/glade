package apextest

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// flowCriteriaErrorID drops the per-request "Error ID" Salesforce appends to
// some flow faults; it differs on every run and route.
var flowCriteriaErrorID = regexp.MustCompile(`(\\n|\n)?\s*Error ID: [0-9-]+ \([0-9]+\)`)

// flowCriteriaOrgURL is the capture scrub of a URL in a fault text.
var flowCriteriaOrgURL = regexp.MustCompile(`https?://\S+`)

func flowCriteriaObservation(text string) string {
	text = flowCriteriaErrorID.ReplaceAllString(text, "")
	text = flowCriteriaOrgURL.ReplaceAllString(text, "<org-url>")
	text = strings.ReplaceAll(text, `\n`, "")
	return strings.ReplaceAll(text, "\n", "")
}

// The original projects retain their captured metadata. For the additional
// criteria runs only the Apex class source versions varied. All of their
// Flows stayed at API 67 under a single API 68 deployment manifest.
func flowCriteriaProject(t *testing.T, fixture, api string) string {
	t.Helper()
	root := filepath.Join(fixture, "api"+strings.TrimSuffix(api, ".0"))
	if api != "62.0" && api != "67.0" {
		root = t.TempDir()
		copyTreePlain(t, filepath.Join(fixture, "api67"), root)
		files, err := filepath.Glob(filepath.Join(root, "force-app/main/default/classes/*.cls-meta.xml"))
		if err != nil || len(files) == 0 {
			t.Fatalf("class metadata: %v, %v", files, err)
		}
		for _, file := range files {
			body, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			const old = "<apiVersion>67.0</apiVersion>"
			if strings.Count(string(body), old) != 1 {
				t.Fatalf("unexpected class version in %s", file)
			}
			writeFile(t, file, strings.Replace(string(body), old, "<apiVersion>"+api+"</apiVersion>", 1))
		}
		manifest := filepath.Join(root, "sfdx-project.json")
		body, err := os.ReadFile(manifest)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, manifest, strings.Replace(string(body), `"sourceApiVersion": "67.0"`, `"sourceApiVersion": "68.0"`, 1))
	}
	return root
}

// runFlowCriteriaFixture replays every row of a captured flow criteria fixture
// through the anonymous route or the named @IsTest class.
// pinned maps a case id to the Glade observation kept for a row Glade does not
// match yet; the row stays in org.tsv and the reason is logged.
func runFlowCriteriaFixture(t *testing.T, name string, wantRows int, pinned map[string]string) {
	t.Helper()
	runFlowCriteriaFixtureProjects(t, name, wantRows, pinned, nil)
}

// RunFlowRoad541Matrix lets the external test exercise the Metadata REST server
// before replaying each criteria case through its captured Apex route.
func RunFlowRoad541Matrix(t *testing.T, deploy func(t *testing.T, root, id, api string) string) {
	t.Run("criteria", func(t *testing.T) {
		const name = "flow_road541_matrix/criteria"
		fixture := filepath.Join("testdata", "conformance", name)
		projects := map[string]string{}
		for major := 50; major <= 68; major++ {
			src := "api67"
			if major == 62 || major == 63 {
				src = "api" + strconv.Itoa(major)
			}
			api := strconv.Itoa(major) + ".0"
			root := t.TempDir()
			copyTree(t, filepath.Join(fixture, src), root, api)
			projects[api] = root
		}
		// The capture redeployed only accepted components before running Apex.
		// Keep the original files available to each check-only deploy request.
		deployed := make(map[string]string)
		removed := make(map[string]bool)
		for _, row := range readNativeTSV(t, filepath.Join(fixture, "org.tsv")) {
			rejection, ok := strings.CutPrefix(row["outcome"], "Deploy error: ")
			if !ok {
				continue
			}
			member, _, ok := strings.Cut(rejection, ": ")
			api := row["api"]
			if !ok || projects[api] == "" {
				t.Fatalf("invalid captured deployment failure: %s/%s", api, rejection)
			}
			if deployed[api] == "" {
				deployed[api] = t.TempDir()
				copyTreePlain(t, projects[api], deployed[api])
			}
			path := filepath.Join(deployed[api], "force-app/main/default/flows", member+".flow-meta.xml")
			if !removed[path] {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
				removed[path] = true
			}
		}
		// Fifteen cases at each full capture, plus the two parent-reference cases at 63.
		runFlowCriteriaFixtureProjects(t, name, 18*15+2, nil, func(t *testing.T, id, api string) (string, string) {
			root, ok := projects[api]
			if !ok {
				t.Fatalf("unexpected criteria API %q", api)
			}
			result := deploy(t, root, id, api)
			// RUN-FACTS also captures CritEA with a 68.0 Flow and an older manifest.
			if id == "ea_anonymous" {
				switch api {
				case "68.0":
					if got := deploy(t, projects["50.0"], id, api); got != result {
						t.Fatalf("50.0 Flow with 68.0 manifest: %q, want %q", got, result)
					}
				case "50.0", "51.0", "57.0", "58.0", "60.0", "61.0":
					if got := deploy(t, projects["68.0"], id, api); got != result {
						t.Fatalf("68.0 Flow with %s manifest: %q, want %q", api, got, result)
					}
				}
			}
			if deployed[api] != "" {
				root = deployed[api]
			}
			return root, result
		})
	})
	for _, c := range []struct {
		name string
		rows int
	}{{"lookup", 8}, {"relationship", 4}} {
		t.Run(c.name, func(t *testing.T) { runFlowCriteriaFixture(t, "flow_road541_matrix/"+c.name, c.rows, nil) })
	}
}

func runFlowCriteriaFixtureProjects(t *testing.T, name string, wantRows int, pinned map[string]string, prepare func(t *testing.T, id, api string) (root, deploymentError string)) {
	t.Helper()
	fixture := filepath.Join("testdata", "conformance", name)
	readTSV := func(path string) [][]string {
		file, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		reader := csv.NewReader(file)
		reader.Comma = '\t'
		reader.LazyQuotes = true
		rows, err := reader.ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	files := map[string]string{}
	routes := map[string]string{}
	for _, row := range readTSV(filepath.Join(fixture, "cases.tsv"))[1:] {
		files[row[0]] = row[2]
		routes[row[0]] = row[1]
	}
	rows := readTSV(filepath.Join(fixture, "org.tsv"))[1:]
	var balances, repeatBalances map[[2]string]*int
	if name == "flow_criteria_shapes" {
		balances = flowNativeEmailBalances(t, fixture)
		repeatBalances = flowNativeRepeatEmailBalances(t, fixture)
	}
	if want := wantRows + len(repeatBalances); len(rows) != want {
		t.Fatalf("native rows=%d, want %d original and %d repeat rows", len(rows), wantRows, len(repeatBalances))
	}

	type replayRow struct {
		fields    []string
		remaining *int
	}
	replay := make([]replayRow, 0, len(rows))
	for _, row := range rows[:wantRows] {
		replay = append(replay, replayRow{fields: row, remaining: balances[[2]string{row[1], row[0]}]})
	}
	if name == "flow_criteria_shapes" {
		originals := map[[2]string][]string{}
		for _, row := range rows[:wantRows] {
			key := [2]string{row[1], row[0]}
			if originals[key] != nil || routes[row[0]] != row[2] || row[6] != row[1] {
				t.Fatalf("unexpected, duplicate or unverified native case/API %v", key)
			}
			originals[key] = row
		}
		for major := 50; major <= 68; major++ {
			for id := range files {
				key := [2]string{fmt.Sprintf("%d.0", major), id}
				if originals[key] == nil {
					t.Fatalf("missing native case/API %v", key)
				}
			}
		}
		for _, row := range rows[wantRows:] {
			key := [2]string{row[1], row[0]}
			original := originals[key]
			remaining, ok := repeatBalances[key]
			if original == nil || !ok {
				t.Fatalf("unmatched or duplicate repeat row %v", key)
			}
			delete(repeatBalances, key)
			if !slices.Equal(original[:5], row[:5]) || !slices.Equal(original[6:], row[6:]) {
				t.Fatalf("repeat metadata differs from original for %v", key)
			}
			_, old, _ := strings.Cut(original[5], "OBS=")
			_, observed, found := strings.Cut(row[5], "OBS=")
			if !found || flowCriteriaObservation(old) == flowCriteriaObservation(observed) {
				t.Fatalf("repeat row lacks a distinct native observation for %v", key)
			}
			// Native named tests used the platform REST context at each source API.
			replay = append(replay, replayRow{fields: row, remaining: remaining})
		}
		if len(repeatBalances) != 0 {
			t.Fatalf("missing rows for repeat capacity samples: %v", repeatBalances)
		}
		// Replay adjacent rows against the same immutable project index.
		slices.SortStableFunc(replay, func(a, b replayRow) int { return strings.Compare(a.fields[1], b.fields[1]) })
	}
	var index typesys.Index
	var lastAPI string
	for _, entry := range replay {
		row := entry.fields
		if prepare == nil && row[1] != lastAPI {
			root := filepath.Join(fixture, "api"+strings.TrimSuffix(row[1], ".0"))
			if name == "flow_criteria_shapes" || name == "flow_metadata_formula_lookup" || name == "flow_record_type_decision" {
				root = flowCriteriaProject(t, fixture, row[1])
			}
			index = loadTestIndex(t, root)
			lastAPI = row[1]
		}
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			if prepare != nil {
				root, rejected := prepare(t, row[0], row[1])
				if rejected != "" || strings.HasPrefix(row[5], "Deploy error:") {
					if rejected != row[5] || !strings.EqualFold(row[3], "false") || row[8] != "n/a" {
						t.Fatalf("deployment %q; native compiled=%s, outcome=%q, residue=%s", rejected, row[3], row[5], row[8])
					}
					return
				}
				if row[1] != lastAPI {
					index = loadTestIndex(t, root)
					lastAPI = row[1]
				}
			}
			if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
				for _, diag := range append(index.Diagnostics, analysis.Diagnostics...) {
					if diag.Severity == diagnostic.Error {
						t.Errorf("fixture diagnostic: %s %s", diag.Code, diag.Message)
					}
				}
				t.FailNow()
			}
			var message string
			switch row[2] {
			case "anonymous":
				source, err := os.ReadFile(filepath.Join(fixture, files[row[0]]))
				if err != nil {
					t.Fatal(err)
				}
				org := capturedFixtureOrg(t, index, row[1])
				org.SingleEmailRemaining = entry.remaining
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: row[1]})
				if err != nil {
					t.Fatal(err)
				}
				_, err = runner.newMachine().Execute(program)
				var runtimeErr *vm.RuntimeError
				if !errors.As(err, &runtimeErr) || flowRefsExceptionType(runtimeErr.Type) != "System.AssertException" {
					t.Fatalf("expected observation, got %v", err)
				}
				message = runtimeErr.ExceptionMessage()
			case "istest":
				result := Run(index, Options{SingleEmailRemaining: entry.remaining, SelectedClasses: []string{files[row[0]]}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
				if result.Summary().Total != 1 || len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
					t.Fatalf("unexpected selection: %#v", result.Summary())
				}
				problem := result.Suites[0].Cases[0].Problem
				if problem == nil || flowRefsExceptionType(problem.Type) != "System.AssertException" {
					t.Fatalf("expected observation, got %#v", problem)
				}
				message = problem.Message
			default:
				t.Fatalf("unknown route %q", row[2])
			}
			_, want, ok := strings.Cut(row[5], "OBS=")
			if !ok {
				t.Fatalf("missing native observation: %q", row[5])
			}
			_, got, ok := strings.Cut(message, "OBS=")
			if pin, isPinned := pinned[row[0]]; isPinned {
				t.Logf("pinned: native %q", want)
				if !ok || got != pin {
					t.Fatalf("pinned Glade observation changed: %q, want %q", got, pin)
				}
				return
			}
			if !ok || flowCriteriaObservation(got) != flowCriteriaObservation(want) {
				t.Fatalf("native %q, Glade %q", want, message)
			}
		})
	}
}

// NATIVE profile literal, record relationship lookup values, before-save
// custom metadata lookup, standard pricebook loop and email inputs:
// testdata/conformance/flow_criteria_shapes/org.tsv, anonymous and @IsTest at
// Apex APIs 50.0 through 68.0.
func TestFlowCriteriaShapesNativeConformance(t *testing.T) {
	runFlowCriteriaFixture(t, "flow_criteria_shapes", 285, nil)
}

// NATIVE $Profile.Name NotEqualTo a literal and $Record.RecordType.DeveloperName
// against a constant and a literal in an after-save update Flow:
// testdata/conformance/flow_record_type_decision/org.tsv, anonymous and
// @IsTest at 62.0 and 67.0.
func TestFlowRecordTypeDecisionNativeConformance(t *testing.T) {
	runFlowCriteriaFixture(t, "flow_record_type_decision", 38, nil)
}

// NATIVE before-save Get Records of custom metadata filtered by a text formula
// resource built from $Record fields:
// testdata/conformance/flow_metadata_formula_lookup/org.tsv, anonymous and
// @IsTest at 62.0 and 67.0.
func TestFlowMetadataFormulaLookupNativeConformance(t *testing.T) {
	runFlowCriteriaFixture(t, "flow_metadata_formula_lookup", 38, nil)
}
