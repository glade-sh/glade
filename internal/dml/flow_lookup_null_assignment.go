package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// flowNullRecordAssignmentToLookupOutput applies an assignment whose bare
// target names an automatically stored single-record Get Records output and
// whose value is a null single SObject variable of the same object. The
// loader lowers a bare assignment target to a field update, so the runtime
// sees it as an unknown field of a flow with no triggering record.
//
// Native rows (flow_subflow_scalar_precedence and flow_lookup_null_assignment,
// Apex and flow API 50.0-68.0, anonymous and @IsTest) show the interview
// completes and a later reference to the output reads null. The rule holds
// only when all of these are true:
//   - Apex started the interview (createInterview, Flow.Interview.<Name> or
//     the invocable flow action) and this is its own frame, not a subflow's;
//   - the flow has no triggering record (objectName is empty);
//   - the update carries no literal, formula or action output;
//   - the target has no dot and names a stored Get Records first-record output;
//   - the value names a declared non-collection SObject variable whose object
//     matches the output's object;
//   - that variable currently holds null (explicit null, defaulted null, or
//     never supplied).
//
// Any other shape returns false and keeps the existing unknown-field error.
func flowNullRecordAssignmentToLookupOutput(objectName string, update storage.WorkflowFieldUpdate, frame *flowFrame) bool {
	if frame == nil || !frame.apexInterview || frame.scalars == nil || strings.TrimSpace(objectName) != "" {
		return false
	}
	if update.LiteralValue != "" || update.FlowLiteralString || update.Formula != "" || update.ActionOutput != "" {
		return false
	}
	target := strings.TrimSpace(update.Field)
	if target == "" || strings.Contains(target, ".") {
		return false
	}
	key := flowFrameKey(target)
	output, isLookup := frame.lookupOutputs[key]
	if !isLookup || output.definition.APIName == "" {
		return false
	}
	source := strings.TrimSpace(update.SourceField)
	if source == "" || strings.Contains(source, ".") {
		return false
	}
	sourceKey := flowFrameKey(source)
	variable, declared := frame.variables[sourceKey]
	if !declared || variable.IsCollection || !strings.EqualFold(strings.TrimSpace(variable.DataType), "SObject") {
		return false
	}
	if !strings.EqualFold(strings.TrimSpace(variable.ObjectType), output.definition.APIName) {
		return false
	}
	if !flowRecordVariableHoldsNull(sourceKey, frame) {
		return false
	}
	// The output now holds no record, the state Get Records leaves after no
	// match. The scalar null supersedes it for a whole-record reference, the
	// same way a null record variable does.
	output.record = storage.Record{}
	frame.lookupOutputs[key] = output
	frame.scalars[key] = storage.NullValue()
	if frame.clearedLookupOutputs == nil {
		frame.clearedLookupOutputs = make(map[string]bool)
	}
	frame.clearedLookupOutputs[key] = true
	return true
}

// flowLookupOutputRefetched drops the null that
// flowNullRecordAssignmentToLookupOutput stored once the same Get Records
// element runs again and stores a new output. Native rows
// (flow_lookup_null_assignment/axes loop/2 and loop/3, API 50.0-68.0) show the
// next loop iteration reads the fetched record again.
func flowLookupOutputRefetched(name string, frame *flowFrame) {
	key := flowFrameKey(name)
	if !frame.clearedLookupOutputs[key] {
		return
	}
	delete(frame.clearedLookupOutputs, key)
	delete(frame.scalars, key)
}

// flowClearedLookupOutputCopied applies an assignment that copies a cleared
// Get Records output to a record variable of its object: the variable reads
// null. Before this rule the variable received the output's empty record.
//
// Native rows, class API 50.0-68.0:
// flow_lookup_null_assignment/shapes/org.tsv:2-39 aftercopy/* (anonymous and
// @IsTest, flow at API 62.0) and flow_lookup_null_assignment/steps/org.tsv:2-20
// dynnull, dynomit, invnull, invomit (@IsTest, flow at each API 50.0-68.0),
// typed/null and typed/omit (Flow.Interview.<Name>).
//
// The rule holds only when all of these are true:
//   - Apex started the interview and this is its own frame;
//   - the operator is Assign and the assignment carries no literal, formula
//     or merge;
//   - the source is the bare name of a Get Records output that
//     flowNullRecordAssignmentToLookupOutput cleared and that has not been
//     fetched again;
//   - the target (a declared non-collection SObject variable, checked by the
//     caller) has the output's object.
func flowClearedLookupOutputCopied(assignment storage.FlowAssignment, target storage.FlowVariable, frame *flowFrame) bool {
	if frame == nil || !frame.apexInterview {
		return false
	}
	if assignment.LiteralValue != "" || assignment.Formula != "" || len(assignment.Merge) != 0 || !strings.EqualFold(strings.TrimSpace(assignment.Operator), "Assign") {
		return false
	}
	sourceKey := flowFrameKey(assignment.SourceField)
	output, isLookup := frame.lookupOutputs[sourceKey]
	if !isLookup || !frame.clearedLookupOutputs[sourceKey] || !strings.EqualFold(strings.TrimSpace(target.ObjectType), output.definition.APIName) {
		return false
	}
	targetKey := flowFrameKey(assignment.Target)
	frame.scalars[targetKey] = storage.NullValue()
	delete(frame.records, targetKey)
	delete(frame.nullRecordDefaults, targetKey)
	frame.assigned[targetKey] = true
	return true
}
