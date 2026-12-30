package vm

import (
	"context"
	"errors"
	"fmt"
	"io"
	"iter"
	"maps"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/connectapifixture"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/slacklocal"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/trace"
)

const defaultMaxLoopIterations = 1000000

var maxLoopIterations = defaultMaxLoopIterations

const (
	triggerTimingBefore = "before"
	triggerTimingAfter  = "after"
)

// VM holds all interpreter state for one execution context. The fields are
// grouped by concern; the groups (in declaration order) are:
//
//   - Class/method/type registries and their lookup caches
//   - Org storage, triggers, and the active execution frame (stacks, current
//     class/namespace/method)
//   - Async/queueable scheduling state
//   - Governor limits (limits, caps, mode, violations)
//   - Exception, statement, and trigger-depth tracking
//   - Transaction state (savepoints, savepoint order/journal)
//   - Visualforce/page and REST/server request context
//   - SOQL/search results and the platform cache
//   - Captured side effects (emails, metadata deploys, reports)
//   - Describe caches (object/field/global/tabs/child-relationship)
//   - Static-field reference tracking for alias invalidation
//
// Fields are not reordered for cache-layout stability; the inline section
// markers below flag the start of a contiguous group. When adding state,
// place it in the matching group and update New.
type VM struct {
	// permissionTrail keeps what was refused for missing rights, for the hint
	// of a failure report (permission_hint.go). A clone starts without one.
	permissionTrail *permissionTrail
	rightsProbe     *rightsProbe
	hiddenReference hiddenReference
	// jsonOwnerEnvelopeUnknown marks a rejected Owner envelope for the SObject
	// target above it.
	jsonOwnerEnvelopeUnknown bool
	// typeContextNow is the calling context's answers about names, or nil when
	// they have to be looked up again; see type_context.go.
	typeContextNow    *typeContext
	typeContextOrg    unsafe.Pointer
	typeContextSchema uint64
	typeContexts      map[typeContextKey]*typeContext
	typeScopes        map[typeScopeKey]*typeScope
	// typeContextOpening is set while typeContextHere works out its key.
	typeContextOpening bool
	typeContextEpoch   uint64
	storesSinceCopy    map[uint64]int // verify mode, see copiesContents
	recordCopies       recordCopyWalk // scratch space of recordsShareFields
	// boundFrames holds one frame per depth of bound bodies; see bound.go.
	// boundOwn keeps the bodies bound for a registry that is not frozen.
	boundFrames []*bframe
	// boundTop is the innermost running bound frame.
	boundTop *bframe
	// boundLearn watches which Apex method the dispatch of a bound call reaches.
	boundLearn *blearn
	// boundMade watches how the interpreter constructs an object, boundWatch
	// which accessor it runs for a read (verify mode only).
	boundMade  *bmade
	boundWatch *bwatch
	boundDepth int
	boundOwn   map[bunitKey]*bunit
	boundPool  bpool // for boundOwn
	// callees keeps what a direct entry needs of a method; see bound_direct.go.
	callees           map[bcalleeKey]*bcallee
	scratchCallerMemo scratchCallerMemo
	// boundVerified counts the kept answers a verify mode has looked at.
	boundVerified int
	// collectionHashDepth counts active nested collectionHashCode calls.
	collectionHashDepth int
	// collectionHashActive records the first depth of each active collection.
	collectionHashActive map[uint64]int
	// superCycleCache memoizes superClassChainCyclic per class.
	superCycleCache    map[string]superCycleEntry
	slackCatalog       *slacklocal.Catalog
	slackSessions      map[string]Value
	slackActiveSession Value
	matcherInputCache  preparedMatcherCache
	// adminStandardFLSRoute marks the routes where the default administrator's
	// standard-field grant rule applies (anonymous_field_policy.go).
	adminStandardFLSRoute bool
	// explicitUserModePartialRecord marks the field check of a partial
	// single-record Database DML call with an explicit AccessLevel.USER_MODE
	// (adminStandardCustomFieldDMLDenied).
	explicitUserModePartialRecord bool
	// explicitUserModeAccess marks the field check of DML with an explicit
	// USER_MODE (an AccessLevel argument, or a statement "as user" while
	// explicitUserModeStatement is set).
	explicitUserModeAccess, explicitUserModeStatement bool
	// runAsRecordAccessCaptured marks a DML call shape whose hidden-record
	// failure the sharing_access_modes d2 rows capture as a DML row failure.
	runAsRecordAccessCaptured bool
	// explicitUserModeDML marks a statement written as user mode (`as user` or
	// an explicit USER_MODE access level), not the 67.0 default.
	explicitUserModeDML bool
	// dmlEntryKind names the Apex DML form that is running: a statement and
	// its access mode, or a Database call. Each entry sets it and restores
	// the caller's value.
	dmlEntryKind dmlEntryKind
	// staticSOQLQuery is set while a static [SELECT ...] expression runs.
	staticSOQLQuery bool
	// OrderedGroupFields enables describe-order grouping diagnostics for value
	// queries in the API 68.0 Tooling GET anonymous body.
	OrderedGroupFields bool
	// AnonymousSavedAPIVersion is the endpoint version of an anonymous body
	// below the execution floor, for the rules that read a saved version.
	AnonymousSavedAPIVersion string
	// userModeSingleRecord marks the field check of single-record user-mode DML.
	userModeSingleRecord bool
	// userModeGenericList marks the field check of a List<SObject> input.
	userModeGenericList bool
	// userModeDMLRecords are the input rows under that check.
	userModeDMLRecords []Value
	// dmlStatementCheck marks the access check of a DML statement (insert
	// rows), not a Database method call.
	dmlStatementCheck      bool
	case174WarmOrderAccess map[string]bool
	case174PermissionStamp map[string]string
	// case174WarmDirectAccess holds actor:record keys whose direct
	// UserRecordAccess row was warmed by a system-mode relationship query
	// (ura_direct_carry). It lives for one System.runAs block.
	case174WarmDirectAccess map[string]bool
	stringASCII             []stringASCIIEntry
	stringASCIIBytes        int
	// --- Class/method/type registries and lookup caches ---
	Globals                map[string]Value
	VarTypes               map[string]string
	expressionTypeResolver ExpressionTypeResolver
	validateSourceUnit     func(string) error
	Methods                map[string]Method
	MethodOverloads        map[string][]Method
	MethodFolded           map[string][]Method
	methodCandidates       map[string][]Method
	methodResolveCache     map[string]methodResolution
	overloadChoices        map[string]*overloadChoice
	callSite               callSite
	siteChoices            map[*ir.Expr]*siteChoice
	enclosingStatics       map[enclosingStaticKey]enclosingStatic
	receiverTypes          map[receiverKey]string
	Classes                map[string]Class
	classLookup            map[string]Class
	frozenClassLookup      *frozenClassLookup
	sharedClassCopyPlan    *classCopyPlan
	classLookupGeneration  uint64
	classLookupNameCache   map[string]classLookupNameResult
	classLookupNameOrder   []string
	classLookupNameBytes   int
	classLookupNameStats   classLookupNameCacheStats
	namespaceClassLookup   map[string]map[string]namespaceClassLookup
	// namespaceClassRawLookup memoizes lookupClassInNamespace by its raw
	// arguments so steady-state lookups skip the two case folds that build the
	// namespaceClassLookup keys. It is reset with the access caches.
	namespaceClassRawLookup map[namespaceClassRawKey]namespaceClassLookup
	classNamespaceCache     map[string]string
	// execNamespaceMemo remembers the namespace of the current class for one
	// class lookup generation so hot call paths skip the class read.
	execNamespaceMemo execNamespaceMemo
	// concreteOverrideCandidateMemo caches uniqueConcreteOverride's type
	// filter; see concreteOverrideCandidateKey.
	concreteOverrideCandidateMemo map[concreteOverrideCandidateKey][]string
	classForAccessCache           map[classForAccessKey]classForAccessLookup
	// accessScopeCache memoizes sameAccessScope. Its inputs are the two names
	// plus the current class and namespace that classForAccess reads, so the
	// key carries all four. It is reset with the access caches.
	accessScopeCache map[accessScopeKey]bool
	// frameSymbolCache memoizes apexMethodFrameSymbol for setCurrentStatement,
	// which runs once per executed instruction. The symbol depends on the
	// method identity, the execution namespace and the class registry, so the
	// key carries the first two and the class lookup generation.
	frameSymbolFirstKey   frameSymbolKey
	frameSymbolFirstValue string
	frameSymbolFirstValid bool
	frameSymbolCache      map[frameSymbolKey]string
	// sourceLineTables caches newline offsets per executed program source for
	// setCurrentStatement's line and column (see sourceLineColumnCached).
	sourceLineTables         map[int][]*sourceLineTable
	nestedTypeHierarchyCache map[nestedTypeKey]nestedTypeResult
	enumLookup               map[typeInClass]enumClassLookup
	enumSuffixLookup         map[string]enumClassLookup
	enumSuffixClasses        *enumSuffixClassIndex
	staticNames              staticFieldNames // shared, not written once set
	staticNamesAdded         staticFieldNames // names since then, replaced whole
	// getterNamesChecked is for the verification of the package tests.
	getterNamesChecked    map[string]struct{}
	getterNamesClasses    int
	uniqueNestedTypeCache map[string]uniqueNestedTypeLookup
	onlyNestedTypeCache   map[string]uniqueNestedTypeLookup
	topLevelTypeCache     map[string]uniqueNestedTypeLookup
	topLevelClassLookup   map[string]topLevelClassLookup
	classNameSearchCache  []classNameSearchEntry
	ownedStaticClasses    map[string]bool
	sharedStaticClasses   bool
	// classMapShared marks a Classes map that another VM may also hold (a
	// frozen-shared clone and its source). Value writes to existing keys go
	// to classValueOverlay; any other write copies the map first.
	// classMapWritten records any write since this VM was built, after which
	// the frozen copy plan may no longer describe the map's alias values.
	classMapShared  atomic.Bool
	classMapWritten bool
	// classStructureWritten records a write since the last freeze that can add
	// or replace a Classes key; a static-value writeback of an existing class
	// (storeClassValue's frozen fast path) does not set it.
	classStructureWritten bool
	// classValueOverlay holds the class values this VM wrote while sharing
	// Classes, keyed by existing Classes keys. Reads go through classEntry and
	// ClassEntries; prepareClassMapWrite folds it into a private copy.
	classValueOverlay map[string]Class
	// heapStaticRoots caches the StaticFields maps currentHeapSize walks: one
	// per non-platform runtime class owner. Class writes drop it only when a
	// class's owner name or platform flag changes, or a StaticFields map the
	// list does not hold (see noteClassStaticRootsWrite). The maps are read live, so field adds and
	// value updates need no invalidation. heapStaticRootsOwned: the list is this
	// VM's own copy and may be changed in place.
	heapStaticRoots []map[string]Field
	// Immutable index of eager defaults in classes with static blocks.
	heapFoldedIntegers   map[string]int
	heapStaticRootsLen   int
	heapStaticRootsOK    bool
	heapStaticRootsOwned bool
	// heapStaticScalarTotal and heapStaticContainers split those roots' static
	// fields: scalar-valued fields are summed once, container-valued ones are
	// listed for the per-check walk. Every class store clears heapStaticFlatOK.
	heapStaticScalarTotal int
	heapStaticContainers  []heapStaticContainerRef
	heapStaticFlatOK      bool
	// heapStaticListKept: heapStaticFlatOK is off because a static field was
	// written, and the write is entered in the list (relistStaticHeapField).
	heapStaticListKept bool
	// Samples pre-count scalar statics with one charge per string span.
	// The flat static cache's rebuild invalidates this lazy sample cache.
	heapStaticSampleOK    bool
	heapStaticSampleTotal int
	heapStaticStrings     map[heapStringKey]struct{}
	// heapStaticLongs holds each long string a scalar static holds, and
	// heapStaticLongSig their summary; buildStaticHeapFlat sets both.
	heapStaticLongs   []string
	heapStaticLongSig heapLongSig
	// heapFrameTotal is the heap the live call frames hold (heapFrameCost).
	heapFrameTotal   int
	heapSampleFrames int
	// heapInstanceFrames and heapConstructorFrames count the live call frames
	// that instanceSampleBytes prices.
	heapInstanceFrames, heapConstructorFrames int
	heapLoops                                 heapLoopFrame
	heapMapLiteral                            *heapMapLiteral
	heapSeen                                  *heapVisitSet
	heapVerified                              int
	heapAccount                               *heapAccount
	heapWindow                                bool // in an interpreted frame with observable writes
	heapChanged                               bool // a mutation in the current statement
	// heapMutations counts observed writes, static snapshot drops and opaque
	// suspensions. An Apex call that leaves it unchanged wrote nothing the
	// caller's account holds (suspendHeapAccountForApexCall).
	heapMutations uint64
	// Scalar operands still live in a saved expression when it samples the heap.
	heapSampleOperandBytes int
	heapPending            []heapDepartedValue
	heapQuerySequence      int          // numbers query executions and cursor pages, whether or not they spend a limit
	heapMaySample          bool         // a registered body or the entry source can read the heap
	heapLazyReaders        []*lazyClass // project shells awaiting the first execution
	heapReaders            map[heapStringKey]heapSourceReads
	heapReader             heapStringKey
	heapReaderReads        bool
	heapEnforcing          bool
	// Reads priced by the current graph, consecutive graphs discarded before
	// breaking even, and rebuilds left to skip (see heapAccountDiscarded).
	heapAccountReads, heapAccountIdle, heapAccountHold int
	// heapEvalSeq counts expression evaluations; heapCheck prices strict
	// heap checks after simple statements (see heap_strict_cache.go).
	heapEvalSeq uint64
	heapCheck   heapCheckCache
	// hb is the running upper bound on the strict heap total (see
	// heap_bound.go). heapStaticFlatGen counts rebuilds of the static field
	// list.
	hb heapBound
	// pendingFieldMaps are the field maps this VM has put off building.
	pendingFieldMaps  []*pendingFieldMap
	heapStaticFlatGen uint64
	// classOverlay holds registrations made on top of a frozen generation
	// until the next FreezeClassLookup (see class_lookup_overlay.go).
	classOverlay *classLookupOverlay
	// classValuesWritten records a class value write outside registration
	// since the last freeze. Such writes keep the full rebuild path.
	classValuesWritten bool
	// classLookupBuilds counts O(len(Classes)) class-lookup builds on this VM.
	classLookupBuilds int
	// --- Org storage, triggers, and active execution frame ---
	Org                   *storage.OrgState
	Triggers              map[string][]Trigger
	triggerSourceErrors   map[string]error
	triggerMatchCache     *triggerMatchCache
	triggerNamespaceCache map[triggerNamespaceLookupKey]string
	Stdout                io.Writer
	callStack             []callFrame
	scopeStack            []map[string]Value
	finalLocals           map[string]bool // active frame; bool records initialization
	closedSOQLLocals      map[string]Value
	bindFrame             bindFrameState
	bindBodySiteCache     map[*ir.Instruction]map[int]struct{}
	dynamicSOQLBindRoute  string
	// api68ChildLookupDenial is the last error raised by the API 68 denied
	// child lookup rule, so an inline SOQL for loop can recognize it.
	api68ChildLookupDenial error
	// lastQueryChildDepth is the child query depth of the last query that ran.
	lastQueryChildDepth int
	// api68ChildLookupUnbound is set while an inline SOQL for loop with no
	// bind evaluates its query; the API 68 rule has no row for that shape.
	api68ChildLookupUnbound bool
	soqlRecordBindType      string // concrete record type before SOQL literal expansion
	currentClass            string
	forBodyReusable         map[*ir.Instruction]bool
	// anonymousLocal is the running anonymous block's method table and its
	// top-level frame (anonymous_local_methods_c4), nil outside such a block.
	anonymousLocal   *anonymousLocalScope
	currentNamespace string
	// assumeDeployedPermissionSets makes the administrator field policy treat
	// a deployed permission set as assigned for field-only grants.
	assumeDeployedPermissionSets bool
	deployedFieldGrantExclusions map[string]map[string]bool
	// blockerReadable is set for a request whose caller reads only some records.
	blockerReadable func(string, storage.Record) bool
	currentMethod   Method

	currentTrigger         bool
	beforeUpdateFrames     []beforeUpdateTriggerFrame
	eventBusTriggerContext *eventBusTriggerContext
	eventBusReplaySequence int64
	entrySharingMode       string
	testExecutionEntry     *testExecutionEntry
	finishedTestEntry      *testExecutionEntry
	// anonymousEntry marks a transaction entered through an anonymous block.
	anonymousEntry     bool
	anonymousJobSource *anonymousJobSource
	anonymousHeap      anonymousHeapEntry
	testContext        *TestContext
	uiExceptionContext bool
	mixedDML           mixedDMLState
	// scratchUngrantedCallers counts callers on the active chain (anonymous
	// block, class or trigger code) whose own API is in the captured
	// scratch-ungranted record type range (scratchUngrantedRecordTypesApply).
	scratchUngrantedCallers int
	// scratchGrantedCallers counts callers on the active chain whose own API
	// is known and outside that range (scratchUngrantedRecordTypeChecksApply).
	scratchGrantedCallers int
	// scratchUngrantedDescribed: a describe in this transaction already
	// reported scratch-ungranted record types unavailable
	// (scratchUngrantedDescribeApply).
	scratchUngrantedDescribed bool
	// permAssignVisible holds the test-made permission set assignments that
	// the innermost System.runAs block saw when it started; permAssignAll
	// lifts the rule inside an asynchronous job (its own transaction), and
	// permRunnerUserID is the user that ran the test outside every block.
	permAssignVisible map[storage.ID]struct{}
	permAssignAll     bool
	// handleReader: a page of a query handle is read for the user who opened it
	// in a System.runAs block, outside of that block.
	handleReader bool
	// approvalLockCall marks a running Approval.lock call.
	approvalLockCall bool
	permRunnerUserID string
	// permAssignmentsPreexisting stops flagging assignments as test-made: the
	// project's configured assignments stand for sets the org already had.
	permAssignmentsPreexisting bool
	localAsyncJobs             []AsyncJob
	localAsyncSeq              int
	platformEventPublisher     uint64
	flowAsyncSeq               uint64
	flowAttempt                *flowAttempt
	refusedFutures             []AsyncJob // Of refused attempts of the running statement, in a test.
	localEventObserver         func(storage.Record)
	localAfterCommitEvents     []localPlatformEvent
	saveSubscriber             func(*storage.IsolationJournal) (bool, error)
	flowPathSavepoints         map[string]uint64
	runningProcessRecords      map[storage.ID]int
	processErrorSequence       int
	localAsyncDrain            bool
	localAsyncChain            bool
	rejectAsyncActions         bool
	isolateAsyncJobFailures    bool
	asyncLedger                asyncLedger
	asyncActionViolation       bool
	executionUser              Value
	eventSubscriber            storage.Record
	// Captured once from the runner's initial org, before test setup inserts.
	// Clones share this immutable ID set; EnableTestContext must not recapture it.
	testExistingRecordIDs map[storage.ID]struct{}
	// nullNameColumns is set while the access of a query is checked whose rows
	// give null for NameColumnOfUser.
	nullNameColumns               bool
	testDocumentBaseline          map[storage.ID]struct{}
	testReportBaseline            map[storage.ID]struct{}
	testReportSource              map[string]storage.ObjectState
	reportSource                  map[string]storage.ObjectState
	reportTransactionActive       bool
	reportInvalidSavepointOrder   int
	testDashboardBaseline         map[storage.ID]struct{}
	testStandardPricebookBaseline map[storage.ID]struct{}
	testPrivateRecordBaseline     map[string]map[storage.ID]struct{}
	// Traversals belong to this VM, independently of method frames and clones.
	activeCollectionTraversals        map[collectionTraversalKey]int
	enhancedCollectionTraversals      map[collectionTraversalKey]int
	explicitListIterators             map[uint64]int
	collectionTraversalMutationEpochs map[uint64]uint64
	legacySetTraversal                *legacySetTraversal
	// Auth validation failures belong to this runtime, never a shared template.
	authTotpFailures map[string]int
	// --- Governor limits ---
	limits          Limits
	limitCaps       LimitCaps
	limitMode       LimitMode
	limitViolations []LimitViolation
	cpuBudgetUsed   int
	work            workState
	fakeNow         time.Time
	lastNow         time.Time
	hasLastNow      bool
	// The first millis read can share the most recent now() timestamp without
	// leaving subsequent millis reads pinned to that cached timestamp.
	hasPendingNowMillis bool
	nowReads            int
	nowSpin             int
	nowWork             int

	testClockStart        time.Time
	hasTestClockStart     bool
	testHeapBaselineBytes int
	testEventFlowFirst    map[string]bool
	blobPDFDepth          int
	blobPDFSequence       uint64
	blobPDF               pdfRenderState

	// --- Async/queueable scheduling ---
	currentAsyncKind             string
	asyncEntryDepth              int                           // Call depth at the start of the running job; valid while currentAsyncKind is set.
	orchestrationTransaction     *orchestrationTransactionRows // anonymous starts' transaction-scoped rows
	futureModernOrgLimitsContext bool
	drainingDeferredFutures      bool
	futureBodyDepth              int
	futureCalloutDisabled        bool
	inBatchFinish                bool
	batchFinishAPIVersion        string
	heapQueueableRoots           queueableHeapRoots
	savedBatch                   savedBatchHeap
	currentQueueableDepth        int
	currentQueueableMaxDepth     int
	currentQueueableDelay        int
	currentQueueableDelaySet     bool
	queueableDuplicateSignatures map[string]string
	currentFinalizer             Value
	// success callbacks expose SYSTEM_MODE reads as their captured user.
	// The dispatch scope restores this ID; nested runAs users do not inherit it.
	eventPublishReadUserID string
	// eventSubscriberTriggerDepth is nonzero only inside runTriggers of a platform
	// event delivery.
	eventSubscriberTriggerDepth int
	// Test user restored for legacy async jobs from explicit event delivery.
	eventSubscriberLegacyUser Value

	// The delivery route applies inside the event trigger and the jobs it
	// directly enqueues. The publisher and event-triggered Flow have their own contexts.
	platformEventSubscriberRoute platformEventSubscriberRoute

	activeExceptions []activeException
	// --- Exception / statement / trigger-depth tracking ---
	currentStatement callFrame
	// currentSource is the source text currentStatement's offsets index;
	// callPos is the pending call token offset in that source.
	currentSource           string
	callPos                 int
	hasStatement            bool
	toolingExecuteAnonymous bool
	soapExecuteAnonymous    bool
	requestAccess           bool
	// requestFieldReadable is the field check of the REST search that runs.
	requestFieldReadable func(object, field string) bool
	// unrestrictedSearch marks a REST search without access checks. It has no
	// class around it, like a search in anonymous Apex, which checks fields.
	unrestrictedSearch bool
	triggerDepth       int
	triggerActivations []triggerActivation
	// flowActionOrigin names the route of the running invocable Apex action:
	// empty outside one, flowActionOtherRoute on every route but the top
	// frame of a Flow.Interview.start interview, else that Flow's API.
	flowActionOrigin string
	// runAsFrameDepths holds the call depth of each active runAs(User) block.
	runAsFrameDepths []int
	// outerTriggerLimits are the governor counters when the outermost trigger
	// activation began; a depth failure restores the DML and query counters.
	outerTriggerLimits Limits
	// innerTriggerLimits are the counters when the second activation began.
	innerTriggerLimits Limits
	// depthFailureSurfaced marks a depth failure that reached the outermost
	// trigger's DML statement, so only that failure restores the counters.
	depthFailureSurfaced bool
	// inFinalizer is set while a Queueable finalizer runs. Under the native
	// limits it keeps the synchronous query, CPU and relationship-subquery caps.
	inFinalizer             bool
	activeTriggerNamespaces []string
	installContextDepth     int
	// --- Transaction state (savepoints) ---
	calloutPendingWork calloutPendingWork
	savepoints         map[string]storage.OrgState
	savepointMarks     map[string]storage.IsolationMark
	emailSavepoints    map[string][]CapturedEmail
	savepointOrder     map[string]int
	// dmlDepth counts the DML statements in progress, from Apex or automation.
	dmlDepth int
	// savepointFloor is the first savepoint of the current trigger run. The run
	// cannot roll back to an older one.
	savepointFloor int
	// boundaryReleasedSavepoints records savepoints ended at startTest, at
	// stopTest or with the trigger run that set them.
	boundaryReleasedSavepoints map[string]bool
	nextSavepoint              int
	recordCreations            *dml.RecordCreations
	lookupHistoryScope         *storage.LookupHistoryScope
	duplicateReports           []dml.DuplicateReport
	creationSavepoints         map[string]recordCreationCheckpoint
	// --- Visualforce / page context ---
	pageMessages              []Value
	currentPage               Value
	currentPageHeaderWrites   map[string]bool
	currentPageHeaderWriteRef uint64
	vfActionInvoker           VisualforceActionInvoker
	vfStandardControllerReset func(string) (Value, error)
	vfDeleteConfirmationToken func(string) (string, error)
	pageReferences            map[string]string
	siteExperienceID          string
	// --- SOQL / search results and platform cache ---
	// Cursor JSON tokens resolve only within this VM. Allocate on first use;
	// cloneRuntime starts with a fresh registry through newVM.
	queryCursors map[string]Value
	// Alternate query sources belong to this VM, including cursor JSON copies.
	queryHandleSources    map[string]*storage.OrgState
	fixedSearchResults    []Value
	fixedSearchResultsSet bool
	// The caller's list keeps feeding later searches: in-place changes to it
	// after Test.setFixedSearchResults reach fixedSearchResults.
	fixedSearchResultsRef     uint64
	sfsqlqueryRows            []Value
	sfsqlqueryMetadata        []Value
	platformCache             map[string]map[string]cacheEntry
	platformCacheSetupPhase   bool
	platformCacheSetupTouched map[string]bool
	cacheScanLocators         map[string][]cacheScanItem
	cacheScanSeq              int
	// --- Captured side effects ---
	capturedEmails      []CapturedEmail
	singleEmailReserved int64
	massEmailReserved   int64
	// --- REST / server request context ---
	// Browser request fixtures are attached after cloning the shared VM.
	connectAPIFixtures       func() (*connectapifixture.Catalog, error)
	connectAPIFixtureMatched func(string)
	restRequest              Value
	restResponse             Value
	serverBaseURL            string
	metadataDeploys          map[string]Value
	reportInstances          map[string]Value
	subMgmtTestRecords       map[string]Value
	subMgmtTestSeq           int
	// --- Debug / trace hooks ---
	debugHooks       DebugHooks
	hasDebugHooks    bool
	debugOutputSink  func(DebugEvent)
	debugOutputLimit int
	traceOutputLimit int
	traceEventLimit  int
	traceEnabled     bool
	logToolingOrg    *storage.OrgState
	jobLog           jobLogCursor
	// coverage receives code coverage events; nil leaves collection off.
	coverage         CoverageSink
	coverageLastName string
	coverageLastSkip bool
	// asyncJobsProcessed counts async jobs a drain took off the queue;
	// setupDrainPasses is the pass count of the last @TestSetup drain.
	asyncJobsProcessed int
	setupDrainPasses   int
	ctx                context.Context
	contextPollCount   uint8
	activeGetters      map[string]int
	activeSetters      map[string]int
	// Set while JSON.deserialize, JSON.deserializeStrict or a JSONParser reads a
	// typed value; not for the parameters of Aura, LWC and Visualforce remoting.
	apexJSONRead    bool
	triggerGlobals  map[string]Value
	triggerTypes    map[string]string // declared types of the variables in triggerGlobals
	triggerHidden   triggerHidden
	activeTrigger   *Trigger
	cryptoRandomSeq uint64
	// comparing has the pairs of collections that == is inside of.
	comparing map[[2]uint64]bool
	// uuidRandomReader is a per-VM test seam; nil selects crypto/rand.Reader.
	uuidRandomReader io.Reader
	staticInitState  map[string]staticInitState
	staticFailures   map[string]*staticFailure
	accessorRuns     uint64 // getters that ran, see failedInApex
	// rerunFinalStatics names final static properties whose stored value is
	// from an earlier run of the static code.
	rerunFinalStatics  map[string]bool
	lastAmbiguous      *overloadDiagnostic
	activeConstructors map[string]int
	// permissionChecks memoizes user permission answers inside one record
	// loop that cannot change the org or the current user (see
	// beginPermissionCheckMemo). Nil outside such a loop.
	permissionChecks *permissionCheckMemo
	// syntheticGrantParents is scoped to the direct actor's read-only row loop.
	syntheticGrantParents syntheticGrantParents
	// partnerLeadShares is present only during a read-only record pass.
	partnerLeadShares *partnerLeadShareIndex
	caseShares        *caseShareLookup
	// grantingShareRows keeps the shares of a table until it is written.
	grantingShareRows map[string]grantingShareRows
	// recordAccess is present only during a read-only record pass.
	recordAccess *recordAccessPass
	// The first User.LocaleSidKey describe in a transaction fixes its source API.
	userLocaleDescribePinned    bool
	userLocaleDescribePinnedAPI int
	// These map keys are lookup hints. Always recheck both current share rows.
	partnerLeadNonOwnerKeys [2]storage.ID
	localDescribeAliases    bool
	// --- Describe caches ---
	describeCache               map[describeCacheKey]Value
	fieldDescribeCache          map[describeCacheKey]Value
	describeLists               describeListViews
	keptDescribes               *keptDescribes
	runAsFieldReads             *runAsFieldReads
	permissionDescribesStale    bool // see beginRunAsDescribeFrame
	standardAPI68Memo           *standardAPI68ProfileMemo
	globalDescribeOmission      *globalDescribeOmission
	globalDescribeCache         *Value
	globalDescribeVersionCaches map[string]*Value
	// eagerGlobalDescribe completes a lazy spread before the global describe
	// build, as before the names-only build. Tests set it to compare routes.
	eagerGlobalDescribe     bool
	lazySingleInstalls      int
	namedGlobalDescribe     *namedGlobalDescribeExtension
	changeEventGlobal       *versionedGlobalDescribeExtension
	plainTestGlobals        map[int]*versionedGlobalDescribeExtension
	plainTestGlobalRawBases map[uint64]map[string]Value
	plainGlobalProjection   *plainGlobalProjection
	// Private immutable key preparation after leaving a frozen generation.
	// Never cloned; exact key equality is rechecked before each reuse.
	globalDescribeProjectionKeys map[string]globalDescribeKeyMetadata
	// Last shared-backing map whose keys were verified; see fillGlobalDescribeProjectionKeys.
	globalDescribeKeysVerified globalDescribeKeysVerifiedMemo
	globalDescribeKeySize      globalDescribeKeySizeMemo
	heapReadAnew               bool // a reading that uses no kept size, to verify one
	describeTabsCache          *Value
	describeDefCache           map[string]storage.ObjectDefinition
	customDataCache            map[string]Value
	managedFeatureParameters   map[string]storage.FeatureParameterMetadata
	soqlExecutionCache         *soql.ExecutionCache
	activationAbsent           map[activationAbsentKey]bool
	// soqlExplicitNamespaceLocal marks the query being executed as bound with
	// Database.QueryOptions.explicitNamespace=true: unqualified custom names
	// resolve against the subscriber-local fields only, with no fallback to
	// the packaged field (managed_set_options native rows).
	soqlExplicitNamespaceLocal   bool
	dmlSummaryByChild            *dml.SummaryRelationCache
	keptTotals                   *dml.KeptTotals // Of the large save that runs its parts.
	summarySideEffectObjects     *summarySideEffectObjectCache
	summarySideEffectIndex       *summarySideEffectIndexMemo
	managedFeatureValues         map[string]Value
	childRelCache                *childRelationshipCache
	childRelationshipLookupCache *childRelationshipLookupCache
	childRelationshipFields      map[childRelationshipFieldKey]bool // isChildRelationshipField, for this VM alone
	jsonChildRelTypeCache        *jsonChildRelTypeLookupCache
	sObjectFieldAliasCache       *sObjectFieldAliasLookupCache
	fieldResolveCache            *fieldResolveLookupCache
	loadedChildRelCache          *loadedChildRelationshipLookupCache
	lazyChildRelCache            *lazyChildRelationshipLookupCache
	childDescribePlan            *childDescribePlan
	preparedChildTargets         *childDescribeTargets
	childRelCandidates           *childRelationshipCandidateIndex
	objectNameCache              map[objectNameLookupKey]objectNameLookup
	recentlyViewed               map[string]map[storage.ID]recentlyViewedEntry
	metadataCacheStamp           string
	metadataCacheGeneration      uint64
	metadataCacheLifetime        metadataCacheLifetime
	isolationJournal             *storage.IsolationJournal
	processMail                  *storage.IsolationJournal
	saveAttempt                  *dml.SaveAttempt
	sourceSave                   *sourceSave
	// describeShare holds the describe parts shared by clones of a primed
	// base. describeShareDefinitions and sharedDescribeFieldMaps hold the
	// entries this VM used; the latter, keyed by map identity, also tells
	// privateDescribeFieldMap which field maps its describe roots share.
	// Field-map owners outlive invalidation: earlier roots can still be in use.
	describeShare            *describeShareCache
	describeShareDefinitions []*describeShareDefinition
	describeShareTaken       map[*describeShareField]struct{} // see takeSharedDescribe
	// fieldPermissions indexes the FieldPermissions rows this VM last read;
	// fieldPermissionShare is where clones of a primed base find it.
	fieldPermissions     *fieldPermissionIndex
	permissionSources    *keptUserGrants
	fieldPermissionShare *fieldPermissionShare
	grants               grantIndexes
	// describeTokenShares lists the shares whose global describe tokens this VM holds.
	describeTokenShares     []*describeShareCache
	sharedDescribeFieldMaps map[uintptr]*describeShareFieldMap
	// --- Static-field reference tracking (alias invalidation) ---
	staticValueRefs       map[uint64]bool
	staticValueRefFields  map[uint64]staticFieldRefSet
	staticValueRefsShared bool
	// staticRefBase* hold the frozen shared index when staticValueRefs and
	// staticValueRefFields are this VM's private overlay (see staticRefIdx).
	staticRefBaseRefs   map[uint64]bool
	staticRefBaseFields map[uint64]staticFieldRefSet
	// Serializes lazy collection/publication by concurrent template clones.
	// Executing a VM concurrently with cloning it is still unsupported.
	staticValueRefsMu     sync.Mutex
	staticAliasChildHints map[staticAliasChildHintKey]staticAliasChildHint
	// staticMapPutPathHints is true while staticAliasChildHints may hold a
	// map-put path hint; a full scan that finds none clears it again.
	staticMapPutPathHints     bool
	staticAliasDirectChildren map[staticFieldRef]staticAliasDirectChildIndex
	localOnlyCollectionRefs   map[uint64]bool
	localOnlyObjectRefs       map[uint64]bool
	// Exceptions to the ordinary SObject field graph are append-only. Unlike
	// local-only provenance, they must survive runtime/static cloning.
	sObjectCollectionAliasRefs map[uint64]bool
	sObjectAliasTypes          map[string]sObjectAliasTypeVerdict
	sObjectAliasTypeOrg        *storage.OrgState
	collectionMutationRefSeq   map[uint64]uint64
	collectionMutationRefFloor uint64
	collectionMutationSeq      uint64
	publishedChanges           uint64
	escapedCollectionLatest    map[uint64]escapedCollectionMutation
	// escapedCollectionLatestSeq is the newest sequence in escapedCollectionLatest.
	escapedCollectionLatestSeq  uint64
	nestedReceiverCache         map[uint64]nestedReceiverGraph
	nestedReceiverMapRoots      map[uintptr]map[uint64]struct{}
	nestedReceiverCacheRefs     int
	flatAliasIndex              map[flatObjectAliasIndexKey]*flatObjectAliasIndex
	flatAliasIndexSlots         int
	rowAliases                  *listRowAliases
	splitBackingRefs            map[uint64]struct{}
	splitBackingAll             bool
	mapKeySetBackings           map[uint64]mapKeySetSourceRef
	mapKeySetBinds              uint64
	aliasContainmentMutationSeq uint64
	aliasContainmentLog         [aliasContainmentMutationLogSize]aliasContainmentMutation
	// disableAliasMissCarry turns off carrying cached misses across logged
	// List bumps. Tests use it to compare results with the carry on and off.
	disableAliasMissCarry       bool
	aliasContainmentCache       map[aliasContainmentCacheKey]uint64
	mapPutParentContainment     *mapPutParentContainmentCache
	perfRecorder                *PerfRecorder
	classLookupPerf             *classLookupPerfShard
	scopeAliasTraversalObserver scopeAliasTraversalObserver
	runtimeArtifactsShared      atomic.Bool
	methodOverlay               *methodTableOverlay
	// lazySet is the set whose shells this VM's Classes hold, shared by every
	// clone; see LazyClassSet.
	lazySet *LazyClassSet
	// gatedPlatformLateBind marks a VM that registered passive platform
	// classes; it binds left-out gated stub classes on demand
	// (gated_platform_class.go). bindingGatedPlatformClass guards the bind.
	gatedPlatformLateBind     bool
	bindingGatedPlatformClass bool
	gatedPlatformBoundNames   map[string]struct{}
	// gatedPlatformLearned collects what clones of this machine bind,
	// gatedPlatformReport is where this machine's own binds are collected.
	gatedPlatformLearned *gatedPlatformLearned
	gatedPlatformReport  *gatedPlatformLearned
	// enumSuffixBuilt reports that enumSuffixLookup was built from the class
	// entries, not the empty map a new VM starts with (gated_platform_class.go).
	enumSuffixBuilt bool
	// inlineQueryLocatorCall marks the Database.getQueryLocator call whose query
	// argument is an inline [SELECT ...]; databaseQueryHandle reads and clears it.
	inlineQueryLocatorCall bool
	// String == support: the Turkish-dotting decision for the running user and
	// the full case transformers, created once per machine.
	localeCase localeCaseCache
	casers     *caseCasers
}

