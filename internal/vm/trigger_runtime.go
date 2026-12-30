package vm

import (
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/storage"
)

type eventBusTriggerContext struct {
	value         Value
	replayIDs     map[string]struct{}
	checkpoint    string
	hasCheckpoint bool
}

type eventBusTriggerRetryError struct {
	cause     error
	records   []storage.Record
	retries   int
	handled   bool
	retryable bool
}

func (e *eventBusTriggerRetryError) Error() string {
	return e.cause.Error()
}

func (e *eventBusTriggerRetryError) Unwrap() error {
	return e.cause
}

func (vm *VM) wrapEventBusTriggerFailure(trigger Trigger, records []storage.Record, err error) error {
	if !hasSuffixFold(trigger.Object, "__e") || vm.eventBusTriggerContext == nil {
		return err
	}
	retryRecords := append([]storage.Record(nil), records...)
	if vm.eventBusTriggerContext.hasCheckpoint {
		for index, record := range records {
			if recordFieldString(record, "ReplayId") == vm.eventBusTriggerContext.checkpoint {
				retryRecords = append([]storage.Record(nil), records[index+1:]...)
				break
			}
		}
	}
	retryable := false
	var thrown *apexThrowError
	if errors.As(err, &thrown) {
		retryable = strings.EqualFold(thrown.value.Type, "eventbus.RetryableException")
	}
	var runtime *RuntimeError
	if errors.As(err, &runtime) {
		retryable = retryable || strings.EqualFold(runtime.Type, "eventbus.RetryableException")
	}
	return &eventBusTriggerRetryError{
		cause: err, records: retryRecords,
		retries:   int(vm.eventBusTriggerContext.value.Fields["retries"].Int),
		handled:   retryable || vm.eventBusTriggerContext.hasCheckpoint,
		retryable: retryable,
	}
}

// A trigger exception fails the entire DML batch, unlike a row's addError.
// Keep its cause separate so fatal VM errors retain their original boundary.
type triggerExecutionError struct {
	cause  error
	detail string
}

func (e *triggerExecutionError) Error() string { return e.detail }
func (e *triggerExecutionError) Unwrap() error { return e.cause }

// triggerDepthUnwind is the depth failure while it leaves the nested trigger
// activations. Natively no Apex catch in an inner activation observes it: it
// reaches the DML statement in the outermost trigger, which sees a catchable
// DmlException or a failed SaveResult (trigger_depth_unwind, test_boundary_edges
// trm_catch and trm_partial). It deliberately has no Unwrap to the exception,
// so the Apex try/catch machinery cannot intercept it on the way out.
type triggerDepthUnwind struct{ failure *triggerExecutionError }

func (e *triggerDepthUnwind) Error() string { return e.failure.detail }

// triggerActivation is one running trigger event, for the depth failure text.
type triggerActivation struct{ object, timing, operation string }

func triggerEventName(timing, operation string) string {
	return strings.ToUpper(timing[:1]) + timing[1:] + strings.ToUpper(operation[:1]) + operation[1:]
}

func (vm *VM) wrapTriggerExecutionError(trigger Trigger, err error) error {
	if hasSuffixFold(trigger.Object, "__e") {
		return err
	}
	var depthFailure *apexThrowError
	if errors.As(err, &depthFailure) && vm.triggerDepth > 1 && strings.Contains(exceptionMessage(depthFailure.value), ": maximum trigger depth exceeded\n") {
		// Only the outermost activation wraps the depth failure.
		return err
	}
	var flowFailure *invocableFlowCallerTriggerFailure
	if errors.As(err, &flowFailure) {
		return err
	}
	var thrown *apexThrowError
	var value Value
	var stack []callFrame
	var fault *RuntimeError
	if errors.As(err, &fault) && (fault.Type == "System.AssertException" && fault.stackText != "" || fault.charEscapeFault) {
		// An assertion fails the DML like any trigger exception (native rows,
		// APIs 62 and 67); no Apex catch inside the trigger can intercept it.
		// A malformed getChars escape does the same (g2p_neighbor_probes
		// trig_bad, APIs 63-68).
		frames := fault.stackTraceText(false)
		event := strings.ToUpper(trigger.Timing[:1]) + trigger.Timing[1:] + strings.ToUpper(trigger.Operation[:1]) + trigger.Operation[1:]
		detail := trigger.Name + ": execution of " + event + "\n\ncaused by: " + fault.Type + ": " + fault.Message + "\n\n" + frames
		return &triggerExecutionError{cause: err, detail: detail}
	}
	if errors.As(err, &thrown) {
		value, stack = thrown.value, thrown.stack
	} else {
		message, readonly := triggerReadOnlyMessage(err)
		if !readonly {
			return err
		}
		value = Object("System.FinalException")
		value.Fields["message"] = String(strings.TrimPrefix(message, "System.FinalException: "))
	}
	if len(stack) == 0 {
		stack = vm.rawStackFrames()
	}
	value = annotateExceptionContext(value, stack)
	event := strings.ToUpper(trigger.Timing[:1]) + trigger.Timing[1:] + strings.ToUpper(trigger.Operation[:1]) + trigger.Operation[1:]
	detail := trigger.Name + ": execution of " + event + "\n\ncaused by: " + vm.exceptionQualifiedTypeName(value.Type) + ": " + exceptionMessage(value) + "\n\n" + value.Fields["__stackTrace"].Text
	return &triggerExecutionError{cause: err, detail: detail}
}

// An after-insert addError rolls the row back, so its failure names no record
// id in the DmlException text or the SaveResult (native rows, APIs 62 and 67).
func triggerSObjectFailures(trigger Trigger, records []storage.Record, values []Value) []dml.Result {
	failures := dmlResultsFromSObjectErrors(records, values)
	for i := range failures {
		if failures[i].Error == "" {
			continue
		}
		failures[i].TriggerAddError = true
		if trigger.Timing == triggerTimingAfter && trigger.Operation == "insert" {
			failures[i].ID = ""
		}
	}
	return failures
}

