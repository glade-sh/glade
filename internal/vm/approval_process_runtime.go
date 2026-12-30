package vm

import (
	"fmt"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

func (vm *VM) executeApprovalProcess(args []Value) (Value, error) {
	if len(args) != 1 && len(args) != 2 {
		return Null, fmt.Errorf("Approval.process expects request and optional allOrNone")
	}
	allOrNone := true
	if len(args) == 2 {
		if args[1].Kind != ValueBool {
			return Null, fmt.Errorf("Approval.process allOrNone expects Boolean")
		}
		allOrNone = args[1].Bool
	}
	request := args[0]
	if request.Kind == ValueList {
		return vm.executeApprovalProcessList(request, allOrNone)
	}
	return vm.executeApprovalProcessRequest(request, allOrNone, true)
}

func (vm *VM) executeApprovalProcessList(requests Value, allOrNone bool) (Value, error) {
	rollback := vm.beginDMLRollbackPoint(allOrNone, false)
	defer vm.finishDMLRollbackPoint(rollback)
	results := typedList("List<Approval.ProcessResult>")
	failures := make([]dml.Result, len(requests.Coll.GetList()))
	failed := false
	for index, request := range requests.Coll.GetList() {
		// Collect per-request failures before applying the list's atomic boundary.
		result, err := vm.executeApprovalProcessRequest(request, false, false)
		if err != nil {
			if allOrNone {
				if rollbackErr := vm.restoreDMLRollbackPoint(rollback); rollbackErr != nil {
					return Null, rollbackErr
				}
			}
			return Null, err
		}
		results.SetList(append(results.Coll.GetList(), result))
		if !allOrNone || result.Fields["success"].Bool {
			continue
		}
		failed = true
		failure := dml.Result{}
		for _, problem := range result.Fields["errors"].Coll.GetList() {
			detail := dml.Error{StatusCode: problem.Fields["statusCode"].Text, Message: problem.Fields["message"].Text}
			for _, field := range problem.Fields["fields"].Coll.GetList() {
				detail.Fields = append(detail.Fields, field.Text)
			}
			failure.Errors = append(failure.Errors, detail)
			if len(failure.Errors) == 1 {
				failure.StatusCode, failure.Error, failure.Fields = detail.StatusCode, detail.Message, detail.Fields
			}
		}
		failures[index] = failure
	}
	if failed {
		if err := vm.restoreDMLRollbackPoint(rollback); err != nil {
			return Null, err
		}
		return Null, rowDMLException("process", failures, nil)
	}
	return results, nil
}

func (vm *VM) executeApprovalProcessRequest(request Value, allOrNone, single bool) (Value, error) {
	if request.Kind == ValueNull {
		return Null, newExceptionError("System.ListException", "DML statement found null SObject at position 0")
	}
	if request.Kind != ValueObject {
		return Null, unsupportedCallError("Approval.process request type " + runtimeValueTypeName(request))
	}
	switch {
	case strings.EqualFold(request.Type, "Approval.ProcessSubmitRequest") || strings.EqualFold(request.Type, "ProcessSubmitRequest"):
		return vm.approvalProcessSubmitRequest(request, allOrNone, single)
	case strings.EqualFold(request.Type, "Approval.ProcessWorkitemRequest") || strings.EqualFold(request.Type, "ProcessWorkitemRequest"):
		return vm.approvalProcessWorkitemRequest(request, allOrNone)
	default:
		return Null, unsupportedCallError("Approval.process request type " + request.Type)
	}
}

func (vm *VM) approvalProcessSubmitRequest(request Value, allOrNone, single bool) (answer Value, err error) {
	objectID := approvalRequestID(request, "ObjectId")
	if objectID.Kind == ValueNull {
		return approvalSubmitFailureResult(allOrNone, "REQUIRED_FIELD_MISSING", "missing required field: [objectId]", []string{"objectId"})
	}
	objectIDText, ok := approvalValueIDText(objectID)
	if !ok || strings.TrimSpace(objectIDText) == "" {
		return approvalProcessFailureResult(allOrNone, objectID, "INVALID_FIELD", "ObjectId is invalid", []string{"ObjectId"})
	}
	objectName, ok := vm.approvalObjectNameForID(storage.ID(objectIDText))
	if !ok {
		return approvalProcessFailureResult(allOrNone, objectID, "INVALID_CROSS_REFERENCE_KEY", "ObjectId record is missing", []string{"ObjectId"})
	}
	var definition storage.Record
	if single && !allOrNone {
		definition = vm.initialUpdateDefinition(request, objectName, storage.ID(objectIDText))
	}
	initial := definition.ID != ""
	if !initial {
		definition, ok, err = vm.approvalProcessDefinitionForRequest(request, objectName)
	}
	if err != nil {
		return Null, err
	}
	if !ok {
		return approvalSubmitFailureResult(allOrNone, "NO_APPLICABLE_PROCESS", "No applicable approval process was found.", nil)
	}
	for _, instance := range vm.Org.Objects["ProcessInstance"].Records {
		if storage.IDsEqual(storage.ID(storageStringField(instance, "TargetObjectId")), storage.ID(objectIDText)) && strings.EqualFold(storageStringField(instance, "Status"), "Pending") {
			return approvalSubmitFailureResult(allOrNone, "ALREADY_IN_PROCESS", "This record is currently in an approval process. A record can be in only one approval process at a time.", nil)
		}
	}
	routing := storageStringField(definition, "GladeApprovalRouting")
	if routing == "owner" || routing == "adhoc" || initial {
		record, exists := vm.approvalRecordByID(objectName, storage.ID(objectIDText))
		owner := record.System.OwnerID
		if owner == "" {
			owner = storage.ID(storageStringField(record, "OwnerId"))
		}
		submitter := approvalRequestID(request, "SubmitterId")
		if !exists || !storage.IDsEqual(owner, storage.ID(vm.currentUserID())) || (submitter.Kind != ValueNull && !storage.IDsEqual(storage.ID(scalarText(submitter)), storage.ID(vm.currentUserID()))) {
			return Null, unsupportedCallError("Approval.process hosted approval engine routing")
		}
	}
	var actorID storage.ID
	if routing == "adhoc" || initial {
		_, approvers, _ := objectFieldValue(request, "NextApproverIds")
		if len(approvers.Coll.GetList()) != 1 {
			return approvalSubmitFailureResult(allOrNone, "REQUIRED_FIELD_MISSING", "missing required field: [nextApproverIds]", []string{"nextApproverIds"})
		}
		text, ok := approvalValueIDText(approvers.Coll.GetList()[0])
		actorID = storage.ID(text)
		if !ok || !storage.IDsEqual(actorID, storage.ID(vm.currentUserID())) {
			if object, known := vm.approvalObjectNameForID(actorID); known && object != "User" {
				return approvalSubmitFailureResult(allOrNone, "FIELD_INTEGRITY_EXCEPTION", "Actor ID: id value of incorrect type: "+text, []string{"ActorId"})
			}
			return Null, unsupportedCallError("Approval.process hosted approval engine routing")
		}
	} else {
		actorID, err = vm.approvalSubmitActor(request, definition)
		if err != nil {
			return Null, err
		}
	}
	if initial {
		// Validate before publishing an instance. If creating the work item
		// fails, the field update and instance belong to the same rollback.
		point := vm.beginDMLRollbackPoint(true, false)
		defer func() {
			defer vm.finishDMLRollbackPoint(point)
			if err != nil || !answer.Fields["success"].Bool {
				if restoreErr := vm.restoreDMLRollbackPoint(point); restoreErr != nil {
					answer, err = Null, restoreErr
				}
			}
		}()
		record, _ := vm.approvalRecordByID(objectName, storage.ID(objectIDText))
		vm.recordIsolationJournalMutation(record.Object, record.ID, record, true)
		engine := vm.newDMLEngine(nil)
		changed, updateErr := engine.ApplyApprovalFieldUpdate(record, storageStringField(definition, "GladeApprovalUpdate"))
		if failure, refused := dml.FlowRowFailure(updateErr); refused {
			row := failure.Result
			return approvalSubmitFailureResult(false, row.StatusCode, row.Error, row.Fields)
		}
		if updateErr != nil || !changed {
			return Null, unsupportedCallError("Approval.process hosted approval engine routing")
		}
	}
	instanceID, err := vm.approvalCreateProcessInstance(storage.ID(objectIDText), definition)
	if err != nil {
		return Null, err
	}
	workitemID, err := vm.approvalCreateWorkitem(instanceID, actorID)
	if err != nil {
		return Null, err
	}
	vm.approvalCreateStep(instanceID, storage.ID(vm.currentUserID()), "Started", approvalRequestString(request, "Comments"))
	vm.approvalStoreHistory(workitemID, instanceID, storage.ID(objectIDText), actorID, "Pending", "")
	if routing == "owner" {
		vm.approvalSetRecordLocked(objectName, storage.ID(objectIDText), true)
	}
	result := approvalProcessResult(true, objectID, nil)
	result.Fields["instanceId"] = platformScalar("Id", string(instanceID))
	result.Fields["instanceStatus"] = String("Pending")
	result.Fields["actorIds"] = List(platformScalar("Id", string(actorID)))
	result.Fields["newWorkitemIds"] = List(platformScalar("Id", string(workitemID)))
	return result, nil
}

func (vm *VM) approvalProcessWorkitemRequest(request Value, allOrNone bool) (Value, error) {
	workitemID := approvalRequestID(request, "WorkitemId")
	if workitemID.Kind == ValueNull {
		return approvalProcessMissingIDResult(allOrNone, "WorkitemId")
	}
	workitemIDText, ok := approvalValueIDText(workitemID)
	if !ok || strings.TrimSpace(workitemIDText) == "" {
		return approvalProcessFailureResult(allOrNone, workitemID, "INVALID_FIELD", "WorkitemId is invalid", []string{"WorkitemId"})
	}
	action := strings.TrimSpace(approvalRequestString(request, "Action"))
	if action == "" {
		return approvalProcessFailureResult(allOrNone, workitemID, "REQUIRED_FIELD_MISSING", "Action is required", []string{"Action"})
	}
	comments := approvalRequestString(request, "Comments")
	return vm.approvalApplyWorkitemAction(storage.ID(workitemIDText), action, comments, allOrNone)
}

func approvalRequestID(request Value, field string) Value {
	_, value, ok := objectFieldValue(request, field)
	if !ok || value.Kind == ValueNull {
		return Null
	}
	return value
}

func approvalRequestString(request Value, field string) string {
	_, value, ok := objectFieldValue(request, field)
	if !ok || value.Kind == ValueNull {
		return ""
	}
	if value.Kind == ValueString {
		return value.Text
	}
	if text, ok := idValueText(value); ok {
		return text
	}
	return value.String()
}

func approvalRequestBool(request Value, field string) (bool, bool) {
	_, value, ok := objectFieldValue(request, field)
	if !ok || value.Kind == ValueNull || value.Kind != ValueBool {
		return false, false
	}
	return value.Bool, true
}

func approvalProcessMissingIDResult(allOrNone bool, field string) (Value, error) {
	errValue := databaseErrorValue(dml.Error{StatusCode: "REQUIRED_FIELD_MISSING", Message: field + " is required", Fields: []string{field}})
	if allOrNone {
		nativeField := strings.ToLower(field[:1]) + field[1:]
		return Null, newExceptionError("System.DmlException", "Process failed. First exception on row 0; first error: REQUIRED_FIELD_MISSING, missing required field: ["+nativeField+"]: ["+nativeField+"]")
	}
	return approvalProcessResult(false, Null, []Value{errValue}), nil
}

func approvalProcessFailureResult(allOrNone bool, entityID Value, statusCode, message string, fields []string) (Value, error) {
	errValue := databaseErrorValue(dml.Error{StatusCode: statusCode, Message: message, Fields: fields})
	if allOrNone {
		return Null, newExceptionError("DmlException", message)
	}
	return approvalProcessResult(false, entityID, []Value{errValue}), nil
}

func approvalSubmitFailureResult(allOrNone bool, statusCode, message string, fields []string) (Value, error) {
	if allOrNone {
		return Null, rowDMLException("process", []dml.Result{{StatusCode: statusCode, Error: message, Fields: fields}}, nil)
	}
	errValue := databaseErrorValue(dml.Error{StatusCode: statusCode, Message: message, Fields: fields})
	result := approvalProcessResult(false, Null, []Value{errValue})
	result.Fields["actorIds"] = Null
	return result, nil
}

func approvalProcessResult(success bool, entityID Value, errors []Value) Value {
	result := Object("Approval.ProcessResult")
	result.Fields["success"] = Bool(success)
	result.Fields["entityId"] = entityID
	result.Fields["instanceId"] = Null
	result.Fields["instanceStatus"] = Null
	result.Fields["actorIds"] = List()
	result.Fields["newWorkitemIds"] = List()
	result.Fields["errors"] = List(errors...)
	if success && len(errors) == 0 {
		// approval_verify submit/approve/reject/recall (API 62/67): a
		// successful ProcessResult returns null from getErrors().
		result.Fields["errors"] = Null
	}
	return result
}

// NATIVE save_ends_values/org.tsv:38-40 istest 62.0. One unnamed,
// owner-submitted request with the submitter as the sole ad hoc approver.
// Mixed processes, ambiguous matches and unobserved routes stay hosted.
func (vm *VM) initialUpdateDefinition(request Value, object string, id storage.ID) storage.Record {
	if vm.testExecutionEntry == nil || !vm.savedFieldOrderContext() || vm.testContext.SeeAllData || vm.userRunAsDepth() != 0 ||
		vm.currentSourceAPIVersion() != "62.0" ||
		approvalRequestString(request, "ProcessDefinitionNameOrId") != "" || approvalRequestID(request, "SubmitterId").Kind != ValueNull {
		return storage.Record{}
	}
	_, skipSpecified := approvalRequestBool(request, "SkipEntryCriteria")
	actors := approvalRequestIDList(request, "NextApproverIds")
	if skipSpecified || len(actors) != 1 || !storage.IDsEqual(actors[0], storage.ID(vm.currentUserID())) {
		return storage.Record{}
	}
	record, found := vm.approvalRecordByID(object, id)
	if !found || record.System.IsDeleted {
		return storage.Record{}
	}
	var selected storage.Record
	engine := vm.newDMLEngine(nil)
	for _, process := range vm.Org.Objects["ProcessDefinition"].Records {
		if !approvalProcessDefinitionActive(process) || !strings.EqualFold(storageStringField(process, "TableEnumOrId"), object) {
			continue
		}
		if storageStringField(process, "GladeApprovalRouting") != "initialFieldUpdate" {
			return storage.Record{}
		}
		match, supported := engine.ApprovalEntryMatches(record, storageStringField(process, "GladeApprovalEntryField"), storageStringField(process, "GladeApprovalEntryValue"))
		if !supported || match && selected.ID != "" {
			return storage.Record{}
		}
		if match {
			selected = process
		}
	}
	return selected
}

func (vm *VM) approvalProcessDefinitionForRequest(request Value, objectName string) (storage.Record, bool, error) {
	nameOrID := strings.TrimSpace(approvalRequestString(request, "ProcessDefinitionNameOrId"))
	if vm == nil || vm.Org == nil {
		return storage.Record{}, false, nil
	}
	object, ok := vm.Org.Objects["ProcessDefinition"]
	if !ok {
		return storage.Record{}, false, nil
	}
	skip, skipSpecified := approvalRequestBool(request, "SkipEntryCriteria")
	var selected storage.Record
	found := false
	for _, record := range sortedStorageRecords(object.Records) {
		if !approvalProcessDefinitionActive(record) || !strings.EqualFold(storageStringField(record, "TableEnumOrId"), objectName) {
			continue
		}
		if nameOrID != "" {
			recordID := string(record.ID)
			idMatch := len(nameOrID) == 15 && len(recordID) >= 15 && recordID[:15] == nameOrID
			if !idMatch && !strings.EqualFold(storageStringField(record, "DeveloperName"), nameOrID) {
				continue
			}
		}
		if routing := storageStringField(record, "GladeApprovalRouting"); routing == "" && skipSpecified && !skip {
			return storage.Record{}, false, unsupportedCallError("Approval.process hosted approval engine routing")
		}
		if !(skip && nameOrID != "") {
			criteria := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(storageStringField(record, "GladeApprovalCriteria")), " ", ""))
			switch criteria {
			case "", "TRUE", "TRUE()":
			case "FALSE", "FALSE()":
				continue
			default:
				return storage.Record{}, false, unsupportedCallError("Approval.process hosted approval engine routing")
			}
		}
		routing := storageStringField(record, "GladeApprovalRouting")
		// The captured manual request selects its process and evaluates its entry criteria.
		manual := routing == "adhoc" && nameOrID != "" && !skip
		if routing != "" && routing != "owner" && !manual {
			return storage.Record{}, false, unsupportedCallError("Approval.process hosted approval engine routing")
		}
		if found {
			return storage.Record{}, false, unsupportedCallError("Approval.process hosted approval engine routing")
		}
		selected, found = record, true
	}
	return selected, found, nil
}

