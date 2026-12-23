package apextest_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/gladecli"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testutil"
)

func TestOrchestrationInterviewNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/nulls_order_orchestration_workitem_parent"
	const evidence = "../../docs/native-evidence/fixture-companion-deployment/live-deploy.tsv"
	rows := testutil.ReadCaptureTSV(t, evidence)
	if strings.Join(rows[0], ",") != "api,bundle,deployment_status,component_type,component,line,column,problem,component_status" {
		t.Fatal("invalid companion deployment header")
	}
	companions := []string{"NullCore62", "NullCore67", "NullProbe62_00", "NullProbe67_00"}
	byAPI := make(map[string][]string)
	for _, row := range rows[1:] {
		if row[1] != "apex" || row[3] != "ApexClass" || !slices.Contains(companions, row[4]) {
			continue
		}
		api := row[0]
		problems := byAPI[api]
		if row[8] == "rejected" {
			problems = append(problems, fmt.Sprintf("%s.cls:%s:%s %s", row[4], row[5], row[6], row[7]))
		}
		byAPI[api] = problems
	}
	if len(byAPI) != 19 || len(byAPI["50.0"]) != 14 || len(byAPI["51.0"]) != 14 ||
		len(byAPI["52.0"]) != 14 || len(byAPI["53.0"]) != 2 {
		t.Fatal("missing native orchestration companion deployment rows")
	}
	// The saved tests have two existing step instances. Their API is
	// the reader's. The writer API is unknown, so seed these independently.
	stepControls := make(map[string]int)
	for _, row := range testutil.ReadCaptureTSV(t, "testdata/conformance/nulls_order_orchestration_workitem_related/org.tsv")[1:] {
		if row[1] == "FlowOrchestrationWorkItem" && row[2] == "StepInstanceId" {
			control, err := c12JSONObject([]byte(row[3]))
			if err != nil || control["parentMode"] != "existing" || control["controlOneSuccess"] != true || control["controlTwoSuccess"] != true {
				t.Fatalf("invalid populated step controls at API %s", row[0])
			}
			stepControls[row[0]] = 2
		}
	}
	if !maps.Equal(stepControls, map[string]int{"62.0": 2, "67.0": 2}) {
		t.Fatal("missing native step controls")
	}
	source := string(c12Read(t, filepath.Join(fixture, "start.apex")))
	for _, api := range slices.Sorted(maps.Keys(byAPI)) {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
				t.Fatal(err)
			}
			classes := filepath.Join(root, "force-app/main/default/classes")
			for _, name := range append(slices.Clone(companions), "OrchestrationInterviewProbe") {
				c12WriteFile(t, filepath.Join(classes, name+".cls-meta.xml"),
					[]byte("<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>"))
			}
			probe := "public class OrchestrationInterviewProbe { public static void run() { " + source + " } }"
			c12WriteFile(t, filepath.Join(classes, "OrchestrationInterviewProbe.cls"), []byte(probe))
			index := c12LoadIndex(t, root)
			problems := append(slices.Clone(index.Diagnostics), sema.Analyze(index).Diagnostics...)
			var got []string
			for _, item := range problems {
				if item.Severity != diagnostic.Error {
					continue
				}
				if item.Range == nil {
					t.Fatalf("compile error has no source range: %+v", item)
				}
				pos := item.Range.Start
				if !item.HasNativeTokenRange {
					pos.Column = 0
				}
				if item.NativePosition != nil {
					pos = *item.NativePosition
				}
				got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(item.File), pos.Line, pos.Column, item.NativeMessage))
			}
			want := byAPI[api]
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Fatalf("compile problems = %v, want %v", got, want)
			}
			if len(want) != 0 {
				// Exercise runtime without loading the companions whose deployment failed.
				root = orchestrationRouteProject(t, api)
				classes = filepath.Join(root, "force-app/main/default/classes")
				c12WriteFile(t, filepath.Join(classes, "OrchestrationInterviewProbe.cls"), []byte(probe))
				c12WriteFile(t, filepath.Join(classes, "OrchestrationInterviewProbe.cls-meta.xml"),
					[]byte("<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>"))
			}

			// glade exec takes its request API from the project.
			c12WriteFile(t, filepath.Join(root, "sfdx-project.json"), []byte(`{"packageDirectories":[{"path":"force-app","default":true}],"namespace":"","sourceApiVersion":"`+api+`"}`))
			// Rule O1: NATIVE query_projection_orchestration/org.tsv:232-250 record
			// start0=ok start1=ok for the Execute Anonymous body at every request API.
			if debug, problem := orchestrationCLI(t, root, "", "exec", source); problem != "" || !slices.Equal(debug, []string{"STARTED"}) {
				t.Fatalf("anonymous start: debug=%q, error=%q, want STARTED", debug, problem)
			}
			// Boundary: no row starts from a saved non-test class invoked by
			// anonymous Apex (org.tsv:213 ran as istest), so the merge-base
			// TypeException stays.
			if debug, problem := orchestrationCLI(t, root, "", "exec", "OrchestrationInterviewProbe.run();"); problem != "System.TypeException: Invalid type: SyntheticOrchestration" || len(debug) != 0 {
				t.Fatalf("saved non-test start: debug=%q, error=%q, want Invalid type", debug, problem)
			}
			const notSupported = "sObject type '%s' is not supported."
			major, _ := strconv.Atoi(strings.TrimSuffix(api, ".0"))
			// NATIVE anonymous-instance-read query_projection_orchestration/org.tsv:232 anonymous 50.0
			// NATIVE anonymous-instance-read query_projection_orchestration/org.tsv:233 anonymous 51.0
			// NATIVE anonymous-instance-read query_projection_orchestration/org.tsv:234 anonymous 52.0
			// NATIVE anonymous-instance-count query_projection_orchestration/org.tsv:235 anonymous 53.0
			wantRead := "2"
			if major < 53 {
				wantRead = fmt.Sprintf(notSupported, "FlowOrchestrationInstance")
			}
			for _, read := range []string{
				"[SELECT COUNT() FROM FlowOrchestrationInstance]",
				"Database.countQuery('SELECT COUNT() FROM FlowOrchestrationInstance')",
				"Database.query('SELECT Id FROM floworchestrationinstance').size()",
			} {
				body := source + "try { System.debug(" + read + "); } catch (QueryException e) { System.debug(e.getMessage()); }"
				debug, problem := orchestrationCLI(t, root, "", "exec", body)
				if problem != "" || !slices.Equal(debug, []string{"STARTED", wantRead}) {
					t.Errorf("%s: debug=%q, error=%q, want STARTED then %q", read, debug, problem, wantRead)
				}
			}

			// No row identifies the writer API for a step read in a later
			// transaction. A start must preserve the pre-existing controls.
			db := filepath.Join(t.TempDir(), "steps.sqlite")
			seed := filepath.Join(root, "steps.json")
			var controls []string
			for i := range stepControls[api] {
				controls = append(controls, fmt.Sprintf(`{"id":"a00%012d"}`, i+1))
			}
			c12WriteFile(t, seed, []byte(`{"objects":[{"name":"FlowOrchestrationStepInstance","records":[`+strings.Join(controls, ",")+`]}]}`))
			if _, problem := orchestrationCLI(t, root, db, "db", "seed", seed); problem != "" {
				t.Fatal(problem)
			}
			// NATIVE step_delta orchestration_start_observations/org.tsv:2 anonymous 62.0
			// NATIVE step_delta orchestration_start_observations/org.tsv:3 anonymous 67.0
			// NATIVE step_delta orchestration_start_observations/org.tsv:4 anonymous 68.0
			delta := 0
			if major == 62 || major == 67 || major == 68 {
				delta = 2
			}
			withSteps := source + "System.debug([SELECT COUNT() FROM FlowOrchestrationStepInstance]);"
			if debug, problem := orchestrationCLI(t, root, db, "exec", withSteps); problem != "" || !slices.Equal(debug, []string{"STARTED", fmt.Sprint(stepControls[api] + delta)}) {
				t.Errorf("step count during start: debug=%q, error=%q, want delta %d", debug, problem, delta)
			}
			// NATIVE AnonStageRead orchestration_links/org.tsv:12 anonymous 67.0
			// NATIVE AnonStageRead orchestration_links/org.tsv:13 anonymous 68.0
			// NATIVE AnonCommittedRows orchestration_committed_rows/org.tsv:6 anonymous 67.0
			// NATIVE AnonCommittedRows orchestration_committed_rows/org.tsv:7 anonymous 68.0
			// A committed start keeps its instance, stage and step rows at the
			// captured APIs. Other APIs keep the merge-base answer of no row.
			debug, problem := orchestrationCLI(t, root, db, "exec", "System.debug([SELECT COUNT() FROM FlowOrchestrationInstance]);")
			if delta == 0 && !strings.Contains(problem, fmt.Sprintf(notSupported, "FlowOrchestrationInstance")) ||
				delta != 0 && (problem != "" || !slices.Equal(debug, []string{fmt.Sprint(delta)})) {
				t.Fatalf("committed instance: debug=%q, error=%q, want delta %d", debug, problem, delta)
			}
			debug, problem = orchestrationCLI(t, root, db, "exec", "System.debug([SELECT COUNT() FROM FlowOrchestrationStageInstance]);")
			if delta == 0 && !strings.Contains(problem, fmt.Sprintf(notSupported, "FlowOrchestrationStageInstance")) ||
				delta != 0 && (problem != "" || !slices.Equal(debug, []string{fmt.Sprint(delta)})) {
				t.Fatalf("committed stage: debug=%q, error=%q, want delta %d", debug, problem, delta)
			}
			const query = `System.debug([SELECT COUNT_DISTINCT(Id) stepCount FROM FlowOrchestrationStepInstance][0].get('stepCount'));`
			steps, problem := orchestrationCLI(t, root, db, "exec", query)
			if wantSteps := stepControls[api] + delta; problem != "" || !slices.Equal(steps, []string{fmt.Sprint(wantSteps)}) {
				t.Fatalf("committed step IDs=%v, want %d (error=%q)", steps, wantSteps, problem)
			}
			// Only the committed steps carry links. Neither anonymous start
			// changes the links on pre-existing steps.
			const linked = `System.debug([SELECT COUNT() FROM FlowOrchestrationStepInstance
				WHERE OrchestrationInstanceId != null OR StageInstanceId != null]);`
			debug, problem = orchestrationCLI(t, root, db, "exec", linked)
			if problem != "" || !slices.Equal(debug, []string{fmt.Sprint(delta)}) {
				t.Fatalf("linked steps=%q (error=%q), want %d", debug, problem, delta)
			}
		})
	}
}