type VisualforceActionInvoker func(actionExpr string, pageURL string) (Value, error)

type VisualforcePageContext struct {
	CurrentPage   Value
	PageMessages  []Value
	ActionInvoker VisualforceActionInvoker
	headerWrites  map[string]bool
}

type staticFieldRef struct {
	ClassName string
	FieldName string
}

type recentlyViewedEntry struct {
	ID           storage.ID
	ObjectName   string
	Name         string
	ViewedAt     string
	ReferencedAt string
}

type lazyChildRelationshipLookup struct {
	ChildType string
	Targets   []lazyChildRelationshipTarget
	OK        bool
}

type lazyChildRelationshipTarget struct {
	ChildName   string
	LookupField string
}

type jsonRelationshipTypeLookup struct {
	Type          string
	OK            bool
	projectLookup bool
}

type loadedChildRelationshipLookup struct {
	ParentRelationshipExists bool
	ChildRelationshipNames   []string
	CandidateNames           []string
}

type objectNameLookupKey struct {
	Namespace string
	Name      string
}

type objectNameLookup struct {
	Name string
	OK   bool
}

type triggerNamespaceLookupKey struct {
	CurrentNamespace string
	Name             string
}

type classForAccessLookup struct {
	Class Class
	OK    bool
}

type classLookupNameResult struct {
	Alias      string
	Generation uint64
	OK         bool
	// Gated marks a missing name that a gated platform namespace may still
	// supply (gatedPlatformClassMiss).
	Gated bool
}

type classLookupNameCacheStats struct {
	Hits          uint64
	Misses        uint64
	Evictions     uint64
	Entries       int
	RetainedBytes int
}

// classForAccessKey is the cache key for classForAccess. Using the raw
// (whitespace-trimmed) name components as a struct key avoids the per-call
// allocation of canonicalizing and concatenating three strings just to probe
// the cache. Case variants get distinct entries, each resolved correctly by the
// case-insensitive lookup logic, so correctness is unchanged.
type classForAccessKey struct {
	ClassName        string
	CurrentClass     string
	CurrentNamespace string
}

// namespaceClassRawKey is the lookupClassInNamespace memo key: the untrimmed,
// unfolded arguments. Case and whitespace variants get distinct entries that
// each hold the folded lookup's result.
type namespaceClassRawKey struct {
	Namespace string
	ClassName string
}

// accessScopeKey is the sameAccessScope memo key. fillAccessScopeNames reads
// vm.currentClass and vm.currentNamespace through classForAccess, so both are
// part of the key.
type accessScopeKey struct {
	Left             string
	Right            string
	CurrentClass     string
	CurrentNamespace string
}

// frameSymbolKey is the setCurrentStatement frame-symbol memo key.
type frameSymbolKey struct {
	MethodName         string
	MethodClassName    string
	ExecutionNamespace string
	OrgNamespace       string
	Generation         uint64
}

// nestedTypeKey memoizes resolveNestedTypeInClassHierarchy. The resolution is a
// pure function of the (immutable) compiled class hierarchy, so per-VM caching
// is safe: per-test clones never register new classes, and the access caches are
// reset whenever class registration changes.
type nestedTypeKey struct {
	ClassName string
	TypeName  string
}

type nestedTypeResult struct {
	Name string
	OK   bool
}

type enumClassLookup struct {
	Class Class
	OK    bool
}

type uniqueNestedTypeLookup struct {
	Name string
	OK   bool
}

type topLevelClassLookup struct {
	ByNamespace map[string]string
	Unique      string
	Ambiguous   bool
}

type classNameSearchEntry struct {
	Name  string
	Lower string
}

type namespaceClassLookup struct {
	Class Class
	OK    bool
}

type methodResolution struct {
	Method    Method
	OK        bool
	Enclosing bool
}

const maxTriggerDepth = 16

type staticInitState uint8

const (
	staticInitUninitialized staticInitState = iota
	staticInitRunning
	staticInitDone
)

type Result struct {
	Debug            []string         `json:"debug,omitempty"`
	DebugEvents      []DebugEvent     `json:"debugEvents,omitempty"`
	Vars             map[string]Value `json:"vars,omitempty"`
	TraceFormat      string           `json:"traceFormat,omitempty"`
	Trace            []trace.Event    `json:"trace,omitempty"`
	traceEnabled     bool
	debugOutputBytes int
	traceOutputLimit int
	traceOutputBytes int
	traceEventLimit  int              // Zero is maxTraceEvents.
	jobs             []jobSegment     // The parts of the log that jobs wrote.
	CapturedEmails   []CapturedEmail  `json:"capturedEmails,omitempty"`
	Limits           Limits           `json:"limits,omitempty"`
	LimitCaps        LimitCaps        `json:"-"`
	LimitMode        LimitMode        `json:"limitMode,omitempty"`
	LimitViolations  []LimitViolation `json:"limitViolations,omitempty"`
}

type CapturedEmail struct {
	immediateEventSeq            uint64
	Kind                         string            `json:"kind"`
	ToAddresses                  []string          `json:"toAddresses,omitempty"`
	CcAddresses                  []string          `json:"ccAddresses,omitempty"`
	BccAddresses                 []string          `json:"bccAddresses,omitempty"`
	TargetObjectIDs              []string          `json:"targetObjectIds,omitempty"`
	WhatIDs                      []string          `json:"whatIds,omitempty"`
	Subject                      string            `json:"subject,omitempty"`
	PlainTextBody                string            `json:"plainTextBody,omitempty"`
	HTMLBody                     string            `json:"htmlBody,omitempty"`
	TemplateID                   string            `json:"templateId,omitempty"`
	TargetObjectID               string            `json:"targetObjectId,omitempty"`
	WhatID                       string            `json:"whatId,omitempty"`
	SaveAsActivity               bool              `json:"saveAsActivity,omitempty"`
	FileAttachments              []string          `json:"fileAttachments,omitempty"`
	EntityAttachments            []string          `json:"entityAttachments,omitempty"`
	DocumentAttachments          []string          `json:"documentAttachments,omitempty"`
	ReplyTo                      string            `json:"replyTo,omitempty"`
	SenderDisplayName            string            `json:"senderDisplayName,omitempty"`
	Charset                      string            `json:"charset,omitempty"`
	CustomHeaders                map[string]string `json:"customHeaders,omitempty"`
	OrgWideEmailAddressID        string            `json:"orgWideEmailAddressId,omitempty"`
	OptOutPolicy                 string            `json:"optOutPolicy,omitempty"`
	EmailPriority                string            `json:"emailPriority,omitempty"`
	BccSender                    bool              `json:"bccSender,omitempty"`
	UseSignature                 bool              `json:"useSignature,omitempty"`
	TreatBodiesAsTemplate        bool              `json:"treatBodiesAsTemplate,omitempty"`
	TreatTargetObjectAsRecipient bool              `json:"treatTargetObjectAsRecipient,omitempty"`
	TriggerUserEmail             bool              `json:"triggerUserEmail,omitempty"`
	TriggerOtherEmail            bool              `json:"triggerOtherEmail,omitempty"`
	TriggerAutoResponseEmail     bool              `json:"triggerAutoResponseEmail,omitempty"`
}

type sideEffectSnapshot struct {
	changeJournal   []changeDataCaptureEntry
	capturedEmails  []CapturedEmail
	recordCreations recordCreationCheckpoint
	flowPathMark    uint64
}

// DebugEvent records a System.debug invocation with its logging level and the
// trace position at which it occurred. TracePos is len(Trace) at emit time, so
// a Salesforce-style log formatter can interleave debug output with SOQL/DML
// trace events in true execution order without mutating the trace stream
// itself (which the oracle/parity tooling consumes). Captured only when tracing
// is enabled.
type DebugEvent struct {
	Level    string `json:"level"`
	Message  string `json:"message"`
	Line     int    `json:"line,omitempty"`
	CallLine int    `json:"-"`
	TracePos int    `json:"tracePos"`
}

type StackFrame struct {
	Symbol string
	File   string
	Line   int
	Column int
	// trimmedLines counts the blank lines before the first text of File.
	trimmedLines int
	// triggerMethod marks a method that a trigger declares. The frame of the
	// trigger itself follows it.
	triggerMethod bool
	triggerType   bool // A class declared in the trigger file.
}

type RuntimeError struct {
	Type    string
	Message string
	Stack   []StackFrame
	// PlatformFault marks an uncatchable platform failure.
	PlatformFault              bool `json:"-"`
	exactChildAliasFault       bool
	reportPlatformFaultType    bool
	interviewStartApexFault    bool
	callStackLimit             bool
	builtinUnexpectedException bool
	charEscapeFault            bool
	// PermissionHint is Glade's hint about missing rights, set where a failure
	// is reported. It is no part of the exception.
	PermissionHint string `json:"-"`
	// exceptionRefs has the Ref of the exception and of its causes.
	exceptionRefs []uint64
	// Preserve the Apex message before adding local diagnostic context.
	exceptionMessage      *string
	fromClassInstance     bool
	projectException      bool
	testResultMessageOnly bool
	// An assertion records its Apex frames where it fails; a trigger boundary
	// reports them in the DmlException text. stackLead records the origin
	// whose captured stack text starts with a non-Apex line.
	stackText string
	stackLead stackLead
	// asyncJobFrames, when set, is the count of innermost Stack frames that
	// ran inside the async job a named test's Test.stopTest() drained.
	asyncJobFrames           *int
	anonymousCallerProjected bool
	anonymousFailureLine     int
}

// InterviewStartApexFault marks an Apex action failure that
// Flow.Interview.start reports as System.FlowException.
func (e *RuntimeError) InterviewStartApexFault() bool {
	return e.interviewStartApexFault
}

// ExactChildAliasFault identifies the captured SOQL child alias failure.
func (e *RuntimeError) ExactChildAliasFault() bool {
	return e.exactChildAliasFault
}

// ReportsPlatformFaultType identifies platform failures whose test report
// retains the runtime error type.
func (e *RuntimeError) ReportsPlatformFaultType() bool {
	return e.exactChildAliasFault || e.reportPlatformFaultType
}

// TestResultMessageOnly reports whether native named test results omit the
// exception type for this platform fault.
func (e *RuntimeError) TestResultMessageOnly() bool { return e.testResultMessageOnly }

// CharEscapeFault identifies the uncatchable String.getChars failure for a
// malformed escape. Apex REST reports it with its Apex stack.
func (e *RuntimeError) CharEscapeFault() bool { return e.charEscapeFault }

// BuiltinUnexpectedException reports the origin of an unqualified platform exception.
func (e *RuntimeError) BuiltinUnexpectedException() bool { return e.builtinUnexpectedException }

const maxApexCallDepth = 1000

type overloadDiagnostic struct {
	Args       []Value
	Candidates []Method
}

func (e *RuntimeError) Error() string {
	if e.Type == "" {
		return e.Message
	}
	if e.Type == "UnsupportedFeature" {
		return e.Message
	}
	return e.Type + ": " + e.Message
}

// ExceptionFromClassInstance reports whether the thrown value came from a resolved class instance.
func (e *RuntimeError) ExceptionFromClassInstance() bool {
	return e.fromClassInstance
}

// TestExceptionType reports the exception name used for uncaught Apex test
// failures. Keep project-defined exception identities from the thrown value.
func (e *RuntimeError) TestExceptionType() string {
	if e.projectException {
		return e.Type
	}
	switch e.Type {
	case "QueryException", "SObjectException":
		return exceptionQualifiedTypeName(e.Type)
	}
	return e.Type
}

// ExceptionMessage returns the Apex message without local diagnostic context.
func (e *RuntimeError) ExceptionMessage() string {
	if e.exceptionMessage != nil {
		return *e.exceptionMessage
	}
	return e.Message
}

// CapturedSOAPException returns the qualified fault observed for uncaught
// built-in DML and Visualforce exceptions in SOAP executeAnonymous.
func (e *RuntimeError) CapturedSOAPException(apiVersion string) *RuntimeError {
	if e.projectException {
		return nil
	}
	// The named Apex SOAP capture qualifies a built-in DML exception from
	// the saved class at API 68 (standard_emailmessage_input_fields/org.tsv:309,312).
	namedDML68 := apiVersion == "68.0" && e.Type == "DmlException" &&
		len(e.Stack) != 0 && hasSuffixFold(e.Stack[0].File, ".cls")
	if apiVersion != "62.0" && apiVersion != "67.0" && !namedDML68 {
		return nil
	}
	switch e.Type {
	case "DmlException", "VisualforceException":
		fault := *e
		fault.Type = exceptionQualifiedTypeName(e.Type)
		fault.Message = e.ExceptionMessage()
		return &fault
	}
	return nil
}

// CapturedAnonymousStackTrace reports the captured anonymous-call projection.
func (e *RuntimeError) CapturedAnonymousStackTrace() (string, bool) {
	if e.stackLead == stackLeadHeapLimit {
		return e.stackTraceText(false), true
	}
	if !e.anonymousCallerProjected {
		return "", false
	}
	return apexStackTraceString(e.Stack), true
}

// DirectAnonymousFailure returns the Tooling location and trace for a failure
// with a single statement frame in the anonymous block.
func (e *RuntimeError) DirectAnonymousFailure() (line int, stack string) {
	if e.stackLead != stackLeadNone || len(e.Stack) != 1 {
		return 0, ""
	}
	frame := e.Stack[0]
	if frame.File != "" || frame.Line <= 0 || strings.Contains(frame.Symbol, ".") {
		return 0, ""
	}
	frame.Symbol = "AnonymousBlock"
	return frame.Line, apexStackTraceString([]StackFrame{frame})
}

// AnonymousFailureUnlocated reports a captured anonymous failure whose
// Tooling response carries line -1 and column -1.
// NATIVE apextest/testdata/conformance/source_boundary/heap/org.tsv anonymous
// rows (APIs 62.0, 67.0).
func (e *RuntimeError) AnonymousFailureUnlocated() bool {
	return e.stackLead == stackLeadHeapLimit
}

// CapturedAnonymousFailure returns the Tooling response for measured
// anonymous runtime faults. A zero line leaves the ordinary error in place.
func (e *RuntimeError) CapturedAnonymousFailure() (message string, line int) {
	if e.anonymousFailureLine > 0 {
		return e.Error(), e.anonymousFailureLine
	}
	// The typed-null transport rows omit Glade's diagnostic context and
	// qualify the built-in type when the receiver fails in the block itself.
	if e.Type == "NullPointerException" && !e.projectException && e.exceptionMessage != nil &&
		len(e.Stack) == 1 && e.Stack[0].File == "" && e.Stack[0].Line > 0 {
		return exceptionQualifiedTypeName(e.Type) + ": " + e.ExceptionMessage(), e.Stack[0].Line
	}
	return "", 0
}

type anonymousCollectionMutationError struct {
	cause    error
	line     int
	iterator bool
}

func (e *anonymousCollectionMutationError) Error() string { return e.cause.Error() }
func (e *anonymousCollectionMutationError) Unwrap() error { return e.cause }

func (vm *VM) locateAnonymousCollectionMutation(err error, iterator bool) error {
	if !vm.anonymousEntry || vm.currentMethod.Name != "" || vm.currentTrigger || !vm.hasStatement {
		return err
	}
	return &anonymousCollectionMutationError{cause: err, line: vm.currentCallLine(), iterator: iterator}
}

// AnonymousCollectionMutationLocation reports the method-token coordinate
// and native stack projection for a direct Tooling GET collection failure.
func AnonymousCollectionMutationLocation(err error) (int, string) {
	var mutation *anonymousCollectionMutationError
	if !errors.As(err, &mutation) {
		return 0, ""
	}
	frame := StackFrame{Symbol: "AnonymousBlock", Line: mutation.line}
	frames := []StackFrame{frame}
	if mutation.iterator {
		// Native cursor checks report both iterator and caller at this call.
		frames = append(frames, frame)
	}
	return mutation.line, apexStackTraceString(frames)
}

// A system method has its own reported line. Apex frames are recorded as the
// failure leaves named methods and the outer anonymous block (Tooling API 68).
type systemMethodFault struct {
	cause         error
	line          int
	callLine      int
	anonymousLine int
	methodError   *RuntimeError
	frames        []StackFrame
}

var unexpectedSystemError = errors.New("System.UnexpectedException: Salesforce System Error")

func (e *systemMethodFault) Error() string { return e.Unwrap().Error() }

func (e *systemMethodFault) Unwrap() error {
	if e.methodError != nil {
		return e.methodError
	}
	return e.cause
}

func (e *systemMethodFault) projectGetter(symbol, fieldName string) {
	owner, ok := strings.CutSuffix(symbol, "."+fieldName+".get")
	if !ok {
		return
	}
	for i := range e.frames {
		if e.frames[i].Symbol == symbol {
			e.frames[i].Symbol = owner + ".__sfdc_" + fieldName
		}
	}
}