func (vm *VM) triggerDMLFailure(op string, allOrNone bool, records []storage.Record, prior []dml.Result, input Value, rowOffset int, err error) ([]dml.Result, error) {
	var failure *triggerExecutionError
	if !errors.As(err, &failure) {
		return nil, dmlExceptionFromTriggerError(op, err)
	}
	failures := make([]dml.Result, len(records))
	for i, record := range records {
		failures[i] = dmlFailure(record.ID, failure.detail, "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil)
		failures[i].TriggerException = true
	}
	if hasDMLFailures(prior) {
		failures = mergeDMLResults(prior, failures)
	}
	if !allOrNone {
		return failures, nil
	}
	// The DmlException belongs to the DML statement: its stack is the caller's
	// and it has no cause. The trigger exception's frames appear only in the
	// message text (C11 capture, APIs 62 and 67).
	dmlErr := rowDMLExceptionAt(op, failures, vm.dmlExceptionObjectTypes(input), rowOffset)
	if thrown, ok := dmlErr.(*apexThrowError); ok {
		thrown.value.Fields[triggerThrowField] = String(failure.detail)
	}
	return nil, vm.qualifyAnonymousTriggerDMLException(dmlErr)
}

// triggerThrowField marks the DmlException of a statement whose trigger threw
// and holds the row error of that exception.
const triggerThrowField = "__triggerThrow"

// TriggerThrow lets a Flow tell such a statement from a refused row.
func (e *apexThrowError) TriggerThrow() (string, bool) {
	detail, ok := e.value.Fields[triggerThrowField]
	return detail.Text, ok
}

// Both a failed trigger and a trigger's addError surface as System.DmlException
// at the anonymous DML statement (trigger_assert_wrap/org.tsv, anonunc_*).
func (vm *VM) qualifyAnonymousTriggerDMLException(dmlErr error) error {
	if vm.testContext == nil && vm.currentClass == "" && vm.currentMethod.ClassName == "" && !vm.currentTrigger {
		thrown := dmlErr.(*apexThrowError)
		thrown.value.Type = exceptionQualifiedTypeName(thrown.value.Type)
	}
	return dmlErr
}

func dmlExceptionFromTriggerError(op string, err error) error {
	message, refused := triggerErrorRefusal(err)
	if !refused {
		return err
	}
	return databaseDMLException(op, []dml.Result{{Error: message, StatusCode: "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY"}}, nil)
}

// triggerErrorRefusal returns the text of the row error that a trigger's
// exception becomes, and false for an error that passes the statement unchanged.
func triggerErrorRefusal(err error) (string, bool) {
	var thrown *apexThrowError
	message := err.Error()
	if errors.As(err, &thrown) {
		if detail := exceptionMessage(thrown.value); detail != "" {
			message = detail
		}
		if strings.Contains(message, ": maximum trigger depth exceeded\n") {
			// The depth failure reaches each enclosing DML statement as the
			// same DmlException (test_boundary_edges tr_depth).
			return "", false
		}
	} else if _, readonly := triggerReadOnlyMessage(err); !readonly {
		return "", false
	}
	// A trigger failure is a row-bearing DmlException,
	// including uncatchable readonly failures from a trigger context.
	return message, true
}

// Read-only trigger failures escape Apex catches but become row-bearing DML
// failures at the trigger boundary. Other fatal runtime errors stay fatal.
func triggerReadOnlyMessage(err error) (string, bool) {
	message := err.Error()
	var runtimeErr *RuntimeError
	if errors.As(err, &runtimeErr) {
		switch runtimeErr.Type {
		case "System.FinalException":
			message = runtimeErr.Error()
		case "RuntimeError":
			message = runtimeErr.Message
		default:
			return "", false
		}
	}
	switch message {
	case "System.FinalException: Record is read-only", "System.FinalException: Collection is read-only":
		return message, true
	default:
		return "", false
	}
}

func (vm *VM) inAfterUndeleteTrigger() bool {
	if vm == nil || vm.triggerGlobals == nil {
		return false
	}
	isAfter, ok := vm.triggerGlobals["Trigger.isAfter"]
	if !ok || isAfter.Kind != ValueBool || !isAfter.Bool {
		return false
	}
	isUndelete, ok := vm.triggerGlobals["Trigger.isUndelete"]
	return ok && isUndelete.Kind == ValueBool && isUndelete.Bool
}
func mergeAfterTriggerDMLResults(results, afterFailures []dml.Result) []dml.Result {
	out := append([]dml.Result(nil), results...)
	failureIndex := 0
	for i, result := range out {
		if !result.Success {
			continue
		}
		if failureIndex >= len(afterFailures) {
			break
		}
		failure := afterFailures[failureIndex]
		failureIndex++
		if !failure.Success && failure.Error != "" {
			out[i] = failure
		}
	}
	return out
}
func filterAfterTriggerRecords(records []storage.Record, failures []dml.Result) []storage.Record {
	if !hasDMLFailures(failures) {
		return records
	}
	out := make([]storage.Record, 0, len(records))
	for i, record := range records {
		if i < len(failures) && !failures[i].Success && failures[i].Error != "" {
			continue
		}
		out = append(out, record)
	}
	return out
}
func (vm *VM) hasAfterTriggerForDML(op string, records []storage.Record) bool {
	return vm.hasTriggerForDML(triggerTimingAfter, op, records)
}

func (vm *VM) hasTriggersForDML(op string, records []storage.Record) bool {
	return vm.hasTriggerForDML(triggerTimingBefore, op, records) || vm.hasAfterTriggerForDML(op, records)
}

func (vm *VM) hasTriggerForDML(timing, op string, records []storage.Record) bool {
	if vm == nil || len(records) == 0 {
		return false
	}
	triggerOp := op
	if strings.EqualFold(op, "upsert") {
		triggerOp = "update"
	}
	if len(vm.Triggers) == 0 {
		return false
	}
	seenRecordObjects := make(map[string]bool)
	for i, record := range records {
		if i > 0 && record.Object == records[i-1].Object {
			continue
		}
		objectName := strings.TrimSpace(record.Object)
		key := strings.ToLower(objectName)
		if key == "" || seenRecordObjects[key] {
			continue
		}
		seenRecordObjects[key] = true
		if len(vm.triggersForOperation(objectName, timing, triggerOp)) > 0 {
			return true
		}
	}
	return false
}

func (vm *VM) storeTriggerRecords(objectName string, records []storage.Record) error {
	if vm == nil || vm.Org == nil || len(records) == 0 {
		return nil
	}
	storage.EnsureMutableObjectRecords(vm.Org, objectName)
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return fmt.Errorf("unknown object %s", objectName)
	}
	for _, record := range records {
		if record.ID == "" {
			continue
		}
		storedID, stored, ok := storage.LookupRecordByID(object.Records, record.ID)
		if !ok {
			return fmt.Errorf("record %s does not exist", record.ID)
		}
		merged := stored.Clone()
		if merged.Fields == nil {
			merged.Fields = make(map[string]storage.Value)
		}
		if merged.ExplicitNulls == nil {
			merged.ExplicitNulls = make(map[string]bool)
		}
		for field, value := range record.Fields {
			merged.Fields[field] = value.Clone()
			delete(merged.ExplicitNulls, field)
		}
		for field, isNull := range record.ExplicitNulls {
			if !isNull {
				continue
			}
			delete(merged.Fields, field)
			merged.ExplicitNulls[field] = true
		}
		merged.System = stored.System
		preserveReadOnlyCalculatedFields(object.Definition, &merged, stored)
		object.PutRecord(storedID, merged)
	}
	vm.Org.Objects[objectName] = object
	return nil
}
func (vm *VM) hydrateUpdateTriggerRecords(records, before []storage.Record) []storage.Record {
	if vm == nil || vm.Org == nil || len(records) == 0 || len(before) != len(records) {
		return records
	}
	out := make([]storage.Record, 0, len(records))
	for i, record := range records {
		objectName := record.Object
		var definition storage.ObjectDefinition
		if canonical, ok := vm.resolveObjectName(record.Object); ok {
			objectName = canonical
		}
		if object, ok := vm.Org.Objects[objectName]; ok {
			definition = object.Definition
		}
		merged := before[i].Clone()
		if strings.EqualFold(objectName, "Order") {
			// A stored null AccountId reads as null but is not a request to
			// clear the account. Overlay the caller's fields below so an
			// explicit clear or a subsequent automation assignment survives.
			for field := range merged.ExplicitNulls {
				if strings.EqualFold(field, "AccountId") {
					delete(merged.ExplicitNulls, field)
				}
			}
			for field, value := range merged.Fields {
				if value.Kind == storage.ValueNull && strings.EqualFold(field, "AccountId") {
					delete(merged.Fields, field)
				}
			}
		}
		if record.DMLNameUnassigned() {
			merged.MarkDMLNameUnassigned()
		}
		if record.System.OwnerID != "" {
			merged.System.OwnerID = record.System.OwnerID
		}
		if merged.Object == "" {
			merged.Object = record.Object
		}
		if record.ID != "" {
			merged.ID = record.ID
		}
		if merged.Fields == nil {
			merged.Fields = make(map[string]storage.Value)
		}
		if merged.ExplicitNulls == nil {
			merged.ExplicitNulls = make(map[string]bool)
		}
		for field, value := range record.Fields {
			deleteVMStorageFieldAlias(definition, vm.Org.Namespace, merged.Fields, field)
			deleteVMStorageNullAlias(definition, vm.Org.Namespace, merged.ExplicitNulls, field)
			merged.Fields[field] = value.Clone()
			delete(merged.ExplicitNulls, field)
		}
		for field, isNull := range record.ExplicitNulls {
			if isNull {
				deleteVMStorageFieldAlias(definition, vm.Org.Namespace, merged.Fields, field)
				deleteVMStorageNullAlias(definition, vm.Org.Namespace, merged.ExplicitNulls, field)
				delete(merged.Fields, field)
				merged.ExplicitNulls[field] = true
			}
		}
		merged.LoadedReferences = nil
		if len(record.LoadedReferences) > 0 {
			merged.LoadedReferences = make(map[string]storage.ID, len(record.LoadedReferences))
			for field, id := range record.LoadedReferences {
				merged.LoadedReferences[field] = id
			}
		}
		vm.populateCalculatedTriggerFields(&merged)
		out = append(out, merged)
	}
	return out
}

