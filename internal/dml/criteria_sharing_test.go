package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func criteriaRuleOrg() storage.OrgState {
	org := testOrg()
	org.Objects["Case"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Case", KeyPrefix: "500", SharingModel: "Private",
		Fields: map[string]storage.Field{"Subject": {APIName: "Subject", Type: storage.FieldString}},
		CriteriaSharingRules: []storage.CriteriaSharingRule{{Name: "Subject", TargetGroup: "CriteriaTarget", AccessLevel: "Read",
			Criteria: []storage.CriteriaSharingCondition{{Field: "Subject", Operation: "equals", Value: "MATCH"}}}}}, Records: map[storage.ID]storage.Record{}}
	org.Objects["Group"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Group", KeyPrefix: "00G"}, Records: map[storage.ID]storage.Record{
		"00G000000000002": {Object: "Group", ID: "00G000000000002", Fields: map[string]storage.Value{"DeveloperName": storage.StringValue("CriteriaTarget"), "Type": storage.StringValue("Regular")}},
	}}
	org.IDSequences["Group"] = 9
	return org
}

func criteriaRuleRows(org *storage.OrgState) map[storage.ID]storage.Record {
	rows := map[storage.ID]storage.Record{}
	for id, row := range org.Objects["CaseShare"].Records {
		rows[id] = row
	}
	return rows
}

func setCriteriaCase(org *storage.OrgState, id storage.ID, subject string, deleted bool) {
	cases := org.Objects["Case"]
	cases.Records[id] = storage.Record{Object: "Case", ID: id, Fields: map[string]storage.Value{"Subject": storage.StringValue(subject)}, System: storage.SystemFields{IsDeleted: deleted}}
	org.Objects["Case"] = cases
}

// Rule rows follow the criteria at each commit: a matching record gains one row
// for the target group, an unchanged match keeps its row and id, a record that
// stops matching or is deleted loses it, and a record that never matched never
// has one. Manual rows are left alone.
func TestReconcileCriteriaSharingGrantsAndRevokes(t *testing.T) {
	org := criteriaRuleOrg()
	if err := ReconcileCriteriaSharing(&org); err != nil {
		t.Fatal(err)
	}
	if len(criteriaRuleRows(&org)) != 0 {
		t.Fatal("rows without records")
	}
	setCriteriaCase(&org, "500000000000001", "MATCH", false)
	setCriteriaCase(&org, "500000000000002", "OTHER", false)
	if err := ReconcileCriteriaSharing(&org); err != nil {
		t.Fatal(err)
	}
	rows := criteriaRuleRows(&org)
	if len(rows) != 1 {
		t.Fatalf("rows=%d, want 1: %v", len(rows), rows)
	}
	var grantID storage.ID
	for id, row := range rows {
		grantID = id
		if row.Fields["CaseId"].ID != "500000000000001" || row.Fields["UserOrGroupId"].ID != "00G000000000002" || row.Fields["RowCause"].String != "Rule" || row.Fields["CaseAccessLevel"].String != "Read" {
			t.Fatalf("wrong row %v", row)
		}
	}
	manual := org.Objects["CaseShare"]
	manual.Records["50b000000000099"] = storage.Record{Object: "CaseShare", ID: "50b000000000099", Fields: map[string]storage.Value{"CaseId": storage.IDValue("500000000000002"), "UserOrGroupId": storage.IDValue("005000000000002"), "RowCause": storage.StringValue("Manual"), "CaseAccessLevel": storage.StringValue("Read")}}
	org.Objects["CaseShare"] = manual
	if err := ReconcileCriteriaSharing(&org); err != nil {
		t.Fatal(err)
	}
	if _, ok := criteriaRuleRows(&org)[grantID]; !ok || len(criteriaRuleRows(&org)) != 2 {
		t.Fatalf("unchanged match lost its row or manual row removed: %v", criteriaRuleRows(&org))
	}
	setCriteriaCase(&org, "500000000000002", "MATCH", false)
	setCriteriaCase(&org, "500000000000001", "OTHER", false)
	if err := ReconcileCriteriaSharing(&org); err != nil {
		t.Fatal(err)
	}
	rule := map[storage.ID]bool{}
	for _, row := range criteriaRuleRows(&org) {
		if row.Fields["RowCause"].String == "Rule" {
			rule[row.Fields["CaseId"].ID] = true
		}
	}
	if len(rule) != 1 || !rule["500000000000002"] {
		t.Fatalf("update into and out: %v", rule)
	}
	setCriteriaCase(&org, "500000000000002", "MATCH", true)
	if err := ReconcileCriteriaSharing(&org); err != nil {
		t.Fatal(err)
	}
	for _, row := range criteriaRuleRows(&org) {
		if row.Fields["RowCause"].String == "Rule" {
			t.Fatalf("deleted record kept its Rule row: %v", row)
		}
	}
	// Removing the rule configuration revokes the rows it granted.
	setCriteriaCase(&org, "500000000000003", "MATCH", false)
	if err := ReconcileCriteriaSharing(&org); err != nil {
		t.Fatal(err)
	}
	cases := org.Objects["Case"]
	cases.Definition.CriteriaSharingRules = nil
	org.Objects["Case"] = cases
	if err := ReconcileCriteriaSharing(&org); err != nil {
		t.Fatal(err)
	}
	for _, row := range criteriaRuleRows(&org) {
		if row.Fields["RowCause"].String == "Rule" {
			t.Fatalf("removed rule kept its row: %v", row)
		}
	}
}

