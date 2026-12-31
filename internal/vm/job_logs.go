package vm

import (
	"cmp"
	"errors"
	"math"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/trace"
)

// Each asynchronous job, each Finalizer and each run of event triggers writes a
// log of its own, and the log of the submitting transaction holds none of their
// lines.
// NATIVE job_logs internal/server/testdata/soap_job_logs/org.tsv anonymous 62.0,68.0

// eventTriggerLogKind is the log of event triggers, a transaction of their own.
const eventTriggerLogKind = "ApexTrigger"

// jobSegment is the part of a result that one job wrote. A part that lies inside
// another's, as a Finalizer's in its Queueable's, is taken from it.
type jobSegment struct {
	kind, name           string
	userID, username     string
	debugStart, debugEnd int
	traceStart, traceEnd int
	limits               Limits
	caps                 LimitCaps
	err                  error
	located              *RuntimeError // The error with the trigger frames it left.
	finalizer            bool          // A Queueable that attached one, or the Finalizer.
}

type jobLogCursor struct {
	result *Result
	index  int
	// depth counts the open transaction windows, windows the outermost ones
	// that the segment has had.
	depth, windows int
}

// JobLog is the log content of one job.
type JobLog struct {
	Kind, Name string
	// UserID is the user the job ran as: Automated Process for a job that an
	// event trigger submitted.
	UserID, Username string
	// Finalizer marks a Queueable that attached a Finalizer, and the Finalizer.
	Finalizer bool
	// Err is what ended the job, nil when it succeeded.
	Err    error
	Result Result
}

// beginJobLog marks what follows as a job's own, until the returned function,
// which takes the job's error. A run without a trace has no log and records
// nothing.
func (vm *VM) beginJobLog(result *Result, kind, name string, runAs Value) func(error) {
	if result == nil || !result.traceEnabled {
		return func(error) {}
	}
	// A batch that scheduleBatch queued logs as any batch does.
	if kind == "ScheduledBatch" {
		kind = "BatchApex"
	}
	previous := vm.jobLog
	first := len(result.jobs)
	if kind == "Finalizer" && previous.result == result {
		result.jobs[previous.index].finalizer = true
	}
	userID := cmp.Or(stringField(runAs, "Id"), vm.currentUserID())
	username := stringField(runAs, "Username")
	if username == "" && vm.Org != nil {
		if _, record, ok := storage.LookupRecordByID(vm.Org.Objects["User"].Records, storage.ID(userID)); ok {
			username = record.Fields["Username"].String
		}
	}
	result.jobs = append(result.jobs, jobSegment{kind: kind, name: name, userID: userID, username: username, debugStart: len(result.DebugEvents), traceStart: len(result.Trace), finalizer: kind == "Finalizer"})
	vm.jobLog = jobLogCursor{result: result, index: first}
	return func(err error) {
		segment := &result.jobs[vm.jobLog.index]
		segment.debugEnd, segment.traceEnd = len(result.DebugEvents), len(result.Trace)
		// The job's transactions report their own errors. One raised outside
		// them is this job's unless a job inside it (its Finalizer) failed.
		if err != nil && !slices.ContainsFunc(result.jobs[first:], func(s jobSegment) bool { return s.err != nil }) {
			segment.err = jobError(err)
		}
		vm.jobLog = previous
	}
}

// noteJobTriggerFault keeps where an event trigger failed, while its frame is
// still there: the error itself does not carry it.
func (vm *VM) noteJobTriggerFault(err error) {
	if vm.jobLog.result == nil {
		return
	}
	segment := &vm.jobLog.result.jobs[vm.jobLog.index]
	if segment.kind != eventTriggerLogKind {
		return
	}
	var thrown *apexThrowError
	if errors.As(err, &thrown) {
		stack := thrown.stack
		if len(stack) == 0 {
			stack = vm.rawStackFrames()
		}
		err = runtimeError(thrown.value, stack)
	}
	var fault *RuntimeError
	if errors.As(err, &fault) {
		located := *fault
		if len(located.Stack) == 0 || located.Stack[0].Line <= 0 {
			located.Stack = vm.stackFrames()
		}
		segment.located = &located
	}
}

// jobError gives an uncaught exception the form a log prints: with its stack
// and the qualified name of a platform type.
//
// NATIVE job_log_kinds internal/server/testdata/job_log_kinds/org.tsv batch_fail_start,event_fail,future_fail,queueable_fail 62.0,68.0
func jobError(err error) error {
	var retry *eventBusTriggerRetryError
	if errors.As(err, &retry) && retry.cause != nil {
		err = retry.cause
	}
	var thrown *apexThrowError
	if errors.As(err, &thrown) {
		err = runtimeError(thrown.value, thrown.stack)
	}
	var fault *RuntimeError
	if errors.As(err, &fault) && !fault.ExceptionFromClassInstance() {
		qualified := *fault
		qualified.Type = exceptionQualifiedTypeName(fault.Type)
		return &qualified
	}
	return err
}

