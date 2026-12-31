package vm

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode/utf16"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

type platformEventPublishRoute uint8

const (
	eventBusPublishDefault platformEventPublishRoute = iota
	eventBusPublishAccessLevel
	databaseInsertEvent
	databaseInsertImmediateEvent
)

func (vm *VM) eventBusPublish(args []Value, result *Result) (Value, error) {
	return vm.eventBusPublishRoute(args, result, true, eventBusPublishDefault)
}

// Captures cover scalar and erased single publication, plus homogeneous blank
// standard-event lists. Mixed custom/standard lists retain their earlier path.
func (vm *VM) namedStandardPublishShape(arg Value) bool {
	if arg.Kind != ValueList {
		return true
	}
	elementType, _ := collectionElementType(runtimeObjectType(arg))
	if strings.EqualFold(elementType, "SObject") && len(arg.Coll.GetList()) == 1 {
		return true
	}
	for _, record := range arg.Coll.GetList() {
		if record.projectClass || !vm.replayDescribeStandardEvent(record.Type) {
			return false
		}
	}
	return true
}

func (vm *VM) eventBusPublishRoute(args []Value, result *Result, namedSource bool, route platformEventPublishRoute) (Value, error) {
	accessLevelRoute := route == eventBusPublishAccessLevel
	if len(args) < 1 || len(args) > 2 {
		return Null, fmt.Errorf("EventBus.publish expects event record or list and optional callback")
	}
	records := []Value{args[0]}
	if args[0].Kind == ValueList {
		records = args[0].Coll.GetList()
	}
	if len(records) == 0 {
		return List(), nil
	}
	elementType, _ := collectionElementType(args[0].Type)
	// NATIVE null elements abort before either overload returns a result.
	// g2p_named_change_events/org.tsv:2 named 50.0 and :59 named 50.0.
	changeList := namedSource && vm.currentMethod.ClassName != "" && !accessLevelRoute &&
		args[0].Kind == ValueList && isChangeEventObjectName(elementType)
	legacyStandardPublish := vm.capturedLegacyStandardEventPublish(args)
	// R176: duplicate event aliases are rejected before either is published.
	seen := make(map[uint64]bool)
	var duplicateError error
	for _, record := range records {
		if record.Kind == ValueNull {
			if args[0].Kind == ValueList {
				if changeList {
					return Null, NewUncatchablePlatformFault("Internal Salesforce.com Error")
				}
				// Native nullListElement/mixedNullElement return unstable hosted
				// internal errors. Keep that outcome as an explicit local boundary.
				return Null, newExceptionError("System.UnsupportedOperationException", "EventBus.publish with null list elements is unavailable locally: Salesforce returned an unstable internal error")
			}
			return Null, newExceptionError("NullPointerException", "Attempt to de-reference a null object")
		}
		if record.Ref != 0 && seen[record.Ref] {
			duplicateError = newExceptionError("ListException", "Before Insert or Upsert list must not have two identically equal elements")
			if len(args) != 1 || !vm.capturedDuplicateImmediateEventPair(args[0]) {
				return Null, duplicateError
			}
		}
		seen[record.Ref] = record.Ref != 0
	}
	// P011/P012: native callback publication aborts outside Apex catch.
	// Keep this hosted boundary explicit before any local publication state.
	if len(args) == 2 && args[1].Kind == ValueNull {
		for _, record := range records {
			if record.Kind == ValueObject && !record.projectClass && strings.EqualFold(runtimeObjectType(record), "BatchApexErrorEvent") {
				return Null, newExceptionError("System.UnsupportedOperationException", "EventBus.publish for BatchApexErrorEvent with a null callback requires the hosted event service")
			}
		}
	}
	// NATIVE publication_callbacks/org.tsv. A single callback must be
	// for a single topic. Reject the batch before publishing any row.
	// No row covers publishWithAccessLevel, which v0.5.4 let mix topics.
	if len(args) == 2 && args[1].Kind == ValueObject && !accessLevelRoute && len(records) > 1 && vm.newRefusals() {
		var topic string
		for _, record := range records {
			name := runtimeObjectType(record)
			if record.Kind != ValueObject || !vm.hasPlatformEventMetadata(name) {
				continue
			}
			name, _ = vm.resolveObjectName(name)
			if topic != "" && !strings.EqualFold(topic, name) {
				return Null, newExceptionError("System.UnexpectedException", "All events in the sObject list must be from the same event topic to use the publish callback")
			}
			topic = name
		}
	}
	ordinaryDMLRows := 0
	// A genuinely generic list uses ordinary DML. Supported forwarded lists
	// retain their concrete immediate-event provenance.
	if args[0].Kind == ValueList && strings.EqualFold(elementType, "SObject") &&
		!(len(args) == 1 && vm.capturedImmediateEventList(args[0])) {
		ordinaryDMLRows = len(records)
	} else {
		for _, record := range records {
			if vm.Org == nil {
				break
			}
			if objectName, ok := storage.ResolveObjectName(*vm.Org, record.Type); ok && strings.EqualFold(vm.Org.Objects[objectName].Definition.Metadata["publishBehavior"], "PublishAfterCommit") {
				ordinaryDMLRows++
			}
		}
	}
	if ordinaryDMLRows > 0 {
		if err := vm.incrementLimit("dmlStatements", 1); err != nil {
			return Null, err
		}
		if err := vm.incrementLimit("dmlRows", ordinaryDMLRows); err != nil {
			return Null, err
		}
	}
	if ordinaryDMLRows < len(records) {
		if err := vm.incrementLimit("publishImmediateDml", 1); err != nil {
			return Null, err
		}
	}
	if duplicateError != nil {
		return Null, duplicateError
	}
	results := make([]Value, 0, len(records))
	triggerRecords := make([]storage.Record, 0, len(records))
	eventUUIDs := make([]string, 0, len(records))
	// Native T/U/V controls: test-only allowance, evaluated in publish chunks.
	fileCallback := namedSource && vm.currentMethod.ClassName != "" && args[0].Kind == ValueList &&
		strings.EqualFold(elementType, "FileEvent") && len(args) == 2 && args[1].Kind != ValueNull
	// P004-P009: erased scalars and concrete standard-object lists can reject
	// DML while a genuine List<SObject> returns a row failure.
	namedStandardShape := len(args) == 1 && namedSource && vm.namedStandardPublishShape(args[0])
	standardPublishMode := func(record Value) int {
		if legacyStandardPublish {
			return 1
		}
		if namedStandardShape {
			if mode := vm.namedStandardEventPublishMode(record, route); mode != 0 {
				return mode
			}
		}
		if len(args) == 1 && args[0].Kind == ValueObject {
			return vm.replayDescribeStandardPublishMode(record)
		}
		return 0
	}
	rejectedStandardCallback := false
	quotaExceeded := false
	for recordIndex, record := range records {
		if vm.testContext != nil && recordIndex%200 == 0 {
			eligible := 0
			for _, candidate := range records[recordIndex:min(recordIndex+200, len(records))] {
				if vm.platformEventCanEnqueue(candidate, standardPublishMode(candidate) == 1) {
					eligible++
				}
			}
			quotaExceeded = vm.testContext.PlatformEventPublishes+eligible >= 500
			if quotaExceeded {
				// A refused chunk still counts: a later publish stays refused
				// (test_boundary_edges pe_after_stop).
				vm.testContext.PlatformEventPublishes += eligible
			}
		}
		if record.Kind != ValueObject {
			return Null, fmt.Errorf("EventBus.publish expects SObject event record(s)")
		}
		stored, err := vm.recordFromValue(&record)
		if err != nil {
			return Null, err
		}
		fileEvent := !record.projectClass && strings.EqualFold(stored.Object, "FileEvent")
		// NATIVE g2p_named_change_events/org.tsv:80 named 50.0 has an uncaught callback
		// exception. At :97 named 67.0 the callback returns a failed SaveResult.
		changeEvent := changeList && !record.projectClass && strings.EqualFold(stored.Object, elementType)
		if (fileCallback && fileEvent) || (changeEvent && len(args) == 2 && args[1].Kind != ValueNull) {
			api := vm.currentSourceExecutionPolicy().APIVersion
			if !apexversion.AtLeast(api, 67) {
				const message = "Something went wrong while attempting to publish events with a callback. Try again later."
				if fileEvent && !accessLevelRoute && len(records) == 1 && apexversion.AtLeast(api, 57) {
					// The named FileEvent capture catches this fault at APIs 57–66.
					exception := Object("System.UnexpectedException")
					exception.Fields["message"] = String(message)
					exception.exceptionFlags |= exceptionCatchableUnexpected
					return Null, &apexThrowError{value: exception}
				}
				return Null, &RuntimeError{Type: "System.UnexpectedException", Message: message}
			}
			results = append(results, platformEventSaveResult("", false, "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", "DML operation INSERT not allowed on "+stored.Object, nil))
			rejectedStandardCallback = true
			continue
		}
		// Named one-argument and null-callback forms.
		// NATIVE TypeException at 57-66 g2p_eventbus_lists/org.tsv:503 named 57.0;
		// NATIVE accepted at 67-68 g2p_eventbus_lists/org.tsv:513 named 67.0;
		// NATIVE callback fault at 57-68 g2p_eventbus_lists/org.tsv:465 named 57.0.
		if (changeEvent && len(args) == 1) || (fileEvent && namedSource && vm.currentMethod.ClassName != "" &&
			!accessLevelRoute && apexversion.AtLeast(vm.currentSourceExecutionPolicy().APIVersion, 57)) {
			api := vm.currentSourceExecutionPolicy().APIVersion
			if len(args) == 2 {
				const message = "Something went wrong while attempting to publish events with a callback. Try again later."
				exception := Object("System.UnexpectedException")
				exception.Fields["message"] = String(message)
				exception.exceptionFlags |= exceptionCatchableUnexpected
				return Null, &apexThrowError{value: exception}
			}
			if !apexversion.AtLeast(api, 67) {
				return Null, newExceptionError("TypeException", "DML operation INSERT not allowed on "+stored.Object)
			}
			results = append(results, platformEventSaveResult("", false, "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", "DML operation INSERT not allowed on "+stored.Object, nil))
			continue
		}
		standardMode := standardPublishMode(record)
		if strings.EqualFold(stored.Object, "BatchApexErrorEvent") && standardMode != 1 {
			message := "DML operation INSERT not allowed on BatchApexErrorEvent"
			if standardMode == -1 {
				if _, err := vm.assignNewPlatformEventUUID(record); err != nil {
					return Null, err
				}
				results = append(results, platformEventSaveResult("", false, "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", message, nil))
				continue
			}
			runtimeElementType, _ := collectionElementType(runtimeObjectType(args[0]))
			if args[0].Kind == ValueList && strings.EqualFold(runtimeElementType, "SObject") {
				results = append(results, platformEventSaveResult("", false, "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", message, nil))
				continue
			}
			return Null, newExceptionError("TypeException", message)
		}
		if !vm.hasPlatformEventMetadata(stored.Object) && standardMode != 1 {
			// Salesforce documents manual Apex publication of this standard event.
			// Validate invalid records without enabling local orchestration delivery.
			if len(args) == 1 && !record.projectClass && strings.EqualFold(stored.Object, "FlowOrchestrationEvent") && storage.IsKnownStandardObject(stored.Object) {
				if code, message, fields := vm.platformEventValidationError(stored); code != "" {
					results = append(results, platformEventSaveResult("", false, code, message, fields))
					continue
				}
				return Null, newExceptionError("System.UnsupportedOperationException", "EventBus.publish for FlowOrchestrationEvent requires the hosted orchestration service")
			}
			message := "The specified sObject or list of sObjects contains objects that aren’t platform events. You can publish only platform event objects using EventBus.publish. Ensure the type of the specified sObject is a platform event."
			if len(args) == 1 && vm.capturedNonEventAccountList(args[0]) {
				return Null, &RuntimeError{Type: "System.UnexpectedException", Message: message}
			}
			return Null, newExceptionError("UnexpectedException", message)
		}
		// Native event_publish_entity_access rows cover one custom event in
		// scalar, concrete-list and erased-list form in a Standard User runAs;
		// event_publish_list_profiles rows add lists of two and the Standard
		// Platform User and Minimum Access profiles (each result fails alike);
		// platform_event_profile_access rows add the profiles whose access is
		// their grants.
		if route == eventBusPublishDefault && namedSource && len(args) == 1 && vm.runAsSecureDefaults() && hasSuffixFold(stored.Object, "__e") && vm.eventPublishNeedsGrant(stored.Object) {
			readable := vm.eventPublishObjectPermission(stored.Object, "isAccessible")
			creatable := vm.eventPublishObjectPermission(stored.Object, "isCreateable")
			if !readable || !creatable {
				message := fmt.Sprintf("Access to entity '%s' denied", stored.Object)
				if readable {
					message = fmt.Sprintf("DML operation INSERT not allowed on %s", stored.Object)
				}
				results = append(results, platformEventSaveResult("", false, "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", message, nil))
				continue
			}
		}
		eventUUID, hasEventUUID := vm.platformEventUUID(record)
		if publishedID, ok := record.Fields[sobjectPublishedEventIDField]; ok {
			if text, ok := idTextFromValue(publishedID); ok {
				stored.ID = storage.ID(text)
			}
		}
		if stored.ID != "" {
			results = append(results, platformEventSaveResult(stored.ID, false, "INVALID_FIELD_FOR_INSERT_UPDATE", "The event can't be published because it contains an ID value.", nil))
			continue
		}
		if code, message, fields := vm.platformEventValidationError(stored); code != "" {
			results = append(results, platformEventSaveResult("", false, code, message, fields))
			continue
		}
		if quotaExceeded {
			results = append(results, platformEventSaveResult("", false, "LIMIT_EXCEEDED", "The number of platform event messages published from an Apex test context exceeded the limit of 500.", nil))
			continue
		}
		if !hasEventUUID {
			eventUUID, err = vm.assignNewPlatformEventUUID(record)
			if err != nil {
				return Null, err
			}
		}
		if vm.testContext != nil {
			vm.testContext.PlatformEventPublishes++
		}
		if vm.Org != nil {
			if _, err := vm.assignPendingInsertID(&stored); err != nil {
				return Null, err
			}
			// Publishing assigns event identity without exposing a ReplayId.
			record.Fields[sobjectPublishedEventIDField] = platformScalar("Id", string(stored.ID))
		}
		// The subscriber receives publication metadata; the publisher's SObject
		// keeps its unset CreatedDate and ReplayId fields.
		if stored.System.CreatedDate == "" && vm.hasPlatformEventMetadata(stored.Object) {
			stored.System.CreatedDate = formatPlatformDatetime(vm.fakeNow)
		}
		// Native subscribers see the publishing user in CreatedById (captured at
		// APIs 62.0 and 67.0 with Test.getEventBus().deliver()).
		if stored.System.CreatedByID == "" && vm.hasPlatformEventMetadata(stored.Object) {
			stored.System.CreatedByID = storage.ID(vm.currentUserInfoField("Id", storage.DefaultUserID))
		}
		stored.Fields["ReplayId"] = storage.StringValue(vm.nextEventBusReplayID())
		stored.Fields["EventUuid"] = storage.StringValue(eventUUID)
		if vm.testContext != nil && vm.testContext.RunAsDepth > vm.testContext.PackageRunAsDepth && namedSource && len(args) == 1 && args[0].Kind == ValueObject && stored.ID != "" {
			vm.testContext.eventParentPublishedIDs = append(vm.testContext.eventParentPublishedIDs, eventParentPublication{ID: stored.ID, AccessLevelRoute: accessLevelRoute})
		}
		triggerRecords = append(triggerRecords, stored)
		resultID := stored.ID
		if legacyStandardPublish {
			resultID = legacyStandardEventAcknowledgmentID(stored.ID)
		}
		code := "OPERATION_ENQUEUED"
		if len(args) == 2 && args[1].Kind == ValueObject && vm.hasPlatformEventMetadata(stored.Object) {
			code = "OPERATION_WITH_CALLBACK_ENQUEUED"
		}
		row := platformEventSaveResult(resultID, true, code, eventUUID, nil)
		if legacyStandardPublish {
			// These captured success rows expose id/success/errors only.
			delete(row.Fields, "error")
		}
		row.Fields[sobjectEventOperationIDField] = String(eventUUID)
		results = append(results, row)
		if len(args) == 2 {
			eventUUIDs = append(eventUUIDs, eventUUID)
		}
	}
	if len(args) == 2 && args[1].Kind != ValueNull {
		if args[1].Kind != ValueObject {
			return Null, fmt.Errorf("EventBus.publish callback expects object")
		}
		if vm.testContext == nil {
			// A list with an access level, or in code saved before API 50, can
			// mix topics. Each has its own publish behavior and so its outcome.
			for _, indices := range groupedRecordIndicesByObject(triggerRecords, 0) {
				topic := triggerRecords[indices[0]].Object
				if !vm.hasPlatformEventMetadata(topic) {
					continue
				}
				ids := make([]string, len(indices))
				for i, index := range indices {
					ids[i] = eventUUIDs[index]
				}
				vm.queuePublishCallback(topic, args[1], ids)
			}
		}
		// A synchronously rejected standard event has no publication UUID.
		if vm.testContext != nil && (!rejectedStandardCallback || len(eventUUIDs) > 0) {
			vm.testContext.EventPublishes = append(vm.testContext.EventPublishes, eventPublishCallback{
				Callback:   args[1],
				EventUUIDs: eventUUIDs,
			})
		}
	}
	if vm.testContext != nil {
		// Test.stopTest drains the queue without ending the test context.
		// Events published after it returns wait for explicit delivery.
		vm.testContext.PlatformEvents = append(vm.testContext.PlatformEvents, triggerRecords...)
	} else {
		// Capture the submitting transaction before opening the independent
		// subscriber window shared with publish-immediately events.
		publisher := vm.platformEventPublisherID()
		if _, err := vm.withAsyncLimitWindow(func() (Value, error) {
			return Null, vm.deliverPublisherEventBatches(triggerRecords, result, publisher, true)
		}); err != nil {
			return Null, err
		}
	}
	appendTrace(result, "apex.eventbus.publish", "apex.eventbus", map[string]any{
		"records":  len(records),
		"delivery": "local-after-insert-trigger",
	})
	if args[0].Kind == ValueList {
		return List(results...), nil
	}
	if len(results) == 0 {
		return Null, nil
	}
	return results[0], nil
}

