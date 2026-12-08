package apextest

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// CheckAnonymousProjectCompilation checks saved units in execution order using
// the same sources for semantic diagnostics and dependency attribution.
func CheckAnonymousProjectCompilation(machine *vm.VM, index typesys.Index, artifacts *typesys.BuildArtifacts, body string, deferDiagnostic func(diagnostic.Diagnostic) bool) error {
	sources := newSourceCache()
	sources.configureNamespaceRemaps(index.Types, index.Triggers)
	sources.expectedDigestLookup = index.SourceDigest
	if err := sources.seedBuildArtifacts(index, artifacts); err != nil {
		return err
	}
	if problem := checkAnonymousDependentClass(index, body, deferDiagnostic, artifacts, sources); problem != nil {
		if problem.Range != nil {
			pos := problem.Range.Start
			return fmt.Errorf("%d:%d %s", pos.Line, pos.Column, problem.Message)
		}
		return errors.New(problem.Message)
	}
	if err := applyAnonymousHistoricalFieldGate(machine, index, artifacts, body, sources); err != nil {
		return err
	}
	return checkAnonymousProjectReferences(index, body, deferDiagnostic, artifacts, sources)
}

// applyAnonymousHistoricalFieldGate checks only the saved-source compile units
// bound by the anonymous body. Trigger errors wait for the matching DML event.
func applyAnonymousHistoricalFieldGate(machine *vm.VM, index typesys.Index, artifacts *typesys.BuildArtifacts, body string, sources *sourceCache) error {
	diagnostics := sema.HistoricalFieldDiagnostics(index, artifacts)
	if len(diagnostics) == 0 {
		return nil
	}
	units := newCompileGateUnits(index)
	byFile := make(map[string][]diagnostic.Diagnostic)
	for _, item := range diagnostics {
		file := filepath.Clean(item.File)
		if item.Severity == diagnostic.Error && len(units.classes[file]) != 0 {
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
	source := "class GladeAnonymousSource { void execute() {\n" + body + "\n} }"
	for _, name := range compileGateReferences("", source, units) {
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
