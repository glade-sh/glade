package apextest

import (
	"fmt"
	"path/filepath"
	"testing"
)

// These captures hold the Flow and its invocable action at API 62 while the
// Apex issuing the DML varies. The criteria controls use the same assignment
// rules both before and after the field permission set is assigned.
func TestAutomationVersionedNativeConformance(t *testing.T) {
	path := filepath.Join(automationResidualFixture, "versioned", "org.tsv")
	rows := readAutomationResidualRows(t, path)
	type key struct{ api, route, method string }
	lines := make(map[key]int, len(rows))
	for i, row := range rows {
		k := key{row.API, row.Route, row.Method}
		if _, exists := lines[k]; exists {
			t.Fatalf("%s:%d duplicates %v", path, i+2, k)
		}
		lines[k] = i + 2
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		for _, route := range []string{"istest", "istest-no-grant"} {
			t.Run(api+"/"+route, func(t *testing.T) {
				granted := route == "istest"
				_, named := newAutomationResidualRun(t, api, "62.0", granted)
				methods := []string{"criteria"}
				if granted {
					methods = append(methods, "flowApexThrow", "flowApexThrowCaught", "flowApexThrowSave", "flowCallout", "flowCalloutAfterStart", "noAction")
				}
				for _, method := range methods {
					t.Run(method, func(t *testing.T) {
						line, ok := lines[key{api, route, method}]
						if !ok {
							t.Fatal("missing native observation")
						}
						want := rows[line-2].Observation
						got := named(method)
						if got != want {
							t.Fatalf("%s:%d\nnative=%s\nGlade =%s", path, line, want, got)
						}
					})
				}
			})
		}
	}
}
