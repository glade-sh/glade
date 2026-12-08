package automation

import "strings"

func flowRecordAssignmentSource(raw flowXML, item flowAssignmentItemXML, variables map[string]flowVariableXML, fallback string) string {
	operator := strings.TrimSpace(item.Operator)
	if !strings.EqualFold(operator, "Assign") && !strings.EqualFold(operator, "Add") {
		return fallback
	}
	variable, ok := variables[strings.ToLower(strings.TrimSpace(item.AssignToReference))]
	if !ok || (variable.IsCollection && !strings.EqualFold(operator, "Add")) {
		return fallback
	}
	reference := strings.TrimSpace(item.Value.ElementReference)
	parts := strings.Split(reference, ".")
	if (len(parts) != 2 && len(parts) != 3) || !strings.EqualFold(parts[0], "$Record") {
		return fallback
	}
	// Before-save Date variables read the triggering field through the frame.
	dateAssignment := strings.EqualFold(variable.DataType, "Date") && strings.EqualFold(operator, "Assign") && len(parts) == 2 &&
		strings.EqualFold(raw.Start.TriggerType, "RecordBeforeSave") && strings.EqualFold(raw.Start.RecordTriggerType, "CreateAndUpdate")
	if !strings.EqualFold(strings.TrimSpace(variable.DataType), "String") && !dateAssignment {
		return fallback
	}
	for _, part := range parts[1:] {
		if strings.TrimSpace(part) == "" {
			return fallback
		}
	}
	// Preserve the explicit record binding when a variable shares a field name.
	return reference
}
