package apextest

import "testing"

// Inside a trigger Limits.getHeapSize() counts what the trigger holds. A list
// that waits in a local of the caller is not in it; one that a static holds is.
// Glade counts far more there, see gaps.tsv.
func TestHeapInsideTriggerNativeConformance(t *testing.T) {
	compareSaveAnswers(t, "heap_inside_trigger")
}
