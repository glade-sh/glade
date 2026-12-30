package dml

import (
	"errors"
	"maps"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// Retain the ordinary Flow DML error and its display/As behavior. Only the
// Invocable.Action adapter reads the captured underlying Create Records fault.
type invocableFlowActionCreateError struct {
	legacy error
	cause  dmlError
}

type invocableFlowActionInsertError struct {
	cause dmlError
	// triggerException marks a record whose trigger threw (Result.TriggerException).
	triggerException bool
	triggerAddError  bool
}

func (e *invocableFlowActionInsertError) Error() string { return e.cause.Error() }
func (e *invocableFlowActionInsertError) Unwrap() error { return e.cause }

func (e *invocableFlowActionCreateError) Error() string { return e.legacy.Error() }
func (e *invocableFlowActionCreateError) Unwrap() error { return e.legacy }

func invocableFlowActionRecordCreateError(objectName, node string, err error) error {
	legacy := dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record create %s failed: %v", node, err)
	var cause dmlError
	if strings.EqualFold(objectName, "Account") && errors.As(err, &cause) {
		missingName := cause.code == "REQUIRED_FIELD_MISSING" && len(cause.fields) == 1 && cause.fields[0] == "Name"
		var inserted *invocableFlowActionInsertError
		callerError := errors.As(err, &inserted) && cause.code == "FIELD_CUSTOM_VALIDATION_EXCEPTION" && len(cause.fields) == 0
		if missingName || callerError {
			return &invocableFlowActionCreateError{legacy: legacy, cause: cause}
		}
	}
	return legacy
}

func (e *Engine) insertInvocableFlowRecord(record storage.Record) (storage.ID, error) {
	if e.InvocableFlowRecordCreator != nil {
		result, err := e.InvocableFlowRecordCreator(record)
		if err != nil {
			return "", err
		}
		if !result.Success {
			return "", flowInsertFailure(result)
		}
		return result.ID, nil
	}
	if e.FlowDML == nil {
		if e.recordTriggeredFlow > 0 {
			return e.insertRecordFlowRecord(record)
		}
		return e.insertOne(record, nil)
	}
	id, _, err := e.saveFlowRows("insert", []storage.Record{record}, false)
	return id, err
}

func flowInsertFailure(result Result) error {
	return &invocableFlowActionInsertError{cause: dmlError{code: result.StatusCode, fields: slices.Clone(result.Fields), message: result.Error}, triggerException: result.TriggerException, triggerAddError: result.TriggerAddError}
}

func (e *Engine) insertInvocableFlowRecords(records []storage.Record) (int, error) {
	if len(records) == 0 {
		return 0, nil
	}
	if e.FlowDML != nil && e.InvocableFlowRecordCreator == nil {
		_, failed, err := e.saveFlowRows("insert", records, false)
		return failed, err
	}
	// A standalone engine or a Process Builder collector has no batch host.
	for i, record := range records {
		id, err := e.insertInvocableFlowRecord(record)
		if err != nil {
			return i, err
		}
		records[i].ID = id
	}
	return 0, nil
}

func (e *Engine) updateInvocableFlowRecord(record storage.Record, targetCount int) (err error) {
	if e.InvocableFlowRecordUpdater == nil {
		if e.recordTriggeredFlow > 0 {
			previous := e.Options.EnforceDuplicateRules
			e.Options.EnforceDuplicateRules = true
			defer func() { e.Options.EnforceDuplicateRules = previous }()
			// NATIVE after-save Flow updates of the triggering record do not run
			// record-triggered Flows again (flow_after_save_self_update/org.tsv). The
			// write is a save of its own: it runs the object's before and after
			// update Apex triggers and other automation once for the interviews of
			// the batch (flow_after_save_self_update_triggers/org.tsv). Only the
			// running flow's own source record is guarded; no row covers a flow
			// chain that writes an outer flow's source record.
			collect := false
			if n := len(e.flowSourceRecords); n > 0 && storage.IDsEqual(e.flowSourceRecords[n-1], record.ID) {
				e.flowReentryGuard = append(e.flowReentryGuard, record.ID)
				defer func() { e.flowReentryGuard = e.flowReentryGuard[:len(e.flowReentryGuard)-1] }()
				// A collecting host runs the triggers and automation of this
				// write for the whole batch; store the values now, so that later
				// elements of the interview read them.
				if e.flowSourceUpdates != nil {
					collect = true
					finish := e.collectFlowSourceUpdate(record)
					defer func() { finish(err) }()
				}
			}
			if targetCount > 1 {
				if collect {
					deferred := e.DeferAutomation
					e.DeferAutomation = true
					defer func() { e.DeferAutomation = deferred }()
				}
				return e.updateOne(record)
			}
			// Run a single target's automation with its own prior record.
			deferred := e.DeferAutomation
			pending, active, priors := e.pendingCreatedAutomation, e.activeCreatedAutomationID, e.PriorRecords
			e.DeferAutomation = collect
			e.pendingCreatedAutomation, e.activeCreatedAutomationID, e.PriorRecords = nil, "", nil
			var trigger FlowBeforeUpdateTrigger
			var restoreEffects func()
			if e.BeginFlowRecordUpdate != nil {
				trigger, restoreEffects = e.BeginFlowRecordUpdate(record.Object)
				// Only the originating create event runs the nested before-update trigger.
				if active == "" || collect {
					trigger = nil
				}
			}
			defer func() {
				e.DeferAutomation = deferred
				e.pendingCreatedAutomation, e.activeCreatedAutomationID, e.PriorRecords = pending, active, priors
				if err != nil && restoreEffects != nil {
					restoreEffects()
				}
			}()
			return e.updateFlowRecord(record, trigger)
		}
		return e.updateOne(record)
	}
	result, err := e.InvocableFlowRecordUpdater(record)
	if err != nil {
		return err
	}
	if !result.Success {
		failure := dmlError{code: result.StatusCode, fields: append([]string(nil), result.Fields...), message: result.Error}
		if result.TriggerAddError && e.InvocableFlow {
			return e.flowRefusedSave("update", []storage.ID{record.ID}, failure)
		}
		return failure
	}
	return nil
}

// The before-save Flow and Apex trigger see the stored record with the input
// fields applied. Only their edits join the original Update Records write.
func (e *Engine) updateFlowRecord(record storage.Record, trigger FlowBeforeUpdateTrigger) (err error) {
	object, name, err := e.object(record.Object)
	if err != nil {
		return err
	}
	beforeFlow := slices.ContainsFunc(object.Definition.FlowRules, func(rule storage.FlowRule) bool {
		return activeFlowForTrigger(rule, "RecordBeforeSave") && e.flowRefsLifecycleMatches(rule, record)
	})
	_, prior, found := storage.LookupRecordByID(object.Records, record.ID)
	if !found || prior.System.IsDeleted || (!beforeFlow && trigger == nil) {
		return e.updateOne(record)
	}
	record = record.Clone()
	patch, err := canonicalizeRecord(e.Org.Namespace, object.Definition, name, record)
	if err != nil {
		return err
	}
	row := prior.Clone()
	overlayUpdateFields(&row, patch, object.Definition, e.Org.Namespace)
	if patch.System.OwnerID != "" {
		row.System.OwnerID = patch.System.OwnerID
	}
	input := row.Clone()
	part, err := e.BeforeSaveFlow(&row)
	if err != nil {
		return err
	}
	// A self-update has its own before-save result. Resume the outer
	// interview with the same shared reason when the nested save ends.
	if outer := e.flowSaves[row.ID]; outer != nil {
		e.flowSaves[row.ID] = &part
		defer func() { e.flowSaves[row.ID] = outer }()
	} else {
		e.ContinueFlowSave(row.ID, part)
		defer func() { delete(e.flowSaves, row.ID) }()
	}
	if trigger != nil {
		// A handled fault must also undo DML performed by the before trigger.
		finish := e.beginDMLTransaction(e.IsolationJournal == nil, true)
		defer func() { err = finish(err) }()
		rows := []storage.Record{row}
		e.Org.IDSequences = maxSequences(e.Org.IDSequences, e.IDs.Sequences)
		results, err := trigger(rows, []storage.Record{prior})
		if err != nil {
			return err
		}
		if len(results) != 0 && !results[0].Success {
			r := results[0]
			return dmlError{code: r.StatusCode, fields: r.Fields, message: r.Error}
		}
		// Trigger DML can allocate IDs and claim unique values in another engine.
		e.IDs.Sequences = maxSequences(e.IDs.Sequences, e.Org.IDSequences)
		e.clearUniqueIndexes()
		row = rows[0]
	}
	maps.DeleteFunc(row.Fields, func(field string, value storage.Value) bool {
		old, found := input.Fields[field]
		return found && storage.ValuesEqual(old, value)
	})
	maps.DeleteFunc(row.ExplicitNulls, func(field string, _ bool) bool { return input.HasExplicitNull(field) })
	overlayUpdateFields(&record, row, object.Definition, e.Org.Namespace)
	if row.System.OwnerID != input.System.OwnerID {
		maps.DeleteFunc(record.Fields, func(field string, _ storage.Value) bool { return isSystemOwnerField(field) })
		maps.DeleteFunc(record.ExplicitNulls, func(field string, _ bool) bool { return isSystemOwnerField(field) })
		record.System.OwnerID = row.System.OwnerID
	}
	return e.updateOne(record)
}

func (e *Engine) InvocableFlowActionError(err error) (Error, bool) {
	if failure, ok := FlowActionInputFailureResult(err); ok {
		return Error{StatusCode: "UNKNOWN_EXCEPTION", Message: failure.Error}, true
	}
	var fault *flowElementFault
	if errors.As(err, &fault) && fault.triggerAddError {
		return Error{StatusCode: fault.code, Message: fault.saveDetail()}, true
	}
	var create *invocableFlowActionCreateError
	if !errors.As(err, &create) {
		return Error{}, false
	}
	return Error{StatusCode: create.cause.code, Message: "This error occurred when the flow tried to create records: " + create.cause.code + ": " + create.cause.message + ". You can look up ExceptionCode values in the SOAP API Developer Guide."}, true
}

// invocableFlowRecordCriterion evaluates a decision condition whose left side
// is a field of a caller-supplied record variable, or a relationship such as
// record.RecordType.DeveloperName. A right side written {!variable.Field} is
// read from the frame. Scratch-org rows (API 62): Equals, Contains, null left
// operands and an unsaved record carrying only RecordTypeId.
func (e *Engine) invocableFlowRecordCriterion(item storage.WorkflowCriteriaItem, frame *flowFrame) (bool, bool, bool) {
	if frame == nil || e.Org == nil {
		return false, false, false
	}
	left := strings.TrimSpace(item.Field)
	value, ok := e.flowFrameReferenceValue(left, frame)
	if !ok {
		dot := strings.Index(left, ".")
		if dot <= 0 {
			return false, false, false
		}
		record, present := frame.records[flowFrameKey(left[:dot])]
		if !present {
			return false, false, false
		}
		value, ok = e.invocableFlowRecordPathValue(record, left[dot+1:])
		if !ok {
			return false, false, true
		}
	}
	want := item.Value
	rightNull := false
	trimmed := strings.TrimSpace(want)
	if strings.HasPrefix(trimmed, "{!") && strings.HasSuffix(trimmed, "}") {
		ref := strings.TrimSpace(trimmed[2 : len(trimmed)-1])
		rightValue, found := e.flowFrameReferenceValue(ref, frame)
		if !found {
			if name, path, nested := strings.Cut(ref, "."); nested {
				if right, present := frame.records[flowFrameKey(name)]; present {
					rightValue, found = e.invocableFlowRecordPathValue(right, path)
				}
			}
		}
		if !found {
			return false, false, true
		}
		want = ""
		if rightValue.Kind == storage.ValueNull {
			rightNull = true
		} else {
			want = workflowValueString(rightValue)
		}
		item.Value = "'" + want + "'"
	}
	if strings.EqualFold(strings.ReplaceAll(item.Operation, " ", ""), "contains") {
		// Native rows: Contains is false when either side is null, and true
		// for an empty string on the right.
		if value.Kind == storage.ValueNull || rightNull {
			return false, true, true
		}
		return strings.Contains(strings.ToLower(workflowValueString(value)), strings.ToLower(trimFormulaLiteral(item.Value))), true, true
	}
	matches, supported := evaluateFlowValueCriteria(value, item)
	return matches, supported, true
}

func (e *Engine) invocableFlowRecordPathValue(record storage.Record, path string) (storage.Value, bool) {
	path = strings.TrimSpace(path)
	if path == "" {
		return storage.Value{}, false
	}
	if rel, rest, nested := strings.Cut(path, "."); nested {
		if !strings.EqualFold(rel, "RecordType") {
			return storage.Value{}, false
		}
		id, present := sourceRecordFieldValue(record, "RecordTypeId")
		if !present || id.Kind == storage.ValueNull || id.ID == "" && id.String == "" {
			return storage.NullValue(), true
		}
		want := id.ID
		if want == "" {
			want = storage.ID(id.String)
		}
		canonical, found := storage.ResolveObjectName(*e.Org, record.Object)
		if !found {
			return storage.Value{}, false
		}
		for _, recordType := range e.Org.Objects[canonical].Definition.RecordTypes {
			if !storage.IDsEqual(recordType.ID, want) {
				continue
			}
			switch strings.ToLower(rest) {
			case "developername":
				return storage.StringValue(recordType.DeveloperName), true
			case "name":
				return storage.StringValue(recordType.Name), true
			}
			return storage.Value{}, false
		}
		return storage.NullValue(), true
	}
	value, present := sourceRecordFieldValue(record, path)
	if !present {
		return storage.NullValue(), true
	}
	return value, true
}

// A self-update joins the source batch. Process Builder collects its
// cohort first. Every other target goes through the same hosted save.
func (e *Engine) hostFlowUpdate(rows []storage.Record) bool {
	if e.FlowDML == nil || e.InvocableFlowRecordUpdater != nil || len(rows) == 0 {
		return false
	}
	n := len(e.flowSourceRecords)
	return len(rows) != 1 || n == 0 || !storage.IDsEqual(e.flowSourceRecords[n-1], rows[0].ID)
}

// Both an Update Records element and a deferred path writing back its
// source use the same host. Only a running source save can collect a
// self-update.
func (e *Engine) saveFlowUpdates(rows []storage.Record, checkAccess bool) (int, error) {
	if e.hostFlowUpdate(rows) {
		if _, _, err := e.saveFlowRows("update", rows, checkAccess); err != nil {
			return 0, err
		}
		return len(rows), nil
	}
	for i, row := range rows {
		if err := e.updateInvocableFlowRecord(row, len(rows)); err != nil {
			return i, err
		}
	}
	return len(rows), nil
}

// NestedFlowBatch keeps the multi-target behavior of updateInvocableFlowRecord.
// Before-save Flows stay out even in a final chunk of one.
func (o *Options) NestedFlowBatch() bool { return o.nestedFlowBatch }

// FlowRecordAccess asks the host to check write rights on supplied records.
func (o Options) FlowRecordAccess() bool { return o.flowRecordAccess }

// FlowStatementPaid reports rows that join the statement of their element.
func (o Options) FlowStatementPaid() bool { return o.flowStatementPaid || o.flowPartPaid }

// FlowPartsAhead reports creates before a delete, whose parts of 200 are all
// charged before the triggers of the first part run.
// NATIVE delete_flow_order_big/org.tsv FoBigTest.log_* istest 50.0 62.0 67.0 68.0.
func (o Options) FlowPartsAhead() bool { return o.flowPartsAhead }

// WithFlowPartPaid are the options of a part that is charged already.
func (o Options) WithFlowPartPaid() Options {
	o.flowPartPaid = true
	return o
}

// FlowPartPaid reports a part whose statement and rows are charged already.
func (o Options) FlowPartPaid() bool { return o.flowPartPaid }

// FlowRepeatedRows counts the rows that a flow's delete by filter names again for
// another interview. They count toward the limit, though each record goes once.
func (o Options) FlowRepeatedRows() int { return o.flowRepeatedRows }

// WithoutFlowRepeatedRows are the options of the parts after the first one.
func (o Options) WithoutFlowRepeatedRows() Options {
	o.flowRepeatedRows = 0
	return o
}

// A record variable can carry an Id without going through Get Records.
// The host checks write rights. A standalone engine can check visibility.
func (e *Engine) flowInputAccess(frame *flowFrame, reference string, rows []storage.Record, hosted bool) (bool, error) {
	if frame == nil || !frame.userMode && !frame.lookupSharing.enforced || strings.TrimSpace(reference) == "" || len(rows) == 0 {
		return false, nil
	}
	if hosted {
		return true, nil
	}
	defer e.beginFlowRecordAccess(frame)()
	for _, row := range rows {
		if stored, ok := e.liveRecord(row.Object, row.ID); ok && !e.flowRecordVisible(frame, row.Object, stored) {
			return false, dmlErrorf("INSUFFICIENT_ACCESS_OR_READONLY", nil, "insufficient access rights on record")
		}
	}
	return false, nil
}

// PartialFlowSave lets the caller attribute failures to individual interviews.
func (o Options) PartialFlowSave() bool {
	return o.RecordTriggeredFlowCreate || o.independentFlowRows
}

// FlowSaveBatchSize is the number of rows one interview submits per statement.
const FlowSaveBatchSize = 200

func (o *Options) guardFlowSource(id storage.ID) {
	if o.flowSources == nil {
		o.flowSources = make(map[storage.ID]bool)
	}
	o.flowSources[storage.IDIdentityKey(id)] = true
}

// SetFlowBatchOffset locates the returned chunk after an atomic rollback.
func (o Options) SetFlowBatchOffset(offset int) {
	if o.flowBatchOffset != nil {
		*o.flowBatchOffset = offset
	}
}

func (e *Engine) runFlowDML(op string, records []storage.Record, options Options) ([]Result, int, error) {
	options.parentFlowDepth = e.flowDepth + e.Options.parentFlowDepth
	if options.parentDeleteRun = e.deleteRun; e.deleteRun == nil {
		options.parentDeleteRun = e.Options.parentDeleteRun
	}
	defer e.shareElementCharge(e.flowElement, e.shareElementSave(op, records))()
	part := e.laterFlowPart
	e.laterFlowPart = false
	options.flowStatementPaid = part || e.joinFlowStatement(len(records))
	options.flowPartPaid = options.flowPartPaid || e.quickAction
	if len(records) > FlowSaveBatchSize {
		options.flowPartsAhead = op == "insert" && e.flowElement.path != "" && !e.EarlierRefusalsOnly
		options.flowBatchOffset = new(int)
	}
	var results []Result
	err := e.WithSharedIDSequences(func() (err error) {
		results, err = e.FlowDML(op, records, options)
		return err
	})
	if options.flowBatchOffset != nil {
		return results, *options.flowBatchOffset, err
	}
	return results, 0, err
}

// Return the first created Id and the position of a refused row.
func (e *Engine) saveFlowRows(op string, records []storage.Record, checkAccess bool) (storage.ID, int, error) {
	options := Options{flowRecordAccess: checkAccess}
	if op == "insert" && e.recordTriggeredFlow > 0 {
		options.RecordTriggeredFlowCreate = true
		options.EnforceDuplicateRules = true
		options.AllowDuplicateSave = e.Options.AllowDuplicateSave
	}
	if n := len(e.flowSourceRecords); n > 0 && op == "update" {
		options.guardFlowSource(e.flowSourceRecords[n-1])
		options.nestedFlowBatch = len(records) > 1
	}
	results, offset, err := e.runFlowDML(op, records, options)
	if err != nil {
		if e.recordTriggeredFlow > 0 {
			err = e.flowUpdateThrow(op, flowRecordIDs(records), err)
		}
		return "", 0, err
	}
	var id storage.ID
	for i, result := range results {
		if result.Success {
			if i == 0 {
				id = result.ID
			}
			if op == "insert" && i+offset < len(records) {
				records[i+offset].ID = result.ID
			}
			continue
		}
		if result.Error == "" {
			continue // An empty slot in a trigger failure list.
		}
		i += offset
		if op == "insert" {
			return "", i, flowInsertFailure(result)
		}
		// A nested refusal belongs to the interview that made the write.
		if result.TriggerAddError && e.flowSourceBase < len(e.flowSourceRecords) {
			source := e.flowSourceRecords[e.flowSourceBase]
			result.ID = ""
			return "", i, &ProcessFailure{Result: result, Failed: map[storage.ID]bool{source: true}, refused: op}
		}
		failure := dmlError{code: result.StatusCode, fields: result.Fields, message: result.Error}
		if result.TriggerAddError || checkAccess && (result.StatusCode == "INSUFFICIENT_ACCESS_OR_READONLY" || result.StatusCode == "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY") {
			fault := e.flowRefusedSave(op, flowRecordIDs(records), failure)
			fault.triggerAddError = result.TriggerAddError
			return "", i, fault
		}
		return "", i, failure
	}
	return id, 0, nil
}
