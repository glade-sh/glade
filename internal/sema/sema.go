package sema

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// SemanticABI identifies the behavior of semantic diagnostics, inference,
// visibility, and exported types. Any change to those behaviors must bump this
// value so persisted semantic results fail closed.
const SemanticABI = "sema-v116"

// PlatformABI identifies the built-in Salesforce platform model consumed by
// semantic analysis. Changes to built-in signatures, aliases, or visibility
// must bump this value so persisted semantic results fail closed.
const PlatformABI = "salesforce-platform-v92"

type Result struct {
	Project     typesys.ProjectInfo      `json:"project"`
	Summary     Summary                  `json:"summary"`
	Diagnostics []diagnostic.Diagnostic  `json:"diagnostics,omitempty"`
	Types       map[string]TypeReference `json:"types,omitempty"`
	// ReceiverTriviaDiagnostic identifies the captured anonymous parser error
	// whose source position is available to the Tooling and SOAP routes.
	ReceiverTriviaDiagnostic bool `json:"-"`
}

type Summary struct {
	Types       int `json:"types"`
	Triggers    int `json:"triggers"`
	Objects     int `json:"objects"`
	Diagnostics int `json:"diagnostics"`
}

type TypeReference struct {
	Name   string   `json:"name"`
	Kind   TypeKind `json:"kind"`
	Source string   `json:"source,omitempty"`
}

type TypeKind string

const (
	TypeApex     TypeKind = "apex"
	TypeSchema   TypeKind = "schema"
	TypePlatform TypeKind = "platform"
	TypeBuiltin  TypeKind = "builtin"
)

type Analyzer struct {
	trackSavedReturns bool
	// nativeCallTokenRanges moves saved-class "Method does not exist" ranges
	// to the method token (dependent-class reports only).
	nativeCallTokenRanges              bool
	anonymousCommunityCaseDeleteDenied bool
	anonymousConstructorFieldHidden    func(string, string) bool
	anonymousPolicyHiddenFields        map[string][]string
	anonymousEnclosingMethods          map[string][]resolvedMember
	known                              map[string]TypeReference
	namedApexReferenceObjects          bool
	canonicalNames                     *semaCanonicalNames
	namespace                          string
	deps                               map[string]bool
	opaqueDeps                         map[string]bool
	sourceNamespaces                   map[string]bool
	declaredPackages                   []string
	depSourceNamespaces                map[string]bool
	includePerformanceDiagnostics      bool
	queryDeclaredObjects               []schema.Object
	declaredDescribeObjects            func() storage.OrgState
	visualforcePageNames               map[string]bool
	visualforcePagesKnown              bool
	sources                            *semaSources
	// recoveredStatements holds, by file and offset, the statements whose
	// contract problems the recovery of a broken query replaces.
	recoveredStatements map[string]map[int]bool
	// absentNamespaces holds the packages the last diagnostic analysis proved
	// are not installed.
	absentNamespaces map[string]bool
	// hiddenReferences holds, by file, the offsets at which the body checks
	// reported a hidden type. A query bind there has no known type.
	hiddenReferences map[string][]int
	// typeMemberState is the member model the last diagnostic analysis built.
	// A caller that runs a later pass over the same index reads it instead of
	// building another.
	typeMemberState *semaTypeMemberState
}

type AnalyzeOptions struct {
	Diagnostics                    bool
	ExportTypes                    bool
	SuppressPerformanceDiagnostics bool
	PerfCounters                   *PerfCounters
	BuildArtifacts                 *typesys.BuildArtifacts
	// CapturedSource transports request-scoped raw source bytes whose content
	// is already bound into the caller's analysis identity. It is not an
	// independent semantic behavior option. When nonnil, a missing source is
	// authoritative and must not fall back to the live filesystem.
	CapturedSource func(string) (string, bool)
}

// AnalyzeOptionsFingerprint returns a stable identity for every
// behavior-affecting semantic option. PerfCounters is instrumentation,
// BuildArtifacts is part of the caller-supplied content identity, and
// CapturedSource only transports content already bound into that identity.
func AnalyzeOptionsFingerprint(opts AnalyzeOptions) string {
	payload, err := json.Marshal(struct {
		Version                        int  `json:"version"`
		Diagnostics                    bool `json:"diagnostics"`
		ExportTypes                    bool `json:"exportTypes"`
		SuppressPerformanceDiagnostics bool `json:"suppressPerformanceDiagnostics"`
	}{
		Version:                        2,
		Diagnostics:                    opts.Diagnostics,
		ExportTypes:                    opts.ExportTypes,
		SuppressPerformanceDiagnostics: opts.SuppressPerformanceDiagnostics,
	})
	if err != nil {
		panic(fmt.Sprintf("encode semantic options fingerprint: %v", err))
	}
	return fmt.Sprintf("%x", sha256.Sum256(payload))
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		known:          maps.Clone(semaBaseKnownTypes()),
		canonicalNames: newSemaCanonicalNames(semaAnalysisCanonicalNameLimit),
	}
}

func (a *Analyzer) buildDeclaredDescribeObjects() storage.OrgState {
	org := storage.NewOrgState()
	org.Namespace = a.namespace
	org.SetSourceNamespaces(slices.Sorted(maps.Keys(a.sourceNamespaces)))
	org.Metadata.DeclaredPackages = a.declaredPackages
	for _, declared := range a.queryDeclaredObjects {
		org.Objects[declared.Name] = storage.ObjectState{}
	}
	return org
}

var semaBaseKnownTypesCache struct {
	once  sync.Once
	known map[string]TypeReference
}

// semaBaseKnownTypes returns the index-independent known-type table every
// analyzer starts from. Its inputs are fixed for the process, so it is built
// once. Callers must not write to it; NewAnalyzer clones it.
func semaBaseKnownTypes() map[string]TypeReference {
	semaBaseKnownTypesCache.once.Do(func() {
		semaBaseKnownTypesCache.known = buildSemaBaseKnownTypes().known
	})
	return semaBaseKnownTypesCache.known
}

func buildSemaBaseKnownTypes() *Analyzer {
	a := &Analyzer{known: make(map[string]TypeReference)}
	for _, name := range builtinTypes {
		a.addKnown(name, TypeBuiltin, "")
	}
	for _, name := range platformTypes {
		a.addKnown(name, TypePlatform, "")
	}
	for _, name := range vm.CommonSObjectTypeNames() {
		a.addKnown(name, TypePlatform, "")
	}
	for _, name := range storage.KnownStandardObjectNames() {
		a.addKnown(name, TypePlatform, "")
	}
	for _, name := range semaAdditionalStandardSObjectNames() {
		a.addKnown(name, TypePlatform, "")
	}
	standardObjectNames := append(storage.KnownStandardObjectNames(), semaAdditionalStandardSObjectNames()...)
	for _, name := range semaStandardChangeEventNames(standardObjectNames) {
		a.addKnown(name, TypePlatform, "")
	}
	return a
}

func Analyze(index typesys.Index) Result {
	return AnalyzeWithOptions(index, AnalyzeOptions{Diagnostics: true, ExportTypes: true})
}

func AnalyzeWithOptions(index typesys.Index, opts AnalyzeOptions) (result Result) {
	if opts.PerfCounters == nil || !opts.PerfCounters.Enabled {
		return NewAnalyzer().analyzeWithOptions(index, opts, nil)
	}
	recorder := newPerfRecorder(opts.PerfCounters)
	defer recorder.finish()
	platformStarted := recorder.beginPhase()
	analyzer := NewAnalyzer()
	recorder.endPhase(&recorder.counters.PlatformModel, platformStarted)
	return analyzer.analyzeWithOptions(index, opts, &recorder)
}

// SavedClassDiagnostics compares a rejected call's resolved overload with the
// same overload in the previous index when a project is reloaded.
func SavedClassDiagnostics(index typesys.Index, previous *typesys.Index, opts AnalyzeOptions) ([]diagnostic.Diagnostic, map[diagnostic.SourceMethod]bool) {
	a := NewAnalyzer()
	a.trackSavedReturns = true
	diagnostics := a.AnalyzeWithOptions(index, opts).Diagnostics
	if previous == nil || len(diagnostics) == 0 {
		return diagnostics, nil
	}
	before := semaLazyView{index: *previous}
	after := semaLazyView{state: a.typeMemberState, index: index}
	var changed map[diagnostic.SourceMethod]bool
	for _, diag := range diagnostics {
		method := diag.ReturnValueMethod
		if method.Owner == "" {
			continue
		}
		oldType := savedStaticReturnType(before.get(), method)
		newType := savedStaticReturnType(after.get(), method)
		if oldType != "" && newType != "" && !strings.EqualFold(oldType, newType) {
			if changed == nil {
				changed = make(map[diagnostic.SourceMethod]bool)
			}
			changed[method] = true
		}
	}
	return diagnostics, changed
}

func savedStaticReturnType(model *semaTypeMemberView, method diagnostic.SourceMethod) string {
	owner, ok := model.lookup(normalizeName(method.Owner))
	if !ok {
		return ""
	}
	for _, member := range owner.methods[normalizeName(method.Name)] {
		if hasModifier(member.Modifiers, "static") && methodSignatureKey(member) == method.Signature {
			return member.Type
		}
	}
	return ""
}

// SetNativeCallTokenRanges makes saved-class "Method does not exist or
// incorrect signature" diagnostics point at the method token.
func (a *Analyzer) SetNativeCallTokenRanges(on bool) { a.nativeCallTokenRanges = on }

func (a *Analyzer) Analyze(index typesys.Index) (result Result) {
	return a.AnalyzeWithOptions(index, AnalyzeOptions{Diagnostics: true, ExportTypes: true})
}

func (a *Analyzer) AnalyzeWithOptions(index typesys.Index, opts AnalyzeOptions) (result Result) {
	if opts.PerfCounters == nil || !opts.PerfCounters.Enabled {
		return a.analyzeWithOptions(index, opts, nil)
	}
	recorder := newPerfRecorder(opts.PerfCounters)
	defer recorder.finish()
	return a.analyzeWithOptions(index, opts, &recorder)
}

func (a *Analyzer) analyzeWithOptions(index typesys.Index, opts AnalyzeOptions, recorder *perfRecorder) (result Result) {
	return a.analyzeWithOptionsIncremental(index, opts, recorder, nil)
}

// analyzeWithOptionsIncremental is analyzeWithOptions with an optional
// incremental run. A nil run is the plain analysis.
func (a *Analyzer) analyzeWithOptionsIncremental(index typesys.Index, opts AnalyzeOptions, recorder *perfRecorder, incr *incrementalRun) (result Result) {
	if opts.Diagnostics {
		a.declaredDescribeObjects = sync.OnceValue(a.buildDeclaredDescribeObjects)
	}
	return a.analyzeInContext(index, opts, recorder, incr)
}

func (a *Analyzer) analyzeInContext(index typesys.Index, opts AnalyzeOptions, recorder *perfRecorder, incr *incrementalRun) (result Result) {
	a.prepareAnalysisContext(index, opts, recorder)
	if incr != nil && incr.prev != nil {
		a.sources.previousFacts = incr.prev.sourceFacts
	}
	enrichmentStarted := recorder.beginPhase()
	index = prepareProjectIndex(index, a.sources)
	if recorder != nil {
		recorder.endPhase(&recorder.counters.SourceSchemaEnrichment, enrichmentStarted)
	}
	if incr != nil {
		incr.begin(index, a.queryDeclaredObjects)
	}
	result = Result{
		Project: index.Project,
	}
	if opts.Diagnostics {
		result.Diagnostics = a.refineRelationshipSOQLParserDiagnostics(index)
		result.Diagnostics = a.refineRunAsArgumentParserDiagnostics(index, result.Diagnostics)
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			result.Diagnostics = append(result.Diagnostics, diagnostic.Diagnostic{
				Severity: diagnostic.Error,
				Code:     "GLADESEMA000",
				Message:  fmt.Sprintf("internal sema panic: %v", recovered),
			})
			result.Summary.Diagnostics = len(result.Diagnostics)
		}
	}()

	platformStarted := recorder.beginPhase()
	a.prepareAnalysisModel(index)
	if recorder != nil {
		recorder.endPhase(&recorder.counters.PlatformModel, platformStarted)
	}

	if opts.Diagnostics {
		result.Diagnostics = append(result.Diagnostics, sourceAPIVersionDiagnostics(index, a.sources)...)
		result.Diagnostics = append(result.Diagnostics, a.checkTriggers(index)...)
		typeMemberState := buildSemaTypeMemberState(index, recorder, a.sources)
		typeMemberState.anonymousEnclosingMethods = a.anonymousEnclosingMethods
		a.typeMemberState = typeMemberState
		result.Diagnostics = append(result.Diagnostics, a.checkDeclarationContracts(index, typeMemberState)...)
		typeMemberView := typeMemberState.view()
		memberTypes := a.checkMemberTypes(index, typeMemberView)
		result.Diagnostics = append(result.Diagnostics, memberTypes...)
		result.Diagnostics = append(result.Diagnostics, a.checkSourceTypeContracts(index)...)
		result.Diagnostics = append(result.Diagnostics, checkCustomExceptionNames(index, typeMemberView)...)
		result.Diagnostics = append(result.Diagnostics, a.checkMethodParameters(index, typeMemberView)...)
		result.Diagnostics = append(result.Diagnostics, a.checkAnnotations(index)...)
		result.Diagnostics = append(result.Diagnostics, checkAnnotationCatalog(index)...)
		result.Diagnostics = append(result.Diagnostics, checkAnnotationContracts(index, a.sources)...)
		result.Diagnostics = append(result.Diagnostics, checkWebExposureContracts(index)...)
		var bodyDiagnostics []diagnostic.Diagnostic
		if incr != nil {
			bodyDiagnostics = a.checkMethodBodiesIncremental(index, typeMemberView, recorder, incr)
			incr.armLaterPasses(typeMemberState)
		} else {
			bodyDiagnostics = a.checkMethodBodiesWithView(index, typeMemberView, recorder)
		}
		for _, d := range memberTypes {
			// Deployment rejects the missing callback in the declaration
			// before checking the class's method bodies (g2p_fls).
			if d.Code == "GLADESEMA006" && strings.EqualFold(d.NativeMessage, "Invalid type: "+databaseDMLAsyncCallbackType) {
				bodyDiagnostics = slices.DeleteFunc(bodyDiagnostics, func(body diagnostic.Diagnostic) bool {
					return body.File == d.File && body.Severity == diagnostic.Error
				})
			}
		}
		result.Diagnostics = append(result.Diagnostics, bodyDiagnostics...)
		result.Diagnostics = append(result.Diagnostics, a.checkImplicitDefaultConstructors(index, typeMemberView)...)
		result.Diagnostics = append(result.Diagnostics, a.checkTriggerBodiesWithView(index, typeMemberView, recorder)...)
		if !opts.SuppressPerformanceDiagnostics {
			result.Diagnostics = append(result.Diagnostics, a.checkPerformancePatterns(index)...)
		}
		result.Diagnostics = append(result.Diagnostics, a.checkVisibility(index)...)
		result.Diagnostics = append(result.Diagnostics, a.checkManagedPackageAccess(index, typeMemberView)...)
		result.Diagnostics = append(result.Diagnostics, a.checkInheritanceContractsWithView(index, typeMemberView, recorder)...)
		result.Diagnostics = append(result.Diagnostics, a.checkSchemaReferences(index)...)
		queryStarted := recorder.beginPhase()
		a.hiddenReferences = hiddenReferenceOffsets(result.Diagnostics)
		queryDiagnostics := a.checkQuerySemantics(index)
		result.Diagnostics = a.dropRecoveredStatementProblems(result.Diagnostics)
		result.Diagnostics = mergeQueryDiagnostics(index, a.dropAssignmentBesideRejectedQuery(index, result.Diagnostics, queryDiagnostics), queryDiagnostics)
		if recorder != nil {
			recorder.endPhase(&recorder.counters.QuerySemantics, queryStarted)
		}
		result.Diagnostics = mergeReceiverNamedDiagnostics(result.Diagnostics, a.receiverNamedDiagnostics(index, typeMemberView))
		result.Diagnostics = a.settleRunAsArguments(index, result.Diagnostics)
		result.Diagnostics = a.absentTypeDiagnostics(index, typeMemberView, result.Diagnostics)
		result.Diagnostics = nativeLifecycleDiagnostics(index, result.Diagnostics, typeMemberState, a.sources)
		if indexHasSourceBackedDependency(index) {
			result.Diagnostics = downgradeSourceDependencySemanticDiagnostics(index, result.Diagnostics, a, typeMemberView)
		}
		// After the downgrade: only an error that stays hard hides others.
		result.Diagnostics = savedTriggerDiagnostics(index, savedDeclarationDiagnostics(index, a.sources, dropRepeatedMissingMethods(result.Diagnostics)))
		positionedRetirement := func(d diagnostic.Diagnostic) bool {
			return d.Code == retiringClassAPIVersionCode && d.HasNativeTokenRange
		}
		if slices.ContainsFunc(result.Diagnostics, positionedRetirement) && result.HasErrors() {
			failed := make(map[string]bool)
			for _, d := range result.Diagnostics {
				if d.Severity == diagnostic.Error {
					failed[d.File] = true
				}
			}
			result.Diagnostics = slices.DeleteFunc(result.Diagnostics, func(d diagnostic.Diagnostic) bool {
				return positionedRetirement(d) && failed[d.File]
			})
		}
		result.Diagnostics = classFileNameBesideOtherErrors(result.Diagnostics)
	}

	result.Summary = Summary{
		Types:       countProjectTypes(index.Types),
		Triggers:    len(index.Triggers),
		Objects:     len(index.Objects),
		Diagnostics: len(result.Diagnostics),
	}
	if incr != nil {
		incr.finish()
		if incr.snapshot != nil {
			incr.snapshot.sourceFacts = a.sources.facts
		}
	}
	if opts.ExportTypes {
		exportStarted := recorder.beginPhase()
		result.Types = a.exportKnownTypes()
		if recorder != nil {
			recorder.endPhase(&recorder.counters.Export, exportStarted)
		}
	}
	return result
}

func (a *Analyzer) prepareAnalysisContext(index typesys.Index, opts AnalyzeOptions, recorder ...*perfRecorder) {
	a.canonicalNames = newSemaCanonicalNames(semaAnalysisCanonicalNameLimit)
	a.namespace = index.Project.Namespace
	a.deps = make(map[string]bool)
	a.opaqueDeps = make(map[string]bool)
	a.depSourceNamespaces = nil
	a.declaredPackages = index.AllDeclaredPackages()
	a.sourceNamespaces = make(map[string]bool, len(index.SourceNamespaces))
	for _, namespace := range index.SourceNamespaces {
		a.sourceNamespaces[normalizeName(namespace)] = true
	}
	a.includePerformanceDiagnostics = opts.Diagnostics && !opts.SuppressPerformanceDiagnostics
	a.queryDeclaredObjects = append([]schema.Object(nil), index.Objects...)
	a.visualforcePageNames = make(map[string]bool, len(index.VisualforcePageNames))
	for _, name := range index.VisualforcePageNames {
		a.visualforcePageNames[normalizeName(name)] = true
	}
	a.visualforcePagesKnown = index.VisualforcePagesKnown
	var perf *perfRecorder
	if len(recorder) > 0 {
		perf = recorder[0]
	}
	if opts.CapturedSource == nil {
		opts.CapturedSource = index.CapturedSource()
	}
	a.sources = newSemaSourcesWithCaptured(opts.BuildArtifacts, opts.CapturedSource, perf)
	a.typeMemberState = nil
	if perf != nil && opts.BuildArtifacts != nil && opts.BuildArtifacts.Sources != nil {
		stats := opts.BuildArtifacts.Sources.Stats()
		perf.counters.WorkspacePhysicalReads = stats.PhysicalReadAttempts
		perf.counters.WorkspacePhysicalSources = stats.PhysicalSources
		perf.counters.WorkspaceLogicalViews = stats.LogicalViews
		perf.counters.WorkspaceOccurrences = stats.Occurrences
	}
}

func prepareAnalysisIndex(index typesys.Index) typesys.Index {
	return prepareAnalysisIndexWithSources(index, newSemaSources(nil, nil))
}

func prepareAnalysisIndexWithSources(index typesys.Index, sources *semaSources) typesys.Index {
	index = withSourceDiagnosticAPIVersions(index)
	declared := index.Objects
	index = enrichIndexWithProjectReferencedSchemaFieldsWithSources(index, sources)
	index.Objects = semaWithCustomChangeEventObjects(index.Objects, declared)
	index = enrichIndexWithSchemaDerivedObjects(index)
	index = enrichIndexWithOrgShapeFields(index)
	return index
}

