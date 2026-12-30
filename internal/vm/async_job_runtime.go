package vm

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// releaseSavepointsAtTestBoundary ends every active savepoint at startTest and
// stopTest; a later rollback to one fails (test_boundary_edges sb1, sb2, sb4,
// APIs 62 and 67).
func (vm *VM) releaseSavepointsAtTestBoundary() {
	for id := range vm.savepointOrder {
		vm.discardSavepoint(id)
		if vm.boundaryReleasedSavepoints == nil {
			vm.boundaryReleasedSavepoints = make(map[string]bool)
		}
		vm.boundaryReleasedSavepoints[id] = true
	}
}

func (vm *VM) discardSavepoint(id string) {
	delete(vm.savepoints, id)
	delete(vm.savepointMarks, id)
	delete(vm.emailSavepoints, id)
	delete(vm.creationSavepoints, id)
	delete(vm.flowPathSavepoints, id)
	delete(vm.calloutPendingWork.savepoints, id)
	vm.releaseChangeDataCapture(id)
	delete(vm.savepointOrder, id)
}

// testStateError is a misordered Test.startTest() or Test.stopTest() call.
func (vm *VM) testStateError(message string) error {
	return &RuntimeError{Type: "System.FinalException", Message: message, Stack: vm.stackFrames(), stackLead: stackLeadTestState}
}

func (vm *VM) testStart() (Value, error) {
	vm.loadTestHeap()
	if vm.testContext == nil {
		return Null, &RuntimeError{Type: "System.FinalException", Message: "Method only allowed during testing", Stack: vm.stackFrames()}
	}
	if vm.testContext.Started {
		return Null, vm.testStateError("Testing already started")
	}
	vm.releaseSavepointsAtTestBoundary()
	vm.testContext.Started = true
	vm.testContext.Stopped = false
	vm.fakeNow = vm.fakeNow.Add(time.Second)
	vm.testContext.AsyncStartIndex = len(vm.testContext.AsyncJobs)
	vm.testContext.ChainEnqueued = false
	vm.calloutPendingWork = calloutPendingWork{}
	vm.testContext.parentCPUBudget = vm.cpuBudgetUsed
	vm.heapBoundLeave()
	vm.testContext.ParentLimits = vm.limits
	describes, loop, sampled := vm.limits.heapDescribeReads, vm.limits.heapQueryLoopUsed, vm.limits.heapSampleLoopUsed
	vm.testContext.ParentViolations = append([]LimitViolation(nil), vm.limitViolations...)
	vm.ResetLimits()
	// The heap keeps these; only the governor counters start again.
	// NATIVE heap across startTest and stopTest internal/apextest/testdata/conformance/heap_sample_values/org.tsv:715-744 isTest 50.0,62.0,66.0-68.0
	vm.limits.heapDescribeReads, vm.limits.heapQueryLoopUsed, vm.limits.heapSampleLoopUsed = describes, loop, sampled
	return Null, nil
}
func (vm *VM) testStop(result *Result) (Value, error) {
	describes, loop, sampled := vm.limits.heapDescribeReads, vm.limits.heapQueryLoopUsed, vm.limits.heapSampleLoopUsed
	vm.loadTestHeap()
	if vm.testContext == nil {
		return Null, &RuntimeError{Type: "System.FinalException", Message: "Method only allowed during testing", Stack: vm.stackFrames()}
	}
	if !vm.testContext.Started {
		return Null, vm.testStateError("Testing has not started")
	}
	if vm.testContext.Stopped {
		return Null, vm.testStateError("Testing already stopped")
	}
	// stopTest drains the direct jobs before delivering pending events. Keep
	// their test-window field permissions through the drain and its reordering.
	test := vm.testContext
	if test.RunAsDepth == 0 && vm.currentAsyncKind == "" && !vm.currentTrigger {
		for _, event := range test.PlatformEvents {
			if vm.hasPlatformEventMetadata(event.Object) {
				vm.markTestEventCompanionJobs(test.AsyncStartIndex, len(test.AsyncJobs))
				break
			}
		}
	}
	vm.testContext.Stopped = true
	vm.prepareTestStopAsyncJobs()
	err := vm.drainTestWork(result)
	vm.releaseSavepointsAtTestBoundary()
	// The test boundary clears pending DML and active-savepoint callout guards.
	vm.calloutPendingWork = calloutPendingWork{}
	vm.cpuBudgetUsed = vm.testContext.parentCPUBudget
	vm.limits = vm.testContext.ParentLimits
	vm.hb.pending = false
	vm.heapBoundInvalidate("window")
	vm.limits.heapDescribeReads, vm.limits.heapQueryLoopUsed, vm.limits.heapSampleLoopUsed = describes, loop, sampled
	vm.limitViolations = append([]LimitViolation(nil), vm.testContext.ParentViolations...)
	return Null, err
}

// DrainTestMethodAsync runs what a successful test left pending, the way
// Test.stopTest runs it: without stopTest, after stopTest, and submitted by a
// job that stopTest ran too late for itself. A test that failed runs none.
// Platform and change events are not delivered here.
// NATIVE apextest/testdata/conformance/test-late-jobs/org.tsv isTest 50.0, 62.0, 67.0, 68.0
func (vm *VM) DrainTestMethodAsync(result *Result) error {
	test := vm.testContext
	if test == nil || len(test.AsyncJobs) == 0 {
		return nil
	}
	run := make([]AsyncJob, 0, len(test.AsyncJobs))
	for _, job := range test.AsyncJobs {
		released := job.afterStopDrain
		job.afterStopDrain = false
		switch {
		case job.Kind == "ScheduledBatch":
			// Its schedule fires at stopTest or here, and only submits the
			// batch, so the batch runs here when stopTest came first.
			if !released {
				continue
			}
			job.Kind, job.DirectBatchSubmission, job.SuppressWorkerRecords, job.NotBefore = "BatchApex", true, false, time.Time{}
			job.fromSchedule = true
		case setupDrainedJobKind(job.Kind):
			if job.Deferred && !released {
				continue
			}
		default:
			// The flows of events that nobody delivered do not run.
			// NATIVE apextest/testdata/conformance/flow-work-events/org.tsv isTest 50.0, 62.0, 67.0, 68.0
			continue
		}
		job.Deferred = false
		run = append(run, job)
	}
	test.AsyncJobs, test.AsyncStartIndex = run, 0
	if len(run) == 0 {
		return nil
	}
	started, stopped, stopDraining := test.Started, test.Stopped, test.StopDraining
	test.Started, test.Stopped, test.StopDraining, test.completing = true, true, true, true
	defer func() {
		test.Started, test.Stopped, test.StopDraining, test.completing = started, stopped, stopDraining, false
	}()
	defer vm.retainFinishedTestHeap()()
	vm.prepareTestStopAsyncJobs()
	var err error
	for range maxLoopIterations {
		// Each pass runs the jobs that were ready when it began.
		processed := vm.asyncJobsProcessed
		if err = vm.DrainAsync(result); err != nil || vm.asyncJobsProcessed == processed {
			break
		}
	}
	var thrown *apexThrowError
	if errors.As(err, &thrown) {
		err = runtimeError(thrown.value, thrown.stack)
	}
	var fault *RuntimeError
	if errors.As(err, &fault) && fault.Type == "DmlException" && !fault.ExceptionFromClassInstance() {
		// Native reports a DML failure during the implicit drain as a
		// System.DmlException on the completed test method.
		qualified := *fault
		qualified.Type = "System.DmlException"
		return &qualified
	}
	return err
}

// DrainTestSetupAsync runs the async work a @TestSetup method left queued,
// the way stopTest runs it, so the setup org that every test method starts
// from holds its effects. Natively a Queueable enqueued in @TestSetup runs at
// the end of setup and its lines count as covered
// (test_runner_coverage/org.tsv cvasync-setup, API 62.0 and 67.0).
func (vm *VM) DrainTestSetupAsync() error {
	if vm == nil || vm.testContext == nil {
		return nil
	}
	// The end of setup runs the async jobs setup code queued, and the jobs
	// those jobs queue (a batch finish() that enqueues a Queueable), the way
	// stopTest runs them: Queueable, @future, Batch Apex and scheduled Apex.
	// It delivers no platform event and no change data capture event
	// (test_runner_coverage_carry Setup*Test and R3*Test rows, API 62.0 and
	// 67.0). Test.getEventBus().deliver() in setup delivers as it always does.
	if !slices.ContainsFunc(vm.testContext.AsyncJobs, func(job AsyncJob) bool { return setupDrainedJobKind(job.Kind) }) {
		return nil
	}
	// The end of setup drains like stopTest: a Queueable that chains another
	// fails with the stopTest AsyncException (native SetupChainTest rows).
	previousStopped, previousStopDraining := vm.testContext.Stopped, vm.testContext.StopDraining
	previousStart := vm.testContext.AsyncStartIndex
	vm.testContext.Stopped, vm.testContext.StopDraining, vm.testContext.settingUp = true, true, true
	var kept []AsyncJob
	var err error
	for iteration := 0; iteration < maxLoopIterations; iteration++ {
		var run []AsyncJob
		for _, job := range vm.testContext.AsyncJobs {
			if setupDrainedJobKind(job.Kind) && !job.Deferred {
				run = append(run, job)
			} else {
				kept = append(kept, job)
			}
		}
		if len(run) == 0 {
			break
		}
		vm.testContext.AsyncJobs, vm.testContext.AsyncStartIndex = run, 0
		if iteration == 0 {
			vm.prepareTestStopAsyncJobs()
		}
		vm.setupDrainPasses = iteration + 1
		processed := vm.asyncJobsProcessed
		if err = vm.drainTestAsync(&Result{}); err != nil {
			break
		}
		if vm.asyncJobsProcessed == processed {
			// Nothing ran: what is left never comes due here (an aborted or
			// future-dated schedule). Stop, as drainTestWork does.
			break
		}
	}
	vm.testContext.AsyncJobs = append(kept, vm.testContext.AsyncJobs...)
	vm.testContext.AsyncStartIndex = min(previousStart, len(vm.testContext.AsyncJobs))
	vm.testContext.Stopped, vm.testContext.StopDraining, vm.testContext.settingUp = previousStopped, previousStopDraining, false
	var thrown *apexThrowError
	if errors.As(err, &thrown) {
		// A job's uncaught exception fails setup as an Apex exception, the way
		// it would surface from setup code.
		if len(thrown.stack) == 0 {
			thrown.stack = vm.rawStackFrames()
		}
		return runtimeError(thrown.value, thrown.stack)
	}
	return err
}

func setupDrainedJobKind(kind string) bool {
	switch kind {
	case "Queueable", "Future", "BatchApex", "ScheduledApex":
		return true
	}
	return false
}

// Queueables, futures and scheduled Apex submitted before startTest execute at
// stopTest (async execution F036/F040), and so does Batch Apex (batch_event_async
// two_beforeOnly and two_beforeAndInside, API 62/67). Scheduled batches expose
// their queued job then, but pre-start scheduled batch payloads do not run.
func (vm *VM) prepareTestStopAsyncJobs() {
	jobs := vm.testContext.AsyncJobs
	boundary := min(max(vm.testContext.AsyncStartIndex, 0), len(jobs))
	prior := make([]AsyncJob, 0, boundary)
	ready := make([]AsyncJob, 0, len(jobs))
	for i, job := range jobs {
		reused := vm.activeTestScheduledReuse(job)
		if job.ScheduledAborted && !reused {
			prior = append(prior, job)
			continue
		}
		if reused && job.Kind == "ScheduledBatch" {
			// stopTest creates both queued BatchApex projections; neither
			// retained scheduled payload runs start/execute/finish here.
			vm.recordAsyncJob(job, "Queued", "")
			job.Deferred, job.afterStopDrain = true, true
			prior = append(prior, job)
			continue
		}
		if job.Kind == "ScheduledBatch" {
			vm.recordAsyncJob(job, "Queued", "")
			job.afterStopDrain = true
		}
		if i < boundary && job.Kind != "Queueable" && job.Kind != "Future" && job.Kind != "ScheduledApex" && job.Kind != "BatchApex" && !reused {
			prior = append(prior, job)
		} else {
			ready = append(ready, job)
		}
	}
	vm.orderStopAsyncJobs(ready)
	prior = append(prior, ready...)
	vm.testContext.AsyncJobs = prior
	vm.testContext.AsyncStartIndex = len(prior) - len(ready)
}

// splitBatchAtStop reports a batch whose callbacks take their turns between
// the other jobs of a test: start in its slot, execute and finish at the tail.
// NATIVE apextest/testdata/conformance/test-failed-jobs/org.tsv FjbMix*Test, FjbViewTest.*Late isTest 50.0, 62.0, 67.0, 68.0
func (vm *VM) splitBatchAtStop(job AsyncJob) bool {
	return vm.testContext != nil && vm.testContext.Stopped && vm.testContext.Draining && vm.testContext.StopDraining &&
		job.Kind == "BatchApex"
}

// stopAsyncRank ranks runs of eligible jobs; unobserved shapes are barriers.
// async_stop_shape preBF, preQF and sb cover pre-start and scheduled ordering,
// test-late-jobs straddle* and delay* a schedule before startTest and a delay.
func (vm *VM) stopAsyncRank(job AsyncJob) (int, bool) {
	switch job.Kind {
	case "Future":
		return 0, true
	case "Queueable", "BatchApex":
		return 1, true
	case "ScheduledApex":
		return 2, true
	}
	return 0, false
}

// queueStopBatchContinuation queues the next phase of a split stopTest batch
// at the tail, ahead of pending Schedulables (async_stop_mix bsch: the
// Schedulable runs after the batch finish) and ahead of the first pending
// barrier, so a batch phase never passes work no row covers.
func (vm *VM) queueStopBatchContinuation(job AsyncJob) {
	jobs := vm.testContext.AsyncJobs
	at := len(jobs)
	for i := max(0, vm.testContext.AsyncStartIndex); i < len(jobs); i++ {
		if _, ranked := vm.stopAsyncRank(jobs[i]); jobs[i].Kind == "ScheduledApex" || !ranked {
			at = i
			break
		}
	}
	vm.insertAsyncJob(&vm.testContext.AsyncJobs, at, job)
}

// orderStopAsyncJobs sorts each run without moving work across barriers.
func (vm *VM) orderStopAsyncJobs(jobs []AsyncJob) {
	for start := 0; start < len(jobs); {
		if _, ok := vm.stopAsyncRank(jobs[start]); !ok {
			start++
			continue
		}
		end := start + 1
		for end < len(jobs) {
			if _, ok := vm.stopAsyncRank(jobs[end]); !ok {
				break
			}
			end++
		}
		slices.SortStableFunc(jobs[start:end], func(a, b AsyncJob) int {
			ra, _ := vm.stopAsyncRank(a)
			rb, _ := vm.stopAsyncRank(b)
			return ra - rb
		})
		start = end
	}
}

func (vm *VM) drainTestWork(result *Result) error {
	if vm.testContext == nil {
		return nil
	}
	previousStopDraining := vm.testContext.StopDraining
	vm.testContext.StopDraining = true
	defer func() {
		vm.testContext.StopDraining = previousStopDraining
	}()
	for iteration := 0; iteration < maxLoopIterations; iteration++ {
		beforeAsync := len(vm.testContext.AsyncJobs)
		beforeEvents := len(vm.testContext.PlatformEvents)
		beforePublishes := len(vm.testContext.EventPublishes)
		// Events wait until every job has run, also the jobs that jobs add. A
		// job that fails leaves them undelivered.
		// NATIVE apextest/testdata/conformance/test-failed-jobs/org.tsv FjbMix*Test isTest 50.0, 62.0, 67.0, 68.0
		for range maxLoopIterations {
			processed := vm.asyncJobsProcessed
			if err := vm.drainTestAsync(result); err != nil {
				return err
			}
			if vm.asyncJobsProcessed == processed {
				break
			}
		}
		if err := vm.drainChangeDataCapture(result, true); err != nil {
			return err
		}
		// The events of the whole test, also those from before Test.startTest.
		// NATIVE apextest/testdata/conformance/test-failed-jobs/org.tsv FjbEventTest isTest 50.0, 62.0, 67.0, 68.0
		if err := vm.drainTestPlatformEventsFrom(result, 0, true); err != nil {
			return err
		}
		if err := vm.drainTestEventPublishes(result); err != nil {
			return err
		}
		startIndex := vm.testContext.AsyncStartIndex
		if startIndex < 0 {
			startIndex = 0
		}
		if startIndex > len(vm.testContext.AsyncJobs) {
			startIndex = len(vm.testContext.AsyncJobs)
		}
		if len(vm.testContext.AsyncJobs) <= startIndex && len(vm.testContext.PlatformEvents) == 0 && len(vm.testContext.EventPublishes) == 0 {
			return nil
		}
		if len(vm.testContext.AsyncJobs) == beforeAsync && len(vm.testContext.PlatformEvents) == beforeEvents && len(vm.testContext.EventPublishes) == beforePublishes &&
			vm.nextDrainableAsyncJobIndex(vm.testContext.AsyncJobs, startIndex, false) < 0 && !vm.hasPendingTestQueueable(startIndex) {
			return nil
		}
	}
	return fmt.Errorf("Test.stopTest async/event drain exceeded %d iterations", maxLoopIterations)
}

// hasPendingTestQueueable keeps stopTest draining when a finalizer replaces the
// only ready job with a delayed retry. The per-pass drain has already restored
// Draining here, so asyncJobDue alone would treat the retry as future work.
// Preserve the ordinary delay barrier and admission of deferred jobs.
func (vm *VM) hasPendingTestQueueable(startIndex int) bool {
	if vm.testContext == nil || !vm.testContext.Stopped {
		return false
	}
	for i := max(0, startIndex); i < len(vm.testContext.AsyncJobs); i++ {
		job := vm.testContext.AsyncJobs[i]
		if job.Kind == "Queueable" && !job.Deferred && !job.ScheduledAborted {
			return true
		}
	}
	return false
}

func (vm *VM) enqueueJob(args []Value, result *Result) (Value, error) {
	if len(args) < 1 || len(args) > 2 {
		return Null, fmt.Errorf("System.enqueueJob expects Queueable[, Integer|AsyncOptions]")
	}
	// Validate submission arguments, not AsyncOptions writes.
	if args[0].Kind == ValueNull {
		return Null, newExceptionError("System.NullPointerException", "Argument cannot be null.")
	}
	if err := vm.queueableClassError(args[0]); err != nil {
		return Null, err
	}
	delayMinutes := 0
	delaySet := false
	if len(args) == 2 {
		switch {
		case args[1].Kind == ValueNull:
			return Null, newExceptionError("System.NullPointerException", "Argument 2 cannot be null")
		case args[1].Kind == ValueInt:
			delayMinutes = int(args[1].Int)
			delaySet = true
		case args[1].Kind == ValueObject && strings.EqualFold(args[1].Type, "AsyncOptions"):
			if delay, ok := asyncOptionsInt(args[1], "minimumQueueableDelayInMinutes"); ok {
				delayMinutes = delay
				delaySet = true
			}
		default:
			return Null, fmt.Errorf("System.enqueueJob options expects Integer or AsyncOptions")
		}
	}
	if delayMinutes < 0 {
		return Null, newExceptionError("System.InvalidParameterValueException", "Delay must be greater than or equal to 0 minutes")
	}
	if delayMinutes > 10 {
		return Null, newExceptionError("System.InvalidParameterValueException", "Delay must be less than or equal to 10 minutes")
	}
	maxDepth, hasMaxDepth := 0, false
	if len(args) == 2 && args[1].Kind == ValueObject {
		maxDepth, hasMaxDepth = asyncOptionsInt(args[1], "maximumQueueableStackDepth")
		if hasMaxDepth && maxDepth < 0 {
			return Null, newExceptionError("System.InvalidParameterValueException", "System.InvalidParameterValueException: Stack depth must be greater than 0")
		}
		// F11/F12 capture rejection with an existing cap. Keep previously
		// uncapped dispatch chains on their prior submission path.
		if hasMaxDepth && maxDepth > 0 && vm.currentAsyncKind == "Queueable" && vm.currentQueueableDepth > 0 && vm.currentQueueableMaxDepth > 0 {
			return Null, newExceptionError("System.AsyncException", "Cannot reset Maximum Queueable Stack Depth in a queueable")
		}
		depth := 1
		if vm.currentAsyncKind == "Queueable" {
			depth = vm.currentQueueableDepth + 1
		}
		if hasMaxDepth && depth > maxDepth {
			return Null, newExceptionError("System.AsyncException", "Maximum stack depth has been reached.")
		}
	}
	duplicateSignature := ""
	if len(args) == 2 && args[1].Kind == ValueObject && strings.EqualFold(args[1].Type, "AsyncOptions") {
		duplicateSignature = asyncOptionsQueueableDuplicateSignature(args[1])
		if duplicateSignature != "" {
			if existingJobID := vm.queueableDuplicateSignatures[duplicateSignature]; existingJobID != "" {
				return Null, newExceptionError("System.DuplicateMessageException", "Attempt to enqueue job with duplicate queueable signature")
			}
		}
	}
	draining, chainEnqueued := vm.asyncDrainState()
	testCompletion := vm.testContext != nil && vm.testContext.Stopped
	// At test completion an uncapped child fails the depth check before it
	// uses a queueable slot. Repeated attempts report the same depth error.
	if testCompletion && draining && !chainEnqueued && vm.currentAsyncKind == "Queueable" && vm.currentQueueableDepth > 0 &&
		vm.currentQueueableMaxDepth <= 0 && !hasMaxDepth {
		if len(args) == 1 {
			vm.markCalloutPendingWork()
		}
		return Null, newExceptionError("System.AsyncException", "Maximum stack depth has been reached.")
	}
	// The specific counter first: its exhaustion text is the native message.
	if err := vm.incrementLimit("queueableJobs", 1); err != nil {
		return Null, err
	}
	if err := vm.incrementLimit("asyncJobs", 1); err != nil {
		return Null, err
	}
	if len(args) == 1 {
		vm.markCalloutPendingWork()
	}
	if draining && vm.currentAsyncKind == "Queueable" && chainEnqueued {
		return Null, fmt.Errorf("Queueable chaining limit exceeded")
	}
	vm.markAsyncChainEnqueued()
	// Detach the queued object from the caller while preserving aliases inside
	// its object graph. A Queueable may attach a Finalizer that is also stored
	// in one of its fields; both references must observe the Queueable's
	// mutations when the finalizer runs after the async body.
	queued := cloneValueDetachedPreserveRefs(args[0])
	detachAccessLevels(&queued, make(map[uint64]bool))
	job := AsyncJob{ID: vm.nextAsyncJobID(), Kind: "Queueable", Object: queued, QueueableDelayMinutes: delayMinutes, QueueableDelaySet: delaySet, QueueableDuplicateSignature: duplicateSignature}
	if api := vm.currentMethod.APIVersion; vm.toolingExecuteAnonymous && vm.testContext == nil &&
		vm.currentAsyncKind == "Future" && (apexversion.Range{Since: 50, Until: 69}).Allows(api) {
		job.anonymousFutureAPI = api
	}
	if delayMinutes > 0 {
		job.NotBefore = vm.fakeNow.Add(time.Duration(delayMinutes) * time.Minute)
	}
	if vm.currentAsyncKind == "Queueable" {
		job.QueueableDepth = vm.currentQueueableDepth + 1
		job.QueueableMaxDepth = vm.currentQueueableMaxDepth
	} else {
		job.QueueableDepth = 1
	}
	if hasMaxDepth {
		job.QueueableMaxDepth = maxDepth
	}
	if job.QueueableMaxDepth > 0 && job.QueueableDepth > job.QueueableMaxDepth {
		// async_stack_depth capped_*_3, inherited_one, overflow_flush
		// (anonymous, API 62/67): the rejection is a catchable AsyncException.
		// A test context that has not stopped has no row and keeps the local error.
		if vm.testContext == nil || testCompletion {
			return Null, newExceptionError("System.AsyncException", "Maximum stack depth has been reached.")
		}
		return Null, fmt.Errorf("MaximumQueueableStackDepth exceeded")
	}
	// Grid sharing_access_modes u2_06b (APIs 50–58) uses a direct Queueable
	// submission inside runAs and stops the test outside the block. The
	// submitted job keeps its user when the stop occurs inside runAs instead.
	if ctx := vm.testContext; ctx != nil && ctx.Started && !ctx.Stopped &&
		ctx.RunAsDepth == 1 && ctx.PackageRunAsDepth == 0 && vm.currentAsyncKind == "" &&
		!vm.currentTrigger && vm.currentMethod.ClassName != "" && len(args) == 1 {
		api := vm.currentMethod.APIVersion
		if (apexversion.Range{Since: 50, Until: 59}).Allows(api) {
			if class, ok := vm.lookupClass(queued.Type); ok && class.APIVersion == api {
				job.legacyStopTestCallerAPI = api
			}
		}
	}
	if err := vm.enqueueTimedJob(job); err != nil {
		// Only the durable enqueue can fail here.
		vm.localAsyncChain = chainEnqueued
		return Null, err
	}
	vm.saveAttempt.Current(vm.isolationJournal).RecordQueueable()
	if duplicateSignature != "" {
		vm.reserveQueueableSignature(duplicateSignature, job.ID)
	}
	appendTrace(result, "apex.async.enqueue", "apex.async", map[string]any{
		"kind":  job.Kind,
		"jobId": job.ID,
		"class": args[0].Type,
	})
	id := platformScalar("Id", apexIDTo18(job.ID))
	id.idOriginalDisplay = true
	return id, nil
}

// queueableClassError refuses an object that is no Queueable, or whose class is
// also Schedulable or Database.Stateful. A Queueable may be a batch, a Finalizer
// or anything else.
// NATIVE apextest/testdata/conformance/job-interfaces/org.tsv isTest, anonymous 50.0, 62.0, 67.0, 68.0
func (vm *VM) queueableClassError(job Value) error {
	name := job.Type
	switch job.Kind {
	case ValueObject:
	case ValueString, ValueInt:
		// The message names a String or a number by its value.
		name = job.String()
	default:
		name = vm.typeExceptionSourceName(runtimeValueTypeName(job))
	}
	class, ok := vm.lookupClass(name)
	if job.Kind == ValueObject && (class.PlatformType || !ok && !vm.isSObjectType(name)) {
		return nil
	}
	queueable, mixed := false, false
	for _, face := range vm.resolvedInterfaceNamesInHierarchy(class) {
		switch strings.TrimPrefix(strings.ToLower(strings.TrimSpace(face)), "system.") {
		case "queueable":
			queueable = true
		case "schedulable", "database.stateful":
			mixed = true
		}
	}
	switch {
	case !queueable:
		return newExceptionError("System.AsyncException", "Class "+name+" must implement the Queueable interface.")
	case mixed:
		return newExceptionError("System.AsyncException", "Queueable cannot be implemented with other system interfaces.")
	}
	return nil
}