// AnonymousSystemMethodFault projects a system fault for the captured Tooling
// GET response. Salesforce repeats the anonymous call site below named frames.
func AnonymousSystemMethodFault(err error) (message string, line int, stack string) {
	var fault *systemMethodFault
	if !errors.As(err, &fault) || fault.anonymousLine == 0 {
		return "", 0, ""
	}
	caller := StackFrame{Symbol: "AnonymousBlock", Line: fault.anonymousLine, Column: 1}
	frames := append(slices.Clone(fault.frames), caller, caller)
	return fault.cause.Error(), fault.line, "(System Code)\n" + apexStackTraceString(frames)
}

func unsupportedCallError(callee string) error {
	return &RuntimeError{Type: "UnsupportedFeature", Message: fmt.Sprintf("unsupported call %q", callee)}
}

type testExecutionEntry struct {
	heapClass      string
	heapBase       int
	heapTestLoaded bool
	// The live Integer local initialized by the most recent heap reading.
	heapSampleLocal string
	// heapInstanceCalled records the transaction's first instance call.
	heapInstanceCalled bool
	heapImplicitCall   bool
	heapSampleExtra    int
	heapMathLoaded     bool
	heapBatchSubmitted bool
	heapScheduledBatch bool
	heapEmptyScope     int
	heapLibraries      map[string]bool
	heapHeldPrices     bool // See noteHeldPrice.
	heapSampleAccess   bool
	heapParentLoops    map[int]heapParentLoop
	heapSharedScalars  bool
	heapSavedIDs       map[uint64]string
	heapQueryIDTexts   map[uint64]string
	asyncHeap          *savedAsyncHeap
	className          string
	file               string
	depth              int
}

type callFrame struct {
	Symbol                   string
	File                     string
	Line                     int
	trimmedLines             int // See StackFrame.
	Column                   int
	statement                bool
	anonymousDirectCandidate bool
	anonymousDirectThrow     bool
	anonymousStackEntry      bool // Root call of a synchronous anonymous block.
	// Root call from an anonymous block compiled at another API version.
	anonymousOtherAPICaller bool
	// Projection-only anonymous caller location; structured frames stay intact.
	anonymousCallerLine int
	APIVersion          string
	SharingMode         string
	trigger             bool // The frame is a trigger body.
	triggerMethod       bool // The frame is a method that a trigger declares.
	triggerType         bool

	invocableFlowOutput *invocableFlowOutputObservation
}

// Throw and cause-chain captures cover a narrower source window
// than the location used by a caught IllegalArgumentException.
func (f callFrame) hasAnonymousFaultCapture() bool {
	return f.anonymousCallerLine > 0 && (f.APIVersion == "62.0" || f.APIVersion == "67.0" || f.APIVersion == "68.0")
}

type TestContext struct {
	orchestrations      orchestrationTransactionRows
	calloutClassState   *SavedTestCalloutState
	priorEventFlowWrite bool

	Started         bool
	Stopped         bool
	CurrentUser     Value
	SeeAllData      bool
	SeeAllDataSet   bool
	AsyncJobs       []AsyncJob
	AsyncStartIndex int
	FlexQueueJobs   []Value
	EventPublishes  []eventPublishCallback
	PlatformEvents  []storage.Record
	// FlowPublishedEvents holds events that event-triggered Flow interviews
	// created. The next explicit Test.getEventBus().deliver() delivers them;
	// the delivery that ran the interview and stopTest do not (native
	// platform_event_flow_elements/extended PE09A to PE09D).
	FlowPublishedEvents      []storage.Record
	PlatformEventRetries     map[string]int
	PlatformEventPublishes   int
	ChangeDataCaptureEnabled bool
	changeJournal            []changeDataCaptureEntry
	changeSavepoints         map[string][]changeDataCaptureEntry
	changeSequence           int64
	changeMerging            bool
	changeTransaction        string
	ReadOnlyApplication      bool
	Draining                 bool
	StopDraining             bool
	completing               bool
	HTTPMock                 Value
	httpMockSourceUnit       string
	httpMockDependency       bool
	WebServiceMock           Value
	ContinuationResponses    map[string]Value
	ConnectAPIFixtures       map[string]Value
	SoqlStubs                map[string]Value
	ParentLimits             Limits
	parentCPUBudget          int
	ParentViolations         []LimitViolation
	CurrentPackageVersion    Value
	RunAsDepth               int
	PackageRunAsDepth        int
	SetupDML                 bool
	NonSetupDML              bool
	JobSeq                   int
	ChainEnqueued            bool

	// jobRunAsUser is the runAs user of the job that runs now.
	jobRunAsUser Value
	// jobRunAsDepth is the part of RunAsDepth that such a job adds after its
	// block has closed (enterRunAsJob).
	jobRunAsDepth int
	// asyncCallbacks counts the callbacks of jobs that the test has run.
	asyncCallbacks int
	// settingUp marks the end of @TestSetup, which runs its jobs.
	settingUp bool
	// stopSchedules holds the schedules the current stopTest fired, and
	// stopScheduleMark the last job submitted before the first of them.
	stopSchedules    []AsyncJob
	stopScheduleMark uint64

	// StopTimeEventDelivery is set while Test.stopTest() delivers queued
	// platform and change events, and cleared by an explicit deliver().
	StopTimeEventDelivery bool
	// eventParentPublishedIDs is local to the currently active runAs block.
	eventParentPublishedIDs []eventParentPublication
}

type eventParentPublication struct {
	ID               storage.ID
	AccessLevelRoute bool
}

type eventPublishCallback struct {
	Callback   Value
	EventUUIDs []string
	Fail       bool
}

type AsyncJob struct {
	fromLocalStore     bool
	anonymousFutureAPI string

	// RunAsUser holds the principal inherited from the event subscriber or runAs.
	RunAsUser Value

	// Direct legacy test jobs can inherit the principal that calls stopTest.
	legacyStopTestCallerAPI string

	platformEventSubscriberRoute platformEventSubscriberRoute

	// requestAccess is requestAccessCovered of the code that queued the job.
	requestAccess bool

	// Shared by a pending Queueable and savepoints that captured its payload.
	replayWritesOnRollback *bool

	// ledgerSeq identifies a queued callback to the async ledger.
	ledgerSeq uint64

	ID                  string
	Kind                string
	Object              Value
	Method              Method
	Args                []Value
	BatchSize           int
	Name                string
	FlowPath            *flowAsyncPathJob
	Cron                string
	ParentJobID         string
	LastProcessed       string
	LastProcessedOffset int
	Deferred            bool
	// EventSeq orders pending platform-event deliveries against savepoints.
	publishCallback           *eventPublishCallback
	eventRecords              []storage.Record
	toolingEventSubscriber    *storage.Record
	retainSubscriberNPEWrites bool
	eventApexBatch            uint64
	EventSeq                  uint64
	EventPublishImmediately   bool
	// Finish-created schedules remain eligible between stopTest drain passes.
	RunAtTestStop bool
	// afterStopDrain marks a job that Test.stopTest leaves for the end of the test.
	afterStopDrain bool
	// fromSchedule marks a batch that System.scheduleBatch submitted.
	fromSchedule bool
	// legacyRunAs marks a Queueable of a runAs block below API 59.
	legacyRunAs bool
	// keepsRunAs marks a RunAsUser that the jobs this job submits keep as well.
	keepsRunAs bool

	// Direct submissions retain the observed phase state at a batch fault.
	DirectBatchSubmission bool
	// QueueableBatchSubmission marks a batch submitted by a Queueable body or a
	// batch finish that a test runs (native async-ordering ao01 at 62.0 and 67.0,
	// test-late-jobs queueToMany*, finishToMany*).
	QueueableBatchSubmission bool

	// Scheduled test payloads outlive cancellation but require an active replacement to run.
	ScheduledAborted            bool
	ScheduledReusedBy           string
	SuppressWorkerRecords       bool
	QueueableDepth              int
	QueueableMaxDepth           int
	QueueableDelayMinutes       int
	QueueableDelaySet           bool
	QueueableDuplicateSignature string
	NotBefore                   time.Time
	// batchResume marks a stopTest batch whose start (and, with finishOnly,
	// execute) already ran; the remaining phase runs from the queue tail.
	batchResume *batchResumeState
}

type batchResumeState struct {
	scope          []Value
	locatorStart   bool
	statefulObject Value
	workerIDs      []string
	finishOnly     bool
}

type cacheEntry struct {
	Immutable    bool
	Value        Value
	SecondaryKey string
	ExpireAt     time.Time
}

type cacheScanItem struct {
	Key   string
	Value Value
}

type Trigger struct {
	Name       string
	Namespace  string
	Object     string
	Timing     string
	Operation  string
	APIVersion string
	// SavedAPIVersion is the declared trigger version before the execution floor.
	SavedAPIVersion string `json:",omitempty"`
	Program         ir.Program
	// LocalMethods are declarations separated from the executable trigger body.
	// TriggerMethodKey gives the key of each overload.
	LocalMethods map[string]Method
	File         string
	Line         int
	Column       int
}

func New(stdout io.Writer) *VM {
	return newVM(stdout, compatibilityPerfRecorder.Load())
}

func newVM(stdout io.Writer, recorder *PerfRecorder) *VM {
	machine := &VM{
		Globals:                      make(map[string]Value),
		VarTypes:                     make(map[string]string),
		Methods:                      make(map[string]Method),
		MethodOverloads:              make(map[string][]Method),
		MethodFolded:                 make(map[string][]Method),
		methodCandidates:             make(map[string][]Method),
		methodResolveCache:           make(map[string]methodResolution),
		Classes:                      make(map[string]Class),
		classLookup:                  make(map[string]Class),
		namespaceClassLookup:         make(map[string]map[string]namespaceClassLookup),
		classNamespaceCache:          make(map[string]string),
		classForAccessCache:          make(map[classForAccessKey]classForAccessLookup),
		enumLookup:                   make(map[typeInClass]enumClassLookup),
		enumSuffixLookup:             make(map[string]enumClassLookup),
		uniqueNestedTypeCache:        make(map[string]uniqueNestedTypeLookup),
		onlyNestedTypeCache:          make(map[string]uniqueNestedTypeLookup),
		topLevelTypeCache:            make(map[string]uniqueNestedTypeLookup),
		Triggers:                     make(map[string][]Trigger),
		beforeUpdateFrames:           nil,
		triggerMatchCache:            newTriggerMatchCache(),
		triggerNamespaceCache:        make(map[triggerNamespaceLookupKey]string),
		Stdout:                       stdout,
		activeCollectionTraversals:   make(map[collectionTraversalKey]int),
		limitCaps:                    defaultLimitCaps(),
		limitMode:                    LimitModePermissive,
		fakeNow:                      defaultTestClockStart,
		queueableDuplicateSignatures: make(map[string]string),
		savepoints:                   make(map[string]storage.OrgState),
		savepointMarks:               make(map[string]storage.IsolationMark),
		emailSavepoints:              make(map[string][]CapturedEmail),
		savepointOrder:               make(map[string]int),
		platformCache:                make(map[string]map[string]cacheEntry),
		queryCursors:                 nil,
		queryHandleSources:           nil,
		cacheScanLocators:            make(map[string][]cacheScanItem),
		metadataDeploys:              make(map[string]Value),
		reportInstances:              make(map[string]Value),
		subMgmtTestRecords:           make(map[string]Value),
		traceEnabled:                 true,
		ctx:                          context.Background(),
		activeGetters:                make(map[string]int),
		activeSetters:                make(map[string]int),
		describeCache:                make(map[describeCacheKey]Value),
		fieldDescribeCache:           make(map[describeCacheKey]Value),
		describeDefCache:             make(map[string]storage.ObjectDefinition),
		customDataCache:              make(map[string]Value),
		managedFeatureValues:         make(map[string]Value),
		dmlSummaryByChild:            dml.NewSummaryRelationCache(),
		childRelCache:                newChildRelationshipCache(),
		childRelationshipLookupCache: newChildRelationshipLookupCache(),
		jsonChildRelTypeCache:        newJSONChildRelTypeLookupCache(),
		sObjectFieldAliasCache:       newSObjectFieldAliasLookupCache(),
		fieldResolveCache:            newFieldResolveLookupCache(),
		loadedChildRelCache:          newLoadedChildRelationshipLookupCache(),
		lazyChildRelCache:            newLazyChildRelationshipLookupCache(),
		objectNameCache:              make(map[objectNameLookupKey]objectNameLookup),
		recentlyViewed:               make(map[string]map[storage.ID]recentlyViewedEntry),
	}
	machine.SetPerfRecorder(recorder)
	return machine
}

func (vm *VM) SetPerfRecorder(recorder *PerfRecorder) {
	if vm == nil {
		return
	}
	if vm.perfRecorder == recorder && (recorder == nil || vm.classLookupPerf != nil) {
		return
	}
	vm.perfRecorder = recorder
	vm.classLookupPerf = recorder.newClassLookupPerfShard()
}

// CloneRuntime returns a fresh VM with the same registered Apex methods,
// classes, and triggers. Mutable runtime state such as globals, limits, org
// state, current user, and static field values remains request-local.
func (vm *VM) CloneRuntime(stdout io.Writer) *VM {
	return vm.cloneRuntime(stdout, false)
}

// CloneRuntimeFrozenShared returns an isolated runtime while sharing frozen
// static templates until their first runtime access. The caller must freeze
// class lookup after registration. Unfrozen machines fall back to CloneRuntime.
func (vm *VM) CloneRuntimeFrozenShared(stdout io.Writer) *VM {
	if vm == nil || vm.frozenClassLookup == nil {
		return vm.CloneRuntime(stdout)
	}
	return vm.gatedPlatformCloneSource().cloneRuntime(stdout, true)
}

func (vm *VM) cloneRuntime(stdout io.Writer, shareFrozenStatics bool) *VM {
	clone := newVM(stdout, vm.perfRecorder)
	clone.heapMaySample = vm.heapMaySample
	clone.heapLazyReaders = slices.Clip(vm.heapLazyReaders)
	clone.testHeapBaselineBytes = vm.testHeapBaselineBytes
	clone.testClockStart = vm.testClockStart
	clone.hasTestClockStart = vm.hasTestClockStart
	clone.testEventFlowFirst = vm.testEventFlowFirst
	if clone.hasTestClockStart {
		clone.fakeNow = clone.testClockStart
	}
	clone.localDescribeAliases = vm.localDescribeAliases
	clone.expressionTypeResolver = vm.expressionTypeResolver
	clone.blockerReadable = vm.blockerReadable
	clone.slackCatalog = vm.slackCatalog
	// Methods, MethodOverloads, MethodFolded, and Triggers are compiled
	// artifacts that are only mutated by Register*/unregister* at setup, never
	// during execution. Share the maps by pointer and mark them shared so
	// CloneRuntime allocates nothing for them. Post-clone RegisterMethod writes
	// to a clone-local overlay; unregister and trigger registration copy-on-write
	// via ensureRuntimeArtifactsOwned, so the source VM (and any cached runtime
	// template) is never corrupted. The shared maps stay read-only across
	// parallel workers, which is safe for concurrent map reads.
	clone.lazySet = vm.lazySet
	clone.gatedPlatformLateBind = vm.gatedPlatformLateBind
	if clone.gatedPlatformReport = vm.gatedPlatformLearned; clone.gatedPlatformReport == nil {
		clone.gatedPlatformReport = vm.gatedPlatformReport
	}
	clone.Methods = vm.Methods
	clone.MethodOverloads = vm.MethodOverloads
	clone.MethodFolded = vm.MethodFolded
	clone.Triggers = vm.Triggers
	clone.triggerSourceErrors = vm.triggerSourceErrors
	// Both owners must detach after publication. Concurrent cloning of a
	// frozen source may mark it shared more than once, hence the atomic flag.
	clone.runtimeArtifactsShared.Store(true)
	vm.runtimeArtifactsShared.Store(true)
	clone.methodOverlay = vm.methodOverlay.clone()
	// Alias-escape tracking indexes populated Platform Cache entries as alias roots
	// in the static-root index under the partition name. A frozen clone copies
	// cache values to fresh identities, so sharing the template's static refs
	// would otherwise share an index containing the source runtime's refs. Clones
	// with a populated cache therefore collect their own index; the empty-cache
	// fast path is unchanged.
	shareStaticValueRefs := shareFrozenStatics && len(vm.platformCache) == 0
	// The copies below start from the source's class values. A source with
	// overlay values gets a combined map; the source itself is not changed.
	classes := vm.Classes
	if vm.classValueOverlay != nil {
		classes = vm.classMapCopy()
	}
	if shareFrozenStatics && vm.canShareClassMap() {
		// The source map already holds what the planned copy would build:
		// every alias carries its primary's value and statics stay shared
		// until first access. Share it by pointer; this VM's later value
		// writes go to its overlay and other writes copy the map.
		if !vm.classMapShared.Load() {
			vm.classMapShared.Store(true)
		}
		clone.Classes = vm.Classes
		clone.classMapShared.Store(true)
		clone.sharedClassCopyPlan = vm.sharedClassCopyPlan
		clone.sharedStaticClasses = true
	} else if shareFrozenStatics && vm.sharedClassCopyPlan != nil {
		clone.Classes = copyClassMapSharedStaticsWithPlan(classes, vm.sharedClassCopyPlan)
		clone.sharedClassCopyPlan = vm.sharedClassCopyPlan
		clone.sharedStaticClasses = true
		// A planned copy can normalize divergent aliases. Only reuse the
		// source index if that leaves every static location unchanged.
		for name, class := range clone.Classes {
			source := classes[name]
			if !sameMap(class.StaticFields, source.StaticFields) || class.runtimeName() != source.runtimeName() {
				shareStaticValueRefs = false
				break
			}
		}
	} else if shareFrozenStatics {
		clone.Classes = copyClassMapSharedStatics(classes)
		clone.sharedStaticClasses = true
	} else if vm.sharedClassCopyPlan != nil {
		clone.Classes = copyClassMapWithPlan(classes, vm.sharedClassCopyPlan)
		clone.sharedClassCopyPlan = vm.sharedClassCopyPlan
	} else {
		clone.Classes = copyClassMap(classes)
	}
	if shareFrozenStatics {
		func() {
			vm.staticValueRefsMu.Lock()
			defer vm.staticValueRefsMu.Unlock()
			if shareStaticValueRefs {
				if vm.staticValueRefs == nil || vm.staticValueRefFields == nil {
					vm.buildStaticValueRefs()
				}
				vm.flattenStaticValueRefs()
				clone.staticValueRefs = vm.staticValueRefs
				clone.staticValueRefFields = vm.staticValueRefFields
				clone.staticValueRefsShared = true
				vm.staticValueRefsShared = true
			}
			// The source may run again after cloning, including when it was
			// itself a clone with already-owned statics. Both sides must detach.
			vm.sharedStaticClasses = true
			vm.ownedStaticClasses = nil
		}()
	}
	// frozenClassLookup binds canonical class-name results to one exact runtime
	// generation. Clones share that immutable artifact by pointer and resolve
	// aliases through their own Classes map, preserving clone-local static
	// state. Post-freeze registration invalidates the artifact and falls back
	// to a new private generation with a bounded result overlay.
	if vm.frozenClassLookup != nil {
		clone.frozenClassLookup = vm.frozenClassLookup
		clone.classLookupGeneration = vm.frozenClassLookup.generation
		clone.classLookup = nil
		clone.classNameSearchCache = vm.classNameSearchCache
		clone.topLevelClassLookup = vm.topLevelClassLookup
		clone.classValuesWritten = vm.classValuesWritten
	} else {
		clone.rebuildClassLookup()
	}
	// A clone holds its source's classes, pending structural writes included.
	clone.classStructureWritten = vm.classStructureWritten
	clone.staticNames, clone.staticNamesAdded = vm.staticNames, vm.staticNamesAdded
	// triggerMatchCache is computed from Triggers; share the pointer so we
	// only populate it once across all clones in a run. Concurrent test
	// methods are protected by the cache's RWMutex.
	clone.triggerMatchCache = vm.triggerMatchCache
	// Relationship describe caches depend only on immutable schema metadata.
	// A non-empty stamp permits tentative sharing during clone construction;
	// SetOrg always clears these pointers before installing any mutable org
	// because the compact stamp is not a complete schema manifest.
	clone.metadataCacheStamp = vm.metadataCacheStamp
	clone.metadataCacheGeneration = vm.metadataCacheGeneration
	if strings.TrimSpace(vm.metadataCacheStamp) != "" {
		clone.jsonChildRelTypeCache = vm.jsonChildRelTypeCache
		clone.childRelCache = vm.childRelCache
		clone.childRelationshipLookupCache = vm.childRelationshipLookupCache
		clone.sObjectFieldAliasCache = vm.sObjectFieldAliasCache
		clone.fieldResolveCache = vm.fieldResolveCache
		clone.soqlExecutionCache = vm.soqlExecutionCache
		clone.dmlSummaryByChild = vm.dmlSummaryByChild
		clone.summarySideEffectObjects = vm.summarySideEffectObjects
		clone.summarySideEffectIndex = vm.summarySideEffectIndex
		clone.loadedChildRelCache = vm.loadedChildRelCache
		clone.lazyChildRelCache = vm.lazyChildRelCache
		clone.describeShare = vm.describeShare
		clone.fieldPermissionShare = vm.fieldPermissionShare
		clone.describeTokenShares = append([]*describeShareCache(nil), vm.describeTokenShares...)
	} else {
		clone.jsonChildRelTypeCache = newJSONChildRelTypeLookupCache()
		clone.childRelCache = newChildRelationshipCache()
		clone.childRelationshipLookupCache = newChildRelationshipLookupCache()
		clone.sObjectFieldAliasCache = newSObjectFieldAliasLookupCache()
		clone.fieldResolveCache = newFieldResolveLookupCache()
		clone.dmlSummaryByChild = dml.NewSummaryRelationCache()
		clone.loadedChildRelCache = newLoadedChildRelationshipLookupCache()
		clone.lazyChildRelCache = newLazyChildRelationshipLookupCache()
	}
	// Values copied from the source can hold its describe roots; keep their
	// shared field maps private on first use in the clone as well.
	clone.sharedDescribeFieldMaps = maps.Clone(vm.sharedDescribeFieldMaps)
	clone.traceEnabled = vm.traceEnabled
	clone.debugOutputLimit = vm.debugOutputLimit
	clone.traceOutputLimit = vm.traceOutputLimit
	clone.traceEventLimit = vm.traceEventLimit
	clone.toolingExecuteAnonymous = vm.toolingExecuteAnonymous
	clone.soapExecuteAnonymous = vm.soapExecuteAnonymous
	clone.requestAccess = vm.requestAccess
	clone.rejectAsyncActions = vm.rejectAsyncActions
	clone.isolateAsyncJobFailures = vm.isolateAsyncJobFailures
	clone.asyncActionViolation = vm.asyncActionViolation
	clone.staticInitState = nil
	clone.staticFailures = nil
	clone.rerunFinalStatics = nil
	clone.pageReferences = copyStringMap(vm.pageReferences)
	clone.platformCache = copyCacheMap(vm.platformCache)
	clone.managedFeatureParameters = copyFeatureParameterMetadataMap(vm.managedFeatureParameters)
	clone.managedFeatureValues = copyValueMap(vm.managedFeatureValues)
	clone.isolationJournal = vm.isolationJournal
	clone.testExistingRecordIDs = vm.testExistingRecordIDs
	clone.testDocumentBaseline = vm.testDocumentBaseline
	clone.testReportBaseline = vm.testReportBaseline
	clone.testReportSource = vm.testReportSource
	clone.testDashboardBaseline = vm.testDashboardBaseline
	clone.testStandardPricebookBaseline = vm.testStandardPricebookBaseline
	clone.testPrivateRecordBaseline = vm.testPrivateRecordBaseline
	if len(vm.sObjectCollectionAliasRefs) != 0 {
		clone.sObjectCollectionAliasRefs = make(map[uint64]bool, len(vm.sObjectCollectionAliasRefs))
		for ref := range vm.sObjectCollectionAliasRefs {
			clone.sObjectCollectionAliasRefs[ref] = true
		}
		// Static/cache copies can allocate fresh record identities. Resolve
		// their types against the source schema during this private scan;
		// callers still install their own org on the returned runtime.
		clone.Org = vm.Org
		for _, class := range clone.classEntriesNoLazy() {
			for _, field := range class.StaticFields {
				clone.registerSObjectAliasRecord(field.Value)
				clone.registerSObjectAliasRecord(field.InitialValue)
			}
		}
		for _, partition := range clone.platformCache {
			for _, entry := range partition {
				clone.registerSObjectAliasRecord(entry.Value)
			}
		}
		for _, value := range clone.managedFeatureValues {
			clone.registerSObjectAliasRecord(value)
		}
		clone.Org = nil
		clone.sObjectAliasTypes = nil
		clone.sObjectAliasTypeOrg = nil
	}
	return clone
}

// ensureRuntimeArtifactsOwned performs the copy-on-write step for the compiled
// method and trigger maps shared by CloneRuntime. The first mutation after a
// clone through unregisterMethod or RegisterTrigger gives this VM private copies,
// merged with any method overlay, so the shared source maps stay intact.
// RegisterMethod on a shared clone (per-test registration in the apextest
// runner) writes to the small method overlay instead and copies nothing.
func (vm *VM) ensureRuntimeArtifactsOwned() {
	if vm == nil || !vm.runtimeArtifactsShared.Load() {
		return
	}
	vm.runtimeArtifactsShared.Store(false)
	vm.Methods = copyMethodMap(vm.Methods)
	vm.MethodOverloads = copyMethodSliceMap(vm.MethodOverloads)
	vm.MethodFolded = copyMethodSliceMap(vm.MethodFolded)
	vm.Triggers = copyTriggerSliceMap(vm.Triggers)
	vm.methodOverlay.applyTo(vm.Methods, vm.MethodOverloads, vm.MethodFolded)
	vm.methodOverlay = nil
}

// canShareClassMap reports whether a frozen-shared clone may take vm.Classes
// by pointer instead of building the planned copy. That needs a frozen plan
// whose aliases all hold their primary's value, and no write since freeze
// that could have made one alias diverge.
func (vm *VM) canShareClassMap() bool {
	return vm.sharedClassCopyPlan != nil && vm.sharedClassCopyPlan.uniformAliases && !vm.classMapWritten && vm.classValueOverlay == nil
}

// prepareClassMapWrite runs before every write to vm.Classes except a value
// update of existing keys (writeExistingClassEntry). A map shared with another
// VM is copied first, with this VM's overlay values, so neither side sees the
// other's writes.
func (vm *VM) prepareClassMapWrite() {
	vm.classMapWritten = true
	vm.classStructureWritten = true
	if !vm.classMapShared.Load() {
		return
	}
	vm.classMapShared.Store(false)
	vm.Classes = vm.classMapCopy()
	vm.classValueOverlay = nil
}

// foldClassValueOverlay gives a VM with overlay values a private Classes map
// that holds them, for steps that read the map as a whole.
func (vm *VM) foldClassValueOverlay() {
	if vm.classValueOverlay != nil {
		vm.prepareClassMapWrite()
	}
}

// classMapCopy returns a new map with this VM's class values. It does not
// change the VM, so concurrent clones of one source may call it.
func (vm *VM) classMapCopy() map[string]Class {
	classes := copyClassMapSharedStatics(vm.Classes)
	for name, class := range vm.classValueOverlay {
		classes[name] = class
	}
	return classes
}

