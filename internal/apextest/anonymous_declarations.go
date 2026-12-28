package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// PreparedAnonymousSource separates transient type declarations from the
// execute-anonymous body. Transient types are compiled through the same
// project compiler used for Apex classes, then registered only on this VM.
// The body keeps its original byte offsets so diagnostics remain useful.
type PreparedAnonymousSource struct {
	Body         string
	APIVersion   string
	Index        typesys.Index
	Runtime      CompiledProjectRuntime
	declarations string
	cleanup      func()
}

// Close releases the temporary sources for transient declarations.
func (p PreparedAnonymousSource) Close() {
	if p.cleanup != nil {
		p.cleanup()
	}
}

// RegisterRuntime installs transient declarations on the execution VM.
func (p PreparedAnonymousSource) RegisterRuntime(machine *vm.VM) error {
	if len(p.Runtime.Classes) == 0 && len(p.Runtime.Methods) == 0 {
		return nil
	}
	if err := RegisterCompiledProjectRuntimeForRequest(machine, p.Runtime); err != nil {
		return err
	}
	machine.SetAnonymousJobDeclarations(p.declarations, p.APIVersion)
	return nil
}

// PrepareAnonymousSource compiles the transient declarations that can accompany
// an execute-anonymous body.
func PrepareAnonymousSource(source string, projectIndex typesys.Index, apiVersion string) (PreparedAnonymousSource, error) {
	return prepareAnonymousSource(source, projectIndex, apiVersion, false)
}

// PrepareToolingAnonymousSource applies Tooling's syntax diagnostics to
// transient declarations before compiling their execute-anonymous body.
func PrepareToolingAnonymousSource(source string, projectIndex typesys.Index) (PreparedAnonymousSource, error) {
	return prepareAnonymousSource(source, projectIndex, projectIndex.Project.SourceAPIVersion, true)
}

