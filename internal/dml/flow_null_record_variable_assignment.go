package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// flowNullRecordVariableAssigned applies an assignment of a null single
// SObject variable to another single SObject variable. The target then reads
// null. Before this rule the target kept the record an earlier assignment had
// copied into it, or failed when the source was an input the caller omitted.
//
// Native rows show the interview completes and the target reads null:
//   - flow_lookup_null_assignment/routes/org.tsv:2-20 outrec/dynnull,
//     outrec/invnull, outrec/invomit (target first holds a Get Records copy);
//   - flow_lookup_null_assignment/neighbours/org.tsv:2-20 outrec/dynomit,
//     fresh/* (target never assigned) and local/* (source is a non-input
//     variable that was never set);
//   - flow_lookup_null_assignment/shapes/org.tsv:2-39 (anonymous and @IsTest,
//     class API 50.0-68.0): outv/<v>/* with the flow at each API 50.0-68.0;
//     intgt/* (the target is an input record the caller passed); chain/* (the
//     source was assigned from another null variable); none/dyn (the source
//     is a Get Records output with no match); typed/* (Flow.Interview.<Name>);
//     trigger/* (an Apex trigger starts the interview); bulk/nullrecord (an
//     action call with two invocations, a null then a record);
//   - flow_subflow_scalar_precedence */invocable/Record (API 62.0, 67.0) and
//     flow_lookup_null_assignment/class_api/org.tsv:2-15.
//
// The rule holds only when all of these are true:
//   - Apex started the interview (createInterview, Flow.Interview.<Name> or
//     the Apex Invocable.Action call, not the REST flow action) and this is
//     its own frame, not a subflow's;
//   - the operator is Assign and the assignment carries no literal, formula
//     or merge;
//   - the target is a declared non-collection SObject variable (checked by
//     the caller);
//   - the source is a bare declared non-collection SObject variable of the
//     target's object;
//   - the source holds null: an explicit null, an omitted input, a variable
//     that was never set, or a null an earlier element stored in it.
//
// Any other shape returns false and keeps the earlier result.
func (e *Engine) flowNullRecordVariableAssigned(assignment storage.FlowAssignment, operator string, target storage.FlowVariable, frame *flowFrame) bool {
	if e == nil || e.RESTFlowAction || frame == nil || !frame.apexInterview || operator != "assign" {
		return false
	}
	if assignment.LiteralValue != "" || assignment.Formula != "" || len(assignment.Merge) != 0 {
		return false
	}
	sourceName := strings.TrimSpace(assignment.SourceField)
	if sourceName == "" || strings.Contains(sourceName, ".") {
		return false
	}
	sourceKey := flowFrameKey(sourceName)
	source, declared := frame.variables[sourceKey]
	if !declared || source.IsCollection || !strings.EqualFold(strings.TrimSpace(source.DataType), "SObject") {
		return false
	}
	if !strings.EqualFold(strings.TrimSpace(source.ObjectType), strings.TrimSpace(target.ObjectType)) {
		return false
	}
	if !flowRecordVariableHoldsNull(sourceKey, frame) {
		return false
	}
	// A whole-record read of the target prefers its record over its scalar, so
	// the record an earlier assignment copied in is dropped.
	targetKey := flowFrameKey(assignment.Target)
	frame.scalars[targetKey] = storage.NullValue()
	delete(frame.records, targetKey)
	delete(frame.nullRecordDefaults, targetKey)
	frame.assigned[targetKey] = true
	return true
}

// flowRecordVariableHoldsNull reports whether a declared single SObject
// variable holds null: an explicit scalar null, or the empty default record
// that the interview seeds for an omitted input or an unset variable.
func flowRecordVariableHoldsNull(key string, frame *flowFrame) bool {
	if value, scalar := frame.scalars[key]; scalar {
		return value.Kind == storage.ValueNull
	}
	_, present := frame.records[key]
	return !present || frame.nullRecordDefaults[key]
}
