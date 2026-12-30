package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// flowUnfilled is the element that Glade passes over and that would have filled the value
// of a filter, where the filter would find every record, or every filled one, by the empty
// value: Not In, and each comparison but Equal To. It is empty for every other filter.
// read is what the reference of the filter stands for.
func flowUnfilled(item storage.WorkflowCriteriaItem, read flowRead, frame *flowFrame) string {
	if frame == nil {
		return ""
	}
	element := frame.variables[storage.FlowNameRoot(item.UnreadReference+item.SourceField)].Unfilled
	if element == "" {
		return ""
	}
	switch read.state {
	case flowUnread:
		return ""
	case flowKnown:
		if read.value.Kind == storage.ValueList && len(read.value.List) != 0 || read.value.Kind != storage.ValueList && !flowEmptyValue(read.value) {
			return ""
		}
	}
	switch flowFilterOperator(item.Operation) {
	case "", "=", "null":
		return ""
	case "in":
		if strings.EqualFold(strings.TrimSpace(item.Operation), "in") {
			return ""
		}
	}
	return element
}

// flowPassUnfilled marks the variables of a subflow that lack a value because its caller
// gives it a variable that lacks one.
func flowPassUnfilled(rule storage.FlowRule, subflow storage.FlowSubflow, caller, called *flowFrame) {
	var by map[string]string
	for _, input := range subflow.InputAssignments {
		field := strings.TrimSpace(input.Field)
		if field == "" {
			field = strings.TrimSpace(input.Name)
		}
		if element := caller.variables[storage.FlowNameRoot(input.SourceField)].Unfilled; element != "" && field != "" {
			if by == nil {
				by = make(map[string]string)
			}
			by[storage.FlowNameRoot(field)] = element
		}
	}
	if by == nil {
		return
	}
	rule.SpreadUnfilled(by)
	for key, element := range by {
		if variable, declared := called.variables[key]; declared && variable.Unfilled == "" {
			variable.Unfilled = element
			called.variables[key] = variable
		}
	}
}
