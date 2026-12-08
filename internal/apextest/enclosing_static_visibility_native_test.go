package apextest

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testutil"
	"github.com/glade-sh/glade/internal/vm"
)

func TestCapturedEnclosingStaticVisibilityAnonymous(t *testing.T) {
	for _, fixture := range []string{"testdata/native_conformance/enclosing_static_visibility", "../sema/testdata/enclosing_static_visibility"} {
		t.Run(fixture, func(t *testing.T) { replayCapturedEnclosingStaticVisibility(t, fixture) })
	}
}

func replayCapturedEnclosingStaticVisibility(t *testing.T, fixture string) {
	t.Helper()
	apis := testutil.ApexCaptureAPIs()
	original := fixture == "testdata/native_conformance/enclosing_static_visibility"
	if original {
		apis = []string{"62.0", "67.0"}
	}
	file, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	testutil.RequireVisibilityCaptureRows(t, fixture, rows, apis)
	if original && len(rows) != 31 {
		t.Fatalf("incomplete native matrix: %d rows", len(rows))
	}
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		if len(row) != 4 {
			t.Fatalf("invalid native row: %v", row)
		}
		if row[2] != "anonymous" {
			continue
		}
		name, api, outcome := row[0], row[1], row[3]
		key := name + "/" + api
		if seen[key] || !strings.HasPrefix(outcome, "value=") {
			t.Fatalf("invalid native observation: %v", row)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			sources, anonymous := testutil.VisibilitySources(t, fixture, name, api)
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			for name, source := range sources {
				path := filepath.Join(root, "force-app/main/default/classes", name)
				writeFile(t, path, source)
				writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			}
			index := loadTestIndex(t, root)
			if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native accepted project: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			program, err := vm.CompileAnonymousWithOptions(anonymous, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			org := orgFromIndex(index)
			org.APIVersion = api
			result, err := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true}).execute(program)
			if err != nil {
				t.Fatal(err)
			}
			want := "CAPTURE:" + strings.TrimPrefix(outcome, "value=")
			found := false
			for _, line := range result.Debug {
				if strings.Contains(line, want) {
					found = true
				}
			}
			if !found {
				t.Fatalf("native=%q; local debug=%v", want, result.Debug)
			}
		})
	}
	if original && len(seen) != 6 {
		t.Fatalf("native executions covered %d cells, want 6", len(seen))
	}
}

func TestCapturedEnclosingScopeAnonymous(t *testing.T) {
	const dir = "../sema/testdata/enclosing_and_scope"
	rows := testutil.ReadCaptureTSV(t, filepath.Join(dir, "org.tsv"))
	class, err := os.ReadFile(filepath.Join(dir, "outerstatic_corrected.apex"))
	if err != nil {
		t.Fatal(err)
	}
	anon, err := os.ReadFile(filepath.Join(dir, "anonymous.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows[1:] {
		if row[2] != "anonymous" {
			continue
		}
		t.Run(row[1], func(t *testing.T) {
			if row[0] != "outerruntime" || row[3] != "passed" {
				t.Fatalf("unexpected anonymous scope observation: %v", row)
			}
			api := row[1]
			idx := nativeBoundaryIndexWithClassAPIs(t, api, map[string]string{"Probe": string(class)}, nil, nil)
			result := sema.AnalyzeAnonymous(idx, string(anon), api)
			if idx.HasErrors() || result.HasErrors() {
				t.Fatalf("native accepted, Glade index=%v diagnostics=%v", idx.Diagnostics, result.Diagnostics)
			}
			program, err := vm.CompileAnonymousWithOptions(string(anon), vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			org := orgFromIndex(idx)
			org.APIVersion = api
			if _, err := newConformanceRunner(t, idx, conformanceRunnerOptions{Org: &org, LinkProject: true}).execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