const publishCallbackJobKind = "EventPublishCallback"

// NATIVE parent_publication_commit/org.tsv:36-41,60-65,84-89,108-113.
// A discarded after-commit publication still has a failure callback.
// Explicit test delivery has its own queue and keeps both successes.
func (vm *VM) queuePublishCallback(topic string, receiver Value, ids []string) {
	name, _ := vm.resolveObjectName(topic)
	callback := cloneValueDetachedPreserveRefs(receiver)
	detachAccessLevels(&callback, make(map[uint64]bool))
	vm.queueDetachedCallback(name, &eventPublishCallback{Callback: callback, EventUUIDs: ids})
}

func (vm *VM) queueDetachedCallback(name string, publish *eventPublishCallback) {
	if vm.holdPublication(func(refused bool) error {
		publish.Fail = publish.Fail || refused && vm.publishesAfterCommit(name)
		vm.queueDetachedCallback(name, publish)
		return nil
	}) {
		return
	}
	mark := vm.asyncMark()
	vm.enqueueAsyncJob(AsyncJob{Kind: publishCallbackJobKind, publishCallback: publish})
	vm.commitAsyncSince(mark, asyncDurableCommit)
	if vm.publishesAfterCommit(name) {
		vm.appendAsyncLedger(asyncLedgerEntry{undo: func(*VM) { publish.Fail = true }})
	}
}

