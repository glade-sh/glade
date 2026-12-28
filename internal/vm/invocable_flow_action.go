package vm

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// Top-level local action shapes share the Flow interpreter for scalar record and primitive
// variables, assignments, decisions, lookups, subflows, updates and supported creates.
// Record collections use the same save elements as individual records.
func invocableFlowActionSupported(rule storage.FlowRule) bool {
	if !strings.EqualFold(rule.ProcessType, "AutoLaunchedFlow") || len(rule.Steps) == 0 {
		return false
	}
	return invocableFlowActionBodySupported(rule)
}

func invocableFlowActionStepsSupported(steps []storage.FlowStep) bool {
	return invocableFlowActionStepsSupportedWithTargets(steps, nil)
}

func invocableFlowActionStepsSupportedWithTargets(steps []storage.FlowStep, targets map[string][]storage.FlowStep) bool {
	return invocableFlowActionBodySupported(storage.FlowRule{Steps: steps, StepTargets: targets})
}

func invocableFlowActionBodySupported(rule storage.FlowRule) bool {
	var recordCollection, recordInput bool
	for _, variable := range rule.Variables {
		if variable.IsCollection {
			if strings.EqualFold(variable.DataType, "SObject") && strings.TrimSpace(variable.ObjectType) != "" {
				recordCollection = true
				continue
			}
			if !variable.IsInput && variable.IsOutput && strings.EqualFold(variable.DataType, "String") {
				continue
			}
			return false
		}
		if strings.EqualFold(variable.DataType, "Boolean") || strings.EqualFold(variable.DataType, "Number") {
			continue
		}
		if strings.EqualFold(variable.DataType, "String") {
			continue
		}
		if (strings.EqualFold(variable.DataType, "Date") || strings.EqualFold(variable.DataType, "Currency")) && !variable.IsInput && !variable.IsOutput {
			continue
		}
		if !strings.EqualFold(variable.DataType, "SObject") || strings.TrimSpace(variable.ObjectType) == "" {
			return false
		}
	}

	state := make(map[string]uint8)
	activeVisitKeys := make(map[string]string)
	var walk func([]storage.FlowStep) bool
	walk = func(steps []storage.FlowStep) bool {
		for _, step := range steps {
			if len(step.FaultBranch) != 0 || step.FaultTarget != "" {
				switch step.Kind {
				case "recordCreate", "recordUpdate", "recordDelete":
					if !walk(step.FaultBranch) {
						return false
					}
				default:
					return false
				}
			}
			switch step.Kind {
			case "reference":
				key := strings.ToLower(strings.TrimSpace(step.Target))
				target, found := rule.StepTargets[key]
				if !found {
					return false
				}
				visitKey := strings.ToLower(strings.TrimSpace(step.VisitKey))
				if entryVisitKey, active := activeVisitKeys[key]; active {
					if visitKey != "" && entryVisitKey == visitKey {
						continue
					}
					return false
				}
				if state[key] == 2 {
					continue
				}
				state[key] = 1
				activeVisitKeys[key] = visitKey
				valid := walk(target)
				delete(activeVisitKeys, key)
				if !valid {
					return false
				}
				state[key] = 2
			case "assignment":
				// AddItem on record.field appends to a multi-select or text value.
				addItem := strings.EqualFold(step.Assignment.Operator, "AddItem") && strings.Contains(step.Assignment.Target, ".")
				addNumber := strings.EqualFold(step.Assignment.Operator, "Add") && step.Assignment.Target != "" && !strings.Contains(step.Assignment.Target, ".")
				if !strings.EqualFold(step.Assignment.Operator, "Assign") && !addItem && !addNumber {
					return false
				}
			case "decision":
				for _, branch := range step.Branches {
					if !walk(branch.Steps) {
						return false
					}
				}
			case "recordLookup":
				lookup := step.RecordLookup
				automatic := lookup.StoreOutputAutomatically
				if automatic && !lookup.GetFirstRecordOnly {
					recordCollection = true
				}
				explicit := len(lookup.OutputAssignments) > 0 && !lookup.StoreOutputAutomatically && strings.TrimSpace(lookup.OutputReference) == ""
				if !automatic && !explicit {
					return false
				}
			case "recordCreate":
				create := step.RecordCreate
				recordInput = recordInput || create.InputReference != ""
				scalarObject := strings.EqualFold(create.ObjectName, "Account") || strings.EqualFold(create.ObjectName, "Task") || hasSuffixFold(create.ObjectName, "__c")
				if !scalarObject && create.InputReference == "" {
					return false
				}
			case "recordUpdate":
				recordInput = recordInput || step.RecordUpdate.InputReference != ""
			case "recordDelete":
				recordInput = recordInput || step.RecordDelete.InputReference != ""
			case "subflow":
				recordInput = recordInput || len(step.Subflow.InputAssignments) != 0
			case "action":
				if !strings.EqualFold(step.Action.ActionType, "apex") || strings.TrimSpace(step.Action.ClassName) == "" {
					return false
				}
			default:
				return false
			}
		}
		return true
	}
	// Collection inputs and automatic multi-row lookups extend the save
	// routes only. An unused connector cannot admit a read-only action.
	return walk(rule.Steps) && (!recordCollection || recordInput)
}