// enterJobWindow opens a transaction of the running job. Each further one, as
// the callbacks of a batch are, has a log with its own counters.
func (vm *VM) enterJobWindow() {
	cursor := &vm.jobLog
	if cursor.result == nil {
		return
	}
	if cursor.depth == 0 {
		if cursor.windows > 0 {
			result := cursor.result
			segment := &result.jobs[cursor.index]
			segment.debugEnd, segment.traceEnd = len(result.DebugEvents), len(result.Trace)
			next := jobSegment{kind: segment.kind, name: segment.name, userID: segment.userID, username: segment.username, debugStart: len(result.DebugEvents), traceStart: len(result.Trace)}
			cursor.index = len(result.jobs)
			result.jobs = append(result.jobs, next)
		}
		cursor.windows++
	}
	cursor.depth++
}

// leaveJobWindow keeps the counters and the error of a job's transaction
// before its window closes.
func (vm *VM) leaveJobWindow(err error) {
	if vm.jobLog.result == nil {
		return
	}
	vm.jobLog.depth--
	if vm.jobLog.depth > 0 {
		return
	}
	segment := &vm.jobLog.result.jobs[vm.jobLog.index]
	// A failure that a part inside this one already reports stays there.
	if err != nil && !slices.ContainsFunc(vm.jobLog.result.jobs[vm.jobLog.index+1:], func(s jobSegment) bool { return s.err != nil }) {
		segment.err = jobError(err)
	}
	vm.sampleCPUTimeMS()
	previous := vm.currentAsyncKind
	vm.currentAsyncKind = segment.kind
	segment.limits, segment.caps = vm.limits, vm.limitCaps
	segment.caps.Callouts, segment.caps.QueueableJobs = vm.calloutLimit(), vm.queueableJobLimit()
	// NATIVE job_log_kinds internal/server/testdata/job_log_kinds/org.tsv batch 62.0,68.0
	if segment.kind == "BatchApex" && segment.caps.nativeDefaults {
		segment.caps.FutureCalls = 0
	}
	vm.currentAsyncKind = previous
}

// beginSubscriberLog gives the event triggers of a delivery a log of their own
// wherever the delivery runs, under the user they run as: user, or the current
// user when the org has no Automated Process user. The returned function takes
// their error, while the counters are still theirs.
func (vm *VM) beginSubscriberLog(result *Result, triggers []Trigger, user Value) func(error) {
	if result == nil || !result.traceEnabled || len(triggers) == 0 {
		return func(error) {}
	}
	// The code unit of the one trigger, as Salesforce names it.
	name := triggers[0].Name
	if len(triggers) == 1 {
		object := strings.TrimSuffix(strings.TrimSuffix(triggers[0].Object, "__c"), "__e")
		name += " on " + object + " trigger event " + triggerEventName(triggers[0].Timing, triggers[0].Operation) + "|__sfdc_trigger/" + triggers[0].Name
	} else {
		for _, trigger := range triggers[1:] {
			name += ", " + trigger.Name
		}
	}
	end := vm.beginJobLog(result, eventTriggerLogKind, name, user)
	return func(err error) {
		segment := &result.jobs[vm.jobLog.index]
		vm.sampleCPUTimeMS()
		segment.limits, segment.caps = vm.limits, vm.limitCaps
		if segment.located != nil && err != nil {
			err = segment.located
		}
		end(err)
	}
}

// countIntoJobLog runs work that a job does outside its transaction's window,
// as the iterator of a batch scope, and adds what it uses to the counters of
// the job's log, which holds its lines. What the VM counts is left alone.
func (vm *VM) countIntoJobLog(work func()) {
	if vm.jobLog.result == nil {
		work()
		return
	}
	before, cpu := vm.limits, vm.cpuBudgetUsed
	work()
	used := &vm.jobLog.result.jobs[vm.jobLog.index].limits
	used.Queries += vm.limits.Queries - before.Queries
	used.QueryRows += vm.limits.QueryRows - before.QueryRows
	used.SOSLQueries += vm.limits.SOSLQueries - before.SOSLQueries
	used.DMLStatements += vm.limits.DMLStatements - before.DMLStatements
	used.PublishImmediateDML += vm.limits.PublishImmediateDML - before.PublishImmediateDML
	used.DMLRows += vm.limits.DMLRows - before.DMLRows
	used.Callouts += vm.limits.Callouts - before.Callouts
	used.EmailInvokes += vm.limits.EmailInvokes - before.EmailInvokes
	used.FutureCalls += vm.limits.FutureCalls - before.FutureCalls
	used.QueueableJobs += vm.limits.QueueableJobs - before.QueueableJobs
	used.CPUTimeMS += (vm.cpuBudgetUsed - cpu) / cpuBudgetUnitsPerMillisecond
}

