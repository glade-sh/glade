package vm

import (
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// This file is the one place that turns what a flow passes to an Apex action into
// what its @InvocableMethod receives. NATIVE flow_action_inputs/org.tsv.

// flowActionItems builds the list of the method's parameter: one element for each
// interview, in their order. A refusal names the records whose input Salesforce
// refuses before the method runs.
func (vm *VM) flowActionItems(action storage.FlowAction, requests []dml.FlowActionRequest, elementType, parameterName string, result *Result) ([]Value, *dml.FlowActionRefusal, error) {
	items := make([]Value, 0, len(requests))
	var refused *dml.FlowActionRefusal
	for _, request := range requests {
		item, err := vm.flowActionInputObject(action, request.Record, request.Context, elementType, parameterName, result)
		var refusal *dml.FlowActionRefusal
		if errors.As(err, &refusal) {
			if refused == nil {
				refused = refusal
				refused.InterviewStart = request.Context.InterviewStartAPI != ""
				refused.Records = make(map[storage.ID]string)
			}
			refused.Records[request.Record.ID] = refusal.Detail
			continue
		}
		if err != nil {
			return nil, nil, err
		}
		items = append(items, item)
	}
	return items, refused, nil
}

// invokeRemainingFlowActions calls the action for the interviews whose input is
// right and then reports the refusal of the others.
func (vm *VM) invokeRemainingFlowActions(action storage.FlowAction, requests []dml.FlowActionRequest, refusal *dml.FlowActionRefusal, result *Result) error {
	var remaining []dml.FlowActionRequest
	for _, request := range requests {
		if _, refused := refusal.Records[request.Record.ID]; !refused {
			remaining = append(remaining, request)
		}
	}
	if err := vm.invokeFlowActionBatch(action, remaining, result); err != nil {
		return err
	}
	return refusal
}

func (vm *VM) flowActionInputObject(action storage.FlowAction, record storage.Record, context dml.FlowActionContext, elementType, parameterName string, result *Result) (Value, error) {
	if vm.flowActionPlainType(elementType) {
		item := Null
		item.Type = elementType
		for _, input := range action.Inputs {
			name := strings.TrimSpace(input.Name)
			if name == "" {
				continue
			}
			if parameterName != "" && !strings.EqualFold(name, parameterName) && vm.newRefusals() {
				return Null, unknownActionParameter(flowActionTargetName(action), name)
			}
			value, err := vm.flowActionInputValue(action.Name, input, record, context)
			if err != nil {
				return Null, err
			}
			if item, err = vm.flowActionInput(elementType, value, actionInput{name: name, flow: context.FlowVersion()}); err != nil {
				return Null, err
			}
			// A whole number of the saved record had one decimal place at first.
			// NATIVE flow_action_inputs/versions.tsv and early-versions.tsv
			// rt.Decimal_whole: 1.0 below 52.0, 1 from there. No row has a request
			// field, a variable or Double.
			if apexversion.Before(context.FlowVersion(), 52) && canonicalApexScalarType(elementType) == "Decimal" && flowActionReadsRecordField(input, record) &&
				item.Kind == ValueDecimal && decimalScale(item) == 0 {
				if scaled, err := decimalFromText(decimalPlainText(item) + ".0"); err == nil {
					item = scaled
				}
			}
		}
		return item, nil
	}
	item := Object(elementType)
	class, known := vm.lookupClass(elementType)
	if known {
		var err error
		if item, err = vm.constructValueWithLiteral(elementType, nil, nil, result, false); err != nil {
			return Null, err
		}
	}
	for _, input := range action.Inputs {
		name := strings.TrimSpace(input.Name)
		if name == "" {
			continue
		}
		value, err := vm.flowActionInputValue(action.Name, input, record, context)
		if err != nil {
			return Null, err
		}
		field, owner, declared := vm.lookupField(elementType, name)
		if declared {
			// The letter case of an input's name does not count.
			name = vm.instanceFieldStorageName(elementType, owner, field)
			if value, err = vm.flowActionInput(field.Type, value, actionInput{name: name, inRequest: true, flow: context.FlowVersion()}); err != nil {
				return Null, err
			}
		} else if flowActionDeclaresInputs(class) && vm.newRefusals() {
			return Null, unknownActionVariable(flowActionTargetName(action), name)
		}
		item.Fields[name] = value
	}
	return item, nil
}

// flowActionReadsRecordField reports an input that is a field of the saved record.
func flowActionReadsRecordField(input storage.WorkflowFieldUpdate, record storage.Record) bool {
	name := strings.TrimSpace(input.SourceField)
	if len(name) > len("$Record.") && strings.EqualFold(name[:len("$Record.")], "$Record.") {
		name = name[len("$Record."):]
	}
	_, found := record.Fields[name]
	return found && strings.TrimSpace(input.Formula) == ""
}

// flowActionPlainType reports a parameter whose element is the value of the one
// input itself: a simple type, a record or a list. Every other element is a
// request class whose fields take the inputs by name.
func (vm *VM) flowActionPlainType(elementType string) bool {
	if class, found := vm.lookupClass(elementType); found && !class.PlatformType {
		return false
	}
	switch canonicalApexScalarType(elementType) {
	case "Id", "String", "Integer", "Long", "Decimal", "Double", "Boolean", "Date", "Datetime", "Time", "Object", "SObject":
		return true
	}
	if collectionBase(elementType) == "List" {
		return true
	}
	_, record := vm.invocableRecordInputType(elementType)
	return record
}

func flowActionDeclaresInputs(class Class) bool {
	for _, field := range class.Fields {
		if methodHasModifier(field.Modifiers, "InvocableVariable") {
			return true
		}
	}
	return false
}

// actionInput is the place of a value: a parameter of the method or a field of its
// request class, and the API version of the flow, which is empty for Apex.
type actionInput struct {
	name      string
	inRequest bool
	flow      string
}

// flowActionInput converts the value of one input to the declared type. The limits
// between the versions are those of the flow, not of the class
// (NATIVE flow_action_inputs/versions.tsv istest 50.0 to 68.0).
func (vm *VM) flowActionInput(typeName string, value Value, to actionInput) (Value, error) {
	kind := canonicalApexScalarType(typeName)
	if value.Kind == ValueNull {
		// An empty text and an empty Id were an empty text at first.
		if kind == "String" && apexversion.Before(to.flow, 61) {
			return String(""), nil
		}
		if kind != "Id" || !apexversion.Before(to.flow, 65) {
			return typedNull(typeName), nil
		}
	}
	if kind == "Id" {
		return vm.flowActionIDInput(value, to.inRequest)
	}
	if element, _ := collectionElementType(typeName); collectionBase(typeName) == "List" {
		if value.Kind != ValueList {
			return value, nil
		}
		return vm.flowActionListInput(typeName, element, value)
	}
	switch kind {
	case "String":
		if text, ok := vm.flowActionText(value); ok {
			return String(text), nil
		}
		return value, nil
	case "Integer", "Long":
		return vm.flowActionWholeInput(kind, value, to)
	case "Date":
		if value.Kind == ValueInt || value.Kind == ValueDecimal {
			// A formula that adds days to an empty date.
			return typedNull(typeName), nil
		}
		// A Datetime gives its date.
		if text, ok := platformScalarObjectText(value); ok && strings.EqualFold(value.Type, "Datetime") && len(text) >= len("2006-01-02") {
			return platformScalar("Date", text[:len("2006-01-02")]), nil
		}
	case "Datetime":
		// A Date is its midnight in GMT.
		if text, ok := platformScalarObjectText(value); ok && strings.EqualFold(value.Type, "Date") && len(text) >= len("2006-01-02") {
			return platformScalar("Datetime", text[:len("2006-01-02")]+"T00:00:00Z"), nil
		}
	case "Boolean":
		if value.Kind == ValueString {
			if parsed, err := strconv.ParseBool(strings.ToLower(value.Text)); err == nil {
				return Bool(parsed), nil
			}
		}
	case "Decimal", "Double":
		if value.Kind == ValueString {
			if parsed, err := decimalFromText(value.Text); err == nil {
				value = parsed
			}
		}
	default:
		if value.Kind == ValueObject && !value.classInstance {
			// A record keeps its marks of loaded fields.
			return value, nil
		}
	}
	converted, err := vm.coerceAssignable(typeName, value)
	if err != nil {
		if to.inRequest {
			return value, nil
		}
		return Null, fmt.Errorf("Flow input %s: %w", to.name, err)
	}
	return converted, nil
}

// flowActionIDInput gives an Id. Salesforce does not check the text for a
// List<Id> parameter, and the first typed read of a text that is no Id throws. For
// a request field it refuses the input. Until flow version 64.0 that includes the
// empty text of an empty variable.
func (vm *VM) flowActionIDInput(value Value, inRequest bool) (Value, error) {
	text, ok := vm.flowActionText(value)
	if !ok && value.Kind != ValueNull {
		return value, nil
	}
	if converted, err := vm.coerceAssignable("Id", String(text)); err == nil && text != "" {
		return converted, nil
	}
	if !inRequest {
		return String(text), nil
	}
	if !vm.newRefusals() {
		return value, nil
	}
	return Null, invalidActionInput("An Apex error occurred: System.StringException: Invalid id: " + text)
}

func invalidActionInput(detail string) *dml.FlowActionRefusal {
	return &dml.FlowActionRefusal{Code: "INVALID_INPUT", Detail: detail}
}

func unknownActionParameter(action, name string) *dml.FlowActionRefusal {
	return invalidActionInput("An invalid input parameter was specified for Apex action " + action + ": " + name)
}

func unknownActionVariable(action, name string) *dml.FlowActionRefusal {
	return invalidActionInput("An invocable variable wasn't found for Apex action " + action + ": " + name)
}

// invocableActionInput converts a value that Apex gives to Invocable.Action. It
// refuses some conversions that a flow makes, and null stays null for an Id.
// place names the parameter or the variable in the refusal.
// NATIVE flow_action_inputs invocable istest 62.0.
func (vm *VM) invocableActionInput(typeName string, value Value, action, place string, inRequest bool) (Value, error) {
	if value.Kind == ValueNull {
		return typedNull(typeName), nil
	}
	refused, reason := false, ""
	_, isID := typedIDValueText(value)
	switch kind := canonicalApexScalarType(typeName); kind {
	case "Id":
		refused = value.Kind != ValueString && !isID
	case "String":
		refused = value.Kind != ValueString || isID
	case "Integer", "Long":
		refused = value.Kind == ValueDecimal && isFloatBackedDecimal(value)
		// NATIVE flow_action_answers/org.tsv 4.number.long, text123456_0.
		// An integral Decimal fits, but text with a point is not Integer text.
		if kind == "Integer" && !inRequest {
			switch value.Kind {
			case ValueInt:
				refused = value.Int != int64(int32(value.Int))
			case ValueString:
				_, err := strconv.ParseFloat(value.Text, 64)
				refused = err == nil && strings.Contains(value.Text, ".")
			}
		}
		// NATIVE flow_action_answers/org.tsv 10.*.type1, 10.plain.boolean2. The rows
		// have Integer; Long follows it.
		if value.Kind == ValueString {
			if _, err := strconv.ParseFloat(value.Text, 64); err != nil {
				refused = true
			}
		}
		if value.Kind == ValueBool {
			refused = true
		} else if refused {
			reason = ": For input string: \"" + value.String() + "\""
		}
	case "Date":
		refused = strings.EqualFold(value.Type, "Datetime")
	default:
		if collectionBase(typeName) == "List" {
			refused = value.Kind != ValueList
			if !refused && strings.EqualFold(value.Type, typeName) {
				return value, nil
			}
		}
	}
	if !refused {
		return vm.flowActionInput(typeName, value, actionInput{name: place, inRequest: inRequest})
	}
	if !vm.newRefusals() {
		return value, nil
	}
	return Null, invalidActionInput(fmt.Sprintf("Unable to convert value '%s' to Apex type %s for Apex action %s %s%s", value.String(), typeName, action, place, reason))
}

func (vm *VM) flowActionListInput(typeName, element string, value Value) (Value, error) {
	source := value.Coll.GetList()
	items := make([]Value, len(source))
	for i, item := range source {
		items[i] = item
		if item.Kind == ValueNull {
			continue
		}
		var err error
		if items[i], err = vm.flowActionInput(element, item, actionInput{name: element}); err != nil {
			return Null, err
		}
	}
	list := typedList(typeName)
	list.SetList(items)
	return list, nil
}

func (vm *VM) flowActionWholeInput(kind string, value Value, to actionInput) (Value, error) {
	number := new(big.Rat)
	switch value.Kind {
	case ValueInt:
		number.SetInt64(value.Int)
	case ValueDecimal, ValueString:
		if _, ok := number.SetString(decimalPlainText(value)); !ok {
			return value, nil
		}
	default:
		return value, nil
	}
	whole := number.Num()
	if number.IsInt() && whole.IsInt64() && (kind == "Long" || whole.Int64() == int64(int32(whole.Int64()))) {
		return integerValueForType(Int(whole.Int64()), kind), nil
	}
	if (value.Kind == ValueInt || kind == "Long") && !vm.newRefusals() {
		return value, nil
	}
	failure := &dml.FlowActionInputError{Cause: fmt.Errorf("Flow input %s cannot convert Decimal to %s", to.name, kind)}
	if apexversion.Before(to.flow, 58) {
		if failure.Text = "Overflow"; !number.IsInt() {
			failure.Text = "Rounding necessary"
		}
	}
	return Null, failure
}

// flowActionText is a value of a flow as text.
func (vm *VM) flowActionText(value Value) (string, bool) {
	switch value.Kind {
	case ValueString:
		return value.Text, true
	case ValueBool:
		return strconv.FormatBool(value.Bool), true
	case ValueInt:
		return dml.FlowNumberText(vm.Org, storage.ID(vm.currentUserID()), strconv.FormatInt(value.Int, 10)), true
	case ValueDecimal:
		text := decimalPlainText(value)
		if strings.Contains(text, ".") && !strings.ContainsAny(text, "eE") {
			text = strings.TrimRight(strings.TrimRight(text, "0"), ".")
		}
		return dml.FlowNumberText(vm.Org, storage.ID(vm.currentUserID()), text), true
	}
	if text, ok := typedIDValueText(value); ok {
		return displayIDText(text), true
	}
	text, ok := platformScalarObjectText(value)
	switch {
	case !ok:
		return "", false
	case strings.EqualFold(value.Type, "Datetime"):
		if local, formatted := vm.soqlFormatDatetime(text); formatted {
			return local, true
		}
	case strings.EqualFold(value.Type, "Date"):
		if date, err := time.Parse("2006-01-02", text); err == nil {
			return dml.FlowDateText(vm.Org, storage.ID(vm.currentUserID()), date), true
		}
	}
	return text, true
}

// flowActionInputValue reads one input of an action. A value that Glade cannot read is
// null in a flow of a save, and an error in an interview that Apex started.
func (vm *VM) flowActionInputValue(action string, input storage.WorkflowFieldUpdate, record storage.Record, context dml.FlowActionContext) (Value, error) {
	value := vm.flowActionReadInput(input, record, context)
	if value.Kind == ValueNull || strings.TrimSpace(input.Formula) != "" {
		if unread, err := context.Unread(action, input); unread {
			return Null, err
		}
	}
	return value, nil
}

func (vm *VM) flowActionReadInput(input storage.WorkflowFieldUpdate, record storage.Record, context dml.FlowActionContext) Value {
	source := strings.TrimSpace(input.SourceField)
	if source != "" || input.UnreadReference != "" {
		if source != "" && context.EmptyInput(source) {
			return Null
		}
		value, found := vm.flowActionContextReference(source, record, context)
		if found && value.Kind != ValueNull {
			return value
		}
		if context.Read != nil {
			if read, known := context.Read(input.UnreadReference, source); known {
				return vmValueFromStorage(read)
			}
		}
		if found {
			return value
		}
		if strings.EqualFold(source, "$Record") {
			return vm.vmValueFromRecord(record)
		}
	}
	if input.FlowLiteralString {
		return String(input.LiteralValue)
	}
	if literal := strings.TrimSpace(input.LiteralValue); literal != "" {
		switch strings.ToLower(literal) {
		case "true":
			return Bool(true)
		case "false":
			return Bool(false)
		}
		if decimal, err := decimalFromText(literal); err == nil && strings.ContainsAny(literal, ".eE") {
			return decimal
		}
		if integer, err := strconv.ParseInt(literal, 10, 64); err == nil {
			return Int(integer)
		}
		if _, err := time.Parse("2006-01-02", literal); err == nil {
			return platformScalar("Date", literal)
		}
		if at, err := time.Parse(time.RFC3339, literal); err == nil {
			return platformScalar("Datetime", formatPlatformDatetime(at))
		}
		return String(literal)
	}
	// NATIVE delete_flow_order/org.tsv FoSelfTest istest 50.0 62.0 67.0 68.0. Apex
	// saved before API 50 keeps the null of v0.5.4.
	if formula := strings.TrimSpace(input.Formula); formula != "" && context.Formula != nil {
		// A text formula without a text is empty (String_blankFormula).
		if value, ok := context.Formula(formula); ok && (value.Kind != storage.ValueString || value.String != "") {
			out := vmValueFromStorage(value)
			// NATIVE flow_action_answers/org.tsv 7.Aq7_control. Preserve
			// trailing places of a Number formula without rounding a value.
			if kind, places, ok := strings.Cut(input.FormulaType, ":"); ok && strings.EqualFold(kind, "Number") && out.Kind == ValueDecimal {
				if scale, err := strconv.Atoi(places); err == nil && scale > decimalScale(out) && scale <= 18 {
					if scaled, err := roundDecimalValueToScale("Flow", out, int64(scale), "UNNECESSARY"); err == nil {
						return scaled
					}
				}
			}
			return out
		}
	}
	return Null
}
