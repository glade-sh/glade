package apextest

import "testing"

func TestG2P067PaymentNeighborsNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/g2p_payment_adapter_neighbors"
	g2pRunNativeRows(t, dir, []string{"CTXGET_A", "CTXGET_T", "HIER_A", "NOTIFCTX2_A", "NOTIFCTX_A",
		"POSTAUTH_A", "RETRY_STATE_A", "REVCAST_A", "SALECAST_A", "SETBANK_A", "SETTERS_A", "SETTERS_T"}, "")
}
