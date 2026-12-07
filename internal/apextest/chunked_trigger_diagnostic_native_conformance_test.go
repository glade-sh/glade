package apextest

import "testing"

func TestChunkedTriggerDiagnosticNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "chunked_trigger_diagnostic", "ChunkDiagnosticTest", "62.0", "67.0")
}
