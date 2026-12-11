package apextest

import (
	"maps"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

// CheckAnonymousDependentClass reports a saved class that an anonymous body
// cannot use because it or one of its dependencies fails to recompile.
// deferDiagnostic, when set, names diagnostics the caller reports only when
// execution reaches the unit; they do not make a class invalid here, so they
// cannot preempt a blocking compile error (same rule as
// CheckAnonymousProjectReferences).
func CheckAnonymousDependentClass(index typesys.Index, source string, deferDiagnostic func(diagnostic.Diagnostic) bool) *diagnostic.Diagnostic {
	return checkAnonymousDependentClass(SemanticAnalysisIndex(index), source, deferDiagnostic, SavedClassValidity{})
}

func checkAnonymousDependentClass(index typesys.Index, body string, deferDiagnostic func(diagnostic.Diagnostic) bool, validity SavedClassValidity) *diagnostic.Diagnostic {
	units := newCompileGateUnits(index)
	references := anonymousCompileReferences(body, units)
	if len(references) == 0 {
		return nil
	}
	sources := newSavedSources(index)
	sources.capturedSource = index.CapturedSource()
	options := savedClassAnalyzeOptions()
	if validity.rawSources != nil {
		maps.Copy(sources.rawFiles, validity.rawSources)
		options.CapturedSource = sources.savedRawSource
	}
	analysis := analyzeAnonymousSavedClasses(index, options)
	if !analysis.HasErrors() {
		return nil
	}
	reached, err := anonymousReachableFiles(units, references, sources)
	if err != nil {
		return nil
	}
	diagnostics := anonymousReachedDiagnostics(reached, analysis.Diagnostics, deferDiagnostic)
	units.order = slices.DeleteFunc(units.order, func(file string) bool { return !reached[file] })
	return anonymousDependentDiagnostic(index, units, references, diagnostics, sources, validity.Invalidations, true)
}

func anonymousCompileReferences(body string, units compileGateUnits) []string {
	if len(compileGateMentions(body, units.fileOf)) == 0 {
		return nil
	}
	wrapped := "class __GladeAnonymousCompile { static void execute() {\n" + body + "\n} }"
	file := apexast.ParseSourceAST("__GladeAnonymousCompile.cls", wrapped)
	for _, node := range file.Nodes {
		if node.Kind == "class_declaration" {
			// The wrapper is a parsing aid and has no project class scope.
			file.Nodes = node.Children
			return compileGateReferencesInAST(file, wrapped, units)
		}
	}
	return nil
}

func anonymousSavedDiagnostics(index typesys.Index, artifacts *typesys.BuildArtifacts) []diagnostic.Diagnostic {
	options := savedClassAnalyzeOptions()
	options.BuildArtifacts = artifacts
	return analyzeAnonymousSavedClasses(SemanticAnalysisIndex(index), options).Diagnostics
}

func analyzeAnonymousSavedClasses(index typesys.Index, options sema.AnalyzeOptions) sema.Result {
	analyzer := sema.NewAnalyzer()
	analyzer.SetNativeCallTokenRanges(true)
	return analyzer.AnalyzeWithOptions(index, options)
}

func anonymousDependentDiagnostic(index typesys.Index, units compileGateUnits, references []string, diagnostics []diagnostic.Diagnostic, sources *sourceCache, invalidations map[string]bool, reportDirectMethod bool) *diagnostic.Diagnostic {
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
	var directProblem *diagnostic.Diagnostic
	for _, reference := range references {
		entry, excluded := gate.excludedType(units, reference)
		if !excluded {
			continue
		}
		direct := strings.EqualFold(entry.Root, reference)
		root, _ := gate.excludedType(units, strings.ToLower(entry.Root))
		problem := &diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADESEMA_DEPENDENT_CLASS",
			Message:  compileGateDependentPrefix + entry.ClassName + " : " + entry.Message,
			File:     root.File,
		}
		var cause diagnostic.Diagnostic
		for _, d := range byFile[root.File] {
			message := d.NativeMessage
			if message == "" {
				message = d.Message
			}
			if message == root.Message {
				cause = d
				problem.Range = cause.Range
				if cause.Code == "GLADESEMA009" {
					problem.NativePosition = cause.NativePosition
				}
				break
			}
		}
		if !direct {
			return problem
		}
		if directProblem != nil {
			continue
		}
		savedSignature := units.types[reference].Namespace == "" &&
			(gate.signatureInvalidations[entry.File] || invalidations[entry.File])
		methodToken := cause.Code == "GLADESEMA009" && cause.HasNativeTokenRange
		if savedSignature || reportDirectMethod && methodToken {
			if methodToken {
				problem.Code = cause.Code
				problem.HasNativeTokenRange = true
			}
			directProblem = problem
		}
	}
	return directProblem
}
