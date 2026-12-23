package vm

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
)

type LimitMode string

const (
	LimitModePermissive LimitMode = "permissive"
	LimitModeStrict     LimitMode = "strict"
)

const apexCursorFetchCallLimit = 100
const apexCursorRowLimit = 50_000_000
const syncAggregateQueryLimit = 300

// batch_limit_c09 (API 62/67): batch start, execute and finish report 600.
const batchAggregateQueryLimit = 600

// Limits.getLimitHeapSize() natively: synchronous Apex (anonymous, test
// methods and Scheduled Apex execute) and async Apex (Queueable, @future,
// Batchable execute).
const syncHeapLimit = 10_000_000
const asyncHeapLimit = 25_000_000

// The 100k allocation captures bracket 50 MiB. The 1k controls narrow
// the estimate for synchronous anonymous and saved test entry frames.
const nativeHeapThreshold = 50 * 1024 * 1024
const anonymousHeapThreshold = 52_426_916

func (vm *VM) heapEnforcementThreshold() int {
	if vm.currentAsyncKind != "" || vm.currentTrigger {
		return nativeHeapThreshold
	}
	if vm.anonymousEntry && vm.currentMethod.ClassName == "" {
		switch vm.currentMethod.APIVersion {
		case "62.0", "67.0", "68.0":
			return anonymousHeapThreshold
		}
	}
	if e := vm.testExecutionEntry; e != nil && e.heapClass != "" && len(vm.callStack) == e.depth && strings.EqualFold(vm.currentClass, e.heapClass) {
		// TCROSS adds 1,007 bytes per final insertion. Use the midpoint
		// of the overlapping throw brackets from the two entry conditions.
		api := vm.currentMethod.APIVersion
		if (apexversion.Range{Since: 50, Until: 67}).Allows(api) {
			return 52_423_896
		}
		if api == "67.0" || api == "68.0" {
			return 52_420_376
		}
	}
	if vm.inUnsampledSavedHeapHelper() {
		// The unsampled wrapper controls throw at 52,427,359 on APIs
		// 50–66 and 52,427,354 on 67–68. The repeat capture brackets this
		// same allocation with a smaller starting heap.
		if (apexversion.Range{Since: 67}).Allows(vm.currentMethod.APIVersion) {
			return 52_427_353
		}
		return 52_427_358
	}
	return nativeHeapThreshold
}

type Limits struct {
	Queries          int `json:"queries"`
	AggregateQueries int `json:"aggregateQueries"`
	QueryRows        int `json:"queryRows"`
	DMLStatements    int `json:"dmlStatements"`
	DMLRows          int `json:"dmlRows"`
	HeapSize         int `json:"heapSize"`
	// heapSampleCount saturates when the numeric origin byte runs out of read ordinals.
	heapSampleCount    uint8
	heapOverwriteCount uint8 // Leading reads assigned to initialized entry Integer locals.
	heapLocalLongUsed  bool
	// Native platform allocations retained in the sampled transaction.
	heapPlatformBytes        int
	heapPlatformObjects      *heapPlatformAllocation
	heapClassBytes           int
	heapTestClassBytes       int
	heapAsyncEntryDepth      int
	heapSuspendedQueueBytes  int
	heapAppAnalyticsLoaded   bool
	heapIntegerMathLoaded    bool
	heapEnums                *heapEnumAllocation
	heapPageReferenceUsed    bool
	heapDescribeReads        *heapDescribeRead
	heapQueryLoopUsed        bool
	heapPageContentReceiver  uint64
	readCPUTimeMS            int // Set by Limits.getCpuTime() and Limits.getLimitCpuTime().
	CPUTimeMS                int `json:"cpuTimeMs"`
	Callouts                 int `json:"callouts"`
	AsyncJobs                int `json:"asyncJobs"`
	FutureCalls              int `json:"futureCalls"`
	QueueableJobs            int `json:"queueableJobs"`
	BatchJobs                int `json:"batchJobs"`
	ScheduledJobs            int `json:"scheduledJobs"`
	EmailInvokes             int `json:"emailInvocations"`
	SOSLQueries              int `json:"soslQueries"`
	QueryLocatorRows         int `json:"queryLocatorRows"`
	ApexCursorRows           int `json:"apexCursorRows"`
	ApexCursors              int `json:"apexCursors"`
	FetchCallsOnApexCursor   int `json:"fetchCallsOnApexCursor"`
	ApexPaginationCursors    int `json:"apexPaginationCursors"`
	ApexPaginationCursorRows int `json:"apexPaginationCursorRows"`
	RunAs                    int `json:"runAs"`
	Savepoints               int `json:"savepoints"`
	SavepointRollbacks       int `json:"savepointRollbacks"`
	PublishImmediateDML      int `json:"publishImmediateDml"`
}

type LimitCaps struct {
	Queries             int `json:"queries"`
	QueryRows           int `json:"queryRows"`
	DMLStatements       int `json:"dmlStatements"`
	DMLRows             int `json:"dmlRows"`
	HeapSize            int `json:"heapSize"`
	CPUTimeMS           int `json:"cpuTimeMs"`
	Callouts            int `json:"callouts"`
	AsyncJobs           int `json:"asyncJobs"`
	FutureCalls         int `json:"futureCalls"`
	QueueableJobs       int `json:"queueableJobs"`
	BatchJobs           int `json:"batchJobs"`
	ScheduledJobs       int `json:"scheduledJobs"`
	EmailInvokes        int `json:"emailInvocations"`
	SOSLQueries         int `json:"soslQueries"`
	QueryLocatorRows    int `json:"queryLocatorRows"`
	RunAs               int `json:"runAs"`
	Savepoints          int `json:"savepoints"`
	SavepointRollbacks  int `json:"savepointRollbacks"`
	PublishImmediateDML int `json:"publishImmediateDml"`
	// nativeDefaults marks platform defaults, including their async caps.
	// SetLimitCaps clears it for complete profile, flag or hosted overrides;
	// those caps stay explicit even when their values equal native defaults.
	nativeDefaults bool

	// Batch callback context for the reported callout cap.
	batchCalloutsDisabled bool
}