func (a *Analyzer) prepareAnalysisModel(index typesys.Index) {
	// Signatures that name ConnectApi (artifact types, hand-built indexes)
	// request its shape before the platform view below is read.
	typesys.NoteIndexSignatures(index)
	for _, object := range index.Objects {
		a.addKnown(object.Name, TypeSchema, "")
	}
	for _, dep := range index.Dependencies {
		if strings.TrimSpace(dep.Namespace) == "" {
			continue
		}
		// An unresolved sfdx alias is a package identifier, not evidence that
		// it is an Apex namespace or that it owns any unqualified type.
		// Loader-produced unresolved aliases carry a dependency diagnostic.
		// Legacy callers can also provide a namespace-only DependencyInfo with
		// status missing and no diagnostic; that is an explicit opaque namespace.
		unresolvedAlias := dep.SourceRoot == "" && (dep.Status == "ambiguous" || (dep.Status == "missing" && len(dep.Diagnostics) != 0))
		if !unresolvedAlias {
			a.deps[normalizeName(dep.Namespace)] = true
			if dep.Status != "loaded" {
				a.opaqueDeps[normalizeName(dep.Namespace)] = true
			}
		}
		if dep.Status == "loaded" {
			a.addKnown(dep.Namespace, TypePlatform, dep.SourceRoot)
		}
		a.noteDependencySourceNamespace(index, dep)
	}
	workspace := make(map[string]TypeReference, len(index.Types))
	addWorkspace := func(name string, kind TypeKind, source string) {
		if name == "" {
			return
		}
		key := normalizeName(name)
		if _, exists := workspace[key]; exists {
			return
		}
		workspace[key] = TypeReference{Name: name, Kind: kind, Source: source}
	}
	for _, typ := range index.Types {
		// A symbol's packaging namespace is positive evidence of an open
		// namespace even without a separate dependency catalog entry.
		if namespace := normalizeName(typ.Namespace); namespace != "" &&
			!strings.EqualFold(namespace, a.namespace) && namespace != "system" && namespace != "schema" {
			a.deps[namespace] = true
		}
		if !typ.Dependency || semaSameNamespaceSourceDependency(index, typ) {
			addWorkspace(typ.Name, TypeApex, typ.File)
		} else if typ.Namespace == "" {
			addWorkspace(typ.Name, TypePlatform, typ.File)
		}
		if typ.Namespace != "" {
			kind := TypeApex
			if typ.Dependency {
				kind = TypePlatform
			}
			addWorkspace(typ.Namespace+"."+typ.Name, kind, typ.File)
		}
		for _, member := range typ.Members {
			if member.Kind == apexast.DeclarationClass || member.Kind == apexast.DeclarationInterface || member.Kind == apexast.DeclarationEnum {
				if !typ.Dependency {
					addWorkspace(member.Name, TypeApex, typ.File)
				}
				if !typ.Dependency || semaSameNamespaceSourceDependency(index, typ) {
					addWorkspace(typ.Name+"."+member.Name, TypeApex, typ.File)
				}
				if typ.Namespace != "" {
					kind := TypeApex
					if typ.Dependency {
						kind = TypePlatform
					}
					addWorkspace(typ.Namespace+"."+typ.Name+"."+member.Name, kind, typ.File)
				}
			}
		}
	}
	for key, ref := range workspace {
		existing, exists := a.known[key]
		if !exists || existing.Kind == TypePlatform {
			a.known[key] = ref
		}
	}
	view, excluded := typesys.StandardPlatformSymbolViewWithExcluded()
	// Gated stub types the view leaves out stay known by qualified name.
	// Their keys are distinct from every view key, so the order is free.
	excluded.Each(func(_ int, namespace, name string, _ apexast.DeclarationKind) {
		if namespace != "" {
			name = namespace + "." + name
		}
		a.addKnown(name, TypePlatform, "<standard-platform>")
	})
	for _, typ := range view {
		name := typ.Name
		if typ.Namespace != "" {
			name = typ.Namespace + "." + typ.Name
		}
		a.addKnown(name, TypePlatform, typ.File)
		for _, member := range typ.Members {
			if member.Kind != apexast.DeclarationClass && member.Kind != apexast.DeclarationInterface && member.Kind != apexast.DeclarationEnum {
				continue
			}
			nested := typ.Name + "." + member.Name
			if typ.Namespace != "" {
				nested = typ.Namespace + "." + nested
			}
			a.addKnown(nested, TypePlatform, typ.File)
		}
	}
}

func countProjectTypes(types []typesys.TypeSymbol) int {
	count := 0
	for _, typ := range types {
		if !typ.Dependency {
			count++
		}
	}
	return count
}

func skipProjectDiagnosticType(typ typesys.TypeSymbol) bool {
	return typ.Dependency || typ.Artifact
}

func indexHasSourceBackedDependency(index typesys.Index) bool {
	for _, dep := range index.Dependencies {
		if dep.Status == "loaded" && dep.SourceRoot != "" && !semaDependencyBackedByArtifact(index, dep.Namespace) {
			return true
		}
	}
	return false
}

func downgradeSourceDependencySemanticDiagnostics(index typesys.Index, diagnostics []diagnostic.Diagnostic, a *Analyzer, model *semaTypeMemberView) []diagnostic.Diagnostic {
	out := append([]diagnostic.Diagnostic(nil), diagnostics...)
	scope := newSourceDependencyScope(index, a)
	var downgraded []int
	for i := range out {
		if out[i].Severity != diagnostic.Error {
			continue
		}
		// A package can only supply a missing custom object in its own namespace.
		if object := out[i].SchemaObject; out[i].Code == "GLADESEMA013" && object != "" && !a.deps[normalizeName(semaNamespaceFromAPIName(object))] {
			continue
		}
		// A file that never names a loaded source dependency, directly or
		// through its supertypes, cannot be made incomplete by that source.
		// A return attributed to a resolved local publisher is also definitive.
		if scope.localToFile(out[i]) || (out[i].Code == "GLADESEMA019" && out[i].IncompatibleMethodOwner != "") {
			continue
		}
		// Same-owner declaration/member collisions must stay hard errors even when
		// source-backed dependencies are loaded (see GLADETYPE001 severity semantics).
		// The captured named-test DTO field rejection is retained as well.
		if out[i].Code == nestedTypeVisibilityCode || out[i].Code == "GLADESEMA031" || out[i].Code == "GLADESEMA032" || out[i].Code == metadataNamespaceFieldDiagnosticCode || semaCrossNamespaceSourceRejection(a, model, out[i]) {
			continue
		}
		// Captured subscriber rows (namespace_subscriber_members) reject a
		// package type the loaded source does not make visible.
		if dependencySourceTypeDiagnosticAuthoritative(index, out[i]) {
			continue
		}
		// A complete source-backed package inventory in the local namespace proves its
		// absent nested types, even when other dependency diagnostics are soft.
		if ref, ok := strings.CutPrefix(out[i].NativeMessage, "Invalid type: "); ok &&
			(out[i].Code == "GLADESEMA002" || out[i].Code == "GLADESEMA004" || out[i].Code == "GLADESEMA006") &&
			(semaCompleteDependencyNestedMiss(a, model, ref) || semaBareSameNamespaceDependencyNestedMiss(index, a, model, ref)) {
			continue
		}
		if ref, ok := strings.CutPrefix(out[i].NativeMessage, "Invalid type: "); ok && !index.Subset &&
			(out[i].Code == "GLADESEMA002" || out[i].Code == "GLADESEMA004" || out[i].Code == absentTypeCode) {
			closed := false
			for _, typ := range index.Types {
				if !typ.Dependency && typ.File == out[i].File && semaClosedSourceTypeMiss(a, model, typ.Name, ref) {
					closed = true
					break
				}
			}
			if closed {
				continue
			}
		}
		if ref, ok := strings.CutPrefix(out[i].NativeMessage, "Variable does not exist: "); ok &&
			(out[i].Code == "GLADESEMA013" || out[i].Code == absentTypeCode) && (semaCompleteDependencyNestedMiss(a, model, ref) || semaForeignDependencyReceiverMiss(index, model, out[i], ref)) {
			continue
		}
		// A loaded source dependency does not make unrelated, closed static
		// receiver inventories incomplete. Named native controls reject both a
		// missing outer and a missing member in this context at APIs 62 and 67.
		// The message holds the whole path when the org names only the member.
		if ref, ok := strings.CutPrefix(out[i].NativeMessage, "Variable does not exist: "); ok {
			if path, whole := strings.CutPrefix(out[i].Message, "Variable does not exist: "); whole {
				ref = path
			}
			if semaClosedSourceStaticReceiverMiss(index, a, model, out[i], ref) {
				continue
			}
		}
		if strings.HasPrefix(out[i].Code, "GLADESEMA") || strings.HasPrefix(out[i].Code, "dependency_") {
			out[i].Severity = diagnostic.Warning
			if out[i].Code == absentTypeCode && diagnostics[i].NativeRow {
				downgraded = append(downgraded, i)
			}
		}
	}
	restoreAbsentTypeFollowOns(out, downgraded)
	return out
}

// restoreAbsentTypeFollowOns keeps an error about the use of a value as hard as
// the absent type it follows from: it stays an error in a file whose every
// "Invalid type" is one, and a warning where a package may supply the type.
func restoreAbsentTypeFollowOns(out []diagnostic.Diagnostic, downgraded []int) {
	proved := make(map[string]bool)
	for _, d := range out {
		if len(downgraded) == 0 || !strings.HasPrefix(d.NativeMessage, "Invalid type: ") {
			continue
		}
		hard, seen := proved[d.File]
		proved[d.File] = d.Severity == diagnostic.Error && (hard || !seen)
	}
	for _, i := range downgraded {
		if proved[out[i].File] {
			out[i].Severity = diagnostic.Error
		}
	}
}

func semaClosedSourceStaticReceiverMiss(index typesys.Index, a *Analyzer, model *semaTypeMemberView, d diagnostic.Diagnostic, reference string) bool {
	if index.Subset || (d.Code != "GLADESEMA013" && d.Code != "GLADESEMA021" && d.Code != absentTypeCode) {
		return false
	}
	root, member, qualified := strings.Cut(reference, ".")
	if !qualified || root == "" || member == "" || strings.Contains(member, ".") {
		return false
	}
	for _, typ := range index.Types {
		if typ.Dependency || typ.File != d.File {
			continue
		}
		if d.Code != "GLADESEMA021" && a.qualifiedTypeMissRejected(typ.Name, reference, model, false) {
			return true
		}
		if d.Code == "GLADESEMA021" && d.NativeMessage == d.Message || d.Code == "GLADESEMA013" && !d.HasNativeTokenRange {
			continue
		}
		owner, known := model.lookupName(root)
		if !known || owner.platform || owner.dependency || !model.state.base.completeSourceNestedTypes[normalizeName(owner.name)] || !semaSourceTypeInCallingScope(model, typ.Name, owner) {
			continue
		}
		nested := model.hasName(reference)
		_, field := semaResolveFieldPath(model, owner.name, member)
		if !nested && !field {
			return true
		}
	}
	return false
}

func semaForeignDependencyReceiverMiss(index typesys.Index, model *semaTypeMemberView, d diagnostic.Diagnostic, reference string) bool {
	root, _, _ := strings.Cut(reference, ".")
	members, known := model.lookupName(root)
	if !known || !members.dependency || !members.receiverDependencySource {
		return false
	}
	for _, typ := range index.Types {
		if !typ.Dependency && typ.File == d.File && !semaDependencyAliasVisible(model, typ.Name, reference, members) {
			return true
		}
	}
	return false
}

// A nested declaration does not create a bare top-level type in a sibling
// class. Only a complete index and a same-namespace source declaration prove
// this local spelling boundary (namespace_same_dependency_visibility 12,15).
func semaBareSameNamespaceDependencyNestedMiss(index typesys.Index, a *Analyzer, model *semaTypeMemberView, reference string) bool {
	if index.Subset || reference == "" || strings.Contains(reference, ".") || a.hasKnown(reference) {
		return false
	}
	if model.hasName(reference) {
		return false
	}
	for _, typ := range index.Types {
		if typ.NestingDepth > 0 && semaSameNamespaceSourceDependency(index, typ) && strings.EqualFold(shortNestedTypeName(typ.Name), reference) {
			return true
		}
	}
	return false
}

// A closed source namespace cannot borrow another namespace's type suffix.
// Native: testdata/namespace_cross_owner/org.tsv subscriber and owner rows.
func semaCrossNamespaceSourceRejection(a *Analyzer, model *semaTypeMemberView, d diagnostic.Diagnostic) bool {
	if d.Code != "GLADESEMA002" && d.Code != "GLADESEMA004" && d.Code != "GLADESEMA006" {
		return false
	}
	ref, ok := strings.CutPrefix(d.NativeMessage, "Invalid type: ")
	if !ok {
		return false
	}
	return semaCrossNamespaceSourceMismatch(a, model, "", ref)
}

func semaCrossNamespaceSourceMismatch(a *Analyzer, model *semaTypeMemberView, owner, ref string) bool {
	root, suffix, qualified := strings.Cut(ref, ".")
	if !qualified || !semaQualifierNamesProjectSource(a, root) || a.opaqueDeps[normalizeName(root)] {
		return false
	}
	if exact, found := model.lookupName(ref); found && !exact.platform && !exact.dependency && semaSourceMemberMatchesQualifier(a, model, owner, root, exact) {
		return false
	}
	members, found := model.lookupName(suffix)
	return found && !members.platform && !members.dependency && !semaSourceMemberMatchesQualifier(a, model, owner, root, members)
}

func enrichIndexWithSchemaDerivedObjects(index typesys.Index) typesys.Index {
	if len(index.Objects) == 0 {
		return index
	}
	index.Objects = schema.WithGeneratedHistoryObjects(index.Objects)
	out := make([]schema.Object, 0, len(index.Objects)*2)
	seen := make(map[string]bool, len(index.Objects)*2)
	for _, object := range index.Objects {
		object = semaEnrichSchemaObject(object)
		out = append(out, object)
		seen[normalizeName(object.Name)] = true
		if shareObject, ok := semaShareObjectForSchemaObject(object); ok && !seen[normalizeName(shareObject.Name)] {
			out = append(out, shareObject)
			seen[normalizeName(shareObject.Name)] = true
		}
	}
	index.Objects = out
	return index
}

func semaEnrichSchemaObject(object schema.Object) schema.Object {
	// object.Fields is shared with the caller's index. semaMergeSchemaField
	// rewrites entries in place and appends into spare capacity, so merge into
	// a private copy.
	if strings.HasSuffix(normalizeName(object.Name), "__mdt") ||
		strings.EqualFold(object.CustomSettingsType, "Hierarchy") ||
		hasQuerySchemaField(object.Fields, "RecordTypeId") || len(object.RecordTypes) > 0 {
		object.Fields = append(make([]schema.Field, 0, len(object.Fields)+8), object.Fields...)
	}
	if strings.HasSuffix(normalizeName(object.Name), "__mdt") {
		notGroupable := false
		for _, field := range []schema.Field{
			{Name: "DeveloperName", Type: "Text"},
			{Name: "MasterLabel", Type: "Text"},
			{Name: "Label", Type: "Text"},
			{Name: "NamespacePrefix", Type: "Text"},
			{Name: "QualifiedApiName", Type: "Text"},
			// Native describes Language as a picklist filterable and sortable
			// but not groupable; the schema field model has no grouping flag.
			{Name: "Language", Type: "Picklist", Groupable: &notGroupable},
		} {
			object.Fields = semaMergeSchemaField(object.Fields, field)
		}
	}
	if strings.EqualFold(object.CustomSettingsType, "Hierarchy") {
		object.Fields = semaMergeSchemaField(object.Fields, schema.Field{
			Name:             "SetupOwnerId",
			Type:             "Lookup",
			ReferenceTo:      []string{"Organization", "Profile", "User"},
			RelationshipName: "SetupOwner",
		})
	}
	if hasQuerySchemaField(object.Fields, "RecordTypeId") || len(object.RecordTypes) > 0 {
		object.Fields = semaMergeSchemaField(object.Fields, schema.Field{
			Name:             "RecordTypeId",
			Type:             "Lookup",
			ReferenceTo:      []string{"RecordType"},
			RelationshipName: "RecordType",
		})
	}
	return object
}

func semaShareObjectForSchemaObject(object schema.Object) (schema.Object, bool) {
	name := object.GeneratedShareName()
	if name == "" {
		return schema.Object{}, false
	}
	return schema.Object{
		Name:         name,
		Label:        object.Label + " Share",
		SharingModel: "ReadWrite",
		Fields: []schema.Field{
			{Name: "ParentId", Type: "Lookup", ReferenceTo: []string{object.Name}, RelationshipName: "Parent"},
			{Name: "UserOrGroupId", Type: "Lookup", ReferenceTo: []string{"User", "Group"}, RelationshipName: "UserOrGroup"},
			{Name: "AccessLevel", Type: "Picklist"},
			{Name: "RowCause", Type: "Picklist"},
		},
	}, true
}

func semaAppendSchemaFieldIfMissing(fields []schema.Field, field schema.Field) []schema.Field {
	for _, existing := range fields {
		if strings.EqualFold(existing.Name, field.Name) {
			return fields
		}
	}
	return append(fields, field)
}

func semaMergeSchemaField(fields []schema.Field, field schema.Field) []schema.Field {
	for i, existing := range fields {
		if !strings.EqualFold(existing.Name, field.Name) {
			continue
		}
		if fields[i].Type == "" {
			fields[i].Type = field.Type
		}
		if len(field.ReferenceTo) > 0 {
			fields[i].ReferenceTo = append([]string(nil), field.ReferenceTo...)
		}
		if field.RelationshipName != "" {
			fields[i].RelationshipName = field.RelationshipName
		}
		return fields
	}
	return append(fields, field)
}

func semaTypeKey(namespace, name string) string {
	if namespace == "" {
		return normalizeName(name)
	}
	return normalizeName(namespace + "." + name)
}

// DeploymentDiagnostics returns the messages of the selected deployment. The
// API 19 warning is emitted only when the compilation succeeds.
func (r Result) DeploymentDiagnostics() []diagnostic.Diagnostic {
	if !r.HasErrors() {
		return r.Diagnostics
	}
	return slices.DeleteFunc(slices.Clone(r.Diagnostics), func(d diagnostic.Diagnostic) bool {
		return d.Code == retiringClassAPIVersionCode
	})
}

func (r Result) HasErrors() bool {
	for _, diag := range r.Diagnostics {
		if diag.Severity == diagnostic.Error {
			return true
		}
	}
	return false
}

func annotationDiagnostic(file string, rng diagnostic.Range, detail string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{
		Severity: diagnostic.Error,
		Code:     "GLADESEMA026",
		Message:  "invalid annotation usage: " + detail,
		File:     file,
		Range:    &rng,
	}
}

var managedPackageReferencePatterns sync.Map

func managedPackageReferencePattern(namespace string) *regexp.Regexp {
	if cached, ok := managedPackageReferencePatterns.Load(namespace); ok {
		return cached.(*regexp.Regexp)
	}
	pattern := regexp.MustCompile(`\b` + regexp.QuoteMeta(namespace) + `\.([A-Za-z_][A-Za-z0-9_]*(?:\.[A-Za-z_][A-Za-z0-9_]*)?)`)
	actual, _ := managedPackageReferencePatterns.LoadOrStore(namespace, pattern)
	return actual.(*regexp.Regexp)
}

func findManagedPackageType(types []typesys.TypeSymbol, name string) (typesys.TypeSymbol, bool) {
	for _, typ := range types {
		if strings.EqualFold(typ.Name, name) {
			return typ, true
		}
	}
	for _, typ := range types {
		if strings.HasPrefix(strings.ToLower(name), strings.ToLower(typ.Name)+".") {
			return typ, true
		}
	}
	return typesys.TypeSymbol{}, false
}

func findManagedPackageMember(typ typesys.TypeSymbol, name string) (typesys.MemberSymbol, bool) {
	for _, member := range typ.Members {
		if strings.EqualFold(member.Name, name) {
			return member, true
		}
	}
	return typesys.MemberSymbol{}, false
}

func hasInheritedMethodSignature(model *semaTypeMemberView, typ typesys.TypeSymbol, member typesys.MemberSymbol) bool {
	if isObjectOverrideSignature(member) {
		return true
	}
	if hasPlatformInheritedMethodSignature(typ, member) {
		return true
	}
	members := model.get(normalizeName(typ.Name))
	superClass := typ.SuperClass
	interfaces := typ.Interfaces
	if members.name != "" {
		superClass = members.superClass
		interfaces = members.interfaces
	}
	for _, candidate := range resolveMemberMethods(model, superClass, member.Name) {
		if sameSemaSignature(candidate.member, member) {
			return true
		}
	}
	for _, iface := range interfaces {
		for _, candidate := range resolveMemberMethods(model, iface, member.Name) {
			if sameSemaSignature(candidate.member, member) {
				return true
			}
		}
	}
	return false
}

func hasPlatformInheritedMethodSignature(typ typesys.TypeSymbol, member typesys.MemberSymbol) bool {
	superClass := normalizeName(typ.SuperClass)
	name := normalizeName(member.Name)
	switch superClass {
	case "exception":
		return len(member.Parameters) == 0 &&
			(name == "getmessage" || name == "getstacktracestring") &&
			sameSemaSignatureType(member.Type, "String") &&
			(hasModifier(member.Modifiers, "public") || hasModifier(member.Modifiers, "global"))
	case "visualeditor.dynamicpicklist":
		return len(member.Parameters) == 0 && (name == "getdefaultvalue" || name == "getvalues")
	case "metadata.deploycallbackcontext":
		return len(member.Parameters) == 0 && name == "getcallbackjobid"
	default:
		return false
	}
}

func isObjectOverrideSignature(member typesys.MemberSymbol) bool {
	if len(member.Parameters) != 0 {
		return false
	}
	switch normalizeName(member.Name) {
	case "tostring":
		return sameSemaSignatureType(member.Type, "String")
	case "hashcode":
		return sameSemaSignatureType(member.Type, "Integer")
	default:
		return false
	}
}

type methodRequirement struct {
	owner      string
	sourceKind string
	member     typesys.MemberSymbol
}

func requiredMethodSignatures(model *semaTypeMemberView, typ typesys.TypeSymbol) []methodRequirement {
	var out []methodRequirement
	seen := make(map[string]bool)
	members := model.get(normalizeName(typ.Name))
	interfaces := typ.Interfaces
	superClass := typ.SuperClass
	if members.name != "" {
		interfaces = members.interfaces
		superClass = members.superClass
	}
	for _, iface := range interfaces {
		out = append(out, collectRequiredMethods(model, iface, "interface", seen)...)
	}
	visited := map[string]bool{normalizeName(typ.Name): true}
	for current := superClass; current != ""; {
		// A class that extends itself, directly or through other classes, must
		// not loop forever. The cycle is diagnosed elsewhere.
		if visited[normalizeName(current)] {
			break
		}
		visited[normalizeName(current)] = true
		members, ok := model.lookup(normalizeName(current))
		if !ok {
			break
		}
		for _, overloads := range orderedMethodFamilies(members.methods) {
			for _, method := range overloads {
				if hasModifier(method.Modifiers, "abstract") {
					key := methodSignatureKey(method)
					if !seen[key] {
						seen[key] = true
						out = append(out, methodRequirement{owner: members.name, sourceKind: "abstract", member: method})
					}
				}
			}
		}
		for _, iface := range members.interfaces {
			out = append(out, collectRequiredMethods(model, iface, "interface", seen)...)
		}
		current = members.superClass
	}
	return out
}

