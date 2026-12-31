package dml

import (
	"errors"
	"maps"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

// storedValueWriter is who wrote the values that are about to be stored.
type storedValueWriter int

const (
	// A DML statement or a request, also of a flow element on other records.
	statementWriter storedValueWriter = iota
	// A record that the platform makes. Its texts are not measured: no row has one.
	platformWriter
	workflowWriter
	// A flow before the save. The statement checks the record after it.
	beforeSaveFlowWriter
	// A flow after the save that updates its own record.
	ownRecordFlowWriter
)

// storedValues are the values of a record that one writer is about to store.
type storedValues struct {
	writer     storedValueWriter
	definition storage.ObjectDefinition
	record     *storage.Record
	// rule is the flow of the two flow writers.
	rule storage.FlowRule
	// existing is the stored record of an update.
	existing []storage.Record
	// originalFields are the values that Apex sent, before they were normalized.
	originalFields map[string]storage.Value
	// utf16ExternalID measures an external Id in UTF-16 units.
	utf16ExternalID bool
	// gates holds what the captured rows of an insert place between the length
	// of a text and the other checks.
	gates func() error
}

// checkStoredValues refuses a value that its field cannot hold: a text that is too long,
// a value that a restricted picklist does not offer, a number with too many digits, an
// Email that is none. Every writer of a record comes through here. They differ in this,
// NATIVE save_ends/org.tsv istest 50.0 62.0 and save_ends_values/org.tsv istest 62.0:
//
//   - A workflow stores a number that is too large, rounded to the decimals of its field
//     (wf_num, wf_dec), and words the other refusals in its own way (wf_fx, wf_mail).
//   - A flow before the save with such a value refuses all records of the save (fb_long,
//     fb_num, fb_mail), with an unknown picklist value only its own (fb_nope). An inactive
//     value is refused later, by the statement (fb_old).
//   - A flow after the save refuses its own record and names the flow (fa_*).
//
// Automation is asked only for what it wrote, and not for the range of a date or the
// controlling value of a picklist: no row has them. Apex saved before API 50 keeps the
// refusals of v0.5.4 there.
func (e *Engine) checkStoredValues(values storedValues) error {
	automation := values.writer >= workflowWriter
	if automation && e.EarlierRefusalsOnly {
		return nil
	}
	if values.writer != platformWriter {
		if err := e.applyStringLengthRules(values.definition, values.record, values.utf16ExternalID, false); err != nil {
			return e.storedValueRefusal(values, err)
		}
	}
	if values.gates != nil {
		if err := values.gates(); err != nil {
			return err
		}
	}
	if !automation {
		if err := e.validateFieldsForOperation(values.definition, *values.record, values.existing, values.originalFields); err != nil {
			return err
		}
		return e.validateCapturedPicklist(values.definition, *values.record)
	}
	// Of several refused values the first by name is reported. No row has two.
	for _, name := range slices.Sorted(maps.Keys(values.record.Fields)) {
		value, field := values.record.Fields[name], values.definition.Fields[name]
		if values.writer != workflowWriter {
			if err := validateNumberField(name, field, value, e.flowNumberRefusal(values.rule, name, field)); err != nil {
				return e.storedValueRefusal(values, err)
			}
		}
		if strings.EqualFold(field.DisplayType, "EMAIL") && InvalidEmailValue(value) {
			return e.storedValueRefusal(values, invalidEmailError(name, field, value.String))
		}
		if values.writer == beforeSaveFlowWriter && malformedLookup(name, field, value) {
			// NATIVE parent_self_update/org.tsv flow_ref istest 50.0 62.0 67.0 68.0. No row
			// has a workflow or a flow after the save, nor a standard lookup.
			return e.storedValueRefusal(values, dmlErrorf("MALFORMED_ID", []string{name}, "%s: id value of incorrect type: %s", storedFieldLabel(name, field), lookupText(value)))
		}
		if values.writer == beforeSaveFlowWriter && inactivePicklistValue(field, value) || keepsInactiveValue(name, field, value, values.existing) || e.holdInactiveValue(values, name, field, value) {
			continue
		}
		if err := validateRestrictedPicklistField(values.record, name, field, value); err != nil {
			return e.storedValueRefusal(values, err)
		}
	}
	return nil
}

// heldRefusal is a value that a workflow or a flow has written and that its field cannot
// keep. The update triggers that this write starts see it. RefuseHeldValue refuses it
// after their before phase, if it is still there.
type heldRefusal struct {
	writer storedValueWriter
	rule   storage.FlowRule
	// field has an inactive picklist value. Without one the record has a unique value of
	// another record.
	field string
}

// HoldRefusals lets the workflow rules that run before the returned function is called
// write inactive picklist values. The host asks RefuseHeldValue afterwards.
func (e *Engine) HoldRefusals() func() { return e.holdRefusals(true) }

func (e *Engine) holdRefusals(hold bool) func() {
	outer := e.holdsRefusals
	e.holdsRefusals = hold && !e.EarlierRefusalsOnly
	return func() { e.holdsRefusals = outer }
}

func (e *Engine) holdRefusal(id storage.ID, held heldRefusal) bool {
	if !e.holdsRefusals {
		return false
	}
	if e.heldRefusals == nil {
		e.heldRefusals = make(map[storage.ID][]heldRefusal)
	}
	id = storage.IDIdentityKey(id)
	e.heldRefusals[id] = append(e.heldRefusals[id], held)
	return true
}

// holdInactiveValue reports an inactive picklist value of a workflow or of a flow's own
// record that is refused later.
func (e *Engine) holdInactiveValue(values storedValues, name string, field storage.Field, value storage.Value) bool {
	return (values.writer == workflowWriter || values.writer == ownRecordFlowWriter) &&
		field.Type == storage.FieldPicklist && field.RestrictedPicklist && inactivePicklistValue(field, value) &&
		e.holdRefusal(values.record.ID, heldRefusal{writer: values.writer, rule: values.rule, field: name})
}

// RefuseHeldValue is the refusal of a held value of the record, asked after the before
// update triggers of the write.
//
// NATIVE save_ends/org.tsv wf_old and fa_old, insert and update, istest 50.0 62.0, and
// trigger_repairs/org.tsv: a value that a trigger has replaced is saved.
func (e *Engine) RefuseHeldValue(record storage.Record) (Result, bool) {
	id := storage.IDIdentityKey(record.ID)
	refusals := e.heldRefusals[id]
	delete(e.heldRefusals, id)
	for _, held := range refusals {
		definition := e.Org.Objects[record.Object].Definition
		var err error
		if value := record.Fields[held.field]; held.field == "" {
			if err = e.uniqueConflict(record.Object, definition, record, record.ID, false); err == nil {
				e.addUniqueIndexRecord(record.Object, definition, record)
				continue
			}
			err = withFlowRowSource(e.flowUniqueUpdateFailure(held.rule, err), record.ID)
		} else if inactivePicklistValue(definition.Fields[held.field], value) {
			err = e.storedValueRefusal(storedValues{writer: held.writer, record: &record, rule: held.rule}, restrictedPicklistValueError(held.field, value.String))
		} else {
			continue
		}
		if refused, ok := FlowRowFailure(err); ok {
			return refused.Result, true
		}
	}
	return Result{}, false
}

// refusesNumber reports whether a statement measures a number of this field. Up to v0.5.5
// it measured a field with decimals only on insert, and never a Currency.
func (e *Engine) refusesNumber(field storage.Field, insert bool) bool {
	return !e.EarlierRefusalsOnly || field.Scale == 0 || insert && !strings.EqualFold(field.DisplayType, "CURRENCY")
}

// writtenValues are the values of a record that automation has changed since before, in
// the form in which they are stored, and those of the named fields that it has written
// again. Held roll-ups are no writes.
//
// NATIVE save_ends_values/org.tsv blanks, br and empty istest 62.0: each writer trims a
// text and stores an empty one as null; a workflow keeps the line break of a text field.
// save_ends_forms/org.tsv mail, pick and free: each writer takes the letter case of a
// picklist value, and all but a workflow store an address in small letters.
func writtenValues(writer storedValueWriter, definition storage.ObjectDefinition, before map[string]storage.Value, record storage.Record, again []string) storage.Record {
	written := storage.Record{Object: record.Object, ID: record.ID, Fields: make(map[string]storage.Value)}
	for name, value := range record.Fields {
		field, ok := definition.Fields[name]
		if !ok || isCalculatedOrSummaryField(field) {
			continue
		}
		if held, ok := before[name]; ok && storage.ValuesEqual(held, value) && !slices.Contains(again, name) {
			continue
		}
		stored := normalizeStoredFieldValue(field, value)
		if writer != workflowWriter {
			stored = normalizeEmailFieldValue(field, stored)
		} else {
			stored = roundedNumber(field, stored)
			if value.Kind == storage.ValueString && stored.Kind == storage.ValueString && isPlainTextWriteField(field) && strings.ContainsAny(value.String, "\r\n") {
				stored.String = strings.Trim(value.String, " ")
			}
		}
		written.Fields[name] = stored
	}
	return written
}

// checkAutomationValues checks what a workflow or a flow has written into its own record,
// and leaves it there in the form in which it is stored. A text that the caller lets
// Salesforce cut is cut here as in the statement (save_ends_values/org.tsv trunc_*).
// again names fields that a flow wrote with the value they had.
func (e *Engine) checkAutomationValues(writer storedValueWriter, rule storage.FlowRule, definition storage.ObjectDefinition, before storage.Record, record *storage.Record, again ...string) error {
	nameByID(definition, record)
	written := writtenValues(writer, definition, before.Fields, *record, again)
	if len(written.Fields) == 0 {
		return nil
	}
	if err := e.checkStoredValues(storedValues{writer: writer, definition: definition, record: &written, rule: rule, existing: []storage.Record{before}}); err != nil {
		return err
	}
	for name, value := range written.Fields {
		if value.Kind != storage.ValueNull {
			record.Fields[name] = value
			continue
		}
		if held := record.Fields[name]; held.Kind == storage.ValueString && isDMLRequiredFieldForRecord(definition, name, definition.Fields[name], *record) && !(name == "Name" && hasTextName(definition)) {
			continue // The check of the required fields refuses the empty text.
		}
		delete(record.Fields, name)
		if record.ExplicitNulls == nil {
			record.ExplicitNulls = make(map[string]bool)
		}
		record.ExplicitNulls[name] = true
	}
	return nil
}

// hasTextName reports a custom object whose Name is a text, no auto number.
func hasTextName(definition storage.ObjectDefinition) bool {
	field, found := fieldByName(definition, "Name")
	return found && hasSuffixFold(definition.APIName, "__c") && !storage.IsCustomSettingDefinition(definition) && field.Type == storage.FieldString && !field.AutoNumber
}

// nameByID gives a stored record whose text Name a write has emptied the 15 characters of
// its Id as the name, whoever writes. A new record gets it when it has its Id.
//
// NATIVE emptied_required_fields/org.tsv *_Name_* istest 50.0 62.0.
func nameByID(definition storage.ObjectDefinition, record *storage.Record) {
	value, held := record.GetField("Name")
	if !record.HasExplicitNull("Name") && (!held || value.Kind != storage.ValueNull && (value.Kind != storage.ValueString || strings.TrimSpace(value.String) != "")) {
		return
	}
	if len(record.ID) < 15 || !hasTextName(definition) {
		return
	}
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	record.Fields["Name"] = storage.StringValue(string(record.ID[:15]))
	delete(record.ExplicitNulls, "Name")
}

// refusesEmptyName is the refusal of a workflow formula that gives no name. The other
// ways of a workflow to empty the Name are saved.
// NATIVE emptied_required_fields/org.tsv wf_Name_formula_* istest 50.0 62.0.
func refusesEmptyName(definition storage.ObjectDefinition, name string, update storage.WorkflowFieldUpdate, value storage.Value, id storage.ID) error {
	if name != "Name" || update.Formula == "" || !hasTextName(definition) || value.Kind != storage.ValueNull && value.Kind != "" && (value.Kind != storage.ValueString || strings.TrimSpace(value.String) != "") {
		return nil
	}
	err := dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "%sRequired fields are missing: [Name]", workflowRefusalText)
	return &ProcessFailure{Result: resultFromError("", err), Failed: map[storage.ID]bool{id: true}}
}

