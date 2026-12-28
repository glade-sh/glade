//go:build cgo

package apexast

import (
	"errors"
	"math"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/glade-sh/apex-parser/internal/tsapex"
	tree_sitter "github.com/tree-sitter/go-tree-sitter"
)

type Parser struct {
	mu     sync.Mutex
	parser *tree_sitter.Parser
	err    error
}

var openParsers atomic.Int64
var errParserClosed = errors.New("parser is closed")

const voidIdentifierSentinel = "v0id"
const triggerContextSentinel = "Tr1gger"
const packageQualifiedTypeSentinel = "Packxge"

func NewParser() *Parser {
	p := &Parser{}
	p.initLocked()
	return p
}

// initLocked also supports a zero-value Parser. The caller must hold p.mu or
// have exclusive ownership of a newly allocated Parser.
func (p *Parser) initLocked() {
	if p.parser != nil || p.err != nil {
		return
	}
	p.parser = tree_sitter.NewParser()
	p.err = p.parser.SetLanguage(tsapex.GetLanguage())
	openParsers.Add(1)
	runtime.SetFinalizer(p, (*Parser).Close)
}

// Close releases the native parser. It is nil-safe and idempotent. A closed
// Parser cannot be reused: subsequent parses return a parser-closed diagnostic.
func (p *Parser) Close() {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.parser != nil {
		p.parser.Close()
		p.parser = nil
		openParsers.Add(-1)
	}
	p.err = errParserClosed
	runtime.SetFinalizer(p, nil)
}

// OpenParsersForTesting returns the number of native parsers not yet closed.
func OpenParsersForTesting() int64 {
	return openParsers.Load()
}

func (p *Parser) ParseFile(path string) (File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return File{}, err
	}
	return p.ParseSource(path, string(data)), nil
}

func (p *Parser) ParseFileAST(path string) (ASTFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return ASTFile{Path: path}, err
	}
	return p.ParseSourceAST(path, string(data)), nil
}

func (p *Parser) ParseSource(path, source string) File {
	out, _ := p.parseSource(path, source, nil, false)
	return out
}

// IncrementalTree owns an immutable native tree and its normalized source.
// Call Close when the document version is no longer needed.
type IncrementalTree struct {
	tree   *tree_sitter.Tree
	source string
}

func (t *IncrementalTree) Close() {
	if t != nil && t.tree != nil {
		t.tree.Close()
		t.tree = nil
	}
}

// VisitTokens reports the byte spans of the parser's tokens, including
// punctuation. Comments and missing recovery nodes have no token here.
func (t *IncrementalTree) VisitTokens(visit func(start, end int)) {
	if t == nil || t.tree == nil {
		return
	}
	var walk func(*tree_sitter.Node)
	walk = func(node *tree_sitter.Node) {
		if node == nil || node.StartByte() == node.EndByte() {
			return
		}
		switch node.Kind() {
		case "line_comment", "block_comment":
			return
		case "string_literal", "multi_line_string_literal":
		default:
			if n := node.ChildCount(); n > 0 {
				for i := uint(0); i < n; i++ {
					walk(node.Child(i))
				}
				return
			}
		}
		visit(int(node.StartByte()), int(node.EndByte()))
	}
	walk(t.tree.RootNode())
}

// Nodes returns the nodes of the tree, as ParseSourceAST returns them for
// source, the text the tree was parsed from.
func (t *IncrementalTree) Nodes(source string) []ASTNode {
	if t == nil || t.tree == nil {
		return nil
	}
	root := t.tree.RootNode()
	if root == nil {
		return nil
	}
	lineMap := NewLineMap(source)
	kinds := make(map[uint16]string)
	var out []ASTNode
	for i, count := uint(0), root.NamedChildCount(); i < count; i++ {
		out = append(out, treeSitterASTNode(root.NamedChild(i), source, lineMap, kinds))
	}
	return out
}

// ParseSourceIncremental parses source using a copy of previous when possible.
// The caller retains ownership of previous and must close the returned tree.
func (p *Parser) ParseSourceIncremental(path, source string, previous *IncrementalTree) (File, *IncrementalTree) {
	return p.parseSource(path, source, previous, true)
}

func (p *Parser) parseSource(path, source string, previous *IncrementalTree, retain bool) (File, *IncrementalTree) {
	out := File{Path: path, Kind: FileKindUnknown}
	parseSource := normalizeApexSource(source)
	p.mu.Lock()
	p.initLocked()
	if err := p.err; err != nil {
		p.mu.Unlock()
		out.Diagnostics = append(out.Diagnostics, Diagnostic{
			Severity: Error,
			Code:     "APEXPARSE001",
			Message:  err.Error(),
			File:     path,
		})
		return out, nil
	}

	var edited *tree_sitter.Tree
	if previous != nil && previous.tree != nil && len(previous.source) <= math.MaxUint32 && len(parseSource) <= math.MaxUint32 {
		edit := normalizedEdit(previous.source, parseSource)
		edited = previous.tree.Clone()
		edited.Edit(&edit)
	}
	tree := p.parser.Parse([]byte(parseSource), edited)
	if edited != nil {
		edited.Close()
	}
	p.mu.Unlock()
	runtime.KeepAlive(p)
	if tree == nil {
		out.Diagnostics = append(out.Diagnostics, Diagnostic{
			Severity: Error,
			Code:     "APEXPARSE001",
			Message:  "parse failed",
			File:     path,
		})
		return out, nil
	}
	var result *IncrementalTree
	if retain {
		result = &IncrementalTree{tree: tree, source: parseSource}
	} else {
		defer tree.Close()
	}

	root := tree.RootNode()
	if root == nil {
		return out, result
	}
	if root.HasError() {
		if diag, ok := treeSitterDiagnostic(path, source, root, NewLineMap(source)); ok {
			out.Diagnostics = append(out.Diagnostics, diag)
		}
	}
	lineMap := NewLineMap(source)
	out.Diagnostics = append(out.Diagnostics, reservedIdentifierDiagnostics(path, source, root, lineMap)...)
	for _, child := range namedChildren(root) {
		decl, ok := treeSitterDeclaration(&child, source, lineMap)
		if !ok {
			continue
		}
		out.Declarations = append(out.Declarations, decl)
		if out.Kind == FileKindUnknown {
			out.Kind = FileKind(decl.Kind)
		}
	}
	return out, result
}