func collectRequiredMethods(model *semaTypeMemberView, typeName, sourceKind string, seen map[string]bool) []methodRequirement {
	// An interface list that reaches itself, as in "class X implements X",
	// must not recurse until the stack overflows. The NUL prefix keeps the
	// visit marker apart from method signature keys.
	visitKey := "\x00visit/" + sourceKind + "/" + normalizeName(typeName)
	if seen[visitKey] {
		return nil
	}
	seen[visitKey] = true
	members, _, ok := semaLookupTypeMembers(model, typeName)
	if !ok {
		return nil
	}
	var out []methodRequirement
	if semaDatabaseBatchableInterface(typeName) {
		return nil
	}
	for _, overloads := range orderedMethodFamilies(members.methods) {
		for _, method := range overloads {
			method = semaInstantiateInterfaceMethod(method, typeName)
			if semaImplicitObjectInterfaceMethod(method) {
				continue
			}
			key := methodSignatureKey(method)
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, methodRequirement{owner: members.name, sourceKind: sourceKind, member: method})
		}
	}
	for _, iface := range members.interfaces {
		out = append(out, collectRequiredMethods(model, iface, sourceKind, seen)...)
	}
	return out
}

func semaImplicitObjectInterfaceMethod(method typesys.MemberSymbol) bool {
	switch normalizeName(method.Name) {
	case "clone":
		return len(method.Parameters) == 0 && strings.EqualFold(method.Type, "Object")
	case "hashcode":
		return len(method.Parameters) == 0 && strings.EqualFold(method.Type, "Integer")
	case "tostring":
		return len(method.Parameters) == 0 && strings.EqualFold(method.Type, "String")
	case "equals":
		return len(method.Parameters) == 1 && strings.EqualFold(method.Parameters[0].Type, "Object") && strings.EqualFold(method.Type, "Boolean")
	default:
		return false
	}
}

func hasConcreteMethodSignature(model *semaTypeMemberView, typeName string, required typesys.MemberSymbol, requirePublic bool) bool {
	seen := make(map[string]bool)
	for current := typeName; current != "" && !seen[normalizeName(current)]; {
		key := normalizeName(current)
		seen[key] = true
		members, ok := model.lookup(key)
		if !ok {
			return false
		}
		for _, method := range members.methods[normalizeName(required.Name)] {
			method = semaNormalizeMemberTypes(model, members.name, semaCloneMemberSymbol(method))
			normalizedRequired := semaNormalizeMemberTypes(model, typeName, semaCloneMemberSymbol(required))
			if semaQualifiedSignatureConflict(model, method, normalizedRequired) {
				continue
			}
			if (sameSemaSignature(method, normalizedRequired) || semaOverrideCompatibleSignature(method, normalizedRequired, model)) &&
				semaInterfaceReturnCompatible(method, normalizedRequired, model) &&
				!hasModifier(method.Modifiers, "abstract") &&
				(!requirePublic || hasModifier(method.Modifiers, "public") || hasModifier(method.Modifiers, "global")) {
				return true
			}
		}
		current = members.superClass
	}
	return false
}

// Type-system C007/C008: distinct qualified leaf identities cannot implement the
// same interface requirement, including when nested in collection arguments.
// Keep the existing compatibility rules for aliases and genuine subtypes.
func semaQualifiedSignatureConflict(model *semaTypeMemberView, method, required typesys.MemberSymbol) bool {
	if len(method.Parameters) != len(required.Parameters) {
		return false
	}
	for i, param := range method.Parameters {
		if semaDistinctQualifiedSignatureTypes(model, param.Type, required.Parameters[i].Type) {
			return true
		}
	}
	return false
}

func semaDistinctQualifiedSignatureTypes(model *semaTypeMemberView, left, right string) bool {
	left = semaCanonicalPlatformAlias(left)
	right = semaCanonicalPlatformAlias(right)
	leftBase, leftArgs := semaGenericBaseAndArgs(left)
	rightBase, rightArgs := semaGenericBaseAndArgs(right)
	if strings.Contains(leftBase, ".") && strings.Contains(rightBase, ".") &&
		!strings.EqualFold(leftBase, rightBase) &&
		strings.EqualFold(shortNestedTypeName(leftBase), shortNestedTypeName(rightBase)) {
		leftType, _, leftOK := semaLookupTypeMembers(model, leftBase)
		rightType, _, rightOK := semaLookupTypeMembers(model, rightBase)
		if leftOK && rightOK && !strings.EqualFold(leftType.name, rightType.name) &&
			!semaIsSubclass(model, leftType.name, rightType.name) && !semaIsSubclass(model, rightType.name, leftType.name) {
			return true
		}
	}
	if len(leftArgs) == len(rightArgs) {
		for i := range leftArgs {
			if semaDistinctQualifiedSignatureTypes(model, leftArgs[i], rightArgs[i]) {
				return true
			}
		}
	}
	return false
}

func semaInstantiateInterfaceMethod(method typesys.MemberSymbol, interfaceType string) typesys.MemberSymbol {
	base, args := semaGenericBaseAndArgs(interfaceType)
	if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
		return method
	}
	argument := strings.TrimSpace(args[0])
	switch normalizeName(base) {
	case "iterator", "system.iterator":
		if strings.EqualFold(method.Name, "next") {
			method.Type = argument
		}
	case "iterable", "system.iterable":
		if strings.EqualFold(method.Name, "iterator") {
			method.Type = "Iterator<" + argument + ">"
		}
	case "database.batchable", "batchable":
		switch strings.ToLower(method.Name) {
		case "start":
			if strings.EqualFold(method.Type, "Iterable") {
				method.Type = "Iterable<" + argument + ">"
			}
		case "execute":
			if len(method.Parameters) == 2 && strings.EqualFold(method.Parameters[1].Type, "List<Object>") {
				method.Parameters[1].Type = "List<" + argument + ">"
			}
		}
	}
	return method
}

func semaDatabaseBatchableInterface(typeName string) bool {
	base, _ := semaGenericBaseAndArgs(typeName)
	return strings.EqualFold(base, "Database.Batchable") || strings.EqualFold(base, "Batchable")
}

func semaProjectTypeShadowsPlatform(model *semaTypeMemberView, receiverType string) bool {
	if model == nil || model.state == nil || model.state.base == nil || strings.Contains(strings.TrimSpace(receiverType), ".") || !semaKnownPlatformTypeReceiver(receiverType) {
		return false
	}
	members, ok := model.state.base.members[normalizeName(receiverType)]
	return ok && !members.dependency && !members.sobject && members.nestingDepth == 0
}

func semaInterfaceReturnCompatible(method, required typesys.MemberSymbol, model *semaTypeMemberView) bool {
	requiredType := strings.TrimSpace(required.Type)
	methodType := strings.TrimSpace(method.Type)
	if requiredType == "" {
		return true
	}
	if methodType == "" {
		methodType = "void"
	}
	if strings.EqualFold(requiredType, "void") || strings.EqualFold(methodType, "void") {
		return strings.EqualFold(requiredType, methodType)
	}
	if strings.EqualFold(required.Name, "start") &&
		len(required.Parameters) == 1 &&
		strings.EqualFold(required.Parameters[0].Type, "Database.BatchableContext") &&
		strings.EqualFold(methodType, "Database.QueryLocator") {
		return true
	}
	return semaAssignableToType(requiredType, methodType, model)
}

func semaOverrideCompatibleSignature(method, required typesys.MemberSymbol, model *semaTypeMemberView) bool {
	if !strings.EqualFold(method.Name, required.Name) || len(method.Parameters) != len(required.Parameters) {
		return false
	}
	for i := range method.Parameters {
		if !semaAssignableToType(required.Parameters[i].Type, method.Parameters[i].Type, model) &&
			!semaAssignableToType(method.Parameters[i].Type, required.Parameters[i].Type, model) {
			return false
		}
	}
	return true
}

func sameSemaSignature(left, right typesys.MemberSymbol) bool {
	if !strings.EqualFold(left.Name, right.Name) || len(left.Parameters) != len(right.Parameters) {
		return false
	}
	for i := range left.Parameters {
		if !sameSemaSignatureType(left.Parameters[i].Type, right.Parameters[i].Type) {
			return false
		}
	}
	return true
}

func sameSemaSignatureType(left, right string) bool {
	if strings.EqualFold(left, right) {
		return true
	}
	leftBase, leftArgs := semaGenericBaseAndArgs(left)
	rightBase, rightArgs := semaGenericBaseAndArgs(right)
	if len(leftArgs) > 0 || len(rightArgs) > 0 {
		if !sameSemaSignatureType(leftBase, rightBase) || len(leftArgs) != len(rightArgs) {
			return false
		}
		for i := range leftArgs {
			if !sameSemaSignatureType(leftArgs[i], rightArgs[i]) {
				return false
			}
		}
		return true
	}
	return strings.EqualFold(shortNestedTypeName(left), shortNestedTypeName(right))
}

func methodSignatureKey(member typesys.MemberSymbol) string {
	parts := make([]string, 0, len(member.Parameters)+1)
	parts = append(parts, normalizeName(member.Name))
	for _, param := range member.Parameters {
		parts = append(parts, normalizeName(param.Type))
	}
	return strings.Join(parts, "/")
}

func orderedMethodFamilies(methods map[string][]typesys.MemberSymbol) [][]typesys.MemberSymbol {
	families := make([][]typesys.MemberSymbol, 0, len(methods))
	for _, overloads := range methods {
		if len(overloads) > 0 {
			families = append(families, overloads)
		}
	}
	sort.Slice(families, func(i, j int) bool {
		return methodSignatureKey(families[i][0]) < methodSignatureKey(families[j][0])
	})
	return families
}

func collectClassicForLocals(body string) []semaLocal {
	var out []semaLocal
	for _, match := range semaForHeaderSubmatches(body) {
		open := match[1] - 1
		header, headerStart, ok := semaBalancedUntil(body, open, '(', ')')
		if !ok {
			continue
		}
		firstSemi := semaTopLevelByte(header, ';')
		if firstSemi < 0 {
			continue
		}
		init := strings.TrimSpace(header[:firstSemi])
		if init == "" {
			continue
		}
		typeName, rest, ok := splitSemaLeadingType(init)
		if !ok || isSemaKeyword(typeName) {
			continue
		}
		scopeEnd := len(body)
		if closeParen := headerStart + len(header); closeParen < len(body) {
			_, scopeEnd = statementOrBlockBoundsAfter(body, closeParen+1)
		}
		for _, part := range splitTopLevelSemaList(rest) {
			name := semaDeclaratorName(part)
			if name == "" {
				continue
			}
			localStart := strings.Index(body[headerStart:headerStart+firstSemi], name)
			if localStart >= 0 {
				localStart += headerStart
			} else {
				localStart = headerStart
			}
			out = append(out, semaLocal{name: name, typeName: typeName, start: localStart + len(name), scopeStart: open, scopeEnd: scopeEnd})
		}
	}
	return out
}

func (a *Analyzer) collectAdditionalSemaLocalDecls(typ typesys.TypeSymbol, member typesys.MemberSymbol, body string, bodyOffset int, source string, scopes *semaScopeModel, model *semaTypeMemberView, match []int) []diagnostic.Diagnostic {
	typeName := strings.TrimSpace(body[match[2]:match[3]])
	if isSemaKeyword(typeName) {
		return nil
	}
	if semaLocalDeclLooksLikeSOQLClause(typeName, "") && !a.hasKnownAtVersion(resolveNestedTypeReference(model, typ.Name, typeName), typ.EffectiveAPIVersion) {
		return nil
	}
	if match[1] <= 0 || body[match[1]-1] == ';' {
		return nil
	}
	statementStart := match[1]
	if statementStart > 0 && body[statementStart-1] == ',' {
		statementStart--
	}
	end := semaStatementEnd(body, statementStart)
	if end <= statementStart || end > len(body) {
		return nil
	}
	scopeStart, scopeEnd := scopes.blockBoundsAt(body, match[2])
	var diagnostics []diagnostic.Diagnostic
	segment := body[statementStart:end]
	depth := 0
	// angle counts open generic brackets. A `>` comparison or `=>` arrow with
	// no open generic must not close a parenthesis, or the commas of a later
	// constructor argument list read as additional declarators.
	angle := 0
	for i := 0; i < len(segment); i++ {
		switch segment[i] {
		case '\'':
			i = skipSemaString(segment, i)
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		case '<':
			if i > 0 && isIdentifierByte(segment[i-1]) && i+1 < len(segment) && segment[i+1] != '=' {
				angle++
			}
		case '>':
			if i > 0 && segment[i-1] == '=' {
				continue
			}
			if angle > 0 {
				angle--
			}
		case ',':
			if depth != 0 || angle != 0 {
				continue
			}
			j := i + 1
			for j < len(segment) && isWhitespace(segment[j]) {
				j++
			}
			nameStart := j
			if j >= len(segment) || !((segment[j] >= 'A' && segment[j] <= 'Z') || (segment[j] >= 'a' && segment[j] <= 'z') || segment[j] == '_') {
				continue
			}
			j++
			for j < len(segment) && isIdentifierByte(segment[j]) {
				j++
			}
			name := segment[nameStart:j]
			for j < len(segment) && isWhitespace(segment[j]) {
				j++
			}
			if j+1 < len(segment) && segment[j] == '=' && segment[j+1] == '=' {
				continue
			}
			if j < len(segment) && segment[j] != '=' && segment[j] != ',' && segment[j] != ';' {
				continue
			}
			visibleStart := semaLocalVisibleStart(body, statementStart+j, statementStart+j)
			diagnostics = append(diagnostics, scopes.declareLocal(typ, member, name, resolveNestedTypeReference(model, typ.Name, typeName), visibleStart, scopeStart, scopeEnd, bodyOffset, source, nameStart, j)...)
		}
	}
	return diagnostics
}

func semaEnhancedForBodySearchStart(body string, start, fallback int) int {
	open := -1
	for i := start; i < len(body); i++ {
		switch body[i] {
		case '/':
			if end, ok := skipSemaComment(body, i); ok {
				i = end
			}
		case '\'':
			i = skipSemaString(body, i)
		case '(':
			open = i
			i = len(body)
		}
	}
	if open < 0 {
		return fallback
	}
	depth := 0
	for i := open; i < len(body); i++ {
		switch body[i] {
		case '/':
			if end, ok := skipSemaComment(body, i); ok {
				i = end
			}
		case '\'':
			i = skipSemaString(body, i)
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
			if depth == 0 {
				return i + 1
			}
		}
	}
	return fallback
}

func (a *Analyzer) collectSemaLocalDecl(typ typesys.TypeSymbol, member typesys.MemberSymbol, body string, bodyOffset int, source string, scopes *semaScopeModel, model *semaTypeMemberView, match []int) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	if match[1] < len(body) && body[match[1]-1] == '=' && body[match[1]] == '=' {
		return nil
	}
	typeName := strings.TrimSpace(body[match[2]:match[3]])
	name := strings.TrimSpace(body[match[4]:match[5]])
	if isSemaKeyword(typeName) {
		return nil
	}
	scopeStart, scopeEnd := scopes.blockBoundsAt(body, match[2])
	visibleStart := semaLocalVisibleStart(body, match[1]-1, match[5])
	visibility := ""
	if member.IsTest && body[match[1]-1] == ';' {
		visibility = semaCommerceContractVisibilityMessage(typ, member, typeName, model)
	}
	for _, ref := range extractTypeNames(typeName) {
		if visibility != "" || !semaTypeReferenceKnownAtVersion(a, model, typ.Name, ref, typ.EffectiveAPIVersion) {
			message := fmt.Sprintf("%s %q declares local %q with unknown type %q", member.Kind, member.Name, name, ref)
			if semaFormulaEvalQualifiedType(ref) || storage.IsReferenceOnlyStandardObject(ref) {
				message = "Invalid type: " + ref
			}
			// Native (namespace_anonymous_owner a28): an unknown local type is
			// "Invalid type: <spelling>" on the named route as well.
			native := "Invalid type: " + ref
			if visibility != "" {
				message, native = visibility, visibility
			}
			diagnostics = append(diagnostics, diagnostic.Diagnostic{
				Severity:      diagnostic.Error,
				Code:          "GLADESEMA006",
				Message:       message,
				NativeMessage: native,
				File:          typ.File,
				Range:         semaRange(source, bodyOffset+match[2], bodyOffset+match[3]),
			})
		}
	}
	resolvedTypeName := resolveNestedTypeReference(model, typ.Name, typeName)
	if match[1] > 0 && body[match[1]-1] == '=' {
		value := trimSemaArg(body, match[1], semaLocalInitializerEnd(body, match[1]))
		bindings := model.frozen(scopes.flatAt(value.start))
		valueType := scopes.visibleType(semaResolveConstructedExpressionType(model, typ.Name, value.text, bindings))
		if base, _ := semaGenericBaseAndArgs(resolvedTypeName); valueType == "Object" && strings.EqualFold(base, "List") && strings.Contains(value.text, "?") {
			if expr, err := vm.CompileSOQLBindExpression(value.text); err == nil && a.semaConditionalDatabaseQuery(resolvedTypeName, expr, newIRSemaScope(bindings), model, typ) {
				valueType = resolvedTypeName
			}
		}
		paymentAssignment := semaPaymentFlowInterfaceAssignment(typ, member, model, resolvedTypeName, valueType) &&
			(semaSimpleIdentifier(strings.TrimSpace(value.text)) || strings.EqualFold(resolvedTypeName, "commercepayments.GatewayResponse") && semaReceiverExprResolvesFieldPath(value.text, bindings, model))
		if valueType != "" && valueType != "null" && !paymentAssignment && !semaAssignableToType(resolvedTypeName, valueType, model) && !semaSOQLSingletonAssignable(resolvedTypeName, valueType, value.text, model) && !semaChildRelationshipSingletonAssignable(resolvedTypeName, valueType, value.text, bindings, model) {
			message := fmt.Sprintf("%s %q initializes %s local %q with %s", member.Kind, member.Name, typeName, name, valueType)
			code := "GLADESEMA018"
			message = semaRelationshipAssignmentMessage(resolvedTypeName, valueType, value.text, bindings, model, message)
			if cacheMessage, cache := semaTextPlatformCacheAssignmentMessage(resolvedTypeName, valueType, value.text, bindings, model); cache {
				message = cacheMessage
			}
			if reportsMessage, reports := semaReportsAssignmentMessage(resolvedTypeName, valueType, model); reports {
				message = reportsMessage
			}
			if controllerMessage, standard := semaTextStandardControllerAssignmentMessage(resolvedTypeName, valueType, value.text, bindings, model); standard {
				message = controllerMessage
				code = visualforceControllerAssignmentCode
			}
			d := diagnostic.Diagnostic{
				Severity: diagnostic.Error,
				Code:     code,
				Message:  message,
				File:     typ.File,
				Range:    semaRange(source, bodyOffset+value.start, bodyOffset+value.end),
			}
			if code == "GLADESEMA018" {
				// The org locates the declarator of a local variable.
				position := semaPosition(source, bodyOffset+match[4])
				d.NativePosition = &position
			}
			diagnostics = append(diagnostics, d)
		}
	}
	diagnostics = append(diagnostics, scopes.declareLocal(typ, member, name, resolvedTypeName, visibleStart, scopeStart, scopeEnd, bodyOffset, source, match[4], match[5])...)
	return diagnostics
}

func semaSOQLSingletonAssignable(targetType, valueType, expr string, model *semaTypeMemberView) bool {
	if strings.EqualFold(targetType, "AggregateResult") && strings.EqualFold(valueType, "List<AggregateResult>") {
		return semaExprLooksLikeSOQLLiteral(expr)
	}
	base, args := semaGenericBaseAndArgs(valueType)
	if !strings.EqualFold(base, "List") || len(args) != 1 || !semaAssignableToType(targetType, args[0], model) {
		return false
	}
	return semaExprLooksLikeSOQLLiteral(expr)
}

func semaExprLooksLikeSOQLLiteral(expr string) bool {
	expr = strings.TrimSpace(expr)
	return strings.HasPrefix(expr, "[") && strings.HasSuffix(expr, "]")
}

func semaLocalVisibleStart(body string, delimiter, fallback int) int {
	if delimiter < 0 || delimiter >= len(body) || body[delimiter] != '=' {
		return fallback
	}
	end := semaLocalInitializerEnd(body, delimiter+1)
	if end <= delimiter {
		return fallback
	}
	return end
}

func semaBalancedUntil(body string, open int, openByte, closeByte byte) (string, int, bool) {
	if open < 0 || open >= len(body) || body[open] != openByte {
		return "", 0, false
	}
	depth := 0
	start := open + 1
	for i := open; i < len(body); i++ {
		switch body[i] {
		case '\'':
			i = skipSemaString(body, i)
		case openByte:
			depth++
		case closeByte:
			depth--
			if depth == 0 {
				return body[start:i], start, true
			}
		}
	}
	return "", 0, false
}

func semaTopLevelByte(text string, needle byte) int {
	depth := 0
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '\'':
			i = skipSemaString(text, i)
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		default:
			if text[i] == needle && depth == 0 {
				return i
			}
		}
	}
	return -1
}

func semaDeclaratorName(text string) string {
	text = strings.TrimSpace(text)
	if idx := strings.IndexByte(text, '='); idx >= 0 {
		text = strings.TrimSpace(text[:idx])
	}
	if !semaSimpleIdentifier(text) {
		return ""
	}
	return text
}