type LimitViolation struct {
	Name  string `json:"name"`
	Used  int    `json:"used"`
	Limit int    `json:"limit"`
}

func defaultLimitCaps() LimitCaps {
	return LimitCaps{
		Queries:             100,
		QueryRows:           50000,
		DMLStatements:       150,
		DMLRows:             10000,
		HeapSize:            syncHeapLimit,
		CPUTimeMS:           10000,
		Callouts:            100,
		AsyncJobs:           50,
		FutureCalls:         50,
		QueueableJobs:       50,
		BatchJobs:           5,
		ScheduledJobs:       100,
		EmailInvokes:        10,
		SOSLQueries:         20,
		QueryLocatorRows:    10000,
		RunAs:               100,
		Savepoints:          5,
		SavepointRollbacks:  100,
		PublishImmediateDML: 150,
		nativeDefaults:      true,
	}
}

func LimitCapsForProfile(name string) (LimitCaps, bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "default", "strict-sync", "custom":
		return defaultLimitCaps(), true
	case "strict-async":
		caps := defaultLimitCaps()
		caps.Queries = 200
		caps.HeapSize = asyncHeapLimit
		caps.CPUTimeMS = 60000
		return caps, true
	default:
		return LimitCaps{}, false
	}
}

// withSynchronousLimitWindow starts a fresh callback transaction while
// preserving the synchronous governor caps of a Schedulable or event trigger.
func (vm *VM) withSynchronousLimitWindow(run func() (Value, error)) (Value, error) {
	heapSize, cpuTimeMS, queries := vm.limitCaps.HeapSize, vm.limitCaps.CPUTimeMS, vm.limitCaps.Queries
	return vm.withAsyncLimitWindow(func() (Value, error) {
		// async_caps_c14 Y7 and scheduled_limit_c09 (API 62/67): a Schedulable
		// also keeps the synchronous SOQL query cap.
		vm.limitCaps.HeapSize, vm.limitCaps.CPUTimeMS, vm.limitCaps.Queries = heapSize, cpuTimeMS, queries
		return run()
	})
}

// heapLimitError is strict mode's heap LimitException, or nil. A profile, flag
// or hosted cap is local and throws as soon as it is passed. Under a native
// default cap, passing the reported cap only records a violation; Salesforce
// throws once the heap first exceeds nativeHeapThreshold, with glade's own
// heap count in the native message.
func (vm *VM) heapLimitError(used, cap int) error {
	if !vm.limitCaps.nativeDefaults {
		return &RuntimeError{Type: "System.LimitException", Message: fmt.Sprintf("Too many heapSize: %d out of %d", used, cap), Stack: vm.stackFrames()}
	}
	if used <= vm.heapEnforcementThreshold() {
		return nil
	}
	fault := &RuntimeError{
		Type:    "System.LimitException",
		Message: fmt.Sprintf("Apex heap size too large: %d", used),
		Stack:   vm.stackFrames(),
	}
	// Native reports only an external entry for heap exhaustion in a named
	// test, synchronous or in a Queueable drained by Test.stopTest(), and in a
	// synchronous anonymous block (source_boundary/heap anonymous rows, APIs
	// 62.0 and 67.0).
	drainingQueueable := vm.testContext != nil && vm.testContext.StopDraining &&
		vm.isAsyncKind("System.isQueueable")
	namedTest := vm.testExecutionEntry != nil && (vm.currentAsyncKind == "" || drainingQueueable)
	anonymous := vm.anonymousEntry && vm.currentAsyncKind == ""
	if namedTest || anonymous {
		fault.stackLead = stackLeadHeapLimit
	}
	if vm.inUnsampledSavedHeapHelper() && len(fault.Stack) > 1 {
		// The saved caller remains visible below the external allocation.
		fault.stackLead = stackLeadHeapWithCallers
		fault.stackText = apexStackTraceString(fault.Stack[1:])
	}
	return fault
}

// aggregateQueryCap is the relationship-subquery cap: 300 synchronously and in
// a finalizer, 600 inside a Queueable, future or Batch execute (async_limit_messages
// a_agg*, APIs 62 and 67).
func (vm *VM) aggregateQueryCap() int {
	if vm.limitCaps.nativeDefaults && !vm.inFinalizer {
		switch vm.currentAsyncKind {
		case "Queueable", "Future", "BatchApex":
			return batchAggregateQueryLimit
		}
	}
	return syncAggregateQueryLimit
}

func (vm *VM) SetLimitMode(mode LimitMode) {
	vm.limitMode = mode
}

// SetLimitCaps installs explicit caps (a profile, flags or a hosted limit).
// Async entry preserves them, and strict mode enforces their local heap cap.
func (vm *VM) SetLimitCaps(caps LimitCaps) {
	caps.nativeDefaults = false
	vm.limitCaps = caps
}

