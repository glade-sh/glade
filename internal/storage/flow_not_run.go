package storage

import "strings"

// What the engine keeps of a flow and does not carry out. The loader names these parts
// by the same rules by which the engine passes over them.

// DoesNothing reports an action that the engine accepts and does not carry out.
func (action FlowAction) DoesNothing() bool {
	return flowActionDoesNothing(action.ActionType) || flowActionDoesNothing(action.ActionName)
}

func flowActionDoesNothing(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "flow", "quickaction":
		return true
	default:
		return false
	}
}

// IsCustomNotification reports a Send Custom Notification action. The engine checks its
// inputs, and delivers nothing.
func (action FlowAction) IsCustomNotification() bool {
	return strings.EqualFold(strings.TrimSpace(action.ActionType), "customNotificationAction") || strings.EqualFold(strings.TrimSpace(action.ActionName), "customNotificationAction")
}

// IsRecordFieldSchedule reports the only scheduled path that the engine runs: at the
// time in a field of the record, without an offset.
func (path FlowPath) IsRecordFieldSchedule() bool {
	return strings.EqualFold(path.Kind, "scheduled") &&
		strings.EqualFold(strings.TrimSpace(path.TimeSource), "RecordField") &&
		strings.EqualFold(strings.TrimSpace(path.OffsetUnit), "Minutes") &&
		path.OffsetNumber == 0 && strings.TrimSpace(path.RecordField) != ""
}

// OnlyWithoutOrder reports a flow with work to do and no ordered steps. A flow that calls
// it as a subflow runs its steps alone, and so nothing of it.
func (rule FlowRule) OnlyWithoutOrder() bool {
	return len(rule.Steps) == 0 && (len(rule.Branches) > 0 || len(rule.FieldUpdates) > 0 || len(rule.Actions) > 0 || len(rule.RecordLookups) > 0 ||
		len(rule.RecordCreates) > 0 || len(rule.RecordDeletes) > 0 || len(rule.CustomErrors) > 0 || len(rule.ApexPlugins) > 0)
}

// SpreadUnfilled adds to by every variable and element of the flow that lacks a value only
// because Glade passes over an element. by holds the names in small letters, each with the
// element that would have filled it, and starts with what the elements passed over write.
// What an element writes lacks a value when it reads such a name, or stands in a loop over
// one.
func (rule FlowRule) SpreadUnfilled(by map[string]string) {
	type element struct{ reads, writes []string }
	var elements []element
	visited := make(map[string]bool)
	var walk func(steps []FlowStep, targets map[string][]FlowStep, loops []string)
	walk = func(steps []FlowStep, targets map[string][]FlowStep, loops []string) {
		for _, step := range steps {
			reads := append([]string(nil), loops...)
			var writes []string
			value := func(source, formula string) {
				reads = append(append(reads, source), flowNamesIn(formula)...)
			}
			switch step.Kind {
			case "reference":
				if key := strings.ToLower(strings.TrimSpace(step.Target)); !visited[key+"\x00"+strings.Join(loops, "\x00")] {
					visited[key+"\x00"+strings.Join(loops, "\x00")] = true
					walk(targets[key], targets, loops)
				}
			case "assignment":
				value(step.Assignment.SourceField, step.Assignment.Formula)
				for _, part := range step.Assignment.Merge {
					value(part.Ref, part.Expression)
				}
				writes = append(writes, step.Assignment.Target)
			case "recordLookup":
				for _, item := range step.RecordLookup.Criteria {
					value(item.SourceField, item.Formula)
				}
				writes = append(writes, step.RecordLookup.Name, step.RecordLookup.OutputReference)
				for _, output := range step.RecordLookup.OutputAssignments {
					writes = append(writes, output.Target)
				}
			case "recordCreate":
				reads = append(reads, step.RecordCreate.InputReference)
				writes = append(writes, step.RecordCreate.Name, step.RecordCreate.AssignRecordIDToReference)
			case "action":
				for _, input := range step.Action.Inputs {
					value(input.SourceField, input.Formula)
				}
				writes = append(writes, step.Action.Name)
				for _, output := range step.Action.Outputs {
					writes = append(writes, output.AssignTo)
				}
			case "subflow":
				for _, input := range step.Subflow.InputAssignments {
					value(input.SourceField, input.Formula)
				}
				writes = append(writes, step.Subflow.Name)
				for _, output := range step.Subflow.OutputAssignments {
					writes = append(writes, output.Target)
				}
			case "transform":
				reads = append(reads, step.Transform.SourceCollection)
				writes = append(writes, step.Transform.Name, step.Transform.TargetCollection)
			case "collectionProcessor":
				reads = append(reads, step.CollectionProcessor.CollectionReference)
				writes = append(writes, step.CollectionProcessor.Name, step.CollectionProcessor.TargetCollection)
			case "loop":
				reads = append(reads, step.Loop.CollectionReference)
				writes = append(writes, step.Loop.Name, step.Loop.CurrentItemReference)
				walk(step.Loop.Steps, targets, append(append([]string(nil), loops...), step.Loop.CollectionReference))
			}
			elements = append(elements, element{reads, writes})
			walk(step.FaultBranch, targets, loops)
			for _, branch := range step.Branches {
				walk(branch.Steps, targets, loops)
			}
		}
	}
	walk(rule.Steps, rule.StepTargets, nil)
	for _, branch := range rule.Branches {
		walk(branch.Steps, rule.StepTargets, nil)
	}
	for _, path := range rule.Paths {
		walk(path.Steps, path.StepTargets, nil)
	}
	for again := true; again; {
		again = false
		for _, one := range elements {
			lacks := ""
			for _, name := range one.reads {
				if lacks = by[FlowNameRoot(name)]; lacks != "" {
					break
				}
			}
			if lacks == "" {
				continue
			}
			for _, name := range one.writes {
				if key := FlowNameRoot(name); key != "" && by[key] == "" {
					by[key], again = lacks, true
				}
			}
		}
	}
}

// FlowNameRoot is the variable or element that a reference of a flow starts with, in small
// letters, and empty for a global variable.
func FlowNameRoot(reference string) string {
	root, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(reference)), ".")
	if strings.HasPrefix(root, "$") {
		return ""
	}
	return root
}

func flowNamesIn(formula string) []string {
	return strings.FieldsFunc(formula, func(r rune) bool {
		return r != '_' && r != '.' && r != '$' && (r < '0' || r > '9') && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z')
	})
}
