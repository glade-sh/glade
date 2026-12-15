package apextest

import "testing"

func TestG2PLedger011NativeConformance(t *testing.T) {
	for _, dir := range []string{
		"g2p_final_collection_increment",
		"g2p_final_map_consumers",
		"g2p_list_add",
		"g2p_eventbus_lists",
		"g2p_named_change_events",
		"g2p_eventbus_filetype",
		"g2p_json_address_list",
		"g2p_email_json_results",
		"g2p_email_recipients",
		"g2p_email_masked_ids",
		"g2p_trigger_dml",
	} {
		t.Run(dir, func(t *testing.T) {
			checkCapturedApexObservationsEscaped(t, "testdata/conformance/"+dir, matchesCapturedCompileDiagnostic, true)
		})
	}
}
