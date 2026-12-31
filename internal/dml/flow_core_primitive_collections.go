package dml

import (
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

// flowCorePrimitiveCollection reports a collection of simple values: texts, numbers,
// amounts, dates, times and checkboxes.
func flowCorePrimitiveCollection(variable storage.FlowVariable) bool {
	if !variable.IsCollection {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(variable.DataType)) {
	case "string", "picklist", "number", "currency", "date", "datetime", "boolean":
		return true
	}
	return false
}

// flowCorePrimitiveItem reports a value that fits a collection of the type.
func flowCorePrimitiveItem(dataType string, item storage.Value) bool {
	if item.Kind == storage.ValueNull {
		return true // NATIVE flow_variable_values/org.tsv count rows v5, 62.0.
	}
	switch strings.ToLower(strings.TrimSpace(dataType)) {
	case "string", "picklist":
		return item.Kind == storage.ValueString
	case "number", "currency":
		return item.Kind == storage.ValueInteger || item.Kind == storage.ValueDecimal
	case "date":
		return item.Kind == storage.ValueDate
	case "datetime":
		return item.Kind == storage.ValueDateTime
	case "boolean":
		return item.Kind == storage.ValueBoolean
	}
	return false
}

// flowLiteralItem gives a fixed value of an assignment the type of the collection that takes
// it. NATIVE flow_in_not_in/org.tsv NiTindelinside and NiTinupdinside2.
func flowLiteralItem(dataType string, item storage.Value) storage.Value {
	switch text := strings.TrimSpace(item.String); strings.ToLower(strings.TrimSpace(dataType)) {
	case "number", "currency":
		if _, ok := new(big.Rat).SetString(text); ok {
			return storage.DecimalValue(text)
		}
		return item
	case "boolean":
		if strings.EqualFold(text, "true") || strings.EqualFold(text, "false") {
			return storage.BooleanValue(strings.EqualFold(text, "true"))
		}
		return item
	}
	at, ok := flowFilterTime(item)
	if !ok {
		return item
	}
	switch strings.ToLower(strings.TrimSpace(dataType)) {
	case "date":
		return storage.DateValue(at.Format("2006-01-02"))
	case "datetime":
		return storage.DateTimeValue(at.Format(time.RFC3339Nano))
	}
	return item
}

func (e *Engine) flowCoreApplyPrimitiveAssignment(assignment storage.FlowAssignment, operator string, frame *flowFrame) (bool, error) {
	key := flowFrameKey(assignment.Target)
	variable, declared := frame.variables[key]
	if !declared {
		return false, nil
	}
	if e.InvocableFlow && !variable.IsCollection && strings.EqualFold(variable.DataType, "Number") && operator == "add" {
		left := frame.scalars[key]
		right, ok := e.flowFrameValue(assignment, frame)
		if !ok {
			return false, nil
		}
		value, _, ok := evaluateFlowFormulaValue("leftOperand + rightOperand", storage.Record{Fields: map[string]storage.Value{"leftOperand": left, "rightOperand": right}})
		if !ok {
			return false, nil
		}
		frame.scalars[key] = value
		frame.assigned[key] = true
		return true, nil
	}
	if variable.IsCollection {
		// Invocable Flow text collections are seeded as empty for execution,
		// but an unassigned source represents null when copied to an output.
		if e.InvocableFlow && (operator == "assign" || operator == "equalto") &&
			strings.EqualFold(variable.DataType, "String") && variable.IsOutput && !variable.IsInput {
			sourceKey := flowFrameKey(assignment.SourceField)
			source, found := frame.variables[sourceKey]
			if found && source.IsCollection && strings.EqualFold(source.DataType, "String") &&
				source.IsOutput && !source.IsInput && source.DefaultValue == nil && !frame.assigned[sourceKey] {
				frame.scalars[key] = storage.NullValue()
				frame.assigned[key] = true
				return true, nil
			}
		}
		if operator != "add" || !flowCorePrimitiveCollection(variable) {
			return false, nil
		}
		item, ok := e.flowStringAssignmentValue(assignment, frame)
		if ok && strings.EqualFold(variable.DataType, "String") && item.Kind == storage.ValueID {
			item = storage.StringValue(string(item.ID))
		}
		if ok && item.Kind == storage.ValueString && assignment.LiteralValue != "" {
			item = flowLiteralItem(variable.DataType, item)
		}
		if !ok || !flowCorePrimitiveItem(variable.DataType, item) {
			return false, nil
		}
		collection := frame.scalars[key]
		if collection.Kind != storage.ValueList {
			collection = storage.ListValue()
		}
		collection.List = append(collection.List, item.Clone())
		frame.scalars[key] = collection
		frame.assigned[key] = true
		return true, nil
	}
	return false, nil
}

func (e *Engine) flowCorePrimitiveLoop(flowName, objectName string, record *storage.Record, definition storage.ObjectDefinition, loop storage.FlowLoop, frame *flowFrame) (bool, bool, error) {
	variable, declared := frame.variables[flowFrameKey(loop.CollectionReference)]
	if !declared || !flowCorePrimitiveCollection(variable) || !strings.EqualFold(loop.IterationOrder, "Asc") {
		return false, false, nil
	}
	collection := frame.scalars[flowFrameKey(loop.CollectionReference)]
	if frame.apexInterview && frame.interviewStart && !e.InvocableFlow && variable.IsInput && collection.Kind == storage.ValueNull {
		return true, false, nil
	}
	if collection.Kind != storage.ValueList {
		return false, false, nil
	}
	currentItem := strings.TrimSpace(loop.CurrentItemReference)
	if currentItem == "" {
		currentItem = loop.Name
	}
	key := flowFrameKey(currentItem)
	previous, existed := frame.scalars[key]
	defer func() {
		if existed {
			frame.scalars[key] = previous
		} else {
			delete(frame.scalars, key)
		}
	}()
	changed := false
	for i, item := range collection.List {
		path := frame.savePath
		frame.savePath = path + loop.Name + "[" + strconv.Itoa(i) + "]."
		frame.scalars[key] = item.Clone()
		stepChanged, err := e.applyFlowLoopBody(flowName, objectName, record, definition, loop.Steps, frame)
		frame.savePath = path
		if err != nil {
			return true, changed, err
		}
		changed = changed || stepChanged
	}
	return true, changed, nil
}
