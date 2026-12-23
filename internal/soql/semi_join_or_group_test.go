package soql

import (
	"errors"
	"testing"
)

const (
	semiJoinOrGroupJoin   = "Id IN (SELECT OpportunityId FROM OpportunityContactRole)"
	semiJoinOrRejection   = "Semi join sub-selects are not allowed with the 'OR' operator"
	semiJoinNestedMessage = "Semi join sub-selects are only allowed at the top level WHERE expressions and not in nested WHERE expressions."
)

func semiJoinOrGroupOutcome(t *testing.T, query string) string {
	t.Helper()
	_, err := Parse(query)
	if err == nil {
		return "accepted"
	}
	var semi *SemiJoinError
	if errors.As(err, &semi) {
		return semi.Message
	}
	return "other"
}

// Rule conditions, one case each. NATIVE rows are in
// internal/apextest/testdata/conformance/semi_join_or_operator and
// child_semijoin_matrix/b; the apextest replay cites each line.
//
// NATIVE semi-join-or-group-nested semi_join_or_operator/root/org.tsv:2 anonymous 50.0
// NATIVE semi-join-and-or-group-nested semi_join_or_operator/root/org.tsv:10 anonymous 50.0
// NATIVE semi-join-or-group-nested child_semijoin_matrix/b/org.tsv:23 anonymous 67.0
// NATIVE semi-join-or-group-whole semi_join_or_operator/root/org.tsv:18 anonymous 50.0
// NATIVE semi-join-or semi_join_or_operator/child/org.tsv:2 anonymous 50.0
// NATIVE semi-join-or-second semi_join_or_operator/child/org.tsv:10 anonymous 50.0
// NATIVE semi-join-or-notin semi_join_or_operator/child/org.tsv:18 anonymous 50.0
// NATIVE semi-join-or-group-under-or semi_join_or_operator/placement/org.tsv:2 anonymous 50.0
// NATIVE semi-join-or-parenthesized-top-and semi_join_or_operator/placement/org.tsv:6 anonymous 67.0
// NATIVE semi-join-or-group-two-levels-down semi_join_or_operator/placement/org.tsv:10 anonymous 68.0
// NATIVE semi-join-or-join-in-inner-and semi_join_or_operator/placement/org.tsv:11 anonymous 50.0
// NATIVE semi-join-or-parenthesized-join semi_join_or_operator/placement/org.tsv:15 anonymous 67.0
// NATIVE semi-join-or-three-operand-group semi_join_or_operator/placement/org.tsv:19 anonymous 68.0
// NATIVE semi-join-or-paren-join semi_join_or_operator/group_shapes/org.tsv:3 anonymous 67.0
// NATIVE semi-join-or-paren-join semi_join_or_operator/group_shapes/org.tsv:6 anonymous 67.0
// NATIVE semi-join-or-paren-join semi_join_or_operator/group_shapes/org.tsv:15 anonymous 67.0
// NATIVE semi-join-or-group-and-nested semi_join_or_operator/group_shapes/org.tsv:9 anonymous 67.0
// NATIVE semi-join-or-group-and-nested semi_join_or_operator/group_shapes/org.tsv:12 anonymous 67.0
// NATIVE semi-join-or-group-antijoin semi_join_or_operator/group_shapes/org.tsv:18 anonymous 67.0
// NATIVE semi-join-or-group-reference semi_join_or_operator/group_shapes/org.tsv:21 anonymous 67.0
// NATIVE semi-join-or-two-joins semi_join_or_operator/group_shapes/org.tsv:24 anonymous 67.0
// NATIVE semi-join-or-two-joins semi_join_or_operator/group_shapes/org.tsv:27 anonymous 67.0
// NATIVE semi-join-or-two-joins semi_join_or_operator/group_shapes/org.tsv:30 anonymous 67.0
func TestSemiJoinOrGroupNativeConditions(t *testing.T) {
	const scalar = "StageName = 'Closed Won'"
	w := func(where string) string { return "SELECT Id FROM Opportunity WHERE " + where }
	for _, tc := range []struct{ name, query, want string }{
		// The group is the left operand of the top-level AND.
		{"group_left_of_top_and", "SELECT Id FROM Opportunity WHERE (" + semiJoinOrGroupJoin + " OR " + scalar + ") AND Name != null", semiJoinNestedMessage},
		// The group is the right operand of the top-level AND.
		{"group_right_of_top_and", "SELECT Id FROM Opportunity WHERE Name != null AND (" + semiJoinOrGroupJoin + " OR " + scalar + ")", semiJoinNestedMessage},
		// The same group in a child relationship WHERE.
		{"child_group_left_of_top_and", "SELECT Id, (SELECT Id FROM Opportunities WHERE (" + semiJoinOrGroupJoin + " OR " + scalar + ") AND Name != null) FROM Account", semiJoinNestedMessage},
		// The join is the second operand of the group.
		{"join_second_in_group", "SELECT Id FROM Opportunity WHERE (" + scalar + " OR " + semiJoinOrGroupJoin + ") AND Name != null", semiJoinNestedMessage},
		// Without a top-level AND the parenthesized OR stays the OR rejection.
		{"group_is_whole_where", "SELECT Id FROM Opportunity WHERE (" + semiJoinOrGroupJoin + " OR " + scalar + ")", semiJoinOrRejection},
		// Without parentheses the OR stays the OR rejection.
		{"ungrouped_or", "SELECT Id, (SELECT Id FROM Opportunities WHERE " + semiJoinOrGroupJoin + " OR " + scalar + ") FROM Account", semiJoinOrRejection},
		{"ungrouped_or_join_second", "SELECT Id, (SELECT Id FROM Opportunities WHERE " + scalar + " OR " + semiJoinOrGroupJoin + ") FROM Account", semiJoinOrRejection},
		{"ungrouped_or_not_in", "SELECT Id, (SELECT Id FROM Opportunities WHERE Id NOT IN (SELECT OpportunityId FROM OpportunityContactRole) OR " + scalar + ") FROM Account", semiJoinOrRejection},
		// Any parenthesized AND or OR group below the WHERE root on the path to
		// a join under OR reports the nested rejection.
		{"group_under_or", w("(" + semiJoinOrGroupJoin + " OR " + scalar + ") OR Name = 'x'"), semiJoinNestedMessage},
		{"parenthesized_top_and", w("((" + semiJoinOrGroupJoin + " OR " + scalar + ") AND Name != null)"), semiJoinNestedMessage},
		{"group_two_levels_down", w("Name != null AND (Amount > 0 AND (" + semiJoinOrGroupJoin + " OR " + scalar + "))"), semiJoinNestedMessage},
		{"join_in_inner_and", w("((" + semiJoinOrGroupJoin + " AND Amount > 0) OR " + scalar + ") AND Name != null"), semiJoinNestedMessage},
		{"parenthesized_join", w("((" + semiJoinOrGroupJoin + ") OR " + scalar + ") AND Name != null"), semiJoinNestedMessage},
		{"three_operand_group", w("(" + semiJoinOrGroupJoin + " OR " + scalar + " OR Amount > 0) AND Name != null"), semiJoinNestedMessage},
		// Parentheses around the join alone are not a group: the OR rejection
		// stays, on either side and in a child WHERE.
		{"top_or_paren_join_left", w("(" + semiJoinOrGroupJoin + ") OR Name = 'x'"), semiJoinOrRejection},
		{"top_or_paren_join_right", w("Name = 'x' OR (" + semiJoinOrGroupJoin + ")"), semiJoinOrRejection},
		{"child_top_or_paren_join", "SELECT Id, (SELECT Id FROM Opportunities WHERE (" + semiJoinOrGroupJoin + ") OR StageName = 'x') FROM Account", semiJoinOrRejection},
		// A parenthesized AND group under a top-level OR, either side.
		{"top_or_group_and", w("(" + semiJoinOrGroupJoin + " AND Amount > 0) OR Name = 'x'"), semiJoinNestedMessage},
		{"top_or_group_and_right", w("Name = 'x' OR (Amount > 0 AND " + semiJoinOrGroupJoin + ")"), semiJoinNestedMessage},
		// The join kind does not change the rule.
		{"group_antijoin", w("(Id NOT IN (SELECT OpportunityId FROM OpportunityContactRole) OR StageName = 'x') AND Name != null"), semiJoinNestedMessage},
		{"group_reference_join", w("(AccountId IN (SELECT Id FROM Account WHERE Name != null) OR StageName = 'x') AND Name != null"), semiJoinNestedMessage},
		// A second join elsewhere in the WHERE does not change the rule.
		{"two_joins_group_first", w("(" + semiJoinOrGroupJoin + " OR StageName = 'x') AND AccountId IN (SELECT Id FROM Account WHERE Name != null)"), semiJoinNestedMessage},
		{"two_joins_group_second", w(semiJoinOrGroupJoin + " AND (StageName = 'x' OR AccountId IN (SELECT Id FROM Account WHERE Name != null))"), semiJoinNestedMessage},
		{"two_joins_in_group", w("(" + semiJoinOrGroupJoin + " OR AccountId IN (SELECT Id FROM Account WHERE Name != null)) AND Name != null"), semiJoinNestedMessage},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := semiJoinOrGroupOutcome(t, tc.query); got != tc.want {
				t.Fatalf("%s: got %q, want %q", tc.query, got, tc.want)
			}
		})
	}
}

