package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// invocableFlowNullLookupAssignmentAdmitted admits one Flow shape that the
// general Apex Invocable.Action gate rejects for its field-update step: a
// flow whose top-level steps are only Get Records, subflows, assignments of
// a null record variable to an automatically stored first-record Get Records
// output, and the captured decisions and assignments around such a clear.
//
// Native rows (flow_subflow_scalar_precedence direct/invocable/Lookup and
// trigger/invocable/Lookup, flow_lookup_null_assignment class_api and axes
// flowapi/<v>/invocable; Apex and flow API 50.0-68.0, anonymous and @IsTest)
// show the action succeeds and a later reference to the output reads null.
// The decisions and assignments are in these rows, all with class API
// 50.0-68.0:
//   - flow_lookup_null_assignment/routes/org.tsv:2-20 decide/invomit,
//     readfield/invomit and neighbours/org.tsv:2-20 decide/invnull,
//     readfield/invnull: a decision on the output, or an assignment that
//     reads one of its fields, after the clear;
//   - flow_lookup_null_assignment/steps/org.tsv, invnull and invomit with
//     the flow at each API 50.0-68.0: after the clear, a copy of the output
//     to a record variable (qycopy, lines 2-20), a literal assignment (qylit,
//     21-39) and a decision on a field of the output (qydecname, 40-58);
//     before the clear, a decision on the output (qybefdec, 59-77) and an
//     assignment that reads one of its fields (qybefread, 78-96).
//
// The shape is admitted only when all of these are true:
//   - the flow has no connector targets and every top-level step is a Get
//     Records, a subflow, a field update, or one of the decisions and
//     assignments below;
//   - a decision has one rule, "<output> IsNull true" or, after the clear,
//     "<output>.<field> IsNull true", plus the default outcome, and each
//     outcome is one assignment of a literal to a text variable; a decision
//     before the clear is the last step and each outcome then runs the clear
//     of that output (the loader copies the clear that both outcomes lead to
//     into each outcome);
//   - an assignment copies one field of the output to a text variable or,
//     after the clear, assigns a literal to a text variable or copies the
//     output to a record variable of its object;
//   - the output those steps name is a Get Records output that a field
//     update of the flow clears;
//   - every field update has no literal, formula or action output, a bare
//     target naming an earlier Get Records that stores its first record
//     automatically, and a bare source naming a declared non-collection
//     SObject variable of that Get Records object;
//   - no Get Records, subflow output or assignment, at any depth, writes
//     that variable;
//   - the invocation supplies no value, or an explicit null, for it;
//   - without the field updates the general gate admits the flow.
//
// Any other shape keeps the general gate's result.
func (vm *VM) invocableFlowNullLookupAssignmentAdmitted(rule storage.FlowRule, invocation Value) bool {
	if len(rule.StepTargets) != 0 {
		return false
	}
	lookups := make(map[string]string)
	sources := make(map[string]bool)
	// cleared names the Get Records outputs a field update has replaced so
	// far, and read the outputs a decision or an assignment names.
	cleared := make(map[string]bool)
	read := make(map[string]bool)
	remaining := make([]storage.FlowStep, 0, len(rule.Steps))
	// clear validates one field update as a null record assignment to a
	// fetched Get Records output and records its output and source.
	clear := func(update storage.WorkflowFieldUpdate) (string, bool) {
		if update.LiteralValue != "" || update.FlowLiteralString || update.Formula != "" || update.FlowFrameFormula || update.ActionOutput != "" {
			return "", false
		}
		target, source := strings.TrimSpace(update.Field), strings.TrimSpace(update.SourceField)
		if target == "" || source == "" || strings.Contains(target, ".") || strings.Contains(source, ".") {
			return "", false
		}
		objectName, fetched := lookups[strings.ToLower(target)]
		if !fetched || objectName == "" {
			return "", false
		}
		declared := false
		for _, variable := range rule.Variables {
			if !strings.EqualFold(strings.TrimSpace(variable.Name), source) {
				continue
			}
			declared = !variable.IsCollection && strings.EqualFold(strings.TrimSpace(variable.DataType), "SObject") &&
				strings.EqualFold(strings.TrimSpace(variable.ObjectType), objectName)
			break
		}
		if !declared {
			return "", false
		}
		sources[strings.ToLower(source)] = true
		cleared[strings.ToLower(target)] = true
		return strings.ToLower(target), true
	}
	// closed is set once a decision ran the clear in its outcomes; the rows
	// show no step after it.
	closed := false
	for _, step := range rule.Steps {
		if closed {
			return false
		}
		switch step.Kind {
		case "recordLookup":
			lookup := step.RecordLookup
			if lookup.GetFirstRecordOnly && lookup.StoreOutputAutomatically {
				lookups[strings.ToLower(strings.TrimSpace(lookup.Name))] = strings.TrimSpace(lookup.ObjectName)
			}
			remaining = append(remaining, step)
		case "subflow":
			remaining = append(remaining, step)
		case "decision":
			// A decision before the clear: the loader copies the clear that
			// both outcomes lead to into each outcome.
			stripped, updates, split := invocableFlowDecisionBeforeClear(step)
			if split {
				output, ok := invocableFlowOutputDecision(stripped, lookups, nil, rule.Variables)
				if !ok || cleared[output] {
					return false
				}
				for _, update := range updates {
					if target, valid := clear(update); !valid || target != output {
						return false
					}
				}
				closed = true
				remaining = append(remaining, stripped)
				continue
			}
			output, ok := invocableFlowOutputDecision(step, lookups, cleared, rule.Variables)
			if !ok || !cleared[output] {
				return false
			}
			remaining = append(remaining, step)
		case "assignment":
			output, ok := invocableFlowOutputAssignment(step.Assignment, lookups, cleared, rule.Variables)
			if !ok {
				return false
			}
			if output != "" {
				read[output] = true
			}
			remaining = append(remaining, step)
		case "fieldUpdate":
			if len(step.FieldUpdates) == 0 {
				return false
			}
			for _, update := range step.FieldUpdates {
				if _, valid := clear(update); !valid {
					return false
				}
			}
		default:
			return false
		}
	}
	if len(sources) == 0 {
		return false
	}
	for output := range read {
		if !cleared[output] {
			return false
		}
	}
	for _, name := range invocableFlowWrittenVariables(remaining) {
		name, _, _ = strings.Cut(strings.ToLower(strings.TrimSpace(name)), ".")
		if sources[name] {
			return false
		}
	}
	if invocation.Kind == ValueMap {
		for encoded, key := range invocation.Coll.GetMapKeys() {
			if key.Kind == ValueString && sources[strings.ToLower(strings.TrimSpace(key.Text))] && invocation.Coll.GetMap()[encoded].Kind != ValueNull {
				return false
			}
		}
	}
	stripped := rule
	stripped.Steps = remaining
	return vm.invocableFlowActionTreeSupported(stripped)
}

