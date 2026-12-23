package soql

import (
	"encoding/csv"
	"os"
	"strings"
	"testing"
)

// NATIVE child query with sibling relationships and a conjunctive semi-join:
// testdata/child_semijoin_siblings/org.tsv:2-3 anonymous 62.0 and 67.0.
// The same query also passed the isTest route at lines 6-7.
func TestChildSemiJoinSiblingNativeConformance(t *testing.T) {
	f, err := os.Open("testdata/child_semijoin_siblings/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	seen := make(map[string]bool)
	for _, row := range rows[1:] {
		if row[0] != "query" {
			continue
		}
		if row[2] != "anonymous" || row[3] != "True" || row[4] != "True" || row[5] != "QUERY=accepted" {
			t.Fatalf("unexpected native row: %q", row)
		}
		if seen[row[1]] {
			t.Fatalf("duplicate native version: %q", row[1])
		}
		seen[row[1]] = true
		t.Run(row[1], func(t *testing.T) {
			_, err := Parse("SELECT Id, (SELECT Id FROM Contacts WHERE Email != null), (SELECT Id, Name FROM Opportunities WHERE StageName = 'Prospecting' AND Id IN (SELECT OpportunityId FROM OpportunityContactRole WHERE Role = 'Decision Maker') LIMIT 1), (SELECT Id FROM Cases LIMIT 1) FROM Account")
			if err != nil {
				t.Fatal(err)
			}
		})
	}
	if len(seen) != 2 || !seen["62.0"] || !seen["67.0"] {
		t.Fatalf("missing native versions: %v", seen)
	}
}

// Salesforce puts no limit on the parent query or on the clauses of a child
// query with a semi-join.
// NATIVE internal/apextest/testdata/conformance/soql_access_mode_order/org.tsv
// anonymous 50.0-68.0: aCsemiParentLimit, aCsemiParentMode, aCsemiOrder
func TestChildSemiJoinNeighborsAccepted(t *testing.T) {
	const base = "SELECT Id, (SELECT Id FROM Contacts WHERE Email != null), (SELECT Id, Name FROM Opportunities WHERE StageName = 'Prospecting' AND Id IN (SELECT OpportunityId FROM OpportunityContactRole WHERE Role = 'Decision Maker') LIMIT 1), (SELECT Id FROM Cases LIMIT 1) FROM Account"
	for name, query := range map[string]string{
		"child_order":  strings.Replace(base, ") LIMIT 1), (SELECT Id FROM Cases", ") ORDER BY Name LIMIT 1), (SELECT Id FROM Cases", 1),
		"parent_limit": base + " LIMIT 1",
		"parent_mode":  base + " WITH USER_MODE",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse(query); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// NATIVE internal/apextest/testdata/conformance/child_semijoin_matrix: Salesforce rejects a
// child semi-join joined by OR or inside a nested group at 62.0 and 67.0.
func TestChildSemiJoinMatrixNativeRejectionsStayRejected(t *testing.T) {
	const join = "Id IN (SELECT OpportunityId FROM OpportunityContactRole)"
	for _, where := range []string{
		join + " OR StageName = 'Closed Won'",
		"(" + join + " OR StageName = 'Closed Won') AND Name != null",
	} {
		query := "SELECT Id, (SELECT Id FROM Opportunities WHERE " + where + "), (SELECT Id FROM Contacts) FROM Account"
		if _, err := Parse(query); err == nil {
			t.Fatalf("accepted %q", where)
		}
	}
}