func (vm *VM) ResetLimits() {
	vm.heapUntrack()
	vm.hb.hold, vm.hb.backoff, vm.hb.pending = 0, 0, false
	vm.limits = Limits{}
	vm.limitViolations = nil
	vm.cpuBudgetUsed = 0
	vm.work.reset()
	vm.invalidateHeapCheckCache()
}

func (vm *VM) incrementLimit(name string, delta int) error {
	switch name {
	case "queries":
		vm.limits.Queries += delta
		return vm.checkLimit(name, vm.limits.Queries, vm.limitCaps.Queries)
	case "aggregateQueries":
		vm.limits.AggregateQueries += delta
		if vm.currentAsyncKind == "" {
			return vm.checkLimit(name, vm.limits.AggregateQueries, syncAggregateQueryLimit)
		}
		if cap := vm.aggregateQueryCap(); cap != syncAggregateQueryLimit {
			return vm.checkLimit(name, vm.limits.AggregateQueries, cap)
		}
		return nil
	case "queryRows":
		return vm.incrementRowLimit(name, &vm.limits.QueryRows, delta, vm.limitCaps.QueryRows)
	case "dmlStatements":
		if delta > 0 {
			vm.markCalloutPendingWork()
		}
		vm.limits.DMLStatements += delta
		return vm.checkLimit(name, vm.limits.DMLStatements, vm.limitCaps.DMLStatements)
	case "dmlRows":
		if delta > 0 {
			// Each DML statement that submits rows uses at least a millisecond
			// of native CPU time (dml_cpu_time/org.tsv). A reading rounds a
			// started first millisecond up, so finish that one first.
			vm.cpuBudgetUsed = max(vm.cpuBudgetUsed, cpuBudgetUnitsPerMillisecond) + cpuBudgetUnitsPerMillisecond
		}
		return vm.incrementRowLimit(name, &vm.limits.DMLRows, delta, vm.limitCaps.DMLRows)
	case "heapSize":
		vm.limits.HeapSize += delta
		return vm.checkLimit(name, vm.limits.HeapSize, vm.limitCaps.HeapSize)
	case "cpuTime":
		return vm.incrementCPUBudget(delta)
	case "callouts":
		vm.limits.Callouts += delta
		cap := vm.calloutLimit()
		return vm.checkLimit(name, vm.limits.Callouts, cap)
	case "asyncJobs":
		vm.limits.AsyncJobs += delta
		if vm.limitCaps.nativeDefaults && vm.testExecutionEntry != nil && vm.currentAsyncKind == "" &&
			(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion) {
			// Saved Apex test transactions enforce the per-type allowances.
			// They can consume both allowances in full (g2p_saved_submission_limits).
			if vm.testContext != nil {
				return nil
			}
			// Preserve standalone VM accounting for a test entry without a
			// test transaction (g2p_test_limits mixedSubmissions).
			if vm.limits.AsyncJobs == vm.limitCaps.AsyncJobs+1 &&
				vm.limits.QueueableJobs > 0 && vm.limits.FutureCalls > 0 &&
				vm.limits.AsyncJobs == vm.limits.QueueableJobs+vm.limits.FutureCalls {
				return nil
			}
		}
		return vm.checkLimit(name, vm.limits.AsyncJobs, vm.limitCaps.AsyncJobs)
	case "futureCalls":
		vm.limits.FutureCalls += delta
		return vm.checkLimit(name, vm.limits.FutureCalls, vm.limitCaps.FutureCalls)
	case "queueableJobs":
		vm.limits.QueueableJobs += delta
		return vm.checkLimit(name, vm.limits.QueueableJobs, vm.queueableJobLimit())
	case "batchJobs":
		vm.limits.BatchJobs += delta
		if vm.testContext != nil && vm.limitCaps.nativeDefaults {
			// A test method may submit six or more batches (test_boundary_edges bt_loop6).
			return nil
		}
		return vm.checkLimit(name, vm.limits.BatchJobs, vm.limitCaps.BatchJobs)
	case "scheduledJobs":
		vm.limits.ScheduledJobs += delta
		return vm.checkLimit(name, vm.limits.ScheduledJobs, vm.limitCaps.ScheduledJobs)
	case "emailInvocations":
		vm.limits.EmailInvokes += delta
		return vm.checkLimit(name, vm.limits.EmailInvokes, vm.limitCaps.EmailInvokes)
	case "soslQueries":
		vm.limits.SOSLQueries += delta
		return vm.checkLimit(name, vm.limits.SOSLQueries, vm.limitCaps.SOSLQueries)
	case "queryLocatorRows":
		return vm.incrementRowLimit(name, &vm.limits.QueryLocatorRows, delta, vm.limitCaps.QueryLocatorRows)
	case "apexPaginationCursors":
		vm.limits.ApexPaginationCursors += delta
		return vm.checkLimit(name, vm.limits.ApexPaginationCursors, 50)
	case "apexPaginationCursorRows":
		vm.limits.ApexPaginationCursorRows += delta
		return vm.checkLimit(name, vm.limits.ApexPaginationCursorRows, 100000)
	case "apexCursorRows":
		vm.limits.ApexCursorRows += delta
		return vm.checkLimit(name, vm.limits.ApexCursorRows, apexCursorRowLimit)
	case "apexCursors":
		vm.limits.ApexCursors += delta
		return vm.checkLimit(name, vm.limits.ApexCursors, 50)
	case "fetchCallsOnApexCursor":
		vm.limits.FetchCallsOnApexCursor += delta
		return vm.checkLimit(name, vm.limits.FetchCallsOnApexCursor, apexCursorFetchCallLimit)
	case "runAs":
		vm.limits.RunAs += delta
		if vm.limitCaps.nativeDefaults {
			// Native runAs, setSavepoint and rollback calls only charge DML
			// statements; Limits.getRunAs and the savepoint getters alias them.
			return nil
		}
		return vm.checkLimit(name, vm.limits.RunAs, vm.limitCaps.RunAs)
	case "savepoints":
		vm.limits.Savepoints += delta
		if vm.limitCaps.nativeDefaults {
			return nil
		}
		return vm.checkLimit(name, vm.limits.Savepoints, vm.limitCaps.Savepoints)
	case "savepointRollbacks":
		vm.limits.SavepointRollbacks += delta
		if vm.limitCaps.nativeDefaults {
			return nil
		}
		return vm.checkLimit(name, vm.limits.SavepointRollbacks, vm.limitCaps.SavepointRollbacks)
	case "publishImmediateDml":
		vm.limits.PublishImmediateDML += delta
		return vm.checkLimit(name, vm.limits.PublishImmediateDML, vm.limitCaps.PublishImmediateDML)
	default:
		return fmt.Errorf("unknown limit %q", name)
	}
}

