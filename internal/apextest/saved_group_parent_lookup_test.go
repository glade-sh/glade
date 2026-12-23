package apextest

import "testing"

// At 67.0 and 68.0 the Group parent create fails; group_owner_default holds
// the isolated rows.
//
// NATIVE group-parent-lookup-setup internal/apextest/testdata/conformance/historical_lookup_debug/group-parent.tsv:2-25 istest 50-68
func TestSavedGroupParentLookupNative(t *testing.T) {
	testHistoricalLookupTraces(t, "group-parent.tsv", []string{
		"FlowOrchestrationWorkItem_ParentWorkItemId",
		"FlowOrchestrationWorkItem_RelatedRecordId",
		"MessagingChannel_FallbackQueueId",
		"MessagingChannel_SessionHandlerId",
	})
}

// After the Group create fails, the helper queries existing Group rows.
// TargetQueueId ran in a different scratch org from the other four methods
// and found two Groups there, so its 67.0 and 68.0 trace (line 3) depends on
// org data and is not replayed (RUN-FACTS.txt, Group parent setup). A fresh
// Developer scratch org holds one visible Group, so the fallback finds too
// few there; TestGroupVisibleRowsNative pins that.
//
// NATIVE group-queue-target-lookup-setup internal/apextest/testdata/conformance/historical_lookup_debug/group-queue-target.tsv:2 istest 50-66
func TestSavedGroupQueueTargetLookupNative(t *testing.T) {
	var apis []int
	for api := 50; api <= 66; api++ {
		apis = append(apis, api)
	}
	testHistoricalLookupTraces(t, "group-queue-target.tsv", []string{"MessagingChannel_TargetQueueId"}, apis...)
}