func approvalProcessDefinitionActive(record storage.Record) bool {
	state := strings.TrimSpace(storageStringField(record, "State"))
	return state == "" || strings.EqualFold(state, "Active")
}

func (vm *VM) approvalSubmitActor(request Value, definition storage.Record) (storage.ID, error) {
	// Owner-assigned steps use their configured actor when a request includes approvers.
	if actorIDs := approvalRequestIDList(request, "NextApproverIds"); len(actorIDs) != 0 && storageStringField(definition, "GladeApprovalRouting") != "owner" {
		if len(actorIDs) != 1 || strings.HasPrefix(string(actorIDs[0]), "00G") {
			return "", unsupportedCallError("Approval.process hosted approval engine routing")
		}
		return actorIDs[0], nil
	}
	node, ok := vm.approvalFirstProcessNode(definition.ID)
	if ok {
		for _, field := range []string{"ActorId", "ApproverId", "AssignedApproverId"} {
			if actorID := storage.ID(strings.TrimSpace(storageStringField(node, field))); actorID != "" {
				if strings.HasPrefix(string(actorID), "00G") {
					return "", unsupportedCallError("Approval.process hosted approval engine routing")
				}
				return actorID, nil
			}
		}
	}
	if current := vm.currentUserID(); current != "" {
		return storage.ID(current), nil
	}
	return storage.DefaultUserID, nil
}

