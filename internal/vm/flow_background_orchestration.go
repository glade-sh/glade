package vm

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

const flowBackgroundOrchestrationField = "__glade_background_orchestration"

// startableOrchestration reports whether Apex can create and start the
// named orchestration (rule O1 in docs/api68/api68-query-proj-orchestration.md).
// Native rows show isolated saved tests (SeeAllData off) and the top-level
// body of Execute Anonymous creating and starting a registered background
// orchestration at every API 50–68 with an empty namespace, while its child
// flow is deployed at metadata API 62.0. Other entries (SeeAllData tests,
// saved non-test code called from anonymous Apex, asynchronous jobs, any
// frame under a trigger, server requests other than Execute Anonymous), a
// non-empty namespace, a missing child and other metadata versions are not
// captured and keep the unavailable type.
func (vm *VM) startableOrchestration(name string) bool {
	if vm.Org == nil || vm.Org.Namespace != "" || vm.currentAsyncKind != "" || vm.currentTrigger || vm.triggerDepth != 0 ||
		!(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion) {
		return false
	}
	if vm.testContext != nil {
		// The runner marks the whole setup phase, including helper calls.
		if vm.testContext.SeeAllData || vm.testContext.RunAsDepth != 0 ||
			(vm.platformCacheSetupPhase && !vm.orchestrationRuntimeAPI()) {
			return false
		}
	} else if !vm.anonymousEntry || !vm.inTopLevelAnonymousSource() {
		return false
	}
	for _, rule := range vm.Org.Metadata.Flows {
		if rule.ProcessType == "Orchestrator" && rule.Active && len(rule.Steps) == 1 &&
			strings.EqualFold(strings.TrimSpace(rule.Name), strings.TrimSpace(name)) {
			// The wait variants still enter a duration wait. Inspect the
			// compiled entry step, so an unreachable wait cannot qualify.
			child, found := vm.autolaunchedFlowRule(rule.Steps[0].Subflow.FlowName)
			return found && strings.EqualFold(child.ProcessType, "AutoLaunchedFlow") && child.TriggerType == "" &&
				strings.EqualFold(child.RunInMode, "SystemModeWithoutSharing") &&
				(apexversion.Range{Since: 62, Until: 63}).Allows(child.APIVersion) &&
				len(child.Steps) > 0 && child.Steps[0].Kind == "wait"
		}
	}
	return false
}

// The runtime observations in docs/api68/api68-query-proj-orchestration.md
// cover step reads, setup, reuse and anonymous stages at these caller APIs.
func (vm *VM) orchestrationRuntimeAPI() bool {
	api, _ := apexversion.Major(vm.currentMethod.APIVersion)
	return api == 62 || api == 67 || api == 68
}

// At 53–68 saved tests count all three rows. Anonymous starts expose
// the stage and step only at the APIs with same-transaction observations.
func (vm *VM) orchestrationStartObjects() []string {
	api, _ := apexversion.Major(vm.currentMethod.APIVersion)
	if api < 53 || api > 68 {
		return nil
	}
	if vm.testContext != nil || vm.orchestrationRuntimeAPI() {
		return []string{dml.FlowOrchestrationInstanceObject, dml.FlowOrchestrationStageInstanceObject, dml.FlowOrchestrationStepInstanceObject}
	}
	return []string{dml.FlowOrchestrationInstanceObject}
}

type orchestrationTransactionRows struct {
	started bool
	// rows are removed when the anonymous transaction ends.
	rows []dml.OrchestrationStartRow
	// durable rows outlive a committed anonymous transaction.
	durable []dml.OrchestrationStartRow
	steps   map[storage.ID]orchestrationStep
}

type orchestrationStep struct {
	flow       string
	readableID bool
}

func (vm *VM) currentOrchestrationTransaction() *orchestrationTransactionRows {
	if vm.testContext != nil {
		return &vm.testContext.orchestrations
	}
	return vm.orchestrationTransaction
}

// beginOrchestrationTransaction removes the rows anonymous starts wrote
// when the transaction ends. Saved tests use the runner's isolation. A
// committed anonymous transaction at 62, 67 or 68 keeps the instance,
// stage and step rows its starts wrote: a later request at the next
// captured API counts each of them, and its stages link to live instances.
// NATIVE AnonStageRead orchestration_links/org.tsv:12 anonymous 67.0
// NATIVE AnonStageRead orchestration_links/org.tsv:13 anonymous 68.0
// NATIVE AnonCommittedRows orchestration_committed_rows/org.tsv:6 anonymous 67.0
// NATIVE AnonCommittedRows orchestration_committed_rows/org.tsv:7 anonymous 68.0
// Starts at other APIs have no later-request row and are removed, as are
// all rows of a failed transaction.
func (vm *VM) beginOrchestrationTransaction() func(committed bool) {
	previous := vm.orchestrationTransaction
	if vm.anonymousEntry {
		vm.orchestrationTransaction = &orchestrationTransactionRows{}
	} else {
		vm.orchestrationTransaction = nil
	}
	current := vm.orchestrationTransaction
	return func(committed bool) {
		if current != nil {
			rows := current.rows
			if !committed {
				rows = append(slices.Clone(rows), current.durable...)
			}
			dml.DropOrchestrationStartRows(vm.Org, rows)
		}
		vm.orchestrationTransaction = previous
	}
}

