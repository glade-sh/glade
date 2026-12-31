package automation

import (
	"fmt"
	"strings"
)

// A condition that Glade cannot answer for any record is known when the flow is loaded.
// flowConditionUnread is the one place that finds it. An outcome with such a condition
// that release 0.5.5 did not test either is left out, and named: the save goes through and
// takes the next outcome. An outcome that 0.5.5 tested and failed at still fails.

// flowConditionUnread says why no record can answer a condition of a decision, or "".
func flowConditionUnread(condition flowConditionXML) string {
	left, right := strings.TrimSpace(condition.LeftValueReference), strings.TrimSpace(condition.RightValue.ElementReference)
	if strings.EqualFold(strings.TrimSpace(condition.Operator), "IsChanged") {
		// No capture says what a parent, a formula or a variable was before the save.
		if field := flowRecordSourceFieldReference(left); field == "" || strings.Contains(field, ".") {
			return fmt.Sprintf("whether %q has changed is not known", left)
		}
	}
	if !flowDecisionGlobalReadable(left) {
		return fmt.Sprintf("%q cannot be read", left)
	}
	if !flowDecisionGlobalReadable(right) && !strings.HasPrefix(strings.ToLower(right), "$label.") {
		return fmt.Sprintf("%q cannot be read", right)
	}
	return ""
}

// flowRuleUnread is flowConditionUnread for the first such condition of a group.
func flowRuleUnread(rule flowDecisionRuleXML, group []int) string {
	for _, i := range group {
		if i < len(rule.Conditions) {
			if reason := flowConditionUnread(rule.Conditions[i]); reason != "" {
				return reason
			}
		}
	}
	return ""
}

// noteOutcomeLeftOut names an outcome that no record can take.
func (raw flowXML) noteOutcomeLeftOut(decision, outcome, reason string) {
	raw.note(decision, DropPath, fmt.Sprintf("decision %q branch %q is not tested: %s; the next outcome is taken", decision, outcome, reason))
}

// flowDecisionGlobalReadable reports false for a global variable that the decision step
// has no reader for.
func flowDecisionGlobalReadable(reference string) bool {
	root, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(reference)), ".")
	switch root {
	case "$record", "$record__prior", "$user", "$userrole", "$profile", "$permission", "$setup", "$flow", "$globalconstant":
		return true
	}
	return !strings.HasPrefix(root, "$")
}
