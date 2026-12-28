package dml

import (
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

func flowCorePrimitiveCollection(variable storage.FlowVariable) bool {
	return variable.IsCollection && (strings.EqualFold(variable.DataType, "String") || strings.EqualFold(variable.DataType, "Number"))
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
		if !ok || strings.EqualFold(variable.DataType, "String") && item.Kind != storage.ValueString && item.Kind != storage.ValueNull || strings.EqualFold(variable.DataType, "Number") && item.Kind != storage.ValueInteger && item.Kind != storage.ValueDecimal {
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