func (vm *VM) executeBatch(args []Value, result *Result) (Value, error) {
	if vm.rejectAsyncActions {
		// No native row for this kind from a Lightning action: fail closed.
		return Null, vm.rejectSynchronousAsyncAction("Database.executeBatch cannot cross the synchronous LWC action boundary")
	}
	if len(args) < 1 || len(args) > 2 {
		return Null, fmt.Errorf("Database.executeBatch expects batch instance[, scopeSize]")
	}
	// async_stack_depth mixed_four (anonymous, API 62/67): observed from a
	// future body; batch start/execute contexts have no captured row.
	// async_lifecycle_c14 Y2 (API 62/67): batch start and execute reject it
	// with the same AsyncException; batch finish keeps chaining.
	if vm.futureBodyDepth > 0 || vm.inBatchStartOrExecute() {
		return Null, newExceptionError("System.AsyncException", "Database.executeBatch cannot be called from a batch start, batch execute, or future method.")
	}
	if args[0].Kind == ValueNull {
		return Null, newExceptionError("System.NullPointerException", "Argument 'batchable' cannot be null")
	}
	if args[0].Kind != ValueObject {
		return Null, fmt.Errorf("Database.executeBatch expects Batchable object")
	}
	batchSize := 200
	if len(args) == 2 {
		if args[1].Kind == ValueNull {
			return Null, newExceptionError("System.InvalidParameterValueException", "batchSize must not be null")
		}
		if args[1].Kind != ValueInt {
			return Null, fmt.Errorf("Database.executeBatch scope size expects Integer")
		}
		batchSize = int(args[1].Int)
		if batchSize <= 0 {
			return Null, newExceptionError("System.InvalidParameterValueException", "batchSize must be greater than or equal to one")
		}
		if batchSize > 2000 {
			// async_lifecycle_c14 Y3 (API 62/67): an oversized QueryLocator
			// scope is accepted and runs. R151 keeps an Iterable start result
			// at the requested size; the platform maximum caps the locator.
			start, ok, _ := vm.resolveInstanceMethodForArgs(args[0].Type, "start", []Value{asyncContext("Database.BatchableContext", "")})
			base, generic := genericBaseName(start.ReturnType)
			if !ok || !generic || (!strings.EqualFold(base, "Iterable") && !strings.EqualFold(base, "System.Iterable")) {
				batchSize = 2000
			}
		}
	}
	if !vm.isBatchableObject(args[0]) {
		return Null, fmt.Errorf("Database.executeBatch expects Batchable object")
	}
	if len(args) == 1 && vm.capturedBatchAfterFullTestQueueableLimit() {
		vm.limits.AsyncJobs++
	} else if err := vm.incrementLimit("asyncJobs", 1); err != nil {
		return Null, err
	}
	if err := vm.incrementLimit("batchJobs", 1); err != nil {
		return Null, err
	}
	job := AsyncJob{ID: vm.nextAsyncJobID(), Kind: "BatchApex", Object: cloneValueDetachedPreserveRefs(args[0]), BatchSize: batchSize, DirectBatchSubmission: vm.currentAsyncKind == "", QueueableBatchSubmission: vm.testContext != nil && (vm.currentAsyncKind == "Queueable" || vm.currentAsyncKind == "BatchApex")}
	vm.enqueueAsyncJob(job)
	vm.recordAsyncJob(job, "Queued", "")
	if vm.heapMaySample && len(args) == 2 && (args[1].Int == 1 || args[1].Int == 200) && vm.sampleBatchSubmission(args[0]) {
		vm.testExecutionEntry.heapBatchSubmitted = true
	}
	appendTrace(result, "apex.async.enqueue", "apex.async", map[string]any{
		"kind":      job.Kind,
		"jobId":     job.ID,
		"class":     args[0].Type,
		"batchSize": batchSize,
	})
	return String(job.ID), nil
}

// inBatchStartOrExecute reports the batch phases that reject async admission.
func (vm *VM) inBatchStartOrExecute() bool {
	return vm.currentAsyncKind == "BatchApex" && !vm.inBatchFinish
}

// A synchronous saved test at API 51 or 52 can submit one default-scope
// batch after filling its queueable cap inside Test.startTest (flex_lock).
// Keep counting the submission and keep explicit combined caps enforced.
func (vm *VM) capturedBatchAfterFullTestQueueableLimit() bool {
	ctx := vm.testContext
	if ctx == nil || !ctx.Started || ctx.Stopped || ctx.Draining ||
		vm.currentAsyncKind != "" || vm.currentTrigger || vm.currentMethod.ClassName == "" ||
		vm.limitMode != LimitModeStrict || !vm.limitCaps.nativeDefaults ||
		!(apexversion.Range{Since: 51, Until: 53}).Allows(vm.currentMethod.APIVersion) {
		return false
	}
	return vm.limits.BatchJobs == 0 && vm.limits.QueueableJobs == vm.limitCaps.QueueableJobs &&
		vm.limits.AsyncJobs == vm.limitCaps.AsyncJobs && vm.limits.AsyncJobs == vm.limits.QueueableJobs &&
		len(ctx.AsyncJobs)-ctx.AsyncStartIndex == vm.limits.QueueableJobs
}

func (vm *VM) isBatchableObject(value Value) bool {
	if value.Kind != ValueObject || strings.TrimSpace(value.Type) == "" {
		return false
	}
	if userProvisioningBatchableType(value.Type) {
		return true
	}
	class, ok := vm.lookupClass(value.Type)
	if ok {
		for _, iface := range vm.resolvedInterfaceNamesInHierarchy(class) {
			if batchableInterfaceName(iface) {
				return true
			}
		}
	}
	return false
}

func batchableInterfaceName(name string) bool {
	name = strings.TrimSpace(name)
	if base, ok := genericBaseName(name); ok {
		name = base
	}
	return strings.EqualFold(name, "Database.Batchable") || strings.EqualFold(name, "Batchable")
}

func (vm *VM) scheduleJob(args []Value, result *Result) (Value, error) {
	if vm.rejectAsyncActions {
		// No native row for this kind from a Lightning action: fail closed.
		return Null, vm.rejectSynchronousAsyncAction("System.schedule cannot cross the synchronous LWC action boundary")
	}
	if len(args) == 3 {
		if args[2].Kind == ValueNull {
			return Null, newExceptionError("System.NullPointerException", "schedulable object cannot be null")
		}
		if args[1].Kind == ValueNull {
			return Null, newExceptionError("System.StringException", "cron expression cannot be 'null'")
		}
	}
	if len(args) != 3 || args[0].Kind != ValueString || args[1].Kind != ValueString || args[2].Kind != ValueObject {
		return Null, fmt.Errorf("System.schedule expects name, cron, and Schedulable object")
	}
	if err := validateScheduleCron(args[1].Text); err != nil {
		return Null, err
	}
	if vm.hasWaitingScheduledJob(args[0].Text) {
		return Null, newExceptionError("System.AsyncException", fmt.Sprintf("The Apex job named \"%s\" is already scheduled for execution.", args[0].Text))
	}
	var notBefore time.Time
	_, local := vm.Org.LocalJobTime()
	if cronHasExplicitYear(args[1].Text) || local && vm.testContext == nil {
		if nextFire, ok := cronNextFireDate(args[1].Text, vm.cronClock()); ok {
			notBefore = nextFire
		} else if cronIsFixedDate(args[1].Text) {
			return Null, newExceptionError("System.AsyncException", "Based on configured schedule, the given trigger 'SCHEDULED_APEX_JOB_TYPE.000000000000000' will never fire.")
		}
	}
	if err := vm.incrementLimit("asyncJobs", 1); err != nil {
		return Null, err
	}
	if err := vm.incrementLimit("scheduledJobs", 1); err != nil {
		return Null, err
	}
	// The copy keeps which fields hold one collection or record, like that of a
	// Queueable.
	// NATIVE apextest/testdata/conformance/job_state_at_enqueue/org.tsv JobT.schedule, JobT.realSchedule istest 50.0, 62.0, 67.0, 68.0
	job := AsyncJob{ID: vm.nextAsyncJobID(), Kind: "ScheduledApex", Object: cloneValueDetachedPreserveRefs(args[2]), Name: args[0].Text, Cron: args[1].Text, NotBefore: notBefore}
	vm.bindTestScheduledReuse(&job)
	if err := vm.enqueueTimedJob(job); err != nil {
		return Null, err
	}
	vm.recordCronTrigger(job, "WAITING")
	appendTrace(result, "apex.async.enqueue", "apex.async", map[string]any{
		"kind":  job.Kind,
		"jobId": job.ID,
		"class": args[2].Type,
		"name":  job.Name,
	})
	return String(cronTriggerID(job.ID)), nil
}
func (vm *VM) scheduleBatch(args []Value, result *Result) (Value, error) {
	if vm.rejectAsyncActions {
		// No native row for this kind from a Lightning action: fail closed.
		return Null, vm.rejectSynchronousAsyncAction("System.scheduleBatch cannot cross the synchronous LWC action boundary")
	}
	if len(args) != 3 && len(args) != 4 {
		return Null, fmt.Errorf("System.scheduleBatch expects batch instance, name, minutesFromNow[, scopeSize]")
	}
	if args[0].Kind == ValueNull {
		// NATIVE apextest/testdata/conformance/job-interfaces/org.tsv nothingLater isTest 50.0, 62.0, 67.0, 68.0
		return Null, newExceptionError("System.NullPointerException", "Argument 'batchable' cannot be null")
	}
	if args[0].Kind != ValueObject {
		return Null, fmt.Errorf("System.scheduleBatch expects Batchable object")
	}
	if !vm.isBatchableObject(args[0]) {
		return Null, fmt.Errorf("System.scheduleBatch expects Batchable object")
	}
	if args[1].Kind != ValueString {
		return Null, fmt.Errorf("System.scheduleBatch expects job name String")
	}
	if args[2].Kind != ValueInt {
		return Null, fmt.Errorf("System.scheduleBatch expects minutesFromNow Integer")
	}
	batchSize := 200
	if len(args) == 4 {
		if args[3].Kind != ValueInt {
			return Null, fmt.Errorf("System.scheduleBatch scope size expects Integer")
		}
		batchSize = int(args[3].Int)
		if batchSize <= 0 {
			return Null, fmt.Errorf("System.scheduleBatch scope size must be positive")
		}
		// async_lifecycle_c14 Y8 (API 62/67): an oversized scope is accepted.
		batchSize = min(batchSize, 2000)
	}
	// async_lifecycle_c14 Y5 (API 62/67): batch finish may schedule a batch.
	// Probe 2026-11-06 (batch class API 25..62): finish rejects it only for a
	// batch class at API 25 or older. The message follows the calling method's
	// API: API 25 reads "a batch or future method".
	// A future body of a test rejects it too (test-late-jobs futureToScheduleBatch*).
	if vm.inBatchStartOrExecute() || vm.testContext != nil && vm.futureBodyDepth > 0 || (vm.inBatchFinish && apiVersionAtMost(vm.batchFinishAPIVersion, 25)) {
		message := "System.scheduleBatch cannot be called from a batch start, batch execute, or future method."
		if apiVersionAtMost(vm.currentMethod.savedAPIVersion(), 25) {
			message = "System.scheduleBatch cannot be called from a batch or future method."
		}
		return Null, newExceptionError("System.AsyncException", message)
	}
	if vm.hasWaitingScheduledJob(args[1].Text) {
		return Null, newExceptionError("System.AsyncException", fmt.Sprintf("The Apex job named \"%s\" is already scheduled for execution.", args[1].Text))
	}
	if err := vm.incrementLimit("asyncJobs", 1); err != nil {
		return Null, err
	}
	if err := vm.incrementLimit("batchJobs", 1); err != nil {
		return Null, err
	}
	if err := vm.incrementLimit("scheduledJobs", 1); err != nil {
		return Null, err
	}
	job := AsyncJob{
		ID: vm.nextAsyncJobID(), Kind: "ScheduledBatch", Object: cloneValue(args[0]),
		BatchSize: batchSize, Name: args[1].Text, SuppressWorkerRecords: true,
		// A delay in Integer minutes can exceed the range of time.Duration.
		NotBefore: time.Unix(vm.fakeNow.Unix()+args[2].Int*60, int64(vm.fakeNow.Nanosecond())).UTC(),
	}
	vm.bindTestScheduledReuse(&job)
	if _, local := vm.Org.LocalJobTime(); local && vm.testContext == nil && job.NotBefore.After(vm.fakeNow) {
		if err := vm.enqueueTimedJob(job); err != nil {
			return Null, err
		}
	} else {
		vm.enqueueAsyncJob(job)
	}
	if vm.heapMaySample && (len(args) == 3 || len(args) == 4 && args[3].Int == 1) && vm.sampleBatchSubmission(args[0]) {
		vm.testExecutionEntry.heapScheduledBatch = true
	}
	if vm.testContext != nil && vm.testContext.StopDraining {
		// Only for a batch that a job schedules; a test sees no row of its own.
		// NATIVE apextest/testdata/conformance/test-failed-jobs/org.tsv FjbViewTest.laterLeft isTest 50.0, 62.0, 67.0, 68.0
		vm.recordAsyncJob(job, "Queued", "")
	}
	vm.recordCronTrigger(job, "WAITING")
	appendTrace(result, "apex.async.enqueue", "apex.async", map[string]any{
		"kind":      job.Kind,
		"jobId":     job.ID,
		"class":     args[0].Type,
		"name":      job.Name,
		"batchSize": batchSize,
	})
	return String(cronTriggerID(job.ID)), nil
}
func (vm *VM) hasWaitingScheduledJob(name string) bool {
	if vm.Org == nil {
		return false
	}
	for _, record := range vm.Org.Objects["CronTrigger"].Records {
		if record.System.IsDeleted || !strings.EqualFold(record.Fields["State"].String, "WAITING") {
			continue
		}
		detail, found := vm.findOrgRecord("CronJobDetail", record.Fields["CronJobDetailId"].ID)
		if found && !detail.System.IsDeleted && detail.Fields["Name"].String == name {
			return true
		}
	}
	return false
}

func (vm *VM) abortJob(args []Value) (Value, error) {
	if len(args) != 1 {
		return Null, fmt.Errorf("System.abortJob expects job Id")
	}
	if args[0].Kind == ValueNull {
		return Null, newExceptionError("System.StringException", "jobId expression cannot be 'null'")
	}
	jobID, ok := valueIDString(args[0])
	if !ok {
		return Null, fmt.Errorf("System.abortJob expects String job Id")
	}
	if vm.testContext == nil {
		if trigger, found := vm.findOrgRecord("CronTrigger", storage.ID(jobID)); found && !trigger.System.IsDeleted {
			if err := vm.incrementLimit("dmlStatements", 1); err != nil {
				return Null, err
			}
			for i, job := range vm.localAsyncJobs {
				if asyncJobIDTextEqual(cronTriggerID(job.ID), jobID) {
					vm.takeAsyncJob(&vm.localAsyncJobs, i)
					break
				}
			}
			vm.abortRecordedAsyncJob(jobID)
			return Null, nil
		}
		if vm.Org != nil {
			if stored, row, ok := storage.LookupRecordByID(vm.Org.Objects["AsyncApexJob"].Records, storage.ID(jobID)); ok && row.Fields["JobType"].String == "Queueable" && vm.Org.LocalJob(stored).Key != "" {
				vm.abortRecordedAsyncJob(jobID)
				return Null, nil
			}
		}
		if vm.asyncJobRecordStatus(jobID) != "" {
			return Null, unsupportedCallError("System.abortJob local async scheduling surface")
		}
		return Null, newExceptionError("System.StringException", "Job does not exist or is already aborted.")
	}
	for i, job := range vm.testContext.AsyncJobs {
		if !asyncJobIDTextEqual(job.ID, jobID) && !asyncJobIDTextEqual(cronTriggerID(job.ID), jobID) {
			continue
		}
		if job.Kind == "ScheduledApex" && asyncJobIDTextEqual(job.ID, jobID) {
			// NATIVE apextest/testdata/conformance/test-failed-jobs/org.tsv FjbAbortTest.textS isTest 50.0, 62.0, 67.0, 68.0
			return Null, newExceptionError("System.StringException", "You can't abort scheduled Apex jobs by calling System.abortJob with an AsyncApexJob ID. Call System.abortJob with the parent CronTrigger ID.")
		}
		detail := ""
		if job.Kind == "ScheduledApex" || job.Kind == "ScheduledBatch" {
			// Aborting a scheduled job deletes its CronTrigger: one DML statement.
			// NATIVE abortJob on a scheduled job apex_release_gates/org.tsv PjProbe67/PJ7 anonymous 62.0 63.0 67.0
			if err := vm.incrementLimit("dmlStatements", 1); err != nil {
				return Null, err
			}
			vm.updateQueuedAsyncJob(&vm.testContext.AsyncJobs[i], func(job *AsyncJob) { job.ScheduledAborted = true })
		} else {
			vm.takeAsyncJob(&vm.testContext.AsyncJobs, i)
			detail = "job " + apexIDTo18(job.ID) + " aborted"
		}
		if job.Kind != "ScheduledBatch" || vm.asyncJobRecordStatus(job.ID) != "" {
			vm.recordAsyncJob(job, "Aborted", detail)
		}
		if job.Kind == "ScheduledApex" || job.Kind == "ScheduledBatch" {
			vm.releaseScheduledCron(cronTriggerID(job.ID))
		}
		return Null, nil
	}
	if vm.asyncJobRecordStatus(jobID) != "" {
		vm.abortRecordedAsyncJob(jobID)
		return Null, nil
	}
	return Null, newExceptionError("System.StringException", "Job does not exist or is already aborted.")
}

func asyncJobIDTextEqual(left, right string) bool {
	return storage.IDsEqual(storage.ID(left), storage.ID(right))
}

// The native test helper keeps the first five jobs active;
// only the remaining mock jobs appear in the flex queue.
func (vm *VM) enqueueTestBatchJobs(args []Value) (Value, error) {
	if len(args) != 1 {
		return Null, fmt.Errorf("Test.enqueueBatchJobs expects Integer")
	}
	if err := vm.requireTestContext("Test.enqueueBatchJobs"); err != nil {
		return Null, err
	}
	if args[0].Kind == ValueNull || args[0].Kind == ValueInt && args[0].Int < 1 {
		return Null, newExceptionError("System.InvalidParameterValueException", "Number of Jobs must not be null or less than 1")
	}
	if args[0].Kind != ValueInt {
		return Null, fmt.Errorf("Test.enqueueBatchJobs expects Integer")
	}
	if args[0].Int > 105 && vm.Org != nil {
		// Five active jobs plus a flex queue of 100 (test_boundary_edges bt_enq106).
		return Null, newExceptionError("System.AsyncException", fmt.Sprintf("You've exceeded the limit of 100 jobs in the flex queue for org %s. Wait for some of your batch jobs to finish before adding more. To monitor and reorder jobs, use the Apex Flex Queue page in Setup.", vm.Org.OrgID))
	}
	ids := typedList("List<Id>")
	ids.nativeListMembership = true
	for i := int64(0); i < args[0].Int; i++ {
		id := vm.nextAsyncJobID()
		mockID := platformScalar("Id", id)
		mockID.nativeListElement = true
		ids.SetList(append(ids.Coll.GetList(), mockID))
		if i >= 5 {
			heldID := platformScalar("Id", apexIDTo18(id))
			heldID.nativeListElement = true
			vm.testContext.FlexQueueJobs = append(vm.testContext.FlexQueueJobs, heldID)
		}
	}
	return ids, nil
}

func (vm *VM) moveFlexQueueJob(callee string, args []Value) (Value, error) {
	relative := strings.HasSuffix(callee, "moveAfterJob") || strings.HasSuffix(callee, "moveBeforeJob")
	want := 1
	if relative {
		want = 2
	}
	if len(args) != want {
		return Null, fmt.Errorf("%s expects %d job Id argument(s)", callee, want)
	}
	indices := make([]int, len(args))
	for i, arg := range args {
		if arg.Kind == ValueNull {
			return Null, newExceptionError("System.NullPointerException", fmt.Sprintf("Argument %d cannot be null", i+1))
		}
		id, ok := valueIDString(arg)
		if !ok {
			return Null, fmt.Errorf("%s expects job Id", callee)
		}
		indices[i] = -1
		if vm.testContext != nil {
			for j, job := range vm.testContext.FlexQueueJobs {
				queuedID, _ := valueIDString(job)
				if asyncJobIDTextEqual(queuedID, id) {
					indices[i] = j
					break
				}
			}
		}
		if indices[i] < 0 {
			return Null, newExceptionError("System.NoSuchElementException", "Job with id "+apexIDTo18(id)+" not found in the queue")
		}
	}
	from := indices[0]
	jobs := vm.testContext.FlexQueueJobs
	to := 0
	if strings.HasSuffix(callee, "moveJobToEnd") {
		to = len(jobs) - 1
	} else if relative {
		to = indices[1]
		if from == to {
			return Bool(true), nil
		}
		if from < to {
			to--
		}
		if strings.HasSuffix(callee, "moveAfterJob") {
			to++
		}
	}
	// Keep previously returned order snapshots independent of a later move.
	moved := jobs[from]
	order := append([]Value(nil), jobs[:from]...)
	order = append(order, jobs[from+1:]...)
	order = append(order, Null)
	copy(order[to+1:], order[to:len(order)-1])
	order[to] = moved
	vm.testContext.FlexQueueJobs = order
	return Bool(true), nil
}

func (vm *VM) abortRecordedAsyncJob(jobID string) {
	if vm == nil || vm.Org == nil {
		return
	}
	vm.ensureAsyncObjects()
	asyncID := jobID
	if strings.HasPrefix(asyncID, "08e") {
		asyncID = strings.Replace(asyncID, "08e", "707", 1)
	}
	if storedID, _, found := storage.LookupRecordByID(vm.Org.Objects["AsyncApexJob"].Records, storage.ID(asyncID)); found {
		if vm.Org.LocalJob(storedID).Key != "" {
			vm.writeLocalJob(storedID, storage.LocalJob{})
		}
		vm.writeAsyncRow("AsyncApexJob", storedID, func(record *storage.Record, _ bool) bool {
			record.Fields["Status"] = storage.StringValue("Aborted")
			return true
		})
	}
	cronID := jobID
	if strings.HasPrefix(cronID, "707") {
		cronID = strings.Replace(cronID, "707", "08e", 1)
	}
	vm.releaseScheduledCron(cronID)
}

func (vm *VM) releaseScheduledCron(cronID string) {
	if vm == nil || vm.Org == nil {
		return
	}
	var detailID storage.ID
	if storedID, _, found := storage.LookupRecordByID(vm.Org.Objects["CronTrigger"].Records, storage.ID(cronID)); found {
		if job := vm.Org.PendingBatchForTrigger(storedID); job.TriggerOnly {
			vm.writeLocalJob(job.ID, storage.LocalJob{})
		}
		vm.writeAsyncRow("CronTrigger", storedID, func(record *storage.Record, _ bool) bool {
			detailID = record.Fields["CronJobDetailId"].ID
			record.Fields["State"] = storage.StringValue("Deleted")
			record.System.IsDeleted = true
			delete(record.Fields, "NextFireTime")
			return true
		})
	}
	if detailID == "" {
		return
	}
	for _, trigger := range vm.Org.Objects["CronTrigger"].Records {
		if !trigger.System.IsDeleted && storage.IDsEqual(trigger.Fields["CronJobDetailId"].ID, detailID) {
			return
		}
	}
	if storedID, _, found := storage.LookupRecordByID(vm.Org.Objects["CronJobDetail"].Records, detailID); found {
		vm.writeAsyncRow("CronJobDetail", storedID, func(record *storage.Record, _ bool) bool {
			if record.System.IsDeleted {
				return false
			}
			record.System.IsDeleted = true
			return true
		})
	}
}
func (vm *VM) asyncJobRecordStatus(jobID string) string {
	if vm.Org == nil {
		return ""
	}
	vm.ensureAsyncObjects()
	if strings.HasPrefix(jobID, "08e") {
		jobID = strings.Replace(jobID, "08e", "707", 1)
	}
	object := vm.Org.Objects["AsyncApexJob"]
	_, record, ok := storage.LookupRecordByID(object.Records, storage.ID(jobID))
	if !ok {
		return ""
	}
	if status, ok := record.GetField("Status"); ok && status.Kind == storage.ValueString {
		return status.String
	}
	return ""
}
func (vm *VM) drainTestAsync(result *Result) error {
	if vm.testContext == nil {
		return nil
	}
	startIndex := vm.testContext.AsyncStartIndex
	if startIndex < 0 {
		startIndex = 0
	}
	if startIndex > len(vm.testContext.AsyncJobs) {
		startIndex = len(vm.testContext.AsyncJobs)
	}
	return vm.drainAsyncJobsFrom(result, &vm.testContext.AsyncJobs, startIndex, &vm.testContext.Draining, &vm.testContext.ChainEnqueued, false, asyncPersistence{}, drainUnbounded)
}
func (vm *VM) drainTestEventPublishes(result *Result) error {
	if vm.testContext == nil {
		return nil
	}
	for len(vm.testContext.EventPublishes) > 0 {
		publish := vm.testContext.EventPublishes[0]
		vm.testContext.EventPublishes = vm.testContext.EventPublishes[1:]
		if err := vm.runPublishCallback(publish, result); err != nil {
			return err
		}
	}
	return nil
}

// NATIVE single_topic_callbacks/org.tsv. An explicit delivery runs
// callbacks for delivered UUIDs once. A retry may leave later groups queued.
func (vm *VM) deliverTestPublishCallbacks(records []storage.Record, result *Result) error {
	ctx := vm.testContext
	if len(ctx.EventPublishes) == 0 {
		return nil
	}
	delivered := make(map[string]bool, len(records))
	for _, record := range records {
		if uuid := record.Fields["EventUuid"].String; uuid != "" {
			delivered[uuid] = true
		}
	}
	for i := 0; i < len(ctx.EventPublishes); {
		publish := ctx.EventPublishes[i]
		var ready []string
		if !publish.Fail {
			for _, uuid := range publish.EventUUIDs {
				if delivered[uuid] {
					ready = append(ready, uuid)
				}
			}
		}
		if len(ready) == 0 {
			i++
			continue
		}
		if len(ready) == len(publish.EventUUIDs) {
			ctx.EventPublishes = slices.Delete(ctx.EventPublishes, i, i+1)
		} else {
			ctx.EventPublishes[i].EventUUIDs = slices.DeleteFunc(publish.EventUUIDs, func(uuid string) bool { return delivered[uuid] })
			i++
		}
		publish.EventUUIDs = ready
		if err := vm.runPublishCallback(publish, result); err != nil {
			return err
		}
	}
	return nil
}