func approvalRequestIDList(request Value, field string) []storage.ID {
	_, value, ok := objectFieldValue(request, field)
	if !ok || value.Kind != ValueList {
		return nil
	}
	out := make([]storage.ID, 0, len(value.Coll.GetList()))
	for _, item := range value.Coll.GetList() {
		text, ok := approvalValueIDText(item)
		if !ok || strings.TrimSpace(text) == "" {
			continue
		}
		out = append(out, storage.ID(text))
	}
	return out
}

func (vm *VM) approvalFirstProcessNode(definitionID storage.ID) (storage.Record, bool) {
	if vm == nil || vm.Org == nil {
		return storage.Record{}, false
	}
	object, ok := vm.Org.Objects["ProcessNode"]
	if !ok {
		return storage.Record{}, false
	}
	for _, record := range sortedStorageRecords(object.Records) {
		if storage.IDsEqual(storage.ID(strings.TrimSpace(storageStringField(record, "ProcessDefinitionId"))), definitionID) {
			return record, true
		}
	}
	return storage.Record{}, false
}

func (vm *VM) approvalCreateProcessInstance(objectID storage.ID, definition storage.Record) (storage.ID, error) {
	submitterID := storage.ID(vm.currentUserID())
	if submitterID == "" {
		submitterID = storage.DefaultUserID
	}
	id, err := vm.approvalNextID("ProcessInstance", "04g")
	if err != nil {
		return "", err
	}
	record := storage.Record{
		ID:     id,
		Object: "ProcessInstance",
		Fields: map[string]storage.Value{
			"Id":                  storage.IDValue(id),
			"TargetObjectId":      storage.IDValue(objectID),
			"ProcessDefinitionId": storage.IDValue(definition.ID),
			"Status":              storage.StringValue("Pending"),
			"SubmittedById":       storage.IDValue(submitterID),
			"IsDeleted":           storage.BooleanValue(false),
		},
	}
	vm.approvalStoreRecord(record)
	return id, nil
}

