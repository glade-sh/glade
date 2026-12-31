package dml

import (
	"html"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

// A condition of a decision compares two values. flowDecisionCriterion is the one place
// that reads both sides and compares them, for a flow of a save, a subflow and an
// interview that Apex starts. The left side is a field, a variable, a formula or the
// output of an element; the right side one of those, a label, a constant or a literal.
//
// The rules, at every flow version (NATIVE flow_decisions/org.tsv, 62.0):
//   - Text compares without regard to letter case. An empty text is no value.
//   - Equal To holds when both sides are empty, Not Equal To when one is.
//   - An empty number or date is smaller than every value, and never 0.
//   - Contains, Starts With and Ends With never hold with an empty side.
//
// handled is false for a condition that has its own reader: Is Null and Is Changed on a
// field, the prior record, a literal without text, and values of kinds that are not
// captured against each other.
func (e *Engine) flowDecisionCriterion(item storage.WorkflowCriteriaItem, source storage.Record, definition storage.ObjectDefinition, frame *flowFrame) (matches, supported, handled bool) {
	operation := strings.ToLower(strings.TrimSpace(item.Operation))
	reference := flowCriteriaResourceReference(item)
	if e == nil || e.Org == nil || frame == nil && (reference != "" || item.Formula != "" || item.FieldFormula != "") || frame != nil && frame.processInterview {
		return false, false, false
	}
	// Keep the existing decision reader for a status flag the org cannot
	// resolve. Reading its stored default here would turn unknown into false.
	if item.FieldFormula == "" && storage.StatusFlagNamed(item.Field) {
		subject := ruleSubject{org: e.Org, record: source, definition: definition}
		if subject.checkboxAsBefore(strings.TrimSpace(item.Field)) {
			return false, false, false
		}
	}
	// Is Blank on a formula asks for its value, as on a field (flow_decision_criteria_native
	// TitleIsBlank, VariableIsBlankWhitespace, 50.0 to 68.0).
	null := operation == "isnull" || operation == "isblank" && item.FieldFormula != ""
	if null && reference == "" && frame != nil {
		if len(frame.collections[flowFrameKey(item.Field)]) > 0 {
			// The records that a Get put into a variable (flow_old_start/org.tsv found).
			matches, supported = evaluateFlowValueCriteria(storage.StringValue(item.Field), item)
			return matches, supported, true
		}
		if variable, declared := frame.variables[flowFrameKey(item.Field)]; declared && flowCorePrimitiveCollection(variable) {
			// A collection that nothing has filled is null (flow_variable_values isNull_unfilled, 62.0).
			value := storage.NullValue()
			if size, _ := flowDeclaredCollectionSize(item.Field, frame); size > 0 {
				value = storage.StringValue(item.Field)
			}
			matches, supported = evaluateFlowValueCriteria(value, item)
			return matches, supported, true
		} else if key := flowFrameKey(item.Field); declared && !variable.IsCollection && strings.EqualFold(strings.TrimSpace(variable.DataType), "SObject") && !frame.assigned[key] && !frame.unkept[key] {
			if _, holds := frame.records[key]; !holds {
				// A record variable that nothing has filled is null (flow_record_input_native I04, 62.0, 67.0).
				matches, supported = evaluateFlowValueCriteria(storage.NullValue(), item)
				return matches, supported, true
			}
		}
	}
	if _, compares := flowDecisionOperators[operation]; !compares && !null || null && item.FieldFormula == "" && reference == "" && !e.flowParentField(item.Field, definition, frame) {
		return false, false, false
	}
	if reference == "$EmptyString" {
		return false, false, false // An explicit empty text against a variable.
	}
	left, ok := e.flowDecisionSide(item.FieldFormula, item.Field, source, definition, frame)
	if !ok {
		return false, false, item.FieldFormula != ""
	}
	if reference == "" && item.Formula == "" {
		literal := trimFormulaLiteral(item.Value)
		if null {
			matches, supported = evaluateFlowValueCriteria(left, item)
			return matches, supported, true
		}
		if literal == "" {
			return false, false, false
		}
		right, comparable := flowDecisionLiteral(literal, left)
		if !comparable || !flowDecisionOrders(operation, left, right) {
			return false, false, false
		}
		return flowDecisionHolds(operation, left, right), true, true
	}
	right, ok := e.flowDecisionSide(item.Formula, reference, source, definition, frame)
	if !ok {
		return false, false, item.Formula != ""
	}
	if null {
		if right.Kind != storage.ValueBoolean {
			return false, true, right.Kind == storage.ValueNull
		}
		item.SourceField, item.Value = "", workflowValueString(right)
		matches, supported = evaluateFlowValueCriteria(left, item)
		return matches, supported, true
	}
	if !flowDecisionComparable(left, right) || !flowDecisionOrders(operation, left, right) {
		return false, false, false
	}
	return flowDecisionHolds(operation, left, right), true, true
}

// flowDecisionOperators are the comparisons, with the sign of a formula for those that
// order two values.
var flowDecisionOperators = map[string]string{
	"equals": "=", "notequal": "=", "notequals": "=", "notequalto": "=",
	"greaterthan": ">", "greaterthanorequalto": ">=", "lessthan": "<", "lessthanorequalto": "<=",
	"contains": "", "startswith": "", "endswith": "",
}

// flowDecisionSide reads one side. ok is false when Glade does not have the value.
func (e *Engine) flowDecisionSide(formula, reference string, source storage.Record, definition storage.ObjectDefinition, frame *flowFrame) (storage.Value, bool) {
	if formula != "" {
		if !flowReadsSave(formula) {
			// Earlier updates of the flow write the live $Record.
			value, ok := e.evaluateFlowContextFormula(formula, frame, e.flowInterviewFormulaRecord(frame, &source, definition, formula))
			return flowDecisionValue(value), ok
		}
		value, _, ok := evaluateFlowFormulaParser(e.flowDecisionFormulaParser(formula, source, definition, frame))
		return flowDecisionValue(value), ok
	}
	if path, prior := strings.CutPrefix(strings.ToLower(reference), "$record__prior."); prior {
		// On create there is no prior record: its fields are empty.
		value, ok := flowPriorDecisionValue(storage.WorkflowCriteriaItem{Field: "$Record__Prior." + path, Operation: "equals"}, definition, e.Org.Namespace, frame)
		return flowDecisionValue(value), ok
	}
	if role, ok := flowUserRolePath(reference); ok {
		value, known := e.flowUserValue(role)
		return flowDecisionValue(value), known
	}
	switch read := e.flowReadReference("", reference, source, definition, frame, false); read.state {
	case flowKnown:
		return flowDecisionValue(read.value), true
	case flowNull:
		if e.flowFormulaCheckbox(reference, source, definition, frame) {
			return storage.BooleanValue(false), true
		}
		return storage.NullValue(), true
	}
	return storage.Value{}, false
}

// flowFormulaCheckbox reports a formula checkbox of a record that is there. Over an empty
// number it is false and not empty (NATIVE flow_parent_decisions/org.tsv FBox r2, 62.0).
func (e *Engine) flowFormulaCheckbox(reference string, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame) bool {
	path := strings.Split(strings.TrimSpace(reference), ".")
	if strings.EqualFold(path[0], "$Record") {
		path = path[1:]
	} else if frame != nil {
		if output, held := frame.lookupOutputs[flowFrameKey(path[0])]; held {
			record, definition, path = output.record, output.definition, path[1:]
		}
	}
	for len(path) > 1 {
		lookup, ok := relationshipLookupField(definition, e.Org.Namespace, path[0])
		if !ok || len(lookup.ReferenceTo) != 1 {
			return false
		}
		object, ok := storage.ResolveObjectName(*e.Org, lookup.ReferenceTo[0])
		if !ok {
			return false
		}
		held, _ := flowStoredFieldValue(record, definition, lookup.APIName)
		_, parent, found := storage.LookupRecordByID(e.Org.Objects[object].Records, idFromStorageValue(held))
		if !found {
			return false
		}
		record, definition, path = parent, e.Org.Objects[object].Definition, path[1:]
	}
	if len(path) == 0 {
		return false
	}
	name, ok := storage.ResolveFieldName(definition, e.Org.Namespace, path[0])
	field := definition.Fields[name]
	return ok && strings.TrimSpace(field.Formula) != "" && (strings.EqualFold(field.DisplayType, "BOOLEAN") || strings.EqualFold(field.DisplayType, "CHECKBOX") || field.Type == storage.FieldBoolean)
}

// flowReadsSave reports a formula that asks what the save has changed. Only the parser of
// a decision knows that.
func flowReadsSave(formula string) bool {
	formula = strings.ToUpper(formula)
	for _, name := range []string{"ISNEW", "ISCHANGED", "PRIORVALUE", "$RECORD__PRIOR"} {
		if strings.Contains(formula, name) {
			return true
		}
	}
	return false
}

// flowDecisionValue takes an empty text, and one of spaces alone, for no value
// (flow_decision_criteria_native/org.tsv IsNullWhitespace).
func flowDecisionValue(value storage.Value) storage.Value {
	if value.Kind == "" || value.Kind == storage.ValueNull || value.Kind == storage.ValueString && strings.TrimSpace(value.String) == "" {
		return storage.NullValue()
	}
	return value
}

// flowDecisionLiteral gives a literal the kind of the other side. Against an empty side
// only its presence counts.
func flowDecisionLiteral(literal string, other storage.Value) (storage.Value, bool) {
	switch other.Kind {
	case storage.ValueNull:
		if _, number := formulaNumberValueFromText(literal); number {
			return storage.DecimalValue(literal), true
		}
		if _, err := time.Parse("2006-01-02", literal[:min(len(literal), len("2006-01-02"))]); err == nil {
			return storage.DateValue(literal), true
		}
		return storage.StringValue(literal), true
	case storage.ValueString, storage.ValueID:
		return storage.StringValue(literal), true
	case storage.ValueInteger, storage.ValueDecimal:
		_, number := formulaNumberValueFromText(literal)
		return storage.DecimalValue(literal), number
	case storage.ValueBoolean:
		return storage.BooleanValue(strings.EqualFold(literal, "true")), strings.EqualFold(literal, "true") || strings.EqualFold(literal, "false")
	case storage.ValueDate:
		return storage.DateValue(literal), len(literal) == len("2006-01-02")
	case storage.ValueDateTime:
		_, err := time.Parse(time.RFC3339Nano, literal)
		return storage.DateTimeValue(literal), err == nil
	}
	return storage.Value{}, false
}

func flowDecisionComparable(left, right storage.Value) bool {
	kind := func(value storage.Value) storage.ValueKind {
		switch value.Kind {
		case storage.ValueInteger:
			return storage.ValueDecimal
		case storage.ValueID:
			return storage.ValueString
		}
		return value.Kind
	}
	if left.Kind == storage.ValueNull || right.Kind == storage.ValueNull {
		return true
	}
	switch kind(left) {
	case storage.ValueString, storage.ValueDecimal, storage.ValueBoolean, storage.ValueDate, storage.ValueDateTime:
		return kind(left) == kind(right)
	}
	return false
}

// flowDecisionOrders reports false for an order of texts. Salesforce refuses to deploy it.
func flowDecisionOrders(operation string, left, right storage.Value) bool {
	switch flowDecisionOperators[operation] {
	case ">", ">=", "<", "<=":
		for _, value := range []storage.Value{left, right} {
			if value.Kind == storage.ValueString || value.Kind == storage.ValueID || value.Kind == storage.ValueBoolean {
				return false
			}
		}
	}
	return true
}

// flowDecisionHolds compares two values of one kind, or an empty one with any.
func flowDecisionHolds(operation string, left, right storage.Value) bool {
	left, right = flowDecisionInstant(left), flowDecisionInstant(right)
	noLeft, noRight := left.Kind == storage.ValueNull, right.Kind == storage.ValueNull
	switch operation {
	case "equals":
		return flowDecisionEqual(left, right)
	case "notequal", "notequals", "notequalto":
		return !flowDecisionEqual(left, right)
	case "contains", "startswith", "endswith":
		if noLeft || noRight {
			return false
		}
		text, part := strings.ToLower(workflowValueString(left)), strings.ToLower(workflowValueString(right))
		switch operation {
		case "contains":
			return strings.Contains(text, part)
		case "startswith":
			return strings.HasPrefix(text, part)
		}
		return strings.HasSuffix(text, part)
	case "greaterthan":
		if noLeft || noRight {
			return !noLeft
		}
	case "greaterthanorequalto":
		if noLeft || noRight {
			return noRight
		}
	case "lessthan":
		if noLeft || noRight {
			return noLeft && !noRight
		}
	case "lessthanorequalto":
		if noLeft || noRight {
			return noLeft
		}
	}
	return compareFormulaValues(flowFormulaValue(left), flowFormulaValue(right), flowDecisionOperators[operation])
}

func flowDecisionEqual(left, right storage.Value) bool {
	if left.Kind == storage.ValueNull || right.Kind == storage.ValueNull {
		return left.Kind == right.Kind
	}
	if left.Kind == storage.ValueString || left.Kind == storage.ValueID {
		// The spaces around a text do not count (flow_decision_criteria_native/org.tsv
		// VariableEqualTrim, AutoVariableEqualTrim, 62.0 and 67.0).
		a, b := strings.TrimSpace(workflowValueString(left)), strings.TrimSpace(workflowValueString(right))
		if equal, ids := formulaIDTextEqual(a, b); ids {
			return equal
		}
		return strings.EqualFold(a, b)
	}
	return compareFormulaValues(flowFormulaValue(left), flowFormulaValue(right), "=")
}

// flowDecisionInstant writes a time in one form, so that equal times are equal texts and
// their order is the order of the texts.
func flowDecisionInstant(value storage.Value) storage.Value {
	if value.Kind == storage.ValueDateTime {
		if at, err := time.Parse(time.RFC3339Nano, value.String); err == nil {
			value.String = at.UTC().Format("2006-01-02T15:04:05.000Z")
		}
	}
	return value
}

// flowInterviewFormulaRecord is what a formula of the loader's flowInterviewFormulas reads.
// A name alone is the variable, also when the record has a field of that name and the
// variable is empty (NATIVE flow_formula_frame/org.tsv DECIDE, 50.0 to 67.0).
func (e *Engine) flowInterviewFormulaRecord(frame *flowFrame, current *storage.Record, definition storage.ObjectDefinition, formula string) storage.Record {
	record := e.flowReadFormulaRecord(frame, current, definition, formula)
	for _, token := range tokenizeFormula(html.UnescapeString(formula)) {
		variable, declared := frame.variables[flowFrameKey(token.text)]
		if token.typ != formulaTokenIdent || !declared || variable.IsCollection || strings.EqualFold(strings.TrimSpace(variable.DataType), "SObject") {
			continue
		}
		name := flowFrameKey(token.text)
		value, set := frame.scalars[name]
		if !set {
			value = storage.NullValue()
			if variable.DefaultValue != nil {
				value = *variable.DefaultValue
			}
		}
		bindFormulaName(&record, name, value.Clone())
	}
	return record
}

// flowReadFormulaRecord holds every field that a formula of the interview names. The
// record stores neither its formula fields nor the fields of its parents: those are read
// as an element reads them, a formula field finished (NATIVE flow_assign_routes/org.tsv
// brAfter, 62.0 and 67.0).
func (e *Engine) flowReadFormulaRecord(frame *flowFrame, current *storage.Record, definition storage.ObjectDefinition, formula string) storage.Record {
	if current != nil && (current.Object == "Case" || current.Object == "Task" || current.Object == "Opportunity") {
		flagged := e.flowStatusFlagsAt(*current, frame != nil && frame.beforeSave)
		current = &flagged
	}
	record := flowFrameFormulaRecordWithCurrentRecord(frame, current)
	tokens := tokenizeFormula(html.UnescapeString(formula))
	for i, token := range tokens {
		if token.typ != formulaTokenIdent || i+1 < len(tokens) && tokens[i+1].typ == formulaTokenSymbol && tokens[i+1].text == "(" {
			continue
		}
		if held, ok := formulaRecordField(record, token.text); ok && held.Kind != storage.ValueNull && held.Kind != "" {
			continue
		}
		reference := token.text
		if len(reference) > len("$Record.") && strings.EqualFold(reference[:len("$Record.")], "$Record.") {
			reference = reference[len("$Record."):]
		}
		if _, variable := frame.variables[flowFrameKey(reference)]; variable || strings.HasPrefix(reference, "$") {
			continue // The globals have readers of their own.
		}
		if read := e.flowReadReference("", reference, *current, definition, frame, false); read.state == flowKnown {
			bindFormulaName(&record, token.text, read.value.Clone())
		}
	}
	return record
}

func bindFormulaName(record *storage.Record, name string, value storage.Value) {
	for field := range record.Fields {
		if strings.EqualFold(field, name) {
			delete(record.Fields, field)
		}
	}
	record.Fields[name] = value
}

// flowParentField reports a field of a parent, of $Record or of the output of an element.
// One that is not there is empty, a checkbox too (NATIVE flow_parent_decisions/org.tsv,
// 62.0). The Id of a parent is the value of the lookup and has its own reader.
func (e *Engine) flowParentField(reference string, definition storage.ObjectDefinition, frame *flowFrame) bool {
	parts := strings.Split(strings.TrimSpace(reference), ".")
	if len(parts) > 1 && frame != nil {
		if output, held := frame.lookupOutputs[flowFrameKey(parts[0])]; held {
			definition, parts = output.definition, parts[1:]
		} else if _, declared := frame.variables[flowFrameKey(parts[0])]; declared {
			return false
		}
	}
	if len(parts) < 2 || strings.HasPrefix(parts[0], "$") || strings.EqualFold(parts[len(parts)-1], "Id") {
		return false
	}
	_, parent := relationshipLookupField(definition, e.Org.Namespace, parts[0])
	return parent
}
