package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

func flowCoreDeleteRule(rule storage.FlowRule) bool {
	return strings.EqualFold(strings.TrimSpace(rule.RecordTriggerType), "Delete") && strings.EqualFold(strings.TrimSpace(rule.TriggerType), "RecordBeforeDelete")
}

// Explicit delete-triggered flows can create audit records and update related
// records, including through a subflow. Before-save flows keep their restrictions.
func flowCoreTriggeredStepsSafe(rule storage.FlowRule, steps []storage.FlowStep, label string) bool {
	explicitDelete := flowCoreDeleteRule(rule) && strings.EqualFold(label, "before-delete")
	return flowStepsBeforeSaveSafeWithTargets(steps, strings.EqualFold(label, "before-delete"), explicitDelete, rule.StepTargets)
}

// A singleton Get Records result can gate related-record creation with a
// Contains decision on one of its text fields (flow_decision_criteria_native).
func flowDeleteLookupDecisionSupported(steps []storage.FlowStep, targets map[string][]storage.FlowStep) bool {
	var lookupName string
	var branches []storage.FlowBranch
	if !flowStepsSatisfy(steps, targets, func(step storage.FlowStep, root bool) bool {
		if !root {
			// The captured branches create records directly. A second lookup
			// or decision cannot inherit the outer decision's support.
			return step.Kind == "recordCreate"
		}
		if lookupName == "" {
			lookup := step.RecordLookup
			if step.Kind != "recordLookup" || lookup.Name == "" || !lookup.StoreOutputAutomatically || !lookup.GetFirstRecordOnly {
				return false
			}
			lookupName = lookup.Name
			return true
		}
		if step.Kind != "decision" || len(step.Branches) == 0 || branches != nil {
			return false
		}
		branches = step.Branches
		return true
	}) {
		return false
	}
	found := false
	for _, branch := range branches {
		if branch.Default {
			continue
		}
		if len(branch.Criteria) == 0 || branch.Formula != "" {
			return false
		}
		for _, criterion := range branch.Criteria {
			name, field, ok := strings.Cut(criterion.Field, ".")
			if !ok || field == "" || strings.Contains(field, ".") || !strings.EqualFold(name, lookupName) ||
				!strings.EqualFold(criterion.Operation, "contains") || flowCriteriaResourceReference(criterion) != "" {
				return false
			}
			found = true
		}
	}
	return found
}