// V004: invalid records do not consume the test publication allowance.
func (vm *VM) platformEventCanEnqueue(record Value, standardCanEnqueue bool) bool {
	if _, published := record.Fields[sobjectPublishedEventIDField]; published {
		return false
	}
	stored, err := vm.recordFromValue(&record)
	if err != nil || stored.ID != "" || (!standardCanEnqueue && !vm.hasPlatformEventMetadata(stored.Object)) {
		return false
	}
	code, _, _ := vm.platformEventValidationError(stored)
	return code == ""
}

// Platform event publication uses the captured SaveResult shape.
// These permission defaults are scoped to the captured event publish route of a
// user in System.runAs; they do not change describes or other object operations.
// A profile whose access is its grants needs one for the event, with a namespace
// too (namespaced_event_access/org.tsv), but not for a package's event.
func (vm *VM) eventPublishNeedsGrant(objectName string) bool {
	if vm.testContext == nil {
		return false
	}
	user := vm.testContext.CurrentUser
	profileName := vm.currentUserProfileName(user)
	return eventPublishDefaultProfile(profileName) ||
		vm.grantRuleCaptured(objectName) && vm.grantBasedProfile(profileName, stringField(user, "ProfileId"))
}

func eventPublishDefaultProfile(profileName string) bool {
	switch profileName {
	case "Standard User", "Standard Platform User", "Minimum Access - Salesforce":
		return true
	}
	return false
}

func (vm *VM) eventPublishObjectPermission(objectName, method string) bool {
	if !vm.currentUserObjectPermission(objectName, method) {
		return false
	}
	user := vm.testContext.CurrentUser
	if !eventPublishDefaultProfile(vm.currentUserProfileName(user)) {
		// Modify All Data opens the event without a row for it.
		return true
	}
	profileID := stringField(user, "ProfileId")
	for _, parent := range []string{profileID, vm.profileOwnedPermissionSetID(profileID)} {
		if _, present := vm.explicitObjectPermission(parent, objectName, method); present {
			return true
		}
	}
	return slices.ContainsFunc(vm.assignedPermissionSources(stringField(user, "Id")), func(source permissionGrantSource) bool {
		return vm.sourceObjectPermission(source, objectName, method)
	})
}

func platformEventSaveResult(id storage.ID, success bool, code, message string, fields []string) Value {
	row := Object("Database.SaveResult")
	row.Fields["success"] = Bool(success)
	row.Fields["id"] = Null
	if id != "" {
		row.Fields["id"] = platformScalar("Id", string(id))
	}
	row.Fields["error"] = String("")
	errValue := Object("Database.Error")
	errValue.Fields["message"] = String(message)
	errValue.Fields["statusCode"] = String(code)
	fieldValues := make([]Value, 0, len(fields))
	for _, field := range fields {
		fieldValues = append(fieldValues, String(field))
	}
	errValue.Fields["fields"] = List(fieldValues...)
	row.Fields["errors"] = List(errValue)
	return row
}