func (vm *VM) approvalCreateWorkitem(instanceID storage.ID, actorID storage.ID) (storage.ID, error) {
	id, err := vm.approvalNextID("ProcessInstanceWorkitem", "04i")
	if err != nil {
		return "", err
	}
	record := storage.Record{
		ID:     id,
		Object: "ProcessInstanceWorkitem",
		Fields: map[string]storage.Value{
			"Id":                storage.IDValue(id),
			"ProcessInstanceId": storage.IDValue(instanceID),
			"ActorId":           storage.IDValue(actorID),
			"OriginalActorId":   storage.IDValue(actorID),
			"IsDeleted":         storage.BooleanValue(false),
		},
	}
	vm.approvalStoreRecord(record)
	return id, nil
}

func (vm *VM) approvalApplyWorkitemAction(workitemID storage.ID, action string, comments string, allOrNone bool) (Value, error) {
	status := ""
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "approve", "approved":
		status = "Approved"
	case "reject", "rejected":
		status = "Rejected"
	case "removed":
		status = "Removed"
	default:
		if allOrNone {
			return Null, rowDMLException("process", []dml.Result{{StatusCode: "INVALID_OPERATION", Error: "Illegal transition type"}}, nil)
		}
		return approvalProcessFailureResult(false, platformScalar("Id", string(workitemID)), "INVALID_OPERATION", "Illegal transition type", nil)
	}
	workitem, ok := vm.approvalRecordByID("ProcessInstanceWorkitem", workitemID)
	if !ok {
		return approvalProcessFailureResult(allOrNone, platformScalar("Id", string(workitemID)), "INVALID_CROSS_REFERENCE_KEY", "WorkitemId record is missing", []string{"WorkitemId"})
	}
	if workitem.System.IsDeleted {
		// approval_verify decideAgain (API 62/67): a workitem that was already
		// approved, rejected or recalled is an invalid cross reference.
		if allOrNone {
			return Null, rowDMLException("process", []dml.Result{{StatusCode: "INVALID_CROSS_REFERENCE_KEY", Error: "invalid cross reference id"}}, nil)
		}
		return approvalProcessFailureResult(false, platformScalar("Id", string(workitemID)), "INVALID_CROSS_REFERENCE_KEY", "invalid cross reference id", nil)
	}
	instanceID := storage.ID(strings.TrimSpace(storageStringField(workitem, "ProcessInstanceId")))
	instance, ok := vm.approvalRecordByID("ProcessInstance", instanceID)
	if !ok {
		return approvalProcessFailureResult(allOrNone, platformScalar("Id", string(workitemID)), "INVALID_CROSS_REFERENCE_KEY", "ProcessInstance record is missing", []string{"ProcessInstanceId"})
	}
	actorID := storage.ID(strings.TrimSpace(storageStringField(workitem, "ActorId")))
	definitionID := storage.ID(strings.TrimSpace(storageStringField(instance, "ProcessDefinitionId")))
	definition, definitionExists := vm.approvalRecordByID("ProcessDefinition", definitionID)
	if definitionExists && storageStringField(definition, "GladeApprovalRouting") == "owner" && !storage.IDsEqual(actorID, storage.ID(vm.currentUserID())) {
		return Null, unsupportedCallError("Approval.process hosted approval engine routing")
	}
	// approval_verify recall (API 62/67): the submitter recalls a pending
	// request of a process with allowRecall. Other recall shapes are not
	// captured and stay with the hosted engine.
	if status == "Removed" && (!definitionExists || storageStringField(definition, "GladeApprovalRecall") != "true" || !storage.IDsEqual(storage.ID(storageStringField(instance, "SubmittedById")), storage.ID(vm.currentUserID()))) {
		return Null, unsupportedCallError("Approval.process hosted approval engine routing")
	}
	// The stored rows can be shared with the org this one was cloned from.
	// Change copies and leave the originals to the rollback journal.
	instanceBefore := instance
	instance = instance.Clone()
	instance.Fields["Status"] = storage.StringValue(status)
	instance.Fields["LastActorId"] = storage.IDValue(actorID)
	vm.approvalUpdateRecord(instance, instanceBefore)

	workitemBefore := workitem
	workitem = workitem.Clone()
	workitem.System.IsDeleted = true
	workitem.Fields["IsDeleted"] = storage.BooleanValue(true)
	vm.approvalUpdateRecord(workitem, workitemBefore)
	// ProcessInstanceHistory (StepsAndWorkitems) lists steps and open
	// workitems. A recall turns the workitem entry into Removed and adds no
	// ProcessInstanceStep; approve and reject replace it with a step.
	if history, ok := vm.approvalRecordByID("ProcessInstanceHistory", workitemID); ok {
		historyBefore := history
		history = history.Clone()
		if status == "Removed" {
			history.Fields["StepStatus"] = storage.StringValue("Removed")
			history.Fields["IsPending"] = storage.BooleanValue(false)
		} else {
			history.System.IsDeleted = true
			history.Fields["IsDeleted"] = storage.BooleanValue(true)
		}
		vm.approvalUpdateRecord(history, historyBefore)
	}
	if status != "Removed" {
		vm.approvalCreateStep(instanceID, actorID, status, comments)
	}
	if definitionExists && storageStringField(definition, "GladeApprovalRouting") == "owner" {
		targetID := storage.ID(strings.TrimSpace(storageStringField(instance, "TargetObjectId")))
		if objectName, ok := vm.approvalObjectNameForID(targetID); ok {
			vm.approvalSetRecordLocked(objectName, targetID, false)
		}
	}

	result := approvalProcessResult(true, platformScalar("Id", string(workitemID)), nil)
	result.Fields["instanceId"] = platformScalar("Id", string(instanceID))
	result.Fields["instanceStatus"] = String(status)
	result.Fields["actorIds"] = List(platformScalar("Id", string(actorID)))
	return result, nil
}