// Shapes no capture shows keep the merge-base result: a parenthesized join
// with no OR anywhere, a doubly parenthesized join or a parenthesized join in
// a parenthesized whole WHERE under OR (the OR rejection), and an ungrouped
// AND inside the OR, which stays a syntax rejection.
func TestSemiJoinOrGroupUncapturedShapesKeepMergeBase(t *testing.T) {
	const scalar = "StageName = 'Closed Won'"
	for _, tc := range []struct{ name, where, want string }{
		{"parenthesized_join_without_or", "(" + semiJoinOrGroupJoin + ") AND Name != null", "accepted"},
		{"double_parenthesized_join_under_or", "((" + semiJoinOrGroupJoin + ")) OR Name = 'x'", semiJoinOrRejection},
		{"parenthesized_join_in_whole_where_or", "((" + semiJoinOrGroupJoin + ") OR Name = 'x')", semiJoinOrRejection},
		{"ungrouped_and_inside_group", "(Name != null AND " + semiJoinOrGroupJoin + " OR " + scalar + ") AND Amount > 0", "other"},
		{"ungrouped_and_at_top", "Name != null AND " + semiJoinOrGroupJoin + " OR " + scalar, "other"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			query := "SELECT Id FROM Opportunity WHERE " + tc.where
			if got := semiJoinOrGroupOutcome(t, query); got != tc.want {
				t.Fatalf("%s: got %q, want %q", query, got, tc.want)
			}
		})
	}
}
