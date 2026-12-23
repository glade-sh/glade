package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// Flow.Interview.<Name> type references with and without the flow deployed.
// Native accepts the .class literal either way, rejects a declaration or a
// constructor of a missing flow at compile time, and raises a runtime
// TypeException from createInterview. The class and anonymous sources and the
// org rows live in testdata/conformance/flow_interview_missing.
func TestFlowInterviewMissingNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/flow_interview_missing"
	f, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 37 {
		t.Fatalf("read capture: %d rows, %v", len(rows), err)
	}
	for i, row := range rows {
		if i == 0 {
			continue
		}
		line := i + 1
		parts := strings.Split(row[0], "_") // <flow state>_<form>_<route>
		state, form, route, api := parts[0], parts[1], row[2], row[1]
		name := fmt.Sprintf("NATIVE flow-interview-%s %s/org.tsv:%d %s %s", row[0], fixture, line, route, api)
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			if state == "withflow" {
				flow, err := os.ReadFile(filepath.Join(fixture, "ExistingFlow.flow-meta.xml.txt"))
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(root, "force-app/main/default/flows/ExistingFlow.flow-meta.xml"), strings.ReplaceAll(string(flow), "__API__", api))
			}
			anon := route == "anonymous"
			var source []byte
			if anon {
				source, err = os.ReadFile(filepath.Join(fixture, state+"_"+form+".apex"))
				wrapped := "public class FlowFormAnon {\n    public static void run() {\n" + string(source) + "\n    }\n}\n"
				writeFile(t, filepath.Join(root, "force-app/main/default/classes/FlowFormAnon.cls"), wrapped)
				writeFile(t, filepath.Join(root, "force-app/main/default/classes/FlowFormAnon.cls-meta.xml"), fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
			} else {
				source, err = os.ReadFile(filepath.Join(fixture, state+"_"+form+".cls.txt"))
				writeFile(t, filepath.Join(root, "force-app/main/default/classes/FlowForm_"+form+".cls"), string(source))
				writeFile(t, filepath.Join(root, "force-app/main/default/classes/FlowForm_"+form+".cls-meta.xml"), fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
			}
			if err != nil {
				t.Fatal(err)
			}
			index := loadTestIndex(t, root)
			result := sema.Analyze(index)
			if row[3] == "false" || row[3] == "False" {
				want := row[5]
				if !anon {
					want = strings.TrimPrefix(want, "FlowForm_"+form+": ")
				}
				var got []string
				for _, d := range result.Diagnostics {
					got = append(got, d.Message)
					if strings.Contains(d.Message, want) {
						return
					}
				}
				t.Fatalf("want compile error %q, got %q", want, got)
			}
			if result.HasErrors() {
				t.Fatalf("native compiled; got %v", result.Diagnostics)
			}
			if !anon || strings.HasPrefix(row[5], "System.TypeException") != (form == "d") {
				return
			}
			program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true})
			res, err := runner.newMachine().Execute(program)
			switch {
			case strings.HasPrefix(row[5], "System.TypeException"):
				if err == nil || !strings.Contains(err.Error(), strings.TrimPrefix(row[5], "System.TypeException: ")) {
					t.Fatalf("want runtime %q, got %v", row[5], err)
				}
			case err != nil:
				t.Fatal(err)
			case form == "a" && (len(res.Debug) != 1 || !strings.HasSuffix(res.Debug[0], row[5])):
				t.Fatalf("debug = %q, want %q", res.Debug, row[5])
			}
		})
	}
}