func TestBackgroundOrchestrationPreservesFlowCatalog(t *testing.T) {
	root := orchestrationRouteProject(t, "62.0")
	flows := filepath.Join(root, "force-app/main/default/flows")
	wait := c12Read(t, filepath.Join(flows, "SyntheticFutureWait.flow-meta.xml"))
	c12WriteFile(t, filepath.Join(flows, "ZetaWait.flow-meta.xml"),
		bytes.ReplaceAll(wait, []byte("Synthetic Future Wait"), []byte("Zeta Wait")))
	orchestration := filepath.Join(flows, "SyntheticOrchestration.flow-meta.xml")
	graph := c12Read(t, orchestration)
	if err := os.Remove(orchestration); err != nil {
		t.Fatal(err)
	}
	const query = `
for (FlowDefinitionView row : [SELECT Id, DurableId, ApiName, ActiveVersionId FROM FlowDefinitionView ORDER BY ApiName]) {
	System.debug(JSON.serialize(row));
}
for (FlowVersionView row : [SELECT Id, DurableId, Label, FlowDefinitionViewId FROM FlowVersionView ORDER BY Label]) {
	System.debug(JSON.serialize(row));
}`
	before, problem := orchestrationCLI(t, root, "", "exec", query)
	if problem != "" || len(before) != 4 || !strings.Contains(before[0], "SyntheticFutureWait") ||
		!strings.Contains(before[1], "ZetaWait") || !strings.Contains(before[2], "Synthetic Future Wait") ||
		!strings.Contains(before[3], "Zeta Wait") {
		t.Fatalf("expected two definitions and their versions, got %q, error %q", before, problem)
	}
	// Sort between the fixtures so incorrect registration would shift an ordinal.
	c12WriteFile(t, filepath.Join(flows, "WaitingOrchestration.flow-meta.xml"), graph)
	after, problem := orchestrationCLI(t, root, "", "exec", query)
	if problem != "" || !slices.Equal(before, after) {
		t.Fatalf("registration changed FlowDefinitionView or FlowVersionView: before %q, after %q, error %q", before, after, problem)
	}
}