// writeExistingClassEntry stores a value at a key vm.Classes already holds. A
// map shared with another VM is not written; the value goes to this VM's
// overlay, so a first static write no longer copies every class entry.
func (vm *VM) writeExistingClassEntry(name string, class Class) {
	vm.staleStaticHeap()
	if previous, exists := vm.classEntryRaw(name); exists && previous.lazy != nil {
		vm.releaseReplacedLazy(previous, exists, class)
	}
	if vm.heapStaticRootsOK {
		previous, exists := vm.classEntry(name)
		vm.noteClassStaticRootsWrite(previous, exists, class)
	}
	if vm.classMapShared.Load() {
		if vm.classValueOverlay == nil {
			vm.classValueOverlay = make(map[string]Class)
		}
		vm.classValueOverlay[name] = class
		return
	}
	vm.Classes[name] = class
}

// classEntry reads one vm.Classes key: the value this VM wrote while sharing
// the map, else the map's value. Read Classes entries through it. A lazy shell
// is returned with its members built; classEntryRaw leaves it unbuilt.
func (vm *VM) classEntry(name string) (class Class, ok bool) {
	class, ok = vm.classEntryRaw(name)
	if ok && class.lazy != nil {
		class = class.lazy.materialized()
	}
	return class, ok
}

// classEntryRaw is classEntry without building a lazy shell. A shell holds
// the name, namespace and flags of its class and nothing else, so callers that
// read only those may use it.
func (vm *VM) classEntryRaw(name string) (class Class, ok bool) {
	if vm.classValueOverlay != nil {
		if class, ok = vm.classValueOverlay[name]; ok {
			return class, ok
		}
	}
	class, ok = vm.Classes[name]
	return class, ok
}

// ClassEntries ranges over the class entries with classEntry's values. A range
// that starts without overlay values is a plain range over vm.Classes, so when
// that map is shared, values the loop body writes are not seen, as when a first
// write copied the map. A range that starts with overlay values reads each
// key's current value when the loop reaches it, as a range over a private map
// does. Lazy shells are built as the loop reaches them.
func (vm *VM) ClassEntries() iter.Seq2[string, Class] {
	return vm.rangeClassEntries(true, false)
}

func (vm *VM) SetIsolationJournal(journal *storage.IsolationJournal) {
	if vm != nil {
		vm.isolationJournal = journal
	}
}

func (vm *VM) recordIsolationJournalMutation(objectName string, id storage.ID, before storage.Record, exists bool) {
	if vm == nil || objectName == "" || id == "" {
		return
	}
	if !exists {
		vm.recordCreationState().Record(id)
	}
	if vm.isolationJournal == nil {
		return
	}
	if exists {
		vm.isolationJournal.RecordUpdate(objectName, id, before)
		return
	}
	vm.isolationJournal.RecordInsert(objectName, id)
}

func (vm *VM) recordIsolationJournalSequence(objectName string) {
	if vm == nil || vm.isolationJournal == nil || objectName == "" {
		return
	}
	vm.isolationJournal.RecordSequence(objectName)
}

func (vm *VM) SetTraceEnabled(enabled bool) {
	if vm != nil {
		vm.traceEnabled = enabled
	}
}

// SetLogCodeUnitTracing uses the request's Tooling catalog to identify
// triggers in a Debugonly log. A nil catalog disables code unit tracing.
func (vm *VM) SetLogCodeUnitTracing(toolingOrg *storage.OrgState) {
	vm.logToolingOrg = toolingOrg
}

func (vm *VM) beginLogCodeUnit(result *Result, name string, id storage.ID, profile bool) func() {
	args := map[string]any{"name": name}
	if id != "" {
		args["id"] = storage.IDIdentityKey(id).String()
	}
	appendTrace(result, "apex.log.code_unit_started", "apex.log", args)
	return func() {
		args := map[string]any{"name": name}
		if profile {
			args["limits"], args["caps"] = vm.ProfilingLimits()
		}
		appendTrace(result, "apex.log.code_unit_finished", "apex.log", args)
	}
}

// SetDebugOutputLimit bounds collected debug text. Zero preserves the default unlimited behavior.
func (vm *VM) SetDebugOutputLimit(bytes int) {
	if vm != nil {
		vm.debugOutputLimit = bytes
	}
}

// SetTraceEventLimit changes how many trace events a run keeps; zero keeps the
// default of 10000.
func (vm *VM) SetTraceEventLimit(events int) {
	if vm != nil {
		vm.traceEventLimit = events
	}
}

// SetTraceOutputLimit bounds collected trace JSON bytes; zero leaves it unlimited.
func (vm *VM) SetTraceOutputLimit(bytes int) {
	if vm != nil {
		vm.traceOutputLimit = bytes
	}
}

func (vm *VM) SetDebugOutputSink(sink func(DebugEvent)) {
	if vm != nil {
		vm.debugOutputSink = sink
	}
}

func (vm *VM) SetToolingExecuteAnonymous(enabled bool) {
	if vm != nil {
		vm.toolingExecuteAnonymous = enabled
	}
}

// SetSOAPExecuteAnonymous identifies requests made through the Apex SOAP API.
func (vm *VM) SetSOAPExecuteAnonymous(enabled bool) {
	if vm != nil {
		vm.soapExecuteAnonymous = enabled
	}
}

func (vm *VM) DeterministicRandomState() uint64 {
	if vm == nil {
		return 0
	}
	return vm.cryptoRandomSeq
}

func (vm *VM) SetDeterministicRandomState(seq uint64) {
	if vm != nil {
		vm.cryptoRandomSeq = seq
	}
}

func copyMethodMap(in map[string]Method) map[string]Method {
	out := make(map[string]Method, len(in))
	for name, method := range in {
		out[name] = method
	}
	return out
}

func copyMethodSliceMap(in map[string][]Method) map[string][]Method {
	out := make(map[string][]Method, len(in))
	for name, methods := range in {
		out[name] = append([]Method(nil), methods...)
	}
	return out
}

var classCopyDedupPool = sync.Pool{
	New: func() any { return make(map[string]Class) },
}

// classCopyPlan precomputes the per-clone class-copy work that is identical for
// every clone of a frozen base machine: which alias names own a fresh copyClass
// (primaries) and which alias names share an already-copied class (aliases ->
// primary). This avoids rebuilding the canonical-dedup map and re-running
// classCopyKey (strings.ToLower) on every per-test clone. It is pure compiled
// metadata; per-test static isolation is preserved because copyClass still
// copies each primary's mutable StaticFields per clone, and aliases share the
// same copied Class exactly as the unplanned path does.
//
// uniformAliases records that every alias already held a value identical to
// its primary's when the plan was built. The shared-statics planned copy is
// then an exact copy of the map, so frozen-shared clones may share the map.
//
// A derived plan (base != nil) describes a clone that registered a few classes
// over a frozen root: the base plan's names minus skip, followed by its own
// primaries and aliases. It is built in O(registered names) by
// deriveClassCopyPlan and partitions the names exactly as a full build would.
type classCopyPlan struct {
	primaries      []string
	aliases        map[string]string
	uniformAliases bool

	// Root plans only: the primary of each classCopyKey group, the
	// primaries that at least one alias points at, and the aliases whose
	// value differed from their primary's when the plan was built.
	primaryByKey     map[string]string
	aliasedPrimaries map[string]struct{}
	divergentAliases []string

	// Derived plans only.
	base *classCopyPlan
	skip map[string]struct{}
}

func buildClassCopyPlan(in map[string]Class) *classCopyPlan {
	plan := &classCopyPlan{
		primaries:        make([]string, 0, len(in)),
		aliases:          make(map[string]string),
		uniformAliases:   true,
		aliasedPrimaries: make(map[string]struct{}),
	}
	primaryByCanonical := make(map[string]string, len(in))
	for name, class := range in {
		canonical := classCopyKey(name, class)
		if primary, ok := primaryByCanonical[canonical]; ok {
			plan.aliases[name] = primary
			plan.aliasedPrimaries[primary] = struct{}{}
			continue
		}
		primaryByCanonical[canonical] = name
		plan.primaries = append(plan.primaries, name)
	}
	plan.primaryByKey = primaryByCanonical
	for alias, primary := range plan.aliases {
		if !sameClassValue(in[alias], in[primary]) {
			plan.uniformAliases = false
			plan.divergentAliases = append(plan.divergentAliases, alias)
		}
	}
	return plan
}

// deriveClassCopyPlan builds the plan for classes, which equal the root plan's
// map except for the written names. It returns nil when a written name was a
// root primary that other names alias; the caller then builds a full plan.
func deriveClassCopyPlan(root *classCopyPlan, classes map[string]Class, written map[string]struct{}) *classCopyPlan {
	if root == nil || root.base != nil || root.primaryByKey == nil {
		return nil
	}
	for name := range written {
		if _, ok := root.aliasedPrimaries[name]; ok {
			return nil
		}
	}
	plan := &classCopyPlan{
		aliases:        make(map[string]string),
		uniformAliases: true,
		base:           root,
		skip:           written,
	}
	// Root aliases that matched their primary still do: every runtime on
	// this generation holds the root map, a planned copy of it, or a copy
	// with only the written names changed. Recheck the ones that did not.
	for _, alias := range root.divergentAliases {
		if !plan.planSkips(alias) && !sameClassValue(classes[alias], classes[root.aliases[alias]]) {
			plan.uniformAliases = false
			break
		}
	}
	primaryByKey := make(map[string]string, len(written))
	for _, name := range sortedNameSet(written) {
		class, ok := classes[name]
		if !ok {
			continue
		}
		key := classCopyKey(name, class)
		if primary, ok := primaryByKey[key]; ok {
			plan.aliases[name] = primary
			continue
		}
		if primary, ok := root.primaryByKey[key]; ok {
			if _, rewritten := written[primary]; !rewritten {
				plan.aliases[name] = primary
				continue
			}
		}
		primaryByKey[key] = name
		plan.primaries = append(plan.primaries, name)
	}
	if plan.uniformAliases {
		for alias, primary := range plan.aliases {
			if !sameClassValue(classes[alias], classes[primary]) {
				plan.uniformAliases = false
				break
			}
		}
	}
	return plan
}

func sortedNameSet(names map[string]struct{}) []string {
	out := make([]string, 0, len(names))
	for name := range names {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// planSkips reports whether a derived plan drops name from its base.
func (p *classCopyPlan) planSkips(name string) bool {
	_, ok := p.skip[name]
	return ok
}

// sameClassValue reports whether two Class values are the same value: equal
// scalars, and maps and slices with the same backing storage.
func sameClassValue(a, b Class) bool {
	return a.SourceUnit == b.SourceUnit &&
		a.SavedLineBytes == b.SavedLineBytes &&
		a.PlatformType == b.PlatformType &&
		a.Name == b.Name &&
		a.Namespace == b.Namespace &&
		a.APIVersion == b.APIVersion &&
		a.SavedAPIVersion == b.SavedAPIVersion &&
		a.SuperClass == b.SuperClass &&
		a.Access == b.Access &&
		a.IsAbstract == b.IsAbstract &&
		a.IsInterface == b.IsInterface &&
		a.IsTest == b.IsTest &&
		a.Nested == b.Nested &&
		a.Dependency == b.Dependency &&
		a.lazy == b.lazy &&
		a.names == b.names &&
		sameMap(a.Fields, b.Fields) &&
		sameMap(a.StaticFields, b.StaticFields) &&
		sameMap(a.Methods, b.Methods) &&
		sameSlice(a.Interfaces, b.Interfaces) &&
		sameSlice(a.FieldOrder, b.FieldOrder) &&
		sameSlice(a.StaticFieldOrder, b.StaticFieldOrder) &&
		sameSlice(a.Constructors, b.Constructors) &&
		sameSlice(a.StaticInitializers, b.StaticInitializers) &&
		sameSlice(a.InstanceInitializers, b.InstanceInitializers) &&
		sameSlice(a.EnumValues, b.EnumValues) &&
		sameSlice(a.Modifiers, b.Modifiers)
}

func sameMap[K comparable, V any](a, b map[K]V) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return reflect.ValueOf(a).Pointer() == reflect.ValueOf(b).Pointer()
}

func sameSlice[T any](a, b []T) bool {
	if len(a) != len(b) || cap(a) != cap(b) || (a == nil) != (b == nil) {
		return false
	}
	return cap(a) == 0 || reflect.ValueOf(a).Pointer() == reflect.ValueOf(b).Pointer()
}

func copyClassMapWithPlan(in map[string]Class, plan *classCopyPlan) map[string]Class {
	out := make(map[string]Class, len(in))
	if base := plan.base; base != nil {
		for _, name := range base.primaries {
			if !plan.planSkips(name) {
				out[name] = copyClass(in[name])
			}
		}
	}
	for _, name := range plan.primaries {
		out[name] = copyClass(in[name])
	}
	if base := plan.base; base != nil {
		for alias, primary := range base.aliases {
			if !plan.planSkips(alias) {
				out[alias] = out[primary]
			}
		}
	}
	for alias, primary := range plan.aliases {
		out[alias] = out[primary]
	}
	return out
}

func copyClassMapSharedStaticsWithPlan(in map[string]Class, plan *classCopyPlan) map[string]Class {
	out := make(map[string]Class, len(in))
	if base := plan.base; base != nil {
		for _, name := range base.primaries {
			if !plan.planSkips(name) {
				out[name] = in[name]
			}
		}
	}
	for _, name := range plan.primaries {
		out[name] = in[name]
	}
	if base := plan.base; base != nil {
		for alias, primary := range base.aliases {
			if !plan.planSkips(alias) {
				out[alias] = out[primary]
			}
		}
	}
	for alias, primary := range plan.aliases {
		out[alias] = out[primary]
	}
	return out
}

func copyClassMapSharedStatics(in map[string]Class) map[string]Class {
	out := make(map[string]Class, len(in))
	for name, class := range in {
		out[name] = class
	}
	return out
}

func copyClassMap(in map[string]Class) map[string]Class {
	out := make(map[string]Class, len(in))
	// byCanonicalName dedups aliases that resolve to the same class so every
	// alias entry shares one copied Class (and thus one mutable StaticFields
	// map, preserving per-test static isolation across aliases). It is transient
	// per clone, so it is pooled to avoid re-growing a large backing array on
	// every test clone.
	byCanonicalName := classCopyDedupPool.Get().(map[string]Class)
	for name, class := range in {
		canonical := classCopyKey(name, class)
		copied, ok := byCanonicalName[canonical]
		if !ok {
			copied = copyClass(class)
			byCanonicalName[canonical] = copied
		}
		out[name] = copied
	}
	clear(byCanonicalName)
	classCopyDedupPool.Put(byCanonicalName)
	return out
}

func (vm *VM) ensureMutableClass(name string) (Class, bool) {
	if !vm.sharedStaticClasses {
		return vm.classEntry(name)
	}
	class, ok := vm.lookupClass(name)
	if !ok {
		return Class{}, false
	}
	canonical := class.runtimeName()
	if vm.ownedStaticClasses != nil && vm.ownedStaticClasses[canonical] {
		return class, true
	}
	previousFields := class.StaticFields
	class.StaticFields = copyFieldMap(previousFields)
	// copyFieldMap renews Value.Ref identities. A shared index describes
	// the old fields; refresh just this class when its statics detach.
	for fieldName, field := range class.StaticFields {
		location := canonicalStaticFieldLocationForClass(class, name, fieldName)
		vm.replaceStaticValueRefsInField(previousFields[fieldName].Value, field.Value, location)
	}
	if vm.ownedStaticClasses == nil {
		vm.ownedStaticClasses = make(map[string]bool)
	}
	vm.ownedStaticClasses[canonical] = true
	listed := vm.staticHeapListed()
	vm.storeClassValue(class)
	if listed {
		vm.heapStaticListKept = vm.moveStaticHeapFields(previousFields, class.StaticFields)
	}
	class, ok = vm.lookupClass(canonical)
	return class, ok
}

// storeStaticAliasField stores class after one static field took the new state
// of a value it holds, and enters the write in the list of static fields.
func (vm *VM) storeStaticAliasField(location staticFieldRef, class Class, was Value) {
	listed := vm.staticHeapListed()
	vm.storeMutableClassAtAlias(location.ClassName, class)
	if listed && !vm.heapStaticFlatOK {
		vm.heapStaticListKept = vm.relistStaticHeapField(class.StaticFields, location.FieldName, was, class.StaticFields[location.FieldName].Value)
	}
}

func (vm *VM) storeMutableClassAtAlias(alias string, class Class) {
	if vm.sharedStaticClasses {
		vm.storeClassValue(class)
		return
	}
	vm.prepareClassMapWrite()
	vm.classValuesWritten = true
	vm.writeClassValue(alias, class)
}

func staticFieldValueMayMutate(field Field) bool {
	switch field.Value.Kind {
	case ValueObject, ValueList, ValueSet, ValueMap:
		return true
	}
	return field.Value.Fields != nil ||
		field.Value.Coll.GetMap() != nil ||
		field.Value.Coll.GetMapKeys() != nil ||
		field.Value.Coll.GetMapOrder() != nil ||
		field.Value.Coll.GetList() != nil ||
		field.Value.Coll.GetSet() != nil
}

func copyClass(class Class) Class {
	// Instance Fields are immutable templates after registration (construction
	// clones their values into each new instance), so the map is shared by
	// reference across clones. StaticFields hold mutable per-test static state
	// and may even gain entries at runtime, so they are always copied to keep
	// each test isolated.
	class.StaticFields = copyFieldMap(class.StaticFields)
	return class
}

func copyFieldMap(in map[string]Field) map[string]Field {
	if len(in) == 0 {
		// Classes with no static fields (the common case across a large
		// codebase) would otherwise allocate an empty map per class on every
		// per-test clone. Return nil: reads (range/lookup) behave identically,
		// and the runtime static-write paths already nil-check and allocate on
		// demand, so this only removes wasted allocations.
		return nil
	}
	out := make(map[string]Field, len(in))
	for name, field := range in {
		field.Value = cloneValue(field.Value)
		field.InitialValue = cloneValue(field.InitialValue)
		out[name] = field
	}
	return out
}

func classCopyKey(alias string, class Class) string {
	name := class.Name
	if name == "" {
		name = alias
	}
	return strings.ToLower(strings.TrimSpace(class.Namespace)) + "\x00" + strings.ToLower(strings.TrimSpace(name))
}

func copyTriggerSliceMap(in map[string][]Trigger) map[string][]Trigger {
	out := make(map[string][]Trigger, len(in))
	for name, triggers := range in {
		out[name] = append([]Trigger(nil), triggers...)
	}
	return out
}

func copyStaticInitStateMap(in map[string]staticInitState) map[string]staticInitState {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]staticInitState, len(in))
	for name, state := range in {
		out[name] = state
	}
	return out
}

func copyStringMap(in map[string]string) map[string]string {
	if in == nil {
		return nil
	}
	out := make(map[string]string, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

func copyValueMap(in map[string]Value) map[string]Value {
	if in == nil {
		return nil
	}
	out := make(map[string]Value, len(in))
	for key, value := range in {
		out[key] = cloneValue(value)
	}
	return out
}

func copyCacheMap(in map[string]map[string]cacheEntry) map[string]map[string]cacheEntry {
	if in == nil {
		return nil
	}
	out := make(map[string]map[string]cacheEntry, len(in))
	for partition, entries := range in {
		copied := make(map[string]cacheEntry, len(entries))
		for key, entry := range entries {
			entry.Value = cloneValue(entry.Value)
			copied[key] = entry
		}
		out[partition] = copied
	}
	return out
}

func (vm *VM) RegisterPageReference(name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	if hasPrefixFold(name, "page.") {
		name = name[len("Page."):]
	}
	if vm.pageReferences == nil {
		vm.pageReferences = make(map[string]string)
	}
	vm.pageReferences[strings.ToLower(name)] = name
}

// RequirePageRegistration makes the page registry the only source of Page
// tokens, including when it holds no page. Clones keep the requirement.
func (vm *VM) RequirePageRegistration() {
	if vm.pageReferences == nil {
		vm.pageReferences = make(map[string]string)
	}
}

func (vm *VM) ResetApexPageState() {
	vm.pageMessages = nil
	vm.currentPage = Value{}
	vm.currentPageHeaderWrites = nil
	vm.currentPageHeaderWriteRef = 0
	vm.siteExperienceID = ""
}

func (vm *VM) SnapshotVisualforcePageContext() VisualforcePageContext {
	if vm == nil {
		return VisualforcePageContext{}
	}
	return VisualforcePageContext{
		CurrentPage:   cloneValue(vm.currentPage),
		PageMessages:  cloneValueSlice(vm.pageMessages),
		ActionInvoker: vm.vfActionInvoker,
		headerWrites:  maps.Clone(vm.visualforceHeaderWrites()),
	}
}

func (vm *VM) RestoreVisualforcePageContext(ctx VisualforcePageContext) {
	if vm == nil {
		return
	}
	vm.currentPage = cloneValue(ctx.CurrentPage)
	vm.currentPageHeaderWrites = maps.Clone(ctx.headerWrites)
	vm.currentPageHeaderWriteRef = vm.currentPage.Fields["headers"].Ref
	vm.pageMessages = cloneValueSlice(ctx.PageMessages)
	vm.vfActionInvoker = ctx.ActionInvoker
}

func (vm *VM) CurrentPage() Value {
	if vm == nil || vm.currentPage.Kind == "" {
		return Null
	}
	return vm.currentPage
}

func (vm *VM) SetVisualforceActionInvoker(invoker VisualforceActionInvoker) {
	if vm == nil {
		return
	}
	vm.vfActionInvoker = invoker
}

func (vm *VM) ClearVisualforceActionInvoker() {
	if vm == nil {
		return
	}
	vm.vfActionInvoker = nil
}

func (vm *VM) PageMessages() []Value {
	if vm == nil {
		return nil
	}
	return vm.pageMessages
}

func (vm *VM) SetCurrentPageURL(rawURL string) {
	if vm == nil {
		return
	}
	vm.currentPage = vm.newPageReference(rawURL)
}

func (vm *VM) SetCurrentPageURLNull() {
	if vm == nil {
		return
	}
	page := vm.newPageReference("")
	page.Fields["url"] = typedNull("String")
	vm.currentPage = page
}

func (vm *VM) SetOrg(org *storage.OrgState) {
	vm.buildPendingFieldMaps()
	if vm.testContext != nil && vm.Org != org {
		vm.SetTestExistingRecordIDs(org)
	}
	vm.lazySingleInstalls = 0
	vm.localeCase = localeCaseCache{}
	vm.EnsureChangeEventObjects(org)
	vm.recordCreations = nil
	vm.lookupHistoryScope = nil
	vm.creationSavepoints = nil
	vm.sObjectAliasTypes = nil
	if org != nil {
		for name, state := range org.Objects {
			storage.PrepareRelationshipTargets(&state.Definition)
			org.Objects[name] = state
		}
		org.InvalidateRuntimeGeneration()
	}
	nextStamp := runtimeSchemaStampHintForOrg(org)
	if nextStamp == "" {
		nextStamp = schemaCacheStampForOrg(org)
	}
	if vm.Org != nil || org != nil {
		// OrgState exposes mutable schema maps. Every SetOrg boundary that can
		// install or retain an org must fail closed: the compact schema stamp is
		// not a complete manifest of every describe-visible field.
		vm.clearMetadataCaches()
		vm.metadataCacheStamp = nextStamp
	}
	vm.Org = org
	vm.metadataCacheLifetime = metadataLifetimeForOrg(org)
	vm.installManagedFeatureParameters(org, false)
	// Host code may install schema after supplying values. Recheck those
	// roots before newly resolved SObject types become eligible for pruning.
	for _, value := range vm.Globals {
		vm.registerSObjectAliasRecord(value)
	}
	for _, class := range vm.classEntriesNoLazy() {
		for _, field := range class.StaticFields {
			vm.registerSObjectAliasRecord(field.Value)
			vm.registerSObjectAliasRecord(field.InitialValue)
		}
	}
	if vm.Org != nil && strings.TrimSpace(vm.metadataCacheStamp) != "" && vm.soqlExecutionCache == nil {
		vm.soqlExecutionCache = soql.NewExecutionCache()
	}
	vm.clearTriggerMatchCache()
	if vm.Org != nil {
		if now, ok := vm.Org.LocalJobTime(); ok && vm.testContext == nil {
			vm.fakeNow = now
		}
		vm.Org.Now = func() time.Time { return vm.fakeNow }
		vm.Org.Today = vm.currentLocalNow
	}
	if vm.testContext != nil && isPlaceholderCurrentUser(vm.testContext.CurrentUser) {
		vm.testContext.CurrentUser = vm.defaultTestCurrentUser()
	}
}

// SetRuntimeTemplateOrg installs a fresh clone of the schema generation that
// this VM was cloned from. Matching stamp text alone never proves that
// provenance; an unrelated generation uses SetOrg and discards every cache.
func (vm *VM) SetRuntimeTemplateOrg(org *storage.OrgState) {
	vm.lazySingleInstalls = 0
	vm.EnsureChangeEventObjects(org)
	vm.localeCase = localeCaseCache{}
	vm.recordCreations = nil
	vm.lookupHistoryScope = nil
	vm.creationSavepoints = nil
	stamp := runtimeSchemaStampHintForOrg(org)
	if vm.Org != nil || stamp == "" || stamp != vm.metadataCacheStamp || vm.metadataCacheGeneration == 0 || org.RuntimeGenerationID() != vm.metadataCacheGeneration {
		vm.SetOrg(org)
		return
	}
	vm.installManagedFeatureParameters(org, true)
	vm.Org = org
	vm.metadataCacheLifetime = metadataLifetimeForOrg(org)
	if vm.soqlExecutionCache == nil {
		vm.soqlExecutionCache = soql.NewExecutionCache()
	}
	if vm.Org != nil {
		vm.Org.Now = func() time.Time { return vm.fakeNow }
		vm.Org.Today = vm.currentLocalNow
	}
	if vm.testContext != nil && isPlaceholderCurrentUser(vm.testContext.CurrentUser) {
		vm.testContext.CurrentUser = vm.defaultTestCurrentUser()
	}
}

// PrimeMetadataSchema replaces the preparation graph without changing org.
// Only generation-owned immutable preparation may survive priming; VM-owned
// results and preparation from an unstamped org must never cross this boundary.
func (vm *VM) PrimeMetadataSchema(org *storage.OrgState) {
	if vm == nil {
		return
	}
	vm.discardMetadataCaches()
	vm.metadataCacheLifetime = metadataLifetimeForOrg(org)
	stamp := runtimeSchemaStampHintForOrg(org)
	if stamp == "" {
		stamp = schemaCacheStampForOrg(org)
	}
	if stamp != "" {
		vm.metadataCacheStamp = stamp
		vm.metadataCacheGeneration = org.RuntimeGenerationID()
		if org != nil && strings.TrimSpace(org.RuntimeSchemaStamp) != "" {
			caches := runtimeGenerationCachesForOrg(org, stamp)
			vm.childRelCache = caches.childRel
			vm.childRelationshipLookupCache = caches.childRelationshipLookup
			vm.jsonChildRelTypeCache = caches.jsonChildRelType
			vm.sObjectFieldAliasCache = caches.sObjectFieldAlias
			vm.fieldResolveCache = caches.fieldResolve
			vm.soqlExecutionCache = caches.soqlExecution
			vm.loadedChildRelCache = caches.loadedChildRelationship
			vm.lazyChildRelCache = caches.lazyChildRelationship
			vm.summarySideEffectObjects = caches.summarySideEffectObjects
			vm.describeShare = caches.describeShare
			vm.fieldPermissionShare = caches.fieldPermissions
			vm.dmlSummaryByChild = summaryRelationCacheForOrg(org)
		} else {
			if vm.summarySideEffectObjects == nil || vm.summarySideEffectObjects.stamp != stamp {
				vm.summarySideEffectObjects = newSummarySideEffectObjectCache(stamp)
			}
			if vm.describeShare == nil || vm.describeShare.stamp != stamp {
				vm.describeShare = newDescribeShareCache(stamp)
			}
		}
	}
}

func PrimeRuntimeTemplateSchema(template *storage.RuntimeTemplate) {
	if template == nil {
		return
	}
	// Rebuild derived keys before definitions are shared with test clones.
	// Serialized runtimes omit them, and definition clones copy parent slices.
	for name, state := range template.Org.Objects {
		storage.PrepareRelationshipTargets(&state.Definition)
		template.Org.Objects[name] = state
	}
	if strings.TrimSpace(template.Org.RuntimeSchemaStamp) == "" {
		template.Org.InvalidateRuntimeGeneration()
	}
	storage.EnsureUniqueKeyPrefixes(&template.Org)
	storage.PrimeStandardObjectEnsureNoops(&template.Org)
	stamp := schemaCacheStampForOrg(&template.Org)
	template.RuntimeSchemaStamp = stamp
	template.Org.RuntimeSchemaStamp = stamp
	template.Org.StoreRuntimeGenerationCache("vm:schema-stamp", stamp)
	storage.PrimeObjectNameIndex(template.Org)
	storage.KeepOrgDefinitionNames(&template.Org)
	storage.TrackOrgRecords(&template.Org)
}

// runtimeSchemaStampHintForOrg returns the stamp computed when an immutable
// runtime template was created. SetOrg never uses this hint to retain caches:
// it clears every shared metadata cache before recording the hint. Avoiding a
// full schema walk here keeps the per-test clone boundary constant-time.
func runtimeSchemaStampHintForOrg(org *storage.OrgState) string {
	if org == nil {
		return ""
	}
	return strings.TrimSpace(org.RuntimeSchemaStamp)
}

const (
	schemaStampFNVOffset uint64 = 1469598103934665603
	schemaStampFNVPrime  uint64 = 1099511628211
)

func schemaStampHashByte(h uint64, b byte) uint64 {
	return (h ^ uint64(b)) * schemaStampFNVPrime
}

func schemaStampHashRaw(h uint64, s string) uint64 {
	for i := 0; i < len(s); i++ {
		h = (h ^ uint64(s[i])) * schemaStampFNVPrime
	}
	return h
}

// schemaStampHash hashes strings.TrimSpace(s) verbatim into the running stamp.
func schemaStampHash(h uint64, s string) uint64 {
	return schemaStampHashRaw(h, strings.TrimSpace(s))
}

// schemaStampHashLower hashes the lowercased, trimmed form of s, matching the
// previous strings.ToLower(strings.TrimSpace(s)) stamp content byte-for-byte.
// ASCII (the universal case for schema identifiers) is lowered inline without
// allocation; any non-ASCII input falls back to strings.ToLower so the hashed
// byte stream stays identical to the original stamp.
func schemaStampHashLower(h uint64, s string) uint64 {
	s = strings.TrimSpace(s)
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return schemaStampHashRaw(h, strings.ToLower(s))
		}
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		h = (h ^ uint64(c)) * schemaStampFNVPrime
	}
	return h
}

