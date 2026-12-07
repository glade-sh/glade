package apextest

import (
	"slices"
	"strings"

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
	sources := newSourceCache()
	sources.expectedDigestLookup = index.SourceDigest
	sources.configureNamespaceRemaps(index.Types, index.Triggers)
	return checkAnonymousDependentClass(index, source, deferDiagnostic, nil, sources)
}

func checkAnonymousDependentClass(index typesys.Index, source string, deferDiagnostic func(diagnostic.Diagnostic) bool, artifacts *typesys.BuildArtifacts, sources *sourceCache) *diagnostic.Diagnostic {
	if len(index.Types) == 0 {
		return nil
	}
	units := newCompileGateUnits(index)
	if len(compileGateMentions(source, units.fileOf)) == 0 {
		return nil
	}
	wrapped := "public class __GladeAnonymousDependent { public static void execute() {\n" + source + "\n} }"
	references := compileGateReferences("__GladeAnonymousDependent.cls", wrapped, units)
	if len(references) == 0 {
		return nil
	}
	// The native dependent-class rows (R5G3-51 transitive) report the root
	// class's failing call at the method token; saved-source diagnostics keep
	// their ordinary range.
	analyzer := sema.NewAnalyzer()
	analyzer.SetNativeCallTokenRanges(true)
	analysis := analyzer.AnalyzeWithOptions(index, sema.AnalyzeOptions{
		Diagnostics: true, SuppressPerformanceDiagnostics: true, BuildArtifacts: artifacts,
	})
	if !analysis.HasErrors() {
		return nil
	}
	diagnostics := analysis.Diagnostics
	if deferDiagnostic != nil {
		diagnostics = slices.DeleteFunc(slices.Clone(diagnostics), deferDiagnostic)
	}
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
		if strings.EqualFold(entry.Root, reference) {
			// A directly referenced invalid class keeps the saved-source diagnostic.
			continue
		}
		rootFile := units.fileOf[strings.ToLower(entry.Root)]
		var rootRange *diagnostic.Range
		for _, problem := range byFile[rootFile] {
			message := problem.NativeMessage
			if message == "" {
				message = problem.Message
			}
			if message == gate.excluded[gate.classEntry[strings.ToLower(entry.Root)]].Message {
				rootRange = problem.Range
				break
			}
		}
		return &diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADESEMA_DEPENDENT_CLASS",
			Message:  compileGateDependentPrefix + entry.ClassName + " : " + entry.Message,
			File:     rootFile,
			Range:    rootRange,
		}
	}
	return nil
}
