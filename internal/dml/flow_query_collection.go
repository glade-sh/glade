package dml

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

func flowMembership(operation string) bool {
	switch strings.ToLower(strings.TrimSpace(operation)) {
	case "in", "notin", "not in":
		return true
	}
	return false
}

// flowNullEntry reports an entry of a collection that stands for an empty value.
func flowNullEntry(value storage.Value) bool {
	return value.Kind == "" || value.Kind == storage.ValueNull || value.Kind == storage.ValueString && value.String == ""
}

// flowFilterMembership answers In and Not In. In never finds an empty field in a query, and
// Not In passes over one only when the collection itself holds an empty entry. A collection
// that was never filled holds nothing: Not In then finds every record. A checkbox is never
// empty.
//
// The condition of an update of $Record looks for the value itself in the collection: an
// empty entry finds the empty field, and a picklist, a number and a multi-select value are
// never found.
//
// NATIVE flow-filter-operators/letters-ijk J and flow_in_not_in/org.tsv, istest 62.0.
func (e *Engine) flowFilterMembership(item *storage.WorkflowCriteriaItem, query bool, name string, field storage.Field, stored storage.Value, frame *flowFrame) flowAnswer {
	list := item.Bound()
	if list == nil || list.Kind != storage.ValueList && list.Kind != storage.ValueNull || !flowCapturedVariable(frame, item.SourceField, true) {
		return flowFails
	}
	class := flowFilterClassOf(name, field, stored)
	if amount := strings.EqualFold(strings.TrimSpace(frame.variables[flowFrameKey(item.SourceField)].DataType), "Currency"); amount && class != flowClassNumber {
		return flowFails // No row.
	}
	switch class {
	case flowClassNone, flowClassTime:
		return flowFails
	case flowClassText:
		if field.Filterable != nil && !*field.Filterable {
			return flowFails
		}
	case flowClassID:
		if !query {
			return flowFails // No row.
		}
	}
	outside := !strings.EqualFold(strings.TrimSpace(item.Operation), "in")
	blank := class != flowClassCheckbox && flowNullEntry(stored)
	found := false
	var settled storage.ValueKind // The kind of the entry that is the value: the others of that kind are not compared.
	for _, entry := range list.List {
		if settled != "" && entry.Kind == settled && class != flowClassID && entry.Kind != storage.ValueString {
			continue
		}
		if flowNullEntry(entry) {
			found = found || blank && (outside || !query)
			continue
		}
		if entry.Kind == storage.ValueString && strings.TrimSpace(entry.String) == "" {
			return flowFails
		}
		if blank {
			if query && class == flowClassID && storage.ValidateID(idFromStorageValue(entry)) != nil {
				return flowFails
			}
			continue
		}
		answer := flowNo
		if query {
			answer = flowEntryQueried(class, field, stored, entry)
		} else {
			answer = flowEntryHeld(class, stored, entry)
		}
		if answer >= flowOpen {
			return answer
		}
		if answer == flowYes {
			found, settled = true, entry.Kind
		}
	}
	return flowAnswerOf(found != outside)
}

// flowEntryQueried compares a filled field with an entry as a query does.
func flowEntryQueried(class flowFilterClass, field storage.Field, stored, entry storage.Value) flowAnswer {
	switch class {
	case flowClassNumber:
		if entry.Kind != storage.ValueInteger && entry.Kind != storage.ValueDecimal {
			return flowFails
		}
		equal, known, exact := flowFilterNumber("=", field, stored, entry, false, false)
		switch {
		case !known:
			return flowFails
		case !exact:
			return flowOpen
		}
		return flowAnswerOf(equal)
	case flowClassDay, flowClassMoment:
		if (entry.Kind != storage.ValueDate || class != flowClassDay) && (entry.Kind != storage.ValueDateTime || class != flowClassMoment) {
			return flowFails
		}
		equal, known := flowFilterMoment("=", class, true, stored, entry, false)
		if !known {
			return flowFails
		}
		return flowAnswerOf(equal)
	case flowClassMulti:
		return flowFilterSet("=", field, stored, entry, false)
	case flowClassCheckbox:
		if entry.Kind != storage.ValueBoolean {
			return flowFails
		}
		return flowAnswerOf((stored.Kind == storage.ValueBoolean && stored.Boolean) == entry.Boolean)
	case flowClassText:
		field.Type = storage.FieldString
	}
	equal, known := flowLookupCollectionValuesEqual(field, stored, entry)
	if !known {
		return flowFails
	}
	return flowAnswerOf(equal)
}

// flowEntryHeld compares a filled field with an entry in memory.
func flowEntryHeld(class flowFilterClass, stored, entry storage.Value) flowAnswer {
	switch class {
	case flowClassText:
		if entry.Kind != storage.ValueString {
			return flowFails
		}
		text := flowFilterText(stored)
		if text != entry.String && strings.EqualFold(text, entry.String) {
			return flowOpen // No row says whether the case of a letter counts here.
		}
		return flowAnswerOf(text == entry.String)
	case flowClassCheckbox, flowClassDay, flowClassMoment:
		return flowEntryQueried(class, storage.Field{}, stored, entry)
	}
	return flowNo
}

// flowCollectionFault is the internal error of a query with a collection that Salesforce
// does not take: one with an empty entry for a number, a date, a time or a checkbox, a
// collection of dates or times that Apex passed in, and for a multi-select picklist an empty
// entry with In and a filled collection without one with Not In. No fault path and no catch
// gets it. NATIVE flow_in_not_in/org.tsv, istest 50.0 62.0 68.0.
func (e *Engine) flowCollectionFault(item *storage.WorkflowCriteriaItem, definition storage.ObjectDefinition, frame *flowFrame) error {
	list := item.Bound()
	if frame == nil || item.Related || !flowMembership(item.Operation) || list == nil || list.Kind != storage.ValueList || len(list.List) == 0 {
		return nil
	}
	name, ok := storage.ResolveFieldName(definition, e.Org.Namespace, strings.TrimSpace(item.Field))
	if !ok {
		return nil
	}
	empty := false
	for _, entry := range list.List {
		empty = empty || flowNullEntry(entry)
	}
	fails := false
	switch flowFilterClassOf(name, definition.Fields[name], storage.NullValue()) {
	case flowClassDay, flowClassMoment:
		fails = empty || frame.apexDates[flowFrameKey(item.SourceField)]
	case flowClassNumber, flowClassCheckbox:
		fails = empty
	case flowClassMulti:
		fails = empty == strings.EqualFold(strings.TrimSpace(item.Operation), "in")
	}
	if !fails {
		return nil
	}
	const code = -690955705
	return &flowSystemError{dmlError{code: "UNKNOWN_EXCEPTION", platformFault: true, platformFaultType: "System.UnexpectedException",
		message: fmt.Sprintf("Salesforce System Error: %d-%d (%d) (%d)", rand.Int32(), 1+rand.Int32N(9_999_999), code, code)}}
}

// flowSystemError ends a flow without a fault path, and the Apex that started it.
type flowSystemError struct{ cause dmlError }

func (e *flowSystemError) Error() string { return e.cause.message }
func (e *flowSystemError) Unwrap() error { return e.cause }

// FlowSystemError gives the message of an internal error that ended a flow.
func FlowSystemError(err error) (string, bool) {
	fault, ok := errors.AsType[*flowSystemError](err)
	if !ok {
		return "", false
	}
	return fault.Error(), true
}
