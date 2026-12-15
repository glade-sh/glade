package automation

import (
	"bytes"
	"encoding/xml"
	"io"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
)

// FlowVersionDiagnosticCode marks a Flow rejected by API version validation.
const FlowVersionDiagnosticCode = "GLADEAUTO005"

// FlowDeploymentDiagnostics validates the Flow XML vocabulary at the Metadata API
// version used to submit it. A Flow's own apiVersion controls its execution.
func FlowDeploymentDiagnostics(p project.Project, api string) []diagnostic.Diagnostic {
	api, err := apexversion.NormalizeSource(api)
	if err != nil {
		return nil
	}
	if api != "50.0" {
		return nil
	}
	p.RequestedSourceAPIVersion = api
	shapes := make(map[string]project.FlowVersionShape)
	positions := make(map[string]*diagnostic.Range)
	for _, path := range p.FlowFiles {
		data, err := p.ReadFile(path)
		if err != nil {
			// The project Flow reader reports file errors.
			continue
		}
		_, position, calls := flowMetadataVersionProperty(data)
		shape := project.FlowVersionShape{Subflows: calls}
		if position != nil {
			shape.ActionTransactionModelPosition = position.Start
		}
		shapes[path] = shape
		positions[path] = position
	}
	var problems []diagnostic.Diagnostic
	for _, rejection := range project.FlowVersionRejectionsFromShapes(p, shapes) {
		problems = append(problems, diagnostic.Diagnostic{
			Code: FlowVersionDiagnosticCode, Severity: diagnostic.Error, File: rejection.File,
			Message: rejection.Message, Range: positions[rejection.File],
		})
	}
	return problems
}

func flowMetadataVersionProperty(data []byte) (string, *diagnostic.Range, []project.FlowVersionSubflow) {
	type element struct {
		name  string
		start diagnostic.Position
	}
	var stack []element
	var rootClosed bool
	atStart := true
	var property string
	var position *diagnostic.Range
	var calls []project.FlowVersionSubflow
	decoder := xml.NewDecoder(bytes.NewReader(data))
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return property, position, calls
		}
		if err != nil {
			return "", nil, nil
		}
		switch node := token.(type) {
		case xml.CharData:
			if atStart {
				node = bytes.TrimPrefix(node, []byte("\uFEFF"))
			}
			if len(stack) == 0 && len(bytes.Trim(node, " \t\r\n")) != 0 {
				return "", nil, nil
			}
		case xml.Directive:
			if rootClosed {
				return "", nil, nil
			}
		case xml.ProcInst:
			if rootClosed && strings.EqualFold(node.Target, "xml") {
				return "", nil, nil
			}
		case xml.StartElement:
			if rootClosed {
				return "", nil, nil
			}
			name := node.Name.Local
			if len(stack) == 1 && stack[0].name == "Flow" && name == "subflows" {
				var call project.FlowVersionSubflow
				if decoder.DecodeElement(&call, &node) != nil {
					return "", nil, nil
				}
				calls = append(calls, call)
				continue
			}
			// Metadata diagnostics point just past the opening tag of the containing element.
			if len(stack) == 2 && stack[0].name == "Flow" && stack[1].name == "actionCalls" && name == "flowTransactionModel" && property == "" {
				property = name
				position = &diagnostic.Range{Start: stack[1].start, End: stack[1].start}
			}
			line, column := decoder.InputPos()
			stack = append(stack, element{name, diagnostic.Position{Line: line, Column: column, Offset: int(decoder.InputOffset())}})
		case xml.EndElement:
			stack = stack[:len(stack)-1]
			rootClosed = len(stack) == 0
		}
		atStart = false
	}
}
