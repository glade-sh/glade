package dml

import (
	"errors"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

const flowEmptyCheckboxCode = "INVALID_TYPE_ON_FIELD_IN_RECORD"

// A checkbox cannot store a value that is empty: a Boolean variable that nothing has set,
// or a Boolean formula without a value. The save of the record is refused.
// NATIVE flow_action_answers/org.tsv 1.none_*, 1.v49_*, 1.v50_* (Apex 62.0).
// The Apex caller's earlier refusal policy is independent of the Flow version.
func (e *Engine) flowRefusesEmptyCheckbox(field storage.Field) bool {
	return field.Type == storage.FieldBoolean && !e.EarlierRefusalsOnly
}

// An uninitialized Boolean is different from a formula with no result
// (flow_percent/org.tsv a_equal) and from an explicit null.
func emptyFlowBoolean(update storage.WorkflowFieldUpdate, frame *flowFrame) bool {
	if frame == nil || frame.processInterview || update.Formula != "" {
		return false
	}
	source := strings.TrimPrefix(update.SourceField, "$read.")
	return strings.EqualFold(frame.variables[flowFrameKey(source)].DataType, "Boolean") && flowVariableEmpty(source, frame)
}

func flowEmptyCheckboxError(name string, field storage.Field) error {
	label := field.Label
	if label == "" {
		label = name
	}
	return dmlErrorf(flowEmptyCheckboxCode, []string{name}, "%s: value not of required type: ", label)
}

// flowReadsCheckbox reports a checkbox of the record that started the flow. A record that
// does not hold its value has false.
func flowReadsCheckbox(reference string, definition storage.ObjectDefinition, namespace string) bool {
	reference = strings.TrimSpace(reference)
	if len(reference) > len("$Record.") && strings.EqualFold(reference[:len("$Record.")], "$Record.") {
		reference = reference[len("$Record."):]
	}
	if reference == "" || strings.ContainsAny(reference, ".$") {
		return false
	}
	name, ok := storage.ResolveFieldName(definition, namespace, reference)
	return ok && definition.Fields[name].Type == storage.FieldBoolean
}

// flowOwnEmptyCheckboxError is the refusal of an empty checkbox in $Record. After the save
// it is the fault of the Update Records element (NATIVE flow_percent/org.tsv a_equal, 62.0);
// before the save the record itself is refused.
func (e *Engine) flowOwnEmptyCheckboxError(name string, field storage.Field, frame *flowFrame) error {
	err := flowEmptyCheckboxError(name, field)
	// Database.insert(record, false) returns the refusal on that record.
	if frame != nil && frame.beforeSave {
		return &flowCustomErrorFailure{cause: err}
	}
	var refused dmlError
	if e.recordTriggeredFlow == 0 || frame == nil || frame.beforeSaveDecisions || frame.scalarBeforeSave || !errors.As(err, &refused) {
		return err
	}
	return &flowElementFault{err: err, message: flowElementFaultText("update", refused.code, refused.message), verb: "update", code: refused.code, text: refused.message, inTest: e.flowFaultInTest(), current: e.flowFaultCurrentAPI()}
}