const workflowRefusalText = "A workflow or approval field update caused an error when saving this record. Contact your administrator to resolve it.\n"

// storedValueRefusal words a refusal as its writer does, and says whose records it hits.
func (e *Engine) storedValueRefusal(values storedValues, err error) error {
	var refused dmlError
	if !errors.As(err, &refused) {
		return err
	}
	switch values.writer {
	case workflowWriter:
		if message := refused.message; refused.code == "STRING_TOO_LONG" || refused.code == "INVALID_EMAIL_ADDRESS" {
			if label, _, found := strings.Cut(message, invalidEmailText); found {
				message = label + invalidEmailText // Without the value.
			}
			err = dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "%s%s", workflowRefusalText, message)
		}
		return &ProcessFailure{Result: resultFromError("", err), Failed: map[storage.ID]bool{values.record.ID: true}}
	case beforeSaveFlowWriter:
		if refused.code == "INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST" {
			return &flowCustomErrorFailure{cause: dmlErrorf(refused.code, nil, "%s", processFailureMessage(values.rule, "CANNOT_EXECUTE_FLOW_TRIGGER: "+refused.message))}
		}
		return &flowCustomErrorFailure{cause: err, wholeSave: true}
	case ownRecordFlowWriter:
		return flowSelfUpdateRefusal(values.rule, values.record.ID, err)
	}
	return err
}