func orchestrationRouteProject(t *testing.T, api string) string {
	t.Helper()
	const flows = "force-app/main/default/flows"
	root := t.TempDir()
	c12WriteFile(t, filepath.Join(root, "sfdx-project.json"), []byte(`{"packageDirectories":[{"path":"force-app","default":true}],"namespace":"","sourceApiVersion":"`+api+`"}`))
	source := filepath.Join("testdata/conformance/nulls_order_orchestration_workitem_parent/project", flows)
	if err := os.CopyFS(filepath.Join(root, flows), os.DirFS(source)); err != nil {
		t.Fatal(err)
	}
	return root
}

func orchestrationCLI(t *testing.T, root, db string, args ...string) ([]string, string) {
	t.Helper()
	var output bytes.Buffer
	code := gladecli.Run(t.Context(), append(args, "--project", root, "--db", db, "--json"), &output, io.Discard)
	var reply struct {
		Data        struct{ Debug []string }
		Diagnostics []diagnostic.Diagnostic
	}
	if err := json.Unmarshal(output.Bytes(), &reply); err != nil {
		t.Fatal(err)
	}
	if code == 0 {
		return reply.Data.Debug, ""
	}
	if code != 1 || len(reply.Diagnostics) != 1 {
		t.Fatalf("exec exit %d, diagnostics=%v", code, reply.Diagnostics)
	}
	return reply.Data.Debug, reply.Diagnostics[0].Message
}