func (vm *VM) approvalCreateStep(instanceID storage.ID, actorID storage.ID, status string, comments string) {
	id, err := vm.approvalNextID("ProcessInstanceStep", "04h")
	if err != nil {
		return
	}
	defer func() {
		if instance, ok := vm.approvalRecordByID("ProcessInstance", instanceID); ok {
			vm.approvalStoreHistory(id, instanceID, storage.ID(strings.TrimSpace(storageStringField(instance, "TargetObjectId"))), actorID, status, comments)
		}
	}()
	record := storage.Record{
		ID:     id,
		Object: "ProcessInstanceStep",
		Fields: map[string]storage.Value{
			"Id":                storage.IDValue(id),
			"ProcessInstanceId": storage.IDValue(instanceID),
			"ActorId":           storage.IDValue(actorID),
			"OriginalActorId":   storage.IDValue(actorID),
			"StepStatus":        storage.StringValue(status),
			"Comments":          storage.StringValue(comments),
		},
	}
	vm.approvalStoreRecord(record)
}

// approvalStoreHistory mirrors a step or workitem as ProcessInstanceHistory
// under the same Id (approval_verify StepsAndWorkitems rows, API 62/67).
func (vm *VM) approvalStoreHistory(id, instanceID, targetID, actorID storage.ID, status, comments string) {
	vm.approvalStoreRecord(storage.Record{
		ID:     id,
		Object: "ProcessInstanceHistory",
		Fields: map[string]storage.Value{
			"Id":                storage.IDValue(id),
			"ProcessInstanceId": storage.IDValue(instanceID),
			"TargetObjectId":    storage.IDValue(targetID),
			"ActorId":           storage.IDValue(actorID),
			"OriginalActorId":   storage.IDValue(actorID),
			"StepStatus":        storage.StringValue(status),
			"Comments":          storage.StringValue(comments),
			"IsPending":         storage.BooleanValue(status == "Pending"),
			"IsDeleted":         storage.BooleanValue(false),
		},
	})
}

