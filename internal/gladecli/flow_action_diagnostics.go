package gladecli

import (
	"encoding/xml"
	"fmt"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

// Diagnose authored Apex actions that refer to a package namespace absent
// from the project and its dependencies. Declared packages may have no
// source available locally, so their individual actions cannot be checked.
func withFlowActionNamespaceDiagnostics(result sema.Result, p project.Project, index typesys.Index) sema.Result {
	if len(p.FlowFiles) == 0 {
		return result
	}
	namespaces := map[string]bool{strings.ToLower(index.Project.Namespace): true}
	for _, namespace := range index.SourceNamespaces {
		namespaces[strings.ToLower(namespace)] = true
	}
	for _, namespace := range strings.Split(index.Project.SourcelessPackageNamespaces, ",") {
		namespaces[strings.ToLower(strings.TrimSpace(namespace))] = true
	}
	for _, dependency := range index.Dependencies {
		namespaces[strings.ToLower(dependency.Namespace)] = true
	}
	localNames := make(map[string]bool)
	for _, typ := range index.Types {
		namespaces[strings.ToLower(typ.Namespace)] = true
		if typ.Namespace == "" || strings.EqualFold(typ.Namespace, index.Project.Namespace) {
			localNames[strings.ToLower(typ.Name)] = true
			localNames[strings.ToLower(typ.LocalName)] = true
		}
	}

	var diagnostics []diagnostic.Diagnostic
	for _, file := range p.FlowFiles {
		body, err := p.ReadFile(file)
		if err != nil {
			continue
		}
		var source struct {
			XMLName xml.Name `xml:"Flow"`
			Actions []struct {
				Name       string `xml:"name"`
				ActionName string `xml:"actionName"`
				ActionType string `xml:"actionType"`
			} `xml:"actionCalls"`
		}
		if err := xml.Unmarshal(body, &source); err != nil {
			continue
		}
		for _, action := range source.Actions {
			actionName := strings.TrimSpace(action.ActionName)
			key := strings.ToLower(actionName)
			namespace, className, qualified := strings.Cut(key, "__")
			if !qualified || className == "" || !strings.EqualFold(strings.TrimSpace(action.ActionType), "apex") || namespaces[namespace] || localNames[key] {
				continue
			}
			diagnostics = append(diagnostics, diagnostic.Diagnostic{
				Severity: diagnostic.Error,
				Code:     "GLADEPROJECT006",
				Message:  fmt.Sprintf("%s (Action) - We can't find the %s action. Verify that it's available and that you have the permissions and licenses required to use it.", action.Name, actionName),
				File:     file,
			})
		}
	}
	if len(diagnostics) > 0 {
		result.Diagnostics = append(slices.Clone(result.Diagnostics), diagnostics...)
		result.Summary.Diagnostics += len(diagnostics)
	}
	return result
}