func firstCatchType(typeName string) string {
	parts := strings.Split(typeName, "|")
	if len(parts) == 0 {
		return "Exception"
	}
	first := strings.TrimSpace(parts[0])
	if first == "" {
		return "Exception"
	}
	return first
}

func (s semaScopeModel) visibleAt(name string, pos int) (string, bool) {
	key := s.canonicalName(name)
	bestStart := -1
	bestType := ""
	for i := range s.locals {
		local := s.locals[i]
		if s.localKey(local) == key && pos >= local.start && pos <= local.scopeEnd && local.start >= bestStart {
			bestStart = local.start
			bestType = local.typeName
		}
	}
	if bestStart >= 0 {
		return bestType, true
	}
	typeName, ok := s.base[key]
	return typeName, ok
}

func (s semaScopeModel) localInBlock(name string, start, end int) (semaLocal, bool) {
	key := s.canonicalName(name)
	for _, local := range s.locals {
		if s.localKey(local) == key && local.scopeStart == start && local.scopeEnd == end {
			return local, true
		}
	}
	return semaLocal{}, false
}

func semaAnyKnownField(model *semaTypeMemberView, name string) bool {
	known := semaAnyKnownFieldInView(model, name, false)
	if model != nil && (model.trace != nil || !known && model.state != nil && model.state.later != nil) {
		if key := normalizeName(name); key != "" && !strings.Contains(key, ".") {
			if model.trace != nil {
				known = model.trace.answer(model, key, known)
			} else {
				known = model.state.later.answer(key)
			}
		}
	}
	if model != nil && model.state != nil && model.state.unknownHistory != nil && !known {
		model.state.unknownHistory.missing(name)
	}
	return known
}

func semaAnyKnownFieldInView(model *semaTypeMemberView, name string, ignoreHydrated bool) bool {
	key := normalizeName(name)
	if model == nil || key == "" || strings.Contains(key, ".") {
		return false
	}
	for _, members := range model.current {
		if _, ok := members.fields[key]; ok {
			return true
		}
	}
	if model.state == nil {
		return false
	}
	if !ignoreHydrated {
		for _, members := range model.hydrated {
			if _, ok := members.fields[key]; ok {
				return true
			}
		}
	}
	if model.state.base == nil {
		if model.state.platform == nil {
			return false
		}
	} else if model.state.base.hasField(key) {
		return true
	}
	if model.state.platform != nil && model.state.platform.hasField(key) {
		return true
	}
	return false
}

func semaAssignmentLooksLikeMapEntry(body string, afterEquals int) bool {
	for i := afterEquals; i < len(body); i++ {
		switch body[i] {
		case ' ', '\t', '\r', '\n':
			continue
		case '>':
			return true
		default:
			return false
		}
	}
	return false
}

func semaAssignmentLooksLikeLocalDeclaration(body string, targetStart int) bool {
	if targetStart <= 0 || targetStart > len(body) {
		return false
	}
	start := targetStart - 1
	for start >= 0 {
		switch body[start] {
		case ';', '{', '}':
			start++
			goto done
		default:
			start--
		}
	}
	start = 0
done:
	prefix := strings.TrimSpace(body[start:targetStart])
	return prefix != "" && semaTypeReference(prefix)
}

func semaAssignmentLooksLikeNamedArg(body string, targetStart int) bool {
	for i := targetStart - 1; i >= 0; i-- {
		switch body[i] {
		case ' ', '\t', '\r', '\n':
			continue
		case '(', ',':
			return true
		default:
			return false
		}
	}
	return false
}

func semaAssignmentLooksLikeComparison(body string, assignmentEnd int) bool {
	eq := assignmentEnd - 1
	return eq >= 0 && eq+1 < len(body) && body[eq+1] == '='
}

func semaBodyEndsWithThrow(body string) bool {
	body = strings.TrimSpace(body)
	if strings.HasPrefix(body, "{") && strings.HasSuffix(body, "}") {
		body = strings.TrimSpace(body[1 : len(body)-1])
	}
	// Only code semicolons delimit a throw statement; quoted exception text can
	// contain punctuation that must not truncate the trailing statement match.
	scanText := maskSemaBindingText(body, newSemaCodeSpans(body))
	return trailingThrowPattern.FindStringIndex(scanText) != nil
}

func semaExprContainsComparison(expr string) bool {
	return strings.Contains(expr, "==") || strings.Contains(expr, "!=") ||
		strings.Contains(expr, "<=") || strings.Contains(expr, ">=") ||
		strings.Contains(expr, "<") || strings.Contains(expr, ">")
}

func returnTypeDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, detail string, start, end int, source string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{
		Severity: diagnostic.Error,
		Code:     "GLADESEMA019",
		Message:  fmt.Sprintf("%s %q has invalid return: %s", member.Kind, member.Name, detail),
		File:     typ.File,
		Range:    semaRange(source, start, end),
	}
}

// missingReturnDiagnostic reports a body whose end can be reached. Native names
// it at the method or property name.
// NATIVE unreachable_statement/deploy.tsv HnM*, HnG*.
func missingReturnDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, detail, source string) diagnostic.Diagnostic {
	start, end := member.Range.Start.Offset, member.Range.End.Offset
	d := returnTypeDiagnostic(typ, member, detail, start, end, source)
	d.NativeMessage = "Missing return statement required return type: " + strings.TrimSpace(member.Type)
	if start < 0 || start >= end || end > len(source) {
		return d
	}
	name, _, _ := strings.Cut(member.Name, ".")
	header := maskSemaBindingText(source[start:end], newSemaCodeSpans(source[start:end]))
	named, err := regexp.Compile(`(?i)(?:^|[\s>\]])(` + regexp.QuoteMeta(name) + `)\s*[({]`)
	if err != nil {
		return d
	}
	if match := named.FindStringSubmatchIndex(header); match != nil {
		d.NativePosition = &semaRange(source, start+match[2], start+match[3]).Start
	}
	return d
}

type semaBodyExpressionScan struct {
	body              string
	ignored           *semaIgnoredText
	localDeclMatches  [][]int
	assignmentMatches [][]int
	returnMatches     [][]int
	expressionsReady  bool
	expressionsCached []semaArg
}

func newSemaBodyExpressionScan(body string) *semaBodyExpressionScan {
	return &semaBodyExpressionScan{
		body:              body,
		ignored:           newSemaIgnoredText(body),
		localDeclMatches:  findSemaLocalDeclMatches(body),
		assignmentMatches: semaAssignmentMatches(body),
		returnMatches:     semaReturnMatches(body),
	}
}

// semaAssignmentValueSpans identifies assignment right-hand sides without
// confusing comparison operators or text inside comments and literals.
func semaAssignmentValueSpans(body string, ignored *semaIgnoredText) []semaTextSpan {
	var spans []semaTextSpan
	for i := 0; i < len(body); i++ {
		if body[i] != '=' || ignored.contains(i) || ignored.inParenGroup(i) {
			continue
		}
		if i+1 < len(body) && (body[i+1] == '=' || body[i+1] == '>') {
			continue
		}
		if i > 0 && strings.ContainsRune("=!<>", rune(body[i-1])) {
			continue
		}
		end := semaStatementEnd(body, i+1)
		spans = append(spans, semaTextSpan{lo: i + 1, hi: end})
		i = end - 1
	}
	return spans
}

func findSemaLocalDeclMatches(body string) [][]int {
	var matches [][]int
	ignored := newSemaIgnoredText(body)
	values := semaAssignmentValueSpans(body, ignored)
	valueIndex := 0
	find := semaFirstLocalDecl
	if semaOddFold(body) {
		find = localDeclPattern.FindStringSubmatchIndex
	}
	for searchStart := 0; searchStart <= len(body); {
		relative := find(body[searchStart:])
		if relative == nil {
			break
		}
		match := make([]int, len(relative))
		for i, index := range relative {
			if index >= 0 {
				match[i] = index + searchStart
			} else {
				match[i] = -1
			}
		}
		for valueIndex < len(values) && match[2] >= values[valueIndex].hi {
			valueIndex++
		}
		if valueIndex < len(values) && match[2] >= values[valueIndex].lo {
			searchStart = values[valueIndex].hi
			continue
		}
		if semaLocalDeclMatchInIgnoredText(ignored, match) {
			// Do not let a declaration-shaped comment or literal consume a
			// later real statement when seeking its initializer boundary.
			next := match[1]
			if next <= searchStart {
				next = searchStart + 1
			}
			searchStart = next
			continue
		}
		matches = append(matches, match)
		next := match[1]
		if last := match[1] - 1; last >= match[0] && body[last] == '=' {
			// Initializers may span lines, comments, quoted text and nested
			// expressions. Resume only at the statement boundary.
			next = semaStatementEnd(body, match[1])
		}
		if last := match[1] - 1; last >= match[0] && (body[last] == ';' || body[last] == '\n') {
			next = last
		}
		if next <= searchStart {
			next = searchStart + 1
		}
		searchStart = next
	}
	return matches
}

func semaBodyExpressions(body string) []semaArg {
	return newSemaBodyExpressionScan(body).expressions()
}

func (scan *semaBodyExpressionScan) expressions() []semaArg {
	if scan == nil {
		return nil
	}
	if scan.expressionsReady {
		return scan.expressionsCached
	}
	body := scan.body
	var exprs []semaArg
	for _, match := range scan.localDeclMatches {
		if semaLocalDeclMatchInIgnoredText(scan.ignored, match) {
			continue
		}
		if match[1] > 0 && body[match[1]-1] == '=' {
			exprs = append(exprs, trimSemaArg(body, match[1], semaStatementEnd(body, match[1])))
		}
	}
	for _, match := range scan.assignmentMatches {
		if scan.ignored.contains(match[0]) {
			continue
		}
		if semaAssignmentLooksLikeComparison(body, match[1]) {
			continue
		}
		exprs = append(exprs, trimSemaArg(body, match[1], semaStatementEnd(body, match[1])))
	}
	for _, match := range scan.returnMatches {
		if _, ok := semaReturnKeywordOffset(scan.ignored, match); !ok {
			continue
		}
		if start, end, ok := semaReturnValueRange(match); ok {
			exprs = append(exprs, trimSemaArg(body, start, end))
		}
	}
	scan.expressionsCached = exprs
	scan.expressionsReady = true
	return scan.expressionsCached
}

func semaReturnValueRange(match []int) (int, int, bool) {
	for i := 2; i+1 < len(match); i += 2 {
		if match[i] >= 0 {
			return match[i], match[i+1], true
		}
	}
	return 0, 0, false
}

func semaLocalDeclMatchInIgnoredText(ignored *semaIgnoredText, match []int) bool {
	if len(match) >= 4 && match[2] >= 0 {
		return ignored.contains(match[2]) || ignored.inParenGroup(match[2])
	}
	return len(match) < 1 || match[0] < 0 || ignored.contains(match[0]) || ignored.inParenGroup(match[0])
}

// semaQueryStart skips leading trivia so keywords inside comments cannot
// determine whether a bracketed expression is a query.
func semaQueryStart(source string, start int) int {
	for start < len(source) {
		if isWhitespace(source[start]) {
			start++
			continue
		}
		if end, comment := skipSemaComment(source, start); comment {
			start = end + 1
			continue
		}
		break
	}
	return start
}

func semaLocalDeclLooksLikeSOQLClause(typeName, name string) bool {
	switch strings.ToLower(strings.TrimSpace(typeName)) {
	case "select", "find", "from", "where", "and", "or", "limit", "offset", "having":
		return true
	case "order", "group":
		return strings.EqualFold(strings.TrimSpace(name), "by")
	default:
		return false
	}
}

func semaLooksLikeSOQLClauseKeyword(typeName string) bool {
	switch strings.ToLower(strings.TrimSpace(typeName)) {
	case "select", "find", "from", "where", "and", "or", "limit", "offset", "order", "group", "having":
		return true
	default:
		return false
	}
}

func semaReturnKeywordOffset(ignored *semaIgnoredText, match []int) (int, bool) {
	body := ignored.body
	if len(match) < 2 || match[0] < 0 || match[1] > len(body) {
		return 0, false
	}
	keyword := strings.Index(strings.ToLower(body[match[0]:match[1]]), "return")
	if keyword < 0 {
		return 0, false
	}
	offset := match[0] + keyword
	return offset, !ignored.contains(offset)
}

func (a *Analyzer) expressionTypeReferenceDiagnostics(typ typesys.TypeSymbol, member typesys.MemberSymbol, typeName string, start int, source string, seen map[string]bool, model *semaTypeMemberView) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	for _, ref := range extractTypeNames(typeName) {
		key := fmt.Sprintf("%d:%s", start, normalizeName(ref))
		if seen[key] {
			continue
		}
		seen[key] = true
		if !semaTypePositionKnownAtVersion(a, model, typ.Name, ref, typ.EffectiveAPIVersion) {
			nativeMessage := ""
			message := fmt.Sprintf("%s %q references unknown expression type %q", member.Kind, member.Name, ref)
			if semaCrossNamespaceSourceMismatch(a, model, typ.Name, ref) || a.standardObjectAbsentFromDeclaredShape(model, typ.Name, ref) || a.qualifiedTypeMissRejected(typ.Name, ref, model, false) {
				nativeMessage = "Invalid type: " + ref
				message = nativeMessage
			}
			diagnostics = append(diagnostics, diagnostic.Diagnostic{
				Severity:      diagnostic.Error,
				Code:          "GLADESEMA006",
				Message:       message,
				NativeMessage: nativeMessage,
				File:          typ.File,
				Range:         semaRange(source, start, start+max(1, len(typeName))),
			})
		}
	}
	return diagnostics
}

func semaLooksLikeLabelReference(expr string) bool {
	expr = strings.TrimSpace(expr)
	return strings.HasPrefix(normalizeName(expr), "system.label.") || strings.HasPrefix(normalizeName(expr), "label.")
}

func semaFallbackFieldPathType(fieldName string) string {
	key := normalizeName(fieldName)
	switch {
	case key == "id":
		return "Id"
	case key == "name":
		return "String"
	case strings.HasSuffix(key, "infos"), strings.HasSuffix(key, "items"), strings.HasSuffix(key, "records"), strings.HasSuffix(key, "list"):
		return "List<Object>"
	default:
		return ""
	}
}

func semaReceiverExprResolvesFieldPath(expr string, scope map[string]string, model *semaTypeMemberView) bool {
	parts := strings.Split(strings.TrimSpace(expr), ".")
	if len(parts) < 2 {
		return false
	}
	receiverType := ""
	startIndex := 1
	if strings.EqualFold(parts[0], "this") && len(parts) > 1 {
		receiverType = scope[semaCurrentTypeScopeKey]
	} else if scoped, ok := scope[normalizeName(parts[0])]; ok {
		receiverType = scoped
	} else if members, ok := model.lookup(normalizeName(parts[0])); ok {
		receiverType = members.name
	}
	if receiverType == "" || startIndex >= len(parts) {
		return false
	}
	_, ok := semaResolveFieldPath(model, receiverType, strings.Join(parts[startIndex:], "."))
	return ok
}

func semaStaticClassFieldPathType(model *semaTypeMemberView, root, fieldPath string) (string, bool) {
	target, ok := semaStaticClassFieldPathMember(model, root, fieldPath)
	if !ok {
		return "", false
	}
	return target.member.Type, true
}

func semaStaticClassFieldPathMember(model *semaTypeMemberView, root, fieldPath string) (resolvedMember, bool) {
	if root != "" && fieldPath != "" {
		parts := strings.Split(fieldPath, ".")
		for i := len(parts) - 1; i > 0; i-- {
			candidateRoot := root + "." + strings.Join(parts[:i], ".")
			if !semaModelHasType(model, candidateRoot) {
				continue
			}
			candidateFieldPath := strings.Join(parts[i:], ".")
			if target, ok := semaStaticClassFieldPathMember(model, candidateRoot, candidateFieldPath); ok {
				return target, true
			}
		}
	}
	if target, ok := semaExplicitPlatformStaticFieldPathMember(root, fieldPath); ok {
		return target, true
	}
	members, ok := model.lookup(normalizeName(root))
	if !ok {
		canonical := semaCanonicalPlatformAlias(root)
		if strings.EqualFold(canonical, root) {
			return resolvedMember{}, false
		}
		members, ok = model.lookup(normalizeName(canonical))
		if !ok {
			return resolvedMember{}, false
		}
	}
	target, ok := semaResolveFieldPathFor(model, members.name, fieldPath, semaBehindType)
	if !ok || !hasModifier(target.member.Modifiers, "static") {
		return resolvedMember{}, false
	}
	return target, true
}

func semaExplicitPlatformStaticFieldPathMember(root, fieldPath string) (resolvedMember, bool) {
	if !semaExplicitPlatformQualifiedName(root) || strings.Contains(fieldPath, ".") {
		return resolvedMember{}, false
	}
	canonical := semaCanonicalPlatformAlias(root)
	var found resolvedMember
	ok := false
	typesys.VisitStandardPlatformSymbols(func(_, name string, _ apexast.DeclarationKind) bool {
		return strings.EqualFold(name, canonical)
	}, func(symbol *typesys.TypeSymbol) bool {
		if !strings.EqualFold(symbol.Name, canonical) {
			return true
		}
		for _, member := range symbol.Members {
			if member.Kind == apexast.DeclarationMethod || !hasModifier(member.Modifiers, "static") || !strings.EqualFold(member.Name, fieldPath) {
				continue
			}
			member.Type = semaCanonicalPlatformAlias(member.Type)
			found, ok = resolvedMember{owner: symbol.Name, member: member}, true
			return false
		}
		return true
	})
	return found, ok
}

func semaModelHasType(model *semaTypeMemberView, typeName string) bool {
	if model.has(normalizeName(typeName)) {
		return true
	}
	canonical := semaCanonicalPlatformAlias(typeName)
	if strings.EqualFold(canonical, typeName) {
		return false
	}
	ok := model.has(normalizeName(canonical))
	return ok
}

func semaStaticClassFieldPathMemberInContext(model *semaTypeMemberView, currentType, root, fieldPath string) (resolvedMember, bool) {
	if currentType != "" {
		resolvedRoot := resolveNestedTypeName(model, currentType, root)
		if !strings.EqualFold(resolvedRoot, root) {
			if target, ok := semaStaticClassFieldPathMember(model, resolvedRoot, fieldPath); ok {
				return target, true
			}
		}
	}
	return semaStaticClassFieldPathMember(model, root, fieldPath)
}

func semaEnumValuePathType(model *semaTypeMemberView, expr string) string {
	parts := strings.Split(strings.TrimSpace(expr), ".")
	if len(parts) < 2 {
		return ""
	}
	typeName := strings.Join(parts[:len(parts)-1], ".")
	valueName := parts[len(parts)-1]
	if typ := semaExplicitPlatformEnumValueType(typeName, valueName); typ != "" {
		return typ
	}
	members, ok := model.lookup(normalizeName(typeName))
	if !ok || members.kind != apexast.DeclarationEnum {
		canonical := semaCanonicalPlatformAlias(typeName)
		if !strings.EqualFold(canonical, typeName) {
			members, ok = model.lookup(normalizeName(canonical))
		}
	}
	if !ok || members.kind != apexast.DeclarationEnum {
		return ""
	}
	if _, ok := members.fields[normalizeName(valueName)]; ok {
		return members.name
	}
	return ""
}

func semaExplicitPlatformEnumValueType(typeName, valueName string) string {
	canonical := semaCanonicalPlatformAlias(typeName)
	if strings.EqualFold(canonical, strings.TrimSpace(typeName)) {
		return ""
	}
	if semaStandardPlatformEnumValue(canonical, valueName) {
		return canonical
	}
	return ""
}

func semaExplicitPlatformEnumType(typeName string) bool {
	canonical := semaCanonicalPlatformAlias(typeName)
	if strings.EqualFold(canonical, strings.TrimSpace(typeName)) {
		return false
	}
	return semaStandardPlatformEnumType(canonical)
}

type semaStandardPlatformEnumIndex struct {
	types  map[string]string
	values map[string]map[string]bool
}

var semaStandardPlatformEnumCache typesys.PlatformViewCache[*semaStandardPlatformEnumIndex]

func semaStandardPlatformEnumType(typeName string) bool {
	_, ok := semaStandardPlatformEnums().types[normalizeName(typeName)]
	return ok
}

func semaStandardPlatformEnumValue(typeName, valueName string) bool {
	values := semaStandardPlatformEnums().values[normalizeName(typeName)]
	return values != nil && values[normalizeName(valueName)]
}

func semaStandardPlatformEnums() *semaStandardPlatformEnumIndex {
	return semaStandardPlatformEnumCache.GetWithExcluded(func(view []typesys.TypeSymbol, excluded typesys.ExcludedPlatformTypes) *semaStandardPlatformEnumIndex {
		index := &semaStandardPlatformEnumIndex{types: map[string]string{}, values: map[string]map[string]bool{}}
		// Gated stub enums the view leaves out take their ungated place: a
		// later enum of the same simple name still replaces an earlier one.
		typesys.EachPlatformTypeName(view, excluded, func(_, _ string, kind apexast.DeclarationKind, symbol *typesys.TypeSymbol, excludedIndex int) {
			if kind != apexast.DeclarationEnum {
				return
			}
			if symbol == nil {
				symbol = excluded.Symbol(excludedIndex)
			}
			typeKey := normalizeName(symbol.Name)
			index.types[typeKey] = symbol.Name
			values := map[string]bool{}
			for _, member := range symbol.Members {
				if member.Kind == apexast.DeclarationMethod || !hasModifier(member.Modifiers, "static") {
					continue
				}
				values[normalizeName(member.Name)] = true
			}
			index.values[typeKey] = values
		})
		return index
	})
}

func semaExprLooksLikeStaticSObjectToken(expr string, scope map[string]string) bool {
	return semaExprLooksLikeStaticSObjectTokenInModel(expr, scope, nil)
}