func (vm *VM) platformEventValidationError(record storage.Record) (string, string, []string) {
	if field, missing := vm.missingRequiredPlatformEventField(record); missing {
		return "REQUIRED_FIELD_MISSING", "You must enter a value: " + field, []string{field}
	}
	if vm.Org != nil {
		if objectName, ok := vm.resolveObjectName(record.Object); ok {
			definition := vm.Org.Objects[objectName].Definition
			names := make([]string, 0, len(definition.Fields))
			for name := range definition.Fields {
				names = append(names, name)
			}
			sort.Strings(names)
			for _, name := range names {
				field := definition.Fields[name]
				if value, ok := record.GetField(name); ok && field.Type == storage.FieldString && field.Length > 0 && value.Kind == storage.ValueString && len(utf16.Encode([]rune(value.String))) > field.Length {
					return "STRING_TOO_LONG", "Value too long for field", []string{name}
				}
			}
		}
	}
	return "", "", nil
}

// Captured event contracts use object provenance, rather than API-name spelling.
func (vm *VM) hasPlatformEventMetadata(objectName string) bool {
	if vm == nil || vm.Org == nil {
		return false
	}
	name, ok := vm.resolveObjectName(objectName)
	if !ok {
		return false
	}
	behavior := vm.Org.Objects[name].Definition.Metadata["publishBehavior"]
	return strings.EqualFold(behavior, "PublishImmediately") || strings.EqualFold(behavior, "PublishAfterCommit")
}

func (vm *VM) nextEventBusReplayID() string {
	vm.eventBusReplaySequence++
	return fmt.Sprintf("%d", vm.eventBusReplaySequence)
}

func eventBusGetOperationID(args []Value) (Value, error) {
	if len(args) != 1 {
		return Null, fmt.Errorf("EventBus.getOperationId expects result")
	}
	if args[0].Kind != ValueObject || !strings.EqualFold(args[0].Type, "Database.SaveResult") {
		return typedNull("String"), nil
	}
	operationID, ok := args[0].Fields[sobjectEventOperationIDField]
	if !ok || operationID.Kind != ValueString || operationID.Text == "" {
		return typedNull("String"), nil
	}
	return operationID, nil
}

func (vm *VM) eventBusPublishWithAccessLevel(args []Value, result *Result) (Value, error) {
	switch len(args) {
	case 2:
		// NATIVE EventBus.publishWithAccessLevel null access level apex_release_gates/org.tsv anonymous 62.0 67.0
		if args[1].Kind == ValueNull {
			return Null, newExceptionError("System.NullPointerException", "Argument 2 cannot be null")
		}
		if !isDatabaseAccessLevelValue(args[1]) {
			return Null, fmt.Errorf("EventBus.publishWithAccessLevel AccessLevel overload expects AccessLevel")
		}
		return vm.eventBusPublishRoute([]Value{args[0]}, result, true, eventBusPublishAccessLevel)
	case 3:
		if !isDatabaseAccessLevelValue(args[2]) {
			return Null, fmt.Errorf("EventBus.publishWithAccessLevel AccessLevel overload expects AccessLevel")
		}
		version := vm.currentSourceExecutionPolicy().APIVersion
		if args[1].Kind == ValueNull && args[0].Kind == ValueObject && vm.testContext != nil &&
			vm.testContext.RunAsDepth > vm.testContext.PackageRunAsDepth && (apexversion.Range{Since: 50, Until: 69}).Allows(version) {
			// Native scalar publication from runAs fails before enqueueing.
			return Null, newExceptionError("System.UnexpectedException", "Something went wrong while attempting to publish events with a callback. Try again later.")
		}
		return vm.eventBusPublishRoute([]Value{args[0], args[1]}, result, true, eventBusPublishAccessLevel)
	default:
		return Null, fmt.Errorf("EventBus.publishWithAccessLevel expects event record or list, optional callback, and AccessLevel")
	}
}

func (vm *VM) missingRequiredPlatformEventField(record storage.Record) (string, bool) {
	if vm == nil || vm.Org == nil {
		return "", false
	}
	objectName := record.Object
	if canonical, ok := vm.resolveObjectName(objectName); ok {
		objectName = canonical
	}
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return "", false
	}
	for name, field := range object.Definition.Fields {
		if !field.Required {
			continue
		}
		if isLocalPlatformEventSystemRequiredField(name) {
			continue
		}
		value, ok := record.GetField(name)
		if !ok && hasSuffixFold(name, "__c") {
			value, ok = record.GetField(name[:len(name)-3])
		}
		if !ok || value.Kind == storage.ValueNull {
			return name, true
		}
		if field.Type == storage.FieldString && strings.TrimSpace(value.String) == "" {
			return name, true
		}
	}
	return "", false
}

func isLocalPlatformEventSystemRequiredField(field string) bool {
	switch strings.ToLower(field) {
	case "id", "eventuuid", "replayid", "createddate", "createdbyid":
		return true
	default:
		return false
	}
}

func (vm *VM) assignNewPlatformEventUUID(record Value) (string, error) {
	id, err := vm.randomUUIDText()
	if err != nil {
		return "", fmt.Errorf("generate platform event UUID: %w", err)
	}
	putVMFieldPath(record, "EventUuid", String(id))
	return id, nil
}

func (vm *VM) platformEventUUID(record Value) (string, bool) {
	if !vm.hasPlatformEventMetadata(record.Type) {
		return "", false
	}
	_, value, ok := objectFieldValue(record, "EventUuid")
	if !ok || value.Kind == ValueNull {
		return "", false
	}
	text := ""
	switch value.Kind {
	case ValueString:
		text = value.Text
	case ValueObject:
		text, _ = platformScalarObjectText(value)
	}
	return text, text != ""
}

func (vm *VM) connectAPIOrganizationSettings(args []Value) (Value, error) {
	if len(args) != 0 {
		return Null, fmt.Errorf("ConnectApi.Organization.getSettings expects 0 arguments")
	}
	orgID := storage.DefaultOrgID
	if vm.Org != nil && vm.Org.OrgID != "" {
		orgID = vm.Org.OrgID
	}
	settings := Object("ConnectApi.OrganizationSettings")
	settings.Fields["id"] = String(orgID)
	settings.Fields["orgId"] = String(orgID)
	settings.Fields["name"] = String(vm.firstOrgRecordString("Organization", "Name", "Local Organization"))
	settings.Fields["defaultLanguage"] = String(vm.currentUserInfoField("LanguageLocaleKey", "en_US"))
	settings.Fields["defaultLocale"] = String(vm.currentUserInfoField("LocaleSidKey", "en_US"))
	settings.Fields["defaultTimeZone"] = connectAPITimeZone(vm.currentUserTimeZoneID())
	settings.Fields["userSettings"] = vm.connectAPIUserSettings()
	return settings, nil
}

func (vm *VM) connectAPIUserSettings() Value {
	settings := Object("ConnectApi.UserSettings")
	settings.Fields["approvalPosts"] = Bool(true)
	settings.Fields["canAccessPersonalStreams"] = Bool(true)
	settings.Fields["canFollow"] = Bool(true)
	settings.Fields["canModifyAllData"] = Bool(true)
	settings.Fields["canOwnGroups"] = Bool(true)
	settings.Fields["canViewAllData"] = Bool(true)
	settings.Fields["canViewAllGroups"] = Bool(true)
	settings.Fields["canViewAllUsers"] = Bool(true)
	settings.Fields["canViewCommunitySwitcher"] = Bool(true)
	settings.Fields["canViewFullUserProfile"] = Bool(true)
	settings.Fields["canViewPublicFiles"] = Bool(true)
	settings.Fields["currencySymbol"] = String("$")
	settings.Fields["externalUser"] = Bool(vm.currentUserInfoField("UserType", "") == "Guest")
	settings.Fields["fileSyncLimit"] = Int(0)
	settings.Fields["fileSyncStorageLimit"] = Int(0)
	settings.Fields["folderSyncLimit"] = Int(0)
	settings.Fields["hasAccessToInternalOrg"] = Bool(true)
	settings.Fields["hasChatter"] = Bool(true)
	settings.Fields["hasFileSync"] = Bool(false)
	settings.Fields["hasFieldServiceLocationTracking"] = Bool(false)
	settings.Fields["hasFieldServiceMobileAccess"] = Bool(false)
	settings.Fields["hasFileSyncManagedClientAutoUpdate"] = Bool(false)
	settings.Fields["hasRestDataApiAccess"] = Bool(true)
	settings.Fields["timeZone"] = connectAPITimeZone(vm.currentUserTimeZoneID())
	settings.Fields["userDefaultCurrencyIsoCode"] = String(vm.currentUserInfoField("DefaultCurrencyIsoCode", "USD"))
	settings.Fields["userId"] = String(vm.currentUserInfoField("Id", "005-local-user"))
	settings.Fields["userLocale"] = String(vm.currentUserInfoField("LocaleSidKey", "en_US"))
	return settings
}