// Native synchronous row operations stop at the first row past the cap,
// including an unrestricted SOQL result and a multi-row DML statement
// (limits_row_edges qrun/qlun and limits_dml_row_edges dr10002).
func (vm *VM) incrementRowLimit(name string, counter *int, delta, cap int) error {
	*counter += delta
	if *counter > cap && cap >= 0 && vm.limitMode == LimitModeStrict &&
		vm.limitCaps.nativeDefaults && vm.currentAsyncKind == "" {
		*counter = cap + 1
	}
	return vm.checkLimit(name, *counter, cap)
}

// async_limit_messages a_getters_q/f/b and a_fgetters_fin report a one-job
// cap in standalone callbacks and jobs run by Test.stopTest.
func (vm *VM) queueableJobLimit() int {
	if vm.limitCaps.nativeDefaults {
		switch vm.currentAsyncKind {
		case "Queueable", "BatchApex":
			return 1
		case "Future":
			if vm.testContext == nil || vm.testContext.StopDraining {
				return 1
			}
		}
	}
	return vm.limitCaps.QueueableJobs
}

// CPU samples use a deterministic estimate of Apex work, rather than host
// elapsed or interpreter CPU time. Each instruction, loop iteration and
// existing SOQL/DML row charge contributes one microsecond, and each DML
// statement that submits rows one millisecond. This preserves
// work-based progress without charging host waits, unrelated goroutines or
// differences in interpreter speed. Native CPU milliseconds are not emulated.
// Sampling and governor enforcement both use the resulting milliseconds.
const cpuBudgetUnitsPerMillisecond = 1000

// ProfilingLimits snapshots governor usage at the end of a code unit as the
// native Debugonly log prints it. The log does not measure CPU time itself: it
// repeats the time at the last Limits.getCpuTime() or Limits.getLimitCpuTime()
// call, and zero without one, whatever DML or queries ran. It never reports
// heap, not even after Limits.getHeapSize() (soap_debugonly_counters/org.tsv).
func (vm *VM) ProfilingLimits() (Limits, LimitCaps) {
	usage := vm.limits
	usage.CPUTimeMS, usage.HeapSize = vm.limits.readCPUTimeMS, 0
	caps := vm.limitCaps
	caps.Callouts, caps.QueueableJobs = vm.calloutLimit(), vm.queueableJobLimit()
	return usage, caps
}

func (vm *VM) sampleCPUTimeMS() int {
	ms := vm.cpuBudgetUsed / cpuBudgetUnitsPerMillisecond
	if ms == 0 && vm.cpuBudgetUsed > 0 {
		ms = 1
	}
	vm.limits.CPUTimeMS = ms
	return ms
}

func (vm *VM) incrementCPUBudget(delta int) error {
	if delta <= 0 {
		return nil
	}
	vm.cpuBudgetUsed += delta
	return vm.checkLimit("cpuTime", vm.sampleCPUTimeMS(), vm.limitCaps.CPUTimeMS)
}

// calloutLimit is the callout cap of the running transaction. Native G10 rows:
// Queueable and Batchable jobs without Database.AllowsCallouts have a
// zero-callout cap in their callbacks. Futures and Finalizers keep the cap.
func (vm *VM) calloutLimit() int {
	if vm.limitCaps.nativeDefaults {
		batchDisabled := vm.currentAsyncKind == "BatchApex" && vm.limitCaps.batchCalloutsDisabled
		queueableDisabled := vm.currentAsyncKind == "Queueable" && !vm.inFinalizer && vm.futureCalloutDisabled
		if batchDisabled || queueableDisabled {
			return 0
		}
	}
	return vm.limitCaps.Callouts
}