func semaExprLooksLikeStaticSObjectTokenInModel(expr string, scope map[string]string, model *semaTypeMemberView) bool {
	root, _, ok := strings.Cut(strings.TrimSpace(expr), ".")
	if !ok || root == "" {
		return false
	}
	if _, scoped := scope[normalizeName(root)]; scoped {
		return false
	}
	return semaLooksLikeSObjectFieldTokenInModel(expr, model) || semaLooksLikeSObjectTypeTokenInModel(expr, model)
}

func semaLooksLikeSObjectFieldToken(expr string) bool {
	return semaLooksLikeSObjectFieldTokenInModel(expr, nil)
}

func semaLooksLikeSObjectFieldTokenInModel(expr string, model *semaTypeMemberView) bool {
	parts := strings.Split(strings.TrimSpace(expr), ".")
	if semaSObjectTypeFieldTokenParts(parts, model) {
		return true
	}
	if len(parts) == 2 && semaFieldTokenPart(parts[0]) && semaFieldTokenPart(parts[1]) && isSemaSObjectLike(parts[0], model) && !strings.EqualFold(parts[1], "SObjectType") && !semaLooksLikeStaticConstantName(parts[1]) {
		return true
	}
	if len(parts) == 3 && strings.EqualFold(parts[0], "Schema") && semaFieldTokenPart(parts[1]) && semaFieldTokenPart(parts[2]) && isSemaSObjectLike(parts[1], model) && !strings.EqualFold(parts[2], "SObjectType") && !semaLooksLikeStaticConstantName(parts[2]) {
		return true
	}
	if len(parts) == 3 && semaFieldTokenPart(parts[0]) && semaFieldTokenPart(parts[1]) && semaFieldTokenPart(parts[2]) && isSemaSObjectLike(parts[0], model) && !strings.EqualFold(parts[1], "SObjectType") && !strings.EqualFold(parts[1], "fields") && !semaLooksLikeStaticConstantName(parts[1]) && !semaLooksLikeStaticConstantName(parts[2]) {
		return true
	}
	if len(parts) == 3 && semaFieldTokenPart(parts[0]) && strings.EqualFold(parts[1], "fields") && semaFieldTokenPart(parts[2]) && isSemaSObjectLike(parts[0], model) {
		return true
	}
	if len(parts) == 4 && strings.EqualFold(parts[0], "Schema") && semaFieldTokenPart(parts[1]) && strings.EqualFold(parts[2], "fields") && semaFieldTokenPart(parts[3]) && isSemaSObjectLike(parts[1], model) {
		return true
	}
	for i := 0; i+2 < len(parts); i++ {
		if strings.EqualFold(parts[i], "SObjectType") && strings.EqualFold(parts[i+1], "fields") && semaFieldTokenPart(parts[i+2]) {
			return true
		}
		if i+3 < len(parts) && strings.EqualFold(parts[i], "SObjectType") && semaFieldTokenPart(parts[i+1]) && strings.EqualFold(parts[i+2], "fields") && semaFieldTokenPart(parts[i+3]) {
			return true
		}
	}
	return false
}

func semaLooksLikeStaticConstantName(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" || !strings.Contains(name, "_") {
		return false
	}
	hasLetter := false
	for _, ch := range name {
		switch {
		case ch >= 'A' && ch <= 'Z':
			hasLetter = true
		case ch >= '0' && ch <= '9', ch == '_':
		default:
			return false
		}
	}
	return hasLetter
}

func semaLooksLikeSObjectTypeTokenInModel(expr string, model *semaTypeMemberView) bool {
	parts := strings.Split(strings.TrimSpace(expr), ".")
	if len(parts) < 2 {
		return false
	}
	if len(parts) == 3 && strings.EqualFold(parts[0], "Schema") && strings.EqualFold(parts[1], "SObjectType") && isSemaSObjectLike(parts[2], model) {
		return true
	}
	if len(parts) >= 3 && strings.EqualFold(parts[len(parts)-1], "SObjectType") && strings.EqualFold(parts[len(parts)-2], "SObjectType") {
		return isSemaSObjectLike(parts[len(parts)-3], model)
	}
	if !strings.EqualFold(parts[len(parts)-1], "SObjectType") {
		return false
	}
	if semaSObjectTypeFieldTokenParts(parts, model) {
		return false
	}
	objectName := parts[len(parts)-2]
	return isSemaSObjectLike(objectName, model)
}

// semaSObjectTypeFieldTokenParts reports whether <Object>.SObjectType or
// Schema.<Object>.SObjectType names the object's SobjectType field token
// instead of its type token, everywhere: as a value and as a call receiver.
// Native at 62.0 and 67.0, RecordType: PB05/H1XT5-A argument, PB06/H1XT6-A
// and lowercase H1XT10-A Schema.SObjectField locals, PB07/H1XT7-A rejection,
// H1XT14-A Object, H1XT15-A assignment, H1XT8-A getDescribe() receiver,
// H1XT9-A newSObject() rejected, H1XT11-A Schema.RecordType.SObjectType; and
// ObjectPermissions (H1XT13-A). Contact has no SobjectType field and keeps
// the type token (M1 S16, S116). Other objects with an SobjectType field have
// no row and keep the type token. Callers check locals and fields first.
func semaSObjectTypeFieldTokenParts(parts []string, model *semaTypeMemberView) bool {
	objectName := ""
	switch {
	case len(parts) == 2 && strings.EqualFold(strings.TrimSpace(parts[1]), "SObjectType"):
		objectName = strings.TrimSpace(parts[0])
	case len(parts) == 3 && strings.EqualFold(strings.TrimSpace(parts[0]), "Schema") && strings.EqualFold(strings.TrimSpace(parts[2]), "SObjectType"):
		objectName = strings.TrimSpace(parts[1])
	default:
		return false
	}
	if !strings.EqualFold(objectName, "RecordType") && !strings.EqualFold(objectName, "ObjectPermissions") {
		return false
	}
	if model != nil {
		if members, ok := model.lookup(normalizeName(objectName)); ok && !members.sobject {
			return false
		}
	}
	return semaStandardObjectHasSObjectTypeField(objectName)
}

var semaSObjectTypeFieldObjects sync.Map

func semaStandardObjectHasSObjectTypeField(objectName string) bool {
	key := strings.ToLower(objectName)
	if cached, ok := semaSObjectTypeFieldObjects.Load(key); ok {
		return cached.(bool)
	}
	found := false
	if definition, ok := storage.StandardObjectDefinition(objectName); ok {
		_, found = storage.ResolveFieldName(definition, "", "SObjectType")
	}
	semaSObjectTypeFieldObjects.Store(key, found)
	return found
}

func semaFieldTokenPart(part string) bool {
	return semaSimpleIdentifier(strings.TrimSpace(part))
}

func semaLooksLikeSObjectTypeToken(expr string) bool {
	return semaLooksLikeSObjectTypeTokenInModel(expr, nil)
}

func inferSemaMethodCallType(arg string, scope map[string]string, model *semaTypeMemberView) string {
	arg = strings.TrimSpace(arg)
	if typ, handled := inferSemaCallChainType(arg, scope, model); handled {
		return typ
	}
	if receiverExpr, method, args, ok := splitLastSemaCall(arg); ok {
		receiverType := semaTextCallReceiverType(receiverExpr, method, scope, model)
		return semaResolvedCallReturnType(model, receiverType, method, args, scope, semaTextCallReceiverMode(receiverExpr, scope, model))
	}
	open := strings.Index(arg, "(")
	if open < 0 || !strings.HasSuffix(arg, ")") {
		return ""
	}
	callee := strings.TrimSpace(arg[:open])
	args, haveArgs := callArgumentsAt(arg, open)
	if !haveArgs {
		return ""
	}
	if strings.Contains(callee, ".") {
		receiver, method, ok := splitSemaMethodPath(callee)
		if !ok || method == "" {
			return ""
		}
		receiverType := semaTextCallReceiverType(receiver, method, scope, model)
		return semaResolvedCallReturnType(model, receiverType, method, args, scope, semaTextCallReceiverMode(receiver, scope, model))
	}
	if currentType := scope[semaCurrentTypeScopeKey]; currentType != "" {
		return semaResolvedImplicitCallReturnType(model, currentType, callee, args, scope)
	}
	return ""
}

type semaCallSegment struct {
	method string
	args   []semaArg
}

func inferSemaCallChainType(arg string, scope map[string]string, model *semaTypeMemberView) (string, bool) {
	base, calls, ok := splitSemaCallChain(arg)
	if !ok {
		return "", false
	}
	receiverType := semaInitialCallReceiverType(base, calls[0].method, scope, model)
	if receiverType == "" {
		return "", true
	}
	receiverMode := semaTextCallReceiverMode(base, scope, model)
	for _, call := range calls {
		nextType := semaResolvedCallReturnType(model, receiverType, call.method, call.args, scope, receiverMode)
		if nextType == "" {
			return "", true
		}
		receiverType = nextType
		receiverMode = "instance"
	}
	return receiverType, true
}

func splitSemaCallChain(arg string) (string, []semaCallSegment, bool) {
	expr := strings.TrimSpace(arg)
	var reversed []semaCallSegment
	for {
		if semaConstructorReceiverType(expr) != "" {
			break
		}
		receiver, method, args, ok := splitLastSemaCall(expr)
		if !ok {
			break
		}
		reversed = append(reversed, semaCallSegment{method: method, args: args})
		expr = strings.TrimSpace(receiver)
	}
	if expr == "" || len(reversed) == 0 {
		return "", nil, false
	}
	calls := make([]semaCallSegment, len(reversed))
	for i := range reversed {
		calls[len(reversed)-1-i] = reversed[i]
	}
	return expr, calls, true
}

func semaInitialCallReceiverType(expr, method string, scope map[string]string, model *semaTypeMemberView) string {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return ""
	}
	if selected := semaTextEventBusCallReceiver(expr, method, scope, model); selected != "" {
		return selected
	}
	if typ := inferSemaArgTypeWithModel(expr, scope, model); typ != "" {
		return typ
	}
	if currentType := scope[semaCurrentTypeScopeKey]; currentType != "" {
		if resolved := resolveNestedTypeName(model, currentType, expr); resolved != "" {
			if members, ok := model.lookup(normalizeName(resolved)); ok {
				return members.name
			}
		}
	}
	if members, _, ok := semaLookupTypeMembers(model, expr); ok {
		return members.name
	}
	return semaTextReceiverType(expr, scope, model)
}

func semaTextCallReceiverType(receiver, method string, scope map[string]string, model *semaTypeMemberView) string {
	if selected := semaTextEventBusCallReceiver(receiver, method, scope, model); selected != "" {
		return selected
	}
	return semaTextReceiverType(receiver, scope, model)
}

func semaTextEventBusCallReceiver(receiver, method string, scope map[string]string, model *semaTypeMemberView) string {
	if !strings.EqualFold(receiver, "EventBus") || !strings.EqualFold(method, "publish") {
		return ""
	}
	if _, bound := scope[normalizeName(receiver)]; bound {
		return ""
	}
	return semaCompetingInheritedEventBusReceiver(model, scope[semaCurrentTypeScopeKey], receiver, method)
}

func semaTextReceiverType(receiver string, scope map[string]string, model *semaTypeMemberView) string {
	receiver = strings.TrimSpace(receiver)
	if strings.EqualFold(receiver, "this") {
		return scope[semaCurrentTypeScopeKey]
	}
	if strings.EqualFold(receiver, "super") {
		if currentType := scope[semaCurrentTypeScopeKey]; currentType != "" {
			if members, ok := model.lookup(normalizeName(currentType)); ok {
				return members.superClass
			}
		}
		return ""
	}
	if semaHasLowerPrefix(receiver, "super.") {
		if currentType := scope[semaCurrentTypeScopeKey]; currentType != "" {
			if members, ok := model.lookup(normalizeName(currentType)); ok && members.superClass != "" {
				if target, ok := semaResolveFieldPath(model, members.superClass, strings.TrimPrefix(receiver, "super.")); ok {
					return target.member.Type
				}
			}
		}
	}
	if semaExplicitPlatformQualifiedName(receiver) {
		return receiver
	}
	receiverType := inferSemaArgTypeWithModel(receiver, scope, model)
	if receiverType != "" {
		return receiverType
	}
	if scoped, ok := scope[normalizeName(receiver)]; ok {
		return scoped
	}
	if currentType := scope[semaCurrentTypeScopeKey]; currentType != "" {
		if resolved := resolveNestedTypeName(model, currentType, receiver); resolved != "" {
			if model.has(normalizeName(resolved)) {
				return resolved
			}
		}
	}
	return receiver
}

func semaResolvedCallReturnType(model *semaTypeMemberView, receiverType, method string, args []semaArg, scope map[string]string, receiverMode string) string {
	argTypes := semaArgTypes(args, scope, model)
	if stubbedType := semaCreateStubReturnTypeFromText(model, receiverType, method, args); stubbedType != "" {
		return stubbedType
	}
	if sig, ok := semaEnumMethodSignature(model, receiverType, method); ok {
		return sig.returnType
	}
	if returnType := semaApprovalActionReturnType(receiverType, method, argTypes); returnType != "" {
		return returnType
	}
	candidates := preferResolvedMethodsByReceiverMode(resolveMemberMethods(model, receiverType, method), receiverMode)
	platformBackedCandidates := semaResolvedMembersAllPlatformBacked(model, candidates)
	if candidate, ok, _ := bestResolvedMemberByArgTypes(candidates, argTypes, model); ok && !platformBackedCandidates {
		return semaResolvedMemberReturnType(model, candidate)
	}
	if sig, ok := semaSObjectCloneSignature(model, receiverType, method); ok {
		return sig.returnType
	}
	if sig, ok := semaCollectionMethodSignature(receiverType, method); ok {
		return sig.returnTypeForArity(len(args))
	}
	if semaDatabaseDynamicQueryResultCall(receiverType, method) {
		return "Database.QueryResult"
	}
	if returnType := semaDatabaseDMLReturnType(receiverType, method, argTypes); returnType != "" {
		return returnType
	}
	if candidate, ok, _ := bestResolvedMemberByArgTypes(candidates, argTypes, model); ok {
		return semaResolvedMemberReturnType(model, candidate)
	}
	if sig, ok := semaPlatformMethodSignatureFor(model, receiverType, method); ok {
		return sig.returnType
	}
	return ""
}

func semaTextCallReceiverMode(receiver string, scope map[string]string, model *semaTypeMemberView) string {
	receiver = strings.TrimSpace(receiver)
	switch {
	case receiver == "":
		return "implicit"
	case strings.EqualFold(receiver, "super"):
		return "super"
	case semaTextReceiverExprLooksLikeType(receiver, scope, model):
		return "class"
	default:
		return "instance"
	}
}

func semaCreateStubReturnTypeFromIR(model *semaTypeMemberView, receiverType, method string, args []ir.Expr, currentType string) string {
	if len(args) < 1 || !semaTestCreateStubCall(receiverType, method) {
		return ""
	}
	if args[0].Kind != ir.ExprVariable {
		return ""
	}
	return semaClassLiteralStubbedType(model, currentType, args[0].Name)
}

func semaCreateStubReturnTypeFromText(model *semaTypeMemberView, receiverType, method string, args []semaArg) string {
	if len(args) < 1 || !semaTestCreateStubCall(receiverType, method) {
		return ""
	}
	return semaClassLiteralStubbedType(model, "", args[0].text)
}

func semaTestCreateStubCall(receiverType, method string) bool {
	return strings.EqualFold(semaCanonicalPlatformAlias(receiverType), "Test") && strings.EqualFold(method, "createStub")
}

func semaClassLiteralStubbedType(model *semaTypeMemberView, currentType, expr string) string {
	expr = strings.TrimSpace(expr)
	if !semaHasLowerSuffix(expr, ".class") {
		return ""
	}
	typeName := strings.TrimSpace(expr[:len(expr)-len(".class")])
	if typeName == "" {
		return ""
	}
	return resolveNestedTypeReference(model, currentType, typeName)
}

func semaDatabaseDynamicQueryCall(receiverType, method string) bool {
	return strings.EqualFold(semaCanonicalPlatformAlias(receiverType), "Database") && strings.EqualFold(method, "query")
}

func semaDatabaseDynamicQueryResultCall(receiverType, method string) bool {
	if !strings.EqualFold(semaCanonicalPlatformAlias(receiverType), "Database") {
		return false
	}
	switch normalizeName(method) {
	case "query", "querywithbinds":
		return true
	default:
		return false
	}
}

func semaDatabaseDMLReturnType(receiverType, method string, argTypes []string) string {
	if !strings.EqualFold(semaCanonicalPlatformAlias(receiverType), "Database") || len(argTypes) == 0 {
		return ""
	}
	resultType := ""
	switch normalizeName(method) {
	case "insert", "update":
		resultType = "Database.SaveResult"
	case "delete":
		resultType = "Database.DeleteResult"
	case "upsert":
		resultType = "Database.UpsertResult"
	case "undelete":
		resultType = "Database.UndeleteResult"
	default:
		return ""
	}
	base, _ := semaGenericBaseAndArgs(argTypes[0])
	switch normalizeName(base) {
	case "list", "set":
		return "List<" + resultType + ">"
	default:
		return resultType
	}
}

func semaDatabaseDMLObjectCall(receiverType, method string, argTypes []string, model *semaTypeMemberView) bool {
	if !strings.EqualFold(semaCanonicalPlatformAlias(receiverType), "Database") || len(argTypes) == 0 {
		return false
	}
	first := semaCanonicalAssignableType(argTypes[0])
	if !strings.EqualFold(first, "Object") && !strings.EqualFold(first, "List<Object>") {
		return false
	}
	var params [][]string
	switch normalizeName(method) {
	case "insert", "update":
		params = [][]string{{first}, {first, "Boolean"}, {first, "Database.DMLOptions"}, {first, "AccessLevel"}, {first, "Boolean", "AccessLevel"}, {first, "Database.DMLOptions", "AccessLevel"}}
	case "delete", "undelete":
		params = [][]string{{first}, {first, "Boolean"}, {first, "AccessLevel"}, {first, "Boolean", "AccessLevel"}}
	default:
		return false
	}
	return semaArgsMatchAny(params, argTypes, model)
}

// API 62 reports the rejected Database insert alias signature on both Apex routes.
func semaUserInsertAliasDiagnostic(item diagnostic.Diagnostic, apiVersion, receiverType, method, receiverMode string, argTypes []string, model *semaTypeMemberView) diagnostic.Diagnostic {
	if apiVersion != "62.0" || receiverMode != "class" || len(argTypes) != 2 {
		return item
	}
	switch normalizeName(method) {
	case "insertasync":
		method = "insertAsync"
	case "insertimmediate":
		method = "insertImmediate"
	default:
		return item
	}
	if !strings.EqualFold(semaCanonicalPlatformAlias(receiverType), "Database") ||
		!strings.EqualFold(semaQualifyStandardSObjectType(normalizeArrayType(argTypes[0]), model), "List<Schema.User>") ||
		!strings.EqualFold(semaCanonicalAssignableType(argTypes[1]), "Database.DMLOptions") {
		return item
	}
	item.Message = "Method does not exist or incorrect signature: void " + method + "(List<User>, Database.DMLOptions) from the type Database"
	item.NativeMessage = item.Message
	return item
}

func semaDatabaseUpsertObjectFieldCall(receiverType, method string, argTypes []string, model *semaTypeMemberView) bool {
	if !strings.EqualFold(semaCanonicalPlatformAlias(receiverType), "Database") || normalizeName(method) != "upsert" || len(argTypes) < 2 {
		return false
	}
	first := semaCanonicalAssignableType(argTypes[0])
	if !strings.EqualFold(first, "Object") && !strings.EqualFold(first, "List<Object>") {
		return false
	}
	return semaArgsMatchAny([][]string{
		{first, "Schema.SObjectField"},
		{first, "Schema.SObjectField", "Boolean"},
		{first, "Schema.SObjectField", "AccessLevel"},
		{first, "Schema.SObjectField", "Boolean", "AccessLevel"},
	}, argTypes, model)
}

func semaDatabaseDynamicQueryTextCall(callee string) bool {
	receiver, method, ok := strings.Cut(strings.TrimSpace(callee), ".")
	return ok && semaDatabaseDynamicQueryCall(receiver, method)
}

func semaResolvedImplicitCallReturnType(model *semaTypeMemberView, receiverType, method string, args []semaArg, scope map[string]string) string {
	argTypes := make([]string, len(args))
	for i, arg := range args {
		argTypes[i] = inferSemaArgTypeWithModel(arg.text, scope, model)
	}
	candidates := resolveImplicitMemberMethods(model, receiverType, method)
	// E23E001/004/007/027/032/036: the declared equals(Object) return
	// takes precedence over the implicit Boolean Object member.
	if strings.EqualFold(method, "equals") {
		if candidate, ok, ambiguous := bestResolvedMemberByArgTypes(candidates, argTypes, model); ok && !ambiguous && strings.EqualFold(candidate.owner, receiverType) && !semaResolvedMembersAllPlatformBacked(model, []resolvedMember{candidate}) &&
			len(candidate.member.Parameters) == 1 && strings.EqualFold(candidate.member.Parameters[0].Type, "Object") {
			return semaResolvedMemberReturnType(model, candidate)
		}
	}
	if sig, ok := semaPlatformMethodSignatureFor(model, receiverType, method); ok && semaArgsMatchAny(sig.params, argTypes, model) {
		return sig.returnType
	}
	if candidate, ok, _ := bestResolvedMemberByArgTypes(candidates, argTypes, model); ok {
		return semaResolvedMemberReturnType(model, candidate)
	}
	return ""
}

func semaTernaryPositions(arg string) (int, int, bool) {
	depth := 0
	question := -1
	for i := 0; i < len(arg); i++ {
		switch arg[i] {
		case '\'':
			i = skipSemaString(arg, i)
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		case '?':
			if depth == 0 {
				question = i
			}
		case ':':
			if depth == 0 && question >= 0 {
				return question, i, true
			}
		}
	}
	return -1, -1, false
}