// Top-level action admission is separate from child interpretation. Children
// keep all shapes supported by the shared Flow interpreter. Resolve optional
// dependencies during execution; reject only unavoidable recursion and the
// native-rejected literal-to-collection assignment before execution.
func (vm *VM) invocableFlowActionTreeSupported(rule storage.FlowRule) bool {
	if !invocableFlowActionSupported(rule) {
		return false
	}
	active := make(map[string]bool)
	var supported func(storage.FlowRule, bool) bool
	supported = func(current storage.FlowRule, conditional bool) bool {
		key := strings.ToLower(strings.TrimSpace(current.Name))
		if active[key] {
			return conditional
		}
		active[key] = true
		defer delete(active, key)
		targets := make(map[string]bool)
		var walk func([]storage.FlowStep, bool) bool
		walk = func(steps []storage.FlowStep, guarded bool) bool {
			for _, step := range steps {
				if !walk(step.FaultBranch, true) {
					return false
				}
				switch step.Kind {
				case "reference":
					targetKey := strings.ToLower(strings.TrimSpace(step.Target))
					if targets[targetKey] {
						continue
					}
					targets[targetKey] = true
					target, found := current.StepTargets[targetKey]
					if found && !walk(target, guarded) {
						return false
					}
				case "subflow":
					child, found := vm.autolaunchedFlowRule(step.Subflow.FlowName)
					if found && child.Active && !supported(child, guarded) {
						return false
					}
				case "decision":
					for _, branch := range step.Branches {
						if !walk(branch.Steps, true) {
							return false
						}
					}
				case "loop":
					if !walk(step.Loop.Steps, true) {
						return false
					}
				case "assignment":
					if strings.EqualFold(step.Assignment.Operator, "Assign") && step.Assignment.SourceField == "" && step.Assignment.Formula == "" && step.Assignment.LiteralValue != "" {
						for _, variable := range current.Variables {
							if strings.EqualFold(variable.Name, step.Assignment.Target) && variable.IsCollection && strings.EqualFold(variable.DataType, "String") {
								return false
							}
						}
					}
				}
			}
			return true
		}
		return walk(current.Steps, conditional)
	}
	return supported(rule, false)
}

type invocableFlowActionFault struct{ code, message string }

func (e *invocableFlowActionFault) Error() string { return e.message }

// Replacing the sole scalar Account
// input with an undeclared Account-valued parameter returns a normal error DTO.
// Other undeclared, unavailable, missing or wrongly typed inputs keep their
// existing boundary; no Flow executes on this rejection.
type invocableFlowActionParameterError struct{ name string }

func (e *invocableFlowActionParameterError) Error() string {
	return fmt.Sprintf("The flow doesn't have a variable with the name %q, or the variable isn't available for input.", e.name)
}

func invocableFlowActionUnknownAccountInput(rule storage.FlowRule, invocation, name, value Value) bool {
	if name.Kind != ValueString || value.Kind != ValueObject || !strings.EqualFold(value.Type, "Account") || len(invocation.Coll.GetMap()) != 1 {
		return false
	}
	inputs := 0
	for _, variable := range rule.Variables {
		if variable.Name == name.Text {
			return false
		}
		if !variable.IsInput {
			continue
		}
		inputs++
		if variable.IsCollection || !strings.EqualFold(variable.DataType, "SObject") || !strings.EqualFold(variable.ObjectType, "Account") {
			return false
		}
	}
	return inputs == 1
}

func (vm *VM) invokeInvocableFlowAction(action, invocation Value, executionResult *Result) (Value, bool, error) {
	if len(vm.callStack) > 0 {
		vm.callStack[len(vm.callStack)-1].invocableFlowOutput = nil
	}
	name := invocableActionDisplayName(action)
	rule, found := vm.autolaunchedFlowRule(name)
	if !found {
		return Null, false, &invocableMissingActionError{name: name}
	}
	if !vm.invocableFlowActionTreeSupported(rule) && !vm.invocableFlowNullLookupAssignmentAdmitted(rule, invocation) {
		return Null, false, unsupportedCallError("Invocable.Action.invoke hosted Flow action " + rule.Name)
	}
	return vm.runAdmittedInvocableFlowAction(rule, invocation, executionResult, "")
}