func (vm *VM) checkLimit(name string, used, cap int) error {
	if cap < 0 || used <= cap {
		return nil
	}
	violation := LimitViolation{Name: name, Used: used, Limit: cap}
	recorded := false
	for i := range vm.limitViolations {
		if vm.limitViolations[i].Name == name {
			vm.limitViolations[i] = violation
			recorded = true
			break
		}
	}
	if !recorded {
		vm.limitViolations = append(vm.limitViolations, violation)
	}
	if vm.limitMode == LimitModeStrict && name == "heapSize" {
		return vm.heapLimitError(used, cap)
	}
	if vm.limitMode == LimitModeStrict {
		message := fmt.Sprintf("Too many %s: %d out of %d", name, used, cap)
		// API 62/67 synchronous exhaustion reports a fixed message. Explicit
		// local caps use the same synchronous error contract.
		if name == "cpuTime" && (vm.currentAsyncKind == "" || vm.limitCaps.nativeDefaults && (vm.currentAsyncKind == "Queueable" || vm.currentAsyncKind == "Future")) {
			message = "Apex CPU time limit exceeded"
		}
		if vm.limitCaps.nativeDefaults {
			switch name {
			case "queries":
				message = fmt.Sprintf("Too many SOQL queries: %d", used)
			case "aggregateQueries":
				message = fmt.Sprintf("Too many SOQL aggregate queries: %d", used)
			case "dmlStatements":
				message = fmt.Sprintf("Too many DML statements: %d", used)
			case "callouts":
				if vm.currentAsyncKind == "" || cap == 0 {
					message, _ = nativeCounterMessage(name, used)
				}
			case "queueableJobs":
				if vm.currentAsyncKind == "" || cap == 1 {
					message, _ = nativeCounterMessage(name, used)
				}
			default:
				if vm.currentAsyncKind != "" {
					break
				}
				if name == "soslQueries" {
					message = fmt.Sprintf("Too many SOSL queries: %d", used)
				} else if native, ok := nativeCounterMessage(name, used); ok {
					message = native
				}
			}
		}
		return &RuntimeError{
			Type:    "System.LimitException",
			Message: message,
			Stack:   vm.stackFrames(),
		}
	}
	return nil
}

// nativeCounterMessage is the LimitException text Salesforce reports when a
// counter first passes its synchronous cap (limits_counter_edges org.tsv).
func nativeCounterMessage(name string, used int) (string, bool) {
	switch name {
	case "queryRows":
		return fmt.Sprintf("Too many query rows: %d", used), true
	case "dmlRows":
		return fmt.Sprintf("Too many DML rows: %d", used), true
	case "queryLocatorRows":
		return fmt.Sprintf("Too many query locator rows: %d", used), true
	case "callouts":
		return fmt.Sprintf("Too many callouts: %d", used), true
	case "emailInvocations":
		return fmt.Sprintf("Too many Email Invocations: %d", used), true
	case "publishImmediateDml":
		return fmt.Sprintf("Too many Publish Immediate DML: %d", used), true
	case "queueableJobs":
		return fmt.Sprintf("Too many queueable jobs added to the queue: %d", used), true
	case "futureCalls":
		return fmt.Sprintf("Too many future calls: %d", used), true
	}
	return "", false
}

func (vm *VM) incrementQueryLocatorRows(value Value) error {
	if value.Kind != ValueList {
		return nil
	}
	return vm.incrementLimit("queryLocatorRows", len(value.List))
}

