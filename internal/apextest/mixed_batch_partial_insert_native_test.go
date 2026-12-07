package apextest

import "testing"

func TestMixedSurvivorBatchLimitNativeConformance(t *testing.T) {
	t.Run("batchSizes", func(t *testing.T) {
		runPartialInsertTriggerInputCapture(t, "mixed_batch", "limitProbe")
	})
	t.Run("phaseOrder", func(t *testing.T) {
		runPartialInsertTriggerInputCapture(t, "mixed_batch_order", "phaseProbe", "project")
	})
}
