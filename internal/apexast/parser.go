package apexast

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"

	external "github.com/glade-sh/apex-parser"
	"github.com/glade-sh/glade/internal/diagnostic"
)

type ASTFile = external.ASTFile
type ASTNode = external.ASTNode
type Range = external.Range

type Parser struct {
	parser    *external.Parser
	closeOnce sync.Once
	docMu     sync.Mutex
	docTrees  map[any]*external.IncrementalTree
	closed    bool
}

var openParsers atomic.Int64

// sourceObserver sees the text of every Apex source this package parses.
// typesys registers one so a source that names an optional platform namespace
// (ConnectApi) can request that namespace's shape before analysis needs it.
var sourceObserver atomic.Pointer[func(string)]

// SetSourceObserver installs fn as the parse-time source observer and returns
// the previous one. A nil fn removes the observer.
func SetSourceObserver(fn func(string)) (previous func(string)) {
	var next *func(string)
	if fn != nil {
		next = &fn
	}
	if old := sourceObserver.Swap(next); old != nil {
		previous = *old
	}
	return previous
}

func observeSource(source string) {
	if fn := sourceObserver.Load(); fn != nil {
		(*fn)(source)
	}
}

var parserPool = sync.Pool{New: func() any { return NewParser() }}

func NewParser() *Parser {
	p := &Parser{parser: external.NewParser()}
	openParsers.Add(1)
	runtime.SetFinalizer(p, (*Parser).Close)
	return p
}

// Close releases the parser's native memory. It is nil-safe and idempotent;
// the parser must not be used after Close.
func (p *Parser) Close() {
	if p == nil {
		return
	}
	p.closeOnce.Do(func() {
		p.docMu.Lock()
		defer p.docMu.Unlock()
		p.closed = true
		for _, tree := range p.docTrees {
			tree.Close()
		}
		p.docTrees = nil
		runtime.SetFinalizer(p, nil)
		if p.parser != nil {
			p.parser.Close()
			openParsers.Add(-1)
		}
	})
}

// OpenParsersForTesting reports parsers created by NewParser that are not closed.
func OpenParsersForTesting() int64 {
	return openParsers.Load()
}

// ParseSource parses source using an exclusively borrowed parser.
func ParseSource(path, source string) File {
	p := parserPool.Get().(*Parser)
	defer parserPool.Put(p)
	return p.ParseSource(path, source)
}

// ParseSourceAST parses source using an exclusively borrowed parser.
func ParseSourceAST(path, source string) ASTFile {
	p := parserPool.Get().(*Parser)
	defer parserPool.Put(p)
	return p.ParseSourceAST(path, source)
}

func (p *Parser) ParseFile(path string) (File, error) {
	source, err := os.ReadFile(path)
	if err != nil {
		return File{}, err
	}
	return p.ParseSource(path, string(source)), nil
}

func (p *Parser) ParseFileAST(path string) (ASTFile, error) {
	defer runtime.KeepAlive(p)
	file, err := p.parser.ParseFileAST(path)
	if err == nil && hasGenericSOSLSyntaxDiagnostic(file.Diagnostics) {
		if source, err := os.ReadFile(path); err == nil {
			file.Diagnostics = p.refineInlineSOSLDiagnostics(path, string(source), file.Diagnostics)
		}
	}
	return file, err
}

func (p *Parser) ParseSource(path, source string) File {
	defer runtime.KeepAlive(p)
	if share := sharing.Load(); share != nil {
		return share.parse(p, path, source)
	}
	observeSource(source)
	if strings.EqualFold(filepath.Ext(path), ".trigger") {
		file, tree := p.parser.ParseSourceIncremental(path, source, nil)
		defer tree.Close()
		return p.finishSource(path, source, file, tree)
	}
	return p.finishSource(path, source, p.parser.ParseSource(path, source), nil)
}

// ParseDocument retains one immutable tree for key. The caller must forget
// the key when its document closes and use only comparable keys.
func (p *Parser) ParseDocument(key any, path, source string) File {
	defer runtime.KeepAlive(p)
	p.docMu.Lock()
	defer p.docMu.Unlock()
	if p.closed {
		return p.ParseSource(path, source)
	}
	observeSource(source)
	old := p.docTrees[key]
	file, next := p.parser.ParseSourceIncremental(path, source, old)
	if old != nil {
		old.Close()
	}
	if p.docTrees == nil {
		p.docTrees = make(map[any]*external.IncrementalTree)
	}
	if next == nil {
		delete(p.docTrees, key)
	} else {
		p.docTrees[key] = next
	}
	return p.finishSource(path, source, file, next)
}

func (p *Parser) finishSource(path, source string, file external.File, tree *external.IncrementalTree) File {
	var trigger *TriggerSource
	if strings.EqualFold(string(file.Kind), "trigger") {
		if tree == nil {
			_, tree = p.parser.ParseSourceIncremental(path, source, nil)
			defer tree.Close()
		}
		parts := splitTriggerMembers(path, source, tree)
		trigger = keepTriggerSource(source, parts)
		if len(file.Diagnostics) != 0 && len(parts.Members) > 0 {
			file = p.parser.ParseSource(path, parts.Statements)
		}
	}
	file.Diagnostics = p.refineInlineSOSLDiagnostics(path, source, file.Diagnostics)
	out := withSharingDeclarationDiagnostics(nativePropertySyntax(nativeAnnotationSyntax(convertFile(file), source), source), source)
	out.trigger = trigger
	return out
}