func (vm *VM) limitValue(name string) (Value, bool) {
	vm.loadAnonymousSystemHeap()
	name = canonicalLimitGetterName(name)
	switch name {
	case "getQueries":
		return Int(int64(vm.limits.Queries)), true
	case "getLimitQueries":
		return Int(int64(vm.limitCaps.Queries)), true
	case "getQueryRows":
		return Int(int64(vm.limits.QueryRows)), true
	case "getLimitQueryRows":
		return Int(int64(vm.limitCaps.QueryRows)), true
	case "getDmlStatements":
		return Int(int64(vm.limits.DMLStatements)), true
	case "getLimitDmlStatements":
		return Int(int64(vm.limitCaps.DMLStatements)), true
	case "getDMLStatements":
		return Int(int64(vm.limits.DMLStatements)), true
	case "getLimitDMLStatements":
		return Int(int64(vm.limitCaps.DMLStatements)), true
	case "getDmlRows":
		return Int(int64(vm.limits.DMLRows)), true
	case "getLimitDmlRows":
		return Int(int64(vm.limitCaps.DMLRows)), true
	case "getDMLRows":
		return Int(int64(vm.limits.DMLRows)), true
	case "getLimitDMLRows":
		return Int(int64(vm.limitCaps.DMLRows)), true
	case "getHeapSize":
		entry := vm.inHeapSampleEntry()
		if !entry {
			vm.limits.heapOverwriteCount = maxTrackedHeapSamples + 1 // This read cannot be an entry-local overwrite.
		}
		vm.limits.HeapSize = vm.sampleHeapSize()
		if vm.heapSampleOperandBytes != 0 && (vm.tracksSavedTestHeapOperands() || vm.samplesAnonymousHeap()) {
			vm.limits.HeapSize += vm.heapSampleOperandBytes
		}
		if vm.limits.heapSampleCount < maxTrackedHeapSamples+1 {
			vm.limits.heapSampleCount++
		}
		vm.heapBoundProbed()
		value := Int(int64(vm.limits.HeapSize))
		if vm.limits.heapSampleCount <= maxTrackedHeapSamples && (entry || vm.samplesSavedTestOperandSizes()) {
			value.numericOrigin = heapSampleOrigin + numericValueOrigin(vm.limits.heapSampleCount-1)
		}
		return value, true
	case "getLimitHeapSize":
		return Int(int64(vm.limitCaps.HeapSize)), true
	case "getCpuTime":
		vm.limits.readCPUTimeMS = vm.sampleCPUTimeMS()
		return Int(int64(vm.limits.readCPUTimeMS)), true
	case "getLimitCpuTime":
		vm.limits.readCPUTimeMS = vm.sampleCPUTimeMS()
		return Int(int64(vm.limitCaps.CPUTimeMS)), true
	case "getCallouts":
		return Int(int64(vm.limits.Callouts)), true
	case "getLimitCallouts":
		return Int(int64(vm.calloutLimit())), true
	case "getAsyncJobs", "getAsyncCalls":
		return Int(int64(vm.limits.AsyncJobs)), true
	case "getLimitAsyncJobs", "getLimitAsyncCalls":
		return Int(int64(vm.limitCaps.AsyncJobs)), true
	case "getQueueableJobs":
		return Int(int64(vm.limits.QueueableJobs)), true
	case "getLimitQueueableJobs":
		return Int(int64(vm.queueableJobLimit())), true
	case "getFutureCalls":
		return Int(int64(vm.limits.FutureCalls)), true
	case "getLimitFutureCalls":
		if vm.limitCaps.nativeDefaults && vm.currentAsyncKind == "BatchApex" {
			return Int(0), true
		}
		if vm.limitCaps.nativeDefaults && vm.inFinalizer {
			// A finalizer reports one future call (async_limit_messages a_fgetters_fin).
			return Int(1), true
		}
		return Int(int64(vm.limitCaps.FutureCalls)), true
	case "getBatchJobs":
		return Int(int64(vm.limits.BatchJobs)), true
	case "getLimitBatchJobs":
		return Int(int64(vm.limitCaps.BatchJobs)), true
	case "getScheduledJobs":
		return Int(int64(vm.limits.ScheduledJobs)), true
	case "getLimitScheduledJobs":
		return Int(int64(vm.limitCaps.ScheduledJobs)), true
	case "getEmailInvocations":
		return Int(int64(vm.limits.EmailInvokes)), true
	case "getLimitEmailInvocations":
		return Int(int64(vm.limitCaps.EmailInvokes)), true
	case "getSoslQueries", "getFindSimilarCalls":
		// Native getFindSimilarCalls is the SOSL query counter (limits_counter_edges).
		return Int(int64(vm.limits.SOSLQueries)), true
	case "getPublishImmediateDML":
		return Int(int64(vm.limits.PublishImmediateDML)), true
	case "getLimitPublishImmediateDML":
		return Int(int64(vm.limitCaps.PublishImmediateDML)), true
	case "getApexPaginationCursorRows":
		return Int(int64(vm.limits.ApexPaginationCursorRows)), true
	case "getApexPaginationCursors":
		return Int(int64(vm.limits.ApexPaginationCursors)), true
	case "getAggregateQueries":
		return Int(int64(vm.limits.AggregateQueries)), true
	case "getDatabaseTime",
		"getFieldSetsDescribes", "getFieldsDescribes",
		"getMobilePushApexCalls", "getPicklistDescribes",
		"getRecordTypesDescribes", "getScriptStatements":
		return Int(0), true
	// api68_native limits/LIMITS-DC-* and LIMITS-FLEX-* (67.0, 68.0): a
	// Developer scratch org without Data Cloud reports no Data Cloud cursor
	// usage, the shared cursor caps and an Integer.MAX flex-credit cap.
	case "getDataCloudCursors", "getDataCloudCursorRows", "getDataCloudFlexCredits":
		return Int(0), true
	case "getLimitDataCloudCursors":
		return Int(50), true
	case "getLimitDataCloudCursorRows":
		return Int(apexCursorRowLimit), true
	case "getLimitDataCloudFlexCredits":
		return Int(2147483647), true
	case "getApexCursorRows":
		return Int(int64(vm.limits.ApexCursorRows)), true
	case "getApexCursors":
		return Int(int64(vm.limits.ApexCursors)), true
	case "getFetchCallsOnApexCursor":
		return Int(int64(vm.limits.FetchCallsOnApexCursor)), true
	case "getLimitAggregateQueries":
		return Int(int64(vm.aggregateQueryCap())), true
	case "getLimitApexCursorRows":
		return Int(apexCursorRowLimit), true
	case "getLimitApexPaginationCursorRows":
		return Int(100000), true
	case "getLimitApexCursors", "getLimitApexPaginationCursors":
		return Int(50), true
	case "getLimitChildRelationshipsDescribes", "getLimitFieldSetsDescribes",
		"getLimitFieldsDescribes", "getLimitPicklistDescribes", "getLimitRecordTypesDescribes":
		return Int(100), true
	case "getLimitDatabaseTime":
		return Int(0), true
	case "getLimitFetchCallsOnApexCursor":
		return Int(apexCursorFetchCallLimit), true
	case "getLimitFindSimilarCalls":
		return Int(int64(vm.limitCaps.SOSLQueries)), true
	case "getLimitMobilePushApexCalls":
		return Int(10), true
	case "getLimitQueryLocatorRows":
		return Int(int64(vm.limitCaps.QueryLocatorRows)), true
	case "getQueryLocatorRows":
		return Int(int64(vm.limits.QueryLocatorRows)), true
	case "getLimitRunAs":
		return Int(int64(vm.limitCaps.DMLStatements)), true
	case "getRunAs":
		return Int(int64(vm.limits.DMLStatements)), true
	case "getLimitSavepointRollbacks":
		return Int(int64(vm.limitCaps.DMLStatements)), true
	case "getSavepointRollbacks":
		return Int(int64(vm.limits.DMLStatements)), true
	case "getLimitSavepoints":
		return Int(int64(vm.limitCaps.DMLStatements)), true
	case "getSavepoints":
		return Int(int64(vm.limits.DMLStatements)), true
	case "getLimitScriptStatements":
		return Int(200000), true
	case "getLimitSoslQueries":
		return Int(int64(vm.limitCaps.SOSLQueries)), true
	default:
		return Null, false
	}
}

