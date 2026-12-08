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

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestContentAssetNeighborNativeConformance(t *testing.T) {
	runDMLNeighborNativeConformance(t, "content-asset-enabled-insert", map[string]string{"asset": "ContentAssetProbe"}, 8)
}

func runDMLNeighborNativeConformance(t *testing.T, family string, classes map[string]string, expectedRows int) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", family)
	f, err := os.Open(filepath.Join(dir, "org-neighbors.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cr := csv.NewReader(f)
	cr.Comma = '\t'
	rows, err := cr.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != expectedRows+1 {
		t.Fatalf("native row count %d", len(rows)-1)
	}
	for _, row := range rows[1:] {
		row := row
		t.Run(row[0]+"/"+row[1]+"/"+row[2], func(t *testing.T) {
			if len(row) != 5 || classes[row[0]] == "" {
				t.Fatal("invalid native row")
			}
			class := classes[row[0]]
			ext := ".cls"
			if row[2] == "anonymous" {
				ext = ".apex"
			} else if row[2] != "istest" {
				t.Fatal("invalid route")
			}
			source, err := os.ReadFile(filepath.Join(dir, "neighbor-"+row[0]+"-"+row[2]+ext))
			if err != nil {
				t.Fatal(err)
			}
			var want any
			if err := json.Unmarshal([]byte(row[4]), &want); err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row[1]))
			if row[2] == "istest" {
				path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
				writeFile(t, path, string(source))
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row[1]+"</apiVersion></ApexClass>")
			}
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("setup diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			if row[3] == "compile-rejected" {
				if row[2] != "anonymous" {
					t.Fatal("unexpected native compile route")
				}
				check := sema.AnalyzeAnonymous(index, string(source), row[1])
				native, _ := want.(string)
				_, message, ok := strings.Cut(native, "with the error:\n\n")
				if !ok {
					t.Fatalf("invalid native compile message: %q", native)
				}
				for _, d := range check.Diagnostics {
					if d.Severity == diagnostic.Error && (d.NativeMessage == message || d.Message == message) {
						return
					}
				}
				t.Fatalf("native %q; Glade diagnostics %v", message, check.Diagnostics)
			}
			if row[3] != "observed" {
				t.Fatalf("unknown native outcome %q", row[3])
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
					t.Fatalf("missing assertion transport: %v", err)
				}
				envelope = runtimeErr.ExceptionMessage()
			} else {
				check := sema.AnalyzeAnonymous(index, string(source), row[1])
				if check.HasErrors() {
					t.Fatalf("anonymous diagnostics %v", check.Diagnostics)
				}
				p, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: row[1]})
				if err != nil {
					t.Fatal(err)
				}
				result, err := runner.execute(p)
				if err != nil || len(result.Debug) != 1 {
					t.Fatalf("anonymous execution: %v debug %v", err, result.Debug)
				}
				envelope = result.Debug[0]
			}
			encoded, err := capturedObservationToken(envelope)
			if err != nil {
				t.Fatal(err)
			}
			var got any
			if encoded == "accepted" {
				got = "accepted"
			} else {
				data, err := base64.StdEncoding.DecodeString(encoded)
				if err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(data, &got); err != nil {
					t.Fatal(err)
				}
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("native %v; Glade %v", want, got)
			}
		})
	}
}