// Recheck the execution context before handling reuse. The caller may
// have entered runAs since creating or first starting this interview.
//
// At 62, 67 and 68 a saved test, its setup and the top-level anonymous
// body raise FlowException on a second start, before any write. Each
// start links its step to its own instance and stage. Only anonymous
// starts have a stage link observation.
// NATIVE AnonStepLinkSplit orchestration_committed_rows/org.tsv:4 anonymous 68.0
// NATIVE RepeatStart orchestration_runtime/org.tsv:10 istest 68.0
// NATIVE StepLinkSplit orchestration_links/org.tsv:4 istest 68.0
// NATIVE SetupStageLink orchestration_links/org.tsv:7 istest 68.0
// NATIVE AnonStageRead orchestration_links/org.tsv:11 anonymous 62.0
func (vm *VM) startBackgroundOrchestration(name string, started bool, result *Result) error {
	tx := vm.currentOrchestrationTransaction()
	if tx == nil || !vm.startableOrchestration(name) {
		return newExceptionError("System.TypeException", "Invalid type: "+name)
	}
	runtimeAPI := vm.orchestrationRuntimeAPI()
	savedRuntime := vm.testContext != nil && runtimeAPI
	if started {
		if runtimeAPI {
			return newExceptionError("System.FlowException", "Interview already started.")
		}
		return newExceptionError("System.TypeException", "Invalid type: "+name)
	}
	links := dml.OrchestrationLinks{StepInstance: runtimeAPI, StepStage: runtimeAPI, StageInstance: runtimeAPI && vm.testContext == nil}
	engine := vm.newDMLEngine(result)
	rows, err := engine.RecordOrchestrationStart(vm.orchestrationStartObjects(), links)
	if vm.testContext == nil {
		if runtimeAPI {
			tx.durable = append(tx.durable, rows...)
		} else {
			tx.rows = append(tx.rows, rows...)
		}
	}
	if err != nil {
		return err
	}
	tx.started = true
	for _, row := range rows {
		if row.Object == dml.FlowOrchestrationStepInstanceObject {
			if tx.steps == nil {
				tx.steps = make(map[storage.ID]orchestrationStep)
			}
			tx.steps[row.ID] = orchestrationStep{flow: name, readableID: savedRuntime}
		}
	}
	return nil
}

// Only identity projection was observed in the starting saved test.
// Use the resolved Id field so qualification and casing are immaterial.
// Setup records and existing controls are outside this transaction's writes.
func (vm *VM) checkOrchestrationStepProjection(record storage.Record, query *soql.Query, defaultInline bool) error {
	tx := vm.currentOrchestrationTransaction()
	if tx == nil {
		return nil
	}
	step, generated := tx.steps[record.ID]
	if !generated {
		return nil
	}
	identityOnly := len(query.Fields) == 1 && len(query.ChildQueries) == 0 && len(query.Typeofs) == 0 &&
		record.Fields["Id"].Kind == storage.ValueID
	if step.readableID && identityOnly && defaultInline && vm.orchestrationRuntimeAPI() &&
		vm.testContext != nil && vm.testContext.RunAsDepth == 0 && vm.currentAsyncKind == "" && !vm.currentTrigger && vm.triggerDepth == 0 {
		return nil
	}
	return newExceptionError("System.TypeException", "Invalid type: "+step.flow)
}

// The early anonymous reads fail after successful starts. Do not change
// saved Apex, reads before a start or reads in another transaction.
// NATIVE anonymous-instance-read query_projection_orchestration/org.tsv:232 anonymous 50.0
// NATIVE anonymous-instance-read query_projection_orchestration/org.tsv:233 anonymous 51.0
// NATIVE anonymous-instance-read query_projection_orchestration/org.tsv:234 anonymous 52.0
func (vm *VM) unavailableOrchestrationInstance(object string) bool {
	return vm.orchestrationTransaction != nil && vm.orchestrationTransaction.started &&
		vm.inTopLevelAnonymousSource() && strings.EqualFold(object, dml.FlowOrchestrationInstanceObject) &&
		(apexversion.Range{Since: 50, Until: 53}).Allows(vm.currentMethod.APIVersion)
}
