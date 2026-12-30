package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// ruleRoutes answers one criterion on the way that each kind of rule takes.
var ruleRoutes = map[ruleKind]func(*Engine, storage.WorkflowCriteriaItem, storage.Record, storage.ObjectDefinition) (bool, bool){
	workflowRule: func(e *Engine, item storage.WorkflowCriteriaItem, record storage.Record, definition storage.ObjectDefinition) (bool, bool) {
		return evaluateWorkflowRule(storage.WorkflowRule{Active: true, Criteria: []storage.WorkflowCriteriaItem{item}}, record, definition, e.Org)
	},
	assignmentRule: func(e *Engine, item storage.WorkflowCriteriaItem, record storage.Record, definition storage.ObjectDefinition) (bool, bool) {
		return e.assignmentEntryMatches(assignmentRule, storage.AssignmentRuleEntry{Criteria: []storage.WorkflowCriteriaItem{item}}, record, definition)
	},
	autoResponseRule: func(e *Engine, item storage.WorkflowCriteriaItem, record storage.Record, definition storage.ObjectDefinition) (bool, bool) {
		definition.APIName = "Lead"
		return e.assignmentEntryMatches(autoResponseRule, storage.AssignmentRuleEntry{Criteria: []storage.WorkflowCriteriaItem{item}}, record, definition)
	},
	duplicateRule: func(e *Engine, item storage.WorkflowCriteriaItem, record storage.Record, definition storage.ObjectDefinition) (bool, bool) {
		e.Org.Objects[definition.APIName] = storage.ObjectState{Definition: definition}
		return DuplicateRuleApplies(e.Org, storage.DuplicateRule{Filter: storage.DuplicateRuleFilter{Items: []storage.DuplicateRuleFilterItem{{Field: item.Field, Operation: item.Operation, Value: item.Value}}}}, record)
	},
}

