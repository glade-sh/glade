package dml

import (
	"html"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

// This file compares the filters of a flow: those of Get, Update and Delete Records, and
// the condition of an update of $Record. There is one comparison, flowFilterCompare. The
// three elements ask a query and find the same records in Salesforce for the same filter.
// The condition on $Record compares in memory, and differs where query is false.
//
// A combination that no captured row and no rule of the rows covers has no answer here.
// The element fails then, and changes nothing.
//
// NATIVE flow-filter-operators istest 50.0 62.0 67.0 68.0, its folders more-types,
// empty-matrix, letters-ijk, letters-pq, letters-ids, update-others and record-holds, and
// delete-empty-filter.

// flowAnswer is what one filter says about one record.
type flowAnswer uint8

const (
	flowNo flowAnswer = iota
	flowYes
	// flowOpen: Glade lacks a value for the answer. The element fails for this record,
	// unless its other filters decide without this one.
	flowOpen
	// flowFails: Salesforce does not save such a flow or fails the element, or nothing is
	// known about the combination.
	flowFails
)

func flowAnswerOf(holds bool) flowAnswer {
	if holds {
		return flowYes
	}
	return flowNo
}

const (
	// flowFilterRead: the value of the filter has been read.
	flowFilterRead uint8 = 1 << iota
	// flowFilterUnsaid: nothing reads the reference of the filter.
	flowFilterUnsaid
	// flowFilterGuess: the readers of the engine have no value, the flow does not name it in
	// a way that makes this certain (WorkflowCriteriaItem.Certain), and nothing says why it
	// is empty, such as an action that did not run.
	flowFilterGuess
	// flowFilterUserID: the value is $User.Id, which has 15 characters in a flow.
	flowFilterUserID
	// flowFilterCalculated: the value is a formula field of $Record.
	flowFilterCalculated
	// flowFilterOfRecord: the value is a field of $Record.
	flowFilterOfRecord
)

// flowFilterClass groups the types of fields that compare alike.
type flowFilterClass uint8

const (
	flowClassNone flowFilterClass = iota
	flowClassText
	flowClassPicklist
	flowClassMulti
	flowClassNumber
	flowClassDay
	flowClassMoment
	flowClassTime
	flowClassCheckbox
	flowClassID
)

// flowFilterClassOf is the class of a field. A formula or a roll-up has the type of its
// result: of its describe, or else of the value itself.
func flowFilterClassOf(name string, field storage.Field, value storage.Value) flowFilterClass {
	if name == "Id" {
		return flowClassID
	}
	switch field.Type {
	case storage.FieldID, storage.FieldReference:
		return flowClassID
	case storage.FieldBoolean:
		return flowClassCheckbox
	case storage.FieldPicklist:
		return flowClassPicklist
	case storage.FieldMultiPicklist:
		return flowClassMulti
	case storage.FieldDate:
		return flowClassDay
	case storage.FieldDateTime:
		return flowClassMoment
	case storage.FieldTime:
		return flowClassTime
	case storage.FieldInteger, storage.FieldDecimal:
		return flowClassNumber
	}
	if field.Encrypted || strings.EqualFold(field.DisplayType, "ADDRESS") || strings.EqualFold(field.DisplayType, "LOCATION") {
		return flowClassNone
	}
	switch strings.ToUpper(field.DisplayType) {
	case "BOOLEAN":
		return flowClassCheckbox
	case "DOUBLE", "DECIMAL", "INTEGER", "CURRENCY", "PERCENT":
		return flowClassNumber
	case "DATE":
		return flowClassDay
	case "DATETIME":
		return flowClassMoment
	case "TIME":
		return flowClassTime
	case "ID", "REFERENCE":
		return flowClassID
	}
	if field.Type == storage.FieldString {
		return flowClassText
	}
	switch value.Kind {
	case storage.ValueBoolean:
		return flowClassCheckbox
	case storage.ValueInteger, storage.ValueDecimal:
		return flowClassNumber
	case storage.ValueDate:
		return flowClassDay
	case storage.ValueDateTime:
		return flowClassMoment
	case storage.ValueString:
		return flowClassText
	}
	switch strings.ToUpper(field.DisplayType) {
	case "STRING", "TEXT", "TEXTAREA", "URL", "EMAIL", "PHONE":
		return flowClassText
	}
	return flowClassNone
}

// flowFilterOperator names an operator once for all its spellings, and is empty for one
// that no filter has.
func flowFilterOperator(operation string) string {
	switch strings.ToLower(strings.ReplaceAll(strings.TrimSpace(operation), " ", "")) {
	case "", "equals", "equal", "eq", "equalto":
		return "="
	case "notequal", "notequals", "ne", "notequalto":
		return "!="
	case "greaterthan", "gt":
		return ">"
	case "greaterthanorequalto", "greaterthanorequal", "gte", "ge":
		return ">="
	case "lessthan", "lt":
		return "<"
	case "lessthanorequalto", "lessthanorequal", "lte", "le":
		return "<="
	case "contains":
		return "contains"
	case "startswith":
		return "starts"
	case "endswith":
		return "ends"
	case "isnull", "isblank", "isempty":
		return "null"
	case "in", "notin":
		return "in"
	}
	return ""
}

func flowOrderHolds(symbol string, order int) bool {
	switch symbol {
	case "=":
		return order == 0
	case "!=":
		return order != 0
	case ">":
		return order > 0
	case ">=":
		return order >= 0
	case "<":
		return order < 0
	}
	return order <= 0
}

// flowEmptyValue reports a value that counts as empty: a null, or a text without a letter.
func flowEmptyValue(value storage.Value) bool {
	return value.Kind == "" || value.Kind == storage.ValueNull || value.Kind == storage.ValueString && strings.TrimSpace(value.String) == "" ||
		value.Kind == storage.ValueID && value.ID == ""
}

// flowVersionOf is the API version of the flow that runs. Without an interview it is 62.0.
func flowVersionOf(frame *flowFrame) float64 {
	if frame != nil {
		if version, err := strconv.ParseFloat(strings.TrimSpace(frame.apiVersion), 64); err == nil {
			return version
		}
	}
	return 62
}

// flowFilterPrepare reads the value of a filter once and keeps it in the filter, before
// its element reads a record. read is what the reference of the filter stands for.
func (e *Engine) flowFilterPrepare(item *storage.WorkflowCriteriaItem, flow string, target storage.ObjectDefinition, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame, own bool) (read flowRead) {
	guard := storage.FilterGuard{Route: flowFilterRead, Flow: flow}
	reference := strings.TrimSpace(item.UnreadReference + item.SourceField)
	switch {
	case item.Formula != "":
		read = e.flowFilterFormula(item.Formula, record, definition, frame)
		reference = flowFormulaResource + item.Formula
	case reference != "":
		read = e.flowReadReference(item.UnreadReference, item.SourceField, record, definition, frame, own)
		read = e.flowFilterCalculatedValue(reference, read, record, definition, frame)
		if e.flowFilterValueDistrusted(*item, definition) {
			read = flowUnreadOf("$Record." + strings.TrimPrefix(reference, "$Record."))
		}
		read.unfilled = e.flowTemplateUnfilled(reference, record, definition, frame)
		if strings.EqualFold(reference, "$User.Id") {
			guard.Route |= flowFilterUserID
		}
	case strings.Contains(item.Value, "{!"):
		read = flowUnreadOf(strings.TrimSpace(item.Value)) // A text with a merge field.
	default:
		item.SetGuard(guard)
		return read
	}
	if element := flowUnfilled(*item, read, frame); element != "" {
		filled := "it"
		if read.unfilled != "" {
			filled = "a part of it"
		}
		read = flowUnreadOf(reference)
		read.note = "Glade does not run " + element + ", which fills " + filled
	}
	switch read.state {
	case flowUnsaid:
		guard.Route |= flowFilterUnsaid
	case flowUnread:
		guard.Unread = read.what()
	default:
		value := e.flowTextIDNamed(target, item.Field, read.value)
		name, field := e.flowRecordFieldNamed(reference, definition, frame)
		if field {
			guard.Route |= flowFilterOfRecord
			if strings.TrimSpace(definition.Fields[name].Formula) != "" {
				guard.Route |= flowFilterCalculated
			}
		}
		if field && definition.Fields[name].Type == storage.FieldMultiPicklist && value.Kind == storage.ValueString {
			value.String = strings.Join(flowPicklistOrder(definition.Fields[name], value.String), ";")
		}
		if flowEmptyValue(value) {
			value = storage.NullValue()
			if !item.Certain && read.base {
				guard.Route |= flowFilterGuess
			}
		}
		item.Bind(&value)
	}
	item.SetGuard(guard)
	return read
}

// flowRecordFieldNamed is the field of the record of the flow that a reference names. A
// variable of the same name is meant by the name alone.
func (e *Engine) flowRecordFieldNamed(reference string, definition storage.ObjectDefinition, frame *flowFrame) (name string, field bool) {
	if len(reference) > 8 && strings.EqualFold(reference[:8], "$Record.") {
		reference = reference[8:]
	} else if frame != nil {
		if _, variable := frame.variables[flowFrameKey(reference)]; variable {
			return "", false
		}
	}
	name, ok := storage.ResolveFieldName(definition, e.Org.Namespace, reference)
	return name, ok && name != ""
}

// flowFilterCalculatedValue is a calculated field as the value of a filter, as a query
// answers it: nothing for a number formula that keeps a blank blank (letters-ijk K). read is what the reader of the interview has for it. Get
// Records and a record variable hold such a field as the formula reader calculated it.
func (e *Engine) flowFilterCalculatedValue(reference string, read flowRead, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame) flowRead {
	calculated := func(field storage.Field) bool {
		return strings.TrimSpace(field.Formula) != ""
	}
	queried := func(record storage.Record, definition storage.ObjectDefinition, name string) flowRead {
		value, known := e.flowQueriedFieldValue(record, definition, name)
		if !known {
			return flowUnreadOf(reference)
		}
		return flowReadOf(value)
	}
	if read.state != flowKnown && read.state != flowNull {
		return read
	}
	if name, field := e.flowRecordFieldNamed(reference, definition, frame); field {
		if calculated(definition.Fields[name]) {
			return queried(record, definition, name)
		}
		return read
	}
	root, rest, dotted := strings.Cut(reference, ".")
	if !dotted || frame == nil {
		return read
	}
	path := strings.Split(rest, ".")
	fromDefinition := definition
	if output, found := frame.lookupOutputs[flowFrameKey(root)]; found {
		fromDefinition = output.definition
		if name, ok := storage.ResolveFieldName(fromDefinition, e.Org.Namespace, rest); ok && output.record.ID != "" && calculated(fromDefinition.Fields[name]) {
			return queried(output.record, fromDefinition, name)
		}
	} else if held, found := frame.records[flowFrameKey(root)]; found {
		name, known := storage.ResolveObjectName(*e.Org, held.Object)
		if !known {
			return read
		}
		fromDefinition = e.Org.Objects[name].Definition
	} else {
		path = strings.Split(reference, ".")
	}
	for ; len(path) > 1; path = path[1:] {
		lookup, found := relationshipLookupField(fromDefinition, e.Org.Namespace, path[0])
		if !found || len(lookup.ReferenceTo) == 0 {
			return read
		}
		name, _ := storage.ResolveObjectName(*e.Org, lookup.ReferenceTo[0])
		fromDefinition = e.Org.Objects[name].Definition
	}
	if name, ok := storage.ResolveFieldName(fromDefinition, e.Org.Namespace, path[0]); ok && calculated(fromDefinition.Fields[name]) &&
		strings.EqualFold(strings.TrimSpace(fromDefinition.Fields[name].FormulaTreatBlanksAs), "BlankAsBlank") {
		return flowUnreadOf(reference)
	}
	return read
}

// flowFilterFormula is the value of a formula resource. Everything that the formula names
// must have a value or be known to be empty, and the formula reader must have the same:
// it takes what it does not know for empty.
func (e *Engine) flowFilterFormula(expression string, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame) flowRead {
	lacks := flowUnreadOf(flowFormulaResource + expression)
	if frame == nil {
		return lacks
	}
	unfilled := ""
	values := flowFrameFormulaRecord(frame)
	tokens := tokenizeFormula(html.UnescapeString(expression))
	for i, token := range tokens {
		if token.typ != formulaTokenIdent || i+1 < len(tokens) && tokens[i+1].typ == formulaTokenSymbol && tokens[i+1].text == "(" {
			continue
		}
		switch strings.ToLower(token.text) {
		case "true", "false", "null":
			continue
		}
		if neverRead(token.text) {
			if !e.flowFormulaReads(token.text, frame, false) || !e.flowFilterFormulaReads(token.text) {
				return flowUnreadOf(token.text)
			}
			continue
		}
		read := e.flowReadReference("", token.text, record, definition, frame, false)
		if element := frame.unfilledBy(token.text); element != "" && (read.empty() || read.state == flowUnsaid || read.state == flowUnread) {
			unfilled = element
			lacks.unfilled, read.unfilled = element, element
		}
		// A field of $Record with the name of a variable stands in values too
		// (flow_formula_frame/org.tsv CREATE), and the interview does not hold a calculated one.
		_, bind := frame.variables[flowFrameKey(token.text)]
		value := storage.NullValue()
		switch read.state {
		case flowUnread:
			return read
		case flowUnsaid:
			return lacks
		case flowKnown:
			value = read.value
			if name, field := e.flowRecordFieldNamed(token.text, definition, frame); field && strings.TrimSpace(definition.Fields[name].Formula) != "" {
				bind = true
			} else if held, ok := e.flowContextFormulaValue(token.text, frame); !bind && (!ok || flowEmptyValue(held) != flowEmptyValue(read.value)) {
				return lacks
			}
		}
		if bind {
			values.Fields[token.text] = value
		}
	}
	value, ok := e.evaluateFlowContextFormula(expression, frame, values)
	if !ok {
		return lacks
	}
	read := flowReadOf(value)
	read.unfilled = unfilled
	return read
}

// flowFilterFormulaReads reports a global variable that the formula of a filter reads. The
// inputs of an action read more of them (flowActionGlobal), and for the others the formula
// reader would take an empty value.
func (e *Engine) flowFilterFormulaReads(reference string) bool {
	root, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(reference)), ".")
	switch root {
	case "$permission", "$objecttype", "$setup":
		return true
	case "$organization":
		return false
	}
	_, known := e.flowGlobalValue(reference)
	return known
}