// normalizedEdit covers every difference, including changes caused by a
// normalization pass outside the editor's original range.
func normalizedEdit(old, next string) tree_sitter.InputEdit {
	start := 0
	for start < len(old) && start < len(next) && old[start] == next[start] {
		start++
	}
	oldEnd, newEnd := len(old), len(next)
	for oldEnd > start && newEnd > start && old[oldEnd-1] == next[newEnd-1] {
		oldEnd--
		newEnd--
	}
	return tree_sitter.InputEdit{
		StartByte: uint(start), OldEndByte: uint(oldEnd), NewEndByte: uint(newEnd),
		StartPosition: treePoint(old, start), OldEndPosition: treePoint(old, oldEnd), NewEndPosition: treePoint(next, newEnd),
	}
}

func treePoint(source string, offset int) tree_sitter.Point {
	before := source[:offset]
	row := strings.Count(before, "\n")
	column := offset - (strings.LastIndexByte(before, '\n') + 1)
	return tree_sitter.Point{Row: uint(row), Column: uint(column)}
}

func (p *Parser) ParseSourceAST(path, source string) ASTFile {
	out := ASTFile{Path: path}
	parseSource := normalizeApexSource(source)
	p.mu.Lock()
	p.initLocked()
	if err := p.err; err != nil {
		p.mu.Unlock()
		out.Diagnostics = append(out.Diagnostics, Diagnostic{
			Severity: Error,
			Code:     "APEXPARSE001",
			Message:  err.Error(),
			File:     path,
		})
		return out
	}

	tree := p.parser.Parse([]byte(parseSource), nil)
	p.mu.Unlock()
	runtime.KeepAlive(p)
	if tree == nil {
		out.Diagnostics = append(out.Diagnostics, Diagnostic{
			Severity: Error,
			Code:     "APEXPARSE001",
			Message:  "parse failed",
			File:     path,
		})
		return out
	}
	defer tree.Close()

	root := tree.RootNode()
	if root == nil {
		return out
	}
	lineMap := NewLineMap(source)
	kinds := make(map[uint16]string)
	for i, count := uint(0), root.NamedChildCount(); i < count; i++ {
		out.Nodes = append(out.Nodes, treeSitterASTNode(root.NamedChild(i), source, lineMap, kinds))
	}
	if root.HasError() {
		if diag, ok := treeSitterDiagnostic(path, source, root, lineMap); ok {
			out.Diagnostics = append(out.Diagnostics, diag)
		}
	}
	out.Diagnostics = append(out.Diagnostics, reservedIdentifierDiagnostics(path, source, root, lineMap)...)
	return out
}

// The tree grammar can end a multiline literal at an embedded apostrophe.
// Preserve both delimiters and all byte positions in the parser input.
func normalizeMultilineStrings(source string) string {
	if !strings.Contains(source, "'''") {
		return source
	}
	var out []byte
	for i := 0; i < len(source); {
		switch {
		case source[i] == '\'':
			end, ok := MultilineStringEnd(source, i)
			if !ok {
				i = skipApexString(source, i)
				continue
			}
			for j := i + 3; j < end-3; j++ {
				if source[j] == '\'' {
					normalizationBytes(source, &out)[j] = ' '
				}
			}
			i = end
		case hasPrefixAt(source, i, "//"):
			i = skipUntilNewline(source, i)
		case hasPrefixAt(source, i, "/*"):
			i = skipBlockComment(source, i)
		default:
			i++
		}
	}
	return normalizedSource(source, out)
}

func normalizeApexSource(source string) string {
	source = normalizeMultilineStrings(source)
	return normalizeInlineQueryOffsets(normalizeInlineSOQLFormula(normalizeInlineSOSL(normalizeExplicitConstructorInvocations(normalizePackageQualifiedReferences(normalizeTriggerContextReferences(normalizeVoidIdentifiers(source)))))))
}

// normalizationBytes copies only when a normalization pass first writes.
func normalizationBytes(source string, out *[]byte) []byte {
	if *out == nil {
		*out = []byte(source)
	}
	return *out
}

func normalizedSource(source string, out []byte) string {
	if out == nil {
		return source
	}
	return string(out)
}

// The upstream tree grammar rejects SOSL forms that Apex accepts before runtime
// search validation. Normalize only those forms and preserve every byte offset;
// declarations, expressions and diagnostics continue reading the original text.
func normalizeInlineSOSL(source string) string {
	var out []byte
	for i := 0; i < len(source); {
		switch {
		case source[i] == '\'':
			i = skipApexString(source, i)
		case hasPrefixAt(source, i, "//"):
			i = skipUntilNewline(source, i)
		case hasPrefixAt(source, i, "/*"):
			i = skipBlockComment(source, i)
		case source[i] == '[':
			start := nextSignificantIndex(source, i+1)
			if !hasWordAtFold(source, start, "FIND") {
				i++
				continue
			}
			end := inlineSOSLEnd(source, start)
			if end < 0 {
				i++
				continue
			}
			normalizeInlineSOSLQuery(source, &out, start, end)
			i = end + 1
		default:
			i++
		}
	}
	return normalizedSource(source, out)
}