// applyTriggerFormulaSurface puts the Trigger.new and Trigger.old records on
// the trigger read surface (org capture blank_text_formula: a before-update
// Trigger.new formula follows the new inputs, Trigger.old the old values,
// JSON.serialize carries the computed value, a one-space result stays one
// space and BR() reads _BR_ENCODED_). A hydrated before-update record keeps
// the formula values populateCalculatedTriggerFields computed from its new
// inputs, with the values that read differently on the trigger surface
// replaced, so its reads stay direct. Any other formula value is removed so a
// read computes the formula from the record's own snapshot. The storage
// records keep their stored-surface values for the save path.
func (vm *VM) applyTriggerFormulaSurface(objectName string, ctx map[string]Value, records []storage.Record) {
	if vm == nil || vm.Org == nil {
		return
	}
	canonical, ok := vm.resolveObjectName(objectName)
	if !ok {
		return
	}
	definition := vm.Org.Objects[canonical].Definition
	if !objectDefinitionHasFormulaField(definition) {
		return
	}
	for _, name := range []string{"Trigger.new", "Trigger.old"} {
		list := ctx[name]
		if list.Kind != ValueList {
			continue
		}
		for i, value := range list.Coll.GetList() {
			if value.Kind != ValueObject {
				continue
			}
			if name == "Trigger.new" && i < len(records) && records[i].TriggerFormulasMaterialized() {
				for field, formula := range records[i].TriggerFormulas() {
					value.Fields[field] = vmValueFromStorage(formula)
				}
				continue
			}
			for field := range value.Fields {
				if fieldDef, ok := definition.Fields[field]; ok && fieldDef.Type == storage.FieldCalculated && strings.TrimSpace(fieldDef.Formula) != "" {
					delete(value.Fields, field)
				}
			}
		}
	}
}

func objectDefinitionHasFormulaField(definition storage.ObjectDefinition) bool {
	for _, field := range definition.Fields {
		if field.Type == storage.FieldCalculated && strings.TrimSpace(field.Formula) != "" {
			return true
		}
	}
	return false
}

func (vm *VM) populateCalculatedTriggerFields(record *storage.Record) {
	if vm == nil || vm.Org == nil || record == nil || record.Object == "" {
		return
	}
	objectName := record.Object
	if canonical, ok := vm.resolveObjectName(record.Object); ok {
		objectName = canonical
		record.Object = canonical
	}
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return
	}
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	for name, field := range object.Definition.Fields {
		if field.Type != storage.FieldCalculated || strings.TrimSpace(field.Formula) == "" {
			continue
		}
		surfaces, ok := dml.EvaluateRecordFormulaSurfacesInOrg(field.Formula, field, vm.Org, object.Definition, *record, vm.formulaEvaluationOptions())
		if !ok {
			continue
		}
		record.MarkTriggerFormulasMaterialized()
		if surfaces.Differs {
			if surfaces.TriggerNull {
				record.SetTriggerFormula(name, storage.NullValue())
			} else {
				record.SetTriggerFormula(name, surfaces.Trigger)
			}
		}
		if surfaces.StoredNull {
			delete(record.Fields, name)
			if record.ExplicitNulls == nil {
				record.ExplicitNulls = make(map[string]bool)
			}
			record.ExplicitNulls[name] = true
			continue
		}
		record.Fields[name] = surfaces.Stored
		if record.ExplicitNulls != nil {
			delete(record.ExplicitNulls, name)
		}
	}
}

type triggerWriteObserver func(trigger Trigger, index int, before, after storage.Record)

func (vm *VM) runTriggers(timing, op string, records, oldRecords []storage.Record, result *Result, observers ...triggerWriteObserver) ([]dml.Result, error) {
	return vm.runEachTrigger(timing, op, records, func(trigger Trigger) ([]dml.Result, error) {
		return vm.runTrigger(trigger, records, oldRecords, result, observers...)
	})
}

// runEachTrigger calls run for each matching trigger in order and stops at the
// first error.
func (vm *VM) runEachTrigger(timing, op string, records []storage.Record, run func(Trigger) ([]dml.Result, error)) ([]dml.Result, error) {
	if len(records) == 0 {
		return nil, nil
	}
	object := records[0].Object
	triggers := vm.triggersForOperation(object, timing, op)
	if len(triggers) == 0 {
		return nil, nil
	}
	if vm.triggerDepth >= maxTriggerDepth {
		// test_boundary_edges tr_depth (APIs 62 and 67): the depth failure names
		// the trigger and lists each active activation.
		var detail strings.Builder
		detail.WriteString(triggers[0].Name + ": maximum trigger depth exceeded")
		for _, activation := range vm.triggerActivations {
			detail.WriteString("\n" + strings.TrimSuffix(activation.object, "__c") + " trigger event " + triggerEventName(activation.timing, activation.operation))
		}
		failure := &triggerExecutionError{cause: newExceptionError("DmlException", detail.String()), detail: detail.String()}
		if vm.triggerDepth > 1 {
			return nil, &triggerDepthUnwind{failure: failure}
		}
		return nil, failure
	}
	if vm.triggerDepth == 0 {
		vm.outerTriggerLimits = vm.limits
	} else if vm.triggerDepth == 1 {
		vm.innerTriggerLimits = vm.limits
	}
	vm.triggerDepth++
	// The text is built only for a depth failure; this runs for every trigger event.
	vm.triggerActivations = append(vm.triggerActivations, triggerActivation{object: object, timing: triggers[0].Timing, operation: triggers[0].Operation})
	savepoint, floor := vm.nextSavepoint, vm.savepointFloor
	vm.savepointFloor = savepoint + 1
	defer func() {
		vm.savepointFloor = floor
		vm.releaseTriggerSavepoints(savepoint)
		vm.triggerDepth--
		vm.triggerActivations = vm.triggerActivations[:len(vm.triggerActivations)-1]
	}()
	failures := make([]dml.Result, len(records))
	for _, trigger := range triggers {
		triggerFailures, err := run(trigger)
		if err != nil {
			var unwind *triggerDepthUnwind
			if vm.triggerDepth == 2 && errors.As(err, &unwind) {
				// This activation was started by the DML statement of the
				// outermost trigger: the failure surfaces there. The aborted chain's
				// statements and queries are not counted, the outermost trigger's own
				// up to that statement are (native review1 hd_swallow rows).
				vm.restoreDepthCounters(vm.innerTriggerLimits)
				vm.depthFailureSurfaced = true
				return nil, unwind.failure
			}
			if vm.triggerDepth == 1 && vm.depthFailureSurfaced {
				vm.depthFailureSurfaced = false
				// Uncaught in the outermost trigger: its own work goes too
				// (d2_limits: the caller sees only its own statements).
				vm.restoreDepthCounters(vm.outerTriggerLimits)
			}
			return nil, err
		}
		mergeDMLFailuresInPlace(failures, triggerFailures)
	}
	if vm.triggerDepth == 1 {
		vm.depthFailureSurfaced = false
	}
	if hasDMLFailures(failures) {
		return failures, nil
	}
	return nil, nil
}

