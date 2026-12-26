package vm

import "github.com/glade-sh/glade/internal/apexversion"

// Callout eligibility is transaction state, independent of governor counters.
// From API 60, rollback restores pending work. An active savepoint still blocks callouts.
type calloutPendingWork struct {
	pending             bool
	rolledBackTestWrite bool
	savepoints          map[string]bool
}

// SavedTestCalloutState belongs to one ordered run of a saved class. Each
// method still starts with its own transaction, savepoints and pending writes.
type SavedTestCalloutState struct {
	stopEventFlowWrite bool
}

func (vm *VM) SetSavedTestCalloutState(state *SavedTestCalloutState) {
	vm.testContext.calloutClassState = state
	vm.testContext.priorEventFlowWrite = state != nil && state.stopEventFlowWrite
}

func (vm *VM) checkCalloutAllowed() error {
	return vm.checkCalloutAllowedForRoute(false)
}

func (vm *VM) checkCalloutAllowedForRoute(mockedHTTP bool) error {
	if vm.futureCalloutDisabled {
		// async_y9_c14 omittedFlag (API 62/67): a future body without
		// callout=true rejects the callout.
		return newExceptionError("System.CalloutException", "Callout not allowed from this future method. Please enable callout by annotating the future method. eg: @Future(callout=true)")
	}
	if mockedHTTP && vm.testContext != nil && vm.currentAsyncKind == "ScheduledApex" {
		// NATIVE apextest/testdata/conformance/test-late-jobs/org.tsv callSched* isTest 50.0, 62.0, 67.0, 68.0
		return newExceptionError("System.CalloutException", "Callout from scheduled Apex not supported.")
	}
	work := &vm.calloutPendingWork
	pending := work.pending
	// A saved test's mocked send determines whether its transaction still
	// counts the rolled-back write. An earlier method's stop-time event Flow
	// write removes the pending-work error from the legacy send.
	if mockedHTTP && work.rolledBackTestWrite && vm.currentAsyncKind == "" && !vm.currentTrigger &&
		(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion) {
		pending = apexversion.Before(vm.currentMethod.APIVersion, 60) && !vm.testContext.priorEventFlowWrite
	}
	if pending {
		return newExceptionError("CalloutException", "You have uncommitted work pending. Please commit or rollback before calling out")
	}
	if len(work.savepoints) > 0 {
		return newExceptionError("CalloutException", "All active Savepoints must be released before making callouts.")
	}
	return nil
}

// Savepoint operations consume DML statements without creating pending writes.
func (vm *VM) incrementSavepointStatement() error {
	previous := vm.calloutPendingWork
	defer func() { vm.calloutPendingWork = previous }()
	return vm.incrementLimit("dmlStatements", 1)
}

func (vm *VM) saveCalloutPendingWork(id string) {
	vm.calloutPendingWork.rolledBackTestWrite = false
	if vm.calloutPendingWork.savepoints == nil {
		vm.calloutPendingWork.savepoints = make(map[string]bool)
	}
	vm.calloutPendingWork.savepoints[id] = vm.calloutPendingWork.pending
}

// Keep the rolled-back work available to the saved HTTP send site. Releasing
// the savepoint removes the active-savepoint blocker. It does not change
// which helper version determines the pending-work error.
func (vm *VM) noteCalloutRollback(id string) {
	work := &vm.calloutPendingWork
	if work.pending && len(work.savepoints) == 1 && !work.savepoints[id] &&
		vm.testContext != nil && vm.currentMethod.ClassName != "" &&
		(vm.testContext.HTTPMock.Kind == ValueObject || vm.currentAsyncKind == "" && vm.defaultDeveloperFieldTest()) {
		work.rolledBackTestWrite = true
	}
}

// Native UW09 and UW11 capture System.enqueueJob(job) and the one-argument
// Messaging.sendEmail(List<SingleEmailMessage>) as pending work. Other
// enqueue and email overloads have no native row and keep base eligibility.
func (vm *VM) markCalloutPendingWork() {
	vm.calloutPendingWork.rolledBackTestWrite = false
	vm.calloutPendingWork.pending = true
}

func singleEmailMessageList(messages Value) bool {
	for _, message := range messages.Coll.GetList() {
		if message.Type != "Messaging.SingleEmailMessage" {
			return false
		}
	}
	return true
}
