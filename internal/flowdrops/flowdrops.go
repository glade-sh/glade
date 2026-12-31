// Package flowdrops lists everything of a project's flows that Glade does not run as
// Salesforce does: what the loader leaves out (automation.Index.Dropped) and the
// conditions that the engine cannot evaluate (dml.FlowConditionsUnread).
package flowdrops

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/automation"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// List returns the dropped parts of the flows of a loaded project, each once.
func List(idx automation.Index) []automation.Dropped {
	seen := make(map[automation.Dropped]bool)
	var out []automation.Dropped
	for _, part := range automation.DroppedParts(Diagnostics(idx)) {
		if !seen[part] {
			seen[part] = true
			out = append(out, part)
		}
	}
	return out
}

// Diagnostics returns the diagnostics of a loaded project's automation with those of
// every dropped part.
func Diagnostics(idx automation.Index) []diagnostic.Diagnostic {
	out := append(append([]diagnostic.Diagnostic(nil), idx.Diagnostics...), idx.Noted...)
	return append(append(out, unreadConditions(idx)...), unreadInputs(idx)...)
}

// unreadInputs names the inputs of Apex actions that Glade cannot give. In a flow of a save
// the method gets null for them.
func unreadInputs(idx automation.Index) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	org := storage.NewOrgState()
	for name, definition := range idx.ObjectDefinitions() {
		org.Objects[name] = storage.ProjectObjectState(definition)
	}
	labels := false
	for _, flow := range idx.Flows {
		var definition storage.ObjectDefinition
		if flow.ObjectName != "" {
			ensureStandardObject(&org, flow.ObjectName)
			if name, ok := storage.ResolveObjectName(org, flow.ObjectName); ok {
				definition = org.Objects[name].Definition
			}
		}
		for _, rule := range flow.Rules {
			unread := dml.FlowActionInputsUnread(&org, definition, rule)
			for _, one := range unread {
				if labels || !strings.HasPrefix(strings.ToLower(one.What), "$label.") {
					continue
				}
				labels = true
				for name := range idx.LabelNames() {
					org.Metadata.Labels = append(org.Metadata.Labels, storage.LabelMetadata{Name: name, Value: name})
				}
				unread = dml.FlowActionInputsUnread(&org, definition, rule)
				break
			}
			for _, one := range unread {
				if strings.Count(strings.SplitN(one.What, " (", 2)[0], ".") > 1 && strings.HasPrefix(strings.ToLower(one.What), "$label.") {
					continue // A label of a package, which is not in the project.
				}
				out = append(out, automation.Dropped{File: flow.File, Flow: rule.Name, Element: one.Action, Effect: automation.DropValue,
					Reason: fmt.Sprintf("the input %q of the action %q is null in a save; Glade cannot read %s", one.Input, one.Action, one.What)}.Diagnostic())
			}
		}
	}
	return out
}

func unreadConditions(idx automation.Index) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	var org storage.OrgState
	for _, flow := range idx.Flows {
		if flow.ObjectName == "" || len(flow.Rules) == 0 {
			continue
		}
		if org.Objects == nil {
			org = storage.NewOrgState()
			for name, definition := range idx.ObjectDefinitions() {
				org.Objects[name] = storage.ProjectObjectState(definition)
			}
		}
		ensureStandardObject(&org, flow.ObjectName)
		name, ok := storage.ResolveObjectName(org, flow.ObjectName)
		if !ok {
			continue // The metadata of the object is not in the project.
		}
		// A formula can read the parents of the record.
		definition := org.Objects[name].Definition
		for _, field := range definition.Fields {
			for _, parent := range field.ReferenceTo {
				ensureStandardObject(&org, parent)
			}
		}
		for _, rule := range flow.Rules {
			for _, unread := range dml.FlowConditionsUnread(&org, definition, rule) {
				effect := automation.DropFlow
				if unread.Outcome != "" {
					effect = automation.DropPath
				}
				out = append(out, automation.Dropped{File: flow.File, Flow: rule.Name, Element: unread.Outcome, Effect: effect, Reason: unread.Reason}.Diagnostic())
			}
		}
	}
	return out
}

func ensureStandardObject(org *storage.OrgState, name string) {
	if standard, ok := storage.ResolveKnownStandardObjectName(name); ok {
		storage.EnsureStandardObject(org, standard)
	}
}