func connectAPITimeZone(name string) Value {
	if strings.TrimSpace(name) == "" {
		name = "America/Los_Angeles"
	}
	tz := Object("ConnectApi.TimeZone")
	tz.Fields["id"] = String(name)
	tz.Fields["name"] = String(name)
	tz.Fields["displayName"] = String(name)
	tz.Fields["offset"] = Int(0)
	tz.Fields["gmtOffset"] = Int(0)
	return tz
}

func (vm *VM) callConnectAPICommunitiesStatic(className, methodName string, args []Value) (Value, bool, error) {
	if !strings.EqualFold(className, "ConnectApi.Communities") && !strings.EqualFold(className, "System.ConnectApi.Communities") {
		return Null, false, nil
	}
	switch strings.ToLower(methodName) {
	case "getcommunity":
		value, err := vm.connectAPICommunity(args)
		return value, true, err
	case "getcommunities":
		value, err := vm.connectAPICommunities(args)
		return value, true, err
	default:
		return Null, false, nil
	}
}

func (vm *VM) connectAPICommunity(args []Value) (Value, error) {
	if len(args) != 1 {
		return Null, fmt.Errorf("ConnectApi.Communities.getCommunity expects 1 argument")
	}
	networkID := scalarText(args[0])
	if networkID == "" {
		networkID = vm.firstOrgRecordID("Network", "0DB000000000001")
	}
	return vm.connectAPICommunityValue(networkID), nil
}

func (vm *VM) connectAPICommunities(args []Value) (Value, error) {
	if len(args) != 0 {
		return Null, fmt.Errorf("ConnectApi.Communities.getCommunities expects 0 arguments")
	}
	page := Object("ConnectApi.CommunityPage")
	communities := typedList("List<ConnectApi.Community>")
	ids := vm.networkRecordIDs()
	if len(ids) == 0 {
		ids = []string{"0DB000000000001"}
	}
	for _, id := range ids {
		communities.SetList(append(communities.Coll.GetList(), vm.connectAPICommunityValue(id)))
	}
	page.Fields["communities"] = communities
	return page, nil
}

func (vm *VM) connectAPICommunityValue(networkID string) Value {
	if strings.TrimSpace(networkID) == "" {
		networkID = "0DB000000000001"
	}
	prefix := strings.Trim(vm.firstOrgRecordString("Network", "UrlPathPrefix", "local"), "/")
	community := Object("ConnectApi.Community")
	community.Fields["id"] = String(networkID)
	community.Fields["name"] = String(vm.firstOrgRecordString("Network", "Name", "Local Community"))
	community.Fields["urlPathPrefix"] = String(prefix)
	community.Fields["siteUrl"] = String(strings.TrimRight(vm.salesforceBaseURL(), "/") + "/" + prefix)
	return community
}

func (vm *VM) networkRecordIDs() []string {
	if vm == nil || vm.Org == nil {
		return nil
	}
	object, ok := vm.Org.Objects["Network"]
	if !ok {
		return nil
	}
	ids := make([]string, 0, len(object.Records))
	for id := range object.Records {
		ids = append(ids, string(id))
	}
	sort.Strings(ids)
	return ids
}

func (vm *VM) connectAPINamedCredentialsGetNamedCredentials(args []Value) (Value, error) {
	if len(args) != 0 {
		return Null, fmt.Errorf("ConnectApi.NamedCredentials.getNamedCredentials expects 0 arguments")
	}
	return Object("ConnectApi.NamedCredentialList"), nil
}

func (vm *VM) connectAPINamedCredentialsCreateExternalCredential(args []Value) (Value, error) {
	if len(args) != 1 {
		return Null, fmt.Errorf("ConnectApi.NamedCredentials.createExternalCredential expects 1 argument")
	}
	if args[0].Kind != ValueObject || !strings.EqualFold(args[0].Type, "ConnectApi.ExternalCredentialInput") {
		return Null, fmt.Errorf("ConnectApi.NamedCredentials.createExternalCredential expects ConnectApi.ExternalCredentialInput")
	}
	external := Object("ConnectApi.ExternalCredential")
	if developerName, ok := objectFieldFold(args[0], "developerName"); ok && developerName.Kind == ValueString {
		external.Fields["developerName"] = String(developerName.Text)
	}
	if principals, ok := objectFieldFold(args[0], "principals"); ok {
		external.Fields["principals"] = cloneValue(principals)
	}
	return external, nil
}

func (vm *VM) connectAPINamedCredentialsCreateNamedCredential(args []Value) (Value, error) {
	if len(args) != 1 {
		return Null, fmt.Errorf("ConnectApi.NamedCredentials.createNamedCredential expects 1 argument")
	}
	if args[0].Kind != ValueObject || !strings.EqualFold(args[0].Type, "ConnectApi.NamedCredentialInput") {
		return Null, fmt.Errorf("ConnectApi.NamedCredentials.createNamedCredential expects ConnectApi.NamedCredentialInput")
	}
	credential := Object("ConnectApi.NamedCredential")
	if developerName, ok := objectFieldFold(args[0], "developerName"); ok && developerName.Kind == ValueString {
		credential.Fields["developerName"] = String(developerName.Text)
	}
	if externalCredentials, ok := objectFieldFold(args[0], "externalCredentials"); ok {
		credential.Fields["externalCredentials"] = cloneValue(externalCredentials)
	}
	if calloutURL, ok := objectFieldFold(args[0], "calloutUrl"); ok && calloutURL.Kind == ValueString {
		credential.Fields["calloutUrl"] = String(calloutURL.Text)
	}
	return credential, nil
}

func (vm *VM) connectAPINamedCredentialsGetExternalCredential(args []Value) (Value, error) {
	if len(args) != 1 || args[0].Kind != ValueString {
		return Null, fmt.Errorf("ConnectApi.NamedCredentials.getExternalCredential expects 1 String argument")
	}
	external := Object("ConnectApi.ExternalCredential")
	external.Fields["developerName"] = String(args[0].Text)
	return external, nil
}

func (vm *VM) connectAPIUserProfile(args []Value) (Value, error) {
	if len(args) != 2 {
		return Null, fmt.Errorf("ConnectApi.UserProfiles.getUserProfile expects 2 arguments")
	}
	profile := Object("ConnectApi.UserProfile")
	profile.Fields["id"] = String(scalarText(args[1]))
	profile.Fields["communityId"] = String(scalarText(args[0]))
	return profile, nil
}

func (vm *VM) connectAPIUserPhoto(args []Value) (Value, error) {
	if len(args) != 2 {
		return Null, fmt.Errorf("ConnectApi.UserProfiles.getPhoto expects 2 arguments")
	}
	photo := Object("ConnectApi.Photo")
	photo.Fields["id"] = String(scalarText(args[1]))
	return photo, nil
}

