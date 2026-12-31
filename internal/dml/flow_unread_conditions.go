package dml

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// FlowConditionUnread is a condition of a flow that the engine cannot evaluate. The save
// takes it for one that does not fit, and says nothing.
type FlowConditionUnread struct {
	// Outcome is the outcome of a decision, or empty for the condition on which the flow
	// starts.
	Outcome string
	Reason  string
}

// FlowConditionsUnread lists the conditions of a flow of a save that the engine cannot
// evaluate for a record with a value in every field nor for one without values. It asks
// the functions that the save asks.
func FlowConditionsUnread(org *storage.OrgState, definition storage.ObjectDefinition, rule storage.FlowRule) []FlowConditionUnread {
	engine := &Engine{Org: org}
	full, empty := flowSampleRecord(definition), storage.Record{Object: definition.APIName, Fields: map[string]storage.Value{}}
	namespace := ""
	if org != nil {
		namespace = org.Namespace
	}
	readable := func(evaluate func(storage.Record) bool) bool { return evaluate(full) || evaluate(empty) }
	missing := func(item storage.WorkflowCriteriaItem) string {
		field := strings.TrimSpace(item.Field)
		if _, ok := storage.ResolveFieldName(definition, namespace, field); !ok && !strings.ContainsAny(field, ".$") {
			return fmt.Sprintf(" (the object has no field %q)", field)
		}
		return ""
	}
	formula := func(text string) bool {
		return readable(func(record storage.Record) bool {
			_, ok := evaluateRecordFormulaInOrgWithNamespace(text, "", org, definition, record, &record, false, engine.systemUserID())
			return ok
		})
	}
	var out []FlowConditionUnread
	if rule.DoesRequireRecordChangedToMeetCriteria && strings.EqualFold(rule.TriggerType, "RecordBeforeSave") && strings.EqualFold(rule.RecordTriggerType, "Update") && !flowCoreBeforeSaveChangedEntrySupported(rule) {
		out = append(out, FlowConditionUnread{Reason: "a flow that starts before an update only when the record is changed to meet a formula does not start"})
	}
	if text := strings.TrimSpace(rule.Formula); text != "" {
		if !formula(text) {
			out = append(out, FlowConditionUnread{Reason: "the entry formula cannot be evaluated; the flow does not start"})
		}
	} else {
		for _, item := range rule.Criteria {
			if !readable(func(record storage.Record) bool {
				_, ok := evaluateFlowCoreEntryCriteria(item, record, definition, namespace, &record, rule, false)
				return ok
			}) {
				out = append(out, FlowConditionUnread{Reason: fmt.Sprintf("the entry condition %s on %q cannot be evaluated; the flow does not start%s", item.Operation, item.Field, missing(item))})
			}
		}
	}
	// Ordered steps fail loudly for the same.
	for _, branch := range rule.Branches {
		if text := strings.TrimSpace(branch.Formula); text != "" && !formula(text) {
			out = append(out, FlowConditionUnread{Outcome: branch.Name, Reason: fmt.Sprintf("the formula of the outcome %q cannot be evaluated; the next outcome is taken", branch.Name)})
		}
		for _, item := range branch.Criteria {
			one := storage.FlowBranch{Name: branch.Name, Criteria: []storage.WorkflowCriteriaItem{item}}
			if flowGlobalDecisionReference(item.Field) || readable(func(record storage.Record) bool {
				_, ok := engine.evaluateFlowBranch(one, record, definition, flowRuleHasSaveDecisions(rule))
				return ok
			}) {
				continue
			}
			out = append(out, FlowConditionUnread{Outcome: branch.Name, Reason: fmt.Sprintf("the condition %s on %q of the outcome %q cannot be evaluated; the next outcome is taken%s", item.Operation, item.Field, branch.Name, missing(item))})
		}
	}
	return out
}

// flowSampleRecord has a value in every field that can hold one.
func flowSampleRecord(definition storage.ObjectDefinition) storage.Record {
	record := storage.Record{Object: definition.APIName, Fields: make(map[string]storage.Value, len(definition.Fields))}
	for name, field := range definition.Fields {
		switch field.Type {
		case storage.FieldBoolean:
			record.Fields[name] = storage.BooleanValue(true)
		case storage.FieldInteger:
			record.Fields[name] = storage.IntegerValue(1)
		case storage.FieldDecimal, storage.FieldSummary:
			record.Fields[name] = storage.DecimalValue("1")
		case storage.FieldDate:
			record.Fields[name] = storage.DateValue("2026-01-05")
		case storage.FieldDateTime:
			record.Fields[name] = storage.DateTimeValue("2026-01-05T02:30:00Z")
		case storage.FieldString, storage.FieldPicklist, storage.FieldMultiPicklist:
			record.Fields[name] = storage.StringValue("a")
		}
	}
	return record
}
