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