func (vm *VM) runPublishCallback(publish eventPublishCallback, result *Result) error {
	methodName := "onSuccess"
	resultType := "eventbus.SuccessResult"
	if publish.Fail {
		methodName = "onFailure"
		resultType = "eventbus.FailureResult"
	}
	callbackResult := Object(resultType)
	uuidValues := make([]Value, 0, len(publish.EventUUIDs))
	for _, uuid := range publish.EventUUIDs {
		uuidValues = append(uuidValues, String(uuid))
	}
	callbackResult.Fields["eventUuids"] = List(uuidValues...)
	method, ok, ambiguous := vm.resolveInstanceMethodForArgs(publish.Callback.Type, methodName, []Value{callbackResult})
	if ambiguous {
		return vm.ambiguousOverloadError(publish.Callback.Type+"."+methodName, []Value{callbackResult})
	}
	if !ok && vm.testContext == nil {
		// A publisher may implement only one of the two interfaces.
		return nil
	}
	if !ok {
		return fmt.Errorf("event publish callback %s has no %s method", publish.Callback.Type, methodName)
	}
	if _, err := vm.callEventPublishEntry(method, publish.Callback, []Value{callbackResult}, result, publish.Fail); err != nil {
		return err
	}
	return nil
}

func (vm *VM) callEventPublishEntry(method Method, receiver Value, args []Value, result *Result, failure bool) (Value, error) {
	call := func() (Value, error) { return vm.callAsyncEntry(method, receiver, args, result, false) }
	// E rows capture omitted-sharing success callbacks. Their user is
	// AutomatedProcess, including in explicit with-sharing helpers. Failure
	// callbacks and declared sharing retain their unprobed existing path.
	// Extending the API62/67 observations to other APIs is a generalization.
	if failure || vm.testContext == nil {
		return call()
	}
	mode := strings.TrimSpace(method.SharingMode)
	if !method.SourceContextBound {
		// Ordinary callback methods use the class registry. Inspect declarations,
		// not classSharingMode's API67 effective secure-default "with sharing".
		mode = ""
		seen := map[string]bool{}
		for name := method.ClassName; strings.TrimSpace(name) != "" && !seen[strings.ToLower(name)]; {
			seen[strings.ToLower(name)] = true
			class, ok := vm.lookupClass(name)
			if !ok {
				return call()
			}
			for _, declaration := range []string{"with sharing", "without sharing", "inherited sharing"} {
				if methodHasModifier(class.Modifiers, declaration) {
					return call()
				}
			}
			name = vm.resolvedSuperClassName(class)
		}
	}
	if mode != "" {
		return call()
	}
	user := vm.automatedProcessUser()
	if user.Kind == "" {
		return call()
	}
	previousUser, previousReadUser := vm.testContext.CurrentUser, vm.eventPublishReadUserID
	vm.testContext.CurrentUser = user
	vm.eventPublishReadUserID = vm.currentUserID()
	defer func() {
		vm.testContext.CurrentUser = previousUser
		vm.eventPublishReadUserID = previousReadUser
	}()
	return call()
}

func (vm *VM) drainTestPlatformEvents(result *Result) error {
	if vm.testContext == nil {
		return nil
	}
	if err := vm.drainChangeDataCapture(result, false); err != nil {
		return err
	}
	if pending := vm.testContext.FlowPublishedEvents; len(pending) > 0 {
		vm.testContext.FlowPublishedEvents = nil
		vm.testContext.PlatformEvents = append(vm.testContext.PlatformEvents, pending...)
	}
	return vm.drainTestPlatformEventsFrom(result, 0, false)
}
func (vm *VM) drainTestPlatformEventsFrom(result *Result, startIndex int, stopTimeDelivery bool) error {
	if vm.testContext == nil {
		return nil
	}
	if startIndex < 0 {
		startIndex = 0
	}
	if startIndex > len(vm.testContext.PlatformEvents) {
		startIndex = len(vm.testContext.PlatformEvents)
	}
	for len(vm.testContext.PlatformEvents) > startIndex {
		records := append([]storage.Record(nil), vm.testContext.PlatformEvents[startIndex:]...)
		vm.testContext.PlatformEvents = vm.testContext.PlatformEvents[:startIndex]
		grouped := make(map[string][]storage.Record)
		order := make([]string, 0)
		for _, record := range records {
			if _, ok := grouped[record.Object]; !ok {
				order = append(order, record.Object)
			}
			grouped[record.Object] = append(grouped[record.Object], record)
		}
		for groupIndex, objectName := range order {
			preserveLaterGroups := func() {
				for _, later := range order[groupIndex+1:] {
					vm.testContext.PlatformEvents = append(vm.testContext.PlatformEvents, grouped[later]...)
				}
			}
			wasStopTime := vm.testContext.StopTimeEventDelivery
			vm.testContext.StopTimeEventDelivery = stopTimeDelivery
			err := vm.deliverPlatformEventGroup(grouped[objectName], result, stopTimeDelivery)
			vm.testContext.StopTimeEventDelivery = wasStopTime
			if err != nil {
				if vm.requeueEventBusRetry(err) {
					preserveLaterGroups()
					return nil
				}
				return err
			}
			if !stopTimeDelivery {
				if err := vm.deliverTestPublishCallbacks(grouped[objectName], result); err != nil {
					preserveLaterGroups()
					return err
				}
			}
		}
	}
	return nil
}

// deliverPlatformEventGroup runs the subscribers of one event object. Native
// batch_event_async throw_* rows (API 62/67): an ordinary exception thrown by
// a platform event or change event trigger fails neither Test.stopTest() nor an
// explicit Test.getEventBus().deliver(), keeps the trigger's earlier writes and
// is not redelivered. Retryable exceptions, checkpoints and VM errors keep their
// own paths.
func (vm *VM) deliverPlatformEventGroup(records []storage.Record, result *Result, stopTimeDelivery bool) error {
	var err error
	if stopTimeDelivery {
		wasDraining := vm.testContext.Draining
		vm.testContext.Draining = true
		// Native named tests at APIs 62/67/68 retain test statics in
		// subscribers, including writes visible after stopTest returns.
		err = func() error {
			restoreCreations := vm.beginRecordCreationTransaction()
			defer restoreCreations()
			return vm.deliverPlatformEventSubscribers(records, result, false)
		}()
		vm.testContext.Draining = wasDraining
	} else {
		err = vm.deliverPlatformEventSubscribers(records, result, true)
	}
	if err == nil {
		return nil
	}
	var subscriber *eventBusTriggerRetryError
	if errors.As(err, &subscriber) {
		if !subscriber.handled && consumedSubscriberException(subscriber.cause) {
			return nil
		}
		return err
	}
	// The standard error event's trigger is consumed the same way (native rows
	// share_mdt_event_runas, API 62.0 and 67.0: an exception thrown by the
	// trigger does not reach the test).
	if len(records) > 0 && (isChangeEventObjectName(records[0].Object) || vm.replayDescribeStandardEvent(records[0].Object)) && consumedSubscriberException(err) {
		return nil
	}
	return err
}

// consumedSubscriberException reports an exception that ends an event trigger
// without reaching deliver() or Test.stopTest(): any thrown or system exception
// (k3c81d5f0e29; event_trigger_exceptions_c4 NullPointerException, DmlException
// and ListException) and a LimitException (event_trigger_exceptions_c4, 101st
// SOQL query in the trigger), at APIs 62.0 and 67.0. The trigger's earlier DML
// stays.
func consumedSubscriberException(err error) bool {
	var thrown *apexThrowError
	if errors.As(err, &thrown) {
		return true
	}
	var runtime *RuntimeError
	return errors.As(err, &runtime) && strings.EqualFold(runtime.Type, "System.LimitException")
}

func (vm *VM) requeueEventBusRetry(err error) bool {
	if vm == nil || vm.testContext == nil {
		return false
	}
	var retry *eventBusTriggerRetryError
	if !errors.As(err, &retry) {
		return false
	}
	// Attempts 0 through 9, then discard the exhausted batch.
	if retry.retryable && retry.retries >= 9 {
		return true
	}
	if retry.retryable {
		if vm.testContext.PlatformEventRetries == nil {
			vm.testContext.PlatformEventRetries = make(map[string]int)
		}
		for _, record := range retry.records {
			vm.testContext.PlatformEventRetries[recordFieldString(record, "ReplayId")] = retry.retries + 1
		}
	}
	vm.testContext.PlatformEvents = append(vm.testContext.PlatformEvents, retry.records...)
	return retry.handled
}
func (vm *VM) automatedProcessUser() Value {
	if vm == nil || vm.Org == nil {
		return Value{}
	}
	user, _ := storage.StoredAutomatedUsers(vm.Org.Objects["User"])
	if user.ID == "" {
		user = vm.eventSubscriber
	}
	if user.ID == "" {
		return Value{}
	}
	if _, named := user.GetField("Name"); !named && !user.HasExplicitNull("Name") {
		user = user.Clone()
		user.Fields["Name"] = storage.StringValue(storage.AutomatedProcessName)
	}
	return vmValueFromRecord(user)
}
func (vm *VM) drainLocalAsync(result *Result) error {
	return vm.drainAsyncJobs(result, &vm.localAsyncJobs, &vm.localAsyncDrain, &vm.localAsyncChain)
}
func (vm *VM) drainAsyncJobs(result *Result, jobs *[]AsyncJob, draining *bool, chainEnqueued *bool) error {
	return vm.drainAsyncJobsFrom(result, jobs, 0, draining, chainEnqueued, false, asyncPersistence{}, drainUnbounded)
}

type asyncJobOutcome struct {
	phaseMark             asyncMark
	savePhase             func() error
	isolated              bool
	committed             bool
	batchProjection       bool
	batchCallbackFailed   bool
	batchTransactions     bool
	finalizerTransactions bool
	rollbackFailed        bool
}

// The REST host restores its last durable org on a rejected phase. Keep the
// pending callbacks at the same boundary as the records that enqueued them.
func (vm *VM) persistAsyncPhase(outcome *asyncJobOutcome) error {
	if outcome == nil || outcome.savePhase == nil {
		return nil
	}
	if err := outcome.savePhase(); err != nil {
		vm.rollbackAsyncTo(outcome.phaseMark, vm.saveSubscriber != nil)
		return err
	}
	outcome.phaseMark = vm.asyncMark()
	return nil
}

// A committed callback's sharing changes are visible to the next transaction.
func (vm *VM) reconcileCommittedAsyncSharing(outcome *asyncJobOutcome) error {
	if outcome == nil || !outcome.committed {
		return nil
	}
	return dml.ReconcileCriteriaSharing(vm.Org)
}

var caseSharingObjects = [...]string{"Case", "CaseShare", "Group"}

type batchPhaseMark struct {
	records                  storage.IsolationMark
	independentSharingWrites uint64
}

func (vm *VM) markBatchPhase() (batchPhaseMark, bool) {
	records, enabled := vm.beginBatchChunkTransaction()
	return batchPhaseMark{records: records, independentSharingWrites: vm.isolationJournal.IndependentRecordWrites(caseSharingObjects[:]...)}, enabled
}

func (vm *VM) batchSharingNeedsReconcile(mark batchPhaseMark) bool {
	return vm.isolationJournal.HasRecordChangesSince(mark.records, caseSharingObjects[:]...) ||
		vm.isolationJournal.IndependentRecordWrites(caseSharingObjects[:]...) != mark.independentSharingWrites
}

type asyncDrainMode uint8

const (
	drainUnbounded asyncDrainMode = iota
	drainBounded
	drainBeforeCommit
)

type asyncPersistence struct {
	worker      bool
	checkpoint  func() error
	saveJob     func(AsyncJob, asyncJobOutcome) error
	saveFailure func(AsyncJob, error)
}

func (vm *VM) drainAsyncJobsFrom(result *Result, jobs *[]AsyncJob, startIndex int, draining *bool, chainEnqueued *bool, flushScheduledBatches bool, persistence asyncPersistence, mode asyncDrainMode) error {
	persistFailure := persistence.checkpoint
	if *draining {
		return nil
	}
	if startIndex < 0 {
		startIndex = 0
	}
	if startIndex > len(*jobs) {
		startIndex = len(*jobs)
	}
	*draining = true
	// A job of a test runs with the static variables of the test, and what it
	// changes stays: with Test.stopTest, after it, and at the end of the test.
	// NATIVE apextest/testdata/conformance/test-job-statics/org.tsv isTest 50.0, 62.0, 67.0, 68.0
	restoreStatics := vm.testContext == nil
	var snapshot map[string]map[string]Value
	var staticInitSnapshot map[string]staticInitState
	if restoreStatics {
		snapshot = vm.staticFieldSnapshot()
		staticInitSnapshot = copyStaticInitStateMap(vm.staticInitState)
	}
	defer func() {
		if restoreStatics {
			vm.restoreStaticFieldSnapshot(snapshot)
			vm.staticInitState = copyStaticInitStateMap(staticInitSnapshot)
		}
		*draining = false
	}()
	// In a mixed submission the caller's futures have already been committed.
	// Keep their deferred order and finish them before reporting a callback error.
	var futures []AsyncJob
	checkpointDrain := persistFailure != nil && mode == drainBounded && persistence.saveJob == nil
	if checkpointDrain {
		checkpointJobs := slices.Clone(*jobs)
		save := persistFailure
		persistFailure = func() error {
			if err := save(); err != nil {
				// The host restored the last saved org. Settle only jobs
				// registered at that checkpoint, including parked futures.
				*jobs, futures = checkpointJobs, nil
				vm.failReadyAsyncJobs(jobs, startIndex, flushScheduledBatches, err, nil)
				if failureErr := save(); failureErr != nil {
					return errors.Join(err, failureErr)
				}
				return err
			}
			vm.asyncLedger.subscriberJobs = nil
			checkpointJobs = append(checkpointJobs[:0], futures...)
			checkpointJobs = append(checkpointJobs, (*jobs)...)
			return nil
		}
	}
	grouped := mode == drainBeforeCommit || persistFailure == nil
	if persistFailure != nil && vm.testContext == nil {
		if !grouped {
			// The caller saved the submission before entering the drain.
			vm.asyncLedger.subscriberJobs = nil
		}
		*jobs = slices.DeleteFunc(*jobs, func(job AsyncJob) bool {
			if job.Kind != "Future" {
				return false
			}
			futures = append(futures, job)
			return true
		})
		defer func() {
			if len(futures) != 0 {
				*jobs = append(futures, *jobs...)
			}
		}()
	}
	const callbackBudget = 100
	maxJobs := -1
	if vm.testContext != nil {
		maxJobs = vm.drainableAsyncJobCount(*jobs, startIndex, flushScheduledBatches)
	} else if mode != drainUnbounded {
		// The host drains synchronously. A callback can keep queuing a successor
		// without an Apex stack-depth limit, so bound work in this invocation.
		maxJobs = max(callbackBudget, vm.drainableAsyncJobCount(*jobs, startIndex, flushScheduledBatches))
	}
	processed := 0
	var drainErr error
	deferredPhase := false
	allowDelayedBatches := flushScheduledBatches
	// A drained callback is its own transaction: once it settles, its queue
	// and row writes are independent of every rollback point around the drain.
	// A saved Queueable that replays after a rollback stays undoable instead.
	var taken *AsyncJob
	var takenMark asyncMark
	settleTaken := func() {
		if taken == nil {
			return
		}
		if replay := taken.replayWritesOnRollback; replay == nil || !*replay {
			vm.commitAsyncSince(takenMark, asyncDurableCommit)
		}
		taken = nil
	}
	defer settleTaken()
drain:
	for {
		settleTaken()
		if len(vm.asyncLedger.subscriberJobs) != 0 {
			switch {
			case grouped:
				// Keep independently saved jobs out of the publisher's save.
				// The host drains them once that save succeeds or fails.
				*jobs = slices.DeleteFunc(*jobs, vm.isSubscriberJob)
			case checkpointDrain:
				if err := persistFailure(); err != nil {
					return err
				}
			default:
				vm.asyncLedger.subscriberJobs = nil
			}
		}
		jobIndex := vm.nextDrainableAsyncJobIndex(*jobs, startIndex, allowDelayedBatches)
		if jobIndex < 0 || processed == maxJobs {
			if jobIndex >= 0 && mode != drainUnbounded {
				budgetErr := fmt.Errorf("anonymous async drain stopped after %d callbacks", processed)
				if persistFailure == nil {
					return budgetErr
				}
				if persistence.worker {
					budgetErr = fmt.Errorf("Local job chain exceeded the limit of %d callbacks.", callbackBudget)
				} else {
					drainErr = errors.Join(drainErr, budgetErr)
				}
				vm.failReadyAsyncJobs(jobs, startIndex, allowDelayedBatches, budgetErr, persistence.saveFailure)
			}
			switch {
			case len(futures) != 0:
				*jobs = append(*jobs, futures...)
				futures = nil
				deferredPhase = true
				allowDelayedBatches = false
			case deferredPhase && flushScheduledBatches && !allowDelayedBatches:
				// Match the standalone deferred drain: due jobs run first.
				// Flush delayed batches before the host discards their payloads.
				allowDelayedBatches = true
			default:
				break drain
			}
			// Each deferred pass has the same budget as its standalone pass.
			processed = 0
			if mode != drainUnbounded {
				maxJobs = max(callbackBudget, vm.drainableAsyncJobCount(*jobs, startIndex, allowDelayedBatches))
			}
			continue
		}
		takenMark = vm.asyncMark()
		job := vm.takeAsyncJob(jobs, jobIndex)
		taken = &job
		if persistence.worker && job.QueueableDepth > callbackBudget {
			vm.recordAsyncJob(job, "Failed", fmt.Sprintf("Local job chain exceeded the limit of %d callbacks.", callbackBudget))
			continue
		}
		if err := vm.countTestAsyncCallback(job); err != nil {
			return err
		}
		vm.noteStopSchedule(job)
		processed++
		vm.asyncJobsProcessed++
		if vm.testContext == nil {
			if err := vm.ResetStatics(); err != nil {
				return err
			}
		}
		*chainEnqueued = false
		// Native test callbacks observe their scheduled job as Queued.
		if !job.ScheduledAborted && !(vm.testContext != nil && vm.testContext.Stopped && job.Kind == "ScheduledApex") {
			vm.recordStartedJob(job)
		}
		appendTrace(result, "apex.async.run", "apex.async", map[string]any{
			"kind":  job.Kind,
			"jobId": job.ID,
		})
		committed := persistFailure != nil && (!deferredPhase || persistence.saveJob != nil && (job.Kind == "Queueable" || asyncJobType(job) == "BatchApex"))
		outcome := asyncJobOutcome{committed: committed, phaseMark: vm.asyncMark()}
		if persistence.saveJob != nil {
			outcome.savePhase = persistFailure
		}
		var isolationMark storage.IsolationMark
		// A committed drain isolates every callback except Batch Apex, which
		// isolates its own phases and reports failures on the job.
		if outcome.committed && asyncJobType(job) != "BatchApex" || !outcome.committed && (vm.isolateAsyncJobFailures || deferredPhase) {
			isolationMark, outcome.isolated = vm.beginBatchChunkTransaction()
		}
		bodyMark := vm.asyncMark()
		emailsBefore, eventMark := vm.capturedEmails, vm.flowAsyncSeq
		isolated := outcome.isolated
		endStopJob := vm.beginStopJobTransaction(job)
		// A rolled-back delivery leaves later publications pending.
		if job.eventApexBatch != 0 {
			job = vm.takePlatformEventBatch(job, jobs, jobIndex)
		}
		err := vm.runAsyncJob(job, result, &outcome)
		if outcome.rollbackFailed {
			return err
		}
		if endErr := endStopJob(err != nil); endErr != nil {
			return endErr
		}
		if err != nil && !outcome.finalizerTransactions && !outcome.batchTransactions {
			// Queueables with finalizers and committed batches handle their
			// own transaction boundaries.
			if isolated {
				if rollbackErr := vm.rollbackBatchChunkTransaction(isolationMark); rollbackErr != nil {
					return rollbackErr
				}
				vm.restoreCapturedEmails(emailsBefore, eventMark)
			}
			if outcome.committed || isolated {
				// The failed callback's submissions roll back with it.
				vm.rollbackAsyncTo(bodyMark, isolated)
			}
			// A deferred future's delayed batch has consumed its cron
			// callback. Its terminal state must survive the job rollback.
			if isolated && !outcome.committed && flushScheduledBatches && job.Kind == "ScheduledBatch" {
				vm.recordCronTrigger(job, "Complete")
			}
		}
		if err != nil {
			// In a test the row stays as the job has left it: Processing after a
			// failed Queueable, Completed after a failed finalizer, and the state
			// of the callback that failed for a batch.
			keepsRow := !isolated && vm.keepsJobRows()
			if !job.ScheduledAborted && !outcome.finalizerTransactions && (!outcome.batchProjection || isolated && outcome.committed) && !keepsRow {
				detail := err.Error()
				if vm.limitCaps.nativeDefaults && (outcome.committed && job.Kind == "Queueable" || isolated && vm.testContext == nil && job.Kind == "Future") {
					var limitErr *RuntimeError
					if errors.As(err, &limitErr) && limitErr.Type == "System.LimitException" {
						// async_limit_messages records bare limit text for Queueables
						// and a first-error summary for standalone futures.
						detail = limitErr.ExceptionMessage()
						if job.Kind == "Future" {
							detail = "First error: " + detail
						}
					}
				}
				// A subscriber future with an uncaught security error exposes the
				// Apex message in ExtendedStatus after the job rolls back.
				if isolated && vm.testContext == nil && job.Kind == "Future" && job.platformEventSubscriberRoute == platformEventSubscriber &&
					batchErrorExceptionType(err) == "System.SecurityException" {
					detail = "First error: " + batchErrorMessage(err)
				}
				vm.recordAsyncJob(job, "Failed", detail)
				if err == errFinalizerSavepoint {
					vm.recordAsyncJobTotals(job, asyncTotalItems(job), 0, 0)
				}
			}
			if persistence.saveJob != nil {
				if saveErr := persistence.saveJob(job, outcome); saveErr != nil {
					return saveErr
				}
			} else if outcome.committed {
				if persistErr := persistFailure(); persistErr != nil {
					return persistErr
				}
			}
			if outcome.committed {
				// Batch Apex reports callback failures on the job. The
				// anonymous submission already succeeded.
				if outcome.batchCallbackFailed {
					continue
				}
				if job.Kind == "Future" {
					// Deferred futures are isolated from the caller: a failed
					// future is recorded and the drain continues.
					continue
				}
				switch job.Kind {
				case "Queueable", "ScheduledApex", "FlowAsyncPath", platformEventFlowJobKind, publishCallbackJobKind:
					// The submission committed independently of the callback.
					// Drain siblings before reporting the first callback error.
					if drainErr == nil && persistence.saveJob == nil {
						drainErr = err
					}
					continue
				}
			} else if isolated {
				continue
			}
			vm.settleFailedStopJob(job, jobs)
			return err
		}
		if persistence.saveJob == nil {
			if err := vm.reconcileCommittedAsyncSharing(&outcome); err != nil {
				return err
			}
		}
		switch {
		case outcome.batchProjection:
			// Batch phases already recorded their status and totals.
		case job.ScheduledAborted:
			// Running a retained callback does not resurrect its job.
		case (vm.testContext == nil || vm.testContext.Stopped) && job.Kind == "ScheduledApex" && vm.asyncJobRecordStatus(job.ID) == "Aborted":
			// A callback can abort its own trigger during stopTest.
		case job.Kind == "ScheduledApex":
			vm.recordAsyncJob(job, "Queued", "")
		default:
			vm.recordAsyncJob(job, "Completed", "")
		}
		if persistence.saveJob != nil {
			if saveErr := persistence.saveJob(job, outcome); saveErr != nil {
				return saveErr
			}
		}
	}
	if mode == drainBeforeCommit {
		// The caller saves all recorded outcomes together after the drain.
		return nil
	}
	if checkpointDrain || drainErr != nil && persistFailure != nil {
		// Save the remaining outcomes, including successful siblings of failed jobs.
		if err := persistFailure(); err != nil {
			return err
		}
	}
	return drainErr
}

// maxTestAsyncCallbacks bounds the Queueables and batch callbacks of a test. The
// start, the execute and the finish of a batch are one each; futures are free.
// NATIVE apextest/testdata/conformance/test-late-jobs/org.tsv LjeCount*Test, batchSelf* isTest 50.0, 62.0, 67.0, 68.0
const maxTestAsyncCallbacks = 400

func (vm *VM) countTestAsyncCallback(job AsyncJob) error {
	test := vm.testContext
	if test == nil || !test.StopDraining || job.Kind != "Queueable" && job.Kind != "BatchApex" {
		return nil
	}
	fault := "System.LimitException"
	if job.Kind == "BatchApex" && job.batchResume == nil && test.asyncCallbacks == maxTestAsyncCallbacks {
		fault = "System.AsyncException" // from the Database.executeBatch that submitted it
	}
	test.asyncCallbacks++
	if test.asyncCallbacks <= maxTestAsyncCallbacks {
		return nil
	}
	return &RuntimeError{Type: fault, Message: "Too many async jobs enqueued for this apex test context", Stack: vm.stackFrames()}
}

// noteStopSchedule remembers the schedules that a Test.stopTest has fired.
func (vm *VM) noteStopSchedule(job AsyncJob) {
	test := vm.testContext
	if test == nil || !test.StopDraining || test.completing || job.Kind != "ScheduledApex" {
		return
	}
	if len(test.stopSchedules) == 0 {
		test.stopScheduleMark = vm.asyncLedger.nextJob
	}
	test.stopSchedules = append(test.stopSchedules, job)
}