// The operators of rule criteria by type of field and by kind of rule. A kind
// of rule needs a route here and answers every case that it has rows for: a
// duplicate rule for text, a sharing rule for text with letter case.
//
// NATIVE rule_criteria/org.tsv istest 50.0,62.0 wr_*, assign_*, and ScCritTest 62.0
// NATIVE automation_residual_paths/org.tsv 62.0,67.0 T1-T12, N1-N13, P1-P5, M1-M4, B1-B3, D1-D7
func TestRuleCriteriaByOperatorTypeAndKind(t *testing.T) {
	text := func(values ...string) []storage.Value {
		out := []storage.Value{storage.NullValue()}
		for _, value := range values {
			out = append(out, storage.StringValue(value))
		}
		return out
	}
	numbers := []storage.Value{storage.NullValue(), storage.DecimalValue("4"), storage.DecimalValue("5"), storage.DecimalValue("6"), storage.DecimalValue("0")}
	dates := []storage.Value{storage.NullValue(), storage.DateValue("2025-12-31"), storage.DateValue("2026-01-01"), storage.DateValue("2026-01-02")}
	times := []storage.Value{storage.NullValue(), storage.DateTimeValue("2026-01-15T00:00:00Z"), storage.DateTimeValue("2026-01-15T10:00:00Z"), storage.DateTimeValue("2026-01-15T10:00:30Z")}
	boxes := []storage.Value{storage.NullValue(), storage.BooleanValue(false), storage.BooleanValue(true)}
	words := text("closed", "Closed", "CLOSED", "Is closed", "IS CLOSED", "open")
	list := text("Closed", "closed", "OPEN", "Reopened", "Open,Closed", "other")
	picks := text("va", "vb", "vold", "free")
	choices := text("a", "b", "a;b", "c", "a;b;c")
	field := storage.Field{APIName: "F__c", PicklistValues: []storage.PicklistValue{{Value: "va", Label: "Label A", Active: true}, {Value: "vb", Label: "Label B", Active: true}, {Value: "vold", Label: "Label Old"}}}
	// want has one letter for each value, the first for null.
	cases := []struct {
		kind             storage.FieldType
		operation, value string
		records          []storage.Value
		want             string
	}{
		{storage.FieldString, "equals", "closed", words, "nyyynnn"},
		{storage.FieldString, "notEqual", "closed", words, "ynnnyyy"},
		{storage.FieldString, "contains", "lose", words, "nyyyyyn"},
		{storage.FieldString, "notContain", "lose", words, "ynnnnny"},
		{storage.FieldString, "startsWith", "clos", words, "nyyynnn"},
		{storage.FieldString, "equals", "Open,Closed", list, "nyyynnn"},
		{storage.FieldString, "equals", "Open , Closed", list, "nyyynnn"},
		{storage.FieldString, "equals", "Open,,Closed", list, "yyyynnn"},
		{storage.FieldString, "equals", `"Open,Closed"`, list, "nnnnnyn"},
		{storage.FieldString, "equals", `"Closed"`, list, "nyynnnn"},
		{storage.FieldString, "notEqual", "Open,Closed", list, "ynnnyyy"},
		{storage.FieldString, "contains", "pen,lose", list, "nyyyyyn"},
		{storage.FieldString, "notContain", "pen,lose", list, "ynnnnny"},
		{storage.FieldString, "startsWith", "Ope,Clo", list, "nyyynyn"},
		{storage.FieldString, "equals", "", words, "ynnnnnn"},
		{storage.FieldString, "notEqual", "", words, "nyyyyyy"},
		{storage.FieldString, "contains", "", words, "yyyyyyy"},
		{storage.FieldString, "startsWith", "", words, "yyyyyyy"},
		{storage.FieldString, "notContain", "", words, "nnnnnnn"},
		{storage.FieldPicklist, "equals", "VA", picks, "nynnn"},
		{storage.FieldPicklist, "equals", "label a", picks, "nynnn"},
		{storage.FieldPicklist, "equals", "Label Old", picks, "nnnyn"},
		{storage.FieldPicklist, "equals", "Label A,Label B", picks, "nyynn"},
		{storage.FieldPicklist, "equals", "", picks, "ynnnn"},
		{storage.FieldPicklist, "notEqual", "", picks, "nyyyy"},
		{storage.FieldPicklist, "notEqual", "Label A", picks, "ynyyy"},
		{storage.FieldPicklist, "startsWith", "va", picks, "nynnn"},
		{storage.FieldPicklist, "startsWith", "Label", picks, "nnnnn"},
		{storage.FieldPicklist, "contains", "OL", picks, "nnnyn"},
		{storage.FieldPicklist, "notContain", "abel", picks, "yyyyy"},
		{storage.FieldMultiPicklist, "equals", "a", choices, "nynnnn"},
		{storage.FieldMultiPicklist, "equals", "a;b", choices, "nyynnn"},
		{storage.FieldMultiPicklist, "equals", "a,b", choices, "nyynnn"},
		{storage.FieldMultiPicklist, "notEqual", "a,b", choices, "ynnyyy"},
		{storage.FieldMultiPicklist, "includes", "A", choices, "nynyny"},
		{storage.FieldMultiPicklist, "includes", "a,b", choices, "nyyyny"},
		{storage.FieldMultiPicklist, "excludes", "A", choices, "ynynyn"},
		{storage.FieldMultiPicklist, "excludes", "a,b", choices, "yyynyn"},
		{storage.FieldDecimal, "equals", "5,6", numbers, "nnyyn"},
		{storage.FieldDecimal, "notEqual", "5,6", numbers, "yynny"},
		{storage.FieldDecimal, "equals", "", numbers, "ynnnn"},
		{storage.FieldDecimal, "notEqual", "", numbers, "nyyyy"},
		{storage.FieldDecimal, "equals", "0", numbers, "nnnny"},
		{storage.FieldDecimal, "greaterThan", "5", numbers, "nnnyn"},
		{storage.FieldDecimal, "greaterOrEqual", "5", numbers, "nnyyn"},
		{storage.FieldDecimal, "greaterOrEqual", "0", numbers, "nyyyy"},
		{storage.FieldDecimal, "lessThan", "5", numbers, "yynny"},
		{storage.FieldDecimal, "lessOrEqual", "0", numbers, "ynnny"},
		{storage.FieldDate, "equals", "1/1/2026", dates, "nnyn"},
		{storage.FieldDate, "notEqual", "1/1/2026", dates, "yyny"},
		{storage.FieldDate, "greaterThan", "1/1/2026", dates, "nnny"},
		{storage.FieldDate, "greaterOrEqual", "1/1/2026", dates, "nnyy"},
		{storage.FieldDate, "lessThan", "1/1/2026", dates, "yynn"},
		{storage.FieldDate, "lessOrEqual", "1/1/2026", dates, "yyyn"},
		{storage.FieldDateTime, "equals", `"1/15/2026, 10:00 AM"`, times, "nnyn"},
		{storage.FieldDateTime, "greaterThan", "1/15/2026 10:00 AM", times, "nnny"},
		{storage.FieldDateTime, "lessOrEqual", "1/15/2026 10:00 AM", times, "yyyn"},
		{storage.FieldDateTime, "equals", "1/15/2026", times, "nynn"},
		{storage.FieldBoolean, "equals", "True", boxes, "nny"},
		{storage.FieldBoolean, "equals", "1", boxes, "nny"},
		{storage.FieldBoolean, "equals", "False", boxes, "yyn"},
		{storage.FieldBoolean, "notEqual", "True", boxes, "yyn"},
	}
	org := testOrg()
	delete(org.Objects, "User") // The zone is then UTC.
	engine := NewEngine(&org)
	for _, kind := range []ruleKind{workflowRule, assignmentRule, autoResponseRule, duplicateRule} {
		for _, tc := range cases {
			if kind == duplicateRule && tc.kind != storage.FieldString {
				continue
			}
			field.Type = tc.kind
			definition := storage.ObjectDefinition{APIName: "Rule__c", Fields: map[string]storage.Field{"F__c": field}}
			got := ""
			for _, value := range tc.records {
				record := storage.Record{Object: "Rule__c", Fields: map[string]storage.Value{}}
				if value.Kind != storage.ValueNull {
					record.Fields["F__c"] = value
				}
				matched, supported := ruleRoutes[kind](&engine, storage.WorkflowCriteriaItem{Field: "F__c", Operation: tc.operation, Value: tc.value}, record, definition)
				switch {
				case !supported:
					got += "?"
				case matched:
					got += "y"
				default:
					got += "n"
				}
			}
			if got != tc.want {
				t.Errorf("%s rule, %s %s %q: %s, want %s", kind, tc.kind, tc.operation, tc.value, got, tc.want)
			}
		}
	}
}

