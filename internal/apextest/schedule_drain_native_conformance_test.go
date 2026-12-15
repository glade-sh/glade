package apextest

import "testing"

func TestScheduleDrainDirectBatchFinishQueueableAndScheduledCallbackNativeConformance(t *testing.T) {
	runNativeObservationProject(t, "schedule_drain", "ScheduleDrainObservationTest", nativeAPIs50Through68(), 8)
}
