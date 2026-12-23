package apextest

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// CheckAnonymousProjectCompilation checks saved units in execution order using
// the same sources for semantic diagnostics and dependency attribution.
func CheckAnonymousProjectCompilation(machine *vm.VM, index typesys.Index, artifacts *typesys.BuildArtifacts, body string, deferDiagnostic func(diagnostic.Diagnostic) bool) error {
	return checkAnonymousProjectCompilation(machine, index, artifacts, body, deferDiagnostic, func(historicalOnly bool) []diagnostic.Diagnostic {
		if historicalOnly {
			return sema.HistoricalFieldDiagnostics(index, artifacts)
		}
		return anonymousSavedDiagnostics(index, artifacts)
	})
}

func checkAnonymousProjectCompilation(machine *vm.VM, index typesys.Index, artifacts *typesys.BuildArtifacts, body string, deferDiagnostic func(diagnostic.Diagnostic) bool, analyze func(historicalOnly bool) []diagnostic.Diagnostic) error {
	sources := newSourceCache()
	sources.configureNamespaceRemaps(index.Types, index.Triggers)
	sources.expectedDigestLookup = index.SourceDigest
	if err := sources.seedBuildArtifacts(index, artifacts); err != nil {
		return err
	}
	units := newCompileGateUnits(index)
	references := anonymousCompileReferences(body, units)
	if len(references) == 0 {
		if len(index.Triggers) == 0 || !anonymousCanFireTrigger(body, index.Project.SourceAPIVersion) {
			return nil
		}
		return applyAnonymousHistoricalFieldGate(machine, index, units, references, analyze(true), sources)
	}
	historical := withoutUndeclaredPackageErrors(analyze(false))
	diagnostics := historical
	if deferDiagnostic != nil {
		diagnostics = slices.DeleteFunc(slices.Clone(historical), deferDiagnostic)
	}
	if !slices.ContainsFunc(historical, func(d diagnostic.Diagnostic) bool { return d.Severity == diagnostic.Error }) {
		return nil
	}
	if problem := anonymousDependentDiagnostic(index, units, references, diagnostics, sources, nil, false); problem != nil {
		if problem.Range != nil {
			pos := problem.Range.Start
			return fmt.Errorf("%d:%d %s", pos.Line, pos.Column, problem.Message)
		}
		return errors.New(problem.Message)
	}
	reached, err := anonymousReachableFiles(units, references, sources)
	if err != nil {
		return err
	}
	for _, d := range diagnostics {
		if d.Severity == diagnostic.Error && reached[filepath.Clean(strings.TrimSuffix(d.File, "-meta.xml"))] && compileGateMetadataError(d) {
			return anonymousReferenceDiagnostics(index, units, references, reached, diagnostics, nil, sources)
		}
	}
	if err := applyAnonymousHistoricalFieldGate(machine, index, units, references, historical, sources); err != nil {
		return err
	}
	return anonymousReferenceDiagnostics(index, units, references, reached, diagnostics, nil, sources)
}

// A literal, local read or read-only System.debug expression cannot fire a trigger.
// Calls with unknown effects and DML instructions retain trigger validation.
func anonymousCanFireTrigger(body, api string) bool {
	program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
	if err != nil {
		return true
	}
	var readOnly func(ir.Expr) bool
	readOnly = func(e ir.Expr) bool {
		switch e.Kind {
		case ir.ExprLiteral, ir.ExprVariable:
			return true
		case ir.ExprCall:
			return strings.EqualFold(e.Callee, "System.debug") && e.Left == nil && len(e.NamedArgs) == 0 && !slices.ContainsFunc(e.Args, func(a ir.Expr) bool { return !readOnly(a) })
		}
		return false
	}
	for _, stmt := range program.Instructions {
		switch stmt.Op {
		case ir.OpExpr, ir.OpDeclare, ir.OpReturn:
			if !readOnly(stmt.Expr) {
				return true
			}
		default:
			return true
		}
	}
	return false
}

func applyAnonymousHistoricalFieldGate(machine *vm.VM, index typesys.Index, units compileGateUnits, references []string, diagnostics []diagnostic.Diagnostic, sources *sourceCache) error {
	byFile := make(map[string][]diagnostic.Diagnostic)
	for _, item := range diagnostics {
		file := filepath.Clean(item.File)
		if item.Severity == diagnostic.Error && (item.HistoricalQueryField || item.Code == "GLADESEMA_HISTORICAL_FIELD") && len(units.classes[file]) != 0 {
			byFile[file] = append(byFile[file], item)
		}
	}
	if len(byFile) == 0 {
		return nil
	}
	gate := compileGate{
		excludedFiles: make(map[string]bool),
		fileEntry:     make(map[string]int),
		classEntry:    make(map[string]int),
		rootProblems:  make(map[string]string),
	}
	if !gate.exclude(index, units, byFile, sources) {
		return errors.New("unable to resolve historical field diagnostic dependencies")
	}
	for _, name := range references {
		if entry, found := gate.excludedType(units, name); found {
			return errors.New(entry.Message)
		}
	}
	var triggerErrors map[string]error
	for _, trigger := range index.Triggers {
		file := filepath.Clean(trigger.File)
		if entry, found := gate.fileEntry[file]; found {
			if triggerErrors == nil {
				triggerErrors = make(map[string]error)
			}
			triggerErrors[file] = errors.New(gate.excluded[entry].Message)
		}
	}
	machine.SetTriggerSourceErrors(triggerErrors)
	return nil
}
