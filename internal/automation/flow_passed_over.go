package automation

import (
	"encoding/xml"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// A variable that an element fills which Glade passes over is empty in Glade and perhaps
// not in Salesforce. This file marks every such variable (storage.FlowVariable.Unfilled),
// for every element that flowDropped names. A filter of Get, Update or Delete Records that
// would find every record by the empty variable fails (flowUnfilled in dml).

// flowPassedOver names, for the parts of a flow that are left out, the variables and
// elements that lack their value, each with the element that would have filled it.
func flowPassedOver(raw flowXML, diagnostics []diagnostic.Diagnostic) map[string]string {
	parts := diagnostics
	if raw.notes != nil {
		parts = append(append([]diagnostic.Diagnostic(nil), diagnostics...), raw.notes.parts...)
	}
	by := make(map[string]string)
	for _, part := range parts {
		name := strings.TrimSpace(part.Component)
		if name == "" || part.Effect == "" || part.Effect == string(DropPath) {
			continue
		}
		is := func(names ...string) bool { return strings.EqualFold(strings.TrimSpace(firstNonBlank(names...)), name) }
		fills := func(references ...string) {
			for _, reference := range references {
				if key := storage.FlowNameRoot(reference); key != "" && by[key] == "" {
					by[key] = name
				}
			}
		}
		for _, assignment := range raw.Assignments {
			if is(assignment.Name, assignment.Label) {
				for _, item := range assignment.Items {
					fills(item.AssignToReference)
				}
			}
		}
		for _, lookup := range raw.RecordLookups {
			if is(lookup.Name, lookup.Label) {
				fills(name, lookup.OutputReference)
				for _, output := range lookup.OutputAssignments {
					fills(output.AssignToReference)
				}
			}
		}
		for _, create := range raw.RecordCreates {
			if is(create.Name, create.Label) {
				fills(name, create.AssignRecordIDToReference)
			}
		}
		for _, action := range raw.ActionCalls {
			if is(action.Name, action.Label, action.ActionName) {
				fills(name)
				for _, output := range action.OutputParameters {
					fills(output.AssignToReference)
				}
			}
		}
		for _, subflow := range raw.Subflows {
			if is(subflow.Name, subflow.Label) {
				fills(name)
				for _, output := range subflow.OutputAssignments {
					fills(output.AssignToReference)
				}
			}
		}
		for _, transform := range raw.Transforms {
			if is(transform.Name, transform.Label) {
				fills(name, transform.TargetCollection)
			}
		}
		for _, processor := range raw.CollectionProcessors {
			if is(processor.Name, processor.Label) {
				fills(name)
			}
		}
	}
	return by
}

// flowMarkUnfilled marks the variables of a flow that lack their value with by, and
// reports a new mark.
func flowMarkUnfilled(rule *storage.FlowRule, by map[string]string) bool {
	if len(by) == 0 {
		return false
	}
	for _, variable := range rule.Variables {
		if variable.Unfilled != "" {
			by[storage.FlowNameRoot(variable.Name)] = variable.Unfilled
		}
	}
	rule.SpreadUnfilled(by)
	marked := false
	for i := range rule.Variables {
		if variable := &rule.Variables[i]; variable.Unfilled == "" {
			variable.Unfilled = by[storage.FlowNameRoot(variable.Name)]
			marked = marked || variable.Unfilled != ""
		}
	}
	return marked
}

// markSubflowOutputs marks what a subflow would have filled in the flow that calls it: all
// of its outputs when it does nothing (noteSubflowsWithoutOrder), and else those that it
// does not fill itself.
func markSubflowOutputs(idx *Index) {
	rules := make(map[string]storage.FlowRule)
	calls := false
	for _, flow := range idx.Flows {
		calls = calls || len(flow.subflows) != 0
		for _, rule := range flow.Rules {
			rules[strings.ToLower(rule.Name)] = rule
		}
	}
	for again := calls; again; {
		again = false
		for i := range idx.Flows {
			by := make(map[string]string)
			for _, call := range idx.Flows[i].subflows {
				called, found := rules[strings.ToLower(strings.TrimSpace(call.FlowName))]
				if !found {
					continue
				}
				element := strings.TrimSpace(firstNonBlank(call.Name, call.Label))
				if called.OnlyWithoutOrder() {
					by[storage.FlowNameRoot(element)] = element
				}
				for _, output := range call.OutputAssignments {
					by[storage.FlowNameRoot(output.AssignToReference)] = subflowOutputUnfilled(called, output.Name, element)
				}
			}
			for name, element := range by {
				if name == "" || element == "" {
					delete(by, name)
				}
			}
			for j := range idx.Flows[i].Rules {
				again = flowMarkUnfilled(&idx.Flows[i].Rules[j], by) || again
			}
		}
	}
}

// subflowOutputUnfilled is the element that would have filled an output of a subflow, or
// is empty.
func subflowOutputUnfilled(called storage.FlowRule, output, element string) string {
	if called.OnlyWithoutOrder() {
		return element
	}
	for _, variable := range called.Variables {
		if variable.Unfilled != "" && storage.FlowNameRoot(variable.Name) == storage.FlowNameRoot(output) {
			if strings.Contains(variable.Unfilled, " of flow ") {
				return variable.Unfilled
			}
			return variable.Unfilled + " of flow " + called.Name
		}
	}
	return ""
}

// customLabelNames reads the names of the custom labels of a project, in small letters. A
// file that cannot be read has none.
func customLabelNames(p project.Project, readMetadata func(string) ([]byte, error)) map[string]bool {
	names := make(map[string]bool)
	for _, path := range p.LabelFiles {
		var file struct {
			Labels []struct {
				Name string `xml:"fullName"`
			} `xml:"labels"`
		}
		data, err := readMetadata(path)
		if err != nil || xml.Unmarshal(data, &file) != nil {
			continue
		}
		for _, label := range file.Labels {
			names[strings.ToLower(strings.TrimSpace(label.Name))] = true
		}
	}
	return names
}
