package automation

import "strings"

// flowConditionalWaits reads a Wait element whose events all have conditions as a decision:
// an event whose conditions hold pauses the interview, and without one the default path
// runs at once, in the same transaction. Without a default path the flow ends.
//
// NATIVE flow_waits/org.tsv, istest 62.0. Salesforce refuses a Wait in a flow that a record
// starts, so only the others are read.
func flowConditionalWaits(raw *flowXML) {
	if strings.TrimSpace(raw.Start.Object) != "" || strings.EqualFold(strings.TrimSpace(raw.ProcessType), "Workflow") {
		return
	}
	for i := range raw.Waits {
		wait := &raw.Waits[i]
		if len(wait.Events) == 0 || wait.pauses() || wait.unread() {
			continue
		}
		decision := flowDecisionXML{Name: wait.Name, DefaultConnector: wait.DefaultConnector}
		wait.element = wait.Name
		wait.Name = "$pause." + wait.Name
		for _, event := range wait.Events {
			event.Connector.TargetReference = wait.Name
			decision.Rules = append(decision.Rules, event)
		}
		wait.Events = []flowDecisionRuleXML{{}} // One that always pauses.
		raw.Decisions = append(raw.Decisions, decision)
	}
}

// unread reports a Wait with an event that no record can answer. It stays a pause.
func (wait flowWaitXML) unread() bool {
	for _, event := range wait.Events {
		if flowRuleUnread(event, flowAllConditions(event)) != "" {
			return true
		}
	}
	return false
}