func inlineSOSLEnd(source string, start int) int {
	depth := 1
	for i := start; i < len(source); {
		switch {
		case source[i] == '\'':
			i = skipApexString(source, i)
		case hasPrefixAt(source, i, "//"):
			i = skipUntilNewline(source, i)
		case hasPrefixAt(source, i, "/*"):
			i = skipBlockComment(source, i)
		case source[i] == '[':
			depth++
			i++
		case source[i] == ']':
			depth--
			if depth == 0 {
				return i
			}
			i++
		default:
			i++
		}
	}
	return -1
}

func normalizeInlineSOSLQuery(source string, out *[]byte, start, end int) {
	term := nextSignificantIndex(source, start+len("FIND"))
	if term+1 < end && source[term:term+2] == "''" && skipApexString(source, term) == term+2 {
		copy(normalizationBytes(source, out)[term:term+2], ":x") // C003: preserve the original empty term.
	}
	returning := false
	depth := 0
	for i := start + len("FIND"); i < end; {
		switch {
		case source[i] == '\'':
			i = skipApexString(source, i)
		case hasPrefixAt(source, i, "//"):
			i = skipUntilNewline(source, i)
		case hasPrefixAt(source, i, "/*"):
			i = skipBlockComment(source, i)
		case source[i] == '(':
			depth++
			i++
		case source[i] == ')':
			depth--
			i++
		case hasWordAtFold(source, i, "RETURNING") && depth == 0:
			returning = true
			i += len("RETURNING")
		case !returning && depth == 0 && hasWordAtFold(source, i, "IN"):
			scope := nextSignificantIndex(source, i+len("IN"))
			scopeEnd := scope
			for scopeEnd < end && isIdentifierByte(source[scopeEnd]) {
				scopeEnd++
			}
			fields := nextSignificantIndex(source, scopeEnd)
			if scopeEnd > scope && (source[scope] < '0' || source[scope] > '9') && hasWordAtFold(source, fields, "FIELDS") {
				switch strings.ToUpper(source[scope:scopeEnd]) {
				case "ALL", "NAME", "EMAIL", "PHONE", "SIDEBAR":
				default:
					blankInlineSOSL(source, out, i, fields+len("FIELDS"))
				}
			}
			i += len("IN")
		case depth == 0 && hasWordAtFold(source, i, "WITH"):
			mode := nextSignificantIndex(source, i+len("WITH"))
			for _, word := range []string{"USER_MODE", "SYSTEM_MODE"} {
				if hasWordAtFold(source, mode, word) {
					blankInlineSOSL(source, out, i, mode+len(word))
					break
				}
			}
			i += len("WITH")
		case returning && depth > 0 && hasWordAtFold(source, i, "OFFSET"):
			value := nextSignificantIndex(source, i+len("OFFSET"))
			if value+1 < end && source[value] == '-' && source[value+1] >= '0' && source[value+1] <= '9' {
				normalizationBytes(source, out)[value] = ' '
			}
			i += len("OFFSET")
		default:
			i++
		}
	}
}

func blankInlineSOSL(source string, output *[]byte, start, end int) {
	out := normalizationBytes(source, output)
	for i := start; i < end && i < len(out); i++ {
		if out[i] != '\n' && out[i] != '\r' {
			out[i] = ' '
		}
	}
}

func normalizePackageQualifiedReferences(source string) string {
	// The upstream grammar reserves Package for its version-expression rule, but
	// Package.Version is also a legal qualified type reference in Apex source.
	// Keep the source byte length unchanged so parser ranges still map directly
	// to the original source.
	var out []byte
	for i := 0; i < len(source); {
		switch {
		case source[i] == '\'':
			i = skipApexString(source, i)
		case hasPrefixAt(source, i, "//"):
			i = skipUntilNewline(source, i)
		case hasPrefixAt(source, i, "/*"):
			i = skipBlockComment(source, i)
		case hasWordAtFold(source, i, "Package") && nextSignificantByte(source, i+len("Package")) == '.':
			copy(normalizationBytes(source, &out)[i:i+len(packageQualifiedTypeSentinel)], packageQualifiedTypeSentinel)
			i += len("Package")
		default:
			i++
		}
	}
	return normalizedSource(source, out)
}

func treeSitterDeclaration(node *tree_sitter.Node, source string, lineMap LineMap) (Declaration, bool) {
	switch node.Kind() {
	case "class_declaration":
		return treeSitterClass(node, source, lineMap), true
	case "interface_declaration":
		return treeSitterInterface(node, source, lineMap), true
	case "enum_declaration":
		return treeSitterEnum(node, source, lineMap), true
	case "trigger_declaration":
		return treeSitterTrigger(node, source, lineMap), true
	default:
		return Declaration{}, false
	}
}

func treeSitterClass(node *tree_sitter.Node, source string, lineMap LineMap) Declaration {
	decl := Declaration{
		Kind:           DeclarationClass,
		Name:           nodeText(childByField(node, "name"), source),
		SuperClass:     treeSitterSuperclass(node, source),
		Interfaces:     treeSitterInterfaces(node, source),
		Modifiers:      treeSitterModifiers(node, source),
		Annotations:    treeSitterAnnotations(node, source, lineMap),
		TypeParameters: treeSitterTypeParameters(node, source),
		Range:          treeSitterRange(node, lineMap),
		BodyRange:      treeSitterRangePtr(childByField(node, "body"), lineMap),
	}
	if body := childByField(node, "body"); body != nil {
		decl.Members = treeSitterMembers(body, source, lineMap)
	}
	return decl
}