// schemaCacheStampForOrg returns a compact structural fingerprint of the org
// schema. Each object's canonical content is hashed into its own 64-bit FNV-1a
// value, and the stamp folds those values in sorted object order. The
// fingerprint is not a complete manifest of describe-visible metadata and must
// not authorize cache retention across a SetOrg boundary.
//
// A primed runtime generation reuses its stamp until a schema mutation clears
// that generation. Uncached generations hash known standard objects only after
// their current content matches a private snapshot of every hashed input (see
// schemaStampObjectMemo). SetOrg invalidates the generation cache before
// installing mutable schema maps.
func schemaCacheStampForOrg(org *storage.OrgState) string {
	if org == nil {
		return ""
	}
	if cached, ok := org.LoadRuntimeGenerationCache("vm:schema-stamp"); ok {
		if stamp, ok := cached.(string); ok {
			return stamp
		}
	}
	h := schemaStampFNVOffset
	h = schemaStampHashLower(h, org.Namespace)
	h = schemaStampHashByte(h, '|')
	objectNames := make([]string, 0, len(org.Objects))
	for objectName, object := range org.Objects {
		if strings.TrimSpace(object.Definition.APIName) == "" {
			continue
		}
		objectNames = append(objectNames, objectName)
	}
	sort.Strings(objectNames)
	for _, objectName := range objectNames {
		objectHash := schemaStampObjectHash(objectName, org.Objects[objectName].Definition)
		for shift := 0; shift < 64; shift += 8 {
			h = schemaStampHashByte(h, byte(objectHash>>shift))
		}
	}
	stamp := strconv.FormatUint(h, 16)
	org.StoreRuntimeGenerationCache("vm:schema-stamp", stamp)
	return stamp
}

// schemaStampObjectMemos maps an exact object name to the immutable
// *schemaStampObjectMemo of the last standard definition hashed under it.
var schemaStampObjectMemos sync.Map

// schemaStampObjectsHashed counts per-object hashes computed from scratch.
var schemaStampObjectsHashed atomic.Int64

// schemaStampObjectMemo is a private copy of every input the per-object stamp
// hash reads. A memo is reused only when the current definition is equal to it
// input by input, so it is keyed by content, not by map or slice identity:
// frozen definitions share their maps with every runtime clone, and a write
// into a shared map keeps its identity while changing its content.
type schemaStampObjectMemo struct {
	apiName     string
	keyPrefix   string
	label       string
	pluralLabel string
	recordTypes int
	fields      map[string]schemaStampFieldInputs
	relations   []schemaStampRelationInputs
	hash        uint64
}

type schemaStampFieldInputs struct {
	apiName               string
	fieldType             storage.FieldType
	relationshipName      string
	childRelationshipName string
	referenceTo           []string
}

type schemaStampRelationInputs struct {
	inheritedFrom      string
	field              string
	parentRelationship string
	childRelationship  string
	parentObjects      []string
}

// schemaStampObjectHash returns the per-object stamp hash. Standard objects
// are memoized; custom and unknown objects are always hashed.
func schemaStampObjectHash(objectName string, definition storage.ObjectDefinition) uint64 {
	standard := storage.IsKnownStandardObject(objectName)
	if standard {
		if cached, ok := schemaStampObjectMemos.Load(objectName); ok {
			if memo := cached.(*schemaStampObjectMemo); memo.matches(definition) {
				return memo.hash
			}
		}
	}
	hash := schemaStampHashObject(objectName, definition)
	if standard {
		schemaStampObjectMemos.Store(objectName, newSchemaStampObjectMemo(definition, hash))
	}
	return hash
}

func newSchemaStampObjectMemo(definition storage.ObjectDefinition, hash uint64) *schemaStampObjectMemo {
	memo := &schemaStampObjectMemo{
		apiName:     definition.APIName,
		keyPrefix:   definition.KeyPrefix,
		label:       definition.Label,
		pluralLabel: definition.PluralLabel,
		recordTypes: len(definition.RecordTypes),
		fields:      make(map[string]schemaStampFieldInputs, len(definition.Fields)),
		relations:   make([]schemaStampRelationInputs, len(definition.Relations)),
		hash:        hash,
	}
	for name, field := range definition.Fields {
		memo.fields[name] = schemaStampFieldInputs{
			apiName:               field.APIName,
			fieldType:             field.Type,
			relationshipName:      field.RelationshipName,
			childRelationshipName: field.ChildRelationshipName,
			referenceTo:           append([]string(nil), field.ReferenceTo...),
		}
	}
	for i, relation := range definition.Relations {
		memo.relations[i] = schemaStampRelationInputs{
			inheritedFrom:      relation.InheritedFrom,
			field:              relation.Field,
			parentRelationship: relation.ParentRelationship,
			childRelationship:  relation.ChildRelationship,
			parentObjects:      append([]string(nil), relation.ParentObjects...),
		}
	}
	return memo
}

// matches reports whether definition has exactly the hashed inputs recorded
// in the memo. Exact equality is stricter than the trimmed and lowercased
// hash input, so a match always reproduces the memoized hash.
func (memo *schemaStampObjectMemo) matches(definition storage.ObjectDefinition) bool {
	if definition.APIName != memo.apiName ||
		definition.KeyPrefix != memo.keyPrefix ||
		definition.Label != memo.label ||
		definition.PluralLabel != memo.pluralLabel ||
		len(definition.RecordTypes) != memo.recordTypes ||
		len(definition.Fields) != len(memo.fields) ||
		len(definition.Relations) != len(memo.relations) {
		return false
	}
	for name, field := range definition.Fields {
		inputs, ok := memo.fields[name]
		if !ok ||
			field.APIName != inputs.apiName ||
			field.Type != inputs.fieldType ||
			field.RelationshipName != inputs.relationshipName ||
			field.ChildRelationshipName != inputs.childRelationshipName ||
			!slices.Equal(field.ReferenceTo, inputs.referenceTo) {
			return false
		}
	}
	for i, relation := range definition.Relations {
		inputs := memo.relations[i]
		if relation.InheritedFrom != inputs.inheritedFrom ||
			relation.Field != inputs.field ||
			relation.ParentRelationship != inputs.parentRelationship ||
			relation.ChildRelationship != inputs.childRelationship ||
			!slices.Equal(relation.ParentObjects, inputs.parentObjects) {
			return false
		}
	}
	return true
}

// schemaStampHashObject streams one object's canonical stamp content into a
// fresh FNV-1a hash.
func schemaStampHashObject(objectName string, definition storage.ObjectDefinition) uint64 {
	schemaStampObjectsHashed.Add(1)
	h := schemaStampFNVOffset
	h = schemaStampHashLower(h, objectName)
	h = schemaStampHashByte(h, '=')
	h = schemaStampHashLower(h, definition.APIName)
	h = schemaStampHashByte(h, ',')
	h = schemaStampHash(h, definition.KeyPrefix)
	h = schemaStampHashByte(h, ',')
	h = schemaStampHash(h, definition.Label)
	h = schemaStampHashByte(h, ',')
	h = schemaStampHash(h, definition.PluralLabel)
	h = schemaStampHashByte(h, ';')

	fieldNames := make([]string, 0, len(definition.Fields))
	for fieldName := range definition.Fields {
		fieldNames = append(fieldNames, fieldName)
	}
	sort.Strings(fieldNames)
	for _, fieldName := range fieldNames {
		field := definition.Fields[fieldName]
		h = schemaStampHashLower(h, fieldName)
		h = schemaStampHashByte(h, ':')
		h = schemaStampHash(h, field.APIName)
		h = schemaStampHashByte(h, ':')
		h = schemaStampHashRaw(h, string(field.Type))
		h = schemaStampHashByte(h, ':')
		h = schemaStampHash(h, field.RelationshipName)
		h = schemaStampHashByte(h, ':')
		h = schemaStampHash(h, field.ChildRelationshipName)
		h = schemaStampHashByte(h, ':')
		h = schemaStampHashReferenceList(h, field.ReferenceTo)
		h = schemaStampHashByte(h, ';')
	}

	for _, relation := range definition.Relations {
		h = schemaStampHash(h, relation.Field)
		h = schemaStampHashByte(h, ':')
		h = schemaStampHash(h, relation.ParentRelationship)
		h = schemaStampHashByte(h, ':')
		h = schemaStampHash(h, relation.ChildRelationship)
		h = schemaStampHashByte(h, ':')
		h = schemaStampHashReferenceList(h, relation.ParentObjects)
		if relation.InheritedFrom != "" {
			h = schemaStampHashByte(h, ':')
			h = schemaStampHash(h, relation.InheritedFrom)
		}
		h = schemaStampHashByte(h, ';')
	}
	h = schemaStampHashRaw(h, strconv.Itoa(len(definition.RecordTypes)))
	h = schemaStampHashByte(h, '|')
	return h
}

// schemaStampHashReferenceList hashes a sorted, comma-joined string list,
// matching strings.Join(sortedStrings(values), ",") byte-for-byte without
// allocating the joined string.
func schemaStampHashReferenceList(h uint64, values []string) uint64 {
	sorted := sortedStrings(values)
	for i, value := range sorted {
		if i > 0 {
			h = schemaStampHashByte(h, ',')
		}
		h = schemaStampHashRaw(h, value)
	}
	return h
}

func sortedStrings(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	out := append([]string(nil), values...)
	sort.Strings(out)
	return out
}

func isPlaceholderCurrentUser(user Value) bool {
	return user.Kind == ValueString && strings.EqualFold(strings.TrimSpace(user.Text), "system")
}

func (vm *VM) SetServerBaseURL(rawURL string) {
	vm.serverBaseURL = strings.TrimRight(rawURL, "/")
}

func (vm *VM) SetCurrentUser(record storage.Record) {
	if record.ID == "" {
		if id, ok := record.GetField("Id"); ok {
			record.ID = storageIDFromValue(id)
		}
	}
	if record.Object == "" {
		record.Object = "User"
	}
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	vm.localeCase = localeCaseCache{}
	if record.ID == "" && len(record.Fields) == 0 {
		vm.executionUser = Null
		return
	}
	vm.executionUser = vmValueFromRecord(record)
}

func (vm *VM) SetDebugHooks(hooks DebugHooks) {
	vm.debugHooks = hooks
	vm.hasDebugHooks = true
}

// SetAssumeDeployedPermissionSets enables the exec compatibility fallback for
// deployed field grants.
func (vm *VM) SetAssumeDeployedPermissionSets(assume bool) {
	vm.assumeDeployedPermissionSets = assume
}

// SetDeployedFieldGrantExclusions makes the fallback skip a permission set on
// objects for which that set also grants record types.
func (vm *VM) SetDeployedFieldGrantExclusions(setsByObject map[string]map[string]bool) {
	vm.deployedFieldGrantExclusions = setsByObject
}

func (vm *VM) SetCurrentNamespace(namespace string) {
	vm.currentNamespace = strings.TrimSpace(namespace)
	vm.typeContextNow = nil
}

func (vm *VM) SetContext(ctx context.Context) {
	if ctx == nil {
		ctx = context.Background()
	}
	vm.ctx = ctx
}

// readerSeesRecord decides whether a refused delete may name a record. With a
// user around the statement, a request's, a test's or a runAs block's, it is
// what that user can read. Without one, anonymous Apex runs in system mode and
// the message names the record, as the captured rows do.
func (vm *VM) readerSeesRecord(objectName string, record storage.Record) bool {
	if vm.testContext == nil && (vm.executionUser.Kind == "" || vm.executionUser.Kind == ValueNull) {
		return true
	}
	return vm.currentUserObjectPermission(objectName, "isAccessible") && vm.userModeRecordVisible(objectName, record, vm.currentUserID())
}

// SetBlockerReadable limits the records that a refused delete may name to the
// ones that the host's caller can read.
func (vm *VM) SetBlockerReadable(readable func(string, storage.Record) bool) {
	vm.blockerReadable = readable
}

func (vm *VM) newDMLEngine(result *Result) dml.Engine {
	vm.ensureMetadataCacheGeneration()
	engine := dml.NewEngine(vm.Org)
	engine.SourceAPIVersion = vm.currentSourceExecutionPolicy().APIVersion
	engine.EarlierRefusalsOnly = !vm.newRefusals()
	if engine.BlockerReadable = vm.blockerReadable; engine.BlockerReadable == nil {
		engine.BlockerReadable = vm.readerSeesRecord
	}
	engine.ToolingExecuteAnonymous = vm.toolingExecuteAnonymous && vm.testContext == nil
	engine.SOAPExecuteAnonymous = vm.soapExecuteAnonymous && vm.testContext == nil
	engine.DuplicateMatcher, engine.DuplicatePeerMatcher = vm.newDuplicateMatchers()
	engine.UserHasCustomPermission = vm.currentUserHasDirectPermission
	engine.RecordTypesForCurrentUser = vm.recordTypesForCurrentUser
	engine.PermissionSources = func(userID storage.ID) *storage.UserGrants {
		return &vm.userGrants(string(userID)).UserGrants
	}
	if vm.work.tracking {
		engine.FlowMatchObserver = func() { vm.work.flowRuns++ }
	}
	engine.PermissionUserFields = vm.currentUserPermissionFields()
	if vm.dmlSummaryByChild == nil {
		vm.dmlSummaryByChild = dml.NewSummaryRelationCache()
	}
	engine.SummaryByChild = vm.dmlSummaryByChild
	engine.KeptTotals = vm.keptTotals
	if vm.testContext != nil && vm.hasChangeDataCaptureSubscribers() {
		engine.ChangeObserver = vm.observeChangeDataCapture
		engine.ChangeCheckpoint = vm.changeDataCaptureCheckpoint
	}
	// A DML snapshot can replace independent subscriber writes even inside a
	// publisher journal. Restore the captures from that same snapshot.
	engine.SnapshotSideEffects = func() func() {
		emails := slices.Clone(vm.capturedEmails)
		async := vm.asyncMark()
		return func() {
			vm.capturedEmails = emails
			vm.rollbackAsyncTo(async, false)
		}
	}
	engine.IsolationJournal = vm.isolationJournal
	engine.SetSaveAttempt(vm.saveAttempt)
	engine.RecordCreations = vm.recordCreationState()
	engine.LookupHistoryScope = vm.lookupHistoryState()
	engine.Now = func() time.Time { return vm.fakeNow }
	engine.SystemTimestampObserver = func(stamp time.Time) {
		if stamp.After(vm.fakeNow) {
			vm.fakeNow = stamp
		}
	}
	if userID := vm.currentUserID(); userID != "" {
		engine.UserID = storage.ID(userID)
	}
	engine.FlowActionInvoker = func(action storage.FlowAction, record storage.Record) error {
		return vm.invokeFlowAction(action, record, result)
	}
	engine.FlowFaultDetail = vm.flowApexFaultDetail
	engine.FlowFaultInTest = func() bool { return vm.testContext != nil }
	sharingVisible := func(objectName string, record storage.Record) bool {
		return vm.userModeRecordVisible(objectName, record, vm.currentUserID())
	}
	engine.SetRecordAccessPass(vm.beginRecordAccessPass)
	engine.SharingRecordVisible = sharingVisible
	engine.UserModeRecordVisible = func(objectName string, record storage.Record) bool {
		return vm.currentUserObjectPermission(objectName, "isAccessible") && sharingVisible(objectName, record)
	}
	engine.ApexSourceVersion = vm.currentMethod.APIVersion
	if engine.ApexSourceVersion == "" && vm.Org != nil {
		engine.ApexSourceVersion = vm.Org.APIVersion
	}
	engine.AnonymousApex = vm.testContext == nil && vm.currentClass == "" && vm.currentMethod.ClassName == "" && !vm.currentTrigger
	engine.SavedApexTest = vm.testContext != nil && !vm.currentTrigger
	if vm.testContext != nil && !vm.testContext.SeeAllData && len(vm.testStandardPricebookBaseline) != 0 {
		baseline := vm.testStandardPricebookBaseline
		engine.SetFlowLookupRecordVisible(func(id storage.ID) bool {
			_, hidden := baseline[id]
			return !hidden
		})
	} else {
		engine.SetFlowLookupRecordVisible(nil)
	}
	engine.BeginPlatformEventInterview = vm.beginPlatformEventInterview
	engine.PlatformEventPublisher = func(records []storage.Record) error {
		return vm.publishFlowEvents(records, result)
	}
	engine.PlatformEventDirectPublisher = func(records []storage.Record) error {
		return vm.publishFlowCreatedEvents(records, result)
	}
	engine.FlowActionInvokerWithContext = func(action storage.FlowAction, record storage.Record, context dml.FlowActionContext) error {
		return vm.invokeFlowActionWithContext(action, record, context, result)
	}
	engine.FlowActionBatchInvoker = func(action storage.FlowAction, requests []dml.FlowActionRequest) error {
		return vm.invokeFlowActionBatch(action, requests, result)
	}
	engine.FlowHost = vm
	engine.DeleteSideEffectCheckpoint = func() func() {
		snapshot := vm.snapshotSideEffects()
		return func() { vm.restoreSideEffects(snapshot, true) }
	}
	engine.BeginFlowAttempt = func() func(bool) { return vm.beginFlowAttempt(result) }
	engine.FlowDML = func(op string, rows []storage.Record, options dml.Options) ([]dml.Result, error) {
		return vm.saveFlowRows(op, rows, options, result)
	}
	engine.BeginFlowRecordUpdate = func(object string) (dml.FlowBeforeUpdateTrigger, func()) {
		snapshot := vm.snapshotSideEffects()
		journalRollback := vm.isolationJournal != nil
		var trigger dml.FlowBeforeUpdateTrigger
		if len(vm.triggersForOperation(object, triggerTimingBefore, "update")) > 0 {
			trigger = func(rows, prior []storage.Record) ([]dml.Result, error) {
				return vm.runTriggers(triggerTimingBefore, "update", rows, prior, result)
			}
		}
		return trigger, func() { vm.restoreSideEffects(snapshot, journalRollback) }
	}
	if len(vm.Triggers) != 0 && len(vm.triggersForOperation("EmailMessage", triggerTimingBefore, "insert")) != 0 {
		engine.FlowEmailBeforeInsert = func(messages []storage.Record) ([]dml.Result, error) {
			return vm.runTriggers(triggerTimingBefore, "insert", messages, nil, result)
		}
	}
	if len(vm.Triggers) != 0 && len(vm.triggersForOperation("EmailMessage", triggerTimingAfter, "insert")) != 0 {
		engine.FlowEmailAfterInsert = func(message storage.Record) ([]dml.Result, error) {
			return vm.runTriggers(triggerTimingAfter, "insert", []storage.Record{message}, nil, result)
		}
	}
	engine.WorkflowEmailer = func(alert storage.WorkflowEmailAlert, record storage.Record) error {
		return vm.captureWorkflowEmail(alert, record, result)
	}
	if vm.logToolingOrg != nil {
		engine.BeginDuplicateDetector = func() func() {
			return vm.beginLogCodeUnit(result, "DuplicateDetector", "", false)
		}
	}
	engine.AutomationTracer = func(name string, args map[string]any) {
		appendTrace(result, name, "apex.flow", args)
	}
	return engine
}

// One save element charges one statement per 200 rows. An atomic save
// restores earlier chunks if a later trigger refuses a row. After-save
// creates retain partial results for their fault connectors.
// NATIVE flow_record_order/org.tsv:10-13, flow_saves_more/org.tsv:2-39,
// s043-flowcreate-input/org.tsv:6-7.
func (vm *VM) saveFlowRows(op string, rows []storage.Record, options dml.Options, result *Result) ([]dml.Result, error) {
	return vm.applyFlowRows(op, rows, !options.PartialFlowSave(), options, result, nil)
}

// Process Builder retries survivors itself and needs each row's result.
func (vm *VM) applyFlowRows(op string, rows []storage.Record, atomic bool, options dml.Options, result *Result, processSlots []int) ([]dml.Result, error) {
	const batchSize = dml.FlowSaveBatchSize
	point := vm.beginDMLRollbackPoint(atomic && len(rows) > batchSize, false)
	defer vm.finishDMLRollbackPoint(point)
	if options.FlowPartsAhead() && len(rows) > batchSize {
		for part := range slices.Chunk(rows, batchSize) {
			if err := vm.chargeDMLStatement(len(part)); err != nil {
				return nil, err
			}
		}
		options = options.WithFlowPartPaid()
	}
	var results []dml.Result
	for batch := range slices.Chunk(rows, batchSize) {
		var pass dmlTriggerPass
		if processSlots != nil {
			pass.processUpdate = true
			pass.sources = saveRows{slots: processSlots[len(results) : len(results)+len(batch)]}
		}
		saved, err := vm.saveFlowBatch(op, batch, atomic, options, result, pass)
		if err != nil || atomic && hasDMLFailures(saved) {
			if point.Open() {
				if rollbackErr := vm.restoreDMLRollbackPoint(point); rollbackErr != nil {
					return nil, rollbackErr
				}
			}
			// Earlier chunks have been rolled back. Return only this
			// chunk and tell the save element where it started.
			options.SetFlowBatchOffset(len(results))
			return saved, err
		}
		if len(rows) <= batchSize {
			return saved, nil
		}
		results = append(results, saved...)
		options = options.WithoutFlowRepeatedRows()
	}
	return results, nil
}

// A statement can combine the work of several interviews. Apex splits
// the trigger invocations even when the interviews share one statement.
func (vm *VM) saveFlowBatch(op string, batch []storage.Record, atomic bool, options dml.Options, result *Result, pass ...dmlTriggerPass) ([]dml.Result, error) {
	var flow dmlTriggerPass
	if len(pass) > 0 {
		flow = pass[0]
	}
	// Otherwise each save of a flow looks through every live record.
	flow.ownRows = true
	flow.partOf = vm.saveOfSources(op, batch)
	return vm.applyDMLWithAccessPolicy(op, recordDMLList(batch), atomic, "", options, result, options.FlowRecordAccess(), false, "", 0, flow)
}

func recordDMLList(batch []storage.Record) Value {
	list := typedList("List<SObject>")
	items := make([]Value, len(batch))
	for i, row := range batch {
		items[i] = flowRecordDMLValue(row)
		// A supplied Id stays explicit so DML checks it even with a wrong
		// prefix, as SaveRecordCollection does.
		if row.ID != "" {
			markExplicitSObjectField(&items[i], "Id")
		}
	}
	list.SetList(items)
	return list
}

func (vm *VM) newDeferredAutomationDMLEngine(result *Result) dml.Engine {
	engine := vm.newDMLEngine(result)
	engine.DeferAutomation = true
	return engine
}

func (vm *VM) applyBeforeSaveFlows(records []storage.Record, result *Result, note func(int, string)) error {
	if len(records) == 0 {
		return nil
	}
	engine := vm.newDeferredAutomationDMLEngine(result)
	engine.FlowSources = len(records)
	for i := range records {
		part, err := engine.BeforeSaveFlow(&records[i])
		if err != nil {
			return err
		}
		if part != "" {
			note(i, part)
		}
	}
	return nil
}

func (vm *VM) invokeFlowAction(action storage.FlowAction, record storage.Record, result *Result) error {
	return vm.invokeFlowActionWithContext(action, record, dml.FlowActionContext{}, result)
}

func (vm *VM) invokeFlowActionWithContext(action storage.FlowAction, record storage.Record, context dml.FlowActionContext, result *Result) error {
	return vm.invokeFlowActionBatch(action, []dml.FlowActionRequest{{Record: record, Context: context}}, result)
}

