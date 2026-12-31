package dml

import (
	"html"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// Flow's $User.Id is a 15-character String, unlike the Id projected by Get
// Records. Keep the observed representation at this Flow resource boundary.
func (e *Engine) flowCurrentUserID() (storage.Value, bool) {
	id := e.systemUserID()
	if storage.ValidateID(id) != nil {
		return storage.Value{}, false
	}
	return storage.StringValue(string(id)[:15]), true
}

func (e *Engine) flowCurrentDate(reference string, frame *flowFrame) (storage.Value, bool) {
	if frame != nil && frame.beforeSaveDecisions && strings.EqualFold(reference, "$Flow.CurrentDate") {
		return storage.DateValue(formulaToday(e.Org)), true
	}
	return storage.Value{}, false
}

func (e *Engine) flowContextFormulaValue(expression string, frame *flowFrame) (storage.Value, bool) {
	return e.flowContextFormulaValueWithCapturedBindings(expression, frame, false)
}

func (e *Engine) flowContextFormulaValueWithCapturedBindings(expression string, frame *flowFrame, captured bool) (storage.Value, bool) {
	if frame == nil {
		return storage.Value{}, false
	}
	record := flowFrameFormulaRecord(frame)
	if captured {
		record = flowFrameCapturedFormulaRecord(frame, expression)
	}
	return e.evaluateFlowContextFormula(expression, frame, record)
}

func (e *Engine) evaluateFlowContextFormula(expression string, frame *flowFrame, record storage.Record) (storage.Value, bool) {
	return e.evaluateFlowFormulaWithInputs(expression, frame, record, false)
}

// An action can receive null from a valid formula with no result. Keep
// unread references and unsupported expressions distinct from that case.
func (e *Engine) flowActionFormula(expression string, frame *flowFrame) (storage.Value, bool) {
	if frame == nil {
		return storage.Value{}, false
	}
	return e.evaluateFlowFormulaWithInputs(expression, frame, flowFrameFormulaRecord(frame), true)
}

func (e *Engine) evaluateFlowFormulaWithInputs(expression string, frame *flowFrame, record storage.Record, action bool) (storage.Value, bool) {
	e.flowFormulaIDs(&record, frame)
	tokens := tokenizeFormula(html.UnescapeString(expression))
	bound := make([]formulaToken, 0, len(tokens))
	for i := 0; i < len(tokens); i++ {
		token := tokens[i]
		if token.typ == formulaTokenIdent && i+2 < len(tokens) && tokens[i+1].typ == formulaTokenSymbol && tokens[i+1].text == ":" && tokens[i+2].typ == formulaTokenIdent {
			token.text += ":" + tokens[i+2].text
			i += 2
		}
		bound = append(bound, token)
	}
	resolve := func(reference string) (formulaValue, bool, bool) {
		if action && neverRead(reference) {
			if value, ok := e.flowActionGlobal(reference, frame); ok {
				return formulaStorageValue(value), true, true
			}
		}
		if action {
			if read := e.flowActionOperand(reference, frame); read.state == flowKnown {
				return formulaStorageValue(read.value), true, true
			}
		}
		if value, handled, ok := frame.apexFormulaReference(reference); handled {
			return value, true, ok
		}
		if date, ok := e.flowCurrentDate(reference, frame); ok {
			return formulaStorageValue(date), true, true
		}
		if frame.apiTemplateRendering && e.flowFaultInTest() {
			if value, ok := e.flowAPIReference(reference); ok {
				return formulaStorageValue(value), true, true
			}
		}
		if strings.HasPrefix(reference, "$Setup.") && e.Org != nil {
			parser := formulaParser{org: e.Org, setupUserID: e.systemUserID()}
			value, handled := parser.setupFieldValue(reference)
			return value, handled, handled
		}
		if strings.EqualFold(reference, "$Profile.Name") && e.Org != nil {
			parser := formulaParser{org: e.Org, userID: e.systemUserID()}
			return parser.profileNameValue(), true, true
		}
		if strings.EqualFold(reference, "$User.Id") {
			value, ok := e.flowCurrentUserID()
			return formulaStorageValue(value), true, ok
		}
		if user, path := flowUserPath(reference); user && e.Org != nil {
			// Another field of the running user, as a value of the flow reads it.
			if value, known := e.flowUserValue(path); known {
				return formulaStorageValue(value), true, true
			}
		}
		if strings.Contains(reference, ":") {
			value, ok := e.flowTypedUserID(reference, frame)
			return formulaStorageValue(value), true, ok
		}
		if e.InvocableFlow {
			if value, ok := e.flowFrameReferenceValue(reference, frame); ok {
				return formulaStorageValue(value), true, true
			}
		}
		return formulaValue{}, false, false
	}
	value, _, ok := evaluateFlowFormulaParser(formulaParser{tokens: bound, record: record, org: e.Org, userID: e.systemUserID(), permissionUserFields: e.PermissionUserFields, permissionSources: e.formulaPermissionSources, flowTextNulls: true, preserveNumericNull: !frame.processInterview, flowNumberNulls: !frame.processInterview, flowReference: resolve, flowActionInput: action})
	return value, ok
}

// Flow text equality treats null and empty text alike without changing the
// projected resource value. Numeric, ordered and stored-formula comparisons
// retain their existing rules.
func compareFlowTextNulls(left, right formulaValue, operator string) (bool, bool) {
	if left.kind != formulaNull && right.kind != formulaNull {
		return false, false
	}
	if left.kind != formulaNull && left.kind != formulaString || right.kind != formulaNull && right.kind != formulaString {
		return false, false
	}
	switch operator {
	case "=":
		return left.asString() == right.asString(), true
	case "!=":
		return left.asString() != right.asString(), true
	}
	return false, false
}

// flowComparisonWithoutValue reports a comparison of nothing with a number, a date or a
// checkbox. Its result is nothing: IF takes the other way, and a checkbox cannot store it
// (NATIVE flow_empty_numbers/org.tsv ifNum, ifGreater, equalsZero, 62.0).
func flowComparisonWithoutValue(left, right formulaValue) bool {
	if (left.kind == formulaNull) == (right.kind == formulaNull) {
		return false
	}
	other := left
	if left.kind == formulaNull {
		other = right
	}
	return other.kind != formulaString
}

// Resolve only the observed lookup-resource relationship:User.Id shape. The
// relationship and allowed target types come from metadata, never field names.
func (e *Engine) flowTypedUserID(reference string, frame *flowFrame) (storage.Value, bool) {
	left, right, typed := strings.Cut(reference, ":")
	if !typed || !strings.EqualFold(right, "User.Id") || e.Org == nil || frame == nil {
		return storage.Value{}, false
	}
	dot := strings.LastIndex(left, ".")
	if dot <= 0 || dot == len(left)-1 {
		return storage.Value{}, false
	}
	output, ok := frame.lookupOutputs[flowFrameKey(left[:dot])]
	if !ok {
		return storage.Value{}, false
	}
	relationship := left[dot+1:]
	for apiName, field := range output.definition.Fields {
		if field.Type != storage.FieldReference || !dmlRelationshipNameMatches(e.Org.Namespace, storage.ParentRelationshipName(field), relationship) {
			continue
		}
		allowed := map[string]bool{}
		for _, target := range field.ReferenceTo {
			allowed[strings.ToLower(target)] = true
		}
		if len(allowed) != 2 || !allowed["user"] || !allowed["group"] {
			return storage.Value{}, false
		}
		value, exists := sourceRecordFieldValue(output.record, apiName)
		if !exists || value.Kind == storage.ValueNull {
			return storage.NullValue(), true
		}
		id := idFromStorageValue(value)
		if storage.ValidateID(id) != nil {
			return storage.Value{}, false
		}
		for _, target := range field.ReferenceTo {
			canonical, found := storage.ResolveObjectName(*e.Org, target)
			if !found {
				continue
			}
			definition := e.Org.Objects[canonical].Definition
			if definition.KeyPrefix == "" || !strings.HasPrefix(string(id), definition.KeyPrefix) {
				continue
			}
			if strings.EqualFold(canonical, "User") {
				return value.Clone(), true
			}
			return storage.NullValue(), true
		}
		return storage.Value{}, false
	}
	return storage.Value{}, false
}
