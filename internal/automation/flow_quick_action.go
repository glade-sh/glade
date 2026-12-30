package automation

import (
	"encoding/xml"
	"path/filepath"
	"strings"

	"github.com/glade-sh/glade/internal/project"
)

// A flow can run a quick action of an object. One of type Create that names the field of
// the parent makes a record under the record of contextId, with the other inputs as its
// fields. Its triggers run, and it counts against no limit of the transaction.
//
// NATIVE flow_notification/org.tsv quick rows, istest 62.0. Every other kind of quick
// action is named as not carried out.

type flowQuickActionXML struct {
	Type              string `xml:"type"`
	TargetObject      string `xml:"targetObject"`
	TargetParentField string `xml:"targetParentField"`
}

// flowQuickActions are the quick actions of a project by name, "Object.Action".
type flowQuickActions map[string]flowQuickActionXML

func loadFlowQuickActions(p project.Project, readMetadata func(string) ([]byte, error)) flowQuickActions {
	if len(p.FlowFiles) == 0 {
		return nil
	}
	out := flowQuickActions{}
	for _, path := range p.QuickActionFiles {
		data, err := readMetadata(path)
		if err != nil {
			continue
		}
		var action flowQuickActionXML
		if xml.Unmarshal(data, &action) != nil || !strings.EqualFold(strings.TrimSpace(action.Type), "Create") ||
			strings.TrimSpace(action.TargetObject) == "" || strings.TrimSpace(action.TargetParentField) == "" {
			continue
		}
		name := strings.ToLower(filepath.Base(path))
		if cut := strings.LastIndex(name, ".quickaction"); cut > 0 {
			out[name[:cut]] = action
		}
	}
	return out
}

// creates turns the calls of these actions into Create Records elements. The path through
// the flow stays, as an element is found by its name.
func (actions flowQuickActions) creates(raw *flowXML) {
	if len(actions) == 0 || strings.EqualFold(strings.TrimSpace(raw.ProcessType), "Workflow") {
		return
	}
	var kept []flowActionCallXML
	for _, call := range raw.ActionCalls {
		create, ok := actions.create(call)
		if ok {
			raw.RecordCreates = append(raw.RecordCreates, create)
			continue
		}
		kept = append(kept, call)
	}
	raw.ActionCalls = kept
}

func (actions flowQuickActions) create(call flowActionCallXML) (flowRecordCreateXML, bool) {
	action, ok := actions[strings.ToLower(strings.TrimSpace(call.ActionName))]
	if !ok || !strings.EqualFold(strings.TrimSpace(call.ActionType), "quickAction") || len(call.OutputParameters) != 0 {
		return flowRecordCreateXML{}, false
	}
	create := flowRecordCreateXML{
		Name: call.Name, Label: call.Label, Object: strings.TrimSpace(action.TargetObject),
		Connector: call.Connector, FaultConnector: call.FaultConnector, quickAction: true,
	}
	parent := false
	for _, input := range call.InputParameters {
		field := strings.TrimSpace(input.Name)
		if strings.EqualFold(field, "contextId") {
			field, parent = strings.TrimSpace(action.TargetParentField), true
		}
		create.Fields = append(create.Fields, flowFieldAssignmentXML{Field: field, Value: input.Value})
	}
	return create, parent
}
