package dml

import (
	"errors"
	"sort"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// $Flow.FaultMessage text of a failed Create Records, Update Records, Delete
// Records or Get Records element. Native rows: platform_event_flow_elements/faults
// (APIs 62.0 and 67.0, anonymous and @IsTest routes) cover event-triggered,
// record-triggered and autolaunched flows alike.
const flowFaultReferenceLink = "You can look up ExceptionCode values in the <a href='https://developer.salesforce.com/docs/atlas.en-us.api.meta/api/sforce_api_calls_concepts_core_data_objects.htm#'>SOAP API Developer Guide</a>."

// flowFaultCreateCodes are the status codes whose Create Records text a row
// captured: STRING_TOO_LONG (E01), REQUIRED_FIELD_MISSING (E02),
// FIELD_CUSTOM_VALIDATION_EXCEPTION (E03) and DUPLICATE_VALUE (E04). The
// reference-type codes come from flowCreateReferenceTypeCheck (E05, E06).
var flowFaultCreateCodes = map[string]bool{
	"STRING_TOO_LONG":                   true,
	"REQUIRED_FIELD_MISSING":            true,
	"FIELD_CUSTOM_VALIDATION_EXCEPTION": true,
	"DUPLICATE_VALUE":                   true,
	"DUPLICATES_DETECTED":               true,
	"STANDARD_PRICE_NOT_DEFINED":        true,
	flowEmptyCheckboxCode:               true,
}

func flowCreateFaultText(code, text string) string {
	return flowElementFaultText("create", code, text)
}

func flowElementFaultText(verb, code, text string) string {
	return "This error occurred when the flow tried to " + verb + " records: " + code + ": " + text + ". " + flowFaultReferenceLink
}

// flowRecordsFaultText is the text of a failed Update Records or Delete
// Records element (verb "update" or "delete") that touched ids.
func flowRecordsFaultText(verb string, ids []storage.ID, code, text string) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = string(id)
	}
	return "The flow tried to " + verb + " these records: " + strings.Join(parts, ", ") + ". This error occurred: " + code + ": " + text + ". " + flowFaultReferenceLink
}

// flowFaultCurrentAPI reports API 67.0 or later for the running flow.
func (e *Engine) flowFaultCurrentAPI() bool {
	if e == nil || e.Org == nil {
		return false
	}
	raw := strings.TrimSpace(e.activeFlowAPIVersion)
	if raw == "" {
		raw = e.Org.APIVersion
	}
	version, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	return err == nil && version >= 67
}

func (e *Engine) flowFaultInTest() bool {
	return e != nil && e.FlowFaultInTest != nil && e.FlowFaultInTest()
}

// A trigger's addError faults the save element. The connector and the
// invoking adapter decide how to present that same failure.
func (e *Engine) flowRefusedSave(verb string, ids []storage.ID, cause dmlError) *flowElementFault {
	var message string
	if verb == "create" {
		message = flowCreateFaultText(cause.code, cause.message)
	} else {
		// Apex exposes the full Id in the fault message.
		for i, id := range ids {
			ids[i] = storage.ID(storage.ID18(string(id)))
		}
		message = flowRecordsFaultText(verb, ids, cause.code, cause.message)
	}
	return &flowElementFault{err: cause, message: message, verb: verb, code: cause.code, text: cause.message,
		inTest: e.flowFaultInTest(), current: e.flowFaultCurrentAPI(), triggerAddError: true}
}

// flowUpdateThrow makes the fault of a record-triggered flow's update whose
// target's trigger threw: a fault connector takes it, and without one the
// whole triggering save fails (NATIVE flow_fault_side_effects/org.tsv
// onetouchboom, manytouchboom istest 50.0 62.0 67.0 68.0). Other errors pass.
func (e *Engine) flowUpdateThrow(op string, ids []storage.ID, err error) error {
	var thrown interface{ TriggerThrow() (string, bool) }
	if op != "update" || !errors.As(err, &thrown) {
		return err
	}
	detail, ok := thrown.TriggerThrow()
	if !ok {
		return err
	}
	return e.flowTriggerException(op, ids, dmlError{code: "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", message: detail})
}

func (e *Engine) flowTriggerException(op string, ids []storage.ID, cause dmlError) *flowElementFault {
	fault := e.flowRefusedSave(op, ids, cause)
	fault.triggerAddError, fault.triggerException = false, true
	return fault
}

// FlowSaveRefused reports an unhandled addError from a save element.
func FlowSaveRefused(err error) bool {
	var fault *flowElementFault
	return errors.As(err, &fault) && fault.triggerAddError
}

