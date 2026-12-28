package vm

import (
	"errors"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

const platformEventFlowJobKind = "PlatformEventFlow"

// Salesforce Platform Events Developer Guide, "Subscribe to Platform Event
// Notifications with Apex Triggers".
// https://developer.salesforce.com/docs/platform/platform-events/guide/platform-events-subscribe-apex.html
const maxPlatformEventApexBatch = 2000

type platformEventSubscriberRoute uint8

const (
	noPlatformEventSubscriber platformEventSubscriberRoute = iota
	platformEventSubscriber
	explicitTestPlatformEventSubscriber
	testPlatformEventCompanion
	stopTimeCustomEventSubscriber
)

func (vm *VM) platformEventPublisherID() uint64 {
	if vm.testContext != nil {
		return 0
	}
	if vm.platformEventPublisher == 0 {
		vm.flowAsyncSeq++
		vm.platformEventPublisher = vm.flowAsyncSeq
	}
	return vm.platformEventPublisher
}

// After-commit publications become eligible for every subscriber only when
// the publisher commits. In particular, an Apex trigger cannot publish a
// surviving immediate child from a parent event that rolled back.
func (vm *VM) deliverPublishedPlatformEventSubscribers(records []storage.Record, result *Result, ownTransactions bool) error {
	return vm.deliverPublisherEventBatches(records, result, vm.platformEventPublisherID(), ownTransactions)
}

func (vm *VM) deliverPublisherEventBatches(records []storage.Record, result *Result, publisher uint64, ownTransactions bool) error {
	if vm.testContext != nil {
		return vm.deliverPlatformEventSubscribers(records, result, false)
	}
	if len(records) == 0 || vm.holdEventBatches(records, result, publisher, ownTransactions) {
		return nil
	}
	vm.observeLocalPlatformEvents(records)
	if recordsShareSingleObject(records) {
		return vm.deliverPublishedEventGroup(records, result, publisher, ownTransactions)
	}
	for _, indices := range groupedRecordIndicesByObject(records, 0) {
		group := make([]storage.Record, 0, len(indices))
		for _, index := range indices {
			group = append(group, records[index])
		}
		if err := vm.deliverPublishedEventGroup(group, result, publisher, ownTransactions); err != nil {
			return err
		}
	}
	return nil
}

func (vm *VM) deliverPublishedEventGroup(records []storage.Record, result *Result, publisher uint64, ownTransactions bool) error {
	object := records[0].Object
	var definition storage.ObjectDefinition
	if vm.Org != nil {
		if name, ok := storage.ResolveObjectName(*vm.Org, object); ok {
			definition = vm.Org.Objects[name].Definition
		}
	}
	afterCommit := strings.EqualFold(definition.Metadata["publishBehavior"], "PublishAfterCommit")
	triggers := vm.triggersForOperation(object, triggerTimingAfter, "insert")
	if !afterCommit && len(triggers) != 0 {
		// An immediate subscriber owns its writes even if its publisher
		// rolls back. Track its sharing inputs in a separate journal.
		immediate := strings.EqualFold(definition.Metadata["publishBehavior"], "PublishImmediately")
		if immediate && vm.isolationJournal != nil && vm.saveSubscriber == nil {
			publisher := vm.isolationJournal
			subscriber, finish := publisher.BeginIndependent()
			callbacks := vm.asyncMark()
			vm.isolationJournal = subscriber
			defer func() {
				vm.commitAsyncSince(callbacks, asyncSubscriberCommit)
				finish()
				vm.isolationJournal = publisher
			}()
		}
		if err := vm.runPlatformEventTriggers(records, result, false, immediate && (ownTransactions || vm.saveSubscriber != nil), nil); err != nil {
			return err
		}
	}
	hasFlow := hasPlatformEventFlow(definition)
	if !hasFlow && (!afterCommit || len(triggers) == 0) {
		return nil
	}
	payloads := make([]storage.Record, len(records))
	for i, record := range records {
		payloads[i] = record.Clone()
	}
	var batch uint64
	if afterCommit && !hasFlow && len(triggers) == 1 {
		batch = publisher
	}
	vm.flowAsyncSeq++
	mark := vm.asyncMark()
	lastJob := vm.asyncLedger.nextJob
	vm.enqueueAsyncJob(AsyncJob{
		Kind: platformEventFlowJobKind, eventRecords: payloads, eventApexBatch: batch,
		EventSeq: vm.flowAsyncSeq, EventPublishImmediately: !afterCommit,
	})
	if !afterCommit {
		vm.rememberSubscriberJobs(lastJob)
		vm.commitAsyncSince(mark, asyncDurableCommit)
	}
	return nil
}

// Post-commit publications of one event type can reach an Apex subscriber in
// one batch. In event_trigger_exceptions_c4/anonymous.tsv:2–3 the first
// exception ends the batch across two publish calls from the same transaction.
func (vm *VM) takePlatformEventBatch(job AsyncJob, jobs *[]AsyncJob, next int) AsyncJob {
	if job.eventApexBatch == 0 || len(job.eventRecords) == 0 {
		return job
	}
	for next < len(*jobs) {
		other := (*jobs)[next]
		if other.eventApexBatch != job.eventApexBatch || len(other.eventRecords) == 0 ||
			!strings.EqualFold(other.eventRecords[0].Object, job.eventRecords[0].Object) ||
			len(job.eventRecords)+len(other.eventRecords) > maxPlatformEventApexBatch {
			break
		}
		vm.takeAsyncJob(jobs, next)
		job.eventRecords = append(job.eventRecords, other.eventRecords...)
	}
	return job
}

func (vm *VM) runPlatformEventFlowJob(job AsyncJob, result *Result) error {
	defer vm.withInterviewJournal()()
	window := vm.withAsyncLimitWindow
	if job.eventApexBatch != 0 {
		// The captured four-publication read retains the first trigger's
		// writes and its future (g2p_event_publisher_replay/org.tsv:2).
		// The saved subscriber's 150-query control also reaches the
		// synchronous query cap (event_trigger_exceptions_c4/org.tsv:12).
		window = vm.withSynchronousLimitWindow
	}
	_, err := window(func() (Value, error) {
		if !job.EventPublishImmediately {
			err := vm.runPlatformEventTriggers(job.eventRecords, result, false, false, job.toolingEventSubscriber)
			if err != nil {
				// Tooling event_trigger_exceptions_c4: the NPE ends delivery,
				// and writes made before it remain visible to the next request.
				var subscriber *eventBusTriggerRetryError
				var thrown *apexThrowError
				if errors.As(err, &subscriber) && !subscriber.handled {
					if job.eventApexBatch != 0 && consumedSubscriberException(subscriber.cause) {
						// Earlier subscriber DML remains visible to the next transaction.
						return Null, nil
					}
					if job.retainSubscriberNPEWrites && errors.As(subscriber.cause, &thrown) &&
						exceptionQualifiedTypeName(thrown.value.Type) == "System.NullPointerException" {
						return Null, nil
					}
				}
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
	synchronousDelivery := test != nil && vm.currentAsyncKind == "" && !vm.currentTrigger
	synchronousTest := synchronousDelivery && test.RunAsDepth == 0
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
	// Deployments at the same API can have different active subscriber order.
	if synchronousDelivery && projectEvent && (explicitTestDelivery || test.StopTimeEventDelivery) {
		if flowFirst, configured := vm.testEventFlowFirst[strings.ToLower(records[0].Object)]; configured {
			testFlowFirst = flowFirst
		}
	}
	if !testFlowFirst {
		if err := vm.runPlatformEventTriggers(records, result, explicitTestDelivery, false, nil); err != nil {
			return err
		}
	}
	if err := vm.applyTestPlatformEventFlows(records, result, explicitTestWindow, firstCompanion, endCompanions); err != nil {
		return err
	}
	if testFlowFirst {
		return vm.runPlatformEventTriggers(records, result, explicitTestDelivery, false, nil)
	}
	return nil
}

// hasPlatformEventFlow reports an active Flow that starts with the event.
func hasPlatformEventFlow(definition storage.ObjectDefinition) bool {
	return slices.ContainsFunc(definition.FlowRules, func(rule storage.FlowRule) bool {
		return rule.Active && strings.EqualFold(strings.TrimSpace(rule.TriggerType), "PlatformEvent")
	})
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
	if len(records) > 0 && vm.Org != nil {
		if name, ok := storage.ResolveObjectName(*vm.Org, records[0].Object); ok && hasPlatformEventFlow(vm.Org.Objects[name].Definition) {
			// The Flow starts with fresh static variables, and the test goes on
			// with what the Flow has left. A trigger shares those of the test.
			// NATIVE apextest/testdata/conformance/flow-event-statics/org.tsv isTest 50.0, 62.0, 67.0, 68.0
			vm.resetStaticVariables()
		}
	}
	defer vm.withInterviewJournal()()
	engine := vm.newDeferredAutomationDMLEngine(result)
	if test := vm.testContext; test != nil && test.StopTimeEventDelivery && test.calloutClassState != nil {
		mark := vm.isolationJournal.Mark()
		defer func() {
			if vm.isolationJournal.HasRecordChangesSince(mark) {
				test.calloutClassState.stopEventFlowWrite = true
			}
		}()
	}
	return engine.ApplyPlatformEventFlows(records)
}

func (vm *VM) markTestEventCompanionJobs(first, end int) {
	for index := max(0, first); index < min(end, len(vm.testContext.AsyncJobs)); index++ {
		job := &vm.testContext.AsyncJobs[index]
		if (job.Kind == "Future" || job.Kind == "Queueable") && job.platformEventSubscriberRoute == noPlatformEventSubscriber && job.RunAsUser.Kind == "" {
			vm.updateQueuedAsyncJob(job, func(job *AsyncJob) { job.platformEventSubscriberRoute = testPlatformEventCompanion })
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
	// The side-effect snapshot also covers a callback the interview submitted.
	effects := vm.snapshotSideEffects()
	return func() error {
		if err := vm.rollbackBatchChunkTransaction(mark); err != nil {
			return err
		}
		vm.restoreSideEffects(effects, true)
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
	return vm.deliverPublishedPlatformEventSubscribers(records, result, false)
}

// publishFlowCreatedEvents publishes the events that a record-triggered or
// autolaunched Flow created, the way Apex EventBus.publish does: a test queues
// them for its next delivery, any other run delivers them after the publisher.
func (vm *VM) publishFlowCreatedEvents(records []storage.Record, result *Result) error {
	if vm.testContext != nil && (!vm.testContext.Stopped || vm.testContext.StopDraining) {
		vm.testContext.PlatformEvents = append(vm.testContext.PlatformEvents, records...)
		return nil
	}
	return vm.deliverPublishedPlatformEventSubscribers(records, result, false)
}

// HasEventSubscribers reports whether a host needs a pre-execution
// snapshot for independent event saves.
func (vm *VM) HasEventSubscribers() bool {
	if len(vm.Triggers) != 0 {
		return true
	}
	if vm.Org != nil {
		for _, object := range vm.Org.Objects {
			if hasPlatformEventFlow(object.Definition) {
				return true
			}
		}
	}
	return false
}

// SetSubscriberSave lets a host save the subscriber against its last
// committed state. A false result keeps dependent writes with the publisher.
func (vm *VM) SetSubscriberSave(save func(*storage.IsolationJournal) (bool, error)) {
	vm.saveSubscriber = save
}

// runSubscriberTransaction runs one trigger of an immediately published event
// in its own transaction. Its writes, callbacks and email commit when it
// completes and roll back when it fails, whatever the publisher and the
// event's other triggers do.
func (vm *VM) runSubscriberTransaction(trigger Trigger, records []storage.Record, result *Result) ([]dml.Result, error) {
	if vm.saveSubscriber != nil {
		defer vm.withInterviewJournal()()
		parent := vm.isolationJournal
		child, finish := parent.BeginIndependent()
		vm.isolationJournal = child
		defer func() {
			finish()
			vm.isolationJournal = parent
		}()
	}
	async := vm.asyncMark()
	lastJob := vm.asyncLedger.nextJob
	firstEmail := len(vm.capturedEmails)
	point := vm.beginDMLRollbackPoint(true, false)
	failures, err := vm.runTrigger(trigger, records, nil, result)
	if err != nil {
		if rollbackErr := vm.restoreDMLRollbackPoint(point); rollbackErr != nil {
			return nil, rollbackErr
		}
		return nil, err
	}
	if vm.saveSubscriber != nil && point.HasRecordChanges() {
		saved, err := vm.saveSubscriber(vm.isolationJournal)
		if err != nil {
			// This failure belongs to the subscriber alone.
			return nil, vm.restoreDMLRollbackPoint(point)
		}
		if !saved {
			vm.isolationJournal.JoinParent()
			vm.finishDMLRollbackPoint(point)
			return failures, nil
		}
		vm.rememberSubscriberJobs(lastJob)
	}
	vm.finishDMLRollbackPoint(point)
	vm.commitAsyncSince(async, asyncSubscriberCommit)
	if len(vm.capturedEmails) > firstEmail {
		vm.flowAsyncSeq++
		for i := firstEmail; i < len(vm.capturedEmails); i++ {
			if vm.capturedEmails[i].immediateEventSeq == 0 {
				vm.capturedEmails[i].immediateEventSeq = vm.flowAsyncSeq
			}
		}
	}
	return failures, nil
}

func (vm *VM) runPlatformEventTriggers(records []storage.Record, result *Result, explicitTestDelivery, ownTransactions bool, projected *storage.Record) error {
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
	// Named tests also exercise custom CDC field permissions before, during,
	// and after the test window and while draining stop-time deliveries.
	testChangeEvent := customChangeEvent && test != nil && test.RunAsDepth == 0 &&
		vm.currentMethod.ClassName != "" && (explicitTestDelivery || test.StopTimeEventDelivery)
	if customPlatformEvent || legacyChangeEvent || testChangeEvent {
		vm.platformEventSubscriberRoute = platformEventSubscriber
		if explicitTestDelivery {
			vm.platformEventSubscriberRoute = explicitTestPlatformEventSubscriber
		}
	}
	// Both immediate and after-commit events use the stop-time subscriber's
	// USER_MODE field permissions (event_subscriber_object_access/org.tsv).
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
	// The host projection completes fields missing from partial imports.
	var user Value
	if projected != nil && projected.ID != "" {
		user = vmValueFromRecord(*projected)
	} else {
		user = vm.automatedProcessUser()
	}
	if user.Kind != "" {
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
	vm.heapBoundLeave()
	parentLimits := vm.limits
	parentMapLiteral := vm.heapMapLiteral
	parentFrames := vm.heapFrameTotal
	vm.limits = Limits{}
	// The subscriber cannot see the publisher's unfinished expressions.
	vm.heapMapLiteral = nil
	vm.heapFrameTotal = 0
	defer func() {
		vm.limits = parentLimits
		vm.hb.pending = false
		vm.heapBoundInvalidate("window")
		vm.heapMapLiteral = parentMapLiteral
		vm.heapFrameTotal = parentFrames
	}()
	vm.eventSubscriberTriggerDepth++
	_, err := vm.runEachTrigger(triggerTimingAfter, "insert", records, func(trigger Trigger) ([]dml.Result, error) {
		if ownTransactions {
			return vm.runSubscriberTransaction(trigger, records, result)
		}
		return vm.runTrigger(trigger, records, nil, result)
	})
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
	job.requestAccess = vm.requestAccessCovered()
	if vm.eventSubscriberTriggerDepth == 0 {
		// The captured live child inherits its Automated Process submitter.
		if vm.testContext == nil && vm.currentAsyncKind == "Queueable" && job.Kind == "Queueable" &&
			vm.platformEventSubscriberRoute == platformEventSubscriber &&
			strings.EqualFold(stringField(vm.executionUser, "UserType"), "AutomatedProcess") {
			job.RunAsUser = vm.executionUser
			job.platformEventSubscriberRoute = vm.platformEventSubscriberRoute
		}
		return
	}
	futureOrQueueable := job.Kind == "Future" || job.Kind == "Queueable"
	test := vm.testContext
	// A platform event or custom change event delivered explicitly from a
	// test method enqueues Batch Apex as the test runner through API 58.
	// The batch still uses the explicit delivery field permissions.
	events := vm.triggerGlobals["Trigger.new"]
	customChangeEvent := events.Kind == ValueList && len(events.Coll.GetList()) > 0 && hasSuffixFold(events.Coll.GetList()[0].Type, "__ChangeEvent")
	legacyBatch := job.Kind == "BatchApex" && test != nil && test.Started && !test.Stopped &&
		test.RunAsDepth == 0 && vm.currentAsyncKind == "" && (vm.eventBusTriggerContext != nil || customChangeEvent) &&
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
	job.keepsRunAs = true
	// Explicit platform event delivery retains the test principal for future
	// and queueable jobs through API 58, then uses Automated Process at 59.
	// Batch and scheduled Apex do the same.
	// NATIVE apextest/testdata/conformance/test-late-jobs/org.tsv LjeUserTest.deliver* isTest 50.0, 57.0-60.0, 62.0, 67.0, 68.0
	if vm.eventSubscriberLegacyUser.Kind != "" && apexversion.Before(vm.currentMethod.APIVersion, 59) {
		job.RunAsUser = vm.eventSubscriberLegacyUser
	}
}