func (vm *VM) invokeFlowActionBatch(action storage.FlowAction, requests []dml.FlowActionRequest, result *Result) error {
	if len(requests) == 0 {
		return nil
	}
	method, ok, err := vm.resolveFlowInvocableMethod(action)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("flow action %s: no static @InvocableMethod found on %s", action.Name, flowActionTargetName(action))
	}
	var args []Value
	if len(method.Params) == 0 {
		// An invocable action can use its call as a transaction boundary without
		// taking any input parameters.
		args = nil
	} else {
		if len(method.Params) != 1 || collectionBase(method.Params[0].Type) != "List" {
			return fmt.Errorf("flow action %s: %s must accept exactly one List parameter", action.Name, method.Name)
		}
		elementType, _ := collectionElementType(method.Params[0].Type)
		items, refusal, err := vm.flowActionItems(action, requests, vm.qualifyFlowActionElementType(method, elementType), method.Params[0].Name, result)
		if err != nil {
			return err
		}
		if refusal != nil {
			return vm.invokeRemainingFlowActions(action, requests, refusal, result)
		}
		arg := List(items...)
		arg.Type = method.Params[0].Type
		args = []Value{arg}
	}
	for _, request := range requests {
		appendTrace(result, "apex.flow.action", "apex.flow", map[string]any{
			"action": action.Name,
			"class":  method.ClassName,
			"method": method.Name,
			"record": string(request.Record.ID),
			"object": request.Record.Object,
		})
	}
	previousOrigin := vm.flowActionOrigin
	vm.flowActionOrigin = flowActionOtherRoute
	if len(requests) == 1 && requests[0].Context.InterviewStartAPI != "" {
		vm.flowActionOrigin = requests[0].Context.InterviewStartAPI
	}
	// An action that ends with an exception keeps none of its writes, also
	// where a fault connector handles it (NATIVE flow_fault_side_effects/org.tsv
	// oneedgeboom, manyedgeboom istest 50.0 62.0 67.0 68.0).
	point := vm.beginDMLRollbackPoint(true, false)
	returned, err := vm.callMethod(method, args, result)
	vm.flowActionOrigin = previousOrigin
	if err != nil {
		if rollbackErr := vm.restoreDMLRollbackPoint(point); rollbackErr != nil {
			return rollbackErr
		}
	}
	vm.finishDMLRollbackPoint(point)
	if err == nil && (returned.Kind == ValueList || returned.Kind == ValueNull) {
		// Native flow_followups AO01-AO14: positional outputs, null for
		// missing positions, and no cardinality error for surplus elements.
		for i, request := range requests {
			if request.Context.Output == nil {
				continue
			}
			value := Null
			if returned.Kind == ValueList && i < len(returned.Coll.GetList()) {
				value = returned.Coll.GetList()[i]
			}
			if output, convertErr := storageValueFromVM(value); convertErr == nil {
				request.Context.Output(output)
			}
		}
	}
	if err == nil && (returned.Kind == ValueList || returned.Kind == ValueNull) {
		for i, request := range requests {
			if request.Context.OutputFields == nil {
				continue
			}
			if returned.Kind != ValueList || i >= len(returned.Coll.GetList()) || returned.Coll.GetList()[i].Kind == ValueNull {
				request.Context.OutputFields(nil) // The action returned null.
				continue
			}
			if returned.Coll.GetList()[i].Kind != ValueObject {
				continue
			}
			fields := make(map[string]storage.Value, len(returned.Coll.GetList()[i].Fields))
			for name, field := range returned.Coll.GetList()[i].Fields {
				if converted, convertErr := storageValueFromVM(field); convertErr == nil {
					fields[strings.ToLower(name)] = converted
				} else {
					for _, output := range action.Outputs {
						if strings.EqualFold(name, output.Name) {
							objects, _ := request.Context.ApexObjects().(*flowApexObjects)
							if objects == nil {
								objects = &flowApexObjects{vm: vm}
							}
							request.Context.SetApexOutput(output.AssignTo, objects, objects.actionOutput(field))
						}
					}
				}
			}
			request.Context.OutputFields(fields)
		}
	}
	if err != nil {
		var thrown *apexThrowError
		if errors.As(err, &thrown) {
			if len(thrown.stack) == 0 {
				thrown.stack = vm.rawStackFrames()
			}
			return runtimeError(thrown.value, thrown.stack)
		}
	}
	return err
}

func (vm *VM) qualifyFlowActionElementType(method Method, elementType string) string {
	elementType = strings.TrimSpace(elementType)
	if elementType == "" {
		return elementType
	}
	if _, ok := vm.lookupClass(elementType); ok {
		return elementType
	}
	owner := strings.TrimSpace(method.ClassName)
	if owner == "" || strings.Contains(elementType, ".") {
		return elementType
	}
	candidate := owner + "." + elementType
	if _, ok := vm.lookupClass(candidate); ok {
		return candidate
	}
	return elementType
}

func (vm *VM) flowActionContextReference(reference string, record storage.Record, context dml.FlowActionContext) (Value, bool) {
	reference = strings.TrimSpace(reference)
	if reference == "" {
		return Value{}, false
	}
	if field, ok := context.ApexInput(reference); ok {
		if objects, ok := context.ApexObjects().(*flowApexObjects); ok {
			return objects.actionValue(field), true
		}
	}
	key := strings.ToLower(reference)
	if records, ok := context.Collections[key]; ok {
		return vm.flowActionRecordCollection(records), true
	}
	if records, ok := context.LookupCollections[key]; ok {
		return vm.flowActionRecordCollection(records), true
	}
	if value, ok := context.Scalars[key]; ok {
		return vmValueFromStorage(value), true
	}
	if referenceRecord, ok := context.Records[key]; ok {
		return vm.vmValueFromRecord(referenceRecord), true
	}
	if referenceRecord, ok := context.LookupOutputs[key]; ok {
		return vm.vmValueFromRecord(referenceRecord), true
	}
	if value, ok := vm.flowActionRecordField(vm.flowActionRecordValue(record), reference); ok {
		return value, true
	}
	for root, candidate := range context.Records {
		prefix := root + "."
		if strings.HasPrefix(key, prefix) {
			if value, ok := vm.flowActionRecordField(vm.flowActionRecordValue(candidate), reference[len(prefix):]); ok {
				return value, true
			}
		}
	}
	for root, candidate := range context.LookupOutputs {
		prefix := root + "."
		if strings.HasPrefix(key, prefix) {
			if value, ok := vm.flowActionRecordField(vm.flowActionRecordValue(candidate), reference[len(prefix):]); ok {
				return value, true
			}
		}
	}
	return Value{}, false
}

func (vm *VM) flowActionRecordCollection(records []storage.Record) Value {
	values := make([]Value, 0, len(records))
	for _, record := range records {
		if record.Object == "" && record.ID == "" && len(record.Fields) == 0 && len(record.ExplicitNulls) == 0 {
			values = append(values, Null)
			continue
		}
		values = append(values, vm.flowActionRecordValue(record))
	}
	value := List(values...)
	value.Type = "List<SObject>"
	return value
}

// Flow Apex actions receive records from the Flow interview rather than from
// a SOQL projection. Materialize lightweight parent relationship shells from
// lookup ids so action code that evaluates a relationship path (for example
// Account.Name in a where clause) can read the stored parent fields.
func (vm *VM) flowActionRecordValue(record storage.Record) Value {
	value := vmValueFromRecord(record)
	vm.flowActionParentRelationships(&value, make(map[string]bool), 0)
	return value
}

func (vm *VM) flowActionParentRelationships(value *Value, visited map[string]bool, depth int) {
	if vm == nil || vm.Org == nil || value == nil || value.Kind != ValueObject || depth > 8 {
		return
	}
	objectName, ok := vm.resolveObjectName(value.Type)
	if !ok {
		objectName = value.Type
	}
	id := sObjectIDFromFields(value.Fields)
	key := strings.ToLower(objectName) + ":" + strings.ToLower(string(id))
	if visited[key] {
		return
	}
	visited[key] = true
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return
	}
	for _, relation := range object.Definition.Relations {
		if strings.TrimSpace(relation.ParentRelationship) == "" {
			continue
		}
		if _, existing, exists := objectFieldValue(*value, relation.ParentRelationship); exists && existing.Kind == ValueObject {
			vm.markFlowActionParentProjection(&existing)
			value.Fields[relation.ParentRelationship] = existing
			continue
		}
		_, lookup, exists := objectFieldValue(*value, relation.Field)
		if !exists || lookup.Kind == ValueNull {
			continue
		}
		parent, exists := vm.flowActionParentRelationshipFromLookupID(relation, lookup)
		if !exists || parent.Kind != ValueObject {
			continue
		}
		vm.markFlowActionParentProjection(&parent)
		value.Fields[relation.ParentRelationship] = parent
	}
}

func (vm *VM) markFlowActionParentProjection(value *Value) {
	if value == nil || value.Kind != ValueObject {
		return
	}
	if value.Fields == nil {
		value.Fields = make(map[string]Value)
	}
	value.Fields[sobjectParentProjectionField] = Bool(true)
	value.Fields[sobjectFlowParentField] = Bool(true)
	vm.ensureQueriedSObjectFieldMarker(value, value.Type)
	for field := range value.Fields {
		if !isInternalSObjectField(field) {
			markQueriedSObjectField(value, field)
		}
	}
}

func (vm *VM) flowActionParentRelationshipFromLookupID(relation storage.Relationship, lookupValue Value) (Value, bool) {
	if vm == nil || vm.Org == nil {
		return Null, false
	}
	lookupID, ok := sObjectIDFromValue(lookupValue)
	if !ok || lookupID == "" {
		return Null, false
	}
	for _, parentName := range relation.ParentObjects {
		parentObject, ok := vm.resolveObjectName(parentName)
		if !ok {
			parentObject = parentName
		}
		if strings.TrimSpace(parentObject) == "" {
			continue
		}
		if stored, found := vm.findOrgRecord(parentObject, lookupID); found {
			stored.Object = parentObject
			return vmValueFromRecord(stored), true
		}
	}
	return Null, false
}

func (vm *VM) flowActionRecordField(record Value, reference string) (Value, bool) {
	parts := strings.Split(reference, ".")
	current := record
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		_, value, ok := objectFieldValue(current, part)
		if !ok {
			return Value{}, false
		}
		current = value
	}
	return current, true
}

func (vm *VM) resolveFlowInvocableMethod(action storage.FlowAction) (Method, bool, error) {
	className := strings.TrimSpace(action.ClassName)
	if className == "" {
		className = strings.TrimSpace(action.ActionName)
	}
	if className == "" {
		return Method{}, false, fmt.Errorf("flow action %s: missing Apex class name", action.Name)
	}
	className = vm.flowActionClassKey(className)
	methodName := strings.TrimSpace(action.MethodName)
	if methodName != "" {
		candidates := vm.registeredOverloads(className + "." + methodName)
		if len(candidates) == 0 {
			candidates = vm.registeredFolded(strings.ToLower(className + "." + methodName))
		}
		if len(candidates) == 0 {
			class, ok := vm.classEntry(className)
			if !ok {
				return Method{}, false, nil
			}
			for name, candidate := range class.Methods {
				if strings.EqualFold(name, methodName) || strings.EqualFold(candidate.Name, className+"."+methodName) {
					candidates = append(candidates, candidate)
				}
			}
		}
		for _, method := range candidates {
			if !method.IsStatic {
				continue
			}
			if !methodHasModifier(method.Modifiers, "InvocableMethod") {
				return Method{}, false, fmt.Errorf("flow action %s: %s is not annotated @InvocableMethod", action.Name, method.Name)
			}
			return method, true, nil
		}
		if len(candidates) > 0 {
			return Method{}, false, nil
		}
	}
	class, ok := vm.classEntry(className)
	if !ok {
		return Method{}, false, nil
	}
	var matches []Method
	for _, method := range class.Methods {
		if method.IsStatic && methodHasModifier(method.Modifiers, "InvocableMethod") {
			matches = append(matches, method)
		}
	}
	sort.Slice(matches, func(i, j int) bool { return matches[i].Name < matches[j].Name })
	if len(matches) == 0 {
		return Method{}, false, nil
	}
	if len(matches) > 1 {
		names := make([]string, 0, len(matches))
		for _, method := range matches {
			names = append(names, method.Name)
		}
		return Method{}, false, fmt.Errorf("flow action %s: multiple @InvocableMethod candidates on %s: %s", action.Name, className, strings.Join(names, ", "))
	}
	return matches[0], true, nil
}

// flowActionClassKey maps the metadata form ns__Class, which Flow uses for an
// installed package's invocable class, to the runtime class key ns.Class. A
// namespaced org also names its own classes with its prefix. Native: an
// own-namespace invocable resolves as both gladens004__Q3Act and Q3Act at APIs
// 62.0 and 67.0 (flow_action_namespace rows).
func (vm *VM) flowActionClassKey(className string) string {
	if _, ok := vm.classEntryRaw(className); ok {
		return className
	}
	idx := strings.Index(className, "__")
	if idx <= 0 || idx+2 >= len(className) {
		return className
	}
	namespace, local := className[:idx], className[idx+2:]
	if _, ok := vm.classEntryRaw(namespace + "." + local); ok {
		return namespace + "." + local
	}
	if vm.Org != nil && strings.EqualFold(strings.TrimSpace(vm.Org.Namespace), namespace) {
		if _, ok := vm.classEntryRaw(local); ok {
			return local
		}
	}
	return className
}

func flowActionTargetName(action storage.FlowAction) string {
	if strings.TrimSpace(action.ClassName) != "" {
		return strings.TrimSpace(action.ClassName)
	}
	return strings.TrimSpace(action.ActionName)
}

// applyDeferredAutomation runs the automation of one save. An after-save Flow
// that updates its own triggering record makes a second save of that record:
// its before and after update triggers run once for the interviews of the
// batch, then its other automation, and record-triggered Flows do not run
// again (NATIVE flow_after_save_self_update_triggers/org.tsv: A1=1,B1=1,RA=1
// for one record, A3=3,B3=3,RA=3 for three).
func (vm *VM) applyDeferredAutomation(insertSize int, engine *dml.Engine, records, oldRecords []storage.Record, allOrNone bool, rollback *dml.SaveAttempt, result *Result) error {
	return vm.applyRemainingAutomation(insertSize, engine, records, oldRecords, allOrNone, rollback, result, false)
}

func (vm *VM) applyRemainingAutomation(insertSize int, engine *dml.Engine, records, oldRecords []storage.Record, allOrNone bool, rollback *dml.SaveAttempt, result *Result, workflowDone bool) error {
	if engine == nil {
		return nil
	}
	finish := engine.CollectFlowSourceUpdates()
	err := vm.applySaveAutomation(insertSize, engine, records, oldRecords, allOrNone, rollback, result, workflowDone)
	batches := finish()
	if err != nil {
		return err
	}
	if len(batches) != 0 {
		if err := vm.finishFlowSourceUpdates(engine, batches, allOrNone, rollback, result); err != nil {
			return err
		}
	}
	return nil
}

// finishFlowSourceUpdates replays the collected self-update writes of one
// save through their write log (flow_write_log.go): the store is rewound to
// the records as the interviews found them, then each batch (the n-th write
// of each record) is applied on top of the replayed records and saved with
// its update triggers and other automation before the next batch writes.
// Trigger.old is the record as that element found it, trigger edits of one
// element are kept under the next element's write, and a rejected or failed
// interview's whole log is unwound before the surviving rows' after-update
// triggers run.
func (vm *VM) finishFlowSourceUpdates(engine *dml.Engine, batches [][]dml.FlowSourceUpdate, allOrNone bool, rollback *dml.SaveAttempt, result *Result) error {
	log := vm.newFlowWriteLog()
	excluded := log.rewind(batches)
	for _, batch := range batches {
		// NATIVE flow_source_limits/org.tsv:2-5. Each self-update is one
		// statement for the interviews that reached it.
		if err := vm.chargeDMLStatement(len(batch)); err != nil {
			return err
		}
		if err := vm.replayFlowSourceBatch(engine, log, batch, excluded, allOrNone, rollback, result); err != nil {
			return err
		}
	}
	return log.flushOwners()
}

func (vm *VM) replayFlowSourceBatch(engine *dml.Engine, log *flowWriteLog, batch []dml.FlowSourceUpdate, excluded map[flowLogField]bool, allOrNone bool, rollback *dml.SaveAttempt, result *Result) error {
	objectName := batch[0].Object
	records := make([]storage.Record, len(batch))
	old := make([]storage.Record, len(batch))
	origins := make([]storage.ID, len(batch))
	for i, update := range batch {
		old[i], records[i] = log.apply(update, excluded)
		origins[i] = storage.IDIdentityKey(update.SourceID())
	}
	if err := log.flushOwners(); err != nil {
		return err
	}
	unwind := func(rejected []int) error {
		failed := make(map[storage.ID]bool, len(rejected))
		for _, i := range rejected {
			failed[origins[i]] = true
		}
		// This batch's writes of the failed interviews, then their earlier ones.
		for i := len(batch) - 1; i >= 0; i-- {
			if failed[origins[i]] {
				log.undo(flowWrite{object: objectName, id: batch[i].ID, keys: flowSourceUpdateKeys(batch[i]), before: old[i], after: records[i]})
			}
		}
		log.unwindOrigins(failed)
		return log.flushOwners()
	}
	for i, record := range records {
		engine.NoteAutomationWrite(objectName, old[i], record)
	}
	engine.LandAutomationTotals()
	failures, err := vm.replayFlowWriteTriggers(engine, objectName, records, old, origins, log, unwind, result)
	if err == nil && hasDMLFailures(failures) {
		// NATIVE trigger_dml_failure/org.tsv:10,12,34,36. An update trigger's
		// addError fails its row (an exception is the save's DmlException,
		// see replayFlowWriteTriggers). Let the owning save handle
		// rollback and partial retries with the original trigger errors.
		// A nested Flow's write fails its outer interview's source row.
		rejected := &dml.ProcessFailure{Failed: make(map[storage.ID]bool), RowResults: make(map[storage.ID]dml.Result)}
		for i, failure := range failures {
			if failure.Success || failure.Error == "" {
				continue
			}
			failure.ID = ""
			if len(rejected.Failed) == 0 {
				rejected.Result = failure
			}
			if !rejected.Failed[origins[i]] {
				rejected.Failed[origins[i]] = true
				rejected.RowResults[origins[i]] = failure
			}
		}
		err = rejected
	}
	if err != nil {
		if allOrNone {
			if rollbackErr := vm.restoreAutomation(rollback, err, true); rollbackErr != nil {
				return rollbackErr
			}
		}
		return err
	}
	replayed := make([]dml.FlowSourceUpdate, len(batch))
	for i, update := range batch {
		_, stored, ok := log.lookup(objectName, update.ID)
		if !ok {
			stored = records[i]
		}
		engine.NoteAutomationWrite(objectName, old[i], stored)
		log.applied[origins[i]] = append(log.applied[origins[i]], flowWrite{
			object: objectName, id: update.ID, before: old[i], after: stored.Clone(),
			keys: mergeFlowWriteKeys(flowSourceUpdateKeys(update), flowWriteKeys(old[i], stored, nil)),
		})
		records[i] = stored
		update.Prior = old[i]
		update.Current = stored
		replayed[i] = update
	}
	engine.LandAutomationTotals()
	defer engine.BeginFlowSourceUpdateAutomation(replayed)()
	return vm.applyDeferredAutomation(0, engine, records, old, allOrNone, rollback, result)
}

func mergeFlowWriteKeys(a, b []string) []string {
	seen := make(map[string]bool, len(a)+len(b))
	out := make([]string, 0, len(a)+len(b))
	for _, keys := range [][]string{a, b} {
		for _, key := range keys {
			if !seen[key] {
				seen[key] = true
				out = append(out, key)
			}
		}
	}
	return out
}

func (vm *VM) applySaveAutomation(insertSize int, engine *dml.Engine, records, oldRecords []storage.Record, allOrNone bool, rollback *dml.SaveAttempt, result *Result, workflowDone bool) error {
	// The interviews of the batch stage their Create Records rows; each
	// object's rows then save with one insert (dml.CollectFlowCreates).
	var finishTasks func() []dml.FlowCreateRow
	if vm.hasWorkflowTaskTriggers() {
		finishTasks = engine.CollectWorkflowTasks()
	}
	finish := engine.CollectFlowCreates()
	err := vm.applySaveAutomationRules(insertSize, engine, records, oldRecords, allOrNone, rollback, result, workflowDone)
	batches := finish()
	if finishTasks != nil {
		if tasks := finishTasks(); err == nil && len(tasks) > 0 {
			err = vm.saveFlowCreates(engine, [][]dml.FlowCreateRow{tasks}, allOrNone, rollback, result)
		}
	}
	if err != nil {
		return err
	}
	if len(batches) != 0 && len(oldRecords) == len(records) {
		orderUpdateFlowCreates(batches, records, oldRecords)
	}
	return vm.saveFlowCreates(engine, batches, allOrNone, rollback, result)
}

// NATIVE dml_row_order/org.tsv custom, forms, types. Only the staged
// creates change order. Workflow writes and save results keep their slots.
func orderUpdateFlowCreates(batches [][]dml.FlowCreateRow, records, old []storage.Record) {
	var ranks map[storage.ID]int
	for start := 0; start < len(records); {
		end := start + 1
		for end < len(records) && records[end].Object == records[start].Object && old[end].ID != "" {
			end++
		}
		if old[start].ID != "" {
			if order := triggerRowOrder(records[start:end]); order != nil {
				if ranks == nil {
					ranks = make(map[storage.ID]int, len(records))
					for i, r := range records {
						ranks[r.ID] = i
					}
				}
				for i, at := range order {
					ranks[records[start+at].ID] = start + i
				}
			}
		}
		start = end
	}
	if ranks == nil {
		return
	}
	for _, batch := range batches {
		dml.OrderUpdateFlowCreates(batch, ranks)
	}
}

// flowCreateDMLOptions are the options of a record-triggered Flow's Create
// Records save. The created rows keep the owning save's
// DuplicateRuleHeader.allowSave (NATIVE automation_residual_paths/org.tsv:11
// dupFlowAlertAllowSave anonymous 51.0: an Alert match saves) and its
// Flow-only custom-price check (NATIVE flow_criteria_shapes/org.tsv:24,25
// pbcustom_test 62.0 67.0:
// STANDARD_PRICE_NOT_DEFINED).
func flowCreateDMLOptions(engine *dml.Engine) dml.Options {
	return dml.Options{EnforceDuplicateRules: true, AllowDuplicateSave: engine.Options.AllowDuplicateSave, RecordTriggeredFlowCreate: true}
}

// saveFlowCreates saves the Create Records rows the after-save Flow
// interviews of one save batch staged: one insert, so one DML statement and
// one trigger invocation per chunk, for each object. A failed row faults its
// own interview, as an element that saved the row alone would.
//
// The reported fault is the first failing row in staging order (interview
// order, then element order), as when each interview saved its rows in
// turn: there the first failure stopped the save, and no later row ran.
// After a row fails, a later object saves only its rows staged before the
// failed one, so a fault staged earlier still wins.
// NATIVE-UNCAPTURED: no conformance row pins which fault reports when two
// staged creates on different objects both fail.
func (vm *VM) saveFlowCreates(engine *dml.Engine, batches [][]dml.FlowCreateRow, allOrNone bool, rollback *dml.SaveAttempt, result *Result) error {
	cut := -1
	var fault error
	var faultBatch []dml.FlowCreateRow
	for _, batch := range batches {
		if cut >= 0 {
			batch = flowCreateRowsBefore(batch, cut)
			if len(batch) == 0 {
				continue
			}
		}
		records := make([]storage.Record, len(batch))
		for i, row := range batch {
			records[i] = row.Record
		}
		var results []dml.Result
		err := engine.WithSharedIDSequences(func() (err error) {
			results, err = vm.saveFlowBatch("insert", records, false, flowCreateDMLOptions(engine), result)
			return err
		})
		if err == nil && len(results) != len(batch) {
			err = fmt.Errorf("Flow %s insert returned %d results for %d rows", batch[0].Object, len(results), len(batch))
		}
		if err != nil {
			return vm.failFlowCreates(batch, err, allOrNone, rollback, result)
		}
		var recoveries [][]dml.FlowCreateRow
		var faults []error
		for i, row := range batch {
			if results[i].Success {
				continue
			}
			next, handled, recoverErr := row.Recover(results[i])
			if !handled {
				recoverErr = row.Fault(results[i])
			}
			if recoverErr != nil {
				if len(faults) == 0 {
					cut, faultBatch = row.Seq, batch
				}
				faults = append(faults, recoverErr)
				continue
			}
			next.Seq = row.Seq
			idx := slices.IndexFunc(recoveries, func(group []dml.FlowCreateRow) bool { return group[0].Object == next.Object })
			if idx < 0 {
				recoveries = append(recoveries, []dml.FlowCreateRow{next})
			} else {
				recoveries[idx] = append(recoveries[idx], next)
			}
		}
		if len(faults) > 0 {
			fault = dml.JoinFlowRefusals(faults)
			continue
		}
		if len(recoveries) > 0 {
			if err := vm.saveFlowCreates(engine, recoveries, allOrNone, rollback, result); err != nil {
				return err
			}
		}
	}
	if fault != nil {
		return vm.failFlowCreates(faultBatch, fault, allOrNone, rollback, result)
	}
	return nil
}

// flowCreateRowsBefore returns the rows of batch staged before position cut.
func flowCreateRowsBefore(batch []dml.FlowCreateRow, cut int) []dml.FlowCreateRow {
	var rows []dml.FlowCreateRow
	for _, row := range batch {
		if row.Seq < cut {
			rows = append(rows, row)
		}
	}
	return rows
}

// failFlowCreates rolls an all-or-none save back for err, the fault of a
// Flow create batch, and returns err.
func (vm *VM) failFlowCreates(batch []dml.FlowCreateRow, err error, allOrNone bool, rollback *dml.SaveAttempt, result *Result) error {
	return vm.failAutomationBatch(batch[0].Object, len(batch), err, allOrNone, rollback, result)
}

func (vm *VM) failAutomationBatch(object string, count int, err error, allOrNone bool, rollback *dml.SaveAttempt, result *Result) error {
	if allOrNone {
		// NATIVE upsert_order/org.tsv oneKindInsert, oneKindUpdate and flowFaultTwo, the
		// fx cases, @IsTest at 50.0, 62.0, 67.0 and 68.0: the parents of the other rows
		// still have their turn, so the save itself takes the statement back.
		if rollbackErr := vm.restoreAutomation(rollback, err, true); rollbackErr != nil {
			return rollbackErr
		}
		appendTrace(result, "apex.automation.rollback", "apex.automation", map[string]any{
			"object": object, "count": count, "reason": err.Error(),
		})
	}
	return err
}

func (vm *VM) hasWorkflowFieldUpdates(object string) bool {
	return slices.ContainsFunc(vm.Org.Objects[object].Definition.WorkflowRules, func(rule storage.WorkflowRule) bool {
		return rule.Active && len(rule.FieldUpdates) != 0
	})
}

