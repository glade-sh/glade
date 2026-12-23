package apextest_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/testutil"
)

// Replay the submitted source, without wrapping failed deployments in methods.
// NATIVE step_delta orchestration_start_observations/org.tsv:2 anonymous 62.0
// NATIVE step_delta orchestration_start_observations/org.tsv:3 anonymous 67.0
// NATIVE step_delta orchestration_start_observations/org.tsv:4 anonymous 68.0
// NATIVE restart orchestration_start_observations/org.tsv:5 istest 62.0
// NATIVE restart orchestration_start_observations/org.tsv:6 istest 67.0
// NATIVE restart orchestration_start_observations/org.tsv:7 istest 68.0
// NATIVE step_links orchestration_start_observations/org.tsv:8 istest 62.0
// NATIVE step_links orchestration_start_observations/org.tsv:9 istest 67.0
// NATIVE step_links orchestration_start_observations/org.tsv:10 istest 68.0
// NATIVE no_wait orchestration_start_observations/org.tsv:11 istest 62.0
// NATIVE no_wait orchestration_start_observations/org.tsv:12 istest 67.0
// NATIVE no_wait orchestration_start_observations/org.tsv:13 istest 68.0
// NATIVE run_as orchestration_start_observations/org.tsv:14 istest 62.0
// NATIVE run_as orchestration_start_observations/org.tsv:15 istest 67.0
// NATIVE run_as orchestration_start_observations/org.tsv:16 istest 68.0
// NATIVE output_value orchestration_start_observations/org.tsv:17 istest 62.0
// NATIVE output_value orchestration_start_observations/org.tsv:18 istest 67.0
// NATIVE output_value orchestration_start_observations/org.tsv:19 istest 68.0
func TestOrchestrationStartObservations(t *testing.T) {
	replayOrchestrationProbes(t, "testdata/conformance/orchestration_start_observations", 6, false, nil)
}

// The saved probes assert the old local answers. Match the actual native
// failure (including its type and message) or pass, as recorded.
// NATIVE StepFilter orchestration_runtime/org.tsv:2 istest 62.0
// NATIVE StepFilter orchestration_runtime/org.tsv:3 istest 67.0
// NATIVE StepFilter orchestration_runtime/org.tsv:4 istest 68.0
// NATIVE StepRead orchestration_runtime/org.tsv:5 istest 62.0
// NATIVE StepRead orchestration_runtime/org.tsv:6 istest 67.0
// NATIVE StepRead orchestration_runtime/org.tsv:7 istest 68.0
// NATIVE RepeatStart orchestration_runtime/org.tsv:8 istest 62.0
// NATIVE RepeatStart orchestration_runtime/org.tsv:9 istest 67.0
// NATIVE RepeatStart orchestration_runtime/org.tsv:10 istest 68.0
// NATIVE InputRead orchestration_runtime/org.tsv:11 istest 62.0
// NATIVE InputRead orchestration_runtime/org.tsv:12 istest 67.0
// NATIVE InputRead orchestration_runtime/org.tsv:13 istest 68.0
// NATIVE SetupStart orchestration_runtime/org.tsv:14 istest 62.0
// NATIVE SetupStart orchestration_runtime/org.tsv:15 istest 67.0
// NATIVE SetupStart orchestration_runtime/org.tsv:16 istest 68.0
// NATIVE StageDelta orchestration_runtime/org.tsv:17 anonymous 62.0
// NATIVE StageDelta orchestration_runtime/org.tsv:18 anonymous 67.0
// NATIVE StageDelta orchestration_runtime/org.tsv:19 anonymous 68.0
func TestOrchestrationRuntimeObservations(t *testing.T) {
	replayOrchestrationProbes(t, "testdata/conformance/orchestration_runtime", 6, true, nil)
}