func prepareAnonymousSource(source string, projectIndex typesys.Index, apiVersion string, tooling bool) (PreparedAnonymousSource, error) {
	apiVersion, err := apexversion.PreserveSource(apiVersion)
	if err != nil {
		return PreparedAnonymousSource{}, err
	}
	prepared := PreparedAnonymousSource{Body: source, APIVersion: apiVersion}
	if !tooling {
		prepared.Index = projectIndex
	}
	parsed := apexast.ParseSource("__glade_anonymous.cls", source)
	if problem := anonymousDeclarationQueryProblem(source, parsed); problem != nil {
		return prepared, problem
	}
	declarations, err := anonymousTypeDeclarations(parsed, len(source), tooling)
	if err != nil {
		return prepared, err
	}
	if len(declarations) == 0 {
		return prepared, nil
	}
	for _, first := range parsed.Diagnostics {
		// Reserved identifiers remain errors, but a deeper inner-type rejection
		// takes precedence (C051-C054); Q001-Q004 retain reserved-name errors.
		if first.Code != "APEXPARSE002" && first.Code != "APEXPARSE003" {
			if tooling && first.NativeMessage != "" {
				return prepared, &AnonymousDeclarationAnalysisError{Diagnostic: first}
			}
			return prepared, fmt.Errorf("%s: %s", first.Code, first.Message)
		}
	}

	names := make(map[string]bool, len(declarations))
	for _, declaration := range declarations {
		key := strings.ToLower(declaration.Name)
		if names[key] {
			name := anonymousTypeNamePosition(source, declaration)
			return prepared, &AnonymousDeclarationCompileError{
				Position: name,
				Problem:  "Type name already in use: " + declaration.Name,
			}
		}
		names[key] = true
	}
	if tooling {
		if problem := anonymousInheritanceProblem(source, declarations, names, projectIndex); problem != nil {
			return prepared, problem
		}
	}

	tempRoot, err := os.MkdirTemp("", "glade-anonymous-runtime-")
	if err != nil {
		return prepared, fmt.Errorf("create anonymous runtime: %w", err)
	}
	prepared.cleanup = func() { _ = os.RemoveAll(tempRoot) }

	classDir := filepath.Join(tempRoot, "force-app", "main", "default", "classes")
	if err := os.MkdirAll(classDir, 0o700); err != nil {
		prepared.Close()
		return prepared, fmt.Errorf("create anonymous class directory: %w", err)
	}
	body := []byte(source)
	for _, declaration := range declarations {
		blankAnonymousSource(body[declaration.Range.Start.Offset:declaration.Range.End.Offset])
	}
	prepared.Body = string(body)

	var paths []string
	var origins map[string]diagnostic.Position
	if tooling {
		origins = make(map[string]diagnostic.Position, len(declarations))
		for i, declaration := range declarations {
			path := filepath.Join(classDir, fmt.Sprintf("GladeAnonymous%d.cls", i))
			start := declaration.Range.Start
			text := []byte(source[start.Offset:declaration.Range.End.Offset])
			if err := os.WriteFile(path, text, 0o600); err != nil {
				prepared.Close()
				return prepared, fmt.Errorf("write anonymous declaration: %w", err)
			}
			origins[path] = start
			paths = append(paths, path)
		}
	} else {
		// CLI and DAP share a positioned source file. Stage the declarations
		// together to keep the original offsets without duplicating prefixes.
		text := []byte(source)
		blankAnonymousSource(text)
		for _, declaration := range declarations {
			start, end := declaration.Range.Start.Offset, declaration.Range.End.Offset
			copy(text[start:end], source[start:end])
		}
		path := filepath.Join(classDir, "GladeAnonymous.cls")
		if err := os.WriteFile(path, text, 0o600); err != nil {
			prepared.Close()
			return prepared, fmt.Errorf("write anonymous declarations: %w", err)
		}
		paths = append(paths, path)
	}

	index, artifacts := typesys.BuildWithArtifacts(project.Project{
		Root:             tempRoot,
		Namespace:        projectIndex.Project.Namespace,
		SourceAPIVersion: apiVersion,
		ApexFiles:        paths,
	}, gladeschema.Schema{})
	index = sema.WithAnonymousDeclarationContext(index.WithBuildSources(artifacts))
	if index.HasErrors() {
		for _, item := range sema.AnalyzeAnonymousDeclarations(index).Diagnostics {
			if item.Severity != diagnostic.Error {
				continue
			}
			prepared.Close()
			if tooling {
				return prepared, &AnonymousDeclarationAnalysisError{Diagnostic: rebaseAnonymousDiagnostic(item, origins)}
			}
			return prepared, fmt.Errorf("%s: anonymous declaration index: %s", item.Code, anonymousNativeMessage(item))
		}
	}
	analysisIndex := MergeAnonymousIndex(projectIndex, index)
	// The body is diagnosed by the enclosing anonymous compilation. Read
	// its method declarations here so transient classes can call them.
	program, _ := vm.CompileAnonymousWithOptions(prepared.Body, vm.CompileOptions{
		APIVersion: apiVersion, PrefixStatementCandidates: true,
	})
	if analysis := sema.AnalyzeAnonymousDeclarationsInContext(analysisIndex, index, program.LocalMethods...); analysis.HasErrors() {
		prepared.Close()
		first := analysis.Diagnostics[0]
		return prepared, &AnonymousDeclarationAnalysisError{Diagnostic: rebaseAnonymousDiagnostic(first, origins)}
	}
	runtime, err := compileUncachedProjectRuntime(index, newSourceCache())
	if err != nil {
		prepared.Close()
		return prepared, fmt.Errorf("compile anonymous declarations: %w", err)
	}
	if tooling {
		rebaseAnonymousRuntime(runtime, origins)
		prepared.Index = index
	} else {
		prepared.Index = analysisIndex
	}
	// Keep declarations only. A worker must never replay the submitting statements.
	var declarationsOnly strings.Builder
	for _, d := range declarations {
		declarationsOnly.WriteString(source[d.Range.Start.Offset:d.Range.End.Offset])
		declarationsOnly.WriteByte('\n')
	}
	for _, method := range program.LocalMethods {
		declarationsOnly.WriteString(prepared.Body[method.Pos:method.BodyEnd])
		declarationsOnly.WriteByte('\n')
	}
	prepared.declarations = declarationsOnly.String()
	prepared.Runtime = runtime
	return prepared, nil
}

