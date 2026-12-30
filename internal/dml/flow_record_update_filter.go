package dml

import (
	"html"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// flowRecordUpdateApplies reports whether the filter of an Update Records element on
// $Record holds for the record as the flow has it now. If not, the element writes
// nothing, and the flow goes on. An assignment to $Record has no filter.
func (e *Engine) flowRecordUpdateApplies(flow string, step storage.FlowStep, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame) (bool, error) {
	update := step.RecordUpdate
	if len(update.Criteria) == 0 {
		return true, nil
	}
	// The interviews that save together come here before their step runs.
	criteria, err := e.flowBindFilters(flowUse{flow: flow, kind: "Update Records", name: update.Name}, update.Criteria, record, definition, frame)
	if err != nil {
		return false, err
	}
	applies, ok := e.flowFiltersHold(update.CriteriaLogic, criteria, false, record, definition, record, definition, frame)
	if !ok {
		return false, e.flowFilterFailure("Update Records", update.Name, dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record update %s has unsupported criteria", update.Name))
	}
	return applies, nil
}

// flowQueriedFieldValue is a field of a record as a query answers it: a formula has its
// result, and a checkbox is never empty. known is false for a field that Salesforce
// computes and Glade has no value for.
func (e *Engine) flowQueriedFieldValue(record storage.Record, definition storage.ObjectDefinition, name string) (value storage.Value, known bool) {
	field := definition.Fields[name]
	stored, found := flowStoredFieldValue(record, definition, name)
	if strings.TrimSpace(field.Formula) != "" {
		if !e.flowFormulaReadable(field, record, definition) {
			return storage.Value{}, false
		}
		options := e.flowFormulaEvaluationOptions()
		options.FlowRecordID, options.flowNumberNulls = false, false // The formula is the field's, not the flow's: 5 percent is 0.05 in it, and its result 5.
		options.QueryBlanks(field)
		if field.Type == storage.FieldCalculated && strings.EqualFold(field.DisplayType, "PERCENT") && strings.EqualFold(strings.TrimSpace(field.FormulaTreatBlanksAs), "BlankAsBlank") {
			options.PreserveNumericNull, options.QueryBlankNumber = true, true // letters-ijk K_Pf_*.
		}
		if strings.EqualFold(strings.TrimSpace(field.FormulaTreatBlanksAs), "BlankAsBlank") && !options.QueryBlankNumber &&
			flowFilterClassOf(name, field, storage.NullValue()) == flowClassNumber && e.flowFormulaHasBlank(field, record, definition) {
			return storage.Value{}, false // Glade has a number where Salesforce has none.
		}
		if result, null, ok := EvaluateRecordFormulaValueInOrgWithOptions(field.Formula, field, e.Org, definition, record, options); ok {
			if null {
				return storage.NullValue(), true
			}
			return result, true
		}
	}
	if found && stored.Kind != "" && stored.Kind != storage.ValueNull {
		return stored, true
	}
	if field.Type == storage.FieldSummary && record.ID != "" {
		return e.flowSummaryValue(record, definition, name, field)
	}
	if isCalculatedOrSummaryField(field) || field.Formula != "" {
		return storage.Value{}, false
	}
	if field.Type == storage.FieldBoolean || strings.EqualFold(field.DisplayType, "BOOLEAN") {
		return storage.BooleanValue(false), true
	}
	if !found && !record.HasExplicitNull(name) && !field.AutoNumber {
		switch name {
		case "OwnerId": // Before the record is created: the running user, as the Id that a record stores.
			if id := e.systemUserID(); storage.ValidateID(id) == nil {
				return storage.IDValue(id), true
			}
			return storage.Value{}, false
		case "Id", "CreatedDate", "CreatedById", "LastModifiedDate", "LastModifiedById", "SystemModstamp":
		default:
			fixed := func(allowed *bool) bool { return allowed != nil && !*allowed }
			if name == "Name" || fixed(field.Createable) && fixed(field.Updateable) {
				return storage.Value{}, false
			}
		}
	}
	return storage.NullValue(), true
}

// flowSummaryValue calculates a roll-up that a record does not store: from its children, or
// 0 for a count and a sum without one (flow-filter-operators/empty-matrix G).
func (e *Engine) flowSummaryValue(record storage.Record, definition storage.ObjectDefinition, name string, field storage.Field) (storage.Value, bool) {
	_, key := splitSummaryQualifiedField(field.SummaryForeignKey)
	totals, ok := e.evaluateSummaryFieldBatch(summaryRelation{parentObject: definition.APIName, parentField: name, field: field, fkFieldName: key}, map[storage.ID]bool{record.ID: true})
	if !ok {
		return storage.Value{}, false
	}
	if total, found := totals[record.ID]; found && total.Kind != "" && total.Kind != storage.ValueNull {
		return total, true
	}
	return e.storedSummaryValue(record, name, field), true
}

// flowFormulaReadable reports that Glade calculates the whole formula of a field for a
// record: every name in it is a function, a constant, a stored field of the record or of
// a parent that the org holds, or a calculated field of which the same is true. It is
// false for a global variable such as $Organization.Name, for a name that the object
// does not have, and for a parent that is not in the org. The formula reader takes each
// of these for empty, and the caller must not.
func (e *Engine) flowFormulaReadable(field storage.Field, record storage.Record, definition storage.ObjectDefinition) bool {
	if e.flowFormulaDepth > 10 {
		return false
	}
	e.flowFormulaDepth++
	defer func() { e.flowFormulaDepth-- }()
	tokens := tokenizeFormula(html.UnescapeString(field.Formula))
	for i, token := range tokens {
		if token.typ != formulaTokenIdent {
			continue
		}
		if i+1 < len(tokens) && tokens[i+1].typ == formulaTokenSymbol && tokens[i+1].text == "(" {
			continue // A function: the formula reader fails for one that it does not know.
		}
		switch strings.ToLower(token.text) {
		case "true", "false", "null":
			continue
		}
		if !e.flowFormulaNameReadable(strings.Split(token.text, "."), record, definition) {
			return false
		}
	}
	return true
}

// flowFormulaHasBlank reports a formula that names an empty field.
func (e *Engine) flowFormulaHasBlank(field storage.Field, record storage.Record, definition storage.ObjectDefinition) bool {
	tokens := tokenizeFormula(html.UnescapeString(field.Formula))
	for i, token := range tokens {
		if token.typ != formulaTokenIdent || i+1 < len(tokens) && tokens[i+1].typ == formulaTokenSymbol && tokens[i+1].text == "(" {
			continue
		}
		if value, ok, _ := e.flowFollowPath(strings.Split(token.text, "."), record, definition); ok && value.Kind == storage.ValueNull {
			return true
		}
	}
	return false
}

// flowFormulaNameReadable follows one name of a formula over its lookups to a field.
func (e *Engine) flowFormulaNameReadable(path []string, record storage.Record, definition storage.ObjectDefinition) bool {
	for len(path) > 1 {
		lookup, found := relationshipLookupField(definition, e.Org.Namespace, path[0])
		if !found {
			return false
		}
		held, _ := flowStoredFieldValue(record, definition, lookup.APIName)
		id := idFromStorageValue(held)
		if id == "" {
			return true // No parent: every field of it is empty.
		}
		next := false
		for _, name := range lookup.ReferenceTo {
			if _, parent, stored := storage.LookupRecordByID(e.Org.Objects[name].Records, id); stored {
				record, definition, next = parent, e.Org.Objects[name].Definition, true
				break
			}
		}
		if !next {
			return false
		}
		path = path[1:]
	}
	name, ok := storage.ResolveFieldName(definition, e.Org.Namespace, path[0])
	if !ok || name == "" {
		_, system := flowSystemValue(record, path)
		return system
	}
	if field := definition.Fields[name]; isCalculatedOrSummaryField(field) || strings.TrimSpace(field.Formula) != "" {
		_, known := e.flowQueriedFieldValue(record, definition, name)
		return known
	}
	return true
}

// flowRecordWithWritten is the record that the interview holds, with the fields that an
// update of $Record has just written as the record has them now. Only those fields are
// copied: a flow with many assignments on many records does not copy each record again
// for each of them. The caller takes the whole record when a write has dropped another
// spelling of a field: only then can the copy hold one.
func flowRecordWithWritten(held, record storage.Record, definition storage.ObjectDefinition, namespace string, updates []storage.WorkflowFieldUpdate) storage.Record {
	if held.Fields == nil || held.ExplicitNulls == nil || len(updates) == 0 {
		return record.Clone()
	}
	for _, update := range updates {
		name, ok := storage.ResolveFieldName(definition, namespace, update.Field)
		if !ok {
			continue
		}
		delete(held.Fields, name)
		delete(held.ExplicitNulls, name)
		if value, set := record.Fields[name]; set {
			held.Fields[name] = value.Clone()
		} else if record.ExplicitNulls[name] {
			held.ExplicitNulls[name] = true
		}
	}
	return held
}

// keepSource remembers the record of the flow before an update of $Record. The function it
// returns takes a refused update back from every place where a later element or the end of
// the flow could read it.
func (frame *flowFrame) keepSource(record *storage.Record) func() {
	key := flowFrameKey("$Record")
	before, written, respelled := record.Clone(), frame.written, frame.respelled
	held, found := frame.records[key]
	if found {
		held = held.Clone()
	}
	return func() {
		*record, frame.written, frame.respelled = before, written, respelled
		if found {
			frame.records[key] = held
		} else {
			delete(frame.records, key)
		}
	}
}

// recordFieldCount is the number of fields that a record has a value or a null for. It
// falls when a write drops another spelling of its field.
func recordFieldCount(record storage.Record) int {
	return len(record.Fields) + len(record.ExplicitNulls)
}

// storesFlowSource reports that Update Records on $Record is stored element by element,
// and its triggers run for each element.
func (e *Engine) storesFlowSource(record storage.Record) bool {
	return e.recordTriggeredFlow > 0 && e.flowSourceUpdates != nil && record.ID != ""
}

// flowUpdatesRecordOnCondition reports a flow in which an update of $Record has a filter.
// It is decided once for the steps of a loaded flow, not for each record.
func (e *Engine) flowUpdatesRecordOnCondition(steps []storage.FlowStep, targets map[string][]storage.FlowStep) bool {
	if len(steps) == 0 {
		return false
	}
	if conditional, known := e.flowConditional[&steps[0]]; known {
		return conditional
	}
	conditional := !flowStepsSatisfyWithLoopBodies(steps, targets, func(step storage.FlowStep, _ bool) bool {
		return step.Kind != "fieldUpdate" || len(step.RecordUpdate.Criteria) == 0
	}, true)
	if e.flowConditional == nil {
		e.flowConditional = make(map[*storage.FlowStep]bool)
	}
	e.flowConditional[&steps[0]] = conditional
	return conditional
}

// dropUnwritten takes back what a flow after a save assigned to $Record since an Update
// Records element last wrote it: an assignment alone stores nothing. It reports whether
// the record is still to be stored: a host stores each element when it runs.
//
// NATIVE flow_record_update_filter/org.tsv ac_eq_asmiss, ac_ne_ashit, au_eq_asmiss and
// au_ne_ashit istest 62.0.
func (frame *flowFrame) dropUnwritten(record *storage.Record, start storage.Record, stored bool) bool {
	if frame.written == nil {
		*record = start
		return false
	}
	*record = *frame.written
	return !stored
}