func (vm *VM) approvalObjectNameForID(id storage.ID) (string, bool) {
	if vm == nil || vm.Org == nil || id == "" {
		return "", false
	}
	for objectName, object := range vm.Org.Objects {
		if _, _, ok := storage.LookupRecordByID(object.Records, id); ok {
			return objectName, true
		}
	}
	return vm.sObjectNameForID(string(id))
}

func (vm *VM) approvalRecordByID(objectName string, id storage.ID) (storage.Record, bool) {
	if vm == nil || vm.Org == nil || id == "" {
		return storage.Record{}, false
	}
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return storage.Record{}, false
	}
	_, record, ok := storage.LookupRecordByID(object.Records, id)
	return record, ok
}

func (vm *VM) approvalStoreRecord(record storage.Record) {
	if vm == nil || vm.Org == nil || record.Object == "" || record.ID == "" {
		return
	}
	storage.EnsureStandardObject(vm.Org, record.Object)
	storage.EnsureMutableObjectRecords(vm.Org, record.Object)
	object := vm.Org.Objects[record.Object]
	if object.Records == nil {
		object.SetRecords(make(map[storage.ID]storage.Record))
	}
	vm.recordIsolationJournalMutation(record.Object, record.ID, storage.Record{}, false)
	object.PutRecord(record.ID, record)
	vm.Org.Objects[record.Object] = object
}