func semaCommonType(leftType, rightType string, model *semaTypeMemberView) string {
	switch {
	case leftType == "":
		return rightType
	case rightType == "":
		return leftType
	case strings.EqualFold(leftType, "null"):
		return rightType
	case strings.EqualFold(rightType, "null"):
		return leftType
	case strings.EqualFold(rightType, "SObject") && isSemaSObjectLike(leftType, model):
		return rightType // the checker assigns an SObject to a record variable, too
	case semaAssignableToType(leftType, rightType, model):
		return leftType
	case semaAssignableToType(rightType, leftType, model):
		return rightType
	case ir.IsNumericType(leftType) && ir.IsNumericType(rightType):
		return ir.NumericResultType(leftType, rightType)
	default:
		return "Object"
	}
}

type semaCollectionSignature struct {
	returnType        string
	returnTypeByArity map[int]string
	params            [][]string
}

func (sig semaCollectionSignature) returnTypeForArity(argumentCount int) string {
	if returnType, ok := sig.returnTypeByArity[argumentCount]; ok {
		return returnType
	}
	return sig.returnType
}

// Salesforce accepts Search.suggest's options argument through an Object
// variable when that value contains a Search.SuggestionOption. Keep the
// compiler permissive at this boundary; the runtime validates the concrete
// value before dispatch.
func semaSearchSuggestObjectOverload(receiverType, method string, argTypes []string) bool {
	receiverType = semaCanonicalPlatformAlias(receiverType)
	if !strings.EqualFold(receiverType, "Search") || !strings.EqualFold(method, "suggest") {
		return false
	}
	if len(argTypes) != 3 && len(argTypes) != 4 {
		return false
	}
	if !strings.EqualFold(argTypes[0], "String") || !strings.EqualFold(argTypes[1], "String") || !strings.EqualFold(argTypes[2], "Object") {
		return false
	}
	return len(argTypes) == 3 || strings.EqualFold(argTypes[3], "AccessLevel")
}

func semaPlatformMethodSignatureFor(model *semaTypeMemberView, receiverType, method string) (semaCollectionSignature, bool) {
	return semaPlatformMethodSignatureForMode(model, receiverType, method, "")
}

func semaPlatformMethodSignatureForMode(model *semaTypeMemberView, receiverType, method, receiverMode string) (semaCollectionSignature, bool) {
	if sig, ok := semaSObjectCloneSignature(model, receiverType, method); ok {
		return sig, true
	}
	if sig, ok := semaPlatformMethodSignature(receiverType, method); ok {
		return sig, true
	}
	if sig, ok := semaGeneratedPlatformMethodSignature(model, receiverType, method, receiverMode); ok {
		return sig, true
	}
	if sig, ok := semaUserDefinedCloneSignature(model, receiverType, method); ok {
		return sig, true
	}
	if sig, ok := semaCustomDataStaticMethodSignature(receiverType, method); ok {
		return sig, true
	}
	if normalizeName(method) == "tostring" && receiverType != "" {
		return semaCollectionSignature{returnType: "String", params: [][]string{{}}}, true
	}
	if normalizeName(method) == "equals" && receiverType != "" {
		return semaCollectionSignature{returnType: "Boolean", params: [][]string{{"Object"}}}, true
	}
	if normalizeName(method) == "getclass" && receiverType != "" {
		return semaCollectionSignature{returnType: "Type", params: [][]string{{}}}, true
	}
	if strings.EqualFold(receiverType, "Address") && normalizeName(method) == "clone" {
		return semaCollectionSignature{returnType: "Address", params: [][]string{{}}}, true
	}
	if isSemaSObjectLike(receiverType, model) {
		switch normalizeName(method) {
		case "get":
			return semaCollectionSignature{returnType: "Object", params: [][]string{{"String"}, {"Schema.SObjectField"}}}, true
		case "put":
			return semaCollectionSignature{returnType: "Object", params: [][]string{{"String", "Object"}, {"Schema.SObjectField", "Object"}}}, true
		case "putsobject":
			return semaCollectionSignature{returnType: "void", params: [][]string{{"String", "SObject"}, {"Schema.SObjectField", "SObject"}}}, true
		case "getsobject":
			return semaCollectionSignature{returnType: "SObject", params: [][]string{{"String"}, {"Schema.SObjectField"}}}, true
		case "getsobjects":
			return semaCollectionSignature{returnType: "List<SObject>", params: [][]string{{"String"}, {"Schema.SObjectField"}}}, true
		case "isset":
			return semaCollectionSignature{returnType: "Boolean", params: [][]string{{"String"}, {"Schema.SObjectField"}}}, true
		case "getsobjecttype":
			return semaCollectionSignature{returnType: "Schema.SObjectType", params: [][]string{{}}}, true
		case "getpopulatedfieldsasmap":
			return semaCollectionSignature{returnType: "Map<String,Object>", params: [][]string{{}}}, true
		case "clone":
			return semaCollectionSignature{returnType: receiverType, params: [][]string{{}, {"Boolean"}, {"Boolean", "Boolean"}, {"Boolean", "Boolean", "Boolean"}, {"Boolean", "Boolean", "Boolean", "Boolean"}}}, true
		case "adderror":
			return semaCollectionSignature{returnType: "void", params: [][]string{{"String"}, {"Exception"}, {"String", "Boolean"}, {"Exception", "Boolean"}, {"String", "String"}, {"String", "String", "Boolean"}, {"Schema.SObjectField", "String"}, {"Schema.SObjectField", "String", "Boolean"}}}, true
		case "haserrors":
			return semaCollectionSignature{returnType: "Boolean", params: [][]string{{}}}, true
		case "geterrors":
			return semaCollectionSignature{returnType: "List<Database.Error>", params: [][]string{{}}}, true
		case "setoptions":
			return semaCollectionSignature{returnType: "void", params: [][]string{{"Database.DMLOptions"}}}, true
		case "getoptions":
			return semaCollectionSignature{returnType: "Database.DMLOptions", params: [][]string{{}}}, true
		}
	}
	if semaTypeMatches(model, receiverType, "Exception", make(map[string]bool)) {
		return semaPlatformMethodSignature("Exception", method)
	}
	return semaCollectionSignature{}, false
}

func semaSObjectCloneSignature(model *semaTypeMemberView, receiverType, method string) (semaCollectionSignature, bool) {
	if isSemaSObjectLike(receiverType, model) && normalizeName(method) == "clone" {
		return semaCollectionSignature{returnType: receiverType, params: [][]string{{}, {"Boolean"}, {"Boolean", "Boolean"}, {"Boolean", "Boolean", "Boolean"}, {"Boolean", "Boolean", "Boolean", "Boolean"}}}, true
	}
	return semaCollectionSignature{}, false
}

func semaUserDefinedCloneSignature(model *semaTypeMemberView, receiverType, method string) (semaCollectionSignature, bool) {
	if normalizeName(method) != "clone" {
		return semaCollectionSignature{}, false
	}
	members, _, ok := semaLookupTypeMembers(model, receiverType)
	if !ok || members.kind != apexast.DeclarationClass {
		return semaCollectionSignature{}, false
	}
	return semaCollectionSignature{returnType: members.name, params: [][]string{{}}}, true
}

func semaGeneratedPlatformMethodSignature(model *semaTypeMemberView, receiverType, method, receiverMode string) (semaCollectionSignature, bool) {
	if strings.TrimSpace(receiverType) == "" || strings.TrimSpace(method) == "" {
		return semaCollectionSignature{}, false
	}
	candidates := resolveMemberMethods(model, receiverType, method)
	if semaKnownPlatformTypeReceiver(receiverType) && model != nil && model.state != nil && model.state.platform != nil && model.state.platform.platform != nil {
		if platformSymbol, ok := model.state.platform.platform.symbolForKey(normalizeName(receiverType)); ok {
			methodKey := normalizeName(method)
			owner := semaTypeMembersName(*platformSymbol)
			var platformCandidates []resolvedMember
			// Signature extraction only reads members and copies parameter type
			// strings below. Keep the immutable catalog's declaration order without
			// cloning every unrelated method, field, and constructor on each call.
			for _, platformMethod := range platformSymbol.Members {
				if platformMethod.Kind == apexast.DeclarationMethod && normalizeName(platformMethod.Name) == methodKey {
					platformCandidates = append(platformCandidates, resolvedMember{owner: owner, member: platformMethod})
				}
			}
			if len(platformCandidates) > 0 {
				candidates = platformCandidates
			}
		}
	}
	if len(candidates) == 0 {
		canonical := semaCanonicalPlatformAlias(receiverType)
		if !strings.EqualFold(canonical, receiverType) {
			candidates = resolveMemberMethods(model, canonical, method)
		}
	}
	if len(candidates) == 0 {
		return semaCollectionSignature{}, false
	}
	candidates = filterResolvedMethodsByReceiverMode(candidates, receiverMode)
	if len(candidates) == 0 {
		return semaCollectionSignature{}, false
	}
	if owner, ok := model.lookup(normalizeName(candidates[0].owner)); !ok || (!owner.dependency && !owner.sobject) {
		return semaCollectionSignature{}, false
	}
	returnType := strings.TrimSpace(candidates[0].member.Type)
	params := make([][]string, 0, len(candidates))
	seen := make(map[string]bool)
	for _, candidate := range candidates {
		memberParams := make([]string, 0, len(candidate.member.Parameters))
		for _, param := range candidate.member.Parameters {
			memberParams = append(memberParams, param.Type)
		}
		signature := strings.Join(memberParams, "\x00")
		if seen[signature] {
			continue
		}
		// Standard-platform overlays can describe one Salesforce overload with
		// different generic return spellings. Deduplicate by parameters before
		// comparing return types so that equivalent declarations do not reject
		// the call.
		seen[signature] = true
		memberReturn := strings.TrimSpace(candidate.member.Type)
		if memberReturn == "" {
			memberReturn = "void"
		}
		if returnType == "" {
			returnType = memberReturn
		} else if !strings.EqualFold(returnType, memberReturn) {
			// Overlays may also retain a richer return type on a distinct
			// overload. The call checker only needs the parameter set here; the
			// first return type remains the stable inference result.
		}
		params = append(params, memberParams)
	}
	if returnType == "" {
		returnType = "void"
	}
	return semaCollectionSignature{returnType: returnType, params: params}, true
}

// filterResolvedMethodsByReceiverMode returns read-only candidates. When all
// candidates match, it reuses the input slice.
func filterResolvedMethodsByReceiverMode(candidates []resolvedMember, receiverMode string) []resolvedMember {
	switch receiverMode {
	case "class", "instance", "super":
	default:
		return candidates
	}
	if len(candidates) == 0 {
		return []resolvedMember{}
	}
	wantStatic := receiverMode == "class"
	for i, candidate := range candidates {
		if hasModifier(candidate.member.Modifiers, "static") == wantStatic {
			continue
		}
		// The prefix already matches. Allocate only when filtering removes
		// something, leaving the input slice and candidate order untouched.
		filtered := make([]resolvedMember, 0, len(candidates)-1)
		filtered = append(filtered, candidates[:i]...)
		for _, remaining := range candidates[i+1:] {
			if hasModifier(remaining.member.Modifiers, "static") == wantStatic {
				filtered = append(filtered, remaining)
			}
		}
		return filtered
	}
	return candidates
}

// preferResolvedMethodsByReceiverMode excludes receiver-invalid overloads from
// resolution when at least one overload is valid for the receiver. When no
// overload is valid, it preserves the original candidates so callers can
// produce the existing static-access diagnostic instead of an unknown-call
// diagnostic.
func preferResolvedMethodsByReceiverMode(candidates []resolvedMember, receiverMode string) []resolvedMember {
	if filtered := filterResolvedMethodsByReceiverMode(candidates, receiverMode); len(filtered) != 0 {
		return filtered
	}
	return candidates
}

func semaCustomDataStaticMethodSignature(receiverType, method string) (semaCollectionSignature, bool) {
	receiverType = strings.TrimSpace(receiverType)
	if receiverType == "" {
		return semaCollectionSignature{}, false
	}
	key := normalizeName(receiverType)
	if !strings.HasSuffix(key, "__mdt") && !strings.HasSuffix(key, "__c") {
		return semaCollectionSignature{}, false
	}
	switch normalizeName(method) {
	case "getall":
		return semaCollectionSignature{returnType: "Map<String," + receiverType + ">", params: [][]string{{}}}, true
	case "getinstance", "getvalues":
		return semaCollectionSignature{returnType: receiverType, params: [][]string{{}, {"String"}, {"Id"}}}, true
	case "getorgdefaults":
		return semaCollectionSignature{returnType: receiverType, params: [][]string{{}}}, true
	}
	return semaCollectionSignature{}, false
}

func semaArgsMatchAny(params [][]string, args []string, model *semaTypeMemberView) bool {
	if len(params) == 0 {
		return len(args) == 0
	}
	for _, candidate := range params {
		if semaArgsMatch(candidate, args, model) {
			return true
		}
	}
	return false
}

func semaArgTypesContainNullish(argTypes []string) bool {
	for _, argType := range argTypes {
		if argType == "" || strings.EqualFold(argType, "null") {
			return true
		}
	}
	return false
}

func semaArgTypesContainUnknown(argTypes []string) bool {
	for _, argType := range argTypes {
		if argType == "" {
			return true
		}
	}
	return false
}

func semaSystemRunAsBlockCall(receiverType, method, callee string, args []ir.Expr) bool {
	if len(args) != 1 {
		return false
	}
	if strings.EqualFold(receiverType, "System") && strings.EqualFold(method, "runAs") {
		return true
	}
	receiver, method, ok := strings.Cut(callee, ".")
	return ok && strings.EqualFold(receiver, "System") && strings.EqualFold(method, "runAs")
}

func semaArgsMatch(params, args []string, model *semaTypeMemberView) bool {
	if len(params) != len(args) {
		return false
	}
	for i, param := range params {
		arg := args[i]
		if arg == "" || strings.EqualFold(arg, "null") {
			continue
		}
		if !semaAssignableToType(param, arg, model) {
			return false
		}
	}
	return true
}

func collectionCallDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, method string, argc, start, end int, source string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{
		Severity:     diagnostic.Error,
		Code:         "GLADESEMA023",
		Message:      fmt.Sprintf("%s %q has invalid collection call %q with %d argument(s)", member.Kind, member.Name, method, argc),
		File:         typ.File,
		Range:        semaRange(source, start, end),
		CallTokenEnd: semaCallTokenEnd(source, end-len(method), method),
	}
}

// semaCallTokenEnd identifies the method token even when the displayed
// diagnostic uses a different source range.
func semaCallTokenEnd(source string, start int, method string) int {
	end := start + len(method)
	if method == "" || start < 0 || end > len(source) || !strings.EqualFold(source[start:end], method) ||
		(start > 0 && isApexIdentifierChar(source[start-1])) {
		return 0
	}
	if next := semaQueryStart(source, end); next < len(source) && source[next] == '(' {
		return end
	}
	return 0
}

func collectionConstructorDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, typeName string, argc, start int, source string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{
		Severity: diagnostic.Error,
		Code:     "GLADESEMA025",
		Message:  fmt.Sprintf("%s %q has invalid %s initializer with %d argument(s)", member.Kind, member.Name, typeName, argc),
		File:     typ.File,
		Range:    semaRange(source, start, start+max(1, len(typeName))),
	}
}

func semaGenericBaseAndArgs(typeName string) (string, []string) {
	typeName = semaStripTypeModifiers(typeName)
	typeName = normalizeArrayType(typeName)
	typeName = strings.TrimSpace(typeName)
	open := strings.IndexByte(typeName, '<')
	if open < 0 || !strings.HasSuffix(typeName, ">") {
		return typeName, nil
	}
	base := strings.TrimSpace(typeName[:open])
	inner := strings.TrimSpace(typeName[open+1 : len(typeName)-1])
	if inner == "" {
		return base, nil
	}
	var args []string
	start := 0
	depth := 0
	for i, ch := range inner {
		switch ch {
		case '<':
			depth++
		case '>':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				args = append(args, strings.TrimSpace(inner[start:i]))
				start = i + 1
			}
		}
	}
	args = append(args, strings.TrimSpace(inner[start:]))
	return base, args
}

func normalizeArrayType(typeName string) string {
	typeName = semaStripTypeModifiers(typeName)
	typeName = strings.TrimSpace(typeName)
	if open := strings.LastIndexByte(typeName, '['); open > 0 && strings.HasSuffix(typeName, "]") {
		inner := strings.TrimSpace(typeName[open+1 : len(typeName)-1])
		if inner != "" {
			typeName = strings.TrimSpace(typeName[:open]) + "[]"
		}
	}
	for strings.HasSuffix(typeName, "[]") {
		typeName = "List<" + strings.TrimSpace(typeName[:len(typeName)-2]) + ">"
	}
	return typeName
}

func semaStripTypeModifiers(typeName string) string {
	for {
		trimmed := strings.TrimSpace(typeName)
		mod, rest, ok := strings.Cut(trimmed, " ")
		if !ok || !semaTypeModifier(mod) {
			return trimmed
		}
		typeName = rest
	}
}

func semaTypeModifier(word string) bool {
	switch normalizeName(word) {
	case "global", "public", "private", "protected", "static", "final", "virtual", "abstract", "override", "transient", "webservice", "testmethod":
		return true
	default:
		return false
	}
}

func semaIterableElementType(typeName string) (string, bool) {
	typeName = semaCanonicalPlatformAlias(typeName)
	if strings.EqualFold(typeName, "Database.QueryResult") {
		return "SObject", true
	}
	base, args := semaGenericBaseAndArgs(typeName)
	switch normalizeName(base) {
	case "list", "set":
		if len(args) == 1 {
			return args[0], true
		}
		return "", true
	case "iterable":
		if len(args) == 1 {
			return args[0], true
		}
		return "", true
	default:
		return "", false
	}
}

func semaIterableElementTypeInModel(typeName string, model *semaTypeMemberView) (string, bool) {
	if elementType, ok := semaIterableElementType(typeName); ok {
		return elementType, true
	}
	return semaIterableElementTypeInHierarchy(typeName, model, map[string]bool{})
}

// semaIterableElementTypeInHierarchy follows implemented and extended
// interfaces and superclasses, so an interface that extends an interface that
// extends Iterable<Object> is iterable.
func semaIterableElementTypeInHierarchy(typeName string, model *semaTypeMemberView, seen map[string]bool) (string, bool) {
	members, key, ok := semaLookupTypeMembers(model, typeName)
	if !ok || key == "" || seen[key] {
		return "", false
	}
	seen[key] = true
	for _, iface := range members.interfaces {
		base, args := semaGenericBaseAndArgs(iface)
		if strings.EqualFold(base, "Iterable") {
			if len(args) == 1 {
				return resolveNestedTypeReference(model, members.name, args[0]), true
			}
			return "", true
		}
	}
	for _, iface := range members.interfaces {
		if elementType, ok := semaIterableElementTypeInHierarchy(resolveNestedTypeReference(model, members.name, iface), model, seen); ok {
			return elementType, true
		}
	}
	if members.superClass != "" {
		return semaIterableElementTypeInHierarchy(resolveNestedTypeReference(model, members.name, members.superClass), model, seen)
	}
	return "", false
}

type semaReceiverWork struct {
	Units, Limit, Calls, InferenceEntries int
	StopSite                              string
}
type semaReceiverWorkFailure struct{ Reason string }

func (w *semaReceiverWork) add(n int) {
	if w == nil {
		return
	}
	if n < 0 {
		panic(semaReceiverWorkFailure{"negative work charge"})
	}
	w.Units += n
	if w.Units > w.Limit {
		panic(semaReceiverWorkFailure{"receiver work limit exceeded"})
	}
}
func (w *semaReceiverWork) inference() {
	if w == nil {
		return
	}
	w.InferenceEntries++
	panic(semaReceiverWorkFailure{"oversized receiver entered inference"})
}
func receiverWorkTrimSpace(s string, w *semaReceiverWork) string {
	w.add(len(s))
	return strings.TrimSpace(s)
}
func receiverWorkToLower(s string, w *semaReceiverWork) string {
	w.add(len(s))
	return strings.ToLower(s)
}
func receiverWorkFields(s string, w *semaReceiverWork) []string {
	w.add(len(s))
	return strings.Fields(s)
}
func receiverWorkLastIndex(s, needle string, w *semaReceiverWork) int {
	w.add(len(s) + len(needle))
	return strings.LastIndex(s, needle)
}
func receiverWorkLastIndexByte(s string, needle byte, w *semaReceiverWork) int {
	w.add(len(s))
	return strings.LastIndexByte(s, needle)
}
func receiverWorkCount(s, needle string, w *semaReceiverWork) int {
	w.add(len(s) + len(needle))
	return strings.Count(s, needle)
}
func receiverWorkEqualFold(a, b string, w *semaReceiverWork) bool {
	w.add(len(a) + len(b))
	return strings.EqualFold(a, b)
}

func semaChainedCallReceiver(body string, callStart int, scope map[string]string, model *semaTypeMemberView, currentType string) (string, string, bool) {
	return semaChainedCallReceiverWithWork(body, callStart, scope, model, currentType, nil)
}