func (f *flowElementFault) saveDetail() string {
	if f.current || f.generic {
		return f.message
	}
	return "This error occurred when the flow tried to " + f.verb + " records: " + f.code + ": " + f.text +
		". You can look up ExceptionCode values in the SOAP API Developer Guide."
}

// flowCreateError reports a Create Records element that the save rejected.
func (e *Engine) flowCreateError(failure, cause error) error {
	var inserted *invocableFlowActionInsertError
	if errors.As(cause, &inserted) && inserted.triggerAddError && e.recordTriggeredFlow == 0 {
		return e.flowRefusedSave("create", nil, inserted.cause)
	}
	if errors.As(cause, &inserted) && inserted.triggerException {
		// NATIVE nested-flow-partial/org.tsv:18-21 anonymous 50.0 62.0 67.0
		// 68.0: the created record's trigger threw. The element fails with the
		// trigger's row error.
		code, text := inserted.cause.code, inserted.cause.message
		return &flowElementFault{err: failure, message: flowCreateFaultText(code, text), verb: "create", code: code, text: text, inTest: e.flowFaultInTest(), current: e.flowFaultCurrentAPI(), triggerException: true}
	}
	var rejected dmlError
	if !errors.As(cause, &rejected) || !flowFaultCreateCodes[rejected.code] {
		return &flowElementFault{err: failure}
	}
	text := rejected.message
	if rejected.code == "DUPLICATE_VALUE" && e.flowFaultInTest() {
		// Native E04 and R04 (deliver route): a test run names neither the
		// field nor the record in the duplicate message.
		text = "duplicate value found: <unknown> duplicates value on record with id: <unknown>"
	}
	return &flowElementFault{err: failure, message: flowCreateFaultText(rejected.code, text), verb: "create", code: rejected.code, text: text, inTest: e.flowFaultInTest(), current: e.flowFaultCurrentAPI()}
}

// flowCreateTypedFault gives a Create Records reference-type rejection its
// fault text (native E05 FIELD_INTEGRITY_EXCEPTION and E06 MALFORMED_ID).
func (e *Engine) flowCreateTypedFault(err error) error {
	var typed *flowCreateReferenceTypeError
	if !errors.As(err, &typed) {
		return err
	}
	text := typed.label + ": id value of incorrect type: " + typed.value
	return &flowElementFault{err: err, message: flowCreateFaultText(typed.code, text), verb: "create", code: typed.code, text: text, inTest: e.flowFaultInTest(), current: e.flowFaultCurrentAPI()}
}

// flowUpdateError reports an Update Records element whose save failed. Only a
// single-record update has a captured text (native E07 and R07).
func (e *Engine) flowUpdateError(failure, cause error, ids []storage.ID) error {
	var fault *flowElementFault
	if errors.As(cause, &fault) && fault.triggerAddError {
		return fault
	}
	var rejected dmlError
	errors.As(cause, &rejected)
	fault = &flowElementFault{err: failure}
	validated := rejected.code == "FIELD_CUSTOM_VALIDATION_EXCEPTION" && !e.EarlierRefusalsOnly
	if validated {
		// Apex saved before API 50 keeps the earlier text.
		fault.refused, fault.refusedVerb = rejected, "update"
	}
	if len(ids) != 1 || rejected.code != "STRING_TOO_LONG" && rejected.code != "DUPLICATES_DETECTED" && !validated {
		return fault
	}
	if validated {
		// flow_fault_path_writes/org.tsv own_bad istest 50.0 62.0 67.0 68.0.
		ids = []storage.ID{storage.ID(storage.ID18(string(ids[0])))}
	}
	fault.message, fault.verb, fault.code, fault.text = flowRecordsFaultText("update", ids, rejected.code, rejected.message), "update", rejected.code, rejected.message
	fault.inTest, fault.current = e.flowFaultInTest(), e.flowFaultCurrentAPI()
	return fault
}

// flowOwnUpdateFault gives the fault path of a flow the refusal of an update of its own
// record. NATIVE save_ends_values/org.tsv fault_fx and fault_nope istest 62.0.
func (e *Engine) flowOwnUpdateFault(err error, id storage.ID) error {
	var failure *ProcessFailure
	var rejected dmlError
	if !errors.As(err, &failure) || !errors.As(failure.cause, &rejected) {
		return err
	}
	ids := []storage.ID{storage.ID(storage.ID18(string(id)))}
	return &flowElementFault{err: err, message: flowRecordsFaultText("update", ids, rejected.code, rejected.message), verb: "update", code: rejected.code, text: rejected.message, inTest: e.flowFaultInTest(), current: e.flowFaultCurrentAPI()}
}

