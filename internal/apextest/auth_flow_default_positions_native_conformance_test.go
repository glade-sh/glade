package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// AuthProvider FlowDefaultAccountId and FlowDefaultProfileId, absent from the
// captured org: the compile text and the caret of a field read, a field
// write, a constructor field, a SELECT column and a WHERE column, in saved
// classes and in anonymous Apex.
func TestAuthFlowDefaultPositionsNativeConformance(t *testing.T) {
	compareRouteRows(t, "auth_flow_default_positions", []string{"62.0", "64.0", "67.0"})
}

func TestAuthFlowDefaultSavedCompileReportCarets(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "auth_flow_default_positions")
	cases := readNativeTSV(t, filepath.Join(dir, "cases.tsv"))
	for _, id := range []string{"fd_saved_FlowDefaultAccountRead", "fd_saved_FlowDefaultCtor", "fd_saved_FlowDefaultOneLine"} {
		t.Run(id, func(t *testing.T) {
			for _, c := range cases {
				if c["id"] != id {
					continue
				}
				name, body, ok := routeRowsSavedSource(t, dir, c)
				if !ok {
					t.Fatal("missing saved source")
				}
				problems := compileGateProblems(routeRowsSavedErrors(t, dir, "62.0", name, body))
				positions := routeRowsPositions(t, dir)[id+"/62.0"]
				if len(problems) != 1 || len(positions) != 1 {
					t.Fatalf("compile problems = %+v, captured carets = %v", problems, positions)
				}
				want := positions[0]
				if got := fmt.Sprintf("%d:%d", problems[0].Line, problems[0].Column); got != want {
					t.Fatalf("compile report caret = %s, want %s", got, want)
				}
				if !strings.Contains(problems[0].Message, "FlowDefaultAccountId") {
					t.Fatalf("compile report message = %q", problems[0].Message)
				}
				return
			}
			t.Fatal("missing native case")
		})
	}
}