// flowFilterValueDistrusted reports a checkbox of $Record that Salesforce sets and Glade
// does not, as the value of a filter.
func (e *Engine) flowFilterValueDistrusted(item storage.WorkflowCriteriaItem, source storage.ObjectDefinition) bool {
	reference := strings.TrimSpace(item.UnreadReference + item.SourceField)
	if len(reference) > 8 && strings.EqualFold(reference[:8], "$Record.") {
		reference = reference[8:]
	}
	name, ok := storage.ResolveFieldName(source, e.Org.Namespace, reference)
	return ok && checkboxAnswersAsBefore(source, name)
}

// flowFilterAnswer says whether a filter holds for a record. query is set for Get, Update
// and Delete Records, and not set for the condition of an update of $Record.
func (e *Engine) flowFilterAnswer(item *storage.WorkflowCriteriaItem, query bool, record storage.Record, targetDefinition storage.ObjectDefinition, source storage.Record, sourceDefinition storage.ObjectDefinition, frame *flowFrame) flowAnswer {
	if item.Guard().Route == 0 { // No element has read the value.
		prepared := *item
		if prepared.Bound() != nil {
			prepared.SetGuard(storage.FilterGuard{Route: flowFilterRead})
		} else {
			e.flowFilterPrepare(&prepared, "", targetDefinition, source, sourceDefinition, frame, !query)
		}
		item = &prepared
	}
	guard := item.Guard()
	operator := flowFilterOperator(item.Operation)
	name, ok := storage.ResolveFieldName(targetDefinition, e.Org.Namespace, strings.TrimSpace(item.Field))
	if !ok || name == "" || operator == "" || item.Related || guard.Route&flowFilterUnsaid != 0 {
		return e.flowFilterNoAnswer(flowFails, item, "")
	}
	field := targetDefinition.Fields[name]
	stored, known := e.flowFilterField(record, targetDefinition, name)
	if !known && !(operator == "in" && query && field.Type == storage.FieldBoolean) { // In and Not In take the stored checkbox.
		if answer := flowUnsetCheckboxAnswer(item, query && guard.Unread == "", operator, field, stored); answer != flowOpen {
			return answer
		}
		return e.flowFilterNoAnswer(flowOpen, item, targetDefinition.APIName+"."+strings.TrimSpace(item.Field))
	}
	if guard.Unread != "" {
		if operator == "=" && query && (stored.Kind != storage.ValueBoolean || stored.Boolean) && (item.UnreadReference != "" || !flowEmptyValue(stored)) {
			// As up to 0.5.5 Equal To passes over a filled field and a checked box, and over
			// an empty field where the value is a global variable, which is not empty.
			return flowNo
		}
		return e.flowFilterNoAnswer(flowOpen, item, "")
	}
	if storage.StatusFlagUnknown(record, name) {
		// Nothing describes the status, so the flag says nothing. As up to 0.5.5 a query
		// goes by the stored flag for Equal To true and Not Equal To true, and Equal To
		// false finds nothing.
		value, _ := flowFilterFixed(item)
		switch wanted := strings.ToLower(strings.TrimSpace(flowFilterText(value))); {
		case query && operator == "=" && (wanted == "true" || wanted == "false"):
			return flowAnswerOf(stored.Boolean && wanted == "true")
		case query && operator == "!=" && wanted == "true":
			return flowAnswerOf(!stored.Boolean)
		}
		return e.flowFilterNoAnswer(flowOpen, item, targetDefinition.APIName+"."+strings.TrimSpace(item.Field))
	}
	answer := flowFails
	if operator == "in" {
		answer = e.flowFilterMembership(item, query, name, field, stored, frame)
	} else {
		answer = e.flowFilterCompare(item, query, operator, name, field, targetDefinition, stored, frame)
	}
	if answer == flowYes && guard.Route&flowFilterGuess != 0 && strings.ContainsAny(operator[:1], "<>se") {
		// Every filled record would fit. A value that is not certain to be empty finds
		// them only with the operators that always took it for empty.
		return e.flowFilterNoAnswer(flowOpen, item, "")
	}
	if answer >= flowOpen {
		return e.flowFilterNoAnswer(answer, item, "")
	}
	return answer
}