// flowDeleteError reports a Delete Records element whose delete failed. Only a
// restricted lookup with one child record has a captured text (native E10
// and R10).
func (e *Engine) flowDeleteError(failure, cause error, objectName string, id storage.ID) error {
	var rejected dmlError
	if !errors.As(cause, &rejected) || rejected.code != "DELETE_FAILED" {
		return &flowElementFault{err: failure, refused: rejected, refusedVerb: "delete"}
	}
	text, ok := e.restrictedDeleteText(objectName, id)
	if !ok {
		return &flowElementFault{err: failure}
	}
	return &flowElementFault{err: failure, message: flowRecordsFaultText("delete", []storage.ID{id}, rejected.code, text), verb: "delete", code: rejected.code, text: text, inTest: e.flowFaultInTest(), current: e.flowFaultCurrentAPI()}
}

// restrictedDeleteText renders the DELETE_FAILED text of a record that exactly
// one child record blocks through a restricted lookup.
func (e *Engine) restrictedDeleteText(objectName string, id storage.ID) (string, bool) {
	parent, ok := e.liveRecord(objectName, id)
	if !ok {
		return "", false
	}
	name := ""
	if value := parent.Fields["Name"]; value.Kind == storage.ValueString {
		name = value.String
	}
	var childNames []string
	label := ""
	for _, relation := range e.restrictedDeleteRelations(objectName, nil) {
		childObject := e.Org.Objects[relation.childObject]
		for _, childID := range e.referenceIndexForRelation(relation, nil)[deleteRelationIndexKey(relation, id)] {
			child, found := childObject.Records[childID]
			if !found || child.System.IsDeleted {
				continue
			}
			if !e.ownsDeleteReference(objectName, id, child, relation.field) {
				continue
			}
			item := ""
			if value := child.Fields["Name"]; value.Kind == storage.ValueString {
				item = value.String
			}
			childNames = append(childNames, item)
			label = strings.ToLower(childObject.Definition.PluralLabel)
		}
	}
	if len(childNames) != 1 || label == "" {
		return "", false
	}
	sort.Strings(childNames)
	return "Your attempt to delete " + name + " could not be completed because it is associated with the following " + label + ".: " + childNames[0] + "\n", true
}

// flowDeleteErrorOf is flowDeleteError for a loop over ids: only a delete of
// exactly one record has a captured text.
func (e *Engine) flowDeleteErrorOf(failure, cause error, objectName string, id storage.ID, count int) error {
	if count != 1 {
		var rejected dmlError
		errors.As(cause, &rejected)
		return &flowElementFault{err: failure, refused: rejected, refusedVerb: "delete"}
	}
	return e.flowDeleteError(failure, cause, objectName, id)
}

func flowRecordIDs(records []storage.Record) []storage.ID {
	ids := make([]storage.ID, len(records))
	for i, record := range records {
		ids[i] = record.ID
	}
	return ids
}

// flowLookupFault faults a Get Records element that filters one Id field with a
// literal that is not an Id (native E13 and R13 and the unhandled E14 and R14:
// the query fails with "invalid ID field"). The text spells the query that
// Flow built, which selects only Id here because nothing reads other fields.
// Any other shape keeps its earlier behavior.
func (e *Engine) flowLookupFault(lookup storage.FlowRecordLookup) error {
	if e == nil || e.Org == nil || !lookup.GetFirstRecordOnly || len(lookup.Criteria) != 1 ||
		len(lookup.QueriedFields) != 0 || len(lookup.OutputAssignments) != 0 || strings.TrimSpace(lookup.OutputReference) != "" ||
		strings.TrimSpace(lookup.SortField) != "" {
		return nil
	}
	item := lookup.Criteria[0]
	value := item.Value
	if !strings.EqualFold(strings.TrimSpace(item.Field), "Id") || !strings.EqualFold(strings.TrimSpace(item.Operation), "equals") ||
		item.SourceField != "" || value == "" || strings.ContainsAny(value, "'\\\n") || storage.ValidateID(storage.ID(value)) == nil {
		return nil
	}
	objectName, ok := storage.ResolveObjectName(*e.Org, lookup.ObjectName)
	if !ok {
		return nil
	}
	prefix := "SELECT Id FROM " + objectName + " WHERE (("
	query := prefix + "Id = '" + value + "'))  LIMIT 1"
	text := "\n" + query + "\n" + strings.Repeat(" ", len(prefix)) + "^\nERROR at Row:1:Column:" + strconv.Itoa(len(prefix)+1) + "\ninvalid ID field: " + value
	failure := dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record lookup %s failed: invalid ID field: %s", lookup.Name, value)
	return &flowElementFault{err: failure, message: "This error occurred when the flow tried to look up records: " + text + ". " + flowFaultReferenceLink, verb: "look up", text: text, inTest: e.flowFaultInTest(), current: e.flowFaultCurrentAPI()}
}

