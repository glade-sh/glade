package vm

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// RunRESTFlowLookup invokes a signed-in lookup action using its declared Flow mode.
// code identifies a per-input action fault. An error marks an unsupported action.
func (vm *VM) RunRESTFlowLookup(name string, input Value) (outputs Value, code, message string, err error) {
	rule, found := vm.autolaunchedFlowRule(name)
	if !found || !rule.Active || !strings.EqualFold(rule.ProcessType, "AutoLaunchedFlow") || rule.TriggerType != "" {
		return Null, "INVALID_ACTION", "Unknown flow action " + name, nil
	}
	if !vm.canRunFlowActions() {
		return Null, "UNKNOWN_EXCEPTION", "The running user doesn't have the required access to run the flow. Check the user’s flow run permissions and try again.", nil
	}
	fields, ok := restLookupFields(rule)
	if !ok {
		return Null, "", "", fmt.Errorf("unsupported Flow action %s", name)
	}
	switch strings.ToLower(rule.RunInMode) {
	case "", "defaultmode":
		rule.RunInMode = "UserMode"
	case "systemmodewithsharing", "systemmodewithoutsharing":
	default:
		return Null, "", "", fmt.Errorf("unsupported Flow action mode %q", rule.RunInMode)
	}
	interviewGUID, err := vm.randomUUIDText()
	if err != nil {
		return Null, "", "", err
	}
	if strings.EqualFold(rule.RunInMode, "UserMode") {
		// Check object access before field access across the entire action.
		for object := range fields {
			if !vm.currentUserObjectPermission(object, "isAccessible") {
				return restFlowLookupFault("INVALID_TYPE", interviewGUID)
			}
		}
		for object, names := range fields {
			for _, field := range names {
				if !vm.currentUserFieldPermission(object, field, "isAccessible") {
					return restFlowLookupFault("INVALID_FIELD", interviewGUID)
				}
			}
		}
	}
	var result Result
	out, _, err := vm.runInvocableFlowAction(rule, input, &result, interviewGUID)
	return out, "", "", err
}

func restFlowLookupFault(code, interviewGUID string) (Value, string, string, error) {
	values := NewStringMapValue(map[string]string{"Flow__InterviewStatus": "Error", "Flow__InterviewGuid": interviewGUID})
	return values, code, "<b>An unhandled fault has occurred in this flow</b><br>An unhandled fault has occurred while processing the flow.  Please contact your system administrator for more information.", nil
}

func (vm *VM) canRunFlowActions() bool {
	const perm = "PermissionsRunFlow"
	user := vm.fieldPermissionPrincipal()
	if vm.currentUserProfileName(user) == "System Administrator" || vm.recordHasAnyBooleanPermission("Profile", stringField(user, "ProfileId"), perm) {
		return true
	}
	for _, src := range vm.assignedPermissionSources(vm.currentUserID(), true) {
		if !vm.recordHasAnyBooleanPermission("PermissionSet", src.ID, perm) {
			continue
		}
		muted := false
		for _, id := range src.Mutes {
			if vm.recordHasAnyBooleanPermission("PermissionSet", id, perm) {
				muted = true
				break
			}
		}
		if !muted {
			return true
		}
	}
	return false
}

// The REST lookup route accepts scalar variables, Get Records and assignments
// from lookup fields. Collect every queried field before executing the interview.
func restLookupFields(rule storage.FlowRule) (map[string][]string, bool) {
	fields := map[string][]string{}
	lookups := map[string]string{}
	vars := map[string]bool{}
	for _, v := range rule.Variables {
		if v.IsCollection || !strings.EqualFold(v.DataType, "String") {
			return nil, false
		}
		vars[strings.ToLower(v.Name)] = true
	}
	var assignments []storage.FlowAssignment
	graphs := [][]storage.FlowStep{rule.Steps}
	for _, steps := range rule.StepTargets {
		graphs = append(graphs, steps)
	}
	for _, steps := range graphs {
		for _, step := range steps {
			if step.FaultTarget != "" || len(step.FaultBranch) > 0 {
				return nil, false
			}
			switch step.Kind {
			case "reference":
			case "recordLookup":
				l := step.RecordLookup
				if !l.StoreOutputAutomatically || !l.GetFirstRecordOnly || l.OutputReference != "" || len(l.OutputAssignments) > 0 {
					return nil, false
				}
				lookups[strings.ToLower(l.Name)] = l.ObjectName
				fields[l.ObjectName] = append(fields[l.ObjectName], l.QueriedFields...)
				if l.SortField != "" {
					fields[l.ObjectName] = append(fields[l.ObjectName], l.SortField)
				}
				for _, c := range l.Criteria {
					if c.SourceField != "" && !vars[strings.ToLower(c.SourceField)] {
						return nil, false
					}
					fields[l.ObjectName] = append(fields[l.ObjectName], c.Field)
				}
			case "assignment":
				assignments = append(assignments, step.Assignment)
			default:
				return nil, false
			}
		}
	}
	for _, a := range assignments {
		if !vars[strings.ToLower(a.Target)] || a.Formula != "" || len(a.Merge) > 0 {
			return nil, false
		}
		source, field, qualified := strings.Cut(a.SourceField, ".")
		if !qualified {
			if source != "" && !vars[strings.ToLower(source)] {
				return nil, false
			}
			continue
		}
		object := lookups[strings.ToLower(source)]
		if object == "" || field == "" || strings.Contains(field, ".") {
			return nil, false
		}
		fields[object] = append(fields[object], field)
	}
	return fields, len(lookups) > 0
}