// FlowRefusesWholeSave reports a flow before the save whose value refuses all records of
// the save. NATIVE save_ends/org.tsv fb_long, fb_fx and fb_num istest 50.0 62.0.
func FlowRefusesWholeSave(err error) bool {
	var failure *flowCustomErrorFailure
	return errors.As(err, &failure) && failure.wholeSave
}

// flowNumberRefusal is the wording of a flow. NATIVE save_ends/org.tsv fb_num and fa_num,
// and save-ends run1v and run2v of the capture: a flow through 51.0 writes 123456.0, one
// from 52.0 writes 123456.
func (e *Engine) flowNumberRefusal(rule storage.FlowRule, name string, field storage.Field) numberRefusal {
	if api, ok := apexversion.Major(rule.APIVersion); ok && api <= 51 {
		return numberRefusalDecimal
	}
	// NATIVE save_ends_values/org.tsv:47-48,105-106 istest 62.0. Only
	// the message shows the scale of the Number formula. Nothing rounds.
	if e.SourceAPIVersion == "62.0" && rule.APIVersion == "62.0" && field.Scale == 2 &&
		strings.EqualFold(field.DisplayType, "CURRENCY") && len(rule.Branches) == 0 {
		updates := rule.FieldUpdates
		if len(rule.Steps) == 1 {
			updates = rule.Steps[0].FieldUpdates
		}
		if len(updates) == 1 && strings.EqualFold(updates[0].Field, name) && updates[0].Formula != "" &&
			strings.EqualFold(updates[0].FormulaType, "Number:2") {
			return numberRefusalTwoPlaces
		}
	}
	return numberRefusalLong
}

