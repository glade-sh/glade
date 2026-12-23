package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
)

type semaDeclarationPositionKey struct {
	kind   string
	offset int
}

// semaDeclarationPositions indexes the tokens used in source-backed
// diagnostics. The analysis arena builds it only for files with such a diagnostic.
type semaDeclarationPositions struct {
	source     string
	lines      apexast.LineMap
	names      map[semaDeclarationPositionKey]diagnostic.Range
	fieldTypes map[int]diagnostic.Range
	// fieldTypeStarts also covers generic, array and qualified field types.
	fieldTypeStarts map[int]int
}

func (s *semaSources) declarationPositionsForType(typ typesys.TypeSymbol) (*semaDeclarationPositions, bool) {
	text, key, ok := s.forType(typ)
	if !ok {
		return nil, false
	}
	if positions := s.declarationPositions[key]; positions != nil {
		return positions, true
	}
	source := text.normalized
	positions := &semaDeclarationPositions{
		source:     source,
		lines:      apexast.NewLineMap(source),
		names:      make(map[semaDeclarationPositionKey]diagnostic.Range),
		fieldTypes: make(map[int]diagnostic.Range),

		fieldTypeStarts: make(map[int]int),
	}
	positions.index(apexast.ParseSourceAST(typ.File, source).Nodes)
	if s.declarationPositions == nil {
		s.declarationPositions = make(map[typesys.SourceOccurrenceKey]*semaDeclarationPositions)
	}
	s.declarationPositions[key] = positions
	return positions, true
}

func (p *semaDeclarationPositions) index(nodes []apexast.ASTNode) {
	for _, node := range nodes {
		switch node.Kind {
		case "class_declaration", "interface_declaration", "enum_declaration", "method_declaration", "constructor_declaration":
			for _, child := range node.Children {
				if child.Kind == "identifier" && p.validToken(child.Range) {
					key := semaDeclarationPositionKey{kind: node.Kind, offset: node.Range.Start.Offset}
					p.names[key] = p.tokenRange(child.Range.Start.Offset, child.Range.End.Offset)
					break
				}
			}
		case "field_declaration", "constant_declaration":
			p.indexFieldType(node.Children)
			p.indexPropertyName(node)
		}
		p.index(node.Children)
	}
}

// Field symbols start at their variable declarator. Each declarator in the
// same declaration shares one type token.
func (p *semaDeclarationPositions) indexFieldType(nodes []apexast.ASTNode) {
	var typeRange diagnostic.Range
	typeStart := -1
	for _, node := range nodes {
		switch node.Kind {
		case "type_identifier":
			if p.validToken(node.Range) {
				typeRange = p.tokenRange(node.Range.Start.Offset, node.Range.End.Offset)
				typeStart = node.Range.Start.Offset
			}
		case "variable_declarator":
			offset := node.Range.Start.Offset
			if typeStart >= 0 {
				p.fieldTypeStarts[offset] = typeStart
			}
			if typeRange.End.Offset > 0 && typeRange.End.Offset <= offset {
				p.fieldTypes[offset] = typeRange
			}
		case "modifiers", "line_comment", "block_comment", ",", ";":
		default:
			if typeStart < 0 && p.validToken(node.Range) {
				typeStart = node.Range.Start.Offset
			}
		}
	}
}

// A property symbol starts at its declaration, not at its declarator.
func (p *semaDeclarationPositions) indexPropertyName(node apexast.ASTNode) {
	for _, declarator := range node.Children {
		if declarator.Kind != "variable_declarator" {
			continue
		}
		for _, child := range declarator.Children {
			if child.Kind == "identifier" && p.validToken(child.Range) {
				key := semaDeclarationPositionKey{kind: "property", offset: node.Range.Start.Offset}
				p.names[key] = p.tokenRange(child.Range.Start.Offset, child.Range.End.Offset)
				return
			}
		}
	}
}

func (p *semaDeclarationPositions) validToken(r apexast.Range) bool {
	start, end := r.Start.Offset, r.End.Offset
	return start >= 0 && start < end && end <= len(p.source)
}

func (p *semaDeclarationPositions) tokenRange(start, end int) diagnostic.Range {
	return diagnostic.Range{Start: p.lines.Position(start), End: p.lines.Position(end)}
}

func (p *semaDeclarationPositions) nameRange(kind, name string, fallback diagnostic.Range) diagnostic.Range {
	if r, ok := p.names[semaDeclarationPositionKey{kind: kind, offset: fallback.Start.Offset}]; ok &&
		strings.EqualFold(p.source[r.Start.Offset:r.End.Offset], name) {
		return r
	}
	return fallback
}

func (p *semaDeclarationPositions) fieldTypeRange(offset int, name string) *diagnostic.Range {
	if r, ok := p.fieldTypes[offset]; ok && strings.EqualFold(p.source[r.Start.Offset:r.End.Offset], name) {
		return &r
	}
	return nil
}

func (p *semaDeclarationPositions) typeKeywordRange(facts *sourceFacts, typ typesys.TypeSymbol) diagnostic.Range {
	nameRange := p.nameRange(string(typ.Kind)+"_declaration", typ.LocalName, typ.Range)
	end := nameRange.Start.Offset
	for end > typ.Range.Start.Offset && (!facts.containsCode(end-1) || strings.ContainsRune(" \t\r\n", rune(p.source[end-1]))) {
		end--
	}
	start := end - len(typ.Kind)
	if start >= typ.Range.Start.Offset && strings.EqualFold(p.source[start:end], string(typ.Kind)) {
		return p.tokenRange(start, end)
	}
	return typ.Range
}
