package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
)

// Only ancestors of the argument can introduce a visible lexical scope.
func lexicalArgumentBound(nodes []apexast.ASTNode, source, name string, pos int) bool {
	for _, node := range nodes {
		if pos < node.Range.Start.Offset || pos >= node.Range.End.Offset {
			continue
		}
		switch node.Kind {
		case "block", "constructor_body", "trigger_body", "for_statement", "method_declaration", "constructor_declaration", "catch_clause", "switch_rule":
			for _, decl := range node.Children {
				if argumentDeclarationBinds(decl, source, name, pos) {
					return true
				}
			}
		case "enhanced_for_statement":
			// The body is the final grammar child. An empty statement is an
			// unnamed semicolon, so the iterable ends before the loop does.
			for _, child := range node.Children {
				if child.Range.End.Offset == node.Range.End.Offset && child.Range.Start.Offset <= pos && declaresArgumentName(node, source, name) {
					return true
				}
			}
		}
		if lexicalArgumentBound(node.Children, source, name, pos) {
			return true
		}
	}
	return false
}

func argumentDeclarationBinds(node apexast.ASTNode, source, name string, pos int) bool {
	switch node.Kind {
	case "local_variable_declaration", "formal_parameters", "switch_label":
		for _, decl := range node.Children {
			if argumentDeclarationBinds(decl, source, name, pos) {
				return true
			}
		}
	case "formal_parameter", "variable_declarator", "when_sobject_type":
		// A local cannot bind its own initializer.
		return node.Range.End.Offset <= pos && declaresArgumentName(node, source, name)
	}
	return false
}

func declaresArgumentName(node apexast.ASTNode, source, name string) bool {
	for _, child := range node.Children {
		if child.Kind == "identifier" {
			r := child.Range
			return strings.EqualFold(source[r.Start.Offset:r.End.Offset], name)
		}
	}
	return false
}