func (vm *VM) connectAPIUserSetPhoto(args []Value) (Value, error) {
	if len(args) != 3 && len(args) != 4 {
		return Null, fmt.Errorf("ConnectApi.UserProfiles.setPhoto expects 3 or 4 arguments")
	}
	return Object("ConnectApi.Photo"), nil
}

func (vm *VM) connectAPIUserDeletePhoto(args []Value) (Value, error) {
	if len(args) != 2 {
		return Null, fmt.Errorf("ConnectApi.UserProfiles.deletePhoto expects 2 arguments")
	}
	return Null, nil
}

func scalarText(value Value) string {
	switch value.Kind {
	case ValueString:
		return value.Text
	case ValueObject:
		if value.Type == "Id" || value.Type == "URL" {
			if text, ok := platformScalarObjectText(value); ok {
				return text
			}
			return value.Text
		}
	}
	return ""
}

func objectFieldFold(value Value, key string) (Value, bool) {
	if value.Kind != ValueObject || value.Fields == nil {
		return Null, false
	}
	for name, field := range value.Fields {
		if strings.EqualFold(name, key) {
			return field, true
		}
	}
	return Null, false
}

func (vm *VM) customDataCachedValue(key string) (Value, bool) {
	if key == "" || vm.customDataCache == nil {
		return Null, false
	}
	value, ok := vm.customDataCache[key]
	return value, ok
}

func (vm *VM) storeCustomDataCachedValue(key string, value Value) Value {
	if key == "" {
		return value
	}
	if vm.customDataCache == nil {
		vm.customDataCache = make(map[string]Value)
	}
	vm.customDataCache[key] = keepInCache(value)
	return value
}

func (vm *VM) clearCustomDataCache() {
	if len(vm.customDataCache) > 0 {
		vm.customDataCache = make(map[string]Value)
	}
}

func (vm *VM) clearMetadataCaches() {
	if vm != nil && vm.Org != nil {
		vm.Org.ClearRuntimeSchemaStamp()
	}
	vm.discardMetadataCaches()
	vm.metadataCacheLifetime = metadataLifetimeForOrg(vm.Org)
}

// Discard VM-owned results without changing the installed org. Retained Apex
// holders keep their values; old shared field wrappers still need the first-exit
// privatization registry until those holders are no longer reachable.
func (vm *VM) discardMetadataCaches() {
	vm.dropTypeContexts()
	vm.describeCache = make(map[describeCacheKey]Value)
	vm.fieldDescribeCache = make(map[describeCacheKey]Value)
	vm.dropKeptDescribes()
	vm.userLocaleDescribePinned = false
	vm.describeDefCache = make(map[string]storage.ObjectDefinition)
	vm.describeShare = nil
	vm.describeShareDefinitions = nil
	vm.fieldPermissions, vm.fieldPermissionShare = nil, nil
	vm.grants = grantIndexes{}
	vm.permissionSources = nil
	vm.globalDescribeCache = nil
	vm.globalDescribeVersionCaches = nil
	vm.globalDescribeOmission = nil
	vm.namedGlobalDescribe = nil
	vm.changeEventGlobal = nil
	vm.plainTestGlobals = nil
	vm.plainTestGlobalRawBases = nil
	vm.plainGlobalProjection = nil
	vm.globalDescribeProjectionKeys = nil
	vm.globalDescribeKeysVerified = globalDescribeKeysVerifiedMemo{}
	vm.globalDescribeKeySize = globalDescribeKeySizeMemo{}
	vm.describeTabsCache = nil
	vm.childDescribePlan = nil
	vm.preparedChildTargets = nil
	vm.childRelCandidates = nil
	vm.childRelCache = newChildRelationshipCache()
	vm.childRelationshipLookupCache = newChildRelationshipLookupCache()
	vm.childRelationshipFields = nil
	vm.jsonChildRelTypeCache = newJSONChildRelTypeLookupCache()
	vm.sObjectFieldAliasCache = newSObjectFieldAliasLookupCache()
	vm.fieldResolveCache = newFieldResolveLookupCache()
	vm.soqlExecutionCache = nil
	vm.dmlSummaryByChild = dml.NewSummaryRelationCache()
	vm.summarySideEffectObjects = nil
	vm.summarySideEffectIndex = nil
	vm.loadedChildRelCache = newLoadedChildRelationshipLookupCache()
	vm.lazyChildRelCache = newLazyChildRelationshipLookupCache()
	vm.objectNameCache = make(map[objectNameLookupKey]objectNameLookup)
	vm.clearTriggerMatchCache()
	vm.metadataCacheStamp = ""
	vm.metadataCacheGeneration = 0
	vm.clearCustomDataCache()
}

// Saved Apex through API 21 returns null when the organization row is missing.
func (method Method) usesLegacyHierarchyOrgDefaults() bool {
	if method.isInstanceInitializer {
		return method.instanceInitializerLegacyOrgDefaults
	}
	return method.ClassName != "" && apexversion.Before(savedSourceAPIVersion(method.SavedAPIVersion, method.APIVersion), 22)
}

// savedAPIVersion is the declared version of the running source, for rules that
// changed below the floor. Source without a declaration has its execution version.
func (method *Method) savedAPIVersion() string {
	return savedSourceAPIVersion(method.SavedAPIVersion, method.APIVersion)
}

// endpointAPIVersion is the version of an anonymous body's endpoint, for rules
// whose rows below the floor are anonymous, and the execution version elsewhere.
func (method *Method) endpointAPIVersion() string {
	if method.Name == "" && method.SavedAPIVersion != "" {
		return method.SavedAPIVersion
	}
	return method.APIVersion
}

func savedSourceAPIVersion(apiVersion, executionVersion string) string {
	if apiVersion == "" {
		apiVersion = executionVersion
	}
	if strings.HasPrefix(apiVersion, "v") {
		apiVersion, _ = apexversion.NormalizeSource(apiVersion)
	}
	return apiVersion
}

