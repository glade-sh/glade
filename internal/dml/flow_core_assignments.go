package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

func (e *Engine) flowCoreApplyDeclaredAssignment(assignment storage.FlowAssignment, operator string, frame *flowFrame) (bool, error) {
	key := flowFrameKey(assignment.Target)
	variable, declared := frame.variables[key]
	if operator != "add" && operator != "subtract" {
		return false, nil
	}
	if !declared {
		field, ok := frame.apexField(assignment.Target)
		if !ok || field.Scalar.Kind == "" {
			return false, nil
		}
		switch field.Scalar.Kind {
		case storage.ValueInteger, storage.ValueDecimal:
			variable.DataType = "Number"
		case storage.ValueString:
			variable.DataType = "String"
		default:
			return false, nil
		}
	}
	if variable.IsCollection {
		return false, nil
	}
	if strings.EqualFold(variable.DataType, "String") && operator == "add" {
		left, exists := e.flowFrameReferenceValue(assignment.Target, frame)
		if !exists {
			left = storage.NullValue()
		}
		right, ok := e.flowStringAssignmentValue(assignment, frame)
		if !ok || right.Kind != storage.ValueString {
			right, ok = e.flowTextSource(assignment, right, ok, frame)
		}
		if !ok || (left.Kind != storage.ValueString && left.Kind != storage.ValueNull) ||
			(right.Kind != storage.ValueString && right.Kind != storage.ValueNull) {
			return false, nil
		}
		frame.setScalar(assignment.Target, storage.StringValue(workflowValueString(left)+workflowValueString(right)))
		frame.assigned[key] = true
		return true, nil
	}
	if strings.EqualFold(variable.DataType, "Date") {
		return e.flowDateAssignment(assignment, operator, frame)
	}
	if !strings.EqualFold(variable.DataType, "Number") && !strings.EqualFold(variable.DataType, "Currency") {
		return false, nil
	}
	left, _ := e.flowFrameReferenceValue(assignment.Target, frame)
	right, ok := e.flowFrameValue(assignment, frame)
	// A null operand contributes nothing: an unassigned Number or Currency
	// variable starts at null, and a loop item field may be null (API 62.0,
	// 67.0 record-triggered flows over a Get Records loop).
	if left.Kind == storage.ValueNull || left.Kind == "" {
		left = storage.IntegerValue(0)
	}
	if ok && right.Kind == storage.ValueNull {
		right = storage.IntegerValue(0)
	}
	if !ok || (left.Kind != storage.ValueInteger && left.Kind != storage.ValueDecimal) || (right.Kind != storage.ValueInteger && right.Kind != storage.ValueDecimal) {
		return false, nil
	}
	symbol := "+"
	if operator == "subtract" {
		symbol = "-"
	}
	sum, ok := preciseFormulaNumberBinary(symbol, formulaStorageValue(left), formulaStorageValue(right))
	if !ok {
		return true, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow assignment %s has unsupported numeric operands", assignment.Name)
	}
	value, ok := flowFrameFormulaValue(sum.asString(), frame)
	if !ok {
		return true, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow assignment %s has unsupported numeric result", assignment.Name)
	}
	frame.setScalar(assignment.Target, value)
	frame.assigned[key] = true
	return true, nil
}

// flowDateAssignment adds days to a Date variable, or takes them away. A Date without a
// value counts from today, the day of the user.
// NATIVE flow_variable_values/org.tsv date_add, field_addDays, field_subtractDays, 62.0.
func (e *Engine) flowDateAssignment(assignment storage.FlowAssignment, operator string, frame *flowFrame) (bool, error) {
	days, ok := e.flowFrameValue(assignment, frame)
	if ok && days.Kind == storage.ValueString && assignment.LiteralValue != "" {
		days = storage.DecimalValue(strings.TrimSpace(assignment.LiteralValue))
	}
	if !ok || days.Kind != storage.ValueInteger && days.Kind != storage.ValueDecimal {
		return false, nil
	}
	left, _ := e.flowFrameReferenceValue(assignment.Target, frame)
	start := left.String
	if left.Kind != storage.ValueDate {
		if left.Kind != storage.ValueNull && left.Kind != "" {
			return false, nil
		}
		start = formulaToday(e.Org)
	}
	number, _ := formulaStorageValue(days).asNumber()
	symbol := "+"
	if operator == "subtract" {
		symbol = "-"
	}
	day, ok := formulaDateAddDays(start, number, symbol)
	if !ok {
		return false, nil
	}
	frame.setScalar(assignment.Target, storage.DateValue(day.text))
	frame.assigned[flowFrameKey(assignment.Target)] = true
	return true, nil
}

// flowDeclaredCollectionSize counts a collection of values. One that nothing has filled is
// empty.
func flowDeclaredCollectionSize(reference string, frame *flowFrame) (int, bool) {
	key := flowFrameKey(reference)
	variable, declared := frame.variables[key]
	if !declared || !variable.IsCollection || variable.UnreadReference != "" {
		return 0, false
	}
	return len(frame.scalars[key].List), true
}