// invocableFlowWrittenVariables lists the references that Get Records
// outputs, subflow outputs and assignments write, including those inside
// decision branches.
func invocableFlowWrittenVariables(steps []storage.FlowStep) []string {
	var written []string
	for _, step := range steps {
		switch step.Kind {
		case "recordLookup":
			written = append(written, step.RecordLookup.OutputReference)
			for _, output := range step.RecordLookup.OutputAssignments {
				written = append(written, output.Target)
			}
		case "subflow":
			for _, output := range step.Subflow.OutputAssignments {
				written = append(written, output.Target)
			}
		case "assignment":
			written = append(written, step.Assignment.Target)
		case "decision":
			for _, branch := range step.Branches {
				written = append(written, invocableFlowWrittenVariables(branch.Steps)...)
			}
		}
	}
	return written
}

// invocableFlowTextVariable reports whether name is a bare declared
// non-collection String variable.
func invocableFlowTextVariable(name string, variables []storage.FlowVariable) bool {
	name = strings.TrimSpace(name)
	for _, variable := range variables {
		if strings.EqualFold(strings.TrimSpace(variable.Name), name) {
			return name != "" && !variable.IsCollection && strings.EqualFold(strings.TrimSpace(variable.DataType), "String")
		}
	}
	return false
}

// invocableFlowOutputAssignment reports whether a top-level assignment has
// one of the captured shapes and names the Get Records output it reads:
//   - it copies one field of an output to a text variable, before or after
//     the clear (qybefread and readfield rows);
//   - after the clear, it copies the cleared output to a record variable of
//     its object (qycopy rows);
//   - after the clear, it assigns a literal to a text variable and reads no
//     output (qylit rows).
func invocableFlowOutputAssignment(assignment storage.FlowAssignment, lookups map[string]string, cleared map[string]bool, variables []storage.FlowVariable) (string, bool) {
	if !strings.EqualFold(strings.TrimSpace(assignment.Operator), "Assign") || assignment.Formula != "" && !assignment.HasTextLiteral() || len(assignment.Merge) != 0 {
		return "", false
	}
	source := strings.TrimSpace(assignment.SourceField)
	if assignment.HasTextLiteral() {
		return "", source == "" && len(cleared) != 0 && invocableFlowTextVariable(assignment.Target, variables)
	}
	name, field, dotted := strings.Cut(source, ".")
	output := strings.ToLower(name)
	objectName, fetched := lookups[output]
	if !fetched {
		return "", false
	}
	if dotted {
		return output, field != "" && !strings.Contains(field, ".") && invocableFlowTextVariable(assignment.Target, variables)
	}
	if !cleared[output] {
		return "", false
	}
	target := strings.TrimSpace(assignment.Target)
	for _, variable := range variables {
		if strings.EqualFold(strings.TrimSpace(variable.Name), target) {
			return output, !variable.IsCollection && strings.EqualFold(strings.TrimSpace(variable.DataType), "SObject") &&
				strings.EqualFold(strings.TrimSpace(variable.ObjectType), objectName)
		}
	}
	return "", false
}

