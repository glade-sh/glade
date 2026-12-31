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

// SpreadUnfilled adds to by every variable, element and field of the flow that lacks a value
// only because Glade passes over an element. by holds the names (flowNameKey), each with the
// element that would have filled it, and starts with what the elements passed over write.
// What an element copies lacks what its source lacks. Anything else that an element writes
// lacks a value when it reads such a name, or stands in a loop over one.
func (rule FlowRule) SpreadUnfilled(by map[string]string) {
	type element struct {
		reads, writes []string
		copies        [][2]string
	}
	var elements []element
	for _, variable := range rule.Variables {
		if variable.UnreadReference != "" {
			elements = append(elements, element{copies: [][2]string{{variable.UnreadReference, variable.Name}}})
		}
	}
	for name, text := range rule.TextTemplates {
		if reads := FlowMergeNames(text); len(reads) != 0 {
			elements = append(elements, element{reads: reads, writes: []string{name}})
		}
	}
	visited := make(map[string]bool)
	var walk func(steps []FlowStep, targets map[string][]FlowStep, loops []string)
	walk = func(steps []FlowStep, targets map[string][]FlowStep, loops []string) {
		for _, step := range steps {
			one := element{reads: append([]string(nil), loops...)}
			value := func(source, formula string) {
				one.reads = append(append(one.reads, source), flowNamesIn(formula)...)
			}
			move := func(source, target string) { one.copies = append(one.copies, [2]string{source, target}) }
			record := func(updates []WorkflowFieldUpdate) {
				for _, update := range updates {
					part := element{reads: append(append([]string(nil), loops...), flowNamesIn(update.Formula)...), writes: []string{"$Record." + update.Field}}
					part.copies = [][2]string{{update.UnreadReference + update.SourceField, "$Record." + update.Field}}
					elements = append(elements, part)
				}
			}
			switch step.Kind {
			case "reference":
				if key := strings.ToLower(strings.TrimSpace(step.Target)); !visited[key+"\x00"+strings.Join(loops, "\x00")] {
					visited[key+"\x00"+strings.Join(loops, "\x00")] = true
					walk(targets[key], targets, loops)
				}
			case "assignment":
				value("", step.Assignment.Formula)
				for _, part := range step.Assignment.Merge {
					value(part.Ref, part.Expression)
				}
				move(step.Assignment.SourceField, step.Assignment.Target)
				one.writes = append(one.writes, step.Assignment.Target)
			case "fieldUpdate":
				record(step.FieldUpdates)
			case "recordUpdate":
				if strings.TrimSpace(step.RecordUpdate.ObjectName) == "" && (step.RecordUpdate.InputReference == "" || strings.EqualFold(strings.TrimSpace(step.RecordUpdate.InputReference), "$Record")) {
					record(step.RecordUpdate.InputAssignments)
				}
			case "recordLookup":
				for _, item := range step.RecordLookup.Criteria {
					value(item.UnreadReference+item.SourceField, item.Formula)
				}
				one.writes = append(one.writes, step.RecordLookup.Name, step.RecordLookup.OutputReference)
				for _, output := range step.RecordLookup.OutputAssignments {
					one.writes = append(one.writes, output.Target)
				}
			case "recordCreate":
				value(step.RecordCreate.InputReference, "")
				one.writes = append(one.writes, step.RecordCreate.Name, step.RecordCreate.AssignRecordIDToReference)
			case "action":
				for _, input := range step.Action.Inputs {
					value(input.UnreadReference+input.SourceField, input.Formula)
				}
				one.writes = append(one.writes, step.Action.Name)
				for _, output := range step.Action.Outputs {
					one.writes = append(one.writes, output.AssignTo)
				}
			case "subflow":
				for _, input := range step.Subflow.InputAssignments {
					value(input.UnreadReference+input.SourceField, input.Formula)
				}
				one.writes = append(one.writes, step.Subflow.Name)
				for _, output := range step.Subflow.OutputAssignments {
					one.writes = append(one.writes, output.Target)
				}
			case "transform":
				value(step.Transform.SourceCollection, "")
				one.writes = append(one.writes, step.Transform.Name, step.Transform.TargetCollection)
				for _, mapping := range step.Transform.FieldMappings {
					item := mapping.UnreadReference + mapping.SourceField
					move(item, step.Transform.Name+"."+mapping.Field)
					move(step.Transform.SourceCollection+"."+item, step.Transform.Name+"."+mapping.Field)
					if step.Transform.TargetCollection != "" {
						move(item, step.Transform.TargetCollection+"."+mapping.Field)
						move(step.Transform.SourceCollection+"."+item, step.Transform.TargetCollection+"."+mapping.Field)
					}
				}
			case "collectionProcessor":
				move(step.CollectionProcessor.CollectionReference, step.CollectionProcessor.Name)
				move(step.CollectionProcessor.CollectionReference, step.CollectionProcessor.TargetCollection)
				one.writes = append(one.writes, step.CollectionProcessor.Name, step.CollectionProcessor.TargetCollection)
			case "loop":
				move(step.Loop.CollectionReference, step.Loop.Name)
				move(step.Loop.CollectionReference, step.Loop.CurrentItemReference)
				walk(step.Loop.Steps, targets, append(append([]string(nil), loops...), step.Loop.CollectionReference))
			}
			elements = append(elements, one)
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
			for _, copied := range one.copies {
				again = rule.CopyUnfilled(by, copied[0], by, copied[1]) || again
			}
			lacks := ""
			for _, name := range one.reads {
				if lacks = FlowUnfilledBy(by, name, rule.declares); lacks != "" {
					break
				}
			}
			if lacks == "" {
				continue
			}
			for _, name := range one.writes {
				if key := flowNameKey(name); key != "" && by[key] == "" {
					by[key], again = lacks, true
				}
			}
		}
	}
}