// beginStopJobTransaction opens the transaction of a job that Test.stopTest
// runs and returns what ends it, with its work taken back when the job failed.
// A future and a schedule each lose their own work, not that of the jobs before
// them. The events they published stay, and so do the futures of a schedule.
// Queueables, finalizers and the start, the execute and the finish of a batch
// keep everything they did before the exception.
// NATIVE apextest/testdata/conformance/test-failed-jobs/org.tsv isTest 50.0, 62.0, 67.0, 68.0
func (vm *VM) beginStopJobTransaction(job AsyncJob) func(failed bool) error {
	test := vm.testContext
	if test == nil || !test.StopDraining || job.Kind != "Future" && job.Kind != "ScheduledApex" {
		return func(bool) error { return nil }
	}
	transaction := vm.beginDMLRollbackPoint(true, false)
	submitted := vm.asyncLedger.nextJob
	return func(failed bool) error {
		if !failed || vm.Org == nil {
			vm.finishDMLRollbackPoint(transaction)
			return nil
		}
		var futures []AsyncJob
		for _, queued := range test.AsyncJobs {
			if job.Kind == "ScheduledApex" && queued.Kind == "Future" && queued.ledgerSeq > submitted {
				futures = append(futures, queued)
			}
		}
		sequences := copyOrgIDSequences(vm.Org.IDSequences)
		if err := vm.restoreDMLRollbackPoint(transaction); err != nil {
			return err
		}
		vm.applyMaxIDSequencesForJournalRollback(sequences)
		vm.clearCustomDataCache()
		for _, future := range futures {
			vm.submitAsyncJob(&test.AsyncJobs, future)
		}
		return nil
	}
}

// keepsJobRows reports a drain of a test. The AsyncApexJob rows then show what
// the last callback reached, also when it failed, and a batch keeps what its
// callback did before the exception.
// NATIVE apextest/testdata/conformance/test-failed-jobs/org.tsv isTest 50.0, 62.0, 67.0, 68.0
func (vm *VM) keepsJobRows() bool {
	return vm.testContext != nil && vm.testContext.StopDraining
}

// freshBatchStatics starts a transaction of a batch with new statics. Outside a
// test every execute and finish is a transaction of its own; only the members of a Database.Stateful job are carried over.
// NATIVE batch_stateful internal/gladecli/testdata/conformance/batch_stateful/org.tsv control,throws,replaced,dml,limit 62.0,68.0
func (vm *VM) freshBatchStatics(job AsyncJob) error {
	if vm.testContext != nil || !vm.batchRowsAllow(job) {
		return nil
	}
	return vm.ResetStatics()
}

// batchRowsAllow reports whether the class of a batch job was saved at 50.0 or
// later, where the captured rows of batch jobs apply.
func (vm *VM) batchRowsAllow(job AsyncJob) bool {
	version := ""
	if start, ok := vm.resolveInstanceMethod(job.Object.Type, "start"); ok {
		version = start.savedAPIVersion()
	}
	if version == "" && vm.Org != nil {
		version = vm.Org.APIVersion
	}
	major, ok := apexversion.Major(version)
	return !ok || major >= 50
}

// recordStartedJob marks the row of a job that begins to run. A batch of a test
// is Preparing in its start; its other callbacks find the state start has left.
func (vm *VM) recordStartedJob(job AsyncJob) {
	switch {
	case !vm.keepsJobRows() || asyncJobType(job) != "BatchApex":
		vm.recordAsyncJob(job, "Processing", "")
	case job.batchResume == nil:
		vm.recordAsyncJob(job, "Preparing", "")
		vm.recordAsyncJobTotals(job, 0, 0, 0)
	}
}

// settleFailedStopJob leaves the queue for a test that catches the exception of
// Test.stopTest. Futures leave the queue together, so a failed one takes its
// siblings with it. The schedules of a drain are one unit: a failed one takes
// back the jobs they submitted, except futures, and all of them fire again.
// NATIVE apextest/testdata/conformance/test-late-jobs/org.tsv *Caught, sched*, future* isTest 50.0, 62.0, 67.0, 68.0
func (vm *VM) settleFailedStopJob(job AsyncJob, jobs *[]AsyncJob) {
	test := vm.testContext
	if test == nil || !test.StopDraining || test.completing {
		return
	}
	for i := range *jobs {
		// The schedule of this batch did not fire, or fires no more.
		if (*jobs)[i].Kind == "ScheduledBatch" {
			vm.updateQueuedAsyncJob(&(*jobs)[i], func(job *AsyncJob) { job.afterStopDrain = false })
		}
	}
	switch job.Kind {
	case "Future":
		for i := len(*jobs) - 1; i >= max(0, test.AsyncStartIndex); i-- {
			if (*jobs)[i].Kind == "Future" && !(*jobs)[i].Deferred {
				vm.takeAsyncJob(jobs, i)
			}
		}
	case "ScheduledApex":
		at := len(*jobs)
		for i := len(*jobs) - 1; i >= max(0, test.AsyncStartIndex); i-- {
			if (*jobs)[i].Kind == "ScheduledApex" {
				at = i
			} else if (*jobs)[i].afterStopDrain && (*jobs)[i].Kind != "Future" && (*jobs)[i].ledgerSeq > test.stopScheduleMark {
				vm.takeAsyncJob(jobs, i)
				at = min(at, len(*jobs))
			}
		}
		for i, fired := range test.stopSchedules {
			if !fired.ScheduledAborted && vm.asyncJobRecordStatus(fired.ID) != "Aborted" {
				vm.insertAsyncJob(jobs, min(at+i, len(*jobs)), fired)
			}
		}
	}
	test.stopSchedules = nil
}

// The synchronous caller has no durable worker to resume these callbacks.
func (vm *VM) failReadyAsyncJobs(jobs *[]AsyncJob, startIndex int, flushScheduledBatches bool, err error, saveFailure func(AsyncJob, error)) {
	mark := vm.asyncMark()
	for i := startIndex; i < len(*jobs); {
		if !vm.asyncJobReady((*jobs)[i], flushScheduledBatches) {
			i++
			continue
		}
		job := vm.takeAsyncJob(jobs, i)
		if saveFailure != nil {
			// Do not attach a budget failure to the next deferred callback.
			saveFailure(job, err)
		} else {
			vm.recordDrainFailure(job, err)
		}
	}
	// The failure is terminal for these callbacks.
	vm.commitAsyncSince(mark, asyncDurableCommit)
}

func (vm *VM) recordDrainFailure(job AsyncJob, err error) {
	vm.recordAsyncJob(job, "Failed", err.Error())
	if job.Kind == "ScheduledBatch" || job.Kind == "ScheduledApex" {
		vm.recordCronTrigger(job, "Error")
	}
}

func (vm *VM) drainableAsyncJobCount(jobs []AsyncJob, startIndex int, flushScheduledBatches bool) int {
	if startIndex < 0 {
		startIndex = 0
	}
	if startIndex > len(jobs) {
		startIndex = len(jobs)
	}
	count := 0
	for _, job := range jobs[startIndex:] {
		if vm.asyncJobReady(job, flushScheduledBatches) {
			count++
		}
	}
	return count
}
func (vm *VM) nextDrainableAsyncJobIndex(jobs []AsyncJob, startIndex int, flushScheduledBatches bool) int {
	if startIndex < 0 {
		startIndex = 0
	}
	if startIndex > len(jobs) {
		startIndex = len(jobs)
	}
	for i := startIndex; i < len(jobs); i++ {
		if vm.asyncJobReady(jobs[i], flushScheduledBatches) {
			return i
		}
	}
	return -1
}
func (vm *VM) scheduledClassNested(job AsyncJob) bool {
	class, ok := vm.lookupClass(job.Object.Type)
	return ok && class.Nested
}

func (vm *VM) asyncJobReady(job AsyncJob, flushScheduledBatches bool) bool {
	// Future batches in a database wait in the saved queue. Flush only
	// batches left in memory by a host without a worker or already due.
	if flushScheduledBatches && vm.testContext == nil && job.Kind == "ScheduledBatch" {
		return !job.Deferred && !job.ScheduledAborted
	}
	return !job.Deferred && vm.asyncJobDue(job)
}

func (vm *VM) asyncJobDue(job AsyncJob) bool {
	if job.ScheduledAborted && !vm.activeTestScheduledReuse(job) {
		return false
	}
	if vm.testContext != nil && vm.testContext.Stopped && job.Kind == "ScheduledApex" && job.RunAtTestStop {
		return !vm.scheduledClassNested(job)
	}
	if vm.testContext != nil && vm.testContext.Stopped && vm.testContext.Draining &&
		job.Kind == "ScheduledApex" && vm.activeTestScheduledReuse(job) {
		return true
	}
	if vm.testContext != nil && vm.testContext.Stopped && job.Kind == "ScheduledApex" && vm.scheduledClassNested(job) {
		// An inner-class Schedulable does not run after stopTest, whatever its
		// cron; its rows stay queued. The check must not depend on Draining, or
		// the drain's settle test sees a job its passes never run.
		return false
	}
	if vm.testContext != nil && vm.testContext.Stopped && vm.testContext.Draining {
		// stopTest runs collected top-level schedules even in a future year.
		if job.Kind == "Queueable" || job.Kind == "ScheduledApex" {
			return true
		}
	}
	return job.NotBefore.IsZero() || !job.NotBefore.After(vm.fakeNow)
}
func (vm *VM) staticFieldSnapshot() map[string]map[string]Value {
	out := make(map[string]map[string]Value, len(vm.Classes))
	for className, class := range vm.classEntriesNoLazy() {
		fields := make(map[string]Value, len(class.StaticFields))
		for fieldName, field := range class.StaticFields {
			fields[fieldName] = field.Value
		}
		out[className] = fields
	}
	return out
}
func (vm *VM) restoreStaticFieldSnapshot(snapshot map[string]map[string]Value) {
	for className, fields := range snapshot {
		class, ok := vm.ensureMutableClass(className)
		if !ok {
			continue
		}
		for fieldName, value := range fields {
			field, ok := class.StaticFields[fieldName]
			if !ok {
				continue
			}
			field.Value = value
			class.StaticFields[fieldName] = field
		}
		vm.storeMutableClassAtAlias(className, class)
	}
	vm.invalidateStaticValueRefs()
}
func (vm *VM) asyncDrainState() (bool, bool) {
	if vm.testContext != nil {
		return vm.testContext.Draining, vm.testContext.ChainEnqueued
	}
	return vm.localAsyncDrain, vm.localAsyncChain
}
func (vm *VM) markAsyncChainEnqueued() {
	if vm.testContext != nil {
		if vm.testContext.Draining {
			vm.testContext.ChainEnqueued = true
		}
		return
	}
	if vm.localAsyncDrain {
		vm.localAsyncChain = true
	}
}
func (vm *VM) enqueueAsyncJob(job AsyncJob) {
	if vm.inEventSubscriberTrigger() {
		vm.setEventSubscriberJobContext(&job)
		vm.submitAfterStopDrain(job)
		return
	}
	vm.setEventSubscriberJobContext(&job)
	if vm.testContext != nil {
		// Native sharing_access_modes u2_06b rows (APIs 62.0-68.0): a
		// Queueable enqueued inside runAs and drained by a Test.stopTest
		// outside the block still runs as the enqueuing user.
		vm.bindTestRunAsUser(&job)
		vm.recordApexClass(vm.asyncClassName(job))
		// async_lifecycle_c14 Y8 (API 62/67) and the scheduleBatch-isTest rows
		// of async_static_callbacks, async_context_ids and async_route_twins:
		// stopTest leaves a scheduled batch pending; its payload never runs.
		if job.Kind == "ScheduledBatch" {
			job.Deferred = true
			// The schedule a job adds fires in the same drain, after the jobs.
			job.afterStopDrain = vm.testContext.StopDraining && vm.currentAsyncKind != "" && vm.currentAsyncKind != "ScheduledApex"
		}
		// Schedules run last, so stopTest runs the ones its other jobs add. A
		// schedule that a scheduled callback adds never runs.
		// NATIVE apextest/testdata/conformance/test-late-jobs/org.tsv *ToSched*, finToS*, deepToS*
		stopSchedule := vm.testContext.Stopped && job.Kind == "ScheduledApex" &&
			vm.currentAsyncKind != "" && vm.currentAsyncKind != "ScheduledApex"
		if vm.testContext.Draining && stopSchedule {
			job.RunAtTestStop = true
		}
		if vm.testContext.Draining && job.Kind != "Queueable" && job.Kind != "BatchApex" && job.Kind != "ScheduledBatch" && !stopSchedule {
			return
		}
		if vm.testContext.Draining && job.Kind == "Queueable" && !vm.canDrainQueueableJob(job) {
			job.Deferred, job.afterStopDrain = true, vm.testContext.StopDraining
		}
		if vm.testContext.Draining && job.Kind == "BatchApex" && vm.currentAsyncKind != "" {
			job.SuppressWorkerRecords = true
			// A scheduled callback submits a pending batch but stopTest does
			// not execute that descendant. Queueable-to-batch stays drainable.
			if vm.testContext.Stopped && vm.currentAsyncKind == "ScheduledApex" {
				job.Deferred, job.afterStopDrain = true, vm.testContext.StopDraining
				job.SuppressWorkerRecords = false
				job.DirectBatchSubmission = true
			}
		}
		at := len(vm.testContext.AsyncJobs)
		if vm.testContext.Draining && vm.testContext.StopDraining && job.Kind != "ScheduledApex" {
			// The jobs a job adds run before the schedules that still wait.
			for at > max(0, vm.testContext.AsyncStartIndex) && vm.testContext.AsyncJobs[at-1].Kind == "ScheduledApex" {
				at--
			}
		}
		vm.insertAsyncJob(&vm.testContext.AsyncJobs, at, job)
		return
	}
	vm.submitAsyncJob(&vm.localAsyncJobs, job)
}

// submitAfterStopDrain keeps a job that Test.stopTest accepts and does not run:
// a future of a Queueable or a scheduled callback, and every job of an event
// trigger. It runs at the end of the test, and never when the end submits it.
func (vm *VM) submitAfterStopDrain(job AsyncJob) {
	if test := vm.testContext; test != nil && test.StopDraining && !test.completing {
		if vm.inEventSubscriberTrigger() && apexversion.Before(vm.currentMethod.APIVersion, 59) {
			// Below API 59 the user who runs the test runs it (LjeAutoTest.event*).
			job.RunAsUser = Value{}
		}
		job.Deferred, job.afterStopDrain = true, true
		vm.submitAsyncJob(&test.AsyncJobs, job)
	}
}

// bindTestRunAsUser keeps the user of a System.runAs block for the jobs it
// submits, and for the jobs those submit. Below API 59 only a Queueable of the
// block itself keeps it, and only until the test ends.
// A batch that System.scheduleBatch starts later runs as that user as well.
// NATIVE apextest/testdata/conformance/test-late-jobs/org.tsv LjeUserTest, LjeChildUserTest isTest 50.0, 57.0-60.0, 62.0, 67.0, 68.0
// NATIVE apextest/testdata/conformance/release_review_rows/org.tsv RvwLateTest isTest 50.0, 58.0, 59.0, 62.0, 67.0, 68.0
func (vm *VM) bindTestRunAsUser(job *AsyncJob) {
	test := vm.testContext
	if job.RunAsUser.Kind != "" {
		return
	}
	user, inBlock := test.jobRunAsUser, false
	if test.RunAsDepth > test.PackageRunAsDepth+test.jobRunAsDepth {
		user, inBlock = test.CurrentUser, true
	}
	if user.Kind == "" {
		return
	}
	legacy := apexversion.Before(vm.currentMethod.APIVersion, 59)
	if legacy && (!inBlock || job.Kind != "Queueable") {
		return
	}
	switch job.Kind {
	case "Queueable", "Future", "BatchApex", "ScheduledBatch", "ScheduledApex":
		job.RunAsUser, job.legacyRunAs, job.keepsRunAs = user, legacy, true
	}
}

// enterRunAsJob starts a job of a System.runAs block. The code of the job reads
// and writes what the code of the block may, also when the block has closed:
// record sharing, object and field access and the errors for them. A job of the
// user who runs the test keeps the rules of the test.
// NATIVE apextest/testdata/conformance/job_sharing/org.tsv JsT, JlT isTest 50.0, 58.0, 59.0, 62.0, 67.0, 68.0
func (vm *VM) enterRunAsJob(user Value) (leave func()) {
	test := vm.testContext
	previousUser, previousDepth, raised := test.jobRunAsUser, test.jobRunAsDepth, 0
	test.jobRunAsUser = user
	if vm.userRunAsDepth() == 0 && !storage.IDsEqual(storage.ID(stringField(user, "Id")), storage.ID(stringField(vm.defaultOrgUser(), "Id"))) {
		raised = 1
	}
	test.RunAsDepth += raised
	test.jobRunAsDepth += raised
	return func() {
		test.RunAsDepth -= raised
		test.jobRunAsUser, test.jobRunAsDepth = previousUser, previousDepth
		if raised != 0 && vm.permissionDescribesStale {
			vm.expirePermissionDescribes()
		}
	}
}

func asyncOptionsInt(options Value, fieldName string) (int, bool) {
	if options.Kind != ValueObject {
		return 0, false
	}
	for name, value := range options.Fields {
		if !strings.EqualFold(name, fieldName) {
			continue
		}
		switch value.Kind {
		case ValueInt:
			return int(value.Int), true
		case ValueDecimal:
			return int(value.Decimal), true
		}
	}
	return 0, false
}
func asyncOptionsQueueableDuplicateSignature(options Value) string {
	if options.Kind != ValueObject {
		return ""
	}
	for name, value := range options.Fields {
		if strings.EqualFold(name, "duplicateSignature") {
			return queueableDuplicateSignatureText(value)
		}
	}
	return ""
}
func queueableDuplicateSignatureText(value Value) string {
	if value.Kind != ValueObject || !strings.EqualFold(value.Type, "QueueableDuplicateSignature") {
		return ""
	}
	if text, ok := value.Fields["value"]; ok {
		return scalarText(text)
	}
	return ""
}
func (vm *VM) canDrainQueueableJob(job AsyncJob) bool {
	if vm.currentAsyncKind == "BatchApex" {
		return true
	}
	// Owned API 62/67 F04/F12: a future's explicit-depth Queueable starts
	// during stopTest; the gen2q rows add the uncapped child at stopTest only.
	// Explicit test-context drains keep the uncapped child deferred.
	if vm.currentAsyncKind == "Future" {
		if job.QueueableDepth != 1 {
			return false
		}
		return job.QueueableMaxDepth >= job.QueueableDepth || (vm.testContext != nil && vm.testContext.StopDraining && job.QueueableMaxDepth >= 0)
	}
	if vm.currentAsyncKind != "Queueable" {
		return false
	}
	// A finalizer runs as Queueable work after the parent Queueable body has
	// restored its depth state. Salesforce drains its immediate child at
	// Test.stopTest even though the child has no explicit max-stack option.
	// Ordinary Queueable bodies retain a positive current depth and continue to
	// require their explicit max-stack allowance below.
	if vm.currentQueueableDepth == 0 && job.QueueableDepth == 1 {
		return true
	}
	if job.QueueableMaxDepth <= 0 {
		return false
	}
	return job.QueueableDepth > 0 && job.QueueableDepth <= job.QueueableMaxDepth
}
func (vm *VM) runAsyncJob(job AsyncJob, result *Result, outcomes ...*asyncJobOutcome) (err error) {
	// A job that a named test's Test.stopTest() drains runs as its own
	// transaction. A failure escaping it reports the job's frames only,
	// not the test frames that called stopTest.
	// NATIVE apextest/testdata/conformance/async-ordering/observations.txt
	// ao01, ao02, ao04 (APIs 62.0, 67.0).
	if vm.testExecutionEntry != nil && vm.testContext != nil && vm.testContext.StopDraining {
		callerFrames := len(vm.stackFrames())
		defer func() { markAsyncJobFrames(err, callerFrames) }()
	}
	endJobLog := vm.beginJobLog(result, job.Kind, jobLogName(job), job.RunAsUser)
	defer func() { endJobLog(err) }()
	defer vm.BeginReportTransaction()()
	restoreMixedDML := vm.beginMixedDMLTransaction()
	defer restoreMixedDML()
	// The job is its own transaction: a warm direct UserRecordAccess row of
	// the enqueuing block does not reach it (ura_direct_carry).
	previousWarmDirectAccess := vm.case174WarmDirectAccess
	vm.case174WarmDirectAccess = nil
	defer func() { vm.case174WarmDirectAccess = previousWarmDirectAccess }()
	_, err = vm.withQueueableDuplicateSignatureTransaction(func() (Value, error) {
		return Null, vm.runAsyncJobInTransaction(job, result, outcomes...)
	})
	return err
}

// markAsyncJobFrames records on a failure leaving a drained job how many of
// its innermost frames the job ran. The innermost job boundary decides.
func markAsyncJobFrames(err error, callerFrames int) {
	var fault *RuntimeError
	if !errors.As(err, &fault) || fault.asyncJobFrames != nil {
		return
	}
	count := max(len(fault.Stack)-callerFrames, 0)
	fault.asyncJobFrames = &count
}

var errFinalizerSavepoint = errors.New("Not Serializable: System.Savepoint")

func (vm *VM) runAsyncJobInTransaction(job AsyncJob, result *Result, outcomes ...*asyncJobOutcome) error {
	var outcome *asyncJobOutcome
	if len(outcomes) != 0 {
		outcome = outcomes[0]
	}
	previousRoute := vm.platformEventSubscriberRoute
	vm.platformEventSubscriberRoute = job.platformEventSubscriberRoute
	defer func() { vm.platformEventSubscriberRoute = previousRoute }()
	previousAccess := vm.requestAccess
	vm.requestAccess = previousAccess && job.requestAccess && job.Kind != platformEventFlowJobKind
	defer func() { vm.requestAccess = previousAccess }()
	runAsStopCaller := job.legacyStopTestCallerAPI != "" && job.legacyStopTestCallerAPI == vm.currentMethod.APIVersion &&
		vm.testContext != nil && vm.testContext.StopDraining && vm.testContext.RunAsDepth == 0 ||
		job.legacyRunAs && vm.testContext != nil && (vm.testContext.completing || vm.testContext.settingUp)
	if job.RunAsUser.Kind != "" && !runAsStopCaller {
		previousExecutionUser := vm.executionUser
		vm.executionUser = job.RunAsUser
		defer func() { vm.executionUser = previousExecutionUser }()
		if vm.testContext != nil {
			previousTestUser := vm.testContext.CurrentUser
			vm.testContext.CurrentUser = job.RunAsUser
			defer func() { vm.testContext.CurrentUser = previousTestUser }()
			if job.keepsRunAs {
				defer vm.enterRunAsJob(job.RunAsUser)()
			}
		}
	}
	// A job of a user other than the one who ran the test sees every assignment
	// (sharing_access_modes d3 rows; residuals.tsv A5 and A6). A job of the test
	// runner reads the grant the way the code that drains it does: hidden outside
	// a runAs block, and inside one only what the block saw when it started
	// (residuals.tsv PsrAsyncTest and the A1-A4, A7-A9 rows).
	if vm.testContext != nil {
		if runner := stringField(vm.defaultOrgUser(), "Id"); runner != "" && !storage.IDsEqual(storage.ID(runner), storage.ID(vm.currentUserID())) {
			previousAll := vm.permAssignAll
			vm.permAssignAll = true
			defer func() { vm.permAssignAll = previousAll }()
		}
	}
	switch job.Kind {
	case "FlowAsyncPath":
		return vm.runFlowAsyncPath(job, result)
	case publishCallbackJobKind:
		_, err := vm.withAsyncLimitWindow(func() (Value, error) {
			return Null, vm.runPublishCallback(*job.publishCallback, result)
		})
		return err
	case platformEventFlowJobKind:
		return vm.runPlatformEventFlowJob(job, result)
	case "Future":
		previousLimitContext := vm.futureModernOrgLimitsContext
		// The mixed test, helper and trigger rows in orglimits-versioned-keys
		// use API 67 in the enclosing test or future. Keep the older saved
		// future rule when the complete context uses the older API.
		vm.futureModernOrgLimitsContext = vm.testContext != nil && vm.testContext.StopDraining &&
			(vm.currentMethod.APIVersion == "67.0" || job.Method.APIVersion == "67.0")
		defer func() { vm.futureModernOrgLimitsContext = previousLimitContext }()
		classBytes := vm.limits.heapTestClassBytes
		_, err := vm.withAsyncLimitWindow(func() (Value, error) {
			vm.limits.heapTestClassBytes = classBytes
			return vm.withAsyncKind("Future", func() (Value, error) {
				previous := vm.futureCalloutDisabled
				vm.futureCalloutDisabled = !futureMethodAllowsCallout(job.Method)
				defer func() { vm.futureCalloutDisabled = previous }()
				return vm.callAsyncEntry(job.Method, Null, job.Args, result, false)
			})
		})
		return err
	case "Queueable":
		target, args, staticExecute, resolveErr := vm.queueableExecute(job)
		if resolveErr != nil {
			return resolveErr
		}
		previousFinalizer := vm.currentFinalizer
		vm.currentFinalizer = Value{}
		committed := outcome != nil && outcome.committed
		deferredJob := job.anonymousFutureAPI != "" && job.anonymousFutureAPI == target.APIVersion &&
			outcome != nil && outcome.isolated && !committed
		var deferred, invalidFinalizerSavepoint bool
		jobTransaction := vm.beginDMLRollbackPoint(vm.testContext == nil, false)
		// Native as04 (surf_async_options, API 62 and 67): a Queueable body that
		// does not implement Database.AllowsCallouts cannot call out.
		previousCalloutDisabled := vm.futureCalloutDisabled
		vm.futureCalloutDisabled = !vm.typeMatches(job.Object.Type, "Database.AllowsCallouts", nil)
		defer func() { vm.futureCalloutDisabled = previousCalloutDisabled }()
		classBytes := vm.limits.heapTestClassBytes
		_, err := vm.withAsyncLimitWindow(func() (Value, error) {
			vm.limits.heapTestClassBytes = classBytes
			receiver := job.Object
			if staticExecute {
				receiver = Null
			}
			value, err := vm.withQueueableJob(job, func() (Value, error) {
				return vm.callAsyncEntry(target, receiver, args, result, true)
			})
			finalizer := vm.currentFinalizer
			deferred = deferredJob && err == nil && finalizer.Kind == ValueObject && finalizer.Ref == job.Object.Ref
			if deferred && len(vm.savepointOrder) != 0 {
				// Check serialization while the body's savepoint handles are
				// still live. The async window discards them on return.
				for name, value := range finalizer.Fields {
					if value.Type != "System.Savepoint" || vm.savepointOrder[value.Fields["Id"].Text] == 0 {
						continue
					}
					if field, _, ok := vm.lookupField(finalizer.Type, name); ok && !jsonFieldIsTransient(field) {
						invalidFinalizerSavepoint = true
						break
					}
				}
			}
			return value, err
		})
		finalizer := vm.currentFinalizer
		vm.currentFinalizer = previousFinalizer
		if err != nil && jobTransaction.Open() && finalizer.Kind == ValueObject {
			// Live failures roll back the body before the Finalizer observes its
			// parent. stopTest retains its Processing state and body effects.
			if rollbackErr := vm.restoreDMLRollbackPoint(jobTransaction); rollbackErr != nil {
				if committed {
					outcome.rollbackFailed = true
					return rollbackErr
				}
				err = rollbackErr
			}
			vm.recordAsyncJob(job, "Failed", err.Error())
		} else {
			if err == nil && job.replayWritesOnRollback != nil && jobTransaction.Open() {
				*job.replayWritesOnRollback = jobTransaction.HasRecordChanges()
			}
			vm.finishDMLRollbackPoint(jobTransaction)
		}
		if finalizer.Kind == ValueObject {
			if invalidFinalizerSavepoint {
				return errFinalizerSavepoint
			}
			if err == nil {
				if err := vm.reconcileCommittedAsyncSharing(outcome); err != nil {
					return err
				}
				vm.recordAsyncJob(job, "Completed", "")
			}
			if saveErr := vm.persistAsyncPhase(outcome); saveErr != nil {
				return saveErr
			}
			// Native fn01 (surf_async_options, API 62 and 67): a Finalizer may call
			// out even when its parent Queueable lacks Database.AllowsCallouts.
			vm.futureCalloutDisabled = previousCalloutDisabled
			separateFinalizer := committed || deferred
			finalizerTransaction := vm.beginDMLRollbackPoint(separateFinalizer, false)
			finalizerErr := vm.runQueueableFinalizer(finalizer, job, result, err)
			if separateFinalizer {
				// The finalizer has its own transaction, regardless of the
				// result of the Queueable body.
				if finalizerErr != nil {
					if deferred {
						// A deferred callback reserves its IDs even on rollback.
						defer vm.applyMaxIDSequencesForJournalRollback(copyOrgIDSequences(vm.Org.IDSequences))
					}
					if rollbackErr := vm.restoreDMLRollbackPoint(finalizerTransaction); rollbackErr != nil {
						outcome.rollbackFailed = true
						return rollbackErr
					}
				} else {
					vm.finishDMLRollbackPoint(finalizerTransaction)
				}
				outcome.finalizerTransactions = true
			}
			if err == nil || finalizerErr != nil && vm.testContext != nil {
				// NATIVE apextest/testdata/conformance/test-late-jobs/org.tsv finTell*, finRetry*
				err = finalizerErr
			}
		}
		return err
	case "BatchApex":
		_, err := vm.withAsyncKind("BatchApex", func() (Value, error) {
			return Null, vm.runBatchJob(job, result, outcome)
		})
		return err
	case "ScheduledBatch":
		_, err := vm.withAsyncKind("BatchApex", func() (Value, error) {
			return Null, vm.runBatchJob(job, result, outcome)
		})
		// stopTest leaves the scheduled batch's cron WAITING.
		testStop := vm.testContext != nil && vm.testContext.Stopped && vm.testContext.Draining
		if !testStop && !job.fromLocalStore {
			vm.recordCronTrigger(job, "Complete")
		}
		return err
	case "ScheduledApex":
		target, args, resolveErr := vm.scheduledExecute(job)
		if resolveErr != nil {
			return resolveErr
		}
		_, err := vm.withSynchronousLimitWindow(func() (Value, error) {
			return vm.withAsyncKind("ScheduledApex", func() (Value, error) {
				return vm.callAsyncEntry(target, job.Object, args, result, false)
			})
		})
		// The synchronous test callback leaves its cron row WAITING.
		testStop := vm.testContext != nil && vm.testContext.Stopped && vm.testContext.Draining
		if job.ScheduledReusedBy == "" && !testStop && !job.fromLocalStore {
			vm.recordCronTrigger(job, "Complete")
		}
		return err
	default:
		return fmt.Errorf("unsupported async job kind %s", job.Kind)
	}
}

