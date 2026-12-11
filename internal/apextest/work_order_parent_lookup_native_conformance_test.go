package apextest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestWorkOrderParentLookupNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/g2p_work_order_parent_lookup"
	cases := readReleaseGateTSV(t, filepath.Join(fixture, "cases.tsv"), "id,api,route,source")
	rows := readReleaseGateTSV(t, filepath.Join(fixture, "org.tsv"), "id,api,route,phase,observation")
	type key struct{ id, api, route string }
	observed := make(map[key][]string)
	for _, row := range rows {
		observed[key{row[0], row[1], row[2]}] = row[3:]
	}
	if len(rows) != 4*19 || len(observed) != len(rows) || len(cases) != len(rows) {
		t.Fatalf("incomplete prefix matrix: %d cases, %d native rows, %d distinct observations", len(cases), len(rows), len(observed))
	}
	for _, c := range cases {
		id, api, route := c[0], c[1], c[2]
		k := key{id, api, route}
		want, ok := observed[k]
		if !ok || route != "anonymous" {
			t.Fatalf("missing native anonymous case %v", k)
		}
		delete(observed, k)
		t.Run(api+"/"+id, func(t *testing.T) {
			source := readSavedApexFixture(t, filepath.Join(fixture, c[3]))
			// The driver emits one line per case. After a compile rejection it
			// removes that case and retries. The helper and the passing order
			// control precede each rejected WorkPlan constructor by six lines.
			body := strings.Repeat("\n", 5) + "Object r;\n" + strings.Join(strings.Split(strings.TrimSpace(source), "\n"), " ") + "\nSystem.debug(r);"
			index := typesys.Index{Project: typesys.ProjectInfo{SourceAPIVersion: api}, OrgShapeFeatures: []string{"FieldService"}}
			analysis := sema.AnalyzeAnonymous(index, body, api)
			diagnostic := conformanceCompilerText(analysis.Diagnostics, nil)
			if diagnostic != "" {
				if diagnostic != "COMPILE_ERROR\t"+want[1] || want[0] != "compile-error" {
					t.Fatalf("native %s %q, Glade %q", want[0], want[1], diagnostic)
				}
				return
			}
			if want[0] != "runtime" {
				t.Fatalf("Glade compiled; native %s %q", want[0], want[1])
			}
			program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			org := storage.NewOrgState()
			org.Features = index.OrgShapeFeatures
			storage.EnsureStandardObject(&org, "WorkOrder")
			storage.EnsureStandardObject(&org, "WorkPlan")
			org.APIVersion = api
			machine := vm.New(nil)
			machine.SetOrg(&org)
			machine.SetToolingExecuteAnonymous(true)
			result, err := machine.Execute(program)
			if err != nil || len(result.Debug) != 1 || result.Debug[0] != want[1] {
				t.Fatalf("native %q, Glade %q (%v)", want[1], result.Debug, err)
			}
		})
	}
}