// The saved probes assert the earlier local link values. Each anonymous
// run uses one database in API order, as the capture ran in one org.
// NATIVE StepLinkSplit orchestration_links/org.tsv:2 istest 62.0
// NATIVE StepLinkSplit orchestration_links/org.tsv:3 istest 67.0
// NATIVE StepLinkSplit orchestration_links/org.tsv:4 istest 68.0
// NATIVE SetupStageLink orchestration_links/org.tsv:5 istest 62.0
// NATIVE SetupStageLink orchestration_links/org.tsv:6 istest 67.0
// NATIVE SetupStageLink orchestration_links/org.tsv:7 istest 68.0
// NATIVE RepeatResidue orchestration_links/org.tsv:8 istest 62.0
// NATIVE RepeatResidue orchestration_links/org.tsv:9 istest 67.0
// NATIVE RepeatResidue orchestration_links/org.tsv:10 istest 68.0
// NATIVE AnonStageRead orchestration_links/org.tsv:11 anonymous 62.0
// NATIVE AnonStageRead orchestration_links/org.tsv:12 anonymous 67.0
// NATIVE AnonStageRead orchestration_links/org.tsv:13 anonymous 68.0
func TestOrchestrationLinkObservations(t *testing.T) {
	replayOrchestrationProbes(t, "testdata/conformance/orchestration_links", 4, true, nil)
}

// Both sources ran anonymously in one org per case, in API order.
// AnonStepLinkSplit counts link deltas within one run: each anonymous
// start sets both step links and the stage's instance link.
// AnonCommittedRows counts rows from earlier successful requests: each
// keeps its instances, stages and steps, and the stages still link to
// live instances. The capture org held 6 rows of each kind before the
// 62.0 run; the replay writes them with six earlier starts at 62.0.
// NATIVE AnonStepLinkSplit orchestration_committed_rows/org.tsv:2 anonymous 62.0
// NATIVE AnonStepLinkSplit orchestration_committed_rows/org.tsv:3 anonymous 67.0
// NATIVE AnonStepLinkSplit orchestration_committed_rows/org.tsv:4 anonymous 68.0
// NATIVE AnonCommittedRows orchestration_committed_rows/org.tsv:5 anonymous 62.0
// NATIVE AnonCommittedRows orchestration_committed_rows/org.tsv:6 anonymous 67.0
// NATIVE AnonCommittedRows orchestration_committed_rows/org.tsv:7 anonymous 68.0
func TestOrchestrationCommittedRowObservations(t *testing.T) {
	replayOrchestrationProbes(t, "testdata/conformance/orchestration_committed_rows", 2, true, map[string]string{
		"AnonCommittedRows": "for (Integer i = 0; i < 6; i++) { Flow.Interview.createInterview('DelaySequence', new Map<String,Object>()).start(); }",
	})
}

