package dml

import (
	"math/big"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// A filter of Get, Update or Delete Records, or of an update of $Record, is answered by
// one of two comparisons. flowFilterGuard decides which, once for each element, before
// the element reads a record:
//
//   - A combination of element, type of the filtered field, operator and kind of value
//     that flowFilterProven lists is compared as the captured rows of Salesforce say.
//   - Every other one is compared as release 0.5.4 compared it (flow_filter_054.go), so
//     that no flow finds a record that it did not find before without a row. An update
//     of $Record had no condition then: such a condition holds.
//
// One exception: 0.5.4 took a value that it could not read, and a calculated field
// without a stored value, for empty. A record that it finds only through that fails the
// element. An element that finds no such record goes on as before.

// flowFilterProof is one line of flowFilterProven.
type flowFilterProof struct {
	element  string // Get, Update, Delete or $Record.
	field    string // The type of the filtered field, as flowFilterFieldType names it.
	operator string // EqualTo, NotEqualTo, GreaterThan, ..., IsNull.
	value    string // literal, filled (a value that is read) or empty (a read value that is empty).
	capture  string // The captured rows.
	versions string // The API versions of the flows of these rows: 62.0, and 50.0 and 68.0 where measured.
}

const (
	// flowRouteProven: the comparison of this release answers.
	flowRouteProven uint8 = 1 << iota
	// flowRoute054: the comparison of 0.5.4 answers.
	flowRoute054
	// flowRouteValue: 0.5.4 may have taken the value for empty, and it is not known to be.
	flowRouteValue
	// flowRouteCalculated: the filtered field is calculated, and 0.5.4 took it for empty
	// in a record that stores no value of it.
	flowRouteCalculated

	flowRouteTaints = flowRouteValue | flowRouteCalculated
)

var flowFilterProvenSet = func() map[flowFilterProof]bool {
	set := make(map[flowFilterProof]bool, len(flowFilterProven))
	for _, proof := range flowFilterProven {
		proof.capture, proof.versions = "", ""
		set[proof] = true
	}
	return set
}()

// flowFilterProvenLater holds the lines that have no rows of a flow of API version
// 50.0: their rows were captured with flows of 62.0.
var flowFilterProvenLater = func() map[flowFilterProof]bool {
	set := make(map[flowFilterProof]bool)
	for _, proof := range flowFilterProven {
		old := strings.Contains(proof.versions, "50.0")
		proof.capture, proof.versions = "", ""
		if !old {
			set[proof] = true
		}
	}
	return set
}()

// flowFilterProvenFor reports that the rows of a line hold for the API version of the
// flow. A line without rows of 50.0 does not answer for a flow older than 62.0. A time field
// against a value that is read has another answer from 68.0 on
// (flow-filter-operators/empty-matrix/run2-68). A flow without a version is taken as
// 62.0.
func flowFilterProvenFor(proof flowFilterProof, frame *flowFrame) bool {
	if frame == nil || strings.TrimSpace(frame.apiVersion) == "" {
		return true
	}
	version, err := strconv.ParseFloat(strings.TrimSpace(frame.apiVersion), 64)
	if err != nil {
		return false
	}
	if proof.field == "Time" && proof.value != "literal" && version >= 68 {
		return false
	}
	return version >= 62 || !flowFilterProvenLater[proof]
}

var flowFilterOperators = map[string]string{
	"": "EqualTo", "equals": "EqualTo", "notequal": "NotEqualTo", "greaterthan": "GreaterThan", "greaterthanorequalto": "GreaterThanOrEqualTo",
	"lessthan": "LessThan", "lessthanorequalto": "LessThanOrEqualTo", "contains": "Contains", "startswith": "StartsWith",
	"endswith": "EndsWith", "isnull": "IsNull",
}

// flowFilterFieldType names the type of a filtered field as the list does. The name of a
// record that is no auto-number is a text. It is empty
// for a field that is never on the list: a calculated field, an encrypted one, a part of
// a compound field, and a text that tells upper from lower case.
func flowFilterFieldType(name string, field storage.Field) string {
	if isCalculatedOrSummaryField(field) || strings.TrimSpace(field.Formula) != "" || field.Encrypted || field.CompoundFieldName != "" || field.CaseSensitive {
		return ""
	}
	display := strings.ToUpper(field.DisplayType)
	switch {
	case name == "Id":
		return "Id"
	case field.AutoNumber:
		return "AutoNumber"
	}
	switch field.Type {
	case storage.FieldID:
		return "Id"
	case storage.FieldReference:
		return "Lookup"
	case storage.FieldBoolean:
		return "Checkbox"
	case storage.FieldPicklist:
		return "Picklist"
	case storage.FieldMultiPicklist:
		return "MultiPicklist"
	case storage.FieldDate:
		return "Date"
	case storage.FieldDateTime:
		return "DateTime"
	case storage.FieldTime:
		return "Time"
	case storage.FieldInteger, storage.FieldDecimal:
		switch display {
		case "CURRENCY":
			return "Currency"
		case "PERCENT":
			return "Percent"
		case "", "DOUBLE", "INTEGER", "DECIMAL":
			return "Number"
		}
	case storage.FieldString:
		switch display {
		case "", "STRING", "TEXT":
			return "Text"
		case "EMAIL":
			return "Email"
		case "PHONE":
			return "Phone"
		case "URL":
			return "Url"
		case "TEXTAREA":
			if field.LongTextArea {
				return "LongText"
			}
			return "TextArea"
		}
	}
	return ""
}

// flowFilterValueFits reports a value that is read in the kind that the rows of a field
// type were captured with: a text for a text, a number for a number. A number or a date
// in a comparison of text has no row, nor has a text against a number. An Id is compared
// with an Id of 15 or 18 characters.
func flowFilterValueFits(field, operator string, value storage.Value) bool {
	kind := value.Kind
	if operator == "IsNull" {
		return kind == storage.ValueBoolean
	}
	switch field {
	case "Text", "TextArea", "LongText", "Email", "Phone", "Url", "Name", "AutoNumber", "Picklist", "MultiPicklist":
		return kind == storage.ValueString
	case "Number", "Currency", "Percent":
		return kind == storage.ValueInteger || kind == storage.ValueDecimal
	case "Date", "DateTime":
		return kind == storage.ValueDate || kind == storage.ValueDateTime
	case "Checkbox":
		return kind == storage.ValueBoolean
	case "Id", "Lookup":
		if operator == "EqualTo" || operator == "NotEqualTo" {
			// A text that is no Id fails the element in Salesforce.
			return (kind == storage.ValueID || kind == storage.ValueString) && storage.ValidateID(idFromStorageValue(value)) == nil
		}
		return kind == storage.ValueID || kind == storage.ValueString
	}
	return false
}

// flowFilterLiteralFits reports a fixed value in the form that the rows of a field type
// were captured with: a number for a number, a date for a date, true or false for a
// checkbox and for Is Null, an Id for an Id. Salesforce does not save a flow with a text
// there, or fails the element.
func flowFilterLiteralFits(field, operator, text string) bool {
	boolean := strings.EqualFold(text, "true") || strings.EqualFold(text, "false")
	if operator == "IsNull" {
		return boolean
	}
	switch field {
	case "Number", "Currency", "Percent":
		_, number := new(big.Rat).SetString(text)
		return number
	case "Date", "DateTime":
		// A date with a date, a time with a time: the other way fails in Salesforce for
		// a flow of version 50.0.
		_, date := flowFilterTime(storage.StringValue(text))
		return date && formulaDateTextIncludesTime(strings.TrimSpace(text)) == (field == "DateTime")
	case "Checkbox":
		return boolean
	case "Time":
		return false
	case "Id", "Lookup":
		if operator == "EqualTo" || operator == "NotEqualTo" {
			return storage.ValidateID(storage.ID(strings.TrimSpace(text))) == nil
		}
	}
	if operator != "EqualTo" && operator != "NotEqualTo" {
		return true
	}
	// An empty text finds the empty fields in Salesforce, and a number finds its text
	// in another form (9.0 finds 9). Neither is compared here.
	_, number := new(big.Rat).SetString(text)
	return text != "" && !number
}

// flowFilterTextLike reports the field types whose rows have an unset variable of another
// kind (flow-filter-operators/empty-matrix/run2 C_Txt_*, C_Mail_* and C_Pick_*).
func flowFilterTextLike(field string) bool {
	switch field {
	case "Text", "Email", "Picklist":
		return true
	}
	return false
}

// flowFilterKindFits is flowFilterValueFits for the kind of a variable without a value.
func flowFilterKindFits(field, operator string, kind storage.ValueKind) bool {
	if operator == "IsNull" {
		return kind == storage.ValueBoolean
	}
	switch field {
	case "Number", "Currency", "Percent":
		return kind == storage.ValueDecimal
	case "Date", "DateTime":
		return kind == storage.ValueDate || kind == storage.ValueDateTime
	case "Checkbox":
		return kind == storage.ValueBoolean
	case "Text", "TextArea", "LongText", "Email", "Phone", "Url", "AutoNumber", "Picklist", "MultiPicklist", "Id", "Lookup":
		return kind == storage.ValueString
	}
	return false
}

// flowFilterValueUnproven reports a reference whose value has no row, whatever it holds:
//
//   - a name that is both a variable of the flow and a field of the record that starts
//     it. The flow may mean the field, and the interview holds the variable.
//   - a calculated field of a record that Get Records found, or of a record variable.
//     Get Records calculates such a field in its own way, which differs from what a
//     query answers for a percent and for an empty number.
//   - such a field of a parent of that record.
func (e *Engine) flowFilterValueUnproven(item storage.WorkflowCriteriaItem, source storage.ObjectDefinition, frame *flowFrame) bool {
	reference := strings.TrimSpace(item.UnreadReference + item.SourceField)
	if frame == nil || reference == "" {
		return false
	}
	root, rest, dotted := strings.Cut(reference, ".")
	if !dotted {
		if _, variable := frame.variables[flowFrameKey(reference)]; variable {
			_, field := storage.ResolveFieldName(source, e.Org.Namespace, reference)
			return field
		}
		return false
	}
	if strings.HasPrefix(root, "$") {
		return false // The record that starts the flow: its fields are read as a query answers them.
	}
	var definition storage.ObjectDefinition
	if output, found := frame.lookupOutputs[flowFrameKey(root)]; found {
		definition = output.definition
	} else if held, found := frame.records[flowFrameKey(root)]; found {
		name, known := storage.ResolveObjectName(*e.Org, held.Object)
		if !known {
			return false // No object, so no calculated field: only its system values are read.
		}
		definition = e.Org.Objects[name].Definition
	} else {
		return false
	}
	return e.flowFilterPathCalculated(strings.Split(rest, "."), definition)
}

// flowFilterPathCalculated reports a path over lookups that ends in a calculated field,
// for any of the objects that a lookup on the way can point to.
func (e *Engine) flowFilterPathCalculated(path []string, definition storage.ObjectDefinition) bool {
	if len(path) > 1 {
		lookup, found := relationshipLookupField(definition, e.Org.Namespace, path[0])
		if !found {
			return false
		}
		for _, parent := range lookup.ReferenceTo {
			if name, known := storage.ResolveObjectName(*e.Org, parent); known && e.flowFilterPathCalculated(path[1:], e.Org.Objects[name].Definition) {
				return true
			}
		}
		return false
	}
	name, ok := storage.ResolveFieldName(definition, e.Org.Namespace, path[0])
	if !ok {
		return false
	}
	field := definition.Fields[name]
	return isCalculatedOrSummaryField(field) || strings.TrimSpace(field.Formula) != ""
}

// flowFilterValueCalculated reports a reference to a calculated field of the record that
// starts the flow.
func (e *Engine) flowFilterValueCalculated(item storage.WorkflowCriteriaItem, source storage.ObjectDefinition) bool {
	reference := strings.TrimSpace(item.UnreadReference + item.SourceField)
	if len(reference) > 8 && strings.EqualFold(reference[:8], "$Record.") {
		reference = reference[8:]
	}
	name, ok := storage.ResolveFieldName(source, e.Org.Namespace, reference)
	if !ok {
		return false
	}
	field := source.Fields[name]
	return isCalculatedOrSummaryField(field) || strings.TrimSpace(field.Formula) != ""
}

// flowFilterValueDistrusted looks at a field of $Record that a filter names as its
// value. distrusted: a checkbox of a standard object that Glade never sets. number: a
// formula field that treats a blank as a blank.
func (e *Engine) flowFilterValueDistrusted(item storage.WorkflowCriteriaItem, source storage.ObjectDefinition) (distrusted, number bool) {
	reference := strings.TrimSpace(item.UnreadReference + item.SourceField)
	if len(reference) > 8 && strings.EqualFold(reference[:8], "$Record.") {
		reference = reference[8:]
	}
	name, ok := storage.ResolveFieldName(source, e.Org.Namespace, reference)
	if !ok {
		return false, false
	}
	field := source.Fields[name]
	calculated := strings.TrimSpace(field.Formula) != "" && strings.EqualFold(strings.TrimSpace(field.FormulaTreatBlanksAs), "BlankAsBlank")
	return checkboxAnswersAsBefore(source, name), calculated
}

// flowFilterVariableKind is the kind of value of the variable that a filter names, and
// empty for another reference.
func flowFilterVariableKind(item storage.WorkflowCriteriaItem, frame *flowFrame) storage.ValueKind {
	if frame == nil {
		return ""
	}
	variable, declared := frame.variables[flowFrameKey(strings.TrimSpace(item.UnreadReference+item.SourceField))]
	if !declared {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(variable.DataType)) {
	case "string":
		return storage.ValueString
	case "number", "currency":
		return storage.ValueDecimal
	case "boolean":
		return storage.ValueBoolean
	case "date":
		return storage.ValueDate
	case "datetime":
		return storage.ValueDateTime
	}
	return storage.ValueBlob // No kind that a field of the list takes.
}

// flowFilterGuard decides the comparison for one filter of an element: Get, Update,
// Delete or $Record. definition is the object of the filtered field. literal is set for a fixed value, and read is what the
// filter's reference stands for otherwise.
func (e *Engine) flowFilterGuard(element, flow string, definition storage.ObjectDefinition, item storage.WorkflowCriteriaItem, literal bool, read flowRead, source storage.ObjectDefinition, frame *flowFrame) storage.FilterGuard {
	guard := storage.FilterGuard{Route: flowRoute054, Flow: flow}
	// A text without a letter is an empty value, as 0.5.4 took it.
	blank := read.state == flowNull || read.state == flowKnown && read.value.Kind == storage.ValueString && read.value.String == ""
	if !literal && !blank {
		guard.Route |= flowRouteValue
		if read.state == flowUnread {
			guard.Unread = read.what()
		}
	}
	name, ok := storage.ResolveFieldName(definition, e.Org.Namespace, strings.TrimSpace(item.Field))
	if !ok || name == "" {
		return guard
	}
	field := definition.Fields[name]
	if isCalculatedOrSummaryField(field) || strings.TrimSpace(field.Formula) != "" {
		guard.Route |= flowRouteCalculated
		return guard
	}
	if !literal && (!item.Certain || e.flowFilterValueUnproven(item, source, frame)) {
		return guard // The origin of the value is not certain.
	}
	if literal && strings.Contains(item.Value, "{!") {
		return guard // A text with a merge field is no fixed value.
	}
	if !literal {
		switch distrusted, number := e.flowFilterValueDistrusted(item, source); {
		case distrusted:
			return guard // A checkbox of $Record that Glade never sets.
		case number && (blank || read.state == flowKnown && (read.value.Kind == storage.ValueInteger || read.value.Kind == storage.ValueDecimal)):
			// A formula of $Record that keeps a blank blank: Glade calculates a number
			// from an empty field where Salesforce gives none. 0.5.4 answers. It took
			// the value for empty, so a record that it finds only through that fails
			// the element, and an element that finds none goes on.
			return guard
		}
	}
	if checkboxAnswersAsBefore(definition, name) {
		return guard // A checkbox that Salesforce calculates and Glade never sets.
	}
	proof := flowFilterProof{element: element, field: flowFilterFieldType(name, field), value: "literal"}
	proof.operator = flowFilterOperators[strings.ToLower(strings.TrimSpace(item.Operation))]
	switch {
	case literal:
		if !flowFilterLiteralFits(proof.field, proof.operator, trimFormulaLiteral(item.Value)) {
			return guard
		}
	case blank:
		proof.value = "empty"
		// A variable of another kind than the field: Salesforce does not save such a
		// flow for a number, a date or a checkbox, and a text has rows for it.
		if kind := flowFilterVariableKind(item, frame); kind != "" && (proof.operator == "IsNull" || !flowFilterTextLike(proof.field)) && !flowFilterKindFits(proof.field, proof.operator, kind) {
			return guard
		}
	case read.state == flowKnown && read.value.Kind != storage.ValueList:
		proof.value = "filled"
		if !flowFilterValueFits(proof.field, proof.operator, read.value) {
			return guard
		}
		if (proof.field == "Id" || proof.field == "Lookup") && e.flowFilterValueCalculated(item, source) {
			return guard // An Id that a formula of $Record gives has no row.
		}
	default:
		return guard
	}
	if item.Related || proof.field == "" || proof.operator == "" || !flowFilterProvenSet[proof] || !flowFilterProvenFor(proof, frame) {
		return guard
	}
	guard.Route |= flowRouteProven
	return guard
}

// flowFilterChosen is the guard of a filter as the element uses it. flowFilterGuard gives
// both: the route of 0.5.4 with what that comparison took for empty, and whether the
// combination is on the list. Only one of the two comparisons answers.
func flowFilterChosen(guard storage.FilterGuard, listed bool) storage.FilterGuard {
	if listed && guard.Route&flowRouteProven != 0 {
		return storage.FilterGuard{Route: flowRouteProven}
	}
	guard.Route &^= flowRouteProven
	return guard
}

// flowFilterLogicIsAnd reports the logic in which every filter must hold.
func flowFilterLogicIsAnd(logic string) bool {
	logic = strings.TrimSpace(logic)
	return logic == "" || strings.EqualFold(logic, "and")
}

// flowFilterGuarded is a filter with its guard. An element decides the guard before it
// reads a record (flowBindFilters). For a filter that comes without one it is decided
// here, for each record.
func (e *Engine) flowFilterGuarded(element string, criterion *storage.WorkflowCriteriaItem, target storage.ObjectDefinition, source storage.Record, sourceDefinition storage.ObjectDefinition, frame *flowFrame) *storage.WorkflowCriteriaItem {
	if criterion.Guard().Route != 0 || criterion.Formula != "" {
		return criterion
	}
	item := *criterion
	literal := item.UnreadReference == "" && strings.TrimSpace(item.SourceField) == ""
	var read flowRead
	if !literal {
		read = e.flowReadReference(item.UnreadReference, item.SourceField, source, sourceDefinition, frame, false)
	}
	item.SetGuard(flowFilterChosen(e.flowFilterGuard(element, "", target, item, literal, read, sourceDefinition, frame), true))
	return &item
}

// flowFilterTargetValue reads the filtered field of a record for a listed comparison. It
// also finds a value that is stored under the short name of a field of a package, or in
// another letter case, as the reader of 0.5.4 did. It does not take the value of
// another field that the object declares.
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

// flowFilterTargetRecord is the record that the comparison of a fixed value reads for a
// listed filter. That comparison looks for the field under every spelling. Where the
// record has no value under the exact name, it gets a record that holds only what
// flowFilterTargetValue finds, so that it cannot take another declared field.
func flowFilterTargetRecord(record storage.Record, definition storage.ObjectDefinition, namespace, field string) storage.Record {
	name, ok := storage.ResolveFieldName(definition, namespace, strings.TrimSpace(field))
	if !ok || name == "" || name == "Id" {
		return record
	}
	if _, exact := record.Fields[name]; exact || record.ExplicitNulls[name] {
		return record
	}
	only := storage.Record{Object: record.Object, ID: record.ID, System: record.System}
	if value, found := flowFilterTargetValue(record, definition, name); found {
		only.Fields = map[string]storage.Value{name: value}
	} else if record.HasExplicitNull(name) {
		only.ExplicitNulls = map[string]bool{name: true}
	}
	return only
}

// flowFilterTainted reports a record that the comparison of 0.5.4 has just found only
// because it took something for empty that is not known to be: the value of the filter
// (blank says that it compared with an empty one), or a calculated field of which the
// record stores no value. The caller fails the element for it.
func (e *Engine) flowFilterTainted(item *storage.WorkflowCriteriaItem, blank bool, record storage.Record, definition storage.ObjectDefinition) bool {
	route := item.Guard().Route
	if route&flowRouteCalculated != 0 {
		name, _ := storage.ResolveFieldName(definition, e.Org.Namespace, strings.TrimSpace(item.Field))
		if _, stored := flowStoredFieldValue(record, definition, name); !stored && !record.HasExplicitNull(name) {
			e.flowRefusedBy = flowRouteCalculated
			return true
		}
	}
	if route&flowRouteValue != 0 && blank {
		e.flowRefusedBy = flowRouteValue
		return true
	}
	return false
}

// flowFilterRefuse keeps the filter through which a record was found by a value that
// the engine does not have, for the error of the element.
func (e *Engine) flowFilterRefuse(item *storage.WorkflowCriteriaItem) {
	e.flowRefused = item.Guard()
	e.flowRefusedField = strings.TrimSpace(item.Field)
	e.flowRefusedValue = strings.TrimSpace(item.UnreadReference + item.SourceField)
}

// flowFilterFailure is the error of an element whose filter cannot be compared. For a
// record that 0.5.4 found only through a value that it could not read it is the error
// of an unread value, and otherwise the one of unsupported criteria that is given.
func (e *Engine) flowFilterFailure(kind, name string, definition storage.ObjectDefinition, unsupported error) error {
	guard, by := e.flowRefused, e.flowRefusedBy
	e.flowRefused, e.flowRefusedBy = storage.FilterGuard{}, 0
	switch {
	case guard.Route&flowRouteTaints == 0:
		return unsupported
	case by == flowRouteCalculated:
		return unreadError(kind, name, guard.Flow, "filters by the calculated field", definition.APIName+"."+e.flowRefusedField)
	case guard.Unread != "":
		return unreadError(kind, name, guard.Flow, "filters by", guard.Unread)
	}
	return unreadError(kind, name, guard.Flow, "filters by", e.flowRefusedValue)
}