// CopyUnfilled gives target in to the mark of source, a name of this flow, and the marks of
// single fields of source, in from. A mark that is there stays. It reports a new one.
func (rule FlowRule) CopyUnfilled(from map[string]string, source string, to map[string]string, target string) bool {
	key, at := flowNameKey(source), flowNameKey(target)
	if key == "" || at == "" || len(from) == 0 {
		return false
	}
	marks := make(map[string]string)
	if element := FlowUnfilledBy(from, source, rule.declares); element != "" {
		marks[at] = element
	}
	for name, element := range from {
		// A record that is copied into a field of itself would go on without an end.
		if field, inside := strings.CutPrefix(name, key+"."); inside && strings.Count(at+"."+field, ".") < 6 {
			marks[at+"."+field] = element
		}
	}
	added := false
	for name, element := range marks {
		if element != "" && to[name] == "" {
			to[name], added = element, true
		}
	}
	return added
}

func (rule FlowRule) declares(name string) bool {
	for _, variable := range rule.Variables {
		if strings.EqualFold(strings.TrimSpace(variable.Name), name) {
			return true
		}
	}
	return false
}

// FlowUnfilledBy is the element that Glade passes over and that would have filled what
// reference names, or something that holds it, and is empty for a name without a mark. A
// field of $Record can stand without $Record, unless declared reports a variable.
func FlowUnfilledBy(by map[string]string, reference string, declared func(name string) bool) string {
	key := flowNameKey(reference)
	if len(by) == 0 || key == "" {
		return ""
	}
	for name := key; name != ""; name = name[:max(strings.LastIndex(name, "."), 0)] {
		if element := by[name]; element != "" {
			return element
		}
	}
	if element := by["$record."+key]; element != "" && !declared(key) {
		return element
	}
	return ""
}

// flowNameKey is the name of a variable, an element, $Record or a field of one of them, in
// small letters, and empty for another global variable. "$read." is the name under which an
// interview hands on a value that it has read.
func flowNameKey(reference string) string {
	key := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(reference)), "$read.")
	if strings.HasPrefix(key, "$") && key != "$record" && !strings.HasPrefix(key, "$record.") {
		return ""
	}
	return key
}

// FlowMergeNames lists what the merge fields of a text name.
func FlowMergeNames(text string) []string {
	var names []string
	for {
		_, rest, found := strings.Cut(text, "{!")
		name, after, closed := strings.Cut(rest, "}")
		if !found || !closed {
			return names
		}
		names, text = append(names, strings.TrimSpace(name)), after
	}
}

func flowNamesIn(formula string) []string {
	return strings.FieldsFunc(formula, func(r rune) bool {
		return r != '_' && r != '.' && r != '$' && (r < '0' || r > '9') && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z')
	})
}