func treeSitterInterface(node *tree_sitter.Node, source string, lineMap LineMap) Declaration {
	decl := Declaration{
		Kind:           DeclarationInterface,
		Name:           nodeText(childByField(node, "name"), source),
		Interfaces:     treeSitterInterfaces(node, source),
		Modifiers:      treeSitterModifiers(node, source),
		Annotations:    treeSitterAnnotations(node, source, lineMap),
		TypeParameters: treeSitterTypeParameters(node, source),
		Range:          treeSitterRange(node, lineMap),
		BodyRange:      treeSitterRangePtr(childByField(node, "body"), lineMap),
	}
	if body := childByField(node, "body"); body != nil {
		for _, child := range namedChildren(body) {
			if child.Kind() == "method_declaration" {
				decl.Members = append(decl.Members, treeSitterMethod(&child, source, lineMap))
			}
		}
	}
	return decl
}

func treeSitterEnum(node *tree_sitter.Node, source string, lineMap LineMap) Declaration {
	decl := Declaration{
		Kind:        DeclarationEnum,
		Name:        nodeText(childByField(node, "name"), source),
		Modifiers:   treeSitterModifiers(node, source),
		Annotations: treeSitterAnnotations(node, source, lineMap),
		Range:       treeSitterRange(node, lineMap),
	}
	if body := childByField(node, "body"); body != nil {
		for _, child := range namedChildren(body) {
			if child.Kind() != "enum_constant" {
				continue
			}
			name := nodeText(childByField(&child, "name"), source)
			if name == "" {
				if id := firstChildOfKind(&child, "identifier"); id != nil {
					name = nodeText(id, source)
				}
			}
			if name == "" {
				continue
			}
			decl.Members = append(decl.Members, Declaration{
				Kind:      DeclarationField,
				Name:      name,
				Type:      decl.Name,
				Modifiers: []string{"public", "static"},
				Range:     treeSitterRange(&child, lineMap),
			})
		}
	}
	return decl
}

func treeSitterTrigger(node *tree_sitter.Node, source string, lineMap LineMap) Declaration {
	decl := Declaration{
		Kind:       DeclarationTrigger,
		Name:       nodeText(childByField(node, "name"), source),
		ObjectName: nodeText(childByField(node, "object"), source),
		Range:      treeSitterRange(node, lineMap),
		BodyRange:  treeSitterRangePtr(childByField(node, "body"), lineMap),
	}
	for _, child := range childrenByField(node, "events") {
		if child.Kind() != "trigger_event" {
			continue
		}
		event := strings.ToLower(strings.ReplaceAll(nodeText(&child, source), " ", ""))
		if event != "" {
			decl.Events = append(decl.Events, event)
		}
	}
	return decl
}

func treeSitterMembers(body *tree_sitter.Node, source string, lineMap LineMap) []Declaration {
	var members []Declaration
	for _, child := range namedChildren(body) {
		switch child.Kind() {
		case "method_declaration":
			members = append(members, treeSitterMethod(&child, source, lineMap))
		case "constructor_declaration":
			members = append(members, treeSitterConstructor(&child, source, lineMap))
		case "field_declaration":
			members = append(members, treeSitterFields(&child, source, lineMap)...)
		case "class_declaration", "interface_declaration", "enum_declaration":
			if decl, ok := treeSitterDeclaration(&child, source, lineMap); ok {
				members = append(members, decl)
			}
		case "block":
			members = append(members, Declaration{
				Kind:      DeclarationInitializer,
				Name:      "initializer",
				BodyRange: treeSitterRangePtr(&child, lineMap),
				Range:     treeSitterRange(&child, lineMap),
			})
		case "static_initializer":
			members = append(members, Declaration{
				Kind:      DeclarationInitializer,
				Name:      "initializer",
				Modifiers: []string{"static"},
				BodyRange: treeSitterInitializerBodyRange(&child, lineMap),
				Range:     treeSitterRange(&child, lineMap),
			})
		}
	}
	return members
}

func treeSitterMethod(node *tree_sitter.Node, source string, lineMap LineMap) Declaration {
	return Declaration{
		Kind:        DeclarationMethod,
		Name:        nodeText(childByField(node, "name"), source),
		Type:        treeSitterTypeText(childByField(node, "type"), source),
		Modifiers:   treeSitterModifiers(node, source),
		Annotations: treeSitterAnnotations(node, source, lineMap),
		Parameters:  treeSitterParameters(childByField(node, "parameters"), source, lineMap),
		HasBody:     childByField(node, "body") != nil,
		BodyRange:   treeSitterRangePtr(childByField(node, "body"), lineMap),
		Range:       treeSitterRange(node, lineMap),
	}
}

func treeSitterConstructor(node *tree_sitter.Node, source string, lineMap LineMap) Declaration {
	return Declaration{
		Kind:        DeclarationConstructor,
		Name:        nodeText(childByField(node, "name"), source),
		Modifiers:   treeSitterModifiers(node, source),
		Annotations: treeSitterAnnotations(node, source, lineMap),
		Parameters:  treeSitterParameters(childByField(node, "parameters"), source, lineMap),
		HasBody:     childByField(node, "body") != nil,
		BodyRange:   treeSitterRangePtr(childByField(node, "body"), lineMap),
		Range:       treeSitterRange(node, lineMap),
	}
}

func treeSitterTypeParameters(node *tree_sitter.Node, source string) []string {
	params := childByField(node, "type_parameters")
	if params == nil {
		params = firstChildOfKind(node, "type_parameters")
	}
	if params == nil {
		return nil
	}
	var out []string
	for _, child := range namedChildren(params) {
		if child.Kind() != "type_parameter" {
			continue
		}
		name := nodeText(firstChildOfKind(&child, "type_identifier"), source)
		if name == "" {
			name = nodeText(childByField(&child, "name"), source)
		}
		if name != "" {
			out = append(out, name)
		}
	}
	return out
}