// flowUnsetCheckboxAnswer answers for a checkbox that Salesforce calculates and Glade does
// not. One that is stored as checked, such as by an import, is checked. The others can be
// either: a filter for checked records does not find them, and one for unchecked records
// has no answer.
func flowUnsetCheckboxAnswer(item *storage.WorkflowCriteriaItem, query bool, operator string, field storage.Field, stored storage.Value) flowAnswer {
	value, _ := flowFilterFixed(item)
	wanted := strings.ToLower(strings.TrimSpace(flowFilterText(value)))
	if !query || field.Type != storage.FieldBoolean || operator != "=" && operator != "!=" || wanted != "true" && wanted != "false" {
		return flowOpen
	}
	checked := stored.Kind == storage.ValueBoolean && stored.Boolean
	if (wanted == "true") == (operator == "=") {
		return flowAnswerOf(checked)
	}
	if checked {
		return flowNo
	}
	return flowOpen
}

// flowFilterNoAnswer keeps why a filter has no answer, for the error of the element.
func (e *Engine) flowFilterNoAnswer(answer flowAnswer, item *storage.WorkflowCriteriaItem, field string) flowAnswer {
	guard := item.Guard()
	e.flowUnanswered = flowUnanswered{flow: guard.Flow, unread: guard.Unread, field: field, item: *item}
	if field == "" && guard.Unread == "" && guard.Route&flowFilterGuess != 0 && answer == flowOpen {
		e.flowUnanswered.unread = strings.TrimSpace(item.UnreadReference + item.SourceField)
	}
	return answer
}