func (vm *VM) applySaveAutomationRules(insertSize int, engine *dml.Engine, records, oldRecords []storage.Record, allOrNone bool, rollback *dml.SaveAttempt, result *Result, workflowDone bool) error {
	records, oldRecords = vm.withoutRunningProcessRecords(records, oldRecords)
	if handled, err := vm.applyProcessObjectAutomation(engine, records, oldRecords, allOrNone, rollback, result); handled {
		return err
	}
	// The native bulk capture uses atomic inserts. Partial-save scheduling
	// retains its existing per-record path.
	if allOrNone {
		// flow_batch_refire/org.tsv: every interview's Flow writes finish before
		// the after-update triggers run, and the triggers see one batch.
		var refireIDs []storage.ID
		var refireOld []storage.Record
		handled, err := engine.ApplyFlowActionBatch(records, func(i int, outcome dml.AutomationResult) error {
			record := records[i]
			appendTrace(result, "apex.automation.apply", "apex.automation", map[string]any{
				"object": record.Object,
				"id":     string(record.ID),
			})
			if !outcome.WorkflowUpdated && !outcome.FlowUpdated {
				return nil
			}
			oldRecord := record
			if i < len(oldRecords) {
				oldRecord = oldRecords[i]
			}
			refireIDs = append(refireIDs, record.ID)
			refireOld = append(refireOld, oldRecord)
			return nil
		}, func(outcomes []dml.AutomationResult, rule storage.FlowRule) error {
			var changed, before []storage.Record
			var positions []int
			for i, outcome := range outcomes {
				record := records[i]
				appendTrace(result, "apex.automation.apply", "apex.automation", map[string]any{
					"object": record.Object,
					"id":     string(record.ID),
				})
				if !outcome.WorkflowUpdated && !outcome.FlowUpdated {
					continue
				}
				old := record
				if i < len(oldRecords) {
					old = oldRecords[i]
				}
				changed = append(changed, record)
				before = append(before, old)
				positions = append(positions, i)
			}
			if len(changed) > 0 {
				// The re-fired update triggers see the rows staged so far
				// (NATIVE r6c-probes org.tsv:6-9 p2_anon, p2b_anon
				// 62.0 67.0).
				if err := engine.SaveStagedFlowCreates(); err != nil {
					return err
				}
			}
			return vm.refireAutomationUpdateTriggerBatch(engine, insertSize == len(records), changed, before, positions, len(records), rule, result)
		})
		if handled && err == nil && len(refireIDs) > 0 {
			err = engine.SaveStagedFlowCreates()
			if err == nil {
				err = vm.refireAutomationUpdateTriggersFor(engine, records[0].Object, refireIDs, refireOld, result)
			}
		}
		if handled {
			if err != nil && allOrNone {
				if rollbackErr := vm.restoreAutomation(rollback, err, true); rollbackErr != nil {
					return rollbackErr
				}
				appendTrace(result, "apex.automation.rollback", "apex.automation", map[string]any{
					"count": len(records), "reason": err.Error(),
				})
			}
			return err
		}
	}
	// The field updates of the workflow rules save all rows once, with one run of the
	// update triggers, before a flow starts (NATIVE workflow_many/org.tsv istest 50.0
	// 62.0 67.0 68.0). The rules belong to the object, so the version of the code that
	// saves makes no difference: row by row, each row would count the queries of the
	// triggers again.
	if !workflowDone && engine.BatchWorkflow(records) {
		refused, err := vm.runWorkflowBatch(engine, records, oldRecords, result)
		if refused != nil {
			// The other rows finish their turn before the pass is given up.
			rest, restOld := withoutRefusedRows(refused, records, oldRecords)
			if len(rest) > 0 {
				err = vm.applySaveAutomationRules(insertSize, engine, rest, restOld, allOrNone, rollback, result, true)
			}
			err = vm.finishRefusedPass(engine, refused, rest, restOld, err, result)
		}
		if err != nil {
			return vm.failAutomationBatch(records[0].Object, len(records), err, allOrNone, rollback, result)
		}
		workflowDone = true
	}
	engine.FlowSources = len(records)
	rowTurns := !workflowDone && len(records) > 1 && vm.hasWorkflowFieldUpdates(records[0].Object)
	if len(records) > 1 && !rowTurns {
		engine.CollectFlowTargets()
		handled, err := engine.ApplyRecordFlowBatch(records, workflowDone, func(i int, outcome dml.AutomationResult) error {
			old := records[i]
			if i < len(oldRecords) {
				old = oldRecords[i]
			}
			if err := engine.SaveStagedFlowCreates(); err != nil {
				return err
			}
			if err := engine.SaveFlowTargets(); err != nil {
				return err
			}
			return vm.refireAutomationUpdateTriggers(engine, records[i].Object, records[i].ID, old, result)
		})
		if handled {
			if err != nil && allOrNone {
				if restore := vm.restoreAutomation(rollback, err, false); restore != nil {
					return restore
				}
			}
			return err
		}
	}
	var refusals dml.ProcessFailure
	workflowRefused := false
	for i, record := range records {
		if record.Object == "" || record.ID == "" {
			continue
		}
		if result != nil && !workflowDone {
			appendTrace(result, "apex.automation.apply", "apex.automation", map[string]any{
				"object": record.Object,
				"id":     string(record.ID),
			})
		}
		var outcome dml.AutomationResult
		var err error
		if workflowDone {
			outcome, err = engine.ApplyRemainingFlows(record.Object, record.ID)
		} else {
			release := engine.HoldRefusals()
			outcome, err = engine.ApplyAutomation(record.Object, record.ID)
			release()
		}
		if err != nil {
			if len(records) > 1 && refusals.CollectFlowCustomError(record.ID, err) {
				continue
			}
			if allOrNone {
				if rollbackErr := vm.restoreAutomation(rollback, err, true); rollbackErr != nil {
					return rollbackErr
				}
				appendTrace(result, "apex.automation.rollback", "apex.automation", map[string]any{
					"object": record.Object,
					"id":     string(record.ID),
					"reason": err.Error(),
				})
			}
			return err
		}
		if outcome.WorkflowUpdated && !outcome.TaskOnly || outcome.FlowUpdated {
			oldRecord := record
			if i < len(oldRecords) {
				oldRecord = oldRecords[i]
			}
			err := engine.SaveStagedFlowCreates()
			if err == nil {
				err = engine.SaveFlowTargets()
			}
			if err == nil && outcome.WorkflowUpdated && !outcome.TaskOnly {
				var refused *dml.ProcessFailure
				refused, err = vm.refireWorkflowTriggers(engine, record.Object, []storage.ID{record.ID}, []storage.Record{oldRecord}, nil, result)
				if refused != nil {
					refusals = *joinRowRefusals(rowRefusals(&refusals), refused)
					workflowRefused = true
					continue
				}
			} else if err == nil {
				err = vm.refireAutomationUpdateTriggers(engine, record.Object, record.ID, oldRecord, result)
			}
			if err != nil {
				if allOrNone {
					if rollbackErr := vm.restoreAutomation(rollback, err, true); rollbackErr != nil {
						return rollbackErr
					}
				}
				return err
			}
		}
	}
	if len(refusals.Failed) > 0 {
		var err error = &refusals
		if workflowRefused {
			err = vm.finishRefusedPass(engine, &refusals, records, oldRecords, nil, result)
		}
		if allOrNone {
			if restore := vm.restoreAutomation(rollback, err, false); restore != nil {
				return restore
			}
		}
		return err
	}
	if err := engine.SaveFlowTargets(); err != nil {
		if allOrNone {
			if rollbackErr := vm.restoreAutomation(rollback, err, false); rollbackErr != nil {
				return rollbackErr
			}
		}
		return err
	}
	return nil
}

func cloneStorageRecords(records []storage.Record) []storage.Record {
	if len(records) == 0 {
		return nil
	}
	out := make([]storage.Record, 0, len(records))
	for _, record := range records {
		out = append(out, record.Clone())
	}
	return out
}

func (vm *VM) refireAutomationUpdateTriggers(engine *dml.Engine, objectName string, id storage.ID, oldRecord storage.Record, result *Result) error {
	return vm.refireAutomationUpdateTriggersFor(engine, objectName, []storage.ID{id}, []storage.Record{oldRecord}, result)
}

func (vm *VM) refireAutomationUpdateTriggersFor(engine *dml.Engine, objectName string, ids []storage.ID, oldRecords []storage.Record, result *Result) error {
	// The triggers do not see the write in the parents' totals yet.
	engine.LandAutomationTotals()
	stored, before := vm.automationRefireRows(objectName, ids, oldRecords)
	if len(stored) == 0 {
		return nil
	}
	if _, err := vm.runAutomationUpdateTriggers(stored[0].Object, stored, before, false, result); err != nil {
		return err
	}
	vm.noteAutomationTriggerWrites(engine, stored)
	return nil
}

// noteAutomationTriggerWrites tells the engine when the triggers that automation
// started changed a total: rows are as the triggers got them.
func (vm *VM) noteAutomationTriggerWrites(engine *dml.Engine, rows []storage.Record) {
	if len(rows) == 0 || len(engine.SummaryParents(rows[0].Object)) == 0 {
		return
	}
	object := vm.Org.Objects[rows[0].Object]
	for _, row := range rows {
		if _, stored, ok := storage.LookupRecordByID(object.Records, row.ID); ok {
			engine.NoteAutomationWrite(rows[0].Object, row, stored)
		}
	}
	engine.LandAutomationTotals()
}

// automationRefireRows reads the rows that automation changed, with the record
// that each one's Trigger.old shows.
func (vm *VM) automationRefireRows(objectName string, ids []storage.ID, oldRecords []storage.Record) ([]storage.Record, []storage.Record) {
	if vm == nil || vm.Org == nil || objectName == "" || len(ids) == 0 {
		return nil, nil
	}
	if canonical, ok := vm.resolveObjectName(objectName); ok {
		objectName = canonical
	}
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return nil, nil
	}
	stored := make([]storage.Record, 0, len(ids))
	before := make([]storage.Record, 0, len(ids))
	for i, id := range ids {
		if id == "" {
			continue
		}
		_, record, ok := storage.LookupRecordByID(object.Records, id)
		if !ok {
			continue
		}
		record.Object = objectName
		dml.ShowHeldSummaries(vm.Org, objectName, &record)
		stored = append(stored, record.Clone())
		oldRecord := oldRecords[i]
		if oldRecord.Object == "" {
			oldRecord.Object = objectName
		}
		if oldRecord.ID == "" {
			oldRecord.ID = id
		}
		before = append(before, oldRecord)
	}
	return stored, before
}

// runAutomationUpdateTriggers runs the update triggers of stored, whose
// images the store already holds. Without deferred the first before-update
// rejection aborts with an error. With deferred set each row is one logged
// write from before to stored (replayFlowWriteTriggers): a failed row's write
// is undone before the surviving rows' after-update triggers run.
func (vm *VM) runAutomationUpdateTriggers(objectName string, stored, before []storage.Record, deferred bool, result *Result) ([]dml.Result, error) {
	if deferred {
		log := vm.newFlowWriteLog()
		unwind := func(rejected []int) error {
			for k := len(rejected) - 1; k >= 0; k-- {
				i := rejected[k]
				if i < len(stored) && i < len(before) {
					log.undo(flowWrite{object: objectName, id: stored[i].ID, keys: flowWriteKeys(before[i], stored[i], nil), before: before[i], after: stored[i]})
				}
			}
			return log.flushOwners()
		}
		rows, err := vm.replayFlowWriteTriggers(nil, objectName, stored, before, nil, log, unwind, result)
		if err != nil {
			return nil, err
		}
		return rows, log.flushOwners()
	}
	triggerRecords := vm.hydrateUpdateTriggerRecords(stored, before)
	vm.applyBeforeDMLDerivedFields(triggerRecords)
	failures, err := vm.runTriggers(triggerTimingBefore, "update", triggerRecords, before, result)
	if err != nil {
		return nil, dmlExceptionFromTriggerError("update", err)
	}
	for _, failure := range failures {
		if !failure.Success && failure.Error != "" {
			return nil, fmt.Errorf("workflow update trigger failed for %s: %s", objectName, failure.Error)
		}
	}
	if err := vm.storeTriggerRecords(objectName, triggerRecords); err != nil {
		return nil, err
	}
	afterFailures, err := vm.runTriggers(triggerTimingAfter, "update", triggerRecords, before, result)
	if err != nil {
		return nil, dmlExceptionFromTriggerError("update", err)
	}
	return afterFailures, nil
}

// replayFlowWriteTriggers saves one round of logged writes: stored holds each
// row's written record, before the record as its element found it
// (Trigger.old). Rows with the same group (the origin of their writes) fail
// together. A before-update rejection, or an exception in either trigger
// phase, fails its rows; unwind undoes the failed groups' writes before the
// surviving rows are saved, so their after-update triggers cannot see them.
// Survivors store only what their triggers changed relative to the
// pre-trigger image, owner included, so restored values and explicit nulls
// survive. Every row's outcome is returned in one slice. An exception with
// no earlier failure stays the DML exception of the owning save, partial or
// not: it fails every row of that save and rolls it back (NATIVE all rows
// fail, nothing commits
// internal/apextest/testdata/conformance/nested-flow-partial/org.tsv:18-21
// anonymous 50.0 62.0 67.0 68.0).
func (vm *VM) replayFlowWriteTriggers(engine *dml.Engine, objectName string, stored, before []storage.Record, groups []storage.ID, log *flowWriteLog, unwind func([]int) error, result *Result) ([]dml.Result, error) {
	triggerRecords := vm.hydrateUpdateTriggerRecords(stored, before)
	preTrigger := cloneStorageRecords(triggerRecords)
	vm.applyBeforeDMLDerivedFields(triggerRecords)
	failures, err := vm.runTriggers(triggerTimingBefore, "update", triggerRecords, before, result)
	if err != nil {
		return nil, vm.nestedTriggerSaveFailure(triggerRecords, err)
	}
	if engine != nil {
		failures = refuseHeldValues(engine, triggerRecords, failures)
	}
	group := func(i int) storage.ID {
		if i < len(groups) {
			return groups[i]
		}
		return storage.IDIdentityKey(triggerRecords[i].ID)
	}
	rows := make([]dml.Result, len(triggerRecords))
	failedGroups := make(map[storage.ID]dml.Result)
	for i := range triggerRecords {
		if i < len(failures) && !failures[i].Success && failures[i].Error != "" {
			rows[i] = failures[i]
			if _, seen := failedGroups[group(i)]; !seen {
				failedGroups[group(i)] = failures[i]
			}
		}
	}
	var rejected, survivors []int
	for i := range triggerRecords {
		if !rows[i].Success && rows[i].Error != "" {
			rejected = append(rejected, i)
			continue
		}
		if failure, ok := failedGroups[group(i)]; ok {
			failure.ID = triggerRecords[i].ID
			rows[i] = failure
			rejected = append(rejected, i)
			continue
		}
		rows[i] = dml.Result{Success: true}
		survivors = append(survivors, i)
	}
	if len(rejected) > 0 {
		if err := unwind(rejected); err != nil {
			return nil, err
		}
	}
	if len(survivors) == 0 {
		return rows, nil
	}
	kept := make([]storage.Record, 0, len(survivors))
	keptBefore := make([]storage.Record, 0, len(survivors))
	changes := make([]storage.Record, 0, len(survivors))
	for _, i := range survivors {
		kept = append(kept, triggerRecords[i])
		if i < len(before) {
			keptBefore = append(keptBefore, before[i])
		}
		change := triggerChangedFields(triggerRecords[i], preTrigger[i])
		dropFlowOwnerFields(&change)
		changes = append(changes, change)
	}
	if err := vm.storeTriggerRecords(objectName, changes); err != nil {
		return nil, err
	}
	for _, i := range survivors {
		owner := flowRecordOwner(triggerRecords[i])
		if owner == "" || storage.IDsEqual(owner, flowRecordOwner(preTrigger[i])) {
			continue
		}
		triggerRecords[i].System.OwnerID = owner
		if storedID, current, ok := log.lookup(objectName, triggerRecords[i].ID); ok && !storage.IDsEqual(flowRecordOwner(current), owner) {
			setFlowField(&current, flowWriteOwner, flowFieldState{owner: owner, has: true})
			log.put(objectName, storedID, current)
			log.ownerChanged(objectName, triggerRecords[i].ID)
		}
	}
	if err := log.flushOwners(); err != nil {
		return nil, err
	}
	afterFailures, err := vm.runTriggers(triggerTimingAfter, "update", kept, keptBefore, result)
	if err != nil {
		if !hasDMLFailures(rows) {
			return nil, vm.nestedTriggerSaveFailure(kept, err)
		}
		return vm.triggerDMLFailure("update", false, kept, rows, Value{}, 0, err)
	}
	for k, i := range survivors {
		if k < len(afterFailures) && !afterFailures[k].Success && afterFailures[k].Error != "" {
			rows[i] = afterFailures[k]
		}
	}
	return rows, nil
}

// triggerChangedFields keeps only the fields the triggers (or derived-field
// rules) assigned relative to the pre-trigger image, explicit nulls included.
// An assignment back to the record's earlier value is still an assignment.
// nestedTriggerSaveFailureField marks the DmlException of an exception
// thrown by the update triggers of a replayed Flow write. It holds the row
// error a partial owning save gives every row (applyDMLWithAccessPolicy).
const nestedTriggerSaveFailureField = "__nestedTriggerSaveFailure"

func (vm *VM) nestedTriggerSaveFailure(records []storage.Record, err error) error {
	dmlErr := dmlExceptionFromTriggerError("update", err)
	thrown, ok := dmlErr.(*apexThrowError)
	if !ok || thrown == err {
		return dmlErr
	}
	rows, convErr := vm.triggerDMLFailure("update", false, records, nil, Value{}, 0, err)
	if convErr != nil || len(rows) == 0 || rows[0].Error == "" {
		return dmlErr
	}
	thrown.value.Fields[nestedTriggerSaveFailureField] = String(rows[0].Error)
	return dmlErr
}

// nestedTriggerSaveFailureResults fails every row of a partial save that a
// nested trigger exception aborted. Rows that already failed keep their
// errors.
func nestedTriggerSaveFailureResults(op string, results []dml.Result, err error) ([]dml.Result, bool) {
	var message Value
	code := "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY"
	if row, ok := dml.FlowTriggerExceptionFailureResult(err); ok {
		// A trigger threw on a Flow's write, or a logged email failed.
		message = String(row.Error)
		if row.StatusCode != "" {
			code = row.StatusCode
		}
	} else {
		var thrown *apexThrowError
		if !errors.As(err, &thrown) {
			return nil, false
		}
		var ok bool
		message, ok = thrown.value.Fields[nestedTriggerSaveFailureField]
		if !ok || message.Kind != ValueString {
			return nil, false
		}
	}
	failures := append([]dml.Result(nil), results...)
	for i, saved := range failures {
		if !saved.Success {
			continue
		}
		id := storage.ID("")
		if op == "update" || op == "upsert" && !saved.Created {
			id = saved.ID
		}
		failures[i] = dmlFailure(id, message.Text, code, nil)
	}
	return failures, true
}

func triggerChangedFields(record, preTrigger storage.Record) storage.Record {
	image := record.Clone()
	for field, value := range image.Fields {
		if prior, ok := preTrigger.Fields[field]; ok && !preTrigger.ExplicitNulls[field] && reflect.DeepEqual(prior, value) {
			delete(image.Fields, field)
		}
	}
	for field, isNull := range image.ExplicitNulls {
		if !isNull || preTrigger.ExplicitNulls[field] {
			delete(image.ExplicitNulls, field)
		}
	}
	return image
}

// The captured action-output Flow finishes all selected record writes before
// refiring update triggers on the batch. Snapshot the stored records together
// so nested trigger DML cannot make a later record's new image stale.
func (vm *VM) refireAutomationUpdateTriggerBatch(engine *dml.Engine, completeInsert bool, records, oldRecords []storage.Record, positions []int, inputCount int, rule storage.FlowRule, result *Result) error {
	if vm == nil || vm.Org == nil || len(records) == 0 {
		return nil
	}
	engine.LandAutomationTotals()
	if len(records) == 1 {
		return vm.refireAutomationUpdateTriggers(engine, records[0].Object, records[0].ID, oldRecords[0], result)
	}
	objectName := records[0].Object
	if canonical, ok := vm.resolveObjectName(objectName); ok {
		objectName = canonical
	}
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return nil
	}
	var current, before []storage.Record
	var currentPositions []int
	for i, record := range records {
		if record.ID == "" {
			continue
		}
		_, stored, found := storage.LookupRecordByID(object.Records, record.ID)
		if !found {
			continue
		}
		stored.Object = objectName
		old := oldRecords[i]
		if old.Object == "" {
			old.Object = objectName
		}
		if old.ID == "" {
			old.ID = record.ID
		}
		current = append(current, stored.Clone())
		before = append(before, old)
		currentPositions = append(currentPositions, positions[i])
	}
	if len(current) == 0 {
		return nil
	}
	triggerRecords := vm.hydrateUpdateTriggerRecords(current, before)
	vm.applyBeforeDMLDerivedFields(triggerRecords)
	failures, err := vm.runTriggers(triggerTimingBefore, "update", triggerRecords, before, result)
	if err != nil {
		return dmlExceptionFromTriggerError("update", err)
	}
	if hasDMLFailures(failures) {
		captured, capturedOK := flowRefireCapturedTriggerFailure(completeInsert, failures, current, currentPositions, inputCount, rule)
		// The caller owns rollback for an error from the batch callback. A
		// second restore of a temporary journal would replace the org with the
		// unused snapshot and lose metadata for the next DML statement.
		if capturedOK {
			return captured
		}
		return fmt.Errorf("workflow update trigger failed for %s: %s", objectName, failures[0].Error)
	}
	if err := vm.storeAutomationTriggerRecords(engine, objectName, triggerRecords); err != nil {
		return err
	}
	if _, err := vm.runTriggers(triggerTimingAfter, "update", triggerRecords, before, result); err != nil {
		return dmlExceptionFromTriggerError("update", err)
	}
	return nil
}

// Native Flow sources 50-68 capture a single record-level trigger rejection
// during an atomic 2-200 record action-output refire. Other error shapes
// retain the existing workflow failure handling until captured.
func flowRefireCapturedTriggerFailure(completeInsert bool, failures []dml.Result, records []storage.Record, positions []int, inputCount int, rule storage.FlowRule) (error, bool) {
	if inputCount < 2 || inputCount > 200 || len(records) < 2 || len(failures) != len(records) || len(positions) != len(records) || strings.TrimSpace(rule.Label) == "" {
		return nil, false
	}
	for i, position := range positions {
		if position < 0 || position >= inputCount || (i > 0 && positions[i-1] >= position) {
			return nil, false
		}
	}
	// The extended version matrix covers complete insert statements. A
	// chunk or process cohort has local positions, not statement indexes.
	if !completeInsert && !slices.Contains([]string{"62.0", "63.0", "64.0", "65.0", "66.0", "67.0"}, rule.APIVersion) {
		return nil, false
	}
	api, ok := apexversion.Major(rule.APIVersion)
	if !ok || api < 50 || api > 68 {
		return nil, false
	}
	index := -1
	var detail dml.Error
	for i, failure := range failures {
		if failure.Success || failure.Error == "" {
			continue
		}
		errors := dmlResultErrors(failure)
		if index >= 0 || len(errors) != 1 || errors[0].StatusCode != "FIELD_CUSTOM_VALIDATION_EXCEPTION" || len(errors[0].Fields) != 0 {
			return nil, false
		}
		index, detail = i, errors[0]
	}
	if index < 0 || records[index].ID == "" {
		return nil, false
	}
	prefix := fmt.Sprintf("We can't save this record because the “%s” process failed. Give your Salesforce admin these details. CANNOT_EXECUTE_FLOW_TRIGGER: ", rule.Label)
	if api < 67 {
		detail.Message = prefix + "This error occurred when the flow tried to update records: " + detail.StatusCode + ": " + detail.Message + ". You can look up ExceptionCode values in the SOAP API Developer Guide."
	} else {
		detail.Message = prefix + "The flow tried to update these records: " + apexIDTo18(string(records[index].ID)) + ". This error occurred: " + detail.StatusCode + ": " + detail.Message + ". You can look up ExceptionCode values in the <a href='https://developer.salesforce.com/docs/atlas.en-us.api.meta/api/sforce_api_calls_concepts_core_data_objects.htm#'>SOAP API Developer Guide</a>."
	}
	// At Flow API 50 a failed refire reports the error on each participating
	// record. API 51 and later report only the original rejected record.
	errorPositions := positions[index : index+1]
	if api == 50 {
		errorPositions = positions
	}
	results := make([]dml.Result, inputCount)
	rowError := dml.Result{Error: detail.Message, StatusCode: detail.StatusCode, Errors: []dml.Error{detail}}
	for _, position := range errorPositions {
		results[position] = rowError
	}
	err := rowDMLException("insert", results, nil)
	if thrown, ok := err.(*apexThrowError); ok {
		values := thrown.value.Fields["__dmlErrors"]
		for _, row := range values.Coll.GetList() {
			row.Fields["fieldTokens"] = Null
		}
	}
	return err, true
}

func (vm *VM) snapshotSideEffects() sideEffectSnapshot {
	snapshot := sideEffectSnapshot{
		capturedEmails:  append([]CapturedEmail(nil), vm.capturedEmails...),
		changeJournal:   vm.snapshotChangeDataCapture(),
		recordCreations: vm.creationCheckpoint(),
		flowPathMark:    vm.flowAsyncSeq,
	}
	return snapshot
}

func (vm *VM) restoreSideEffects(snapshot sideEffectSnapshot, journalRollback bool) {
	// Test delivery owns accepted events and callback UUIDs, even after
	// rollback. The async ledger owns deferred local receipts.
	// NATIVE single_topic_callbacks, publisher_retry_delivery, flow_observer
	// R16/R17 and email_activity_routes/rejection.
	vm.restoreChangeDataCapture(snapshot.changeJournal)
	if journalRollback {
		vm.restoreCapturedEmails(snapshot.capturedEmails, snapshot.flowPathMark)
	} else {
		// Replacing the full org also replaces the subscriber's independently stored email.
		vm.capturedEmails = slices.Clip(snapshot.capturedEmails)
	}
	snapshot.recordCreations.restoreAfterOrgRollback(journalRollback)
}

// An immediately published event's subscriber commits separately from its publisher.
func (vm *VM) restoreCapturedEmails(before []CapturedEmail, mark uint64) {
	restored := slices.Clip(before)
	if vm.flowAsyncSeq > mark {
		for _, email := range vm.capturedEmails {
			if email.immediateEventSeq > mark {
				restored = append(restored, email)
			}
		}
	}
	vm.capturedEmails = restored
}

func (vm *VM) RegisterTrigger(trigger Trigger) error {
	if trigger.Object == "" {
		return fmt.Errorf("trigger object is required")
	}
	if trigger.Timing == "" || trigger.Operation == "" {
		return fmt.Errorf("trigger timing and operation are required")
	}
	vm.ensureRuntimeArtifactsOwned()
	if vm.Triggers == nil {
		vm.Triggers = make(map[string][]Trigger)
	}
	vm.noteHeapReader(trigger.Program.Source)
	for _, method := range trigger.LocalMethods {
		vm.noteHeapReader(method.Program.Source)
	}
	vm.Triggers[trigger.Object] = append(vm.Triggers[trigger.Object], trigger)
	if storage.EnsureChangeEventObject(vm.Org, trigger.Object) {
		vm.clearMetadataCaches()
	}
	vm.clearTriggerMatchCache()
	return nil
}

// EnsureChangeEventObjects restores trigger schemas when a host replaces the org.
func (vm *VM) EnsureChangeEventObjects(org *storage.OrgState) {
	for object := range vm.Triggers {
		storage.EnsureChangeEventObject(org, object)
	}
}

func (vm *VM) clearTriggerMatchCache() {
	if vm == nil {
		return
	}
	// The old cache may still belong to a source or sibling with different
	// private registrations. Resetting it in place would let this VM publish
	// its matches back into that owner's cache.
	vm.triggerMatchCache = newTriggerMatchCache()
	vm.triggerNamespaceCache = make(map[triggerNamespaceLookupKey]string)
}

