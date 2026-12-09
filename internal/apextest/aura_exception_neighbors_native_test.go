package apextest

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

const exceptionNeighborDir = "testdata/conformance/g2p_exception_messages"

type exceptionNeighbor struct {
	line                                   int
	api, route, form, outcome, observation string
	shadow                                 bool
}

func TestAuraExceptionNeighborsNativeConformance(t *testing.T) {
	remaining := make(map[string]string)
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		if major != 62 && major != 67 && major != 68 {
			remaining[api+"/isTest/Set"] = "1930"
		}
		remaining[api+"/isTest/Empty"] = "1931"
		for _, form := range []string{"Debug", "Assert", "AssertEquals", "Concat", "List", "SetDisplay", "Format", "FormatText"} {
			remaining[api+"/isTest/"+form] = "1932"
		}
		for _, route := range []string{"isTest", "anonymous"} {
			remaining[api+"/"+route+"/Catch"] = "1933"
		}
	}
	data, err := os.ReadFile(filepath.Join(exceptionNeighborDir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if lines[0] != "ledger_row\tsource_api\troute\tform\toutcome\tobservation" {
		t.Fatal("unexpected native header")
	}

	var order []string
	groups := map[string][]exceptionNeighbor{}
	for i, line := range lines[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != 6 {
			t.Fatalf("invalid native row %d", i+2)
		}
		r := exceptionNeighbor{line: i + 2, api: fields[1], route: fields[2], form: fields[3], outcome: fields[4], observation: fields[5], shadow: fields[0] == "1933"}
		key := r.api + "/" + r.route + "/" + r.form
		if remaining[key] != fields[0] {
			t.Fatalf("unexpected native row %d: %s", r.line, key)
		}
		delete(remaining, key)
		group := r.api + "/platform"
		if r.shadow {
			group = r.api + "/shadow"
		}
		if len(groups[group]) == 0 {
			order = append(order, group)
		}
		groups[group] = append(groups[group], r)
	}
	if len(remaining) != 0 {
		t.Fatalf("missing native rows %v", remaining)
	}
	for _, group := range order {
		t.Run(group, func(t *testing.T) { replayExceptionNeighbors(t, groups[group]) })
	}
}

func replayExceptionNeighbors(t *testing.T, rows []exceptionNeighbor) {
	t.Helper()
	root := t.TempDir()
	api := rows[0].api
	major := strings.TrimSuffix(api, ".0")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	writeClass := func(template string) string {
		name := strings.ReplaceAll(template, "APIMAJOR", major)
		path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
		src := string(vmCoreNeighborSource(t, exceptionNeighborDir, template+".cls"))
		writeFile(t, path, strings.ReplaceAll(src, "APIMAJOR", major))
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
		return name
	}
	if rows[0].shadow {
		writeClass("AuraHandledException")
	}
	named := map[string]exceptionNeighbor{}
	var classes []string
	var anonymous *exceptionNeighbor
	for _, r := range rows {
		t.Logf("NATIVE %s %s/org.tsv:%d %s %s", r.form, exceptionNeighborDir, r.line, r.route, r.api)
		if r.route == "anonymous" {
			anonymous = &r
			continue
		}
		form := r.form
		if r.shadow {
			form = "Shadow"
		}
		name := writeClass("G2PException" + form + "APIMAJOR")
		named[name] = r
		classes = append(classes, name)
	}

	index := loadTestIndex(t, root)
	result := sema.Analyze(index)
	if result.HasErrors() {
		t.Fatalf("native project compiled; Glade: %v", result.Diagnostics)
	}
	if anonymous != nil {
		r := *anonymous
		script := string(vmCoreNeighborSource(t, exceptionNeighborDir, "shadow.apex"))
		analysis := sema.AnalyzeAnonymous(index, script, api)
		if analysis.HasErrors() {
			t.Fatalf("native anonymous compiled; Glade: %v", analysis.Diagnostics)
		}
		program, err := vm.CompileAnonymousWithOptions(script, vm.CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		org := orgFromIndex(index)
		org.APIVersion = api
		runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
		_, err = runner.execute(program)
		var fault *vm.RuntimeError
		want := r.runtimeObservation(t)
		if !errors.As(err, &fault) || fault.Type != want.ExceptionType || fault.ExceptionMessage() != want.Message {
			t.Errorf("org.tsv:%d: native %s: %s; Glade %v", r.line, want.ExceptionType, want.Message, err)
		}
	}
	logs := map[string][]string{}
	run := Run(index, Options{SelectedClasses: classes, SelectedMethod: "observe", Parallelism: 1, NoDiskCache: true,
		debugSink: func(class, method string, lines []string) { logs[class] = append(logs[class], lines...) },
	})
	for _, suite := range run.Suites {
		for _, got := range suite.Cases {
			r, found := named[got.ClassName]
			if !found {
				t.Fatalf("unexpected test result for %s", got.ClassName)
			}
			delete(named, got.ClassName)
			t.Run(r.form, func(t *testing.T) {
				want := r.runtimeObservation(t)
				if got.Status != testreport.StatusFail || got.MethodName != "observe" || got.Problem == nil ||
					got.Problem.Type != want.ExceptionType || got.Problem.ResultMessage() != want.Message || !slices.Equal(logs[got.ClassName], want.Debug) {
					t.Fatalf("org.tsv:%d: native %+v; Glade %s %+v, debug %q", r.line, want, got.Status, got.Problem, logs[got.ClassName])
				}
			})
		}
	}
	if len(named) != 0 {
		t.Fatalf("missing %d named Glade results", len(named))
	}
}

func (r exceptionNeighbor) runtimeObservation(t *testing.T) vmCoreNativeObservation {
	t.Helper()
	want := vmCoreNativeObservation{Method: "observe", Status: testreport.StatusFail, ExceptionType: "System.AssertException", Message: "Assertion Failed: G2P|" + r.observation}
	switch r.outcome {
	case "VALUE":
		if r.form == "Debug" {
			var values []string
			if err := json.Unmarshal([]byte(r.observation), &values); err != nil || len(values) != 1 {
				t.Fatalf("unexpected debug observation %q", r.observation)
			}
			major := strings.TrimSuffix(r.api, ".0")
			want.Debug = []string{"G2PDebug" + major, values[0], "G2PDone" + major}
			want.Message = `Assertion Failed: G2P|["debug control"]`
		}
	case "EXCEPTION":
		var ok bool
		want.ExceptionType, want.Message, ok = strings.Cut(r.observation, ": ")
		if !ok {
			t.Fatalf("invalid exception %q", r.observation)
		}
	default:
		t.Fatalf("unexpected outcome %q", r.outcome)
	}
	return want
}