// approvalSetRecordLocked uses the same copy-on-write and rollback journal as
// record actions, so approval state stays transactionally isolated.
func (vm *VM) approvalSetRecordLocked(objectName string, id storage.ID, locked bool) {
	if vm == nil || vm.Org == nil || id == "" {
		return
	}
	storage.EnsureMutableObjectRecords(vm.Org, objectName)
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return
	}
	storedID, record, ok := storage.LookupRecordByID(object.Records, id)
	if !ok {
		return
	}
	vm.recordIsolationJournalMutation(objectName, storedID, record, true)
	record.System.Locked = locked
	object.PutRecord(storedID, record)
	vm.Org.Objects[objectName] = object
}

func (vm *VM) approvalUpdateRecord(record storage.Record, before storage.Record) {
	if vm == nil || vm.Org == nil || record.Object == "" || record.ID == "" {
		return
	}
	storage.EnsureStandardObject(vm.Org, record.Object)
	storage.EnsureMutableObjectRecords(vm.Org, record.Object)
	object := vm.Org.Objects[record.Object]
	if object.Records == nil {
		object.SetRecords(make(map[storage.ID]storage.Record))
	}
	vm.recordIsolationJournalMutation(record.Object, record.ID, before, true)
	object.PutRecord(record.ID, record)
	vm.Org.Objects[record.Object] = object
}