func (vm *VM) runInvocableFlowAction(rule storage.FlowRule, invocation Value, executionResult *Result, interviewGUID string) (Value, bool, error) {
	if !vm.invocableFlowActionTreeSupported(rule) {
		return Null, false, unsupportedCallError("Invocable.Action.invoke hosted Flow action " + rule.Name)
	}
	return vm.runAdmittedInvocableFlowAction(rule, invocation, executionResult, interviewGUID)
}

// runAdmittedInvocableFlowAction runs a Flow action whose shape the caller
// already admitted.
func (vm *VM) runAdmittedInvocableFlowAction(rule storage.FlowRule, invocation Value, executionResult *Result, interviewGUID string) (Value, bool, error) {
	name := rule.Name
	// Validate before materializing input or executing the Flow. The captured
	// one-Account unknown-name rejection has its own normal Result error.
	for encoded, key := range invocation.Coll.GetMapKeys() {
		declared := false
		for _, variable := range rule.Variables {
			if key.Kind != ValueString || key.Text != variable.Name || !variable.IsInput {
				continue
			}
			value := invocation.Coll.GetMap()[encoded]
			if variable.IsCollection && strings.EqualFold(variable.DataType, "SObject") {
				declared = value.Kind == ValueNull || value.Kind == ValueList
				for _, item := range value.Coll.GetList() {
					if item.Kind != ValueObject || !strings.EqualFold(item.Type, variable.ObjectType) {
						declared = false
						break
					}
				}
			} else if strings.EqualFold(variable.DataType, "Boolean") {
				declared = value.Kind == ValueBool
			} else if strings.EqualFold(variable.DataType, "Number") {
				declared = value.Kind == ValueInt || value.Kind == ValueDecimal
			} else if strings.EqualFold(variable.DataType, "String") {
				declared = value.Kind == ValueString
			} else {
				declared = value.Kind == ValueNull || (value.Kind == ValueObject && strings.EqualFold(variable.DataType, "SObject") &&
					strings.EqualFold(value.Type, variable.ObjectType))
			}
			break
		}
		if !declared {
			if invocableFlowActionUnknownAccountInput(rule, invocation, key, invocation.Coll.GetMap()[encoded]) {
				return Null, false, &invocableFlowActionParameterError{name: key.Text}
			}
			return Null, false, unsupportedCallError("Invocable.Action.invoke hosted Flow action " + name)
		}
	}
	for _, variable := range rule.Variables {
		// An omitted SObject input is an empty record, as for the Flow interview.
		if variable.IsInput && !strings.EqualFold(variable.DataType, "String") && !strings.EqualFold(variable.DataType, "SObject") && !(strings.EqualFold(variable.DataType, "Number") && variable.DefaultValue != nil) {
			if _, supplied := invocation.Coll.GetMap()[mapKey(String(variable.Name))]; !supplied && !invocableFlowBooleanAssignedBeforeUse(rule, variable) {
				return Null, false, unsupportedCallError("Invocable.Action.invoke hosted Flow action " + name)
			}
		}
	}
	interview := Object("Flow.Interview")
	interview.Fields["flowName"] = String(name)
	interview.Fields["variables"] = invocableFlowActionInputSnapshot(invocation, rule)
	input, _, err := vm.flowInterviewInput(interview)
	if err != nil {
		return Null, false, err
	}
	// An explicit null Account is a declared empty record, seeded by the shared
	// interpreter; it must not also appear as a scalar output.
	for _, variable := range rule.Variables {
		if strings.EqualFold(variable.DataType, "SObject") {
			delete(input.Scalars, variable.Name)
		}
	}
	// The action owns its saves, including those made by child interviews.
	// NATIVE flow_save_boundaries/org.tsv:58-61.
	point := vm.beginDMLRollbackPoint(true, false)
	defer vm.finishDMLRollbackPoint(point)
	engine := vm.newDMLEngine(executionResult)
	engine.InvocableFlow = true
	engine.RESTFlowAction = interviewGUID != ""
	before := vm.limits
	output, err := engine.RunAutolaunchedFlowWithOutput(rule, input)
	outputs := typedMap("Map<String,Object>")
	set := func(name string, value Value) {
		key := String(name)
		encoded := mapKey(key)
		outputs.Coll.GetMap()[encoded] = value
		outputs.Coll.GetMapKeys()[encoded] = key
		outputs.AddMapOrder(encoded)
	}
	// Apex uses the deterministic VM stream. The HTTP route supplies a
	// random ID because separate requests start with separate VMs.
	if interviewGUID == "" {
		interviewGUID = vm.nextDeterministicUUID()
	}
	set("Flow__InterviewGuid", String(interviewGUID))
	if err != nil {
		set("Flow__InterviewStatus", String("Error"))
		if fault, ok := engine.InvocableFlowActionError(err); ok {
			if dml.FlowSaveRefused(err) {
				if rollbackErr := vm.restoreDMLRollbackPoint(point); rollbackErr != nil {
					return Null, false, rollbackErr
				}
				vm.limits.DMLStatements = before.DMLStatements
				vm.limits.DMLRows = before.DMLRows
			}
			// Native Flow integer-input failures change their action error code
			// only when both the Flow source and request APIs are 68 or newer.
			if _, inputFailure := dml.FlowActionInputFailureResult(err); inputFailure && vm.Org != nil {
				flowMajor, flowOK := apexversion.Major(rule.APIVersion)
				restAPI, restErr := storage.ResolveRESTAPIVersion(vm.Org.APIVersion)
				restMajor, restOK := apexversion.Major(restAPI)
				if flowOK && restErr == nil && restOK && flowMajor >= 68 && restMajor >= 68 {
					fault.StatusCode = "INVOCABLE_ACTION_EXCEPTION"
				}
			}
			return outputs, false, &invocableFlowActionFault{code: fault.StatusCode, message: fault.Message}
		}
		return Null, false, err
	}
	set("Flow__InterviewStatus", String("Finished"))
	for _, variable := range rule.Variables {
		if !variable.IsOutput {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(variable.Name))
		value := Null
		if records, ok := output.Collections[key]; ok {
			value = vm.flowActionRecordCollection(records)
		} else if record, ok := output.Records[key]; ok {
			value = vmValueFromRecord(record)
			// Preserve explicit nulls for caller DML write-back, without making
			// the caller's original input object an alias of the Flow output.
			for field := range record.Fields {
				markExplicitSObjectField(&value, field)
			}
			for field, isNull := range record.ExplicitNulls {
				if isNull {
					markExplicitSObjectField(&value, field)
				}
			}
			if record.ID != "" {
				markExplicitSObjectField(&value, "Id")
			}
		} else if scalar, ok := output.Scalars[key]; ok {
			// The Flow frame seeds primitive collections as empty lists for
			// execution, but native action output exposes an unassigned text
			// collection as null. Assigned collections retain their contents.
			if variable.IsCollection && strings.EqualFold(variable.DataType, "String") && !output.Assigned[key] {
				set(variable.Name, Null)
				continue
			}
			value = vmValueFromStorage(scalar)
			if strings.EqualFold(variable.DataType, "Number") && scalar.Kind != storage.ValueNull {
				value = flowNumberOutputValue(value)
			}
		}
		set(variable.Name, value)
	}
	vm.rememberInvocableFlowRecordOutput(rule, outputs)
	return outputs, true, nil
}