// Both cases share one body and ran in one org in the order 62.0, 63.0,
// 66.0, 67.0, 68.0. Each run compares eight reads of the rows earlier
// requests committed (inline and dynamic, Id list and COUNT(), another
// projection, a bind filter) with the stage count, then starts two
// orchestrations. Every read agrees at the captured APIs and at the
// adjacent APIs 63.0 and 66.0: committed rows are ordinary rows.
// NATIVE CommittedReadShapes orchestration_committed_reads/org.tsv:2 anonymous 62.0
// NATIVE CommittedReadShapes orchestration_committed_reads/org.tsv:3 anonymous 67.0
// NATIVE CommittedReadShapes orchestration_committed_reads/org.tsv:4 anonymous 68.0
// NATIVE CommittedReadAdjacentApi orchestration_committed_reads/org.tsv:5 anonymous 63.0
// NATIVE CommittedReadAdjacentApi orchestration_committed_reads/org.tsv:6 anonymous 66.0
func TestOrchestrationCommittedReadObservations(t *testing.T) {
	const dir = "testdata/conformance/orchestration_committed_reads"
	cases := testutil.ReadCaptureTSV(t, dir+"/cases.tsv")
	rows := testutil.ReadCaptureTSV(t, dir+"/org.tsv")
	if len(cases) != 2 || len(rows) != 6 || strings.Join(rows[0], ",") != "id,api,route,compiled,success,outcome,class_api,trigger_api,residue" {
		t.Fatal("incomplete committed-read capture")
	}
	type run struct {
		line   int
		row    []string
		source string
	}
	byAPI := make(map[string]run)
	for i, row := range rows[1:] {
		var tc []string
		for _, c := range cases {
			if c[0] == row[0] {
				tc = c
			}
		}
		if tc == nil || row[2] != "anonymous" || tc[1] != "anonymous" || !slices.Contains(strings.Fields(tc[3]), row[1]) ||
			row[3] != "True" || row[4] != "True" || row[8] != "0" {
			t.Fatalf("org.tsv:%d: invalid row %q", i+2, row)
		}
		byAPI[row[1]] = run{line: i + 2, row: row, source: string(c12Read(t, filepath.Join(dir, tc[2])))}
	}
	root, db := t.TempDir(), filepath.Join(t.TempDir(), "org.sqlite")
	if err := os.CopyFS(filepath.Join(root, "force-app"), os.DirFS(dir+"/force-app")); err != nil {
		t.Fatal(err)
	}
	setAPI := func(api string) {
		c12WriteFile(t, filepath.Join(root, "sfdx-project.json"), []byte(fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api)))
	}
	setAPI("62.0")
	seed := filepath.Join(t.TempDir(), "seed.json")
	c12WriteFile(t, seed, []byte(`{"objects":[{"name":"FlowOrchestrationInstance","records":[]},{"name":"FlowOrchestrationStageInstance","records":[]},{"name":"FlowOrchestrationStepInstance","records":[]}]}`))
	if _, problem := orchestrationCLI(t, root, db, "db", "seed", seed); problem != "" {
		t.Fatal(problem)
	}
	// The capture's run order; each run reads what the runs before it left.
	for _, api := range []string{"62.0", "63.0", "66.0", "67.0", "68.0"} {
		r, ok := byAPI[api]
		if !ok {
			t.Fatalf("no row at %s", api)
		}
		t.Logf("NATIVE %s %s/org.tsv:%d anonymous %s", r.row[0], dir, r.line, api)
		setAPI(api)
		if debug, problem := orchestrationCLI(t, root, db, "exec", r.source); problem != "" || !slices.Equal(debug, []string{r.row[5]}) {
			t.Errorf("%s at %s: debug=%q, error=%q, want %q", r.row[0], api, debug, problem, r.row[5])
		}
	}
}