// flowUnanswered is what the last filter without an answer lacked: the filtered field, or
// its value.
type flowUnanswered struct {
	flow, unread, field string
	item                storage.WorkflowCriteriaItem
}

// flowFilterFailure is the error of an element whose filter has no answer.
func (e *Engine) flowFilterFailure(kind, name string, unsupported error) error {
	lacks := e.flowUnanswered
	e.flowUnanswered = flowUnanswered{}
	switch {
	case lacks.field != "":
		return unreadError(kind, name, lacks.flow, "filters by the calculated field", lacks.field)
	case lacks.unread != "":
		return unreadError(kind, name, lacks.flow, "filters by", lacks.unread)
	}
	return unsupported
}

// flowLookupFailure is the error of Get Records whose filter has no answer. A collection
// that Salesforce faults for keeps its captured fault.
func (e *Engine) flowLookupFailure(lookup storage.FlowRecordLookup, targetName string, definition storage.ObjectDefinition) error {
	item := e.flowUnanswered.item
	err := e.flowFilterFailure("Get Records", lookup.Name, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", []string{item.Field}, "dml: flow record lookup %s has unsupported criteria for %s.%s", lookup.Name, targetName, item.Field))
	if bound := item.Bound(); bound != nil && flowMembership(item.Operation) {
		if name, ok := storage.ResolveFieldName(definition, e.Org.Namespace, item.Field); ok && flowLookupCollectionHasCapturedFault(definition.Fields[name], *bound) {
			return &flowLookupCollectionFault{cause: err}
		}
	}
	return err
}

// flowFilterField reads the filtered field of a record as a query answers it. known is
// false for a field that Salesforce fills and Glade has no value for.
func (e *Engine) flowFilterField(record storage.Record, definition storage.ObjectDefinition, name string) (value storage.Value, known bool) {
	field := definition.Fields[name]
	if checkboxAnswersAsBefore(definition, name) {
		value, _ = flowFilterTargetValue(record, definition, name)
		return value, false
	}
	if !isCalculatedOrSummaryField(field) && strings.TrimSpace(field.Formula) == "" {
		// Also under the short name of a field of a package.
		if held, found := flowFilterTargetValue(record, definition, name); found && held.Kind != "" && held.Kind != storage.ValueNull {
			return held, true
		}
	}
	return e.flowQueriedFieldValue(record, definition, name)
}

// flowFilterFixed is the fixed value of a filter.
func flowFilterFixed(item *storage.WorkflowCriteriaItem) (value storage.Value, fixed bool) {
	if bound := item.Bound(); bound != nil {
		return *bound, false
	}
	return storage.StringValue(strings.TrimSpace(item.Value)), true
}

// flowFilterCompare compares a field of a record with the value of a filter.
//
// A query takes an empty value so: Equal To finds the empty records, and every other
// operator the filled ones. In memory an empty value is less than every other and equal to
// an empty one, and no text contains it. An empty field with a filled value fits Not Equal
// To, and in memory also the two less forms. A checkbox is never empty: an empty Boolean
// equals nothing, and a query finds the checked records with Not Equal To. Text ignores
// upper and lower case and the spaces around the value.
func (e *Engine) flowFilterCompare(item *storage.WorkflowCriteriaItem, query bool, operator, name string, field storage.Field, definition storage.ObjectDefinition, stored storage.Value, frame *flowFrame) flowAnswer {
	value, fixed := flowFilterFixed(item)
	class := flowFilterClassOf(name, field, stored)
	blank, empty := flowEmptyValue(stored), flowEmptyValue(value)
	version := flowVersionOf(frame)
	text, order := false, false
	switch operator {
	case "null":
		if empty && !flowFilterEmptyFits(item, class, operator, fixed, frame) {
			return flowFails
		}
		return flowFilterIsNull(query, class, stored, value, blank, empty)
	case "contains", "starts", "ends":
		text = true
	case "<", "<=", ">", ">=":
		order = true
	}
	if empty && !flowFilterEmptyFits(item, class, operator, fixed, frame) {
		return flowFails
	}
	// The operators that a type has.
	switch class {
	case flowClassText, flowClassPicklist:
		if order {
			return flowFails
		}
	case flowClassMulti:
		if order || text && operator != "contains" && query {
			return flowFails
		}
		if text && operator != "contains" {
			return flowNo
		}
	case flowClassID:
		if order || text && query {
			return flowFails
		}
	case flowClassNumber, flowClassDay, flowClassMoment:
		if text {
			return flowFails
		}
	case flowClassTime:
		if text || !query || version < 68 || item.Guard().Route&flowFilterOfRecord == 0 {
			return flowFails // Only a query with a field of $Record has rows (empty-matrix D and run2-68 D).
		}
	case flowClassCheckbox:
		if text || order {
			return flowFails
		}
	default:
		return flowFails
	}
	if fixed && item.Fixed == "number" && (class == flowClassText || class == flowClassPicklist) && version < 62 {
		// In a flow of version 50.0 the number finds the empty rows (ANSWERS.md, Flow version 50.0).
		if version == 50 && operator == "=" && class == flowClassText && query {
			return flowAnswerOf(blank)
		}
		return flowOpen
	}
	if fixed && item.Fixed == "number" && class != flowClassNumber {
		if text {
			return flowOpen // No row.
		}
		if number, ok := new(big.Rat).SetString(strings.TrimSpace(value.String)); ok {
			// 9.0 finds the text 9.
			digits := number.FloatString(18)
			value = storage.StringValue(strings.TrimSuffix(strings.TrimRight(digits, "0"), "."))
		}
	}
	if class == flowClassCheckbox {
		checked := stored.Kind == storage.ValueBoolean && stored.Boolean
		wanted := strings.ToLower(strings.TrimSpace(flowFilterText(value)))
		switch {
		case empty:
			return flowAnswerOf(operator == "!=" && (checked || !query))
		case wanted != "true" && wanted != "false":
			return flowFails
		}
		return flowAnswerOf((checked == (wanted == "true")) == (operator == "="))
	}
	if empty {
		switch {
		case text:
			return flowAnswerOf(query && class != flowClassMulti && !blank)
		case operator == "=":
			return flowAnswerOf(blank)
		case query || operator == "!=" || operator == ">":
			return flowAnswerOf(!blank)
		case operator == "<":
			return flowNo
		}
		return flowAnswerOf(operator == ">=" || blank)
	}
	fits, known := false, true
	switch class {
	case flowClassNumber:
		var exact bool
		if fits, known, exact = flowFilterNumber(operator, field, stored, value, fixed, blank); !exact {
			return flowOpen
		}
	case flowClassDay, flowClassMoment:
		if timed := formulaDateTextIncludesTime(strings.TrimSpace(value.String)); query && fixed && timed != (class == flowClassMoment) && version < 62 {
			return flowFails // An internal error at 50.0.
		}
		fits, known = flowFilterMoment(operator, class, query, stored, value, blank)
	case flowClassTime:
		fits, known = flowFilterClock(operator, stored, value, blank)
	case flowClassID:
		return e.flowFilterID(item, query, operator, name, definition, stored, value, blank)
	case flowClassMulti:
		return flowFilterSet(operator, field, stored, value, blank)
	default:
		return flowFilterWords(query, operator, class, field, stored, value, fixed, blank)
	}
	switch {
	case !known:
		return flowFails
	case blank:
		// In memory an empty field is less than every value (letters-pq P).
		return flowAnswerOf(operator == "!=" || !query && operator[0] == '<')
	}
	return flowAnswerOf(fits)
}

// flowFilterEmptyFits reports an empty value that Salesforce takes for a type. A fixed
// empty text stands only for a text or an Id, and a variable without a value has the type
// of the field; for text, email and picklist any type (empty-matrix C). A flow with another
// one cannot be saved.
func flowFilterEmptyFits(item *storage.WorkflowCriteriaItem, class flowFilterClass, operator string, fixed bool, frame *flowFrame) bool {
	kind := ""
	if frame != nil {
		if variable, declared := frame.variables[flowFrameKey(strings.TrimSpace(item.UnreadReference+item.SourceField))]; declared {
			kind = strings.ToLower(strings.TrimSpace(variable.DataType))
		}
	}
	if operator == "null" {
		return !fixed && (kind == "" || kind == "boolean")
	}
	switch class {
	case flowClassText, flowClassPicklist, flowClassMulti, flowClassID:
		return true
	case flowClassNumber:
		return !fixed && (kind == "" || kind == "number" || kind == "currency")
	case flowClassDay, flowClassMoment:
		return !fixed && (kind == "" || kind == "date" || kind == "datetime")
	case flowClassCheckbox:
		return !fixed && (kind == "" || kind == "boolean")
	}
	return !fixed && kind == ""
}

// flowFilterIsNull answers Is Null. A Boolean that was never set stands for false in a
// query, and fits nothing in memory. A query takes only a checked box for filled, and in
// memory every box is filled (empty-matrix B, letters-ijk I_Box_Null_*).
func flowFilterIsNull(query bool, class flowFilterClass, stored, value storage.Value, blank, empty bool) flowAnswer {
	wanted := strings.ToLower(strings.TrimSpace(flowFilterText(value)))
	if class == flowClassNone && !blank || !empty && wanted != "true" && wanted != "false" {
		return flowFails
	}
	if empty && !query {
		return flowNo
	}
	if class == flowClassCheckbox {
		blank = false
		if query && !(stored.Kind == storage.ValueBoolean && stored.Boolean) {
			return flowNo
		}
	}
	return flowAnswerOf(blank == (wanted == "true"))
}

// flowFilterNumber compares numbers exactly. exact is false for a formula whose result
// compares otherwise at the decimal places of its field: no row says which one a query takes.
func flowFilterNumber(operator string, field storage.Field, stored, value storage.Value, fixed, blank bool) (fits, known, exact bool) {
	if fixed {
		value = storage.DecimalValue(strings.TrimSpace(value.String))
	}
	right, ok := flowTypeMatrixNumber(value)
	if !ok || blank {
		return false, ok, true
	}
	left, ok := flowTypeMatrixNumber(stored)
	if !ok {
		return false, false, true
	}
	fits, exact = flowOrderHolds(operator, left.Cmp(right)), true
	if strings.TrimSpace(field.Formula) != "" && field.Scale >= 0 && field.Scale <= 18 && (field.ScaleSpecified || field.Scale > 0) {
		if rounded, read := new(big.Rat).SetString(left.FloatString(field.Scale)); read {
			exact = flowOrderHolds(operator, rounded.Cmp(right)) == fits
		}
	}
	return fits, true, exact
}

// flowFilterMoment compares days and times. In a query a date against a date and time
// field is 00:00 GMT of that day, and a date and time against a date field its day in GMT.
// In memory a date is always 00:00 GMT of its day (record-holds).
func flowFilterMoment(operator string, class flowFilterClass, query bool, stored, value storage.Value, blank bool) (fits, known bool) {
	right, ok := flowFilterTime(value)
	if !ok || blank {
		return false, ok
	}
	left, ok := flowFilterTime(stored)
	if query && class == flowClassDay {
		left, right = left.Truncate(24*time.Hour), right.Truncate(24*time.Hour)
	}
	return ok && flowOrderHolds(operator, left.Compare(right)), ok
}

func flowFilterClock(operator string, stored, value storage.Value, blank bool) (fits, known bool) {
	read := func(value storage.Value) (time.Time, bool) {
		text := strings.TrimSuffix(strings.TrimSpace(flowFilterText(value)), "Z")
		at, err := time.Parse("15:04:05.999", text)
		return at, err == nil
	}
	right, ok := read(value)
	if !ok || blank {
		return false, ok
	}
	left, ok := read(stored)
	return ok && flowOrderHolds(operator, left.Compare(right)), ok
}

// flowFilterID compares an Id or a lookup. A query takes 15 and 18 characters for the same
// Id and fails for a text that is none. In memory both are texts, of 18 characters for a
// field and of 15 for $User.Id (record-holds, letters-ijk I_Look_* and I_Id_*).
func (e *Engine) flowFilterID(item *storage.WorkflowCriteriaItem, query bool, operator, name string, definition storage.ObjectDefinition, stored, value storage.Value, blank bool) flowAnswer {
	if value.Kind == storage.ValueString {
		value.String = strings.TrimSpace(value.String)
	} else if value.Kind != storage.ValueID {
		return flowFails
	}
	if query {
		if storage.ValidateID(idFromStorageValue(value)) != nil {
			return flowFails
		}
		return flowAnswerOf((!blank && e.flowLookupIDValuesEqual(definition, name, stored, value)) == (operator == "="))
	}
	left, right := storage.ID18(string(idFromStorageValue(stored))), string(idFromStorageValue(value))
	switch {
	case item.Guard().Route&flowFilterUserID != 0 && len(right) > 15:
		right = right[:15]
	case value.Kind == storage.ValueID:
		right = storage.ID18(right)
	}
	if blank {
		return flowAnswerOf(operator == "!=")
	}
	if item.Guard().Route&flowFilterCalculated != 0 && left != right && left == storage.ID18(right) {
		return flowOpen // No row says how many characters a formula gives an Id here.
	}
	fits := flowTextHolds(operator, left, right)
	if fits != flowTextHolds(operator, strings.ToLower(left), strings.ToLower(right)) {
		return flowOpen // No row says whether the case of a letter counts in an Id.
	}
	return flowAnswerOf(fits)
}

// flowTextHolds compares two texts as they are.
func flowTextHolds(operator, stored, value string) bool {
	switch operator {
	case "=":
		return stored == value
	case "!=":
		return stored != value
	case "contains":
		return strings.Contains(stored, value)
	case "starts":
		return strings.HasPrefix(stored, value)
	}
	return strings.HasSuffix(stored, value)
}

// flowFilterSet compares a multi-select picklist: Equal To the set, in any order, and
// Contains the values that stand side by side (more-types Mul_*).
func flowFilterSet(operator string, field storage.Field, stored, value storage.Value, blank bool) flowAnswer {
	if value.Kind != storage.ValueString {
		return flowFails
	}
	parts := func(text string) []string {
		return strings.Split(strings.ToLower(text), ";")
	}
	held := parts(strings.Join(flowPicklistOrder(field, flowFilterText(stored)), ";"))
	wanted := parts(strings.Join(strings.FieldsFunc(value.String, func(r rune) bool { return r == ';' }), ";"))
	if operator == "contains" {
		if blank {
			return flowNo
		}
		whole := strings.Contains(";"+strings.Join(held, ";")+";", ";"+strings.Join(wanted, ";")+";")
		if !whole && strings.Contains(strings.Join(held, ";"), strings.Join(wanted, ";")) {
			return flowOpen // A part of a value has no row.
		}
		return flowAnswerOf(whole)
	}
	slices.Sort(held)
	slices.Sort(wanted)
	return flowAnswerOf(slices.Equal(slices.Compact(held), slices.Compact(wanted)) == (operator == "="))
}

// flowFilterWords compares text and picklists. A number never equals a text, but a fixed
// one stands for its digits. Contains, Starts With and Ends With have to fit both the
// value and the label of a picklist.
func flowFilterWords(query bool, operator string, class flowFilterClass, field storage.Field, stored, value storage.Value, fixed, blank bool) flowAnswer {
	switch value.Kind {
	case storage.ValueString:
	case storage.ValueInteger, storage.ValueDecimal:
		return flowAnswerOf(operator == "!=") // checkbox-places N numDec and numInt.
	case storage.ValueID:
		value = storage.StringValue(storage.ID18(string(value.ID)))
	default:
		return flowFails
	}
	if blank {
		return flowAnswerOf(operator == "!=")
	}
	text, wanted := flowFilterText(stored), strings.TrimSpace(value.String)
	folded := flowTextHolds(operator, strings.ToLower(text), strings.ToLower(wanted))
	if field.CaseSensitive && folded != flowTextHolds(operator, text, wanted) {
		return flowOpen
	}
	if class == flowClassPicklist && operator != "=" && operator != "!=" {
		if label := flowPicklistLabel(field, text); !strings.EqualFold(label, text) {
			labelled := flowLabelFits(operator, strings.ToLower(label), strings.ToLower(wanted))
			if !query && labelled != folded {
				return flowOpen
			}
			folded = folded && labelled
		}
	}
	return flowAnswerOf(folded)
}

// flowLabelFits is the first step of Contains, Starts With and Ends With on a picklist: a
// query with LIKE on the label, in which % and _ of the value are wildcards. The second
// step compares the value literally (ANSWERS.md, Two steps, and Pck_Contains_get_N rec %).
func flowLabelFits(operator, label, wanted string) bool {
	pattern := regexp.QuoteMeta(wanted)
	pattern = strings.ReplaceAll(strings.ReplaceAll(pattern, "%", ".*"), "_", ".")
	if operator != "ends" {
		pattern += ".*"
	}
	if operator != "starts" {
		pattern = ".*" + pattern
	}
	fits, err := regexp.MatchString("(?s)^"+pattern+"$", label)
	return err == nil && fits
}

// flowPicklistOrder gives the values of a multi-select picklist in the order of its
// entries, as a record holds them. A value without an entry goes last.
func flowPicklistOrder(field storage.Field, text string) []string {
	place := func(value string) int {
		for i := range field.PicklistValues {
			if strings.EqualFold(field.PicklistValues[i].Value, value) {
				return i
			}
		}
		return len(field.PicklistValues)
	}
	var out []string
	for _, part := range strings.Split(text, ";") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	slices.SortStableFunc(out, func(a, b string) int { return place(a) - place(b) })
	return out
}

// flowPicklistLabel is the label of a value of a picklist. A value without an entry stands
// for its label (picklist-like).
func flowPicklistLabel(field storage.Field, value string) string {
	for i := range field.PicklistValues {
		if entry := &field.PicklistValues[i]; strings.EqualFold(entry.Value, value) && entry.Label != "" {
			return entry.Label
		}
	}
	return value
}

// flowFiltersHold puts the answers of the filters of an element together. Without a logic
// all must hold. An answer that Glade lacks counts only where the others leave it open.
func (e *Engine) flowFiltersHold(logic string, items []storage.WorkflowCriteriaItem, query bool, record storage.Record, target storage.ObjectDefinition, source storage.Record, sourceDefinition storage.ObjectDefinition, frame *flowFrame) (matches, ok bool) {
	if len(items) == 0 {
		return true, true
	}
	if query {
		if e.flowFiltersReadStatusFlag(items, target) {
			record = storage.WithStatusFlags(e.Org, record)
		}
	} else if e.flowFiltersReadStatusFlag(items, target) {
		// Before the save of a case or a task the flag is that of the stored record.
		record = e.flowStatusFlagsAt(record, frame != nil && frame.beforeSave)
	}
	and, or := flowFilterLogicIsAnd(logic), strings.EqualFold(strings.TrimSpace(logic), "or")
	open := false
	var least, most []bool
	for i := range items {
		answer := e.flowFilterAnswer(&items[i], query, record, target, source, sourceDefinition, frame)
		switch {
		case answer == flowFails:
			return false, false
		case and && answer == flowNo:
			return false, true
		case or && answer == flowYes:
			return true, true
		case answer == flowOpen:
			open = true
		}
		if !and && !or {
			least, most = append(least, answer == flowYes), append(most, answer != flowNo)
		}
	}
	if and || or {
		return and && !open, !open
	}
	sure, valid := evaluateLookupFilterLogic(logic, least)
	if sure || !valid || !open {
		return sure, valid
	}
	possible, _ := evaluateLookupFilterLogic(logic, most)
	return false, !possible
}

// flowFiltersReadStatusFlag reports filters on IsClosed or IsWon, or on a calculated field
// of an object with such a flag: its formula can read the flag, also through another one.
func (e *Engine) flowFiltersReadStatusFlag(items []storage.WorkflowCriteriaItem, target storage.ObjectDefinition) bool {
	flagged := target.APIName == "Case" || target.APIName == "Task" || target.APIName == "Opportunity"
	return slices.ContainsFunc(items, func(item storage.WorkflowCriteriaItem) bool {
		if storage.StatusFlagNamed(item.Field) {
			return true
		}
		if !flagged {
			return false
		}
		name, ok := storage.ResolveFieldName(target, e.Org.Namespace, strings.TrimSpace(item.Field))
		return ok && strings.TrimSpace(target.Fields[name].Formula) != ""
	})
}

// flowFilterLogicIsAnd reports the logic in which every filter must hold.
func flowFilterLogicIsAnd(logic string) bool {
	logic = strings.TrimSpace(logic)
	return logic == "" || strings.EqualFold(logic, "and")
}

// flowFilterTargetValue reads the filtered field of a record. It also finds a value that
// is stored under the short name of a field of a package, or in another letter case. It
// does not take the value of another field that the object declares.
func flowFilterTargetValue(record storage.Record, definition storage.ObjectDefinition, field string) (storage.Value, bool) {
	value, ok := flowStoredFieldValue(record, definition, field)
	if ok || record.HasExplicitNull(field) {
		return value, ok
	}
	if value, ok = record.GetField(field); ok {
		return value, true
	}
	stripped := storage.StripAnyNamespaceToken(field)
	for candidate, value := range record.Fields {
		if !strings.EqualFold(storage.StripAnyNamespaceToken(candidate), stripped) {
			continue
		}
		if storage.HasExactFieldName(definition, candidate) && !strings.EqualFold(candidate, field) {
			continue // A field of its own, of the project or of a package, with the same short name.
		}
		return value, true
	}
	return storage.Value{}, false
}
