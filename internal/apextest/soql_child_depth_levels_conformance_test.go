package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// Native rows for the parent-to-child relationship query depth boundary
// (soql_child_depth_levels, anonymous route, captured at 50.0–68.0):
// before API 61.0 a child-relationship subquery chain more than one
// level away from the root rejects with "SOQL statements cannot query
// aggregate relationships more than 1 level away from the root entity
// object." Starting at API 61.0 the same chains compile and run, including
// the docs' five-level chain (Account > Contacts > Assets > WorkOrders >
// WorkOrderLineItems). The rejection above five levels is captured
// separately at 62.0/67.0 (apex_release_gates compile rows). The capture
// org held one Account, so every accepted chain reports rows=1.

func TestSoqlChildDepthLevelsNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "soql_child_depth_levels")
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	const cases, minAPI, maxAPI = 4, 50, 68
	if len(rows) != cases*(maxAPI-minAPI+1) {
		t.Fatalf("incomplete native matrix: %d rows", len(rows))
	}
	observed := make(map[string]bool, len(rows))
	for _, row := range rows {
		id, api, route, compiled, outcome := row[0], row[1], row[2], row[3], row[5]
		if route != "anonymous" || row[8] != "0" {
			t.Fatalf("unexpected native row %q", row)
		}
		key := id + "@" + api
		if observed[key] {
			t.Fatalf("duplicate native row %s", key)
		}
		observed[key] = true
		t.Run(key, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join(dir, id+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			analysis := sema.AnalyzeAnonymous(typesys.Index{}, string(source), api)
			if compiled == "False" {
				for _, d := range analysis.Diagnostics {
					if d.Code == "GLADESEMA_QUERY_CONTRACT" && strings.Contains(d.Message, outcome) {
						return
					}
				}
				t.Fatalf("native rejects %s@%s at compile time with %q; diagnostics=%v", id, api, outcome, analysis.Diagnostics)
			}
			if analysis.HasErrors() {
				t.Fatalf("native compiled %s@%s; diagnostics=%v", id, api, analysis.Diagnostics)
			}
			program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			machine := vm.New(nil)
			org := soqlChildDepthOrg(t, api)
			machine.SetOrg(&org)
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatalf("native ran %s@%s (%q); Glade: %v", id, api, outcome, err)
			}
			if len(result.Debug) != 1 || result.Debug[0] != outcome {
				t.Fatalf("native %s@%s %q; Glade debug=%v", id, api, outcome, result.Debug)
			}
		})
	}
	for level := 2; level <= 5; level++ {
		for api := minAPI; api <= maxAPI; api++ {
			key := fmt.Sprintf("depth%d@%d.0", level, api)
			if !observed[key] {
				t.Errorf("missing native row %s", key)
			}
		}
	}
}

// soqlChildDepthOrg seeds the captured org shape: one Account and the
// standard definitions the child chains traverse.
func soqlChildDepthOrg(t *testing.T, api string) storage.OrgState {
	t.Helper()
	org := storage.NewOrgState()
	org.APIVersion = api
	for _, name := range []string{"Account", "Contact", "Asset", "WorkOrder", "WorkOrderLineItem"} {
		definition, ok := storage.StandardObjectDefinition(name)
		if !ok {
			t.Fatalf("missing standard %s", name)
		}
		org.Objects[name] = storage.ObjectState{Definition: definition}
	}
	account := org.Objects["Account"]
	account.Records = map[storage.ID]storage.Record{
		"001000000000001": {ID: "001000000000001", Object: "Account", Fields: map[string]storage.Value{
			"Name": storage.StringValue("depth-root"),
		}},
	}
	org.Objects["Account"] = account
	return org
}
