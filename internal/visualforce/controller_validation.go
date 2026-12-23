package visualforce

import (
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

var visualforceControllerMethodName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Native controller compile captures report a missing Apex class on the page when
// supported controller compiler checks reject it. Unrelated Apex diagnostics
// remain outside this compile gate.
func rejectedVisualforceControllers(p project.Project) (map[string]bool, error) {
	return rejectedVisualforceControllersWith(p, nil)
}

func rejectedVisualforceControllersWith(p project.Project, compilation *ControllerCompilation) (map[string]bool, error) {
	gate, err := controllerGateFor(p, compilation)
	if err != nil {
		return nil, err
	}
	if gate.rejectedErr != nil {
		return nil, gate.rejectedErr
	}
	return maps.Clone(gate.rejected), nil
}

// controllerGate is the outcome of one controller compile: the project's
// controller-presentation diagnostics and the controller class names they
// reject. It holds no type index, so retaining it per project generation is
// cheap. rejectedErr is a deterministic function of the same sources and is
// retained with it; compile errors are never retained.
type controllerGate struct {
	diagnostics []diagnostic.Diagnostic
	rejected    map[string]bool
	rejectedErr error
}

func computeControllerGate(p project.Project, index typesys.Index, diagnostics []diagnostic.Diagnostic) controllerGate {
	rejected, err := rejectedControllersFromCompilation(p, index, diagnostics)
	// These two marks are used up by now, and the saved gate leaves them out.
	diagnostics = slices.Clone(diagnostics)
	for i := range diagnostics {
		diagnostics[i].NativeRow, diagnostics[i].UndeclaredPackage = false, false
	}
	return controllerGate{diagnostics: diagnostics, rejected: rejected, rejectedErr: err}
}

// controllerGateFor runs the controller compile gate for p. A supplied
// compilation that matches p's sources is reused. Otherwise the project is
// compiled once per project generation (see generation_cache.go); every
// further caller of the same generation shares that outcome.
func controllerGateFor(p project.Project, compilation *ControllerCompilation) (controllerGate, error) {
	if compilation != nil && typesys.MatchesProjectSources(compilation.Index, p) {
		index, diagnostics, err := reuseControllerCompilation(p, compilation)
		if err != nil {
			return controllerGate{}, err
		}
		return computeControllerGate(p, index, diagnostics), nil
	}
	compile := func() (controllerGate, error) {
		index, diagnostics, err := compileControllerProject(p)
		if err != nil {
			return controllerGate{}, err
		}
		return computeControllerGate(p, index, diagnostics), nil
	}
	return sharedControllerGate(p, compile)
}

func rejectedControllersFromCompilation(p project.Project, index typesys.Index, diagnostics []diagnostic.Diagnostic) (map[string]bool, error) {
	files := map[string]bool{}
	syntaxFiles := map[string]bool{}
	for _, diag := range diagnostics {
		// The org that serves the page has the package, so the page still runs.
		if diag.UndeclaredPackage {
			continue
		}
		if sema.IsVisualforceControllerDiagnostic(diag) || isRemotingControllerDiagnostic(index, diag) {
			files[filepath.Clean(diag.File)] = true
			if diag.Code == "APEXPARSE001" {
				syntaxFiles[filepath.Clean(diag.File)] = true
			}
		}
	}
	rejected := map[string]bool{}
	indexedFiles := map[string]bool{}
	for _, typ := range index.Types {
		if !typ.Dependency {
			indexedFiles[filepath.Clean(typ.File)] = true
		}
		if !typ.Dependency && files[filepath.Clean(typ.File)] {
			rejected[strings.ToLower(typ.Name)] = true
			if typ.LocalName != "" {
				rejected[strings.ToLower(typ.LocalName)] = true
			}
		}
	}
	// A blocking parser diagnostic removes type symbols. Recover only the
	// measured rejected source's retained declaration names, not filename guesses.
	// A blocking inline query can also leave parsed declarations without indexed
	// types. Use those declarations only for files with a recognized controller
	// diagnostic; unrelated Apex syntax errors remain outside this gate.
	parser := apexast.NewParser()
	for _, path := range p.ApexFiles {
		fileName := filepath.Clean(path)
		if !syntaxFiles[fileName] && (!files[fileName] || indexedFiles[fileName]) {
			continue
		}
		source, err := p.ReadFile(path)
		if err != nil {
			return nil, err
		}
		file := parser.ParseSource(path, string(source))
		for _, declaration := range file.Declarations {
			if declaration.Kind == apexast.DeclarationClass {
				rejected[strings.ToLower(declaration.Name)] = true
			}
		}
	}
	return rejected, nil
}

// ControllerCompileDiagnostics exposes the native metadata presentation used
// when rejecting dependent Visualforce controllers. Its inputs are project
// source and schema, independent of any conformance expectation.
func ControllerCompileDiagnostics(p project.Project) ([]diagnostic.Diagnostic, error) {
	gate, err := controllerGateFor(p, nil)
	if err != nil {
		return nil, err
	}
	return slices.Clone(gate.diagnostics), nil
}

// ControllerCompilation is an Apex compilation of a project that the caller
// already performed: the type index built for that project and the complete
// semantic diagnostics of that index (sema.AnalyzeWithOptions with
// Diagnostics enabled; ExportTypes and source transport do not change
// diagnostics). The controller compile gate reuses it instead of building and
// analyzing the project again, but only when the index was built from the
// same project configuration and dependency identity as the project at hand.
type ControllerCompilation struct {
	Index       typesys.Index
	Diagnostics []diagnostic.Diagnostic
}

// controllerCompilationReuses counts compile gates served from a supplied
// ControllerCompilation. Tests use it to prove a reuse or a fallback.
var controllerCompilationReuses atomic.Uint64

func reuseControllerCompilation(p project.Project, compilation *ControllerCompilation) (typesys.Index, []diagnostic.Diagnostic, error) {
	controllerCompilationReuses.Add(1)
	// The supplied slice may be shared with a semantic cache; rewrite a copy.
	diagnostics, err := visualforceControllerDiagnostics(p, append([]diagnostic.Diagnostic(nil), compilation.Diagnostics...))
	if err != nil {
		return typesys.Index{}, nil, err
	}
	return compilation.Index, diagnostics, nil
}

func compileControllerProject(p project.Project) (typesys.Index, []diagnostic.Diagnostic, error) {
	objects, err := schema.LoadProject(p)
	if err != nil {
		return typesys.Index{}, nil, err
	}
	controllerCompiles.Add(1)
	index := typesys.Build(p, objects)
	analysis := sema.AnalyzeWithOptions(index, sema.AnalyzeOptions{Diagnostics: true, SuppressPerformanceDiagnostics: true})
	diagnostics, err := visualforceControllerDiagnostics(p, analysis.Diagnostics)
	if err != nil {
		return typesys.Index{}, nil, err
	}
	return index, diagnostics, nil
}

// visualforceControllerDiagnostics rewrites the project's own metadata
// diagnostics into their native controller-compile presentation, in place.
func visualforceControllerDiagnostics(p project.Project, diagnostics []diagnostic.Diagnostic) ([]diagnostic.Diagnostic, error) {
	ownedSources := make(map[string]bool, len(p.ApexFiles))
	for _, path := range p.ApexFiles {
		ownedSources[filepath.Clean(path)] = true
	}
	for i, diag := range diagnostics {
		if ownedSources[filepath.Clean(diag.File)] && (diag.Code == "GLADESEMA006" || diag.Code == "GLADESEMA_QUERY_FIELD" || diag.Code == "GLADESEMA_QUERY_OBJECT" || diag.Code == "GLADESEMA_QUERY_RELATIONSHIP") {
			source, err := p.ReadFile(diag.File)
			if err != nil {
				return nil, err
			}
			diagnostics[i] = sema.VisualforceMetadataDiagnostic(diag, string(source))
		}
	}
	return diagnostics, nil
}

func validateCompiledControllerDeclarations(root *MarkupNode, rejected map[string]bool) error {
	for _, name := range append([]string{strings.TrimSpace(root.Attribute("controller"))}, splitCSV(root.Attribute("extensions"))...) {
		if rejected[strings.ToLower(name)] {
			return fmt.Errorf("Apex class '%s' does not exist", name)
		}
	}
	return nil
}

func visualforceControllerRoot(tree *MarkupNode) *MarkupNode {
	if tree.Namespace == "apex" && tree.Name == "page" {
		return tree
	}
	for _, child := range tree.Children {
		if child.Namespace == "apex" && child.Name == "page" {
			return child
		}
	}
	return nil
}

// Metadata-backed pages compile their controller references even when the
// project contains no Apex classes (authorization and request context missing-controller/extension captures).
// Source-only VM fixtures can supply their controllers at runtime.
func hasVisualforceControllerCompilationContext(p project.Project, path string) bool {
	if len(p.ApexFiles) != 0 {
		return true
	}
	metadata, err := p.Stat(path + "-meta.xml")
	return err == nil && !metadata.IsDir()
}

// Metadata-backed standard controllers require an existing SObject, even if
// their page has no expressions or Apex sources. Render-only fixtures can
// still receive their schema from the runtime. objectNames lists the project's
// objects.
func validateStandardControllerObject(root *MarkupNode, p project.Project, objectNames func() ([]string, error)) error {
	name := strings.TrimSpace(root.Attribute("standardcontroller"))
	if name == "" || root.Attribute("controller") != "" || storage.IsKnownStandardObject(name) {
		return nil
	}
	objects, err := objectNames()
	if err != nil {
		return err
	}
	for _, object := range objects {
		if strings.EqualFold(object, name) || (p.Namespace != "" && strings.EqualFold(object, p.Namespace+"__"+name)) {
			return nil
		}
	}
	return fmt.Errorf("%s does not exist", name)
}

// Diagnostic captures at API 59/67 distinguish controller constructors,
// extension constructors and action methods from ordinary property expressions.
func validateControllerDeclarations(tree *MarkupNode, classes *apexClasses) error {
	if tree.Namespace != "apex" || tree.Name != "page" {
		return nil
	}
	controller := strings.TrimSpace(tree.Attribute("controller"))
	standard := strings.TrimSpace(tree.Attribute("standardcontroller"))
	if controller != "" && standard != "" {
		return fmt.Errorf("A custom and standard controller cannot be referenced in the same page.")
	}
	var candidates []apexast.Declaration
	if controller != "" {
		class, ok := classes.class(strings.ToLower(controller))
		if !ok {
			return fmt.Errorf("Apex class '%s' does not exist", controller)
		}
		if err := visualforceControllerConstructor(class, "", classes); err != nil {
			return err
		}
		candidates = append(candidates, class)
	}
	argument := controller
	if standard != "" {
		argument = "ApexPages.StandardController"
		if strings.TrimSpace(tree.Attribute("recordsetvar")) != "" {
			argument = "ApexPages.StandardSetController"
		}
	}
	var extensions []apexast.Declaration
	for _, name := range splitCSV(tree.Attribute("extensions")) {
		class, ok := classes.class(strings.ToLower(name))
		if !ok {
			return fmt.Errorf("Apex class '%s' does not exist", name)
		}
		if err := visualforceControllerConstructor(class, argument, classes); err != nil {
			return err
		}
		extensions = append(extensions, class)
	}
	candidates = append(extensions, candidates...)
	action := actionMethodName(tree.Attribute("action"))
	if !visualforceControllerMethodName.MatchString(action) || len(candidates) == 0 {
		return nil
	}
	for _, class := range candidates {
		if method, ok := visualforceDeclaredAction(class, action, classes, map[string]bool{}); ok {
			if !visualforceControllerMemberVisible(method) {
				return fmt.Errorf("Method is not visible: [%s].%s()", class.Name, method.Name)
			}
			return nil
		}
	}
	return fmt.Errorf("Unknown method '%s.%s()'", candidates[0].Name, action)
}

func visualforceControllerConstructor(class apexast.Declaration, argument string, classes *apexClasses) error {
	var constructors []apexast.Declaration
	for _, member := range class.Members {
		if member.Kind == apexast.DeclarationConstructor {
			constructors = append(constructors, member)
		}
	}
	if argument != "" && len(constructors) > 1 {
		// Native extension_overload_* controls select the most specific overload
		// before checking access, independently of declaration order.
		if only, ok := onlyStandardControllerConstructor(constructors, argument, classes); ok {
			if !visualforceControllerMemberVisible(only) {
				return fmt.Errorf("Constructor is not visible: [%s]<init>(%s)", class.Name, argument)
			}
			return nil
		}
		selected, ok, err := visualforceOverloadedExtensionConstructor(class, argument, classes)
		if err != nil {
			return err
		}
		if ok {
			if !visualforceControllerModifiersVisible(selected.Modifiers) {
				return fmt.Errorf("Constructor is not visible: [%s]<init>(%s)", class.Name, argument)
			}
			return nil
		}
	} else {
		for _, member := range constructors {
			matches := argument == "" && len(member.Parameters) == 0
			if argument != "" && len(member.Parameters) == 1 {
				matches = visualforceControllerArgumentMatches(argument, member.Parameters[0].Type, classes)
			}
			if !matches {
				continue
			}
			if !visualforceControllerMemberVisible(member) {
				return fmt.Errorf("Constructor is not visible: [%s]<init>(%s)", class.Name, argument)
			}
			return nil
		}
	}
	if argument == "" && len(constructors) == 0 {
		return nil
	}
	if argument != "" {
		argument += " controller"
	}
	return fmt.Errorf("Unknown constructor '%s.%s(%s)'", class.Name, class.Name, argument)
}

// onlyStandardControllerConstructor returns the constructor that declares
// argument, a standard controller, as its one parameter, if the others with one
// parameter declare types a standard controller is never assigned to. That is
// what an extension with several constructors looks like. The answer is the one
// of visualforceOverloadedExtensionConstructor, which needs every class of the
// project for it.
func onlyStandardControllerConstructor(constructors []apexast.Declaration, argument string, classes *apexClasses) (apexast.Declaration, bool) {
	const standard, standardSet = "apexpages.standardcontroller", "apexpages.standardsetcontroller"
	argument = strings.ToLower(argument)
	if argument != standard && argument != standardSet || !classes.sure("apexpages") {
		return apexast.Declaration{}, false
	}
	var found []apexast.Declaration
	for _, constructor := range constructors {
		if len(constructor.Parameters) != 1 {
			continue
		}
		switch typ := strings.ToLower(constructor.Parameters[0].Type); {
		case typ == argument:
			found = append(found, constructor)
		case typ == standard, typ == standardSet, strings.HasPrefix(typ, "list<"):
		default:
			return apexast.Declaration{}, false
		}
	}
	if len(found) != 1 {
		return apexast.Declaration{}, false
	}
	return found[0], true
}

func visualforceOverloadedExtensionConstructor(class apexast.Declaration, argument string, classes *apexClasses) (vm.Method, bool, error) {
	machine := vm.New(nil)
	seen := map[string]bool{}
	for _, declaration := range classes.all() {
		key := strings.ToLower(declaration.Name)
		if seen[key] {
			continue
		}
		seen[key] = true
		metadata := vm.Class{Name: declaration.Name, SuperClass: declaration.SuperClass, Interfaces: declaration.Interfaces}
		for _, member := range declaration.Members {
			if member.Kind != apexast.DeclarationConstructor {
				continue
			}
			constructor := vm.Method{Name: declaration.Name + ".<init>", ClassName: declaration.Name, Modifiers: member.Modifiers, IsConstructor: true}
			for _, parameter := range member.Parameters {
				constructor.Params = append(constructor.Params, vm.Param{Name: parameter.Name, Type: parameter.Type})
			}
			metadata.Constructors = append(metadata.Constructors, constructor)
		}
		if err := machine.RegisterClass(metadata); err != nil {
			return vm.Method{}, false, err
		}
	}
	selected, ok, ambiguous := machine.ResolveVisualforceControllerConstructor(class.Name, []vm.Value{vm.Object(argument)})
	return selected, ok && !ambiguous, nil
}

func visualforceControllerMemberVisible(member apexast.Declaration) bool {
	return visualforceControllerModifiersVisible(member.Modifiers)
}

func visualforceControllerModifiersVisible(modifiers []string) bool {
	for _, modifier := range modifiers {
		if strings.EqualFold(modifier, "public") || strings.EqualFold(modifier, "global") {
			return true
		}
	}
	return false
}

func visualforceControllerArgumentMatches(argument, parameter string, classes *apexClasses) bool {
	if strings.EqualFold(parameter, "Object") {
		return true
	}
	seen := map[string]bool{}
	for argument != "" && !seen[strings.ToLower(argument)] {
		if strings.EqualFold(argument, parameter) {
			return true
		}
		seen[strings.ToLower(argument)] = true
		class, ok := classes.class(strings.ToLower(argument))
		if !ok {
			break
		}
		for _, implemented := range class.Interfaces {
			if strings.EqualFold(implemented, parameter) {
				return true
			}
		}
		argument = class.SuperClass
	}
	return false
}

func visualforceDeclaredAction(class apexast.Declaration, name string, classes *apexClasses, seen map[string]bool) (apexast.Declaration, bool) {
	key := strings.ToLower(class.Name)
	if seen[key] {
		return apexast.Declaration{}, false
	}
	seen[key] = true
	for _, member := range class.Members {
		if member.Kind == apexast.DeclarationMethod && strings.EqualFold(member.Name, name) && len(member.Parameters) == 0 {
			return member, true
		}
	}
	if parent, ok := classes.class(strings.ToLower(class.SuperClass)); ok {
		return visualforceDeclaredAction(parent, name, classes, seen)
	}
	return apexast.Declaration{}, false
}
