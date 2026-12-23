package apextest

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

// SavedClassValidity tracks the files invalidated in an observed project reload.
type SavedClassValidity struct {
	Invalidations map[string]bool
	index         *typesys.Index
	rawSources    map[string]string
	errors        map[string]bool
	returnErrors  map[savedReturnError]bool
}

type savedReturnError struct {
	file   string
	method diagnostic.SourceMethod
}

func newSavedSources(index typesys.Index) *sourceCache {
	sources := newSourceCache()
	sources.expectedDigestLookup = index.SourceDigest
	sources.configureNamespaceRemaps(index.Types, index.Triggers)
	return sources
}

func (sources *sourceCache) savedRawSource(file string) (string, bool) {
	raw, err := sources.readWithRemaps(file, nil)
	return raw, err == nil
}

func savedClassAnalyzeOptions() sema.AnalyzeOptions {
	return sema.AnalyzeOptions{Diagnostics: true, SuppressPerformanceDiagnostics: true}
}

// CheckAnonymousDependentClass checks the active index, including return-type
// invalidations observed when that index was installed.
func (validity SavedClassValidity) CheckAnonymousDependentClass(index *typesys.Index, request typesys.Index, body string) *diagnostic.Diagnostic {
	if index == nil {
		return nil
	}
	if validity.index != index {
		validity = SavedClassValidity{}
	} else if len(validity.errors) == 0 && slices.Equal(index.OrgShapeFeatures, request.OrgShapeFeatures) {
		return nil
	}
	request.Project.SourceAPIVersion = index.Project.SourceAPIVersion
	return checkAnonymousDependentClass(SemanticAnalysisIndex(request), body, nil, validity)
}

// UpdateSavedClassValidity checks the newly loaded source generation. A
// rejected use of a return value can only invalidate a saved caller if that
// caller previously compiled and the provider's return signature changed.
func UpdateSavedClassValidity(index *typesys.Index, previous SavedClassValidity) SavedClassValidity {
	sources := newSavedSources(*index)
	next := SavedClassValidity{index: index, rawSources: sources.rawFiles}
	options := savedClassAnalyzeOptions()
	options.CapturedSource = sources.savedRawSource
	diagnostics, changedReturns := sema.SavedClassDiagnostics(SemanticAnalysisIndex(*index), previous.index, options)
	diagnostics = withoutUndeclaredPackageErrors(diagnostics)
	if !(diagnostic.Report{Diagnostics: diagnostics}).HasErrors() {
		return next
	}
	units := newCompileGateUnits(*index)
	next.errors = make(map[string]bool)
	next.Invalidations = make(map[string]bool)
	next.returnErrors = make(map[savedReturnError]bool)
	previousTypes := make(map[string]typesys.TypeSymbol)
	if previous.index != nil {
		for _, typ := range previous.index.Types {
			if typ.Namespace == "" && compileGateUnitType(typ) {
				previousTypes[compileGateTypeKey(typ)] = typ
			}
		}
	}
	for _, diag := range diagnostics {
		if diag.Severity != diagnostic.Error {
			continue
		}
		file := filepath.Clean(diag.File)
		next.errors[file] = true
		if len(units.classes[file]) == 0 || compileGateMetadataError(diag) {
			continue
		}
		// Only unnamespaced saved callers have captured direct invalidations.
		callerKey := strings.ToLower(units.classes[file][0])
		if caller := units.types[callerKey]; caller.Namespace != "" || filepath.Clean(caller.File) != file {
			continue
		}
		if units.hasSavedSignatureMismatch(file, diag) {
			next.Invalidations[file] = true
		}
		if diag.ReturnValueMethod.Owner == "" || previous.index == nil {
			continue
		}
		method := diag.ReturnValueMethod
		failure := savedReturnError{file: file, method: method}
		owner := strings.ToLower(method.Owner)
		provider, ok := units.types[owner]
		if !ok || provider.Namespace != "" || filepath.Clean(provider.File) == file {
			continue
		}
		priorDigest, saved := previous.index.SourceDigest(file)
		digest, present := index.SourceDigest(file)
		previousCaller := previousTypes[callerKey]
		if !saved || !present || priorDigest != digest ||
			filepath.Clean(previousCaller.File) != file || previousCaller.EffectiveAPIVersion != units.fileAPIVersions[file] {
			continue
		}
		if previous.returnErrors[failure] || (!previous.errors[file] &&
			previousTypes[owner].File != "" && changedReturns[method]) {
			next.returnErrors[failure] = true
			next.Invalidations[file] = true
		}
	}
	return next
}
