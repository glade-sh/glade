package dml

import (
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/tzdata"
)

// A flow that puts a number, a date, a time or a checkbox into a text writes it as the
// running user reads it: "1,234.5", "January 5, 2026", "1/4/2026, 6:30 PM". flowText is
// the one place for it: an Assignment to a Text variable, Add to a text, and a value
// written to a text field all come here.
//
// NATIVE flow_variable_values/org.tsv textVar, direct, typedVar, textAdd, typedToText,
// formulaNumber, formulaDate, literalNumber, istest 62.0, user en_US.

// flowTextType is what the text depends on besides the value.
type flowTextType struct {
	kind string // number, currency, date, datetime, boolean; empty when it is not known
	// scale is the number of decimal places that a variable or a formula declares. A field
	// shows its value without trailing zeros.
	scale int
	fixed bool
}

// flowTextTypeOf says what a source is: a formula by its declared type, a variable, or a
// field of the record that started the flow or of a record that the flow holds.
func (e *Engine) flowTextTypeOf(reference, formulaType string, definition storage.ObjectDefinition, frame *flowFrame) flowTextType {
	if formulaType != "" {
		return flowDeclaredTextType(strings.Cut(formulaType, ":"))
	}
	reference = strings.TrimSpace(reference)
	if frame != nil {
		if variable, declared := frame.variables[flowFrameKey(reference)]; declared {
			return flowDeclaredTextType(variable.DataType, variable.Scale, true)
		}
	}
	name := reference
	if root, path, dotted := strings.Cut(reference, "."); dotted {
		name = path
		if !strings.EqualFold(root, "$Record") {
			if frame == nil {
				return flowTextType{}
			}
			if output, found := frame.lookupOutputs[flowFrameKey(root)]; found {
				definition = output.definition
			} else if object, known := storage.ResolveObjectName(*e.Org, frame.records[flowFrameKey(root)].Object); known {
				definition = e.Org.Objects[object].Definition
			} else {
				return flowTextType{}
			}
		}
	}
	field, ok := storage.ResolveFieldName(definition, e.Org.Namespace, name)
	if !ok {
		return flowTextType{}
	}
	switch definition.Fields[field].Type {
	case storage.FieldInteger, storage.FieldDecimal, storage.FieldSummary:
		return flowTextType{kind: "number"} // A currency field has no sign.
	case storage.FieldDate:
		return flowTextType{kind: "date"}
	case storage.FieldDateTime:
		return flowTextType{kind: "datetime"}
	case storage.FieldBoolean:
		return flowTextType{kind: "boolean"}
	}
	return flowTextType{}
}

func flowDeclaredTextType(dataType, scale string, _ bool) flowTextType {
	out := flowTextType{kind: strings.ToLower(strings.TrimSpace(dataType))}
	if places, err := strconv.Atoi(strings.TrimSpace(scale)); err == nil && places >= 0 {
		out.scale, out.fixed = places, true
	}
	return out
}

// flowText is the text of a value. ok is false for a user whose language has no captured
// form, and for a value that is no such type: the caller goes on as before.
func (e *Engine) flowText(value storage.Value, source flowTextType) (string, bool) {
	locale := flowUserLocale(e.Org, e.systemUserID())
	switch source.kind {
	case "boolean":
		if value.Kind == storage.ValueBoolean {
			return strconv.FormatBool(value.Boolean), true
		}
	case "number", "currency":
		plain := value.Decimal
		if value.Kind == storage.ValueInteger {
			plain = strconv.FormatInt(value.Integer, 10)
		} else if value.Kind != storage.ValueDecimal {
			return "", false
		}
		number, ok := new(big.Rat).SetString(strings.TrimSpace(plain))
		if _, captured := flowMergeLocales[locale]; !ok || !captured {
			return "", false
		}
		if source.fixed {
			plain = number.FloatString(source.scale)
		} else {
			places, exact := number.FloatPrec()
			if !exact {
				return "", false
			}
			plain = number.FloatString(places)
		}
		if source.kind == "currency" {
			if locale != "en_US" {
				return "", false
			}
			if digits, negative := strings.CutPrefix(plain, "-"); negative {
				return "-$" + flowNumberText(digits, locale), true
			}
			return "$" + flowNumberText(plain, locale), true
		}
		return flowNumberText(plain, locale), true
	case "date":
		if _, captured := flowMergeLocales[locale]; !captured || value.Kind != storage.ValueDate {
			return "", false
		}
		if day, err := time.Parse("2006-01-02", value.String); err == nil {
			return flowDateText(day, locale), true
		}
	case "datetime":
		if locale != "en_US" || value.Kind != storage.ValueDateTime {
			return "", false
		}
		at, err := time.Parse(time.RFC3339Nano, value.String)
		if err != nil {
			return "", false
		}
		_, user, _ := storage.LookupRecordByID(e.Org.Objects["User"].Records, e.systemUserID())
		zoneName, _ := sourceRecordFieldValue(user, "TimeZoneSidKey")
		if zone, err := tzdata.Load(zoneName.String); err == nil && zoneName.String != "" {
			return at.In(zone).Format("1/2/2006, 3:04 PM"), true
		}
	}
	return "", false
}

// flowTextValue turns the value of a source into the text that a Text variable or a text
// field takes. A text stays, and an empty checkbox is "false".
func (e *Engine) flowTextValue(value storage.Value, source flowTextType) storage.Value {
	switch value.Kind {
	case storage.ValueInteger, storage.ValueDecimal, storage.ValueDate, storage.ValueDateTime, storage.ValueBoolean:
		if text, ok := e.flowText(value, source); ok {
			return storage.StringValue(text)
		}
	case storage.ValueNull, "":
		if source.kind == "boolean" && !source.fixed && value.String == "" {
			return storage.StringValue("false")
		}
	}
	return value
}

