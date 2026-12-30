package apextest

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"hash/fnv"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexcov"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/automation"
	"github.com/glade-sh/glade/internal/config"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/inputview"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/namespaceremap"
	"github.com/glade-sh/glade/internal/profile"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/resource"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/semanticcache"
	"github.com/glade-sh/glade/internal/slacklocal"
	"github.com/glade-sh/glade/internal/sobject"
	"github.com/glade-sh/glade/internal/startupcache"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/trace"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/visualforce"
	"github.com/glade-sh/glade/internal/vm"
	"golang.org/x/text/unicode/norm"
)

type Options struct {
	testBuildHooks      *runtimeBuildHooks
	preparedTestMachine *vm.VM
	savedTestCallouts   *vm.SavedTestCalloutState
	// LocalDescribeAliases exposes local raw describe maps through Schema.getAppDescribe
	// and Schema.getModuleDescribe. The default enforces the org access boundary.
	LocalDescribeAliases bool
	// RuntimeRESTAPIVersion selects the test org REST context, independently of
	// project and component source API versions. Empty retains the default.
	RuntimeRESTAPIVersion string
	// SingleEmailRemaining overrides the org-wide balance when a replay provides a sample.
	SingleEmailRemaining *int
	// ToolingAPIVersion selects the request version used to run named tests.
	ToolingAPIVersion string
	// BackgroundDiskPublication writes a freshly built runtime to the startup
	// cache after the run returns; WaitForRuntimeCacheWork drains those writes.
	BackgroundDiskPublication bool
	Filter                    string
	SelectedClasses           []string
	SelectedMethod            string
	LimitMode                 vm.LimitMode
	LimitCaps                 vm.LimitCaps
	LimitCapsSet              bool
	TraceBlocked              bool
	TraceAll                  bool
	SlowTestThresholdMS       int64
	// WorkSink, when set, receives each test's counted work after it runs.
	// It is advisory and never changes a test outcome.
	WorkSink        func(class, method string, total vm.WorkCounts, methods []vm.MethodWork)
	TimeoutMS       int64
	TimeoutSource   string // CLI flag, environment, or default; empty preserves direct-runner messages.
	Parallelism     int
	ParallelMethods bool
	NoDiskCache     bool
	// OneShotProcess marks a run whose process exits after this run and keeps
	// no later runtime transition. Set it only on the CLI's one-shot local
	// route, never for the daemon, server, watch or dev loops. The runtime
	// patch authority then skips the ambient org fingerprint it could only
	// use in a later transition, and fails closed instead.
	OneShotProcess bool
	// RestoredRuntimeMultiWorker is an internal, default-off experiment that
	// permits disk-restored runtimes with parallel method workers. Product
	// configuration and CLI surfaces intentionally do not expose it.
	RestoredRuntimeMultiWorker bool
	// DeferRuntimeCacheWrite makes a run with several workers leave the runtime
	// cache unwritten until a second run of the same sources misses it. Writing
	// it takes a second in a large project, and the next edit discards it.
	DeferRuntimeCacheWrite bool
	ClassDurationMS        map[string]int64
	MethodDurationMS       map[string]int64
	PerfCounters           bool
	PreRunPhaseDurations   PreRunPhaseDurations
	BuildArtifacts         *typesys.BuildArtifacts
	ProjectSnapshot        *project.Project
	SourceDigests          *typesys.SourceDigestSet
	Progress               func(TestProgress)
	// debugSink receives each test method's System.debug lines. It is a
	// package-internal conformance transport: native captures read the test
	// log, and the report has no debug section.
	debugSink func(class, method string, lines []string)
	// CodeCoverage records Apex code coverage for each test, class and
	// trigger, and for the run (glade test --code-coverage).
	CodeCoverage bool
	// CoverageGate applies a deployment coverage rule, RunLocalTests or
	// RunSpecifiedTests, to the run's coverage. It implies CodeCoverage.
	CoverageGate string
	// CoverageSynchronous reports coverage as a synchronous Salesforce run
	// does (sf apex run test --synchronous): every trigger is listed in the
	// run and in every test's rows. The default follows an asynchronous run.
	CoverageSynchronous bool
	// DeployedResources overlays the project inside this run only.
	DeployedResources []storage.SavedToolingRecord
	// A deployment measures even components its tests never reached.
	CoverageIncludeUncovered bool

	// coverage collects one run's coverage events; set by runCasesGated.
	coverage *coverageSession
	// capturedSource returns the run generation's captured bytes of a source
	// file. Test planning reads sources through it and never from disk, so a
	// run plans the same bytes it compiled.
	capturedSource func(file string) (string, bool)
}

// DiskRuntimeCachePolicyReason identifies the reason a test run will or will
// not read and write the on-disk runtime cache.
type DiskRuntimeCachePolicyReason string

const (
	DiskRuntimeCacheEnabled              DiskRuntimeCachePolicyReason = "enabled"
	DiskRuntimeCacheNoDiskCache          DiskRuntimeCachePolicyReason = "no_disk_cache"
	DiskRuntimeCacheDisabledEnvironment  DiskRuntimeCachePolicyReason = "disabled_environment"
	DiskRuntimeCacheParallelMethodBypass DiskRuntimeCachePolicyReason = "parallel_method_bypass"
)

// DiskRuntimeCachePolicy is the effective on-disk runtime-cache decision for
// one test invocation. A persistent test server keeps an in-process runtime
// independently of this policy.
type DiskRuntimeCachePolicy struct {
	Enabled bool
	Reason  DiskRuntimeCachePolicyReason
}

// ResolveDiskRuntimeCachePolicy returns the effective cache policy after
// applying command options, process configuration, and the default-off
// multi-worker restored-runtime guard.
func ResolveDiskRuntimeCachePolicy(opts Options) DiskRuntimeCachePolicy {
	if opts.NoDiskCache {
		return DiskRuntimeCachePolicy{Reason: DiskRuntimeCacheNoDiskCache}
	}
	if !diskCacheEnabled() {
		return DiskRuntimeCachePolicy{Reason: DiskRuntimeCacheDisabledEnvironment}
	}
	if opts.ParallelMethods && opts.Parallelism > 1 && !opts.RestoredRuntimeMultiWorker {
		return DiskRuntimeCachePolicy{Reason: DiskRuntimeCacheParallelMethodBypass}
	}
	return DiskRuntimeCachePolicy{Enabled: true, Reason: DiskRuntimeCacheEnabled}
}

type PreRunPhaseDurations struct {
	ProjectLoad time.Duration
	SchemaLoad  time.Duration
	IndexBuild  time.Duration
	Discover    time.Duration
}

type permissionSetMetadata struct {
	Label                   string                           `xml:"label"`
	UserLicense             string                           `xml:"userLicense"`
	HasActivationRequired   bool                             `xml:"hasActivationRequired"`
	ClassAccesses           []permissionSetClassAccess       `xml:"classAccesses"`
	PageAccesses            []permissionSetPageAccess        `xml:"pageAccesses"`
	MetadataTypeAccesses    []permissionSetCustomPermission  `xml:"customMetadataTypeAccesses"`
	SettingAccesses         []permissionSetCustomPermission  `xml:"customSettingAccesses"`
	ApplicationVisibilities []applicationVisibilityXML       `xml:"applicationVisibilities"`
	TabSettings             []permissionSetTabSetting        `xml:"tabSettings"`
	CustomPermission        []permissionSetCustomPermission  `xml:"customPermissions"`
	FieldPermissions        []permissionSetFieldPermission   `xml:"fieldPermissions"`
	ObjectPermission        []permissionSetObjectPermission  `xml:"objectPermissions"`
	RecordTypeVisibilities  []profileRecordTypeVisibilityXML `xml:"recordTypeVisibilities"`
	UserPermissions         []permissionSetCustomPermission  `xml:"userPermissions"`
}

type permissionSetPageAccess struct {
	ApexPage string `xml:"apexPage"`
	Enabled  bool   `xml:"enabled"`
}

type applicationVisibilityXML struct {
	Application string `xml:"application"`
	Visible     bool   `xml:"visible"`
}

type permissionSetTabSetting struct {
	Tab        string `xml:"tab"`
	Visibility string `xml:"visibility"`
}

type permissionSetClassAccess struct {
	ApexClass string `xml:"apexClass"`
	Enabled   bool   `xml:"enabled"`
}

type permissionSetCustomPermission struct {
	Enabled bool   `xml:"enabled"`
	Name    string `xml:"name"`
}

type permissionSetFieldPermission struct {
	Editable bool   `xml:"editable"`
	Field    string `xml:"field"`
	Readable bool   `xml:"readable"`
}

type permissionSetObjectPermission struct {
	AllowCreate      bool   `xml:"allowCreate"`
	AllowDelete      bool   `xml:"allowDelete"`
	AllowEdit        bool   `xml:"allowEdit"`
	AllowRead        bool   `xml:"allowRead"`
	ModifyAllRecords bool   `xml:"modifyAllRecords"`
	Object           string `xml:"object"`
	ViewAllRecords   bool   `xml:"viewAllRecords"`
}

type TestCase struct {
	ClassName          string
	MethodName         string
	File               string
	Namespace          string
	APIVersion         string
	SharingMode        string
	SourceContextBound bool
	Range              diagnostic.Range
	BodyRange          *diagnostic.Range
	Body               string
	SeeAllData         bool
	CostHint           int64 // generic, history-free cost signal used by the priority dispatcher
	// ReturnType and Modifiers preserve the indexed method declaration shape
	// so compilation does not force a void/static signature onto a
	// Salesforce-accepted value-returning or differently-modified test method.
	ReturnType string
	Modifiers  []string
	// TearDownMethods are the @TearDown methods of an @IntegrationTest class.
	// The invocation runs them after the test method, pass or fail.
	TearDownMethods []string
}

type TestProgress struct {
	Event      string
	ClassName  string
	MethodName string
	DurationMS int64
	Status     string
}

func Discover(index typesys.Index, opts Options) []TestCase {
	// The project loader resolves cross-package collisions before indexing.
	// Only remaining copies within the same SFDX project share precedence.
	firstFiles := make(map[string]string)
	duplicates := make(map[string]bool)
	for _, typ := range index.Types {
		if typ.Dependency || typ.Kind != apexast.DeclarationClass || typ.OwnerName != "" || !typ.HasSourceSnapshot() {
			continue
		}
		key := testClassSourceKey(typ)
		if first, ok := firstFiles[key]; ok {
			if first != typ.File {
				duplicates[key] = true
			}
		} else {
			firstFiles[key] = typ.File
		}
	}
	if len(duplicates) == 0 {
		return discover(index, opts, nil)
	}

	type projectClass struct{ root, name string }
	projectRoots := make(map[string]string)
	winners := make(map[projectClass]string)
	for _, typ := range index.Types {
		if typ.Dependency || typ.Kind != apexast.DeclarationClass || typ.OwnerName != "" || !typ.HasSourceSnapshot() {
			continue
		}
		name := testClassSourceKey(typ)
		if !duplicates[name] {
			continue
		}
		root, known := projectRoots[typ.File]
		if !known {
			sourceRoot := typ.SourceRoot
			if sourceRoot == "" {
				sourceRoot = index.Project.Root
			}
			root = nearestTestProjectRoot(sourceRoot, typ.File)
			projectRoots[typ.File] = root
		}
		key := projectClass{root: root, name: name}
		if root != "" && typ.File > winners[key] {
			winners[key] = typ.File
		}
	}
	return discover(index, opts, func(typ typesys.TypeSymbol) bool {
		winner := winners[projectClass{root: projectRoots[typ.File], name: testClassSourceKey(typ)}]
		return winner == "" || typ.File == winner
	})
}

func nearestTestProjectRoot(sourceRoot, file string) string {
	if sourceRoot == "" {
		return ""
	}
	root, rootErr := filepath.Abs(sourceRoot)
	dir, dirErr := filepath.Abs(filepath.Dir(file))
	if rootErr != nil || dirErr != nil {
		return ""
	}
	if relative, err := filepath.Rel(root, dir); err != nil || !filepath.IsLocal(relative) {
		return ""
	}
	for {
		if info, err := os.Stat(filepath.Join(dir, "sfdx-project.json")); err == nil && info.Mode().IsRegular() {
			return dir
		}
		if dir == root {
			return ""
		}
		dir = filepath.Dir(dir)
	}
}

func testClassSourceKey(typ typesys.TypeSymbol) string {
	topLevel, _, _ := strings.Cut(typ.Name, ".")
	return strings.ToLower(typ.Namespace + "\x00" + topLevel)
}

func discover(index typesys.Index, opts Options, include func(typesys.TypeSymbol) bool) []TestCase {
	var out []TestCase
	filters := testFilters(opts.Filter)
	selectedClasses := selectedClassSet(opts.SelectedClasses)
	selectedMethod := strings.TrimSpace(opts.SelectedMethod)
	integrationFeature := integrationTestsEnabled(index)
	for _, typ := range index.Types {
		if typ.Dependency {
			continue
		}
		if typ.Kind != apexast.DeclarationClass {
			continue
		}
		if len(selectedClasses) != 0 && !selectedClasses[strings.ToLower(typ.Name)] {
			continue
		}
		if include != nil && !include(typ) {
			continue
		}
		costHint := testCaseCostHintForType(typ)
		integration := isIntegrationTestClass(integrationFeature, typ)
		var tearDowns []string
		if integration {
			for _, member := range typ.Members {
				if member.Kind == apexast.DeclarationMethod && hasModifier(member.Modifiers, "TearDown") {
					tearDowns = append(tearDowns, member.Name)
				}
			}
		}
		for _, member := range typ.Members {
			if member.Kind != apexast.DeclarationMethod {
				continue
			}
			integrationMethod := integration && hasModifier(member.Modifiers, "IntegrationTest")
			if !member.IsTest && !integrationMethod {
				continue
			}
			if isTestSetup(member.Modifiers, integration) {
				continue
			}
			testName := typ.Name + "." + member.Name
			if len(filters) > 0 && !matchesTestFilter(testName, filters) {
				continue
			}
			if selectedMethod != "" && !strings.EqualFold(member.Name, selectedMethod) {
				continue
			}
			out = append(out, TestCase{
				ClassName:          typ.Name,
				MethodName:         member.Name,
				File:               typ.File,
				Namespace:          typ.Namespace,
				APIVersion:         typ.EffectiveAPIVersion,
				SharingMode:        testClassSharingMode(typ.Modifiers),
				SourceContextBound: true,
				Range:              member.Range,
				BodyRange:          member.BodyRange,
				SeeAllData:         isSeeAllDataTest(typ.Modifiers) || isSeeAllDataTest(member.Modifiers),
				CostHint:           costHint,
				ReturnType:         member.Type,
				Modifiers:          member.Modifiers,
				TearDownMethods:    integrationTearDowns(integrationMethod, tearDowns),
			})
		}
	}
	return out
}

// integrationTestsEnabled reports the ApexIntegrationTests scratch feature
// (api68_native_second integration-shield). Without it, @IntegrationTest
// methods are not tests.
func integrationTestsEnabled(index typesys.Index) bool {
	for _, feature := range index.OrgShapeFeatures {
		if strings.EqualFold(feature, "ApexIntegrationTests") {
			return true
		}
	}
	return false
}

func integrationTearDowns(integrationMethod bool, tearDowns []string) []string {
	if !integrationMethod {
		return nil
	}
	return tearDowns
}

func selectedClassSet(classes []string) map[string]bool {
	out := map[string]bool{}
	for _, className := range classes {
		className = strings.TrimSpace(className)
		if className == "" {
			continue
		}
		out[strings.ToLower(className)] = true
	}
	return out
}

func testFilters(filter string) []string {
	parts := strings.Split(filter, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.ToLower(strings.TrimSpace(part))
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func matchesTestFilter(testName string, filters []string) bool {
	testName = strings.ToLower(testName)
	for _, filter := range filters {
		if strings.Contains(testName, filter) {
			return true
		}
	}
	return false
}

func Run(index typesys.Index, opts Options) testreport.Run {
	return RunContext(context.Background(), index, opts)
}

func RunContext(ctx context.Context, index typesys.Index, opts Options) testreport.Run {
	return RunCasesContext(ctx, index, opts, nil)
}

type runExecution struct {
	dependencyTriggers []typesys.TriggerSymbol
	diskCacheEnabled   bool
	counters           *runPerfCounters
	vmPerf             *vm.PerfRecorder
	scratchCountry     *scratchCountrySettings
	// notRun holds what the outermost run found that Glade cannot run.
	notRun []diagnostic.Diagnostic
}

func RunCasesContext(ctx context.Context, index typesys.Index, opts Options, cases []TestCase) testreport.Run {
	return runCasesContextWithSemanticGateHooks(ctx, index, opts, cases, semanticGateHooks{})
}

// semanticGateHooks exists only to make the semantic identity-to-analysis
// boundary deterministic in package tests. It is passed with one run and is
// deliberately not process-global, so concurrent callers cannot observe a
// test hook from another run.
type semanticGateHooks struct {
	afterIdentity func()
	afterAnalysis func()
}

func runCasesContextWithSemanticGateHooks(ctx context.Context, index typesys.Index, opts Options, cases []TestCase, hooks semanticGateHooks) (report testreport.Run) {
	// Use native enforcement for test methods and their setup unless the caller
	// explicitly selects permissive mode.
	if opts.LimitMode == "" {
		opts.LimitMode = vm.LimitModeStrict
	}
	runState := runExecution{
		diskCacheEnabled: useDiskRuntimeCache(opts),
		counters:         newRunPerfCounters(opts.PerfCounters),
	}
	if opts.PerfCounters {
		runState.vmPerf = vm.NewPerfRecorder()
	}
	defer func() {
		if runState.vmPerf != nil {
			runState.counters.captureVMPerf(runState.vmPerf.Snapshot())
		}
		publishPerfCounters(runState.counters)
	}()
	if runState.counters.enabled {
		runState.counters.phases.projectLoadNS.Store(opts.PreRunPhaseDurations.ProjectLoad.Nanoseconds())
		runState.counters.phases.schemaLoadNS.Store(opts.PreRunPhaseDurations.SchemaLoad.Nanoseconds())
		runState.counters.phases.indexBuildNS.Store(opts.PreRunPhaseDurations.IndexBuild.Nanoseconds())
		runState.counters.phases.discoverNS.Store(opts.PreRunPhaseDurations.Discover.Nanoseconds())
	}
	report = runCasesGated(ctx, index, opts, cases, hooks, &runState, nil)
	explanationIndex := index
	explanationIndex.Triggers = runState.dependencyTriggers
	explainDependencyRun(explanationIndex, &report)
	report.NotRun = append(notRunSources(runState.notRun, report.ExcludedClasses), packagedNotRun(index.Dependencies)...)
	return report
}

// prepareRunSources builds one run's request source cache and runtime
// generation. A run calls it again, from a clean state, when the build
// beside the semantic gate panicked.
func prepareRunSources(index typesys.Index, opts Options, runState *runExecution, gate *compileGate) (*sourceCache, runtimeGeneration, *typesys.SourceDigestSet, error) {
	sources := newSourceCache()
	if gate != nil && gate.seal != nil {
		// A compile-gate rerun continues the request its outermost run
		// already decided. It runs a subset of that generation's bytes under
		// the same seal, and reads no file the seal has read.
		sources.requestDigests = gate.seal
		sources.subsetPagePublications = []func(){}
	} else {
		// The run seals before it reports diagnostics or executes a test.
		sources.requestDigests.beginSealing()
	}
	sources.allowVisualforceDiskDigests = runState.diskCacheEnabled
	if !opts.NoDiskCache && diskCacheEnabled() {
		sources.savedClassLinesRoot = index.Project.Root
	}
	sources.backgroundDiskPublication = opts.BackgroundDiskPublication
	// A matching snapshot selects the already-loaded project graph for runtime
	// metadata generation and org setup; nil retains disk discovery. This keeps
	// dependency roots from changing between indexing and generation. Native
	// generated-metadata results are pinned at source API 62.0/67.0 by
	// internal/apextest/testdata/conformance/metadata_field_names/org.tsv:
	// custom-column, standard-column, entity, filtered-groups (anonymous/istest),
	// and internal/apextest/testdata/conformance/setup_metadata/org.tsv:
	// businessHours, duplicateRule, personDuplicateRule (named @IsTest).
	// Each directory's ORG-RUN.txt records the capture; workspace graph routing
	// itself is covered by TestMetadataGenerationReadsSiblingProjectCustomMetadata.
	sources.seedProjectSnapshot(opts.ProjectSnapshot)
	if err := sources.seedBuildArtifacts(index, opts.BuildArtifacts); err != nil {
		return nil, runtimeGeneration{}, nil, err
	}
	digests, err := authoritativeRuntimeSourceDigests(index, opts.SourceDigests)
	if err != nil {
		return nil, runtimeGeneration{}, nil, err
	}
	generation, err := prepareRuntimeGeneration(index, digests, sources)
	if err != nil {
		return nil, runtimeGeneration{}, nil, err
	}
	return sources, generation, digests, nil
}

// runCasesGated runs one generation of the project. gate is nil for the
// complete project and set when the dependency-scoped compile gate reruns a
// project subset without its invalid classes and their dependents.
func runCasesGated(ctx context.Context, index typesys.Index, opts Options, cases []TestCase, hooks semanticGateHooks, runState *runExecution, gate *compileGate) (report testreport.Run) {
	started := time.Now()
	visualforce.SetPersistentGateCache(!opts.NoDiskCache && diskCacheEnabled())
	if gate != nil && opts.Progress != nil {
		opts.Progress = compileGateNestedProgress(opts.Progress)
	}
	if snapshotErr := validateBuildArtifacts(index, opts.BuildArtifacts); snapshotErr != nil {
		return compileErrorRun(cases, snapshotErr, started, opts)
	}
	if opts.BuildArtifacts != nil {
		// An attached artifact is authoritative. Do not let a caller provide a
		// digest set from another build, which would key semantic or runtime
		// caches with a source generation different from the index.
		opts.SourceDigests = opts.BuildArtifacts.SourceDigests
	}
	emitProgress := opts.Progress != nil
	if cases == nil {
		cases = Discover(index, opts)
	}
	// A fresh Apex test org runs on the captured platform release, even for
	// classes saved at earlier source versions. Honor explicit replay contexts.
	requestedRESTVersion := opts.RuntimeRESTAPIVersion
	if strings.TrimSpace(requestedRESTVersion) == "" {
		requestedRESTVersion = "68.0"
	}
	runtimeRESTAPIVersion, versionErr := storage.ResolveRESTAPIVersion(requestedRESTVersion)
	if versionErr != nil {
		return compileErrorRun(cases, versionErr, started, opts)
	}
	toolingVersion, err := storage.NormalizeTestToolingAPIVersion(opts.ToolingAPIVersion)
	if err != nil {
		return compileErrorRun(cases, err, started, opts)
	}

	defer func() {
		report.RuntimeRESTAPIVersion = runtimeRESTAPIVersion
		report.ToolingAPIVersion = toolingVersion
	}()
	sources, generation, digests, generationErr := prepareRunSources(index, opts, runState, gate)
	if generationErr != nil {
		return compileErrorRun(cases, generationErr, started, opts)
	}
	// No report and no progress event leaves this run for a generation the
	// seal did not accept. fail seals before it reports an error; the seals
	// below decide the run before diagnostics are reported and before a test
	// executes. A rejected run reports the snapshot mismatch instead.
	decided := false
	seal := func() error {
		decided = true
		return sealRequestSources(sources, generation.key)
	}
	fail := func(err error) testreport.Run {
		if sealErr := seal(); sealErr != nil {
			err = sealErr
		}
		return compileErrorRun(cases, err, started, opts)
	}
	defer func() {
		// Safety net for a return that did not seal.
		if decided {
			return
		}
		if err := seal(); err != nil {
			report = compileErrorRun(cases, err, started, opts)
		}
	}()
	if runState.scratchCountry == nil && index.Project.Root != "" {
		p, err := sources.capturedProjectSnapshot(index.Project.Root)
		if err != nil {
			return fail(err)
		}
		// Carry the same defaults into compile-gate subset runs of this request.
		settings := readScratchCountrySettings(p)
		runState.scratchCountry = &settings
	}
	opts.SourceDigests = digests
	if emitProgress {
		reportProgress(opts, TestProgress{Event: "compile_start"})
	}
	// A component the org cannot create fails the deploy, so no test runs.
	if gate == nil {
		if err := sources.foreignNamespaceDeployError(index); err != nil {
			return fail(err)
		}
	}
	generation.oneShot = opts.OneShotProcess
	generation.deferCacheWrite = opts.DeferRuntimeCacheWrite && opts.ParallelMethods && opts.Parallelism > 1
	early := startRuntimeBesideGate(ctx, index, opts, sources, generation, runState)
	// Every exit, a panic included, releases a build the run did not finish.
	defer early.abandon()
	diagnostics, gateErr := semanticGateDiagnostics(ctx, index, opts.BuildArtifacts, sources, generation, hooks, !opts.NoDiskCache && diskCacheEnabled(), gate.cacheSlot(), gate, runState.counters)
	if gateErr != nil {
		result := early.abandon()
		if result.discardErr != nil {
			gateErr = errors.Join(gateErr, result.discardErr)
		}
		return fail(gateErr)
	}
	generation.controllerCompilation = visualforceControllerCompilationHint(index, diagnostics)
	if gate != nil {
		generation.controllerCompilation = gate.controllerCompilation
	}
	if gate == nil {
		runState.notRun = append(bodiesNotRun(diagnostics), sources.automationDiagnostics(index.Project.Root, generation.key)...)
	}
	diagnostics = withoutUndeclaredPackageErrors(gate.withoutScopedDependencyErrors(diagnostics))
	compileErr := indexCompileError(diagnostics)
	var result runtimeBesideGateResult
	if compileErr != nil {
		result = early.abandon()
	} else {
		result = early.decide(runtimeGateHint{compilation: generation.controllerCompilation, ok: true})
	}
	if result.discardErr != nil {
		return fail(result.discardErr)
	}
	if result.retry {
		fresh, freshGeneration, _, err := prepareRunSources(index, opts, runState, gate)
		if err != nil {
			return fail(err)
		}
		freshGeneration.oneShot = generation.oneShot
		freshGeneration.deferCacheWrite = generation.deferCacheWrite
		freshGeneration.controllerCompilation = generation.controllerCompilation
		sources, generation = fresh, freshGeneration
	}
	if compileErr != nil {
		// Shared metadata must deploy before the named Apex tests can compile.
		if err := sources.flowMetadataVersionError(index.Project.Root); err != nil {
			return fail(err)
		}
		// The diagnostics describe the captured generation. Prove it is the
		// one on disk before reporting them.
		if err := seal(); err != nil {
			return fail(err)
		}
		return runWithCompileGate(ctx, index, opts, cases, hooks, runState, gate, sources, diagnostics, compileErr, started)
	}
	runtimeKey, runtime, runtimeErr := result.key, result.runtime, result.err
	if early == nil || result.retry {
		if runState.counters.enabled {
			runtimeKey, runtime, runtimeErr = runtimeFromIndexWithPreparedGenerationAndPerfProjected(index, opts.SourceDigests, sources, &generation, runState.diskCacheEnabled, runState.counters, runtimeExecutionProjection)
		} else {
			runtimeKey, runtime, runtimeErr = runtimeFromIndexWithPreparedGenerationProjected(index, opts.SourceDigests, sources, &generation, runtimeExecutionProjection, runState.diskCacheEnabled)
		}
	}
	if runtimeErr != nil {
		// The gate accepted the project. An interrupted speculative build
		// has no runtime to execute, but its selected cases still belong
		// in the same cancellation report as a sequential run.
		if early != nil && runtimeErr == ctx.Err() {
			if sealErr := seal(); sealErr != nil {
				return fail(sealErr)
			}
			run := unexecutedCaseRun(cases, started, opts, "pass", func(_ int, tc TestCase) testreport.Case {
				return canceledCase(tc, runtimeErr)
			})
			if opts.CodeCoverage || opts.CoverageGate != "" {
				newCoverageSession().attach(&run, coverageProject(index, sources), opts.CoverageGate, opts.CoverageSynchronous, opts.CoverageIncludeUncovered)
			}
			return run
		}
		return fail(runtimeErr)
	}
	var testCompileStarted time.Time
	if runState.counters.enabled {
		testCompileStarted = time.Now()
	}
	// A runtime that depends on the accepted page registry bypasses the
	// runtime LRU, so there is no entry to evict its companion caches.
	cacheTestCompilation := !runtime.registryDependentPages
	if runtime.registryDependentPages {
		// The semantic gate already queued its diagnostics. Release them
		// at the same seal, including for runs with a private runtime.
		sources.publish(func() {
			semaDiagnosticsCacheMu.Lock()
			delete(semaDiagnosticsCache, runtimeKey)
			semaDiagnosticsCacheMu.Unlock()
		})
	}
	setups, setupErrors, setupInvokePrograms, setupInvokeErrors, setupSourceErr := compileTestSetupsCached(index, opts.SourceDigests, runtimeKey, testCaseClassSet(cases), sources, cacheTestCompilation)
	if setupSourceErr != nil {
		return fail(setupSourceErr)
	}
	triggerErrors := runtime.TriggerErrors
	testMethods, testMethodErrors, testInvokePrograms, testInvokeErrors, testSourceErr := compileTestsCached(index, opts.SourceDigests, runtimeKey, cases, sources, cacheTestCompilation)
	if testSourceErr != nil {
		return fail(testSourceErr)
	}
	// Every validation boundary of the run is behind it. Decide the run
	// here, before a test executes and before anything is published.
	if err := seal(); err != nil {
		return fail(err)
	}
	for _, publish := range sources.subsetPagePublications {
		sources.publish(publish)
	}
	sources.subsetPagePublications = nil
	opts.capturedSource = generation.source.capturedSource
	if runState.counters.enabled {
		runState.counters.recordObservedPhaseDuration(&runState.counters.phases.testCompileNS, time.Since(testCompileStarted))
	}
	if emitProgress {
		reportProgress(opts, TestProgress{Event: "compile_done", DurationMS: time.Since(started).Milliseconds(), Status: "pass"})
	}
	var orgSetupStarted time.Time
	if runState.counters.enabled {
		orgSetupStarted = time.Now()
	}
	recordStorageCloneRuntime(runState.counters)
	recordCloneReason("", "run-base", "org-template", runState.counters)
	org := runtime.restored.CloneOrg()
	resource.ApplySavedStaticResources(&org, opts.DeployedResources)
	// The cache owns compiled definitions and an unexecuted org template.
	// Request context belongs to this private clone, before static initializers,
	// @TestSetup, or methods execute. Never mutate the cached org or source key.
	org.APIVersion = runtimeRESTAPIVersion
	if opts.SingleEmailRemaining != nil {
		org.SingleEmailRemaining = new(*opts.SingleEmailRemaining)
	}
	org.SetTestToolingAPIVersion(toolingVersion)
	org.SetSourceNamespaces(index.SourceNamespaces)
	// The test fixture supplies IsPersonType when the project has no RecordType declaration.
	if rt := org.Objects["RecordType"]; org.HasFeatureReadOnly(project.PlainDeveloperObjectShape) && storage.SavedLookupFieldIsConfigured(rt.Definition, "IsPersonType") &&
		!slices.ContainsFunc(index.Objects, func(o schema.Object) bool { return strings.EqualFold(o.Name, "RecordType") }) {
		storage.RecordConfiguredSavedLookupInputs(&rt.Definition, nil)
		org.Objects["RecordType"] = rt
		org.ClearRuntimeSchemaStamp()
	}
	initializeTestOrg(&org)
	var testSettings config.TestConfig
	if index.Project.Root != "" {
		p, err := sources.capturedProjectSnapshot(index.Project.Root)
		if err != nil {
			return fail(err)
		}
		org.Metadata.DefaultContactInsertRule = p.DefaultContactInsertRule
		_, hasManifest, _ := p.SFDXManifestDigest()
		org.TestProjectHasNoPackages = hasManifest && p.Namespace == "" && len(p.SourceNamespaces) == 0 &&
			len(p.ManagedPackageDependencies) == 0 && len(p.PackageShims) == 0 && len(p.DependencyDiagnostics) == 0
		if p.ProfilePermissionSetLabelsByName {
			storage.ApplyProfilePermissionSetNameLabels(&org)
		}
		testSettings = p.Test
		testSettings.User = runState.scratchCountry.userDefaults(testSettings.User)
		runState.scratchCountry.applyOrg(&org)
		if err := applyConfiguredTestPermissions(&org, p); err != nil {
			return fail(err)
		}
	}
	if runState.counters.enabled {
		runState.counters.recordObservedPhaseDuration(&runState.counters.phases.orgBuildNS, time.Since(orgSetupStarted))
	}
	recordCloneReason("", "run-base", "vm-runtime", runState.counters)
	machineCloneStarted := time.Now()
	baseMachine := runtime.restored.CloneMachine(nil)
	if opts.LocalDescribeAliases {
		baseMachine.EnableLocalDescribeAliases()
	}
	baseMachine.SetSlackCatalog(index.SlackCatalog())
	baseMachine.SetExpressionTypeResolver(runtimeExpressionResolver(runtimeKey, index))
	recordCloneRuntimeMachineDuration(time.Since(machineCloneStarted), runState.counters)
	baseMachine.SetTestDocumentBaseline(&org)
	baseMachine.SetTestReportBaseline(&org)
	baseMachine.SetTestDashboardBaseline(&org)
	baseMachine.SetTestStandardPricebookBaseline(&org)
	for _, testCase := range cases {
		if testCase.SeeAllData {
			baseMachine.SetTestPrivateRecordBaseline(&org)
			break
		}
	}
	baseMachine.SetPerfRecorder(runState.vmPerf)
	baseMachine.SetTraceEnabled(false)
	if testSettings.HasEnvironment() || testSettings.HeapBaselineBytes != 0 {
		baseMachine.SetOrg(&org)
		if err := baseMachine.ConfigureTestEnvironment(testSettings); err != nil {
			return fail(err)
		}
	}
	baseMachine.SetTestExistingRecordIDs(&org)
	baseMachine.EnableTestContext()
	// Prime the schema stamp so per-test clones inherit it and reuse the shared
	// schema-describe caches instead of rebuilding them on every clone.
	if runState.counters.enabled {
		orgSetupStarted = time.Now()
	}
	primeTestOrgSchema(&org)
	baseMachine.PrimeMetadataSchema(&org)
	if runState.counters.enabled {
		runState.counters.recordObservedPhaseDuration(&runState.counters.phases.orgBuildNS, time.Since(orgSetupStarted))
	}
	baseRuntimeErr := runtime.BaseErr
	if baseRuntimeErr == nil {
		var restored []typesys.TriggerSymbol
		restored, baseRuntimeErr = gate.restoreDependencyTriggers(baseMachine)
		if len(missingDependencyNames(index)) > 0 {
			runState.dependencyTriggers = append(append([]typesys.TriggerSymbol(nil), index.Triggers...), restored...)
		}
	}
	if baseRuntimeErr == nil {
		if runState.counters.enabled {
			testCompileStarted = time.Now()
		}
		baseRuntimeErr = registerTestRuntime(baseMachine, flattenSetupMethods(setups))
		if runState.counters.enabled {
			runState.counters.recordObservedPhaseDuration(&runState.counters.phases.testCompileNS, time.Since(testCompileStarted))
		}
	}
	// Freeze the alias/class lookup into a shared immutable index before each
	// per-test clone receives its occurrence-specific test method.
	var freezeStarted time.Time
	if runState.counters.enabled {
		freezeStarted = time.Now()
	}
	baseMachine.FreezeClassLookup()
	baseMachine.LearnGatedPlatformClasses()
	if runState.counters.enabled {
		runState.counters.recordObservedPhaseDuration(&runState.counters.phases.projectCompileNS, time.Since(freezeStarted))
	}
	// The index, the line sizes and the Visualforce declarations have read
	// their shared parses. Tests run without them.
	apexast.ReleaseSharedParses()
	if opts.CodeCoverage || opts.CoverageGate != "" {
		opts.coverage = newCoverageSession()
	}
	suites := make(map[string][]testreport.Case)
	order := make([]string, 0)
	classSeen := make(map[string]bool)
	suiteIndexes := make(map[string][]int)
	planned := make([]testCasePlan, len(cases))
	results := make([]testreport.Case, len(cases))
	testRuntimeMethods := indexTestRuntimeMethods(testMethods)
	for i, testCase := range cases {
		if !classSeen[testCase.ClassName] {
			classSeen[testCase.ClassName] = true
			order = append(order, testCase.ClassName)
			suites[testCase.ClassName] = nil
		}
		suiteIndexes[testCase.ClassName] = append(suiteIndexes[testCase.ClassName], i)
		if err := ctx.Err(); err != nil {
			results[i] = canceledCase(testCase, err)
			continue
		}
		key := testCaseKey(testCase)
		testMethodErr := testMethodErrors[key]
		invokeProgram, hasInvoke := testInvokePrograms[key]
		invokeErr := testInvokeErrors[key]
		if !hasInvoke && invokeErr == nil {
			// An empty program runs nothing and would report Pass.
			invokeErr = fmt.Errorf("internal error: no compiled invocation for %s.%s", testCase.ClassName, testCase.MethodName)
		}
		planned[i] = testCasePlan{
			TestCase:           testCase,
			TestMethod:         testMethods[key],
			TestRuntimeMethods: testRuntimeMethods[testMethodSourceKey(testCase.ClassName, testCase.File)],
			TestMethodErr:      testMethodErr,
			InvokeProgram:      invokeProgram,
			InvokeProgErr:      invokeErr,
		}
	}
	if emitProgress {
		for i, testCase := range cases {
			if results[i].Status == "" {
				continue
			}
			reportProgress(opts, TestProgress{
				Event:      "test_done",
				ClassName:  testCase.ClassName,
				MethodName: testCase.MethodName,
				DurationMS: results[i].DurationMS,
				Status:     string(results[i].Status),
			})
		}
	}
	if noSetupFastPath(setups, setupErrors, setupInvokeErrors) && allClassesHaveSingleMethod(suiteIndexes) && !hasSourceUnitMetadataCollisions(org) {
		for i := range planned {
			if results[i].Status != "" {
				continue
			}
			planned[i].SetupOrg = org
			planned[i].SetupShared = true
		}
		if len(baseMachine.Triggers) == 0 && allPlansSupportJournalIsolation(planned, opts.isolationProbeReader()) {
			runNoSetupJournalPlans(ctx, planned, results, baseMachine, baseRuntimeErr, triggerErrors, org, opts, runState.counters)
			goto assemble
		}
		runTestPlans(ctx, planned, results, baseMachine, baseRuntimeErr, triggerErrors, opts, runState.counters)
		goto assemble
	}
	runTestPlansWithSetups(ctx, order, suiteIndexes, planned, results, baseMachine, baseRuntimeErr, setups, setupErrors, setupInvokePrograms, setupInvokeErrors, triggerErrors, org, opts, runState.counters)
assemble:
	for className, indexes := range suiteIndexes {
		for _, index := range indexes {
			results[index].SelectedSourceFile = cases[index].File
			// Report the compiled entry registered for execution, not the requested
			// source: duplicate class/method names can bind to the same body.
			// Other statuses do not establish that the test entry ran.
			if (results[index].Status == testreport.StatusPass || results[index].Status == testreport.StatusFail) && !results[index].EntryNotRun {
				results[index].SourceFile = testMethods[testCaseKey(cases[index])].File
			}
			suites[className] = append(suites[className], results[index])
		}
	}
	if ctx.Err() == nil {
		persistAgedVisualforceDigests(index.Project.Root, generation.metadata)
	}
	var reportStarted time.Time
	if runState.counters.enabled {
		reportStarted = time.Now()
	}

	run := testreport.Run{
		Name:       "glade test",
		DurationMS: time.Since(started).Milliseconds(),
	}
	for _, name := range order {
		run.Suites = append(run.Suites, testreport.Suite{Name: name, Cases: suites[name]})
		for _, index := range suiteIndexes[name] {
			for _, setup := range planned[index].passedSetups {
				if hasModifier(setup.Modifiers, "TestSetup") {
					run.SetupResults = append(run.SetupResults, testreport.Case{
						ClassName: name, MethodName: methodShortName(setup.Name),
						SourceFile: setup.File, Status: testreport.StatusPass,
					})
				}
			}
		}
	}
	if opts.coverage != nil {
		opts.coverage.attach(&run, coverageProject(index, sources), opts.CoverageGate, opts.CoverageSynchronous, opts.CoverageIncludeUncovered)
	}
	if runState.counters.enabled {
		runState.counters.recordObservedPhaseDuration(&runState.counters.phases.reportAssemblyNS, time.Since(reportStarted))
	}
	return run
}

func (sources *sourceCache) flowMetadataVersionError(root string) error {
	if root == "" {
		return nil
	}
	p, err := sources.capturedProjectSnapshot(root)
	if err != nil || len(p.FlowFiles) == 0 {
		return nil
	}
	metadata, err := automation.LoadProject(p, sources.readCapturedProjectMetadata)
	if err != nil {
		return nil
	}
	return metadata.FlowMetadataVersionError()
}

func compileErrorRun(cases []TestCase, compileErr error, started time.Time, opts Options) testreport.Run {
	if len(cases) == 0 {
		cases = []TestCase{{
			ClassName:  "project",
			MethodName: "compile",
		}}
	}
	fullMessage := compileErr.Error()
	// Only the dependency diagnostic list is shortened on later cases. Any
	// other error (snapshot, version, runtime, generation, gate, setup or test
	// source) keeps its complete text on every case.
	repeatedMessage := fullMessage
	var listed *compileDiagnosticsError
	if errors.As(compileErr, &listed) {
		repeatedMessage = compileErrorRepeatedMessage(listed.lines, cases[0])
	}
	return unexecutedCaseRun(cases, started, opts, "fail", func(i int, testCase TestCase) testreport.Case {
		message := fullMessage
		if i > 0 {
			message = repeatedMessage
		}
		return testreport.Case{
			ClassName:          testCase.ClassName,
			MethodName:         testCase.MethodName,
			SelectedSourceFile: testCase.File,
			Status:             testreport.StatusCompileError,
			Problem:            problem("CompileError", message, testCase),
		}
	})
}

// unexecutedCaseRun reports the compile outcome followed by one terminal
// result per selection, preserving suite order and empty selections.
func unexecutedCaseRun(cases []TestCase, started time.Time, opts Options, compileStatus string, result func(int, TestCase) testreport.Case) testreport.Run {
	run := testreport.Run{
		Name:       "glade test",
		DurationMS: time.Since(started).Milliseconds(),
	}
	if opts.Progress != nil {
		reportProgress(opts, TestProgress{Event: "compile_done", DurationMS: run.DurationMS, Status: compileStatus})
	}
	suiteIndexes := make(map[string]int)
	for i, testCase := range cases {
		index, ok := suiteIndexes[testCase.ClassName]
		if !ok {
			index = len(run.Suites)
			suiteIndexes[testCase.ClassName] = index
			run.Suites = append(run.Suites, testreport.Suite{Name: testCase.ClassName})
		}
		c := result(i, testCase)
		run.Suites[index].Cases = append(run.Suites[index].Cases, c)
		if opts.Progress != nil {
			reportProgress(opts, TestProgress{
				Event: "test_done", ClassName: testCase.ClassName, MethodName: testCase.MethodName,
				Status: string(c.Status),
			})
		}
	}
	return run
}

// compileErrorRepeatedMessage is the problem message of every whole-project
// compile-error case after the first. The first case carries the complete
// diagnostic list; repeating it on every selected test made one run's output
// grow with tests times diagnostics. Each later case keeps the first
// diagnostic, which names the root cause, and points to the full list. A
// diagnostic whose own message spans lines stays whole.
func compileErrorRepeatedMessage(lines []string, first TestCase) string {
	if len(lines) <= 1 {
		return strings.Join(lines, "\n")
	}
	more := len(lines) - 1
	noun := "diagnostics"
	if more == 1 {
		noun = "diagnostic"
	}
	return fmt.Sprintf("%s\n(%d more compile %s; the full list is on %s.%s)", lines[0], more, noun, first.ClassName, first.MethodName)
}

// compileDiagnosticsError is the error-diagnostic list indexCompileError
// builds, one entry per distinct diagnostic.
type compileDiagnosticsError struct {
	lines []string
}

func (e *compileDiagnosticsError) Error() string {
	return strings.Join(e.lines, "\n")
}

func indexCompileError(diagnostics []diagnostic.Diagnostic) error {
	var messages []string
	seen := make(map[string]bool)
	for _, diag := range diagnostics {
		if diag.Severity != diagnostic.Error {
			continue
		}
		var message strings.Builder
		if diag.File != "" {
			message.WriteString(diag.File)
			if diag.Range != nil && diag.Range.Start.Line > 0 {
				_, _ = fmt.Fprintf(&message, ":%d:%d", diag.Range.Start.Line, diag.Range.Start.Column)
			}
			message.WriteString(": ")
		}
		if diag.Code != "" {
			message.WriteString(diag.Code)
			message.WriteString(": ")
		}
		if diag.NativeMessage != "" {
			message.WriteString(diag.NativeMessage)
		} else {
			message.WriteString(diag.Message)
		}
		// Identical lines (for example one ambiguity reported for each package
		// of the same project) add nothing; list each once.
		if line := message.String(); !seen[line] {
			seen[line] = true
			messages = append(messages, line)
		}
	}
	if len(messages) == 0 {
		return nil
	}
	return &compileDiagnosticsError{lines: messages}
}

var (
	semaDiagnosticsCacheMu   sync.RWMutex
	semaDiagnosticsCache     = make(map[runtimeCacheKey][]diagnostic.Diagnostic)
	semanticResults          = semanticcache.NewManager(semanticcache.Limits{MaxEntries: 8, MaxBytes: 512 << 20})
	snapshotValidationHookMu sync.RWMutex
	snapshotValidationHook   func(string)
)

// SetSnapshotValidationHookForTesting observes snapshot validation and
// publication stages. The returned function restores the previous hook.
func SetSnapshotValidationHookForTesting(hook func(string)) func() {
	return setSnapshotValidationHookForTesting(hook)
}

func setSnapshotValidationHookForTesting(hook func(string)) func() {
	snapshotValidationHookMu.Lock()
	previous := snapshotValidationHook
	snapshotValidationHook = hook
	snapshotValidationHookMu.Unlock()
	return func() {
		snapshotValidationHookMu.Lock()
		snapshotValidationHook = previous
		snapshotValidationHookMu.Unlock()
	}
}

func invokeSnapshotValidationHook(stage string) {
	snapshotValidationHookMu.RLock()
	hook := snapshotValidationHook
	snapshotValidationHookMu.RUnlock()
	if hook != nil {
		hook(stage)
	}
}

// semanticCompileError runs the same non-performance semantic analysis used
// by `glade check` (sema.AnalyzeWithOptions with SuppressPerformanceDiagnostics)
// before any test discovery, caching, or method compilation, so invalid Apex
// never executes as a test. index.Diagnostics (parse/index errors) are
// already included in the analyzer's Result.Diagnostics, so this is the one
// validator for both index and semantic error diagnostics; there is no
// separate/divergent check. The result is cached by the same source-digest
// identity used by the runtime compile caches, since semantic analysis is
// otherwise repeated on every call with unchanged sources.

func semanticCompileErrorWithHooks(ctx context.Context, index typesys.Index, artifacts *typesys.BuildArtifacts, sources *sourceCache, generation runtimeGeneration, hooks semanticGateHooks, cacheAllowed bool, counters ...*runPerfCounters) error {
	diagnostics, err := semanticGateDiagnostics(ctx, index, artifacts, sources, generation, hooks, cacheAllowed, "", nil, counters...)
	if err != nil {
		return err
	}
	return indexCompileError(diagnostics)
}

// semanticGateDiagnostics returns the semantic gate's diagnostics. A non-nil
// error is a snapshot or cache failure, not an Apex compile error. cacheSlot
// names a separate on-disk semantic result for a compile-gate project subset,
// so a scoped rerun does not replace the complete project's cached result.
func semanticGateDiagnostics(ctx context.Context, index typesys.Index, artifacts *typesys.BuildArtifacts, sources *sourceCache, generation runtimeGeneration, hooks semanticGateHooks, cacheAllowed bool, cacheSlot string, gate *compileGate, counters ...*runPerfCounters) ([]diagnostic.Diagnostic, error) {
	validateGeneration := func() error {
		if artifacts != nil {
			return validateCapturedBuildGeneration(index, artifacts, sources.requestDigests)
		}
		return validateRuntimeGeneration(sources)
	}
	if err := validateGeneration(); err != nil {
		key := generation.key
		rememberRuntimeCacheRoot(index, key)
		evictSnapshotCaches(key)
		return nil, err
	}
	if artifacts != nil {
		invokeSnapshotValidationHook("semantic_after_initial_validation")
	}
	perfCounters := perfCounterFor(counters)
	var keyStarted time.Time
	if perfCounters.enabled {
		keyStarted = time.Now()
	}
	key := generation.key
	rememberRuntimeCacheRoot(index, key)
	if hooks.afterIdentity != nil {
		hooks.afterIdentity()
	}
	if perfCounters.enabled {
		perfCounters.recordObservedPhaseDuration(&perfCounters.phases.semanticKeyNS, time.Since(keyStarted))
	}
	var gateStarted time.Time
	if perfCounters.enabled {
		gateStarted = time.Now()
	}
	analyzeOptions := sema.AnalyzeOptions{
		Diagnostics:                    true,
		ExportTypes:                    true,
		SuppressPerformanceDiagnostics: true,
		BuildArtifacts:                 artifacts,
	}
	if artifacts == nil {
		analyzeOptions.CapturedSource = generation.source.capturedSource
	}
	analysisIndex := SemanticAnalysisIndex(index)
	var diagnostics []diagnostic.Diagnostic
	if artifacts == nil {
		semaDiagnosticsCacheMu.RLock()
		cached, ok := semaDiagnosticsCache[key]
		semaDiagnosticsCacheMu.RUnlock()
		if ok && cacheAllowed {
			diagnostics = cached
			if perfCounters.enabled {
				perfCounters.phases.semanticMemoryCacheHits.Add(1)
			}
		} else {
			if perfCounters.enabled {
				perfCounters.phases.semanticCacheMisses.Add(1)
				perfCounters.phases.semanticBuilds.Add(1)
				perfCounters.phases.semanticAnalyses.Add(1)
			}
			result := sema.AnalyzeWithOptions(analysisIndex, analyzeOptions)
			if hooks.afterAnalysis != nil {
				hooks.afterAnalysis()
			}
			diagnostics = result.Diagnostics
			if err := validateGeneration(); err != nil {
				evictSnapshotCaches(key)
				return nil, err
			}
			if cacheAllowed {
				sources.publish(func() {
					semaDiagnosticsCacheMu.Lock()
					semaDiagnosticsCache[key] = diagnostics
					semaDiagnosticsCacheMu.Unlock()
				})
			}
		}
	} else {
		var identity semanticcache.Identity
		var identityErr error
		identityGeneration, _ := ctx.Value(semanticIdentityGenerationKey{}).(*SemanticIdentityGeneration)
		if cacheAllowed && identityGeneration != nil && (!index.Subset || gate != nil) {
			var excluded map[string]bool
			if gate != nil {
				excluded = gate.excludedFiles
			}
			identity, identityErr = identityGeneration.identity(analyzeOptions, index.Subset, excluded)
		} else {
			identity, identityErr = semanticcache.IdentityForBuild(analysisIndex, artifacts, analyzeOptions)
		}
		if identityErr != nil {
			return nil, identityErr
		}
		sources.rememberSemanticResult(identity)
		cachePath := semanticResultCachePath(identity)
		if cacheSlot != "" {
			cachePath = strings.TrimSuffix(cachePath, ".json") + "-" + cacheSlot + ".json"
		}
		result, access, cacheErr := semanticResults.GetOrCompute(ctx, semanticcache.Request{
			Identity:     identity,
			ProjectRoot:  index.Project.Root,
			RelativePath: cachePath,
			NoDisk:       !cacheAllowed,
			BypassMemory: !cacheAllowed,
			Publish:      sources.publish,
		}, func() (sema.Result, error) {
			if perfCounters.enabled {
				perfCounters.phases.semanticCacheMisses.Add(1)
				perfCounters.phases.semanticBuilds.Add(1)
				perfCounters.phases.semanticAnalyses.Add(1)
			}
			analyzed, leaveState := analyzeSemantic(ctx, analysisIndex, analyzeOptions, cacheAllowed, cacheSlot)
			if hooks.afterAnalysis != nil {
				hooks.afterAnalysis()
			}
			invokeSnapshotValidationHook("semantic_before_cache_publication")
			if err := validateGeneration(); err != nil {
				return sema.Result{}, err
			}
			leaveState()
			return analyzed, nil
		})
		if cacheErr != nil {
			if perfCounters.enabled {
				perfCounters.phases.semanticErrors.Add(1)
			}
			semanticResults.Evict(identity)
			evictSnapshotCaches(key)
			return nil, cacheErr
		}
		if perfCounters.enabled {
			perfCounters.recordSemanticCache(identity, access)
			switch access.Source {
			case semanticcache.SourceMemory:
				perfCounters.phases.semanticMemoryCacheHits.Add(1)
			case semanticcache.SourceDisk:
				perfCounters.phases.semanticDiskCacheHits.Add(1)
			}
		}
		diagnostics = result.Diagnostics
		if cacheAllowed {
			published := append([]diagnostic.Diagnostic(nil), diagnostics...)
			sources.publish(func() {
				semaDiagnosticsCacheMu.Lock()
				semaDiagnosticsCache[key] = published
				semaDiagnosticsCacheMu.Unlock()
			})
		}
	}
	if artifacts != nil {
		invokeSnapshotValidationHook("semantic_before_cache_return")
	}
	if err := validateGeneration(); err != nil {
		evictSnapshotCaches(key)
		return nil, err
	}
	if slices.Contains(index.OrgShapeFeatures, "KnowledgeEnabled") {
		// Group metadata comes from the same project snapshot as runtime
		// org setup. Keep the extra diagnostics outside the Apex cache.
		if p, err := sources.capturedProjectSnapshot(index.Project.Root); err == nil {
			if extra := sema.CheckProjectKnowledgeDataCategories(index, p, analyzeOptions); len(extra) != 0 {
				diagnostics = sema.MergeKnowledgeDataCategoryDiagnostics(diagnostics, extra)
			}
		}
	}
	if perfCounters.enabled {
		perfCounters.recordObservedPhaseDuration(&perfCounters.phases.semanticGateNS, time.Since(gateStarted))
	}
	return diagnostics, nil
}

func semanticResultCachePath(identity semanticcache.Identity) string {
	return filepath.Join(".glade", "semantic", "result-"+identity.OptionsFingerprint+".json")
}

func rememberRuntimeCacheRoot(index typesys.Index, key runtimeCacheKey) {
	root := strings.TrimSpace(index.Project.Root)
	if root == "" {
		return
	}
	runtimeCacheRootMu.Lock()
	runtimeCacheRoots[key] = filepath.Clean(root)
	runtimeCacheRootMu.Unlock()
}

func evictSnapshotCaches(key runtimeCacheKey) {
	runtimeCacheMu.Lock()
	delete(runtimeCache, key)
	runtimeCacheMu.Unlock()
	semaDiagnosticsCacheMu.Lock()
	delete(semaDiagnosticsCache, key)
	semaDiagnosticsCacheMu.Unlock()
	prefix := string(key) + "|"
	setupCacheMu.Lock()
	for cacheKey := range setupCache {
		if strings.HasPrefix(cacheKey, prefix) {
			delete(setupCache, cacheKey)
		}
	}
	setupCacheMu.Unlock()
	testCacheMu.Lock()
	for cacheKey := range testCache {
		if strings.HasPrefix(cacheKey, prefix) {
			delete(testCache, cacheKey)
		}
	}
	testCacheMu.Unlock()
	runtimeCacheRootMu.Lock()
	root := runtimeCacheRoots[key]
	delete(runtimeCacheRoots, key)
	runtimeCacheRootMu.Unlock()
	if root != "" {
		_ = startupcache.Clear(root, startupcache.SubdirTest)
	}
}

// validateBuildArtifacts proves that an attached source arena and its digest
// set describe this exact index. A caller that supplies an artifact requests a
// closed snapshot: missing or differently-resolved logical occurrences must
// never fall back to the current filesystem.
func validateBuildArtifacts(index typesys.Index, artifacts *typesys.BuildArtifacts) error {
	if artifacts == nil {
		return nil
	}
	if artifacts.Sources == nil {
		return incompleteSourceSnapshotError("build artifacts are missing sources")
	}
	if artifacts.SourceDigests == nil {
		return incompleteSourceSnapshotError("build artifacts are missing digests")
	}
	if artifacts.ApexMetadataInputs == nil {
		return incompleteSourceSnapshotError("build artifacts are missing Apex metadata inputs")
	}
	seen := make(map[string]bool)
	for _, typ := range index.Types {
		if !typ.HasSourceSnapshot() {
			continue
		}
		key := sourceSnapshotValidationKey(typ.File, typ.SourceRoot, typ.Namespace, typ.Version, typ.Dependency, typ.SourceNamespaceRemaps)
		if seen[key] {
			continue
		}
		seen[key] = true
		if source, ok := artifacts.SourceForType(typ); !ok {
			return incompleteSourceSnapshotError("missing type source " + typ.File)
		} else if err := validateArtifactDigest(typ.File, source.Digest(), artifacts.SourceDigests); err != nil {
			return err
		}
		if _, ok := artifacts.ApexMetadataForType(typ); !ok {
			return incompleteSourceSnapshotError("missing Apex metadata input " + typ.File + "-meta.xml")
		}
	}
	for _, trigger := range index.Triggers {
		if !trigger.HasSourceSnapshot() {
			continue
		}
		key := sourceSnapshotValidationKey(trigger.File, trigger.SourceRoot, trigger.Namespace, trigger.Version, trigger.Dependency, trigger.SourceNamespaceRemaps)
		if seen[key] {
			continue
		}
		seen[key] = true
		if source, ok := artifacts.SourceForTrigger(trigger); !ok {
			return incompleteSourceSnapshotError("missing trigger source " + trigger.File)
		} else if err := validateArtifactDigest(trigger.File, source.Digest(), artifacts.SourceDigests); err != nil {
			return err
		}
		if _, ok := artifacts.ApexMetadataForTrigger(trigger); !ok {
			return incompleteSourceSnapshotError("missing Apex metadata input " + trigger.File + "-meta.xml")
		}
	}
	return nil
}

// validateCapturedBuildGeneration validates all source and Apex metadata
// inputs against an artifact snapshot. It is intentionally separate from the
// compiler source cache: callers use it immediately before cache returns and
// publications, while compilation consumes the captured arena bytes. request
// is the generation seal that holds each file's evidence across boundaries.
func validateCapturedBuildGeneration(index typesys.Index, artifacts *typesys.BuildArtifacts, request *requestFileDigests) error {
	if artifacts == nil {
		return nil
	}
	if err := validateBuildArtifacts(index, artifacts); err != nil {
		return err
	}
	seen := make(map[string]bool)
	validate := func(file, occurrence string, metadata typesys.ApexMetadataInput, metadataOK bool) error {
		if seen[occurrence] {
			return nil
		}
		seen[occurrence] = true
		if !metadataOK {
			return incompleteSourceSnapshotError("missing Apex metadata input " + file + "-meta.xml")
		}
		expected, ok := artifacts.SourceDigests.Digest(file)
		if !ok {
			return incompleteSourceSnapshotError("missing digest for " + file)
		}
		actual, err := request.current(file, expected)
		if err != nil {
			return sourceSnapshotMismatch(file, expected, nil, err)
		}
		if actual != expected {
			return sourceSnapshotMismatch(file, expected, &actual, nil)
		}
		return validateApexMetadataInput(file+"-meta.xml", metadata, request)
	}
	for _, typ := range index.Types {
		if typ.HasSourceSnapshot() {
			metadata, ok := artifacts.ApexMetadataForType(typ)
			occurrence := sourceSnapshotValidationKey(typ.File, typ.SourceRoot, typ.Namespace, typ.Version, typ.Dependency, typ.SourceNamespaceRemaps)
			if err := validate(typ.File, occurrence, metadata, ok); err != nil {
				return err
			}
		}
	}
	for _, trigger := range index.Triggers {
		if trigger.HasSourceSnapshot() {
			metadata, ok := artifacts.ApexMetadataForTrigger(trigger)
			occurrence := sourceSnapshotValidationKey(trigger.File, trigger.SourceRoot, trigger.Namespace, trigger.Version, trigger.Dependency, trigger.SourceNamespaceRemaps)
			if err := validate(trigger.File, occurrence, metadata, ok); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateApexMetadataInput(path string, expected typesys.ApexMetadataInput, request *requestFileDigests) error {
	if !expected.Present {
		return request.absent(path)
	}
	actual, err := request.current(path, expected.Digest)
	if err != nil {
		return sourceSnapshotMismatch(path, expected.Digest, nil, err)
	}
	if actual != expected.Digest {
		return sourceSnapshotMismatch(path, expected.Digest, &actual, nil)
	}
	return nil
}

func sourceSnapshotMismatch(file string, expected [sha256.Size]byte, actual *[sha256.Size]byte, cause error) error {
	mismatch := &SourceSnapshotMismatchError{File: file, ExpectedSHA256: hex.EncodeToString(expected[:]), Cause: cause}
	if actual != nil {
		mismatch.ActualSHA256 = hex.EncodeToString(actual[:])
	}
	return mismatch
}

func sourceSnapshotValidationKey(file, root, namespace, version string, dependency bool, remaps []namespaceremap.Rule) string {
	return strings.Join([]string{file, root, namespace, version, strconv.FormatBool(dependency), namespaceremap.Fingerprint(remaps)}, "\x00")
}

func validateArtifactDigest(file string, actual [sha256.Size]byte, digests *typesys.SourceDigestSet) error {
	expected, ok := digests.Digest(file)
	if !ok {
		return incompleteSourceSnapshotError("missing digest for " + file)
	}
	if expected == actual {
		return nil
	}
	return &SourceSnapshotMismatchError{
		File:           file,
		ExpectedSHA256: hex.EncodeToString(expected[:]),
		ActualSHA256:   hex.EncodeToString(actual[:]),
		Cause:          errors.New("source snapshot digest does not match its captured source"),
	}
}

func incompleteSourceSnapshotError(reason string) error {
	return &SourceSnapshotMismatchError{File: "build artifacts", Cause: errors.New("source snapshot is incomplete: " + reason)}
}

// SemanticAnalysisIndex returns a copy of index whose Objects/Fields slices
// do not alias the caller's backing arrays. typesys.Index documents that
// nested payloads may be structurally shared between snapshots and must not
// be mutated after publication, but sema's schema-inference passes upsert
// inferred fields onto index.Objects[i].Fields in place. RunCasesContext
// reuses the same index for runtime/org construction after this check, so
// without this copy sema's inferred-field synthesis (e.g. a Name field
// missing the Required flag a full schema load would set) would leak into
// the org the test actually runs against.
func SemanticAnalysisIndex(index typesys.Index) typesys.Index {
	if len(index.Objects) == 0 {
		return index
	}
	objects := make([]schema.Object, len(index.Objects))
	for i, object := range index.Objects {
		if len(object.Fields) > 0 {
			object.Fields = append([]schema.Field(nil), object.Fields...)
		}
		objects[i] = object
	}
	index.Objects = objects
	return index
}

func useDiskRuntimeCache(opts Options) bool {
	return ResolveDiskRuntimeCachePolicy(opts).Enabled
}

type testCasePlan struct {
	TestCase           TestCase
	TestMethod         vm.Method
	TestRuntimeMethods []vm.Method
	TestMethodErr      error
	InvokeProgram      ir.Program
	InvokeProgErr      error
	passedSetups       []vm.Method
	SetupErr           error
	SetupOrg           storage.OrgState
	SetupRandom        uint64
	SetupLimits        vm.Limits
	SetupShared        bool
}

type testSetupResult struct {
	Org         storage.OrgState
	Err         error
	Random      uint64
	Limits      vm.Limits
	OrgIsShared bool
}

type runtimeCacheKey string

type runtimeCacheEntry struct {
	Methods                      map[string]vm.Method
	Classes                      []vm.Class
	Triggers                     []vm.Trigger
	TriggerErrors                []error
	PageNames                    []string
	pageRegistry                 pageRegistryState
	BaseErr                      error
	restored                     vm.RestoredRuntimeTemplate
	patchAuthority               *runtimePatchAuthority
	executionProjectionValidated bool
	// Keeps the shared platform prefix alive while this entry shares its data.
	standardPrefix *standardRuntimePrefix
}

// runtimeExecutionView is the immutable subset of a compiled runtime needed by
// RunCasesContext after project compilation. The full compiled payload remains
// cache-owned so runner startup does not deep-clone methods, classes, triggers,
// page names, or patch authority that it never reads.
type runtimeExecutionView struct {
	TriggerErrors          []error
	BaseErr                error
	restored               vm.RestoredRuntimeTemplate
	registryDependentPages bool
}

type CompiledProjectRuntime struct {
	slackCatalog    *slacklocal.Catalog
	Methods         map[string]vm.Method `json:"methods,omitempty"`
	Classes         []vm.Class           `json:"classes,omitempty"`
	Triggers        []vm.Trigger         `json:"triggers,omitempty"`
	PageNames       []string             `json:"pageNames,omitempty"`
	expressionTypes vm.ExpressionTypeResolver

	// PagesDeclared reports that the project declares page sources, so
	// PageNames is the whole registry even when it is empty.
	PagesDeclared bool `json:"pagesDeclared,omitempty"`
}

type setupCompileCacheEntry struct {
	Methods     map[string][]vm.Method
	Errors      map[string]error
	Programs    map[string][]ir.Program
	ProgramErrs map[string]error
}

// testCompileCacheEntry holds compiled test methods. Invocation programs are
// compiled per call for the requested cases and are never cached.
type testCompileCacheEntry struct {
	Methods    map[string]vm.Method
	MethodErrs map[string]error
}

var (
	runtimeCacheMu     sync.RWMutex
	runtimeCache       = make(map[runtimeCacheKey]runtimeCacheEntry)
	runtimeCacheRootMu sync.Mutex
	runtimeCacheRoots  = make(map[runtimeCacheKey]string)
	setupCacheMu       sync.RWMutex
	setupCache         = make(map[string]setupCompileCacheEntry)
	testCacheMu        sync.RWMutex
	testCache          = make(map[string]testCompileCacheEntry)
)

func runtimeKey(index typesys.Index) runtimeCacheKey {
	return runtimeContentKey(index, nil)
}

// RuntimeContentKey returns the compiled runtime content key.
func RuntimeContentKey(index typesys.Index, digests *typesys.SourceDigestSet) string {
	return string(runtimeContentKey(index, digests))
}

func runtimeContentKey(index typesys.Index, digests *typesys.SourceDigestSet) runtimeCacheKey {
	sources := newSourceCache()
	resolvedDigests, err := authoritativeRuntimeSourceDigests(index, digests)
	if err == nil {
		if generation, generationErr := prepareRuntimeGeneration(index, resolvedDigests, sources); generationErr == nil {
			return generation.key
		}
	}
	// RuntimeContentKey predates generation validation and cannot return an
	// error. Preserve its deterministic fallback for incomplete or concurrently
	// changing inputs; runtime construction still rejects those inputs before
	// cache lookup or publication.
	return runtimeKeyWithSourceDigests(index, digests, os.ReadFile)
}

func runtimeKeyWithSourceDigests(index typesys.Index, digests *typesys.SourceDigestSet, readFile func(string) ([]byte, error)) runtimeCacheKey {
	var lookup func(string) ([sha256.Size]byte, bool)
	if digests != nil {
		lookup = digests.Digest
	}
	return runtimeKeyWithDigestLookup(index, lookup, readFile)
}

func runtimeKeyWithDigestLookup(index typesys.Index, lookup func(string) ([sha256.Size]byte, bool), readFile func(string) ([]byte, error), views ...*inputview.View) runtimeCacheKey {
	var view *inputview.View
	if len(views) > 0 {
		view = views[0]
	}
	if readFile == nil {
		readFile = os.ReadFile
	}
	h := fnv.New128a()
	write := func(s string) {
		_, _ = h.Write([]byte(s))
		_, _ = h.Write([]byte{0})
	}
	seenFiles := make(map[string]bool)
	for _, typ := range index.Types {
		if typ.HasSourceSnapshot() && typ.File != "" {
			seenFiles[typ.File] = true
		}
	}
	for _, trigger := range index.Triggers {
		if trigger.HasSourceSnapshot() && trigger.File != "" {
			seenFiles[trigger.File] = true
		}
	}
	useSnapshot := lookup != nil
	if useSnapshot {
		for file := range seenFiles {
			if _, ok := lookup(file); !ok {
				useSnapshot = false
				break
			}
		}
	}
	clear(seenFiles)
	writeFileBody := func(file string) {
		if file == "" || seenFiles[file] {
			return
		}
		seenFiles[file] = true
		write("file:" + file)
		var digest [sha256.Size]byte
		if useSnapshot {
			digest, _ = lookup(file)
		} else {
			data, err := readFile(file)
			if err != nil {
				write("read-error:" + err.Error())
				return
			}
			digest = sha256.Sum256(data)
		}
		_, _ = h.Write(digest[:])
		_, _ = h.Write([]byte{0})
	}
	write(index.Project.Root)
	write(index.Project.Namespace)
	for _, ns := range index.SourceNamespaces {
		write("source-namespace:" + ns)
	}
	if index.Project.DeclaredPackages != "" {
		write("declared-packages:" + index.Project.DeclaredPackages)
	}
	write(index.Project.SourceAPIVersion)
	write("event-trigger-subscribers-v1")
	// Invalidate seeds created before hierarchy settings entered this identity,
	// including a cached enabled seed produced under the old empty key.
	write("org-hierarchy-access-v1")
	if domainURL, objects, err := project.OrgRuntimeSettingsWithInputs(view, index.Project.Root); err != nil {
		write("org-domain-url-error:" + err.Error())
	} else {
		if domainURL != "" {
			write("org-domain-url:" + domainURL)
		}
		for _, object := range objects {
			write("org-hierarchy-access:" + strings.ToLower(object))
		}
	}
	write(fmt.Sprintf("types:%d triggers:%d objects:%d cmdt:%d", len(index.Types), len(index.Triggers), len(index.Objects), len(index.CustomMetadataRecords)))
	semanticMetadata, err := json.Marshal(struct {
		Objects               []schema.Object               `json:"objects"`
		CustomMetadataRecords []schema.CustomMetadataRecord `json:"customMetadataRecords,omitempty"`
		Dependencies          []typesys.DependencyInfo      `json:"dependencies,omitempty"`
		Diagnostics           []diagnostic.Diagnostic       `json:"diagnostics,omitempty"`
		OrgShapeFeatures      []string                      `json:"orgShapeFeatures,omitempty"`
	}{
		Objects:               index.Objects,
		CustomMetadataRecords: index.CustomMetadataRecords,
		Dependencies:          index.Dependencies,
		Diagnostics:           index.Diagnostics,
		OrgShapeFeatures:      index.OrgShapeFeatures,
	})
	if err != nil {
		write("semantic-metadata-error:" + err.Error())
	} else {
		_, _ = h.Write(semanticMetadata)
		_, _ = h.Write([]byte{0})
	}
	for _, typ := range index.Types {
		write(typ.File)
		write(typ.Name)
		write(typ.Namespace)
		write(typ.SourceRoot)
		write(typ.Version)
		write(typ.EffectiveAPIVersion)
		write(fmt.Sprintf("dependency:%t artifact:%t sourceBacked:%t", typ.Dependency, typ.Artifact, typ.HasSourceSnapshot()))
		write(namespaceremap.Fingerprint(typ.SourceNamespaceRemaps))
		if typ.HasSourceSnapshot() {
			writeFileBody(typ.File)
		}
	}
	for _, trig := range index.Triggers {
		write(trig.File)
		write(trig.Name)
		write(trig.Namespace)
		write(trig.ObjectName)
		write(trig.SourceRoot)
		write(trig.Version)
		write(trig.EffectiveAPIVersion)
		write(fmt.Sprintf("dependency:%t sourceBacked:%t", trig.Dependency, trig.HasSourceSnapshot()))
		write(namespaceremap.Fingerprint(trig.SourceNamespaceRemaps))
		if trig.HasSourceSnapshot() {
			writeFileBody(trig.File)
		}
	}
	return runtimeCacheKey(hex.EncodeToString(h.Sum(nil)))
}

type runtimeMetadataAuthority string

const (
	runtimeMetadataAuthorityLegacy   runtimeMetadataAuthority = "legacy-live"
	runtimeMetadataAuthorityArtifact runtimeMetadataAuthority = "build-artifacts"
)

type runtimeMetadataGeneration struct {
	hasVisualforcePages         bool // controller fallback can launch its own index and semantic workers
	standardDuplicateRules      bool
	orgShapeFeatures            []string
	processBuilderPackageOrder  []string
	authority                   runtimeMetadataAuthority
	inputs                      map[string]typesys.ApexMetadataInput
	apiVersions                 map[string]apexFileVersions
	visualforceInputs           map[string]bool
	visualforceAPIFallbacks     map[string]string
	recentVisualforce           map[string]recentVisualforceInput
	recentVisualforceBytes      int64
	allowVisualforceDiskDigests bool
	persistVisualforceAtEnd     bool
}

func (generation runtimeMetadataGeneration) trustedVisualforceDigest(path string) ([sha256.Size]byte, bool) {
	if !generation.visualforceInputs[path] {
		return [sha256.Size]byte{}, false
	}
	if recent, ok := generation.recentVisualforce[path]; ok {
		if recent.matches(path) {
			return recent.digest, true
		}
		return [sha256.Size]byte{}, false
	}
	return trustedCurrentFileDigest(path)
}

type runtimeDigestLookup struct {
	eligible func(string) bool
	current  func(string) ([sha256.Size]byte, bool)
}

func (generation runtimeMetadataGeneration) visualforceDigestLookup() *runtimeDigestLookup {
	if len(generation.visualforceInputs) == 0 {
		return nil
	}
	return &runtimeDigestLookup{
		eligible: func(path string) bool { return generation.visualforceInputs[path] },
		current:  generation.trustedVisualforceDigest,
	}
}

// diskInputDigestLookup is the startup cache's view of this generation's
// inputs. An Apex source or companion metadata file is answered by the
// request's seal, so the cache lookup and the publication read no source a
// boundary or the seal already accounts for; a Visualforce input keeps its
// own trusted digest.
func (generation runtimeGeneration) diskInputDigestLookup(request *requestFileDigests) *runtimeDigestLookup {
	captured := func(path string) ([sha256.Size]byte, bool) {
		if source, ok := generation.source.inputs[path]; ok {
			return source.digest, true
		}
		if generation.metadata.visualforceInputs[path] {
			return [sha256.Size]byte{}, false
		}
		input, ok := generation.metadata.inputs[path]
		return input.Digest, ok && input.Present
	}
	return &runtimeDigestLookup{
		eligible: func(path string) bool {
			if _, ok := captured(path); ok {
				return true
			}
			return generation.metadata.visualforceInputs[path]
		},
		current: func(path string) ([sha256.Size]byte, bool) {
			expected, ok := captured(path)
			if !ok {
				return generation.metadata.trustedVisualforceDigest(path)
			}
			digest, err := request.current(path, expected)
			return digest, err == nil
		},
	}
}

type runtimeSourceInput struct {
	digest [sha256.Size]byte
	raw    string
}

type runtimeSourceGeneration struct {
	inputs map[string]runtimeSourceInput
}

func (generation runtimeSourceGeneration) capturedSource(file string) (string, bool) {
	input, ok := generation.inputs[file]
	return input.raw, ok
}

type runtimeGeneration struct {
	source   runtimeSourceGeneration
	metadata runtimeMetadataGeneration
	key      runtimeCacheKey
	// controllerCompilation is the semantic gate's analysis of this
	// generation, offered to the Visualforce controller compile gate so page
	// registration does not build and analyze the project a second time.
	controllerCompilation *visualforce.ControllerCompilation
	// A transition can capture registrations before falling back to a cached runtime.
	cachedPagePublications []func()
	// awaitControllerCompilation, when set, supplies controllerCompilation
	// once the semantic gate finishes, so the project compile can start
	// beside the gate. ok false abandons the build; see errRuntimeAbandoned.
	awaitControllerCompilation func() (compilation *visualforce.ControllerCompilation, ok bool)
	// oneShot is Options.OneShotProcess for the run that prepared this
	// generation. It is not part of any cache key.
	oneShot bool
	// deferCacheWrite is Options.DeferRuntimeCacheWrite, also no key.
	deferCacheWrite bool
}

func (generation runtimeGeneration) publishCachedPages(sources *sourceCache) {
	for _, publish := range generation.cachedPagePublications {
		sources.publish(publish)
	}
}

func runtimeKeyWithSourceGeneration(index typesys.Index, generation runtimeSourceGeneration, view *inputview.View) runtimeCacheKey {
	lookup := func(file string) ([sha256.Size]byte, bool) {
		input, ok := generation.inputs[file]
		return input.digest, ok
	}
	readCaptured := func(file string) ([]byte, error) {
		input, ok := generation.inputs[file]
		if !ok {
			return nil, os.ErrNotExist
		}
		return []byte(input.raw), nil
	}
	return runtimeKeyWithDigestLookup(index, lookup, readCaptured, view)
}

func runtimeKeyWithMetadataGeneration(base runtimeCacheKey, generation runtimeMetadataGeneration) runtimeCacheKey {
	h := fnv.New128a()
	write := func(value string) {
		_, _ = h.Write([]byte(value))
		_, _ = h.Write([]byte{0})
	}
	write("apextest-runtime-metadata-v2")
	write(string(base))
	write(string(generation.authority))
	write("standard-duplicate-rules:" + strconv.FormatBool(generation.standardDuplicateRules))
	for _, feature := range generation.orgShapeFeatures {
		write("org-shape-feature:" + feature)
	}
	for _, path := range generation.processBuilderPackageOrder {
		write("process-builder-package:" + path)
	}
	for _, root := range slices.Sorted(maps.Keys(generation.visualforceAPIFallbacks)) {
		write("visualforce-api-fallback:" + root)
		write(generation.visualforceAPIFallbacks[root])
	}
	paths := make([]string, 0, len(generation.inputs))
	for path := range generation.inputs {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		input := generation.inputs[path]
		write(path)
		write(strconv.FormatBool(input.Present))
		_, _ = h.Write(input.Digest[:])
		_, _ = h.Write([]byte{0})
		versions := generation.apiVersions[strings.TrimSuffix(path, "-meta.xml")]
		write(versions.execution)
		if versions.saved != "" {
			write(versions.saved)
		}
	}
	return runtimeCacheKey(hex.EncodeToString(h.Sum(nil)))
}

func cloneRuntimeCacheEntry(in runtimeCacheEntry) runtimeCacheEntry {
	out, _ := cloneRuntimeCacheEntryChecked(in)
	return out
}

func cloneRuntimeCacheEntryChecked(in runtimeCacheEntry) (runtimeCacheEntry, bool) {
	methods, ok := runtimePatchCloneMethods(in.Methods)
	if !ok {
		return runtimeCacheEntry{}, false
	}
	var classes []vm.Class
	if in.Classes != nil {
		classes = make([]vm.Class, len(in.Classes))
	}
	for i, class := range in.Classes {
		classes[i], ok = runtimePatchCloneClass(class)
		if !ok {
			return runtimeCacheEntry{}, false
		}
	}
	var triggers []vm.Trigger
	if in.Triggers != nil {
		triggers = make([]vm.Trigger, len(in.Triggers))
	}
	for i, trigger := range in.Triggers {
		program, programOK := runtimePatchCloneProgram(trigger.Program, make(map[*ir.Expr]bool), 0)
		if !programOK {
			return runtimeCacheEntry{}, false
		}
		triggers[i] = trigger
		triggers[i].Program = program
		triggers[i].LocalMethods, ok = runtimePatchCloneMethods(trigger.LocalMethods)
		if !ok {
			return runtimeCacheEntry{}, false
		}
	}
	var authority *runtimePatchAuthority
	if in.patchAuthority != nil {
		copied := *in.patchAuthority
		if in.patchAuthority.sourceReferences != nil {
			copied.sourceReferences = make(map[string]string, len(in.patchAuthority.sourceReferences))
			for path, reference := range in.patchAuthority.sourceReferences {
				copied.sourceReferences[path] = reference
			}
		}
		copied.affected = runtimePatchCloneSlice(in.patchAuthority.affected)
		authority = &copied
	}
	return runtimeCacheEntry{
		Methods:        methods,
		Classes:        classes,
		Triggers:       triggers,
		TriggerErrors:  runtimePatchCloneSlice(in.TriggerErrors),
		PageNames:      runtimePatchCloneSlice(in.PageNames),
		pageRegistry:   in.pageRegistry,
		BaseErr:        in.BaseErr,
		restored:       in.restored,
		patchAuthority: authority,
		standardPrefix: in.standardPrefix,
		// A successful full structural clone is itself a validation boundary.
		executionProjectionValidated: true,
	}, true
}

func runtimeExecutionViewFromEntry(in runtimeCacheEntry) (runtimeExecutionView, bool) {
	if !in.restored.Valid() {
		return runtimeExecutionView{}, false
	}
	return runtimeExecutionView{
		TriggerErrors:          runtimePatchCloneSlice(in.TriggerErrors),
		BaseErr:                in.BaseErr,
		restored:               in.restored,
		registryDependentPages: in.pageRegistry.dependent(),
	}, true
}

func runtimeExecutionProjection(in runtimeCacheEntry) (runtimeExecutionView, bool) {
	// The marker is internal and never serialized. Only compiler-owned entries,
	// structurally validated disk entries, and successful full clones receive
	// it. Hand-injected or malformed entries therefore fail closed.
	if !in.executionProjectionValidated {
		return runtimeExecutionView{}, false
	}
	return runtimeExecutionViewFromEntry(in)
}

func runtimeCacheEntryUsable(entry runtimeCacheEntry) bool {
	return entry.restored.Valid() && (entry.patchAuthority == nil || runtimePatchAuthorityMatchesPayload(entry))
}

func validMemoryRuntimeEntry(key runtimeCacheKey) (runtimeCacheEntry, bool) {
	return validMemoryRuntimeProjection(key, cloneRuntimeCacheEntryChecked)
}

func validMemoryRuntimeExecution(key runtimeCacheKey) (runtimeExecutionView, bool) {
	return validMemoryRuntimeProjection(key, runtimeExecutionProjection)
}

func validMemoryRuntimeProjection[T any](key runtimeCacheKey, project func(runtimeCacheEntry) (T, bool)) (T, bool) {
	found := false
	projected, ok := func() (T, bool) {
		runtimeCacheMu.RLock()
		defer runtimeCacheMu.RUnlock()
		var cached runtimeCacheEntry
		cached, found = runtimeCache[key]
		if found && runtimeCacheEntryUsable(cached) {
			return project(cached)
		}
		var zero T
		return zero, false
	}()
	if ok {
		touchRuntimeCacheKey(key)
		return projected, true
	}
	if !found {
		return projected, false
	}
	return recheckMemoryRuntimeProjectionAfterInvalidObservation(key, project)
}

func recheckMemoryRuntimeEntryAfterInvalidObservation(key runtimeCacheKey) (runtimeCacheEntry, bool) {
	return recheckMemoryRuntimeProjectionAfterInvalidObservation(key, cloneRuntimeCacheEntryChecked)
}

func recheckMemoryRuntimeProjectionAfterInvalidObservation[T any](key runtimeCacheKey, project func(runtimeCacheEntry) (T, bool)) (T, bool) {
	// Recheck under the write lock so an invalid observation cannot evict a
	// concurrently published valid replacement.
	var zero T
	projected, ok := func() (T, bool) {
		runtimeCacheMu.Lock()
		defer runtimeCacheMu.Unlock()
		cached, found := runtimeCache[key]
		if found && runtimeCacheEntryUsable(cached) {
			if value, valid := project(cached); valid {
				return value, true
			}
		}
		delete(runtimeCache, key)
		return zero, false
	}()
	if ok {
		touchRuntimeCacheKey(key)
	}
	return projected, ok
}

func authoritativeRuntimeSourceDigests(index typesys.Index, digests *typesys.SourceDigestSet) (*typesys.SourceDigestSet, error) {
	if digests == nil {
		return nil, nil
	}
	seen := make(map[string]bool)
	complete := true
	var mismatch error
	check := func(file string) {
		if file == "" || seen[file] {
			return
		}
		seen[file] = true
		supplied, ok := digests.Digest(file)
		if !ok {
			complete = false
			return
		}
		expected, indexOK := index.SourceDigest(file)
		if !indexOK {
			complete = false
			return
		}
		if supplied != expected && mismatch == nil {
			mismatch = sourceSnapshotMismatch(file, expected, &supplied, errors.New("source digest does not match the index generation"))
		}
	}
	for _, typ := range index.Types {
		if typ.HasSourceSnapshot() {
			check(typ.File)
		}
	}
	for _, trigger := range index.Triggers {
		if trigger.HasSourceSnapshot() {
			check(trigger.File)
		}
	}
	if !complete {
		return nil, incompleteSourceSnapshotError("missing digest for a source-backed index occurrence")
	}
	if mismatch != nil {
		return nil, mismatch
	}
	return digests, nil
}

func preloadRuntimeSources(index typesys.Index, sources *sourceCache) error {
	seen := make(map[string]bool)
	preload := func(file string) error {
		sources.build.check()
		if file == "" || seen[file] {
			return nil
		}
		seen[file] = true
		_, err := sources.read(file)
		return err
	}
	for _, typ := range index.Types {
		if !typ.HasSourceSnapshot() {
			continue
		}
		if err := preload(typ.File); err != nil {
			return err
		}
	}
	for _, trigger := range index.Triggers {
		if !trigger.HasSourceSnapshot() {
			continue
		}
		if err := preload(trigger.File); err != nil {
			return err
		}
	}
	return sources.sourceSnapshotError()
}

func validateRuntimeSourceDigests(index typesys.Index, digests *typesys.SourceDigestSet, request *requestFileDigests) error {
	if digests == nil {
		return nil
	}
	seen := make(map[string]bool)
	validate := func(file string) error {
		if file == "" || seen[file] {
			return nil
		}
		seen[file] = true
		expected, ok := digests.Digest(file)
		if !ok {
			return incompleteSourceSnapshotError("missing digest for " + file)
		}
		actual, err := request.current(file, expected)
		if err != nil {
			return sourceSnapshotMismatch(file, expected, nil, err)
		}
		if actual != expected {
			return sourceSnapshotMismatch(file, expected, &actual, nil)
		}
		return nil
	}
	for _, typ := range index.Types {
		if typ.HasSourceSnapshot() {
			if err := validate(typ.File); err != nil {
				return err
			}
		}
	}
	for _, trigger := range index.Triggers {
		if trigger.HasSourceSnapshot() {
			if err := validate(trigger.File); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateDigestGeneration(index typesys.Index, digests *typesys.SourceDigestSet) error {
	if err := validateRuntimeSourceDigests(index, digests, nil); err != nil {
		return err
	}
	if digests == nil {
		return nil
	}
	for _, typ := range index.Types {
		if !typ.HasSourceSnapshot() {
			continue
		}
		input, ok := index.ApexMetadataForType(typ)
		if !ok {
			return incompleteSourceSnapshotError("missing Apex metadata input " + typ.File + "-meta.xml")
		}
		if err := validateApexMetadataInput(typ.File+"-meta.xml", input, nil); err != nil {
			return err
		}
	}
	for _, trigger := range index.Triggers {
		if !trigger.HasSourceSnapshot() {
			continue
		}
		input, ok := index.ApexMetadataForTrigger(trigger)
		if !ok {
			return incompleteSourceSnapshotError("missing Apex metadata input " + trigger.File + "-meta.xml")
		}
		if err := validateApexMetadataInput(trigger.File+"-meta.xml", input, nil); err != nil {
			return err
		}
	}
	return nil
}

func validateRuntimeGeneration(sources *sourceCache) error {
	// Source and companion metadata bytes both come from the immutable
	// per-invocation generation captured in sources. Revalidate that one
	// authority at every cache return and publication boundary.
	return sources.validateCapturedSourceGenerationRaw()
}

func prepareRuntimeGeneration(index typesys.Index, digests *typesys.SourceDigestSet, sources *sourceCache) (runtimeGeneration, error) {
	if sources == nil {
		return runtimeGeneration{}, fmt.Errorf("source cache is nil")
	}
	sources.mu.RLock()
	var view *inputview.View
	if sources.capturedProject != nil {
		view = sources.capturedProject.Inputs()
	}
	sources.mu.RUnlock()
	if _, err := project.OrgDomainURLWithInputs(view, index.Project.Root); err != nil {
		return runtimeGeneration{}, err
	}
	sources.configureNamespaceRemaps(index.Types, index.Triggers)
	sources.bindSourceDigests(digests)
	source, err := sources.prepareSourceGeneration(index, digests)
	if err != nil {
		return runtimeGeneration{}, err
	}
	metadata, err := sources.prepareMetadataGeneration(index)
	if err != nil {
		return runtimeGeneration{}, err
	}
	sources.mu.RLock()
	metadata.allowVisualforceDiskDigests = sources.allowVisualforceDiskDigests
	sources.mu.RUnlock()
	if err := sources.captureProjectRuntimeMetadata(index, &metadata); err != nil {
		return runtimeGeneration{}, err
	}
	sources.generationValidator = func() error { return validateRuntimeGeneration(sources) }
	if err := sources.validateCapturedSourceGeneration(); err != nil {
		return runtimeGeneration{}, err
	}
	base := runtimeKeyWithSourceGeneration(index, source, view)
	return runtimeGeneration{
		source:   source,
		metadata: metadata,
		key:      runtimeKeyWithMetadataGeneration(base, metadata),
	}, nil
}

func runtimeFromIndex(index typesys.Index, sources *sourceCache, useDiskCache ...bool) (runtimeCacheKey, runtimeCacheEntry) {
	key, entry, _ := runtimeFromIndexWithSourceDigests(index, nil, sources, useDiskCache...)
	return key, entry
}

func runtimeFromIndexWithSourceDigests(index typesys.Index, digests *typesys.SourceDigestSet, sources *sourceCache, useDiskCache ...bool) (runtimeCacheKey, runtimeCacheEntry, error) {
	return runtimeFromIndexWithSourceDigestsProjected(index, digests, sources, cloneRuntimeCacheEntryChecked, useDiskCache...)
}

func runtimeFromIndexForExecutionWithSourceDigests(index typesys.Index, digests *typesys.SourceDigestSet, sources *sourceCache, useDiskCache ...bool) (runtimeCacheKey, runtimeExecutionView, error) {
	return runtimeFromIndexWithSourceDigestsProjected(index, digests, sources, runtimeExecutionProjection, useDiskCache...)
}

// runtimeFromIndexWithSourceDigestsProjected prepares its own generation, so
// this one call holds every validation boundary of its request. It seals the
// request unless the caller already began sealing these sources.
func runtimeFromIndexWithSourceDigestsProjected[T any](index typesys.Index, digests *typesys.SourceDigestSet, sources *sourceCache, project func(runtimeCacheEntry) (T, bool), useDiskCache ...bool) (runtimeCacheKey, T, error) {
	if sources == nil {
		sources = newSourceCache()
	}
	owner := sources.requestDigests.beginSealing()
	key, projected, err := runtimeFromIndexWithPreparedGenerationProjected(index, digests, sources, nil, project, useDiskCache...)
	if owner {
		if sealErr := sealRequestSources(sources, key); sealErr != nil {
			var zero T
			return key, zero, sealErr
		}
	}
	return key, projected, err
}

func runtimeFromIndexWithPreparedGenerationProjected[T any](index typesys.Index, digests *typesys.SourceDigestSet, sources *sourceCache, prepared *runtimeGeneration, project func(runtimeCacheEntry) (T, bool), useDiskCache ...bool) (runtimeCacheKey, T, error) {
	var zero T
	var err error
	digests, err = authoritativeRuntimeSourceDigests(index, digests)
	if err != nil {
		if prepared != nil && prepared.awaitControllerCompilation != nil {
			if _, ok := prepared.awaitControllerCompilation(); !ok {
				return "", zero, errRuntimeAbandoned
			}
		}
		if sources != nil && sources.privateRuntime {
			return "", zero, err
		}
		key := runtimeKeyWithSourceDigests(index, nil, os.ReadFile)
		rememberRuntimeCacheRoot(index, key)
		evictSnapshotCaches(key)
		return key, zero, err
	}
	if sources == nil {
		sources = newSourceCache()
	}
	diskCacheAllowed := diskCacheEnabled()
	if len(useDiskCache) > 0 {
		diskCacheAllowed = useDiskCache[0]
	}
	if sources.privateRuntime {
		diskCacheAllowed = false
	}
	var generation runtimeGeneration
	if prepared == nil {
		sources.mu.Lock()
		sources.allowVisualforceDiskDigests = diskCacheAllowed
		sources.mu.Unlock()
		generation, err = prepareRuntimeGeneration(index, digests, sources)
		if err != nil {
			if sources.privateRuntime {
				return "", zero, err
			}
			key := runtimeKeyWithSourceDigests(index, digests, os.ReadFile)
			rememberRuntimeCacheRoot(index, key)
			evictSnapshotCaches(key)
			return key, zero, err
		}
	} else {
		generation = *prepared
	}
	// Runtime publication requires the semantic gate's acceptance.
	accepted := func() bool {
		if generation.awaitControllerCompilation == nil {
			return true
		}
		_, ok := generation.awaitControllerCompilation()
		return ok
	}
	if err := sources.validateCapturedSourceGeneration(); err != nil {
		key := generation.key
		if !accepted() {
			return key, zero, errRuntimeAbandoned
		}
		if !sources.privateRuntime {
			rememberRuntimeCacheRoot(index, key)
			evictSnapshotCaches(key)
		}
		return key, zero, err
	}
	invokeSnapshotValidationHook("runtime_after_initial_validation")
	key := generation.key
	// rememberRoot records the cache root once the index is accepted; a build
	// beside the gate does so when it reaches page registration.
	rememberRoot := func() {
		if !sources.privateRuntime {
			rememberRuntimeCacheRoot(index, key)
		}
	}
	if generation.awaitControllerCompilation == nil {
		rememberRoot()
	}
	if !sources.privateRuntime {
		if cached, ok := validMemoryRuntimeProjection(key, project); ok {
			if !accepted() {
				return key, zero, errRuntimeAbandoned
			}
			if generation.awaitControllerCompilation != nil {
				rememberRoot()
			}
			invokeSnapshotValidationHook("runtime_before_memory_cache_return")
			if err := sources.validateCapturedSourceGeneration(); err != nil {
				evictSnapshotCaches(key)
				return key, zero, err
			}
			generation.publishCachedPages(sources)
			return key, cached, nil
		}
	}

	digestLookup := generation.diskInputDigestLookup(sources.requestDigests)
	var lookupInput *startupcache.ValidatedInput
	if diskCacheAllowed {
		lookupInput, _ = validatedDiskRuntimeInputWithLookup(index, digests, digestLookup)
		if diskEntry, ok := tryLoadDiskRuntimeWithValidatedInput(index, key, lookupInput); ok {
			if projected, projectOK := project(diskEntry); projectOK {
				if !accepted() {
					return key, zero, errRuntimeAbandoned
				}
				if generation.awaitControllerCompilation != nil {
					rememberRoot()
				}
				invokeSnapshotValidationHook("runtime_before_disk_cache_return")
				if err := sources.validateCapturedSourceGeneration(); err != nil {
					evictSnapshotCaches(key)
					return key, zero, err
				}
				invokeSnapshotValidationHook("runtime_before_memory_cache_publication")
				if err := sources.validateCapturedSourceGeneration(); err != nil {
					evictSnapshotCaches(key)
					return key, zero, err
				}
				sources.publish(func() {
					evicted := storeRuntimeCacheEntry(key, diskEntry)
					dropEvictedRuntimeCacheCompanions(evicted)
				})
				generation.publishCachedPages(sources)
				return key, projected, nil
			}
		}
	}
	work := sources.build
	work.check()
	if digests != nil {
		if err := preloadRuntimeSources(index, sources); err != nil {
			return key, zero, err
		}
	}
	work.check()
	methods := compileProjectMethods(index, sources)
	work.at("after_methods")
	classRuntime := prepareProjectClassRuntime(index, methods, sources)
	classes := classRuntime.classes
	work.check()
	triggers, triggerErrors := compileProjectTriggers(index, sources)
	work.check()
	org, orgErr := orgFromIndexWithError(index, sources)
	if orgErr != nil && !isEmailServiceRejection(orgErr) {
		return key, zero, orgErr
	}
	work.at("after_org")
	controllerCompilation := generation.controllerCompilation
	if generation.awaitControllerCompilation != nil {
		var ok bool
		if controllerCompilation, ok = generation.awaitControllerCompilation(); !ok {
			return key, zero, errRuntimeAbandoned
		}
		work.check()
		rememberRoot()
	}
	pageNames, pageRegistry := visualforcePageNamesWithSources(index, controllerCompilation, sources)
	baseMachine := classRuntime.machine
	if baseMachine == nil {
		// Preserve cold startup's allocation order: VM construction warms the
		// platform indexes, which must follow org construction on this path.
		baseMachine = vm.New(nil)
	}
	baseMachine.SetTraceEnabled(false)
	registerVisualforcePages(baseMachine, pageNames, visualforcePagesDeclared(index))
	baseErr := work.registerBaseRuntime(baseMachine, methods, classRuntime.unregistered, triggers)
	if err := sources.sourceSnapshotError(); err != nil {
		return key, zero, err
	}
	entry := runtimeCacheEntry{
		Methods:                      methods,
		Classes:                      classes,
		Triggers:                     triggers,
		TriggerErrors:                triggerErrors,
		PageNames:                    pageNames,
		pageRegistry:                 pageRegistry,
		BaseErr:                      baseErr,
		restored:                     vm.NewRestoredRuntimeTemplate(org, baseMachine),
		executionProjectionValidated: true,
		standardPrefix:               classRuntime.prefix,
	}
	entry.patchAuthority = newRuntimePatchAuthority(index, key, digests, sources, entry, org, generation.oneShot)
	projected, projectOK := project(entry)
	if !projectOK {
		return key, zero, fmt.Errorf("compiled runtime payload cannot be cloned safely")
	}
	invokeSnapshotValidationHook("runtime_before_memory_cache_publication")
	if err := sources.validateCapturedSourceGeneration(); err != nil {
		if !sources.privateRuntime {
			evictSnapshotCaches(key)
		}
		return key, zero, err
	}
	work.check()
	if !sources.privateRuntime {
		sources.publish(func() {
			evicted := storeRuntimeCacheEntry(key, entry)
			dropEvictedRuntimeCacheCompanions(evicted)
		})
	}
	if diskCacheAllowed {
		invokeSnapshotValidationHook("runtime_before_disk_cache_publication")
		if err := sources.validateCapturedSourceGeneration(); err != nil {
			evictSnapshotCaches(key)
			return key, zero, err
		}
		publish := func() {
			if publicationInput, ok := validatedDiskRuntimeInputForPublication(index, digests, lookupInput, digestLookup); ok {
				persistDiskRuntimeWithValidatedInput(index, key, org, entry, publicationInput, generation.deferCacheWrite)
			}
		}
		root := filepath.Clean(strings.TrimSpace(index.Project.Root))
		// The seal hands the write to its writer. A background writer never
		// holds a write for a generation the seal can still reject.
		switch {
		case work != nil && strings.TrimSpace(index.Project.Root) != "":
			// The build keeps its rollback inside the root's publication
			// lock. A write the seal queues runs later and takes the lock
			// itself; the run joins this build before it seals.
			locked := true
			orderedPublication(root, func() {
				work.publish(root, func() {
					sources.publish(func() {
						if locked {
							publish()
						} else {
							publishSynchronously(root, publish)
						}
					})
				})
			})()
			locked = false
			return key, projected, nil
		case sources.backgroundDiskPublication:
			sources.publish(func() { publishInBackground(root, publish) })
		default:
			sources.publish(func() { publishSynchronously(root, publish) })
		}
	}
	if work != nil && work.stage != nil {
		work.stage("after_publish")
	}
	return key, projected, nil
}

func runtimeFromIndexWithPerf(index typesys.Index, sources *sourceCache, diskCacheAllowed bool, counters *runPerfCounters) (runtimeCacheKey, runtimeCacheEntry) {
	key, entry, _ := runtimeFromIndexWithSourceDigestsAndPerf(index, nil, sources, diskCacheAllowed, counters)
	return key, entry
}

func runtimeFromIndexWithSourceDigestsAndPerf(index typesys.Index, digests *typesys.SourceDigestSet, sources *sourceCache, diskCacheAllowed bool, counters *runPerfCounters) (runtimeCacheKey, runtimeCacheEntry, error) {
	return runtimeFromIndexWithSourceDigestsAndPerfProjected(index, digests, sources, diskCacheAllowed, counters, cloneRuntimeCacheEntryChecked)
}

func runtimeFromIndexForExecutionWithSourceDigestsAndPerf(index typesys.Index, digests *typesys.SourceDigestSet, sources *sourceCache, diskCacheAllowed bool, counters *runPerfCounters) (runtimeCacheKey, runtimeExecutionView, error) {
	return runtimeFromIndexWithSourceDigestsAndPerfProjected(index, digests, sources, diskCacheAllowed, counters, runtimeExecutionProjection)
}

func runtimeFromIndexWithSourceDigestsAndPerfProjected[T any](index typesys.Index, digests *typesys.SourceDigestSet, sources *sourceCache, diskCacheAllowed bool, counters *runPerfCounters, project func(runtimeCacheEntry) (T, bool)) (runtimeCacheKey, T, error) {
	if sources == nil {
		sources = newSourceCache()
	}
	owner := sources.requestDigests.beginSealing()
	key, projected, err := runtimeFromIndexWithPreparedGenerationAndPerfProjected(index, digests, sources, nil, diskCacheAllowed, counters, project)
	if owner {
		if sealErr := sealRequestSources(sources, key); sealErr != nil {
			var zero T
			return key, zero, sealErr
		}
	}
	return key, projected, err
}

func runtimeFromIndexWithPreparedGenerationAndPerfProjected[T any](index typesys.Index, digests *typesys.SourceDigestSet, sources *sourceCache, prepared *runtimeGeneration, diskCacheAllowed bool, counters *runPerfCounters, project func(runtimeCacheEntry) (T, bool)) (runtimeCacheKey, T, error) {
	var zero T
	var err error
	digests, err = authoritativeRuntimeSourceDigests(index, digests)
	if err != nil {
		key := runtimeKeyWithSourceDigests(index, nil, os.ReadFile)
		rememberRuntimeCacheRoot(index, key)
		evictSnapshotCaches(key)
		return key, zero, err
	}
	if sources == nil {
		sources = newSourceCache()
	}
	var generation runtimeGeneration
	if prepared == nil {
		sources.mu.Lock()
		sources.allowVisualforceDiskDigests = diskCacheAllowed
		sources.mu.Unlock()
		generation, err = prepareRuntimeGeneration(index, digests, sources)
		if err != nil {
			key := runtimeKeyWithSourceDigests(index, digests, os.ReadFile)
			rememberRuntimeCacheRoot(index, key)
			evictSnapshotCaches(key)
			return key, zero, err
		}
	} else {
		generation = *prepared
	}
	if err := sources.validateCapturedSourceGeneration(); err != nil {
		key := generation.key
		rememberRuntimeCacheRoot(index, key)
		evictSnapshotCaches(key)
		return key, zero, err
	}
	invokeSnapshotValidationHook("runtime_after_initial_validation")
	keyStarted := time.Now()
	key := generation.key
	rememberRuntimeCacheRoot(index, key)
	counters.recordObservedPhaseDuration(&counters.phases.runtimeKeyNS, time.Since(keyStarted))
	if cached, ok := validMemoryRuntimeProjection(key, project); ok {
		invokeSnapshotValidationHook("runtime_before_memory_cache_return")
		if err := sources.validateCapturedSourceGeneration(); err != nil {
			evictSnapshotCaches(key)
			return key, zero, err
		}
		counters.phases.memoryCacheHits.Add(1)
		generation.publishCachedPages(sources)
		return key, cached, nil
	}

	digestLookup := generation.diskInputDigestLookup(sources.requestDigests)
	var lookupInput *startupcache.ValidatedInput
	if diskCacheAllowed {
		lookupStarted := time.Now()
		lookupInput, _ = validatedDiskRuntimeInputWithLookup(index, digests, digestLookup)
		counters.recordObservedPhaseDuration(&counters.phases.cacheValidateNS, time.Since(lookupStarted))
		if diskEntry, ok := tryLoadDiskRuntimeWithPerfValidatedInput(index, key, lookupInput, counters); ok {
			if projected, projectOK := project(diskEntry); projectOK {
				invokeSnapshotValidationHook("runtime_before_disk_cache_return")
				if err := sources.validateCapturedSourceGeneration(); err != nil {
					evictSnapshotCaches(key)
					return key, zero, err
				}
				invokeSnapshotValidationHook("runtime_before_memory_cache_publication")
				if err := sources.validateCapturedSourceGeneration(); err != nil {
					evictSnapshotCaches(key)
					return key, zero, err
				}
				sources.publish(func() {
					evicted := storeRuntimeCacheEntry(key, diskEntry)
					dropEvictedRuntimeCacheCompanions(evicted)
				})
				counters.phases.diskCacheHits.Add(1)
				generation.publishCachedPages(sources)
				return key, projected, nil
			}
		}
	}
	counters.phases.cacheMisses.Add(1)
	if digests != nil {
		bindingStarted := time.Now()
		err := preloadRuntimeSources(index, sources)
		counters.recordObservedPhaseDuration(&counters.phases.runtimeKeyNS, time.Since(bindingStarted))
		if err != nil {
			return key, zero, err
		}
	}

	compileStarted := time.Now()
	methods := compileProjectMethods(index, sources)
	classRuntime := prepareProjectClassRuntime(index, methods, sources)
	classes := classRuntime.classes
	triggers, triggerErrors := compileProjectTriggers(index, sources)
	counters.recordObservedPhaseDuration(&counters.phases.projectCompileNS, time.Since(compileStarted))

	orgStarted := time.Now()
	org, orgErr := orgFromIndexWithError(index, sources)
	if orgErr != nil && !isEmailServiceRejection(orgErr) {
		return key, zero, orgErr
	}
	counters.recordObservedPhaseDuration(&counters.phases.orgBuildNS, time.Since(orgStarted))

	compileStarted = time.Now()
	controllerCompilation := generation.controllerCompilation
	if generation.awaitControllerCompilation != nil {
		var ok bool
		if controllerCompilation, ok = generation.awaitControllerCompilation(); !ok {
			return key, zero, errRuntimeAbandoned
		}
	}
	pageNames, pageRegistry := visualforcePageNamesWithSources(index, controllerCompilation, sources)
	baseMachine := classRuntime.machine
	if baseMachine == nil {
		baseMachine = vm.New(nil)
	}
	baseMachine.SetTraceEnabled(false)
	registerVisualforcePages(baseMachine, pageNames, visualforcePagesDeclared(index))
	baseErr := registerBaseRuntime(baseMachine, methods, classRuntime.unregistered, triggers)
	counters.recordObservedPhaseDuration(&counters.phases.projectCompileNS, time.Since(compileStarted))
	restoredStarted := time.Now()
	restored := vm.NewRestoredRuntimeTemplate(org, baseMachine)
	counters.recordObservedPhaseDuration(&counters.phases.orgBuildNS, time.Since(restoredStarted))
	if err := sources.sourceSnapshotError(); err != nil {
		return key, zero, err
	}
	authorityStarted := time.Now()
	entry := runtimeCacheEntry{
		Methods:                      methods,
		Classes:                      classes,
		Triggers:                     triggers,
		TriggerErrors:                triggerErrors,
		PageNames:                    pageNames,
		pageRegistry:                 pageRegistry,
		BaseErr:                      baseErr,
		restored:                     restored,
		executionProjectionValidated: true,
		standardPrefix:               classRuntime.prefix,
	}
	entry.patchAuthority = newRuntimePatchAuthorityWithPerf(index, key, digests, sources, entry, org, counters, generation.oneShot)
	counters.recordObservedPhaseDuration(&counters.phases.projectCompileNS, time.Since(authorityStarted))
	projected, projectOK := project(entry)
	if !projectOK {
		return key, zero, fmt.Errorf("compiled runtime payload cannot be cloned safely")
	}
	invokeSnapshotValidationHook("runtime_before_memory_cache_publication")
	if err := sources.validateCapturedSourceGeneration(); err != nil {
		evictSnapshotCaches(key)
		return key, zero, err
	}
	sources.publish(func() {
		evicted := storeRuntimeCacheEntry(key, entry)
		dropEvictedRuntimeCacheCompanions(evicted)
	})
	if diskCacheAllowed {
		invokeSnapshotValidationHook("runtime_before_disk_cache_publication")
		if err := sources.validateCapturedSourceGeneration(); err != nil {
			evictSnapshotCaches(key)
			return key, zero, err
		}
		root := filepath.Clean(strings.TrimSpace(index.Project.Root))
		sources.publish(func() {
			publishSynchronously(root, func() {
				publicationStarted := time.Now()
				publicationInput, ok := validatedDiskRuntimeInputForPublication(index, digests, lookupInput, digestLookup)
				counters.recordObservedPhaseDuration(&counters.phases.cacheValidateNS, time.Since(publicationStarted))
				if ok {
					persistDiskRuntimeWithPerfValidatedInput(index, key, org, entry, publicationInput, counters, generation.deferCacheWrite)
				}
			})
		})
	}
	return key, projected, nil
}

func classSetKey(classes map[string]bool) string {
	if len(classes) == 0 {
		return ""
	}
	// Order-independent signature to avoid map->slice->sort overhead.
	var acc uint64
	for name := range classes {
		h := fnv.New64a()
		_, _ = h.Write([]byte(name))
		acc ^= h.Sum64()
	}
	return fmt.Sprintf("%016x:%d", acc, len(classes))
}

func caseSetKey(cases []TestCase) string {
	if len(cases) == 0 {
		return ""
	}
	h := fnv.New128a()
	for _, tc := range cases {
		_, _ = h.Write([]byte(testCaseKey(tc)))
		_, _ = h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

func noSetupFastPath(setups map[string][]vm.Method, setupErrors map[string]error, setupInvokeErrors map[string]error) bool {
	for _, methods := range setups {
		if len(methods) > 0 {
			return false
		}
	}
	for _, err := range setupErrors {
		if err != nil {
			return false
		}
	}
	for _, err := range setupInvokeErrors {
		if err != nil {
			return false
		}
	}
	return true
}

func allClassesHaveSingleMethod(classIndexes map[string][]int) bool {
	for _, indexes := range classIndexes {
		if len(indexes) > 1 {
			return false
		}
	}
	return true
}

func compileTestSetupsCached(index typesys.Index, digests *typesys.SourceDigestSet, baseKey runtimeCacheKey, selectedClasses map[string]bool, sources *sourceCache, cacheAllowed bool) (map[string][]vm.Method, map[string]error, map[string][]ir.Program, map[string]error, error) {
	key := string(baseKey) + "|setup|" + classSetKey(selectedClasses)
	setupCacheMu.RLock()
	if cached, ok := setupCache[key]; ok && cacheAllowed {
		setupCacheMu.RUnlock()
		invokeSnapshotValidationHook("setup_before_cache_return")
		if err := validateRuntimeSourceDigests(index, digests, sources.requestDigests); err != nil {
			evictSnapshotCaches(baseKey)
			return nil, nil, nil, nil, err
		}
		if err := sources.validateCapturedSourceGeneration(); err != nil {
			evictSnapshotCaches(baseKey)
			return nil, nil, nil, nil, err
		}
		return cached.Methods, cached.Errors, cached.Programs, cached.ProgramErrs, nil
	}
	setupCacheMu.RUnlock()
	methods, errs, programs, programErrs := compileTestSetupMethodsForClasses(index, selectedClasses, sources)
	if err := sources.sourceSnapshotError(); err != nil {
		return methods, errs, programs, programErrs, err
	}
	invokeSnapshotValidationHook("setup_before_cache_publication")
	if err := validateRuntimeSourceDigests(index, digests, sources.requestDigests); err != nil {
		evictSnapshotCaches(baseKey)
		return methods, errs, programs, programErrs, err
	}
	if err := sources.validateCapturedSourceGeneration(); err != nil {
		evictSnapshotCaches(baseKey)
		return methods, errs, programs, programErrs, err
	}
	if cacheAllowed {
		sources.publish(func() {
			setupCacheMu.Lock()
			setupCache[key] = setupCompileCacheEntry{Methods: methods, Errors: errs, Programs: programs, ProgramErrs: programErrs}
			setupCacheMu.Unlock()
		})
	}
	return methods, errs, programs, programErrs, nil
}

func compileTestsCached(index typesys.Index, digests *typesys.SourceDigestSet, baseKey runtimeCacheKey, cases []TestCase, sources *sourceCache, cacheAllowed bool) (map[string]vm.Method, map[string]error, map[string]ir.Program, map[string]error, error) {
	// Compile all test methods in each selected class so filtered execution
	// retains private @isTest helper methods that the selected entry may call.
	// The invocation program remains limited to the caller-supplied cases.
	compileCases := expandTestCasesForClasses(index, cases)
	key := string(baseKey) + "|tests|" + caseSetKey(compileCases)
	testCacheMu.RLock()
	if cached, ok := testCache[key]; ok && cacheAllowed {
		testCacheMu.RUnlock()
		invokeSnapshotValidationHook("test_before_cache_return")
		if err := validateRuntimeSourceDigests(index, digests, sources.requestDigests); err != nil {
			evictSnapshotCaches(baseKey)
			return nil, nil, nil, nil, err
		}
		if err := sources.validateCapturedSourceGeneration(); err != nil {
			evictSnapshotCaches(baseKey)
			return nil, nil, nil, nil, err
		}
		// A one-method run and a whole-class run share compileCases, but
		// each needs the invocations of its own cases. They are one short
		// statement per case, so they are compiled per call.
		programs, programErrs := compileTestInvokePrograms(cases)
		return cached.Methods, cached.MethodErrs, programs, programErrs, nil
	}
	testCacheMu.RUnlock()
	methods, methodErrs := compileTestMethodsForIndex(&index, compileCases, sources)
	programs, programErrs := compileTestInvokePrograms(cases)
	if err := sources.sourceSnapshotError(); err != nil {
		return methods, methodErrs, programs, programErrs, err
	}
	invokeSnapshotValidationHook("test_before_cache_publication")
	if err := validateRuntimeSourceDigests(index, digests, sources.requestDigests); err != nil {
		evictSnapshotCaches(baseKey)
		return methods, methodErrs, programs, programErrs, err
	}
	if err := sources.validateCapturedSourceGeneration(); err != nil {
		evictSnapshotCaches(baseKey)
		return methods, methodErrs, programs, programErrs, err
	}
	if cacheAllowed {
		sources.publish(func() {
			testCacheMu.Lock()
			testCache[key] = testCompileCacheEntry{Methods: methods, MethodErrs: methodErrs}
			testCacheMu.Unlock()
		})
	}
	return methods, methodErrs, programs, programErrs, nil
}

// expandTestCasesForClasses returns the requested cases followed by every
// discoverable test method in their classes. The extra methods are compiled
// only to make intra-class helper calls available; callers still invoke and
// report exactly the original case set.
func expandTestCasesForClasses(index typesys.Index, cases []TestCase) []TestCase {
	if len(cases) == 0 {
		return nil
	}
	classes := make(map[string]bool)
	files := make(map[string]bool)
	for _, testCase := range cases {
		name := strings.ToLower(strings.TrimSpace(testCase.ClassName))
		if name != "" {
			classes[name] = true
			files[testMethodSourceKey(name, testCase.File)] = true
		}
	}
	if len(classes) == 0 {
		return append([]TestCase(nil), cases...)
	}
	selectedClasses := make([]string, 0, len(classes))
	for className := range classes {
		selectedClasses = append(selectedClasses, className)
	}
	sort.Strings(selectedClasses)
	discovered := discover(index, Options{SelectedClasses: selectedClasses}, func(typ typesys.TypeSymbol) bool {
		return files[testMethodSourceKey(typ.Name, typ.File)] || files[testMethodSourceKey(typ.Name, "")]
	})
	seen := make(map[string]bool, len(cases)+len(discovered))
	expanded := append([]TestCase(nil), cases...)
	for _, testCase := range cases {
		seen[testCaseKey(testCase)] = true
	}
	for _, testCase := range discovered {
		if !classes[strings.ToLower(strings.TrimSpace(testCase.ClassName))] {
			continue
		}
		key := testCaseKey(testCase)
		if seen[key] {
			continue
		}
		seen[key] = true
		expanded = append(expanded, testCase)
	}
	return expanded
}

func testMethodSourceKey(className, file string) string {
	return strings.ToLower(strings.TrimSpace(className)) + "\x00" + filepath.Clean(file)
}

func indexTestRuntimeMethods(methods map[string]vm.Method) map[string][]vm.Method {
	out := make(map[string][]vm.Method)
	for _, method := range methods {
		key := testMethodSourceKey(method.ClassName, method.File)
		out[key] = append(out[key], method)
	}
	return out
}

// prepareTestMethodMachine builds a template for the active class source group.
// Method workers clone it without executing on it or sharing runtime state.
func prepareTestMethodMachine(base *vm.VM, selected int, methods []vm.Method) *vm.VM {
	if selected < 2 || len(methods) < 2 {
		return nil
	}
	machine := base.CloneRuntimeFrozenShared(nil)
	if err := registerTestRuntime(machine, methods); err != nil {
		return nil
	}
	machine.LearnGatedPlatformClasses()
	return machine
}

func containsRegisteredTestMethod(methods []vm.Method, target vm.Method) bool {
	for _, method := range methods {
		if !strings.EqualFold(method.Name, target.Name) ||
			!strings.EqualFold(method.ClassName, target.ClassName) ||
			filepath.Clean(method.File) != filepath.Clean(target.File) ||
			method.IsStatic != target.IsStatic ||
			len(method.Params) != len(target.Params) {
			continue
		}
		match := true
		for i := range method.Params {
			if !strings.EqualFold(method.Params[i].Type, target.Params[i].Type) {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// Test parallelism is an upper bound on simultaneously retained execution
// owners, including class setup and journal workers. Capping only each class's
// method workers still leaves N private VMs alive on a single execution CPU.
func testExecutionParallelism(requested int) int {
	return max(1, min(requested, runtime.GOMAXPROCS(0)))
}

func prepareTestSetups(ctx context.Context, classNames []string, baseMachine *vm.VM, baseRuntimeErr error, setups map[string][]vm.Method, setupErrors map[string]error, setupInvokePrograms map[string][]ir.Program, setupInvokeErrors map[string]error, triggerErrors []error, org storage.OrgState, opts Options, counters *runPerfCounters) map[string]testSetupResult {
	opts.Parallelism = testExecutionParallelism(opts.Parallelism)
	results := make(map[string]testSetupResult, len(classNames))
	emitProgress := opts.Progress != nil
	parallelism := opts.Parallelism
	if parallelism <= 1 || len(classNames) <= 1 {
		for _, className := range classNames {
			if emitProgress {
				reportProgress(opts, TestProgress{Event: "setup_start", ClassName: className})
			}
			var started time.Time
			if emitProgress {
				started = time.Now()
			}
			setupCtx, setupCancel := testContext(ctx, opts)
			var setupLimits vm.Limits
			setupOrg, setupRandom, setupErr, shared := prepareTestSetupOrg(setupCtx, className, baseMachine, baseRuntimeErr, setups[className], setupErrors[className], setupInvokePrograms[className], setupInvokeErrors[className], triggerErrors, org, opts, counters, &setupLimits)
			if setupCancel != nil {
				setupCancel()
			}
			if emitProgress {
				reportProgress(opts, TestProgress{Event: "setup_done", ClassName: className, DurationMS: time.Since(started).Milliseconds(), Status: progressStatus(setupErr)})
			}
			results[className] = testSetupResult{Org: setupOrg, Err: setupErr, Random: setupRandom, Limits: setupLimits, OrgIsShared: shared}
		}
		return results
	}
	if parallelism > len(classNames) {
		parallelism = len(classNames)
	}
	type setupJobResult struct {
		ClassName string
		Result    testSetupResult
	}
	jobs := make(chan string)
	out := make(chan setupJobResult, len(classNames))
	var wg sync.WaitGroup
	for worker := 0; worker < parallelism; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for className := range jobs {
				if emitProgress {
					reportProgress(opts, TestProgress{Event: "setup_start", ClassName: className})
				}
				var started time.Time
				if emitProgress {
					started = time.Now()
				}
				setupCtx, setupCancel := testContext(ctx, opts)
				var setupLimits vm.Limits
				setupOrg, setupRandom, setupErr, shared := prepareTestSetupOrg(setupCtx, className, baseMachine, baseRuntimeErr, setups[className], setupErrors[className], setupInvokePrograms[className], setupInvokeErrors[className], triggerErrors, org, opts, counters, &setupLimits)
				if setupCancel != nil {
					setupCancel()
				}
				if emitProgress {
					reportProgress(opts, TestProgress{Event: "setup_done", ClassName: className, DurationMS: time.Since(started).Milliseconds(), Status: progressStatus(setupErr)})
				}
				out <- setupJobResult{ClassName: className, Result: testSetupResult{Org: setupOrg, Err: setupErr, Random: setupRandom, Limits: setupLimits, OrgIsShared: shared}}
			}
		}()
	}
	for _, className := range classNames {
		jobs <- className
	}
	close(jobs)
	wg.Wait()
	close(out)
	for item := range out {
		results[item.ClassName] = item.Result
	}
	return results
}

func runTestPlans(ctx context.Context, planned []testCasePlan, results []testreport.Case, baseMachine *vm.VM, baseRuntimeErr error, triggerErrors []error, opts Options, counters *runPerfCounters) {
	opts.Parallelism = testExecutionParallelism(opts.Parallelism)
	parallelism := opts.Parallelism
	emitProgress := opts.Progress != nil
	classOrder := make([]string, 0)
	classIndexes := make(map[string][]int)
	for i, plan := range planned {
		className := plan.TestCase.ClassName
		if _, ok := classIndexes[className]; !ok {
			classOrder = append(classOrder, className)
		}
		classIndexes[className] = append(classIndexes[className], i)
	}
	if parallelism <= 1 || len(planned) <= 1 {
		var methodWindowStarted time.Time
		for i, plan := range planned {
			if results[i].Status != "" {
				continue
			}
			if emitProgress {
				reportProgress(opts, TestProgress{Event: "test_start", ClassName: plan.TestCase.ClassName, MethodName: plan.TestCase.MethodName})
			}
			caseCtx, caseCancel := testContext(ctx, opts)
			cloneOrg := len(planned) > 1 || plan.SetupShared
			if methodWindowStarted.IsZero() {
				methodWindowStarted = startMethodWindow(counters)
			}
			results[i] = runCase(caseCtx, plan.TestCase, plan.TestMethod, plan.TestRuntimeMethods, plan.TestMethodErr, plan.InvokeProgram, plan.InvokeProgErr, baseMachine, baseRuntimeErr, plan.SetupErr, triggerErrors, plan.SetupOrg, plan.SetupRandom, opts, cloneOrg, nil, counters, plan.SetupLimits)
			if caseCancel != nil {
				caseCancel()
			}
			if emitProgress {
				reportProgress(opts, TestProgress{Event: "test_done", ClassName: plan.TestCase.ClassName, MethodName: plan.TestCase.MethodName, DurationMS: results[i].DurationMS, Status: string(results[i].Status)})
			}
		}
		recordMethodWindow(methodWindowStarted, counters)
		return
	}
	if opts.ParallelMethods && len(classOrder) == 1 && len(planned) > 1 {
		runSingleClassTestPlans(ctx, planned, results, baseMachine, baseRuntimeErr, triggerErrors, opts, counters, parallelism)
		return
	}
	if parallelism > len(classOrder) {
		parallelism = len(classOrder)
	}
	sortClassRunOrder(classOrder, classIndexes, opts.ClassDurationMS, counters)
	jobs := make(chan string)
	methodWindow := methodWindowTimer{counters: counters}
	var wg sync.WaitGroup
	for worker := 0; worker < parallelism; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for className := range jobs {
				methodIndexes := append([]int(nil), classIndexes[className]...)
				sortMethodIndexes(methodIndexes, planned, opts.MethodDurationMS, counters)
				for _, i := range methodIndexes {
					if results[i].Status != "" {
						continue
					}
					plan := planned[i]
					methodWindow.dispatch()
					if emitProgress {
						reportProgress(opts, TestProgress{Event: "test_start", ClassName: plan.TestCase.ClassName, MethodName: plan.TestCase.MethodName})
					}
					caseCtx, caseCancel := testContext(ctx, opts)
					cloneOrg := len(planned) > 1 || plan.SetupShared
					results[i] = runCase(caseCtx, plan.TestCase, plan.TestMethod, plan.TestRuntimeMethods, plan.TestMethodErr, plan.InvokeProgram, plan.InvokeProgErr, baseMachine, baseRuntimeErr, plan.SetupErr, triggerErrors, plan.SetupOrg, plan.SetupRandom, opts, cloneOrg, nil, counters, plan.SetupLimits)
					if caseCancel != nil {
						caseCancel()
					}
					if emitProgress {
						reportProgress(opts, TestProgress{Event: "test_done", ClassName: plan.TestCase.ClassName, MethodName: plan.TestCase.MethodName, DurationMS: results[i].DurationMS, Status: string(results[i].Status)})
					}
				}
			}
		}()
	}
	for _, className := range classOrder {
		jobs <- className
	}
	close(jobs)
	wg.Wait()
	methodWindow.join()
}

func runNoSetupJournalPlans(ctx context.Context, planned []testCasePlan, results []testreport.Case, baseMachine *vm.VM, baseRuntimeErr error, triggerErrors []error, org storage.OrgState, opts Options, counters *runPerfCounters) {
	opts.Parallelism = testExecutionParallelism(opts.Parallelism)
	parallelism := opts.Parallelism
	emitProgress := opts.Progress != nil
	classOrder := make([]string, 0)
	classIndexes := make(map[string][]int)
	for i, plan := range planned {
		if results[i].Status != "" {
			continue
		}
		className := plan.TestCase.ClassName
		if _, ok := classIndexes[className]; !ok {
			classOrder = append(classOrder, className)
		}
		classIndexes[className] = append(classIndexes[className], i)
	}
	if len(classOrder) == 0 {
		return
	}
	if parallelism <= 1 || len(classOrder) <= 1 {
		journal := storage.NewIsolationJournal(&org)
		methodWindow := methodWindowTimer{counters: counters}
		for _, className := range classOrder {
			methodIndexes := append([]int(nil), classIndexes[className]...)
			sortMethodIndexes(methodIndexes, planned, opts.MethodDurationMS, counters)
			for _, i := range methodIndexes {
				methodWindow.dispatch()
				runJournaledNoSetupPlan(ctx, i, planned, results, journal, 0, baseMachine, baseRuntimeErr, triggerErrors, opts, counters, emitProgress)
			}
		}
		methodWindow.join()
		return
	}
	if parallelism > len(classOrder) {
		parallelism = len(classOrder)
	}
	sortClassRunOrder(classOrder, classIndexes, opts.ClassDurationMS, counters)
	jobs := make(chan string)
	methodWindow := methodWindowTimer{counters: counters}
	var wg sync.WaitGroup
	for worker := 0; worker < parallelism; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			workerOrg := cloneRuntimeOrgForClass(org, "", "test-worker", counters)
			journal := storage.NewIsolationJournal(&workerOrg)
			for className := range jobs {
				methodIndexes := append([]int(nil), classIndexes[className]...)
				sortMethodIndexes(methodIndexes, planned, opts.MethodDurationMS, counters)
				for _, i := range methodIndexes {
					methodWindow.dispatch()
					runJournaledNoSetupPlan(ctx, i, planned, results, journal, 0, baseMachine, baseRuntimeErr, triggerErrors, opts, counters, emitProgress)
				}
			}
		}()
	}
	for _, className := range classOrder {
		jobs <- className
	}
	close(jobs)
	wg.Wait()
	methodWindow.join()
}

type methodWindowTimer struct {
	counters *runPerfCounters
	once     sync.Once
	started  time.Time
}

func (t *methodWindowTimer) dispatch() {
	if t == nil || t.counters == nil || !t.counters.enabled {
		return
	}
	t.once.Do(func() { t.started = time.Now() })
}

func (t *methodWindowTimer) join() {
	if t == nil || t.started.IsZero() {
		return
	}
	recordMethodWindow(t.started, t.counters)
}

func runJournaledNoSetupPlan(ctx context.Context, i int, planned []testCasePlan, results []testreport.Case, journal *storage.IsolationJournal, setupRandom uint64, baseMachine *vm.VM, baseRuntimeErr error, triggerErrors []error, opts Options, counters *runPerfCounters, emitProgress bool) {
	if i < 0 || i >= len(planned) || results[i].Status != "" {
		return
	}
	plan := planned[i]
	if emitProgress {
		reportProgress(opts, TestProgress{Event: "test_start", ClassName: plan.TestCase.ClassName, MethodName: plan.TestCase.MethodName})
	}
	caseCtx, caseCancel := testContext(ctx, opts)
	mark := markTestJournal(journal)
	results[i] = runCase(caseCtx, plan.TestCase, plan.TestMethod, plan.TestRuntimeMethods, plan.TestMethodErr, plan.InvokeProgram, plan.InvokeProgErr, baseMachine, baseRuntimeErr, plan.SetupErr, triggerErrors, *journal.Org(), setupRandom, opts, false, journal, counters)
	if rollbackErr := rollbackJournal(journal, mark, counters); rollbackErr != nil && results[i].Problem == nil {
		results[i].Status = testreport.StatusFail
		results[i].Problem = problem("InternalError", rollbackErr.Error(), plan.TestCase)
	}
	recordJournalRollback(counters)
	if caseCancel != nil {
		caseCancel()
	}
	if emitProgress {
		reportProgress(opts, TestProgress{Event: "test_done", ClassName: plan.TestCase.ClassName, MethodName: plan.TestCase.MethodName, DurationMS: results[i].DurationMS, Status: string(results[i].Status)})
	}
}

type testJournalMark struct {
	records                 storage.IsolationMark
	idSequences             map[string]uint64
	systemTimestampBase     string
	systemTimestampSequence int64
}

func markTestJournal(journal *storage.IsolationJournal) testJournalMark {
	org := journal.Org()
	return testJournalMark{
		records:                 journal.Mark(),
		idSequences:             maps.Clone(org.IDSequences),
		systemTimestampBase:     org.SystemTimestampBase,
		systemTimestampSequence: org.SystemTimestampSequence,
	}
}

func rollbackJournal(journal *storage.IsolationJournal, mark testJournalMark, counters *runPerfCounters) error {
	var started time.Time
	if counters != nil && counters.enabled {
		started = time.Now()
	}
	err := journal.Rollback(mark.records)
	if err == nil {
		// Test isolation must restore the timestamp allocator just as an org clone
		// does; otherwise earlier tests can give later records future timestamps.
		org := journal.Org()
		org.SystemTimestampBase = mark.systemTimestampBase
		org.SystemTimestampSequence = mark.systemTimestampSequence
		// The journal knows the sequences of record writes. Published events and
		// paused interviews take their Ids without one.
		org.IDSequences = mark.idSequences
	}
	if !started.IsZero() {
		counters.recordObservedPhaseDuration(&counters.phases.rollbackNS, time.Since(started))
	}
	return err
}

// splitClassGroupsBySourceFile gives each declaration its own setup and org.
// Keep the class name as the first group's scheduling key.
func splitClassGroupsBySourceFile(classOrder []string, classIndexes map[string][]int, planned []testCasePlan) ([]string, map[string][]int, map[string]string) {
	groupClass := make(map[string]string, len(classOrder))
	needsSplit := false
	for _, className := range classOrder {
		groupClass[className] = className
		indexes := classIndexes[className]
		if len(indexes) < 2 {
			continue
		}
		firstFile := filepath.Clean(planned[indexes[0]].TestCase.File)
		for _, i := range indexes[1:] {
			if filepath.Clean(planned[i].TestCase.File) != firstFile {
				needsSplit = true
				break
			}
		}
	}
	if !needsSplit {
		return classOrder, classIndexes, groupClass
	}
	order := make([]string, 0, len(classOrder))
	indexes := make(map[string][]int, len(classIndexes))
	for _, className := range classOrder {
		var files []string
		byFile := map[string][]int{}
		for _, i := range classIndexes[className] {
			file := filepath.Clean(planned[i].TestCase.File)
			if _, seen := byFile[file]; !seen {
				files = append(files, file)
			}
			byFile[file] = append(byFile[file], i)
		}
		for n, file := range files {
			key := className
			if n > 0 {
				key = setupSourceKey(className, file)
			}
			order = append(order, key)
			indexes[key] = byFile[file]
			groupClass[key] = className
		}
	}
	return order, indexes, groupClass
}

// groupSetups returns the @TestSetup methods, invocations and errors from
// the test group's source file.
func groupSetups(className, file string, setups map[string][]vm.Method, setupErrors map[string]error, setupInvokePrograms map[string][]ir.Program, setupInvokeErrors map[string]error) ([]vm.Method, error, []ir.Program, error) {
	if file == "" {
		return setups[className], setupErrors[className], setupInvokePrograms[className], setupInvokeErrors[className]
	}
	var methods []vm.Method
	var programs []ir.Program
	all, allPrograms := setups[className], setupInvokePrograms[className]
	for i, method := range all {
		if filepath.Clean(method.File) != filepath.Clean(file) {
			continue
		}
		methods = append(methods, method)
		if i < len(allPrograms) {
			programs = append(programs, allPrograms[i])
		}
	}
	key := setupSourceKey(className, file)
	return methods, setupErrors[key], programs, setupInvokeErrors[key]
}

// A stopTest event Flow write can affect legacy callout eligibility in the
// next method of this class. Class runs with this combination have observable
// method order and must not dispatch their methods by duration or in parallel.
func hasLegacyEventFlowCallouts(machine *vm.VM, org storage.OrgState) bool {
	if machine == nil {
		return false
	}
	legacy := apexversion.Range{Since: 50, Until: 60}
	hasLegacy := false
	for _, class := range machine.Classes {
		if legacy.Allows(class.APIVersion) {
			hasLegacy = true
			break
		}
	}
	if hasLegacy {
		for _, object := range org.Objects {
			for _, rule := range object.Definition.FlowRules {
				if rule.Active && strings.EqualFold(strings.TrimSpace(rule.TriggerType), "PlatformEvent") {
					return true
				}
			}
		}
	}
	return false
}

func runTestPlansWithSetups(ctx context.Context, classOrder []string, classIndexes map[string][]int, planned []testCasePlan, results []testreport.Case, baseMachine *vm.VM, baseRuntimeErr error, setups map[string][]vm.Method, setupErrors map[string]error, setupInvokePrograms map[string][]ir.Program, setupInvokeErrors map[string]error, triggerErrors []error, org storage.OrgState, opts Options, counters *runPerfCounters) {
	orderedEventFlows := hasLegacyEventFlowCallouts(baseMachine, org)
	classOrder, classIndexes, groupClass := splitClassGroupsBySourceFile(classOrder, classIndexes, planned)
	opts.Parallelism = testExecutionParallelism(opts.Parallelism)
	parallelism := opts.Parallelism
	if parallelism <= 1 {
		parallelism = 1
	}
	emitProgress := opts.Progress != nil
	if parallelism > len(classOrder) {
		parallelism = len(classOrder)
	}
	if parallelism > 1 {
		// Scheduling can reorder classes. The caller retains selection order for the report.
		classOrder = slices.Clone(classOrder)
		sortClassRunOrder(classOrder, classIndexes, opts.ClassDurationMS, counters)
	}
	// Method workers retain private orgs and journals. Budget their initial
	// allocation, history reservations and later growth against the execution
	// CPUs, so a one-CPU run does not retain idle workers at the class tail.
	executionWidth := runtime.GOMAXPROCS(0)
	adaptiveBudgets := map[string]int{}
	if opts.ParallelMethods && !orderedEventFlows {
		var adaptiveHistoryStarted time.Time
		if counters != nil && counters.enabled && len(opts.ClassDurationMS) > 0 {
			adaptiveHistoryStarted = time.Now()
		}
		adaptiveBudgets = adaptiveClassMethodBudget(opts.Parallelism, classScheduleInputs(classOrder, classIndexes, opts.ClassDurationMS))
		if counters != nil && counters.enabled && len(opts.ClassDurationMS) > 0 {
			counters.recordObservedPhaseDuration(&counters.phases.historyApplyNS, time.Since(adaptiveHistoryStarted))
		}
		reservedMethodWorkers := 0
		for className, budget := range adaptiveBudgets {
			budget = min(budget, executionWidth)
			adaptiveBudgets[className] = budget
			if budget > 1 && budget-1 > reservedMethodWorkers {
				reservedMethodWorkers = budget - 1
			}
		}
		if reservedMethodWorkers > 0 && parallelism > 1 {
			parallelism -= reservedMethodWorkers
			if parallelism < 1 {
				parallelism = 1
			}
		}
	}
	costHints := aggregateClassCostHints(classOrder, planned)
	var historyStarted time.Time
	if counters != nil && counters.enabled && len(opts.ClassDurationMS) > 0 {
		historyStarted = time.Now()
	}
	dispatcher := newClassDispatcher(classOrder, costHints, opts.ClassDurationMS)
	if counters != nil && counters.enabled && len(opts.ClassDurationMS) > 0 {
		counters.recordObservedPhaseDuration(&counters.phases.historyApplyNS, time.Since(historyStarted))
	}
	defer func() {
		if counters == nil || !counters.enabled {
			dispatcher.close()
			return
		}
		teardownStarted := time.Now()
		dispatcher.close()
		counters.recordObservedPhaseDuration(&counters.phases.teardownNS, time.Since(teardownStarted))
	}()
	workerOrgs := &testWorkerOrgPool{seed: org, capacity: opts.Parallelism}
	methodWindow := methodWindowTimer{counters: counters}
	var wg sync.WaitGroup
	for worker := 0; worker < parallelism; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				groupKey, ok := dispatcher.next()
				if !ok {
					return
				}
				className := groupClass[groupKey]
				classStart := time.Now()
				if emitProgress {
					reportProgress(opts, TestProgress{Event: "setup_start", ClassName: className})
				}
				var started time.Time
				if emitProgress {
					started = time.Now()
				}
				setupCtx, setupCancel := testContext(ctx, opts)
				var setupLimits vm.Limits
				classOrg := org
				groupFile := ""
				if indexes := classIndexes[groupKey]; len(indexes) > 0 {
					classOrg = customMetadataForSourceUnit(org, planned[indexes[0]].TestMethod.SourceUnit)
					groupFile = planned[indexes[0]].TestCase.File
				}
				classSetups, classSetupErr, classSetupPrograms, classSetupProgramErr := groupSetups(className, groupFile, setups, setupErrors, setupInvokePrograms, setupInvokeErrors)
				setupOrg, setupRandom, setupErr, setupShared := prepareTestSetupOrg(setupCtx, className, baseMachine, baseRuntimeErr, classSetups, classSetupErr, classSetupPrograms, classSetupProgramErr, triggerErrors, classOrg, opts, counters, &setupLimits)
				if setupCancel != nil {
					setupCancel()
				}
				if emitProgress {
					reportProgress(opts, TestProgress{Event: "setup_done", ClassName: className, DurationMS: time.Since(started).Milliseconds(), Status: progressStatus(setupErr)})
				}
				if setupErr == nil && !opts.CoverageSynchronous {
					// Each source group runs setup once, regardless of method scheduling.
					planned[classIndexes[groupKey][0]].passedSetups = classSetups
				}
				methodIndexes := append([]int(nil), classIndexes[groupKey]...)
				// Retain the template only while this class runs. The setup-free
				// fast path only admits classes with a single selected method.
				classOpts := opts
				if orderedEventFlows {
					classOpts.savedTestCallouts = &vm.SavedTestCalloutState{}
					sort.SliceStable(methodIndexes, func(i, j int) bool {
						return strings.ToLower(planned[methodIndexes[i]].TestCase.MethodName) < strings.ToLower(planned[methodIndexes[j]].TestCase.MethodName)
					})
				} else {
					sortMethodIndexes(methodIndexes, planned, opts.MethodDurationMS, counters)
				}
				if len(methodIndexes) > 1 && setupErr == nil {
					methods := planned[methodIndexes[0]].TestRuntimeMethods
					classOpts.preparedTestMachine = prepareTestMethodMachine(baseMachine, len(methodIndexes), methods)
				}
				if opts.ParallelMethods && !orderedEventFlows && len(methodIndexes) > 1 {
					methodParallelism := methodParallelismForClassRun(opts.Parallelism, parallelism, len(methodIndexes), dispatcher.unfinishedClassCount())
					if extra := adaptiveBudgets[groupKey]; extra > methodParallelism {
						methodParallelism = extra
					}
					methodParallelism = min(methodParallelism, executionWidth)
					// Workers freed by finished classes join this class's remaining
					// methods while it runs, instead of leaving a long class serial.
					grow := func() int {
						allowed := methodParallelismForClassRun(opts.Parallelism, parallelism, len(methodIndexes), dispatcher.unfinishedClassCount())
						if extra := adaptiveBudgets[groupKey]; extra > allowed {
							allowed = extra
						}
						return min(allowed, executionWidth)
					}
					runClassMethodIndexes(ctx, methodIndexes, planned, results, setupOrg, setupErr, setupRandom, setupLimits, setupShared, baseMachine, baseRuntimeErr, triggerErrors, classOpts, counters, methodParallelism, &methodWindow, grow, workerOrgs, dispatcher)
					dispatcher.recordObserved(groupKey, time.Since(classStart).Milliseconds())
					continue
				}
				var journal *storage.IsolationJournal
				if len(methodIndexes) > 1 && classSupportsJournalIsolation(methodIndexes, planned, opts.isolationProbeReader()) {
					if setupShared {
						setupOrg = cloneRuntimeOrgForClass(setupOrg, className, "setup", counters)
						setupShared = false
					}
					journal = storage.NewIsolationJournal(&setupOrg)
				}
				for _, i := range methodIndexes {
					if results[i].Status != "" {
						continue
					}
					plan := planned[i]
					plan.SetupErr = setupErr
					plan.SetupOrg = setupOrg
					plan.SetupRandom = setupRandom
					plan.SetupLimits = setupLimits
					plan.SetupShared = setupShared
					if emitProgress {
						reportProgress(opts, TestProgress{Event: "test_start", ClassName: plan.TestCase.ClassName, MethodName: plan.TestCase.MethodName})
					}
					methodWindow.dispatch()
					caseCtx, caseCancel := testContext(ctx, opts)
					cloneOrg := len(methodIndexes) > 1 || plan.SetupShared
					var mark testJournalMark
					caseJournal := journal
					if caseJournal != nil {
						mark = markTestJournal(caseJournal)
						cloneOrg = false
					}
					if cloneOrg {
						recordCloneFallback(counters)
					}
					results[i] = runCase(caseCtx, plan.TestCase, plan.TestMethod, plan.TestRuntimeMethods, plan.TestMethodErr, plan.InvokeProgram, plan.InvokeProgErr, baseMachine, baseRuntimeErr, plan.SetupErr, triggerErrors, plan.SetupOrg, plan.SetupRandom, classOpts, cloneOrg, caseJournal, counters, plan.SetupLimits)
					if caseJournal != nil {
						if rollbackErr := rollbackJournal(caseJournal, mark, counters); rollbackErr != nil && results[i].Problem == nil {
							results[i].Status = testreport.StatusFail
							results[i].Problem = problem("InternalError", rollbackErr.Error(), plan.TestCase)
						}
						recordJournalRollback(counters)
					}
					if caseCancel != nil {
						caseCancel()
					}
					if emitProgress {
						reportProgress(opts, TestProgress{Event: "test_done", ClassName: plan.TestCase.ClassName, MethodName: plan.TestCase.MethodName, DurationMS: results[i].DurationMS, Status: string(results[i].Status)})
					}
				}
				dispatcher.recordObserved(groupKey, time.Since(classStart).Milliseconds())
			}
		}()
	}
	wg.Wait()
	methodWindow.join()
}

var apexMergeDMLPattern = regexp.MustCompile(`(?i)\bmerge\s+(?:new\s+)?[A-Za-z_][A-Za-z0-9_]*`)
var apexMetadataMutationPattern = regexp.MustCompile(`(?i)\bMetadata\s*\.`)
var apexTestSetMockPattern = regexp.MustCompile(`(?i)\b(?:System\s*\.\s*)?Test\s*\.\s*setMock\s*\(`)

type classIsolationProbeCache struct {
	mu       sync.Mutex
	readFile func(string) ([]byte, error)
	files    map[string]bool
}

func newClassIsolationProbeCache(readFile func(string) ([]byte, error)) *classIsolationProbeCache {
	if readFile == nil {
		readFile = os.ReadFile
	}
	return &classIsolationProbeCache{
		readFile: readFile,
		files:    make(map[string]bool),
	}
}

// errSourceNotCaptured reports a probe of a file outside the run generation.
var errSourceNotCaptured = errors.New("source is not part of the captured generation")

// isolationProbeReader serves the journal-isolation probe the generation's
// captured bytes. Reading the class from disk here would be a second read of
// a source the run already compiled, and could see a later save.
func (opts Options) isolationProbeReader() func(string) ([]byte, error) {
	if opts.capturedSource == nil {
		return nil
	}
	return func(file string) ([]byte, error) {
		if raw, ok := opts.capturedSource(file); ok {
			return []byte(raw), nil
		}
		return nil, errSourceNotCaptured
	}
}

func isolationProbeReaderFor(readers []func(string) ([]byte, error)) func(string) ([]byte, error) {
	if len(readers) > 0 && readers[0] != nil {
		return readers[0]
	}
	return os.ReadFile
}

func classSupportsJournalIsolation(indexes []int, planned []testCasePlan, readers ...func(string) ([]byte, error)) bool {
	return newClassIsolationProbeCache(isolationProbeReaderFor(readers)).supportsJournalIsolation(indexes, planned)
}

func allPlansSupportJournalIsolation(planned []testCasePlan, readers ...func(string) ([]byte, error)) bool {
	if len(planned) == 0 {
		return true
	}
	indexes := make([]int, len(planned))
	for i := range planned {
		indexes[i] = i
	}
	return newClassIsolationProbeCache(isolationProbeReaderFor(readers)).supportsJournalIsolation(indexes, planned)
}

func (c *classIsolationProbeCache) supportsJournalIsolation(indexes []int, planned []testCasePlan) bool {
	for _, i := range indexes {
		if i < 0 || i >= len(planned) {
			continue
		}
		file := strings.TrimSpace(planned[i].TestCase.File)
		if file == "" {
			continue
		}
		if !c.fileSupportsJournalIsolation(file) {
			return false
		}
	}
	return true
}

func (c *classIsolationProbeCache) fileSupportsJournalIsolation(file string) bool {
	if c == nil {
		c = newClassIsolationProbeCache(os.ReadFile)
	}
	c.mu.Lock()
	if supported, ok := c.files[file]; ok {
		c.mu.Unlock()
		return supported
	}
	c.mu.Unlock()

	source, err := c.readFile(file)
	supported := err != nil || !apexMergeDMLPattern.Match(source) &&
		!apexMetadataMutationPattern.Match(source) &&
		!apexTestSetMockPattern.Match(source)

	c.mu.Lock()
	c.files[file] = supported
	c.mu.Unlock()
	return supported
}

// aggregateClassCostHints sums the per-test CostHint values for every class
// in classOrder. The signal is intentionally coarse — see testCaseCostHint.
func aggregateClassCostHints(classOrder []string, planned []testCasePlan) map[string]int64 {
	if len(classOrder) == 0 || len(planned) == 0 {
		return nil
	}
	out := make(map[string]int64, len(classOrder))
	for _, plan := range planned {
		if plan.TestCase.ClassName == "" {
			continue
		}
		out[plan.TestCase.ClassName] += plan.TestCase.CostHint
	}
	return out
}

func methodParallelismForClassRun(totalParallelism, classParallelism, methods, unfinishedClasses int) int {
	if methods <= 1 {
		return 1
	}
	if totalParallelism <= 1 {
		return 1
	}
	if classParallelism <= 1 {
		classParallelism = 1
	}
	parallelism := totalParallelism / classParallelism
	if parallelism < 1 {
		parallelism = 1
	}
	// When most class workers are idle at the tail, let the remaining class(es)
	// use the freed CPU budget for method-level parallelism.
	if unfinishedClasses > 0 && unfinishedClasses < classParallelism {
		if boosted := totalParallelism / unfinishedClasses; boosted > parallelism {
			parallelism = boosted
		}
	}
	if parallelism > methods {
		parallelism = methods
	}
	return parallelism
}

func sortClassRunOrder(classOrder []string, classIndexes map[string][]int, classDurationMS map[string]int64, counters ...*runPerfCounters) {
	c := perfCounterFor(counters)
	var started time.Time
	if c.enabled && len(classDurationMS) > 0 {
		started = time.Now()
		defer func() { c.recordObservedPhaseDuration(&c.phases.historyApplyNS, time.Since(started)) }()
	}
	sort.SliceStable(classOrder, func(i, j int) bool {
		left := classOrder[i]
		right := classOrder[j]
		leftDuration := classDurationMS[left]
		rightDuration := classDurationMS[right]
		if leftDuration > 0 || rightDuration > 0 {
			if leftDuration == rightDuration {
				return len(classIndexes[left]) > len(classIndexes[right])
			}
			return leftDuration > rightDuration
		}
		return len(classIndexes[left]) > len(classIndexes[right])
	})
}

func sortMethodIndexes(indexes []int, planned []testCasePlan, methodDurationMS map[string]int64, counters ...*runPerfCounters) {
	if len(indexes) <= 1 || len(methodDurationMS) == 0 {
		return
	}
	c := perfCounterFor(counters)
	var started time.Time
	if c.enabled {
		started = time.Now()
		defer func() { c.recordObservedPhaseDuration(&c.phases.historyApplyNS, time.Since(started)) }()
	}
	sort.SliceStable(indexes, func(i, j int) bool {
		left := planned[indexes[i]].TestCase
		right := planned[indexes[j]].TestCase
		leftMS := methodDurationMS[left.ClassName+"."+left.MethodName]
		rightMS := methodDurationMS[right.ClassName+"."+right.MethodName]
		if leftMS == rightMS {
			if left.ClassName == right.ClassName {
				return left.MethodName < right.MethodName
			}
			return left.ClassName < right.ClassName
		}
		return leftMS > rightMS
	})
}

// runClassMethodIndexes runs one class's methods on parallelism workers. grow,
// when set, is consulted before each dispatch and may raise the allowed worker
// count; one more worker starts whenever more jobs remain than workers exist.
func runClassMethodIndexes(ctx context.Context, indexes []int, planned []testCasePlan, results []testreport.Case, setupOrg storage.OrgState, setupErr error, setupRandom uint64, setupLimits vm.Limits, setupShared bool, baseMachine *vm.VM, baseRuntimeErr error, triggerErrors []error, opts Options, counters *runPerfCounters, parallelism int, methodWindow *methodWindowTimer, grow func() int, workerOrgs *testWorkerOrgPool, dispatcher *classDispatcher) {
	emitProgress := opts.Progress != nil
	if parallelism <= 1 {
		parallelism = 1
	}
	if parallelism > len(indexes) {
		parallelism = len(indexes)
	}
	useJournal := len(indexes) > 1 && classSupportsJournalIsolation(indexes, planned, opts.isolationProbeReader())
	jobs := make(chan int)
	var wg sync.WaitGroup
	// unfinished counts the methods handed out, active the workers.
	var unfinished, active atomic.Int64
	startWorker := func() {
		wg.Add(1)
		active.Add(1)
		go func() {
			defer wg.Done()
			defer func() {
				// The class keeps its last worker until recordObserved.
				if active.Add(-1) > 0 {
					dispatcher.releaseWorker()
				}
			}()
			workerOrg := setupOrg
			workerSetupShared := setupShared
			var journal *storage.IsolationJournal
			if useJournal {
				className := ""
				if len(indexes) > 0 {
					className = planned[indexes[0]].TestCase.ClassName
				}
				if workerOrgs.accepts(setupOrg, setupShared) {
					worker := workerOrgs.take(className, counters)
					defer workerOrgs.put(worker)
					journal = worker.journal
					workerOrg = worker.org
				} else {
					workerOrg = cloneRuntimeOrgForClass(setupOrg, className, "test-worker", counters)
					journal = storage.NewIsolationJournal(&workerOrg)
				}
				workerSetupShared = false
			}
			for i := range jobs {
				if results[i].Status != "" {
					unfinished.Add(-1)
					continue
				}
				plan := planned[i]
				methodWindow.dispatch()
				plan.SetupErr = setupErr
				plan.SetupOrg = workerOrg
				plan.SetupRandom = setupRandom
				plan.SetupLimits = setupLimits
				plan.SetupShared = workerSetupShared
				if emitProgress {
					reportProgress(opts, TestProgress{Event: "test_start", ClassName: plan.TestCase.ClassName, MethodName: plan.TestCase.MethodName})
				}
				caseCtx, caseCancel := testContext(ctx, opts)
				cloneOrg := true
				caseJournal := journal
				var mark testJournalMark
				if caseJournal != nil {
					mark = markTestJournal(caseJournal)
					cloneOrg = false
				}
				results[i] = runCase(caseCtx, plan.TestCase, plan.TestMethod, plan.TestRuntimeMethods, plan.TestMethodErr, plan.InvokeProgram, plan.InvokeProgErr, baseMachine, baseRuntimeErr, plan.SetupErr, triggerErrors, plan.SetupOrg, plan.SetupRandom, opts, cloneOrg, caseJournal, counters, plan.SetupLimits)
				if caseJournal != nil {
					if rollbackErr := rollbackJournal(caseJournal, mark, counters); rollbackErr != nil && results[i].Problem == nil {
						results[i].Status = testreport.StatusFail
						results[i].Problem = problem("InternalError", rollbackErr.Error(), plan.TestCase)
					}
					recordJournalRollback(counters)
				}
				if caseCancel != nil {
					caseCancel()
				}
				if emitProgress {
					reportProgress(opts, TestProgress{Event: "test_done", ClassName: plan.TestCase.ClassName, MethodName: plan.TestCase.MethodName, DurationMS: results[i].DurationMS, Status: string(results[i].Status)})
				}
				unfinished.Add(-1)
			}
		}()
	}
	startWorker()
	started := 1
	for started < parallelism && dispatcher.takeWorker(opts.Parallelism) {
		startWorker()
		started++
	}
	for n, i := range indexes {
		if shouldGrowMethodWorkers(started, len(indexes)-n, grow) && dispatcher.takeWorker(opts.Parallelism) {
			startWorker()
			started++
		}
		for sent := false; !sent; {
			// With every worker of this class inside a method, the next method
			// waits. Other classes can finish meanwhile, so ask again then.
			changed := dispatcher.workerChange()
			if unfinished.Load() >= int64(started) && dispatcher.takeIdleWorker(opts.Parallelism) {
				startWorker()
				started++
			}
			unfinished.Add(1)
			select {
			case jobs <- i:
				sent = true
			case <-changed:
				unfinished.Add(-1)
			}
		}
	}
	close(jobs)
	wg.Wait()
}

// shouldGrowMethodWorkers reports whether one more method worker should start
// before the next dispatch: the schedule now allows more workers than exist,
// and there are more remaining jobs than workers to run them.
func shouldGrowMethodWorkers(started, remaining int, grow func() int) bool {
	if grow == nil || remaining <= started {
		return false
	}
	return grow() > started
}

func runSingleClassTestPlans(ctx context.Context, planned []testCasePlan, results []testreport.Case, baseMachine *vm.VM, baseRuntimeErr error, triggerErrors []error, opts Options, counters *runPerfCounters, parallelism int) {
	emitProgress := opts.Progress != nil
	if parallelism <= 1 {
		parallelism = 1
	}
	if parallelism > len(planned) {
		parallelism = len(planned)
	}
	jobs := make(chan int)
	methodWindow := methodWindowTimer{counters: counters}
	var wg sync.WaitGroup
	for worker := 0; worker < parallelism; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				if results[i].Status != "" {
					continue
				}
				plan := planned[i]
				methodWindow.dispatch()
				if emitProgress {
					reportProgress(opts, TestProgress{Event: "test_start", ClassName: plan.TestCase.ClassName, MethodName: plan.TestCase.MethodName})
				}
				caseCtx, caseCancel := testContext(ctx, opts)
				results[i] = runCase(caseCtx, plan.TestCase, plan.TestMethod, plan.TestRuntimeMethods, plan.TestMethodErr, plan.InvokeProgram, plan.InvokeProgErr, baseMachine, baseRuntimeErr, plan.SetupErr, triggerErrors, plan.SetupOrg, plan.SetupRandom, opts, len(planned) > 1, nil, counters, plan.SetupLimits)
				if caseCancel != nil {
					caseCancel()
				}
				if emitProgress {
					reportProgress(opts, TestProgress{Event: "test_done", ClassName: plan.TestCase.ClassName, MethodName: plan.TestCase.MethodName, DurationMS: results[i].DurationMS, Status: string(results[i].Status)})
				}
			}
		}()
	}
	indexes := make([]int, 0, len(planned))
	for i := range planned {
		indexes = append(indexes, i)
	}
	sortMethodIndexes(indexes, planned, opts.MethodDurationMS, counters)
	for _, i := range indexes {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	methodWindow.join()
}

func reportProgress(opts Options, progress TestProgress) {
	if opts.Progress != nil {
		opts.Progress(progress)
	}
}

func progressStatus(err error) string {
	if err != nil {
		return "error"
	}
	return "pass"
}

const serviceReportTemplateType = "ServiceReport" // Picklist API value.

func initializeTestOrg(org *storage.OrgState) {
	// Fresh plain Developer test orgs expose one stock service report layout.
	if org.HasFeatureReadOnly(project.PlainDeveloperObjectShape) {
		const layoutObject = "ServiceReportLayout"
		if name, exists := storage.ResolveObjectName(*org, layoutObject); !exists || name == layoutObject && len(org.Objects[name].Records) == 0 {
			storage.EnsureStandardObject(org, layoutObject)
			storage.EnsureMutableObjectRecords(org, layoutObject)
			layout := org.Objects[layoutObject]
			const id storage.ID = "0SL00000000000a"
			layout.PutRecord(id, storage.Record{ID: id, Object: layoutObject, Fields: map[string]storage.Value{
				"DeveloperName": storage.StringValue("Standard Template"),
				"MasterLabel":   storage.StringValue("Standard Template"),
				"Language":      storage.StringValue("en_US"),
				"TemplateType":  storage.StringValue(serviceReportTemplateType),
				"IsDeleted":     storage.BooleanValue(false),
			}})
			org.Objects[layoutObject] = layout
			storage.RebuildObjectIndexes(org, layoutObject)
		}
	}
	machine := vm.New(nil)
	machine.SetTraceEnabled(false)
	machine.SetOrg(org)
	machine.EnableTestContext()
	// Refresh installed standard definitions once on the private run org.
	// Lazy runAs/DML setup can then ensure those objects without dropping the
	// trusted schema generation in every test. Do not add catalogue objects.
	var names []string
	for name := range org.Objects {
		if _, known := storage.ResolveKnownStandardObjectName(name); known {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		storage.EnsureStandardObject(org, name)
	}
	primeTestOrgSchema(org)
}

// Initialization and configured environment setup can add schema. Freeze the
// resulting private run org once, after those writers, before workers clone it.
func primeTestOrgSchema(org *storage.OrgState) {
	if org == nil || org.RuntimeSchemaStamp != "" {
		return
	}
	template := storage.NewRuntimeTemplate(*org)
	vm.PrimeRuntimeTemplateSchema(&template)
	*org = template.Org
}

func prepareTestSetupOrg(ctx context.Context, className string, baseMachine *vm.VM, baseRuntimeErr error, setups []vm.Method, setupErr error, setupPrograms []ir.Program, setupProgramErr error, triggerErrors []error, org storage.OrgState, opts Options, counters *runPerfCounters, limits ...*vm.Limits) (storage.OrgState, uint64, error, bool) {
	started := time.Now()
	defer func() { recordSetupDuration(time.Since(started), counters) }()
	if len(limits) > 0 && limits[0] != nil {
		*limits[0] = vm.Limits{}
	}
	if err := ctx.Err(); err != nil {
		return org, 0, testContextError(ctx, err), true
	}
	if baseRuntimeErr != nil {
		return org, 0, baseRuntimeErr, true
	}
	if setupErr != nil {
		return org, 0, setupErr, true
	}
	if setupProgramErr != nil {
		return org, 0, setupProgramErr, true
	}
	if len(triggerErrors) > 0 {
		return org, 0, triggerErrors[0], true
	}
	if len(setups) == 0 {
		return org, 0, nil, true
	}
	setupOrg := cloneRuntimeOrgForClass(org, className, "setup", counters)
	machine := cloneRuntimeMachineFor(baseMachine, className, "setup", counters)
	machine.SetTraceEnabled(false)
	if opts.LimitMode != "" {
		machine.SetLimitMode(opts.LimitMode)
	}
	machine.IgnoreLimitViolations()
	machine.IgnoreFinalHeapSize() // The tests take over other counters of the set-up.
	if opts.LimitCapsSet {
		machine.SetLimitCaps(opts.LimitCaps)
	}
	machine.SetRuntimeTemplateOrg(&setupOrg)
	machine.SetContext(ctx)
	machine.EnableTestContext()
	machine.SetCurrentPageURLNull()
	if recorder := opts.coverage.install(machine); recorder != nil {
		// A failed setup keeps the coverage it reached, like a failed test.
		defer opts.coverage.recordSetup(className, setups[0].File, recorder)
	}
	for i, setup := range setups {
		machine.EnablePlatformCacheTestSetupSnapshot()
		if err := ctx.Err(); err != nil {
			return setupOrg, machine.DeterministicRandomState(), testContextError(ctx, err), false
		}
		if i >= len(setupPrograms) {
			return setupOrg, machine.DeterministicRandomState(), fmt.Errorf("missing compiled @TestSetup invocation for %s", setup.Name), false
		}
		result, err := machine.ExecuteTestInClassFromSource(setupPrograms[i], setup.ClassName, setup.SourceUnit, setup.File)
		if err != nil {
			explainRights(machine, err)
			return setupOrg, machine.DeterministicRandomState(), testContextError(ctx, err), false
		}
		// Integration methods share @BeforeClass data and start a fresh governor budget.
		if len(limits) > 0 && limits[0] != nil && !hasModifier(setup.Modifiers, "BeforeClass") {
			*limits[0] = result.Limits
		}
	}
	if err := machine.DrainTestSetupAsync(); err != nil {
		return setupOrg, machine.DeterministicRandomState(), testContextError(ctx, err), false
	}
	machine.CaptureChangeDataCaptureTestSetup()
	return setupOrg, machine.DeterministicRandomState(), nil, false
}

func runCase(ctx context.Context, testCase TestCase, testMethod vm.Method, testRuntimeMethods []vm.Method, testMethodErr error, invokeProgram ir.Program, invokeErr error, baseMachine *vm.VM, baseRuntimeErr error, setupErr error, triggerErrors []error, org storage.OrgState, setupRandom uint64, opts Options, cloneOrg bool, journal *storage.IsolationJournal, counters *runPerfCounters, setupLimits ...vm.Limits) testreport.Case {
	if err := ctx.Err(); err != nil {
		return canceledCase(testCase, testContextError(ctx, err))
	}
	out := testreport.Case{
		ClassName:  testCase.ClassName,
		MethodName: testCase.MethodName,
		Status:     testreport.StatusPass,
	}
	started := time.Now()
	defer func() {
		elapsed := time.Since(started)
		recordRunDuration(elapsed, counters)
		out.DurationMS = elapsed.Milliseconds()
	}()
	if setupFailed, ok := setupFailureCase(testCase, setupErr); ok {
		return setupFailed
	}
	for _, err := range []error{setupErr, baseRuntimeErr, firstTriggerError(triggerErrors), testMethodErr, invokeErr} {
		if err != nil {
			return preInvocationErrorCase(testCase, err)
		}
	}
	prepared := opts.preparedTestMachine
	usePrepared := prepared != nil && containsRegisteredTestMethod(testRuntimeMethods, testMethod)
	machineBase := baseMachine
	if usePrepared {
		machineBase = prepared
	}
	machine := cloneRuntimeMachineFor(machineBase, testCase.ClassName, "test", counters)
	if !usePrepared {
		runtimeMethods := append([]vm.Method(nil), testRuntimeMethods...)
		if !containsRegisteredTestMethod(runtimeMethods, testMethod) {
			runtimeMethods = append(runtimeMethods, testMethod)
		}
		if err := registerTestRuntime(machine, runtimeMethods); err != nil {
			out.Status = testreport.StatusUnsupported
			out.Reason = terminalReason(err)
			out.Problem = problem("UnsupportedFeature", err.Error(), testCase)
			return out
		}
	}
	machine.SetDeterministicRandomState(setupRandom)
	traced := opts.TraceAll || opts.TraceBlocked || opts.SlowTestThresholdMS > 0
	machine.SetTraceEnabled(traced)
	if opts.LimitMode != "" {
		machine.SetLimitMode(opts.LimitMode)
	}
	machine.IgnoreLimitViolations()
	if !traced {
		// Only the trace of a test shows it.
		methods := testRuntimeMethods
		if !containsRegisteredTestMethod(methods, testMethod) {
			methods = append(slices.Clip(methods), testMethod)
		}
		machine.IgnoreFinalHeapSize(methods...)
	}
	if opts.LimitCapsSet {
		machine.SetLimitCaps(opts.LimitCaps)
	}
	machine.SetContext(ctx)
	if cloneOrg {
		org = cloneRuntimeOrgForClass(org, testCase.ClassName, "test", counters)
	}
	if journal != nil && !cloneOrg {
		machine.SetRuntimeTemplateOrg(journal.Org())
	} else {
		machine.SetRuntimeTemplateOrg(&org)
	}
	machine.SetIsolationJournal(journal)
	machine.EnableTestContext()
	machine.SetSavedTestCalloutState(opts.savedTestCallouts)
	machine.SetCurrentPageURLNull()
	machine.SetTestSeeAllData(testCase.SeeAllData)
	machine.ResetLimits()
	if len(setupLimits) > 0 {
		machine.RestoreTestSetupLimits(setupLimits[0])
	}
	if opts.WorkSink != nil {
		machine.SetWorkTracking(true)
	}
	if recorder := opts.coverage.install(machine); recorder != nil {
		// A failed or throwing test keeps its coverage.
		defer opts.coverage.recordCase(testCase.ClassName, testCase.MethodName, testCase.File, recorder)
	}
	result, err := machine.ExecuteTestInClass(invokeProgram, testCase.ClassName)
	if err == nil {
		err = machine.DrainTestMethodAsync(&result)
	}
	if opts.debugSink != nil {
		opts.debugSink(testCase.ClassName, testCase.MethodName, result.Debug)
	}
	if opts.WorkSink != nil {
		opts.WorkSink(testCase.ClassName, testCase.MethodName, machine.WorkCounts(), machine.MethodWork())
	}
	err = testContextError(ctx, err)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			out.Status = testreport.StatusUnsupported
		} else {
			var runtimeErr *vm.RuntimeError
			if errors.As(err, &runtimeErr) && runtimeErr.Type == "UnsupportedFeature" {
				out.Status = testreport.StatusUnsupported
			} else {
				out.Status = testreport.StatusFail
			}
		}
		out.Reason = terminalReason(err)
		explainRights(machine, err)
		out.Problem = problemFromError(err, testCase)
	}
	out.DurationMS = time.Since(started).Milliseconds()
	attachTraceProfile(&out, result, opts)
	return out
}

func attachTraceProfile(out *testreport.Case, result vm.Result, opts Options) {
	if len(result.Trace) == 0 {
		return
	}
	blocked := out.Status != testreport.StatusPass
	slow := opts.SlowTestThresholdMS > 0 && out.DurationMS >= opts.SlowTestThresholdMS
	if opts.TraceAll {
		out.Trace = append([]trace.Event(nil), result.Trace...)
		report := profile.Analyze(trace.NewDocument(out.Trace))
		out.Profile = &report
		return
	}
	if !blocked && !slow {
		return
	}
	if !opts.TraceBlocked && !slow {
		return
	}
	out.Trace = append([]trace.Event(nil), result.Trace...)
	report := profile.Analyze(trace.NewDocument(out.Trace))
	out.Profile = &report
}

// terminalReason uses error identity, never prose, to distinguish budget exhaustion
// and cancellation from an unsupported Apex operation.
func terminalReason(err error) testreport.Reason {
	if errors.Is(err, context.DeadlineExceeded) {
		return testreport.ReasonTimeout
	}
	if errors.Is(err, context.Canceled) {
		return testreport.ReasonCancelled
	}
	var runtimeErr *vm.RuntimeError
	if errors.As(err, &runtimeErr) {
		switch runtimeErr.Type {
		case "dependency_missing":
			return dependencyMissingReason
		case "UnsupportedFeature":
			return testreport.ReasonUnsupportedFeature
		case "System.AssertException", "AssertException", "AssertionException":
			return testreport.ReasonAssertion
		}
	}
	return testreport.ReasonRuntimeError
}

func firstTriggerError(errs []error) error {
	if len(errs) > 0 {
		return errs[0]
	}
	return nil
}

// setupFailureCase maps an Apex exception thrown by the class's @TestSetup
// method. Salesforce fails the class: the setup row and every test method row
// are Fail rows carrying the setup exception and its stack (org.tsv
// ic04-sync and sf-*-sync). A setup that cannot run for a local reason (an
// unsupported feature, a missing dependency, a timeout or cancellation) keeps
// the preparation diagnostic from preInvocationErrorCase.
func setupFailureCase(testCase TestCase, err error) (testreport.Case, bool) {
	if err == nil {
		return testreport.Case{}, false
	}
	var runtimeErr *vm.RuntimeError
	if !errors.As(err, &runtimeErr) {
		return testreport.Case{}, false
	}
	switch runtimeErr.Type {
	case "UnsupportedFeature", "dependency_missing":
		return testreport.Case{}, false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return testreport.Case{}, false
	}
	return testreport.Case{
		ClassName: testCase.ClassName, MethodName: testCase.MethodName,
		SelectedSourceFile: testCase.File, Status: testreport.StatusFail,
		// The rows prove the Fail outcome only; the reason label stays what
		// setup failures always reported.
		Reason:      testreport.ReasonRuntimeError,
		Problem:     problemFromError(err, testCase),
		EntryNotRun: true,
	}, true
}

// A setup or preparation failure has not invoked the selected test entry.
// Preserve the actual error type rather than labelling every error unsupported.
func preInvocationErrorCase(testCase TestCase, err error) testreport.Case {
	reason := terminalReason(err)
	status := testreport.StatusRuntimeError
	switch reason {
	case testreport.ReasonUnsupportedFeature, testreport.ReasonTimeout, testreport.ReasonCancelled:
		status = testreport.StatusUnsupported
	case dependencyMissingReason:
	default:
		reason = testreport.ReasonRuntimeError
	}
	return testreport.Case{
		ClassName: testCase.ClassName, MethodName: testCase.MethodName,
		SelectedSourceFile: testCase.File, Status: status, Reason: reason,
		Problem: problemFromError(err, testCase),
	}
}

func canceledCase(testCase TestCase, err error) testreport.Case {
	return testreport.Case{
		ClassName:          testCase.ClassName,
		MethodName:         testCase.MethodName,
		SelectedSourceFile: testCase.File,
		Status:             testreport.StatusUnsupported,
		Reason:             terminalReason(err),
		Problem:            problem("Canceled", err.Error(), testCase),
	}
}

func registerBaseRuntime(machine *vm.VM, methods map[string]vm.Method, classes []vm.Class, triggers []vm.Trigger) error {
	return (*runtimeBuildWork)(nil).registerBaseRuntime(machine, methods, classes, triggers)
}

func (work *runtimeBuildWork) registerBaseRuntime(machine *vm.VM, methods map[string]vm.Method, classes []vm.Class, triggers []vm.Trigger) error {
	for _, class := range classes {
		work.check()
		if err := machine.RegisterClass(class); err != nil {
			return err
		}
	}
	for _, trigger := range triggers {
		work.check()
		if err := machine.RegisterTrigger(trigger); err != nil {
			return err
		}
	}
	for _, method := range methods {
		work.check()
		if err := machine.RegisterMethod(method); err != nil {
			return err
		}
	}
	return nil
}

func registerTestRuntime(machine *vm.VM, methods []vm.Method) error {
	for _, method := range methods {
		if err := machine.RegisterMethod(method); err != nil {
			return err
		}
	}
	return nil
}

func registerRuntime(machine *vm.VM, methods map[string]vm.Method, classes []vm.Class, setups []vm.Method, triggers []vm.Trigger) error {
	if err := registerBaseRuntime(machine, methods, classes, triggers); err != nil {
		return err
	}
	return registerTestRuntime(machine, setups)
}

func cloneRuntimeOrg(org storage.OrgState, counters ...*runPerfCounters) storage.OrgState {
	recordCloneRuntimeOrg("", "", counters...)
	recordStorageCloneRollbackSnapshot(counters...)
	recordCloneReason("", "rollback-snapshot", "org-rollback-snapshot", counters...)
	started := time.Now()
	clone := org.CloneRollbackSnapshot()
	recordCloneRuntimeOrgDuration(time.Since(started), counters...)
	return clone
}

func cloneRuntimeOrgForClass(org storage.OrgState, className, phase string, counters ...*runPerfCounters) storage.OrgState {
	recordCloneRuntimeOrg(className, phase, counters...)
	recordStorageCloneRuntime(counters...)
	capability := "org-frozen-shared"
	if phase == "test-worker" {
		capability = "journal-worker"
	} else if phase == "test" {
		capability = "full-method-isolation"
	}
	recordCloneReason(className, phase, capability, counters...)
	started := time.Now()
	clone := org.CloneRuntimeForApexTest()
	recordCloneRuntimeOrgDuration(time.Since(started), counters...)
	return clone
}

func cloneRuntimeMachine(machine *vm.VM, counters ...*runPerfCounters) *vm.VM {
	return cloneRuntimeMachineFor(machine, "", "runtime", perfCounterFor(counters))
}

func cloneRuntimeMachineFor(machine *vm.VM, className, phase string, counters *runPerfCounters) *vm.VM {
	recordCloneReason(className, phase, "vm-runtime", counters)
	started := time.Now()
	clone := machine.CloneRuntimeFrozenShared(nil)
	recordCloneRuntimeMachineDuration(time.Since(started), counters)
	return clone
}

func flattenSetupMethods(setups map[string][]vm.Method) []vm.Method {
	total := 0
	for _, methods := range setups {
		total += len(methods)
	}
	out := make([]vm.Method, 0, total)
	for _, methods := range setups {
		out = append(out, methods...)
	}
	return out
}

func testCaseClassSet(cases []TestCase) map[string]bool {
	out := make(map[string]bool, len(cases))
	for _, testCase := range cases {
		out[testCase.ClassName] = true
	}
	return out
}

// RegisterProjectRuntime compiles project classes, methods, and triggers from an
// index and installs them into the VM. It is used by non-test runtimes that need
// the same supported Apex subset as the local test runner.
func RegisterProjectRuntime(machine *vm.VM, index typesys.Index) error {
	return RegisterProjectRuntimeWithSourceDigests(machine, index, nil)
}

// RegisterProjectRuntimeWithSourceDigests installs a project runtime only
// after the supplied index generation remains valid. A nil digest set keeps
// the documented legacy live-read behavior.
func RegisterProjectRuntimeWithSourceDigests(machine *vm.VM, index typesys.Index, digests *typesys.SourceDigestSet) error {
	sources := newSourceCache()
	key, runtime, err := runtimeFromIndexWithSourceDigests(index, digests, sources)
	if err != nil {
		return err
	}
	methods := runtime.Methods
	classes := runtime.Classes
	triggers := runtime.Triggers
	triggerErrors := runtime.TriggerErrors
	if len(triggerErrors) > 0 {
		return triggerErrors[0]
	}
	registerVisualforcePages(machine, runtime.PageNames, visualforcePagesDeclared(index))
	machine.SetSlackCatalog(index.SlackCatalog())
	machine.SetExpressionTypeResolver(runtimeExpressionResolver(key, index))
	return registerBaseRuntime(machine, methods, classes, triggers)
}

// RegisterProjectRuntimeForRequest compiles project classes, methods, and
// triggers for request-scoped server execution. The VM runs static initializers
// lazily when a class is first used, matching request-scoped Apex behavior while
// avoiding eager setup in unrelated project code.
func RegisterProjectRuntimeForRequest(machine *vm.VM, index typesys.Index) error {
	return RegisterProjectRuntimeForRequestWithSourceDigests(machine, index, nil)
}

// NewProjectRuntimeForRequest returns an isolated request VM cloned from the
// cached compiled runtime. The restored template owns the registered base VM,
// so a fresh server does not need to clone and register the compiled payload a
// second time.
func NewProjectRuntimeForRequest(index typesys.Index) (*vm.VM, error) {
	machine, _, err := newProjectRuntimeForRequest(index, nil)
	return machine, err
}

// NewProjectRuntimeWithSourceSnapshot returns the request template and an index
// bound to the same Apex generation when the index retains build digests.
func NewProjectRuntimeWithSourceSnapshot(index typesys.Index) (*vm.VM, typesys.Index, error) {
	return newProjectRuntimeForRequest(index, index.SourceDigests())
}

func newProjectRuntimeForRequest(index typesys.Index, digests *typesys.SourceDigestSet) (*vm.VM, typesys.Index, error) {
	sources := newSourceCache()
	key, runtime, err := runtimeFromIndexForExecutionWithSourceDigests(index, digests, sources)
	if err != nil {
		return nil, index, err
	}
	if runtime.BaseErr != nil {
		return nil, index, runtime.BaseErr
	}
	machine := runtime.restored.CloneMachine(nil)
	machine.SetSlackCatalog(index.SlackCatalog())
	if digests != nil {
		if err := index.ValidateCapturedApexMetadata(sources.capturedMetadata); err != nil {
			return nil, index, err
		}
		index = index.WithCapturedSource(sources.sourceGeneration().capturedSource)
		machine.SetExpressionTypeResolver(sema.RuntimeExpressionTypeResolver(index))
	} else {
		machine.SetExpressionTypeResolver(runtimeExpressionResolver(key, index))
	}
	return machine, index, nil
}

// RegisterUncachedProjectRuntimeForRequest prepares a fresh request template for
// a caller-provided org. It uses the same source-generation checks, compilation,
// structural clone and registration as the cached path, without constructing
// or retaining an unused Apex test org and its restored-runtime template.
func RegisterUncachedProjectRuntimeForRequest(machine *vm.VM, index typesys.Index) error {
	sources := newSourceCache()
	// Registration and its final source check are part of the same decision
	// as compilation. Keep page publication queued until both succeed.
	sources.requestDigests.beginSealing()
	runtime, err := compileUncachedProjectRuntime(index, sources)
	if err != nil {
		return err
	}
	err = RegisterCompiledProjectRuntimeForRequest(machine, runtime)
	invokeSnapshotValidationHook("uncached_runtime_before_final_validation")
	if sourceErr := sources.validateCapturedSourceGeneration(); sourceErr != nil {
		return sourceErr
	}
	if err != nil {
		return err
	}
	return sealRequestSources(sources, "")
}

func compileUncachedProjectRuntime(index typesys.Index, sources *sourceCache) (result CompiledProjectRuntime, err error) {
	if sources.requestDigests.beginSealing() {
		defer func() {
			if sealErr := sealRequestSources(sources, ""); sealErr != nil {
				result, err = CompiledProjectRuntime{}, sealErr
			}
		}()
	}
	if _, err := prepareRuntimeGeneration(index, nil, sources); err != nil {
		return CompiledProjectRuntime{}, err
	}
	if err := sources.validateCapturedSourceGeneration(); err != nil {
		return CompiledProjectRuntime{}, err
	}
	invokeSnapshotValidationHook("runtime_after_initial_validation")
	methods := compileProjectMethods(index, sources)
	classes := compileProjectClasses(index, methods, sources)
	triggers, triggerErrors := compileProjectTriggers(index, sources)
	pageNames, _ := visualforcePageNamesWithSources(index, nil, sources)
	baseMachine := vm.New(nil)
	baseMachine.SetTraceEnabled(false)
	registerVisualforcePages(baseMachine, pageNames, visualforcePagesDeclared(index))
	baseErr := registerBaseRuntime(baseMachine, methods, classes, triggers)
	if err := sources.sourceSnapshotError(); err != nil {
		return CompiledProjectRuntime{}, err
	}
	runtime, ok := cloneRuntimeCacheEntryChecked(runtimeCacheEntry{
		Methods:       methods,
		Classes:       classes,
		Triggers:      triggers,
		TriggerErrors: triggerErrors,
		PageNames:     pageNames,
		BaseErr:       baseErr,
	})
	if !ok {
		return CompiledProjectRuntime{}, fmt.Errorf("compiled runtime payload cannot be cloned safely")
	}
	if err := sources.validateCapturedSourceGeneration(); err != nil {
		return CompiledProjectRuntime{}, err
	}
	return compiledProjectRuntimeFromEntry(runtime, index), nil
}

// RegisterProjectRuntimeForRequestWithSourceDigests compiles a request-scoped
// runtime from an explicit immutable source generation. A nil digest set keeps
// the documented legacy live-read behavior of RegisterProjectRuntimeForRequest.
func RegisterProjectRuntimeForRequestWithSourceDigests(machine *vm.VM, index typesys.Index, digests *typesys.SourceDigestSet) error {
	sources := newSourceCache()
	key, runtime, err := runtimeFromIndexWithSourceDigests(index, digests, sources)
	if err != nil {
		return err
	}
	return RegisterCompiledProjectRuntimeForRequest(machine, compiledProjectRuntimeFromKeyedEntry(key, runtime, index))
}

func CompileProjectRuntimeForRequest(index typesys.Index) CompiledProjectRuntime {
	runtime, _ := CompileProjectRuntimeForRequestWithSourceDigests(index, nil)
	return runtime
}

// CompileProjectRuntimeForRequestWithSourceDigests reuses the exact source
// snapshot that produced index when building runtime cache keys.
func CompileProjectRuntimeForRequestWithSourceDigests(index typesys.Index, digests *typesys.SourceDigestSet) (CompiledProjectRuntime, error) {
	sources := newSourceCache()
	key, runtime, err := runtimeFromIndexWithSourceDigests(index, digests, sources)
	if err != nil {
		return CompiledProjectRuntime{}, err
	}
	return compiledProjectRuntimeFromKeyedEntry(key, runtime, index), nil
}

// CompileProjectRuntimeForProject compiles from the build artifacts of one
// index build and binds runtime metadata generation to p, the project that
// build loaded. Reads p makes go through its input view, so a caller that
// rechecks the view after compiling covers the metadata the runtime used.
func CompileProjectRuntimeForProject(index typesys.Index, p project.Project, artifacts typesys.BuildArtifacts) (CompiledProjectRuntime, error) {
	sources := newSourceCache()
	sources.seedProjectSnapshot(&p)
	sources.privateRuntime = p.Inputs() != nil
	if err := sources.seedBuildArtifacts(index, &artifacts); err != nil {
		return CompiledProjectRuntime{}, err
	}
	key, runtime, err := runtimeFromIndexWithSourceDigests(index, artifacts.SourceDigests, sources)
	if err != nil {
		return CompiledProjectRuntime{}, err
	}
	if sources.privateRuntime {
		return compiledProjectRuntimeFromEntry(runtime, index), nil
	}
	return compiledProjectRuntimeFromKeyedEntry(key, runtime, index), nil
}

// WithExpressionTypes restores a cached runtime's resolver from its matching index.
func (runtime CompiledProjectRuntime) WithExpressionTypes(index typesys.Index) CompiledProjectRuntime {
	runtime.expressionTypes = sema.RuntimeExpressionTypeResolver(index)
	return runtime
}

func RegisterCompiledProjectRuntimeForRequest(machine *vm.VM, runtime CompiledProjectRuntime) error {
	registerVisualforcePages(machine, runtime.PageNames, runtime.PagesDeclared)
	if runtime.slackCatalog != nil {
		machine.SetSlackCatalog(runtime.slackCatalog)
	}
	machine.AddExpressionTypeResolver(runtime.expressionTypes)
	return registerBaseRuntime(machine, runtime.Methods, runtime.Classes, runtime.Triggers)
}

// CompileSavedTestForRequest checks the saved method on its captured sources
// and returns the project units available for debugger execution.
func CompileSavedTestForRequest(ctx context.Context, index typesys.Index, p project.Project, className, methodName string) (typesys.Index, error) {
	selected, sources, _, err := compileRequestTestMethod(index, className, methodName)
	if err != nil {
		return index, err
	}
	original := index
	gate := compileGate{
		dependencyProject: &p,
		dependencyIndex:   &original,
		dependencySources: sources,
		excludedFiles:     make(map[string]bool),
		fileEntry:         make(map[string]int),
		classEntry:        make(map[string]int),
		rootProblems:      make(map[string]string),
	}
	opts := sema.AnalyzeOptions{Diagnostics: true, SuppressPerformanceDiagnostics: true, CapturedSource: index.CapturedSource()}
	var reachable map[string]bool
	alternates := make(map[string]bool)
	for {
		if err := ctx.Err(); err != nil {
			return index, err
		}
		result := sema.AnalyzeWithOptions(SemanticAnalysisIndex(index), opts)
		if !result.HasErrors() {
			break
		}
		units := newCompileGateUnits(index)
		if gate.depth == 0 && apexversion.Before(selected.APIVersion, 54) {
			files, err := anonymousReachableFiles(units, []string{strings.ToLower(selected.ClassName)}, sources)
			if err != nil {
				return index, err
			}
			for _, typ := range index.Types {
				owner := units.fileOf[strings.ToLower(typ.Name)]
				if compileGateUnitType(typ) && typ.OwnerName == "" && files[owner] && owner != filepath.Clean(typ.File) {
					reachable = files
					variant := units
					variant.fileOf = maps.Clone(units.fileOf)
					name := strings.ToLower(typ.Name)
					variant.fileOf[name] = filepath.Clean(typ.File)
					other, err := anonymousReachableFiles(variant, []string{name}, sources)
					if err != nil {
						return index, err
					}
					maps.Copy(alternates, other)
				}
			}
		}
		diagnostics := withoutUndeclaredPackageErrors(gate.withoutScopedDependencyErrors(result.Diagnostics))
		if reachable != nil {
			// Competing source owners can change how an inherited operand binds.
			diagnostics = slices.DeleteFunc(slices.Clone(diagnostics), func(d diagnostic.Diagnostic) bool {
				file := filepath.Clean(d.File)
				switch d.Code {
				case "APEXPARSE002":
					// A reserved nested name on an alternate owner cannot invalidate this source.
					name, reserved := strings.CutPrefix(d.Message, "Identifier name is reserved: ")
					return reserved && alternates[file] && !reachable[file] && slices.ContainsFunc(index.Types, func(typ typesys.TypeSymbol) bool {
						return typ.File == d.File && typ.OwnerName != "" && strings.EqualFold(typ.LocalName, name)
					})
				case "GLADESEMA008":
					ref := dependencyErrorReference(d.Message)
					return reachable[file] && slices.ContainsFunc(index.Types, func(typ typesys.TypeSymbol) bool {
						return alternates[typ.File] && typ.OwnerName != "" && strings.EqualFold(typ.LocalName, ref)
					})
				case "GLADESEMA011", "GLADESEMA028":
					// The saved method already checked these overloads on the full index.
					message := strings.ToLower(strings.ReplaceAll(d.Message, ".<init>(", "("))
					return reachable[file] &&
						(apexversion.Before(selected.APIVersion, 51) && strings.Contains(message, " commercepayments.authorizationreversalrequest(") ||
							apexversion.Before(selected.APIVersion, 54) && strings.Contains(message, " commercepayments.postauthorizationrequest("))
				}
				return false
			})
		}
		compileErr := indexCompileError(diagnostics)
		if compileErr == nil {
			break
		}
		gate.diagnostics = append(gate.diagnostics, diagnostics...)
		byFile, ok := gate.attributeDependencyDiagnostics(units, diagnostics, sources)
		if !ok || !gate.exclude(index, units, byFile, sources) {
			return index, indexCompileError(gate.diagnostics)
		}
		if gate.excludedFiles[filepath.Clean(selected.File)] {
			return index, errors.New(gate.caseResult(selected).Problem.ResultMessage())
		}
		index = filterCompileGateIndex(index, gate.excludedFiles)
		gate.depth++
	}
	_, required, err := gate.dependencyTriggerFiles()
	if len(required) != 0 {
		for file := range required {
			delete(gate.excludedFiles, file)
		}
		index = filterCompileGateIndex(original, gate.excludedFiles)
	}
	return index, err
}

func RegisterTestMethodForRequest(machine *vm.VM, index typesys.Index, className, methodName string) error {
	_, _, err := registerRequestedTestMethod(machine, index, className, methodName)
	return err
}

// PrepareDebuggerTest registers the selected saved test and prepares its
// isolated setup data before the debugger begins stepping through the method.
func PrepareDebuggerTest(ctx context.Context, machine *vm.VM, index typesys.Index, className, methodName string) error {
	selected, sources, err := registerRequestedTestMethod(machine, index, className, methodName)
	if err != nil {
		return err
	}
	base := machine.Org
	if selected.SeeAllData {
		machine.SetTestPrivateRecordBaseline(base)
	}
	setups, setupErrors, programs, programErrors := compileTestSetupMethodsForClasses(index, map[string]bool{selected.ClassName: true}, sources)
	methods, setupErr, invokes, invokeErr := groupSetups(selected.ClassName, selected.File, setups, setupErrors, programs, programErrors)
	if err := registerTestRuntime(machine, methods); err != nil {
		return err
	}
	var limits vm.Limits
	org, random, err, shared := prepareTestSetupOrg(ctx, selected.ClassName, machine, nil, methods, setupErr, invokes, invokeErr, nil, *base, Options{}, nil, &limits)
	if err != nil {
		return err
	}
	if !shared {
		machine.SetOrg(&org)
		machine.SetTestExistingRecordIDs(base)
		machine.SetDeterministicRandomState(random)
		machine.ResetLimits()
		machine.RestoreTestSetupLimits(limits)
	}
	machine.SetCurrentPageURLNull()
	machine.SetTestSeeAllData(selected.SeeAllData)
	return nil
}

func registerRequestedTestMethod(machine *vm.VM, index typesys.Index, className, methodName string) (TestCase, *sourceCache, error) {
	selected, sources, method, err := compileRequestTestMethod(index, className, methodName)
	if err != nil {
		return TestCase{}, nil, err
	}
	return selected, sources, registerTestRuntime(machine, []vm.Method{method})
}

func compileRequestTestMethod(index typesys.Index, className, methodName string) (TestCase, *sourceCache, vm.Method, error) {
	className = strings.TrimSpace(className)
	methodName = strings.TrimSpace(methodName)
	if className == "" || methodName == "" {
		return TestCase{}, nil, vm.Method{}, fmt.Errorf("test method requires class and method")
	}
	var selected *TestCase
	for _, testCase := range Discover(index, Options{}) {
		if testCase.ClassName == className && testCase.MethodName == methodName {
			copy := testCase
			selected = &copy
			break
		}
	}
	if selected == nil {
		return TestCase{}, nil, vm.Method{}, fmt.Errorf("test method %s.%s not found", className, methodName)
	}
	// A request index retains the sidecar used to build its runtime, including
	// absence. A later save must not change the version of this entry alone.
	sources := newSourceCache()
	sources.bindSourceDigestLookup(index.SourceDigest)
	sources.capturedSource = index.CapturedSource()
	sources.configureNamespaceRemaps(index.Types, index.Triggers)
	if typ, _, ok := testCaseSymbols(index, *selected); ok {
		if metadata, captured := index.ApexMetadataForType(typ); captured {
			sources.apiVersions[selected.File] = versionsFromSidecar(metadata.SavedAPIVersion, selected.APIVersion)
		} else if sources.capturedSource != nil {
			sources.apiVersions[selected.File] = versionsFromSidecar(selected.APIVersion, "")
		}
	}
	methods, errs := compileTestMethodsForIndex(&index, []TestCase{*selected}, sources)
	key := testCaseKey(*selected)
	if err := errs[key]; err != nil {
		return TestCase{}, nil, vm.Method{}, err
	}
	method, ok := methods[key]
	if !ok {
		return TestCase{}, nil, vm.Method{}, fmt.Errorf("test method %s.%s was not compiled", className, methodName)
	}
	if source, ok := sources.retainedRawSource(selected.File); ok {
		if problem := sema.SavedPaymentConstructorVersionError(index, selected.File, selected.APIVersion, source); problem != nil {
			return TestCase{}, nil, vm.Method{}, errors.New(problem.NativeMessage)
		}
	}
	return *selected, sources, method, nil
}

// compiledProjectRuntimeFromKeyedEntry shares the generation's resolver.
func compiledProjectRuntimeFromKeyedEntry(key runtimeCacheKey, runtime runtimeCacheEntry, index typesys.Index) CompiledProjectRuntime {
	compiled := compiledProjectRuntimeFromEntry(runtime)
	compiled.PagesDeclared = visualforcePagesDeclared(index)
	compiled.slackCatalog = index.SlackCatalog()
	compiled.expressionTypes = runtimeExpressionResolver(key, index)
	return compiled
}

func compiledProjectRuntimeFromEntry(runtime runtimeCacheEntry, indexes ...typesys.Index) CompiledProjectRuntime {
	compiled := CompiledProjectRuntime{
		Methods:   runtime.Methods,
		Classes:   runtime.Classes,
		Triggers:  runtime.Triggers,
		PageNames: runtime.PageNames,
	}
	if len(indexes) != 0 {
		compiled.PagesDeclared = visualforcePagesDeclared(indexes[0])
		compiled.slackCatalog = indexes[0].SlackCatalog()
		compiled.expressionTypes = sema.RuntimeExpressionTypeResolver(indexes[0])
	}
	return compiled
}

func OrgFromIndex(index typesys.Index) storage.OrgState {
	return orgFromIndex(index)
}

// OrgFromIndexForRequests builds the project org with on-demand standard
// object definitions. Request handlers resolve their objects by name.
func OrgFromIndexForRequests(index typesys.Index) storage.OrgState {
	return orgFromIndexLazy(index)
}

func visualforcePageNames(index typesys.Index) []string {
	return visualforcePageNamesWithCompilation(index, nil)
}

// visualforceControllerCompilationHint offers the semantic gate's analysis to
// Visualforce page registration. The gate analyzed exactly this index with
// Diagnostics enabled, so its complete diagnostics are the ones the controller
// compile gate would compute for the same project; the Visualforce loader
// still verifies the project identity before reusing them. An index whose
// schema failed to load is not the compile gate's input and offers nothing.
func visualforceControllerCompilationHint(index typesys.Index, diagnostics []diagnostic.Diagnostic) *visualforce.ControllerCompilation {
	if index.Project.Root == "" || index.Subset {
		return nil
	}
	for _, diag := range index.Diagnostics {
		if diag.Code == "GLADESCHEMA001" {
			return nil
		}
	}
	return &visualforce.ControllerCompilation{Index: index, Diagnostics: diagnostics}
}

func visualforcePageNamesWithCompilation(index typesys.Index, compilation *visualforce.ControllerCompilation) []string {
	names, _ := collectVisualforcePageNames(index, compilation, newSourceCache(), nil)
	return names
}

func visualforcePageNamesWithSources(index typesys.Index, compilation *visualforce.ControllerCompilation, sources *sourceCache) ([]string, pageRegistryState) {
	publish := sources.publish
	if sources != nil && sources.subsetPagePublications != nil {
		publish = func(write func()) {
			sources.subsetPagePublications = append(sources.subsetPagePublications, write)
		}
	}
	return collectVisualforcePageNames(index, compilation, sources, publish)
}

type pageRegistryState struct {
	retained bool
	// Candidate files are grouped by project root. The map is immutable after collection.
	candidates map[string][]string
}

func (state pageRegistryState) dependent() bool {
	return state.retained || len(state.candidates) != 0
}

func collectVisualforcePageNames(index typesys.Index, compilation *visualforce.ControllerCompilation, sources *sourceCache, publish func(func())) ([]string, pageRegistryState) {
	var registry pageRegistryState
	if index.Project.Root == "" {
		return nil, registry
	}
	p, err := sources.capturedProjectSnapshot(index.Project.Root)
	if err != nil {
		return nil, registry
	}
	names := make([]string, 0)
	seen := make(map[string]bool)
	appendVisualforcePageNames(&names, seen, p, false, compilation, publish, &registry)
	return names, registry
}

// Only the root project is the gate's analysis subject; dependency projects
// compile their own pages as before.
func appendVisualforcePageNames(names *[]string, seen map[string]bool, p project.Project, dependency bool, compilation *visualforce.ControllerCompilation, publish func(func()), registry *pageRegistryState) {
	for _, dep := range p.ManagedPackageDependencies {
		if dep.Status != "loaded" || dep.Project == nil {
			continue
		}
		appendVisualforcePageNames(names, seen, *dep.Project, true, nil, publish, registry)
	}
	pageNames, rejected := visualforce.PageNamesWithDeferredPublication(p, compilation, publish)
	for _, rejection := range rejected {
		if rejection.Retained {
			registry.retained = true
		} else if rejection.RegistryDependent() {
			if registry.candidates == nil {
				registry.candidates = make(map[string][]string)
			}
			registry.candidates[p.Root] = append(registry.candidates[p.Root], rejection.File)
		}
	}
	if dependency {
		// A dependency's pages are installed in the org that packaged them. Keep
		// every declared name even when one fails local validation.
		pageNames = append(pageNames, visualforce.DeclaredPageNames(p)...)
	}
	for _, name := range pageNames {
		appendVisualforcePageName(names, seen, name)
		if p.Namespace != "" {
			appendVisualforcePageName(names, seen, visualforceNamespacedPageName(p.Namespace, name))
		}
	}
}

func appendVisualforcePageName(names *[]string, seen map[string]bool, name string) {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" || seen[key] {
		return
	}
	seen[key] = true
	*names = append(*names, name)
}

func visualforceNamespacedPageName(namespace, name string) string {
	namespace = strings.TrimSpace(namespace)
	name = strings.TrimSpace(name)
	if namespace == "" || name == "" || strings.Contains(name, "__") {
		return name
	}
	return namespace + "__" + name
}

// registerVisualforcePages installs the validated page names. When the
// project declares page sources, a page that validation left out is unknown
// even if no other page was accepted.
func registerVisualforcePages(machine *vm.VM, names []string, declared bool) {
	if declared {
		machine.RequirePageRegistration()
	}
	for _, name := range names {
		machine.RegisterPageReference(name)
	}
}

// visualforcePagesDeclared reports whether the index generation discovered
// page sources, so page validation decides every Page token.
func visualforcePagesDeclared(index typesys.Index) bool {
	return index.Project.Root != "" && len(index.VisualforcePageNames) != 0
}

type sourceCache struct {
	triggerDeclarations map[triggerSourceKey]triggerDeclarations
	build               *runtimeBuildWork // only the runtime builder and its joined workers read this field
	// backgroundDiskPublication is Options.BackgroundDiskPublication.
	backgroundDiskPublication   bool
	mu                          sync.RWMutex
	expectedDigests             *typesys.SourceDigestSet
	expectedDigestLookup        func(string) ([sha256.Size]byte, bool)
	capturedSource              func(string) (string, bool)
	snapshotErr                 error
	files                       map[string]string
	rawFiles                    map[string]string
	apiVersions                 map[string]apexFileVersions
	fileRemaps                  map[string][]namespaceremap.Rule
	capturedFiles               map[string][sha256.Size]byte
	capturedMetadata            map[string]typesys.ApexMetadataInput
	metadataAuthority           runtimeMetadataAuthority
	projectMetadataBodies       map[string]string
	runtimeSourceUnits          map[string]string
	projectMetadataPrepared     bool
	projectOrgShapeFeatures     []string
	capturedProject             *project.Project
	privateRuntime              bool
	allowVisualforceDiskDigests bool
	// savedClassLinesRoot is the project whose class line sizes may come from
	// an earlier process and be left for a later one. It is empty when the run
	// uses no caches.
	savedClassLinesRoot string
	recentVisualforce   map[string]recentVisualforceInput
	generationValidator func() error
	// requestDigests is the seal of the generation this cache captured. Every
	// validation boundary observes the files through it and every shared
	// cache write goes through its publish; see requestFileDigests.
	requestDigests *requestFileDigests
	// A compile-gate subset reuses an accepted digest seal. Its runtime
	// builder collects page writes here until the subset passes its own
	// validation. A nil slice routes writes directly through the seal.
	subsetPagePublications []func()
	// semanticResults are the semantic results this request read or computed.
	// A rejected seal evicts them with the request's other caches.
	semanticResults []semanticcache.Identity
}

// SourceSnapshotMismatchError reports that an authoritative source snapshot no
// longer matches the raw bytes available for compilation.
type SourceSnapshotMismatchError struct {
	File           string
	ExpectedSHA256 string
	ActualSHA256   string
	Cause          error
}

func (e *SourceSnapshotMismatchError) Error() string {
	if e == nil {
		return "source snapshot mismatch"
	}
	message := fmt.Sprintf("source snapshot mismatch for %s: expected sha256 %s", e.File, e.ExpectedSHA256)
	if e.ActualSHA256 != "" {
		return message + ", got " + e.ActualSHA256
	}
	if e.Cause != nil {
		return message + ": " + e.Cause.Error()
	}
	return message
}

func (e *SourceSnapshotMismatchError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

func newSourceCache() *sourceCache {
	return &sourceCache{
		files:          make(map[string]string),
		rawFiles:       make(map[string]string),
		apiVersions:    make(map[string]apexFileVersions),
		requestDigests: &requestFileDigests{},
	}
}

func sourceCacheFor(caches []*sourceCache) *sourceCache {
	if len(caches) > 0 && caches[0] != nil {
		return caches[0]
	}
	return newSourceCache()
}

func (cache *sourceCache) bindSourceDigests(digests *typesys.SourceDigestSet) {
	if cache == nil {
		return
	}
	cache.mu.Lock()
	if cache.expectedDigests != digests || cache.expectedDigestLookup != nil {
		cache.files = make(map[string]string)
		cache.rawFiles = make(map[string]string)
		cache.apiVersions = make(map[string]apexFileVersions)
		cache.capturedFiles = nil
		cache.capturedMetadata = nil
		cache.recentVisualforce = nil
		cache.metadataAuthority = ""
		cache.snapshotErr = nil
	}
	// Legacy runtime builds intentionally refresh sidecar metadata on each
	// binding. Artifact-backed builds retain every captured API version,
	// including the empty version, so no live sidecar fallback can alter that
	// snapshot.
	if cache.metadataAuthority != runtimeMetadataAuthorityArtifact {
		cache.apiVersions = make(map[string]apexFileVersions)
	}
	cache.expectedDigests = digests
	cache.expectedDigestLookup = nil
	cache.mu.Unlock()
}

// seedBuildArtifacts binds the runtime source cache to the exact raw source
// occurrences that produced index. These bytes remain authoritative for
// runtime compilation; validateCapturedSourceGeneration separately proves the
// filesystem has not moved on before a cached runtime can be reused.
func (cache *sourceCache) seedBuildArtifacts(index typesys.Index, artifacts *typesys.BuildArtifacts) error {
	if cache == nil || artifacts == nil {
		return nil
	}
	if err := validateBuildArtifacts(index, artifacts); err != nil {
		return err
	}
	cache.bindSourceDigests(artifacts.SourceDigests)
	rawFiles := make(map[string]string)
	apiVersions := make(map[string]apexFileVersions)
	capturedFiles := make(map[string][sha256.Size]byte)
	capturedMetadata := make(map[string]typesys.ApexMetadataInput)
	seedType := func(typ typesys.TypeSymbol) error {
		if !typ.HasSourceSnapshot() {
			return nil
		}
		source, ok := artifacts.SourceForType(typ)
		if !ok {
			return incompleteSourceSnapshotError("missing type source " + typ.File)
		}
		rawFiles[typ.File] = source.RawString()
		capturedFiles[typ.File] = source.Digest()
		metadata, ok := artifacts.ApexMetadataForType(typ)
		if !ok {
			return incompleteSourceSnapshotError("missing Apex metadata input " + typ.File + "-meta.xml")
		}
		capturedMetadata[typ.File+"-meta.xml"] = metadata
		apiVersions[typ.File] = apexFileVersions{saved: metadata.SavedAPIVersion, execution: typ.EffectiveAPIVersion}
		return nil
	}
	for _, typ := range index.Types {
		if err := seedType(typ); err != nil {
			return err
		}
	}
	for _, trigger := range index.Triggers {
		if !trigger.HasSourceSnapshot() {
			continue
		}
		source, ok := artifacts.SourceForTrigger(trigger)
		if !ok {
			return incompleteSourceSnapshotError("missing trigger source " + trigger.File)
		}
		rawFiles[trigger.File] = source.RawString()
		capturedFiles[trigger.File] = source.Digest()
		metadata, ok := artifacts.ApexMetadataForTrigger(trigger)
		if !ok {
			return incompleteSourceSnapshotError("missing Apex metadata input " + trigger.File + "-meta.xml")
		}
		capturedMetadata[trigger.File+"-meta.xml"] = metadata
		apiVersions[trigger.File] = apexFileVersions{saved: metadata.SavedAPIVersion, execution: trigger.EffectiveAPIVersion}
	}
	cache.requestDigests.expectSizes(rawFiles)
	cache.mu.Lock()
	if cache.rawFiles == nil {
		cache.rawFiles = make(map[string]string)
	}
	for file, source := range rawFiles {
		cache.rawFiles[file] = source
	}
	for file, version := range apiVersions {
		cache.apiVersions[file] = version
	}
	cache.capturedFiles = capturedFiles
	cache.capturedMetadata = capturedMetadata
	cache.recentVisualforce = nil
	cache.metadataAuthority = runtimeMetadataAuthorityArtifact
	cache.snapshotErr = nil
	cache.mu.Unlock()
	return nil
}

func sourceBackedRuntimeFiles(index typesys.Index) []string {
	seen := make(map[string]bool)
	files := make([]string, 0, len(index.Types)+len(index.Triggers))
	appendFile := func(file string) {
		if file == "" || seen[file] {
			return
		}
		seen[file] = true
		files = append(files, file)
	}
	for _, typ := range index.Types {
		if typ.HasSourceSnapshot() {
			appendFile(typ.File)
		}
	}
	for _, trigger := range index.Triggers {
		if trigger.HasSourceSnapshot() {
			appendFile(trigger.File)
		}
	}
	sort.Strings(files)
	return files
}

func (cache *sourceCache) prepareSourceGeneration(index typesys.Index, digests *typesys.SourceDigestSet) (runtimeSourceGeneration, error) {
	if cache == nil {
		return runtimeSourceGeneration{}, fmt.Errorf("source cache is nil")
	}
	files := sourceBackedRuntimeFiles(index)
	cache.mu.RLock()
	artifact := cache.metadataAuthority == runtimeMetadataAuthorityArtifact
	cache.mu.RUnlock()
	if artifact {
		generation := cache.sourceGeneration()
		for _, file := range files {
			if _, ok := generation.inputs[file]; !ok {
				return runtimeSourceGeneration{}, incompleteSourceSnapshotError("missing captured source " + file)
			}
		}
		return generation, nil
	}

	rawFiles := make(map[string]string, len(files))
	capturedFiles := make(map[string][sha256.Size]byte, len(files))
	for _, file := range files {
		data, err := os.ReadFile(file) // #nosec G304 -- indexed source path captured for one runtime invocation.
		if err != nil {
			if expected, ok := digestForFile(digests, file); ok {
				return runtimeSourceGeneration{}, sourceSnapshotMismatch(file, expected, nil, err)
			}
			return runtimeSourceGeneration{}, err
		}
		actual := sha256.Sum256(data)
		if expected, ok := digestForFile(digests, file); ok && expected != actual {
			return runtimeSourceGeneration{}, sourceSnapshotMismatch(file, expected, &actual, nil)
		}
		rawFiles[file] = string(data)
		capturedFiles[file] = actual
	}

	cache.requestDigests.expectSizes(rawFiles)
	cache.mu.Lock()
	cache.files = make(map[string]string)
	cache.rawFiles = rawFiles
	cache.capturedFiles = capturedFiles
	cache.snapshotErr = nil
	cache.mu.Unlock()
	return cache.sourceGeneration(), nil
}

func digestForFile(digests *typesys.SourceDigestSet, file string) ([sha256.Size]byte, bool) {
	if digests == nil {
		return [sha256.Size]byte{}, false
	}
	return digests.Digest(file)
}

func (cache *sourceCache) sourceGeneration() runtimeSourceGeneration {
	if cache == nil {
		return runtimeSourceGeneration{}
	}
	cache.mu.RLock()
	defer cache.mu.RUnlock()
	generation := runtimeSourceGeneration{inputs: make(map[string]runtimeSourceInput, len(cache.capturedFiles))}
	for file, digest := range cache.capturedFiles {
		raw, ok := cache.rawFiles[file]
		if !ok {
			continue
		}
		generation.inputs[file] = runtimeSourceInput{digest: digest, raw: raw}
	}
	return generation
}

func (cache *sourceCache) prepareMetadataGeneration(index typesys.Index) (runtimeMetadataGeneration, error) {
	if cache == nil {
		return runtimeMetadataGeneration{}, fmt.Errorf("source cache is nil")
	}
	cache.mu.RLock()
	artifact := cache.metadataAuthority == runtimeMetadataAuthorityArtifact
	cache.mu.RUnlock()
	if artifact {
		return cache.metadataGeneration(), nil
	}

	inputs := make(map[string]typesys.ApexMetadataInput)
	apiVersions := make(map[string]apexFileVersions)
	indexed := indexedAPIVersions(index)
	for _, file := range sourceBackedRuntimeFiles(index) {
		path := file + "-meta.xml"
		data, err := os.ReadFile(path) // #nosec G304 -- fixed companion of an indexed Apex source.
		if err != nil {
			if !os.IsNotExist(err) {
				return runtimeMetadataGeneration{}, &SourceSnapshotMismatchError{File: path, Cause: err}
			}
			inputs[path] = typesys.ApexMetadataInput{}
			apiVersions[file] = versionsFromSidecar("", indexed[file])
			continue
		}
		inputs[path] = typesys.CaptureApexMetadata(data)
		apiVersions[file] = versionsFromSidecar(inputs[path].SavedAPIVersion, indexed[file])
	}

	cache.mu.Lock()
	cache.capturedMetadata = inputs
	cache.recentVisualforce = nil
	cache.apiVersions = apiVersions
	cache.metadataAuthority = runtimeMetadataAuthorityLegacy
	cache.snapshotErr = nil
	cache.mu.Unlock()
	return cache.metadataGeneration(), nil
}

func (cache *sourceCache) metadataGeneration() runtimeMetadataGeneration {
	if cache == nil {
		return runtimeMetadataGeneration{}
	}
	cache.mu.RLock()
	defer cache.mu.RUnlock()
	generation := runtimeMetadataGeneration{
		authority:   cache.metadataAuthority,
		inputs:      make(map[string]typesys.ApexMetadataInput, len(cache.capturedMetadata)),
		apiVersions: make(map[string]apexFileVersions, len(cache.apiVersions)),
	}
	for path, input := range cache.capturedMetadata {
		generation.inputs[path] = input
	}
	for file, version := range cache.apiVersions {
		generation.apiVersions[file] = version
	}
	return generation
}

// publish routes one write of generation-derived state to a shared cache
// through the generation seal; see requestFileDigests.publish.
func (cache *sourceCache) publish(write func()) {
	if cache == nil {
		write()
		return
	}
	cache.requestDigests.publish(write)
}

// sealRequestSources decides a sealing request: see requestFileDigests.seal.
// A rejected request also drops what earlier requests cached for the same
// generation, which is no longer the one on disk. key may be empty when the
// request failed before it had one.
func sealRequestSources(sources *sourceCache, key runtimeCacheKey) error {
	if sources == nil {
		return nil
	}
	err := sources.requestDigests.seal()
	if err == nil {
		return nil
	}
	sources.mu.RLock()
	identities := append([]semanticcache.Identity(nil), sources.semanticResults...)
	private := sources.privateRuntime
	sources.mu.RUnlock()
	for _, identity := range identities {
		semanticResults.Evict(identity)
	}
	if !private && key != "" {
		evictSnapshotCaches(key)
	}
	return err
}

func (cache *sourceCache) rememberSemanticResult(identity semanticcache.Identity) {
	if cache == nil {
		return
	}
	cache.mu.Lock()
	cache.semanticResults = append(cache.semanticResults, identity)
	cache.mu.Unlock()
}

// validateCapturedSourceGeneration prevents an older BuildArtifacts snapshot
// from returning an in-memory or disk runtime after its source generation has
// changed on disk. It deliberately reads the current physical files while
// compilation itself continues to use the captured arena bytes.
func (cache *sourceCache) validateCapturedSourceGeneration() error {
	if cache != nil && cache.generationValidator != nil {
		return cache.generationValidator()
	}
	return cache.validateCapturedSourceGenerationRaw()
}

func (cache *sourceCache) validateCapturedSourceGenerationRaw() error {
	if cache == nil {
		return nil
	}
	cache.mu.RLock()
	files := make(map[string][sha256.Size]byte, len(cache.capturedFiles))
	for file, digest := range cache.capturedFiles {
		files[file] = digest
	}
	metadata := make(map[string]typesys.ApexMetadataInput, len(cache.capturedMetadata))
	for path, input := range cache.capturedMetadata {
		metadata[path] = input
	}
	recent := cache.recentVisualforce
	cache.mu.RUnlock()
	for file, expected := range files {
		actual, err := cache.requestDigests.current(file, expected)
		if err != nil {
			return cache.recordSnapshotMismatch(file, expected, nil, err)
		}
		if actual != expected {
			return cache.recordSnapshotMismatch(file, expected, &actual, nil)
		}
	}
	for path, expected := range metadata {
		if input, ok := recent[path]; ok && expected.Present && input.matches(path) {
			continue
		}
		if err := validateApexMetadataInput(path, expected, cache.requestDigests); err != nil {
			return err
		}
	}
	return cache.sourceSnapshotError()
}

func (cache *sourceCache) bindSourceDigestLookup(lookup func(string) ([sha256.Size]byte, bool)) {
	if cache == nil {
		return
	}
	cache.mu.Lock()
	cache.files = make(map[string]string)
	cache.rawFiles = make(map[string]string)
	cache.apiVersions = make(map[string]apexFileVersions)
	cache.capturedFiles = nil
	cache.capturedMetadata = nil
	cache.recentVisualforce = nil
	cache.metadataAuthority = ""
	cache.snapshotErr = nil
	cache.expectedDigests = nil
	cache.expectedDigestLookup = lookup
	cache.mu.Unlock()
}

func (cache *sourceCache) expectedDigest(file string) ([sha256.Size]byte, bool) {
	if cache == nil {
		return [sha256.Size]byte{}, false
	}
	cache.mu.RLock()
	digests := cache.expectedDigests
	lookup := cache.expectedDigestLookup
	cache.mu.RUnlock()
	if lookup != nil {
		return lookup(file)
	}
	if digests == nil {
		return [sha256.Size]byte{}, false
	}
	return digests.Digest(file)
}

func (cache *sourceCache) recordSnapshotMismatch(file string, expected [sha256.Size]byte, actual *[sha256.Size]byte, cause error) error {
	mismatch := &SourceSnapshotMismatchError{
		File:           file,
		ExpectedSHA256: hex.EncodeToString(expected[:]),
		Cause:          cause,
	}
	if actual != nil {
		mismatch.ActualSHA256 = hex.EncodeToString(actual[:])
	}
	cache.mu.Lock()
	if cache.snapshotErr == nil {
		cache.snapshotErr = mismatch
	}
	err := cache.snapshotErr
	cache.mu.Unlock()
	cache.requestDigests.reject(err)
	return err
}

func (cache *sourceCache) sourceSnapshotError() error {
	if cache == nil {
		return nil
	}
	cache.mu.RLock()
	defer cache.mu.RUnlock()
	return cache.snapshotErr
}

func (cache *sourceCache) retainedRawSource(file string) (string, bool) {
	if cache == nil {
		return "", false
	}
	cache.mu.RLock()
	defer cache.mu.RUnlock()
	source, ok := cache.rawFiles[file]
	return source, ok
}

func (cache *sourceCache) hasArtifactCapturedSource(file string) bool {
	if cache == nil {
		return false
	}
	cache.mu.RLock()
	_, ok := cache.capturedFiles[file]
	artifact := cache.metadataAuthority == runtimeMetadataAuthorityArtifact
	cache.mu.RUnlock()
	return artifact && ok
}

func (cache *sourceCache) bindMethodSource(method *vm.Method) {
	method.SourceUnit = cache.runtimeSourceUnit(method.File)
	method.SavedAPIVersion = cache.apexFileVersions(method.File).saved
}

func (cache *sourceCache) apexAPIVersion(file string) string {
	return cache.apexFileVersions(file).execution
}

func (cache *sourceCache) apexFileVersions(file string) apexFileVersions {
	if cache == nil {
		return versionsFromSidecar(apiVersionForApexFile(file), "")
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if version, ok := cache.apiVersions[file]; ok {
		return version
	}
	version := versionsFromSidecar(apiVersionForApexFile(file), "")
	if cache.apiVersions == nil {
		cache.apiVersions = make(map[string]apexFileVersions)
	}
	cache.apiVersions[file] = version
	return version
}

func (cache *sourceCache) read(file string) (string, error) {
	if cache == nil {
		return "", fmt.Errorf("source cache is nil")
	}
	cache.mu.RLock()
	remaps := append([]namespaceremap.Rule(nil), cache.fileRemaps[file]...)
	cache.mu.RUnlock()
	return cache.readWithRemaps(file, remaps)
}

func (cache *sourceCache) configureNamespaceRemaps(types []typesys.TypeSymbol, triggerSets ...[]typesys.TriggerSymbol) {
	if cache == nil {
		return
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	fileRemaps := make(map[string][]namespaceremap.Rule)
	for _, typ := range types {
		if !typ.HasSourceSnapshot() || typ.File == "" || len(typ.SourceNamespaceRemaps) == 0 {
			continue
		}
		fileRemaps[typ.File] = append([]namespaceremap.Rule(nil), typ.SourceNamespaceRemaps...)
	}
	for _, triggers := range triggerSets {
		for _, trigger := range triggers {
			if !trigger.HasSourceSnapshot() || trigger.File == "" || len(trigger.SourceNamespaceRemaps) == 0 {
				continue
			}
			fileRemaps[trigger.File] = append([]namespaceremap.Rule(nil), trigger.SourceNamespaceRemaps...)
		}
	}
	cache.fileRemaps = fileRemaps
}

func (cache *sourceCache) readWithRemaps(file string, remaps []namespaceremap.Rule) (string, error) {
	if cache == nil {
		return "", fmt.Errorf("source cache is nil")
	}
	key := sourceCacheKey(file, remaps)
	cache.mu.RLock()
	if source, ok := cache.files[key]; ok {
		cache.mu.RUnlock()
		return source, nil
	}
	rawSource, rawOK := cache.rawFiles[file]
	cache.mu.RUnlock()

	if !rawOK && cache.capturedSource != nil {
		rawSource, rawOK = cache.capturedSource(file)
		if !rawOK {
			return "", incompleteSourceSnapshotError("missing captured source " + file)
		}
	}
	if !rawOK {
		data, err := os.ReadFile(file) // #nosec G304 -- file is an indexed project source path bound to the loaded project snapshot.
		if err != nil {
			if expected, ok := cache.expectedDigest(file); ok {
				return "", cache.recordSnapshotMismatch(file, expected, nil, err)
			}
			return "", err
		}
		digest := sha256.Sum256(data)
		if expected, ok := cache.expectedDigest(file); ok && expected != digest {
			return "", cache.recordSnapshotMismatch(file, expected, &digest, nil)
		}
		rawSource = string(data)
	}
	source := rawSource
	if len(remaps) > 0 {
		source = namespaceremap.ApplySource(remaps, source)
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()
	if existing, ok := cache.files[key]; ok {
		return existing, nil
	}
	if cache.files == nil {
		cache.files = make(map[string]string)
	}
	if cache.rawFiles == nil {
		cache.rawFiles = make(map[string]string)
	}
	if _, ok := cache.rawFiles[file]; !ok {
		cache.rawFiles[file] = rawSource
	}
	cache.files[key] = source
	return source, nil
}

func sourceCacheKey(file string, remaps []namespaceremap.Rule) string {
	fingerprint := namespaceremap.Fingerprint(remaps)
	if fingerprint == "" {
		return file
	}
	return file + "\x00" + fingerprint
}

func passiveStandardRuntimeClasses(indexTypes []typesys.TypeSymbol, existing []vm.Class) []vm.Class {
	return (*runtimeBuildWork)(nil).passiveStandardRuntimeClasses(indexTypes, existing)
}

func (work *runtimeBuildWork) passiveStandardRuntimeClasses(indexTypes []typesys.TypeSymbol, existing []vm.Class) []vm.Class {
	templates := work.currentPassiveStandardRuntimeClassTemplates()
	return work.selectPassiveClasses(templates, indexTypes, existing, true)
}

// Count actual shadows before allocating the registration slice. Most project
// names do not shadow a template, and growing a slice of Class leaves large
// unused slots on the heap.
func (work *runtimeBuildWork) selectPassiveClasses(templates []passiveStandardRuntimeClassTemplate, indexTypes []typesys.TypeSymbol, existing []vm.Class, shared bool) []vm.Class {
	seen := make(map[string]bool, len(indexTypes)+len(existing))
	for _, typ := range indexTypes {
		work.check()
		seen[strings.ToLower(typeSymbolRuntimeName(typ))] = true
	}
	for _, class := range existing {
		seen[strings.ToLower(class.Name)] = true
	}
	count := len(templates)
	if len(seen) != 0 {
		for i := range templates {
			if seen[templates[i].key] {
				count--
			}
		}
	}
	if count == 0 {
		return nil
	}
	out := make([]vm.Class, 0, count)
	for _, template := range templates {
		work.check()
		if seen[template.key] {
			continue
		}
		class := template.class
		if shared && !template.lazy {
			// RegisterClass stamps eager declarations in place.
			class = clonePassiveRuntimeClass(class)
		}
		out = append(out, class)
	}
	return out
}

// passiveStandardRuntimeClassTemplate is one passive platform class built from
// the immutable standard symbol view. key is its lower-cased runtime name.
//
// A class with no static members is a lazy shell: it carries only its name,
// namespace and flags, and its fields, methods and constructors are built when
// a lookup first needs them. The shell and its build state are shared by every
// runtime that registers it. A class with static members keeps its full
// declaration, because a runtime writes static values into the class it owns.
type passiveStandardRuntimeClassTemplate struct {
	key   string
	class vm.Class
	lazy  bool
}

var passiveStandardRuntimeClassCache struct {
	templates typesys.PlatformViewCache[[]passiveStandardRuntimeClassTemplate]
	complete  typesys.PlatformViewCache[[]passiveStandardRuntimeClassTemplate]
	builds    int
}

// A restored runtime can start with fewer namespaces than the process that
// saved its classes. The complete template catalog includes their gated stubs too.
func passiveStandardRuntimeClassTemplates() []passiveStandardRuntimeClassTemplate {
	return passiveStandardRuntimeClassCache.complete.GetWithExcluded(func(view []typesys.TypeSymbol, excluded typesys.ExcludedPlatformTypes) []passiveStandardRuntimeClassTemplate {
		return buildPassiveStandardRuntimeClassTemplates(excluded.CompleteView(view))
	})
}

// New runtimes register only the current view and late-bind gated classes.
func currentPassiveStandardRuntimeClassTemplates() []passiveStandardRuntimeClassTemplate {
	return (*runtimeBuildWork)(nil).currentPassiveStandardRuntimeClassTemplates()
}

func (work *runtimeBuildWork) currentPassiveStandardRuntimeClassTemplates() []passiveStandardRuntimeClassTemplate {
	return passiveStandardRuntimeClassCache.templates.Get(func(view []typesys.TypeSymbol) []passiveStandardRuntimeClassTemplate {
		passiveStandardRuntimeClassCache.builds++
		return work.buildPassiveStandardRuntimeClassTemplates(view)
	})
}

func buildPassiveStandardRuntimeClassTemplates(view []typesys.TypeSymbol) []passiveStandardRuntimeClassTemplate {
	return (*runtimeBuildWork)(nil).buildPassiveStandardRuntimeClassTemplates(view)
}

func (work *runtimeBuildWork) buildPassiveStandardRuntimeClassTemplates(view []typesys.TypeSymbol) []passiveStandardRuntimeClassTemplate {
	seen := make(map[string]bool)
	set := vm.NewLazyClassSet(len(view))
	var out []passiveStandardRuntimeClassTemplate
	for i, typ := range view {
		work.check()
		if typ.Kind != apexast.DeclarationClass && typ.Kind != apexast.DeclarationInterface && typ.Kind != apexast.DeclarationEnum {
			continue
		}
		name := typeSymbolRuntimeName(typ)
		key := strings.ToLower(name)
		if name == "" || seen[key] || (typ.Kind != apexast.DeclarationEnum && !isPassiveStandardRuntimeType(name)) {
			continue
		}
		seen[key] = true
		if passiveLazyEligible(typ) {
			index := i
			if shell, ok := set.Add(passiveRuntimeClassHeader(typ, name), func() vm.Class {
				return passiveRuntimeClassFromTypeSymbol(view[index], name)
			}); ok {
				out = append(out, passiveStandardRuntimeClassTemplate{key: key, class: shell, lazy: true})
				continue
			}
		}
		out = append(out, passiveStandardRuntimeClassTemplate{key: key, class: passiveRuntimeClassFromTypeSymbol(typ, name)})
	}
	return out
}

// passiveLazyEligible reports whether a passive class can be registered as a
// lazy shell: it is a class or interface with no static field or property.
func passiveLazyEligible(typ typesys.TypeSymbol) bool {
	if typ.Kind != apexast.DeclarationClass && typ.Kind != apexast.DeclarationInterface {
		return false
	}
	for _, member := range typ.Members {
		switch member.Kind {
		case apexast.DeclarationField, apexast.DeclarationProperty:
			if hasModifier(member.Modifiers, "static") {
				return false
			}
		}
	}
	return true
}

// clonePassiveRuntimeClass copies every map and slice a passive class owns, so
// a registering VM can stamp its copy without touching the shared template.
func clonePassiveRuntimeClass(class vm.Class) vm.Class {
	out := class
	out.Interfaces = clonePassiveRuntimeStrings(class.Interfaces)
	out.Modifiers = clonePassiveRuntimeStrings(class.Modifiers)
	out.FieldOrder = clonePassiveRuntimeStrings(class.FieldOrder)
	out.StaticFieldOrder = clonePassiveRuntimeStrings(class.StaticFieldOrder)
	out.EnumValues = clonePassiveRuntimeStrings(class.EnumValues)
	out.Fields = clonePassiveRuntimeFields(class.Fields)
	out.StaticFields = clonePassiveRuntimeFields(class.StaticFields)
	if class.Methods != nil {
		out.Methods = make(map[string]vm.Method, len(class.Methods))
		for key, method := range class.Methods {
			out.Methods[key] = clonePassiveRuntimeMethod(method)
		}
	}
	out.Constructors = clonePassiveRuntimeMethods(class.Constructors)
	out.StaticInitializers = clonePassiveRuntimeMethods(class.StaticInitializers)
	out.InstanceInitializers = clonePassiveRuntimeMethods(class.InstanceInitializers)
	return out
}

func clonePassiveRuntimeFields(fields map[string]vm.Field) map[string]vm.Field {
	if fields == nil {
		return nil
	}
	out := make(map[string]vm.Field, len(fields))
	for name, field := range fields {
		field.Modifiers = clonePassiveRuntimeStrings(field.Modifiers)
		if field.Getter != nil {
			getter := clonePassiveRuntimeMethod(*field.Getter)
			field.Getter = &getter
		}
		if field.Setter != nil {
			setter := clonePassiveRuntimeMethod(*field.Setter)
			field.Setter = &setter
		}
		out[name] = field
	}
	return out
}

func clonePassiveRuntimeMethods(methods []vm.Method) []vm.Method {
	if methods == nil {
		return nil
	}
	out := make([]vm.Method, len(methods))
	for i, method := range methods {
		out[i] = clonePassiveRuntimeMethod(method)
	}
	return out
}

func clonePassiveRuntimeStrings(values []string) []string {
	if values == nil {
		return nil
	}
	return append([]string{}, values...)
}

func clonePassiveRuntimeMethod(method vm.Method) vm.Method {
	if method.Params != nil {
		method.Params = append([]vm.Param{}, method.Params...)
	}
	method.Modifiers = clonePassiveRuntimeStrings(method.Modifiers)
	return method
}

func isPassiveStandardRuntimeType(name string) bool {
	dot := strings.IndexByte(name, '.')
	if dot <= 0 {
		return false
	}
	switch strings.ToLower(name[:dot]) {
	case "schema", "apexpages", "messaging", "dom", "system", "database", "test",
		"userinfo", "site", "network", "search", "approval", "security", "eventbus",
		"restcontext", "restrequest", "restresponse":
		return false
	default:
		return true
	}
}

// passiveRuntimeClassHeader is a passive class's name, namespace and flags, with
// no members.
func passiveRuntimeClassHeader(typ typesys.TypeSymbol, name string) vm.Class {
	class := vm.Class{
		PlatformType: typ.File == "<standard-platform>",
		Name:         name,
		Namespace:    typ.Namespace,
		APIVersion:   typ.EffectiveAPIVersion,
		SuperClass:   typ.SuperClass,
		Interfaces:   append([]string(nil), typ.Interfaces...),
		Access:       "global",
		Modifiers:    append([]string(nil), typ.Modifiers...),
		IsAbstract:   hasModifier(typ.Modifiers, "abstract"),
		IsInterface:  typ.Kind == apexast.DeclarationInterface,
	}
	if typ.IsDataWeaveScriptResource() {
		class.Name = typ.Name
		class.Access = accessModifier(typ.Modifiers)
		class.Dependency = typ.Dependency
		class.Nested = true
	}
	return class
}

func passiveRuntimeClassFromTypeSymbol(typ typesys.TypeSymbol, name string) vm.Class {
	class := passiveRuntimeClassHeader(typ, name)
	class.Fields = make(map[string]vm.Field)
	class.StaticFields = make(map[string]vm.Field)
	class.Methods = make(map[string]vm.Method)
	for _, member := range typ.Members {
		switch member.Kind {
		case apexast.DeclarationField, apexast.DeclarationProperty:
			field := vm.Field{
				Name:      member.Name,
				Type:      member.Type,
				Static:    hasModifier(member.Modifiers, "static"),
				Access:    "global",
				Modifiers: append([]string(nil), member.Modifiers...),
				Property:  member.Kind == apexast.DeclarationProperty,
			}
			if field.Static && passiveEnumConstantField(typ, member) {
				field.Value = vm.Value{Kind: vm.ValueObject, Type: name, Text: member.Name}
				field.InitialValue = field.Value
				class.EnumValues = append(class.EnumValues, member.Name)
			} else {
				field.Value = vm.Null
				field.InitialValue = vm.Null
			}
			if field.Static {
				class.StaticFields[field.Name] = field
				class.StaticFieldOrder = append(class.StaticFieldOrder, field.Name)
			} else {
				class.Fields[field.Name] = field
				class.FieldOrder = append(class.FieldOrder, field.Name)
			}
		case apexast.DeclarationConstructor:
			constructor := passiveRuntimeConstructorFromMember(name, member, typ.EffectiveAPIVersion)
			if typ.IsDataWeaveScriptResource() {
				constructor.Access = class.Access
			}
			class.Constructors = append(class.Constructors, constructor)
		case apexast.DeclarationMethod:
			if passiveGeneratedRuntimeMethod(member) {
				method := passiveRuntimeMethodFromMember(name, member, typ.EffectiveAPIVersion)
				if typ.IsDataWeaveScriptResource() {
					method.Access = class.Access
				}
				class.Methods[methodShortName(method.Name)+methodParamKey(method.Params)] = method
			}
		}
	}
	return class
}

func passiveRuntimeConstructorFromMember(className string, member typesys.MemberSymbol, apiVersion string) vm.Method {
	params := make([]vm.Param, 0, len(member.Parameters))
	for _, param := range member.Parameters {
		params = append(params, vm.Param{Name: param.Name, Type: param.Type})
	}
	return vm.Method{
		Name:          className + ".<init>",
		ClassName:     className,
		ReturnType:    "void",
		Params:        params,
		IsConstructor: true,
		Access:        "global",
		APIVersion:    apiVersion,
	}
}

func passiveRuntimeMethodFromMember(className string, member typesys.MemberSymbol, apiVersion string) vm.Method {
	params := make([]vm.Param, 0, len(member.Parameters))
	for i, param := range member.Parameters {
		name := strings.TrimSpace(param.Name)
		if name == "" {
			name = "arg" + fmt.Sprint(i)
		}
		params = append(params, vm.Param{Name: name, Type: param.Type})
	}
	return vm.Method{
		Name:       className + "." + member.Name,
		ClassName:  className,
		ReturnType: member.Type,
		Params:     params,
		IsStatic:   hasModifier(member.Modifiers, "static"),
		Access:     "global",
		Modifiers:  passiveGeneratedMethodModifiers(member),
		APIVersion: apiVersion,
	}
}

func passiveGeneratedMethodModifiers(member typesys.MemberSymbol) []string {
	modifiers := []string{"passive-generated"}
	if hasModifier(member.Modifiers, "static") {
		modifiers = append(modifiers, "static")
	}
	return modifiers
}

func passiveGeneratedRuntimeMethod(member typesys.MemberSymbol) bool {
	if hasModifier(member.Modifiers, "static") || passiveFluentGeneratedMethod(member) {
		return true
	}
	switch strings.ToLower(member.Name) {
	case "clone", "equals", "hashcode", "ordinal", "tostring":
		return false
	default:
		return true
	}
}

func passiveFluentGeneratedMethod(member typesys.MemberSymbol) bool {
	if !strings.Contains(member.Type, ".") {
		return false
	}
	name := strings.ToLower(member.Name)
	if name == "build" {
		return true
	}
	if len(member.Parameters) == 0 {
		return false
	}
	return name != "clone" && name != "equals" && name != "hashcode" && name != "ordinal" &&
		name != "tostring" && !strings.HasPrefix(name, "get") && !strings.HasPrefix(name, "set") &&
		!strings.HasPrefix(name, "is")
}

func passiveEnumConstantField(typ typesys.TypeSymbol, _ typesys.MemberSymbol) bool {
	// The declaration kind is authoritative. Generated platform DTOs and test
	// helpers also expose ordinary uppercase Object fields (for example
	// Canvas.Test.KEY_*), so field spelling and the fallback Object type cannot
	// identify enum constants without misclassifying constructible classes.
	return typ.Kind == apexast.DeclarationEnum
}

func typeSymbolRuntimeName(typ typesys.TypeSymbol) string {
	if typ.Namespace == "" || (strings.Contains(typ.Name, ".") && !typ.IsDataWeaveScriptResource()) {
		return typ.Name
	}
	return typ.Namespace + "." + typ.Name
}

func projectMethodsByClass(methods map[string]vm.Method) map[string][]vm.Method {
	out := make(map[string][]vm.Method)
	for _, method := range methods {
		key := projectMethodOwnerKey(method.ClassName, method.File)
		out[key] = append(out[key], method)
	}
	return out
}

func projectMethodOwnerKey(className, file string) string {
	return strings.ToLower(strings.TrimSpace(className)) + "\x00" + filepath.Clean(file)
}

func knownTypeNames(types []typesys.TypeSymbol) map[string]bool {
	out := make(map[string]bool, len(types))
	for _, typ := range types {
		out[typ.Name] = true
	}
	return out
}

func qualifyNestedTypeNames(owner string, names []string, known map[string]bool) []string {
	out := make([]string, 0, len(names))
	for _, name := range names {
		out = append(out, qualifyNestedTypeName(owner, name, known))
	}
	return out
}

func qualifyNestedTypeNameInType(owner, name string, known map[string]bool) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return name
	}
	if strings.HasSuffix(name, "[]") {
		element := strings.TrimSpace(strings.TrimSuffix(name, "[]"))
		return qualifyNestedTypeNameInType(owner, element, known) + "[]"
	}
	if open := strings.IndexByte(name, '<'); open > 0 && strings.HasSuffix(name, ">") {
		base := strings.TrimSpace(name[:open])
		args := splitTypeArguments(name[open+1 : len(name)-1])
		for i, arg := range args {
			args[i] = qualifyNestedTypeNameInType(owner, arg, known)
		}
		return base + "<" + strings.Join(args, ",") + ">"
	}
	return qualifyNestedTypeName(owner, name, known)
}

func splitTypeArguments(args string) []string {
	var out []string
	start := 0
	depth := 0
	for i, ch := range args {
		switch ch {
		case '<':
			depth++
		case '>':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				out = append(out, strings.TrimSpace(args[start:i]))
				start = i + 1
			}
		}
	}
	out = append(out, strings.TrimSpace(args[start:]))
	return out
}

func qualifyNestedTypeName(owner, name string, known map[string]bool) string {
	if name == "" || known[name] || strings.Contains(name, ".") {
		return name
	}
	for {
		candidate := owner + "." + name
		if known[candidate] {
			return candidate
		}
		dot := strings.LastIndex(owner, ".")
		if dot < 0 {
			return name
		}
		owner = owner[:dot]
	}
}

func attachPropertyAccessors(field *vm.Field, className, file string, member typesys.MemberSymbol, source, apiVersion, savedAPIVersion string) {
	for _, accessor := range member.Accessors {
		if accessor.Kind == "get" {
			field.HasGetter = true
		}
		if accessor.Kind == "set" {
			field.HasSetter = true
		}
		if !accessor.HasBody {
			continue
		}
		method, err := compilePropertyAccessor(className, file, member, accessor, source, apiVersion)
		if err != nil {
			continue
		}
		method.SavedAPIVersion = savedAPIVersion
		switch accessor.Kind {
		case "get":
			field.Getter = &method
		case "set":
			field.Setter = &method
		}
	}
}

func projectMethodMapKey(method vm.Method) string {
	return method.Name + methodParamKey(method.Params) + "\x00" + filepath.Clean(method.File)
}

func compileWorkers(total int) int {
	if total < 64 {
		return 1
	}
	workers := runtime.GOMAXPROCS(0)
	if workers < 1 {
		return 1
	}
	if workers > total {
		workers = total
	}
	if workers > 8 {
		workers = 8
	}
	return workers
}

func unsupportedProjectMethod(className, methodName, returnType string, modifiers []string, file string, r diagnostic.Range, source string, cause error) (vm.Method, bool) {
	methodSource, err := extractMethodSource(source, r)
	if err != nil {
		return vm.Method{}, false
	}
	params, err := parseParams(methodSource)
	if err != nil {
		params = nil
	}
	return vm.Method{
		Name:            className + "." + methodName,
		ReturnType:      returnType,
		Params:          params,
		ClassName:       className,
		IsStatic:        hasModifier(modifiers, "static"),
		Access:          accessModifier(modifiers),
		Modifiers:       modifiers,
		File:            file,
		Line:            r.Start.Line,
		Column:          r.Start.Column,
		Unsupported:     cause.Error(),
		RuntimeLowering: isRuntimeLoweringError(cause),
	}, true
}

func isRuntimeLoweringError(err error) bool {
	var loweringErr *vm.RuntimeLoweringError
	return errors.As(err, &loweringErr)
}

func compileTestSetupMethods(index typesys.Index, caches ...*sourceCache) (map[string][]vm.Method, map[string]error, map[string][]ir.Program, map[string]error) {
	return compileTestSetupMethodsForClasses(index, nil, caches...)
}

func compileTestSetupMethodsForClasses(index typesys.Index, selectedClasses map[string]bool, caches ...*sourceCache) (map[string][]vm.Method, map[string]error, map[string][]ir.Program, map[string]error) {
	out := make(map[string][]vm.Method)
	errs := make(map[string]error)
	programs := make(map[string][]ir.Program)
	programErrs := make(map[string]error)
	sources := sourceCacheFor(caches)
	integrationFeature := integrationTestsEnabled(index)
	for _, typ := range index.Types {
		if !typ.HasSourceSnapshot() {
			continue
		}
		if typ.Dependency {
			continue
		}
		if typ.Kind != apexast.DeclarationClass {
			continue
		}
		if selectedClasses != nil && !selectedClasses[typ.Name] {
			continue
		}
		integration := isIntegrationTestClass(integrationFeature, typ)
		for _, member := range typ.Members {
			if member.Kind != apexast.DeclarationMethod || !isTestSetup(member.Modifiers, integration) {
				continue
			}
			source, err := sources.read(typ.File)
			if err != nil {
				errs[typ.Name] = err
				errs[setupSourceKey(typ.Name, typ.File)] = err
				continue
			}
			method, err := compileProjectMethod(typ.Name, member.Name, member.Type, member.Modifiers, typ.File, member.Range, member.BodyRange, source, sources.apexAPIVersion(typ.File))
			if err != nil {
				errs[typ.Name] = err
				errs[setupSourceKey(typ.Name, typ.File)] = err
				continue
			}
			method.IsStatic = true
			sources.bindMethodSource(&method)
			program, err := vm.CompileAnonymous(method.Name + "();")
			if err != nil {
				programErrs[typ.Name] = err
				programErrs[setupSourceKey(typ.Name, typ.File)] = err
				continue
			}
			out[typ.Name] = append(out[typ.Name], method)
			programs[typ.Name] = append(programs[typ.Name], program)
		}
	}
	return out, errs, programs, programErrs
}

// setupSourceKey keys a @TestSetup error by class and file, so two same-named
// test classes from different source units keep their own errors. The maps
// also keep the class-name key every other caller reads.
func setupSourceKey(className, file string) string {
	return className + "\x00" + filepath.Clean(file)
}

// compileTestMethods compiles test methods by the name path only. Runner paths
// use compileTestMethodsForIndex, which also lowers approved prefix statements.
func compileTestMethods(cases []TestCase, caches ...*sourceCache) (map[string]vm.Method, map[string]error) {
	return compileTestMethodsForIndex(nil, cases, caches...)
}

func compileTestMethodsForIndex(index *typesys.Index, cases []TestCase, caches ...*sourceCache) (map[string]vm.Method, map[string]error) {
	methods := make(map[string]vm.Method, len(cases))
	errs := make(map[string]error)
	sources := sourceCacheFor(caches)
	type compiled struct {
		source  string
		method  vm.Method
		err     error
		fileAt  int
		version string
	}
	results := make([]compiled, len(cases))
	var files []int // the first case of each file
	fileOf := make(map[string]int)
	for i, testCase := range cases {
		result := &results[i]
		if result.source, result.err = sources.read(testCase.File); result.err != nil {
			continue
		}
		result.version = sources.apexAPIVersion(testCase.File)
		at, ok := fileOf[testCase.File]
		if !ok {
			at = len(files)
			fileOf[testCase.File] = at
			files = append(files, i)
		}
		result.fileAt = at
	}
	modifiersOf := func(testCase TestCase) []string {
		if len(testCase.Modifiers) == 0 {
			return []string{"static"}
		}
		return testCase.Modifiers
	}
	runRuntimeBuildJobs(len(cases), nil, "compile_test", func(i int) {
		testCase, result := cases[i], &results[i]
		if result.err != nil {
			return
		}
		returnType := testCase.ReturnType
		if returnType == "" {
			returnType = "void"
		}
		// The body uses the source generation's execution API. The method
		// descriptor retains the indexed API for the caller's source context.
		result.method, result.err = compileProjectMethod(testCase.ClassName, testCase.MethodName, returnType, modifiersOf(testCase), testCase.File, testCase.Range, testCase.BodyRange, result.source, result.version)
	})
	lineBytes := make([]int, len(files))
	runRuntimeBuildJobs(len(files), nil, "test_lines", func(i int) {
		lineBytes[i] = apexcov.TestStatementLineBytes(cases[files[i]].File, results[files[i]].source)
	})
	for i, testCase := range cases {
		key := testCaseKey(testCase)
		if err := results[i].err; err != nil {
			errs[key] = err
			continue
		}
		method := results[i].method
		if testCase.APIVersion != "" {
			method.APIVersion = testCase.APIVersion
		}
		sources.bindMethodSource(&method)
		// The measured table describes @IsTest and testmethod declarations.
		// An empty table for either is still valid startup metadata.
		if size := lineBytes[results[i].fileAt]; size > 0 || !hasModifier(modifiersOf(testCase), "IntegrationTest") {
			method.SetTestStatementLineBytes(size)
		}
		method.SourceContextBound = testCase.SourceContextBound
		method.Namespace = testCase.Namespace
		method.SharingMode = testCase.SharingMode
		methods[key] = method
	}
	return methods, errs
}

// testCaseSymbols finds the declarations a discovered test case came from.
func testCaseSymbols(index typesys.Index, testCase TestCase) (typesys.TypeSymbol, typesys.MemberSymbol, bool) {
	if testCase.BodyRange == nil {
		return typesys.TypeSymbol{}, typesys.MemberSymbol{}, false
	}
	for _, typ := range index.Types {
		if typ.Name != testCase.ClassName || filepath.Clean(typ.File) != filepath.Clean(testCase.File) {
			continue
		}
		for _, member := range typ.Members {
			if member.Kind == apexast.DeclarationMethod && member.Name == testCase.MethodName && member.BodyRange != nil && member.BodyRange.Start.Offset == testCase.BodyRange.Start.Offset {
				return typ, member, true
			}
		}
	}
	return typesys.TypeSymbol{}, typesys.MemberSymbol{}, false
}

func compileTestInvokePrograms(cases []TestCase) (map[string]ir.Program, map[string]error) {
	programs := make(map[string]ir.Program, len(cases))
	errs := make(map[string]error)
	for _, testCase := range cases {
		key := testCaseKey(testCase)
		invocation := testCase.MethodName + "();"
		if len(testCase.TearDownMethods) > 0 {
			invocation = "try { " + invocation + " } finally { " + strings.Join(testCase.TearDownMethods, "(); ") + "(); }"
		}
		program, err := vm.CompileAnonymous(invocation)
		if err != nil {
			errs[key] = err
			continue
		}
		programs[key] = program
	}
	return programs, errs
}

func testCaseKey(testCase TestCase) string {
	return strings.Join([]string{
		testCase.ClassName,
		testCase.MethodName,
		filepath.Clean(testCase.File),
		strconv.Itoa(testCase.Range.Start.Offset),
		strconv.Itoa(testCase.Range.End.Offset),
	}, "\x00")
}

func testClassSharingMode(modifiers []string) string {
	for _, mode := range []string{"with sharing", "without sharing", "inherited sharing"} {
		if hasModifier(modifiers, mode) {
			return mode
		}
	}
	return ""
}

var standardApexTestOrgCache struct {
	mu    sync.Mutex
	built bool
	org   storage.OrgState
}

// eagerStandardSpread makes every test org start from the whole standard
// catalog instead of the source-backed lazy spread. The lazy spread must give
// the same answers; tests flip this to compare the two.
var eagerStandardSpread atomic.Bool

// lazyStandardApexTestOrg is the empty org of the source-backed lazy spread:
// catalog objects arrive on first reference with the definition the eager
// spread holds.
func lazyStandardApexTestOrg() storage.OrgState {
	org := storage.NewOrgState()
	org.OrgID = storage.DefaultOrgID
	org.EnableStandardSpreadSource()
	return org
}

// standardApexTestOrgForRun starts the org of a test run.
func standardApexTestOrgForRun() storage.OrgState {
	if eagerStandardSpread.Load() {
		return standardApexTestOrg()
	}
	return lazyStandardApexTestOrg()
}

func standardApexTestOrg() storage.OrgState {
	seed := func() storage.OrgState {
		standardApexTestOrgCache.mu.Lock()
		defer standardApexTestOrgCache.mu.Unlock()
		if !standardApexTestOrgCache.built {
			org := storage.NewOrgState()
			org.OrgID = storage.DefaultOrgID
			EnsureStandardObjectSpread(&org)
			standardApexTestOrgCache.org = org
			standardApexTestOrgCache.built = true
		}
		return standardApexTestOrgCache.org
	}()
	return seed.CloneRuntimeFrozenDefinition()
}

// releaseStandardSeedMemory drops the unshaped standard org and the decoded
// describe catalogs once a shaped seed exists. Both rebuild on demand, so a
// later caller that needs them pays the decode again and sees the same bytes.
// It does nothing unless the process opted in with
// storage.EnableStandardCatalogRelease.
func releaseStandardSeedMemory() {
	if !storage.StandardCatalogReleaseEnabled() {
		return
	}
	standardApexTestOrgCache.mu.Lock()
	standardApexTestOrgCache.built = false
	standardApexTestOrgCache.org = storage.OrgState{}
	standardApexTestOrgCache.mu.Unlock()
	storage.ReleaseStandardCatalogCaches()
	// Collect now so the freed catalog is gone before the VM tables build.
	runtime.GC()
}

// unshapedCatalogReleaseClaimed lets only the first opted-in unshaped build
// hold the periodic release and explicitly release the catalog when done.
var unshapedCatalogReleaseClaimed atomic.Bool

// beginUnshapedCatalogRelease claims the one-time release before acquiring a
// hold, so overlapping builds cannot keep periodic releases suspended after
// the owner finishes. The explicit release keeps the unshaped seed, whose
// frozen definitions are shared with the org. Later builds reuse the seed and
// decode catalog entries on demand.
func beginUnshapedCatalogRelease() (finish func()) {
	if !storage.StandardCatalogReleaseEnabled() || !unshapedCatalogReleaseClaimed.CompareAndSwap(false, true) {
		return nil
	}
	endHold := storage.HoldPeriodicStandardCatalogRelease()
	return func() {
		defer endHold()
		storage.ReleaseStandardCatalogCaches()
	}
}

// StandardOrgSeed returns a private runtime clone of the shared standard org.
// Callers must use storage's copy-on-write helpers when changing definitions.
func StandardOrgSeed() storage.OrgState {
	return standardApexTestOrg()
}

// EnsureStandardObjectSpread materializes the full standard schema catalog,
// the starting point of every `glade test` org. Network and NetworkMember wait
// for the Communities feature. Callers apply the project feature shape
// afterward, which removes any object the declared features turn off.
// `glade exec` uses it so anonymous Apex sees the same standard objects.
func EnsureStandardObjectSpread(org *storage.OrgState) {
	storage.EnsureStandardObjectSpread(org)
}

var shapedStandardApexTestOrgCache struct {
	mu  sync.Mutex
	key string
	org storage.OrgState
}

// Keep one immutable seed for the exact ordered feature inputs. Projects with
// schema overlays or a namespace cannot share this prefix of org construction.
// Callers receive private rows and copy-on-write definitions. Changing shapes
// replaces the sole cached seed rather than retaining one full standard org
// per project shape.
func shapedStandardApexTestOrg(features []string, domainURL string) storage.OrgState {
	key, _ := json.Marshal(struct {
		Features  []string
		DomainURL string
		Eager     bool
	}{features, domainURL, eagerStandardSpread.Load()})
	// The deferred unlock keeps a panic while building the seed from leaving
	// the cache locked for every later run.
	seed := func() storage.OrgState {
		shapedStandardApexTestOrgCache.mu.Lock()
		defer shapedStandardApexTestOrgCache.mu.Unlock()
		if shapedStandardApexTestOrgCache.key != string(key) {
			// The seed build ends with its own release, so a periodic
			// release part way through would only make the rest of the
			// build decode the catalog again.
			defer storage.HoldPeriodicStandardCatalogRelease()()
			org := standardApexTestOrgForRun()
			org.APIVersion = storage.DefaultRESTAPIVersion
			org.DomainURL = domainURL
			storage.ApplyProjectOrgShape(&org, features)
			shapedStandardApexTestOrgCache.key = string(key)
			shapedStandardApexTestOrgCache.org = org
			releaseStandardSeedMemory()
		}
		return shapedStandardApexTestOrgCache.org
	}()
	return seed.CloneRuntimeFrozenDefinition()
}

func orgFromIndex(index typesys.Index, caches ...*sourceCache) storage.OrgState {
	org := orgFromIndexLazy(index, caches...)
	// This host-facing API returns the complete schema a caller can enumerate.
	storage.MaterializeStandardObjectSpread(&org)
	return org
}

// orgFromIndexLazy is orgFromIndex for callers that fingerprint or compare the
// org and treat catalog objects the lazy spread has not installed as absent
// from both sides.
func orgFromIndexLazy(index typesys.Index, caches ...*sourceCache) storage.OrgState {
	org, _ := buildProjectOrg(index, false, caches...)
	// This host-facing API exposes mutable schema maps. Internal runtime
	// construction retains frozen definitions and detaches only its overlays.
	return org.Clone()
}

func orgFromIndexWithError(index typesys.Index, caches ...*sourceCache) (storage.OrgState, error) {
	return buildProjectOrg(index, true, caches...)
}

func buildProjectOrg(index typesys.Index, checked bool, caches ...*sourceCache) (storage.OrgState, error) {
	sources := sourceCacheFor(caches)
	sources.configureNamespaceRemaps(index.Types, index.Triggers)
	caches = []*sourceCache{sources}
	work := sources.build
	work.check()
	readMetadata := sources.readCapturedProjectMetadata
	if work != nil {
		readMetadata = func(path string) ([]byte, error) { work.check(); return sources.readCapturedProjectMetadata(path) }
	}
	// Runtime construction validates config before building or returning caches.
	// The legacy OrgFromIndex API has no error return; only a validated seed is
	// installed here, and empty remains unset until the VM resolves its fallback.
	sources.mu.RLock()
	var view *inputview.View
	if sources.capturedProject != nil {
		view = sources.capturedProject.Inputs()
	}
	features, shapePrepared := sources.projectOrgShapeFeatures, sources.projectMetadataPrepared
	sources.mu.RUnlock()
	domainURL, err := project.OrgDomainURLWithInputs(view, index.Project.Root)
	if err != nil {
		domainURL = ""
	}
	var shapeProject *project.Project
	if index.Project.Root != "" {
		// Prepared runtimes seed from the same shape captured in their key.
		// Direct org construction resolves the shape from its project snapshot.
		if p, err := sources.capturedProjectSnapshot(index.Project.Root); err == nil {
			shapeProject = &p
			if !shapePrepared {
				features = project.RuntimeOrgShapeFeatures(p)
			}
		} else if !shapePrepared {
			features = project.StandardFieldPolicyFeatures(project.Project{Root: index.Project.Root})
		}
	}
	shapedSeed := index.Project.Root != "" && index.Project.Namespace == "" && len(index.Objects) == 0
	var org storage.OrgState
	if shapedSeed && sources.privateRuntime {
		// The attempt is not committed yet. Keep its project-specific shape
		// private so a discarded build cannot publish a shared seed.
		seed := standardApexTestOrgForRun()
		seed.APIVersion = storage.DefaultRESTAPIVersion
		seed.DomainURL = domainURL
		storage.ApplyProjectOrgShape(&seed, features)
		org = seed.CloneRuntimeFrozenDefinition()
	} else if shapedSeed {
		org = shapedStandardApexTestOrg(features, domainURL)
	} else {
		org = standardApexTestOrgForRun()
		// The shaped route released the catalogs when its seed was built. This
		// route reads them while the project objects and shape apply, so it
		// releases once the org is complete, and only once per process.
		if finish := beginUnshapedCatalogRelease(); finish != nil {
			defer finish()
		}
	}
	org.APIVersion = storage.DefaultRESTAPIVersion
	org.Namespace = index.Project.Namespace
	org.SetSourceNamespaces(index.SourceNamespaces)
	org.Metadata.DeclaredPackages = index.AllDeclaredPackages()
	org.OrgID = storage.DefaultOrgID
	if org.DomainURL == "" {
		org.DomainURL = domainURL
	}
	work.check()
	registry := sobject.BuildDescribeRegistry(schemaFromIndex(index))
	for _, describe := range registry.Objects {
		work.check()
		definition := sobject.ToObjectDefinition(describe)
		ApplyScratchRecordTypeVisibility(shapeProject, features, &definition)
		object := storage.ProjectObjectState(org.WithDeclaredPrefixes(definition))
		name := object.Definition.APIName
		org.MarkExplicitSpreadObject(name)
		org.Objects[name] = object
	}
	permissionSetMetadataCache := make(map[string]permissionSetMetadataCacheEntry)
	if checked && shapeProject != nil {
		if err := validateProjectRecordTypeParents(*shapeProject, features); err != nil {
			return org, err
		}
		personAccountsEnabled := org.HasFeature("PersonAccounts") || slices.ContainsFunc(features, func(feature string) bool {
			name, _, _ := strings.Cut(feature, ":")
			return strings.EqualFold(strings.TrimSpace(name), "PersonAccounts")
		})
		if err := validateProjectPersonRecordTypes(&org, *shapeProject, index.Objects, personAccountsEnabled, readMetadata, permissionSetMetadataCache); err != nil {
			return org, err
		}
	}
	personLabels := personAccountRecordTypeLabels(org)
	personAccountObject, hadPersonAccountObject := org.Objects["PersonAccount"]
	// A fresh project's person-family metadata must be folded before standard
	// object preparation seeds RecordType rows with explicit family flags.
	foldPersonAccountObjectIntoAccount(&org)
	if index.Project.Root != "" {
		if p, err := sources.capturedProjectSnapshot(index.Project.Root); err == nil {
			applyProjectProfileRecordTypes(&org, p, readMetadata)
		}
	}
	for name := range registry.Objects {
		work.check()
		if storage.IsKnownStandardObject(name) {
			storage.EnsureStandardObject(&org, name)
		}
	}
	if index.Project.Root != "" && !shapedSeed {
		storage.ApplyProjectOrgShape(&org, features)
	}
	work.check()
	applyProjectReferencedStandardFields(&org, index, caches...)
	// Standard preparation and the org shape can replace the folded person
	// record types with the catalog placeholder. Fold the project declaration
	// again so its label and family survive.
	if hadPersonAccountObject {
		org.Objects["PersonAccount"] = personAccountObject
	}
	foldPersonAccountObjectIntoAccount(&org)
	work.check()
	applyApexClassRecords(&org, index, caches...)
	applyApexTriggerRecords(&org, index, caches...)
	if err := resource.ApplyProjectEventSubscribers(&org, index, func(path string) ([]byte, error) {
		body, err := sources.read(path)
		return []byte(body), err
	}); err != nil {
		return org, err
	}
	metadataRecords := append([]schema.CustomMetadataRecord(nil), index.CustomMetadataRecords...)
	for i := range metadataRecords {
		work.check()
		unit := sources.runtimeSourceUnit(metadataRecords[i].File)
		if strings.HasPrefix(unit, "sfdx:") {
			metadataRecords[i].SourceUnit = unit
		}
	}
	applyCustomMetadataRecordsBestEffort(&org, metadataRecords, index.DeclaredPackageNamespaces()...)
	var loadedProject *project.Project
	var emailErr, flowVersionErr error
	if index.Project.Root != "" {
		if p, err := sources.capturedProjectSnapshot(index.Project.Root); err == nil {
			loadedProject = &p
			if err := vm.LoadListViewMetadata(&org, p.ListViewFiles, readMetadata); err != nil {
				return org, err
			}
			declarations, err := automation.LoadFlowDeclarations(p.FlowFiles, readMetadata)
			if err != nil {
				return org, err
			}
			ApplyProjectNotificationTypeRecords(&org, p.Root, p.ReadFile)
			rejections, err := resource.ApplyProjectTolerant(&org, p, readMetadata)
			applyCustomApplicationRecords(&org, p, readMetadata)
			if err != nil {
				if len(project.EmailServiceMetadataFiles(p)) > 0 {
					return org, err
				}
				if err := resource.LoadFeatureParameterMetadata(&org, resource.FeatureParameterMetadataFiles(p), readMetadata); err != nil {
					return org, err
				}
			}
			if len(rejections) > 0 {
				// The rows are seeded without the rejected services. Callers that
				// build a runtime keep going; callers that model a metadata deploy
				// see the native rejection.
				emailErr = &emailServiceRejectionError{Rejections: rejections}
			}
			if automationIndex, err := automation.LoadProject(p, readMetadata); err == nil {
				flowVersionErr = automationIndex.FlowMetadataVersionError()
				automation.ApplyToOrg(&org, automationIndex)
			}
			// Bind discovery to the captured metadata generation, including when
			// unrelated executable automation cannot be loaded.
			org.Metadata.FlowDeclarations = declarations
			applyProjectReferencedRecordTypes(&org, p, personLabels, caches...)
			applyManagedDependencyReferencedRecordTypes(&org, p, personLabels, caches...)
			applyProjectDataRelationshipReferences(&org, p)
		}
	}
	work.check()
	storage.EnsureDeterministicPlatformData(&org)
	if len(features) > 0 {
		storage.ApplyProjectOrgShape(&org, features)
	}
	if loadedProject != nil {
		_ = resource.ApplyProjectRoles(&org, *loadedProject)
		_ = resource.ApplyProjectGroups(&org, *loadedProject)
		_ = resource.ApplyProjectQueues(&org, *loadedProject)
		_ = resource.ApplyProjectOwnerSharingRules(&org, *loadedProject)
		if err := applyProjectProfileMetadata(&org, *loadedProject, permissionSetMetadataCache, readMetadata); err != nil {
			return org, err
		}
		if err := resource.ApplyProjectNetworks(&org, *loadedProject, readMetadata); err != nil {
			return org, err
		}
		applyProjectPermissionSetRecords(&org, *loadedProject, permissionSetMetadataCache, readMetadata)
		applyManagedDependencyPermissionSetRecords(&org, *loadedProject, permissionSetMetadataCache, readMetadata)
		work.check()
		storage.EnsureDeterministicPlatformData(&org)
		applyProjectAdminSecurityDefaults(&org, index.Objects, loadedProject.ProfileFiles)
		applyProjectPermissionSetGroupRecords(&org, *loadedProject, readMetadata)
		if err := applyProjectPermissionSetGroupComponents(&org, *loadedProject, readMetadata); err != nil {
			return org, err
		}
		applyProjectPermissionSetGroupGrants(&org)
		if err := resource.ApplyProjectSites(&org, *loadedProject, readMetadata); err != nil {
			return org, err
		}
	}
	work.check()
	applyReferencedSyntheticFieldSets(&org, index, caches...)
	normalizeOrgKeyPrefixes(&org)
	applyApexTypeImplementorRecords(&org, index)
	if flowVersionErr != nil {
		return org, flowVersionErr
	}
	return org, emailErr
}

// emailServiceRejectionError reports email-service files a metadata deploy
// rejects. The returned org is complete except for those services, so runtime
// construction continues and deploy-modelling callers still see the rejection.
type emailServiceRejectionError struct {
	Rejections []project.EmailServiceRejection
}

func (e *emailServiceRejectionError) Error() string {
	messages := make([]string, 0, len(e.Rejections))
	for _, rejection := range e.Rejections {
		messages = append(messages, rejection.Message)
	}
	return strings.Join(messages, "; ")
}

func isEmailServiceRejection(err error) bool {
	var rejection *emailServiceRejectionError
	return errors.As(err, &rejection)
}

func applyCustomMetadataRecordsBestEffort(org *storage.OrgState, records []schema.CustomMetadataRecord, declaredNamespaces ...string) {
	if org == nil || len(records) == 0 {
		return
	}
	pending := slices.Clone(records)
	for len(pending) > 0 {
		err := storage.ApplyCustomMetadataRecords(org, pending, declaredNamespaces...)
		if err == nil {
			return
		}
		var rejected storage.CustomMetadataRecordError
		if !errors.As(err, &rejected) {
			return
		}
		// Retry all survivors together so reciprocal references can resolve.
		pending = slices.Delete(pending, rejected.Index, rejected.Index+1)
	}
}

func foldPersonAccountObjectIntoAccount(org *storage.OrgState) {
	if org == nil {
		return
	}
	personAccount, ok := org.Objects["PersonAccount"]
	if !ok {
		return
	}
	account, ok := org.Objects["Account"]
	if !ok {
		storage.DeleteObject(org, "PersonAccount")
		return
	}
	account.Definition = account.Definition.Clone()
	storage.EnsureStandardObjectFieldsForFeatures(&account.Definition, []string{"PersonAccounts"})
	for _, recordType := range personAccount.Definition.RecordTypes {
		// The captured label collisions contain no installed namespace. Retain
		// the original matcher whenever qualified identities are involved.
		qualified := stripRecordTypeNamespaceToken(recordType.DeveloperName) != strings.TrimSpace(recordType.DeveloperName)
		qualified = qualified || hasQualifiedRecordTypes(account.Definition.RecordTypes)
		exists := false
		if qualified {
			exists = profileRecordTypeExists(account.Definition.RecordTypes, recordType.DeveloperName)
		} else {
			for _, existing := range account.Definition.RecordTypes {
				if strings.EqualFold(existing.DeveloperName, recordType.DeveloperName) {
					exists = true
					break
				}
			}
		}
		if exists {
			// Preserve the original behavior for duplicate exact identities.
			for i := range account.Definition.RecordTypes {
				if strings.EqualFold(account.Definition.RecordTypes[i].DeveloperName, recordType.DeveloperName) {
					// The feature overlay seeds a generic PersonAccount placeholder.
					// A project declaration of that identity supplies its actual label;
					// retaining the placeholder label can create a second inferred type.
					if !qualified && strings.EqualFold(recordType.DeveloperName, "PersonAccount") &&
						strings.EqualFold(account.Definition.RecordTypes[i].Name, "Person Account") &&
						personAccountLabelUsedByRequiredLookup(org, recordType.Name) {
						account.Definition.RecordTypes[i].Name = recordType.Name
					}
					account.Definition.RecordTypes[i].PersonAccount = true
				}
			}
			continue
		}
		recordType.PersonAccount = true
		account.Definition.RecordTypes = append(account.Definition.RecordTypes, recordType)
	}
	org.Objects["Account"] = account
	if recordTypes, ok := org.Objects["RecordType"]; ok {
		for id, record := range recordTypes.Records {
			if strings.EqualFold(record.Fields["SobjectType"].String, "PersonAccount") {
				recordTypes.DeleteRecord(id)
			}
		}
		org.Objects["RecordType"] = recordTypes
	}
	storage.DeleteObject(org, "PersonAccount")
}

// This compatibility case restores the previous lookup result only for the
// unqualified generic placeholder with a single required label criterion.
func personAccountLabelUsedByRequiredLookup(org *storage.OrgState, label string) bool {
	if strings.TrimSpace(label) == "" {
		return false
	}
	for _, object := range org.Objects {
		for _, field := range object.Definition.Fields {
			filter := field.FilteredLookupInfo
			if field.Type != storage.FieldReference || len(field.ReferenceTo) != 1 ||
				!strings.EqualFold(field.ReferenceTo[0], "Account") || !filter.Active || filter.OptionalFilter ||
				strings.TrimSpace(filter.BooleanFilter) != "" || len(filter.FilterItems) != 1 {
				continue
			}
			item := filter.FilterItems[0]
			if strings.EqualFold(item.Field, "Account.RecordTypeId") && strings.EqualFold(item.Operation, "equals") &&
				item.ValueField == "" && item.Value == label {
				return true
			}
		}
	}
	return false
}

var apexSchemaSObjectTypeFieldReferencePattern = regexp.MustCompile(`(?i:\bSchema\.SObjectType\.)([A-Za-z_][A-Za-z0-9_]*)(?i:\.fields\.)([A-Za-z][A-Za-z0-9_]*)\b`)
var apexSObjectTypeFieldReferencePattern = regexp.MustCompile(`\b([A-Za-z_][A-Za-z0-9_]*)(?i:\.SObjectType\.fields\.)([A-Za-z][A-Za-z0-9_]*)\b`)
var apexSObjectLiteralPattern = regexp.MustCompile(`(?s)\b([A-Za-z_][A-Za-z0-9_]*)\s*\((.*?)\)`)
var apexNewSObjectLiteralPattern = regexp.MustCompile(`(?s)\bnew\s+([A-Za-z_][A-Za-z0-9_]*)\s*\((.*?)\)`)
var apexNamedArgumentPattern = regexp.MustCompile(`\b([A-Za-z][A-Za-z0-9_]*)\s*=`)
var apexNamedArgumentSObjectIDPattern = regexp.MustCompile(`\b([A-Za-z][A-Za-z0-9_]*)\s*=\s*([A-Za-z_][A-Za-z0-9_]*)\s*\.\s*(?i:Id)\b`)
var apexTypedVariablePattern = regexp.MustCompile(`(?i)\b(?:(?:public|private|protected|global|static|final|transient|testvisible|with|without|inherited|sharing)\s+)*([A-Za-z_][A-Za-z0-9_]*(?:__[A-Za-z0-9_]+)?)\s+([A-Za-z_][A-Za-z0-9_]*)\b`)
var apexInlineQueryStartPattern = regexp.MustCompile(`(?i)\[\s*(?:SELECT|FIND)\b`)
var apexVariableFieldReferencePattern = regexp.MustCompile(`\b([A-Za-z_][A-Za-z0-9_]*)\.([A-Za-z][A-Za-z0-9_]*)\b`)
var apexVariableFieldBooleanRightLiteralPattern = regexp.MustCompile(`\b([A-Za-z_][A-Za-z0-9_]*)\.([A-Za-z][A-Za-z0-9_]*)\s*(?:==|!=|=)\s*(?i:\btrue\b|\bfalse\b)`)
var apexVariableFieldBooleanLeftLiteralPattern = regexp.MustCompile(`(?i:\btrue\b|\bfalse\b)\s*(?:==|!=)\s*([A-Za-z_][A-Za-z0-9_]*)\.([A-Za-z][A-Za-z0-9_]*)\b`)
var apexVariableFieldBooleanNegationPattern = regexp.MustCompile(`!\s*([A-Za-z_][A-Za-z0-9_]*)\.([A-Za-z][A-Za-z0-9_]*)\b`)
var apexVariableFieldNumericRightLiteralPattern = regexp.MustCompile(`\b([A-Za-z_][A-Za-z0-9_]*)\.([A-Za-z][A-Za-z0-9_]*)\s*(?:==|!=|<=|>=|<|>|=)\s*-?(?:\d+(?:\.\d+)?|\.\d+)\b`)
var apexVariableFieldNumericLeftLiteralPattern = regexp.MustCompile(`\b-?(?:\d+(?:\.\d+)?|\.\d+)\s*(?:==|!=|<=|>=|<|>)\s*([A-Za-z_][A-Za-z0-9_]*)\.([A-Za-z][A-Za-z0-9_]*)\b`)
var apexCustomSettingGetAllPattern = regexp.MustCompile(`\b([A-Za-z_][A-Za-z0-9_]*(?:__[A-Za-z0-9_]+)?)\s*\.\s*(?i:getAll)\s*\(`)
var apexExplicitParentChildRelationshipFromPattern = regexp.MustCompile(`(?i:\bFROM\s+)([A-Za-z_][A-Za-z0-9_]*)\s*\.\s*([A-Za-z_][A-Za-z0-9_]*__r)\b`)

// apexNamedArgumentStartsArgument reports whether the name matched at
// body[start:end] is a constructor named argument: it opens an argument of
// the literal (nothing before it but the opening parenthesis or a top-level
// comma) and is followed by a single "=" that starts at nameEnd or later. A name inside an argument value,
// such as the operand of "key == x" in a ternary condition, is not one.
func apexNamedArgumentStartsArgument(body string, start, nameEnd int) bool {
	assign := nameEnd
	for assign < len(body) && (body[assign] == ' ' || body[assign] == '\t' || body[assign] == '\r' || body[assign] == '\n') {
		assign++
	}
	if assign+1 < len(body) && body[assign+1] == '=' {
		return false
	}
	depth := 0
	argumentStart := 0
	for i := 0; i < start; i++ {
		switch body[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case ',':
			if depth == 0 {
				argumentStart = i + 1
			}
		}
	}
	return depth == 0 && strings.TrimSpace(body[argumentStart:start]) == ""
}

type projectChildRelationshipSourceReference struct {
	ParentObject      string
	ChildObject       string
	ChildRelationship string
}

var projectReferencedStandardFieldCache sync.Map

type projectReferencedStandardFieldSet struct {
	CustomObjects map[string]struct{}
	Fields        map[string]map[string]storage.Field
}

func apexReferenceScanSource(source string) string {
	out := []byte(source)
	mask := func(start, end int) {
		if start < 0 {
			start = 0
		}
		if end > len(out) {
			end = len(out)
		}
		for i := start; i < end; i++ {
			if out[i] != '\n' && out[i] != '\r' {
				out[i] = ' '
			}
		}
	}
	for i := 0; i < len(out); {
		switch {
		case i+1 < len(out) && out[i] == '/' && out[i+1] == '/':
			start := i
			i += 2
			for i < len(out) && out[i] != '\n' && out[i] != '\r' {
				i++
			}
			mask(start, i)
		case i+1 < len(out) && out[i] == '/' && out[i+1] == '*':
			start := i
			i += 2
			for i+1 < len(out) && !(out[i] == '*' && out[i+1] == '/') {
				i++
			}
			if i+1 < len(out) {
				i += 2
			}
			mask(start, i)
		case out[i] == '\'':
			start := i
			i++
			for i < len(out) {
				if out[i] == '\'' {
					if i+1 < len(out) && out[i+1] == '\'' {
						i += 2
						continue
					}
					i++
					break
				}
				if out[i] == '\\' && i+1 < len(out) {
					i += 2
					continue
				}
				i++
			}
			mask(start, i)
		default:
			i++
		}
	}
	return string(out)
}

func recordProjectReferencedSObjectLiteralFields(org *storage.OrgState, inferred map[string]map[string]storage.Field, childRelationshipLookup *childRelationshipLookup, scanSource string, pattern *regexp.Regexp) {
	for _, match := range pattern.FindAllStringSubmatchIndex(scanSource, -1) {
		if len(match) != 6 {
			continue
		}
		objectName := scanSource[match[2]:match[3]]
		if _, ok := org.Objects[objectName]; !ok {
			continue
		}
		body := scanSource[match[4]:match[5]]
		for _, argMatch := range apexNamedArgumentPattern.FindAllStringSubmatchIndex(body, -1) {
			if len(argMatch) != 4 {
				continue
			}
			if !apexNamedArgumentStartsArgument(body, argMatch[0], argMatch[3]) {
				continue
			}
			fieldName := body[argMatch[2]:argMatch[3]]
			recordProjectReferencedStandardField(org, inferred, childRelationshipLookup, objectName, fieldName)
		}
	}
}

func recordProjectReferencedSObjectLiteralLookupFields(org *storage.OrgState, inferred map[string]map[string]storage.Field, childRelationshipLookup *childRelationshipLookup, scanSource string, pattern *regexp.Regexp, varTypes map[string]string) {
	for _, match := range pattern.FindAllStringSubmatchIndex(scanSource, -1) {
		if len(match) != 6 {
			continue
		}
		objectName := scanSource[match[2]:match[3]]
		if _, ok := org.Objects[objectName]; !ok {
			continue
		}
		body := scanSource[match[4]:match[5]]
		for _, argMatch := range apexNamedArgumentSObjectIDPattern.FindAllStringSubmatchIndex(body, -1) {
			if len(argMatch) != 6 || !apexNamedArgumentStartsArgument(body, argMatch[0], argMatch[3]) {
				continue
			}
			parentObjectName, ok := varTypes[body[argMatch[4]:argMatch[5]]]
			if !ok {
				continue
			}
			recordProjectReferencedLookupFieldWithChildRelationship(org, inferred, childRelationshipLookup, objectName, body[argMatch[2]:argMatch[3]], parentObjectName, "")
		}
	}
}

func projectChildRelationshipSourceReferences(source string) []projectChildRelationshipSourceReference {
	var refs []projectChildRelationshipSourceReference
	for _, match := range explicitParentRelationshipMatches(source) {
		if len(match) != 6 {
			continue
		}
		parentObject := source[match[2]:match[3]]
		childRelationship := source[match[4]:match[5]]
		childObject := dataRelationshipLookupFieldName(childRelationship)
		if childObject == "" {
			continue
		}
		refs = append(refs, projectChildRelationshipSourceReference{
			ParentObject:      parentObject,
			ChildObject:       childObject,
			ChildRelationship: childRelationship,
		})
	}
	return refs
}

func applyProjectReferencedSourceChildRelationships(org *storage.OrgState, inferred map[string]map[string]storage.Field, refs map[string]projectChildRelationshipSourceReference, childRelationshipLookup *childRelationshipLookup) {
	for _, ref := range refs {
		canonicalChild, ok := storage.ResolveObjectName(*org, ref.ChildObject)
		if !ok {
			continue
		}
		canonicalParent, ok := storage.ResolveObjectName(*org, ref.ParentObject)
		if !ok {
			continue
		}
		if projectReferencedNameIsChildRelationship(*org, canonicalParent, ref.ChildRelationship, childRelationshipLookup) {
			continue
		}
		fieldName, ok := projectReferencedChildLookupFieldCandidate(inferred[canonicalChild], ref.ChildRelationship, canonicalParent)
		if !ok {
			continue
		}
		recordProjectReferencedLookupFieldWithChildRelationship(org, inferred, childRelationshipLookup, canonicalChild, fieldName, canonicalParent, ref.ChildRelationship)
	}
}

func projectReferencedChildLookupFieldCandidate(fields map[string]storage.Field, childRelationship, parentObject string) (string, bool) {
	parentBase := relationshipFieldBase(parentObject)
	if parentBase == "" {
		return "", false
	}
	prefix := relationshipNamespacePrefix(childRelationship)
	for fieldName := range fields {
		if projectReferencedFieldMatchesParentObject(fieldName, prefix, parentBase) {
			return fieldName, true
		}
	}
	return "", false
}

func projectReferencedFieldMatchesParentObject(fieldName, prefix, parentBase string) bool {
	candidate := parentBase + "__c"
	if strings.EqualFold(fieldName, candidate) {
		return true
	}
	if prefix != "" && strings.EqualFold(fieldName, prefix+candidate) {
		return true
	}
	return false
}

func relationshipNamespacePrefix(name string) string {
	if first := strings.Index(name, "__"); first > 0 {
		return name[:first+2]
	}
	return ""
}

func relationshipFieldBase(objectName string) string {
	name := strings.TrimSpace(objectName)
	if name == "" {
		return ""
	}
	if hasSuffixFold(name, "__c") || hasSuffixFold(name, "__mdt") || hasSuffixFold(name, "__e") {
		name = strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(name, "__c"), "__mdt"), "__e")
		if second := strings.Index(name, "__"); second > 0 {
			name = name[second+2:]
		}
	}
	return name
}

func apexMemberReferenceIsCall(source string, end int) bool {
	for end < len(source) {
		switch source[end] {
		case ' ', '\t', '\r', '\n':
			end++
			continue
		case '(':
			return true
		default:
			return false
		}
	}
	return false
}

func recordProjectReferencedStandardField(org *storage.OrgState, inferred map[string]map[string]storage.Field, childRelationshipLookup *childRelationshipLookup, objectName, fieldName string) {
	if strings.EqualFold(fieldName, "SObjectType") || strings.EqualFold(fieldName, "Fields") {
		return
	}
	if _, ok := org.Objects[objectName]; !ok && isCustomDataObjectKey(objectName) {
		ensurePermissionReferencedObject(org, objectName)
	}
	state, ok := org.Objects[objectName]
	if !ok {
		return
	}
	if _, ok := storage.ResolveFieldName(state.Definition, org.Namespace, fieldName); ok {
		return
	}
	if parentRelationshipKnown(state.Definition, fieldName) {
		return
	}
	if projectReferencedNameIsChildRelationship(*org, objectName, fieldName, childRelationshipLookup) {
		return
	}
	if inferred[objectName] == nil {
		inferred[objectName] = make(map[string]storage.Field)
	}
	if _, _, ok := projectReferencedInferredField(inferred[objectName], fieldName); ok {
		return
	}
	inferred[objectName][fieldName] = inferredReferencedField(fieldName)
}

func recordProjectReferencedBooleanField(org *storage.OrgState, inferred map[string]map[string]storage.Field, childRelationshipLookup *childRelationshipLookup, objectName, fieldName string) {
	recordProjectReferencedStandardField(org, inferred, childRelationshipLookup, objectName, fieldName)
}

func recordProjectReferencedNumericField(org *storage.OrgState, inferred map[string]map[string]storage.Field, childRelationshipLookup *childRelationshipLookup, objectName, fieldName string) {
	recordProjectReferencedStandardField(org, inferred, childRelationshipLookup, objectName, fieldName)
}

func recordProjectReferencedListCustomSetting(org *storage.OrgState, objectName string) {
	if org == nil || !hasSuffixFold(objectName, "__c") {
		return
	}
	ensurePermissionReferencedObject(org, objectName)
	canonicalObject, ok := storage.ResolveObjectName(*org, objectName)
	if !ok {
		return
	}
	state := org.Objects[canonicalObject]
	state.Definition = state.Definition.Clone()
	if state.Definition.Metadata == nil {
		state.Definition.Metadata = make(map[string]string)
	}
	if state.Definition.Metadata["kind"] == "" {
		state.Definition.Metadata["kind"] = "customSetting"
	}
	if state.Definition.Metadata["kind"] != "customSetting" {
		return
	}
	if state.Definition.Metadata["customSettingsType"] == "" {
		state.Definition.Metadata["customSettingsType"] = "List"
	}
	if state.Definition.Fields == nil {
		state.Definition.Fields = make(map[string]storage.Field)
	}
	if _, ok := storage.ResolveFieldName(state.Definition, org.Namespace, "Name"); !ok {
		state.Definition.Fields["Name"] = storage.Field{APIName: "Name", Label: "Name", Type: storage.FieldString, DisplayType: "STRING"}
	}
	org.Objects[canonicalObject] = state
}

func recordProjectReferencedLookupField(org *storage.OrgState, inferred map[string]map[string]storage.Field, childRelationshipLookup *childRelationshipLookup, objectName, fieldName, parentObjectName string) {
	recordProjectReferencedLookupFieldWithChildRelationship(org, inferred, childRelationshipLookup, objectName, fieldName, parentObjectName, "")
}

func recordProjectReferencedLookupFieldWithChildRelationship(org *storage.OrgState, inferred map[string]map[string]storage.Field, childRelationshipLookup *childRelationshipLookup, objectName, fieldName, parentObjectName, childRelationshipName string) {
	if strings.EqualFold(fieldName, "SObjectType") || strings.EqualFold(fieldName, "Fields") {
		return
	}
	canonicalParentObject, ok := storage.ResolveObjectName(*org, parentObjectName)
	if !ok {
		return
	}
	state, ok := org.Objects[objectName]
	if !ok {
		return
	}
	if _, ok := storage.ResolveFieldName(state.Definition, org.Namespace, fieldName); ok {
		return
	}
	if projectReferencedNameIsChildRelationship(*org, objectName, fieldName, childRelationshipLookup) {
		return
	}
	field := storage.Field{
		APIName:     fieldName,
		Label:       fieldName,
		Type:        storage.FieldReference,
		DisplayType: string(storage.FieldReference),
		ReferenceTo: []string{canonicalParentObject},
	}
	field.RelationshipName = storage.ParentRelationshipName(field)
	field.ChildRelationshipName = childRelationshipName
	if field.RelationshipName == "" || parentRelationshipKnown(state.Definition, field.RelationshipName) {
		return
	}
	if inferred[objectName] == nil {
		inferred[objectName] = make(map[string]storage.Field)
	}
	if existingName, existing, ok := projectReferencedInferredField(inferred[objectName], fieldName); ok {
		if existing.Type == storage.FieldReference {
			if childRelationshipName != "" && existing.ChildRelationshipName == "" {
				existing.ChildRelationshipName = childRelationshipName
				if existing.RelationshipName == "" {
					existing.RelationshipName = storage.ParentRelationshipName(existing)
				}
				if len(existing.ReferenceTo) == 0 {
					existing.ReferenceTo = []string{canonicalParentObject}
				}
				inferred[objectName][existingName] = existing
			}
			return
		}
		delete(inferred[objectName], existingName)
	}
	inferred[objectName][fieldName] = field
}

func projectReferencedInferredField(fields map[string]storage.Field, fieldName string) (string, storage.Field, bool) {
	for existingName, field := range fields {
		if strings.EqualFold(existingName, fieldName) {
			return existingName, field, true
		}
	}
	return "", storage.Field{}, false
}

func parentRelationshipKnown(definition storage.ObjectDefinition, name string) bool {
	for _, relation := range definition.Relations {
		if strings.EqualFold(relation.ParentRelationship, name) {
			return true
		}
	}
	return false
}

func applyReferencedStandardFieldSet(org *storage.OrgState, fields map[string]map[string]storage.Field, childRelationshipLookup *childRelationshipLookup) {
	for objectName, objectFields := range fields {
		state, ok := org.Objects[objectName]
		if !ok {
			continue
		}
		if state.Definition.Fields == nil {
			state.Definition.Fields = make(map[string]storage.Field)
		}
		detached := false
		// Relations is ordered, so add fields by name rather than map order.
		fieldNames := make([]string, 0, len(objectFields))
		for fieldName := range objectFields {
			fieldNames = append(fieldNames, fieldName)
		}
		sort.Strings(fieldNames)
		for _, fieldName := range fieldNames {
			// A source reference cannot supply a packaged field absent from a
			// complete project snapshot.
			if state.Definition.CompleteFieldSnapshot && storage.IsNamespacedCustomFieldName(fieldName) {
				continue
			}
			field := objectFields[fieldName]
			if _, ok := storage.ResolveQueryFieldName(org, state.Definition, fieldName); ok {
				continue
			}
			// The VM supplies Account.Tier. Only code saved before API 50.0
			// asks whether the source names it.
			if storage.StandardAccountTier(objectName, fieldName) {
				state.Definition = state.Definition.Clone()
				if state.Definition.Metadata == nil {
					state.Definition.Metadata = make(map[string]string)
				}
				state.Definition.Metadata[storage.SourceNamesAccountTier] = "true"
				detached = true
				continue
			}
			if projectReferencedNameIsChildRelationship(*org, objectName, fieldName, childRelationshipLookup) {
				continue
			}
			if !detached {
				state.Definition = state.Definition.Clone()
				if state.Definition.Fields == nil {
					state.Definition.Fields = make(map[string]storage.Field)
				}
				detached = true
			}
			state.Definition.Fields[fieldName] = field
			if field.Type == storage.FieldReference && field.RelationshipName != "" && len(field.ReferenceTo) > 0 && !parentRelationshipKnown(state.Definition, field.RelationshipName) {
				state.Definition.Relations = append(state.Definition.Relations, storage.Relationship{
					Field:              field.APIName,
					ParentObjects:      append([]string(nil), field.ReferenceTo...),
					ParentRelationship: field.RelationshipName,
					ChildRelationship:  field.ChildRelationshipName,
					Polymorphic:        len(field.ReferenceTo) > 1,
				})
			}
		}
		org.Objects[objectName] = state
	}
}

var apexFieldSetConstantPattern = regexp.MustCompile(`(?im)\b(?:public|private|protected|global|static|final|\s)*String\s+([A-Za-z_][A-Za-z0-9_]*field_?set[A-Za-z0-9_]*)\s*=\s*(?:[^\r\n;]*\+\s*)?'([^'\r\n;]+)'`)
var apexGetSObjectTypeReturnPattern = regexp.MustCompile(`(?is)\bgetSObjectType\s*\(\s*\)\s*\{[^}]*?\breturn\s+([A-Za-z_][A-Za-z0-9_]*(?:__[A-Za-z0-9_]+)?)\.SObjectType\b`)
var apexSObjectReturnTypePattern = regexp.MustCompile(`(?i)\b(?:public|private|protected|global|webservice|testmethod|static|final|virtual|override|abstract|with|without|inherited|sharing|\s)+([A-Za-z_][A-Za-z0-9_]*(?:__[A-Za-z0-9_]+)?)\s+[A-Za-z_][A-Za-z0-9_]*\s*\(`)
var apexNewSObjectPattern = regexp.MustCompile(`(?i)\bnew\s+([A-Za-z_][A-Za-z0-9_]*(?:__[A-Za-z0-9_]+)?)\s*\(`)
var apexTypedNamePattern = regexp.MustCompile(`\b([A-Za-z_][A-Za-z0-9_]*(?:__[A-Za-z0-9_]+)?)\s+[A-Za-z_][A-Za-z0-9_]*\b`)

func applyReferencedSyntheticFieldSets(org *storage.OrgState, index typesys.Index, caches ...*sourceCache) {
	if org == nil || len(index.Types) == 0 {
		return
	}
	refs := referencedSyntheticFieldSetReferences(org, index, caches...)
	if len(refs) == 0 {
		return
	}
	for _, ref := range refs {
		if fieldSetMetadataExists(org.Metadata.FieldSets, org.Namespace, ref.ObjectName, ref.FieldSetName) {
			continue
		}
		state := org.Objects[ref.ObjectName]
		org.Metadata.FieldSets = append(org.Metadata.FieldSets, storage.FieldSetMetadata{
			ObjectName: ref.ObjectName,
			Name:       ref.FieldSetName,
			Label:      storage.StripNamespaceToken(org.Namespace, ref.FieldSetName),
			Fields:     syntheticFieldSetMembers(state.Definition, ref.FieldSetName),
		})
	}
}

type syntheticFieldSetReference struct {
	ObjectName    string
	FieldSetName  string
	sortableLower string
}

func referencedSyntheticFieldSetReferences(org *storage.OrgState, index typesys.Index, caches ...*sourceCache) []syntheticFieldSetReference {
	cache := sourceCacheFor(caches)
	fileHasNonTestType := make(map[string]bool)
	fileHasTestTopLevelType := make(map[string]bool)
	for _, typ := range index.Types {
		if !typ.HasSourceSnapshot() || typ.File == "" {
			continue
		}
		if typ.IsTest && typeNameMatchesFileBase(typ.Name, typ.File) {
			fileHasTestTopLevelType[typ.File] = true
			continue
		}
		if !typ.IsTest {
			fileHasNonTestType[typ.File] = true
		}
	}
	seenFiles := make(map[string]bool)
	seenRefs := make(map[string]bool)
	var refs []syntheticFieldSetReference
	for _, typ := range index.Types {
		if !typ.HasSourceSnapshot() || typ.File == "" || seenFiles[typ.File] {
			continue
		}
		seenFiles[typ.File] = true
		if fileHasTestTopLevelType[typ.File] || !fileHasNonTestType[typ.File] {
			continue
		}
		source, err := cache.read(typ.File)
		if err != nil {
			continue
		}
		seenNames := make(map[string]bool)
		seenObjects := make(map[string]bool)
		var names []string
		var objectNames []string
		fieldSetMatches := fieldSetConstantMemo.get(source, fieldSetConstantMatches)
		for _, match := range fieldSetMatches {
			if len(match) != 3 || hasPrefixFold(match[1], "error") {
				continue
			}
			name := strings.TrimSpace(match[2])
			if name == "" || seenNames[strings.ToLower(name)] {
				continue
			}
			seenNames[strings.ToLower(name)] = true
			names = append(names, name)
		}
		if len(names) == 0 {
			continue
		}
		addObject := func(objectName string) {
			canonical, ok := storage.ResolveObjectName(*org, objectName)
			if !ok || seenObjects[canonical] {
				return
			}
			if len(syntheticFieldSetMembers(org.Objects[canonical].Definition, "")) == 0 {
				return
			}
			seenObjects[canonical] = true
			objectNames = append(objectNames, canonical)
		}
		for _, match := range apexGetSObjectTypeReturnPattern.FindAllStringSubmatch(source, -1) {
			if len(match) == 2 {
				addObject(match[1])
			}
		}
		for _, match := range apexSObjectReturnTypePattern.FindAllStringSubmatch(source, -1) {
			if len(match) == 2 {
				addObject(match[1])
			}
		}
		for _, match := range apexNewSObjectPattern.FindAllStringSubmatch(source, -1) {
			if len(match) == 2 {
				addObject(match[1])
			}
		}
		for _, match := range apexTypedNamePattern.FindAllStringSubmatch(source, -1) {
			if len(match) == 2 {
				addObject(match[1])
			}
		}
		sort.Strings(names)
		sort.Strings(objectNames)
		for _, objectName := range objectNames {
			for _, name := range names {
				key := strings.ToLower(objectName) + "\x00" + strings.ToLower(name)
				if seenRefs[key] {
					continue
				}
				seenRefs[key] = true
				refs = append(refs, syntheticFieldSetReference{
					ObjectName:    objectName,
					FieldSetName:  name,
					sortableLower: key,
				})
			}
		}
	}
	sort.Slice(refs, func(i, j int) bool {
		return refs[i].sortableLower < refs[j].sortableLower
	})
	return refs
}

func fieldSetMetadataExists(fieldSets []storage.FieldSetMetadata, namespace, objectName, name string) bool {
	for _, fieldSet := range fieldSets {
		if metadataNameMatches(namespace, objectName, fieldSet.ObjectName) && fieldSetNameMatches(namespace, fieldSet.Name, name) {
			return true
		}
	}
	return false
}

func fieldSetNameMatches(namespace, left, right string) bool {
	for _, leftAlias := range metadataNameAliases(namespace, left) {
		for _, rightAlias := range metadataNameAliases(namespace, right) {
			if strings.EqualFold(leftAlias, rightAlias) {
				return true
			}
		}
	}
	return false
}

func metadataNameMatches(namespace, left, right string) bool {
	for _, leftAlias := range metadataNameAliases(namespace, left) {
		for _, rightAlias := range metadataNameAliases(namespace, right) {
			if strings.EqualFold(leftAlias, rightAlias) {
				return true
			}
		}
	}
	return false
}

func metadataNameAliases(namespace, name string) []string {
	seen := make(map[string]bool)
	var aliases []string
	add := func(alias string) {
		alias = strings.TrimSpace(alias)
		if alias == "" || seen[strings.ToLower(alias)] {
			return
		}
		seen[strings.ToLower(alias)] = true
		aliases = append(aliases, alias)
	}
	add(name)
	if namespace != "" && !hasPrefixFold(name, namespace+"__") {
		add(namespace + "__" + name)
	}
	if namespace != "" {
		add(storage.StripNamespaceToken(namespace, name))
	}
	return aliases
}

func typeNameMatchesFileBase(typeName, file string) bool {
	base := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	if base == "" {
		return false
	}
	parts := strings.Split(typeName, ".")
	shortName := parts[len(parts)-1]
	return strings.EqualFold(shortName, base)
}

func hasPrefixFold(value, prefix string) bool {
	return len(value) >= len(prefix) && strings.EqualFold(value[:len(prefix)], prefix)
}

func stripAnyNamespaceToken(name string) string {
	parts := strings.Split(name, "__")
	if len(parts) >= 3 {
		return strings.Join(parts[1:], "__")
	}
	return name
}

func syntheticFieldSetMembers(definition storage.ObjectDefinition, fieldSetName string) []storage.FieldSetMemberMetadata {
	var fieldNames []string
	for fieldName, field := range definition.Fields {
		if !syntheticFieldSetCanEditField(fieldName, field) {
			continue
		}
		if syntheticFieldSetIsAddressLike(fieldSetName) && !syntheticFieldSetFieldIsAddressLike(fieldName, field) {
			continue
		}
		fieldNames = append(fieldNames, fieldName)
	}
	sort.Strings(fieldNames)
	members := make([]storage.FieldSetMemberMetadata, 0, len(fieldNames))
	for _, fieldName := range fieldNames {
		field := definition.Fields[fieldName]
		members = append(members, storage.FieldSetMemberMetadata{
			Field:    fieldName,
			Required: syntheticFieldSetMemberRequired(definition.APIName, fieldName, field),
		})
	}
	return members
}

func syntheticFieldSetMemberRequired(objectName, fieldName string, field storage.Field) bool {
	if field.Required {
		return true
	}
	return strings.EqualFold(objectName, "Account") &&
		(strings.EqualFold(fieldName, "Name") || strings.EqualFold(fieldName, "LastName") ||
			strings.EqualFold(field.APIName, "Name") || strings.EqualFold(field.APIName, "LastName"))
}

func syntheticFieldSetIsAddressLike(name string) bool {
	return strings.Contains(strings.ToLower(stripAnyNamespaceToken(name)), "address")
}

func syntheticFieldSetFieldIsAddressLike(fieldName string, field storage.Field) bool {
	haystack := strings.ToLower(fieldName + " " + field.APIName + " " + field.Label)
	for _, token := range []string{"address", "street", "city", "state", "province", "country", "postal", "zip", "billing", "mailing", "shipping"} {
		if strings.Contains(haystack, token) {
			return true
		}
	}
	return false
}

func syntheticFieldSetCanEditField(fieldName string, field storage.Field) bool {
	if strings.EqualFold(fieldName, "Id") || strings.EqualFold(field.APIName, "Id") || field.Formula != "" || field.AutoNumber {
		return false
	}
	if field.Type == storage.FieldBoolean {
		return false
	}
	if !storage.FieldFlagValue(field.Createable, true) && !storage.FieldFlagValue(field.Updateable, true) {
		return false
	}
	return true
}

func projectReferencedNameIsChildRelationship(org storage.OrgState, objectName, name string, relationshipLookup *childRelationshipLookup) bool {
	var parentName string
	if _, owed := storage.LazyStandardObjectName(&org, objectName); owed {
		// ResolveObjectName would install the pending parent into the
		// caller's Objects map; resolve it the way the lookup keys do.
		parentName = resolvedChildRelationshipParentName(org, map[string]string{}, objectName)
	} else if resolved, ok := storage.ResolveObjectName(org, objectName); ok {
		parentName = resolved
	} else {
		parentName = objectName
	}
	if relationshipLookup == nil {
		relationshipLookup = projectReferencedChildRelationshipLookup(org)
	}
	return relationshipLookup.has(org, parentName, name)
}

// childRelationshipLookup answers whether a name is a child relationship of a
// parent object, as an org holding the whole standard spread would.
//
// keys holds the relationships of the objects present when the lookup was
// built; for an eager org that is the whole answer. A lazy org has not
// installed most catalog children, so a miss there is checked against the
// definitions its complete spread would hold: an installed child's own
// definition, otherwise the shared spread template, installing nothing:
//   - first the children the catalog's relationship table lists for the name,
//     either with this parent or with several parents (the polymorphic ones);
//   - then, only when the generated child relationship filter cannot rule the
//     pair out, every catalog child, once per lookup.
//
// Building the lookup costs what it did before; the fallback runs only for
// names that are neither fields nor installed relationships.
type childRelationshipLookup struct {
	keys map[string]struct{}

	mu          sync.Mutex
	answers     map[string]bool
	parentNames map[string]string
	complete    map[string]struct{}
	// clone holds catalog objects without a shared template, installed on a
	// copy of the org so the real org is never written.
	clone *storage.OrgState
}

func projectReferencedChildRelationshipLookup(org storage.OrgState) *childRelationshipLookup {
	lookup := make(map[string]struct{}, len(org.Objects))
	parentNames := make(map[string]string)
	for _, child := range org.Objects {
		for _, relation := range child.Definition.Relations {
			if relation.ChildRelationship == "" {
				continue
			}
			relationName := strings.ToLower(relation.ChildRelationship)
			for _, parent := range relation.ParentObjects {
				parentName := resolvedChildRelationshipParentName(org, parentNames, parent)
				lookup[strings.ToLower(parentName)+"\x00"+relationName] = struct{}{}
			}
		}
	}
	return &childRelationshipLookup{keys: lookup}
}

func (l *childRelationshipLookup) has(org storage.OrgState, parentName, name string) bool {
	key := strings.ToLower(parentName) + "\x00" + strings.ToLower(name)
	if _, ok := l.keys[key]; ok {
		return true
	}
	if !org.StandardSpreadSourceBacked() {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if answer, ok := l.answers[key]; ok {
		return answer
	}
	if l.answers == nil {
		l.answers = make(map[string]bool)
		l.parentNames = make(map[string]string)
	}
	answer := l.spreadHas(org, parentName, name, key)
	l.answers[key] = answer
	return answer
}

// spreadHas reports whether a catalog child in the org's complete spread
// declares the relationship. The caller holds l.mu.
func (l *childRelationshipLookup) spreadHas(org storage.OrgState, parentName, name, key string) bool {
	for _, child := range childRelationshipTableCandidates(name, parentName) {
		definition, ok := l.spreadDefinition(org, child)
		if ok && l.definitionHas(org, definition, parentName, name) {
			return true
		}
	}
	if !childRelationshipSpreadCompletionNeeded(org, parentName, name) {
		return false
	}
	if l.complete == nil {
		l.complete = make(map[string]struct{})
		for _, child := range storage.KnownStandardObjectNames() {
			definition, ok := l.spreadDefinition(org, child)
			if !ok {
				continue
			}
			for _, relation := range definition.Relations {
				if relation.ChildRelationship == "" {
					continue
				}
				relationName := strings.ToLower(relation.ChildRelationship)
				for _, parent := range relation.ParentObjects {
					resolved := resolvedChildRelationshipParentName(org, l.parentNames, parent)
					l.complete[strings.ToLower(resolved)+"\x00"+relationName] = struct{}{}
				}
			}
		}
	}
	_, ok := l.complete[key]
	return ok
}

// childRelationshipSpreadCompletionNeeded reports whether a miss must be
// checked against every catalog child. Where the generated filter covers the
// org it rules out almost every name. Where it does not (the plain phase, an
// org namespace, an uncovered feature) the table candidates are the answer.
var childRelationshipSpreadCompletionNeeded = func(org storage.OrgState, parentName, name string) bool {
	rulesOut, covered := vm.ChildRelationshipFilterRulesOut(&org, parentName, name)
	return covered && !rulesOut
}

func (l *childRelationshipLookup) definitionHas(org storage.OrgState, definition storage.ObjectDefinition, parentName, name string) bool {
	for _, relation := range definition.Relations {
		if !strings.EqualFold(relation.ChildRelationship, name) {
			continue
		}
		for _, parent := range relation.ParentObjects {
			if strings.EqualFold(resolvedChildRelationshipParentName(org, l.parentNames, parent), parentName) {
				return true
			}
		}
	}
	return false
}

// spreadDefinition returns the definition the org's complete spread holds for
// a catalog child. The caller holds l.mu.
func (l *childRelationshipLookup) spreadDefinition(org storage.OrgState, name string) (storage.ObjectDefinition, bool) {
	// An installed child keeps its installed definition, which may differ
	// from the catalog template; the completed spread holds that one.
	if canonical, known := storage.ResolveKnownStandardObjectName(name); known {
		if object, installed := org.Objects[canonical]; installed {
			return object.Definition, true
		}
	}
	if definition, ok := storage.StandardSpreadObjectDefinition(&org, name); ok {
		return definition, true
	}
	canonical, owed := storage.LazyStandardObjectName(&org, name)
	if !owed {
		// Removed by the shape or not a catalog object.
		return storage.ObjectDefinition{}, false
	}
	if l.clone == nil {
		clone := org.CloneRuntimeFrozenDefinition()
		l.clone = &clone
	}
	installed, ok := storage.EnsureLazyStandardObject(l.clone, canonical)
	if !ok {
		object, exists := l.clone.Objects[canonical]
		return object.Definition, exists
	}
	return l.clone.Objects[installed].Definition, true
}

var childRelationshipTableIndex atomic.Pointer[map[string][]storage.StandardChildRelationship]

// childRelationshipTableCandidates lists the catalog children the generated
// relationship table names for a child relationship: those it lists with
// parent, and those it lists with several parents, whose shaped definitions
// can add more.
func childRelationshipTableCandidates(name, parent string) []string {
	table := childRelationshipTableIndex.Load()
	if table == nil {
		names := make(map[string][]storage.StandardChildRelationship)
		for _, relation := range storage.StandardChildRelationships() {
			key := strings.ToLower(relation.Name)
			names[key] = append(names[key], relation)
		}
		childRelationshipTableIndex.CompareAndSwap(nil, &names)
		table = childRelationshipTableIndex.Load()
	}
	relations := (*table)[strings.ToLower(name)]
	if len(relations) == 0 {
		return nil
	}
	rows := make(map[string]int, len(relations))
	for _, relation := range relations {
		rows[relation.Child] += len(relation.Parents)
	}
	var out []string
	for _, relation := range relations {
		count, pending := rows[relation.Child]
		if !pending {
			continue
		}
		matches := count > 1
		for _, candidate := range relation.Parents {
			if strings.EqualFold(candidate, parent) {
				matches = true
				break
			}
		}
		if matches {
			out = append(out, relation.Child)
			delete(rows, relation.Child)
		}
	}
	return out
}

func resolvedChildRelationshipParentName(org storage.OrgState, names map[string]string, parent string) string {
	key := strings.ToLower(strings.TrimSpace(parent))
	if cached, ok := names[key]; ok {
		return cached
	}
	// A catalog object the lazy spread still owes resolves to its canonical
	// name, which differs from parent only in case, so the lookup key is the
	// same as after an install. Resolving it here installs nothing, so the
	// caller's range over org.Objects sees a map nobody writes.
	if childRelationshipParentNameResolvesByCase(org.Namespace, parent) {
		if canonical, owed := storage.LazyStandardObjectName(&org, parent); owed {
			names[key] = canonical
			return canonical
		}
	}
	// Preserve the resolver's namespace and whitespace behavior for other
	// pending names without letting it add an object to the caller's map.
	if _, owed := storage.LazyStandardObjectName(&org, parent); owed {
		org = org.CloneRuntimeFrozenDefinition()
	}
	parentName, ok := storage.ResolveObjectName(org, parent)
	if !ok {
		parentName = parent
	}
	names[key] = parentName
	return parentName
}

// childRelationshipParentNameResolvesByCase reports whether ResolveObjectName
// can only answer parent by an exact or case-folded object name: no
// surrounding space, no namespace token or custom suffix, and no prefix the
// org namespace strips. Other names keep the resolving path.
func childRelationshipParentNameResolvesByCase(namespace, parent string) bool {
	if parent == "" || parent != strings.TrimSpace(parent) {
		return false
	}
	first := strings.Index(parent, "__")
	if first < 0 {
		return true
	}
	if first != strings.LastIndex(parent, "__") || storage.StripNamespaceToken(namespace, parent) != parent {
		return false
	}
	lower := strings.ToLower(parent)
	for _, suffix := range []string{"__c", "__r", "__e", "__mdt", "__share"} {
		if strings.HasSuffix(lower, suffix) {
			return false
		}
	}
	return true
}

func inferredReferencedField(fieldName string) storage.Field {
	return storage.Field{APIName: fieldName, Label: fieldName, Type: storage.FieldAny}
}

func hasSuffixFold(value, suffix string) bool {
	if len(value) < len(suffix) {
		return false
	}
	return strings.EqualFold(value[len(value)-len(suffix):], suffix)
}

type profileRecordTypeVisibilityXML struct {
	PersonAccountDefault bool   `xml:"personAccountDefault"`
	Default              bool   `xml:"default"`
	RecordType           string `xml:"recordType"`
	Visible              bool   `xml:"visible"`
}

type profileXML struct {
	RecordTypeVisibilities []profileRecordTypeVisibilityXML `xml:"recordTypeVisibilities"`
}

type projectRecordTypeReference struct {
	ObjectName    string
	DeveloperName string
	Name          string
	// NameDerived marks a Name guessed from DeveloperName. It must not replace
	// a label that metadata already declared.
	NameDerived bool
}

type projectDataRelationshipReference struct {
	ChildObject        string
	ParentRelationship string
}

type projectDataFieldReference struct {
	ObjectName string
	FieldName  string
}

var apexRecordTypeInfoCallRE = regexp.MustCompile(`(?is)(?:(?:Schema\s*\.\s*)?SObjectType\s*\.\s*([A-Za-z_][A-Za-z0-9_]*(?:__[A-Za-z0-9_]+)*)(?:\s*\.\s*getDescribe\s*\(\s*\))?|([A-Za-z_][A-Za-z0-9_]*(?:__[A-Za-z0-9_]+)*)\s*\.\s*SObjectType(?:\s*\.\s*getDescribe\s*\(\s*\))?)\s*\.\s*getRecordTypeInfosBy(Name|DeveloperName)\s*\(\s*\)\s*\.\s*get\s*\(\s*['"]([^'"]+)['"]\s*\)`)
var dataRecordTypeQueryRE = regexp.MustCompile(`(?is)FROM\s+RecordType\b[^"\n]*\bSObjectType\s*=\s*'([^']+)'[^"\n]*\bName\s*=\s*'([^']+)'`)
var projectRecordTypeConfigRE = regexp.MustCompile(`(?im)\brecord_type:\s*([A-Za-z_][A-Za-z0-9_]*(?:__[A-Za-z0-9_]+)?)\.([A-Za-z_][A-Za-z0-9_]*)\b`)
var apexGetSObjectTypeReturnRE = regexp.MustCompile(`(?is)\bgetSObjectType\s*\(\s*\)\s*\{.*?\breturn\s+([A-Za-z_][A-Za-z0-9_]*(?:__[A-Za-z0-9_]+)*)\s*\.\s*SObjectType\s*;`)
var apexStaticFinalStringRE = regexp.MustCompile(`(?is)\bstatic\s+final\s+String\s+([A-Za-z_][A-Za-z0-9_]*)\s*=\s*['"]([^'"]+)['"]`)
var apexGetRecordTypeIdCallRE = regexp.MustCompile(`(?is)\bgetRecordTypeId\s*\(\s*(?:'([^']+)'|"([^"]+)"|([A-Za-z_][A-Za-z0-9_]*))\s*\)`)
var apexRecordTypeStringMethodRE = regexp.MustCompile(`(?is)\b([A-Za-z_][A-Za-z0-9_]*)\s*\(\s*String\s+([A-Za-z_][A-Za-z0-9_]*)\s*\)\s*\{([^{}]*)\}`)

func scanRecordTypesFromApexSource(source string) []projectRecordTypeReference {
	var refs []projectRecordTypeReference
	for _, match := range recordTypeInfoCallMatches(source) {
		objectName := match[1]
		if objectName == "" {
			objectName = match[2]
		}
		kind := strings.ToLower(match[3])
		value := strings.TrimSpace(match[4])
		ref := projectRecordTypeReference{ObjectName: objectName}
		if kind == "developername" {
			ref.DeveloperName = value
			ref.Name = recordTypeLabelFromDeveloperName(value)
			ref.NameDerived = true
		} else {
			ref.DeveloperName = recordTypeDeveloperNameFromLabel(value)
			ref.Name = value
		}
		refs = append(refs, ref)
	}
	return append(refs, projectReferencedTestDataHelperRecordTypes(source)...)
}

func parallelScanProjectReferencedRecordTypes(files []string, cache *sourceCache) []projectRecordTypeReference {
	if len(files) == 0 {
		return nil
	}
	if compileWorkers(len(files)) <= 1 {
		var merged []projectRecordTypeReference
		for _, file := range files {
			cache.build.at("scan_record_types")
			if source, err := cache.read(file); err == nil {
				merged = append(merged, scanRecordTypesFromApexSourceMemo(source)...)
			}
		}
		return merged
	}
	results := make(chan []projectRecordTypeReference, len(files))
	runRuntimeBuildJobs(len(files), cache.build, "scan_record_types", func(i int) {
		if source, err := cache.read(files[i]); err == nil {
			results <- scanRecordTypesFromApexSourceMemo(source)
		}
	})
	close(results)
	var chunks [][]projectRecordTypeReference
	for chunk := range results {
		if len(chunk) > 0 {
			chunks = append(chunks, chunk)
		}
	}
	return mergeProjectRecordTypeReferences(chunks...)
}

func mergeProjectRecordTypeReferences(chunks ...[]projectRecordTypeReference) []projectRecordTypeReference {
	seen := make(map[string]int)
	var refs []projectRecordTypeReference
	add := func(ref projectRecordTypeReference) {
		ref.ObjectName = strings.TrimSpace(ref.ObjectName)
		ref.DeveloperName = strings.TrimSpace(ref.DeveloperName)
		ref.Name = strings.TrimSpace(ref.Name)
		if ref.ObjectName == "" || ref.DeveloperName == "" || ref.Name == "" {
			return
		}
		key := strings.ToLower(ref.ObjectName) + "\x00" + strings.ToLower(ref.DeveloperName)
		if at, ok := seen[key]; ok {
			// A label reference outranks a label guessed from the developer name.
			if refs[at].NameDerived && !ref.NameDerived {
				refs[at] = ref
			}
			return
		}
		seen[key] = len(refs)
		refs = append(refs, ref)
	}
	for _, chunk := range chunks {
		for _, ref := range chunk {
			add(ref)
		}
	}
	sort.Slice(refs, func(i, j int) bool {
		if refs[i].ObjectName != refs[j].ObjectName {
			return refs[i].ObjectName < refs[j].ObjectName
		}
		return refs[i].DeveloperName < refs[j].DeveloperName
	})
	return refs
}

func projectReferencedRecordTypes(p project.Project, caches ...*sourceCache) []projectRecordTypeReference {
	cache := sourceCacheFor(caches)
	var staticRefs []projectRecordTypeReference
	for _, file := range projectDataJSONFiles(p) {
		data, err := p.ReadFile(file)
		if err != nil {
			continue
		}
		for _, match := range dataRecordTypeQueryRE.FindAllStringSubmatch(string(data), -1) {
			name := strings.TrimSpace(match[2])
			staticRefs = append(staticRefs, projectRecordTypeReference{
				ObjectName:    match[1],
				DeveloperName: recordTypeDeveloperNameFromLabel(name),
				Name:          name,
			})
		}
	}
	for _, file := range []string{filepath.Join(p.Root, "cumulusci.yml")} {
		data, err := p.ReadFile(file)
		if err != nil {
			continue
		}
		for _, match := range projectRecordTypeConfigRE.FindAllStringSubmatch(string(data), -1) {
			staticRefs = append(staticRefs, projectRecordTypeReference{
				ObjectName:    match[1],
				DeveloperName: match[2],
				Name:          recordTypeLabelFromDeveloperName(match[2]),
				NameDerived:   true,
			})
		}
	}
	return mergeProjectRecordTypeReferences(
		parallelScanProjectReferencedRecordTypes(p.ApexFiles, cache),
		staticRefs,
	)
}

func projectReferencedTestDataHelperRecordTypes(source string) []projectRecordTypeReference {
	objectMatch := getSObjectTypeReturnMatch(source)
	if len(objectMatch) != 2 {
		return nil
	}
	objectName := objectMatch[1]
	constants := make(map[string]string)
	for _, match := range apexStaticFinalStringRE.FindAllStringSubmatch(source, -1) {
		if len(match) == 3 {
			constants[match[1]] = match[2]
		}
	}
	var refs []projectRecordTypeReference
	for _, match := range apexGetRecordTypeIdCallRE.FindAllStringSubmatch(source, -1) {
		if name := projectRecordTypeNameFromCallArg(match, constants); name != "" {
			refs = append(refs, projectRecordTypeReference{
				ObjectName:    objectName,
				DeveloperName: recordTypeDeveloperNameFromLabel(name),
				Name:          name,
			})
		}
	}
	methods := apexRecordTypeForwardingMethods(source)
	callPatterns := make(map[string]*regexp.Regexp, len(methods))
	for _, forwardingMethod := range methods {
		callRE := callPatterns[forwardingMethod]
		if callRE == nil {
			callRE = regexp.MustCompile(`(?is)\b` + regexp.QuoteMeta(forwardingMethod) + `\s*\(\s*(?:'([^']+)'|"([^"]+)"|([A-Za-z_][A-Za-z0-9_]*))\s*\)`)
			callPatterns[forwardingMethod] = callRE
		}
		for _, match := range callRE.FindAllStringSubmatch(source, -1) {
			if name := projectRecordTypeNameFromCallArg(match, constants); name != "" {
				refs = append(refs, projectRecordTypeReference{
					ObjectName:    objectName,
					DeveloperName: recordTypeDeveloperNameFromLabel(name),
					Name:          name,
				})
			}
		}
	}
	return refs
}

func apexRecordTypeForwardingMethods(source string) []string {
	seen := make(map[string]bool)
	var methods []string
	for _, match := range apexRecordTypeStringMethodRE.FindAllStringSubmatch(source, -1) {
		if len(match) < 4 || seen[match[1]] {
			continue
		}
		if !regexp.MustCompile(`(?is)\bgetRecordTypeId\s*\(\s*` + regexp.QuoteMeta(match[2]) + `\s*\)`).MatchString(match[3]) {
			continue
		}
		seen[match[1]] = true
		methods = append(methods, match[1])
	}
	return methods
}

func projectRecordTypeNameFromCallArg(match []string, constants map[string]string) string {
	if len(match) != 4 {
		return ""
	}
	name := match[1]
	if name == "" {
		name = match[2]
	}
	if name == "" && match[3] != "" {
		name = constants[match[3]]
	}
	return strings.TrimSpace(name)
}

func projectDataFieldReferences(p project.Project) []projectDataFieldReference {
	seen := make(map[string]bool)
	var refs []projectDataFieldReference
	add := func(objectName, fieldName string, value any) {
		objectName = strings.TrimSpace(objectName)
		fieldName = strings.TrimSpace(fieldName)
		if objectName == "" || fieldName == "" || strings.Contains(fieldName, ".") || fieldName == "attributes" {
			return
		}
		key := strings.ToLower(objectName) + "\x00" + strings.ToLower(fieldName)
		if seen[key] {
			return
		}
		seen[key] = true
		refs = append(refs, projectDataFieldReference{ObjectName: objectName, FieldName: fieldName})
	}
	for _, file := range projectDataJSONFiles(p) {
		data, err := p.ReadFile(file)
		if err != nil {
			continue
		}
		var value any
		if err := json.Unmarshal(data, &value); err != nil {
			continue
		}
		collectDataFieldReferences(value, "", add)
	}
	sort.Slice(refs, func(i, j int) bool {
		if refs[i].ObjectName != refs[j].ObjectName {
			return refs[i].ObjectName < refs[j].ObjectName
		}
		return refs[i].FieldName < refs[j].FieldName
	})
	return refs
}

func collectDataFieldReferences(value any, currentObject string, add func(objectName, fieldName string, value any)) {
	switch typed := value.(type) {
	case []any:
		for _, item := range typed {
			collectDataFieldReferences(item, currentObject, add)
		}
	case map[string]any:
		for key, child := range typed {
			if currentObject != "" && !strings.Contains(key, ".") {
				add(currentObject, key, child)
			}
			if isCustomDataObjectKey(key) && !isFieldDescribeDescriptor(child) {
				collectDataFieldReferences(child, key, add)
				continue
			}
			if key == "records" {
				collectDataFieldReferences(child, "", add)
				continue
			}
			if currentObject == "" {
				collectDataFieldReferences(child, "", add)
			}
		}
	}
}

func projectDataRelationshipReferences(p project.Project) []projectDataRelationshipReference {
	seen := make(map[string]bool)
	var refs []projectDataRelationshipReference
	add := func(childObject, parentRelationship string) {
		childObject = strings.TrimSpace(childObject)
		parentRelationship = strings.TrimSpace(parentRelationship)
		if childObject == "" || parentRelationship == "" || dataRelationshipLookupFieldName(parentRelationship) == "" {
			return
		}
		key := strings.ToLower(childObject) + "\x00" + strings.ToLower(parentRelationship)
		if seen[key] {
			return
		}
		seen[key] = true
		refs = append(refs, projectDataRelationshipReference{ChildObject: childObject, ParentRelationship: parentRelationship})
	}
	for _, file := range projectDataJSONFiles(p) {
		data, err := p.ReadFile(file)
		if err != nil {
			continue
		}
		var value any
		if err := json.Unmarshal(data, &value); err != nil {
			continue
		}
		collectDataRelationshipReferences(value, "", add)
	}
	sort.Slice(refs, func(i, j int) bool {
		if refs[i].ChildObject != refs[j].ChildObject {
			return refs[i].ChildObject < refs[j].ChildObject
		}
		return refs[i].ParentRelationship < refs[j].ParentRelationship
	})
	return refs
}

func collectDataRelationshipReferences(value any, currentObject string, add func(childObject, parentRelationship string)) {
	switch typed := value.(type) {
	case []any:
		for _, item := range typed {
			collectDataRelationshipReferences(item, currentObject, add)
		}
	case map[string]any:
		for key, child := range typed {
			if currentObject != "" {
				if relationship, _, ok := strings.Cut(key, "."); ok {
					add(currentObject, relationship)
				}
			}
			if isCustomDataObjectKey(key) {
				collectDataRelationshipReferences(child, key, add)
				continue
			}
			if key == "records" {
				collectDataRelationshipReferences(child, "", add)
				continue
			}
			if currentObject == "" {
				collectDataRelationshipReferences(child, "", add)
			}
		}
	}
}

func dataRelationshipLookupFieldName(relationshipName string) string {
	name := strings.TrimSpace(relationshipName)
	if hasSuffixFold(name, "__r") {
		return name[:len(name)-len("__r")] + "__c"
	}
	return ""
}

func isCustomDataObjectKey(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	return strings.HasSuffix(lower, "__c") || strings.HasSuffix(lower, "__e") || strings.HasSuffix(lower, "__mdt")
}

// isFieldDescribeDescriptor reports whether a JSON value is a UI-API field
// wrapper (a getObjectInfo field descriptor or a getRecord field value) rather
// than a nested record. UI-API keys its `fields` map by field API name (which
// ends in __c), so the field name would otherwise be mistaken for a nested
// custom object and synthesized into a phantom object. Describe descriptors
// always carry both `apiName` and `dataType`; record field values carry `value`
// and `displayValue`.
func isFieldDescribeDescriptor(value any) bool {
	descriptor, ok := value.(map[string]any)
	if !ok {
		return false
	}
	if _, hasAPIName := descriptor["apiName"]; hasAPIName {
		if _, hasDataType := descriptor["dataType"]; hasDataType {
			return true
		}
	}
	if _, hasValue := descriptor["value"]; hasValue {
		if _, hasDisplay := descriptor["displayValue"]; hasDisplay {
			return true
		}
	}
	return false
}

func projectDataJSONFiles(p project.Project) []string {
	root := p.Root
	if root == "" {
		return nil
	}
	var files []string
	_ = p.Inputs().WalkDirProjectRoot(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if path != root && d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") || shouldSkipProjectDataDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".json") {
			return nil
		}
		if strings.Contains(filepath.ToSlash(path), "/data/") {
			files = append(files, path)
		}
		return nil
	})
	sort.Strings(files)
	return files
}

func shouldSkipProjectDataDir(name string) bool {
	switch strings.ToLower(name) {
	case "node_modules", "vendor", "dist", "bin", "coverage", "__tests__", "__mocks__":
		return true
	default:
		return false
	}
}

func recordTypeDeveloperNameFromLabel(label string) string {
	var out strings.Builder
	capNext := true
	for _, r := range strings.TrimSpace(label) {
		alphaNum := (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if alphaNum {
			if capNext && r >= 'a' && r <= 'z' {
				r -= 'a' - 'A'
			}
			out.WriteRune(r)
			capNext = false
			continue
		}
		if r == '_' {
			out.WriteRune(r)
		}
		capNext = true
	}
	return out.String()
}

func recordTypeLabelFromDeveloperName(developerName string) string {
	developerName = strings.TrimSpace(developerName)
	if developerName == "" {
		return ""
	}
	var out strings.Builder
	var prev rune
	for i, r := range developerName {
		if r == '_' {
			out.WriteRune(' ')
			prev = ' '
			continue
		}
		if i > 0 && prev != ' ' && r >= 'A' && r <= 'Z' && prev >= 'a' && prev <= 'z' {
			out.WriteRune(' ')
		}
		out.WriteRune(r)
		prev = r
	}
	return out.String()
}

type projectProfileRecordTypeVisibility struct {
	ObjectName    string
	DeveloperName string
	Name          string
	Default       bool
	PersonAccount bool
	Qualified     bool
}

func readProfileMetadataFile(file string, readers ...func(string) ([]byte, error)) ([]byte, error) {
	if len(readers) > 0 && readers[0] != nil {
		return readers[0](file)
	}
	return os.ReadFile(file)
}

func loadProfileRecordTypeVisibilities(file string, readers ...func(string) ([]byte, error)) map[string]projectProfileRecordTypeVisibility {
	data, err := readProfileMetadataFile(file, readers...)
	if err != nil {
		return nil
	}
	var raw profileXML
	if err := xml.Unmarshal(data, &raw); err != nil {
		return nil
	}
	out := make(map[string]projectProfileRecordTypeVisibility)
	for _, visibility := range raw.RecordTypeVisibilities {
		if !visibility.Visible {
			continue
		}
		objectName, developerName, ok := strings.Cut(strings.TrimSpace(visibility.RecordType), ".")
		if !ok || objectName == "" || developerName == "" {
			continue
		}
		qualified := stripRecordTypeNamespaceToken(developerName) != strings.TrimSpace(developerName)
		developerName = stripRecordTypeNamespaceToken(developerName)
		key := strings.ToLower(objectName) + "\x00" + strings.ToLower(developerName)
		if _, exists := out[key]; exists {
			continue
		}
		out[key] = projectProfileRecordTypeVisibility{
			ObjectName:    objectName,
			DeveloperName: developerName,
			Name:          strings.ReplaceAll(stripRecordTypeNamespaceToken(developerName), "_", " "),
			Default:       visibility.Default,
			PersonAccount: strings.EqualFold(objectName, "PersonAccount"),
			Qualified:     qualified,
		}
	}
	return out
}

func profileRecordTypeObjectName(org storage.OrgState, objectName string) (string, bool) {
	if strings.EqualFold(objectName, "PersonAccount") {
		return storage.ResolveObjectName(org, "Account")
	}
	return storage.ResolveObjectName(org, objectName)
}

func isAccountRecordTypeObject(objectName string) bool {
	return strings.EqualFold(objectName, "Account") || strings.EqualFold(objectName, "PersonAccount")
}

func stripRecordTypeNamespaceToken(name string) string {
	name = strings.TrimSpace(name)
	idx := strings.Index(name, "__")
	if idx <= 0 || idx+2 >= len(name) {
		return name
	}
	return name[idx+2:]
}

// Record type metadata references use full developer identities. A matching
// label or namespace suffix does not identify the same record type.
func recordTypeDeveloperIndex(recordTypes []storage.RecordTypeInfo, developerName string) int {
	developerName = strings.TrimSpace(developerName)
	for i, recordType := range recordTypes {
		if strings.EqualFold(strings.TrimSpace(recordType.DeveloperName), developerName) {
			return i
		}
	}
	return -1
}

// Installed namespace shapes are outside the person-account oracle.
func hasQualifiedRecordTypes(recordTypes []storage.RecordTypeInfo) bool {
	for _, recordType := range recordTypes {
		if stripRecordTypeNamespaceToken(recordType.DeveloperName) != strings.TrimSpace(recordType.DeveloperName) {
			return true
		}
	}
	return false
}

func profileRecordTypeExists(recordTypes []storage.RecordTypeInfo, developerName string) bool {
	developerName = strings.TrimSpace(developerName)
	strippedDeveloperName := stripRecordTypeNamespaceToken(developerName)
	for _, recordType := range recordTypes {
		if profileRecordTypeNameMatches(recordType.DeveloperName, developerName, strippedDeveloperName) ||
			profileRecordTypeNameMatches(recordType.Name, developerName, strippedDeveloperName) {
			return true
		}
	}
	return false
}

func profileRecordTypeNameMatches(candidate, name, strippedName string) bool {
	candidate = strings.TrimSpace(candidate)
	if strings.EqualFold(candidate, name) {
		return true
	}
	return strippedName != "" && strings.EqualFold(stripRecordTypeNamespaceToken(candidate), strippedName)
}

func projectProfileRecordTypeDefaults(files []string, readers ...func(string) ([]byte, error)) map[string]string {
	defaults := make(map[string]string)
	for _, file := range sortedProfileFilesForDefaults(files) {
		if profileNameFromPath(file) != "System Administrator" {
			continue
		}
		for objectName, developerName := range loadProfileRecordTypeDefaults(file, readers...) {
			if _, exists := defaults[objectName]; !exists {
				defaults[objectName] = developerName
			}
		}
	}
	return defaults
}

func sortedProfileFilesForDefaults(files []string) []string {
	out := append([]string(nil), files...)
	sort.SliceStable(out, func(i, j int) bool {
		leftAdmin := profileNameFromPath(out[i]) == "System Administrator"
		rightAdmin := profileNameFromPath(out[j]) == "System Administrator"
		if leftAdmin != rightAdmin {
			return leftAdmin
		}
		return out[i] < out[j]
	})
	return out
}

func loadProfileRecordTypeDefaults(file string, readers ...func(string) ([]byte, error)) map[string]string {
	data, err := readProfileMetadataFile(file, readers...)
	if err != nil {
		return nil
	}
	var raw profileXML
	if err := xml.Unmarshal(data, &raw); err != nil {
		return nil
	}
	out := make(map[string]string)
	for _, visibility := range raw.RecordTypeVisibilities {
		if !visibility.Default || !visibility.Visible {
			continue
		}
		objectName, developerName, ok := strings.Cut(strings.TrimSpace(visibility.RecordType), ".")
		if !ok || objectName == "" || developerName == "" {
			continue
		}
		if strings.EqualFold(objectName, "PersonAccount") {
			continue
		}
		developerName = stripRecordTypeNamespaceToken(developerName)
		if _, exists := out[objectName]; !exists {
			out[objectName] = developerName
		}
	}
	return out
}

func profileNameFromPath(path string) string {
	name := filepath.Base(path)
	for _, suffix := range []string{".profile-meta.xml", ".profile"} {
		if hasSuffixFold(name, suffix) {
			return profileNameFromMetadataFileName(norm.NFC.String(strings.TrimSpace(name[:len(name)-len(suffix)])))
		}
	}
	return ""
}

// standardProfileMetadataFileNames maps the Metadata API file names of
// standard profiles to their Profile.Name. Retrieve writes the System
// Administrator profile as Admin.profile, Standard User as Standard.profile and
// so on; deploying the file updates that standard profile, not a new one.
var standardProfileMetadataFileNames = map[string]string{
	"admin":            "System Administrator",
	"standard":         "Standard User",
	"readonly":         "Read Only",
	"solutionmanager":  "Solution Manager",
	"marketingprofile": "Marketing User",
	"contractmanager":  "Contract Manager",
	"standardaul":      "Standard Platform User",
}

// profileNameFromMetadataFileName resolves a profile metadata file name (no
// suffix) to the Profile.Name it deploys to. Metadata file names percent-encode
// characters such as the colon of "Custom: Sales Profile".
func profileNameFromMetadataFileName(name string) string {
	if standard, ok := standardProfileMetadataFileNames[strings.ToLower(name)]; ok {
		return standard
	}
	if strings.Contains(name, "%") {
		if decoded, err := url.PathUnescape(name); err == nil {
			return norm.NFC.String(strings.TrimSpace(decoded))
		}
	}
	return name
}

func profileRecordExists(state storage.ObjectState, name string) bool {
	for _, record := range state.Records {
		if strings.EqualFold(record.Fields["Name"].String, name) {
			return true
		}
	}
	return false
}

func permissionSetCustomPermissionValues(metadata permissionSetMetadata) []storage.Value {
	var out []storage.Value
	for _, permission := range metadata.CustomPermission {
		name := strings.TrimSpace(permission.Name)
		if name == "" || !permission.Enabled {
			continue
		}
		out = append(out, storage.StringValue(name))
	}
	return out
}

type permissionSetMetadataCacheEntry struct {
	metadata permissionSetMetadata
	ok       bool
}

func readPermissionSetMetadata(read func(string) ([]byte, error), file string, cache map[string]permissionSetMetadataCacheEntry) (permissionSetMetadata, bool) {
	if cache == nil {
		return readPermissionSetMetadataNoCache(read, file)
	}
	if cached, ok := cache[file]; ok {
		return cached.metadata, cached.ok
	}
	metadata, ok := readPermissionSetMetadataNoCache(read, file)
	cache[file] = permissionSetMetadataCacheEntry{
		metadata: metadata,
		ok:       ok,
	}
	return metadata, ok
}

func readPermissionSetMetadataNoCache(read func(string) ([]byte, error), file string) (permissionSetMetadata, bool) {
	data, err := read(file)
	if err != nil {
		return permissionSetMetadata{}, false
	}
	var metadata permissionSetMetadata
	if err := xml.Unmarshal(data, &metadata); err != nil {
		return permissionSetMetadata{}, false
	}
	return metadata, true
}

func ensurePermissionReferencedObject(org *storage.OrgState, objectName string) {
	if org == nil || strings.TrimSpace(objectName) == "" {
		return
	}
	if _, ok := storage.ResolveObjectName(*org, objectName); ok {
		return
	}
	if !strings.Contains(objectName, "__") {
		return
	}
	storage.EnsureStandardObject(org, objectName)
}

func ensurePermissionReferencedObjectField(org *storage.OrgState, objectName, qualifiedFieldName string) {
	ensureProjectDataReferencedObjectField(org, objectName, qualifiedFieldName)
}

func ensureProjectDataReferencedObjectField(org *storage.OrgState, objectName, qualifiedFieldName string) {
	if org == nil || strings.TrimSpace(objectName) == "" || strings.TrimSpace(qualifiedFieldName) == "" {
		return
	}
	ensurePermissionReferencedObject(org, objectName)
	resolvedObjectName, ok := storage.ResolveObjectName(*org, objectName)
	if !ok {
		return
	}
	state := org.Objects[resolvedObjectName]
	if state.Definition.Fields == nil {
		state.Definition.Fields = make(map[string]storage.Field)
	}
	fieldName := permissionFieldLocalName(qualifiedFieldName)
	if fieldName == "" {
		return
	}
	if _, ok := storage.ResolveFieldName(state.Definition, org.Namespace, fieldName); ok {
		return
	}
	// Permission and data references do not declare packaged fields absent
	// from a complete project snapshot.
	if state.Definition.CompleteFieldSnapshot && storage.IsNamespacedCustomFieldName(fieldName) {
		return
	}
	state.Definition = state.Definition.Clone()
	state.Definition.Fields[fieldName] = inferredReferencedField(fieldName)
	org.Objects[resolvedObjectName] = state
}

func permissionFieldLocalName(fieldName string) string {
	if idx := strings.IndexByte(fieldName, '.'); idx >= 0 && idx < len(fieldName)-1 {
		return strings.TrimSpace(fieldName[idx+1:])
	}
	return strings.TrimSpace(fieldName)
}

func metadataNameFromPath(path string, suffixes ...string) string {
	name := filepath.Base(path)
	lower := strings.ToLower(name)
	for _, suffix := range suffixes {
		if strings.HasSuffix(lower, suffix) {
			return strings.TrimSpace(name[:len(name)-len(suffix)])
		}
	}
	return ""
}

func recordFieldExists(state storage.ObjectState, fieldName, value string) bool {
	for _, record := range state.Records {
		if storageIDValueEqualsText(record.Fields[fieldName], value) {
			return true
		}
	}
	return false
}

func recordFieldID(state storage.ObjectState, fieldName, value string) (storage.ID, bool) {
	for _, record := range state.Records {
		if strings.EqualFold(record.Fields[fieldName].String, value) {
			return record.ID, true
		}
	}
	return "", false
}

func objectPermissionRecordKeys(state storage.ObjectState) map[string]bool {
	keys := make(map[string]bool, len(state.Records))
	for _, record := range state.Records {
		parent, hasParent := record.GetField("ParentId")
		objectValue, hasObject := record.GetField("SObjectType")
		if hasParent && hasObject {
			key := objectPermissionRecordKey(storageRecordKeyText(parent), storageRecordKeyText(objectValue))
			if key != "" {
				keys[key] = true
			}
		}
	}
	return keys
}

func objectPermissionRecordKey(parentID, objectName string) string {
	parentID = strings.ToLower(strings.TrimSpace(parentID))
	objectName = strings.ToLower(strings.TrimSpace(objectName))
	if parentID == "" || objectName == "" {
		return ""
	}
	return parentID + "\x00" + objectName
}

func fieldPermissionRecordExists(state storage.ObjectState, parentID, objectName, fieldName string) bool {
	return fieldPermissionRecordKeys(state)[fieldPermissionRecordKey(parentID, objectName, fieldName)]
}

func fieldPermissionRecordKeys(state storage.ObjectState) map[string]bool {
	keys := make(map[string]bool, len(state.Records))
	for _, record := range state.Records {
		parent, hasParent := record.GetField("ParentId")
		objectValue, hasObject := record.GetField("SObjectType")
		fieldValue, hasField := record.GetField("Field")
		if hasParent && hasObject && hasField {
			key := fieldPermissionRecordKey(storageRecordKeyText(parent), storageRecordKeyText(objectValue), storageRecordKeyText(fieldValue))
			if key != "" {
				keys[key] = true
			}
		}
	}
	return keys
}

func fieldPermissionRecordKey(parentID, objectName, fieldName string) string {
	parentID = strings.ToLower(strings.TrimSpace(parentID))
	objectName = strings.ToLower(strings.TrimSpace(objectName))
	fieldName = strings.ToLower(strings.TrimSpace(fieldName))
	if parentID == "" || objectName == "" || fieldName == "" {
		return ""
	}
	return parentID + "\x00" + objectName + "\x00" + fieldName
}

func storageRecordKeyText(value storage.Value) string {
	switch value.Kind {
	case storage.ValueID:
		return string(value.ID)
	case storage.ValueString:
		return value.String
	default:
		return ""
	}
}

func fieldPermissionObjectName(fieldName string) string {
	if idx := strings.IndexByte(fieldName, '.'); idx > 0 {
		return fieldName[:idx]
	}
	return ""
}

func storageIDValueEqualsText(value storage.Value, text string) bool {
	switch value.Kind {
	case storage.ValueID:
		return strings.EqualFold(string(value.ID), text)
	case storage.ValueString:
		return strings.EqualFold(value.String, text)
	default:
		return false
	}
}

func storageStringValueEqualsText(value storage.Value, text string) bool {
	switch value.Kind {
	case storage.ValueString:
		return strings.EqualFold(value.String, text)
	case storage.ValueID:
		return strings.EqualFold(string(value.ID), text)
	default:
		return false
	}
}

func normalizeOrgKeyPrefixes(org *storage.OrgState) {
	storage.EnsureUniqueKeyPrefixes(org)
}

func applyApexClassRecords(org *storage.OrgState, index typesys.Index, caches ...*sourceCache) {
	if org == nil {
		return
	}
	definition := storage.ObjectDefinition{
		APIName:   "ApexClass",
		Label:     "Apex Class",
		KeyPrefix: "01p",
		Fields: map[string]storage.Field{
			"Id":              {APIName: "Id", Label: "Record ID", Type: storage.FieldID},
			"Name":            {APIName: "Name", Label: "Class Name", Type: storage.FieldString},
			"NamespacePrefix": {APIName: "NamespacePrefix", Label: "Namespace Prefix", Type: storage.FieldString},
			"Body":            {APIName: "Body", Label: "Body", Type: storage.FieldString},
		},
	}
	storage.EnsureStandardObjectFields(&definition)
	state := org.Objects["ApexClass"]
	state.Definition = definition
	if state.Records == nil {
		state.SetRecords(make(map[storage.ID]storage.Record))
	}
	generator := storage.NewIDGenerator(map[string]string{"ApexClass": "01p"})
	sources := sourceCacheFor(caches)
	projectClassUnit := ""
	if index.Project.Root != "" {
		projectClassUnit = resource.ProjectApexClassSourceUnit(index.Project.Root)
	}
	for _, typ := range index.Types {
		if !typ.HasSourceSnapshot() || typ.Kind != apexast.DeclarationClass || strings.Contains(typ.Name, ".") {
			continue
		}
		id, err := generator.Next("ApexClass")
		if err != nil {
			continue
		}
		source := ""
		if typ.File != "" {
			if data, err := sources.read(typ.File); err == nil {
				source = data
			}
		}
		if apexClassBodyHiddenFromProject(index.Project.Namespace, typ) {
			source = ""
		}
		namespace := storage.NullValue()
		if typ.Namespace != "" {
			namespace = storage.StringValue(typ.Namespace)
		}
		sourceUnit := ""
		if !typ.Dependency {
			sourceUnit = projectClassUnit
		}
		state.PutRecord(id, storage.Record{
			ID:                 id,
			Object:             "ApexClass",
			MetadataSourceUnit: sourceUnit,
			Fields: map[string]storage.Value{
				"Name":                  {Kind: storage.ValueString, String: typ.Name},
				"NamespacePrefix":       namespace,
				"Body":                  {Kind: storage.ValueString, String: source},
				"ApiVersion":            storage.DecimalValue(cmp.Or(typ.RequestedAPIVersion, typ.EffectiveAPIVersion, "65.0")),
				"LengthWithoutComments": storage.IntegerValue(int64(len(source))),
			},
			// Native ApexClass rows carry deployment audit dates (apex_class_modified_dates):
			// never null and never after now. Use the deterministic seed stamp.
			System: storage.SystemFields{
				CreatedDate: apexClassSeedTimestamp, LastModifiedDate: apexClassSeedTimestamp, SystemModstamp: apexClassSeedTimestamp,
				CreatedByID: storage.ID(storage.DefaultUserID), LastModifiedByID: storage.ID(storage.DefaultUserID),
			},
		})
	}
	org.Objects["ApexClass"] = state
}

const apexClassSeedTimestamp = "2000-01-01T00:00:00Z"

func apexClassBodyHiddenFromProject(projectNamespace string, typ typesys.TypeSymbol) bool {
	if !typ.Dependency {
		return false
	}
	return !strings.EqualFold(strings.TrimSpace(projectNamespace), strings.TrimSpace(typ.Namespace))
}

type customApplicationMetadata struct {
	UIType string `xml:"uiType"`
	Label  string `xml:"label"`
}

func applyCustomApplicationRecords(org *storage.OrgState, p project.Project, readMetadata func(string) ([]byte, error)) {
	if org == nil || len(p.ApplicationFiles) == 0 {
		return
	}
	storage.EnsureStandardObject(org, "CustomApplication")
	storage.EnsureStandardObject(org, "AppMenuItem")
	apps := org.Objects["CustomApplication"]
	if apps.Records == nil {
		apps.SetRecords(make(map[storage.ID]storage.Record))
	}
	menu := org.Objects["AppMenuItem"]
	if menu.Records == nil {
		menu.SetRecords(make(map[storage.ID]storage.Record))
	}
	paths := append([]string(nil), p.ApplicationFiles...)
	sort.Strings(paths)
	appSeq := len(apps.Records) + 1
	menuSeq := len(menu.Records) + 1
	for _, path := range paths {
		developerName := applicationDeveloperName(path)
		if developerName == "" || customApplicationExists(apps, developerName) {
			continue
		}
		label := developerName
		lightningMenu := false
		if data, err := readMetadata(path); err == nil {
			var meta customApplicationMetadata
			if xml.Unmarshal(data, &meta) == nil {
				lightningMenu = p.Namespace == "" && strings.TrimSpace(meta.UIType) == "Lightning"
				if name := strings.TrimSpace(meta.Label); name != "" {
					label = name
				}
			}
		}
		appID := storage.ID(fmt.Sprintf("02u%012d", appSeq))
		menuID := storage.ID(fmt.Sprintf("0DS%012d", menuSeq))
		if lightningMenu {
			if org.Metadata.ApplicationMenuGrants == nil {
				org.Metadata.ApplicationMenuGrants = make(map[storage.ID][]storage.ID)
			}
			org.Metadata.ApplicationMenuGrants[storage.IDIdentityKey(appID)] = nil
		}
		appSeq++
		menuSeq++
		apps.PutRecord(appID, storage.Record{
			ID:     appID,
			Object: "CustomApplication",
			Fields: map[string]storage.Value{
				"DeveloperName": storage.StringValue(developerName),
				"Label":         storage.StringValue(label),
				"Name":          storage.StringValue(developerName),
			},
		})
		menu.PutRecord(menuID, storage.Record{
			ID:     menuID,
			Object: "AppMenuItem",
			Fields: map[string]storage.Value{
				"ApplicationId": storage.IDValue(appID),
				"Label":         storage.StringValue(label),
				"Name":          storage.StringValue(developerName),
				"Type":          storage.StringValue("TabSet"),
				"SortOrder":     storage.IntegerValue(int64(menuSeq - 1)),
			},
		})
	}
	org.Objects["CustomApplication"] = apps
	org.Objects["AppMenuItem"] = menu
}

func applicationDeveloperName(path string) string {
	name := filepath.Base(path)
	for _, suffix := range []string{".app-meta.xml", ".app"} {
		if strings.HasSuffix(name, suffix) {
			return strings.TrimSuffix(name, suffix)
		}
	}
	return strings.TrimSuffix(name, filepath.Ext(name))
}

func customApplicationExists(state storage.ObjectState, developerName string) bool {
	for _, record := range state.Records {
		if value, ok := record.GetField("DeveloperName"); ok && value.Kind == storage.ValueString && strings.EqualFold(value.String, developerName) {
			return true
		}
		if value, ok := record.GetField("Name"); ok && value.Kind == storage.ValueString && strings.EqualFold(value.String, developerName) {
			return true
		}
	}
	return false
}

type customNotificationTypeMetadata struct {
	Name        string `xml:"customNotifTypeName"`
	MasterLabel string `xml:"masterLabel"`
}

// The walk that finds notification types stays on the live tree, as the
// startup manifest walk does; each file found is read through read.
// ApplyProjectNotificationTypeRecords projects deployed notification type files on a fresh runtime.
func ApplyProjectNotificationTypeRecords(org *storage.OrgState, root string, read func(string) ([]byte, error)) {
	if org == nil || strings.TrimSpace(root) == "" {
		return
	}
	var files []string
	_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry == nil || entry.IsDir() {
			return nil
		}
		lower := strings.ToLower(filepath.ToSlash(path))
		if strings.HasSuffix(lower, ".notiftype-meta.xml") || strings.HasSuffix(lower, ".notiftype") {
			files = append(files, path)
		}
		return nil
	})
	if len(files) == 0 {
		return
	}
	storage.EnsureStandardObject(org, "CustomNotificationType")
	state := org.Objects["CustomNotificationType"]
	state.Definition = state.Definition.Clone()
	if state.Definition.Fields == nil {
		state.Definition.Fields = make(map[string]storage.Field)
	}
	for _, field := range []string{"DeveloperName", "MasterLabel"} {
		if _, ok := state.Definition.Fields[field]; !ok {
			state.Definition.Fields[field] = storage.Field{APIName: field, Type: storage.FieldString, Filterable: storage.BoolFlag(true)}
		}
	}
	if state.Records == nil {
		state.SetRecords(make(map[storage.ID]storage.Record))
	}
	sort.Strings(files)
	seq := len(state.Records) + 1
	for _, path := range files {
		developerName := notificationTypeDeveloperName(path)
		label := developerName
		if data, err := read(path); err == nil {
			var meta customNotificationTypeMetadata
			if xml.Unmarshal(data, &meta) == nil {
				if strings.TrimSpace(meta.MasterLabel) != "" {
					label = strings.TrimSpace(meta.MasterLabel)
				} else if strings.TrimSpace(meta.Name) != "" {
					label = strings.TrimSpace(meta.Name)
				}
			}
		}
		if developerName == "" || customNotificationTypeExists(state, developerName) {
			continue
		}
		id := storage.ID(fmt.Sprintf("0ML%012d", seq))
		seq++
		state.PutRecord(id, storage.Record{
			ID:     id,
			Object: "CustomNotificationType",
			Fields: map[string]storage.Value{
				"DeveloperName": storage.StringValue(developerName),
				"MasterLabel":   storage.StringValue(label),
			},
		})
	}
	org.Objects["CustomNotificationType"] = state
}

func notificationTypeDeveloperName(path string) string {
	name := filepath.Base(path)
	for _, suffix := range []string{".notiftype-meta.xml", ".notiftype"} {
		if strings.HasSuffix(name, suffix) {
			return strings.TrimSuffix(name, suffix)
		}
	}
	return strings.TrimSuffix(name, filepath.Ext(name))
}

func customNotificationTypeExists(state storage.ObjectState, developerName string) bool {
	for _, record := range state.Records {
		if value, ok := record.GetField("DeveloperName"); ok && value.Kind == storage.ValueString && strings.EqualFold(value.String, developerName) {
			return true
		}
	}
	return false
}

func schemaFromIndex(index typesys.Index) schema.Schema {
	return schema.Schema{Objects: append([]schema.Object(nil), index.Objects...)}
}

func triggerEventParts(event string) (string, string) {
	event = strings.ToLower(strings.ReplaceAll(event, " ", ""))
	for _, timing := range []string{"before", "after"} {
		if strings.HasPrefix(event, timing) {
			return timing, strings.TrimPrefix(event, timing)
		}
	}
	return "", ""
}

func compilePropertyAccessor(className, file string, member typesys.MemberSymbol, accessor apexast.Accessor, source, apiVersion string) (vm.Method, error) {
	body, err := extractMethodBody(source, accessor.BodyRange)
	if err != nil {
		return vm.Method{}, err
	}
	program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: apiVersion, PrefixStatementCandidates: true, TrimmedLines: trimmedBodyLines(source)})
	if err != nil {
		return vm.Method{}, err
	}
	method := vm.Method{
		Name:       className + "." + member.Name + "." + accessor.Kind,
		ReturnType: "void",
		Program:    program,
		ClassName:  className,
		IsStatic:   hasModifier(member.Modifiers, "static"),
		Access:     accessModifier(accessor.Modifiers),
		Modifiers:  accessor.Modifiers,
		File:       file,
		APIVersion: apiVersion,
		Line:       accessor.Range.Start.Line,
		Column:     accessor.Range.Start.Column,
	}
	if accessor.Kind == "get" {
		method.ReturnType = member.Type
	}
	if accessor.Kind == "set" {
		method.Params = []vm.Param{{Name: "value", Type: member.Type}}
	}
	return method, nil
}

func extractMethodSource(source string, r diagnostic.Range) (string, error) {
	text, err := extractSourceRange(source, r)
	if err != nil {
		return "", err
	}
	if open := strings.IndexByte(text, '('); open >= 0 && findMatchingParen(text, open) >= 0 {
		return text, nil
	}
	start, ok := sourceBytePosition(source, r.Start)
	if !ok {
		return "", fmt.Errorf("source range is unavailable")
	}
	lineStart := strings.LastIndexAny(source[:start], "\r\n")
	if lineStart < 0 {
		lineStart = 0
	} else {
		lineStart++
	}
	lineEnd := strings.IndexByte(source[start:], '{')
	if lineEnd < 0 {
		lineEnd = strings.IndexAny(source[start:], "\r\n")
	}
	if lineEnd < 0 {
		lineEnd = len(source) - start
	}
	return source[lineStart : start+lineEnd], nil
}

func extractSourceRange(source string, r diagnostic.Range) (string, error) {
	start, startOK := sourceBytePosition(source, r.Start)
	end, endOK := sourceBytePosition(source, r.End)
	if !startOK || !endOK {
		return "", fmt.Errorf("source range is unavailable")
	}
	if start < 0 || start >= len(source) || end <= start || end > len(source) {
		return "", fmt.Errorf("source range is unavailable")
	}
	return source[start:end], nil
}

func typeDeclarationSource(source string, r diagnostic.Range) (string, error) {
	text, err := extractSourceRange(source, r)
	if err != nil {
		return "", err
	}
	if typeHeaderHasDeclarationKeyword(typeHeader(text)) {
		return text, nil
	}
	start, startOK := sourceBytePosition(source, r.Start)
	end, endOK := sourceBytePosition(source, r.End)
	if !startOK || !endOK || start < 0 || start >= len(source) || end <= start || end > len(source) {
		return text, nil
	}
	lineStart := strings.LastIndexAny(source[:start], "\r\n")
	if lineStart < 0 {
		lineStart = 0
	} else {
		lineStart++
	}
	candidate := source[lineStart:end]
	if typeHeaderHasDeclarationKeyword(typeHeader(candidate)) {
		return candidate, nil
	}
	return text, nil
}

func typeHeaderHasDeclarationKeyword(header string) bool {
	for _, field := range strings.Fields(header) {
		switch strings.ToLower(field) {
		case "class", "interface", "enum":
			return true
		}
	}
	return false
}

func sourceBytePosition(source string, pos diagnostic.Position) (int, bool) {
	if pos.Offset < 0 {
		return 0, false
	}
	if pos.Offset > len(source) {
		return 0, false
	}
	return pos.Offset, true
}

func compileFieldInitializer(typeName, fieldName string, r diagnostic.Range, source string) (vm.Value, bool) {
	expr, ok := fieldInitializerExpr(fieldName, r, source)
	if !ok {
		return vm.Value{}, false
	}
	if expr == "" {
		return vm.Value{}, false
	}
	if !canEvaluateFieldInitializerEagerly(expr) {
		return vm.Value{}, false
	}
	return evaluateFieldLiteral(typeName, expr)
}

func evaluateFieldLiteral(typeName, expr string) (vm.Value, bool) {
	const resultName = "gladeFieldInitializerValue"
	program, err := vm.CompileAnonymous(typeName + " " + resultName + " = " + expr + ";")
	if err != nil {
		return vm.Value{}, false
	}
	machine := vm.New(nil)
	result, err := machine.Execute(program)
	if err != nil {
		return vm.Value{}, false
	}
	value, ok := result.Vars[resultName]
	return value, ok
}

// staticConstant tells whether a literal initializer of field makes it a
// constant. Salesforce fills a static final String with a string literal before
// any static code of the class runs. Every other static variable, final or not,
// is null until its own declaration is reached.
//
// NATIVE FinalLate FinParen FinObject FinConst TypeIntF testdata/conformance/static-initializer-order/org.tsv saved 50.0, 62.0, 67.0, 68.0
func staticConstant(field vm.Field) bool {
	return field.Static && !field.Property && hasModifier(field.Modifiers, "final") && strings.EqualFold(field.Type, "String")
}

// staticConstantValue gives the value of a constant whose literal is not folded
// because it holds punctuation or stands in parentheses.
func staticConstantValue(field vm.Field, r diagnostic.Range, source string) (vm.Value, bool) {
	if !staticConstant(field) {
		return vm.Null, false
	}
	expr, _ := fieldInitializerExpr(field.Name, r, source)
	for strings.HasPrefix(expr, "(") && strings.HasSuffix(expr, ")") {
		expr = strings.TrimSpace(expr[1 : len(expr)-1])
	}
	if !isStringLiteral(expr) {
		return vm.Null, false
	}
	return evaluateFieldLiteral(field.Type, expr)
}

// isStringLiteral tells whether expr is one string literal and nothing else.
func isStringLiteral(expr string) bool {
	if len(expr) < 2 || expr[0] != '\'' {
		return false
	}
	for i := 1; i < len(expr); i++ {
		switch expr[i] {
		case '\\':
			i++
		case '\'':
			return i == len(expr)-1
		}
	}
	return false
}

func canEvaluateFieldInitializerEagerly(expr string) bool {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return false
	}
	if strings.ContainsAny(expr, "().[]?:+-*/<>") {
		return false
	}
	return true
}

func compileFieldInitializerMethod(className, fieldName string, static bool, file string, r diagnostic.Range, source, apiVersion string) (vm.Method, bool) {
	expr, ok := fieldInitializerExpr(fieldName, r, source)
	if !ok || expr == "" {
		return vm.Method{}, false
	}
	program, err := vm.CompileAnonymousWithOptions(fieldName+" = "+expr+";", vm.CompileOptions{APIVersion: apiVersion})
	if err != nil {
		return vm.Method{}, false
	}
	name := className + ".<field_init>." + fieldName
	if static {
		name = className + ".<static_field_init>." + fieldName
	}
	return vm.Method{
		Name:       name,
		ReturnType: "void",
		Program:    program,
		ClassName:  className,
		IsStatic:   static,
		File:       file,
		APIVersion: apiVersion,
		Line:       r.Start.Line,
		Column:     r.Start.Column,
	}, true
}

func fieldInitializerExpr(fieldName string, r diagnostic.Range, source string) (string, bool) {
	fieldSource, err := extractSourceRange(source, r)
	if err != nil {
		return "", false
	}
	pattern := regexp.MustCompile(`\b` + regexp.QuoteMeta(fieldName) + `\b\s*=`)
	if !pattern.MatchString(fieldSource) {
		if stmt, ok := fieldDeclarationStatementSource(source, r); ok {
			fieldSource = stmt
		}
	}
	matches := pattern.FindAllStringIndex(fieldSource, -1)
	if len(matches) == 0 {
		return "", false
	}
	eq := matches[len(matches)-1][1]
	expr := strings.TrimSpace(fieldSource[eq:])
	expr = strings.TrimRight(expr, ";,")
	return strings.TrimSpace(expr), true
}

func fieldDeclarationStatementSource(source string, r diagnostic.Range) (string, bool) {
	start, ok := sourceBytePosition(source, r.Start)
	if !ok || start < 0 || start >= len(source) {
		return "", false
	}
	lineStart := strings.LastIndexAny(source[:start], "\r\n")
	if lineStart < 0 {
		lineStart = 0
	} else {
		lineStart++
	}
	stmtEnd := strings.IndexByte(source[start:], ';')
	if stmtEnd < 0 {
		return "", false
	}
	end := start + stmtEnd + 1
	if end <= lineStart || end > len(source) {
		return "", false
	}
	return source[lineStart:end], true
}

func methodShortName(name string) string {
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[i+1:]
	}
	return name
}

func methodParamKey(params []vm.Param) string {
	var b strings.Builder
	b.WriteString("#")
	for _, param := range params {
		b.WriteString(param.Type)
		b.WriteString(";")
	}
	return b.String()
}

func accessModifier(modifiers []string) string {
	for _, modifier := range modifiers {
		switch strings.ToLower(modifier) {
		case "public", "private", "protected", "global", "webservice":
			return strings.ToLower(modifier)
		}
	}
	return ""
}

func parseExtends(typeSource string) string {
	header := typeHeader(typeSource)
	fields := strings.FieldsFunc(header, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == ','
	})
	for i, field := range fields {
		if strings.EqualFold(field, "extends") && i+1 < len(fields) {
			return strings.TrimSpace(fields[i+1])
		}
	}
	return ""
}

func parseImplements(typeSource string) []string {
	header := typeHeader(typeSource)
	i := strings.Index(strings.ToLower(header), "implements")
	if i < 0 {
		return nil
	}
	raw := strings.TrimSpace(header[i+len("implements"):])
	raw = strings.TrimSuffix(raw, "{")
	var out []string
	for _, part := range strings.Split(raw, ",") {
		name := strings.TrimSpace(part)
		if name != "" {
			out = append(out, name)
		}
	}
	return out
}

func parseEnumValues(typeSource string) []string {
	open := strings.IndexByte(typeSource, '{')
	close := strings.LastIndexByte(typeSource, '}')
	if open < 0 || close <= open {
		return nil
	}
	// Comment punctuation cannot terminate the enum's member list.
	body := stripApexComments(typeSource[open+1 : close])
	if semi := strings.IndexByte(body, ';'); semi >= 0 {
		body = body[:semi]
	}
	var out []string
	for _, part := range strings.Split(body, ",") {
		name := strings.TrimSpace(part)
		if name != "" {
			out = append(out, name)
		}
	}
	return out
}

func typeHeader(typeSource string) string {
	if i := strings.IndexByte(typeSource, '{'); i >= 0 {
		return typeSource[:i]
	}
	return typeSource
}

func parseParams(methodSource string) ([]vm.Param, error) {
	open := -1
header:
	for i := 0; i < len(methodSource); i++ {
		switch methodSource[i] {
		case '\'':
			i = skipApexString(methodSource, i)
		case '/':
			if i+1 < len(methodSource) && methodSource[i+1] == '/' {
				i = skipLineComment(methodSource, i)
			} else if i+1 < len(methodSource) && methodSource[i+1] == '*' {
				i = skipBlockComment(methodSource, i)
			}
		case '{':
			break header
		case '(':
			open = i
		}
	}
	if open < 0 {
		return nil, fmt.Errorf("method parameter list is unavailable")
	}
	close := findMatchingParen(methodSource, open)
	if close < 0 {
		return nil, fmt.Errorf("method parameter list is incomplete")
	}
	raw := strings.TrimSpace(methodSource[open+1 : close])
	if raw == "" {
		return nil, nil
	}
	raw = stripApexComments(raw)
	parts := splitTopLevelCommas(raw)
	params := make([]vm.Param, 0, len(parts))
	for _, part := range parts {
		paramType, paramName, ok := parseParamTypeAndName(part)
		if !ok {
			return nil, fmt.Errorf("unsupported parameter %q", part)
		}
		params = append(params, vm.Param{
			Type:  paramType,
			Name:  paramName,
			Final: strings.EqualFold(strings.Fields(part)[0], "final"),
		})
	}
	return params, nil
}

func parseParamTypeAndName(part string) (string, string, bool) {
	part = strings.TrimSpace(part)
	for {
		fields := strings.Fields(part)
		if len(fields) == 0 || !strings.EqualFold(fields[0], "final") {
			break
		}
		part = strings.TrimSpace(strings.TrimPrefix(part, fields[0]))
	}
	end := len(part)
	i := end - 1
	for i >= 0 && isApexIdentifierPart(part[i]) {
		i--
	}
	if i == end-1 {
		return "", "", false
	}
	name := part[i+1:]
	typeName := strings.TrimSpace(part[:i+1])
	if typeName == "" || !isApexIdentifierStart(name[0]) {
		return "", "", false
	}
	return typeName, name, true
}

func isApexIdentifierStart(ch byte) bool {
	return ch == '_' || (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z')
}

func isApexIdentifierPart(ch byte) bool {
	return isApexIdentifierStart(ch) || (ch >= '0' && ch <= '9')
}

func stripApexComments(source string) string {
	var b strings.Builder
	b.Grow(len(source))
	for i := 0; i < len(source); i++ {
		if source[i] == '\'' {
			end := skipApexString(source, i)
			b.WriteString(source[i : end+1])
			i = end
			continue
		}
		if source[i] == '/' && i+1 < len(source) {
			switch source[i+1] {
			case '/':
				end := skipLineComment(source, i)
				for ; i <= end && i < len(source); i++ {
					if source[i] == '\r' || source[i] == '\n' {
						b.WriteByte(source[i])
					} else {
						b.WriteByte(' ')
					}
				}
				i--
				continue
			case '*':
				end := skipBlockComment(source, i)
				for ; i <= end && i < len(source); i++ {
					if source[i] == '\r' || source[i] == '\n' {
						b.WriteByte(source[i])
					} else {
						b.WriteByte(' ')
					}
				}
				i--
				continue
			}
		}
		b.WriteByte(source[i])
	}
	return b.String()
}

func findMatchingParen(source string, open int) int {
	depth := 0
	for i := open; i < len(source); i++ {
		switch source[i] {
		case '\'':
			i = skipApexString(source, i)
		case '/':
			if i+1 < len(source) && source[i+1] == '/' {
				i = skipLineComment(source, i)
			} else if i+1 < len(source) && source[i+1] == '*' {
				i = skipBlockComment(source, i)
			}
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func splitTopLevelCommas(raw string) []string {
	var parts []string
	start := 0
	angleDepth := 0
	for i, r := range raw {
		switch r {
		case '<':
			angleDepth++
		case '>':
			if angleDepth > 0 {
				angleDepth--
			}
		case ',':
			if angleDepth == 0 {
				parts = append(parts, raw[start:i])
				start = i + 1
			}
		}
	}
	parts = append(parts, raw[start:])
	return parts
}

func extractMethodBody(source string, bodyRange *diagnostic.Range) (string, error) {
	if bodyRange == nil {
		return "", fmt.Errorf("parser executable body range is unavailable")
	}
	start := bodyRange.Start.Offset
	end := bodyRange.End.Offset
	if start < 0 || start >= len(source) || end <= start || end > len(source) {
		return "", fmt.Errorf("parser executable body range is unavailable")
	}
	if source[start] != '{' || source[end-1] != '}' {
		return "", fmt.Errorf("parser executable body range does not bound a block")
	}
	bodyStart := start + 1
	return sourcePositionPrefix(source[:bodyStart]) + source[bodyStart:end-1], nil
}

// sourcePositionPrefix keeps the line ends of source and makes blanks of the
// bytes behind the last one.
func sourcePositionPrefix(source string) string {
	if strings.IndexByte(source, '\r') < 0 {
		lines, column := strings.Count(source, "\n"), len(source)-1-strings.LastIndexByte(source, '\n')
		return strings.Repeat("\n", lines) + strings.Repeat(" ", column)
	}
	var b strings.Builder
	lastLineStart := 0
	for i := 0; i < len(source); i++ {
		switch source[i] {
		case '\r':
			b.WriteByte('\r')
			if i+1 < len(source) && source[i+1] == '\n' {
				i++
				b.WriteByte('\n')
			}
			lastLineStart = i + 1
		case '\n':
			b.WriteByte('\n')
			lastLineStart = i + 1
		}
	}
	for i := lastLineStart; i < len(source); i++ {
		switch source[i] {
		case '\r', '\n':
			continue
		default:
			b.WriteByte(' ')
		}
	}
	return b.String()
}

func skipApexString(source string, start int) int {
	for i := start + 1; i < len(source); i++ {
		if source[i] == '\\' && i+1 < len(source) {
			i++
			continue
		}
		if source[i] == '\'' {
			if i+1 < len(source) && source[i+1] == '\'' {
				i++
				continue
			}
			return i
		}
	}
	return len(source) - 1
}

func skipLineComment(source string, start int) int {
	for i := start + 2; i < len(source); i++ {
		if source[i] == '\n' || source[i] == '\r' {
			return i
		}
	}
	return len(source) - 1
}

func skipBlockComment(source string, start int) int {
	for i := start + 2; i+1 < len(source); i++ {
		if source[i] == '*' && source[i+1] == '/' {
			return i + 1
		}
	}
	return len(source) - 1
}

// isTestSetup reports a @TestSetup method. With integration set (an
// @IntegrationTest class under the ApexIntegrationTests feature), @BeforeClass
// also counts: it runs once before the class methods, like @TestSetup, and its
// data is visible to every method. No row covers @BeforeClass elsewhere.
func isTestSetup(modifiers []string, integration bool) bool {
	for _, modifier := range modifiers {
		trimmed := strings.TrimPrefix(modifier, "@")
		if strings.EqualFold(trimmed, "TestSetup") || integration && strings.EqualFold(trimmed, "BeforeClass") {
			return true
		}
	}
	return false
}

// isIntegrationTestClass reports an @IntegrationTest class with the
// ApexIntegrationTests feature on.
func isIntegrationTestClass(featureOn bool, typ typesys.TypeSymbol) bool {
	return featureOn && hasModifier(typ.Modifiers, "IntegrationTest")
}

func isSeeAllDataTest(modifiers []string) bool {
	for _, modifier := range modifiers {
		normalized := strings.ToLower(strings.ReplaceAll(strings.TrimPrefix(modifier, "@"), " ", ""))
		if strings.HasPrefix(normalized, "istest(") && strings.Contains(normalized, "seealldata=true") {
			return true
		}
	}
	return false
}

func hasModifier(modifiers []string, expected string) bool {
	for _, modifier := range modifiers {
		if strings.EqualFold(strings.TrimPrefix(modifier, "@"), expected) {
			return true
		}
	}
	return false
}

func problem(kind, message string, testCase TestCase) *testreport.Problem {
	return &testreport.Problem{
		Type:    kind,
		Message: message,
		Stack: []testreport.StackFrame{{
			Symbol: testCase.ClassName + "." + testCase.MethodName,
			File:   testCase.File,
			Line:   testCase.Range.Start.Line,
			Column: testCase.Range.Start.Column,
		}},
	}
}

func problemFromError(err error, testCase TestCase) *testreport.Problem {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return problem("Canceled", err.Error(), testCase)
	}
	var runtimeErr *vm.RuntimeError
	if errors.As(err, &runtimeErr) {
		stack := make([]testreport.StackFrame, 0, len(runtimeErr.Stack))
		for _, frame := range runtimeErr.Stack {
			stack = append(stack, testreport.StackFrame{
				Symbol: frame.Symbol,
				File:   frame.File,
				Line:   frame.Line,
				Column: frame.Column,
			})
		}
		if len(stack) == 0 {
			stack = problem("RuntimeError", err.Error(), testCase).Stack
		}
		kind := runtimeErr.TestExceptionType()
		if runtimeErr.BuiltinUnexpectedException() {
			kind = "System.UnexpectedException"
		}
		if runtimeErr.PlatformFault && !runtimeErr.ReportsPlatformFaultType() {
			kind = ""
		} else if kind == "" {
			kind = "RuntimeError"
		} else if !runtimeErr.PlatformFault && !runtimeErr.ExceptionFromClassInstance() && !strings.Contains(kind, ".") {
			// Named test results qualify platform exceptions at the reporting boundary.
			if canonical, builtin := typesys.StandardExceptionName(kind); builtin {
				kind = "System." + canonical
			}
		}
		message := runtimeErr.Message
		detail := ""
		if kind == "System.QueryException" {
			// Keep generated SOQL context available without changing the
			// exception message Salesforce reports for the selected test.
			message = runtimeErr.ExceptionMessage()
			detail = strings.TrimSpace(strings.TrimPrefix(runtimeErr.Message, message))
		}
		var apexStackTrace string
		if runtimeErr.TestResultMessageOnly() {
			kind = ""
		} else {
			apexStackTrace = runtimeErr.TestApexStackTraceString()
		}
		if kind == "System.NullPointerException" ||
			(kind == "NullPointerException" && !runtimeErr.ExceptionFromClassInstance()) {
			// Named test results use the Apex diagnostic for null dereferences.
			if raw := runtimeErr.ExceptionMessage(); raw == "Attempt to de-reference a null object" {
				kind = "System.NullPointerException"
				message = raw
			}
		}
		return &testreport.Problem{
			Hint:           runtimeErr.PermissionHint,
			Type:           kind,
			Message:        message,
			Detail:         detail,
			Stack:          stack,
			ApexStackTrace: apexStackTrace,
		}
	}
	return problem("RuntimeError", err.Error(), testCase)
}
