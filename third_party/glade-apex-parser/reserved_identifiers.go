//go:build cgo

package apexast

import (
	"strings"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
)

var identifierDeclarationKinds = map[string]struct{}{
	"class_declaration":       {},
	"constructor_declaration": {},
	"enhanced_for_statement":  {},
	"enum_constant":           {},
	"enum_declaration":        {},
	"formal_parameter":        {},
	"interface_declaration":   {},
	"method_declaration":      {},
	"property_declaration":    {},
	"trigger_declaration":     {},
	"variable_declarator":     {},
}

var typeDeclarationKinds = map[string]struct{}{
	"class_declaration":     {},
	"enum_declaration":      {},
	"interface_declaration": {},
}

func reservedIdentifierDiagnostics(path, source string, root *tree_sitter.Node, lineMap LineMap) []Diagnostic {
	return declarationIdentifierDiagnostics(path, source, root, lineMap)
}

func declarationIdentifierDiagnostics(path, source string, root *tree_sitter.Node, lineMap LineMap) []Diagnostic {
	var diagnostics []Diagnostic
	seenReserved := make(map[[2]uint]struct{})
	seenShape := make(map[[2]uint]struct{})

	var visit func(*tree_sitter.Node, bool, string, int)
	// depth counts the types around node.
	visit = func(node *tree_sitter.Node, local bool, className string, depth int) {
		if node == nil {
			return
		}
		kind := node.Kind()
		if kind == "class_declaration" {
			local = false
			className = nodeText(childByField(node, "name"), source)
		}
		if kind == "local_variable_declaration" {
			local = true
		}
		_, typ := typeDeclarationKinds[kind]
		if _, ok := identifierDeclarationKinds[kind]; ok {
			name := childByField(node, "name")
			if name != nil {
				word := nodeText(name, source)
				key := [2]uint{name.StartByte(), name.EndByte()}
				if kind == "constructor_declaration" {
					// A declaration without a return type constructs the class
					// around it, whose own declaration reports an illegal name.
					if className != "" && !strings.EqualFold(word, className) {
						r := treeSitterRange(name, lineMap)
						diagnostics = append(diagnostics, Diagnostic{
							Severity: Error,
							Code:     "APEXPARSE003",
							Message:  "Invalid constructor name: " + word,
							File:     path,
							Range:    &r,
							Excerpt:  excerpt(source, r.Start.Line),
						})
					}
				} else if IsReservedSourceIdentifier(word, kind == "method_declaration") {
					if _, duplicate := seenReserved[key]; !duplicate {
						seenReserved[key] = struct{}{}
						r := treeSitterRange(name, lineMap)
						diagnostics = append(diagnostics, Diagnostic{
							Severity: Error,
							Code:     "APEXPARSE002",
							Message:  soqlBindReservedLocalMessage(source, name, word, local),
							File:     path,
							Range:    &r,
							Excerpt:  excerpt(source, r.Start.Line),
						})
					}
				} else if err := ValidateSourceIdentifier(word); err != nil && !(typ && depth > 1) {
					// A type inside an inner type is refused as such; its name is
					// not looked at (deployed_components, identifiers Ie23).
					if _, duplicate := seenShape[key]; !duplicate {
						seenShape[key] = struct{}{}
						r := treeSitterRange(name, lineMap)
						diagnostics = append(diagnostics, Diagnostic{
							Severity: Error,
							Code:     "APEXPARSE003",
							Message:  sourceIdentifierErrorMessage(word),
							File:     path,
							Range:    &r,
							Excerpt:  excerpt(source, r.Start.Line),
						})
					}
				}
			}
		}
		if typ {
			depth++
		}
		for i, count := uint(0), node.NamedChildCount(); i < count; i++ {
			visit(node.NamedChild(i), local, className, depth)
		}
	}

	visit(root, false, "", 0)
	return diagnostics
}