// flowTextSource reads the source of an assignment to a text, also one that the other
// readers leave out.
func (e *Engine) flowTextSource(assignment storage.FlowAssignment, value storage.Value, ok bool, frame *flowFrame) (storage.Value, bool) {
	if e == nil || e.Org == nil || frame == nil || len(assignment.Merge) != 0 {
		return value, ok
	}
	record := frame.records[flowFrameKey("$Record")]
	var definition storage.ObjectDefinition
	if object, known := storage.ResolveObjectName(*e.Org, record.Object); known {
		definition = e.Org.Objects[object].Definition
	}
	source := e.flowTextTypeOf(assignment.SourceField, assignment.FormulaType, definition, frame)
	if source.kind == "" {
		return value, ok
	}
	if assignment.LiteralValue != "" && assignment.SourceField == "" && assignment.Formula == "" {
		return e.flowTextLiteral(assignment.LiteralValue, source, value), ok
	}
	if !ok && assignment.SourceField != "" {
		switch read := e.flowReadReference("", assignment.SourceField, record, definition, frame, false); read.state {
		case flowKnown:
			value, ok = read.value, true
		case flowNull:
			value, ok = storage.NullValue(), true
		}
	}
	if !ok {
		return value, false
	}
	if _, variable := frame.variables[flowFrameKey(assignment.SourceField)]; variable && value.Kind == storage.ValueNull {
		return value, true // A Boolean variable without a value is no text.
	}
	return e.flowTextValue(value, source), true
}

// flowTextLiteral writes a literal number without trailing zeros: 7.0 is "7".
func (e *Engine) flowTextLiteral(literal string, source flowTextType, value storage.Value) storage.Value {
	if source.kind == "number" {
		if text, ok := e.flowText(storage.DecimalValue(strings.TrimSpace(literal)), source); ok {
			return storage.StringValue(text)
		}
	}
	return value
}

// flowTextField reports a field that stores text.
func (e *Engine) flowTextField(object, field string) bool {
	name, ok := storage.ResolveObjectName(*e.Org, object)
	if !ok {
		return false
	}
	definition := e.Org.Objects[name].Definition
	resolved, ok := storage.ResolveFieldName(definition, e.Org.Namespace, field)
	return ok && definition.Fields[resolved].Type == storage.FieldString
}

// flowWrittenText is the text for a text field that a flow fills from a source of another
// type. An empty source leaves the field empty, a checkbox of a record gives its value.
func flowWrittenText(e *Engine, value storage.Value, reference, formulaType string, definition storage.ObjectDefinition, frame *flowFrame) storage.Value {
	source := e.flowTextTypeOf(reference, formulaType, definition, frame)
	if source.kind == "" {
		return value
	}
	if formulaType != "" {
		if value.Kind == storage.ValueNull || value.Kind == storage.ValueString && value.String == "" {
			return storage.NullValue() // TEXT of an empty value stores nothing.
		}
		value = flowTypedText(value, formulaType)
	}
	if frame != nil && value.Kind == storage.ValueNull {
		if _, variable := frame.variables[flowFrameKey(reference)]; variable {
			return value
		}
	}
	return e.flowTextValue(value, source)
}

// flowFormulaText is the result of a formula as a text field takes it.
func (e *Engine) flowFormulaText(field storage.Field, value storage.Value, update storage.WorkflowFieldUpdate, definition storage.ObjectDefinition, frame *flowFrame) storage.Value {
	if field.Type != storage.FieldString || update.FormulaType == "" || frame != nil && frame.processInterview {
		return value
	}
	return flowWrittenText(e, value, "", update.FormulaType, definition, frame)
}

// flowTypedText gives the result of a number, date or time formula its type back: a text
// field reads the result as plain text.
func flowTypedText(value storage.Value, formulaType string) storage.Value {
	if value.Kind != storage.ValueString {
		return value
	}
	dataType, _, _ := strings.Cut(formulaType, ":")
	switch strings.ToLower(strings.TrimSpace(dataType)) {
	case "number", "currency":
		return storage.DecimalValue(value.String)
	case "date":
		return storage.DateValue(value.String)
	case "datetime":
		return storage.DateTimeValue(value.String)
	}
	return value
}

// flowOwnFormulaValue is a formula that a flow writes into $Record and that reads a
// variable or the output of an element, which only the interview has.
func (e *Engine) flowOwnFormulaValue(update storage.WorkflowFieldUpdate, record *storage.Record, definition storage.ObjectDefinition, field storage.Field, frame *flowFrame) (storage.Value, bool) {
	if frame == nil || frame.processInterview || update.Formula == "" || flowReadsSave(update.Formula) ||
		!flowCoreFormulaUsesScalars(update.Formula, frame, update.FlowFrameFormula) && !flowFormulaUsesRecordVariables(update.Formula, frame) {
		return storage.Value{}, false
	}
	value, ok := e.evaluateFlowContextFormula(update.Formula, frame, e.flowReadFormulaRecord(frame, record, definition, update.Formula))
	if !ok || !flowValueFitsField(value, field) && field.Type != storage.FieldString {
		return storage.Value{}, false
	}
	if field.Type != storage.FieldString && (value.Kind == storage.ValueInteger || value.Kind == storage.ValueDecimal) {
		number := flowFormulaValue(value)
		if value.Kind == storage.ValueDecimal {
			number = formulaStorageValue(value)
		}
		value, _, ok = workflowLiteralValue(field, number.asString()) // With the decimal places of the field.
	}
	return value, ok
}
