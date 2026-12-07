package apextest

import "testing"

func TestG2PDirectIDLiteralObservations(t *testing.T) {
	const dir = "testdata/conformance/g2p_id_literals"
	rows := readReleaseGateTSV(t, dir+"/org.tsv", neighborProbeNativeHeader)
	if len(rows) != 64 {
		t.Fatalf("expected 64 native observations, got %d", len(rows))
	}
	checkCapturedApexObservations(t, dir)
}
