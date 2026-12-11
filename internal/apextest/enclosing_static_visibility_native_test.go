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
	coverage := rows
	if original {
		const repeatedDeployments = 17
		if len(rows) != 1+15*len(apis)+repeatedDeployments {
			t.Fatalf("incomplete native matrix: %d rows", len(rows))
		}
		coverage = [][]string{rows[0]}
		deployments := map[[2]string]string{}
		for _, row := range rows[1:] {
			if len(row) != 4 {
				t.Fatalf("invalid native row: %v", row)
			}
			if row[2] == "metadata-deploy" {
				key := [2]string{row[0], row[1]}
				if previous, found := deployments[key]; found {
					// The two native captures differ only in the spacing of deployment errors.
					if previous == row[3] || strings.Join(strings.Fields(previous), " ") != strings.Join(strings.Fields(row[3]), " ") {
						t.Fatalf("unexpected repeated deployment: %v and %q", row, previous)
					}
					continue
				}
				deployments[key] = row[3]
			}
			coverage = append(coverage, row)
		}
		if len(coverage) != 1+15*len(apis) {
			t.Fatalf("incomplete native coverage: %d rows", len(coverage))
		}
	}
	testutil.RequireVisibilityCaptureRows(t, fixture, coverage, apis)
	executions := map[string]int{}
	for _, row := range rows[1:] {
		if len(row) != 4 {
			t.Fatalf("invalid native row: %v", row)
		}
		rejected := row[2] == "metadata-deploy" && row[3] != "accepted"
		if row[2] != "anonymous" && !(original && rejected) {
			continue
		}
		name, api, outcome := row[0], row[1], row[3]
		key := name + "/" + api
		if !rejected {
			if !strings.HasPrefix(outcome, "value=") {
				t.Fatalf("invalid native observation: %v", row)
			}
			executions[api]++
		}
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
			analysis := sema.Analyze(index)
			if rejected {
				if !index.HasErrors() && !analysis.HasErrors() {
					t.Fatalf("local compilation accepted native rejection: %s", outcome)
				}
				return
			}
			if index.HasErrors() || analysis.HasErrors() {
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
	if original {
		for _, api := range apis {
			if executions[api] != 3 {
				t.Errorf("anonymous observations at %s: got %d, want 3", api, executions[api])
			}
		}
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