// Unsupported condition shapes do not grant access without native evidence.
func TestReconcileCriteriaSharingUnsupportedOperations(t *testing.T) {
	// notEqual has a row, share.ne in rule_criteria/rules.tsv, and grants.
	for operation, want := range map[string]int{"includes": 0, "excludes": 0, "greaterThan": 0, "lessThan": 0, "isNull": 0, "in": 0, "": 0, "notEqual": 1} {
		org := criteriaRuleOrg()
		cases := org.Objects["Case"]
		cases.Definition.CriteriaSharingRules[0].Criteria[0].Operation = operation
		org.Objects["Case"] = cases
		setCriteriaCase(&org, "500000000000001", "OTHER", false)
		if err := ReconcileCriteriaSharing(&org); err != nil {
			t.Fatal(err)
		}
		if got := len(criteriaRuleRows(&org)); got != want {
			t.Errorf("%q granted access %d times, want %d", operation, got, want)
		}
	}
}

func TestCriteriaSharingPreservesUnownedRuleRows(t *testing.T) {
	org := criteriaRuleOrg()
	storage.EnsureStandardObject(&org, "CaseShare")
	shares := org.Objects["CaseShare"]
	shares.Records["50b000000000099"] = storage.Record{ID: "50b000000000099", Object: "CaseShare", Fields: map[string]storage.Value{"CaseId": storage.IDValue("500000000000099"), "UserOrGroupId": storage.IDValue("00G000000000099"), "RowCause": storage.StringValue("Rule")}}
	org.Objects["CaseShare"] = shares
	setCriteriaCase(&org, "500000000000001", "MATCH", false)
	if err := ReconcileCriteriaSharing(&org); err != nil {
		t.Fatal(err)
	}
	if _, ok := org.Objects["CaseShare"].Records["50b000000000099"]; !ok {
		t.Fatal("unowned Rule share removed alongside supported rule")
	}
	cases := org.Objects["Case"]
	cases.Definition.CriteriaSharingRules = nil
	org.Objects["Case"] = cases
	if err := ReconcileCriteriaSharing(&org); err != nil {
		t.Fatal(err)
	}
	if _, ok := org.Objects["CaseShare"].Records["50b000000000099"]; !ok {
		t.Fatal("unowned Rule share removed")
	}
}

// A form of a rule value without a row shares nothing, also from a stored
// definition: an empty element would be a part of the Subject of every Case.
func TestReconcileCriteriaSharingUncapturedValues(t *testing.T) {
	for _, tc := range []struct {
		operation, value string
		want             int
	}{
		{"contains", "Open,", 0}, {"contains", ",Open", 0}, {"contains", "Open,,Closed", 0}, {"contains", `"",Open`, 0}, {"contains", `""`, 0}, {"contains", "", 0}, {"contains", " ", 0},
		{"startsWith", "Open,", 0}, {"startsWith", "Open,,Closed", 0}, {"startsWith", `"Open",""`, 0}, {"startsWith", "", 0},
		{"notContain", "Open,", 0}, {"notContain", `"",Open`, 0}, {"notContain", "", 0},
		{"equals", "Open,", 0}, {"equals", `"",Open`, 0},
		{"notEqual", "Open,", 0}, {"notEqual", "Open,,Closed", 0},
		// Captured forms, on the Subjects Open, other and none.
		{"contains", "Open", 1}, {"contains", "Open,oth", 2}, {"startsWith", "Op", 1}, {"notContain", "Open", 2}, {"equals", "Open", 1}, {"equals", "", 1}, {"notEqual", "Open", 2}, {"notEqual", "", 2},
	} {
		org := criteriaRuleOrg()
		cases := org.Objects["Case"]
		cases.Definition.CriteriaSharingRules[0].Criteria[0] = storage.CriteriaSharingCondition{Field: "Subject", Operation: tc.operation, Value: tc.value}
		org.Objects["Case"] = cases
		setCriteriaCase(&org, "500000000000001", "Open", false)
		setCriteriaCase(&org, "500000000000002", "other", false)
		cases.Records["500000000000003"] = storage.Record{Object: "Case", ID: "500000000000003", Fields: map[string]storage.Value{}}
		if err := ReconcileCriteriaSharing(&org); err != nil {
			t.Fatal(err)
		}
		if got := len(criteriaRuleRows(&org)); got != tc.want {
			t.Errorf("%s %q shares %d Cases, want %d", tc.operation, tc.value, got, tc.want)
		}
	}
}