// NATIVE anonymous-instance-read query_projection_orchestration/org.tsv:234 anonymous 52.0
// An unrelated class, a namesake in a comment and extra directories do not
// change the route. The pre-start query is an uncaptured merge-base control.
func TestOrchestrationAnonymousReadScope(t *testing.T) {
	root := orchestrationRouteProject(t, "52.0")
	c12WriteFile(t, filepath.Join(root, "sfdx-project.json"), []byte(`{"packageDirectories":[{"path":"force-app","default":true},{"path":"extra"}],"sourceApiVersion":"52.0"}`))
	c12WriteFile(t, filepath.Join(root, "extra/main/default/classes/Namesake.cls"), []byte("public class Namesake { public static void start() {} }"))
	c12WriteFile(t, filepath.Join(root, "config/project-scratch-def.json"), []byte(`{"edition":"Developer"}`))
	const body = `// Flow.Interview.createInterview('SyntheticOrchestration', null).start();
	System.debug([SELECT COUNT() FROM FlowOrchestrationInstance]);
	String flowName = 'Synthetic'+'Orchestration';
	for (Integer i=0; i<2; i++) {
		Flow.Interview receiver = Flow.Interview.createInterview('',flowName,new Map<String,Object>());
		receiver.start();
	}
	System.debug([SELECT COUNT() FROM FlowOrchestrationStageInstance]);
	try { List<FlowOrchestrationInstance> rows = [SELECT Id FROM FlowOrchestrationInstance]; }
	catch (QueryException e) { System.debug(e.getMessage()); }`
	if debug, problem := orchestrationCLI(t, root, "", "exec", body); problem != "" || !slices.Equal(debug, []string{"0", "0", "sObject type 'FlowOrchestrationInstance' is not supported."}) {
		t.Fatalf("instance availability: debug=%q error=%q", debug, problem)
	}
}

// NATIVE StageDelta orchestration_runtime/org.tsv:19 anonymous 68.0
// NATIVE AnonStageRead orchestration_links/org.tsv:13 anonymous 68.0
// At 68 the stage and step carry the start's links and a reused receiver
// raises FlowException. The neighboring APIs have instance counts only,
// so they keep no stage and the merge-base TypeException on reuse.
// Anonymous step reads have no native row and stay unavailable.
func TestOrchestrationAnonymousStartScope(t *testing.T) {
	const source = `
		String flowName = 'Synthetic' + 'Orchestration';
		Flow.Interview original = Flow.Interview.createInterview('',flowName,new Map<String,Object>());
		original.start();
		Flow.Interview.createInterview(flowName,new Map<String,Object>()).start();
		System.debug(Database.countQuery('SELECT COUNT() FROM FlowOrchestrationStageInstance'));`
	const typeReuse = `
		try { original.start(); System.assert(false); }
		catch (TypeException e) { System.assertEquals('Invalid type: ' + flowName, e.getMessage()); }`
	const flowReuse = `
		try { original.start(); System.assert(false); }
		catch (FlowException e) { System.assertEquals('Interview already started.', e.getMessage()); }
		System.assertEquals(2, [SELECT COUNT() FROM FlowOrchestrationInstance]);
		System.assertEquals(2, [SELECT COUNT() FROM FlowOrchestrationStageInstance WHERE OrchestrationInstanceId != null]);
		System.assertEquals(2, [SELECT COUNT() FROM FlowOrchestrationStepInstance WHERE OrchestrationInstanceId != null AND StageInstanceId != null]);
		Set<Id> stages = new Map<Id, FlowOrchestrationStageInstance>([SELECT Id FROM FlowOrchestrationStageInstance]).keySet();
		System.assertEquals(2, Database.countQuery('SELECT COUNT() FROM FlowOrchestrationStepInstance WHERE StageInstanceId IN :stages'));
		try { List<FlowOrchestrationStepInstance> rows = [SELECT Id FROM FlowOrchestrationStepInstance]; System.assert(false); }
		catch (TypeException e) { System.assertEquals('Invalid type: ' + flowName, e.getMessage()); }`
	for _, tc := range []struct{ api, stages string }{{"61.0", "0"}, {"63.0", "0"}, {"66.0", "0"}, {"68.0", "2"}} {
		t.Run(tc.api, func(t *testing.T) {
			root := orchestrationRouteProject(t, tc.api)
			body := source + typeReuse
			if tc.stages != "0" {
				body = source + flowReuse
			}
			if debug, problem := orchestrationCLI(t, root, "", "exec", body); problem != "" || !slices.Equal(debug, []string{tc.stages}) {
				t.Fatalf("anonymous start: debug=%q error=%q, want %s stages", debug, problem, tc.stages)
			}
		})
	}
}