// releaseTriggerSavepoints ends the savepoints that a trigger run has set. A
// savepoint belongs to the run that sets it: no caller, no nested trigger and no
// later event of the same statement can roll back to it.
//
// NATIVE upsert_order/org.tsv savepointKept, savepointNested, savepointThen and
// savepointDelete rows, @IsTest at 50.0, 62.0, 67.0 and 68.0
func (vm *VM) releaseTriggerSavepoints(before int) {
	if vm.nextSavepoint == before {
		return
	}
	for id, order := range vm.savepointOrder {
		if order <= before {
			continue
		}
		vm.discardSavepoint(id)
		if vm.boundaryReleasedSavepoints == nil {
			vm.boundaryReleasedSavepoints = make(map[string]bool)
		}
		vm.boundaryReleasedSavepoints[id] = true
	}
}

func (vm *VM) triggersForOperation(object, timing, op string) []Trigger {
	vm.ensureMetadataCacheGeneration()
	if vm == nil {
		return nil
	}
	if vm.triggerMatchCache == nil {
		vm.triggerMatchCache = newTriggerMatchCache()
	}
	cacheKey := strings.ToLower(object) + "|" + timing + "|" + op
	if cached, ok := vm.triggerMatchCache.load(cacheKey); ok {
		return cached
	}
	triggers := make([]Trigger, 0, len(vm.Triggers[object]))
	seenTriggers := make(map[string]bool)
	for triggerObject, candidates := range vm.Triggers {
		for _, trigger := range candidates {
			if trigger.Timing == timing && trigger.Operation == op && vm.triggerObjectMatches(triggerObject, object, trigger.Namespace) {
				key := trigger.Name + "|" + trigger.File + "|" + trigger.Timing + "|" + trigger.Operation
				if seenTriggers[key] {
					continue
				}
				seenTriggers[key] = true
				triggers = append(triggers, trigger)
			}
		}
	}
	vm.triggerMatchCache.store(cacheKey, triggers)
	return triggers
}
func newTriggerMatchCache() *triggerMatchCache {
	return &triggerMatchCache{entries: make(map[string][]Trigger)}
}
func (vm *VM) normalizeBeforeInsertTriggerText(records []storage.Record, externalIDField string) {
	if len(records) == 0 {
		return
	}
	object := records[0].Object
	if len(vm.triggersForOperation(object, triggerTimingBefore, "insert")) == 0 {
		return
	}
	objectName, ok := vm.resolveObjectName(object)
	if !ok {
		return
	}
	definition := vm.Org.Objects[objectName].Definition
	matchField := ""
	if externalIDField != "" {
		// The upsert rows cover a custom object and an explicit Text external
		// ID. Keep that match key intact until the engine resolves it.
		if !hasSuffixFold(objectName, "__c") || storage.IsCustomSettingDefinition(definition) || vm.hasBeforeSaveFlowForDML(records) {
			return
		}
		matchField, ok = storage.ResolveFieldName(definition, vm.Org.Namespace, externalIDField)
		field := definition.Fields[matchField]
		if !ok || !field.ExternalID || field.Type != storage.FieldString || !strings.EqualFold(field.DisplayType, "STRING") || field.AutoNumber {
			return
		}
	}
	for i := range records {
		dml.NormalizeTriggerTextWrites(definition, vm.Org.Namespace, &records[i], matchField, nil)
	}
}

// Normalize supplied update values before hydrating Trigger.new so fields
// omitted from the DML input retain their stored values.
func (vm *VM) normalizeBeforeUpdateTriggerText(records []storage.Record, targets []*Value) {
	if len(vm.Triggers) == 0 {
		return
	}
	for i := range records {
		record := &records[i]
		if len(vm.triggersForOperation(record.Object, triggerTimingBefore, "update")) == 0 {
			continue
		}
		objectName, ok := vm.resolveObjectName(record.Object)
		if !ok {
			continue
		}
		caller := *targets[i]
		dml.NormalizeTriggerTextWrites(vm.Org.Objects[objectName].Definition, vm.Org.Namespace, record, "", func(field string) bool {
			return dmlAccessibleSObject(caller) || !vm.queriedSObjectFieldsIncludes(caller, field) || isUserSetSObjectField(caller, field)
		})
	}
}

func (vm *VM) runListTriggers(timing, op string, records, oldRecords []storage.Record, listType string, result *Result, observers ...triggerWriteObserver) ([]dml.Result, error) {
	if listType == "" {
		return vm.runTriggers(timing, op, records, oldRecords, result, observers...)
	}
	return vm.runEachTrigger(timing, op, records, func(trigger Trigger) ([]dml.Result, error) {
		heap := vm.listTriggerHeap(trigger, len(records), listType)
		return vm.runTriggerBody(trigger, records, oldRecords, result, heap, observers...)
	})
}

// The old and new rows must always describe the same caller position.
func triggerRowsAt(records, oldRecords []storage.Record, indices []int) ([]storage.Record, []storage.Record) {
	rows := make([]storage.Record, 0, len(indices))
	old := make([]storage.Record, 0, min(len(indices), len(oldRecords)))
	for _, index := range indices {
		rows = append(rows, records[index])
		if index < len(oldRecords) {
			old = append(old, oldRecords[index])
		}
	}
	return rows, old
}

func (vm *VM) runTriggersByObject(timing, op string, records, oldRecords []storage.Record, groupLimit int, byID bool, apexListType string, result *Result) ([]dml.Result, []storage.Record, error) {
	return vm.runTriggerGroups(timing, op, records, oldRecords, groupLimit, byID, func(rows, old []storage.Record) ([]dml.Result, error) {
		if timing == triggerTimingBefore && op == "insert" {
			vm.normalizeBeforeInsertTriggerText(rows, "")
		}
		return vm.runListTriggers(timing, op, rows, old, apexListType, result)
	})
}

// Gather old and new rows together and return edits and errors in caller order.
func (vm *VM) runTriggerGroups(timing, op string, records, oldRecords []storage.Record, groupLimit int, byID bool, runGroup func([]storage.Record, []storage.Record) ([]dml.Result, error)) ([]dml.Result, []storage.Record, error) {
	if len(records) == 0 {
		return nil, records, nil
	}
	var groups [][]int
	if (groupLimit == 0 || len(records) <= groupLimit || hasSuffixFold(records[0].Object, "__e")) && recordsShareSingleObject(records) {
		if byID && len(records) > 1 {
			if len(vm.triggersForOperation(records[0].Object, timing, op)) == 0 {
				return nil, records, nil
			}
			if order := triggerRowOrder(records); order != nil {
				groups = [][]int{order}
			}
		}
		if groups == nil {
			groupFailures, err := runGroup(records, oldRecords)
			return groupFailures, records, err
		}
	} else {
		if !vm.hasTriggerForDML(timing, op, records) {
			return nil, records, nil
		}
		groups = groupedRecordIndicesByObject(records, groupLimit)
		if byID {
			for _, indices := range groups {
				if len(indices) > 1 && len(vm.triggersForOperation(records[indices[0]].Object, timing, op)) != 0 {
					sortRowsByID(records, indices)
				}
			}
		}
	}
	failures := make([]dml.Result, len(records))
	updated := append([]storage.Record(nil), records...)
	for _, indices := range groups {
		groupRecords, groupOldRecords := triggerRowsAt(records, oldRecords, indices)
		groupFailures, err := runGroup(groupRecords, groupOldRecords)
		if err != nil {
			return nil, records, err
		}
		for groupIndex, index := range indices {
			if groupIndex < len(groupRecords) {
				updated[index] = groupRecords[groupIndex]
			}
			if groupIndex < len(groupFailures) && !groupFailures[groupIndex].Success && groupFailures[groupIndex].Error != "" {
				failures[index] = groupFailures[groupIndex]
			}
		}
	}
	if hasDMLFailures(failures) {
		return failures, updated, nil
	}
	return nil, updated, nil
}

