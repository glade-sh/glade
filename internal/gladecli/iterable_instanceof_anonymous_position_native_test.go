package gladecli

import (
	"strings"
	"testing"
)

func TestIterableInstanceofAnonymousPositionNativeConformance(t *testing.T) {
	const dir = "../sema/testdata/conformance/iterable-instanceof-diagnostic/anonymous-subtype-positions"
	for _, row := range readNeighborCompilerRows(t, dir, 18) {
		t.Run(row.id+"/"+row.api, func(t *testing.T) {
			fixture := "043-" + strings.TrimPrefix(row.id, "neighbor_043_") + ".apex"
			code, stderr := runNeighborAnonymous(t, row.api, dir, fixture, "NeighborTypes.cls")
			assertNeighborAnonymousDiagnostic(t, row, code, stderr)
		})
	}
}
