package apexast

import (
	"fmt"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
)

// TriggerIdentity names the trigger declaration to split. Empty fields match
// any declaration.
type TriggerIdentity struct {
	File, Name, ObjectName string
	Range                  diagnostic.Range
	BodyRange              *diagnostic.Range
}

// SplitTrigger separates the methods a trigger declares from its statements.
// The returned source has the methods blanked and keeps every offset. It also
// has no access and static modifiers and no annotations on the outermost
// variables, which are fields of the type of the trigger. With nothing to
// blank, and with an error, it is the source itself.
//
// NATIVE varMods, staticVar, staticTwice internal/apextest/testdata/conformance/trigger-methods/org.tsv istest 50.0, 62.0, 67.0, 68.0
//
// Trigger members may be method declarations, independently of executable
// statements: BaseApexParser.g4, triggerBlockMember and triggerMemberDeclaration.
// https://github.com/apex-dev-tools/apex-parser/blob/main/antlr/BaseApexParser.g4#L146-L153
func SplitTrigger(source string, trigger TriggerIdentity) (string, []Declaration, error) {
	parsed := ParseSourceAST(trigger.File, source)
	if len(parsed.Diagnostics) != 0 {
		return source, nil, fmt.Errorf("trigger method extraction: %s", parsed.Diagnostics[0].Message)
	}
	var bodies, names []ASTNode
	for _, node := range parsed.Nodes {
		if node.Kind != "trigger_declaration" {
			continue
		}
		identifiers, err := directIdentifiers(source, node)
		if err != nil {
			return source, nil, err
		}
		if len(identifiers) != 2 {
			return source, nil, fmt.Errorf("trigger method extraction: ambiguous trigger identity")
		}
		text := func(node ASTNode) string { return source[node.Range.Start.Offset:node.Range.End.Offset] }
		if trigger.Name != "" && !strings.EqualFold(text(identifiers[0]), trigger.Name) {
			continue
		}
		if trigger.ObjectName != "" && !strings.EqualFold(text(identifiers[1]), trigger.ObjectName) {
			continue
		}
		if trigger.Range.End.Offset > trigger.Range.Start.Offset &&
			(node.Range.Start.Offset != trigger.Range.Start.Offset || node.Range.End.Offset != trigger.Range.End.Offset) {
			continue
		}
		for _, child := range node.Children {
			if child.Kind == "trigger_body" {
				bodies, names = append(bodies, child), append(names, identifiers[0])
			}
		}
	}
	if len(bodies) != 1 {
		return source, nil, fmt.Errorf("trigger method extraction: expected one matching trigger body, got %d", len(bodies))
	}
	body := bodies[0]
	start, end := body.Range.Start.Offset, body.Range.End.Offset
	if start < 0 || end <= start || end > len(source) || source[start] != '{' || source[end-1] != '}' {
		return source, nil, fmt.Errorf("trigger method extraction: invalid trigger body range")
	}
	if trigger.BodyRange != nil &&
		(start != trigger.BodyRange.Start.Offset || end != trigger.BodyRange.End.Offset) {
		return source, nil, fmt.Errorf("trigger method extraction: trigger body range does not match source")
	}
	members := TriggerBodyNodes(body)
	statements := []byte(source)
	// The methods alone, at their offsets, as the members of a class.
	class := blankSource(source)
	nameStart, nameEnd := names[0].Range.Start.Offset, names[0].Range.End.Offset
	if nameStart < len("class ") {
		return source, nil, fmt.Errorf("trigger method extraction: invalid trigger name range")
	}
	copy(class, "class")
	copy(class[nameStart:nameEnd], source[nameStart:nameEnd])
	class[start], class[end-1] = '{', '}'
	previousEnd, count, changed := start+1, 0, false
	for _, node := range members {
		if node.Kind == "local_variable_declaration" {
			changed = blankFieldModifiers(source, statements, node) || changed
			continue
		}
		if node.Kind != "method_declaration" {
			continue
		}
		methodStart, methodEnd := node.Range.Start.Offset, node.Range.End.Offset
		if methodStart < previousEnd || methodEnd <= methodStart || methodEnd > end-1 {
			return source, nil, fmt.Errorf("trigger method extraction: invalid or overlapping method range")
		}
		for i := methodStart; i < methodEnd; i++ {
			class[i] = source[i]
			if statements[i] != '\r' && statements[i] != '\n' {
				statements[i] = ' '
			}
		}
		previousEnd = methodEnd
		count++
	}
	if count == 0 {
		if changed {
			return string(statements), nil, nil
		}
		return source, nil, nil
	}
	file := ParseSource(trigger.File, string(class))
	if len(file.Declarations) != 1 || len(file.Declarations[0].Members) != count {
		return source, nil, fmt.Errorf("trigger method extraction: ambiguous method identity")
	}
	methods := file.Declarations[0].Members
	for i := range methods {
		if methods[i].Kind != DeclarationMethod || methods[i].Name == "" {
			return source, nil, fmt.Errorf("trigger method extraction: ambiguous method identity")
		}
		// Every method of a trigger is static, with or without the modifier.
		// NATIVE callThisIn, callStaticFromStatic internal/apextest/testdata/conformance/trigger-methods/compile.tsv deploy 50.0, 62.0, 67.0, 68.0
		if !slices.ContainsFunc(methods[i].Modifiers, func(modifier string) bool { return strings.EqualFold(modifier, "static") }) {
			methods[i].Modifiers = append(slices.Clone(methods[i].Modifiers), "static")
		}
	}
	return string(statements), methods, nil
}

// blankFieldModifiers blanks what a field may have and a local may not. A
// modifier that a trigger refuses stays for the checker.
func blankFieldModifiers(source string, statements []byte, declaration ASTNode) bool {
	changed := false
	for _, modifiers := range declaration.Children {
		if modifiers.Kind != "modifiers" {
			continue
		}
		for _, modifier := range modifiers.Children {
			start, end := modifier.Range.Start.Offset, modifier.Range.End.Offset
			if start < 0 || end > len(source) || start >= end {
				continue
			}
			if modifier.Kind != "annotation" {
				switch strings.ToLower(source[start:end]) {
				case "private", "public", "static", "transient":
				default:
					continue
				}
			}
			copy(statements[start:end], blankSource(source[start:end]))
			changed = true
		}
	}
	return changed
}

func blankSource(source string) []byte {
	out := []byte(source)
	for i := range out {
		if out[i] != '\r' && out[i] != '\n' {
			out[i] = ' '
		}
	}
	return out
}

func directIdentifiers(source string, node ASTNode) ([]ASTNode, error) {
	var names []ASTNode
	for _, child := range node.Children {
		if child.Kind != "identifier" {
			continue
		}
		start, end := child.Range.Start.Offset, child.Range.End.Offset
		if start < node.Range.Start.Offset || end > node.Range.End.Offset || start < 0 || end <= start || end > len(source) {
			return nil, fmt.Errorf("trigger method extraction: invalid identifier range")
		}
		names = append(names, child)
	}
	return names, nil
}

// TriggerBodyNodes unwraps the parser's structural block, never a nested block.
func TriggerBodyNodes(body ASTNode) []ASTNode {
	nodes := body.Children
	if len(nodes) == 1 && nodes[0].Kind == "block" &&
		nodes[0].Range.Start.Offset == body.Range.Start.Offset && nodes[0].Range.End.Offset == body.Range.End.Offset {
		return nodes[0].Children
	}
	return nodes
}