func (p *Parser) ForgetDocument(key any) {
	p.docMu.Lock()
	defer p.docMu.Unlock()
	if old := p.docTrees[key]; old != nil {
		old.Close()
		delete(p.docTrees, key)
	}
}

func (p *Parser) ParseSourceAST(path, source string) ASTFile {
	defer runtime.KeepAlive(p)
	observeSource(source)
	file := p.parser.ParseSourceAST(path, source)
	file.Diagnostics = p.refineInlineSOSLDiagnostics(path, source, file.Diagnostics)
	return file
}

func convertFile(file external.File) File {
	return File{
		Path:         file.Path,
		Kind:         FileKind(file.Kind),
		Declarations: convertDeclarations(file.Declarations),
		Diagnostics:  convertDiagnostics(file.Diagnostics),
	}
}

func convertDeclarations(decls []external.Declaration) []Declaration {
	if len(decls) == 0 {
		return nil
	}
	out := make([]Declaration, 0, len(decls))
	for _, decl := range decls {
		out = append(out, convertDeclaration(decl))
	}
	return out
}

func convertDeclaration(decl external.Declaration) Declaration {
	return Declaration{
		Kind:           DeclarationKind(decl.Kind),
		Name:           decl.Name,
		SuperClass:     decl.SuperClass,
		Interfaces:     append([]string(nil), decl.Interfaces...),
		Type:           decl.Type,
		Modifiers:      decl.Modifiers,
		Annotations:    convertAnnotations(decl.Annotations),
		Parameters:     convertParameters(decl.Parameters),
		Accessors:      convertAccessors(decl.Accessors),
		ObjectName:     decl.ObjectName,
		Events:         decl.Events,
		TypeParameters: append([]string(nil), decl.TypeParameters...),
		HasBody:        decl.HasBody,
		BodyRange:      convertRangePtr(decl.BodyRange),
		Range:          convertRange(decl.Range),
		Members:        convertDeclarations(decl.Members),
	}
}

func convertAnnotations(items []external.Annotation) []Annotation {
	out := make([]Annotation, 0, len(items))
	for _, item := range items {
		annotation := Annotation{Name: item.Name, Range: convertRange(item.Range)}
		for _, argument := range item.Arguments {
			annotation.Arguments = append(annotation.Arguments, AnnotationArgument{Name: argument.Name, Value: argument.Value, Range: convertRange(argument.Range)})
		}
		out = append(out, annotation)
	}
	return out
}

func convertParameters(params []external.Parameter) []Parameter {
	if len(params) == 0 {
		return nil
	}
	out := make([]Parameter, 0, len(params))
	for _, param := range params {
		out = append(out, Parameter{
			Name:        param.Name,
			Type:        param.Type,
			Modifiers:   param.Modifiers,
			Annotations: convertAnnotations(param.Annotations),
			Range:       convertRange(param.Range),
		})
	}
	return out
}

func convertAccessors(accessors []external.Accessor) []Accessor {
	if len(accessors) == 0 {
		return nil
	}
	out := make([]Accessor, 0, len(accessors))
	for _, accessor := range accessors {
		out = append(out, Accessor{
			Kind:        accessor.Kind,
			Modifiers:   accessor.Modifiers,
			Annotations: convertAnnotations(accessor.Annotations),
			Range:       convertRange(accessor.Range),
			HasBody:     accessor.HasBody,
			BodyRange:   convertRangePtr(accessor.BodyRange),
		})
	}
	return out
}

func convertDiagnostics(diags []external.Diagnostic) []diagnostic.Diagnostic {
	if len(diags) == 0 {
		return nil
	}
	out := make([]diagnostic.Diagnostic, 0, len(diags))
	for _, diag := range diags {
		var r *diagnostic.Range
		if diag.Range != nil {
			converted := convertRange(*diag.Range)
			r = &converted
		}
		out = append(out, diagnostic.Diagnostic{
			Severity: diagnostic.Severity(diag.Severity),
			Code:     diag.Code,
			Message:  diag.Message,
			File:     diag.File,
			Range:    r,
			Excerpt:  diag.Excerpt,
		})
	}
	return out
}

func convertRange(r external.Range) diagnostic.Range {
	return diagnostic.Range{
		Start: convertPosition(r.Start),
		End:   convertPosition(r.End),
	}
}

func convertRangePtr(r *external.Range) *diagnostic.Range {
	if r == nil {
		return nil
	}
	converted := convertRange(*r)
	return &converted
}

func convertPosition(pos external.Position) diagnostic.Position {
	return diagnostic.Position{
		Line:   pos.Line,
		Column: pos.Column,
		Offset: pos.Offset,
	}
}

func containsModifier(mods []string, expected string) bool {
	for _, mod := range mods {
		if strings.EqualFold(mod, expected) {
			return true
		}
	}
	return false
}