// invocableFlowOutputDecision reports whether a top-level decision has the
// captured shape and names the Get Records output it tests: one rule, plus
// the default outcome, whose only condition is "<output> IsNull true"
// (qybefdec and decide rows) or, after the clear, "<output>.<field> IsNull
// true" (qydecname rows); each outcome is one assignment of a literal to a
// text variable.
func invocableFlowOutputDecision(step storage.FlowStep, lookups map[string]string, cleared map[string]bool, variables []storage.FlowVariable) (string, bool) {
	output := ""
	rules := 0
	for _, branch := range step.Branches {
		if branch.Formula != "" || len(branch.FieldUpdates) != 0 || len(branch.Actions) != 0 || len(branch.RecordLookups) != 0 || len(branch.RecordCreates) != 0 || len(branch.RecordDeletes) != 0 {
			return "", false
		}
		if branch.Default {
			if len(branch.Criteria) != 0 {
				return "", false
			}
		} else {
			if len(branch.Criteria) != 1 {
				return "", false
			}
			item := branch.Criteria[0]
			if !strings.EqualFold(item.Operation, "isNull") || !strings.EqualFold(item.Value, "true") || item.SourceField != "" || item.Formula != "" {
				return "", false
			}
			name, field, dotted := strings.Cut(strings.TrimSpace(item.Field), ".")
			output = strings.ToLower(name)
			if _, fetched := lookups[output]; !fetched {
				return "", false
			}
			if dotted && (field == "" || strings.Contains(field, ".") || !cleared[output]) {
				return "", false
			}
			rules++
		}
		if len(branch.Steps) != 1 {
			return "", false
		}
		assignment := branch.Steps[0].Assignment
		if branch.Steps[0].Kind != "assignment" || !strings.EqualFold(strings.TrimSpace(assignment.Operator), "Assign") || !assignment.HasTextLiteral() || assignment.SourceField != "" || len(assignment.Merge) != 0 {
			return "", false
		}
		if !invocableFlowTextVariable(assignment.Target, variables) {
			return "", false
		}
	}
	return output, rules == 1 && len(step.Branches) == 2
}

// invocableFlowDecisionBeforeClear splits a decision whose every outcome ends
// in one field-update step with one update. It returns the decision without
// those steps and the updates. Any other decision returns false.
func invocableFlowDecisionBeforeClear(step storage.FlowStep) (storage.FlowStep, []storage.WorkflowFieldUpdate, bool) {
	stripped := step
	stripped.Branches = make([]storage.FlowBranch, 0, len(step.Branches))
	var updates []storage.WorkflowFieldUpdate
	for _, branch := range step.Branches {
		if len(branch.Steps) != 2 {
			return step, nil, false
		}
		last := branch.Steps[1]
		if last.Kind != "fieldUpdate" || len(last.FieldUpdates) != 1 {
			return step, nil, false
		}
		// The loader also lists the outcome's update on the branch.
		listed := branch.FieldUpdates
		if len(listed) != 1 || listed[0].Name != last.FieldUpdates[0].Name || listed[0].Field != last.FieldUpdates[0].Field || listed[0].SourceField != last.FieldUpdates[0].SourceField {
			return step, nil, false
		}
		updates = append(updates, last.FieldUpdates[0])
		branch.Steps = branch.Steps[:1]
		branch.FieldUpdates = nil
		stripped.Branches = append(stripped.Branches, branch)
	}
	return stripped, updates, len(updates) != 0
}
