package gladecli

import (
	"strings"
	"testing"
)

func TestQueryWithBindsAnonymousPositionNativeConformance(t *testing.T) {
	const dir = "../sema/testdata/conformance/query-with-binds-overload-diagnostic/anonymous-bind-map-positions"
	for _, row := range readNeighborCompilerRows(t, dir, 4) {
		t.Run(row.id+"/"+row.api, func(t *testing.T) {
			fixture := "048-" + strings.TrimPrefix(row.id, "neighbor_048_") + ".apex"
			code, stderr := runNeighborAnonymous(t, row.api, dir, fixture, "")
			assertNeighborAnonymousDiagnostic(t, row, code, stderr)
		})
	}
}
