package dml

import (
	"html"
	"maps"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// unfilledBy is the element that Glade passes over and that would have filled what a
// reference names.
func (frame *flowFrame) unfilledBy(reference string) string {
	if frame == nil {
		return ""
	}
	return storage.FlowUnfilledBy(frame.unfilled, reference, func(name string) bool {
		_, declared := frame.variables[flowFrameKey(name)]
		return declared
	})
}

func (read flowRead) empty() bool {
	return read.state == flowNull || read.state == flowKnown && (read.value.Kind == storage.ValueList && len(read.value.List) == 0 || read.value.Kind != storage.ValueList && flowEmptyValue(read.value))
}

// flowUnfilled is the element that Glade passes over and that would have filled the value
// of a filter, where the filter would find every record, or every filled one, by the empty
// value: Not In, and each comparison but Equal To. It is empty for every other filter.
// read is what the reference or the formula of the filter stands for. Every filter of Get,
// Update and Delete Records and each condition on $Record asks here (flowFilterPrepare).
func flowUnfilled(item storage.WorkflowCriteriaItem, read flowRead, frame *flowFrame) string {
	element := read.unfilled
	if element == "" {
		element = frame.unfilledBy(item.UnreadReference + item.SourceField)
	}
	if element == "" {
		return ""
	}
	switch {
	case read.state == flowUnread:
		if read.note != "" || read.fails {
			return "" // It has a reason of its own.
		}
		return element
	case read.state == flowKnown && !read.empty():
		return read.unfilled // Made with an empty value, so another one than in Salesforce.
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

// flowTemplateUnfilled is the element that would have filled an empty merge field of the
// text template that a reference names.
func (e *Engine) flowTemplateUnfilled(reference string, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame) string {
	if frame == nil || len(frame.unfilled) == 0 {
		return ""
	}
	for name, text := range frame.textTemplates {
		if !strings.EqualFold(strings.TrimSpace(name), reference) {
			continue
		}
		for _, field := range storage.FlowMergeNames(text) {
			if element := frame.unfilledBy(field); element != "" && e.flowReadReference("", field, record, definition, frame, false).empty() {
				return element
			}
		}
	}
	return ""
}

// flowPassUnfilled marks what a subflow lacks because its caller gives it a value that
// lacks one.
func flowPassUnfilled(rule storage.FlowRule, subflow storage.FlowSubflow, caller, called *flowFrame) {
	called.unfilled = rule.Unfilled
	if len(caller.unfilled) == 0 {
		return
	}
	calling := storage.FlowRule{}
	for _, variable := range caller.variables {
		calling.Variables = append(calling.Variables, variable)
	}
	by, passed := make(map[string]string), false
	maps.Copy(by, rule.Unfilled)
	for _, input := range subflow.InputAssignments {
		field := strings.TrimSpace(input.Field)
		if field == "" {
			field = strings.TrimSpace(input.Name)
		}
		passed = calling.CopyUnfilled(caller.unfilled, input.UnreadReference+input.SourceField, by, field) || passed
		if input.Formula == "" || field == "" {
			continue
		}
		for _, token := range tokenizeFormula(html.UnescapeString(input.Formula)) {
			if token.typ == formulaTokenIdent {
				passed = calling.CopyUnfilled(caller.unfilled, token.text, by, field) || passed
			}
		}
	}
	if passed {
		rule.SpreadUnfilled(by)
		called.unfilled = by
	}
}