func blankAnonymousSource(source []byte) {
	for i, b := range source {
		if b != '\n' && b != '\r' {
			source[i] = ' '
		}
	}
}

func rebaseAnonymousDiagnostic(d diagnostic.Diagnostic, origins map[string]diagnostic.Position) diagnostic.Diagnostic {
	origin, ok := origins[d.File]
	if !ok {
		return d
	}
	if d.Range != nil {
		d.Range = &diagnostic.Range{
			Start: d.Range.Start.WithOrigin(origin),
			End:   d.Range.End.WithOrigin(origin),
		}
	}
	if d.NativePosition != nil {
		position := d.NativePosition.WithOrigin(origin)
		d.NativePosition = &position
	}
	if d.NativeLine != nil && *d.NativeLine > 0 && !d.NativeLineAbsolute {
		line := *d.NativeLine + origin.Line - 1
		d.NativeLine = &line
	}
	return d
}

// The request runtime owns these artifacts. Keep executable positions relative
// to their compact sources and project them in VM frames and stack traces.
func rebaseAnonymousRuntime(runtime CompiledProjectRuntime, origins map[string]diagnostic.Position) {
	rebaseMethod := func(method vm.Method) vm.Method {
		origin, ok := origins[method.File]
		if ok && method.Line > 0 {
			position := (diagnostic.Position{Line: method.Line, Column: method.Column}).WithOrigin(origin)
			method.Line, method.Column = position.Line, position.Column
			// Field initialization programs are synthetic assignments with
			// no source positions of their own.
			if !strings.Contains(method.Name, "field_init>.") {
				method.SourceOrigin = &origin
			}
		}
		return method
	}
	rebaseMethods := func(methods map[string]vm.Method) {
		for key, method := range methods {
			methods[key] = rebaseMethod(method)
		}
	}
	rebaseFields := func(fields map[string]vm.Field) {
		for key, field := range fields {
			if origin, ok := origins[field.File]; ok && field.InitializerLine > 0 {
				position := (diagnostic.Position{Line: field.InitializerLine, Column: field.InitializerColumn}).WithOrigin(origin)
				field.InitializerLine, field.InitializerColumn = position.Line, position.Column
			}
			if field.Getter != nil {
				method := rebaseMethod(*field.Getter)
				field.Getter = &method
			}
			if field.Setter != nil {
				method := rebaseMethod(*field.Setter)
				field.Setter = &method
			}
			fields[key] = field
		}
	}
	rebaseMethods(runtime.Methods)
	for _, class := range runtime.Classes {
		rebaseMethods(class.Methods)
		rebaseFields(class.Fields)
		rebaseFields(class.StaticFields)
		for _, methods := range [][]vm.Method{class.Constructors, class.InstanceInitializers, class.StaticInitializers} {
			for i, method := range methods {
				methods[i] = rebaseMethod(method)
			}
		}
	}
}

func anonymousTypeNamePosition(source string, declaration apexast.Declaration) diagnostic.Position {
	start, end := declaration.Range.Start.Offset, declaration.Range.End.Offset
	parsed := apexast.ParseSourceAST("__glade_anonymous.cls", source[start:end])
	for _, node := range parsed.Nodes {
		for _, child := range node.Children {
			if child.Kind == "identifier" && source[start+child.Range.Start.Offset:start+child.Range.End.Offset] == declaration.Name {
				return apexast.NewLineMap(source).Position(start + child.Range.Start.Offset)
			}
		}
	}
	return declaration.Range.Start
}