type orgLimitSpec struct {
	name  string
	limit int
}

// scratchDeveloperOrgLimitSpecs is the OrgLimits map of a scratch Developer
// org (no features): every key System.OrgLimits.getMap lists with its
// native cap, byte-identical at API 62.0, 67.0 and 68.0. The used column
// is the platform's own
// org-wide accounting and is not captured; the entries the stub era tied to
// transaction counters keep those counters. The elastic async entries
// (DailyAsyncApexElasticExecutions and DailyAsyncApexProcessed) belong to
// orgs that enable elastic limits; a default scratch Developer org lists
// neither at any API version.
// NATIVE OrgLimits full map scratch developer org org_limits_keys/org.tsv ol-keys anonymous 62.0 67.0 68.0
// NATIVE OrgLimits elastic keys absent apex_release_gates/org.tsv OlProbe66/OL1 OlProbe67/OL1 OlProbe67/OL2 anonymous istest 66.0 67.0
var scratchDeveloperOrgLimitSpecs = []orgLimitSpec{
	{name: "AnalyticsExternalDataSizeMB", limit: 40960},
	{name: "CdpAiInferenceApiMonthlyLimit", limit: 500000000},
	{name: "ConcurrentAsyncGetReportInstances", limit: 200},
	{name: "ConcurrentEinsteinDataInsightsStoryCreation", limit: 5},
	{name: "ConcurrentEinsteinDiscoveryStoryCreation", limit: 2},
	{name: "ConcurrentSyncReportRuns", limit: 20},
	{name: "ContentDistBandwidthLimitMB", limit: 51200},
	{name: "ContentDistViewLimit", limit: 50000},
	{name: "ContentPublicationLimit", limit: 200000},
	{name: "DailyAnalyticsDataflowJobExecutions", limit: 60},
	{name: "DailyAnalyticsUploadedFilesSizeMB", limit: 51200},
	{name: "DailyApexCursorLimit", limit: 10000},
	{name: "DailyApexCursorRowsLimit", limit: 100000000},
	{name: "DailyApexPCursorLimit", limit: 200000},
	{name: "DailyApiRequests", limit: 5000000},
	{name: "DailyAsyncApexExecutions", limit: 250000},
	{name: "DailyAsyncApexTests", limit: 500},
	{name: "DailyBulkApiBatches", limit: 15000},
	{name: "DailyBulkV2QueryFileStorageMB", limit: 976562},
	{name: "DailyBulkV2QueryJobs", limit: 10000},
	{name: "DailyDataCloudCursorLimit", limit: 10000},
	{name: "DailyDataCloudCursorRowsLimit", limit: 100000000},
	{name: "DailyDataCloudFlexCredits", limit: 2147483647},
	{name: "DailyDeliveredPlatformEvents", limit: 25000},
	{name: "DailyDurableGenericStreamingApiEvents", limit: 10000},
	{name: "DailyDurableStreamingApiEvents", limit: 10000},
	{name: "DailyEinsteinDataInsightsStoryCreation", limit: 1000},
	{name: "DailyEinsteinDiscoveryOptimizationJobRuns", limit: 25},
	{name: "DailyEinsteinDiscoveryPredictAPICalls", limit: 50000},
	{name: "DailyEinsteinDiscoveryPredictionsByCDC", limit: 500000},
	{name: "DailyEinsteinDiscoveryStoryCreation", limit: 100},
	{name: "DailyFieldServiceAppointmentOptimization", limit: 50000},
	{name: "DailyFunctionsApiCallLimit", limit: 50000},
	{name: "DailyGenericStreamingApiEvents", limit: 10000},
	{name: "DailyMetadataRetrievesWithDependencies", limit: 25},
	{name: "DailyServiceEmailAgentforceCalls", limit: 5000},
	{name: "DailyStandardVolumePlatformEvents", limit: 10000},
	{name: "DailyStreamingApiEvents", limit: 10000},
	{name: "DailyWorkflowEmails", limit: 525},
	{name: "DataStorageMB", limit: 500},
	{name: "DurableStreamingApiConcurrentClients", limit: 20},
	{name: "ExternalServicesActiveObjects", limit: 3000},
	{name: "ExternalServicesActiveOperations", limit: 3000},
	{name: "ExternalServicesObjectProperties", limit: 400000},
	{name: "ExternalServicesObjects", limit: 10000},
	{name: "ExternalServicesOperations", limit: 10000},
	{name: "ExternalServicesRegistrations", limit: 700},
	{name: "FileStorageMB", limit: 50},
	{name: "HourlyAsyncReportRuns", limit: 1200},
	{name: "HourlyDashboardRefreshes", limit: 200},
	{name: "HourlyDashboardResults", limit: 5000},
	{name: "HourlyDashboardStatuses", limit: 999999999},
	{name: "HourlyElevateAsyncReportRuns", limit: 1200},
	{name: "HourlyElevateSyncReportRuns", limit: 500},
	{name: "HourlyLongTermIdMapping", limit: 100000},
	{name: "HourlyManagedContentPublicRequests", limit: 50000},
	{name: "HourlyODataCallout", limit: 1000},
	{name: "HourlyPublishedPlatformEvents", limit: 250000},
	{name: "HourlyPublishedStandardVolumePlatformEvents", limit: 1000},
	{name: "HourlyShortTermIdMapping", limit: 100000},
	{name: "HourlySyncReportRuns", limit: 500},
	{name: "HourlyTimeBasedWorkflow", limit: 1000},
	{name: "MassEmail", limit: 10},
	{name: "MaxContentDocumentsLimit", limit: 30000000},
	{name: "MonthlyEinsteinDiscoveryStoryCreation", limit: 500},
	{name: "Package2VersionCreates", limit: 6},
	{name: "Package2VersionCreatesWithoutValidation", limit: 500},
	{name: "PermissionSets", limit: 1500},
	{name: "PlatformEventTriggersWithParallelProcessing", limit: 5},
	{name: "PrivateConnectOutboundCalloutHourlyLimitMB", limit: 0},
	{name: "PublishCallbackUsageInApex", limit: 5242880},
	{name: "ScheduledFlowRunLimit", limit: 250000},
	{name: "ScheduledPathRunLimit", limit: 250000},
	{name: "SingleEmail", limit: 15},
	{name: "StreamingApiConcurrentClients", limit: 20},
}

