package apextest

import (
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// The control probes compare the native observations for one object while
// retaining the original saved-test and anonymous execution routes.
func TestEntitlementEmptyInsertControlsNativeConformance(t *testing.T) {
	runEmptyInsertControlsNativeConformance(t, "entitlement-empty-insert", "Entitlement")
}

func runEmptyInsertControlsNativeConformance(t *testing.T, family, object string) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", family)
	f, err := os.Open(filepath.Join(dir, "org-controls.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 9 {
		t.Fatalf("native control row count: %d", len(rows)-1)
	}
	rows = expandFamilyVersionCoverage(rows)
	for _, row := range rows[1:] {
		row := row
		t.Run(row[1]+"/"+row[2], func(t *testing.T) {
			if len(row) != 4 || row[0] != "populated-controls" {
				t.Fatal("invalid native row")
			}
			var want map[string]any
			if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
				t.Fatal(err)
			}
			name := "control-saved.cls"
			if row[2] == "anonymous" {
				name = "control-anonymous.apex"
			} else if row[2] != "istest" {
				t.Fatal("invalid route")
			}
			source, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row[1]))
			const class = "EmptyInsertProbe"
			if row[2] == "istest" {
				path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
				writeFile(t, path, string(source))
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row[1]+"</apiVersion></ApexClass>")
			}
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("index/semantic diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			org := orgFromIndex(index)
			org.APIVersion = row[1]
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			var envelope string
			if row[2] == "istest" {
				selected := Discover(index, Options{SelectedClasses: []string{class}, SelectedMethod: "probe"})
				if len(selected) != 1 {
					t.Fatalf("discovered %d tests", len(selected))
				}
				methods, me := compileTestMethods(selected)
				programs, pe := compileTestInvokePrograms(selected)
				key := testCaseKey(selected[0])
				if me[key] != nil || pe[key] != nil {
					t.Fatal(me[key], pe[key])
				}
				machine := runner.newMachine()
				machine.EnableTestContext()
				if err := machine.RegisterMethod(methods[key]); err != nil {
					t.Fatal(err)
				}
				_, err := machine.ExecuteInClass(programs[key], class)
				var runtimeErr *vm.RuntimeError
				if !errors.As(err, &runtimeErr) {
					t.Fatalf("missing captured assertion transport: %v", err)
				}
				envelope = runtimeErr.ExceptionMessage()
			} else {
				if analysis := sema.AnalyzeAnonymous(index, string(source), row[1]); analysis.HasErrors() {
					t.Fatalf("anonymous diagnostics: %v", analysis.Diagnostics)
				}
				program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: row[1]})
				if err != nil {
					t.Fatal(err)
				}
				result, err := runner.execute(program)
				if err != nil || len(result.Debug) != 1 {
					t.Fatalf("anonymous execution: %v debug %v", err, result.Debug)
				}
				envelope = result.Debug[0]
			}
			encoded, err := capturedObservationToken(envelope)
			if err != nil {
				t.Fatal(err)
			}
			data, err := base64.StdEncoding.DecodeString(encoded)
			if err != nil {
				t.Fatal(err)
			}
			var got map[string]any
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			for key := range got {
				if !strings.HasPrefix(key, object+".") {
					delete(got, key)
				}
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("native %v; Glade %v", want, got)
			}
		})
	}
}
