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
	if e.InvocableFlowRecordCreator == nil {
		if e.recordTriggeredFlow > 0 {
			return e.insertRecordFlowRecord(record)
		}
		return e.insertOne(record, nil)
	}
	// The creator saves through the host's DML, which draws Ids from the org
	// sequences. Share one sequence with this engine both ways, so an insert
	// here and a creator insert of the same object never draw the same Id.
	var result Result
	err := e.WithSharedIDSequences(func() (err error) {
		result, err = e.InvocableFlowRecordCreator(record)
		return err
	})
	if err != nil {
		return "", err
	}
	if !result.Success {
		return "", &invocableFlowActionInsertError{cause: dmlError{code: result.StatusCode, fields: append([]string(nil), result.Fields...), message: result.Error}, triggerException: result.TriggerException}
	}
	return result.ID, nil
}

// insertInvocableFlowRecords saves the rows of one Create Records element
// with one insert when the host offers InvocableFlowRecordsCreator, and row
// by row otherwise. On failure it returns the index of the failed row.
func (e *Engine) insertInvocableFlowRecords(records []storage.Record) (int, error) {
	if len(records) == 0 {
		return 0, nil
	}
	if e.InvocableFlowRecordsCreator == nil {
		for i, record := range records {
			if _, err := e.insertInvocableFlowRecord(record); err != nil {
				return i, err
			}
		}
		return 0, nil
	}
	var results []Result
	err := e.WithSharedIDSequences(func() (err error) {
		results, err = e.InvocableFlowRecordsCreator(records)
		return err
	})
	if err != nil {
		return 0, err
	}
	for i, result := range results {
		if !result.Success {
			return i, &invocableFlowActionInsertError{cause: dmlError{code: result.StatusCode, fields: append([]string(nil), result.Fields...), message: result.Error}, triggerException: result.TriggerException}
		}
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
		return dmlError{code: result.StatusCode, fields: append([]string(nil), result.Fields...), message: result.Error}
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
	if err := e.applyBeforeSaveFlowFieldUpdates(&row); err != nil {
		return err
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

// A write to the source alone already joins the batch of self updates.
func (e *Engine) hostCriteriaWrite(frame *flowFrame, rows []storage.Record) bool {
	if e.FlowCriteriaDML == nil || e.InvocableFlowRecordUpdater != nil || len(rows) == 0 || (!frame.interviewStart && e.recordTriggeredFlow == 0) {
		return false
	}
	n := len(e.flowSourceRecords)
	return len(rows) != 1 || n == 0 || !storage.IDsEqual(e.flowSourceRecords[n-1], rows[0].ID)
}

// NestedFlowBatch keeps the multi-target behavior of updateInvocableFlowRecord.
// Before-save Flows stay out even in a final chunk of one.
func (o *Options) NestedFlowBatch() bool { return o.nestedFlowBatch }

func (e *Engine) saveFlowMatches(op string, records []storage.Record) error {
	options := Options{parentFlowDepth: e.flowDepth + e.Options.parentFlowDepth}
	if n := len(e.flowSourceRecords); n > 0 && op == "update" {
		options.flowSource = e.flowSourceRecords[n-1]
		options.nestedFlowBatch = len(records) > 1
	}
	var results []Result
	err := e.WithSharedIDSequences(func() (err error) {
		results, err = e.FlowCriteriaDML(op, records, options)
		return err
	})
	if err != nil {
		return err
	}
	for _, result := range results {
		if !result.Success {
			// A trigger's addError belongs to the interview that made the
			// write, even when the target is another row in the outer save.
			if result.TriggerAddError && e.flowSourceBase < len(e.flowSourceRecords) {
				source := e.flowSourceRecords[e.flowSourceBase]
				result.ID = ""
				return &ProcessFailure{Result: result, Failed: map[storage.ID]bool{source: true}}
			}
			return dmlError{code: result.StatusCode, fields: result.Fields, message: result.Error}
		}
	}
	return nil
}