// flowRecordDMLValue is the SObject a Flow record write saves through Apex
// DML, with its assigned fields and explicit nulls marked as written.
func flowRecordDMLValue(record storage.Record) Value {
	value := vmValueFromRecord(record)
	for field := range record.Fields {
		markExplicitSObjectField(&value, field)
	}
	for field, isNull := range record.ExplicitNulls {
		if isNull {
			markExplicitSObjectField(&value, field)
		}
	}
	return value
}

// A scalar Account input is a Flow value, even when its source is a read-only
// Trigger record. Detach that value without removing the original write guard.
func invocableFlowActionInputSnapshot(invocation Value, rule storage.FlowRule) Value {
	input := invocation
	copied := false
	for key, value := range invocation.Coll.GetMap() {
		if !invocableFlowActionDeclaresSObjectType(rule, value.Type) {
			continue
		}
		reason, readOnly := sobjectReadOnlyReason(value)
		trigger := isTriggerSObject(value) && readOnly && reason == "trigger record"
		_, queried := value.Fields[sobjectQueriedFieldsField]
		if !trigger && !queried {
			continue
		}
		if !copied {
			// Copy only the input map; unrelated values keep their identities.
			input.SetMap(make(map[string]Value, len(invocation.Coll.GetMap())))
			for encoded, original := range invocation.Coll.GetMap() {
				input.Coll.GetMap()[encoded] = original
			}
			copied = true
		}
		copy := cloneValue(value)
		if trigger {
			deleteObjectField(copy.Fields, sobjectReadOnlyField)
		}
		if queried {
			for field := range copy.Fields {
				if strings.EqualFold(field, "RecordTypeId") {
					markExplicitSObjectField(&copy, field)
				}
			}
		}
		input.Coll.GetMap()[key] = copy
	}
	return input
}

func invocableFlowActionDeclaresSObjectType(rule storage.FlowRule, objectType string) bool {
	for _, variable := range rule.Variables {
		if strings.EqualFold(variable.DataType, "SObject") && strings.EqualFold(variable.ObjectType, objectType) {
			return true
		}
	}
	return false
}