// wantCases is the number of cases the capture holds, so dropping a case
// from both cases.tsv and org.tsv fails the replay. residue maps an
// anonymous case to a body that runs once, at the first API, before it.
func replayOrchestrationProbes(t *testing.T, dir string, wantCases int, compiled bool, residue map[string]string) {
	t.Helper()
	cases := testutil.ReadCaptureTSV(t, dir+"/cases.tsv")
	rows := testutil.ReadCaptureTSV(t, dir+"/org.tsv")
	if len(cases) != wantCases || len(rows) != 1+3*len(cases) || strings.Join(rows[0], ",") != "id,api,route,compiled,success,outcome,class_api,trigger_api,residue" {
		t.Fatal("incomplete orchestration capture")
	}
	// One project and database per anonymous case, shared by its APIs.
	type anonymousOrg struct{ root, db string }
	anonymousOrgs := make(map[string]anonymousOrg)
	shared := t.TempDir()
	for i, row := range rows[1:] {
		tc := cases[i/3]
		id, api, route := row[0], row[1], row[2]
		if id != tc[0] || route != tc[1] || api != strings.Fields(tc[3])[i%3] {
			t.Fatalf("org.tsv:%d: got %q for case %q", i+2, row, tc)
		}
		t.Run(id+"/"+api, func(t *testing.T) {
			t.Logf("NATIVE %s %s/org.tsv:%d %s %s", id, dir, i+2, route, api)
			root := t.TempDir()
			if err := os.CopyFS(filepath.Join(root, "force-app"), os.DirFS(dir+"/force-app")); err != nil {
				t.Fatal(err)
			}
			source := c12Read(t, filepath.Join(dir, tc[2]))
			if route == "anonymous" {
				if row[3] != "True" || row[4] != "True" || row[8] != "0" {
					t.Fatalf("invalid anonymous observation: %q", row)
				}
				org, ok := anonymousOrgs[id]
				if !ok {
					org = anonymousOrg{root: filepath.Join(shared, id), db: filepath.Join(shared, id+".sqlite")}
					if err := os.CopyFS(filepath.Join(org.root, "force-app"), os.DirFS(dir+"/force-app")); err != nil {
						t.Fatal(err)
					}
					c12WriteFile(t, filepath.Join(org.root, "sfdx-project.json"), []byte(fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api)))
					seed := filepath.Join(shared, id+".json")
					c12WriteFile(t, seed, []byte(`{"objects":[{"name":"FlowOrchestrationInstance","records":[]},{"name":"FlowOrchestrationStageInstance","records":[]},{"name":"FlowOrchestrationStepInstance","records":[]}]}`))
					if _, problem := orchestrationCLI(t, org.root, org.db, "db", "seed", seed); problem != "" {
						t.Fatal(problem)
					}
					if body, ok := residue[id]; ok {
						if debug, problem := orchestrationCLI(t, org.root, org.db, "exec", body); problem != "" || len(debug) != 0 {
							t.Fatalf("residue: debug=%q, error=%q", debug, problem)
						}
					}
					anonymousOrgs[id] = org
				}
				c12WriteFile(t, filepath.Join(org.root, "sfdx-project.json"), []byte(fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api)))
				if debug, problem := orchestrationCLI(t, org.root, org.db, "exec", string(source)); problem != "" || !slices.Equal(debug, []string{row[5]}) {
					t.Fatalf("debug=%q, error=%q, want %q", debug, problem, row[5])
				}
				return
			}
			c12WriteFile(t, filepath.Join(root, "sfdx-project.json"), []byte(fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api)))
			if route != "istest" || row[3] != fmt.Sprint(compiled) || row[6] != api || row[7] != "n/a" || row[8] != "n/a" {
				t.Fatalf("invalid saved probe: %q", row)
			}
			path := filepath.Join(root, "force-app/main/default/classes", id+".cls")
			c12WriteFile(t, path, source)
			c12WriteFile(t, path+"-meta.xml", []byte("<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>"))
			index := c12LoadIndex(t, root)
			if compiled {
				c12VerifyContext(t, index, id, "", api)
				report := apextest.Run(index, apextest.Options{SelectedClasses: []string{id}, SelectedMethod: "probe", Parallelism: 1, NoDiskCache: true})
				if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
					t.Fatalf("expected one saved result, got %+v", report.Summary())
				}
				got := report.Suites[0].Cases[0]
				status, outcome := orchestrationProbeOutcome(t, got)
				if got.ClassName != id || status != row[4] || outcome != row[5] {
					t.Fatalf("%s: %s %q, want %s %q", got.ClassName, status, outcome, row[4], row[5])
				}
				return
			}
			if row[4] != "false" {
				t.Fatalf("expected a failed saved compilation: %q", row)
			}
			var got []string
			for _, d := range index.Diagnostics {
				if d.Severity == diagnostic.Error {
					got = append(got, strings.TrimSuffix(filepath.Base(d.File), ".cls")+": "+d.NativeMessage)
				}
			}
			if !slices.Equal(got, []string{row[5]}) {
				t.Fatalf("compile errors=%q, want %q", got, row[5])
			}
		})
	}
}

func orchestrationProbeOutcome(t *testing.T, result testreport.Case) (string, string) {
	t.Helper()
	if result.Status == testreport.StatusPass && result.Problem == nil {
		return "Passed", result.MethodName + "=Pass"
	}
	if result.Status != testreport.StatusFail || result.Problem == nil {
		t.Fatalf("unexpected saved result: %+v", result)
	}
	message := result.Problem.NativeResultMessage()
	// Scrub just the variable record ID, preserving its object type.
	if before, id, ok := strings.Cut(message, ", Actual: "); ok && storage.ValidateID(storage.ID(id)) == nil {
		message = before + ", Actual: <id:" + storage.StandardKeyPrefixOwner(id[:3]) + ">"
	}
	return "Failed", result.MethodName + "=Fail " + result.Problem.Type + ": " + message
}
