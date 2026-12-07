package visualforce

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
)

// PagePermissionDiagnostics checks direct outputText bindings during a
// project check. A renderer can receive additional metadata from its VM.
func PagePermissionDiagnostics(p project.Project) []diagnostic.Diagnostic {
	if len(p.VisualforcePageFiles) == 0 {
		return nil
	}
	permissions := make(map[string]bool)
	for _, path := range p.CustomPermissionFiles {
		name := strings.ToLower(filepath.Base(path))
		permissions[strings.TrimSuffix(strings.TrimSuffix(name, "-meta.xml"), ".custompermission")] = true
	}
	var errors []diagnostic.Diagnostic
	for _, path := range p.VisualforcePageFiles {
		body, err := p.ReadFile(path)
		if err != nil || !strings.Contains(strings.ToLower(string(body)), "$permission") {
			continue
		}
		tree, err := ParseMarkupTree(string(body))
		if err != nil {
			continue
		}
		if missing := missingOutputPermission(tree, permissions); missing != "" {
			errors = append(errors, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADEPROJECT007",
				File: path, Message: fmt.Sprintf("Field %s does not exist. Check spelling.", missing)})
		}
	}
	return errors
}

func missingOutputPermission(node *MarkupNode, permissions map[string]bool) string {
	if node.Namespace == "apex" && node.Name == "outputtext" {
		for _, ref := range ExtractMergeReferences(node.Attribute("value")) {
			expr, err := parseExpression(ref.Expression)
			id, ok := expr.(visualforceIdentifierExpr)
			if err == nil && ok && len(id.parts) == 2 && strings.EqualFold(id.parts[0], "$Permission") {
				name := id.parts[1]
				// Qualified permissions may come from an installed package.
				if !strings.Contains(name, "__") && !permissions[strings.ToLower(name)] {
					return name
				}
			}
		}
	}
	for _, child := range node.Children {
		if name := missingOutputPermission(child, permissions); name != "" {
			return name
		}
	}
	return ""
}