func inactivePicklistValue(field storage.Field, value storage.Value) bool {
	if field.Type != storage.FieldPicklist && field.Type != storage.FieldMultiPicklist || value.Kind != storage.ValueString {
		return false
	}
	inactive := false
	for _, offered := range field.PicklistValues {
		if offered.Value != "" && strings.EqualFold(offered.Value, value.String) {
			if offered.Active {
				return false
			}
			inactive = true
		}
	}
	return inactive
}

// keepsInactiveValue reports a write of the inactive picklist value that the record
// already has. NATIVE save_ends_values/kept.tsv: Apex, REST, a workflow and both flows
// may write it again. A number that is too large may not (kept.apexSameNum, fa_samenum).
func keepsInactiveValue(name string, field storage.Field, value storage.Value, existing []storage.Record) bool {
	if len(existing) == 0 || field.Type != storage.FieldPicklist || !inactivePicklistValue(field, value) {
		return false
	}
	held, _ := existing[0].GetField(name)
	return held.Kind == storage.ValueString && strings.EqualFold(held.String, value.String)
}

const invalidEmailText = ": invalid email address: "

func invalidEmailError(name string, field storage.Field, value string) error {
	return dmlErrorf("INVALID_EMAIL_ADDRESS", []string{name}, "%s", storedFieldLabel(name, field)+invalidEmailText+value)
}

func storedFieldLabel(name string, field storage.Field) string {
	if label := strings.TrimSpace(field.Label); label != "" {
		return label
	}
	return name
}

func lookupText(value storage.Value) string {
	if value.Kind == storage.ValueID {
		return string(value.ID)
	}
	return value.String
}

func malformedLookup(name string, field storage.Field, value storage.Value) bool {
	text := lookupText(value)
	return field.Type == storage.FieldReference && hasSuffixFold(name, "__c") && text != "" && storage.ValidateID(storage.ID(text)) != nil
}
