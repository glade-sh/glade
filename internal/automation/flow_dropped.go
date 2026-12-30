package automation

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/storage"
)

// A flow, or a part of one, that Glade does not run as Salesforce does is named in one
// place: flowDropped makes its diagnostic, and Index.Dropped lists them. The check
// command, the test report and the server read that list. A place that leaves a part of
// a flow out without calling flowDropped drops it silently, and is a fault.
//
// A skipped part makes the interview incomplete for record filters.

// DropEffect is what a dropped part means for its flow.
type DropEffect string

const (
	// DropFlow: the whole flow does not run.
	DropFlow DropEffect = "flow"
	// DropElement: one element is left out, and the flow goes on after it.
	DropElement DropEffect = "element"
	// DropRest: the flow stops at this element; what follows it does not run.
	DropRest DropEffect = "rest"
	// DropPath: a decision can take another path than in Salesforce.
	DropPath DropEffect = "path"
	// DropValue: the flow runs, with another value or condition than in Salesforce.
	DropValue DropEffect = "value"
)

// Dropped is one part of a flow that Glade does not run as Salesforce does.
type Dropped struct {
	File    string     `json:"file,omitempty"`
	Flow    string     `json:"flow"`
	Element string     `json:"element,omitempty"`
	Effect  DropEffect `json:"effect"`
	Reason  string     `json:"reason"`
}

const flowDroppedCode = "GLADEAUTO002"

// flowDropped is the diagnostic of a dropped part. element is empty for the flow as a
// whole.
func flowDropped(path, flow, element string, effect DropEffect, reason string) diagnostic.Diagnostic {
	message := reason
	if flow != "" {
		message = flow + ": " + reason
	}
	return diagnostic.Diagnostic{Severity: diagnostic.Warning, Code: flowDroppedCode, Message: message, File: path, Component: element, Effect: string(effect)}
}

// flowRefused is the diagnostic of a flow that does not run because Salesforce refuses to
// deploy it. element is empty where no element is named.
func flowRefused(path, element, reason string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADEAUTO004", Message: reason, File: path, Component: element, Effect: string(DropFlow)}
}

// flowPart is a dropped part found while a path is walked, before the file and the flow
// are named. flowNamed names them.
func flowPart(element string, effect DropEffect, reason string) diagnostic.Diagnostic {
	return flowDropped("", "", element, effect, reason)
}

// flowNotes collects the parts that the loader has always left out without a diagnostic.
// They stay apart from the diagnostics (Index.Noted), which decide what runs.
type flowNotes struct {
	path, flow string
	parts      []diagnostic.Diagnostic
}

// note names such a part, once. A flow that is not compiled from a file has no notes.
func (raw flowXML) note(element string, effect DropEffect, reason string) {
	if raw.notes == nil {
		return
	}
	part := flowDropped(raw.notes.path, raw.notes.flow, element, effect, reason)
	for _, known := range raw.notes.parts {
		if known.Component == part.Component && known.Effect == part.Effect && known.Message == part.Message {
			return
		}
	}
	raw.notes.parts = append(raw.notes.parts, part)
}

// flowNamed names the file and the flow of a part.
func flowNamed(path, flow string, part diagnostic.Diagnostic) diagnostic.Diagnostic {
	return flowDropped(path, flow, part.Component, DropEffect(part.Effect), part.Message)
}

// flowEmptyOperand is the reference on the right of a condition that a projection
// reads as an empty literal, or "".
func flowEmptyOperand(value flowValueXML) string {
	if flowLiteralValue(value) != "" {
		return ""
	}
	reference := strings.TrimSpace(firstNonBlank(value.ElementReference, value.Formula, value.Expression))
	if strings.EqualFold(reference, "$GlobalConstant.EmptyString") {
		return ""
	}
	return reference
}

// flowOutcomeHasSuccessor reports whether a record that skips the outcome can run another.
func flowOutcomeHasSuccessor(decision flowDecisionXML, index int) bool {
	return index < len(decision.Rules)-1 || strings.TrimSpace(decision.DefaultConnector.TargetReference) != ""
}

// noteCreateID names a Create Records that stores its Id in a target that the model does
// not keep.
func (raw flowXML) noteCreateID(create flowRecordCreateXML, model storage.FlowRecordCreate) {
	target := strings.TrimSpace(create.AssignRecordIDToReference)
	if target != "" && model.AssignRecordIDToReference == "" {
		raw.note(model.Name, DropValue, fmt.Sprintf("record create node %q does not store the Id in %q", model.Name, target))
	}
}