// MergeAnonymousIndex makes transient types visible to analysis of the body.
func MergeAnonymousIndex(base, transient typesys.Index) typesys.Index {
	if len(transient.Types) == 0 {
		return base
	}
	merged := base
	merged.Types = append(append([]typesys.TypeSymbol(nil), base.Types...), transient.Types...)
	if merged.Project.Root == "" {
		merged.Project = transient.Project
	}
	if captured := base.CapturedSource(); captured != nil {
		if readTransient := transient.CapturedSource(); readTransient != nil {
			merged = merged.WithCapturedSource(func(file string) (string, bool) {
				if source, ok := readTransient(file); ok {
					return source, true
				}
				return captured(file)
			})
		}
	} else if len(base.Types) == 0 && len(base.Triggers) == 0 {
		merged = merged.WithCapturedSource(transient.CapturedSource())
	}
	return merged
}

// AnonymousDeclarationAnalysisError retains a transient declaration diagnostic
// for presentation by the caller.
type AnonymousDeclarationAnalysisError struct {
	Diagnostic diagnostic.Diagnostic
}

func (e *AnonymousDeclarationAnalysisError) Error() string {
	return e.Diagnostic.Code + ": " + anonymousNativeMessage(e.Diagnostic)
}

// AnonymousDeclarationCompileError carries native coordinates for an anonymous
// declaration that cannot be compiled.
type AnonymousDeclarationCompileError struct {
	Position diagnostic.Position
	Problem  string
}

func (e *AnonymousDeclarationCompileError) Error() string {
	return fmt.Sprintf("%d:%d %s", e.Position.Line, e.Position.Column, e.Problem)
}

// anonymousDeclarationQueryProblem returns the error of a declared class whose
// query does not parse: Salesforce reports the first word of the declaration.
// NATIVE soql_excerpt_columns/org.tsv aTokRet, kCls, kPub anonymous 50.0-68.0
func anonymousDeclarationQueryProblem(source string, parsed apexast.File) *AnonymousDeclarationCompileError {
	if !slices.ContainsFunc(parsed.Declarations, func(item apexast.Declaration) bool { return item.Kind == apexast.DeclarationClass }) {
		return nil
	}
	item, ok := sema.AnonymousQuerySyntaxDiagnostic(source)
	if !ok {
		return nil
	}
	for _, declaration := range parsed.Declarations {
		if declaration.Kind == apexast.DeclarationClass && declaration.Range.Start.Offset <= item.Range.Start.Offset && item.Range.Start.Offset < declaration.Range.End.Offset {
			return &AnonymousDeclarationCompileError{Position: declaration.Range.Start, Problem: item.Message}
		}
	}
	return nil
}

func anonymousTypeDeclarations(parsed apexast.File, sourceLength int, tooling bool) ([]apexast.Declaration, error) {
	var malformedOffsets []int
	if tooling {
		// Filter once so unrelated parser diagnostics do not add work to every
		// declaration. Sort offsets because diagnostic order is not source order.
		for _, item := range parsed.Diagnostics {
			if item.Code == "APEXPARSE001" && item.NativeMessage == "" && item.Range != nil {
				malformedOffsets = append(malformedOffsets, item.Range.Start.Offset)
			}
		}
		slices.Sort(malformedOffsets)
	}

	// Keep indices until validation succeeds so a rejected request does not
	// copy the preceding declarations or grow a large slice of them.
	var declarationIndices []int
	for i := range parsed.Declarations {
		declaration := &parsed.Declarations[i]
		switch declaration.Kind {
		case apexast.DeclarationClass, apexast.DeclarationInterface, apexast.DeclarationEnum:
		default:
			continue
		}
		start, end := declaration.Range.Start.Offset, declaration.Range.End.Offset
		if start < 0 || end <= start || end > sourceLength {
			return nil, fmt.Errorf("anonymous declaration %q has invalid source range", declaration.Name)
		}
		if tooling && malformedAnonymousType(declaration, malformedOffsets) {
			return nil, &AnonymousDeclarationCompileError{
				Position: declaration.Range.Start,
				Problem:  fmt.Sprintf("Unexpected token '%s'.", declaration.Kind),
			}
		}
		declarationIndices = append(declarationIndices, i)
	}
	if len(declarationIndices) == 0 {
		return nil, nil
	}
	declarations := make([]apexast.Declaration, len(declarationIndices))
	for i, index := range declarationIndices {
		declarations[i] = parsed.Declarations[index]
	}
	return declarations, nil
}