// SetTriggerSourceErrors installs request-specific compile errors for trigger files.
func (vm *VM) SetTriggerSourceErrors(errorsByFile map[string]error) {
	vm.triggerSourceErrors = maps.Clone(errorsByFile)
}

func (vm *VM) logTriggerID(trigger Trigger) storage.ID {
	if strings.EqualFold(vm.logToolingOrg.Namespace, trigger.Namespace) {
		for _, record := range vm.logToolingOrg.Objects["ApexTrigger"].Records {
			if strings.EqualFold(record.Fields["Name"].String, trigger.Name) {
				return record.ID
			}
		}
	}
	if vm.Org != nil {
		for _, record := range vm.Org.Objects["ApexTrigger"].Records {
			if strings.EqualFold(record.Fields["Name"].String, trigger.Name) &&
				strings.EqualFold(record.Fields["NamespacePrefix"].String, trigger.Namespace) {
				return record.ID
			}
		}
	}
	return ""
}

func (vm *VM) runTrigger(trigger Trigger, records, oldRecords []storage.Record, result *Result, observers ...triggerWriteObserver) ([]dml.Result, error) {
	return vm.runTriggerBody(trigger, records, oldRecords, result, nil, observers...)
}

func (vm *VM) runTriggerBody(trigger Trigger, records, oldRecords []storage.Record, result *Result, heap *triggerHeap, observers ...triggerWriteObserver) ([]dml.Result, error) {
	if vm.triggerSourceErrors != nil {
		if err := vm.triggerSourceErrors[filepath.Clean(trigger.File)]; err != nil {
			return nil, err
		}
	}
	if err := vm.checkSourceUnit(trigger.File); err != nil {
		return nil, err
	}
	vm.work.triggerRuns++
	if vm.logToolingOrg != nil {
		event := triggerEventName(trigger.Timing, trigger.Operation)
		object := strings.TrimSuffix(trigger.Object, "__c")
		unit := trigger.Name + " on " + object + " trigger event " + event + "|__sfdc_trigger/" + trigger.Name
		finish := vm.beginLogCodeUnit(result, unit, vm.logTriggerID(trigger), true)
		defer finish()
	}
	appendTraceLazy(result, "apex.trigger."+trigger.Name, "apex.trigger", func() map[string]any {
		return vm.traceTriggerArgs(trigger, len(records))
	})
	leaveBeforeUpdate := vm.enterBeforeUpdateTrigger(trigger, records)
	defer leaveBeforeUpdate()
	mutationSeqBefore := vm.collectionMutationSeq
	caller := vm.Globals
	callerTypes := vm.VarTypes
	callerFinals := vm.finalLocals
	callerClosedLocals, callerBindRoute, callerBindFrame := vm.closedSOQLLocals, vm.dynamicSOQLBindRoute, vm.bindFrame
	callerHeapLoops := vm.heapLoops
	callerClass := vm.currentClass
	callerNamespace := vm.currentNamespace
	callerMethod := vm.currentMethod
	callerTrigger := vm.currentTrigger
	enclosingTrigger := vm.activeTrigger
	callerEventBusContext := vm.eventBusTriggerContext
	callerTriggerGlobals, callerTriggerTypes, callerTriggerHidden := vm.triggerGlobals, vm.triggerTypes, vm.triggerHidden
	callerTriggerNamespaces := vm.activeTriggerNamespaces
	callerStatement := vm.currentStatement
	callerHasStatement := vm.hasStatement
	callerSource := vm.currentSource
	callerCallPos := vm.callPos
	vm.callPos = 0
	frame := triggerContext(trigger, records, oldRecords)
	if trigger.Timing == triggerTimingBefore && trigger.Operation == "insert" && vm.Org != nil {
		vm.defaultTriggerOwners(frame["Trigger.new"].Coll.GetList(), records)
	}
	vm.applyOrderBeforeInsertTriggerStatusCode(trigger, frame["Trigger.new"].Coll.GetList(), records)
	vm.applyTriggerFormulaSurface(trigger.Object, frame, records)
	vm.materializePlatformEventTriggerNumbers(trigger.Object, frame)
	vm.Globals = frame
	vm.VarTypes = make(map[string]string)
	vm.finalLocals = nil
	vm.closedSOQLLocals, vm.dynamicSOQLBindRoute, vm.bindFrame = nil, "", bindFrameState{}
	vm.heapLoops = heapLoopFrame{trigger: heap, writes: callerHeapLoops.writes}
	vm.triggerGlobals, vm.triggerTypes, vm.triggerHidden = frame, vm.VarTypes, triggerHidden{}
	vm.activeTrigger = &trigger
	if trigger.LocalMethods != nil {
		vm.declareTriggerVariables(trigger.Program.Instructions)
	}
	vm.currentClass = trigger.owner()
	vm.currentNamespace = strings.TrimSpace(trigger.Namespace)
	defer vm.enterScratchUngrantedCaller(callerMethod.endpointAPIVersion())()
	vm.currentMethod = Method{
		Name:                trigger.Name,
		Program:             ir.Program{TrimmedLines: trigger.Program.TrimmedLines},
		ClassName:           vm.currentClass,
		Namespace:           vm.currentNamespace,
		File:                trigger.File,
		APIVersion:          trigger.APIVersion,
		SavedAPIVersion:     trigger.SavedAPIVersion,
		triggerLocalMethods: trigger.LocalMethods,
		isTrigger:           true,
		triggerObject:       trigger.Object,
	}
	vm.currentTrigger = true
	vm.typeContextNow = nil
	vm.eventBusTriggerContext = nil
	if hasSuffixFold(trigger.Object, "__e") {
		replayIDs := make(map[string]struct{}, len(records))
		for _, record := range records {
			replayIDs[recordFieldString(record, "ReplayId")] = struct{}{}
		}
		vm.eventBusTriggerContext = &eventBusTriggerContext{
			value:     Object("eventbus.TriggerContext"),
			replayIDs: replayIDs,
		}
		retries := 0
		if vm.testContext != nil && len(records) > 0 {
			retries = vm.testContext.PlatformEventRetries[recordFieldString(records[0], "ReplayId")]
		}
		vm.eventBusTriggerContext.value.Fields["retries"] = Int(int64(retries))
	}
	if vm.currentNamespace != "" {
		vm.activeTriggerNamespaces = append(vm.activeTriggerNamespaces, vm.currentNamespace)
	}
	vm.typeContextNow = nil
	vm.callStack = append(vm.callStack, callFrame{Symbol: trigger.Name, File: trigger.File, Line: trigger.Line, Column: trigger.Column, APIVersion: trigger.APIVersion, SharingMode: "without sharing", trigger: true})
	frameHeap := heapFrameCost(trigger.APIVersion)
	vm.heapFrameTotal += frameHeap
	defer func() {
		lastCall := len(vm.callStack) - 1
		vm.callStack[lastCall] = callFrame{}
		vm.callStack = vm.callStack[:lastCall]
		vm.heapFrameTotal -= frameHeap
		vm.Globals = caller
		vm.refreshCallerEscapedCollectionAliases(caller, mutationSeqBefore)
		vm.VarTypes = callerTypes
		vm.finalLocals = callerFinals
		vm.closedSOQLLocals, vm.dynamicSOQLBindRoute, vm.bindFrame = callerClosedLocals, callerBindRoute, callerBindFrame
		vm.restoreHeapLoops(callerHeapLoops)
		vm.triggerGlobals, vm.triggerTypes, vm.triggerHidden = callerTriggerGlobals, callerTriggerTypes, callerTriggerHidden
		vm.activeTriggerNamespaces = callerTriggerNamespaces
		vm.currentClass = callerClass
		vm.currentNamespace = callerNamespace
		vm.currentMethod = callerMethod
		vm.currentTrigger = callerTrigger
		vm.activeTrigger = enclosingTrigger
		vm.typeContextNow = nil
		vm.eventBusTriggerContext = callerEventBusContext
		vm.currentStatement = callerStatement
		vm.currentSource = callerSource
		vm.callPos = callerCallPos
		vm.hasStatement = callerHasStatement
	}()
	if heap != nil {
		vm.startTriggerHeap(heap, frame)
	}
	out, err := vm.executeProgram(trigger.Program, result)
	appendTraceLazy(result, "apex.trigger."+trigger.Name+".finished", "apex.trigger.finished", func() map[string]any {
		return vm.traceTriggerArgs(trigger, len(records))
	})
	updated := frame["Trigger.new"]
	if trigger.Operation == "delete" {
		updated = frame["Trigger.old"]
	}
	// An uncaught throw rejects the trigger batch, even after addError.
	// NATIVE upsert_order longName and finally_after_failed_catch before error.
	if err != nil {
		var thrown *apexThrowError
		if updated.Kind == ValueList && !errors.As(err, &thrown) {
			failures := triggerSObjectFailures(trigger, records, updated.Coll.GetList())
			if hasDMLFailures(failures) {
				return failures, nil
			}
		}
		vm.noteJobTriggerFault(err)
		return nil, vm.wrapEventBusTriggerFailure(trigger, records, vm.wrapTriggerExecutionError(trigger, vm.wrapInvocableFlowCallerTriggerFailure(trigger, records, err)))
	}
	if out.signal == signalThrow {
		vm.noteJobTriggerFault(err)
		return nil, vm.wrapEventBusTriggerFailure(trigger, records, vm.wrapTriggerExecutionError(trigger, &apexThrowError{value: out.thrown, stack: out.thrownStack}))
	}
	if updated.Kind == ValueList {
		failures := triggerSObjectFailures(trigger, records, updated.Coll.GetList())
		if trigger.Timing == triggerTimingBefore && trigger.Operation != "delete" {
			for i, item := range updated.Coll.GetList() {
				if i >= len(records) {
					break
				}
				item = vm.withoutIgnoredParents(records[i].Object, item)
				record, err := vm.recordFromValue(&item)
				if err != nil {
					return nil, err
				}
				if records[i].DMLNameUnassigned() && !isUserSetSObjectFieldAlias(item, "Name") {
					record.MarkDMLNameUnassigned()
				}
				preserveMissingSystemFields(&record, records[i].System)
				preserveMissingRecordFields(&record, records[i])
				preserveMissingExplicitNulls(&record, records[i])
				for field, value := range records[i].InsertDefaults {
					if !isUserSetSObjectFieldAlias(item, field) {
						record.MarkInsertDefault(field, value)
					}
				}
				if records[i].DMLRecordTypeDefaulted() && !isUserSetSObjectFieldAlias(item, "RecordTypeId") {
					record.MarkDMLRecordTypeDefaulted()
				}
				if trigger.Operation == "update" {
					for _, field := range []string{"Name", "RecordTypeId", "LocaleSidKey"} {
						if records[i].DMLTriggerAssigned(field) || isUserSetSObjectFieldAlias(item, field) {
							record.MarkDMLTriggerAssignment(field)
						}
					}
				}
				preserveLoadedReferenceInput(&record, records[i], item)
				if records[i].ID != "" && record.ID == "" {
					record.ID = records[i].ID
				}
				for _, observe := range observers {
					observe(trigger, i, records[i], record)
				}
				records[i] = record
			}
		}
		if hasDMLFailures(failures) {
			return failures, nil
		}
	}
	return nil, nil
}

