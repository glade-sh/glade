package apextest

import (
	"regexp"
	"strings"
	"testing"
)

// twoParentRollupGaps are the cases with a difference, by method. A plain update
// shows its rows in Id order natively and in list order here, so the first row
// of rowsBlankFirst is another one (upsertOrderGaps storedOrder).
var twoParentRollupGaps = map[string][]string{
	"rowsBlankFirst": {"blankUpdate "},
}

// TestTwoParentRollupMatchesNative saves rows with two master-detail parents.
// Both parents have roll-ups and formulas over them, one has a parent with a
// roll-up of its own. Every update trigger logs the old and the new values and
// what a query reads of all three.
//
// NATIVE two_parent_rollup/org.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0.
func TestTwoParentRollupMatchesNative(t *testing.T) {
	replayRollupRows(t, "testdata/conformance/two_parent_rollup", twoParentRollupGaps)
}

// TestSummaryFirstChildMatchesNative takes parents through their first and their
// last child, and deletes and undeletes one of two parents, with and without a
// trigger on the child. The parents' triggers log their roll-ups and formulas
// over them, the child's triggers formulas over the parent.
//
// NATIVE summary_first_child/org.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0.
func TestSummaryFirstChildMatchesNative(t *testing.T) {
	// A number formula that treats blanks as blank is null over an empty MAX
	// natively and 0 on a trigger row here, as over any other empty number.
	blank := regexp.MustCompile(`(\d+/\d+/null/null/\d+)/(?:null|0)/`)
	// The after undelete trigger of a parent reads its roll-ups as still empty
	// natively. Here they are back already.
	gaps := map[string][]string{"deleteAQ": {"undeleteA "}, "deleteAV": {"undeleteA "}, "deleteBQ": {"undeleteB "}, "deleteBV": {"undeleteB "}}
	replayRollupRows(t, "testdata/conformance/summary_first_child", gaps, func(text string) string { return blank.ReplaceAllString(text, "$1/*/") })
}

// TestParentFormulaRefusesOverdrawnInsert refuses a parent by a formula over its
// new roll-up.
//
// NATIVE two_parent_rollup/org.tsv leftRefused, @IsTest at 50.0, 62.0, 67.0 and 68.0.
func TestParentFormulaRefusesOverdrawnInsert(t *testing.T) {
	cache := newConformanceProjectCache(t)
	for _, api := range []string{"50.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			run := Run(cache.index(t, api, capturedProjectFiles(t, "testdata/conformance/two_parent_rollup", api)), Options{NoDiskCache: true, Parallelism: 4})
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					if result.MethodName == "leftRefused" && (result.Problem == nil || !strings.Contains(result.Problem.Message, "overdrawn")) {
						t.Errorf("leftRefused: %+v", result.Problem)
					}
				}
			}
		})
	}
}