func malformedAnonymousType(declaration *apexast.Declaration, malformedOffsets []int) bool {
	i, _ := slices.BinarySearch(malformedOffsets, declaration.Range.Start.Offset)
	if i < len(malformedOffsets) && malformedOffsets[i] <= declaration.Range.End.Offset {
		return true
	}
	if declaration.Kind == apexast.DeclarationInterface {
		for _, member := range declaration.Members {
			if member.Kind == apexast.DeclarationMethod && member.HasBody {
				return true
			}
		}
	}
	return false
}

func anonymousNativeMessage(d diagnostic.Diagnostic) string {
	if d.NativeMessage != "" {
		return d.NativeMessage
	}
	return d.Message
}

// anonymousInheritanceProblem reports the two inheritance targets Tooling
// rejects before compiling an anonymous block (g2p_panic_cycles, API 50.0-68.0):
// a class that implements itself ("Invalid interface: X" at the interface
// name) and an extends clause naming no type ("Invalid type: Missing" at the
// name). Only plain unqualified names are judged; anything qualified, generic
// or exception-shaped stays with the normal analysis.
func anonymousInheritanceProblem(source string, declarations []apexast.Declaration, declared map[string]bool, projectIndex typesys.Index) *AnonymousDeclarationCompileError {
	var known map[string]bool
	for _, declaration := range declarations {
		if declaration.Kind != apexast.DeclarationClass {
			continue
		}
		text := source[declaration.Range.Start.Offset:declaration.Range.End.Offset]
		for _, target := range declaration.Interfaces {
			if strings.EqualFold(target, declaration.Name) {
				if position, ok := anonymousTargetPosition(source, declaration, text, "implements", target); ok {
					return &AnonymousDeclarationCompileError{Position: position, Problem: "Invalid interface: " + target}
				}
			}
		}
		target := strings.TrimSpace(declaration.SuperClass)
		if target == "" || strings.ContainsAny(target, ".<") || declared[strings.ToLower(target)] ||
			strings.HasSuffix(strings.ToLower(target), "exception") {
			continue
		}
		if known == nil {
			known = map[string]bool{}
			for _, symbol := range projectIndex.Types {
				known[strings.ToLower(symbol.Name)] = true
				known[strings.ToLower(symbol.LocalName)] = true
			}
			for _, symbol := range typesys.StandardPlatformSymbolView() {
				known[strings.ToLower(symbol.Name)] = true
				known[strings.ToLower(symbol.LocalName)] = true
			}
		}
		if known[strings.ToLower(target)] {
			continue
		}
		if position, ok := anonymousTargetPosition(source, declaration, text, "extends", target); ok {
			return &AnonymousDeclarationCompileError{Position: position, Problem: "Invalid type: " + target}
		}
	}
	return nil
}

// anonymousTargetPosition locates target after keyword in a declaration's
// header and returns its 1-based line and column in the whole source.
func anonymousTargetPosition(source string, declaration apexast.Declaration, text, keyword, target string) (diagnostic.Position, bool) {
	header := stripApexComments(text)
	if brace := strings.IndexByte(header, '{'); brace >= 0 {
		header = header[:brace]
	}
	lower := strings.ToLower(header)
	at := strings.Index(lower, keyword)
	if at < 0 {
		return diagnostic.Position{}, false
	}
	rest := strings.Index(lower[at+len(keyword):], strings.ToLower(target))
	if rest < 0 {
		return diagnostic.Position{}, false
	}
	offset := declaration.Range.Start.Offset + at + len(keyword) + rest
	line, column := 1, 1
	for _, r := range source[:offset] {
		if r == '\n' {
			line, column = line+1, 1
		} else {
			column++
		}
	}
	return diagnostic.Position{Line: line, Column: column, Offset: offset}, true
}