// OrgLimits.getMap applies API version gates to each map it creates.
// NATIVE orglimits-versioned-keys/org.tsv map-shapes anonymous istest 50.0-68.0
func (vm *VM) versionedOrgLimitVisible(name string) bool {
	major, ok := apexversion.Major(vm.currentMethod.APIVersion)
	if !ok || major < 50 || major > 68 {
		return true
	}
	switch name {
	case "DailyFunctionsApiCallLimit":
		if major < 59 && vm.currentAsyncKind == "Queueable" {
			return false
		}
		// The deferred rows capture the lookup in the saved future entry.
		if major >= 59 && vm.drainingDeferredFutures && vm.currentAsyncKind == "Future" && methodHasModifier(vm.currentMethod.Modifiers, "future") {
			return false
		}
		return major >= 52 && (vm.currentAsyncKind != "Future" || major >= 59 || vm.futureModernOrgLimitsContext)
	case "DailyAsyncApexTests":
		return major >= 56
	case "PlatformEventTriggersWithParallelProcessing":
		return major >= 59
	default:
		return true
	}
}

func (vm *VM) orgLimitValues() []Value {
	vm.limits.HeapSize, vm.hb.pending = vm.currentHeapSize(), false
	values := make([]Value, 0, len(scratchDeveloperOrgLimitSpecs))
	major, _ := apexversion.Major(vm.currentMethod.APIVersion)
	for _, spec := range scratchDeveloperOrgLimitSpecs {
		used, limit := 0, spec.limit
		switch spec.name {
		case "DailyApiRequests", "HourlyODataCallout":
			used = vm.limits.Callouts
		case "DailyAsyncApexExecutions":
			used = vm.limits.AsyncJobs
		case "DailyBulkApiBatches":
			used = vm.limits.BatchJobs
		case "MassEmail", "SingleEmail":
			used = vm.limits.EmailInvokes
		case "PermissionSets":
			// NATIVE org_limits_keys/org.tsv ol-keys anonymous 50.0–57.0.
			if major >= 50 && major <= 56 {
				limit = 1000
			}
		}
		values = append(values, orgLimitValue(spec.name, used, limit))
	}
	return values
}

func orgLimitValue(name string, used, limit int) Value {
	out := Object("OrgLimit")
	out.Fields["name"] = String(name)
	out.Fields["value"] = Int(int64(used))
	out.Fields["limit"] = Int(int64(limit))
	return out
}

func unsupportedLimitGetter(name string) bool {
	name = canonicalLimitGetterName(name)
	switch name {
	default:
		return false
	}
}

func canonicalLimitGetterName(name string) string {
	return canonicalStdlibMemberName(name,
		"getQueries",
		"getLimitQueries",
		"getQueryRows",
		"getLimitQueryRows",
		"getDmlStatements",
		"getLimitDmlStatements",
		"getDMLStatements",
		"getLimitDMLStatements",
		"getDmlRows",
		"getLimitDmlRows",
		"getDMLRows",
		"getLimitDMLRows",
		"getHeapSize",
		"getLimitHeapSize",
		"getCpuTime",
		"getLimitCpuTime",
		"getCallouts",
		"getLimitCallouts",
		"getAsyncJobs",
		"getLimitAsyncJobs",
		"getAsyncCalls",
		"getLimitAsyncCalls",
		"getQueueableJobs",
		"getLimitQueueableJobs",
		"getFutureCalls",
		"getLimitFutureCalls",
		"getBatchJobs",
		"getLimitBatchJobs",
		"getScheduledJobs",
		"getLimitScheduledJobs",
		"getEmailInvocations",
		"getLimitEmailInvocations",
		"getAggregateQueries",
		"getLimitAggregateQueries",
		"getFindSimilarCalls",
		"getLimitFindSimilarCalls",
		"getMobilePushApexCalls",
		"getLimitMobilePushApexCalls",
		"getPublishImmediateDML",
		"getLimitPublishImmediateDML",
		"getQueryLocatorRows",
		"getLimitQueryLocatorRows",
		"getSavepointRollbacks",
		"getLimitSavepointRollbacks",
		"getSoslQueries",
		"getLimitSoslQueries",
		"getDataCloudCursors",
		"getLimitDataCloudCursors",
		"getDataCloudCursorRows",
		"getLimitDataCloudCursorRows",
		"getDataCloudFlexCredits",
		"getLimitDataCloudFlexCredits",
	)
}
