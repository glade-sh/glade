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

// Local Apex actions need an invocable method. Installed packages can supply
// namespaced actions even when their Apex source is unavailable locally.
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
	// Presence records a local class, and the value records whether Flow can invoke it.
	localActions := make(map[string]bool)
	for _, typ := range index.Types {
		namespaces[strings.ToLower(typ.Namespace)] = true
		if typ.Namespace != "" && !strings.EqualFold(typ.Namespace, index.Project.Namespace) {
			continue
		}
		invocable := hasFlowInvocableMethod(typ)
		for _, name := range []string{typ.Name, typ.LocalName} {
			key := strings.ToLower(name)
			localActions[key] = localActions[key] || invocable
		}
	}

	// A property rejected by the deployment schema prevents action resolution.
	rejected := make(map[string]bool)
	for _, item := range result.Diagnostics {
		if item.Code == "GLADEFLOWPROPERTY001" {
			rejected[item.File] = true
		}
	}
	var diagnostics []diagnostic.Diagnostic
	for _, file := range p.FlowFiles {
		if rejected[file] {
			continue
		}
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
			if key == "" || !strings.EqualFold(strings.TrimSpace(action.ActionType), "apex") {
				continue
			}
			if qualified {
				if _, local := localActions[key]; className == "" || namespaces[namespace] || local {
					continue
				}
			} else if localActions[key] {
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
		// The missing action hides a refused apiVersion (NATIVE
		// internal/apextest/testdata/conformance/flow_api_version/deploy.tsv
		// ActSet 50.0 62.0 68.0).
		kept := slices.DeleteFunc(slices.Clone(result.Diagnostics), func(item diagnostic.Diagnostic) bool {
			return item.Code == project.FlowAPIVersionCode && slices.ContainsFunc(diagnostics, func(action diagnostic.Diagnostic) bool { return action.File == item.File })
		})
		result.Summary.Diagnostics += len(diagnostics) + len(kept) - len(result.Diagnostics)
		result.Diagnostics = append(kept, diagnostics...)
	}
	return result
}

func hasFlowInvocableMethod(typ typesys.TypeSymbol) bool {
	for _, member := range typ.Members {
		for _, annotation := range member.Annotations {
			if strings.EqualFold(annotation.Name, "InvocableMethod") && slices.ContainsFunc(member.Modifiers, func(m string) bool { return strings.EqualFold(m, "static") }) {
				return true
			}
		}
	}
	return false
}
