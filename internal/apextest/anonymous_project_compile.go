package apextest

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

// CheckAnonymousProjectReferences checks the saved source files that the
// anonymous block binds to, including their saved dependencies.
func CheckAnonymousProjectReferences(index typesys.Index, body string, deferDiagnostic func(diagnostic.Diagnostic) bool) error {
	sources := newSourceCache()
	sources.expectedDigestLookup = index.SourceDigest
	sources.configureNamespaceRemaps(index.Types, index.Triggers)
	return checkAnonymousProjectReferences(index, body, deferDiagnostic, nil, sources)
}

func checkAnonymousProjectReferences(index typesys.Index, body string, deferDiagnostic func(diagnostic.Diagnostic) bool, artifacts *typesys.BuildArtifacts, sources *sourceCache) error {
	units := newCompileGateUnits(index)
	if len(compileGateMentions(body, units.fileOf)) == 0 {
		return nil
	}
	wrapped := "class __GladeAnonymousCompile { static void execute() {\n" + body + "\n} }"
	pending := compileGateReferences("__GladeAnonymousCompile.cls", wrapped, units)
	if len(pending) == 0 {
		return nil
	}
	analysis := sema.AnalyzeWithOptions(SemanticAnalysisIndex(index), sema.AnalyzeOptions{
		Diagnostics:                    true,
		SuppressPerformanceDiagnostics: true,
		BuildArtifacts:                 artifacts,
	})
	if !analysis.HasErrors() {
		return nil
	}
	pending0 := slices.Clone(pending)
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
			return err
		}
		pending = append(pending, compileGateReferences(file, source, units)...)
	}
	var relevant []diagnostic.Diagnostic
	for _, d := range analysis.Diagnostics {
		if reached[filepath.Clean(d.File)] && (deferDiagnostic == nil || !deferDiagnostic(d)) {
			relevant = append(relevant, d)
		}
	}
	if len(relevant) > 0 {
		if err := anonymousDependentClassError(index, units, relevant, pending0, sources); err != nil {
			return err
		}
	}
	return indexCompileError(relevant)
}

// anonymousDependentClassError reports a directly referenced saved class that
// is invalid only because a class it depends on fails to recompile. Native
// names the referenced class and the chain down to the failing class and
// positions the error on the failing call (R3G3-2). A referenced class with an
// error of its own keeps its own error message.
func anonymousDependentClassError(index typesys.Index, units compileGateUnits, diagnostics []diagnostic.Diagnostic, references []string, sources *sourceCache) error {
	byFile, ok := units.attribute(diagnostics)
	if !ok || len(byFile) == 0 {
		return nil
	}
	gate := compileGate{
		excludedFiles: make(map[string]bool),
		fileEntry:     make(map[string]int),
		classEntry:    make(map[string]int),
		rootProblems:  make(map[string]string),
	}
	if !gate.exclude(index, units, byFile, sources) {
		return nil
	}
	for _, reference := range references {
		entryIndex, excluded := gate.classEntry[reference]
		if !excluded {
			continue
		}
		entry := gate.excluded[entryIndex]
		if strings.EqualFold(entry.Root, entry.ClassName) {
			continue
		}
		rootFile := units.fileOf[strings.ToLower(entry.Root)]
		rootMessage := gate.excluded[gate.classEntry[strings.ToLower(entry.Root)]].Message
		message := compileGateDependentPrefix + entry.ClassName + " : " + entry.Message
		for _, problem := range byFile[rootFile] {
			text := problem.NativeMessage
			if text == "" {
				text = problem.Message
			}
			if text == rootMessage && problem.Range != nil {
				return fmt.Errorf("%d:%d %s", problem.Range.Start.Line, problem.Range.Start.Column, message)
			}
		}
		return errors.New(message)
	}
	return nil
}