func (vm *VM) queueableExecute(job AsyncJob) (Method, []Value, bool, error) {
	args := []Value{asyncContext("QueueableContext", job.ID)}
	target, ok, ambiguous := vm.resolveInstanceMethodForArgs(job.Object.Type, "execute", args)
	if !ok && !ambiguous {
		args = nil
		target, ok, ambiguous = vm.resolveInstanceMethodForArgs(job.Object.Type, "execute", nil)
	}
	staticTarget := Method{}
	staticExecute := false
	if !ok && !ambiguous {
		args = []Value{asyncContext("QueueableContext", job.ID)}
		staticTarget, ok, ambiguous = vm.resolveStaticMethodForArgs(job.Object.Type, "execute", args)
		staticExecute = ok
	}
	if !ok && !ambiguous {
		args = nil
		staticTarget, ok, ambiguous = vm.resolveStaticMethodForArgs(job.Object.Type, "execute", nil)
		staticExecute = ok
	}
	if ambiguous {
		return Method{}, nil, false, fmt.Errorf("async job %s execute method is ambiguous", job.Object.Type)
	}
	if !ok {
		return Method{}, nil, false, fmt.Errorf("async job %s has no execute method", job.Object.Type)
	}
	if staticExecute {
		target = staticTarget
	}
	if len(target.Params) == 0 {
		args = nil
	}
	return target, args, staticExecute, nil
}

func (vm *VM) scheduledExecute(job AsyncJob) (Method, []Value, error) {
	contextJobID := job.ID
	if job.ScheduledReusedBy != "" {
		contextJobID = job.ScheduledReusedBy
	}
	args := []Value{schedulableContext(contextJobID)}
	target, ok, ambiguous := vm.resolveAsyncCallbackForArgs(job.Object.Type, "execute", args)
	if ambiguous {
		return Method{}, nil, vm.ambiguousOverloadError(job.Object.Type+".execute", args)
	}
	if !ok {
		target, ok, ambiguous = vm.resolveAsyncCallbackForArgs(job.Object.Type, "execute", nil)
		if ambiguous {
			return Method{}, nil, vm.ambiguousOverloadError(job.Object.Type+".execute", nil)
		}
	}
	if !ok {
		return Method{}, nil, fmt.Errorf("scheduled job %s has no execute method", job.Object.Type)
	}
	if len(target.Params) == 0 {
		args = nil
	}
	return target, args, nil
}

// Async interfaces accept static callbacks as well as instance callbacks.
func (vm *VM) resolveAsyncCallbackForArgs(typeName, method string, args []Value) (Method, bool, bool) {
	target, ok, ambiguous := vm.resolveInstanceMethodForArgs(typeName, method, args)
	if ok || ambiguous {
		return target, ok, ambiguous
	}
	return vm.resolveStaticMethodForArgs(typeName, method, args)
}

// A delivered callback owns its context and boxed job ID until execute returns,
// even if Apex clears both bindings (source_boundary/heap/queueable_context).
type queueableHeapRoots struct {
	context, jobID uint64
}

func (roots queueableHeapRoots) visit(seen *heapVisitSet) {
	if roots.context != 0 {
		seen.visitRef(roots.context, heapObjectBit)
		seen.visitRef(roots.jobID, heapObjectBit)
	}
}

// callbackContextRoots finds a BatchableContext or SchedulableContext and its
// job id, which the platform holds outside the callback's own values.
func callbackContextRoots(context Value) queueableHeapRoots {
	for _, field := range [...]string{"JobId", "TriggerId"} {
		if id := context.Fields[field]; id.Ref != 0 {
			return queueableHeapRoots{context: context.Ref, jobID: id.Ref}
		}
	}
	return queueableHeapRoots{}
}

// Override only the callback's caller frame; helpers retain normal dispatch.
func (vm *VM) callAsyncEntry(method Method, receiver Value, args []Value, result *Result, queueable bool) (Value, error) {
	if method.IsStatic {
		receiver = Null
	}
	sharing := ""
	mode := strings.ToLower(strings.TrimSpace(method.SharingMode))
	if !method.SourceContextBound {
		mode, _ = vm.classSharingMode(method.ClassName)
	}
	if vm.limitCaps.nativeDefaults && queueable && len(args) == 1 && args[0].Fields["JobId"].Ref != 0 {
		previous := vm.heapQueueableRoots
		vm.heapQueueableRoots = queueableHeapRoots{context: args[0].Ref, jobID: args[0].Fields["JobId"].Ref}
		vm.heapFrameTotal += savedQueueableContextSize
		defer func() {
			vm.heapQueueableRoots = previous
			vm.heapFrameTotal -= savedQueueableContextSize
		}()
	}
	entry := vm.testExecutionEntry
	instanceQueueable := queueable && len(args) == 1 && receiver.Kind == ValueObject
	context := 0
	if entry != nil && entry.heapClass != "" && receiver.Kind == ValueObject {
		switch vm.currentAsyncKind {
		case "BatchApex":
			context = vm.savedBatch.context
			if vm.savedBatch.scheduling != 0 && !vm.inBatchFinish {
				vm.heapSampleFrames += vm.savedBatch.scheduling
				defer func(n int) { vm.heapSampleFrames -= n }(vm.savedBatch.scheduling)
			}
		case "ScheduledApex":
			context = savedSchedulableContextSize
		}
	}
	if context != 0 {
		previous := vm.heapQueueableRoots
		vm.heapQueueableRoots = queueableHeapRoots{}
		if len(args) != 0 {
			vm.heapQueueableRoots = callbackContextRoots(args[0])
		}
		vm.heapFrameTotal += context
		defer func() {
			vm.heapQueueableRoots = previous
			vm.heapFrameTotal -= context
		}()
	}
	if entry != nil && entry.heapClass != "" && (vm.currentAsyncKind == "Future" || instanceQueueable || context != 0) {
		h := &savedAsyncHeap{values: args, depth: len(vm.callStack) + 1}
		if queueable || context != 0 {
			h.header = heapHandleSize + heapSlotSize*len(receiver.Fields)
			if queueable && vm.heapQueueableRoots.context == 0 {
				// Legacy callbacks without a bound context use the suspended estimate.
				h.header += savedQueueableContextSize
			}
			h.values = make([]Value, 0, len(receiver.Fields))
			for _, v := range receiver.Fields {
				h.values = append(h.values, v)
			}
		}
		previous := entry.asyncHeap
		entry.asyncHeap = h
		defer func() { entry.asyncHeap = previous }()
	} else if entry != nil && entry.heapBase > 0 && vm.testContext != nil && vm.testContext.StopDraining && (vm.currentAsyncKind == "Future" || instanceQueueable) {
		// A Future or Queueable drained by stopTest retains the Test runtime's
		// 118-byte allocation. A suspended Queueable also retains its context
		// and receiver field slots while the called helper owns the arguments.
		vm.limits.heapTestClassBytes += savedTestLibrarySize
		vm.limits.heapAsyncEntryDepth = len(vm.callStack) + 1
		if instanceQueueable {
			vm.limits.heapSuspendedQueueBytes = heapHandleSize + heapSlotSize*len(receiver.Fields)
			if vm.heapQueueableRoots.context == 0 {
				vm.limits.heapSuspendedQueueBytes += savedQueueableContextSize
			}
		}
	}
	inheritedTestEntry := mode == "inherited sharing" && entry != nil &&
		strings.EqualFold(vm.currentClass, entry.className) && len(vm.callStack) == entry.depth &&
		vm.currentMethod.SourceContextBound && strings.TrimSpace(vm.currentMethod.SharingMode) == ""
	if mode == "" || inheritedTestEntry {
		sharing = "without sharing"
	}
	// Native sharing_access_modes d3_b_Inh and d3_f_Inh rows (APIs 62.0-68.0):
	// an inherited-sharing Batchable or @future entered from the test method
	// runs without sharing, as a Queueable does, at every API.
	if inheritedTestEntry && !queueable && apexversion.Enabled(vm.currentMethod.APIVersion, apexversion.SecureDefaults) &&
		vm.currentAsyncKind != "Future" && vm.currentAsyncKind != "BatchApex" {
		sharing = "with sharing"
	}
	if vm.testContext != nil && vm.testContext.StopDraining && vm.userRunAsDepth() > 0 {
		// An inherited-sharing job has no caller to inherit from: Test.stopTest
		// runs it without sharing, whatever the classes that submitted it or
		// called stopTest declare, and the end of the test runs it with sharing.
		// NATIVE apextest/testdata/conformance/job_sharing/org.tsv JkT isTest 50.0, 59.0, 62.0, 67.0, 68.0
		if mode == "inherited sharing" {
			sharing = "without sharing"
			if vm.testContext.completing {
				sharing = "with sharing"
			}
		}
		// Like a runAs block, a job does not see the grant of a permission set
		// that it assigns itself (job_sharing/org.tsv JlT stdP).
		if vm.permAssignAll {
			vm.permAssignAll = false
			restoreFrame := vm.beginRunAsPermissionFrame("")
			defer func() {
				restoreFrame()
				vm.permAssignAll = true
			}()
		}
	}
	if vm.testContext == nil && receiver.Kind == ValueObject && (queueable || vm.currentAsyncKind == "BatchApex") {
		if err := vm.rehashJobKeys(receiver); err != nil {
			return Null, err
		}
	}
	return vm.callMethodWithReceiver(method, receiver, args, result, sharing)
}

func (vm *VM) withQueueableDuplicateSignatureTransaction(run func() (Value, error)) (Value, error) {
	previous := vm.queueableDuplicateSignatures
	vm.queueableDuplicateSignatures = make(map[string]string)
	defer func() {
		vm.queueableDuplicateSignatures = previous
	}()
	return run()
}
func (vm *VM) runQueueableFinalizer(finalizer Value, job AsyncJob, result *Result, parentErr error) error {
	endJobLog := vm.beginJobLog(result, "Finalizer", finalizer.Type, Null)
	err := vm.executeQueueableFinalizer(finalizer, job, result, parentErr)
	endJobLog(err)
	return err
}

func (vm *VM) executeQueueableFinalizer(finalizer Value, job AsyncJob, result *Result, parentErr error) error {
	// stopTest shares mixed-DML state and the first locale describe with the
	// Queueable. A live finalizer starts its own transaction.
	if vm.testContext == nil {
		defer vm.beginUserLocaleDescribeTransaction()()
		defer vm.beginDescribeLists()()
		restoreMixedDML := vm.beginMixedDMLTransaction()
		defer restoreMixedDML()
	}
	restoreCreations := vm.beginRecordCreationTransaction()
	defer restoreCreations()
	args := []Value{finalizerContext(job.ID, parentErr)}
	target, ok, ambiguous := vm.resolveInstanceMethodForArgs(finalizer.Type, "execute", args)
	if ambiguous {
		return fmt.Errorf("async finalizer %s execute method is ambiguous", finalizer.Type)
	}
	if !ok {
		return fmt.Errorf("async finalizer %s has no execute method", finalizer.Type)
	}
	if len(target.Params) == 0 {
		args = nil
	}
	syncQueries, syncCPUTimeMS := vm.limitCaps.Queries, vm.limitCaps.CPUTimeMS
	_, err := vm.withAsyncLimitWindow(func() (Value, error) {
		if vm.limitCaps.nativeDefaults {
			// async_limit_messages a_fgetters_fin: a finalizer keeps the
			// synchronous query and CPU caps with the asynchronous heap.
			vm.limitCaps.Queries, vm.limitCaps.CPUTimeMS = syncQueries, syncCPUTimeMS
		}
		// Access rules ask too, whatever the limit profile.
		previousFinalizer := vm.inFinalizer
		vm.inFinalizer = true
		defer func() { vm.inFinalizer = previousFinalizer }()
		return vm.withQueueableDelay(job, func() (Value, error) {
			return vm.withAsyncKind("Queueable", func() (Value, error) {
				// B44X01Z/02Z/05Z: omitted finalizers enter with sharing at API
				// 62/67 even when the Queueable parent runs without sharing. Keep
				// declared sharing on its existing path; those shapes are unprobed.
				// Applying the omitted-entry rule at other APIs is a generalization.
				mode := strings.ToLower(strings.TrimSpace(target.SharingMode))
				if !target.SourceContextBound {
					mode, _ = vm.classSharingMode(target.ClassName)
				}
				// Native sharing_access_modes d3_fin_Inh rows (APIs 62.0-68.0): an
				// inherited-sharing finalizer run by Test.stopTest enters with
				// sharing too. That holds for a stopTest inside the runAs block;
				// after the block a finalizer enters as other jobs do
				// (job_sharing/org.tsv JmT, Z).
				outsideBlock := vm.testContext != nil && vm.testContext.jobRunAsDepth > 0
				if !outsideBlock && (mode == "" || mode == "inherited sharing" && vm.testContext != nil) {
					return vm.callMethodWithReceiver(target, finalizer, args, result, "with sharing")
				}
				return vm.callAsyncEntry(target, finalizer, args, result, false)
			})
		})
	})
	return err
}
func (vm *VM) withAsyncKind(kind string, run func() (Value, error)) (Value, error) {
	previous, previousDepth := vm.currentAsyncKind, vm.asyncEntryDepth
	vm.currentAsyncKind, vm.asyncEntryDepth = kind, len(vm.callStack)
	defer func() {
		vm.currentAsyncKind, vm.asyncEntryDepth = previous, previousDepth
	}()
	return run()
}
func (vm *VM) withQueueableJob(job AsyncJob, run func() (Value, error)) (Value, error) {
	previousKind, previousEntryDepth := vm.currentAsyncKind, vm.asyncEntryDepth
	previousDepth := vm.currentQueueableDepth
	previousMaxDepth := vm.currentQueueableMaxDepth
	vm.currentAsyncKind, vm.asyncEntryDepth = "Queueable", len(vm.callStack)
	vm.currentQueueableDepth = job.QueueableDepth
	if vm.currentQueueableDepth <= 0 {
		vm.currentQueueableDepth = 1
	}
	vm.currentQueueableMaxDepth = job.QueueableMaxDepth
	defer func() {
		vm.currentAsyncKind, vm.asyncEntryDepth = previousKind, previousEntryDepth
		vm.currentQueueableDepth = previousDepth
		vm.currentQueueableMaxDepth = previousMaxDepth
	}()
	return vm.withQueueableDelay(job, run)
}