// Show the insert default in Trigger.new without marking it as a caller write.
// NATIVE parents_and_totals_rows/org.tsv TprReadCaseT.defaultOwner
func (vm *VM) defaultTriggerOwners(rows []Value, records []storage.Record) {
	var owner string
	for i, row := range rows {
		record := records[i]
		if record.System.OwnerID != "" || record.HasExplicitNull("OwnerId") ||
			vm.Org.Objects[record.Object].Definition.Fields["OwnerId"].Type != storage.FieldReference {
			continue
		}
		if _, present := row.Fields["OwnerId"]; present {
			continue
		}
		if owner == "" {
			owner = vm.currentUserID()
			if owner == "" {
				owner = string(storage.DefaultUserID)
			}
		}
		row.Fields["OwnerId"] = platformScalar("Id", owner)
	}
}

// Native before-insert Order rows expose their status category. The category
// belongs to the trigger snapshot and must not enter DML as a field assignment.
func (vm *VM) applyOrderBeforeInsertTriggerStatusCode(trigger Trigger, rows []Value, records []storage.Record) {
	if trigger.Timing != triggerTimingBefore || trigger.Operation != "insert" || !strings.EqualFold(trigger.Object, "Order") || vm.Org == nil {
		return
	}
	const field = "StatusCode"
	definition := vm.Org.Objects["Order"].Definition
	for i, record := range records {
		if _, _, present := objectFieldValue(rows[i], field); present {
			continue
		}
		category := dml.OrderStatusCategory(definition, record)
		if category != "" {
			rows[i].Fields[field] = String(category)
			markDefaultedSObjectField(&rows[i], field)
		}
	}
}

func preserveMissingRecordFields(record *storage.Record, original storage.Record) {
	if record == nil || len(original.Fields) == 0 {
		return
	}
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	for field, value := range original.Fields {
		if _, ok := record.Fields[field]; ok {
			continue
		}
		if record.ExplicitNulls[field] {
			continue
		}
		if _, ok := record.GetField(field); ok {
			continue
		}
		if record.HasExplicitNull(field) {
			continue
		}
		record.Fields[field] = value.Clone()
	}
}

// NATIVE package_trigger_tables/org.tsv:2-9. Resolve the trigger in its
// declaring namespace. An insert already has a target table.
func (vm *VM) triggerObjectMatches(triggerObject, recordObject, namespace string) bool {
	if strings.EqualFold(triggerObject, recordObject) && (namespace == "" || !isCustomObjectLikeName(triggerObject)) {
		return true
	}
	if vm != nil && vm.Org != nil {
		target, found := vm.resolveObjectNameForCaller(triggerObject, namespace)
		if found {
			if _, exact := vm.Org.Objects[recordObject]; exact {
				return strings.EqualFold(target, recordObject)
			}
			if table, ok := vm.resolveObjectNameForCaller(recordObject, ""); ok {
				return strings.EqualFold(target, table)
			}
			return strings.EqualFold(target, recordObject)
		}
	}
	return storage.MatchesAPIName(vm.OrgNamespace(), recordObject, triggerObject)
}