func semaChainedCallReceiverWithWork(body string, callStart int, scope map[string]string, model *semaTypeMemberView, currentType string, work *semaReceiverWork) (string, string, bool) {
	if work != nil {
		work.Calls++
	}
	dot, ok := semaPreviousDottedChainDotWithWork(body, callStart, work)
	if !ok || dot < 1 {
		return "", "", false
	}
	methodStart := callStart
	methodEnd := callStart
	for methodEnd < len(body) && isIdentifierByte(body[methodEnd]) {
		work.add(1)
		methodEnd++
	}
	receiverEnd := dot - 1
	for receiverEnd >= 0 && isWhitespace(body[receiverEnd]) {
		work.add(1)
		receiverEnd--
	}
	if methodEnd == methodStart || receiverEnd < 0 || body[receiverEnd] != ')' {
		return "", "", false
	}
	open := matchingOpenParenBeforeWithWork(body, receiverEnd, work)
	if open < 0 {
		return "", "", false
	}
	receiverCallStart := open
	for receiverCallStart > 0 && isIdentifierByte(body[receiverCallStart-1]) {
		work.add(1)
		receiverCallStart--
	}
	exprStart := semaExpressionStartWithWork(body[:callStart], work)
	if exprStart > dot {
		return "", "", false
	}
	if semaHasUnmatchedCloseParenWithWork(body[exprStart:dot], work) {
		if newStart := semaLastNewExpressionStartWithWork(body[:exprStart], work); newStart >= 0 {
			exprStart = newStart
		}
	}
	fullReceiverExpr := receiverWorkTrimSpace(body[exprStart:dot], work)
	fullReceiverType := ""
	boundedFullReceiver := semaReceiverProbeIsBoundedWithWork(fullReceiverExpr, work)
	if boundedFullReceiver {
		work.inference()
		fullReceiverType = inferSemaArgTypeWithModel(fullReceiverExpr, scope, model)
	}
	if receiverCallStart > exprStart && receiverCallStart < open && !semaReceiverCallLooksLikeConstructorWithWork(body[exprStart:receiverCallStart], work) {
		if semaReceiverCallStartDropsDottedReceiverWithWork(body, receiverCallStart, work) {
			if fullReceiverType == "" && !boundedFullReceiver {
				if work != nil {
					work.StopSite = "oversized-dotted-fallback"
				}
				return "", "", false
			}
		} else {
			exprStart = receiverCallStart
		}
	}
	if work != nil {
		panic(semaReceiverWorkFailure{"oversized receiver missed fallback"})
	}
	if exprStart > open {
		exprStart = semaExpressionStart(body[:open])
	}
	if exprStart > dot {
		return "", "", false
	}
	receiverExpr := strings.TrimSpace(body[exprStart:dot])
	receiverExpr = strings.TrimSpace(strings.TrimPrefix(receiverExpr, "return "))
	receiverExpr = strings.TrimSpace(strings.TrimPrefix(receiverExpr, "!"))
	receiverExpr = semaTrimLeadingCast(receiverExpr)
	receiverType := fullReceiverType
	if receiverType == "" || !strings.EqualFold(receiverExpr, fullReceiverExpr) {
		if !semaReceiverProbeIsBounded(receiverExpr) {
			return "", "", false
		}
		receiverType = inferSemaArgTypeWithModel(receiverExpr, scope, model)
	}
	if receiverType == "" {
		if method, args, ok := splitBareSemaCall(receiverExpr); ok {
			receiverType = semaResolvedCallReturnType(model, currentType, method, args, scope, "implicit")
		}
	}
	if receiverType == "" {
		receiverType = semaConstructorReceiverType(receiverExpr)
	}
	if receiverType == "" {
		return "", "", false
	}
	return receiverType, body[methodStart:methodEnd], true
}

func semaReceiverProbeIsBounded(expr string) bool {
	return semaReceiverProbeIsBoundedWithWork(expr, nil)
}

func semaReceiverProbeIsBoundedWithWork(expr string, work *semaReceiverWork) bool {
	if len(expr) > 512 {
		return false
	}
	return receiverWorkCount(expr, "(", work) <= 8
}

func semaHasUnmatchedCloseParen(expr string) bool {
	return semaHasUnmatchedCloseParenWithWork(expr, nil)
}

func semaHasUnmatchedCloseParenWithWork(expr string, work *semaReceiverWork) bool {
	depth := 0
	for i := len(expr) - 1; i >= 0; i-- {
		work.add(1)
		switch expr[i] {
		case ')':
			depth++
		case '(':
			if depth == 0 {
				return false
			}
			depth--
		}
	}
	return depth > 0
}

func semaLastNewExpressionStart(prefix string) int {
	return semaLastNewExpressionStartWithWork(prefix, nil)
}

func semaLastNewExpressionStartWithWork(prefix string, work *semaReceiverWork) int {
	lower := receiverWorkToLower(prefix, work)
	for idx := receiverWorkLastIndex(lower, "new ", work); idx >= 0; idx = receiverWorkLastIndex(lower[:idx], "new ", work) {
		work.add(1)
		if idx == 0 || !isIdentifierByte(lower[idx-1]) {
			return idx
		}
	}
	return -1
}

func semaReceiverCallLooksLikeConstructor(prefix string) bool {
	return semaReceiverCallLooksLikeConstructorWithWork(prefix, nil)
}

func semaReceiverCallLooksLikeConstructorWithWork(prefix string, work *semaReceiverWork) bool {
	fields := receiverWorkFields(receiverWorkTrimSpace(prefix, work), work)
	return len(fields) > 0 && receiverWorkEqualFold(fields[len(fields)-1], "new", work)
}

func semaReceiverCallStartDropsDottedReceiver(body string, receiverCallStart int) bool {
	return semaReceiverCallStartDropsDottedReceiverWithWork(body, receiverCallStart, nil)
}

func semaReceiverCallStartDropsDottedReceiverWithWork(body string, receiverCallStart int, work *semaReceiverWork) bool {
	before := receiverCallStart - 1
	for before >= 0 && isWhitespace(body[before]) {
		work.add(1)
		before--
	}
	return before >= 0 && body[before] == '.'
}

func semaTrimLeadingCast(expr string) string {
	if _, value, ok := splitSemaCast(strings.TrimSpace(expr)); ok {
		return value
	}
	return expr
}

func semaConstructorReceiverType(expr string) string {
	expr = strings.TrimSpace(expr)
	if !semaHasLowerPrefix(expr, "new ") {
		return ""
	}
	typ := strings.TrimSpace(expr[len("new "):])
	angleDepth := 0
	for i := 0; i < len(typ); i++ {
		switch typ[i] {
		case '\'':
			i = skipSemaString(typ, i)
		case '<':
			angleDepth++
		case '>':
			if angleDepth > 0 {
				angleDepth--
			}
		case '(', '{':
			if angleDepth != 0 {
				continue
			}
			closeByte := byte(')')
			if typ[i] == '{' {
				closeByte = '}'
			}
			depth := 0
			for j := i; j < len(typ); j++ {
				switch typ[j] {
				case '\'':
					j = skipSemaString(typ, j)
				case typ[i]:
					depth++
				case closeByte:
					depth--
					if depth == 0 {
						if strings.TrimSpace(typ[j+1:]) != "" {
							return ""
						}
						return strings.TrimSpace(typ[:i])
					}
				}
			}
			return ""
		}
	}
	return typ
}

func semaLooksLikeDottedCall(body string, callStart int) bool {
	_, ok := semaPreviousDottedChainDot(body, callStart)
	return ok
}

func semaPreviousDottedChainDot(body string, callStart int) (int, bool) {
	return semaPreviousDottedChainDotWithWork(body, callStart, nil)
}

func semaPreviousDottedChainDotWithWork(body string, callStart int, work *semaReceiverWork) (int, bool) {
	i := callStart - 1
	for i >= 0 && isWhitespace(body[i]) {
		work.add(1)
		i--
	}
	if i >= 0 && body[i] == '.' {
		return i, true
	}
	if dot := semaDotBeforeTrailingLineCommentWithWork(body, i, work); dot >= 0 {
		return dot, true
	}
	return -1, false
}

func semaDotBeforeTrailingLineComment(body string, end int) int {
	return semaDotBeforeTrailingLineCommentWithWork(body, end, nil)
}

func semaDotBeforeTrailingLineCommentWithWork(body string, end int, work *semaReceiverWork) int {
	if end < 0 || end >= len(body) {
		return -1
	}
	lineStart := receiverWorkLastIndexByte(body[:end+1], '\n', work) + 1
	comment := receiverWorkLastIndex(body[lineStart:end+1], "//", work)
	if comment < 0 {
		return -1
	}
	i := lineStart + comment - 1
	for i >= lineStart && isWhitespace(body[i]) {
		work.add(1)
		i--
	}
	if i >= lineStart && body[i] == '.' {
		return i
	}
	return -1
}

func semaChainedCallReceiverNear(body string, pos int, method string, scope map[string]string, model *semaTypeMemberView, currentType string) (string, string, bool) {
	if receiverType, chainedMethod, ok := semaChainedCallReceiver(body, pos, scope, model, currentType); ok && strings.EqualFold(chainedMethod, method) {
		return receiverType, chainedMethod, true
	}
	start := pos - len(method) - 2
	if start < 0 {
		start = 0
	}
	end := pos + 256
	if end > len(body) {
		end = len(body)
	}
	if start > len(body) {
		start = len(body)
	}
	if receiverType, chainedMethod, ok := semaChainedCallReceiverInRange(body, start, end, method, scope, model, currentType); ok {
		return receiverType, chainedMethod, true
	}
	return semaChainedCallReceiverInRange(body, 0, len(body), method, scope, model, currentType)
}

func semaChainedCallReceiverInRange(body string, start, end int, method string, scope map[string]string, model *semaTypeMemberView, currentType string) (string, string, bool) {
	needle := method
	search := body[start:end]
	for offset := 0; ; {
		idx := strings.Index(search[offset:], needle)
		if idx < 0 {
			return "", "", false
		}
		callStart := start + offset + idx
		beforeOK := callStart == 0 || !isIdentifierByte(body[callStart-1])
		after := callStart + len(needle)
		for after < len(body) && (body[after] == ' ' || body[after] == '\t' || body[after] == '\r' || body[after] == '\n') {
			after++
		}
		if beforeOK && after < len(body) && body[after] == '(' {
			if receiverType, chainedMethod, ok := semaChainedCallReceiver(body, callStart, scope, model, currentType); ok && strings.EqualFold(chainedMethod, method) {
				return receiverType, chainedMethod, true
			}
		}
		offset += idx + len(needle)
		if offset >= len(search) {
			return "", "", false
		}
	}
}

func semaSourceHasDottedCall(body, method string) bool {
	needle := method
	for offset := 0; ; {
		idx := strings.Index(body[offset:], needle)
		if idx < 0 {
			return false
		}
		callStart := offset + idx
		before := callStart - 1
		for before >= 0 && isWhitespace(body[before]) {
			before--
		}
		after := callStart + len(needle)
		for after < len(body) && isWhitespace(body[after]) {
			after++
		}
		if before >= 0 && body[before] == '.' && after < len(body) && body[after] == '(' {
			return true
		}
		offset = callStart + len(needle)
		if offset >= len(body) {
			return false
		}
	}
}

func semaExpressionStart(expr string) int {
	return semaExpressionStartWithWork(expr, nil)
}

func semaExpressionStartWithWork(expr string, work *semaReceiverWork) int {
	depth := 0
	angleDepth := 0
	for i := len(expr) - 1; i >= 0; i-- {
		work.add(1)
		switch expr[i] {
		case ')', ']', '}':
			depth++
		case '(', '[', '{':
			if depth > 0 {
				depth--
				continue
			}
			return i + 1
		case '>':
			if depth == 0 && (i == 0 || expr[i-1] != '=') {
				angleDepth++
			}
		case '<':
			if depth == 0 && angleDepth > 0 {
				angleDepth--
			} else if depth == 0 && i+1 < len(expr) && expr[i+1] != '=' {
				return i + 1
			}
		case ';':
			if depth == 0 && angleDepth == 0 {
				return i + 1
			}
		case '\n':
			if depth == 0 && angleDepth == 0 && semaContinuesWithDotWithWork(expr, i+1, work) {
				continue
			}
			if depth == 0 && angleDepth == 0 && semaPreviousLineContinuesWithDotWithWork(expr, i-1, work) {
				continue
			}
			if depth == 0 && angleDepth == 0 && semaPreviousNonWhitespaceByteWithWork(expr, i-1, work) == '(' {
				continue
			}
			if angleDepth == 0 {
				return i + 1
			}
		case ',':
			if depth == 0 && angleDepth == 0 {
				return i + 1
			}
		case '?', ':':
			if depth == 0 && angleDepth == 0 {
				return i + 1
			}
		case '+', '*', '/', '%':
			if depth == 0 && angleDepth == 0 {
				return i + 1
			}
		case '&', '|':
			if depth == 0 && angleDepth == 0 {
				return i + 1
			}
		case '!':
			if depth == 0 && angleDepth == 0 {
				return i + 1
			}
		case '-':
			if depth == 0 && angleDepth == 0 && i > 0 && !strings.ContainsRune("([{=,:?+-*/%&|", rune(expr[i-1])) {
				return i + 1
			}
		case '=':
			if depth == 0 && angleDepth == 0 && i+1 < len(expr) && expr[i+1] == '>' {
				return i + 2
			}
			if depth == 0 && angleDepth == 0 && (i == 0 || expr[i-1] != '!' && expr[i-1] != '=' && expr[i-1] != '<' && expr[i-1] != '>') {
				return i + 1
			}
		}
	}
	return 0
}

func semaContinuesWithDot(expr string, start int) bool {
	return semaContinuesWithDotWithWork(expr, start, nil)
}

func semaContinuesWithDotWithWork(expr string, start int, work *semaReceiverWork) bool {
	for i := start; i < len(expr); i++ {
		work.add(1)
		if isWhitespace(expr[i]) {
			continue
		}
		return expr[i] == '.'
	}
	return false
}

func semaPreviousLineContinuesWithDot(expr string, end int) bool {
	return semaPreviousLineContinuesWithDotWithWork(expr, end, nil)
}

func semaPreviousLineContinuesWithDotWithWork(expr string, end int, work *semaReceiverWork) bool {
	i := end
	for i >= 0 && isWhitespace(expr[i]) {
		work.add(1)
		i--
	}
	if i >= 0 && expr[i] == '.' {
		return true
	}
	return semaDotBeforeTrailingLineCommentWithWork(expr, i, work) >= 0
}

func semaPreviousNonWhitespaceByte(expr string, start int) byte {
	return semaPreviousNonWhitespaceByteWithWork(expr, start, nil)
}

func semaPreviousNonWhitespaceByteWithWork(expr string, start int, work *semaReceiverWork) byte {
	for i := start; i >= 0; i-- {
		work.add(1)
		if isWhitespace(expr[i]) {
			continue
		}
		return expr[i]
	}
	return 0
}

func isIdentifierByte(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') || b == '_'
}

func isWhitespace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f'
}

func unknownCallDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, callee string, start, end int, source string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{
		Severity: diagnostic.Error,
		Code:     "GLADESEMA008",
		Message:  fmt.Sprintf("%s %q calls unknown method %q", member.Kind, member.Name, callee),
		File:     typ.File,
		Range:    semaRange(source, start, end),
	}
}

func semaKnownAddressValueCall(callee string) bool {
	parts := strings.Split(strings.TrimSpace(callee), ".")
	if len(parts) < 2 {
		return false
	}
	method := normalizeName(parts[len(parts)-1])
	switch method {
	case "getstreet", "getcity", "getstate", "getstatecode", "getpostalcode", "getcountry", "getcountrycode", "getlatitude", "getlongitude", "getgeocodeaccuracy", "clone":
		return strings.HasSuffix(normalizeName(parts[len(parts)-2]), "address")
	default:
		return false
	}
}

func (a *Analyzer) addKnown(name string, kind TypeKind, source string) {
	if name == "" {
		return
	}
	key := normalizeName(name)
	if _, exists := a.known[key]; exists {
		return
	}
	a.known[key] = TypeReference{Name: name, Kind: kind, Source: source}
}

func (a *Analyzer) hasKnown(name string) bool {
	if name == "" {
		return true
	}
	if reference, ok := a.known[a.canonicalName(name)]; ok {
		if semaAPI67RejectedPlatformType(name) && reference.Kind == TypePlatform {
			return false
		}
		return true
	}
	if a.namedApexReferenceObjects {
		if _, ok := semaNamedApexReferenceObjectName(name); ok {
			return true
		}
	}
	// Reference targets do not become Apex types through Schema's permissive
	// namespace fallbacks. Exact project declarations above retain precedence.
	if target, qualified := semaSchemaQualifiedTypeName(name); qualified && storage.IsReferenceOnlyStandardObject(target) {
		return false
	}
	if semaFormulaEvalQualifiedType(name) {
		return false
	}
	if semaAPI67RejectedPlatformType(name) {
		return false
	}
	canonical := semaCanonicalPlatformAlias(name)
	if !strings.EqualFold(canonical, name) {
		if _, ok := a.known[a.canonicalName(canonical)]; ok {
			return true
		}
	}
	if a.hasExternalDependencyName(name) || semaLooksLikeUnconfiguredManagedPackageType(name) {
		return true
	}
	if semaIsExternalManagedPackageAPIName(a.namespace, name) {
		// Declared nowhere, the prefix stands for the project's own object.
		if a.sourceNamespaces[normalizeName(semaNamespaceFromAPIName(name))] || !localSchemaPrefix("", a.declaredPackages, name) {
			return true
		}
		local, ok := a.known[a.canonicalName(semaSchemaLocalAPIName(name))]
		return !ok || local.Kind != TypeSchema
	}
	if a.namespace != "" {
		if _, ok := a.known[a.canonicalName(a.namespace+"."+name)]; ok {
			return true
		}
		if namespaced, ok := semaProjectNamespacedAPIName(a.namespace, name); ok {
			if _, ok := a.known[a.canonicalName(namespaced)]; ok {
				return true
			}
		}
		ns := a.canonicalName(a.namespace)
		prefix := ns + "."
		normalized := a.canonicalName(name)
		if strings.HasPrefix(normalized, prefix) {
			if _, ok := a.known[strings.TrimPrefix(normalized, prefix)]; ok {
				return true
			}
		}
		metadataPrefix := ns + "__"
		if local, ok := strings.CutPrefix(normalized, metadataPrefix); ok && !storage.IsStandardFeedTypeName(local) {
			if _, ok := a.known[local]; ok {
				return true
			}
		}
	}
	parts := strings.Split(name, ".")
	if len(parts) > 1 {
		_, ok := a.known[a.canonicalName(parts[0])]
		return ok
	}
	return false
}

func (a *Analyzer) hasExternalDependencyName(name string) bool {
	normalized := a.canonicalName(name)
	for namespace := range a.deps {
		if strings.HasPrefix(normalized, namespace+".") || strings.HasPrefix(normalized, namespace+"__") {
			return true
		}
	}
	return false
}

func (a *Analyzer) canonicalName(name string) string {
	if a == nil || a.canonicalNames == nil {
		return normalizeName(name)
	}
	return a.canonicalNames.canonical(name)
}