// Native source62/67 observations retain a nullable submission delay in both
// the Queueable body and its finalizer. Scope only delay here: finalizers keep
// their separate stack-depth and public async-predicate behavior.
func (vm *VM) withQueueableDelay(job AsyncJob, run func() (Value, error)) (Value, error) {
	previousDelay, previousSet := vm.currentQueueableDelay, vm.currentQueueableDelaySet
	vm.currentQueueableDelay, vm.currentQueueableDelaySet = job.QueueableDelayMinutes, job.QueueableDelaySet
	defer func() {
		vm.currentQueueableDelay, vm.currentQueueableDelaySet = previousDelay, previousSet
	}()
	return run()
}
func (vm *VM) isAsyncKind(callee string) bool {
	switch callee {
	case "System.isBatch":
		return vm.currentAsyncKind == "BatchApex"
	case "System.isFuture":
		return vm.currentAsyncKind == "Future"
	case "System.isQueueable":
		// Finalizers reuse the Queueable bookkeeping kind at depth zero, but
		// native source62/66/67 reports this predicate only for the body.
		return vm.currentAsyncKind == "Queueable" && vm.currentQueueableDepth > 0
	case "System.isScheduled":
		return vm.currentAsyncKind == "ScheduledApex"
	default:
		return false
	}
}
func (vm *VM) runBatchJob(job AsyncJob, result *Result, outcomes ...*asyncJobOutcome) error {
	var outcome *asyncJobOutcome
	if len(outcomes) != 0 {
		outcome = outcomes[0]
	}
	committed := outcome != nil && outcome.committed
	if committed {
		outcome.batchTransactions = true
	}
	rollbackPhase := func(rollback func() error) error {
		err := rollback()
		if err != nil && committed {
			outcome.rollbackFailed = true
		}
		return err
	}
	if vm.limitCaps.nativeDefaults {
		previous := vm.limitCaps.batchCalloutsDisabled
		vm.limitCaps.batchCalloutsDisabled = !vm.batchAllowsCallouts(job.Object.Type)
		defer func() { vm.limitCaps.batchCalloutsDisabled = previous }()
	}
	var scope []Value
	projectNative := vm.capturedBatchFaultJob(job)
	parentStackDepth := len(vm.callStack)
	markProjection := func() {
		if outcome != nil {
			outcome.batchProjection = true
		}
	}
	callbackFailure := func(err error) error {
		if outcome != nil {
			outcome.batchCallbackFailed = true
		}
		return err
	}
	stateful := vm.isStatefulBatchObject(job.Object)
	// The failed-job rows cover 62.0 and 68.0; below 50.0 a committed failure
	// keeps the answer of v0.5.4.
	failureRows := committed && vm.batchRowsAllow(job)
	baseObject := cloneValueDetachedPreserveRefs(job.Object)
	statefulObject := cloneValueDetachedPreserveRefs(job.Object)
	previousHeap := vm.savedBatch
	vm.savedBatch = vm.savedBatchContext(job, stateful)
	defer func() { vm.savedBatch = previousHeap }()
	itemType := ""
	if vm.requiresDatabaseBatchableContract(job.Object) {
		itemType = vm.databaseBatchableItemType(job.Object)
		if err := vm.validateDatabaseBatchableContract(job.Object.Type, itemType); err != nil {
			return err
		}
	}
	locatorStart := false
	var workerIDs []string
	resume := job.batchResume
	if resume != nil {
		scope = resume.scope
		workerIDs = resume.workerIDs
		locatorStart = resume.locatorStart
		statefulObject = resume.statefulObject
	}
	if start, ok := vm.resolveInstanceMethod(job.Object.Type, "start"); ok && resume == nil {
		var rollbackStart func() error
		if committed {
			rollbackStart, _ = vm.beginBatchPhaseTransaction(true)
		}
		receiver := batchTransactionReceiver(baseObject, stateful, &statefulObject)
		value, err := vm.withAsyncLimitWindow(func() (Value, error) {
			restoreMixedDML := vm.beginMixedDMLTransaction()
			defer restoreMixedDML()
			return vm.callAsyncEntry(start, receiver, batchArgs(start, "Database.BatchableContext", job.ID), result, false)
		})
		if err != nil {
			if committed {
				if rollbackErr := rollbackPhase(rollbackStart); rollbackErr != nil {
					return rollbackErr
				}
			}
			if vm.keepsJobRows() {
				if projectNative && vm.capturedBatchFaultException(job, "START", err) {
					err = projectBatchFaultExceptionStack(err, parentStackDepth)
				}
				markProjection()
				if eventErr := vm.emitBatchApexErrorEvent(job, nil, 0, "START", err, result); eventErr != nil {
					return eventErr
				}
				return err
			}
			if projectNative && vm.capturedBatchFaultException(job, "START", err) {
				err = projectBatchFaultExceptionStack(err, parentStackDepth)
				if vm.testContext != nil {
					vm.recordAsyncJob(job, "Preparing", "")
					vm.recordAsyncJobTotals(job, 0, 0, 0)
				} else {
					vm.recordAsyncJob(job, "Failed", err.Error())
					vm.recordAsyncJobTotals(job, 0, 1, 1)
				}
				if eventErr := vm.emitBatchApexErrorEvent(job, nil, 0, "START", err, result, batchErrorEventNative); eventErr != nil {
					return eventErr
				}
				markProjection()
				if vm.testContext != nil {
					return err
				}
				return nil
			}
			if failureRows {
				// Outside a test the job counts the start as one failed item.
				// NATIVE job_log_kinds internal/server/testdata/job_log_kinds/jobs.tsv batch_fail_start 62.0,68.0
				_, message, _ := vm.batchErrorExceptionDetails(err)
				vm.recordAsyncJob(job, "Failed", "First error: "+message)
				vm.recordAsyncJobTotals(job, 0, 1, 1)
				if eventErr := vm.emitBatchApexErrorEvent(job, nil, 0, "START", err, result); eventErr != nil {
					return eventErr
				}
				markProjection()
				return nil
			}
			vm.recordAsyncJobTotals(job, 0, 0, 1)
			vm.recordAsyncJob(job, "Failed", err.Error())
			if eventErr := vm.emitBatchApexErrorEvent(job, nil, 0, "START", err, result); eventErr != nil {
				return eventErr
			}
			return callbackFailure(err)
		}
		var scopeValues []Value
		vm.countIntoJobLog(func() { scopeValues, err = vm.batchScopeValues(value, result) })
		if err != nil {
			if committed {
				if rollbackErr := rollbackPhase(rollbackStart); rollbackErr != nil {
					return rollbackErr
				}
			}
			return err
		}
		if err := vm.reconcileCommittedAsyncSharing(outcome); err != nil {
			return err
		}
		scope = append(scope, scopeValues...)
		locatorStart = value.Kind == ValueObject && value.Type == "Database.QueryLocator"
		if vm.keepsJobRows() && len(scope) > 0 {
			vm.recordAsyncJob(job, "Processing", "")
			chunks := batchChunks(scope, job.BatchSize)
			vm.recordAsyncJobTotals(job, len(chunks), 0, 0)
			if locatorStart {
				// Its workers wait from now on, and end the job before finish.
				for _, chunk := range chunks {
					workerIDs = append(workerIDs, vm.nextAsyncJobID())
					vm.recordTestBatchWorker(job, workerIDs[len(workerIDs)-1], chunk, "Queued")
				}
			}
		}
	}
	projectNative = projectNative && !locatorStart && vm.capturedBatchFaultScope(scope)
	projectedErrors := 0
	locatorErrors := 0
	firstLocatorError := ""
	chunks := batchChunks(scope, job.BatchSize)
	if vm.heapMaySample && len(chunks) == 0 && !stateful && vm.testExecutionEntry != nil && job.DirectBatchSubmission && job.BatchSize == 200 && len(job.Object.Fields) == 0 {
		vm.testExecutionEntry.heapEmptyScope = heapPrices[nestedScopePrice(itemType, ".empty")].once
	}
	if vm.testContext != nil && (vm.testExecutionEntry != nil || vm.testContext.completing) &&
		(job.DirectBatchSubmission || job.QueueableBatchSubmission) && len(chunks) > 1 {
		// A test method may run one executeBatch chunk. This applies at both
		// stopTest (async_lifecycle_c14 Y4) and implicit completion (R3G6-29).
		err := &RuntimeError{Type: "System.UnexpectedException", Message: "No more than one executeBatch can be called from within a test method.  Please make sure the iterable returned from your start method matches the batch size, resulting in one executeBatch invocation.", Stack: vm.stackFrames()}
		vm.recordAsyncJobTotals(job, 0, 0, 1)
		vm.recordAsyncJob(job, "Failed", err.Error())
		return err
	}
	if resume == nil && vm.splitBatchAtStop(job) {
		// Native stopTest runs batch start in its submission slot, then
		// execute and finish as separate continuations at the queue tail
		// (async_stop_order bqf, async_stop_mix bb, bqb, bxq).
		job.batchResume = &batchResumeState{scope: scope, locatorStart: locatorStart, statefulObject: statefulObject, workerIDs: workerIDs, finishOnly: len(chunks) == 0}
		vm.queueStopBatchContinuation(job)
		markProjection()
		return nil
	}
	runExecute := resume == nil || !resume.finishOnly
	executeArgs := []Value{asyncContext("Database.BatchableContext", job.ID), List()}
	execute, ok, ambiguous := vm.resolveAsyncCallbackForArgs(job.Object.Type, "execute", executeArgs)
	choices := vm.batchExecuteChoices(job.Object.Type, itemType, chunks)
	if choices != nil {
		ok, ambiguous = true, false
	}
	if ambiguous {
		return vm.ambiguousOverloadError(job.Object.Type+".execute", executeArgs)
	}
	if !ok {
		executeArgs = []Value{List()}
		execute, ok, ambiguous = vm.resolveAsyncCallbackForArgs(job.Object.Type, "execute", executeArgs)
		if ambiguous {
			return vm.ambiguousOverloadError(job.Object.Type+".execute", executeArgs)
		}
	}
	if !ok {
		execute, ok, ambiguous = vm.resolveAsyncCallbackForArgs(job.Object.Type, "execute", nil)
		if ambiguous {
			return vm.ambiguousOverloadError(job.Object.Type+".execute", nil)
		}
	}
	testRows := vm.keepsJobRows()
	if ok && runExecute {
		vm.recordAsyncJobTotals(job, len(chunks), 0, 0)
		processed := 0
		processedItems := 0
		for chunkIndex, chunk := range chunks {
			if err := vm.freshBatchStatics(job); err != nil {
				return err
			}
			if err := vm.persistAsyncPhase(outcome); err != nil {
				return callbackFailure(err)
			}
			rollbackExecute, phaseMark := vm.beginBatchPhaseTransaction(committed)
			receiver := batchTransactionReceiver(baseObject, stateful, &statefulObject)
			execute, runs := execute, true
			if choices != nil {
				execute, runs = choices[chunkIndex].method, choices[chunkIndex].runs
			}
			_, err := vm.withAsyncLimitWindow(func() (Value, error) {
				if !runs {
					return Null, nil
				}
				restoreMixedDML := vm.beginMixedDMLTransaction()
				defer restoreMixedDML()
				args := batchExecuteArgs(execute, chunk, job.ID, batchChunkType(itemType, locatorStart, execute))
				if choices != nil && choices[chunkIndex].scopeView != "" {
					// The callback sees the selected scope without converting its rows.
					args[1].Type = choices[chunkIndex].scopeView
					if runtimeBatchableSameType(args[1].Type, "SObject") {
						args[1].Runtime = "List<SObject>"
					}
				}
				if held := vm.savedBatch; held.context != 0 && len(args) != 0 {
					vm.savedBatch.scope = args[len(args)-1]
					if vm.heapMaySample && held.packedIntegers && vm.savedBatch.scope.Kind == ValueList {
						// The callback can replace elements in place. Compare against
						// the original contents, not a second view of the mutable list.
						vm.savedBatch.scope.Coll = NewColl(Coll{List: append([]Value(nil), vm.savedBatch.scope.Coll.GetList()...)})
					}
					if locatorStart {
						vm.savedBatch.context += savedBatchCursorSize
					}
					defer func() { vm.savedBatch = held }()
				}
				return vm.callAsyncEntry(execute, receiver, args, result, false)
			})
			if err != nil {
				// F06/F07/F09: named stopTest executes this callback in the test
				// transaction. Catching its error retains preceding DML, including
				// explicitly delivered immediate events. Real async still rolls back.
				retainTestEffects := testRows || len(scope) == 1 && vm.capturedNamedBatchExecuteEffects(job, chunk, err)
				if !retainTestEffects {
					if rollbackErr := rollbackPhase(rollbackExecute); rollbackErr != nil {
						return rollbackErr
					}
				}
				if testRows {
					if projectNative && vm.capturedBatchFaultException(job, "EXECUTE", err) {
						err = projectBatchFaultExceptionStack(err, parentStackDepth)
					}
					markProjection()
					if eventErr := vm.emitBatchApexErrorEvent(job, chunk, len(scope), "EXECUTE", err, result); eventErr != nil {
						return eventErr
					}
					return err
				}
				if !job.SuppressWorkerRecords {
					vm.recordBatchWorkerJob(job, chunkIndex+1, processedItems, chunk, "Failed", err.Error())
				}
				// Outside a test a failed scope takes back its own records and
				// events, and the other scopes and finish run.
				// NATIVE job_log_kinds internal/server/testdata/job_log_kinds/jobs.tsv batch_fail_execute 62.0,68.0
				if (failureRows || committed && locatorStart) && !(projectNative && vm.capturedBatchFaultException(job, "EXECUTE", err)) {
					if locatorErrors == 0 {
						_, message, _ := vm.batchErrorExceptionDetails(err)
						firstLocatorError = "First error: " + message
					}
					locatorErrors++
					// The error trigger runs after rollback, with its own writes
					// visible to the remaining chunks.
					phaseMark, _ = vm.markBatchPhase()
					if eventErr := vm.emitBatchApexErrorEvent(job, chunk, len(scope), "EXECUTE", err, result); eventErr != nil {
						return eventErr
					}
					if vm.batchSharingNeedsReconcile(phaseMark) {
						if err := vm.reconcileCommittedAsyncSharing(outcome); err != nil {
							return err
						}
					}
					continue
				}
				if projectNative && vm.capturedBatchFaultException(job, "EXECUTE", err) {
					err = projectBatchFaultExceptionStack(err, parentStackDepth)
					if vm.testContext != nil {
						vm.recordAsyncJob(job, "Processing", "")
						vm.recordAsyncJobTotals(job, 1, 0, 0)
					} else {
						projectedErrors++
					}
					if eventErr := vm.emitBatchApexErrorEvent(job, chunk, len(scope), "EXECUTE", err, result, batchErrorEventNative); eventErr != nil {
						return eventErr
					}
					if vm.testContext != nil {
						markProjection()
						return err
					}
					// Native anonymous execution still invokes finish after this
					// singleton chunk fails; stopTest instead rethrows above.
					continue
				}
				vm.recordAsyncJobTotals(job, len(chunks), processed, 1)
				vm.recordAsyncJob(job, "Failed", err.Error())
				if eventErr := vm.emitBatchApexErrorEvent(job, chunk, len(scope), "EXECUTE", err, result); eventErr != nil {
					return eventErr
				}
				return callbackFailure(err)
			}
			if committed && vm.batchSharingNeedsReconcile(phaseMark) {
				if err := vm.reconcileCommittedAsyncSharing(outcome); err != nil {
					return err
				}
			}
			processed++
			processedItems += len(chunk)
			if testRows {
				if chunkIndex < len(workerIDs) {
					vm.recordTestBatchWorker(job, workerIDs[chunkIndex], chunk, "Completed")
					if processed == len(chunks) {
						vm.recordAsyncJob(job, "Completed", "")
					}
				}
				vm.recordAsyncJobTotals(job, len(chunks), processed, 0)
			} else if !job.SuppressWorkerRecords {
				vm.recordBatchWorkerJob(job, chunkIndex+1, processedItems, chunk, "Completed", "")
			}
		}
	}
	if resume != nil && runExecute {
		// Work the execute phase enqueued runs before finish (async_stop_mix bxq).
		job.batchResume = &batchResumeState{scope: scope, locatorStart: locatorStart, statefulObject: statefulObject, finishOnly: true}
		vm.queueStopBatchContinuation(job)
		markProjection()
		return nil
	}
	if finish, ok := vm.resolveInstanceMethod(job.Object.Type, "finish"); ok {
		if err := vm.persistAsyncPhase(outcome); err != nil {
			return callbackFailure(err)
		}
		vm.recordAsyncJob(job, "Completed", "")
		// finish reads the failed scopes on its job.
		if failureRows && locatorErrors > 0 {
			vm.recordAsyncJob(job, "Completed", firstLocatorError)
			vm.recordAsyncJobTotals(job, len(chunks), len(chunks), locatorErrors)
		}
		if err := vm.freshBatchStatics(job); err != nil {
			return err
		}
		receiver := batchTransactionReceiver(baseObject, stateful, &statefulObject)
		rollbackFinish, _ := vm.beginBatchPhaseTransaction(committed)
		_, err := vm.withAsyncLimitWindow(func() (Value, error) {
			restoreMixedDML := vm.beginMixedDMLTransaction()
			defer restoreMixedDML()
			previous, previousAPI := vm.inBatchFinish, vm.batchFinishAPIVersion
			vm.inBatchFinish = true
			vm.batchFinishAPIVersion = finish.savedAPIVersion()
			defer func() { vm.inBatchFinish, vm.batchFinishAPIVersion = previous, previousAPI }()
			return vm.callAsyncEntry(finish, receiver, batchArgs(finish, "Database.BatchableContext", job.ID), result, false)
		})
		if err != nil {
			if !vm.keepsJobRows() {
				if rollbackErr := rollbackPhase(rollbackFinish); rollbackErr != nil {
					return rollbackErr
				}
			}
			if testRows {
				if projectNative && vm.capturedBatchFaultException(job, "FINISH", err) {
					err = projectBatchFaultExceptionStack(err, parentStackDepth)
				}
				markProjection()
				if eventErr := vm.emitBatchApexErrorEvent(job, nil, len(scope), "FINISH", err, result); eventErr != nil {
					return eventErr
				}
				return err
			}
			if projectNative && projectedErrors == 0 && vm.capturedBatchFaultException(job, "FINISH", err) {
				err = projectBatchFaultExceptionStack(err, parentStackDepth)
				vm.recordAsyncJob(job, "Completed", "")
				errors := 0
				if vm.testContext == nil {
					errors = projectedErrors + 1
				}
				vm.recordAsyncJobTotals(job, 1, 1, errors)
				if eventErr := vm.emitBatchApexErrorEvent(job, nil, len(scope), "FINISH", err, result, batchErrorEventNative); eventErr != nil {
					return eventErr
				}
				markProjection()
				if vm.testContext != nil {
					return err
				}
				return nil
			}
			if failureRows && locatorErrors == 0 {
				// The scopes are done: a failed finish leaves the job Completed.
				// NATIVE job_log_kinds internal/server/testdata/job_log_kinds/jobs.tsv batch_fail_finish 62.0,68.0
				_, message, _ := vm.batchErrorExceptionDetails(err)
				vm.recordAsyncJob(job, "Completed", "First error: "+message)
				vm.recordAsyncJobTotals(job, len(chunks), len(chunks), 1)
				if eventErr := vm.emitBatchApexErrorEvent(job, nil, len(scope), "FINISH", err, result); eventErr != nil {
					return eventErr
				}
				markProjection()
				return nil
			}
			vm.recordAsyncJob(job, "Failed", err.Error())
			vm.recordAsyncJobTotals(job, len(chunks), len(chunks), max(1, locatorErrors))
			if locatorErrors > 0 {
				markProjection()
			}
			if eventErr := vm.emitBatchApexErrorEvent(job, nil, len(scope), "FINISH", err, result); eventErr != nil {
				return eventErr
			}
			return callbackFailure(err)
		}
	}
	if locatorErrors > 0 {
		markProjection()
		vm.recordAsyncJob(job, "Completed", firstLocatorError)
		vm.recordAsyncJobTotals(job, len(chunks), len(chunks), locatorErrors)
	} else if projectNative {
		markProjection()
		vm.recordAsyncJob(job, "Completed", "")
		vm.recordAsyncJobTotals(job, 1, 1, projectedErrors)
	}
	return nil
}

// F06/F07/F09 cover singleton stateless iterable batches at source API 62/67.
// Other batch shapes and finish failures retain their existing rollback path.
func (vm *VM) capturedNamedBatchExecuteEffects(job AsyncJob, scope []Value, cause error) bool {
	if vm.testContext == nil || !vm.testContext.Stopped || !vm.testContext.Draining ||
		vm.Org == nil || vm.Org.Namespace != "" || job.Kind != "BatchApex" || job.BatchSize != 1 || len(scope) != 1 ||
		scope[0].Kind != ValueObject || scope[0].projectClass || vm.isStatefulBatchObject(job.Object) {
		return false
	}
	var thrown *apexThrowError
	if !errors.As(cause, &thrown) {
		return false
	}
	if _, ok := vm.resolveObjectName(runtimeObjectType(scope[0])); !ok {
		return false
	}
	class, ok := vm.lookupClass(job.Object.Type)
	if !ok || class.Namespace != "" || class.SuperClass != "" {
		return false
	}
	version := class.APIVersion
	if version == "" {
		version = vm.Org.APIVersion
	}
	major, ok := apexversion.Major(version)
	if !ok || (major != 62 && major != 67) {
		return false
	}
	item := vm.databaseBatchableItemType(job.Object)
	if !strings.EqualFold(item, "SObject") && !strings.EqualFold(item, "Object") {
		return false
	}
	start, ok := vm.resolveInstanceMethod(job.Object.Type, "start")
	return ok && runtimeBatchableSameType(start.ReturnType, "Iterable<"+item+">")
}

// Native API 62/67/68 fault observations cover direct Batchable<SObject>
// jobs with an Iterable<SObject> start and batch size 1. The returned scope
// further bounds execute/finish projection to one unsaved Account. Other
// iterables, scopes, batch sizes and APIs retain their existing behavior.
func (vm *VM) capturedBatchFaultJob(job AsyncJob) bool {
	major, ok := vm.batchFaultJobSourceMajor(job)
	return ok && (major == 62 || major == 67 || major == 68)
}

func (vm *VM) batchFaultJobSourceMajor(job AsyncJob) (int, bool) {
	if job.Kind != "BatchApex" || job.BatchSize != 1 || vm.Org == nil || vm.Org.Namespace != "" {
		return 0, false
	}
	class, ok := vm.lookupClass(job.Object.Type)
	if !ok || class.Namespace != "" || class.SuperClass != "" || vm.isStatefulBatchObject(job.Object) ||
		!strings.EqualFold(vm.databaseBatchableItemType(job.Object), "SObject") {
		return 0, false
	}
	start, ok := vm.resolveInstanceMethod(job.Object.Type, "start")
	if !ok || !runtimeBatchableSameType(start.ReturnType, "Iterable<SObject>") {
		return 0, false
	}
	version := class.APIVersion
	if version == "" {
		version = vm.Org.APIVersion
	}
	return apexversion.Major(version)
}

func (vm *VM) capturedBatchFaultScope(scope []Value) bool {
	if len(scope) != 1 || scope[0].Kind != ValueObject || scope[0].projectClass {
		return false
	}
	name, ok := storage.ResolveObjectName(*vm.Org, runtimeObjectType(scope[0]))
	if !ok || !strings.EqualFold(name, "Account") {
		return false
	}
	return sObjectIDFromFields(scope[0].Fields) == ""
}

func (vm *VM) capturedBatchFaultException(job AsyncJob, phase string, err error) bool {
	typeName, _, _ := vm.batchErrorExceptionDetails(err)
	if !strings.EqualFold(typeName, "System.IllegalArgumentException") {
		return false
	}
	// The opt-out witness covers execute only. Its start/finish faults were
	// not captured and retain the existing path.
	if phase == "EXECUTE" {
		return true
	}
	class, ok := vm.lookupClass(job.Object.Type)
	if !ok {
		return false
	}
	for _, iface := range vm.resolvedInterfaceNamesInHierarchy(class) {
		if strings.EqualFold(iface, "Database.RaisesPlatformEvents") || strings.EqualFold(iface, "RaisesPlatformEvents") {
			return true
		}
	}
	return false
}

// The captured batch fault text starts at the asynchronous entry, even when
// stopTest is called by a named setup method. Project only the synchronous
// prefix out of Apex text; retain batch-internal calls and all diagnostic
// frames, source positions and the original exception value.
func projectBatchFaultExceptionStack(err error, parentDepth int) error {
	thrown, ok := err.(*apexThrowError)
	if !ok || parentDepth <= 0 || parentDepth >= len(thrown.stack) {
		return err
	}
	value := thrown.value
	value.Fields = make(map[string]Value, len(thrown.value.Fields))
	for field, fieldValue := range thrown.value.Fields {
		value.Fields[field] = fieldValue
	}
	value.Fields["__stackTrace"] = String(stackTraceString(thrown.stack[parentDepth:]))
	value.exceptionAnonymousCallerLine = 0
	return &apexThrowError{value: value, stack: thrown.stack}
}

func batchTransactionReceiver(base Value, stateful bool, statefulObject *Value) Value {
	if stateful && statefulObject != nil {
		return *statefulObject
	}
	return cloneValueDetachedPreserveRefs(base)
}

func (vm *VM) batchAllowsCallouts(typeName string) bool {
	class, ok := vm.lookupClass(typeName)
	if !ok {
		return false
	}
	for _, iface := range vm.resolvedInterfaceNamesInHierarchy(class) {
		if !strings.EqualFold(iface, "Database.AllowsCallouts") {
			continue
		}
		// The platform marker can appear without a registered class. If
		// the name resolves to a declaration, exclude project shadows.
		marker, registered := vm.lookupClassRaw(iface)
		return !registered || marker.PlatformType
	}
	return false
}

func (vm *VM) isStatefulBatchObject(value Value) bool {
	if value.Kind != ValueObject || strings.TrimSpace(value.Type) == "" {
		return false
	}
	class, ok := vm.lookupClass(value.Type)
	if !ok {
		return false
	}
	for _, iface := range vm.resolvedInterfaceNamesInHierarchy(class) {
		if statefulInterfaceName(iface) {
			return true
		}
	}
	return false
}

func (vm *VM) requiresDatabaseBatchableContract(value Value) bool {
	if value.Kind != ValueObject || strings.TrimSpace(value.Type) == "" || userProvisioningBatchableType(value.Type) {
		return false
	}
	class, ok := vm.lookupClass(value.Type)
	if !ok {
		return false
	}
	for _, iface := range vm.resolvedInterfaceNamesInHierarchy(class) {
		if batchableInterfaceName(iface) {
			return true
		}
	}
	return false
}

func (vm *VM) databaseBatchableItemType(value Value) string {
	if value.Kind != ValueObject || strings.TrimSpace(value.Type) == "" {
		return "Object"
	}
	class, ok := vm.lookupClass(value.Type)
	if !ok {
		return "Object"
	}
	for _, iface := range vm.resolvedInterfaceNamesInHierarchy(class) {
		if !batchableInterfaceName(iface) {
			continue
		}
		args, ok := genericTypeArgs(iface)
		if ok && len(args) == 1 && strings.TrimSpace(args[0]) != "" {
			return strings.TrimSpace(args[0])
		}
	}
	return "Object"
}

func (vm *VM) validateDatabaseBatchableContract(typeName, itemType string) error {
	starts := vm.batchableConcreteMethodsByName(typeName, "start")
	if len(starts) == 0 {
		return fmt.Errorf("Database.Batchable %s missing start", typeName)
	}
	if !vm.runtimeBatchableMethodCompatible("start", itemType, starts) {
		return fmt.Errorf("Database.Batchable %s invalid start signature", typeName)
	}
	executes := vm.batchableConcreteMethodsByName(typeName, "execute")
	if len(executes) == 0 {
		return fmt.Errorf("Database.Batchable %s missing execute", typeName)
	}
	if !vm.runtimeBatchableMethodCompatible("execute", itemType, executes) {
		return fmt.Errorf("Database.Batchable %s invalid execute signature", typeName)
	}
	finishes := vm.batchableConcreteMethodsByName(typeName, "finish")
	if len(finishes) == 0 {
		return fmt.Errorf("Database.Batchable %s missing finish", typeName)
	}
	if !vm.runtimeBatchableMethodCompatible("finish", itemType, finishes) {
		return fmt.Errorf("Database.Batchable %s invalid finish signature", typeName)
	}
	return nil
}

func (vm *VM) batchableConcreteMethodsByName(typeName, methodName string) []Method {
	var out []Method
	seen := make(map[string]bool)
	for current := typeName; current != ""; {
		if seen[current] {
			break
		}
		seen[current] = true
		class, ok := vm.lookupClass(current)
		if !ok {
			break
		}
		for _, method := range vm.registeredMethodCandidates(current + "." + methodName) {
			if !strings.EqualFold(apexMethodMemberName(method.Name), methodName) {
				continue
			}
			if methodHasModifier(method.Modifiers, "abstract") {
				continue
			}
			out = append(out, method)
		}
		current = vm.resolvedSuperClassName(class)
	}
	return out
}

func (vm *VM) runtimeBatchableMethodCompatible(methodName, itemType string, methods []Method) bool {
	for _, method := range methods {
		switch strings.ToLower(methodName) {
		case "start":
			if len(method.Params) != 1 || !runtimeBatchableSameType(method.Params[0].Type, "Database.BatchableContext") {
				continue
			}
			if strings.EqualFold(method.ReturnType, "Database.QueryLocator") || vm.runtimeBatchableIterableReturn(itemType, method.ReturnType) {
				return true
			}
		case "execute":
			if len(method.Params) != 2 ||
				!runtimeBatchableSameType(method.Params[0].Type, "Database.BatchableContext") ||
				!vm.runtimeBatchableScopeTypeCompatible(itemType, method.Params[1].Type) {
				continue
			}
			if runtimeBatchableVoidReturn(method.ReturnType) {
				return true
			}
		case "finish":
			if len(method.Params) != 1 || !runtimeBatchableSameType(method.Params[0].Type, "Database.BatchableContext") {
				continue
			}
			if runtimeBatchableVoidReturn(method.ReturnType) {
				return true
			}
		}
	}
	return false
}

func (vm *VM) runtimeBatchableIterableReturn(itemType, returnType string) bool {
	if vm.typeAssignableTo(returnType, "Iterable<"+itemType+">") {
		return true
	}
	if !strings.EqualFold(collectionBase(returnType), "Iterable") {
		return vm.runtimeTypeImplementsIterableOf(returnType, itemType)
	}
	element, ok := collectionElementType(returnType)
	return ok && vm.runtimeBatchableItemAssignable(element, itemType)
}

func (vm *VM) runtimeTypeImplementsIterableOf(typeName, itemType string) bool {
	class, ok := vm.lookupClass(typeName)
	if !ok {
		if nested, nestedOK := vm.resolveOnlyNestedTypeName(typeName); nestedOK {
			class, ok = vm.lookupClass(nested)
		}
	}
	if !ok {
		return false
	}
	for _, iface := range vm.resolvedInterfaceNamesInHierarchy(class) {
		if !strings.EqualFold(collectionBase(iface), "Iterable") {
			continue
		}
		element, ok := collectionElementType(iface)
		if ok && vm.runtimeBatchableItemAssignable(element, itemType) {
			return true
		}
	}
	return false
}

func (vm *VM) runtimeBatchableScopeTypeCompatible(itemType, scopeType string) bool {
	// The captured Iterable scopes match sema's semaBatchableIterableScopeCaptured:
	// (T, E) = Object/Object, String/String, SObject/SObject and SObject/Object
	// (PB01, H1K1PC, H1K1M1C, H1K1S, H1K1M2C, H1K1M3 at API 62.0 and 67.0).
	if strings.EqualFold(collectionBase(scopeType), "Iterable") {
		element, ok := collectionElementType(scopeType)
		if !ok {
			return false
		}
		for _, pair := range [][2]string{{"Object", "Object"}, {"String", "String"}, {"SObject", "SObject"}, {"SObject", "Object"}} {
			if runtimeBatchableSameType(itemType, pair[0]) && runtimeBatchableSameType(element, pair[1]) {
				return true
			}
		}
		return false
	}
	if !strings.EqualFold(collectionBase(scopeType), "List") {
		return false
	}
	element, ok := collectionElementType(scopeType)
	if !ok {
		return false
	}
	if vm.runtimeBatchableItemAssignable(element, itemType) {
		return true
	}
	// Batchable<Account> runs an execute that takes List<SObject>
	// (batch_two_execute_methods BatTypedOnlySObjectT).
	if _, record := vm.resolveObjectName(itemType); record && runtimeBatchableSameType(element, "SObject") {
		return true
	}
	return runtimeBatchableSameType(itemType, "SObject") && runtimeBatchableSameType(element, "Object")
}

func (vm *VM) runtimeBatchableItemAssignable(from, to string) bool {
	return runtimeBatchableSameType(from, to) || vm.typeAssignableTo(from, to)
}

func runtimeBatchableVoidReturn(returnType string) bool {
	return strings.TrimSpace(returnType) == "" || strings.EqualFold(returnType, "void")
}

func runtimeBatchableSameType(left, right string) bool {
	return strings.EqualFold(canonicalRuntimePlatformType(left), canonicalRuntimePlatformType(right))
}

func (vm *VM) resolvedInterfaceNamesInHierarchy(class Class) []string {
	seenTypes := make(map[string]bool)
	seenInterfaces := make(map[string]bool)
	var out []string
	for {
		typeName := runtimeClassName(class)
		if strings.TrimSpace(typeName) == "" {
			typeName = class.Name
		}
		typeKey := strings.ToLower(strings.TrimSpace(typeName))
		if typeKey == "" || seenTypes[typeKey] {
			break
		}
		seenTypes[typeKey] = true
		for _, iface := range vm.resolvedInterfaceNames(class) {
			vm.appendResolvedInterfaceName(&out, seenInterfaces, iface)
		}
		superName := vm.resolvedSuperClassName(class)
		if strings.TrimSpace(superName) == "" {
			break
		}
		superClass, ok := vm.lookupClass(superName)
		if !ok {
			break
		}
		class = superClass
	}
	return out
}