// Event subscribers observe whole Number fields with at least one fractional
// digit. Materialize only the VM context, preserving publication, retry and
// Flow records in their original storage representation.
func (vm *VM) materializePlatformEventTriggerNumbers(objectName string, context map[string]Value) {
	if !vm.hasPlatformEventMetadata(objectName) {
		return
	}
	for _, record := range context["Trigger.new"].Coll.GetList() {
		for name, value := range record.Fields {
			_, field, known := vm.sObjectFieldDefinition(objectName, name)
			if !known || field.Type != storage.FieldDecimal || field.Scale != 0 || !strings.EqualFold(field.DisplayType, "DOUBLE") {
				continue
			}
			if number, ok := valueDecimalRat(value); ok && number.IsInt() {
				record.Fields[name] = decimalFromRat(number, 1)
			}
		}
	}
}

// A trigger sees null for every field the caller set to an empty string, in
// the before phase as well as after the save (org capture
// trigger_empty_string_values, API 62 and 67). The caller's own record keeps
// the empty string.
func nullifyEmptyTriggerStrings(value *Value) {
	for name, field := range value.Fields {
		if field.Kind == ValueString && field.Text == "" && field.Type == "" {
			value.Fields[name] = Null
		}
	}
}

func triggerContext(trigger Trigger, records, oldRecords []storage.Record) map[string]Value {
	showNew := trigger.Operation == "insert" || trigger.Operation == "update" || trigger.Operation == "undelete"
	showNewMap := showNew && (trigger.Operation != "insert" || trigger.Timing == triggerTimingAfter)
	showOld := trigger.Operation == "update" || trigger.Operation == "delete"
	newValues := make([]Value, 0, len(records))
	newMap := triggerContextMap(showNewMap)
	for _, record := range records {
		value := vmValueFromRecord(record)
		if trigger.Timing == triggerTimingBefore {
			nullifyEmptyTriggerStrings(&value)
		}
		markTriggerSObject(&value)
		if trigger.Timing == triggerTimingAfter {
			value.Fields[sobjectReadOnlyField] = String("trigger record")
		}
		newValues = append(newValues, value)
		if record.ID != "" {
			putTriggerContextRecord(&newMap, record.ID, value)
		}
	}
	oldValues := make([]Value, 0, len(oldRecords))
	oldMap := triggerContextMap(showOld)
	for _, record := range oldRecords {
		value := vmValueFromRecord(record)
		markTriggerSObject(&value)
		value.Fields[sobjectReadOnlyField] = String("trigger record")
		oldValues = append(oldValues, value)
		if record.ID != "" {
			putTriggerContextRecord(&oldMap, record.ID, value)
		}
	}
	newListValue := Null
	if showNew {
		newListValue = List(newValues...)
		newListValue.Type = "List<" + trigger.Object + ">"
		newListValue.Runtime = "List<SObject>"
	}
	if showNewMap {
		// Made for this object: a handler that gets the map as a Map<Id, SObject>
		// casts it back.
		newMap.Type = "Map<Id," + trigger.Object + ">"
		newMap.Runtime = newMap.Type
	}
	oldListValue := Null
	if showOld {
		oldListValue = List(oldValues...)
		oldListValue.Type = "List<" + trigger.Object + ">"
		oldListValue.Runtime = "List<SObject>"
		oldMap.Type = "Map<Id," + trigger.Object + ">"
		oldMap.Runtime = oldMap.Type
	}
	ctx := map[string]Value{
		"Trigger.new":           newListValue,
		"Trigger.old":           oldListValue,
		"Trigger.newMap":        newMap,
		"Trigger.oldMap":        oldMap,
		"Trigger.isExecuting":   Bool(true),
		"Trigger.isBefore":      Bool(trigger.Timing == triggerTimingBefore),
		"Trigger.isAfter":       Bool(trigger.Timing == triggerTimingAfter),
		"Trigger.isInsert":      Bool(trigger.Operation == "insert"),
		"Trigger.isUpdate":      Bool(trigger.Operation == "update"),
		"Trigger.isDelete":      Bool(trigger.Operation == "delete"),
		"Trigger.isUndelete":    Bool(trigger.Operation == "undelete"),
		"Trigger.isUnDelete":    Bool(trigger.Operation == "undelete"),
		"Trigger.operationType": Value{Kind: ValueObject, Type: "TriggerOperation", Text: strings.ToUpper(trigger.Timing + "_" + trigger.Operation)},
		"Trigger.size":          Int(int64(len(records))),
	}
	return ctx
}

// Reserve the references that a hidden map and its Id key objects would
// have consumed, keeping the allocation order of the visible context values.
func triggerContextMap(visible bool) Value {
	if visible {
		return Map()
	}
	newValueRef()
	return Null
}

func putTriggerContextRecord(contextMap *Value, id storage.ID, value Value) {
	if contextMap.Kind == ValueNull {
		newValueRef()
		return
	}
	key := platformScalar("Id", string(id))
	encodedKey := mapKey(key)
	if _, exists := contextMap.Coll.GetMap()[encodedKey]; !exists {
		contextMap.AddMapOrder(encodedKey)
	}
	contextMap.Coll.GetMap()[encodedKey] = value
	contextMap.Coll.GetMapKeys()[encodedKey] = key
}

func (vm *VM) isTriggerContextList(value Value) bool {
	if vm == nil || value.Kind != ValueList || value.Ref == 0 {
		return false
	}
	for _, name := range []string{"Trigger.new", "Trigger.old"} {
		context := vm.triggerGlobals[name]
		if context.Kind == ValueList && context.Ref == value.Ref {
			return true
		}
	}
	return false
}

func (vm *VM) storeTriggerContextMap(name string, value Value) bool {
	if vm == nil || value.Kind != ValueMap || value.Ref == 0 {
		return false
	}
	// A called class may
	// mutate the active context map. Write it back to the trigger frame,
	// without treating the platform property as a class-local variable.
	for _, field := range []string{"Trigger.newMap", "Trigger.oldMap"} {
		current := vm.triggerGlobals[field]
		if strings.EqualFold(name, field) && current.Kind == ValueMap && current.Ref == value.Ref {
			vm.triggerGlobals[field] = value
			return true
		}
	}
	return false
}

func (vm *parentLookup) recordsFromTriggerRetryInput(value Value) ([]storage.Record, []*Value, error) {
	vm.recordDMLRecordConversion(false)
	records := make([]storage.Record, 0, len(value.Coll.GetList()))
	targets := make([]*Value, 0, len(value.Coll.GetList()))
	for i := range value.Coll.GetList() {
		// This private snapshot predates
		// the rolled-back insert. Merging live aliases would resurrect its
		// transient Id and reject a survivor as an existing insert input.
		record, err := vm.convertSObjectRecord(&value.Coll.GetList()[i], true)
		if err != nil {
			return nil, nil, err
		}
		records = append(records, record)
		targets = append(targets, &value.Coll.GetList()[i])
	}
	return records, targets, nil
}

// dmlTriggerPass retains the original statement's list type, rollup scope
// and row positions across chunks. Each chunk has its own partial retry budget.
type dmlTriggerPass struct {
	apexListType  string
	runs          *dml.SaveRuns
	sources       saveRows
	failures      []saveFailure
	processUpdate bool
	attempt       int
	operationSize int
	rowOffset     int
	refusedBefore *bool
	ownRows       bool        // The values were made for this save, so no variable has a copy.
	unread        bool        // Nobody reads the values after the save, which returns the Ids.
	partOf        *dml.Engine // The save whose process or flow writes its own rows here.
	deletes       *deleteAttempt
	engineFlows   bool // The flows before a delete cannot tell which row they refuse.
}