func treeSitterFields(node *tree_sitter.Node, source string, lineMap LineMap) []Declaration {
	typeNode := childByField(node, "type")
	mods := treeSitterModifiers(node, source)
	accessors := firstChildOfKind(node, "accessor_list")
	var decls []Declaration
	for _, variable := range childrenByField(node, "declarator") {
		nameNode := childByField(&variable, "name")
		decl := Declaration{
			Kind:        DeclarationField,
			Name:        nodeText(nameNode, source),
			Type:        treeSitterTypeText(typeNode, source),
			Modifiers:   mods,
			Annotations: treeSitterAnnotations(node, source, lineMap),
			Range:       treeSitterRange(&variable, lineMap),
		}
		if accessors != nil {
			decl.Kind = DeclarationProperty
			decl.Range = treeSitterRange(node, lineMap)
			decl.Accessors = treeSitterAccessors(accessors, source, lineMap)
		}
		decls = append(decls, decl)
	}
	return decls
}

func treeSitterAccessors(node *tree_sitter.Node, source string, lineMap LineMap) []Accessor {
	var accessors []Accessor
	for _, child := range namedChildren(node) {
		if child.Kind() != "accessor_declaration" {
			continue
		}
		accessor := Accessor{
			Modifiers:   treeSitterModifiers(&child, source),
			Annotations: treeSitterAnnotations(&child, source, lineMap),
			Range:       treeSitterRange(&child, lineMap),
			BodyRange:   treeSitterRangePtr(firstChildOfKind(&child, "block"), lineMap),
		}
		for i := uint(0); i < child.ChildCount(); i++ {
			token := child.Child(i)
			if token == nil {
				continue
			}
			switch token.Kind() {
			case "get", "set":
				accessor.Kind = token.Kind()
			case "block":
				accessor.HasBody = true
			}
		}
		if accessor.Kind != "" {
			accessors = append(accessors, accessor)
		}
	}
	return accessors
}

func treeSitterParameters(node *tree_sitter.Node, source string, lineMap LineMap) []Parameter {
	if node == nil {
		return nil
	}
	var params []Parameter
	for _, child := range namedChildren(node) {
		if child.Kind() != "formal_parameter" {
			continue
		}
		params = append(params, Parameter{
			Name:        nodeText(childByField(&child, "name"), source),
			Type:        treeSitterTypeText(childByField(&child, "type"), source),
			Modifiers:   treeSitterModifiers(&child, source),
			Annotations: treeSitterAnnotations(&child, source, lineMap),
			Range:       treeSitterRange(&child, lineMap),
		})
	}
	return params
}

func treeSitterModifiers(node *tree_sitter.Node, source string) []string {
	modNode := firstChildOfKind(node, "modifiers")
	if modNode == nil {
		return nil
	}
	var mods []string
	for _, child := range namedChildren(modNode) {
		if child.Kind() == "line_comment" || child.Kind() == "block_comment" {
			continue
		}
		text := normalizeModifierText(child.Kind(), nodeText(&child, source))
		if text != "" {
			mods = append(mods, text)
		}
	}
	return mods
}

func treeSitterAnnotations(node *tree_sitter.Node, source string, lineMap LineMap) []Annotation {
	modNode := firstChildOfKind(node, "modifiers")
	if modNode == nil {
		return nil
	}
	var annotations []Annotation
	for _, child := range namedChildren(modNode) {
		if child.Kind() != "annotation" {
			continue
		}
		text := strings.TrimSpace(blankAnnotationComments(nodeText(&child, source)))
		if text == "" || text[0] != '@' {
			continue
		}
		annotation := Annotation{Range: treeSitterRange(&child, lineMap)}
		body := strings.TrimSpace(text[1:])
		nameEnd := strings.IndexByte(body, '(')
		if nameEnd < 0 {
			annotation.Name = strings.TrimSpace(body)
		} else {
			annotation.Name = strings.TrimSpace(body[:nameEnd])
			args := strings.TrimSuffix(strings.TrimSpace(body[nameEnd+1:]), ")")
			argsOffset := int(child.StartByte()) + 1 + nameEnd + 1 + strings.Index(body[nameEnd+1:], args)
			for _, argument := range splitAnnotationArguments(args) {
				trimmed := strings.TrimSpace(argument.text)
				if trimmed == "" {
					continue
				}
				leading := len(argument.text) - len(strings.TrimLeft(argument.text, " \t\r\n"))
				parsed := AnnotationArgument{Value: trimmed, Range: Range{Start: lineMap.Position(argsOffset + argument.start + leading), End: lineMap.Position(argsOffset + argument.start + leading + len(trimmed))}}
				if name, value, ok := splitAnnotationArgumentNameValue(trimmed); ok {
					parsed.Name, parsed.Value = name, value
				}
				annotation.Arguments = append(annotation.Arguments, parsed)
			}
		}
		annotations = append(annotations, annotation)
	}
	return annotations
}

// blankAnnotationComments replaces the comments of an annotation with spaces,
// so that its arguments keep their positions.
func blankAnnotationComments(text string) string {
	out := []byte(text)
	for i := 0; i < len(text); i++ {
		end := i
		switch {
		case text[i] == '\'':
			i = skipApexString(text, i) - 1
			continue
		case hasPrefixAt(text, i, "/*"):
			end = skipBlockComment(text, i+2)
		case hasPrefixAt(text, i, "//"):
			for end < len(text) && text[end] != '\n' && text[end] != '\r' {
				end++
			}
		default:
			continue
		}
		for ; i < end; i++ {
			if out[i] != '\n' && out[i] != '\r' {
				out[i] = ' '
			}
		}
		i--
	}
	return string(out)
}

type annotationArgumentText struct {
	text  string
	start int
}

