package apextest

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// parentRefusalGaps are the cases with a difference, by method. None saves a row
// that native refuses, or refuses one that native saves, except loneFil.
//   - all bad: a row with an error of its own ends the statement here before the
//     others reach their parents, native reports both errors.
//   - part undelete of two masters: native gives the first refused row also the
//     error of the other refused master.
//   - loneFil zero: a new row that adds 0 to a SUM updates the parent natively.
//   - itemsUpdate: an opportunity whose products change does not update its account.
var parentRefusalGaps = map[string][]string{
	"afterBad":               {"all bad"},
	"itemsUpdate":            {"all update", "part update"},
	"loneFil":                {"zero insert"},
	"oldBad":                 {"all bad"},
	"pairAfterAfterUndelete": {"part undelete"},
	"pairAfterRuleUndelete":  {"part undelete"},
	"pairBeforeRuleUndelete": {"part undelete"},
	"pairRowAfterUndelete":   {"part undelete"},
	"pairRowBeforeUndelete":  {"part undelete"},
	"pairRowRuleUndelete":    {"part undelete"},
	"sumBad":                 {"all bad"},
}

var parentRefusalRows = regexp.MustCompile(`(R[BA][UD]) ([a-z][a-z0-9 ]*)`)

// parentRefusalText leaves out the row order of an update or delete, which is
// the known difference storedOrder of upsertOrderGaps, and the decimals of a
// roll-up on a standard object.
func parentRefusalText(text string) string {
	text = parentRefusalRows.ReplaceAllStringFunc(text, func(run string) string {
		names := strings.Fields(run)
		slices.Sort(names[1:])
		return strings.Join(names, " ")
	})
	return strings.ReplaceAll(text, ".00", "")
}

// TestParentRefusalMatchesNative saves, deletes and restores child rows whose
// parents refuse their new roll-up: by a validation rule, by addError or an
// exception in an update trigger, or by a record-triggered flow. Every trigger
// logs its rows with the old and new roll-ups; the rows left behind and what the
// next statement finds follow.
//
// NATIVE parent_refusal/org.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0.
func TestParentRefusalMatchesNative(t *testing.T) {
	replayRollupRows(t, "testdata/conformance/parent_refusal", parentRefusalGaps, parentRefusalText)
}

// TestParentFlowFailureRefusesChildren changes the roll-up of a parent whose
// after-save flow fails: it cannot create a record, or a validation rule refuses
// its update of the parent. The same flow saves with a parent that the rule lets
// through. The direct cases update the parent itself.
//
// NATIVE parent_flow_failure/org.tsv, @IsTest at 62.0 and 67.0.
func TestParentFlowFailureRefusesChildren(t *testing.T) {
	replayRollupRows(t, "testdata/conformance/parent_flow_failure", nil)
}
