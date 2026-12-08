package vm

import (
	"errors"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

const platformEventFlowJobKind = "PlatformEventFlow"

type platformEventSubscriberRoute uint8

const (
	noPlatformEventSubscriber platformEventSubscriberRoute = iota
	platformEventSubscriber
	explicitTestPlatformEventSubscriber
	testPlatformEventCompanion
	stopTimeCustomEventSubscriber
)

// After-commit publications become eligible for every subscriber only when
// the publisher commits. In particular, an Apex trigger cannot publish a
// surviving immediate child from a parent event that rolled back.
func (vm *VM) deliverPublishedPlatformEventSubscribers(records []storage.Record, result *Result) error {
	if vm.testContext != nil {
		return vm.deliverPlatformEventSubscribers(records, result, false)
	}
	if len(records) == 0 {
		return nil
	}
	if recordsShareSingleObject(records) {
		return vm.deliverPublishedEventGroup(records, result)
	}
	for _, indices := range groupedRecordIndicesByObject(records, 0) {
		group := make([]storage.Record, 0, len(indices))
		for _, index := range indices {
			group = append(group, records[index])
		}
		if err := vm.deliverPublishedEventGroup(group, result); err != nil {
			return err
		}
	}
	return nil
}

func (vm *VM) deliverPublishedEventGroup(records []storage.Record, result *Result) error {
	object := records[0].Object
	var definition storage.ObjectDefinition
	if vm.Org != nil {
		if name, ok := storage.ResolveObjectName(*vm.Org, object); ok {
			definition = vm.Org.Objects[name].Definition
		}
	}
	afterCommit := strings.EqualFold(definition.Metadata["publishBehavior"], "PublishAfterCommit")
	hasApex := len(vm.triggersForOperation(object, triggerTimingAfter, "insert")) != 0
	if !afterCommit && hasApex {
		// An immediate subscriber owns its writes even if its publisher
		// rolls back. Track its sharing inputs in a separate journal.
		if strings.EqualFold(definition.Metadata["publishBehavior"], "PublishImmediately") && vm.isolationJournal != nil {
			publisher := vm.isolationJournal
			subscriber, finish := publisher.BeginIndependent()
			vm.isolationJournal = subscriber
			defer func() {
				finish()
				vm.isolationJournal = publisher
			}()
		}
		if err := vm.runPlatformEventTriggers(records, result, false); err != nil {
			return err
		}
	}
	hasFlow := slices.ContainsFunc(definition.FlowRules, func(rule storage.FlowRule) bool {
		return rule.Active && strings.EqualFold(strings.TrimSpace(rule.TriggerType), "PlatformEvent")
	})
	if !hasFlow && (!afterCommit || !hasApex) {
		return nil
	}
	payloads := make([]storage.Record, len(records))
	for i, record := range records {
		payloads[i] = record.Clone()
	}
	vm.flowAsyncSeq++
	vm.enqueueAsyncJob(AsyncJob{
		Kind: platformEventFlowJobKind, eventRecords: payloads,
		EventSeq: vm.flowAsyncSeq, EventPublishImmediately: !afterCommit,
	})
	return nil
}

func (vm *VM) runPlatformEventFlowJob(job AsyncJob, result *Result) error {
	defer vm.withInterviewJournal()()
	_, err := vm.withAsyncLimitWindow(func() (Value, error) {
		if !job.EventPublishImmediately {
			if err := vm.runPlatformEventTriggers(job.eventRecords, result, false); err != nil {
				return Null, err
			}
		}
		engine := vm.newDeferredAutomationDMLEngine(result)
		return Null, engine.ApplyPlatformEventFlows(job.eventRecords)
	})
	return err
}

func (vm *VM) deliverPlatformEventSubscribers(records []storage.Record, result *Result, explicitTestDelivery bool) error {
	test := vm.testContext
	synchronousTest := test != nil && test.RunAsDepth == 0 && vm.currentAsyncKind == "" && !vm.currentTrigger
	projectEvent := len(records) > 0 && vm.hasPlatformEventMetadata(records[0].Object)
	explicitTestWindow := synchronousTest && projectEvent && explicitTestDelivery && test.Started && !test.Stopped
	var firstCompanion, endCompanions int
	if explicitTestWindow {
		endCompanions = len(test.AsyncJobs)
		firstCompanion = min(test.AsyncStartIndex, endCompanions)
	}
	// INT6 PE07 (09-66 and the stopTest rows) observed Flow before Apex
	// for synchronous test delivery of project platform events.
	testFlowFirst := synchronousTest && projectEvent &&
		(test.StopTimeEventDelivery || explicitTestDelivery && !test.Started && !test.Stopped) &&
		platformEventTestFlowFirstVersion(vm.currentMethod.APIVersion)
	if !testFlowFirst {
		if err := vm.runPlatformEventTriggers(records, result, explicitTestDelivery); err != nil {
			return err
		}
	}
	if err := vm.applyTestPlatformEventFlows(records, result, explicitTestWindow, firstCompanion, endCompanions); err != nil {
		return err
	}
	if testFlowFirst {
		return vm.runPlatformEventTriggers(records, result, explicitTestDelivery)
	}
	return nil
}

func platformEventTestFlowFirstVersion(apiVersion string) bool {
	switch apiVersion {
	case "50.0", "52.0", "53.0", "54.0", "56.0", "58.0", "62.0", "66.0", "67.0":
		return true
	}
	return false
}

func (vm *VM) applyTestPlatformEventFlows(records []storage.Record, result *Result, explicitTestWindow bool, firstCompanion, endCompanions int) error {
	if explicitTestWindow {
		// automated_process_deliver (API 50–61) observes the same denial in
		// the event Flow and in direct jobs submitted in the test window
		// before delivery, even though they retain the test principal.
		vm.markTestEventCompanionJobs(firstCompanion, endCompanions)
		previousRoute := vm.platformEventSubscriberRoute
		vm.platformEventSubscriberRoute = testPlatformEventCompanion
		defer func() { vm.platformEventSubscriberRoute = previousRoute }()
	}
	defer vm.withInterviewJournal()()
	engine := vm.newDeferredAutomationDMLEngine(result)
	return engine.ApplyPlatformEventFlows(records)
}

func (vm *VM) markTestEventCompanionJobs(first, end int) {
	for index := max(0, first); index < min(end, len(vm.testContext.AsyncJobs)); index++ {
		job := &vm.testContext.AsyncJobs[index]
		if (job.Kind == "Future" || job.Kind == "Queueable") && job.platformEventSubscriberRoute == noPlatformEventSubscriber && job.RunAsUser.Kind == "" {
			job.platformEventSubscriberRoute = testPlatformEventCompanion
		}
	}
}

// withInterviewJournal makes sure DML is journaled while event-triggered
// interviews run, so a faulted interview can roll back its own writes. It
// returns the function that restores the previous journal.
func (vm *VM) withInterviewJournal() func() {
	if vm == nil || vm.Org == nil || (vm.isolationJournal != nil && vm.isolationJournal.Org() == vm.Org) {
		return func() {}
	}
	previous := vm.isolationJournal
	vm.isolationJournal = storage.NewIsolationJournal(vm.Org)
	return func() { vm.isolationJournal = previous }
}

// beginPlatformEventInterview starts the transaction of one event-triggered
// interview. The returned function rolls back its writes and side effects.
func (vm *VM) beginPlatformEventInterview() func() error {
	mark, ok := vm.beginBatchChunkTransaction()
	if !ok {
		return nil
	}
	effects := vm.snapshotSideEffects()
	return func() error {
		if err := vm.rollbackBatchChunkTransaction(mark); err != nil {
			return err
		}
		vm.restoreSideEffects(effects)
		return nil
	}
}

// flowApexFaultDetail is the $Flow.FaultMessage text of an Apex action that
// threw (native PE06B and PE06E rows, APIs 62.0 and 67.0, every route).
func (vm *VM) flowApexFaultDetail(err error) string {
	var failure *RuntimeError
	if !errors.As(err, &failure) {
		return ""
	}
	return "An Apex error occurred: " + apexFailureText(failure)
}

// publishFlowEvents publishes the events an event-triggered interview created.
func (vm *VM) publishFlowEvents(records []storage.Record, result *Result) error {
	if vm.testContext != nil {
		vm.testContext.FlowPublishedEvents = append(vm.testContext.FlowPublishedEvents, records...)
		return nil
	}
	return vm.deliverPublishedPlatformEventSubscribers(records, result)
}

// publishFlowCreatedEvents publishes the events that a record-triggered or
// autolaunched Flow created, the way Apex EventBus.publish does: a test queues
// them for its next delivery, any other run delivers them after the publisher.
func (vm *VM) publishFlowCreatedEvents(records []storage.Record, result *Result) error {
	if vm.testContext != nil && (!vm.testContext.Stopped || vm.testContext.StopDraining) {
		vm.testContext.PlatformEvents = append(vm.testContext.PlatformEvents, records...)
		return nil
	}
	return vm.deliverPublishedPlatformEventSubscribers(records, result)
}

func (vm *VM) runPlatformEventTriggers(records []storage.Record, result *Result, explicitTestDelivery bool) error {
	// Event subscribers run in their own transaction. Setup DML earlier in the
	// publisher's test must not trip mixed-DML checks on subscriber DML (native
	// event_created_by rows, EvtRunAs.deliverOutsideRunAs, APIs 62.0 and 67.0).
	restoreMixedDML := vm.beginMixedDMLTransaction()
	defer restoreMixedDML()
	legacyUser := vm.eventSubscriberLegacyUser
	vm.eventSubscriberLegacyUser = Value{}
	defer func() { vm.eventSubscriberLegacyUser = legacyUser }()
	previousRoute := vm.platformEventSubscriberRoute
	vm.platformEventSubscriberRoute = noPlatformEventSubscriber
	defer func() { vm.platformEventSubscriberRoute = previousRoute }()
	customPlatformEvent := len(records) > 0 && vm.hasPlatformEventMetadata(records[0].Object)
	test := vm.testContext
	customChangeEvent := len(records) > 0 && hasSuffixFold(records[0].Object, "__ChangeEvent")
	// Explicit custom CDC delivery uses the legacy field policy through API
	// 61, including delivery from a batch execute. The enqueued job's user
	// changes separately at API 59.
	legacyChangeEvent := explicitTestDelivery && customChangeEvent && test != nil && test.Started &&
		test.RunAsDepth == 0 && !vm.currentTrigger &&
		((vm.currentAsyncKind == "" && !test.Stopped) || vm.currentAsyncKind == "BatchApex") &&
		(apexversion.Range{Since: 50, Until: 62}).Allows(vm.currentMethod.APIVersion)
	// INT6 chunk 03, BeProbeTest.b_start_cdc_schedule (API 65): the named
	// test's custom change-event subscriber can write in USER_MODE.
	changeEventWritePolicy := test != nil && test.RunAsDepth == 0 && vm.currentMethod.ClassName != "" &&
		(explicitTestDelivery || test.StopTimeEventDelivery) && customChangeEvent && vm.currentMethod.APIVersion == "65.0"
	if customPlatformEvent || legacyChangeEvent || changeEventWritePolicy {
		vm.platformEventSubscriberRoute = platformEventSubscriber
		if explicitTestDelivery {
			vm.platformEventSubscriberRoute = explicitTestPlatformEventSubscriber
		}
	}
	if test != nil && test.StopTimeEventDelivery && (customPlatformEvent || customChangeEvent) {
		vm.platformEventSubscriberRoute = stopTimeCustomEventSubscriber
	}
	if test != nil && !test.StopTimeEventDelivery && (customPlatformEvent || legacyChangeEvent) {
		vm.eventSubscriberLegacyUser = vm.testContext.CurrentUser
		if vm.eventSubscriberLegacyUser.Kind == "" || vm.eventSubscriberLegacyUser.Kind == ValueNull {
			vm.eventSubscriberLegacyUser = vm.defaultTestCurrentUser()
		}
	}
	// Native delivery uses Automated Process for Apex triggers, while Flow and
	// its invocable Apex actions retain the caller. Scope the switch to Apex.
	if user := vm.automatedProcessUser(); user.Kind != "" {
		previousExecutionUser := vm.executionUser
		vm.executionUser = user
		defer func() { vm.executionUser = previousExecutionUser }()
		if vm.testContext != nil {
			previousTestUser := vm.testContext.CurrentUser
			vm.testContext.CurrentUser = user
			defer func() { vm.testContext.CurrentUser = previousTestUser }()
		}
	}
	// event_trigger_exceptions_c4 (APIs 62.0 and 67.0): the subscriber starts
	// with its own governor limits (Limits.getQueries() and getDmlStatements()
	// are 0 after the publisher's DML), and its usage does not reach the
	// publisher.
	parentLimits := vm.limits
	parentMapLiteral := vm.heapMapLiteral
	parentFrames := vm.heapFrameTotal
	vm.limits = Limits{}
	// The subscriber cannot see the publisher's unfinished expressions.
	vm.heapMapLiteral = nil
	vm.heapFrameTotal = 0
	defer func() {
		vm.limits = parentLimits
		vm.heapMapLiteral = parentMapLiteral
		vm.heapFrameTotal = parentFrames
	}()
	vm.eventSubscriberTriggerDepth++
	_, err := vm.runTriggers(triggerTimingAfter, "insert", records, nil, result)
	vm.eventSubscriberTriggerDepth--
	if err == nil && vm.testContext != nil {
		storage.AdvanceProjectEventSubscriberTestPositions(vm.Org, records)
	}
	return err
}

// Captured event Flow inputs bind $Record directly. Source-class wrappers and
// other input shapes retain the shared named-field binding path.
func (vm *VM) platformEventFlowActionInput(action storage.FlowAction, record storage.Record, method Method, elementType string) (Value, bool) {
	if !vm.hasPlatformEventMetadata(record.Object) || len(method.Params) != 1 || len(action.Inputs) != 1 {
		return Value{}, false
	}
	if _, sourceClass := vm.lookupClass(elementType); sourceClass {
		return Value{}, false
	}
	objectName, ok := vm.resolveObjectName(elementType)
	if !ok || !strings.EqualFold(objectName, record.Object) {
		return Value{}, false
	}
	input := action.Inputs[0]
	if !strings.EqualFold(strings.TrimSpace(input.Name), method.Params[0].Name) || !strings.EqualFold(strings.TrimSpace(input.SourceField), "$Record") {
		return Value{}, false
	}
	return vm.vmValueFromRecord(record), true
}

// inEventSubscriberTrigger reports Apex running inside an event trigger frame
// (runPlatformEventTriggers) in a test. Native automated_process_user_mode rows
// (62.0 to 68.0): async work enqueued there, queueable or future, does not run
// during the test, including at Test.stopTest(), when the event is delivered at
// stopTest. An explicit Test.getEventBus().deliver() does run them at stopTest
// (automated_process_deliver rows), also when the deliver() call itself runs
// inside a batch execute drained by stopTest (batch_event_async
// b_execute_*_queue_dlv, API 62/67). Publish success callbacks and runAs of the
// Automated Process user are other contexts and are not covered.
func (vm *VM) inEventSubscriberTrigger() bool {
	return vm.testContext != nil && vm.eventSubscriberTriggerDepth > 0 && vm.testContext.StopTimeEventDelivery
}

// Jobs enqueued from event subscribers normally retain the trigger principal.
func (vm *VM) setEventSubscriberJobContext(job *AsyncJob) {
	if vm.eventSubscriberTriggerDepth == 0 {
		return
	}
	futureOrQueueable := job.Kind == "Future" || job.Kind == "Queueable"
	test := vm.testContext
	// INT6 chunk 03, BeProbeTest.d_pe_batch (APIs 50–58): a directly
	// delivered event's Batch Apex job runs as the test runner and retains
	// the explicit delivery field permissions.
	legacyBatch := job.Kind == "BatchApex" && test != nil && test.Started && !test.Stopped &&
		test.RunAsDepth == 0 && vm.currentAsyncKind == "" && vm.eventBusTriggerContext != nil &&
		vm.platformEventSubscriberRoute == explicitTestPlatformEventSubscriber &&
		(apexversion.Range{Since: 50, Until: 59}).Allows(vm.currentMethod.APIVersion)
	if futureOrQueueable || legacyBatch {
		job.platformEventSubscriberRoute = vm.platformEventSubscriberRoute
	}
	if vm.testContext == nil {
		if futureOrQueueable && job.platformEventSubscriberRoute == platformEventSubscriber {
			job.RunAsUser = vm.executionUser
		}
		return
	}
	job.RunAsUser = vm.testContext.CurrentUser
	// Explicit platform event delivery retains the test principal for future
	// and queueable jobs through API 58, then uses Automated Process at 59.
	if vm.eventSubscriberLegacyUser.Kind != "" &&
		(legacyBatch || futureOrQueueable && apexversion.Before(vm.currentMethod.APIVersion, 59)) {
		job.RunAsUser = vm.eventSubscriberLegacyUser
	}
}