// flowApexActionVerb marks the failure of an Apex action inside a
// record-triggered flow (native rows flowApexThrow and flowCallout).
const flowApexActionVerb = "apex action"

// savedRowFailure reports the captured failures whose singleton save returns a
// row error: a duplicate-rule rejection and an Apex action failure.
func (f *flowElementFault) savedRowFailure() bool {
	return f.code == "DUPLICATES_DETECTED" || f.code == flowEmptyCheckboxCode || f.verb == flowApexActionVerb || f.verb == flowEmailActionVerb || f.testRequiredFieldCreate()
}

// testRequiredFieldCreate is a Create Records element rejected for a missing
// required field inside a test: the triggering singleton save fails with that
// code and the element text (flow_criteria_shapes/org.tsv pb_test rows, 62.0
// and 67.0). Other routes keep their previous error path.
func (f *flowElementFault) testRequiredFieldCreate() bool {
	return f.verb == "create" && (f.code == "REQUIRED_FIELD_MISSING" || f.code == "STANDARD_PRICE_NOT_DEFINED") && f.inTest
}

const flowUnhandledGeneric = "An unhandled fault has occurred while processing the flow.  Please contact your system administrator for more information."

// flowUnhandledTriggerError is the failure of a record-triggered after-save
// flow whose Create, Update, Delete or Get Records element faulted with no fault
// connector. Native R08, R11, R14, R16 and R17 (APIs 62.0 and 67.0, anonymous
// and deliver routes): the statement fails with the element's own status code
// and text, except a failed Get Records, which reports the generic fault. A
// delete, a lookup or a duplicate-rule rejection (rows in
// automation_residual_paths) adds an Error ID outside tests.
func flowUnhandledTriggerError(rule storage.FlowRule, fault *flowElementFault) (error, bool) {
	unavailableCreateField := fault.verb == "create" && fault.code == "INVALID_FIELD"
	// A row error of the created record (its trigger's addError or a
	// validation rule) fails the triggering save with that code, catchable,
	// nothing saved (NATIVE conformance/s043-flowcreate-fault/org.tsv:2-5
	// fn_anon, fa_anon anonymous 62.0 67.0).
	createdRowError := fault.verb == "create" && fault.code == "FIELD_CUSTOM_VALIDATION_EXCEPTION"
	if !unavailableCreateField && !createdRowError && !fault.unhandledCaptured() && !fault.requiredFieldCreateCaptured() {
		return nil, false
	}
	errorID := ""
	if !fault.inTest && (fault.verb == "delete" || fault.verb == "look up" || unavailableCreateField || fault.code == "DUPLICATES_DETECTED") || fault.triggerException {
		errorID = " Error ID: 0-0 (0)"
	}
	if fault.verb == flowApexActionVerb || fault.verb == flowEmailActionVerb {
		if !fault.inTest {
			errorID = " Error ID: 0-0 (0)"
		}
		detail := fault.text
		if fault.code != "CANNOT_EXECUTE_FLOW_TRIGGER" || (fault.verb != flowEmailActionVerb && fault.verb != flowApexActionVerb) {
			detail = "CANNOT_EXECUTE_FLOW_TRIGGER: " + detail
		}
		message := processFailureMessage(rule, unhandledFlowActionText(detail)+errorID)
		cause := dmlErrorf(fault.code, nil, "%s", message)
		var input *FlowActionInputError
		if errors.As(fault.err, &input) {
			// Every kind of save knows this failure of the whole group.
			return &FlowActionInputError{Cause: cause, Text: input.Text}, true
		}
		if len(fault.participants) != 0 || len(fault.rowTexts) != 0 {
			failed := make(map[storage.ID]bool, len(fault.participants))
			for _, request := range fault.participants {
				failed[request.Record.ID] = true
			}
			for id := range fault.rowTexts {
				failed[id] = true
			}
			failure := &ProcessFailure{Result: resultFromError("", cause), Failed: failed}
			for id, text := range fault.rowTexts {
				if failure.RowResults == nil {
					failure.RowResults = make(map[storage.ID]Result, len(fault.rowTexts))
				}
				text = processFailureMessage(rule, unhandledFlowActionText("CANNOT_EXECUTE_FLOW_TRIGGER: "+text)+errorID)
				failure.RowResults[id] = resultFromError("", dmlErrorf(fault.code, nil, "%s", text))
			}
			return failure, true
		}
		return &flowCoreRecordCreateFailure{cause: cause, saved: true, triggerException: fault.shared}, true
	}
	if fault.verb == "look up" || unavailableCreateField || fault.generic {
		message := processFailureMessage(rule, "<b>An unhandled fault has occurred in this flow</b><br>"+flowUnhandledGeneric+errorID)
		return &flowCoreRecordCreateFailure{cause: dmlErrorf("CANNOT_EXECUTE_FLOW_TRIGGER", nil, "%s", message), saved: unavailableCreateField || fault.generic}, true
	}
	detail := "This error occurred when the flow tried to " + fault.verb + " records: " + fault.code + ": " + fault.text +
		". You can look up ExceptionCode values in the SOAP API Developer Guide."
	// A trigger exception keeps the plain link text at every API
	// (nested-flow-partial/org.tsv:18-21, 50.0 to 68.0).
	// So does a row error of the created record (s043-flowcreate-fault/
	// org.tsv:2-5, 62.0 and 67.0).
	if fault.current && !fault.triggerException && !createdRowError {
		detail = fault.message
	}
	message := processFailureMessage(rule, "CANNOT_EXECUTE_FLOW_TRIGGER: "+detail+errorID)
	return &flowCoreRecordCreateFailure{cause: dmlErrorf(fault.code, nil, "%s", message), saved: fault.savedRowFailure(), triggerException: fault.triggerException}, true
}

