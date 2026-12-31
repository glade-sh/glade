package automation

import "strings"

// flowRoutedDecisionNeedsGraph reports a routed Decision that the flat branch
// projection cannot hold. The projection keeps only the chosen outcome's path and
// treats every Decision as a sibling alternative: it loses an element before the
// Decision (flow_assign_routes, API 62.0 and 67.0). It has no interview, and so no
// value for a resource on the right or a formula on the left (flow_decisions, 62.0).
//
// The projection stays for a Decision with one condition that Glade cannot read:
// there the flow goes on without the outcome, and the loader names it. The ordered
// steps would fail the save.
//
// Orchestration flows are unsupported and keep their earlier projection, so
// their unsupported-target diagnostics do not change.
func flowRoutedDecisionNeedsGraph(raw flowXML) bool {
	start := strings.TrimSpace(raw.Start.Connector.TargetReference)
	if start == "" || flowIsOrchestration(raw) {
		return false
	}
	routed := 0
	startsAtDecision, readable, resources := false, !flowIsProcess(raw), false
	for _, decision := range raw.Decisions {
		if len(decision.Rules) == 0 || !flowDecisionHasRoutedBranch(decision) {
			continue
		}
		routed++
		if strings.EqualFold(start, strings.TrimSpace(decision.Name)) {
			startsAtDecision = true
		}
		for _, rule := range decision.Rules {
			resources = resources || flowOutcomeNeedsInterview(raw, rule)
			for _, condition := range rule.Conditions {
				readable = readable && flowConditionUnread(condition) == ""
			}
		}
	}
	return routed > 1 || routed == 1 && (!startsAtDecision || resources && readable)
}

// flowIsProcess reports a process of Process Builder. It keeps the readers of its captured
// shapes.
func flowIsProcess(raw flowXML) bool {
	processType := strings.TrimSpace(raw.ProcessType)
	return processType != "" && !strings.EqualFold(processType, "AutoLaunchedFlow")
}

func flowIsOrchestration(raw flowXML) bool {
	processType := strings.ToLower(strings.TrimSpace(raw.ProcessType))
	return len(raw.OrchestratedStages) > 0 || len(raw.Stages) > 0 || strings.Contains(processType, "orchestrat")
}
