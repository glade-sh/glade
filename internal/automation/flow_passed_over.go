package automation

import (
	"encoding/xml"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// Propagate the presence of a write up the call graph at load time.
// A shared child inherits the caller's flag only for that interview.
func markFlowCallers(flows []Flow) {
	callers := make(map[string][]*storage.FlowRule)
	var pending []string
	for _, flow := range flows {
		for i := range flow.Rules {
			rule := &flow.Rules[i]
			if rule.HasUpdateOrDelete {
				pending = append(pending, strings.ToLower(rule.Name))
				continue
			}
			for _, call := range flow.subflows {
				name := strings.ToLower(strings.TrimSpace(call.FlowName))
				callers[name] = append(callers[name], rule)
			}
		}
	}
	for len(pending) > 0 {
		name := pending[0]
		pending = pending[1:]
		for _, caller := range callers[name] {
			if !caller.HasUpdateOrDelete {
				caller.HasUpdateOrDelete = true
				pending = append(pending, strings.ToLower(caller.Name))
			}
		}
	}
}

// Keep one reason, not a list of resources. A subflow contributes its
// reason only when the interview actually calls it.
func flowPassedOver(raw flowXML, diagnostics []diagnostic.Diagnostic) string {
	parts := diagnostics
	if raw.notes != nil {
		parts = append(append([]diagnostic.Diagnostic(nil), parts...), raw.notes.parts...)
	}
	for _, part := range parts {
		if part.Effect == "" || part.Effect == string(DropFlow) {
			continue
		}
		if name := strings.TrimSpace(part.Component); name != "" {
			return name
		}
		return part.Message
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