// Unhandled action diagnostics occupy a full line in the enclosing
// failure. A fault connector still receives the bare action detail.
// NATIVE unhandled-apex-action internal/apextest/testdata/conformance/automation_residual_paths/org.tsv:778-780 istest 68.0
func unhandledFlowActionText(detail string) string {
	return detail + "\n"
}

// FlowUnhandledDetail is the FlowException message that Flow.Interview.start
// raises when an element faulted with no fault connector. Native anonymous-run rows
// for these elements: a test sees the element's text, any other run the generic text.
func FlowUnhandledDetail(err error) (string, bool) {
	var fault *flowElementFault
	if !errors.As(err, &fault) || !fault.unhandledCaptured() || fault.verb == flowApexActionVerb {
		return "", false
	}
	if fault.notification && fault.inTest {
		return unhandledFlowActionText(fault.text), true
	}
	if fault.verb == flowEmailActionVerb {
		if fault.code != "CANNOT_EXECUTE_FLOW_TRIGGER" {
			return "", false
		}
		if fault.inTest {
			return fault.text, true
		}
	}
	if !fault.inTest {
		return " An unhandled fault has occurred in this flow  " + flowUnhandledGeneric, true
	}
	if fault.verb == "look up" {
		// A native anonymous-run row words this link differently from the other elements.
		return "This error occurred when the flow tried to look up records: " + fault.text +
			". You can look up ExceptionCode values in the <a href='https://developer.salesforce.com/docs/atlas.en-us.api.meta/api/sforce_api_calls_concepts_core_data_objects.htm#'>SOAP API Developer Guide .", true
	}
	return strings.Replace(fault.saveDetail(), "</a>", " ", 1), true
}

// unhandledCaptured is true for the element failures whose unhandled form has
// native rows: Update, Delete and Get Records, and a Create Records rejected with
// STRING_TOO_LONG (R16 and R17). Rows 01-06 cover the other Create codes
// and the reference-type rejections only with a fault connector, so those keep
// their earlier behavior when nothing catches them.
// requiredFieldCreateCaptured marks a Create Records element rejected with
// REQUIRED_FIELD_MISSING inside a record-triggered after-save flow. Native rows
// (flow_create_unset_variable_reference/org.tsv, test route, API 62.0 and
// 67.0) fail the statement with the element's own text. Autolaunched flows keep
// their existing behavior.
func (f *flowElementFault) requiredFieldCreateCaptured() bool {
	return f.verb == "create" && f.code == "REQUIRED_FIELD_MISSING" && f.inTest
}

func (f *flowElementFault) unhandledCaptured() bool {
	if f.verb == "" {
		return false
	}
	if f.verb == flowApexActionVerb || f.verb == flowEmailActionVerb {
		return true
	}
	return f.verb != "create" || f.code == "STRING_TOO_LONG" || f.code == flowEmptyCheckboxCode || f.code == "DUPLICATES_DETECTED" || f.triggerException || f.triggerAddError || f.testRequiredFieldCreate()
}
