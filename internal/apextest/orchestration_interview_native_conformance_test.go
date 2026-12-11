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
			c12WriteFile(t, filepath.Join(classes, "OrchestrationInterviewProbe.cls"),
				[]byte("public class OrchestrationInterviewProbe { public static void run() { "+source+" } }"))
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
				return
			}

			// glade exec takes its request API from the project.
			c12WriteFile(t, filepath.Join(root, "sfdx-project.json"), []byte(`{"packageDirectories":[{"path":"force-app","default":true}],"namespace":"","sourceApiVersion":"`+api+`"}`))
			started := func(db, entry string) bool {
				t.Helper()
				debug, problem := orchestrationCLI(t, root, db, "exec", entry)
				if problem == "System.TypeException: Invalid type: SyntheticOrchestration" && len(debug) == 0 {
					t.Logf("open orchestration interview: %s (native logged STARTED)", problem)
					return false
				}
				if problem != "" || !slices.Equal(debug, []string{"STARTED"}) {
					t.Fatalf("orchestration starts: debug=%q, error=%q, want STARTED", debug, problem)
				}
				return true
			}
			started("", "OrchestrationInterviewProbe.run();")
			wantSteps, captured := stepControls[api]
			if !captured {
				return
			}
			db := filepath.Join(t.TempDir(), "steps.sqlite")
			seed := filepath.Join(root, "steps.json")
			c12WriteFile(t, seed, []byte(`{"objects":[{"name":"FlowOrchestrationStepInstance","records":[]}]}`))
			if _, problem := orchestrationCLI(t, root, db, "db", "seed", seed); problem != "" {
				t.Fatal(problem)
			}
			if !started(db, source) {
				wantSteps = 0
			}
			const query = `System.debug([SELECT COUNT_DISTINCT(Id) stepCount FROM FlowOrchestrationStepInstance][0].get('stepCount'));`
			got, problem := orchestrationCLI(t, root, db, "exec", query)
			if problem != "" || !slices.Equal(got, []string{fmt.Sprint(wantSteps)}) {
				t.Fatalf("committed step IDs=%v, want %d (error=%q)", got, wantSteps, problem)
			}
		})
	}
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
