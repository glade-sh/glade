package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestSavedPaginationNeighborsNative(t *testing.T) {
	const fixture = "testdata/conformance/g2p_pagination/g2p-074.tsv"
	f, err := os.Open(fixture)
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
	if len(rows) != 374 || strings.Join(rows[0], "\t") != "ledger_row\tapi\troute\tmode\tclass\tsource\tinvocation\toutcome\tdetail" {
		t.Fatal("incomplete native pagination fixture")
	}
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	for _, row := range rows[1:] {
		if strings.HasPrefix(row[2], "deploy/") {
			path := filepath.Join(root, "force-app/main/default/classes", row[4]+".cls")
			writeFile(t, path, row[5])
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row[1]+"</apiVersion><status>Active</status></ApexClass>")
		}
	}
	index := loadTestIndex(t, root)
	analysis := sema.Analyze(index)
	errorsByClass := make(map[string][]diagnostic.Diagnostic)
	for _, diags := range [][]diagnostic.Diagnostic{index.Diagnostics, analysis.Diagnostics} {
		for _, d := range diags {
			if d.Severity == diagnostic.Error {
				class := strings.TrimSuffix(filepath.Base(d.File), ".cls")
				errorsByClass[class] = append(errorsByClass[class], d)
			}
		}
	}
	org := orgFromIndex(index)
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	for i, row := range rows[1:] {
		api, route, class, invocation, outcome, detail := row[1], row[2], row[4], row[6], row[7], row[8]
		t.Run(fmt.Sprintf("%s/%s/%s", route, api, class), func(t *testing.T) {
			t.Logf("NATIVE %s internal/apextest/%s:%d %s %s", outcome, fixture, i+2, route, api)
			diags := errorsByClass[class]
			if strings.HasPrefix(route, "deploy/") {
				switch outcome {
				case "compiled":
					if len(diags) > 0 {
						t.Fatalf("native compiled; Glade diagnostics %v", diags)
					}
				case "compile-error":
					if detail == "" || len(diags) != 1 || diags[0].NativeMessage != detail {
						t.Fatalf("native compiler error %q; Glade diagnostics %v", detail, diags)
					}
				default:
					t.Fatalf("unknown deployment outcome %q", outcome)
				}
				return
			}
			if route != "executeAnonymous/static-helper" || len(diags) != 0 {
				t.Fatalf("invalid helper invocation route or class diagnostics: %s %v", route, diags)
			}
			checked := sema.AnalyzeAnonymous(index, invocation, api)
			if checked.HasErrors() {
				t.Fatalf("Glade anonymous diagnostics: %v", checked.Diagnostics)
			}
			program, err := vm.CompileAnonymousWithOptions(invocation, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			_, err = runner.execute(program)
			switch outcome {
			case "ran":
				if err != nil {
					t.Fatal(err)
				}
			case "exception":
				if err == nil || !strings.Contains(err.Error(), detail) || detail == "" {
					t.Fatalf("native exception %q; Glade %v", detail, err)
				}
			default:
				t.Fatalf("unknown invocation outcome %q", outcome)
			}
		})
	}
}