func splitAnnotationArguments(text string) []annotationArgumentText {
	var out []annotationArgumentText
	start, depth := 0, 0
	for i := 0; i < len(text); i++ {
		if text[i] == '\'' {
			end := skipApexString(text, i)
			// Salesforce accepts adjacent named annotation arguments even when
			// the source omits whitespace between a closing string quote and the
			// next property name, for example label='Body'description='...'.
			// Split that boundary before the normal whitespace/equals handling.
			if end < len(text) {
				next := end
				for next < len(text) && (text[next] == '_' || text[next] >= 'A' && text[next] <= 'Z' || text[next] >= 'a' && text[next] <= 'z') {
					next++
				}
				equals := next
				for equals < len(text) && (text[equals] == ' ' || text[equals] == '\t' || text[equals] == '\r' || text[equals] == '\n') {
					equals++
				}
				if next > end && equals < len(text) && text[equals] == '=' {
					out = append(out, annotationArgumentText{text: text[start:end], start: start})
					start = end
				}
			}
			i = end - 1
			continue
		}
		switch text[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				out = append(out, annotationArgumentText{text: text[start:i], start: start})
				start = i + 1
			}
		case ' ', '\t', '\r', '\n':
			if depth != 0 {
				continue
			}
			next := i
			for next < len(text) && strings.ContainsRune(" \t\r\n", rune(text[next])) {
				next++
			}
			nameEnd := next
			for nameEnd < len(text) && (text[nameEnd] == '_' || text[nameEnd] >= 'A' && text[nameEnd] <= 'Z' || text[nameEnd] >= 'a' && text[nameEnd] <= 'z' || nameEnd > next && text[nameEnd] >= '0' && text[nameEnd] <= '9') {
				nameEnd++
			}
			equals := nameEnd
			for equals < len(text) && strings.ContainsRune(" \t\r\n", rune(text[equals])) {
				equals++
			}
			if next < nameEnd && equals < len(text) && text[equals] == '=' {
				out = append(out, annotationArgumentText{text: text[start:i], start: start})
				start = next
				i = next - 1
			}
		}
	}
	return append(out, annotationArgumentText{text: text[start:], start: start})
}

func splitAnnotationArgumentNameValue(text string) (string, string, bool) {
	for i := 0; i < len(text); i++ {
		if text[i] == '\'' {
			i = skipApexString(text, i) - 1
			continue
		}
		if text[i] == '=' {
			return strings.TrimSpace(text[:i]), strings.TrimSpace(text[i+1:]), true
		}
	}
	return "", "", false
}

func normalizeModifierText(kind, text string) string {
	if kind == "annotation" {
		return normalizeAnnotationText(text)
	}
	return strings.Join(strings.Fields(text), " ")
}

func normalizeAnnotationText(text string) string {
	var out strings.Builder
	out.Grow(len(text))
	for i := 0; i < len(text); {
		switch {
		case text[i] == '\'':
			next := copyApexString(&out, text, i)
			i = next
		case hasPrefixAt(text, i, "//"):
			i = skipUntilNewline(text, i)
		case hasPrefixAt(text, i, "/*"):
			i = skipBlockComment(text, i)
		case isWhitespaceByte(text[i]):
			i++
		default:
			out.WriteByte(text[i])
			i++
		}
	}
	return out.String()
}

func treeSitterTypeText(node *tree_sitter.Node, source string) string {
	text := treeSitterTextWithoutComments(node, source)
	return strings.Join(strings.Fields(text), "")
}

func treeSitterInterfaces(node *tree_sitter.Node, source string) []string {
	field := childByField(node, "interfaces")
	if field == nil {
		field = childByField(node, "extends_interfaces")
	}
	if field == nil {
		field = firstChildOfKind(node, "extends_interfaces")
	}
	if field == nil {
		return nil
	}
	var out []string
	for _, child := range namedChildren(field) {
		if isTreeSitterComment(&child) {
			continue
		}
		if child.Kind() == "type_list" {
			for _, base := range namedChildren(&child) {
				if isTreeSitterComment(&base) {
					continue
				}
				if text := treeSitterInterfaceText(&base, source); text != "" {
					out = append(out, text)
				}
			}
			continue
		}
		text := treeSitterInterfaceText(&child, source)
		if text != "" {
			out = append(out, text)
		}
	}
	if len(out) == 0 {
		if text := treeSitterInterfaceText(field, source); text != "" {
			out = append(out, text)
		}
	}
	return out
}

func treeSitterInterfaceText(node *tree_sitter.Node, source string) string {
	if node == nil || isTreeSitterComment(node) {
		return ""
	}
	return strings.Join(strings.Fields(treeSitterTextWithoutComments(node, source)), " ")
}

func treeSitterSuperclass(node *tree_sitter.Node, source string) string {
	field := childByField(node, "superclass")
	for _, child := range namedChildren(field) {
		if isTreeSitterComment(&child) {
			continue
		}
		return treeSitterTypeText(&child, source)
	}
	return ""
}

func isTreeSitterComment(node *tree_sitter.Node) bool {
	return node != nil && strings.HasSuffix(node.Kind(), "comment")
}

type treeSitterByteRange struct {
	start int
	end   int
}

func treeSitterTextWithoutComments(node *tree_sitter.Node, source string) string {
	if node == nil || isTreeSitterComment(node) {
		return ""
	}
	start, end := int(node.StartByte()), int(node.EndByte())
	if start < 0 || end < start || end > len(source) {
		return ""
	}
	ranges := treeSitterCommentRanges(node)
	if len(ranges) == 0 {
		return source[start:end]
	}
	var out strings.Builder
	cursor := start
	for _, comment := range ranges {
		if comment.start > cursor {
			out.WriteString(source[cursor:comment.start])
		}
		if comment.end > cursor {
			cursor = comment.end
		}
	}
	if cursor < end {
		out.WriteString(source[cursor:end])
	}
	return out.String()
}

func treeSitterCommentRanges(node *tree_sitter.Node) []treeSitterByteRange {
	var ranges []treeSitterByteRange
	var visit func(*tree_sitter.Node)
	visit = func(current *tree_sitter.Node) {
		for _, child := range namedChildren(current) {
			if isTreeSitterComment(&child) {
				ranges = append(ranges, treeSitterByteRange{start: int(child.StartByte()), end: int(child.EndByte())})
				continue
			}
			visit(&child)
		}
	}
	visit(node)
	return ranges
}

