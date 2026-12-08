package apextest

import (
	"path/filepath"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
)

// Triggers are source compile units, just like classes. They
// enter the same bound-reference closure, but their names are not Apex types.
func compileGateAddTriggerUnits(units *compileGateUnits, index typesys.Index) {
	for _, trigger := range index.Triggers {
		if trigger.Dependency || trigger.File == "" || !trigger.HasSourceSnapshot() {
			continue
		}
		file := filepath.Clean(trigger.File)
		if _, ok := units.classes[file]; !ok {
			units.order = append(units.order, file)
		}
		units.classes[file] = append(units.classes[file], trigger.Name)
	}
}

func compileGateFilterTriggers(triggers []typesys.TriggerSymbol, excluded map[string]bool) []typesys.TriggerSymbol {
	out := make([]typesys.TriggerSymbol, 0, len(triggers))
	for _, trigger := range triggers {
		if !trigger.Dependency && trigger.HasSourceSnapshot() && excluded[filepath.Clean(trigger.File)] {
			continue
		}
		out = append(out, trigger)
	}
	return out
}

func compileGateDependentProblem(index typesys.Index, file string, dependency testreport.CompileExclusion, sources *sourceCache) testreport.CompileProblem {
	if message, position := compileGateTriggerDependencyProblem(index, file, dependency.ClassName, sources); position != nil {
		return testreport.CompileProblem{Line: position.Line, Column: position.Column, Message: message}
	}

	message := dependency.Message
	if dependency.DependsOn == "" && dependency.Column > 0 && strings.Contains(message, "\nERROR at Row:") {
		// Native dependent-class messages put a query excerpt on its own line.
		message = "\n" + strings.TrimPrefix(message, "\n")
	}
	return testreport.CompileProblem{
		Line: dependency.Line, Column: dependency.Column,
		Message: compileGateDependentPrefix + dependency.ClassName + " : " + message,
	}
}

func compileGateTriggerDependencyProblem(index typesys.Index, file, className string, sources *sourceCache) (string, *diagnostic.Position) {
	for _, trigger := range index.Triggers {
		if filepath.Clean(trigger.File) != file {
			continue
		}
		source, err := sources.read(file)
		if err != nil {
			break
		}
		// Never-saved trigger source resolves an invalid class as an unavailable
		// variable in a call qualifier and as an invalid type in a type position.
		return compileGateTriggerReferenceProblem(file, source, className)
	}
	return "", nil
}

func compileGateTriggerReferenceProblem(file, source, className string) (string, *diagnostic.Position) {
	parsed := apexast.ParseSourceAST(file, source)
	var visit func(node, parent apexast.ASTNode) (string, *diagnostic.Position)
	visit = func(node, parent apexast.ASTNode) (string, *diagnostic.Position) {
		if node.Kind == "type_identifier" {
			start, end := node.Range.Start.Offset, node.Range.End.Offset
			if start >= 0 && end <= len(source) && strings.EqualFold(source[start:end], className) {
				position := diagnostic.Position(node.Range.Start)
				if parent.Kind == "object_creation_expression" {
					// Salesforce reports the constructor's new token.
					position = diagnostic.Position(parent.Range.Start)
				}
				return "Invalid type: " + source[start:end], &position
			}
		}
		if node.Kind == "method_invocation" && len(node.Children) > 2 && node.Children[0].Kind == "identifier" {
			qualifier := node.Children[0]
			start, end := qualifier.Range.Start.Offset, qualifier.Range.End.Offset
			if start >= 0 && end <= len(source) && strings.EqualFold(source[start:end], className) {
				position := diagnostic.Position(qualifier.Range.Start)
				return "Variable does not exist: " + source[start:end], &position
			}
		}
		for _, child := range node.Children {
			if problem, position := visit(child, node); problem != "" {
				return problem, position
			}
		}
		return "", nil
	}
	for _, node := range parsed.Nodes {
		if problem, position := visit(node, apexast.ASTNode{}); problem != "" {
			return problem, position
		}
	}
	return "", nil
}
