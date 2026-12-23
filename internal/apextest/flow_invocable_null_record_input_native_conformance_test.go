package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// An Invocable.Action flow call that passes an explicit null for a record
// input, where the flow assigns that input to another record variable of the
// same object: the action succeeds and a subflow that receives the assigned
// variable reads null. The three invocable Record routes are the action
// called directly and from an Apex trigger on insert and update. The six
// createInterview and Flow.Interview.<Name> Record routes are compared with
// them as controls.
func TestFlowInvocableNullRecordInputAssignmentNativeConformance(t *testing.T) {
	const precedence = "testdata/conformance/flow_subflow_scalar_precedence"
	const probe = "System.assert(false,'OBS|'+JSON.serialize(BindingProbe.observe()));"
	recordRoutes := func(t *testing.T, routes map[string]string) map[string]string {
		t.Helper()
		selected := map[string]string{}
		invocable := 0
		for route, value := range routes {
			if !strings.Contains(route, "/Record") {
				continue
			}
			selected[route] = value
			if strings.Contains(route, "/invocable/") {
				invocable++
			}
		}
		if len(selected) != 9 || invocable != 3 {
			t.Fatalf("Record routes=%d invocable=%d, want 9 and 3", len(selected), invocable)
		}
		return selected
	}
	// Class, trigger and flow all at the row's API.
	for _, api := range []string{"62.0", "67.0"} {
		for _, context := range []string{"anonymous", "istest"} {
			path := filepath.Join(precedence, "native", "api"+strings.TrimSuffix(api, ".0"), context, "org.tsv")
			t.Run("flow-and-class/"+api+"/"+context, func(t *testing.T) {
				raw, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				want := map[string]string{}
				lines := map[string]int{}
				for index, row := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
					route, value, _ := strings.Cut(row, "\t")
					var observation string
					if err := json.Unmarshal([]byte(value), &observation); err != nil {
						t.Fatal(err)
					}
					want[route] = observation
					lines[route] = index + 2
				}
				want = recordRoutes(t, want)
				got := flowLookupNullProbe(t, filepath.Join(precedence, "project"), api, context, true, "BindingProbeTest", "observeScalarPrecedence", probe)
				got = recordRoutes(t, got)
				for route, expected := range want {
					if got[route] != expected {
						t.Errorf("NATIVE flow-invocable-null-record-input %s:%d %s %s %s: native=%q; Glade=%q", path, lines[route], context, api, route, expected, got[route])
					}
				}
			})
		}
	}
	// Class and trigger at the row's API; the flow stays at API 62.0.
	path := filepath.Join("testdata/conformance/flow_lookup_null_assignment", "class_api", "org.tsv")
	rows := flowLookupNullCaptureRows(t, path)
	if len(rows) != 14 {
		t.Fatalf("class API rows=%d, want 14", len(rows))
	}
	for _, row := range rows {
		t.Run("class/"+row.api+"/"+row.context, func(t *testing.T) {
			want := recordRoutes(t, row.want)
			got := flowLookupNullProbe(t, filepath.Join(precedence, "project"), row.api, row.context, false, "BindingProbeTest", "observeScalarPrecedence", probe)
			flowLookupNullCompare(t, fmt.Sprintf("%s:%d %s %s", path, row.line, row.context, row.api), want, recordRoutes(t, got))
		})
	}
}