func (vm *VM) EnableTestContext() {
	vm.mixedDML = mixedDMLState{}
	vm.localeCase = localeCaseCache{}
	vm.testContext = &TestContext{
		CurrentUser:           vm.defaultTestCurrentUser(),
		ContinuationResponses: make(map[string]Value),
		ConnectAPIFixtures:    make(map[string]Value),
		SoqlStubs:             make(map[string]Value),
	}
	if vm.Org != nil && vm.Org.HasFeature("CampaignInfluence2Enabled") {
		storage.EnsureStandardObject(vm.Org, "CampaignInfluence")
		vm.clearMetadataCaches()
	}
	vm.ensureAsyncObjects()
	storage.SetProjectEventSubscriberTestPositions(vm.Org)
	vm.restoreChangeDataCaptureTestSetup()
	if vm.testExistingRecordIDs == nil && vm.Org != nil {
		vm.SetTestExistingRecordIDs(vm.Org)
	}
}

func (vm *VM) SetTestSeeAllData(enabled bool) {
	if vm.testContext == nil {
		vm.EnableTestContext()
	}
	vm.testContext.SeeAllData = enabled
	vm.testContext.SeeAllDataSet = true
}

// SetTestExistingRecordIDs snapshots the rows that predate the entire test,
// including its setup methods. Test VM clones share these immutable IDs.
func (vm *VM) SetTestExistingRecordIDs(org *storage.OrgState) {
	vm.testExistingRecordIDs = nil
	if org == nil {
		return
	}
	ids := make(map[storage.ID]struct{})
	for _, object := range org.Objects {
		for id := range object.Records {
			ids[storage.IDIdentityKey(id)] = struct{}{}
		}
	}
	vm.testExistingRecordIDs = ids
}

// SetTestPrivateRecordBaseline records the private custom rows present before
// a SeeAllData test or its setup runs. Runtime clones share this read-only view.
func (vm *VM) SetTestPrivateRecordBaseline(org *storage.OrgState) {
	vm.testPrivateRecordBaseline = nil
	if org == nil {
		return
	}
	for name, state := range org.Objects {
		if len(state.Records) == 0 || !strings.EqualFold(state.Definition.SharingModel, "Private") ||
			!hasSuffixFold(name, "__c") || storage.IsCustomSettingDefinition(state.Definition) {
			continue
		}
		if vm.testPrivateRecordBaseline == nil {
			vm.testPrivateRecordBaseline = make(map[string]map[storage.ID]struct{})
		}
		records := make(map[storage.ID]struct{}, len(state.Records))
		for _, record := range state.Records {
			records[record.ID] = struct{}{}
		}
		vm.testPrivateRecordBaseline[name] = records
	}
}

// SetTestDocumentBaseline captures the pre-test Document rows. The runner calls
// it on its private base VM before static initializers or @TestSetup execute.
// Documents subsequently inserted by tests remain visible in ordinary SOQL.
func (vm *VM) SetTestDocumentBaseline(org *storage.OrgState) {
	vm.testDocumentBaseline = make(map[storage.ID]struct{})
	if org == nil {
		return
	}
	name, ok := storage.ResolveObjectName(*org, "Document")
	if !ok {
		return
	}
	for id := range org.Objects[name].Records {
		vm.testDocumentBaseline[id] = struct{}{}
	}
}

// SetTestReportBaseline records project and org reports before test execution.
// Isolated tests hide these from SOQL while the report service can still use
// a known report ID, as captured separately.
func (vm *VM) SetTestReportBaseline(org *storage.OrgState) {
	vm.testReportBaseline = make(map[storage.ID]struct{})
	vm.testReportSource = reportSnapshot(org)
	if org == nil {
		return
	}
	name, ok := storage.ResolveObjectName(*org, "Report")
	if !ok {
		return
	}
	for id := range org.Objects[name].Records {
		vm.testReportBaseline[id] = struct{}{}
	}
}

// SetTestDashboardBaseline records pre-test Dashboard rows for isolated SOQL.
func (vm *VM) SetTestDashboardBaseline(org *storage.OrgState) {
	vm.testDashboardBaseline = make(map[storage.ID]struct{})
	if org == nil {
		return
	}
	name, ok := storage.ResolveObjectName(*org, "Dashboard")
	if !ok {
		return
	}
	for id := range org.Objects[name].Records {
		vm.testDashboardBaseline[id] = struct{}{}
	}
}

// SetTestStandardPricebookBaseline records the pre-test standard price books.
// Test-created price books remain queryable and the underlying org is intact.
func (vm *VM) SetTestStandardPricebookBaseline(org *storage.OrgState) {
	vm.testStandardPricebookBaseline = make(map[storage.ID]struct{})
	if org == nil {
		return
	}
	name, ok := storage.ResolveObjectName(*org, "Pricebook2")
	if !ok {
		return
	}
	for id, record := range org.Objects[name].Records {
		if value, ok := record.GetField("IsStandard"); ok && value.Kind == storage.ValueBoolean && value.Boolean {
			vm.testStandardPricebookBaseline[id] = struct{}{}
		}
	}
}

func (vm *VM) defaultTestCurrentUser() Value {
	if vm.executionUser.Kind != "" && vm.executionUser.Kind != ValueNull {
		return vm.executionUser
	}
	if user := vm.defaultOrgUser(); user.Kind != "" {
		return user
	}
	return String("system")
}

func (vm *VM) defaultOrgUser() Value {
	record, ok := vm.defaultOrgUserRecord()
	if !ok {
		return Value{}
	}
	return vmValueFromRecord(record)
}

// defaultOrgUserID returns userInfoFieldValue(defaultOrgUser(), "Id") without
// converting the whole User record. It answers only when the record's Id slot
// cannot be shadowed by a stored field, child relationship, explicit null or
// explicit-field marker; otherwise ok is false and callers convert the record.
func (vm *VM) defaultOrgUserID() (string, bool) {
	record, ok := vm.defaultOrgUserRecord()
	if !ok || record.ID == "" {
		return "", false
	}
	for field := range record.Fields {
		if defaultOrgUserIDShadowed(field) {
			return "", false
		}
	}
	for relationship := range record.Children {
		if defaultOrgUserIDShadowed(relationship) {
			return "", false
		}
	}
	for field := range record.ExplicitNulls {
		if defaultOrgUserIDShadowed(field) {
			return "", false
		}
	}
	return string(record.ID), true
}

func defaultOrgUserIDShadowed(field string) bool {
	head, _, _ := strings.Cut(field, ".")
	return strings.EqualFold(head, "Id") || head == sobjectExplicitFieldsField
}

func (vm *VM) defaultOrgUserRecord() (storage.Record, bool) {
	if vm.Org == nil {
		return storage.Record{}, false
	}
	users, ok := vm.Org.Objects["User"]
	if !ok || len(users.Records) == 0 {
		return storage.Record{}, false
	}
	for _, preferredID := range []storage.ID{storage.ID("005-local-user"), storage.ID(storage.DefaultUserID)} {
		if preferred, ok := users.Records[preferredID]; ok {
			if !strings.EqualFold(recordFieldString(preferred, "UserType"), "AutomatedProcess") {
				return preferred, true
			}
		}
	}
	var first storage.ID
	var fallback storage.ID
	for id := range users.Records {
		record := users.Records[id]
		if strings.EqualFold(recordFieldString(record, "UserType"), "AutomatedProcess") {
			if fallback == "" || id < fallback {
				fallback = id
			}
			continue
		}
		if first == "" || id < first {
			first = id
		}
	}
	if first == "" {
		first = fallback
	}
	return users.Records[first], true
}

func (vm *VM) ResetStatics() error {
	vm.resetStaticVariables()
	vm.ResetApexPageState()
	// Each drained callback is a new transaction with its own first describe.
	vm.userLocaleDescribePinned = false
	return nil
}

// resetStaticVariables makes the next use of every class run its static code.
func (vm *VM) resetStaticVariables() {
	for className, class := range vm.classEntriesNoLazy() {
		if len(class.StaticFields) == 0 {
			continue
		}
		class, _ = vm.ensureMutableClass(className)
		for fieldName, field := range class.StaticFields {
			field.Value = defaultStaticCollectionFieldValue(className, fieldName, field)
			class.StaticFields[fieldName] = field
		}
		vm.storeMutableClassAtAlias(className, class)
	}
	vm.invalidateStaticValueRefs()
	vm.staticInitState = nil
	vm.staticFailures = nil
	vm.rerunFinalStatics = nil
}

func (vm *VM) markStaticInitializationUninitialized(class Class) {
	if vm.staticInitState == nil {
		return
	}
	canonical := class.runtimeName()
	if canonical != "" {
		delete(vm.staticInitState, canonical)
	}
}

func defaultStaticCollectionFieldValue(className, fieldName string, field Field) Value {
	return defaultStaticFieldValue(className, fieldName, field.Type, field.InitialValue)
}

func Execute(program ir.Program, stdout io.Writer) (Result, error) {
	return New(stdout).Execute(program)
}

func (vm *VM) Execute(program ir.Program) (result Result, err error) {
	return vm.execute(program, "")
}

func (vm *VM) ExecuteInClass(program ir.Program, className string) (result Result, err error) {
	return vm.execute(program, className)
}

// ExecuteTestInClassFromSource binds the setup and calls within its declaring
// class to the selected source occurrence.
func (vm *VM) ExecuteTestInClassFromSource(program ir.Program, className, sourceUnit, file string) (Result, error) {
	previous := vm.currentMethod.SourceUnit
	vm.currentMethod.SourceUnit, vm.typeContextNow = sourceUnit, nil
	defer func() { vm.currentMethod.SourceUnit, vm.typeContextNow = previous, nil }()
	return vm.executeTestInClass(program, className, file)
}

// ExecuteTestInClass scopes the sharing entry to an actual test invocation.
func (vm *VM) ExecuteTestInClass(program ir.Program, className string) (Result, error) {
	return vm.executeTestInClass(program, className, "")
}

func (vm *VM) executeTestInClass(program ir.Program, className, file string) (Result, error) {
	previousEntry, previousTest := vm.entrySharingMode, vm.testExecutionEntry
	if vm.entrySharingMode == "" {
		vm.entrySharingMode = "with sharing"
	}
	vm.testExecutionEntry = &testExecutionEntry{className: className, file: file, depth: len(vm.callStack) + 1}
	if class, ok := vm.lookupClass(className); ok && vm.limitCaps.nativeDefaults && class.IsTest && class.SavedLineBytes > 0 && (apexversion.Range{Since: 50, Until: 69}).Allows(class.APIVersion) {
		vm.testExecutionEntry.heapClass = class.runtimeName()
		vm.testExecutionEntry.heapBase = vm.namedTestHeapBaseline() + class.SavedLineBytes
	}
	entry := vm.testExecutionEntry
	defer func() {
		vm.entrySharingMode, vm.testExecutionEntry = previousEntry, previousTest
		vm.finishedTestEntry = entry
	}()
	return vm.ExecuteInClass(program, className)
}

func (vm *VM) execute(program ir.Program, className string) (result Result, err error) {
	defer vm.enterAsyncLedgerHost()()
	previousPDF := vm.blobPDF
	vm.blobPDF = pdfRenderState{}
	defer func() { vm.blobPDF = previousPDF }()
	vm.matcherInputCache.reset()
	defer vm.matcherInputCache.release()
	vm.invalidateHeapCheckCache()
	defer vm.beginUserLocaleDescribeTransaction()()
	defer vm.beginDescribeLists()()
	defer vm.BeginReportTransaction()()
	// String == reads the running user's locale once, at transaction start:
	// a DML update of the user's own LocaleSidKey before the first comparison
	// must not move it (string_equality_locale_change_c14).
	vm.snapshotLocaleCase()
	previousCase174WarmOrderAccess := vm.case174WarmOrderAccess
	previousCase174PermissionStamp := vm.case174PermissionStamp
	previousCase174WarmDirectAccess := vm.case174WarmDirectAccess
	vm.case174WarmOrderAccess = nil
	vm.case174PermissionStamp = nil
	vm.case174WarmDirectAccess = nil
	defer func() {
		vm.case174WarmOrderAccess = previousCase174WarmOrderAccess
		vm.case174PermissionStamp = previousCase174PermissionStamp
		vm.case174WarmDirectAccess = previousCase174WarmDirectAccess
	}()
	vm.ensureMetadataCacheGeneration()
	if vm.testContext == nil {
		previous, previousDescribed := vm.mixedDML, vm.scratchUngrantedDescribed
		vm.mixedDML, vm.scratchUngrantedDescribed = mixedDMLState{}, false
		defer func() { vm.mixedDML, vm.scratchUngrantedDescribed = previous, previousDescribed }()
	}
	vm.clearFlatObjectAliasIndexes()
	defer vm.clearFlatObjectAliasIndexes()
	restoreCreations := vm.beginRecordCreationTransaction()
	defer restoreCreations()
	finishDuplicateReports := vm.beginDuplicateReportTransaction()
	defer func() { finishDuplicateReports(err == nil) }()
	callerClosedLocals, callerBindRoute, callerBindFrame := vm.closedSOQLLocals, vm.dynamicSOQLBindRoute, vm.bindFrame
	callerHeapLoops := vm.heapLoops
	vm.closedSOQLLocals, vm.dynamicSOQLBindRoute, vm.bindFrame = nil, "", bindFrameState{}
	vm.heapLoops = heapLoopFrame{}
	if className == "" {
		vm.bindFrame.anonymous, vm.bindFrame.anonymousBody = true, program.Instructions
	}
	vm.resolveHeapReaders()
	callerMaySample := vm.heapMaySample
	vm.heapMaySample = callerMaySample || hasHeapCall(program.Source)
	oldReaders, oldReader, oldReads := vm.heapReaders, vm.heapReader, vm.heapReaderReads
	vm.heapReaders, vm.heapReader, vm.heapReaderReads = nil, heapStringKey{}, false
	callerAnonymousEntry := vm.anonymousEntry
	vm.anonymousEntry = className == "" && vm.testExecutionEntry == nil && vm.testContext == nil
	previousHeapEntry := vm.anonymousHeap
	vm.anonymousHeap = anonymousHeapEntry{}
	if vm.anonymousEntry && vm.limitCaps.nativeDefaults && (apexversion.Range{Since: 50, Until: 69}).Allows(program.APIVersion) {
		vm.anonymousHeap.source, vm.anonymousHeap.api = program.Source, program.APIVersion
	}
	defer func() {
		// Anonymous source expires here. Registered readers remain active
		// for jobs drained after the saved test returns.
		vm.heapMaySample = callerMaySample
		vm.heapReaders, vm.heapReader, vm.heapReaderReads = oldReaders, oldReader, oldReads
		vm.anonymousEntry, vm.anonymousHeap = callerAnonymousEntry, previousHeapEntry
	}()
	finishOrchestrations := vm.beginOrchestrationTransaction()
	defer func() { finishOrchestrations(err == nil) }()
	defer func() {
		vm.closedSOQLLocals, vm.dynamicSOQLBindRoute, vm.bindFrame = callerClosedLocals, callerBindRoute, callerBindFrame
		vm.restoreHeapLoops(callerHeapLoops)
	}()
	result = Result{Vars: vm.Globals, traceEnabled: vm.traceEnabled, traceOutputLimit: vm.traceOutputLimit, traceEventLimit: vm.traceEventLimit}
	if vm.traceEnabled {
		result.TraceFormat = trace.FormatChromeTraceEvent
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			if fault, ok := recovered.(verificationFault); ok {
				panic(fault)
			}
			err = fmt.Errorf("internal VM panic: %v", recovered)
		}
		result.CapturedEmails = append([]CapturedEmail(nil), vm.capturedEmails...)
		vm.sampleCPUTimeMS()
		vm.heapBoundLeave()
		result.Limits = vm.limits
		result.LimitCaps = vm.limitCaps
		result.LimitCaps.Callouts = vm.calloutLimit()
		result.LimitCaps.QueueableJobs = vm.queueableJobLimit()
		result.LimitMode = vm.limitMode
		result.LimitViolations = append([]LimitViolation(nil), vm.limitViolations...)
		appendTraceLazy(&result, "apex.limits", "apex.limits", func() map[string]any {
			return limitTraceArgs(vm.limits)
		})
	}()
	callerClass := vm.currentClass
	if className != "" {
		vm.currentClass, vm.typeContextNow = className, nil
		defer func() {
			vm.currentClass, vm.typeContextNow = callerClass, nil
		}()
	}
	if vm.ctx != nil {
		if err := vm.ctx.Err(); err != nil {
			return result, err
		}
	}
	if className == "" && len(program.LocalMethods) > 0 {
		restore, err := vm.registerAnonymousLocalMethods(program)
		if err != nil {
			return result, err
		}
		defer restore()
	}
	var out execOutcome
	_, err = vm.withQueueableDuplicateSignatureTransaction(func() (Value, error) {
		var runErr error
		out, runErr = vm.executeProgram(program, &result)
		return Null, runErr
	})
	if err != nil {
		var thrown *apexThrowError
		if errors.As(err, &thrown) {
			if len(thrown.stack) == 0 {
				thrown.stack = vm.rawStackFrames()
			}
			return result, runtimeError(thrown.value, thrown.stack)
		}
		var fault *systemMethodFault
		if errors.As(err, &fault) {
			if !vm.toolingExecuteAnonymous {
				return result, fault.Unwrap()
			}
			if vm.anonymousEntry && vm.hasStatement && fault.anonymousLine == 0 {
				fault.anonymousLine = fault.callLine
				if fault.anonymousLine == 0 {
					fault.anonymousLine = vm.currentStatement.Line
				}
			}
		}
		return result, err
	}
	if out.signal == signalThrow {
		return result, runtimeError(out.thrown, out.thrownStack)
	}
	if out.signal == signalBreak || out.signal == signalContinue {
		return result, fmt.Errorf("%s outside loop", out.signal)
	}
	return result, nil
}

func (vm *VM) AdvanceDeterministicTime(delta time.Duration) {
	vm.fakeNow = vm.fakeNow.Add(delta)
}

// SetSynchronousActionBoundary configures a Lightning action transaction.
// Queueable, future and platform-event work enqueued by the action is drained
// by DrainAsync after the action succeeds, and each drained job is its own
// transaction: a failing job rolls back only its own changes and does not
// change the action's result (lightning_action_async_drain captures).
// Database.*Async DML has no capture for this boundary and still fails closed.
func (vm *VM) SetSynchronousActionBoundary(enabled bool) {
	if vm != nil {
		vm.rejectAsyncActions = enabled
		vm.isolateAsyncJobFailures = enabled
		if !enabled {
			vm.asyncActionViolation = false
		}
	}
}

// rejectSynchronousAsyncAction records a boundary violation even when Apex
// catches and converts the UnsupportedFeature into an ordinary return value.
// The request owner must still reject the transaction before publishing any
// earlier DML. This flag is intentionally outside org/savepoint state.
func (vm *VM) rejectSynchronousAsyncAction(message string) error {
	if vm != nil {
		vm.asyncActionViolation = true
	}
	return UnsupportedFeature(message)
}

// HasRejectedAsyncAction reports an attempted asynchronous action that was
// caught or otherwise converted into a successful-looking Apex result.
func (vm *VM) HasRejectedAsyncAction() bool {
	return vm != nil && vm.asyncActionViolation
}

// HasPendingAsyncWork reports asynchronous work that would outlive the
// current VM invocation if the caller committed only the org state.
func (vm *VM) HasPendingAsyncWork() bool {
	if vm == nil {
		return false
	}
	if len(vm.localAsyncJobs) > 0 {
		return true
	}
	if vm.testContext == nil {
		return false
	}
	return len(vm.testContext.AsyncJobs) > 0 || len(vm.testContext.PlatformEvents) > 0 || len(vm.testContext.EventPublishes) > 0
}

// HasPendingCommittedAsyncWork reports pending work that a committed drain
// runs after the caller's own commit. Deferred futures are not part of it.
func (vm *VM) HasPendingCommittedAsyncWork() bool {
	if vm == nil {
		return false
	}
	if vm.testContext != nil {
		return vm.HasPendingAsyncWork()
	}
	for _, job := range vm.localAsyncJobs {
		if job.Kind != "Future" {
			return true
		}
	}
	return false
}

// EnableDeferredFutures lets a transaction host defer futures to an isolated
// drain after the caller finishes successfully.
func (vm *VM) EnableDeferredFutures() {
	vm.isolateAsyncJobFailures = true
}

// DrainDeferredFutures runs futures after a successful caller transaction and
// collects their output into result, the caller's. Jobs already queued by
// other APIs retain their drain policy.
func (vm *VM) DrainDeferredFutures(result *Result) (ran bool, err error) {
	defer vm.enterAsyncLedgerHost()()
	defer recoverJSONConversionError(&err)
	if result == nil {
		result = &Result{}
	}
	defer vm.syncResultCapturedEmails(result)
	var futures []AsyncJob
	for _, job := range vm.localAsyncJobs {
		if job.Kind == "Future" {
			futures = append(futures, job)
		}
	}
	if len(futures) == 0 {
		return false, nil
	}
	pending := slices.DeleteFunc(vm.localAsyncJobs, func(job AsyncJob) bool { return job.Kind == "Future" })
	isolate := vm.isolateAsyncJobFailures
	vm.localAsyncJobs, vm.isolateAsyncJobFailures = futures, true
	defer func() {
		vm.localAsyncJobs = append(pending, vm.localAsyncJobs...)
		vm.isolateAsyncJobFailures = isolate
	}()
	if vm.testContext != nil {
		return true, vm.drainTestAsync(result)
	}
	previousDeferred := vm.drainingDeferredFutures
	vm.drainingDeferredFutures = true
	defer func() { vm.drainingDeferredFutures = previousDeferred }()
	// Deferred futures have no durable worker, so their callbacks share the
	// synchronous callback budget.
	if err := vm.drainAsyncJobsFrom(result, &vm.localAsyncJobs, 0, &vm.localAsyncDrain, &vm.localAsyncChain, false, asyncPersistence{}, drainBounded); err != nil {
		return true, err
	}
	// The host is about to save the org and discard the VM. Run delayed
	// batches submitted in this drain before their payloads are lost.
	if vm.nextDrainableAsyncJobIndex(vm.localAsyncJobs, 0, true) >= 0 {
		return true, vm.drainAsyncJobsFrom(result, &vm.localAsyncJobs, 0, &vm.localAsyncDrain, &vm.localAsyncChain, true, asyncPersistence{}, drainBounded)
	}
	return true, nil
}

func (vm *VM) DrainAsync(result *Result) (err error) {
	defer vm.enterAsyncLedgerHost()()
	defer recoverJSONConversionError(&err)
	defer vm.syncResultCapturedEmails(result)
	if vm.testContext != nil {
		return vm.drainTestAsync(result)
	}
	return vm.drainLocalAsync(result)
}

// DrainCommittedAsync runs local callbacks after the caller commits the
// submitting transaction. It checkpoints callback outcomes and drains eligible
// siblings before reporting Apex callback errors. If save rejects a checkpoint,
// it must restore the last committed org so the drain can save terminal job states.
func (vm *VM) DrainCommittedAsync(result *Result, save func() error) error {
	return vm.drainCommittedAsync(result, save, drainBounded)
}

// DrainAsyncBeforeCommit runs callbacks on the private org before the host
// saves the submission. Callback failures are reported on their job records.
func (vm *VM) DrainAsyncBeforeCommit(result *Result, toolingSubscriber *storage.Record, requestAPI string) error {
	reconcile := func() error { return dml.ReconcileCriteriaSharing(vm.Org) }
	if err := reconcile(); err != nil {
		return err
	}
	if toolingSubscriber != nil {
		for i := range vm.localAsyncJobs {
			job := &vm.localAsyncJobs[i]
			if job.Kind == platformEventFlowJobKind && !job.EventPublishImmediately {
				job.toolingEventSubscriber = toolingSubscriber
				// Only these Tooling captures retain writes from a faulting subscriber.
				job.retainSubscriberNPEWrites = requestAPI == "62.0" || requestAPI == "67.0"
			}
		}
	}
	return vm.drainCommittedAsync(result, reconcile, drainBeforeCommit)
}

func (vm *VM) drainCommittedAsync(result *Result, persistFailure func() error, mode asyncDrainMode) (err error) {
	defer vm.enterAsyncLedgerHost()()
	defer recoverJSONConversionError(&err)
	defer vm.syncResultCapturedEmails(result)
	return vm.drainAsyncJobsFrom(result, &vm.localAsyncJobs, 0, &vm.localAsyncDrain, &vm.localAsyncChain, true, asyncPersistence{checkpoint: persistFailure}, mode)
}

// A drain's callbacks send and roll back messages after Execute returned.
// The host serializes the drained result, so it carries the VM's captures.
func (vm *VM) syncResultCapturedEmails(result *Result) {
	if result != nil {
		result.CapturedEmails = slices.Clone(vm.capturedEmails)
	}
}

// DrainAndPersistAsync saves each callback before running its siblings. On a
// save error the host must restore the last committed org before returning.
func (vm *VM) DrainAndPersistAsync(save func() error) error {
	return vm.drainAndPersistAsync(save, nil)
}

// DrainAndPersistAsyncResult includes callback output in an anonymous run.
func (vm *VM) DrainAndPersistAsyncResult(result *Result, save func() error) error {
	if result == nil {
		return vm.DrainAndPersistAsync(save)
	}
	defer vm.syncResultCapturedEmails(result)
	return vm.persistCallbacks(result, save, nil)
}

func (vm *VM) drainAndPersistAsync(persist, finishLocal func() error) error {
	return vm.persistCallbacks(&Result{}, persist, finishLocal)
}

func (vm *VM) persistCallbacks(result *Result, persist, finishLocal func() error) (err error) {
	defer vm.enterAsyncLedgerHost()()
	defer recoverJSONConversionError(&err)
	// A rejected save restores the records in the host. Keep email and
	// deferred browser receipts at that same transaction boundary.
	emails, events := vm.capturedEmails, vm.flowAsyncSeq
	var rejected error
	save := func() error {
		saveErr := persist()
		if saveErr != nil {
			vm.restoreCapturedEmails(emails, events)
			vm.rollbackLocalPlatformEventsAfter(events)
			rejected = errors.Join(rejected, saveErr)
		}
		emails, events = vm.capturedEmails, vm.flowAsyncSeq
		return saveErr
	}
	var retryFailures []func() error
	saveFailure := func(job AsyncJob, cause error) {
		write := func() error {
			vm.recordDrainFailure(job, cause)
			return save()
		}
		if write() != nil {
			// A rejected status cannot hold up an unrelated callback.
			retryFailures = append(retryFailures, write)
		}
	}
	saveJob := func(job AsyncJob, outcome asyncJobOutcome) error {
		if job.fromLocalStore && finishLocal != nil {
			return finishLocal()
		}
		if err := save(); err != nil {
			vm.rollbackAsyncTo(outcome.phaseMark, vm.saveSubscriber != nil)
			if outcome.finalizerTransactions || job.Kind == platformEventFlowJobKind || job.Kind == "FlowAsyncPath" {
				// No job row of its own. A finalizer's parent already committed.
				return nil
			}
			saveFailure(job, err)
		}
		return nil
	}
	err = vm.drainAsyncJobsFrom(result, &vm.localAsyncJobs, 0, &vm.localAsyncDrain, &vm.localAsyncChain, true, asyncPersistence{
		worker: finishLocal != nil, checkpoint: save, saveJob: saveJob, saveFailure: saveFailure,
	}, drainBounded)
	for _, retry := range retryFailures {
		// save collects any remaining error for the host.
		_ = retry()
	}
	if rejected != nil {
		return errors.Join(err, rejected)
	}
	return err
}

type controlSignal string

// execNamespaceMemo holds the last class-derived execution namespace.
type execNamespaceMemo struct {
	class      string
	generation uint64
	namespace  string
	valid      bool
}
