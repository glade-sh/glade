package apextest

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

// CheckAnonymousProjectReferences checks the saved source files that the
// anonymous request binds to, including their saved dependencies.
func CheckAnonymousProjectReferences(index typesys.Index, body string, deferDiagnostic func(diagnostic.Diagnostic) bool) error {
	sources := newSavedSources(index)
	units := newCompileGateUnits(index)
	references := anonymousCompileReferences(body, units)
	if len(references) == 0 {
		return nil
	}
	analysis := sema.AnalyzeWithOptions(SemanticAnalysisIndex(index), savedClassAnalyzeOptions())
	if !analysis.HasErrors() {
		return nil
	}
	reached, err := anonymousReachableFiles(units, references, sources)
	if err != nil {
		return err
	}
	return anonymousReferenceDiagnostics(index, units, references, reached, analysis.Diagnostics, deferDiagnostic, sources)
}

func anonymousReachableFiles(units compileGateUnits, references []string, sources *sourceCache) (map[string]bool, error) {
	pending := slices.Clone(references)
	reached := make(map[string]bool)
	for len(pending) > 0 {
		name := pending[0]
		pending = pending[1:]
		file := units.fileOf[name]
		if file == "" || reached[file] {
			continue
		}
		reached[file] = true
		source, err := sources.read(file)
		if err != nil {
			return nil, err
		}
		pending = append(pending, compileGateReferences(file, source, units)...)
	}
	return reached, nil
}

func anonymousReferenceDiagnostics(index typesys.Index, units compileGateUnits, references []string, reached map[string]bool, diagnostics []diagnostic.Diagnostic, deferDiagnostic func(diagnostic.Diagnostic) bool, sources *sourceCache) error {
	relevant := anonymousReachedDiagnostics(reached, diagnostics, deferDiagnostic)
	units.order = slices.DeleteFunc(units.order, func(file string) bool { return !reached[file] })
	if problem := anonymousDependentDiagnostic(index, units, references, relevant, sources, nil, false); problem != nil {
		if at := problem.NativePosition; at != nil {
			return fmt.Errorf("%d:%d %s", at.Line, at.Column, problem.Message)
		}
		if problem.Range != nil {
			return fmt.Errorf("%d:%d %s", problem.Range.Start.Line, problem.Range.Start.Column, problem.Message)
		}
		return errors.New(problem.Message)
	}
	for i, d := range relevant {
		if d.SavedCallRange != nil {
			relevant[i].Range = d.SavedCallRange
			relevant[i].SavedCallRange = nil
		}
	}
	return indexCompileError(savedBodyDiagnostics(relevant, sources))
}

// Limit the dependency gate to files that the request actually reaches.
func anonymousReachedDiagnostics(reached map[string]bool, diagnostics []diagnostic.Diagnostic, deferDiagnostic func(diagnostic.Diagnostic) bool) []diagnostic.Diagnostic {
	var relevant []diagnostic.Diagnostic
	for _, d := range withoutUndeclaredPackageErrors(diagnostics) {
		if reached[filepath.Clean(d.File)] && (deferDiagnostic == nil || !deferDiagnostic(d)) {
			relevant = append(relevant, d)
		}
	}
	return relevant
}