func (vm *VM) appendResolvedInterfaceName(out *[]string, seen map[string]bool, interfaceName string) {
	interfaceName = strings.TrimSpace(interfaceName)
	if interfaceName == "" {
		return
	}
	key := strings.ToLower(interfaceName)
	if seen[key] {
		return
	}
	seen[key] = true
	*out = append(*out, interfaceName)
	lookupName := interfaceName
	if base, ok := genericBaseName(lookupName); ok {
		lookupName = base
	}
	interfaceClass, ok := vm.lookupClass(lookupName)
	if !ok {
		return
	}
	for _, parent := range vm.resolvedInterfaceNames(interfaceClass) {
		vm.appendResolvedInterfaceName(out, seen, parent)
	}
}

func statefulInterfaceName(name string) bool {
	name = strings.TrimSpace(name)
	if base, ok := genericBaseName(name); ok {
		name = base
	}
	return strings.EqualFold(name, "Database.Stateful") || strings.EqualFold(name, "Stateful")
}

// Captured messages follow the phase's storage rollback on either drain.
// Committed drains also isolate callback submissions and deferred effects.
func (vm *VM) beginBatchPhaseTransaction(committed bool) (func() error, batchPhaseMark) {
	mark, enabled := vm.markBatchPhase()
	emailsBefore, eventMark := vm.capturedEmails, vm.flowAsyncSeq
	asyncBefore := vm.asyncMark()
	var sideEffects sideEffectSnapshot
	if committed {
		sideEffects = vm.snapshotSideEffects()
	}
	return func() error {
		if err := vm.rollbackBatchChunkTransaction(mark.records); err != nil {
			return err
		}
		if committed {
			vm.restoreSideEffects(sideEffects, enabled)
			// An immediate subscriber can commit independently of the failed
			// phase. Reconcile its surviving writes before another phase runs.
			if vm.batchSharingNeedsReconcile(mark) {
				return dml.ReconcileCriteriaSharing(vm.Org)
			}
		} else if enabled {
			vm.restoreCapturedEmails(emailsBefore, eventMark)
			// A callback the failed phase submitted rolls back with its row.
			vm.rollbackAsyncTo(asyncBefore, true)
		}
		return nil
	}, mark
}

func (vm *VM) beginBatchChunkTransaction() (storage.IsolationMark, bool) {
	if vm == nil || vm.Org == nil {
		return storage.IsolationMark{}, false
	}
	if vm.isolationJournal == nil || vm.isolationJournal.Org() != vm.Org {
		vm.isolationJournal = storage.NewIsolationJournal(vm.Org)
	}
	return vm.isolationJournal.Mark(), true
}

func (vm *VM) rollbackBatchChunkTransaction(mark storage.IsolationMark) error {
	if vm == nil || vm.Org == nil || vm.isolationJournal == nil {
		return nil
	}
	currentSequences := copyOrgIDSequences(vm.Org.IDSequences)
	if err := vm.isolationJournal.Rollback(mark); err != nil {
		return err
	}
	vm.applyMaxIDSequencesForJournalRollback(currentSequences)
	return nil
}

func (vm *VM) withAsyncLimitWindow(run func() (Value, error)) (Value, error) {
	restoreCreations := vm.beginRecordCreationTransaction()
	defer restoreCreations()
	// Savepoint handles belong to the callback that created them. A later
	// callback must not roll its journal back into an earlier transaction.
	parentSavepoints := vm.savepointOrder
	vm.savepointOrder = make(map[string]int)
	parentSingleReserved, parentMassReserved := vm.singleEmailReserved, vm.massEmailReserved
	vm.singleEmailReserved, vm.massEmailReserved = 0, 0
	parentCPUBudget := vm.cpuBudgetUsed
	vm.heapBoundLeave()
	parentLimits := vm.limits
	parentCaps := vm.limitCaps
	parentViolations := append([]LimitViolation(nil), vm.limitViolations...)
	if asyncCaps, ok := LimitCapsForProfile("strict-async"); ok && vm.limitCaps.nativeDefaults {
		// Only native defaults widen. Complete explicit caps remain local,
		// including query and CPU values equal to the synchronous defaults.
		vm.limitCaps.Queries = asyncCaps.Queries
		vm.limitCaps.HeapSize = asyncCaps.HeapSize
		vm.limitCaps.CPUTimeMS = asyncCaps.CPUTimeMS
	}
	vm.ResetLimits()
	// The job's heap excludes the enqueuing frames and their pending expressions.
	parentFrameHeap := vm.heapFrameTotal
	parentQueueableRoots := vm.heapQueueableRoots
	vm.heapQueueableRoots = queueableHeapRoots{}
	parentMapLiteral := vm.heapMapLiteral
	vm.heapFrameTotal = 0
	vm.heapMapLiteral = nil
	vm.enterJobWindow()
	var windowErr error
	defer func() {
		vm.leaveJobWindow(windowErr)
		for id := range vm.savepointOrder {
			vm.discardSavepoint(id)
		}
		vm.savepointOrder = parentSavepoints
		vm.singleEmailReserved, vm.massEmailReserved = parentSingleReserved, parentMassReserved
		vm.limits = parentLimits
		vm.hb.pending = false
		vm.heapBoundInvalidate("window")
		vm.heapFrameTotal = parentFrameHeap
		vm.heapQueueableRoots = parentQueueableRoots
		vm.heapMapLiteral = parentMapLiteral
		vm.limitCaps = parentCaps
		vm.limitViolations = parentViolations
		vm.cpuBudgetUsed = parentCPUBudget
	}()
	value, err := run()
	windowErr = err
	return value, err
}

func (vm *VM) batchScopeValues(value Value, result *Result) ([]Value, error) {
	switch {
	case value.Kind == ValueNull:
		return nil, nil
	case value.Kind == ValueList:
		return append([]Value(nil), value.Coll.GetList()...), nil
	case value.Kind == ValueSet:
		return append([]Value(nil), value.Coll.GetSet()...), nil
	case value.Kind == ValueObject && value.Type == "Database.QueryLocator":
		if records, ok := value.Fields["Records"]; ok && records.Kind == ValueList {
			scope := append([]Value(nil), records.Coll.GetList()...)
			if query, ok := value.Fields["Query"]; ok && query.Kind == ValueString {
				vm.refreshQueryLocatorScopeQueriedFields(scope, query.Text)
			}
			return scope, nil
		}
		return nil, nil
	case value.Kind == ValueObject:
		iterator := value
		if !isIteratorValue(iterator) {
			var err error
			iterator, err = vm.iteratorForObject(value, result)
			if err != nil {
				return nil, err
			}
		}
		return vm.collectIteratorValues(iterator, result)
	default:
		return nil, fmt.Errorf("Database.Batchable.start returned unsupported scope %s", value.Kind)
	}
}
func (vm *VM) refreshQueryLocatorScopeQueriedFields(scope []Value, queryText string) {
	if vm == nil || strings.TrimSpace(queryText) == "" {
		return
	}
	queriedFields := vm.queriedSObjectFields(queryText)
	if len(queriedFields) == 0 {
		return
	}
	for i := range scope {
		if scope[i].Kind != ValueObject {
			continue
		}
		objectName := scope[i].Type
		if objectName == "" {
			objectName = "SObject"
		}
		if scope[i].Fields == nil {
			scope[i].Fields = make(map[string]Value)
		}
		scope[i].Fields[sobjectQueriedFieldsField] = queriedSObjectFieldsValue(objectName, queriedFields)
		vm.hydrateQueriedRecordTypeRelationships(scope[i])
		vm.applyQueriedParentRelationshipFieldMarkers(&scope[i], queryText)
	}
}
func (vm *VM) collectIteratorValues(iterator Value, result *Result) ([]Value, error) {
	const iteratorName = batchIteratorName
	previousIterator, hadIterator := vm.Globals[iteratorName]
	previousIteratorType, hadIteratorType := vm.VarTypes[iteratorName]
	defer func() {
		if hadIterator {
			vm.Globals[iteratorName] = previousIterator
		} else {
			delete(vm.Globals, iteratorName)
		}
		if hadIteratorType {
			vm.VarTypes[iteratorName] = previousIteratorType
		} else {
			delete(vm.VarTypes, iteratorName)
		}
	}()
	vm.Globals[iteratorName] = iterator
	vm.VarTypes[iteratorName] = iterator.Type
	values := []Value{}
	for iteration := 0; ; iteration++ {
		if iteration >= maxLoopIterations {
			return nil, fmt.Errorf("batch iterable exceeded %d iterations", maxLoopIterations)
		}
		hasNext, handled, err := vm.callValueMember(iteratorName, vm.Globals[iteratorName], "hasNext", nil, result)
		if err != nil {
			return nil, err
		}
		if !handled || hasNext.Kind != ValueBool {
			return nil, fmt.Errorf("batch iterable requires Boolean hasNext")
		}
		if !hasNext.Bool {
			return values, nil
		}
		value, handled, err := vm.callValueMember(iteratorName, vm.Globals[iteratorName], "next", nil, result)
		if err != nil {
			return nil, err
		}
		if !handled {
			return nil, fmt.Errorf("batch iterable requires next")
		}
		values = append(values, value)
	}
}

type batchErrorEventMode uint8

const (
	batchErrorEventNative batchErrorEventMode = iota + 1
)

func (vm *VM) emitBatchApexErrorEvent(job AsyncJob, scope []Value, totalScopeCount int, phase string, cause error, result *Result, mode ...batchErrorEventMode) error {
	if vm.Org == nil || cause == nil {
		return nil
	}
	// Salesforce's BatchApexErrorEvent reference documents START, EXECUTE and
	// FINISH faults for batches opting in through Database.RaisesPlatformEvents.
	class, ok := vm.lookupClass(job.Object.Type)
	if !ok {
		return nil
	}
	raisesEvents := false
	for _, iface := range vm.resolvedInterfaceNamesInHierarchy(class) {
		if strings.EqualFold(iface, "Database.RaisesPlatformEvents") || strings.EqualFold(iface, "RaisesPlatformEvents") {
			raisesEvents = true
			break
		}
	}
	if !raisesEvents {
		return nil
	}
	vm.ensureAsyncObjects()
	vm.ensureBatchApexErrorEventObject()
	exceptionType, message, stack := vm.batchErrorExceptionDetails(cause)
	if vm.keepsJobRows() {
		// In a test the event names the innermost frame alone.
		// NATIVE apextest/testdata/conformance/test-failed-jobs/org.tsv FjbTraceTest isTest 50.0, 62.0, 67.0, 68.0
		stack, _, _ = strings.Cut(stack, "\n")
	}
	jobScope := storage.StringValue(batchErrorJobScope(scope))
	jobID := storage.IDValue(storage.ID(job.ID))
	// The content of the event is the same for every batch of a test.
	// NATIVE apextest/testdata/conformance/test-failed-jobs/org.tsv FjbFaultTest isTest 50.0, 62.0, 67.0, 68.0
	projectNative := len(mode) != 0 && mode[0] == batchErrorEventNative || vm.keepsJobRows()
	if projectNative || vm.capturedSavedBatchFaultJobID(job, scope, totalScopeCount, phase, cause) {
		// The event exposes the original 15-character job text to Apex.
		jobID = storage.StringValue(job.ID)
	}
	if projectNative {
		if (phase == "START" || phase == "FINISH") && scope == nil {
			jobScope = storage.NullValue()
		} else if phase == "EXECUTE" && (vm.capturedBatchFaultScope(scope) || vm.keepsJobRows() && len(scope) == 1 && scope[0].Kind == ValueObject && !scope[0].projectClass && sObjectIDFromFields(scope[0].Fields) == "") {
			// The captured Iterable<SObject> yields an unsaved record: the
			// execute event contains its null Id as text, not the record text.
			jobScope = storage.StringValue("null")
		}
	}
	record := storage.Record{
		Object: "BatchApexErrorEvent",
		Fields: map[string]storage.Value{
			"AsyncApexJobId": jobID,
			"JobScope":       jobScope,
			"ExceptionType":  storage.StringValue(exceptionType),
			"Message":        storage.StringValue(message),
			"Phase":          storage.StringValue(phase),
			"StackTrace":     storage.StringValue(stack),
		},
	}
	// F06/F07: after stopTest rethrows, the error event remains pending until
	// the test explicitly delivers it. The failed callback's own immediate
	// events can already have been delivered before its throw. No batch of a
	// test delivers it by itself, whether start, execute or finish failed.
	// NATIVE apextest/testdata/conformance/test-late-jobs/org.tsv LjeFaultTest isTest 50.0, 62.0, 67.0, 68.0
	// NATIVE apextest/testdata/conformance/test-failed-jobs/org.tsv FjbMoreTest.fault* isTest 50.0, 62.0, 67.0, 68.0
	if vm.keepsJobRows() ||
		phase == "EXECUTE" && totalScopeCount == 1 && vm.capturedNamedBatchExecuteEffects(job, scope, cause) {
		vm.testContext.PlatformEvents = append(vm.testContext.PlatformEvents, record)
		return nil
	}
	records := []storage.Record{record}
	_, err := vm.runEachTrigger(triggerTimingAfter, "insert", records, func(trigger Trigger) ([]dml.Result, error) {
		if vm.saveSubscriber != nil {
			return vm.runSubscriberTransaction(trigger, records, result)
		}
		return vm.runTrigger(trigger, records, nil, result)
	})
	return err
}

// Saved batch fault cases expose the job text across source APIs 50–68.
func (vm *VM) capturedSavedBatchFaultJobID(job AsyncJob, scope []Value, totalScopeCount int, phase string, cause error) bool {
	if vm.testContext == nil || !vm.capturedBatchFaultException(job, phase, cause) {
		return false
	}
	major, ok := vm.batchFaultJobSourceMajor(job)
	if !ok || major < 50 || major > 68 {
		return false
	}
	switch phase {
	case "START":
		return true
	case "EXECUTE":
		return vm.capturedBatchFaultScope(scope)
	case "FINISH":
		return totalScopeCount == 1
	}
	return false
}

var batchApexErrorEventDefinition = storage.ObjectDefinition{
	APIName:   "BatchApexErrorEvent",
	Label:     "Batch Apex Error Event",
	KeyPrefix: "1Be",
	Fields: map[string]storage.Field{
		"AsyncApexJobId": {APIName: "AsyncApexJobId", Type: storage.FieldReference, ReferenceTo: []string{"AsyncApexJob"}, RelationshipName: "AsyncApexJob"},
		"JobScope":       {APIName: "JobScope", Type: storage.FieldString},
		"ExceptionType":  {APIName: "ExceptionType", Type: storage.FieldString},
		"Message":        {APIName: "Message", Type: storage.FieldString},
		"Phase":          {APIName: "Phase", Type: storage.FieldString},
		"StackTrace":     {APIName: "StackTrace", Type: storage.FieldString},
	},
	Relations: []storage.Relationship{{
		Field:              "AsyncApexJobId",
		ParentObjects:      []string{"AsyncApexJob"},
		ParentRelationship: "AsyncApexJob",
	}},
}

func (vm *VM) ensureBatchApexErrorEventObject() {
	if vm.Org == nil {
		return
	}
	ensureObject(vm.Org, batchApexErrorEventDefinition)
}
func batchErrorJobScope(scope []Value) string {
	parts := make([]string, 0, len(scope))
	for _, item := range scope {
		if id := sObjectIDFromFields(item.Fields); id != "" {
			parts = append(parts, string(id))
			continue
		}
		if text, ok := idValueText(item); ok && text != "" {
			parts = append(parts, text)
			continue
		}
		if item.Kind != ValueNull {
			parts = append(parts, item.String())
		}
	}
	return strings.Join(parts, ",")
}
func (vm *VM) batchErrorExceptionDetails(err error) (exceptionType, message, stack string) {
	var thrown *apexThrowError
	if errors.As(err, &thrown) {
		value := annotateException(thrown.value, thrown.stack)
		return vm.exceptionQualifiedTypeName(value.Type), exceptionMessage(value), value.Fields["__stackTrace"].Text
	}
	var runtimeErr *RuntimeError
	if errors.As(err, &runtimeErr) {
		exceptionType = "Exception"
		if runtimeErr.Type != "" {
			exceptionType = vm.exceptionQualifiedTypeName(runtimeErr.Type)
		}
		return exceptionType, runtimeErr.ExceptionMessage(), apexStackTraceString(runtimeErr.Stack)
	}
	return "Exception", err.Error(), ""
}

func batchErrorExceptionType(err error) string {
	var thrown *apexThrowError
	if errors.As(err, &thrown) && thrown.value.Type != "" {
		return exceptionQualifiedTypeName(thrown.value.Type)
	}
	var runtimeErr *RuntimeError
	if errors.As(err, &runtimeErr) && runtimeErr.Type != "" {
		return runtimeErr.Type
	}
	return "Exception"
}

func batchErrorMessage(err error) string {
	var thrown *apexThrowError
	if errors.As(err, &thrown) {
		if _, message, ok := objectFieldValue(thrown.value, "message"); ok {
			return message.String()
		}
		return "Script-thrown exception"
	}
	var runtimeErr *RuntimeError
	if errors.As(err, &runtimeErr) {
		return runtimeErr.ExceptionMessage()
	}
	return err.Error()
}

func batchErrorStackTrace(err error) string {
	var thrown *apexThrowError
	if errors.As(err, &thrown) {
		if trace := thrown.value.Fields["__stackTrace"]; trace.Kind == ValueString {
			return trace.Text
		}
		return stackTraceString(thrown.stack)
	}
	return err.Error()
}
func batchChunks(values []Value, size int) [][]Value {
	if size <= 0 {
		size = 200
	}
	if len(values) == 0 {
		return nil
	}
	var chunks [][]Value
	for start := 0; start < len(values); start += size {
		end := start + size
		if end > len(values) {
			end = len(values)
		}
		chunks = append(chunks, values[start:end])
	}
	return chunks
}
func batchArgs(method Method, contextType, jobID string) []Value {
	if len(method.Params) == 0 {
		return nil
	}
	return []Value{asyncContext(contextType, jobID)}
}

// batchExecuteChoice is the execute method that one chunk runs. No method runs
// for a chunk that fits none.
type batchExecuteChoice struct {
	method    Method
	runs      bool
	scopeView string
}

// batchExecuteChoices picks the execute method of every chunk by its rows. A
// chunk whose records all have one type is a list of that type, any other chunk
// of records a list of SObject. The closest execute runs, looked up from the
// class upwards: the list of the very type before List<SObject>. A list of
// another object does not fit, and without a fit the chunk runs nothing and the
// job reports no error. A chunk that holds no records takes the list of the type
// that Database.Batchable names.
//
// A generic List can share its callback with a single SObject or Iterable
// overload. Both receive the list. Leave other overloads to normal resolution.
//
// NATIVE batch_two_execute_methods/org.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0.
func (vm *VM) batchExecuteChoices(typeName, itemType string, chunks [][]Value) []batchExecuteChoice {
	if itemType == "" || len(chunks) == 0 {
		return nil
	}
	var executes []Method
	var elements []string
	var alternate *Method
	for _, method := range vm.batchableConcreteMethodsByName(typeName, "execute") {
		if len(method.Params) != 2 || !runtimeBatchableSameType(method.Params[0].Type, "Database.BatchableContext") {
			continue // For example the execute of Schedulable.
		}
		scope := vm.resolveTypeNameInClass(vm.methodTypeResolutionClass(&method), method.Params[1].Type)
		element, ok := collectionElementType(scope)
		if method.IsStatic {
			return nil
		}
		if !ok || !strings.EqualFold(collectionBase(scope), "List") {
			single := runtimeBatchableSameType(scope, "SObject")
			iterable := strings.EqualFold(collectionBase(scope), "Iterable") && runtimeBatchableSameType(element, "SObject")
			if alternate != nil || !runtimeBatchableSameType(itemType, "SObject") || !(single || iterable) {
				return nil
			}
			alternate = &method
			continue
		}
		if object, ok := vm.resolveObjectName(element); ok {
			element = object
		}
		executes, elements = append(executes, method), append(elements, element)
	}
	if alternate != nil {
		// A concrete List still wins for its own rows. Replace only the generic
		// List in the same class, independent of declaration order.
		paired := false
		for i, method := range executes {
			if strings.EqualFold(method.ClassName, alternate.ClassName) && runtimeBatchableSameType(elements[i], "SObject") {
				executes[i], paired = *alternate, true
			}
		}
		if !paired {
			return nil
		}
	}
	_, records := vm.resolveObjectName(itemType)
	records = records || runtimeBatchableSameType(itemType, "SObject")
	choices := make([]batchExecuteChoice, 0, len(chunks))
	for _, chunk := range chunks {
		object := vm.batchChunkObject(chunk)
		if object == "" && records {
			return nil // For example rows of AggregateResult.
		}
		choice, ok := vm.batchExecuteChoice(executes, elements, itemType, object)
		if !ok {
			return nil
		}
		if choice.runs {
			scope := vm.resolveTypeNameInClass(vm.methodTypeResolutionClass(&choice.method), choice.method.Params[1].Type)
			element, list := collectionElementType(scope)
			if runtimeBatchableSameType(scope, "SObject") || list && object == "SObject" && !runtimeBatchableSameType(element, "SObject") {
				choice.scopeView = scope
			}
		}
		choices = append(choices, choice)
	}
	return choices
}

// batchExecuteChoice picks among the execute methods of a class and its base
// classes, listed class by class from the class itself. object is the type of
// the records of the chunk, or "" when it holds none.
func (vm *VM) batchExecuteChoice(executes []Method, elements []string, itemType, object string) (batchExecuteChoice, bool) {
	best, bestFit, tied := 0, 0, false
	for i, method := range executes {
		if bestFit > 0 && !strings.EqualFold(method.ClassName, executes[best].ClassName) {
			break
		}
		_, isObject := vm.resolveObjectName(elements[i])
		generic := runtimeBatchableSameType(elements[i], "SObject")
		fit := 0
		switch {
		case object == "":
			if runtimeBatchableSameType(elements[i], itemType) {
				fit = 2
			}
		case !generic && !isObject:
			return batchExecuteChoice{}, false
		case strings.EqualFold(object, "SObject") && generic, !generic && strings.EqualFold(elements[i], object):
			fit = 2
		case strings.EqualFold(object, "SObject"), generic:
			fit = 1
		}
		if fit > bestFit {
			best, bestFit, tied = i, fit, false
		} else if fit > 0 && fit == bestFit {
			tied = true
		}
	}
	if tied || bestFit == 0 && (object == "" || len(executes) == 0) {
		return batchExecuteChoice{}, false
	}
	if bestFit == 0 {
		return batchExecuteChoice{}, true
	}
	return batchExecuteChoice{method: executes[best], runs: true}, true
}

// batchChunkObject is the one object that all records of a chunk belong to,
// SObject for records of several objects, or "" when a row is no record.
func (vm *VM) batchChunkObject(chunk []Value) string {
	object, last := "", ""
	for _, row := range chunk {
		if row.Kind != ValueObject || row.classInstance {
			return ""
		}
		if last != "" && row.Type == last {
			continue
		}
		name, ok := vm.resolveObjectName(row.Type)
		if !ok {
			return ""
		}
		switch last = row.Type; {
		case object == "":
			object = name
		case !strings.EqualFold(object, name):
			object = "SObject"
		}
	}
	return object
}

// batchChunkType is the runtime list type of one execute chunk, or "" to let
// the scope parameter type it. Native API 62.0 and 67.0, values of
// "instanceof List<Object>|instanceof List<SObject>":
//   - a QueryLocator start under Batchable<Object> or Batchable<SObject> gives
//     a List<SObject> for List and Iterable scopes: H1K1L, H1K1LC, H1K1S,
//     H1K1SC (true|true);
//   - another start with an Iterable scope gives a List<T>: PB01, H1K1PC,
//     H1K1P1, H1K1P2 (Object, true|false), H1K1M1C (String, true|false),
//     H1K1M2C, H1K1M3 (SObject, true|true).
//
// Other Batchable types have no captured row and keep the parameter's type.
func batchChunkType(itemType string, locatorStart bool, method Method) string {
	if len(method.Params) == 0 {
		return ""
	}
	item := strings.ToLower(canonicalRuntimePlatformType(itemType))
	if locatorStart && (item == "object" || item == "sobject") {
		return "List<SObject>"
	}
	if strings.EqualFold(collectionBase(method.Params[len(method.Params)-1].Type), "Iterable") {
		switch item {
		case "object", "string", "sobject":
			return "List<" + canonicalRuntimePlatformType(itemType) + ">"
		}
	}
	return ""
}

func batchExecuteArgs(method Method, scope []Value, jobID, chunkType string) []Value {
	chunk := List(scope...)
	chunk.Type = chunkType
	switch len(method.Params) {
	case 0:
		return nil
	case 1:
		return []Value{chunk}
	default:
		return []Value{asyncContext("Database.BatchableContext", jobID), chunk}
	}
}
func asyncContext(typeName, jobID string) Value {
	ctx := Object(typeName)
	if jobID != "" {
		ctx.Fields["JobId"] = platformScalar("Id", apexIDTo18(jobID))
	}
	return ctx
}
func finalizerContext(jobID string, parentErr error) Value {
	ctx := asyncContext("FinalizerContextImpl", jobID)
	ctx.Fields["Result"] = parentJobResultValue("SUCCESS")
	ctx.Fields["Exception"] = Null
	if parentErr != nil {
		ctx.Fields["Result"] = parentJobResultValue("UNHANDLED_EXCEPTION")
		exception := Object("Exception")
		exception.Fields["message"] = String(parentErr.Error())
		// F01/F02: FinalizerContext retains the thrown exception's concrete
		// type, message and stack, for custom and runtime-generated exceptions.
		var thrown *apexThrowError
		if errors.As(parentErr, &thrown) {
			exception = annotateException(cloneValueDetachedPreserveRefs(thrown.value), thrown.stack)
		}
		ctx.Fields["Exception"] = exception
	}
	return ctx
}
func parentJobResultValue(name string) Value {
	value := Value{Kind: ValueObject, Type: "ParentJobResult", Text: name}
	value.Fields = map[string]Value{"ordinal": Int(0)}
	if name == "UNHANDLED_EXCEPTION" {
		value.Fields["ordinal"] = Int(1)
	}
	return value
}
func schedulableContext(jobID string) Value {
	ctx := Object("SchedulableContext")
	if jobID != "" {
		ctx.Fields["TriggerId"] = platformScalar("Id", apexIDTo18(cronTriggerID(jobID)))
	}
	return ctx
}
func cronTriggerID(jobID string) string {
	return strings.Replace(jobID, "707", "08e", 1)
}
func (vm *VM) nextAsyncJobID() string {
	sequence := &vm.localAsyncSeq
	if vm.testContext != nil {
		sequence = &vm.testContext.JobSeq
	}
	if vm.Org != nil && vm.Org.IDSequences["AsyncApexJob"] > uint64(*sequence) {
		*sequence = int(vm.Org.IDSequences["AsyncApexJob"])
	}
	for {
		*sequence++
		id := fmt.Sprintf("707%012d", *sequence)
		// Older org snapshots have job rows without an allocation sequence.
		// Deleted rows still reserve their identity, as do retained details.
		if vm.asyncRecordIDExists("AsyncApexJob", id) ||
			vm.asyncRecordIDExists("CronTrigger", cronTriggerID(id)) ||
			vm.asyncRecordIDExists("CronJobDetail", cronJobDetailID(id)) {
			continue
		}
		if vm.Org != nil {
			vm.recordIsolationJournalSequence("AsyncApexJob")
			if vm.Org.IDSequences == nil {
				vm.Org.IDSequences = make(map[string]uint64)
			}
			vm.Org.IDSequences["AsyncApexJob"] = uint64(*sequence)
		}
		return id
	}
}