func treeSitterRangePtr(node *tree_sitter.Node, lineMap LineMap) *Range {
	if node == nil {
		return nil
	}
	r := treeSitterRange(node, lineMap)
	return &r
}

func treeSitterInitializerBodyRange(node *tree_sitter.Node, lineMap LineMap) *Range {
	if body := childByField(node, "body"); body != nil {
		return treeSitterRangePtr(body, lineMap)
	}
	return treeSitterRangePtr(firstChildOfKind(node, "block"), lineMap)
}

func treeSitterRange(node *tree_sitter.Node, lineMap LineMap) Range {
	if node == nil {
		return Range{}
	}
	return Range{
		Start: lineMap.Position(int(node.StartByte())),
		End:   lineMap.Position(int(node.EndByte())),
	}
}

func treeSitterDiagnostic(path, source string, root *tree_sitter.Node, lineMap LineMap) (Diagnostic, bool) {
	errorNode := firstErrorNode(root)
	if errorNode == nil {
		return Diagnostic{}, false
	}
	r := treeSitterRange(errorNode, lineMap)
	return Diagnostic{
		Severity: Error,
		Code:     "APEXPARSE001",
		Message:  "syntax error",
		File:     path,
		Range:    &r,
		Excerpt:  excerpt(source, r.Start.Line),
	}, true
}

func firstErrorNode(node *tree_sitter.Node) *tree_sitter.Node {
	if node == nil {
		return nil
	}
	if node.IsError() || node.IsMissing() {
		return node
	}
	for i := uint(0); i < node.ChildCount(); i++ {
		child := node.Child(i)
		if found := firstErrorNode(child); found != nil {
			return found
		}
	}
	return nil
}

func nodeText(node *tree_sitter.Node, source string) string {
	if node == nil {
		return ""
	}
	start, end := int(node.StartByte()), int(node.EndByte())
	if start < 0 || end < start || end > len(source) {
		return ""
	}
	return source[start:end]
}

func treeSitterASTNode(node *tree_sitter.Node, source string, lineMap LineMap, kinds map[uint16]string) ASTNode {
	id := node.KindId()
	kind, ok := kinds[id]
	if !ok {
		kind = node.Kind()
		kinds[id] = kind
	}
	out := ASTNode{
		Kind:  kind,
		Range: treeSitterRange(node, lineMap),
	}
	if out.Kind == "date_time" {
		out.Range = originalCompactQueryOffsetRange(out.Range, source, lineMap)
	}
	count := node.NamedChildCount()
	if count > 0 {
		out.Children = make([]ASTNode, 0, count)
	}
	for i := uint(0); i < count; i++ {
		converted := treeSitterASTNode(node.NamedChild(i), source, lineMap, kinds)
		out.Children = append(out.Children, converted)
		if converted.Range.End.Offset > out.Range.End.Offset {
			out.Range.End = converted.Range.End
		}
	}
	return out
}

func normalizeVoidIdentifiers(source string) string {
	// Apex allows methods named "void". The upstream grammar treats a bare
	// void(...) call as the void type token, so rewrite only that identifier
	// form with a same-length sentinel to preserve byte offsets.
	var out []byte
	for i := 0; i < len(source); {
		switch {
		case source[i] == '\'':
			i = skipApexString(source, i)
		case hasPrefixAt(source, i, "//"):
			i = skipUntilNewline(source, i)
		case hasPrefixAt(source, i, "/*"):
			i = skipBlockComment(source, i)
		case hasWordAt(source, i, "void") && nextSignificantByte(source, i+len("void")) == '(':
			copy(normalizationBytes(source, &out)[i:i+len(voidIdentifierSentinel)], voidIdentifierSentinel)
			i += len("void")
		default:
			i++
		}
	}
	return normalizedSource(source, out)
}

func normalizeTriggerContextReferences(source string) string {
	// The upstream grammar reserves trigger for trigger declarations. Apex also
	// exposes Trigger.* context variables inside bodies, which are not part of
	// this package's declaration API.
	var out []byte
	for i := 0; i < len(source); {
		switch {
		case source[i] == '\'':
			i = skipApexString(source, i)
		case hasPrefixAt(source, i, "//"):
			i = skipUntilNewline(source, i)
		case hasPrefixAt(source, i, "/*"):
			i = skipBlockComment(source, i)
		case hasWordAtFold(source, i, "trigger") && nextSignificantByte(source, i+len("trigger")) == '.':
			copy(normalizationBytes(source, &out)[i:i+len(triggerContextSentinel)], triggerContextSentinel)
			i += len(triggerContextSentinel)
		default:
			i++
		}
	}
	return normalizedSource(source, out)
}

func normalizeExplicitConstructorInvocations(source string) string {
	// The upstream grammar treats this(...) and super(...) as Java-style
	// constructor chaining, which rejects Apex code that calls them elsewhere.
	// Body expression details are not part of this package's API, so rewrite
	// the call keyword and any leading cast prefix with same-length text.
	var out []byte
	for i := 0; i < len(source); {
		switch {
		case source[i] == '\'':
			i = skipApexString(source, i)
		case hasPrefixAt(source, i, "//"):
			i = skipUntilNewline(source, i)
		case hasPrefixAt(source, i, "/*"):
			i = skipBlockComment(source, i)
		case hasWordAt(source, i, "this"):
			i = normalizeExplicitConstructorInvocation(&out, source, i, "thiz")
		case hasWordAt(source, i, "super"):
			i = normalizeExplicitConstructorInvocation(&out, source, i, "soper")
		default:
			i++
		}
	}
	return normalizedSource(source, out)
}

