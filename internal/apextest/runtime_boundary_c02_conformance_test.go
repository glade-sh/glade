package apextest

import "testing"

func TestRuntimeBoundaryC02NativeConformance(t *testing.T) {
	runRuntimeBoundaryCells(t, "C02", runConformanceSubtestParallel)
}