func (vm *VM) callCustomDataStaticMember(typeName, method string, args []Value) (returned Value, handled bool, callErr error) {
	methodKey := strings.ToLower(method)
	objectName, definition, kind, ok := vm.customDataObject(typeName)
	if !ok {
		if objectName, definition, kind, ok = vm.metadataLightCustomSettingObject(typeName, methodKey); ok {
			goto dispatchCustomData
		}
		if (methodKey == "getorgdefaults" || methodKey == "getvalues") && hasSuffixFold(typeName, "__c") {
			if len(args) != 0 {
				return Null, true, fmt.Errorf("%s.%s expects 0 arguments", typeName, method)
			}
			return Object(typeName), true, nil
		}
		return Null, false, nil
	}
dispatchCustomData:
	// Static custom metadata getters are accepted by the API 50 compiler,
	// but both anonymous and named callers receive a catchable TypeException.
	// Resolve the caller's source API before consulting the transaction cache.
	if kind == "custom metadata" && (methodKey == "getinstance" || methodKey == "getall" && len(args) == 0) {
		if major, known := apexversion.Major(vm.currentSourceExecutionPolicy().APIVersion); known && major < 51 {
			return Null, true, newExceptionError("System.TypeException", "Unsupported sobject type and/or version")
		}
	}
	if strings.EqualFold(definition.Metadata["customSettingsType"], "Hierarchy") {
		// C02-01 returns fresh org defaults on both routes. C02-02 retains
		// the cached user record anonymously, but detaches it in @IsTest.
		snapshot := methodKey == "getorgdefaults"
		if methodKey == "getvalues" && vm.testContext != nil && len(args) == 1 {
			owner, valid, _ := customSettingOwnerIDArg(args[0])
			snapshot = valid && storage.IDsEqual(storage.ID(owner), storage.ID(vm.currentUserInfoField("Id", storage.DefaultUserID)))
		}
		// C02-08/10 observe fresh merged instances for the no-argument and
		// explicit current-user forms. Other owner forms remain unprobed.
		if methodKey == "getinstance" {
			if len(args) == 0 {
				snapshot = true
			} else if len(args) == 1 {
				owner, valid, _ := customSettingOwnerIDArg(args[0])
				snapshot = valid && storage.IDsEqual(storage.ID(owner), storage.ID(vm.currentUserInfoField("Id", storage.DefaultUserID)))
			}
		}
		if snapshot {
			defer func() { returned = cloneValue(returned) }()
		}
	}
	switch methodKey {
	case "getall":
		if len(args) != 0 {
			return Null, true, fmt.Errorf("%s.getAll expects 0 arguments", typeName)
		}
		if err := unsupportedHierarchyCustomSettingStatic(definition, typeName, method); err != nil {
			return Null, true, err
		}
		cacheKey := "getAll:" + strings.ToLower(objectName)
		if cached, ok := vm.customDataCachedValue(cacheKey); ok {
			return cached, true, nil
		}
		out := Map()
		out.Type = "Map<String," + objectName + ">"
		namespace := ""
		var records []storage.Record
		listSetting := false
		if vm.Org != nil {
			namespace = vm.Org.Namespace
			object := vm.Org.Objects[objectName]
			listSetting = strings.EqualFold(object.Definition.Metadata["customSettingsType"], "List")
			records = make([]storage.Record, 0, len(object.Records))
			for _, record := range object.Records {
				if record.System.IsDeleted {
					continue
				}
				records = append(records, record)
			}
		}
		sort.Slice(records, func(i, j int) bool {
			if listSetting {
				// The generated IDs retain the list-setting insertion sequence.
				return records[i].ID < records[j].ID
			}
			return customDataRecordLess(definition, kind, records[i], records[j], namespace)
		})
		for _, record := range records {
			key := customDataRecordKey(definition, kind, record, namespace)
			if key == "" {
				continue
			}
			encoded := mapKey(String(key))
			if _, exists := out.Coll.GetMap()[encoded]; listSetting && !exists {
				out.AddMapOrder(encoded)
			}
			out.Coll.GetMap()[encoded] = vm.readOnlyCustomDataValue(record, kind)
		}
		return vm.storeCustomDataCachedValue(cacheKey, out), true, nil
	case "getinstance":
		if strings.EqualFold(definition.Metadata["customSettingsType"], "Hierarchy") {
			if len(args) > 1 {
				return Null, true, fmt.Errorf("%s.getInstance expects optional setup owner Id", typeName)
			}
		} else if err := unsupportedHierarchyCustomSettingStatic(definition, typeName, method); err != nil {
			return Null, true, err
		}
		cacheKey := "getInstance:" + strings.ToLower(objectName) + ":" + customDataArgsCacheKey(args)
		if len(args) == 1 && args[0].Kind == ValueNull {
			// The retained legacy null-name lookup differs from R263 at the
			// supported source APIs, so it cannot share the same cache entry.
			cacheKey += ":" + vm.currentMethod.savedAPIVersion()
		}
		if cached, ok := vm.customDataCachedValue(cacheKey); ok {
			return cached, true, nil
		}
		if strings.EqualFold(definition.Metadata["customSettingsType"], "Hierarchy") {
			value, err := vm.hierarchyCustomSettingInstance(objectName, kind, args)
			if err != nil {
				return Null, true, err
			}
			return vm.storeCustomDataCachedValue(cacheKey, value), true, nil
		}
		record, found, err := vm.customDataGetInstance(objectName, definition, kind, args)
		if err != nil || !found {
			if err == nil {
				return vm.storeCustomDataCachedValue(cacheKey, typedNull(objectName)), true, nil
			}
			return Null, true, err
		}
		return vm.storeCustomDataCachedValue(cacheKey, vm.readOnlyCustomDataValue(record, kind)), true, nil
	case "getorgdefaults", "getvalues":
		if strings.EqualFold(definition.Metadata["customSettingsType"], "Hierarchy") {
			switch methodKey {
			case "getorgdefaults":
				if len(args) != 0 {
					return Null, true, fmt.Errorf("%s.%s expects 0 arguments", typeName, method)
				}
				cacheKey := "getOrgDefaults:" + strings.ToLower(objectName)
				legacyNull := vm.currentMethod.usesLegacyHierarchyOrgDefaults()
				if legacyNull {
					cacheKey += ":legacy"
				}
				if cached, ok := vm.customDataCachedValue(cacheKey); ok {
					return cached, true, nil
				}
				return vm.storeCustomDataCachedValue(cacheKey, vm.hierarchyCustomSettingOrgDefaults(objectName, kind, legacyNull)), true, nil
			case "getvalues":
				if len(args) > 1 {
					return Null, true, fmt.Errorf("%s.getValues expects optional setup owner Id", typeName)
				}
				var ownerID string
				if len(args) == 1 {
					var ok bool
					var err error
					ownerID, ok, err = customSettingOwnerIDArg(args[0])
					if err != nil {
						return Null, true, err
					}
					if !ok {
						return Null, true, fmt.Errorf("%s.getValues expects optional setup owner Id", typeName)
					}
					if err := validateCustomSettingOwnerID(ownerID); err != nil {
						return Null, true, err
					}
				}
				cacheKey := "getValues:" + strings.ToLower(objectName) + ":" + customDataArgsCacheKey(args)
				if cached, ok := vm.customDataCachedValue(cacheKey); ok {
					return cached, true, nil
				}
				if len(args) == 1 && ownerID != "" {
					if record, found := vm.hierarchyCustomSettingRecordForOwner(objectName, ownerID); found {
						return vm.storeCustomDataCachedValue(cacheKey, vm.readOnlyCustomDataValue(record, kind)), true, nil
					}
					return vm.storeCustomDataCachedValue(cacheKey, typedNull(objectName)), true, nil
				}
				return vm.storeCustomDataCachedValue(cacheKey, vm.hierarchyCustomSettingOrgDefaults(objectName, kind, false)), true, nil
			}
		}
		if methodKey == "getvalues" && len(args) == 1 {
			if args[0].Kind != ValueString && args[0].Kind != ValueNull {
				return Null, true, fmt.Errorf("%s.getValues expects optional String name", typeName)
			}
			cacheKey := "getValues:" + strings.ToLower(objectName) + ":" + customDataArgsCacheKey(args)
			if args[0].Kind == ValueNull {
				cacheKey += ":" + vm.currentMethod.savedAPIVersion()
			}
			if cached, ok := vm.customDataCachedValue(cacheKey); ok {
				return cached, true, nil
			}
			// The captured API 37 route returns the existing row; 62 and 67 return null.
			if args[0].Kind == ValueNull {
				major, known := apexversion.Major(vm.currentMethod.savedAPIVersion())
				if !known || major != 37 {
					return vm.storeCustomDataCachedValue(cacheKey, typedNull(objectName)), true, nil
				}
				// The API 37 capture contains one active list-setting row. Do not
				// infer which record getValues(null) selects when there are more.
				count := 0
				if vm.Org != nil {
					for _, record := range vm.Org.Objects[objectName].Records {
						if !record.System.IsDeleted {
							count++
						}
					}
				}
				if count != 1 {
					return vm.storeCustomDataCachedValue(cacheKey, typedNull(objectName)), true, nil
				}
			}
			record, found, err := vm.customDataGetInstance(objectName, definition, kind, args)
			if err != nil || !found {
				if err == nil {
					return vm.storeCustomDataCachedValue(cacheKey, typedNull(objectName)), true, nil
				}
				return Null, true, err
			}
			return vm.storeCustomDataCachedValue(cacheKey, vm.readOnlyCustomDataValue(record, kind)), true, nil
		}
		if len(args) != 0 {
			return Null, true, fmt.Errorf("%s.%s expects 0 arguments", typeName, method)
		}
		cacheKey := methodKey + ":" + strings.ToLower(objectName)
		if cached, ok := vm.customDataCachedValue(cacheKey); ok {
			return cached, true, nil
		}
		record, found := vm.customDataOrgDefaultRecord(objectName)
		if !found {
			return vm.storeCustomDataCachedValue(cacheKey, vm.readOnlyCustomDataDefaultValue(objectName, kind)), true, nil
		}
		return vm.storeCustomDataCachedValue(cacheKey, vm.readOnlyCustomDataValue(record, kind)), true, nil
	default:
		return Null, false, nil
	}
}

