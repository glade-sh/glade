package apextest

import (
	"path/filepath"
	"testing"
)

func TestG2PPaginationNative(t *testing.T) {
	const dir = "testdata/conformance/g2p_pagination"
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), neighborProbeNativeHeader)
	if len(rows) != 298 {
		t.Fatalf("got %d pagination observations, want 298", len(rows))
	}
	checkCapturedApexObservations(t, dir)
}