func semaLooksLikeUnconfiguredManagedPackageType(name string) bool {
	parts := strings.Split(strings.TrimSpace(name), ".")
	if len(parts) < 2 {
		return false
	}
	root := strings.TrimSpace(parts[0])
	typeName := strings.TrimSpace(parts[1])
	if len(root) < 2 || len(typeName) == 0 || !isUpperASCII(typeName[0]) {
		return false
	}
	for _, r := range root {
		if (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '_' {
			if r < 'a' || r > 'z' {
				return false
			}
		}
	}
	return true
}

func isUpperASCII(b byte) bool {
	return b >= 'A' && b <= 'Z'
}

func semaProjectNamespacedAPIName(namespace, name string) (string, bool) {
	if namespace == "" || name == "" || !semaIsCustomAPIName(name) || semaHasNamespaceToken(name) {
		return "", false
	}
	return namespace + "__" + name, true
}

func semaProjectLocalAPIName(namespace, name string) (string, bool) {
	if namespace == "" || name == "" || !semaIsCustomAPIName(name) || !semaHasNamespaceToken(name) {
		return "", false
	}
	prefix := namespace + "__"
	if len(name) <= len(prefix) || !strings.EqualFold(name[:len(prefix)], prefix) {
		return "", false
	}
	local := name[len(prefix):]
	return local, !storage.IsStandardFeedTypeName(local)
}

func semaOwnerNamespacedAPIName(ownerName, name string) (string, bool) {
	namespace := semaNamespaceFromAPIName(ownerName)
	if namespace == "" {
		return "", false
	}
	return semaProjectNamespacedAPIName(namespace, name)
}

func semaNamespaceFromAPIName(name string) string {
	if !semaIsCustomAPIName(name) {
		return ""
	}
	first := strings.Index(name, "__")
	last := strings.LastIndex(name, "__")
	if first <= 0 || first >= last {
		return ""
	}
	return name[:first]
}

func semaIsExternalManagedPackageAPIName(projectNamespace, name string) bool {
	namespace := semaNamespaceFromAPIName(name)
	if namespace == "" {
		return false
	}
	return projectNamespace == "" || !strings.EqualFold(projectNamespace, namespace)
}

func semaIsCustomAPIName(name string) bool {
	name = strings.TrimSpace(name)
	return semaHasAPISuffixFold(name, "__c") ||
		semaHasAPISuffixFold(name, "__r") ||
		semaHasAPISuffixFold(name, "__e") ||
		semaHasAPISuffixFold(name, "__mdt") ||
		semaHasAPISuffixFold(name, "__b") ||
		semaHasAPISuffixFold(name, "__s") ||
		semaHasAPISuffixFold(name, "__feed") && !storage.IsStandardFeedTypeName(name) ||
		semaHasAPISuffixFold(name, "__share")
}

func semaHasNamespaceToken(name string) bool {
	first := strings.Index(name, "__")
	last := strings.LastIndex(name, "__")
	return first > 0 && first < last
}

func hasAnyModifier(modifiers []string, left, right string) bool {
	return hasModifier(modifiers, left) && hasModifier(modifiers, right)
}

func hasEitherModifier(modifiers []string, left, right string) bool {
	return hasModifier(modifiers, left) || hasModifier(modifiers, right)
}

func hasAnyAnnotation(modifiers []string, names ...string) bool {
	for _, name := range names {
		if hasModifier(modifiers, name) {
			return true
		}
	}
	return false
}

func hasModifier(modifiers []string, expected string) bool {
	for _, modifier := range modifiers {
		if strings.EqualFold(modifierName(modifier), expected) {
			return true
		}
	}
	return false
}

func modifierName(modifier string) string {
	modifier = strings.TrimPrefix(strings.TrimSpace(modifier), "@")
	if idx := strings.IndexByte(modifier, '('); idx >= 0 {
		modifier = modifier[:idx]
	}
	return modifier
}

func (a *Analyzer) exportKnownTypes() map[string]TypeReference {
	// Keys are normalized from ref.Name, so each exported name is unique.
	out := make(map[string]TypeReference, len(a.known))
	for _, ref := range a.known {
		out[ref.Name] = ref
	}
	return out
}

var (
	typeIdentifierPattern          = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*(?:\.[A-Za-z_][A-Za-z0-9_]*)*`)
	typeReferencePattern           = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.]*(?:\s*<[^;=(){}]+>)?(?:\s*\[\s*\])*$`)
	lineLocalDeclPattern           = regexp.MustCompile(`(?m)^\s*(?:(?i:final|transient)\s+)?([A-Za-z_][A-Za-z0-9_.]*(?:\s*<[^;=(){}]+>)?(?:\s*\[\s*\])*)\s+([A-Za-z_][A-Za-z0-9_]*)\s*(?:,|=|;)`)
	wrappedLocalDeclPattern        = regexp.MustCompile(`(?m)^\s*(?:(?i:final|transient)\s+)?([A-Za-z_][^\n;=(){}]+)[ \t]*\r?\n\s+([A-Za-z_][A-Za-z0-9_]*)\s*=`)
	noSpaceGenericLocalDeclPattern = regexp.MustCompile(`(?m)(?:^|[;\n])\s*(?:(?i:final|transient)\s+)?([A-Za-z_][A-Za-z0-9_.]*(?:\s*<[^;=(){}]+>|(?:\s*\[\s*\])+))([A-Za-z_][A-Za-z0-9_]*)\s*(?:,|=|;)`)
	localDeclPattern               = regexp.MustCompile(`(?m)(?:^|[;{}\n])\s*(?:(?i:final|transient)\s+)?([A-Za-z_][A-Za-z0-9_.]*(?:\s*<[^;=(){}]+>)?(?:\s*\[\s*\])*)\s+([A-Za-z_][A-Za-z0-9_]*)\s*(?:,|=|;)`)
	enhancedForLocalPattern        = regexp.MustCompile(`(?im)\bfor\s*\(\s*(?:final\s+)?([A-Za-z_][A-Za-z0-9_.]*(?:\s*<[^;=(){}]+>)?(?:\s*\[\s*\])*)\s+([A-Za-z_][A-Za-z0-9_]*)\s*:`)
	forHeaderPattern               = regexp.MustCompile(`(?i)\bfor\s*\(`)
	catchLocalPattern              = regexp.MustCompile(`(?im)\bcatch\s*\(\s*([A-Za-z_][A-Za-z0-9_.]*(?:\s*\|\s*[A-Za-z_][A-Za-z0-9_.]*)*)\s+([A-Za-z_][A-Za-z0-9_]*)\s*\)`)
	assignmentPattern              = regexp.MustCompile(`(?m)(?:^|[;{}\n])\s*([A-Za-z_][A-Za-z0-9_]*)\s=`)
	dottedAssignmentPattern        = regexp.MustCompile(`\b([A-Za-z_][A-Za-z0-9_]*)\.([A-Za-z_][A-Za-z0-9_]*)\s=`)
	callPattern                    = regexp.MustCompile(`\b([A-Za-z_][A-Za-z0-9_]*(?:\.[A-Za-z_][A-Za-z0-9_]*)*)\s*\(`)
	constructorPattern             = regexp.MustCompile(`(?i)\bnew\s+([A-Za-z_][A-Za-z0-9_.]*(?:\s*<[^;=(){}]+>)?)\s*\(`)
	newExprPattern                 = regexp.MustCompile(`(?is)^new\s+([A-Za-z_][A-Za-z0-9_.]*(?:\s*<[^;=(){}]+>)?(?:\s*\[\s*\])*)\s*(?:\([^)]*\)|\{.*\})\s*$`)
	newExprSObjectFieldArgPattern  = regexp.MustCompile(`(?is)\(\s*[A-Za-z_][A-Za-z0-9_]*\s*=[^=]`)
	decimalLiteralPattern          = regexp.MustCompile(`^-?(?:[0-9]+\.[0-9]*|[0-9]*\.[0-9]+)$`)
	intLiteralPattern              = regexp.MustCompile(`^-?[0-9]+$`)
	returnPattern                  = regexp.MustCompile(`(?is)(?:^|[;{}\n])\s*return(?:\s+([^;\s][^;]*)|(\([^;]+))?\s*;`)
	trailingThrowPattern           = regexp.MustCompile(`(?is)(?:^|[;{}\n])\s*throw\s+[^;]+;\s*$`)
	simpleIdentifierPattern        = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

func semaRange(source string, start, end int) *diagnostic.Range {
	if start < 0 || end < start || start > len(source) {
		return nil
	}
	if end > len(source) {
		end = len(source)
	}
	first := semaPosition(source, start)
	last := diagnostic.Position{Line: first.Line, Column: first.Column + end - start, Offset: end}
	if span := source[start:end]; strings.Contains(span, "\n") {
		last.Line += strings.Count(span, "\n")
		last.Column = len(span) - strings.LastIndexByte(span, '\n')
	}
	return &diagnostic.Range{Start: first, End: last}
}

func semaPosition(source string, offset int) diagnostic.Position {
	if offset < 0 {
		offset = 0
	}
	if offset > len(source) {
		offset = len(source)
	}
	before := source[:offset]
	return diagnostic.Position{Line: 1 + strings.Count(before, "\n"), Column: offset - strings.LastIndexByte(before, '\n'), Offset: offset}
}

type semaToken struct {
	text       string
	start, end int
}

func constructorTypes(body string) []semaToken {
	matches := semaConstructorMatches(body)
	out := make([]semaToken, 0, len(matches))
	ignored := newSemaIgnoredText(body)
	for _, match := range matches {
		if ignored.contains(match[0]) {
			continue
		}
		out = append(out, semaToken{text: strings.TrimSpace(body[match[2]:match[3]]), start: match[2], end: match[3]})
	}
	return out
}

type semaArg struct {
	text       string
	start, end int
}

func semaStatementEnd(body string, start int) int {
	depth := 0
	for i := start; i < len(body); i++ {
		switch body[i] {
		case '/':
			if end, ok := skipSemaComment(body, i); ok {
				i = end
			}
		case '\'':
			i = skipSemaString(body, i)
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		case ';':
			if depth == 0 {
				return i
			}
		}
	}
	return len(body)
}

func semaLocalInitializerEnd(body string, start int) int {
	parens, brackets, braces, angles := 0, 0, 0, 0
	for i := start; i < len(body); i++ {
		switch body[i] {
		case '/':
			if end, ok := skipSemaComment(body, i); ok {
				i = end
			}
		case '\'':
			i = skipSemaString(body, i)
		case '(':
			parens++
		case ')':
			if parens > 0 {
				parens--
			}
		case '[':
			brackets++
		case ']':
			if brackets > 0 {
				brackets--
			}
		case '{':
			braces++
		case '}':
			if braces > 0 {
				braces--
			}
		case '<':
			if parens == 0 && brackets == 0 && braces == 0 && looksLikeSemaGenericOpen(body, i) {
				angles++
			}
		case '>':
			if parens == 0 && brackets == 0 && braces == 0 && angles > 0 {
				angles--
			}
		case ',', ';':
			if parens == 0 && brackets == 0 && braces == 0 && angles == 0 {
				return i
			}
		}
	}
	return len(body)
}

func inferSemaArgType(arg string, scope map[string]string) string {
	arg = strings.TrimSpace(arg)
	if arg == "" {
		return ""
	}
	if strings.HasPrefix(arg, "!") && strings.EqualFold(inferSemaArgType(strings.TrimSpace(arg[1:]), scope), "Boolean") {
		return "Boolean"
	}
	if _, _, ok := splitSemaInstanceOf(arg); ok {
		return "Boolean"
	}
	if match := semaConstruction(arg); len(match) == 2 {
		return match[1]
	}
	if strings.HasSuffix(arg, ".class") {
		return "Type"
	}
	if strings.HasPrefix(arg, "'") {
		return "String"
	}
	if literalType := semaKeywordLiteralType(arg); literalType != "" {
		return literalType
	}
	if semaDecimalLiteral(arg) {
		return "Decimal"
	}
	if semaIntLiteral(arg) {
		return "Integer"
	}
	// NATIVE Double constructor arguments testdata/receiver_calls/org.tsv:102-105,126-129
	if n := len(arg) - 1; n > 0 && (arg[n] == 'D' || arg[n] == 'd') && (semaDecimalLiteral(arg[:n]) || semaIntLiteral(arg[:n])) {
		return "Double"
	}
	if len(arg) > 1 && strings.EqualFold(arg[len(arg)-1:], "l") && semaIntLiteral(arg[:len(arg)-1]) {
		return "Long"
	}
	if typ := inferSemaBinaryType(arg, scope); typ != "" {
		return typ
	}
	if typ, ok := scope[normalizeName(arg)]; ok {
		return typ
	}
	if receiver, name, ok := strings.Cut(arg, "."); ok && strings.EqualFold(receiver, "Page") && semaPageReferenceTokenName(name) {
		return "PageReference"
	}
	return ""
}

func semaPageReferenceTokenName(name string) bool {
	name = strings.TrimSpace(name)
	return name != "" && !strings.ContainsAny(name, "().[]{}")
}

func semaLeadingTypeToken(text string) string {
	depth := 0
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '<':
			depth++
		case '>':
			if depth > 0 {
				depth--
			}
		case '[', ']':
			continue
		default:
			if depth == 0 && !isSemaIdentifierChar(text[i]) {
				return strings.TrimSpace(text[:i])
			}
		}
	}
	return strings.TrimSpace(text)
}

func semaKeywordLiteralType(arg string) string {
	switch strings.ToLower(strings.TrimSpace(arg)) {
	case "true", "false":
		return "Boolean"
	case "null":
		return "null"
	default:
		return ""
	}
}

func inferSemaBinaryType(arg string, scope map[string]string) string {
	for _, op := range []string{"&&", "||"} {
		if left, right, ok := splitSemaBinary(arg, op); ok {
			if strings.EqualFold(inferSemaArgType(left, scope), "Boolean") && strings.EqualFold(inferSemaArgType(right, scope), "Boolean") {
				return "Boolean"
			}
			return ""
		}
	}
	for _, op := range []string{"<<", ">>", ">>>", "|", "&", "^"} {
		left, right, ok := splitSemaBinary(arg, op)
		if !ok {
			continue
		}
		return ir.IntegralResultType(inferSemaArgType(left, scope), inferSemaArgType(right, scope))
	}
	for _, op := range []string{"==", "!=", "<=", ">=", "<", ">"} {
		if _, _, ok := splitSemaBinary(arg, op); ok {
			return "Boolean"
		}
	}
	for _, op := range []string{"+", "-", "*", "/"} {
		left, right, ok := splitSemaBinary(arg, op)
		if !ok {
			continue
		}
		leftType := inferSemaArgType(left, scope)
		rightType := inferSemaArgType(right, scope)
		if op == "+" && (strings.EqualFold(leftType, "String") || strings.EqualFold(rightType, "String")) {
			return "String"
		}
		if ir.IsNumericType(leftType) && ir.IsNumericType(rightType) {
			return ir.NumericResultType(leftType, rightType)
		}
	}
	return ""
}

func isSemaConstructorCallAt(body string, start int) bool {
	i := start - 1
	for i >= 0 && (body[i] == ' ' || body[i] == '\t' || body[i] == '\r' || body[i] == '\n') {
		i--
	}
	if i < 0 {
		return false
	}
	end := i + 1
	for i >= 0 && isSemaIdentifierChar(body[i]) {
		i--
	}
	if !strings.EqualFold(body[i+1:end], "new") {
		return false
	}
	return i < 0 || !isSemaIdentifierChar(body[i])
}

func isSemaIdentifierChar(ch byte) bool {
	return ch == '_' || ch == '$' || ch == '.' || (ch >= '0' && ch <= '9') || (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z')
}

func isLikelyTypeReference(text string) bool {
	text = strings.TrimSpace(text)
	if semaHasLowerSuffix(text, ".class") {
		text = strings.TrimSpace(text[:len(text)-len(".class")])
	}
	base, _ := semaGenericBaseAndArgs(text)
	switch normalizeName(base) {
	case "list", "set", "map", "iterable", "iterator":
		return semaTypeReference(text)
	}
	return text != "" && text[0] >= 'A' && text[0] <= 'Z' && semaTypeReference(text)
}

func isSemaKeyword(text string) bool {
	switch normalizeName(text) {
	case "return", "throw", "if", "for", "while", "switch", "catch", "else", "do", "when", "on",
		"insert", "update", "upsert", "delete", "undelete", "merge":
		return true
	default:
		return false
	}
}

func isSemaBuiltinType(typeName string) bool {
	typeName = strings.TrimSpace(typeName)
	if i := strings.IndexByte(typeName, '<'); i >= 0 {
		typeName = typeName[:i]
	}
	if strings.Contains(typeName, ".") {
		return false
	}
	for _, known := range builtinTypes {
		if strings.EqualFold(typeName, known) {
			return true
		}
	}
	for _, known := range platformTypes {
		if strings.EqualFold(typeName, known) {
			return true
		}
	}
	return false
}

func semaKnownPlatformTypeReceiver(typeName string) bool {
	return semaPlatformNames.knownReceiver(typeName)
}

func semaKnownPlatformTypeReceiverUncached(typeName string) bool {
	typeName = strings.TrimSpace(typeName)
	if typeName == "" || strings.ContainsAny(typeName, "()[]{};=,+-*/%&|?:") {
		return false
	}
	canonical := semaCanonicalPlatformAliasUncached(typeName)
	for _, known := range platformTypes {
		if typeName == known {
			return true
		}
		if lastDot := strings.LastIndex(known, "."); lastDot >= 0 && typeName == known[lastDot+1:] {
			return true
		}
		if strings.Contains(typeName, ".") && canonical == known {
			return true
		}
	}
	return false
}

func semaPlatformReceiverSpellingMatches(receiver string, members typeMembers) bool {
	if !members.dependency || !semaKnownPlatformTypeReceiver(members.name) {
		return true
	}
	receiver = strings.TrimSpace(receiver)
	if strings.EqualFold(receiver, members.name) {
		return true
	}
	canonical := semaCanonicalPlatformAlias(members.name)
	if strings.EqualFold(receiver, canonical) {
		return true
	}
	if lastDot := strings.LastIndex(canonical, "."); lastDot >= 0 && strings.EqualFold(receiver, canonical[lastDot+1:]) {
		return true
	}
	if strings.Contains(receiver, ".") && strings.EqualFold(semaCanonicalPlatformAlias(receiver), canonical) {
		return true
	}
	return false
}

func isCollectionType(name string) bool {
	name = strings.TrimSpace(name)
	if len(name) == 3 && (semaFoldAt(name, 0, "map") || semaFoldAt(name, 0, "set")) || len(name) == 4 && semaFoldAt(name, 0, "list") {
		return true
	}
	for i := 0; i < len(name); i++ {
		if name[i] >= utf8.RuneSelf {
			lower := normalizeName(name)
			return lower == "list" || lower == "set" || lower == "map"
		}
	}
	return false
}

func normalizeName(name string) string {
	return semaNormalizedNames.canonical(name)
}

func normalizeNameUncached(name string) string {
	name = strings.TrimSpace(name)
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c >= utf8.RuneSelf {
			return strings.ToLower(name)
		}
		if c >= 'A' && c <= 'Z' {
			buf := []byte(name)
			buf[i] = c + ('a' - 'A')
			for j := i + 1; j < len(buf); j++ {
				c = buf[j]
				if c >= utf8.RuneSelf {
					return strings.ToLower(name)
				}
				if c >= 'A' && c <= 'Z' {
					buf[j] = c + ('a' - 'A')
				}
			}
			return string(buf)
		}
	}
	return name
}

func (r Result) MarshalJSON() ([]byte, error) {
	type alias Result
	if len(r.Types) > 200 {
		r.Types = nil
	}
	return json.Marshal(alias(r))
}

var builtinTypes = append([]string{
	"void",
	"Object",
	"SObject",
	"Boolean",
	"boolean",
	"Integer",
	"Long",
	"Double",
	"Decimal",
	"String",
	"string",
	"Id",
	"Blob",
	"Date",
	"Datetime",
	"Time",
	"Type",
	"Savepoint",
	"System.Savepoint",
}, typesys.StandardExceptionTypeNames()...)

var platformTypes = []string{
	"Account",
	"AccessLevel",
	"AccessType",
	"AggregateResult",
	"Address",
	"ApexPages",
	"AsyncOptions",
	"AsyncApexJob",
	"BatchApexErrorEvent",
	"BrandTemplate",
	"BusinessHours",
	"Cache",
	"Cache.CacheBuilder",
	"Cache.Org",
	"Cache.OrgPartition",
	"Cache.Session",
	"Cache.SessionPartition",
	"Cache.Visibility",
	"Callable",
	"ChildRelationship",
	"Component",
	"Component.Apex.Column",
	"Component.Apex.OutputPanel",
	"Component.Apex.outputPanel",
	"CronJobDetail",
	"CronTrigger",
	"Database",
	"Database.AssignmentRuleHeader",
	"Database.DMLOptions",
	"Database.DuplicateRuleHeader",
	"Database.EmailHeader",
	"Database.QueryLocator",
	"DescribeFieldResult",
	"DescribeSObjectResult",
	"DescribeTabResult",
	"DescribeTabSetResult",
	"Dom",
	"Dom.Document",
	"Dom.XmlNode",
	"Dom.XmlNodeType",
	"EmailTemplate",
	"EntityDefinition",
	"EntityParticle",
	"FieldPermissions",
	"FieldDefinition",
	"Finalizer",
	"FinalizerContext",
	"Folder",
	"Group",
	"Auth",
	"Auth.AuthConfig",
	"Auth.AuthConfiguration",
	"Auth.AuthToken",
	"Auth.CommunitiesUtil",
	"Auth.JWT",
	"Auth.RegistrationHandler",
	"Auth.SessionManagement",
	"Auth.UserData",
	"Auth.VerificationMethod",
	"Auth.VerificationResult",
	"AuthProvider",
	"ConnectApi",
	"ConnectApi.Communities",
	"ConnectApi.Community",
	"ConnectApi.Organization",
	"ConnectApi.OrganizationSettings",
	"ConnectApi.TimeZone",
	"ConnectApi.UserProfiles",
	"ConnectApi.UserSettings",
	"Comparator",
	"Datacloud",
	"Datacloud.AdditionalInformationMap",
	"Datacloud.DuplicateResult",
	"Datacloud.FieldDiff",
	"Datacloud.MatchRecord",
	"Datacloud.MatchResult",
	"Http",
	"HttpCalloutMock",
	"HTTPRequest",
	"HttpRequest",
	"HTTPResponse",
	"HttpResponse",
	"WebServiceCallout",
	"WebServiceMock",
	"InstallContext",
	"InstallHandler",
	"UninstallContext",
	"Iterable",
	"Iterator",
	"JSONGenerator",
	"JSONParser",
	"JSONToken",
	"Limits",
	"Location",
	"LoggingLevel",
	"Matcher",
	"Messaging",
	"Messaging.Email",
	"Messaging.MassEmailMessage",
	"Messaging.SingleEmailMessage",
	"Metadata",
	"Metadata.CustomMetadata",
	"Metadata.CustomMetadataValue",
	"Metadata.CustomObject",
	"Metadata.CustomField",
	"Metadata.DeployCallback",
	"Metadata.DeployCallBack",
	"Metadata.DeployCallbackContext",
	"Metadata.DeployContainer",
	"Metadata.DeployDetails",
	"Metadata.DeployMessage",
	"Metadata.DeployResult",
	"Metadata.DeployStatus",
	"Metadata.Metadata",
	"Metadata.MetadataType",
	"Metadata.Operations",
	"Metadata.AsyncResult",
	"MultiStaticResourceCalloutMock",
	"Network",
	"Note",
	"ObjectPermissions",
	"OrgWideEmailAddress",
	"Organization",
	"OpportunityLineItem",
	"PageReference",
	"RecentlyViewed",
	"Pattern",
	"PermissionSetAssignment",
	"PicklistEntry",
	"PricebookEntry",
	"Profile",
	"Database.BatchableContext",
	"Queueable",
	"QueueableContext",
	"RecentlyViewed",
	"RestRequest",
	"RestResponse",
	"Schedulable",
	"SchedulableContext",
	"SelectOption",
	"Security",
	"Schema",
	"Schema.ChildRelationship",
	"Schema.DescribeFieldResult",
	"Schema.DescribeSObjectResult",
	"Schema.DescribeTabResult",
	"Schema.DescribeTabSetResult",
	"Schema.FieldSet",
	"Schema.FieldSetMember",
	"Schema.PicklistEntry",
	"Schema.RecordTypeInfo",
	"Schema.DisplayType",
	"Schema.SObjectField",
	"Schema.SObjectType",
	"Schema.SoapType",
	"FieldSet",
	"FieldSetMember",
	"SObjectAccessDecision",
	"SObjectDescribeOptions",
	"SObjectField",
	"SObjectType",
	"SoapType",
	"DisplayType",
	"Site",
	"Site.ExternalUserCreateException",
	"Site.UrlRewriter",
	"StaticResource",
	"StatusCode",
	"System",
	"Test",
	"TimeZone",
	"RecordTypeInfo",
	"TriggerOperation",
	"User",
	"UserManagement",
	"UserLicense",
	"URL",
	"UUID",
	"Version",
	"VisualEditor",
	"VisualEditor.DataRow",
	"VisualEditor.DynamicPickListRows",
	"XmlStreamReader",
	"XmlStreamWriter",
}