const tooManyPartialRetries = "Too many retries of batch save in the presence of Apex triggers with failures: when triggers are present partial save requires that some subset of rows save without any errors in order to avoid inconsistent side effects from those triggers. Number of retries: 2"

func (vm *VM) retryPartialTriggerDML(op string, input Value, externalIDField string, options dml.Options, result *Result, checkRecordAccess, checkApexIdentity bool, resolvedMode string, results []dml.Result, rollback *dml.SaveAttempt, pass dmlTriggerPass) ([]dml.Result, error) {
	// Process Builder owns the retry of the whole element.
	if pass.processUpdate {
		return results, nil
	}
	// Complete the first trigger cycle,
	// roll back its writes, then rerun both events on the surviving inputs.
	// Apex static observations remain visible across these storage rollbacks.
	if err := vm.restoreRefusedRows(rollback, results); err != nil {
		return nil, err
	}
	pass.deletes.finish(false)
	pass.deletes = nil
	if !hasDMLSuccess(results) {
		return results, nil
	}
	if pass.attempt >= 2 {
		code := "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY"
		if op == "delete" {
			code = "DELETE_FAILED"
		} else if op == "undelete" {
			code = "UNDELETE_FAILED"
		}
		for i, saved := range results {
			if saved.Success {
				results[i] = dmlFailure(saved.ID, tooManyPartialRetries, code, nil)
			}
		}
		return results, nil
	}
	// A partial trigger failure with survivors necessarily has a list input.
	// A retry returns its results in survivor order.
	next := input
	next.Ref = 0
	next.SetList(make([]Value, 0, len(input.Coll.GetList())))
	for i, row := range input.Coll.GetList() {
		if i < len(results) && results[i].Success {
			next.SetList(append(next.Coll.GetList(), row))
		}
	}
	pass.sources = pass.sources.survivors(results, "retry", nil)
	pass.attempt++
	retried, err := vm.applyDMLWithAccessPolicy(op, next, false, externalIDField, options, result, checkRecordAccess, checkApexIdentity, resolvedMode, 0, pass)
	if err != nil {
		return nil, err
	}
	return mergeDMLResults(results, retried), nil
}

func typeRunEnds(records []storage.Record) []int {
	var ends []int
	for i := 1; i < len(records); i++ {
		if !strings.EqualFold(records[i-1].Object, records[i].Object) {
			ends = append(ends, i)
		}
	}
	if len(ends) == 0 {
		return nil
	}
	return append(ends, len(records))
}

// hasCrossRunInsertParentReference tells whether a row names a parent of an
// object that another run holds, by an external Id or by another field.
func (vm *VM) hasCrossRunInsertParentReference(records []storage.Record, targets []*Value, chunkEnds []int, byExternalID bool) bool {
	type runSpan struct{ first, last int }
	runs := make(map[string]runSpan)
	start := 0
	for run, end := range chunkEnds {
		for _, record := range records[start:end] {
			span, exists := runs[record.Object]
			if !exists {
				span.first = run
			}
			span.last = run
			runs[record.Object] = span
		}
		start = end
	}
	start = 0
	for run, end := range chunkEnds {
		for i := start; i < end; i++ {
			if targets[i] == nil {
				continue
			}
			for relationship, parent := range targets[i].Fields {
				if _, ok := vm.unresolvedDMLParentLookup(records[i], relationship, parent); !ok {
					continue
				}
				object, ok := vm.resolveObjectName(parent.Type)
				if !ok {
					continue
				}
				if key, _ := vm.onlyExternalID(parent); (key != "") != byExternalID {
					continue
				}
				if vm.parentRecordInsertError(records[i].Object, relationship, *targets[i], false) != "" {
					continue // The row is refused and names nobody.
				}
				if span, exists := runs[object]; exists && (span.first != run || span.last != run) {
					return true
				}
			}
		}
		start = end
	}
	return false
}

func (vm *VM) applyTriggerDMLChunks(op string, value Value, targets []*Value, chunkEnds []int, chunkSize int, allOrNone bool, externalIDField string, options dml.Options, result *Result, checkRecordAccess, checkApexIdentity bool, resolvedMode string, pass dmlTriggerPass) ([]dml.Result, error) {
	// Each chunk finishes its trigger cycle before the next one starts.
	var input Value
	if pass.unread {
		input = listOfDMLInput(value, targets)
	} else {
		input = copyDMLInput(value, targets)
	}
	rollback := vm.beginDMLRollbackPoint(true, false)
	defer vm.finishSaveRuns(rollback, pass.runs, vm.eventBusReplaySequence)
	outer := vm.keptTotals
	vm.keptTotals = new(dml.KeptTotals)
	defer func() { vm.keptTotals = outer }()
	results := make([]dml.Result, 0, len(input.Coll.GetList()))
	// A run can end at an object change or a refused setup row. The inner
	// call still applies the per-object size limit to each run.
	pass.attempt = 0
	next := 0
	refused := false
	for start := 0; start < len(input.Coll.GetList()); {
		for next < len(chunkEnds) && chunkEnds[next] <= start {
			next++
		}
		end := min(start+chunkSize, len(input.Coll.GetList()))
		if next < len(chunkEnds) {
			end = min(end, chunkEnds[next])
		}
		chunk := input
		chunk.Ref = 0
		chunk.SetList(input.Coll.GetList()[start:end])
		// The outer call already counted the full DML operation. Attempt zero
		// gives this chunk its own native two-retry budget without recounting it.
		chunkPass := pass
		chunkPass.sources = pass.sources.chunk(start, end)
		chunkPass.rowOffset += start
		var refusedBefore bool
		if allOrNone && (len(chunkEnds) == 0 || op == "delete" || pass.runs != nil) {
			chunkPass.refusedBefore = &refusedBefore
		}
		saved, err := vm.applyDMLWithAccessPolicy(op, chunk, allOrNone, externalIDField, options, result, checkRecordAccess, checkApexIdentity, resolvedMode, 0, chunkPass)
		if err != nil {
			if rollbackErr := vm.restoreSaveAttempt(rollback); rollbackErr != nil {
				return nil, rollbackErr
			}
			return nil, err
		}
		results = append(results, saved...)
		if allOrNone && (refusedBefore || slices.ContainsFunc(saved, func(row dml.Result) bool { return row.RefusedByParent })) {
			// The next rows still run and report their errors too.
			//
			// NATIVE parent_refusal/org.tsv sumFirst and sumBoth, @IsTest at 50.0, 62.0, 67.0 and 68.0
			refused = true
			start = end
			continue
		}
		if allOrNone && hasDMLFailures(saved) {
			if rollbackErr := vm.restoreSaveAttempt(rollback); rollbackErr != nil {
				return nil, rollbackErr
			}
			return results, nil
		}
		start = end
	}
	if refused {
		if err := vm.restoreSaveAttempt(rollback); err != nil {
			return nil, err
		}
		// A type run can itself contain several 200-row batches.
		if pass.refusedBefore != nil {
			*pass.refusedBefore = true
		}
	}
	return results, nil
}

func (vm *VM) restoreDepthCounters(snapshot Limits) {
	vm.limits.Queries, vm.limits.QueryRows = snapshot.Queries, snapshot.QueryRows
	vm.restoreFlowAggregates(snapshot.flowAggregates)
	vm.limits.DMLStatements, vm.limits.DMLRows = snapshot.DMLStatements, snapshot.DMLRows
}