// SplitJobLogs returns the result with only the submitting transaction's debug
// lines and trace events, and one log for each job in the order they started.
func (result Result) SplitJobLogs() (Result, []JobLog) {
	if len(result.jobs) == 0 {
		return result, nil
	}
	debugOwner := make([]int, len(result.DebugEvents))
	traceOwner := make([]int, len(result.Trace))
	// Zero is the caller. A later, inner segment takes its part over.
	for i, segment := range result.jobs {
		for n := segment.debugStart; n < segment.debugEnd; n++ {
			debugOwner[n] = i + 1
		}
		for n := segment.traceStart; n < segment.traceEnd; n++ {
			traceOwner[n] = i + 1
		}
	}
	// One pass over the events and lines, whatever the number of parts.
	parts := make([]Result, len(result.jobs)+1)
	for i := range parts {
		parts[i] = result
		parts[i].jobs, parts[i].Trace, parts[i].DebugEvents, parts[i].Debug = nil, nil, nil, nil
	}
	next := 0
	// TracePos never falls from one line to the next, so the count of a part's
	// events ahead of a line is what the part holds when the pass gets there.
	takeDebug := func(position int) {
		for ; next < len(result.DebugEvents) && result.DebugEvents[next].TracePos <= position; next++ {
			event := result.DebugEvents[next]
			out := &parts[debugOwner[next]]
			event.TracePos = len(out.Trace)
			out.DebugEvents = append(out.DebugEvents, event)
			out.Debug = append(out.Debug, event.Message)
		}
	}
	for n, event := range result.Trace {
		takeDebug(n)
		owner := traceOwner[n]
		// The log of one trigger has that trigger as its code unit already.
		if owner > 0 && result.jobs[owner-1].kind == eventTriggerLogKind && strings.Contains(result.jobs[owner-1].name, "|__sfdc_trigger/") &&
			(event.Category == "apex.trigger" || event.Category == "apex.trigger.finished") {
			continue
		}
		out := &parts[owner]
		out.Trace = append(out.Trace, event)
	}
	takeDebug(math.MaxInt)
	jobs := make([]JobLog, 0, len(result.jobs))
	for i, segment := range result.jobs {
		out := parts[i+1]
		// A delivery whose triggers wrote their own log has nothing left to
		// show unless a Flow wrote something.
		if segment.kind == platformEventFlowJobKind && segment.err == nil && len(out.DebugEvents) == 0 &&
			i+1 < len(result.jobs) && result.jobs[i+1].kind == eventTriggerLogKind && result.jobs[i+1].traceEnd <= segment.traceEnd && result.jobs[i+1].debugEnd <= segment.debugEnd {
			continue
		}
		out.Limits, out.LimitCaps, out.LimitViolations = segment.limits, segment.caps, nil
		// Salesforce does not measure heap for these logs: they print zero.
		out.Limits.HeapSize = 0
		// A job that began past the trace bound says so too.
		if bound := result.traceBound(); segment.traceStart > bound && len(result.Trace) > bound {
			out.Trace = append([]trace.Event{result.Trace[bound]}, out.Trace...)
		}
		jobs = append(jobs, JobLog{Kind: segment.kind, Name: segment.name, UserID: segment.userID, Username: segment.username, Finalizer: segment.finalizer, Err: segment.err, Result: out})
	}
	return parts[0], jobs
}

// jobLogName is the code unit a job's log names.
func jobLogName(job AsyncJob) string {
	switch {
	case job.Kind == "ScheduledApex" && job.Name != "":
		// Salesforce names the code unit and the operation after the job.
		return job.Name
	case job.Kind == "Future":
		// The method's name may carry its class already.
		name := job.Method.Name
		if !strings.Contains(name, ".") {
			name = job.Method.ClassName + "." + name
		}
		return name + "()"
	case job.Object.Type != "":
		return job.Object.Type
	case job.Method.ClassName != "":
		return job.Method.ClassName
	default:
		return job.Kind
	}
}
