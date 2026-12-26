package apextest

import "testing"

// TestRollupUnchangedMatchesNative runs statements that leave a roll-up as it
// was: rows with 0 or without an amount, rows outside the filter, changes that
// add up to nothing, ties of a MIN or MAX, moves, deletes and undeletes, and
// rows that are parents themselves. Each line names the update triggers that the
// parents ran with the old and the new roll-up, the stored roll-ups and how
// often their flows ran. "rule" is the same statement with a rule that refuses
// every update of a parent.
//
// NATIVE rollup_unchanged/org.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0.
func TestRollupUnchangedMatchesNative(t *testing.T) {
	replayCapturedMethods(t, "testdata/conformance/rollup_unchanged", nil)
}