// A criterion on a field of the parent compares the parent's field. A record
// without the parent matches no operator.
//
// NATIVE save-ends rules/org.tsv istest 62.0 assign.acc_eq, acc_ne, acc_sw, acc_empty
func TestRuleCriteriaOnAParent(t *testing.T) {
	org := testOrg()
	const parent = storage.ID("001000000000001")
	accounts := org.Objects["Account"]
	accounts.Records = map[storage.ID]storage.Record{parent: {ID: parent, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Acme")}}}
	org.Objects["Account"] = accounts
	definition := storage.ObjectDefinition{APIName: "Case", Fields: map[string]storage.Field{
		"AccountId": {APIName: "AccountId", Type: storage.FieldReference, ReferenceTo: []string{"Account"}},
		"Name":      {APIName: "Name", Type: storage.FieldString},
	}}
	engine := NewEngine(&org)
	with := storage.Record{Object: "Case", Fields: map[string]storage.Value{"AccountId": storage.IDValue(parent), "Name": storage.StringValue("own")}}
	without := storage.Record{Object: "Case", Fields: map[string]storage.Value{"Name": storage.StringValue("own")}}
	for _, kind := range []ruleKind{workflowRule, assignmentRule} {
		for _, tc := range []struct {
			operation, value string
			want             bool
		}{{"equals", "acme", true}, {"notEqual", "acme", false}, {"notEqual", "other", true}, {"startsWith", "Ac", true}, {"equals", "", false}, {"equals", "own", false}} {
			item := storage.WorkflowCriteriaItem{Field: "Account.Name", Operation: tc.operation, Value: tc.value}
			if matched, supported := ruleRoutes[kind](&engine, item, with, definition); matched != tc.want || !supported {
				t.Errorf("%s rule, %s %q = %v, %v, want %v", kind, tc.operation, tc.value, matched, supported, tc.want)
			}
			if matched, supported := ruleRoutes[kind](&engine, item, without, definition); matched || !supported {
				t.Errorf("%s rule without a parent, %s %q = %v, %v, want no match", kind, tc.operation, tc.value, matched, supported)
			}
		}
	}
}

// A sharing rule on the Subject of a Case respects letter case.
//
// NATIVE rule_criteria/rules.tsv rest 62.0 share.*
func TestSharingRuleCriteriaRespectLetterCase(t *testing.T) {
	texts := []string{"closed", "Closed", "CLOSED", "Is closed", "open", "Open,Closed", "other", ""}
	definition := storage.ObjectDefinition{APIName: "Case", Fields: map[string]storage.Field{"Subject": {APIName: "Subject", Type: storage.FieldString}}}
	org := testOrg()
	for _, tc := range []struct{ operation, value, want string }{
		{"equals", "closed", "ynnnnnnn"},
		{"notEqual", "closed", "nyyyyyyy"},
		{"startsWith", "clo", "ynnnnnnn"},
		{"contains", "lose", "yynynynn"},
		{"notContain", "lose", "nnynynyy"},
		{"equals", "open,closed", "ynnnynnn"},
		{"notEqual", "open,closed", "nyyynyyy"},
		{"contains", "pen,lose", "yynyyynn"},
		{"equals", "", "nnnnnnny"},
		{"notEqual", "", "yyyyyyyn"},
	} {
		got := ""
		for _, text := range texts {
			record := storage.Record{Object: "Case", Fields: map[string]storage.Value{}}
			if text != "" {
				record.Fields["Subject"] = storage.StringValue(text)
			}
			rule := storage.CriteriaSharingRule{Criteria: []storage.CriteriaSharingCondition{{Field: "Subject", Operation: tc.operation, Value: tc.value}}}
			if criteriaRuleMatches(&org, rule, record, definition) {
				got += "y"
			} else {
				got += "n"
			}
		}
		if got != tc.want {
			t.Errorf("%s %q: %s, want %s", tc.operation, tc.value, got, tc.want)
		}
	}
}

// Two kinds of criteria have no captured row and answer as before: the rules of
// Case that answer by mail, and duplicate rules on a field that is no text.
func TestRuleCriteriaWithoutARowAnswerAsBefore(t *testing.T) {
	org := testOrg()
	engine := NewEngine(&org)
	record := storage.Record{Object: "Case", Fields: map[string]storage.Value{"Subject": storage.StringValue("closed"), "Size__c": storage.DecimalValue("5")}}
	definition := storage.ObjectDefinition{APIName: "Case", Fields: map[string]storage.Field{"Subject": {APIName: "Subject", Type: storage.FieldString}, "Size__c": {APIName: "Size__c", Type: storage.FieldDecimal}}}
	for value, want := range map[string]bool{"closed": true, "Closed": false} {
		item := storage.WorkflowCriteriaItem{Field: "Subject", Operation: "equals", Value: value}
		if matched, supported := engine.assignmentEntryMatches(autoResponseRule, storage.AssignmentRuleEntry{Criteria: []storage.WorkflowCriteriaItem{item}}, record, definition); matched != want || !supported {
			t.Errorf("auto-response rule of Case, equals %q = %v, %v, want %v", value, matched, supported, want)
		}
	}
	if _, supported := ruleRoutes[duplicateRule](&engine, storage.WorkflowCriteriaItem{Field: "Size__c", Operation: "greaterOrEqual", Value: "5"}, record, definition); supported {
		t.Error("a duplicate rule compares a number without a captured row")
	}
}