func normalizeExplicitConstructorInvocation(output *[]byte, source string, keywordStart int, replacement string) int {
	openParen := nextSignificantIndex(source, keywordStart+len(replacement))
	if openParen >= len(source) || source[openParen] != '(' {
		return keywordStart + len(replacement)
	}
	out := normalizationBytes(source, output)
	copy(out[keywordStart:keywordStart+len(replacement)], replacement)
	argStart := nextSignificantIndex(source, openParen+1)
	if argStart >= len(source) || source[argStart] != '(' {
		return openParen + 1
	}
	castEnd, ok := castTypeEnd(source, argStart)
	if !ok {
		return argStart + 1
	}
	for i := argStart; i <= castEnd; i++ {
		out[i] = ' '
	}
	return castEnd + 1
}

func castTypeEnd(source string, openParen int) (int, bool) {
	depth := 0
	for i := openParen + 1; i < len(source); i++ {
		switch source[i] {
		case '<':
			depth++
		case '>':
			if depth == 0 {
				return 0, false
			}
			depth--
		case ')':
			if depth != 0 {
				return 0, false
			}
			if !looksLikeCastType(source[openParen+1 : i]) {
				return 0, false
			}
			next := nextSignificantIndex(source, i+1)
			return i, next < len(source) && isCastOperandStart(source[next])
		}
	}
	return 0, false
}

func looksLikeCastType(text string) bool {
	text = strings.TrimSpace(text)
	if text == "" {
		return false
	}
	seenIdentifier := false
	for i := 0; i < len(text); i++ {
		b := text[i]
		switch {
		case isIdentifierByte(b):
			seenIdentifier = true
		case b == '.' || b == '<' || b == '>' || b == ',' || b == '[' || b == ']' || b == '?' || b == ' ' || b == '\t' || b == '\n' || b == '\r':
		default:
			return false
		}
	}
	return seenIdentifier
}

func isCastOperandStart(b byte) bool {
	return isIdentifierByte(b) || b == '(' || b == '\'' || b == '"' || b == '@'
}

func copyApexString(out *strings.Builder, source string, start int) int {
	i := start
	for i < len(source) {
		current := source[i]
		out.WriteByte(current)
		i++
		if current == '\'' && i > start+1 && !hasOddPrecedingBackslashes(source, i-1) {
			if i < len(source) && source[i] == '\'' {
				out.WriteByte(source[i])
				i++
				continue
			}
			break
		}
	}
	return i
}

func skipApexString(source string, start int) int {
	return StringLiteralEnd(source, start)
}

func copyUntilNewline(out *strings.Builder, source string, start int) int {
	i := start
	for i < len(source) {
		out.WriteByte(source[i])
		if source[i] == '\n' {
			i++
			break
		}
		i++
	}
	return i
}

func skipUntilNewline(source string, start int) int {
	i := start
	for i < len(source) {
		if source[i] == '\n' {
			return i + 1
		}
		i++
	}
	return i
}

func copyBlockComment(out *strings.Builder, source string, start int) int {
	i := start
	for i < len(source) {
		out.WriteByte(source[i])
		if i > start && source[i-1] == '*' && source[i] == '/' {
			i++
			break
		}
		i++
	}
	return i
}

func skipBlockComment(source string, start int) int {
	i := start
	for i < len(source) {
		if i > start && source[i-1] == '*' && source[i] == '/' {
			return i + 1
		}
		i++
	}
	return i
}

func hasPrefixAt(source string, index int, prefix string) bool {
	return index+len(prefix) <= len(source) && source[index:index+len(prefix)] == prefix
}

func hasWordAt(source string, index int, word string) bool {
	if !hasPrefixAt(source, index, word) {
		return false
	}
	beforeOK := index == 0 || !isIdentifierByte(source[index-1])
	after := index + len(word)
	afterOK := after >= len(source) || !isIdentifierByte(source[after])
	return beforeOK && afterOK
}

func hasWordAtFold(source string, index int, word string) bool {
	if index+len(word) > len(source) || !strings.EqualFold(source[index:index+len(word)], word) {
		return false
	}
	beforeOK := index == 0 || !isIdentifierByte(source[index-1])
	after := index + len(word)
	afterOK := after >= len(source) || !isIdentifierByte(source[after])
	return beforeOK && afterOK
}

func nextSignificantByte(source string, index int) byte {
	index = nextSignificantIndex(source, index)
	if index < len(source) {
		return source[index]
	}
	return 0
}

func nextSignificantIndex(source string, index int) int {
	for index < len(source) {
		switch {
		case isWhitespaceByte(source[index]):
			index++
		case hasPrefixAt(source, index, "//"):
			index = skipUntilNewline(source, index)
		case hasPrefixAt(source, index, "/*"):
			index = skipBlockComment(source, index)
		default:
			return index
		}
	}
	return len(source)
}

func isIdentifierByte(b byte) bool {
	return b == '_' || b == '$' || (b >= '0' && b <= '9') || (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
}

func isWhitespaceByte(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f'
}

func childByField(node *tree_sitter.Node, field string) *tree_sitter.Node {
	if node == nil {
		return nil
	}
	return node.ChildByFieldName(field)
}

func childrenByField(node *tree_sitter.Node, field string) []tree_sitter.Node {
	if node == nil {
		return nil
	}
	cursor := node.Walk()
	defer cursor.Close()
	return node.ChildrenByFieldName(field, cursor)
}

func firstChildOfKind(node *tree_sitter.Node, kind string) *tree_sitter.Node {
	if node == nil {
		return nil
	}
	for _, child := range namedChildren(node) {
		if child.Kind() == kind {
			return &child
		}
	}
	return nil
}

func namedChildren(node *tree_sitter.Node) []tree_sitter.Node {
	if node == nil {
		return nil
	}
	cursor := node.Walk()
	defer cursor.Close()
	return node.NamedChildren(cursor)
}
