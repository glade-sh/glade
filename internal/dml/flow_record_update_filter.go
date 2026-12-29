package dml

import (
	"html"
	"math/big"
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
	criteria, err := e.flowBindFilters(flowUse{flow: flow, kind: "Update Records", name: update.Name}, update.CriteriaLogic, update.Criteria, record, definition, frame)
	if err != nil {
		return false, err
	}
	// A condition that flowFilterProven does not list, or that cannot be compared,
	// counts as 0.5.4 had it. With "and" the element wrote without a condition then:
	// the condition holds, and only one with a row keeps the element from writing. A
	// flow with another logic did not run then: the element writes nothing, unless
	// every condition has a row.
	and := update.CriteriaLogic == ""
	matches := make([]bool, len(criteria))
	for i, item := range criteria {
		holds, known := false, false
		if item.Guard().Route&flowRouteProven != 0 {
			holds, known = e.flowRecordFilterHolds(item, record, definition, frame)
		}
		if !known && !and {
			return false, nil
		}
		matches[i] = holds || !known
	}
	applies, known := evaluateLookupFilterLogic(update.CriteriaLogic, matches)
	return applies || !known && and, nil
}

// flowRecordFilterHolds compares a field of $Record as the filters of Get, Update and
// Delete Records compare in Salesforce. A literal, a variable and a field of $Record are
// alike. Text ignores upper and lower case. An empty value finds the empty field with
// Equal To, and the filled one with Not Equal To and greater. The record is compared in
// memory: Contains, Starts With, Ends With and less never hold for an empty value, where a
// query finds every filled field (letters-ijk I istest 62.0; less as in a decision,
// flow-variables 4). Starts With never holds for a multi-select picklist. An empty field
// holds only for Not Equal To and Is Null. A checkbox is never empty here: Not Equal To an empty Boolean
// holds for both values, and in the other three elements for the checked one only
// (flow-filter-operators/empty-matrix H istest 62.0, flowFilterMatchesCheckbox).
//
// NATIVE flow_record_update_filter/org.tsv istest 62.0, and for Get, Update and Delete
// Records with other objects flow-filter-operators istest 50.0 62.0 67.0 68.0.
func (e *Engine) flowRecordFilterHolds(item storage.WorkflowCriteriaItem, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame) (holds, known bool) {
	name, ok := storage.ResolveFieldName(definition, e.Org.Namespace, strings.TrimSpace(item.Field))
	if !ok || name == "" || item.Formula != "" {
		return false, false
	}
	if storage.StatusFlagNamed(name) {
		// Before the save of a case or a task the flag is that of the stored record.
		record = e.flowStatusFlagsAt(record, frame != nil && frame.beforeSave)
	}
	if storage.StatusFlagUnknown(record, name) {
		return false, false
	}
	operation := strings.ToLower(strings.TrimSpace(item.Operation))
	switch operation {
	case "in", "notin", "not in":
		return e.evaluateFlowLookupCriteria(item, record, definition, record, definition, frame)
	}
	target, ok := e.flowQueriedFieldValue(record, definition, name)
	if !ok {
		return false, false
	}
	if held, found := flowFilterTargetValue(record, definition, name); found && held.Kind != "" && held.Kind != storage.ValueNull {
		target = held // Also under the short name of a field of a package.
	}
	blank := target.Kind == "" || target.Kind == storage.ValueNull || flowFilterText(target) == ""
	value := storage.StringValue(strings.TrimSpace(item.Value))
	if strings.TrimSpace(item.SourceField) != "" || item.UnreadReference != "" {
		if value, ok = e.flowFilterValue(item, record, definition, frame); !ok || value.Kind == storage.ValueList {
			return false, false
		}
	}
	text := strings.TrimSpace(flowFilterText(value))
	empty := value.Kind == "" || value.Kind == storage.ValueNull || text == ""
	var symbol string
	switch operation {
	case "isnull", "isblank", "isempty":
		// A Boolean variable that was never set finds neither.
		return !empty && blank == strings.EqualFold(text, "true"), true
	case "", "equals", "equal", "eq":
		symbol = "="
	case "notequal", "notequals", "ne":
		symbol = "!="
	case "contains", "startswith", "endswith":
	case "greaterthan", "gt":
		symbol = ">"
	case "greaterthanorequalto", "gte", "ge":
		symbol = ">="
	case "lessthan", "lt":
		symbol = "<"
	case "lessthanorequalto", "lte", "le":
		symbol = "<="
	default:
		return false, false
	}
	switch {
	case empty && (symbol == "" || symbol[0] == '<') || symbol == "" && operation != "contains" && definition.Fields[name].Type == storage.FieldMultiPicklist:
		return false, true
	case empty:
		return blank == (symbol == "="), true
	case blank:
		return symbol == "!=", true
	}
	kind := definition.Fields[name].Type
	switch target.Kind { // The type of a formula is its value's.
	case storage.ValueDate:
		kind = storage.FieldDate
	case storage.ValueDateTime:
		kind = storage.FieldDateTime
	}
	if kind == storage.FieldDate || kind == storage.FieldDateTime {
		return flowFilterTimesMatch(item.Operation, kind, target, value)
	}
	stored := strings.ToLower(flowFilterText(target))
	text = strings.ToLower(text)
	switch operation {
	case "contains":
		return strings.Contains(stored, text), true
	case "startswith":
		return strings.HasPrefix(stored, text), true
	case "endswith":
		return strings.HasSuffix(stored, text), true
	}
	if target.Kind == storage.ValueInteger || target.Kind == storage.ValueDecimal {
		left, read := new(big.Rat).SetString(stored)
		right, number := new(big.Rat).SetString(text)
		if !read || !number {
			return false, false
		}
		order := left.Cmp(right)
		return order == 0 && strings.Contains(symbol, "=") && symbol != "!=" || order < 0 && (symbol[0] == '<' || symbol == "!=") || order > 0 && (symbol[0] == '>' || symbol == "!="), true
	}
	if symbol != "=" && symbol != "!=" {
		return compareFormulaValues(formulaStorageValue(target), formulaStorageValue(value), symbol), true
	}
	var same bool
	switch {
	case name == "Id" || kind == storage.FieldID || kind == storage.FieldReference:
		same = e.flowLookupIDValuesEqual(definition, name, target, value)
	case target.Kind == storage.ValueString || target.Kind == storage.ValueBoolean:
		same = stored == text
	default:
		same = stored == text || compareFormulaValues(formulaStorageValue(target), formulaStorageValue(value), "=")
	}
	return same == (symbol == "="), true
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
		if result, null, ok := EvaluateRecordFormulaValueInOrgWithOptions(field.Formula, field, e.Org, definition, record, e.flowFormulaEvaluationOptions()); ok {
			if null {
				return storage.NullValue(), true
			}
			if strings.EqualFold(field.DisplayType, "PERCENT") {
				// The formula reader has 0.05 for 5 percent, and a flow reads 5
				// (flow-filter-operators/letters-ijk/run2 K_Pct_Eq_recPf, K_Pct_Eq_recPg
				// and K_write).
				return flowPercentValue(result)
			}
			return result, true
		}
	}
	if found && stored.Kind != "" && stored.Kind != storage.ValueNull {
		return stored, true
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

// flowPercentValue is the result of a Percent formula as a flow reads it.
func flowPercentValue(result storage.Value) (storage.Value, bool) {
	number, ok := flowTypeMatrixNumber(result)
	if !ok {
		return storage.Value{}, false
	}
	text := new(big.Rat).Mul(number, big.NewRat(100, 1)).FloatString(6)
	return storage.DecimalValue(strings.TrimSuffix(strings.TrimRight(text, "0"), ".")), true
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