func (vm *VM) asyncRecordIDExists(objectName, id string) bool {
	if vm.Org == nil {
		return false
	}
	records := vm.Org.Objects[objectName].Records
	if len(records) == 0 {
		return false
	}
	if _, exists := records[storage.ID(id)]; exists {
		return true
	}
	_, exists := records[storage.ID(apexIDTo18(id))]
	return exists
}
func (vm *VM) recordAsyncJob(job AsyncJob, status, detail string) {
	if vm.Org == nil || job.Kind == "FlowAsyncPath" || job.Kind == platformEventFlowJobKind || job.Kind == publishCallbackJobKind {
		return
	}
	if job.Kind == "Future" && vm.testContext != nil {
		// A test sees no row of its futures.
		// NATIVE apextest/testdata/conformance/test-failed-jobs/org.tsv FjbPairFutureTest FjbViewTest.future* isTest 50.0, 62.0, 67.0, 68.0
		return
	}
	vm.ensureAsyncObjects()
	vm.writeAsyncRow("AsyncApexJob", storage.ID(job.ID), func(record *storage.Record, _ bool) bool {
		vm.projectAsyncJob(record, job, status, detail)
		return true
	})
}

func (vm *VM) projectAsyncJob(record *storage.Record, job AsyncJob, status, detail string) {
	if record.System.CreatedDate == "" {
		record.System.CreatedDate = vm.fakeNow.Format(time.RFC3339)
	}
	if record.System.CreatedByID == "" {
		record.System.CreatedByID = storage.ID(vm.currentUserInfoField("Id", storage.DefaultUserID))
		if job.Kind == "ScheduledBatch" && job.RunAsUser.Kind != "" {
			// Test.stopTest makes the row, as the user of the schedule.
			// NATIVE apextest/testdata/conformance/release_review_rows/org.tsv RvwA13 isTest 50.0, 58.0, 59.0, 62.0, 67.0, 68.0
			record.System.CreatedByID = storage.ID(stringField(job.RunAsUser, "Id"))
		}
	}
	record.System.LastModifiedDate = vm.fakeNow.Format(time.RFC3339)
	record.System.LastModifiedByID = record.System.CreatedByID
	record.System.SystemModstamp = record.System.LastModifiedDate
	className := vm.asyncClassName(job)
	apexClassID := vm.recordApexClass(className)
	record.Fields["Status"] = storage.StringValue(status)
	record.Fields["JobType"] = storage.StringValue(asyncJobType(job))
	record.Fields["ApexClassId"] = storage.IDValue(apexClassID)
	record.Fields["ApexClassName"] = storage.StringValue(className)
	record.Fields["MethodName"] = storage.StringValue(asyncMethodName(job))
	// Queueable dispatch still uses execute; its catalog method facet is a
	// separate, nullable value. In a test it is null for every kind of job.
	// NATIVE apextest/testdata/conformance/test-failed-jobs/org.tsv FjbViewTest isTest 50.0, 62.0, 67.0, 68.0
	// So is a batch's outside a test.
	// NATIVE job_log_kinds internal/server/testdata/job_log_kinds/jobs.tsv batch 62.0,68.0
	if job.Kind == "Queueable" || vm.testContext != nil || asyncJobType(job) == "BatchApex" && vm.batchRowsAllow(job) {
		record.Fields["MethodName"] = storage.NullValue()
	}
	if job.Kind == "ScheduledApex" || job.Kind == "ScheduledBatch" {
		record.Fields["CronTriggerId"] = storage.IDValue(storage.ID(cronTriggerID(job.ID)))
	} else {
		delete(record.Fields, "CronTriggerId")
	}
	if job.ParentJobID != "" {
		record.Fields["ParentJobId"] = storage.IDValue(storage.ID(job.ParentJobID))
	} else {
		delete(record.Fields, "ParentJobId")
	}
	if job.LastProcessed != "" {
		record.Fields["LastProcessed"] = storage.StringValue(job.LastProcessed)
	} else {
		delete(record.Fields, "LastProcessed")
	}
	if job.LastProcessedOffset != 0 {
		record.Fields["LastProcessedOffset"] = storage.IntegerValue(int64(job.LastProcessedOffset))
	} else {
		delete(record.Fields, "LastProcessedOffset")
	}
	if !job.NotBefore.IsZero() {
		record.Fields["NotBefore"] = storage.DateTimeValue(job.NotBefore.Format(time.RFC3339))
	} else {
		delete(record.Fields, "NotBefore")
	}
	for _, field := range []string{"JobItemsProcessed", "NumberOfErrors"} {
		if _, exists := record.Fields[field]; !exists {
			record.Fields[field] = storage.IntegerValue(0)
		}
	}
	if existing, ok := record.Fields["TotalJobItems"]; ok && existing.Kind == storage.ValueInteger && asyncJobType(job) == "BatchApex" {
		record.Fields["TotalJobItems"] = existing
	} else {
		record.Fields["TotalJobItems"] = storage.IntegerValue(int64(asyncTotalItems(job)))
	}
	// A batch job's text is cut to the 255 characters of its field.
	// NATIVE batch_stateful internal/gladecli/testdata/conformance/batch_stateful/org.tsv dml 62.0,68.0
	if asyncJobType(job) == "BatchApex" && vm.testContext == nil && vm.batchRowsAllow(job) {
		if short, err := abbreviateApexString(detail, 0, 255); err == nil {
			detail = short
		}
	}
	if status == "Completed" {
		record.Fields["JobItemsProcessed"] = record.Fields["TotalJobItems"]
		record.Fields["NumberOfErrors"] = storage.IntegerValue(0)
		if detail != "" {
			record.Fields["ExtendedStatus"] = storage.StringValue(detail)
		}
		record.Fields["CompletedDate"] = storage.DateTimeValue(vm.fakeNow.Format(time.RFC3339))
	} else if status == "Failed" {
		record.Fields["NumberOfErrors"] = storage.IntegerValue(1)
		record.Fields["ExtendedStatus"] = storage.StringValue(detail)
		record.Fields["CompletedDate"] = storage.DateTimeValue(vm.fakeNow.Format(time.RFC3339))
	} else if status == "Aborted" {
		if detail != "" {
			record.Fields["ExtendedStatus"] = storage.StringValue(detail)
		}
		record.Fields["CompletedDate"] = storage.DateTimeValue(vm.fakeNow.Format(time.RFC3339))
	} else {
		delete(record.Fields, "CompletedDate")
	}
}

func (vm *VM) recordBatchWorkerJob(parent AsyncJob, chunkIndex, processedItems int, chunk []Value, status, detail string) {
	if vm.Org == nil || asyncJobType(parent) != "BatchApex" || len(chunk) == 0 {
		return
	}
	worker := parent
	worker.ID = batchWorkerJobID(parent.ID, chunkIndex)
	worker.Kind = "BatchApexWorker"
	worker.ParentJobID = parent.ID
	worker.LastProcessed = batchLastProcessedID(chunk)
	worker.LastProcessedOffset = processedItems
	vm.recordAsyncJob(worker, status, detail)
	vm.recordAsyncJobTotals(worker, len(chunk), batchWorkerProcessedItems(status, len(chunk)), batchWorkerErrorCount(status))
}

// recordTestBatchWorker shows the worker of a batch with a QueryLocator. A test
// sees no worker of any other batch.
// NATIVE apextest/testdata/conformance/test-failed-jobs/org.tsv FjbMoreTest.locator* isTest 50.0, 62.0, 67.0, 68.0
func (vm *VM) recordTestBatchWorker(parent AsyncJob, id string, chunk []Value, status string) {
	worker := parent
	worker.ID = id
	worker.Kind = "BatchApexWorker"
	worker.ParentJobID = parent.ID
	worker.LastProcessed, worker.LastProcessedOffset = "000000000000000", -1
	done := 0
	if status == "Completed" {
		worker.LastProcessed, worker.LastProcessedOffset, done = batchLastProcessedID(chunk), len(chunk), 1
	}
	vm.recordAsyncJob(worker, status, "")
	vm.recordAsyncJobTotals(worker, 1, done, 0)
}

func batchWorkerJobID(parentID string, index int) string {
	sum := sha1.Sum([]byte(parentID + ":" + strconv.Itoa(index)))
	return "707" + hex.EncodeToString(sum[:])[:12]
}

func batchLastProcessedID(chunk []Value) string {
	if len(chunk) == 0 {
		return ""
	}
	last := chunk[len(chunk)-1]
	if last.Kind == ValueObject {
		if id := sObjectIDFromFields(last.Fields); id != "" {
			return string(id)
		}
	}
	if text, ok := idValueText(last); ok {
		return text
	}
	return ""
}

func batchWorkerProcessedItems(status string, chunkSize int) int {
	if status == "Completed" {
		return chunkSize
	}
	return 0
}

func batchWorkerErrorCount(status string) int {
	if status == "Failed" {
		return 1
	}
	return 0
}

func (vm *VM) recordAsyncJobTotals(job AsyncJob, total, processed, errors int) {
	if vm.Org == nil {
		return
	}
	vm.ensureAsyncObjects()
	vm.writeAsyncRow("AsyncApexJob", storage.ID(job.ID), func(record *storage.Record, _ bool) bool {
		record.Fields["TotalJobItems"] = storage.IntegerValue(int64(total))
		record.Fields["JobItemsProcessed"] = storage.IntegerValue(int64(processed))
		record.Fields["NumberOfErrors"] = storage.IntegerValue(int64(errors))
		return true
	})
}
func (vm *VM) recordCronTrigger(job AsyncJob, state string) {
	if vm.Org == nil {
		return
	}
	vm.ensureAsyncObjects()
	vm.writeAsyncRow("CronTrigger", storage.ID(cronTriggerID(job.ID)), func(record *storage.Record, exists bool) bool {
		vm.projectCronTrigger(record, exists, job, state)
		return true
	})
	vm.recordCronJobDetail(job)
}

func (vm *VM) projectCronTrigger(record *storage.Record, exists bool, job AsyncJob, state string) {
	record.Fields["State"] = storage.StringValue(state)
	record.Fields["CronExpression"] = storage.StringValue(job.Cron)
	record.Fields["CronJobDetailId"] = storage.IDValue(storage.ID(cronJobDetailID(job.ID)))
	record.Fields["TimesTriggered"] = storage.IntegerValue(0)
	if !exists {
		if ownerID := vm.currentUserID(); ownerID != "" {
			record.Fields["OwnerId"] = storage.IDValue(storage.ID(ownerID))
			// NATIVE apextest/testdata/conformance/release_review_rows/org.tsv RvwA5, RvwA12, RvwA19 isTest 50.0, 58.0, 59.0, 62.0, 67.0, 68.0
			record.System.CreatedByID = storage.ID(ownerID)
		}
		if job.Kind == "ScheduledBatch" {
			// Native scheduled-batch audit dates have second precision.
			record.System.CreatedDate = vm.fakeNow.Format(time.RFC3339)
		}
		record.Fields["StartTime"] = storage.DateTimeValue(formatPlatformDatetime(vm.fakeNow.Truncate(time.Second)))
		record.Fields["TimeZoneSidKey"] = storage.StringValue(vm.currentUserTimeZoneID())
	}
	if job.Kind == "ScheduledBatch" {
		record.Fields["CronExpression"] = storage.StringValue("SimpleTrigger")
		record.Fields["TimeZoneSidKey"] = storage.StringValue("GMT")
		if !exists {
			next := storage.DateTimeValue(formatPlatformDatetime(job.NotBefore.Truncate(time.Second)))
			record.Fields["NextFireTime"] = next
			record.Fields["StartTime"] = next
		}
	} else if nextFireTime, ok := cronNextFireTime(job.Cron, vm.cronClock()); ok {
		record.Fields["NextFireTime"] = storage.DateTimeValue(nextFireTime)
	}
	if strings.EqualFold(state, "Deleted") {
		delete(record.Fields, "NextFireTime")
	}
}

// cronClock returns the VM clock expressed in the running user's time zone,
// the zone in which scheduled cron expressions are evaluated.
func (vm *VM) cronClock() time.Time {
	location := time.UTC
	if zoneID := strings.TrimSpace(vm.currentUserTimeZoneID()); zoneID != "" {
		if loaded, err := storage.LoadTimeZone(zoneID); err == nil {
			location = loaded
		}
	}
	return vm.fakeNow.In(location)
}

func cronNextFireTime(expr string, now time.Time) (string, bool) {
	candidate, ok := cronNextFireDate(expr, now)
	if !ok {
		return "", false
	}
	return formatPlatformDatetime(candidate), true
}

func cronHasExplicitYear(expr string) bool {
	parts := strings.Fields(expr)
	return len(parts) == 7 && parts[6] != "*" && parts[6] != "?"
}

// Reject malformed schedules before recording a local job.
func validateScheduleCron(expr string) error {
	parts := strings.Fields(strings.ToUpper(expr))
	stringError := func(message string) error {
		return newExceptionError("System.StringException", message)
	}
	for i := 0; i < min(3, len(parts)); i++ {
		part := parts[i]
		if value, err := strconv.Atoi(part); err == nil {
			if i < 2 && (value < 0 || value > 59) {
				return stringError("Minute and Second values must be between 0 and 59")
			}
			if i == 2 && (value < 0 || value > 23) {
				return stringError("Hour values must be between 0 and 23")
			}
		} else if strings.IndexFunc(part, func(r rune) bool { return r >= 'A' && r <= 'Z' }) >= 0 {
			if len(part) > 3 {
				part = part[:3]
			}
			return stringError("Illegal characters for this position: '" + part + "'")
		} else if i < 2 {
			// Native scheduling rows require fixed seconds and minutes, even
			// when the hour is recurring.
			return stringError("Seconds and minutes must be specified as integers: " + expr)
		}
	}
	if len(parts) < 6 {
		return stringError("Unexpected end of expression.")
	}
	if parts[3] == "?" && parts[5] == "?" {
		return stringError("'?' can only be specified for Day-of-Month -OR- Day-of-Week.")
	}
	if parts[3] != "?" && parts[5] != "?" {
		return stringError("Support for specifying both a day-of-week AND a day-of-month parameter is not implemented.")
	}
	// time.Date normalizes impossible dates; registration must reject them.
	day, dayErr := strconv.Atoi(parts[3])
	month, monthErr := strconv.Atoi(parts[4])
	if dayErr == nil && monthErr == nil && len(parts) == 7 {
		year, yearErr := strconv.Atoi(parts[6])
		if yearErr == nil {
			date := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
			if date.Year() != year || int(date.Month()) != month || date.Day() != day {
				return newExceptionError("System.AsyncException", "Based on configured schedule, the given trigger 'SCHEDULED_APEX_JOB_TYPE.000000000000000' will never fire.")
			}
		}
	}
	return nil
}

// cronIsFixedDate identifies the numeric, one-shot date form.
func cronIsFixedDate(expr string) bool {
	parts := strings.Fields(expr)
	if len(parts) != 7 || (parts[5] != "?" && parts[5] != "*") {
		return false
	}
	for _, i := range []int{0, 1, 2, 3, 4, 6} {
		if _, err := strconv.Atoi(parts[i]); err != nil {
			return false
		}
	}
	return true
}

func cronNextFireDate(expr string, now time.Time) (time.Time, bool) {
	parts := strings.Fields(expr)
	if len(parts) != 6 && len(parts) != 7 {
		return time.Time{}, false
	}
	// The documented scheduler grammar keeps seconds and minutes fixed.
	sec, err := strconv.Atoi(parts[0])
	if err != nil || sec < 0 || sec > 59 {
		return time.Time{}, false
	}
	minute, err := strconv.Atoi(parts[1])
	if err != nil || minute < 0 || minute > 59 {
		return time.Time{}, false
	}
	hours, ok := cronFieldValues(parts[2], 0, 23, false, nil)
	if !ok {
		return time.Time{}, false
	}
	// L in the day-of-month field selects the last day of each month.
	lastDay := strings.EqualFold(parts[3], "L")
	dayPart := parts[3]
	if lastDay {
		dayPart = "*"
	}
	days, ok := cronFieldValues(dayPart, 1, 31, true, nil)
	if !ok {
		return time.Time{}, false
	}
	months, ok := cronFieldValues(parts[4], 1, 12, false, []string{"JAN", "FEB", "MAR", "APR", "MAY", "JUN", "JUL", "AUG", "SEP", "OCT", "NOV", "DEC"})
	if !ok {
		return time.Time{}, false
	}
	weekdays, ok := cronFieldValues(parts[5], 1, 7, true, []string{"SUN", "MON", "TUE", "WED", "THU", "FRI", "SAT"})
	if !ok {
		return time.Time{}, false
	}
	yearPart := "*"
	if len(parts) == 7 {
		yearPart = parts[6]
	}
	// Preserve the existing year domain, including fixed dates beyond 2099.
	years, ok := cronFieldValues(yearPart, 1970, 9999, false, nil)
	if !ok {
		return time.Time{}, false
	}
	location := now.Location()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, location)
	// Keep the existing search horizon for recurring schedules. Explicit year
	// sets can be sparse and must be searched even beyond that horizon.
	end := start.AddDate(0, 0, 3660)
	for _, year := range years {
		if year < now.Year() {
			continue
		}
		if yearPart == "*" && year > end.Year() {
			break
		}
		for _, month := range months {
			for _, day := range days {
				candidateDay := time.Date(year, time.Month(month), day, 0, 0, 0, 0, location)
				if candidateDay.Month() != time.Month(month) || candidateDay.Before(start) {
					continue
				}
				if yearPart == "*" && !candidateDay.Before(end) {
					continue
				}
				if lastDay && candidateDay.AddDate(0, 0, 1).Month() == candidateDay.Month() {
					continue
				}
				if !slices.Contains(weekdays, salesforceCronWeekday(candidateDay)) {
					continue
				}
				for _, hour := range hours {
					candidate, exists := cronWallTime(year, time.Month(month), day, hour, minute, sec, location)
					if exists && candidate.After(now) {
						return candidate, true
					}
				}
			}
		}
	}
	return time.Time{}, false
}

// A missing local time does not fire. An overlapping local time uses the later
// instant, which is standard time at the Los Angeles autumn transition.
func cronWallTime(year int, month time.Month, day, hour, minute, second int, location *time.Location) (time.Time, bool) {
	wall := time.Date(year, month, day, hour, minute, second, 0, time.UTC)
	if wall.Year() != year || wall.Month() != month || wall.Day() != day {
		return time.Time{}, false
	}
	guess := time.Date(year, month, day, hour, minute, second, 0, location)
	var latest time.Time
	for _, delta := range []time.Duration{-24 * time.Hour, 0, 24 * time.Hour} {
		_, offset := guess.Add(delta).Zone()
		candidate := wall.Add(-time.Duration(offset) * time.Second).In(location)
		if candidate.Year() == year && candidate.Month() == month && candidate.Day() == day && candidate.Hour() == hour && candidate.Minute() == minute && candidate.Second() == second && (latest.IsZero() || candidate.After(latest)) {
			latest = candidate
		}
	}
	return latest, !latest.IsZero()
}

// cronFieldValues evaluates the documented list, range, wildcard and increment
// operators into an ordered set. Calendar-relative W/# selectors are outside
// this field-domain evaluator; the caller handles day-of-month L. Registration
// validation is deliberately separate.
// https://developer.salesforce.com/docs/atlas.en-us.apexcode.meta/apexcode/apex_scheduler.htm
func cronFieldValues(part string, minValue, maxValue int, questionWildcard bool, names []string) ([]int, bool) {
	part = strings.ToUpper(part)
	if questionWildcard && part == "?" {
		part = "*"
	}
	valueOf := func(text string) (int, bool) {
		for i, name := range names {
			if text == name {
				return minValue + i, true
			}
		}
		value, err := strconv.Atoi(text)
		return value, err == nil && value >= minValue && value <= maxValue
	}
	selected := make([]bool, maxValue+1)
	for _, item := range strings.Split(part, ",") {
		base, increment, stepped := strings.Cut(item, "/")
		step := 1
		if stepped {
			var err error
			step, err = strconv.Atoi(increment)
			if err != nil || step < 1 || step > maxValue-minValue+1 {
				return nil, false
			}
		}
		first, last := minValue, maxValue
		if base != "*" {
			left, right, ranged := strings.Cut(base, "-")
			var ok bool
			first, ok = valueOf(left)
			if !ok {
				return nil, false
			}
			if ranged {
				last, ok = valueOf(right)
				if !ok || last < first {
					return nil, false
				}
			} else if !stepped {
				last = first
			}
		}
		for value := first; value <= last; value += step {
			selected[value] = true
		}
	}
	var values []int
	for value := minValue; value <= maxValue; value++ {
		if selected[value] {
			values = append(values, value)
		}
	}
	return values, len(values) != 0
}
func salesforceCronWeekday(value time.Time) int {
	weekday := int(value.Weekday()) + 1
	if weekday == 8 {
		return 1
	}
	return weekday
}
func (vm *VM) recordCronJobDetail(job AsyncJob) {
	if vm.Org == nil || job.Name == "" {
		return
	}
	vm.writeAsyncRow("CronJobDetail", storage.ID(cronJobDetailID(job.ID)), func(record *storage.Record, exists bool) bool {
		if exists {
			return false
		}
		record.Fields["Name"] = storage.StringValue(job.Name)
		record.Fields["JobType"] = storage.StringValue(cronJobType(job))
		return true
	})
}
func asyncClassName(job AsyncJob) string {
	if job.Method.ClassName != "" {
		return job.Method.ClassName
	}
	return job.Object.Type
}

// Catalog ownership is separate from the receiver used for method dispatch.
func (vm *VM) asyncClassName(job AsyncJob) string {
	name := asyncClassName(job)
	if job.Kind != "Queueable" {
		return name
	}
	class, known := vm.lookupClass(name)
	if !known && job.Object.Type != "" {
		class, known = vm.lookupClass(job.Object.Type)
	}
	if !known {
		return name
	}
	lexical := runtimeClassName(class)
	prefix := ""
	if class.Namespace != "" && hasPrefixFold(lexical, class.Namespace+".") {
		prefix = lexical[:len(class.Namespace)+1]
		lexical = lexical[len(prefix):]
	}
	if dot := strings.Index(lexical, "."); dot >= 0 {
		owner := prefix + lexical[:dot]
		if _, known := vm.lookupClass(owner); known {
			return owner
		}
	}
	return name
}
func asyncJobType(job AsyncJob) string {
	if job.Kind == "ScheduledBatch" {
		return "BatchApex"
	}
	return job.Kind
}
func asyncApexClassID(className string) string {
	sum := sha1.Sum([]byte(className))
	return "01p" + hex.EncodeToString(sum[:])[:12]
}
func cronJobDetailID(jobID string) string {
	sum := sha1.Sum([]byte(jobID))
	return "08a" + hex.EncodeToString(sum[:])[:12]
}
func cronJobType(job AsyncJob) string {
	if job.Kind == "ScheduledApex" || job.Kind == "ScheduledBatch" {
		return "7"
	}
	return "0"
}
func asyncMethodName(job AsyncJob) string {
	if job.Method.Name == "" {
		return "execute"
	}
	name := job.Method.Name
	if dot := strings.LastIndex(name, "."); dot >= 0 {
		return name[dot+1:]
	}
	return name
}
func asyncTotalItems(job AsyncJob) int {
	if asyncJobType(job) == "BatchApex" || job.Kind == "Queueable" || job.Kind == "ScheduledApex" {
		return 0
	}
	return 1
}

// bindTestScheduledReuse retains the already-collected payload separately from
// its cancelled Cron/AsyncApexJob rows. Only the proved one-predecessor,
// same-kind/same-class replacement is bound here.
func (vm *VM) bindTestScheduledReuse(job *AsyncJob) {
	if vm.testContext == nil || vm.testContext.Stopped || vm.testContext.Draining {
		return
	}
	found := -1
	for i, prior := range vm.testContext.AsyncJobs {
		if prior.Name != job.Name || prior.Kind != job.Kind || !strings.EqualFold(prior.Object.Type, job.Object.Type) {
			continue
		}
		if !prior.ScheduledAborted || prior.ScheduledReusedBy != "" {
			continue
		}
		if found >= 0 {
			return
		}
		found = i
	}
	if found < 0 {
		return
	}
	vm.updateQueuedAsyncJob(&vm.testContext.AsyncJobs[found], func(prior *AsyncJob) { prior.ScheduledReusedBy = job.ID })
	job.ScheduledReusedBy = job.ID
}

func (vm *VM) activeTestScheduledReuse(job AsyncJob) bool {
	if job.ScheduledReusedBy == "" || vm.testContext == nil {
		return false
	}
	for _, target := range vm.testContext.AsyncJobs {
		if target.ID == job.ScheduledReusedBy && !target.ScheduledAborted &&
			target.Kind == job.Kind && target.Name == job.Name &&
			strings.EqualFold(target.Object.Type, job.Object.Type) {
			return true
		}
	}
	return false
}

// futureMethodAllowsCallout reads callout=true from the @future annotation.
func futureMethodAllowsCallout(method Method) bool {
	for _, modifier := range method.Modifiers {
		if !strings.EqualFold(baseModifierName(modifier), "future") {
			continue
		}
		text := strings.ToLower(strings.Join(strings.Fields(modifier), ""))
		return strings.Contains(text, "callout=true")
	}
	return true
}

// apiVersionAtMost reports a known source API at or below major.
func apiVersionAtMost(raw string, major int) bool {
	value, ok := apexversion.Major(raw)
	return ok && value <= major
}