// ensureAsyncObjects installs any missing async objects or fields.
func (vm *VM) ensureAsyncObjects() {
	if vm.Org == nil {
		return
	}
	for _, definition := range asyncObjectDefinitionTemplates() {
		ensureObject(vm.Org, definition)
	}
}

// Shared templates are read-only. ensureObject clones fields before installing them.
var asyncObjectDefinitionTemplates = sync.OnceValue(asyncObjectDefinitions)

// AsyncObjectDefinition returns the schema the VM installs on first use.
func AsyncObjectDefinition(name string) (storage.ObjectDefinition, bool) {
	for _, definition := range asyncObjectDefinitionTemplates() {
		if definition.APIName == name {
			return definition.Clone(), true
		}
	}
	return storage.ObjectDefinition{}, false
}

func asyncObjectDefinitions() []storage.ObjectDefinition {
	return []storage.ObjectDefinition{
		{
			APIName:   "AsyncApexJob",
			Label:     "Async Apex Job",
			KeyPrefix: "707",
			Fields: map[string]storage.Field{
				"Id":                  {APIName: "Id", Type: storage.FieldID},
				"Status":              {APIName: "Status", Type: storage.FieldString},
				"JobType":             {APIName: "JobType", Type: storage.FieldString},
				"ApexClassId":         {APIName: "ApexClassId", Type: storage.FieldReference, ReferenceTo: []string{"ApexClass"}, RelationshipName: "ApexClass"},
				"CronTriggerId":       {APIName: "CronTriggerId", Type: storage.FieldReference, ReferenceTo: []string{"CronTrigger"}, RelationshipName: "CronTrigger"},
				"ApexClassName":       {APIName: "ApexClassName", Type: storage.FieldString},
				"MethodName":          {APIName: "MethodName", Type: storage.FieldString},
				"CreatedDate":         {APIName: "CreatedDate", Type: storage.FieldDateTime},
				"CreatedById":         {APIName: "CreatedById", Type: storage.FieldReference, ReferenceTo: []string{"User"}, RelationshipName: "CreatedBy"},
				"LastModifiedDate":    {APIName: "LastModifiedDate", Type: storage.FieldDateTime},
				"LastModifiedById":    {APIName: "LastModifiedById", Type: storage.FieldReference, ReferenceTo: []string{"User"}, RelationshipName: "LastModifiedBy"},
				"SystemModstamp":      {APIName: "SystemModstamp", Type: storage.FieldDateTime},
				"CompletedDate":       {APIName: "CompletedDate", Type: storage.FieldDateTime},
				"TotalJobItems":       {APIName: "TotalJobItems", Type: storage.FieldInteger},
				"JobItemsProcessed":   {APIName: "JobItemsProcessed", Type: storage.FieldInteger},
				"NumberOfErrors":      {APIName: "NumberOfErrors", Type: storage.FieldInteger},
				"ExtendedStatus":      {APIName: "ExtendedStatus", Type: storage.FieldString},
				"ParentJobId":         {APIName: "ParentJobId", Type: storage.FieldReference, ReferenceTo: []string{"AsyncApexJob"}, RelationshipName: "ParentJob"},
				"LastProcessed":       {APIName: "LastProcessed", Type: storage.FieldString},
				"LastProcessedOffset": {APIName: "LastProcessedOffset", Type: storage.FieldInteger},
			},
			Relations: []storage.Relationship{{
				Field:              "ApexClassId",
				ParentObjects:      []string{"ApexClass"},
				ParentRelationship: "ApexClass",
			}, {
				Field:              "CronTriggerId",
				ParentObjects:      []string{"CronTrigger"},
				ParentRelationship: "CronTrigger",
			}, {
				Field:              "ParentJobId",
				ParentObjects:      []string{"AsyncApexJob"},
				ParentRelationship: "ParentJob",
			}},
		},
		{
			APIName:   "ApexClass",
			Label:     "Apex Class",
			KeyPrefix: "01p",
			Fields: map[string]storage.Field{
				"Id":              {APIName: "Id", Type: storage.FieldID},
				"Name":            {APIName: "Name", Type: storage.FieldString},
				"NamespacePrefix": {APIName: "NamespacePrefix", Type: storage.FieldString},
			},
		},
		{
			APIName:   "CronTrigger",
			Label:     "Cron Trigger",
			KeyPrefix: "08e",
			Fields: map[string]storage.Field{
				"Id":               {APIName: "Id", Type: storage.FieldID},
				"State":            {APIName: "State", Type: storage.FieldString},
				"CronExpression":   {APIName: "CronExpression", Type: storage.FieldString},
				"CronJobDetailId":  {APIName: "CronJobDetailId", Type: storage.FieldReference, ReferenceTo: []string{"CronJobDetail"}, RelationshipName: "CronJobDetail"},
				"NextFireTime":     {APIName: "NextFireTime", Type: storage.FieldDateTime},
				"StartTime":        {APIName: "StartTime", Type: storage.FieldDateTime},
				"PreviousFireTime": {APIName: "PreviousFireTime", Type: storage.FieldDateTime},
				"EndTime":          {APIName: "EndTime", Type: storage.FieldDateTime},
				"TimeZoneSidKey":   {APIName: "TimeZoneSidKey", Type: storage.FieldString},
				"TimesTriggered":   {APIName: "TimesTriggered", Type: storage.FieldInteger},
				"OwnerId":          {APIName: "OwnerId", Type: storage.FieldReference, ReferenceTo: []string{"User"}},
				"CreatedById":      {APIName: "CreatedById", Type: storage.FieldReference, ReferenceTo: []string{"User"}, RelationshipName: "CreatedBy"},
				"CreatedDate":      {APIName: "CreatedDate", Type: storage.FieldDateTime},
				"LastModifiedById": {APIName: "LastModifiedById", Type: storage.FieldReference, ReferenceTo: []string{"User"}, RelationshipName: "LastModifiedBy"},
			},
			Relations: []storage.Relationship{{
				Field:              "CronJobDetailId",
				ParentObjects:      []string{"CronJobDetail"},
				ParentRelationship: "CronJobDetail",
			}},
		},
		{
			APIName:   "CronJobDetail",
			Label:     "Cron Job Detail",
			KeyPrefix: "08a",
			Fields: map[string]storage.Field{
				"Id":      {APIName: "Id", Type: storage.FieldID},
				"Name":    {APIName: "Name", Type: storage.FieldString},
				"JobType": {APIName: "JobType", Type: storage.FieldString},
			},
		},
		{
			APIName:   "User",
			Label:     "User",
			KeyPrefix: "005",
			Fields: map[string]storage.Field{
				"Id":        {APIName: "Id", Type: storage.FieldID},
				"Username":  {APIName: "Username", Type: storage.FieldString},
				"ProfileId": {APIName: "ProfileId", Type: storage.FieldString},
			},
		},
		{
			APIName:   "Profile",
			Label:     "Profile",
			KeyPrefix: "00e",
			Fields: map[string]storage.Field{
				"Id":   {APIName: "Id", Type: storage.FieldID},
				"Name": {APIName: "Name", Type: storage.FieldString},
			},
		},
	}
}