// flowStartElementNotFollowed reports a flow that names its first element in
// startElementReference and whose elements the loader runs without their order: it has
// no start connector, is neither shape that is walked from that element, and has a
// decision, a loop or more than one element.
func flowStartElementNotFollowed(raw flowXML, variables map[string]flowVariableXML) bool {
	if strings.TrimSpace(raw.Start.Connector.TargetReference) != "" ||
		flowCoreScalarAssignmentStart(raw, variables) != "" || invocableFlowActionRecordAssignmentStart(raw, variables) != "" {
		return false
	}
	elements := len(raw.Assignments) + len(raw.RecordUpdates) + len(raw.RecordLookups) + len(raw.RecordCreates) + len(raw.RecordDeletes) +
		len(raw.ActionCalls) + len(raw.Subflows) + len(raw.CustomErrors) + len(raw.ApexPluginCalls) + len(raw.Transforms) + len(raw.CollectionProcessors)
	return len(raw.Decisions) > 0 || len(raw.Loops) > 0 || elements > 1
}

// flowFollowStartElement lets an old autolaunched flow, which names its first element in
// startElementReference and has no start element, follow its connectors as every other
// flow does. NATIVE flow_old_start/org.tsv, metadata API 45.0, 49.0 and 67.0.
func flowFollowStartElement(raw *flowXML, variables map[string]flowVariableXML) {
	start := strings.TrimSpace(raw.StartElementReference)
	if start != "" && strings.EqualFold(strings.TrimSpace(raw.ProcessType), "AutoLaunchedFlow") && strings.TrimSpace(raw.Start.Object) == "" && strings.TrimSpace(raw.Start.Connector.TargetReference) == "" &&
		(len(raw.Assignments) == 0 || flowStartElementNotFollowed(*raw, variables)) { // One assignment alone keeps its captured limits.
		raw.Start.Connector.TargetReference, raw.oldStart = start, true
	}
}

// Dropped lists the parts of the project's flows that the loader knows Glade does not run
// as Salesforce does: those with a diagnostic first, then the noted ones. The flowdrops
// package adds those that only the engine knows.
func (idx Index) Dropped() []Dropped {
	return DroppedParts(append(append([]diagnostic.Diagnostic(nil), idx.Diagnostics...), idx.Noted...))
}

// DroppedParts reads the dropped parts from diagnostics.
func DroppedParts(diagnostics []diagnostic.Diagnostic) []Dropped {
	var out []Dropped
	for _, d := range diagnostics {
		if d.Effect == "" {
			continue
		}
		out = append(out, Dropped{File: d.File, Flow: flowFileName(d.File), Element: d.Component, Effect: DropEffect(d.Effect), Reason: d.Message})
	}
	return out
}

// Diagnostic is the diagnostic of a part that another package found.
func (part Dropped) Diagnostic() diagnostic.Diagnostic {
	return flowDropped(part.File, part.Flow, part.Element, part.Effect, part.Reason)
}

// flowLoadFailure is the diagnostic of a flow file that cannot be read.
func flowLoadFailure(path string, err error) diagnostic.Diagnostic {
	failure := loadFailure(path, "flow", flowFileName(path), err)
	failure.Effect = string(DropFlow)
	return failure
}

// noteAction names an action that the engine accepts and does not carry out.
func (raw flowXML) noteAction(source flowActionCallXML, action storage.FlowAction) {
	if action.DoesNothing() {
		raw.note(action.Name, DropElement, fmt.Sprintf("action %q of type %s is not carried out", action.Name, firstNonBlank(action.ActionType, action.ActionName)))
	} else if len(action.Outputs) != len(source.OutputParameters) {
		raw.note(action.Name, DropValue, "the action leaves out an output assignment")
	}
}

// notePath names a scheduled path that never comes due.
func (raw flowXML) notePath(path storage.FlowPath) {
	if !strings.EqualFold(path.Kind, "async") && !path.IsRecordFieldSchedule() {
		raw.note(path.Name, DropRest, fmt.Sprintf("scheduled path %q does not run; only a path at the time of a field, without an offset, does", path.Name))
	}
}

// noteSubflowsWithoutOrder names the calls of a flow that has no ordered steps: as a
// subflow it does nothing.
func noteSubflowsWithoutOrder(idx *Index) {
	withoutOrder := make(map[string]bool)
	for _, flow := range idx.Flows {
		for _, rule := range flow.Rules {
			if rule.OnlyWithoutOrder() {
				withoutOrder[strings.ToLower(rule.Name)] = true
			}
		}
	}
	for _, flow := range idx.Flows {
		for _, call := range flow.subflows {
			if len(flow.Rules) > 0 && withoutOrder[strings.ToLower(strings.TrimSpace(call.FlowName))] {
				element := firstNonBlank(call.Name, call.Label)
				idx.Noted = append(idx.Noted, flowDropped(flow.File, flowFileName(flow.File), element, DropElement, fmt.Sprintf("subflow %q does nothing; the order of the elements of %q is not known", element, strings.TrimSpace(call.FlowName))))
			}
		}
	}
}