func (vm *VM) approvalNextID(objectName string, fallbackPrefix string) (storage.ID, error) {
	if vm == nil || vm.Org == nil {
		return "", fmt.Errorf("Approval.process requires org storage")
	}
	storage.EnsureStandardObject(vm.Org, objectName)
	storage.EnsureUniqueKeyPrefixes(vm.Org)
	object := vm.Org.Objects[objectName]
	prefix := strings.TrimSpace(object.Definition.KeyPrefix)
	if prefix == "" {
		prefix = fallbackPrefix
	}
	if vm.Org.IDSequences == nil {
		vm.Org.IDSequences = make(map[string]uint64)
	}
	vm.recordIsolationJournalSequence(objectName)
	generator := storage.NewRuntimeIDGenerator(map[string]string{objectName: prefix})
	generator.Sequences = vm.Org.IDSequences
	// Steps and work items also need the same ID free in history.
	var history storage.ObjectState
	if objectName == "ProcessInstanceStep" || objectName == "ProcessInstanceWorkitem" {
		history = vm.Org.Objects["ProcessInstanceHistory"]
	}
	for {
		id, err := generator.Next(objectName)
		if err != nil {
			return "", err
		}
		if !object.HasRecordID(id) && (len(history.Records) == 0 || !history.HasRecordID(id)) {
			return id, nil
		}
	}
}

func approvalValueIDText(value Value) (string, bool) {
	if text, ok := idValueText(value); ok {
		return text, true
	}
	if value.Kind == ValueObject {
		if _, id, ok := objectFieldValue(value, "Id"); ok {
			return idValueText(id)
		}
	}
	return "", false
}

func sortedStorageRecords(records map[storage.ID]storage.Record) []storage.Record {
	keys := make([]string, 0, len(records))
	byID := make(map[string]storage.Record, len(records))
	for id, record := range records {
		key := string(id)
		keys = append(keys, key)
		byID[key] = record
	}
	sort.Strings(keys)
	out := make([]storage.Record, 0, len(keys))
	for _, key := range keys {
		out = append(out, byID[key])
	}
	return out
}
