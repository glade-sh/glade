package dml

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

type FlowBeforeUpdateTrigger func(rows, prior []storage.Record) ([]Result, error)

type Engine struct {
	// Each source row has its own save, even when interviews run in rounds.
	flowSaves  map[storage.ID]*string
	beforeFlow *string
	// Apex saves these relationship changes through its trigger pipeline
	// before the Contact's after triggers.
	PendingContactRelations map[storage.ID]ContactRelationChanges
	// SourceAPIVersion is the executing Apex version when the engine has an
	// Apex caller. Other callers use the org's API version.
	SourceAPIVersion string
	// EarlierRefusalsOnly is set for Apex saved before API 50, which keeps
	// the 0.5.4 answer where a new refusal has no row there. REST, Bulk and
	// other callers that are no Apex class leave it unset.
	EarlierRefusalsOnly bool
	Org                 *storage.OrgState
	// SkipEmailAddressValidation disables EmailMessage address-format checks for
	// host-generated messages (Messaging.sendEmail); direct DML keeps them.
	SkipEmailAddressValidation bool
	IDs                        storage.IDGenerator
	Now                        func() time.Time
	UserID                     storage.ID
	PermissionUserFields       map[string]storage.Value
	// ToolingExecuteAnonymous identifies the Apex request, including saved code it calls.
	ToolingExecuteAnonymous bool
	SOAPExecuteAnonymous    bool
	// UserHasCustomPermission consults the host's current execution-user context.
	UserHasCustomPermission func(string) bool
	// PermissionSources returns the permission sets that count for a user in the
	// host's current context. Without it the rows and the clock decide.
	PermissionSources func(storage.ID) *storage.UserGrants
	// RecordTypesForCurrentUser applies the Apex caller's profile mappings
	// when checking an explicit record type on insert.
	RecordTypesForCurrentUser func(string, []storage.RecordTypeInfo) []storage.RecordTypeInfo
	// DuplicateMatcher lets Apex apply its current sharing and field access
	// through the common duplicate evaluator. Non-Apex callers use the evaluator directly.
	DuplicateMatcher func(storage.DuplicateRule, storage.Record, func(storage.ID) bool) (DuplicateResult, bool)
	// DuplicatePeerMatcher is DuplicateMatcher limited to the given records, the
	// ones the current statement inserted earlier. Nil scans them without access checks.
	DuplicatePeerMatcher func(storage.DuplicateRule, storage.Record, map[storage.ID]storage.Record) (DuplicateResult, bool)
	Options              Options
	FlowActionInvoker    func(storage.FlowAction, storage.Record) error
	// FlowMatchObserver is called once each time a flow rule matches a record.
	// It is advisory and must not change execution.
	FlowMatchObserver func()
	// FlowPathEnqueuer submits matched deferred paths to the host transaction.
	FlowPathEnqueuer func(string, storage.FlowRule, storage.FlowPath, storage.ID)
	// SystemTimestampObserver reports generated audit timestamps to the host
	// clock. Explicit record dates do not pass through this observer.
	SystemTimestampObserver func(time.Time)
	// ChangeObserver receives successful record mutations. Snapshots belong to
	// the engine; observers must copy anything retained after this call.
	ChangeObserver func(operation string, before, after storage.Record)
	// ChangeCheckpoint captures observer state for engine-owned rollbacks.
	ChangeCheckpoint func() func()
	// DeleteSideEffectCheckpoint captures host effects for rollback of a rejected delete row.
	DeleteSideEffectCheckpoint func() func()
	// BeginFlowAttempt opens a save that the engine may take back and run again.
	// The function keeps, or takes back, its charges, events and log.
	BeginFlowAttempt func() (end func(keep bool))
	heldSource       storage.ID // The record whose interview holds a create.
	// SnapshotSideEffects saves host effects that must be restored with a full org snapshot.
	SnapshotSideEffects func() func()
	// FlowDML submits the ordered records of one save element to Apex.
	FlowDML func(string, []storage.Record, Options) ([]Result, error)
	// BeginFlowRecordUpdate supplies the target's before-update trigger and a
	// checkpoint for host effects, including jobs submitted by nested automation.
	BeginFlowRecordUpdate func(object string) (FlowBeforeUpdateTrigger, func())
	// FlowActionInvokerWithContext receives the values materialized by Flow
	// assignments and lookups for an Apex action. The legacy invoker remains
	// available for callers that only model the triggering record.
	FlowActionInvokerWithContext func(storage.FlowAction, storage.Record, FlowActionContext) error
	// FlowActionBatchInvoker invokes one Apex action for an ordered cohort of
	// interviews. Each request's Output callback receives its own result.
	FlowActionBatchInvoker func(storage.FlowAction, []FlowActionRequest) error
	// ProcessRecordUpdater saves one process element's records in one DML with
	// the caller's Apex trigger orchestration. Without it a process's update
	// runs record by record through updateOne.
	ProcessRecordUpdater func([]storage.Record) ([]Result, error)
	// ProcessRecordCreator batches the captured after-save Create Records cohort.
	ProcessRecordCreator func([]storage.Record) ([]Result, error)
	// ProcessActionFailure renders an Apex action's failure as "Type: message",
	// or "" when the failure did not come from Apex.
	ProcessActionFailure func(error) string
	// CapturedMixedAfterSaveErrorSuffix supplies route-specific Salesforce detail.
	CapturedMixedAfterSaveErrorSuffix func() string
	// The host owns the governor window and creates a queue only on demand.
	FlowHost interface {
		ChargeFlowQuery() error
		NewFlowPathEnqueuer() func(string, storage.FlowRule, storage.FlowPath, storage.ID)
	}
	flowQueries map[flowQueryKey]*flowQuery
	// FlowSources is the number of records whose flows this engine runs, if the
	// host knows it. One interview needs only the first match of a query.
	FlowSources int
	// flowElement is the data element that saves now. flowStatements counts the
	// rows in the last statement of each.
	flowElement    flowQueryKey
	quickAction    bool            // The next save is that of a quick action.
	laterFlowPart  bool            // The next save belongs to the statement before it, see placePart.
	heldCreates    *flowSaveCohort // The before-delete cohort of a create that can wait.
	flowStatements map[flowQueryKey]int
	// sharedCharges has what the costliest run of each element cost in the running
	// delete, whose rows can run their flows in parts (shareDeleteCharges).
	sharedCharges map[flowChargeKey]FlowCharges
	sharedEdits   *sharedEditLog
	deleteRun     *flowDeleteRun
	// ownCharges counts the queries and statements of the elements themselves,
	// which chargeFlowQuery and joinFlowStatement share.
	ownCharges FlowCharges
	batchable  map[flowGraphKey]map[string]bool
	// FlowEmailBeforeInsert runs Apex before-insert triggers on a logged message.
	FlowEmailBeforeInsert func([]storage.Record) ([]Result, error)
	// FlowEmailAfterInsert runs Apex after-insert triggers on a logged message.
	FlowEmailAfterInsert func(storage.Record) ([]Result, error)
	// Process Builder can collect individual writes into a cohort.
	InvocableFlowRecordCreator func(storage.Record) (Result, error)
	InvocableFlowRecordUpdater func(storage.Record) (Result, error)
	// InvocableFlow marks an Invocable.Action interview over unsaved caller
	// records. Its AddItem text form appends "; item" and its decisions read
	// record variables (including RecordType relationships) from the frame.
	InvocableFlow      bool
	WorkflowEmailer    func(storage.WorkflowEmailAlert, storage.Record) error
	AutomationTracer   func(name string, args map[string]any)
	DeferAutomation    bool
	PriorRecords       map[storage.ID]storage.Record
	IsolationJournal   *storage.IsolationJournal
	saveAttempt        *SaveAttempt
	RecordCreations    *RecordCreations
	LookupHistoryScope *storage.LookupHistoryScope

	// RESTFlowAction marks an interview that the REST flow action route
	// started rather than Apex.
	RESTFlowAction bool

	// BeginDuplicateDetector starts a log code unit before evaluating active rules.
	BeginDuplicateDetector func() func()

	// BeginPlatformEventInterview starts the transaction of one event-triggered
	// Flow interview and returns the function that rolls it back. Without it a
	// failed interview reports its error to the caller.
	BeginPlatformEventInterview func() func() error
	// PlatformEventPublisher publishes an event record that an event-triggered
	// Flow interview created, once the interview finishes without a fault.
	PlatformEventPublisher func([]storage.Record) error
	// PlatformEventDirectPublisher publishes an event record that a Flow other
	// than an event-triggered one created, as soon as its element runs.
	PlatformEventDirectPublisher func([]storage.Record) error
	// FlowFaultDetail renders an Apex action's failure as the text of
	// $Flow.FaultMessage, or "" when the failure did not come from Apex.
	FlowFaultDetail func(error) string
	// FlowFaultInTest reports a run inside a test, where Salesforce words a
	// duplicate-value fault without the field or the record.
	FlowFaultInTest func() bool
	// AnonymousApex includes field labels on product integrity diagnostics.
	AnonymousApex bool
	// ApexSourceVersion is the source version for route-specific product rules.
	ApexSourceVersion string
	SavedApexTest     bool
	// User-mode Flow lookups and updates require object access and record visibility.
	UserModeRecordVisible func(objectName string, record storage.Record) bool
	// BlockerReadable lets a refused delete name its records, the one to
	// delete and each that blocks it. A host leaves it unset when it cannot
	// tell what its caller may read, and the refusal then names no record.
	BlockerReadable func(objectName string, record storage.Record) bool
	// SharingRecordVisible checks record sharing independently of object CRUD.
	SharingRecordVisible func(objectName string, record storage.Record) bool

	platformEventInterview bool
	// recordTriggeredFlow is positive while a record-triggered after-save flow
	// runs: its Create and Update Records elements save under the duplicate
	// rules, and its unhandled Apex action failures surface as the flow's
	// process failure (native rows in automation_residual_paths).
	recordTriggeredFlow  int
	activeFlowAPIVersion string
	// startedByApex is set while an interview runs that Apex started with
	// Flow.Interview.start.
	startedByApex             bool
	bundle                    bundleStatement
	pendingInterviewEvents    []storage.Record
	capturedMixedAfterSave    bool
	capturedCaseAfterSave     bool
	capturedBranchedAfterSave bool
	capturedShareReplacement  bool
	workflowDepth             int
	flowDepth                 int
	runningProcessRecords     []storage.ID
	// flowSourceRecords holds the triggering records of the after-save Flows now running.
	flowSourceRecords []storage.ID
	// flowReentryGuard holds source records whose running after-save Flow is writing them.
	flowReentryGuard []storage.ID
	// flowSourceUpdates collects those writes while the host batches their save.
	flowSourceUpdates *[]FlowSourceUpdate
	// flowSourceBase is the depth of flowSourceRecords when the collection began.
	flowSourceBase int
	workflowTasks  *[]FlowCreateRow
	// workflowTaskOnly reports the last workflow pass as tasks alone.
	workflowTaskOnly bool
	// See HoldRefusals.
	holdsRefusals bool
	heldRefusals  map[storage.ID][]heldRefusal
	// See KeepFlowEntry.
	flowEntries map[storage.ID]storage.Record
	// workflowRuns holds the workflow rules that have run in this save.
	workflowRuns map[workflowRuleRun]bool
	// flowBatch collects writes of the running save's interviews.
	flowBatch            *flowWriteBatch
	flowCreateRule       *storage.FlowRule
	flowCreateNames      map[string]bool
	summaryBatch         *summaryBatch
	automationTotals     []automationTotal
	totalsLand           bool
	pendingTotals        *storage.SummaryHold // Totals of this save that its parents have not seen yet.
	partOf               *Engine              // The save whose automation writes its own rows with this one.
	summaryOrder         []string
	summaryScan          func(string, int) // Number of rows visited by a roll-up scan.
	summaryUpdates       map[string]SummaryUpdate
	summaryHold          *storage.SummaryHold
	summaryHoldRelations []heldSummaryRelation
	summaryHoldSuspended bool
	summaryTakeScope     map[string]bool
	summaryRendered      map[string]storage.Record
	summaryRenderedOrder []string
	summaryLanded        map[string]storage.Value
	summaryLandedFields  map[string][]string
	summaryChanged       map[string][]string
	summaryLandedAbove   map[string]bool
	summaryCarried       map[summaryContribution]storage.SummaryChange
	summaryObjects       map[string]int
	summarySource        string
	automationRoll       map[string]bool
	uniqueBatch          *uniqueBatchContext
	assignmentBatch      map[string]int
	activityRefresh      *activityRefreshBatch
	uniqueFieldMap       map[string]bool
	activeValRules       map[string]bool
	uniqueFields         map[string][]string
	uniqueIndexes        map[string]map[string]map[storage.ID]bool
	SummaryByChild       *SummaryRelationCache
	KeptTotals           *KeptTotals // Set for the parts of one large save.
	subflowCache         map[string]cachedSubflow
	// flowConditional says for the steps of a loaded flow whether an update of $Record
	// in it has a filter. The key keeps the steps alive, so it names no other flow.
	flowConditional map[*storage.FlowStep]bool
	// flowFormulaDepth counts the formula fields that flowFormulaReadable is inside of.
	flowFormulaDepth int
	// flowUnanswered is what the last filter without an answer lacked.
	flowUnanswered flowUnanswered
	// flowBranchBeforeSave is set while a decision of a flow before the save is read.
	flowBranchBeforeSave bool

	pendingCreatedAutomation  map[storage.ID]bool
	activeCreatedAutomationID storage.ID
	duplicates                duplicateState
	duplicateCandidates       *duplicateCandidateIndex
	// personContactInsert marks the next insertOne as a person account's
	// platform-created contact.
	personContactInsert bool
}

// FlowActionContext contains the runtime references visible to a Flow Apex
// action. Collections and records are copied from the active Flow frame so an
// invoker can build the typed @InvocableMethod input without mutating Flow
// state.
type FlowActionContext struct {
	frame             *flowFrame
	Records           map[string]storage.Record
	Collections       map[string][]storage.Record
	PriorCollections  map[string]bool
	Scalars           map[string]storage.Value
	LookupOutputs     map[string]storage.Record
	LookupCollections map[string][]storage.Record
	// Formula evaluates a formula of the flow for this interview. It may be nil.
	Formula func(expression string) (storage.Value, bool)
	// Read is the reader of flow_value.go for this interview: a reference that the
	// loader has marked, or the source of an input. It may be nil.
	Read func(marked, source string) (storage.Value, bool)
	// unread names what Glade cannot read in an input (flow_action_unread.go), and saves
	// is set for a flow that a record or an event started, which goes on without it.
	unread func(input storage.WorkflowFieldUpdate) (what string, fails bool)
	saves  bool
	// Output receives this interview's element of the action's returned list.
	// Missing elements become null. It may be nil.
	Output func(storage.Value)
	// OutputFields receives the returned element's fields, keyed by lower-case
	// name, for the action's outputParameters. It may be nil.
	OutputFields func(map[string]storage.Value)
	// InterviewStartAPI is the Flow's API version when the action runs in the
	// top frame of an interview that Flow.Interview.start began, and empty
	// on every other route (record-triggered, subflow, event-triggered).
	InterviewStartAPI string
}

type FlowActionRequest struct {
	Record  storage.Record
	Context FlowActionContext
}

// FlowInterviewInput contains the values supplied to an autolaunched Flow
// interview. The engine reuses the same Flow frame and Apex-action path as
// record-triggered flows.
type FlowInterviewInput struct {
	apex FlowApexObjects
	// WithSharing supplies the caller context for DefaultMode record lookups.
	WithSharing bool
	// InterviewStart marks an interview that Apex started with
	// Flow.Interview.start.
	InterviewStart bool
	Scalars        map[string]storage.Value
	Records        map[string]storage.Record
	Collections    map[string][]storage.Record
}

// FlowInterviewOutput contains the values materialized by an autolaunched
// Flow. It intentionally uses the same storage-backed shapes as the input so
// the VM can expose output variables through Flow.Interview.getVariableValue
// without creating a second Flow execution path.
type FlowInterviewOutput struct {
	Scalars     map[string]storage.Value
	Records     map[string]storage.Record
	Collections map[string][]storage.Record
	Assigned    map[string]bool
}

type cachedSubflow struct {
	rule storage.FlowRule
	def  storage.ObjectDefinition
}

type SummaryRelationCache struct {
	mu             sync.RWMutex
	entries        map[string][]summaryRelation
	candidatesOnce sync.Once
	candidates     map[string][]summaryRelation
}

func NewSummaryRelationCache() *SummaryRelationCache {
	return &SummaryRelationCache{entries: make(map[string][]summaryRelation)}
}

func (c *SummaryRelationCache) load(childObjectName string) ([]summaryRelation, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	relations, ok := c.entries[childObjectName]
	return relations, ok
}

func (c *SummaryRelationCache) store(childObjectName string, relations []summaryRelation) {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.entries[childObjectName] = relations
	c.mu.Unlock()
}

type Options struct {
	// A criteria write opens a new Apex save inside the running flow.
	parentFlowDepth int
	parentDeleteRun *flowDeleteRun
	// AtomicDelete ends a delete with flows at the first attempt that refuses a
	// row. The host takes the statement back.
	AtomicDelete        bool
	flowSources         map[storage.ID]bool
	flowBatchOffset     *int
	nestedFlowBatch     bool
	independentFlowRows bool
	flowRecordAccess    bool
	flowStatementPaid   bool
	flowPartsAhead      bool // All parts are charged before the first one is saved.
	flowPartPaid        bool
	flowRepeatedRows    int // Rows that the element names more than once.
	// Starting at source API 60 an immediate scalar insert does not
	// consume a DML statement or row. Work performed by triggers still does.
	UnmeteredImmediateInsert bool
	// Partial Apex insert overloads whose external-ID width is measured in UTF-16.
	UTF16ExternalIDInsert bool
	// Set for platform changes to a Contact's primary relationship.
	GeneratedContactRelation bool
	// ApexSetupInsertRowsRefused marks a partial Database list insert that
	// refuses setup rows on their own records. The entry point charged the
	// statement, rows and CPU for the submitted list, and the row pipeline
	// fails the refused rows in place.
	ApexSetupInsertRowsRefused bool
	// ApexLoadData marks the insert of Test.loadData, whose triggers run once
	// with every record.
	ApexLoadData bool
	// ValidateSparseObjectPermissions applies the saved-test permission-set insert checks.
	ValidateSparseObjectPermissions bool
	// ApexKeepsPartnerActivation marks a save from Apex, whose explicit false
	// IsPartner does not deactivate a partner account. No other route has a row.
	ApexKeepsPartnerActivation bool
	// Version of the Apex code issuing the DML operation.
	ApexSourceAPIVersion string
	// ApexUserMode includes both explicit user mode and the source API default.
	ApexUserMode bool
	// IsolatedApexTest marks direct Apex inserts in tests without access to org data.
	IsolatedApexTest bool
	// SavedLetterheadAPI is set in an isolated saved test for default-mode
	// list insert statements and for partial scalar Database.insert calls
	// without an access level. Internal saves and upsert leave it unset.
	SavedLetterheadAPI string
	// SavedLetterheadListStatement marks a SavedLetterheadAPI insert that
	// came from a list statement rather than a scalar Database call.
	SavedLetterheadListStatement bool
	// SavedLetterheadRunAs marks a partial scalar SavedLetterheadAPI insert
	// inside a System.runAs block of the running user. Only a cleared row is
	// checked there.
	SavedLetterheadRunAs bool
	// SavedLoadedInsertAPI marks a default insert of one type of untouched,
	// default-loaded records from an isolated saved test without sharing.
	SavedLoadedInsertAPI string
	// SavedLoadedInsertCleared marks that route when every row was cleared
	// after an explicit write. The VM raises the platform fault.
	SavedLoadedInsertCleared bool
	// SavedLoadedInsertDeepCloned marks the cleared route when every row is a
	// List.deepClone() copy. The VM raises the platform exception.
	SavedLoadedInsertDeepCloned bool
	// SavedQueueInsertAPI is set for direct list statements in an isolated
	// saved test run by an administrator. It gates the enqueue insert check.
	SavedQueueInsertAPI string
	// PartialSave marks an allOrNone=false insert, update or upsert. It selects
	// the code of an internal platform error and the text of a duplicate policy.
	PartialSave bool
	// SavedInsertAPI is set for direct list statements in an isolated
	// saved test. Internal saves, upsert and Database calls leave it unset.
	SavedInsertAPI string
	// SavedTerritoryAPI scopes the member field-order rules to the captured
	// isolated-test shape. It is set for the same direct list statements.
	SavedTerritoryAPI string
	// SavedReferenceAPI is the isolated saved test API whose field inventory
	// supplies a dynamically assigned saved reference input. The VM sets it
	// only for the captured insert routes.
	SavedReferenceAPI string
	// QueryLocalReferenceObject and QueryLocalReferenceIDs name rows that a
	// query served from a query-local view. An insert reference to one of
	// those ids on that target object counts as found. The VM sets them only
	// for the captured stock template view route.
	QueryLocalReferenceObject string
	QueryLocalReferenceIDs    []storage.ID
	// UserModePermissionSetID carries the scoped access level through DML retries.
	UserModePermissionSetID string
	// ExplicitUserMode marks a Database call with an explicit
	// AccessLevel.USER_MODE; ExplicitUserModePartialRecord narrows it to a
	// partial single-record call.
	ExplicitUserMode, ExplicitUserModePartialRecord bool
	// UpdateSharingReadOnly enables the observed read-only sharing status
	// for a persisted record on selected Apex update routes.
	UpdateSharingReadOnly bool
	// AnonymousAssignmentRevoke applies the ID-based revocation semantics
	// observed for ordinary anonymous updates on PermissionSetAssignment.
	AnonymousAssignmentRevoke bool
	AssignmentRule            *storage.AssignmentRuleSelection
	// Apex insert/update statements enforce duplicate rules; explicit
	// Database.DMLOptions.DuplicateRuleHeader.allowSave saves Allow+Alert matches.
	EnforceDuplicateRules, AllowDuplicateSave bool
	// RecordTriggeredFlowCreate marks the host save of a record-triggered
	// Flow's Create Records rows: it checks and reports them as the Flow's own
	// insert did before the rows saved through Apex DML (no duplicate report;
	// the Flow-only custom-price check).
	RecordTriggeredFlowCreate bool
	// Captured Apex upsert duplicate rules cover unmatched Id insertion and
	// scalar custom-key insertion. Matched updates retain their existing policy.
	EnforceUpsertIDInsertDuplicateRules bool
	// Restrict newly enabled custom-key inserts to the observed rule shape.
	UpsertCapturedInsertRulesOnly bool
	// Upsert update checks are limited to captured, changed exact match fields.
	UpsertChangedExactDuplicatesOnly bool
	// UpsertRowsAreNew inserts every row without an Id: the caller matched them
	// when the save began, so a key that a trigger stored since is a duplicate.
	UpsertRowsAreNew bool
	// Preserve the shipping custom-key insertion behavior for list routes,
	// including lists reduced to one surviving row before the engine runs.
	PreserveCustomKeyUpsertList bool
	// Preserve the original Apex batch shape through validation and retries.
	ApexMultirowInput bool
	// Resolved access mode for captured Apex custom-object insert contracts.
	// Empty preserves non-Apex engine callers' existing record-type defaults.
	ApexRecordTypeInsertMode string
	// Running profile key for omitted custom-object record types in Apex inserts.
	ApexRecordTypeInsertProfile string
	// Validate wrong-type references in the captured Apex cross-object lookup path.
	ApexValidateCustomLookupInsert bool
	// Transport record writes validate the format of declared lookup IDs.
	ValidateLookupInsertIDs bool
	// ValidateRequestReferences: a route with captured parents. An update and an
	// upsert look for the parent, too, and an insert for a master.
	ValidateRequestReferences bool
	// Resolved access mode of an Apex update; USER_MODE rejects a record type
	// the running user's profile does not see (record_type_visibility rows).
	ApexRecordTypeUpdateMode string
	// ApexScratchUngrantedRecordTypes: the Apex insert or update runs at an
	// API version (50.0-68.0) where a scratch-ungranted record type
	// (ScratchUngrantedRecordTypesKey) is unavailable to the running user.
	// Otherwise such record types keep their baseline availability.
	ApexScratchUngrantedRecordTypes bool
	// ApexScratchUngrantedRecordTypeChecks: an explicit RecordTypeId on the
	// Apex insert or update is checked with scratch-ungranted record types
	// unavailable (every code in the chain runs at 50.0-68.0). Otherwise the
	// explicit check keeps their baseline availability.
	ApexScratchUngrantedRecordTypeChecks bool
	// Captured Apex insert routes reject an explicitly null person-account
	// record type, independently of their resolved access mode.
	ApexRejectNullPersonRecordType bool
	// A USER_MODE insert checks a supplied person record type against the
	// running user's grants. The VM sets it from the API version that
	// lookup_filter_relationship_paths rejects (68.0); 50.0-67.0 accept.
	ApexCheckPersonRecordTypeGrant bool
	// Consumed by the VM after successful Task DML; it records a notification
	// request, not delivery or a Messaging.sendEmail invocation.
	CaptureAutoResponseEmail   bool
	CaseContactEmail           bool
	CaptureTaskAssignmentEmail bool
	AllowFieldTruncation       bool
	AllowUpdateDeleted         bool
	AllowBatchUniqueValueSwap  bool
	// Only the captured Apex test path may seed generated history rows.
	AllowTestHistoryInsert bool
	// Apex field-token/statement upsert accepts captured IDLookup selectors.
	// Other engine callers retain their external-ID-only contract.
	AllowApexIDLookupUpsert bool
	// Test-context emptyRecycleBin releases membership while retaining deleted rows.
	RetainEmptiedRecycleBinRecords bool
	// ShortNumberRefusal is the wording of Apex through API 64 for a number that is too
	// large for its field (validateNumberField).
	ShortNumberRefusal bool
}

type SummaryUpdate struct {
	Object string
	Before storage.Record
	After  storage.Record
	// causes are the child rows that asked for the update of a roll-up summary
	// field, each as it was before the statement and as it is now.
	causes map[storage.ID]summaryCause
	// changed names the roll-ups that had another value at some time.
	changed []string
	// from names the child objects of a delete or undelete, including cascades.
	from []string
}

// Changed reports whether the statement gave a roll-up of the parent another value.
// Without that its child rows only asked for the update.
func (u SummaryUpdate) Changed() bool { return len(u.changed) > 0 }

type Result struct {
	occupiedSlot      *occupiedEmailSlot
	ID                storage.ID   `json:"id,omitempty"`
	Success           bool         `json:"success"`
	Error             string       `json:"error,omitempty"`
	StatusCode        string       `json:"statusCode,omitempty"`
	Fields            []string     `json:"fields,omitempty"`
	Errors            []Error      `json:"errors,omitempty"`
	Created           bool         `json:"created,omitempty"`
	MergedRecordIDs   []storage.ID `json:"mergedRecordIds,omitempty"`
	UpdatedRelatedIDs []storage.ID `json:"updatedRelatedIds,omitempty"`
	// Apex UpsertResult.isCreated retains the insert path on failure.
	// Created keeps the successful-creation contract used by API responses.
	UpsertCreated bool `json:"-"`
	// PlatformFault reports an operation failure that Apex does not expose as a row result.
	PlatformFault bool `json:"-"`
	// platformFaultMessageOnly marks a fault whose test report omits the type.
	platformFaultMessageOnly bool
	// platformFaultType names the Apex exception type a fault reports.
	platformFaultType string
	// savedLetterheadFault names the saved letterhead fault the row raised.
	savedLetterheadFault SavedLetterheadFault
	// TriggerAddError identifies a row rejected by SObject.addError in a trigger.
	TriggerAddError bool `json:"-"`
	// TriggerException identifies a row failed by an exception its trigger
	// left unhandled.
	TriggerException bool `json:"-"`
	// RefusedByParent identifies a row whose parent could not take its roll-up,
	// or that an insert refuses for the parent record it was given. The rows
	// after it still run.
	RefusedByParent bool `json:"-"`
	// A late validation failure can require replaying a partial Apex trigger batch.
	RetryPartialTriggers bool `json:"-"`
	// RowDeleted marks an update of a row that is itself deleted. An update
	// refused for a deleted record it refers to is not marked.
	RowDeleted bool `json:"-"`
}

type Error struct {
	Message    string           `json:"message"`
	StatusCode string           `json:"statusCode,omitempty"`
	Fields     []string         `json:"fields,omitempty"`
	Duplicate  *DuplicateResult `json:"-"`
	// WorkOrderLinePricebookInsert identifies the platform insert validation.
	WorkOrderLinePricebookInsert bool `json:"-"`
}

type deleteRelation struct {
	childObject  string
	field        string
	setNull      bool
	siblingsOnly bool
}

type deleteContext struct {
	flowDone           map[storage.ID]bool
	restrictedByParent map[string][]deleteRelation
	cascadeByParent    map[string][]deleteRelation
	setNullByParent    map[string][]deleteRelation
	referenceIndex     map[deleteRelation]map[storage.ID][]storage.ID
	// deletedDetails holds the cascade children that were in the recycle bin
	// when the statement began.
	deletedDetails        map[deleteRelation]map[storage.ID][]storage.ID
	referenceRefreshes    int
	productLineReferences map[deleteRelation]productLineReferenceSnapshot
}

type summaryRelation struct {
	// inputs are the child fields read by the amount and the filter.
	inputs       []string
	parentObject string
	parentField  string
	field        storage.Field
	fkFieldName  string
}

func NewEngine(org *storage.OrgState) Engine {
	storage.EnsureUniqueKeyPrefixes(org)
	ids := storage.NewRuntimeIDGeneratorForOrg(org)
	ids.Sequences = copySequences(org.IDSequences)
	now := func() time.Time { return time.Now().UTC() }
	if org.Now != nil {
		now = org.Now
	}
	engine := Engine{
		Org:                org,
		RecordCreations:    &RecordCreations{},
		LookupHistoryScope: storage.NewLookupHistoryScope(),
		IDs:                ids,
		Now:                now,
		UserID:             storage.DefaultUserID,
		automationRoll:     make(map[string]bool),
		uniqueFieldMap:     make(map[string]bool),
		activeValRules:     make(map[string]bool),
		uniqueFields:       make(map[string][]string),
		uniqueIndexes:      make(map[string]map[string]map[storage.ID]bool),
	}
	if org != nil && strings.TrimSpace(org.RuntimeSchemaStamp) != "" {
		engine.SummaryByChild = org.RuntimeGenerationCacheValue("dml:summary-relations", func() any {
			return NewSummaryRelationCache()
		}).(*SummaryRelationCache)
	}
	return engine
}

// Default-mode lookups inherit Apex sharing from API 62 for either
// the caller or the Flow. Record starts enter in system mode.
func (e *Engine) flowStart(input FlowInterviewInput, mode, api string) flowStartContext {
	mode = strings.TrimSpace(mode)
	hosted := input.InterviewStart || e.InvocableFlow || e.recordTriggeredFlow > 0
	sharing := flowLookupSharing{
		visible: e.SharingRecordVisible,
		enforced: e.SharingRecordVisible != nil && input.WithSharing &&
			(apexversion.AtLeast(e.ApexSourceVersion, 62) || apexversion.AtLeast(api, 62)),
	}
	return flowStartContext{
		interviewStart: hosted,
		userMode:       strings.EqualFold(mode, "UserMode"),
		lookupSharing:  sharing.forMode(mode),
	}
}

// RunAutolaunchedFlow executes an autolaunched Flow from an Apex interview in
// the current transaction. It deliberately shares the record-triggered Flow
// step interpreter so assignments, collection inputs, and Apex actions keep
// one observable implementation.
func (e *Engine) RunAutolaunchedFlow(rule storage.FlowRule, input FlowInterviewInput) error {
	_, err := e.RunAutolaunchedFlowWithOutput(rule, input)
	return err
}

// RunAutolaunchedFlowWithOutput executes an autolaunched Flow and returns the
// final frame values. Callers that do not need outputs can use
// RunAutolaunchedFlow, which preserves the original error-only contract.
func (e *Engine) RunAutolaunchedFlowWithOutput(rule storage.FlowRule, input FlowInterviewInput) (FlowInterviewOutput, error) {
	output := FlowInterviewOutput{
		Scalars:     make(map[string]storage.Value),
		Records:     make(map[string]storage.Record),
		Collections: make(map[string][]storage.Record),
		Assigned:    make(map[string]bool),
	}
	if e == nil {
		return output, fmt.Errorf("autolaunched flow %s requires an engine", rule.Name)
	}
	// Every version of the flow, and one without the element, as at 50.0.
	// NATIVE flow_action_inputs/early-versions.tsv 3.auto.Id_emptyVar_none, _v49.
	if input.InterviewStart {
		defer func(before bool) { e.startedByApex = before }(e.startedByApex)
		e.startedByApex = true
	}
	frame := newFlowFrame()
	frame.autolaunched = true
	frame.apexInterview = true
	frame.apex = input.apex
	frame.flow, frame.apiVersion = rule.Name, rule.APIVersion
	frame.guardGets = rule.HasUpdateOrDelete
	frame.passOver(rule.PassedOver)
	frame.flowStartContext = e.flowStart(input, rule.RunInMode, rule.APIVersion)
	frame.interview = true
	frame.stepTargets = rule.StepTargets
	frame.textTemplates = cloneFlowTextTemplates(rule.TextTemplates)
	for name, value := range input.Scalars {
		frame.scalars[flowFrameKey(name)] = value.Clone()
	}
	for name, record := range input.Records {
		frame.records[flowFrameKey(name)] = record.Clone()
	}
	for name, records := range input.Collections {
		frame.collections[flowFrameKey(name)] = cloneFlowRecords(records)
	}
	// Salesforce exposes declared interview variables even when the caller
	// omits an optional input. Seed those variables as null or empty
	// collections so assignments and decisions can observe a real null value
	// instead of being treated as an unsupported reference.
	for _, variable := range rule.Variables {
		key := flowFrameKey(variable.Name)
		if key == "" {
			continue
		}
		frame.variables[key] = variable
		if variable.IsCollection && flowVariableRecordCollection(variable) {
			if _, ok := frame.collections[key]; !ok {
				frame.collections[key] = []storage.Record{}
			}
			continue
		}
		if !variable.IsCollection && flowVariableRecordCollection(variable) && strings.TrimSpace(variable.ObjectType) != "" {
			if _, ok := frame.records[key]; !ok {
				frame.records[key] = storage.Record{Object: variable.ObjectType, Fields: make(map[string]storage.Value)}
				_, scalarInput := frame.scalars[key]
				_, collectionInput := frame.collections[key]
				if strings.EqualFold(variable.DataType, "SObject") && !scalarInput && !collectionInput {
					frame.nullRecordDefaults[key] = true
				}
			}
			continue
		}
		if input.InterviewStart && variable.IsInput && flowCorePrimitiveCollection(variable) {
			// An omitted input is null. A supplied null list is empty.
			if value, supplied := frame.scalars[key]; !supplied {
				frame.scalars[key] = storage.NullValue()
			} else if value.Kind == storage.ValueNull {
				frame.scalars[key] = storage.ListValue()
			}
			if kind := strings.TrimSpace(variable.DataType); len(frame.scalars[key].List) != 0 && (strings.EqualFold(kind, "Date") || strings.EqualFold(kind, "DateTime")) {
				if frame.apexDates == nil {
					frame.apexDates = make(map[string]bool)
				}
				frame.apexDates[key] = true
			}
			continue
		}
		if variable.IsCollection {
			if _, ok := frame.scalars[key]; !ok {
				frame.scalars[key] = storage.ListValue()
			}
			continue
		}
		if _, ok := frame.scalars[key]; !ok {
			frame.scalars[key] = storage.NullValue()
			if variable.DefaultValue != nil {
				frame.scalars[key] = variable.DefaultValue.Clone()
			}
			flowSeedDefault(variable, frame)
		}
	}
	record := storage.Record{}
	definition := storage.ObjectDefinition{}
	if strings.EqualFold(rule.TriggerType, "Scheduled") {
		// Scheduled lookup criteria use triggering-record field references.
		// An explicit Apex interview supplies that record through its inputs.
		record = frame.records[flowFrameKey("$Record")].Clone()
		if e.Org != nil {
			if name, found := storage.ResolveObjectName(*e.Org, record.Object); found {
				definition = e.Org.Objects[name].Definition
			}
		}
	}
	_, err := e.applyFlowStepsWithFrame(rule.Name, record.Object, &record, definition, rule.Steps, frame)
	for name, assigned := range frame.assigned {
		output.Assigned[name] = assigned
	}
	for name, value := range frame.scalars {
		output.Scalars[name] = value.Clone()
	}
	for name, value := range frame.records {
		output.Records[name] = e.flowInterviewRecordOutput(name, value, frame)
	}
	for name, records := range frame.collections {
		output.Collections[name] = cloneFlowRecords(records)
	}
	return output, err
}

func flowVariableRecordCollection(variable storage.FlowVariable) bool {
	return strings.EqualFold(strings.TrimSpace(variable.DataType), "SObject") ||
		strings.EqualFold(strings.TrimSpace(variable.DataType), "Apex")
}

func (e *Engine) syncOrgClock() {
	if e == nil || e.Org == nil || e.Now == nil {
		return
	}
	e.Org.Now = e.Now
}

func (e Engine) systemTimestamp() string {
	now := time.Now().UTC()
	if e.Now != nil {
		now = e.Now().UTC()
	}
	// Audit fields reflect the statement clock at second precision. Separate
	// statements can share that second; synthesizing a sequence can move a
	// completed record's audit time beyond a subsequent Datetime.now().
	stamp := now.Truncate(time.Second)
	if e.SystemTimestampObserver != nil {
		e.SystemTimestampObserver(stamp)
	}
	return stamp.Format(time.RFC3339)
}

func (e Engine) statementTimestamp(stamp *string) string {
	if stamp == nil {
		return e.systemTimestamp()
	}
	if *stamp == "" {
		*stamp = e.systemTimestamp()
	}
	return *stamp
}

func (e Engine) systemUserID() storage.ID {
	if e.UserID != "" {
		return e.UserID
	}
	return storage.DefaultUserID
}

func (e *Engine) beginDuplicateCandidateScope(size int) func() {
	previousCandidates := e.duplicateCandidates
	if size > 1 {
		e.duplicateCandidates = &duplicateCandidateIndex{}
	} else {
		e.duplicateCandidates = nil
	}
	return func() { e.duplicateCandidates = previousCandidates }
}

func (e *Engine) Insert(records []storage.Record) []Result {
	return e.insert(records, false, nil, nil, nil)
}

// InsertWithReferenceInputs keeps supplemental field provenance local to
// the submitted rows. A typed sibling or internal save uses the live schema.
func (e *Engine) InsertWithReferenceInputs(records []storage.Record, fields map[int]string) []Result {
	return e.insert(records, false, fields, nil, nil)
}

// InsertDuplicateReportSet saves a platform-generated report. A project rule
// can match records without a corresponding DuplicateRule setup record.
func (e *Engine) InsertDuplicateReportSet(ruleID storage.ID) Result {
	set := storage.Record{Object: "DuplicateRecordSet", Fields: map[string]storage.Value{}}
	if ruleID != "" {
		set.Fields["DuplicateRuleId"] = storage.IDValue(ruleID)
	}
	return e.insert([]storage.Record{set}, true, nil, nil, nil)[0]
}

func (e *Engine) InsertRun(records []storage.Record, fields map[int]string, runs *SaveRuns) []Result {
	return e.insert(records, false, fields, runs, nil)
}

func (e *Engine) insert(records []storage.Record, duplicateReportSet bool, fields map[int]string, runs *SaveRuns, check WriteAccess) []Result {
	e.touchSaveAttempt()
	defer e.endSummaryBatch(e.beginSummaryBatch(records))
	restoreDuplicateCandidates := e.beginDuplicateCandidateScope(len(records))
	defer restoreDuplicateCandidates()
	defer e.beginBundleStatement(records)()
	e.syncOrgClock()
	results := make([]Result, len(records))
	defer e.beginPermissionSetAssignmentBatch(records)()
	statementStamp := ""
	var workOrdersMissingPricebook map[storage.ID]struct{}
	foreignPricebookInBatch := false
	productInBatch := e.workOrderLineProductBatchConflict(records, false)
	if runs != nil {
		productInBatch = productInBatch || runs.productConflict
		workOrdersMissingPricebook, foreignPricebookInBatch = runs.missingPricebook, runs.foreignPricebook
	} else if len(records) > 1 {
		workOrdersMissingPricebook = e.workOrdersMissingPricebook(records)
		foreignPricebookInBatch = e.hasForeignPricebookWorkOrderLine(records)
		// The empty key (an entry from another pricebook) only reaches entryless
		// lines when its row survives the length and lookup checks.
		if !foreignPricebookInBatch {
			delete(workOrdersMissingPricebook, "")
		}
	}
	statement := insertStatement{check: check, duplicateReportSet: duplicateReportSet, workOrdersMissingPricebook: workOrdersMissingPricebook, foreignPricebookInBatch: foreignPricebookInBatch, productInBatch: productInBatch,
		workCapacityDisabled: e.workCapacityDisabledBatch(records)}
	for start := 0; start < len(records); {
		email := strings.EqualFold(records[start].Object, "EmailMessage")
		end := start + 1
		for end < len(records) && (!email || end-start < 200) && strings.EqualFold(records[end].Object, "EmailMessage") == email {
			end++
		}
		statement.offset, statement.referenceInputs = start, fields
		rows, out := records[start:end], results[start:end]
		if email && e.emailMessageBatchNeedsRollback(rows) {
			e.insertEmailMessageBatch(rows, out, &statementStamp, statement)
		} else {
			e.insertRows(rows, out, &statementStamp, statement)
		}
		start = end
	}
	e.Org.IDSequences = maxSequences(e.Org.IDSequences, e.IDs.Sequences)
	return results
}

// insertStatement carries the whole statement's context into each insert chunk.
type insertStatement struct {
	check                      WriteAccess
	offset                     int
	referenceInputs            map[int]string
	duplicateReportSet         bool
	workOrdersMissingPricebook map[storage.ID]struct{}
	foreignPricebookInBatch    bool
	productInBatch             bool
	workCapacityDisabled       bool
}

func (e *Engine) insertRows(records []storage.Record, results []Result, statementStamp *string, statement insertStatement) *emailMessageGroupError {
	var groupError *emailMessageGroupError
	var route saveRoute
	nextRun := 0
	for i, record := range records {
		if i == nextRun {
			route = e.saveRouteFrom(records, i)
			nextRun = i + route.rows
		}
		if err := statement.check.denial("insert", record); err != nil {
			results[i] = resultFromError(record.ID, err)
			continue
		}
		if err := outgoingEmailInsertFailure(record.Object, route); err != nil {
			results[i] = resultFromError(record.ID, err)
			continue
		}
		input := insertInput{
			route:                      route,
			directContactRelation:      e.Options.GeneratedContactRelation && strings.EqualFold(record.Object, accountContactRelation),
			originalFields:             record.Fields,
			ordinaryInsert:             true,
			referenceInput:             statement.referenceInputs[statement.offset+i],
			duplicateReportSet:         statement.duplicateReportSet,
			workOrdersMissingPricebook: statement.workOrdersMissingPricebook,
			foreignPricebookInBatch:    statement.foreignPricebookInBatch,
			productInBatch:             statement.productInBatch,
			workCapacityDisabled:       statement.workCapacityDisabled,
		}
		if !e.DeferAutomation {
			record = record.Clone()
			object, objectName, err := e.object(record.Object)
			if err != nil {
				results[i] = resultFromError(record.ID, err)
				continue
			}
			record, err = canonicalizeRecord(e.Org.Namespace, object.Definition, objectName, record)
			if err != nil {
				results[i] = resultFromError(record.ID, err)
				continue
			}
			if failure, invalid := BeforeSaveCheckboxNullFailure(e.Org, record); invalid {
				results[i] = failure
				continue
			}
			// Keep the original input's writeability check ahead of automation.
			// A separate copy avoids stripping fields from the Flow's input.
			checkInput := record.Clone()
			if err := prepareFieldWriteabilityCheck(object.Definition, e.Org.Namespace, &checkInput, record.Fields, true); err != nil {
				results[i] = resultFromError(record.ID, err)
				continue
			}
			if err := e.validateInsertFieldWriteability(object.Definition, checkInput); err != nil {
				results[i] = resultFromError(record.ID, err)
				continue
			}
			_, hadRecordType := record.GetField("RecordTypeId")
			e.applyDefaultRecordTypeID(objectName, object.Definition, &record)
			if _, hasRecordType := record.GetField("RecordTypeId"); !hadRecordType && hasRecordType && strings.EqualFold(objectName, "Account") && record.HasExplicitNull("LastName") {
				// Preserve the input's provenance across before-save automation.
				// The marker only remains valid while the record type is unchanged.
				record.MarkDMLRecordTypeDefaulted()
			}
			applyFieldDefaults(e.Org, object.Definition, &record, e.systemUserID(), e.PermissionUserFields)
			input.passedOver, err = e.BeforeSaveFlow(&record)
			if err != nil {
				results[i] = resultFromError(record.ID, err)
				continue
			}
		}
		if strings.EqualFold(record.Object, "EmailMessage") && !e.Options.AllowFieldTruncation {
			if failure, invalid := EmailMessageSubjectLengthFailure(record); invalid {
				results[i] = failure
				continue
			}
		}
		id, err := e.insertOneWithInput(record, statementStamp, input)
		if err != nil {
			if failure, grouped := err.(*emailMessageGroupError); grouped && (groupError == nil || failure.missingCase) {
				groupError = failure
			}
			results[i] = resultFromError(record.ID, err)
			continue
		}
		results[i] = Result{ID: id, Success: true}
	}
	return groupError
}

func (e *Engine) recordJournalSequence(objectName string) {
	if e == nil || e.IsolationJournal == nil || e.Org == nil || objectName == "" {
		return
	}
	if canonical, ok := storage.ResolveObjectName(*e.Org, objectName); ok {
		objectName = canonical
	}
	e.IsolationJournal.RecordSequence(objectName)
}

func (e *Engine) Update(records []storage.Record) []Result {
	return e.UpdateRun(records, nil)
}

func (e *Engine) UpdateRun(records []storage.Record, runs *SaveRuns) []Result {
	return e.update(records, runs, nil)
}

func (e *Engine) update(records []storage.Record, runs *SaveRuns, check WriteAccess) []Result {
	e.touchSaveAttempt()
	defer e.endSummaryBatch(e.beginSummaryBatch(records))
	restoreDuplicateCandidates := e.beginDuplicateCandidateScope(len(records))
	defer restoreDuplicateCandidates()
	e.syncOrgClock()
	results := make([]Result, len(records))
	restoreUniqueBatch := e.beginUniqueBatchContext(records)
	defer restoreUniqueBatch()
	defer e.beginBundleStatement(records)()
	flushActivities := e.beginActivityRefreshBatch()
	defer flushActivities()
	input := updateInput{
		generatedContactRelation: e.Options.GeneratedContactRelation,
		productConflict:          runs != nil && runs.productConflict || e.workOrderLineProductBatchConflict(records, true),
		ordinaryUpdate:           true,
	}
	e.saveBundleRows(records, results, func() {
		for i, record := range records {
			if err := check.denial("update", record); err != nil {
				results[i] = resultFromError(record.ID, err)
				continue
			}
			if err := e.updateOneWithInput(record, input); err != nil {
				results[i] = resultFromError(record.ID, err)
				continue
			}
			results[i] = Result{ID: record.ID, Success: true}
		}
	})
	e.Org.IDSequences = maxSequences(e.Org.IDSequences, e.IDs.Sequences)
	return results
}

func (e *Engine) Delete(records []storage.Record) []Result {
	return e.DeleteRun(records, nil)
}

func (e *Engine) DeleteRun(records []storage.Record, runs *SaveRuns) []Result {
	return e.delete(records, runs, nil)
}

func (e *Engine) delete(records []storage.Record, runs *SaveRuns, check WriteAccess) []Result {
	e.touchSaveAttempt()
	defer e.endSummaryBatch(e.beginSummaryBatch(records))
	e.syncOrgClock()
	results := make([]Result, len(records))
	defer e.shareDeleteCharges(records)()
	// A batched before-delete flow must not run for a row the caller may not
	// delete, so such a batch goes row by row.
	if (runs == nil || runs.flowsDone == nil) && e.flowsBeforeDeleteBatch(records) && (check == nil || !slices.ContainsFunc(records, func(row storage.Record) bool {
		return check.denial("delete", row) != nil
	})) {
		if runs == nil {
			runs = &SaveRuns{} // The parts of the list share its references.
		}
		e.deleteWithFlowsFirst(records, runs, results)
		return results
	}
	e.deleteEach(records, runs, check, results)
	return results
}

func (e *Engine) deleteEach(records []storage.Record, runs *SaveRuns, check WriteAccess, results []Result) {
	ctx := runs.deleteContext(e)
	for i, record := range records {
		if err := check.denial("delete", record); err != nil {
			results[i] = resultFromError(record.ID, err)
			continue
		}
		if err := e.deleteOneWithContext(record, ctx); err != nil {
			results[i] = resultFromError(record.ID, err)
			continue
		}
		results[i] = Result{ID: record.ID, Success: true}
	}
}

func (e *Engine) Upsert(records []storage.Record) []Result {
	return e.UpsertRun(records, "", nil)
}

func (e *Engine) UpsertWithExternalID(records []storage.Record, externalIDField string) []Result {
	return e.UpsertRun(records, externalIDField, nil)
}

func (e *Engine) UpsertRun(records []storage.Record, externalIDField string, runs *SaveRuns) []Result {
	return e.upsert(records, externalIDField, runs, nil, nil)
}

func (e *Engine) upsert(records []storage.Record, externalIDField string, runs *SaveRuns, check WriteAccess, key KeyAccess) []Result {
	e.touchSaveAttempt()
	defer e.endSummaryBatch(e.beginSummaryBatch(records))
	restoreDuplicateCandidates := e.beginDuplicateCandidateScope(len(records))
	defer restoreDuplicateCandidates()
	e.syncOrgClock()
	results := make([]Result, len(records))
	restoreUniqueBatch := e.beginUniqueBatchContext(records)
	defer restoreUniqueBatch()
	defer e.beginBundleStatement(records)()
	defer e.beginPermissionSetAssignmentBatch(records)()
	flushActivities := e.beginActivityRefreshBatch()
	defer flushActivities()
	statementStamp := ""
	var pricebookConflicts map[storage.ID]struct{}
	if runs != nil {
		pricebookConflicts = runs.missingPricebook
	} else if len(records) > 1 {
		inserting := make([]storage.Record, 0, len(records))
		for _, record := range records {
			if record.ID == "" {
				inserting = append(inserting, record)
			}
		}
		pricebookConflicts = e.workOrdersMissingPricebook(inserting)
	}
	e.saveBundleRows(records, results, func() {
		for i, record := range records {
			if record.ID == "" {
				// Share duplicate statement identity while retaining per-row audit clocks.
				statementStamp = ""
				id, created, err := e.upsertByExternalID(record, externalIDField, &statementStamp, len(records) == 1 && !e.Options.PreserveCustomKeyUpsertList, pricebookConflicts, check, key)
				if err != nil {
					results[i] = resultFromError(record.ID, err)
					results[i].UpsertCreated = created
					continue
				}
				results[i] = Result{ID: id, Success: true, Created: created, UpsertCreated: created}
				continue
			}
			if err := check.denial("update", record); err != nil {
				results[i] = resultFromError(record.ID, err)
				continue
			}
			if err := e.updateUpsert(upsertTarget{Record: record}); err != nil {
				results[i] = resultFromError(record.ID, err)
				continue
			}
			results[i] = Result{ID: record.ID, Success: true, Created: false}
		}
	})
	e.Org.IDSequences = maxSequences(e.Org.IDSequences, e.IDs.Sequences)
	return results
}

func (e *Engine) Undelete(records []storage.Record) []Result {
	return e.undelete(records, nil)
}

func (e *Engine) undelete(records []storage.Record, check WriteAccess) []Result {
	e.touchSaveAttempt()
	defer e.endSummaryBatch(e.beginSummaryBatch(records))
	e.syncOrgClock()
	defer e.beginBundleStatement(records)()
	e.bundle.final = nil // The records come back as they were stored.
	results := make([]Result, len(records))
	for i, record := range records {
		if err := check.denial("undelete", record); err != nil {
			results[i] = resultFromError(record.ID, err)
			continue
		}
		if record.ID == "" {
			results[i] = Result{Success: false, Error: "dml: undelete requires id", StatusCode: "MISSING_ARGUMENT", Fields: []string{"Id"}}
			continue
		}
		object, objectName, err := e.object(record.Object)
		if err != nil {
			results[i] = resultFromError(record.ID, err)
			continue
		}
		if err := e.validateObjectID(object.Definition, record); err != nil {
			results[i] = resultFromError(record.ID, err)
			continue
		}
		if materializedDMLObject(objectName) == accountPartnerObject || storage.KeepsNoDeletedRow(objectName) {
			results[i] = failedResult(record.ID, "Entity type is not undeletable", "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil)
			continue
		}
		storedID, stored, ok := storage.LookupRecordByID(object.Records, record.ID)
		if !ok {
			results[i] = failedResult(record.ID, fmt.Sprintf("dml: record %s does not exist", record.ID), "UNDELETE_FAILED", nil)
			continue
		}
		// The recycle bin lists the deleted master, not what went with it.
		if !stored.System.IsDeleted || stored.System.RecycleBinEmptied || stored.System.CascadeDeletedByID != "" {
			results[i] = failedResult(record.ID, "Entity is not in the recycle bin", "UNDELETE_FAILED", nil)
			continue
		}
		if err := e.validateBundleUndelete(stored, storedID); err != nil {
			results[i] = resultFromError(record.ID, err)
			continue
		}
		if _, cloned := storage.EnsureMutableObjectRecords(e.Org, objectName); cloned {
			object = e.Org.Objects[objectName]
			storedID, stored, _ = storage.LookupRecordByID(object.Records, record.ID)
		}
		stamp := e.systemTimestamp()
		if e.IsolationJournal != nil {
			e.IsolationJournal.RecordUpdate(objectName, storedID, stored)
		}
		stored.System.IsDeleted = false
		stored.System.RecycleBinEmptied = false
		stored.System.CascadeDeletedByObject = ""
		stored.System.CascadeDeletedByID = ""
		stored.System.LastModifiedDate = stamp
		stored.System.SystemModstamp = stamp
		stored.System.LastModifiedByID = e.systemUserID()
		object.PutRecord(storedID, stored)
		e.Org.Objects[objectName] = object
		e.addUniqueIndexRecord(objectName, object.Definition, stored)
		e.emptySummaries(objectName, storedID)
		e.restoreCascadeDeletedChildren(objectName, storedID)
		e.rollUp(objectName, storage.Record{}, stored, true)
		e.orderSummaryObjectsLast(objectName)
		if e.ChangeObserver != nil {
			e.ChangeObserver("UNDELETE", storage.Record{}, stored)
		}
		results[i] = Result{ID: record.ID, Success: true}
	}
	return results
}

func (e *Engine) EmptyRecycleBin(records []storage.Record) []Result {
	e.syncOrgClock()
	results := make([]Result, len(records))
	for i, record := range records {
		if record.ID == "" {
			results[i] = Result{Success: false, Error: "dml: emptyRecycleBin requires id", StatusCode: "MISSING_ARGUMENT", Fields: []string{"Id"}}
			continue
		}
		object, objectName, err := e.object(record.Object)
		if err != nil {
			results[i] = resultFromError(record.ID, err)
			continue
		}
		if err := e.validateObjectID(object.Definition, record); err != nil {
			results[i] = resultFromError(record.ID, err)
			continue
		}
		storedID, stored, ok := storage.LookupRecordByID(object.Records, record.ID)
		gone := (!ok || stored.System.IsDeleted) && storage.KeepsNoDeletedRow(objectName)
		if !ok && !gone {
			results[i] = resultFromError(record.ID, fmt.Errorf("dml: record %s does not exist", record.ID))
			continue
		}
		if gone || stored.System.RecycleBinEmptied {
			results[i] = failedResult(record.ID, "invalid record id; no recycle bin entry found", "INVALID_ID_FIELD", nil)
			continue
		}
		if !stored.System.IsDeleted {
			results[i] = failedResult(record.ID, fmt.Sprintf("dml: record %s is not in the recycle bin", record.ID), "ENTITY_IS_NOT_IN_RECYCLE_BIN", nil)
			continue
		}
		if _, cloned := storage.EnsureMutableObjectRecords(e.Org, objectName); cloned {
			object = e.Org.Objects[objectName]
		}
		if e.IsolationJournal != nil {
			e.IsolationJournal.RecordUpdate(objectName, storedID, stored)
		}
		if e.Options.RetainEmptiedRecycleBinRecords {
			stored.System.RecycleBinEmptied = true
			object.PutRecord(storedID, stored)
		} else {
			object.DeleteRecord(storedID)
			if e.ToolingExecuteAnonymous && e.AnonymousApex && capturedPurgeVersion(e.SourceAPIVersion) &&
				strings.HasSuffix(strings.ToLower(objectName), "__c") && !storage.IsCustomSettingDefinition(object.Definition) {
				object.SetPurgedID(storedID, true)
			}
		}
		e.Org.Objects[objectName] = object
		results[i] = Result{ID: record.ID, Success: true}
	}
	return results
}

func (e *Engine) Lock(records []storage.Record) []Result {
	e.syncOrgClock()
	return e.setLock(records, true)
}

func (e *Engine) Unlock(records []storage.Record) []Result {
	e.syncOrgClock()
	return e.setLock(records, false)
}

// UpdateMergeMaster applies the master edits after the loser triggers.
func (e *Engine) UpdateMergeMaster(master storage.Record) Result {
	if len(master.Fields) > 0 || len(master.ExplicitNulls) > 0 {
		e.touchSaveAttempt()
		if err := e.updateOne(master); err != nil {
			return resultFromError(master.ID, err)
		}
		e.SettleAutomationTotals()
	}
	return Result{ID: master.ID, Success: true}
}

func (e *Engine) Merge(master storage.Record, duplicates []storage.Record) []Result {
	e.touchSaveAttempt()
	e.syncOrgClock()
	results := make([]Result, len(duplicates))
	object, objectName, err := e.object(master.Object)
	if err != nil {
		for i := range results {
			results[i] = resultFromError(master.ID, err)
		}
		return results
	}
	if master.ID == "" {
		for i := range results {
			results[i] = Result{Success: false, Error: "dml: merge master requires id", StatusCode: "MISSING_ARGUMENT", Fields: []string{"Id"}}
		}
		return results
	}
	storedMasterID, storedMaster, ok := storage.LookupRecordByID(object.Records, master.ID)
	if !ok || storedMaster.System.IsDeleted {
		for i := range results {
			results[i] = resultFromError(master.ID, fmt.Errorf("dml: merge master %s does not exist", master.ID))
		}
		return results
	}
	master.ID = storedMasterID
	if len(master.Fields) > 0 || len(master.ExplicitNulls) > 0 {
		if saved := e.UpdateMergeMaster(master); !saved.Success {
			for i := range results {
				results[i] = saved
			}
			return results
		}
		object = e.Org.Objects[objectName]
	}
	for i, duplicate := range duplicates {
		if duplicate.ID == "" {
			results[i] = Result{Success: false, Error: "dml: merge duplicate requires id", StatusCode: "MISSING_ARGUMENT", Fields: []string{"Id"}}
			continue
		}
		if duplicate.Object != "" && duplicate.Object != objectName {
			results[i] = resultFromError(duplicate.ID, fmt.Errorf("dml: merge duplicate object %s does not match master %s", duplicate.Object, objectName))
			continue
		}
		storedDuplicateID, storedDuplicate, ok := storage.LookupRecordByID(object.Records, duplicate.ID)
		if ok && storedDuplicateID == master.ID {
			// Retain the master Id, with no field list.
			results[i] = resultFromError(duplicate.ID, dmlErrorf("INVALID_ID_FIELD", nil, "dml: merge duplicate cannot be master"))
			continue
		}
		if !ok || storedDuplicate.System.IsDeleted {
			results[i] = resultFromError(duplicate.ID, fmt.Errorf("dml: merge duplicate %s does not exist", duplicate.ID))
			continue
		}
		if _, cloned := storage.EnsureMutableObjectRecords(e.Org, objectName); cloned {
			object = e.Org.Objects[objectName]
			storedDuplicateID, storedDuplicate, _ = storage.LookupRecordByID(object.Records, duplicate.ID)
		}
		duplicate.ID = storedDuplicateID
		updatedRelatedIDs := e.reparentLookups(objectName, duplicate.ID, master.ID)
		stamp := e.systemTimestamp()
		if e.IsolationJournal != nil {
			e.IsolationJournal.RecordUpdate(objectName, storedDuplicateID, storedDuplicate)
		}
		if storedDuplicate.Fields == nil {
			storedDuplicate.Fields = make(map[string]storage.Value)
		}
		storedDuplicate.Fields["MasterRecordId"] = storage.IDValue(master.ID)
		deleteExplicitNull(storedDuplicate.ExplicitNulls, "MasterRecordId")
		storedDuplicate.System.IsDeleted = true
		storedDuplicate.System.LastModifiedDate = stamp
		storedDuplicate.System.SystemModstamp = stamp
		storedDuplicate.System.LastModifiedByID = e.systemUserID()
		object.PutRecord(storedDuplicateID, storedDuplicate)
		e.Org.Objects[objectName] = object
		e.removeUniqueIndexRecord(objectName, object.Definition, storedDuplicate)
		if e.ChangeObserver != nil {
			e.ChangeObserver("DELETE", storedDuplicate, storage.Record{})
		}
		results[i] = Result{ID: master.ID, Success: true, MergedRecordIDs: []storage.ID{duplicate.ID}, UpdatedRelatedIDs: updatedRelatedIDs}
	}
	return results
}

func deleteExplicitNull(nulls map[string]bool, field string) {
	if nulls == nil {
		return
	}
	delete(nulls, field)
	for name := range nulls {
		if strings.EqualFold(name, field) {
			delete(nulls, name)
		}
	}
}

func (e *Engine) setLock(records []storage.Record, locked bool) []Result {
	results := make([]Result, len(records))
	op := "lock"
	if !locked {
		op = "unlock"
	}
	for i, record := range records {
		if record.ID == "" {
			results[i] = Result{Success: false, Error: "dml: " + op + " requires id", StatusCode: "MISSING_ARGUMENT", Fields: []string{"Id"}}
			continue
		}
		object, objectName, err := e.object(record.Object)
		if err != nil {
			results[i] = resultFromError(record.ID, err)
			continue
		}
		if err := e.validateObjectID(object.Definition, record); err != nil {
			results[i] = resultFromError(record.ID, err)
			continue
		}
		storedID, stored, ok := storage.LookupRecordByID(object.Records, record.ID)
		if !ok || stored.System.IsDeleted {
			results[i] = resultFromError(record.ID, fmt.Errorf("dml: record %s does not exist", record.ID))
			continue
		}
		if _, cloned := storage.EnsureMutableObjectRecords(e.Org, objectName); cloned {
			object = e.Org.Objects[objectName]
			storedID, stored, _ = storage.LookupRecordByID(object.Records, record.ID)
		}
		if e.IsolationJournal != nil {
			e.IsolationJournal.RecordUpdate(objectName, storedID, stored)
		}
		stored.System.Locked = locked
		object.PutRecord(storedID, stored)
		e.Org.Objects[objectName] = object
		results[i] = Result{ID: record.ID, Success: true}
	}
	return results
}

func (e *Engine) reparentLookups(parentObject string, oldID, newID storage.ID) []storage.ID {
	seen := make(map[storage.ID]struct{})
	for childObjectName, childObject := range e.Org.Objects {
		changed := false
		for _, relation := range childObject.Definition.Relations {
			if !containsString(relation.ParentObjects, parentObject) {
				continue
			}
			for id, record := range childObject.Records {
				value, ok := record.Fields[relation.Field]
				if !ok || idFromStorageValue(value) != oldID {
					continue
				}
				if _, cloned := storage.EnsureMutableObjectRecords(e.Org, childObjectName); cloned {
					childObject = e.Org.Objects[childObjectName]
					record = childObject.Records[id]
				}
				if e.IsolationJournal != nil {
					e.IsolationJournal.RecordUpdate(childObjectName, id, record)
				}
				record.Fields[relation.Field] = storage.IDValue(newID)
				childObject.PutRecord(id, record)
				seen[id] = struct{}{}
				changed = true
			}
		}
		if changed {
			e.Org.Objects[childObjectName] = childObject
			e.clearUniqueIndexes()
		}
	}
	ids := make([]storage.ID, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func (e *Engine) WithTransaction(fn func(*Engine) error) (err error) {
	point := e.beginEngineAttempt(true, true, true)
	defer func() {
		if point.Open() {
			if undoErr := point.TakeBack(); undoErr != nil {
				err = undoErr
			}
		}
	}()
	err = fn(e)
	if err == nil {
		point.Keep()
	}
	return err
}

func (e *Engine) beginRollbackPoint(enabled bool) *SaveAttempt {
	if !enabled {
		return nil
	}
	// A row with its own rollback point can enter nested automation.
	if e != nil && e.summaryBatch != nil && e.summaryBatch.pending != nil {
		e.flushSummaryBatch()
		e.summaryBatch.pending = nil
	}
	return e.beginEngineAttempt(e.IsolationJournal == nil, true, false)
}

func (e *Engine) snapshotOrgForRollback() func() {
	org := storage.SnapshotRuntimeOrg(e.Org)
	var restoreEffects func()
	if e.SnapshotSideEffects != nil {
		restoreEffects = e.SnapshotSideEffects()
	}
	return func() {
		e.Org.Replace(org)
		if restoreEffects != nil {
			restoreEffects()
		}
	}
}

func (e *Engine) restoreRollbackPoint(point *SaveAttempt) error {
	if point.Open() {
		e.flushSummaryBatch()
	}
	return point.TakeBack()
}

func (e *Engine) TakeSummaryUpdates() []SummaryUpdate {
	if e == nil || len(e.summaryOrder) == 0 || len(e.summaryUpdates) == 0 {
		return nil
	}
	e.settleSummaryUpdates(false)
	updates := make([]SummaryUpdate, 0, len(e.summaryOrder))
	var kept []string
	for _, key := range e.summaryOrder {
		if e.summaryTakeScope != nil && !e.summaryTakeScope[key] {
			kept = append(kept, key)
			continue
		}
		update, ok := e.summaryUpdates[key]
		delete(e.summaryUpdates, key)
		if !ok || update.Object == "" || update.Before.ID == "" || update.After.ID == "" {
			continue
		}
		updates = append(updates, update)
	}
	e.summaryOrder = kept
	if len(kept) == 0 {
		e.summaryUpdates = nil
	}
	sortSummaryParents(updates, e.summaryObjects)
	return updates
}

type insertInput struct {
	passedOver            string
	referenceInput        string
	afterInsert           func(storage.Record) error
	directContactRelation bool
	originalFields        map[string]storage.Value
	// The statement path supplies original fields even when the map is nil.
	ordinaryInsert             bool
	route                      saveRoute
	duplicateReportSet         bool
	workOrdersMissingPricebook map[storage.ID]struct{}
	foreignPricebookInBatch    bool
	// productInBatch marks a batch holding a work order line with a non-null
	// Product2Id; native rejects every line of such a batch.
	productInBatch bool
	// workCapacityDisabled marks a statement with the captured disabled
	// Work Capacity shape; see workCapacityDisabledBatch.
	workCapacityDisabled bool
	// upsert marks an insert reached from upsert, which replaces a matching
	// email recipient row instead of linking to it.
	upsert bool
}

func (e *Engine) insertOne(record storage.Record, statementStamp *string) (storage.ID, error) {
	return e.insertOneWithInput(record, statementStamp, insertInput{})
}

// Build a private field view only when a saved caller wrote a supplemental lookup.
func (e *Engine) writeDefinition(objectName string, def storage.ObjectDefinition) storage.ObjectDefinition {
	if !e.SavedApexTest {
		return def
	}
	var fields map[string]storage.Field
	for _, observed := range e.Org.SavedApexSchemaFields(objectName, e.SourceAPIVersion) {
		field := observed.StoredLookupField()
		if field == nil {
			continue
		}
		if _, exists := storage.ResolveFieldName(def, "", field.APIName); exists {
			continue
		}
		if fields == nil {
			fields = make(map[string]storage.Field, len(def.Fields)+1)
			maps.Copy(fields, def.Fields)
			def.Fields = fields
		}
		fields[field.APIName] = *field
	}
	return def
}

const requestInfoObject materializedDMLObject = "DevopsRequestInfo"

func (e *Engine) insertOneWithInput(record storage.Record, statementStamp *string, input insertInput) (insertedID storage.ID, insertErr error) {
	upsert := input.upsert
	// Only the person account's own contact insert is the system insert;
	// anything it causes is an ordinary insert.
	personContact := e.personContactInsert
	e.personContactInsert = false
	object, objectName, err := e.object(record.Object)
	if err != nil {
		return "", err
	}
	if storage.IsCustomMetadataDefinition(object.Definition) {
		return "", customMetadataReadOnlyError(objectName)
	}
	liveDefinition := object.Definition
	object.Definition = e.writeDefinition(objectName, liveDefinition)
	// The saved self-reference is an insert input only. Keep the
	// supplemental column off the shared definition and update path.
	if name := input.referenceInput; name != "" && input.ordinaryInsert && !upsert && e.Options.SavedReferenceAPI != "" &&
		materializedDMLObject(objectName) == requestInfoObject && !liveDefinition.CompleteFieldSnapshot {
		if _, installed := storage.ResolveFieldName(liveDefinition, "", name); !installed && !storage.SavedLookupFieldIsConfigured(liveDefinition, name) {
			if field, ok := storage.SavedDeveloperFieldDetail(objectName, name, e.Options.SavedReferenceAPI); ok {
				object.Definition.Fields = maps.Clone(object.Definition.Fields)
				object.Definition.Fields[field.APIName] = field
			}
		}
	}
	record, err = canonicalizeRecord(e.Org.Namespace, object.Definition, objectName, record)
	if err != nil {
		return "", err
	}
	if input.ordinaryInsert && !upsert && e.Options.SavedLetterheadAPI != "" {
		if err := e.validateSavedLetterheadInsert(record); err != nil {
			return "", err
		}
	}
	record.ClearSavedLoadedConstructor()
	if objectName == "FeedComment" && input.ordinaryInsert && !upsert {
		if err := e.validateFeedCommentInsert(record, input.route); err != nil {
			return "", err
		}
	}
	if input.ordinaryInsert && !upsert && input.workCapacityDisabled {
		if err := e.validateSavedWorkCapacityInsert(record); err != nil {
			return "", err
		}
	}
	if err := e.validateShareInsert(record); err != nil {
		return "", err
	}
	NormalizeTextWrites(object.Definition, e.Org.Namespace, &record, "")
	normalizeNameFields(objectName, object.Definition, &record)
	if err := validateBusinessAccountContacts(objectName, object.Definition, record); err != nil {
		return "", err
	}
	if err := e.validatePersonAccountCustomFieldWrites(record); err != nil {
		return "", err
	}
	if err := validateWorkOrderLineProductWrite(record, nil, input.productInBatch); err != nil {
		return "", err
	}
	if input.directContactRelation {
		// Before-insert triggers see IsDirect, but it is platform-owned.
		delete(record.Fields, "IsDirect")
		delete(record.ExplicitNulls, "IsDirect")
	}
	supplied := record.Fields
	if input.ordinaryInsert {
		supplied = input.originalFields
	}
	if err := prepareFieldWriteabilityCheck(object.Definition, e.Org.Namespace, &record, supplied, true); err != nil {
		return "", err
	}
	if err := e.validateInsertFieldWriteability(object.Definition, record); err != nil {
		return "", err
	}
	generatedEmailTask := !input.ordinaryInsert && objectName == "Task" && record.Fields["TaskSubtype"].String == "Email"
	generatedEmailMessage := !input.ordinaryInsert && objectName == "EmailMessage" && idFromStorageValue(record.Fields["ActivityId"]) != ""
	if generatedEmailTask && record.Fields["Status"].String == "Completed" {
		record.Fields["IsClosed"] = storage.BooleanValue(true)
	}
	if input.directContactRelation {
		record.Fields["IsDirect"] = storage.BooleanValue(true)
	}
	normalizeUserNameFields(objectName, object.Definition, &record)
	selectedType, explicitType := explicitAccountRecordType(objectName, object.Definition, record)
	createPersonContact := createsPersonContactOnInsert(objectName, record)
	e.applyDefaultRecordTypeID(objectName, object.Definition, &record)
	e.applyRecordFeedVisibilityDefault(object.Definition, &record)
	applyFieldDefaults(e.Org, object.Definition, &record, e.systemUserID(), e.PermissionUserFields)
	// CleanStatus is initialized on insert even though describe reports no
	// field default. Preserve explicitly supplied values and nulls.
	_, hasCleanStatus := storage.ResolveFieldName(object.Definition, e.Org.Namespace, "CleanStatus")
	if strings.EqualFold(objectName, "Account") && hasCleanStatus && !record.HasExplicitNull("CleanStatus") {
		if _, present := record.GetField("CleanStatus"); !present {
			record.Fields["CleanStatus"] = storage.StringValue("Pending")
		}
	}
	// Salesforce derives the type of a body-only feed post when it is inserted.
	if strings.EqualFold(objectName, "FeedItem") && !record.HasExplicitNull("Type") {
		_, typed := record.GetField("Type")
		body, text := record.GetField("Body")
		_, linked := record.GetField("LinkUrl")
		_, related := record.GetField("RelatedRecordId")
		if !typed && text && body.Kind == storage.ValueString && !linked && !related {
			record.Fields["Type"] = storage.StringValue("TextPost")
		}
	}
	e.applyTaskPriorityFlag(&record)
	e.applyActivityAccountFromWhat(&record)
	e.applyCurrencyInsertDefaults(object.Definition, &record)
	e.applyAutoNumberName(object, e.IDs.Sequences[objectName]+1, &record)
	e.applyContractNumberDefault(objectName, &record)
	e.applyContractStatusCode(&record)
	applyOrderStatusCode(object.Definition, &record)
	applyCustomSettingInsertDefaults(e.Org, object.Definition, &record)
	if strings.EqualFold(objectName, "ObjectPermissions") {
		if record.HasExplicitNull("PermissionsRead") {
			return "", dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"Permissions"}, "Invalid permissions")
		}
		read, _ := record.GetField("PermissionsRead")
		if read.Kind == storage.ValueBoolean && read.Boolean && record.HasExplicitNull("PermissionsCreate") {
			deleteExplicitNull(record.ExplicitNulls, "PermissionsCreate")
			record.Fields["PermissionsCreate"] = storage.BooleanValue(false)
		}
	}
	applySetupInsertDefaults(objectName, object.Definition, &record)
	applyOmittedRequiredCheckboxDefaults(object.Definition, &record)
	for name, value := range storage.StandardObjectInsertForcedValues(objectName) {
		if field, ok := storage.ResolveFieldName(object.Definition, e.Org.Namespace, name); ok {
			if strings.EqualFold(objectName, "WebStore") && name == "OptionsPreserveGuestCartEnabled" &&
				(apexversion.Range{Since: 50, Until: 56}).Allows(e.SourceAPIVersion) {
				// Older Apex callers preserve explicit values and default unset or null to false.
				if supplied, exists := record.GetField(field); exists && supplied.Kind == storage.ValueBoolean {
					continue
				}
				value = false
			}
			deleteExplicitNull(record.ExplicitNulls, field)
			if record.Fields == nil {
				record.Fields = make(map[string]storage.Value)
			}
			record.Fields[field] = storage.BooleanValue(value)
		}
	}
	if err := validatePermissionSetAPIName(objectName, record); err != nil {
		return "", err
	}
	if err := e.validatePermissionSetAssignmentInsert(objectName, record); err != nil {
		return "", err
	}
	e.applyPermissionSetAssignmentDefaults(objectName, &record)
	e.applyUserContactAccountDefault(objectName, object.Definition, &record)
	e.applyUserPortalDefaults(objectName, object.Definition, &record)
	e.applyCaseContactAccountDefault(objectName, object.Definition, &record)
	e.applyFileInsertDefaults(objectName, object.Definition, &record)
	e.applyContentChildLinkDefaults(objectName, &record)
	e.applyOrderItemDerivedFields(&record)
	e.applyWorkOrderLineProduct(&record, nil)
	e.applyOpportunityLineItemDerivedFields(&record, record, storage.Record{})
	e.applyAppointmentAccountDefault(&record)
	clipExternalID := e.Options.AllowFieldTruncation && e.AnonymousApex && !e.Options.ApexMultirowInput &&
		(apexversion.Range{Since: 50, Until: 69}).Allows(e.SourceAPIVersion)
	if err := e.checkStoredValues(storedValues{
		writer: statementWriter, definition: object.Definition, record: &record, originalFields: input.originalFields,
		utf16ExternalID: input.ordinaryInsert && (clipExternalID || e.Options.UTF16ExternalIDInsert),
		gates: func() error {
			if err := e.validateOptimizerInsert(record); err != nil {
				return err
			}
			// Captured Apex API gates run before generic required-field validation.
			e.inferWorkPlanParent(&record)
			return e.validateVersionedFieldServiceInsert(record)
		},
	}); err != nil {
		return "", err
	}
	if objectName == "AssessmentTask" {
		if err := e.applyAssessmentTaskDefinitionType(object.Definition, &record); err != nil {
			return "", err
		}
	}
	if err := e.validatePaymentProcessingMode(object.Definition, record); err != nil {
		return "", err
	}
	e.applyQuoteLineItemInsertProduct(&record)
	e.applyQuoteLineItemDerivedFields(&record)
	e.applyQuoteDerivedFields(&record)
	e.applyRegulatoryCodeActive(&record)
	if err := validatePersonAccountRequiredFields(objectName, record); err != nil {
		return "", err
	}
	if err := validateAccountNameRequiredFields(objectName, object.Definition, record, explicitType && !selectedType.PersonAccount); err != nil {
		return "", err
	}
	if objectName == "WorkPlan" {
		// Pin both order references before the parent comparison below; the
		// unresolved case reports its error after required-field checks.
		for _, field := range []string{"ParentRecordId", "WorkOrderId"} {
			id := idFromStorageValue(record.Fields[field])
			if id.HasInvalidChecksum() {
				// Preserve exact keys from imported fixtures. A different suffix
				// cannot identify an order solely by sharing its first 15 bytes.
				if _, exact := e.Org.Objects["WorkOrder"].Records[id]; !exact && strings.HasPrefix(string(id), storage.StandardKeyPrefix("WorkOrder")) {
					return "", dmlErrorf("MALFORMED_ID", []string{field}, "%s: id value of incorrect type: %s", object.Definition.Fields[field].Label, id)
				}
			}
			e.resolveInsertReference(&record, field, "WorkOrder")
		}
	}
	if materializedDMLObject(objectName) == announcementObject && missingInsertField(record, "FeedItemId") {
		// The native announcement insert resolves its feed item before checking
		// ExpirationDate, even when the lookup is null.
		return "", dmlErrorf("UNKNOWN_EXCEPTION", nil, "INVALID_QUERY_FILTER_OPERATOR: \n Id, Type from FeedItem where Id IN ('null' )\n                              ^\nERROR at Row:1:Column:47\ninvalid ID field: null")
	}
	// Field validation, including date ranges, coordinates, lookup types and
	// restricted picklists, precedes the inactive territory check. The
	// territory still takes precedence over missing member fields.
	if input.ordinaryInsert && !upsert && e.Options.SavedTerritoryAPI != "" {
		if err := e.validateSavedMemberTerritoryInsert(object.Definition, record); err != nil {
			return "", err
		}
	}
	if err := e.validateRelatedRecordsBeforeRequired(record); err != nil {
		return "", err
	}
	e.applyRelatedRecordValues(&record)
	if err := e.validateRequiredInsert(object.Definition, record, input.duplicateReportSet); err != nil {
		// Native SYSTEM_MODE null record types precede missing required fields
		// for records without an Id. Other inputs retain their validation order.
		if record.ID == "" && hasExplicitNullRecordTypeInput(record) {
			if referenceErr := e.validateApexRecordTypeInsert(object.Definition, record, explicitType && selectedType.PersonAccount); referenceErr != nil {
				return "", referenceErr
			}
		}
		return "", err
	}
	if err := e.validateKnowledgeCategoryGroup(record); err != nil {
		return "", err
	}
	if isGeneratedPlaceholderInsertID(record.ID) {
		record.ID = ""
	}
	if err := e.validateObjectID(object.Definition, record); err != nil {
		return "", err
	}
	if err := validateNullRecordTypeWithDefault(object.Definition, record); err != nil {
		return "", err
	}
	if err := e.validateApexRecordTypeInsert(object.Definition, record, explicitType && selectedType.PersonAccount); err != nil {
		return "", err
	}
	if strings.EqualFold(objectName, "ObjectPermissions") {
		// The B2B SobjectType picklist refuses these non-grantable targets
		// even when the input grants read access alone.
		target, _ := record.GetField("SobjectType")
		if e.Org.HasCapturedB2BCommerceShape() && (strings.EqualFold(target.String, "BusinessHours") || strings.EqualFold(target.String, "ContentDocument")) {
			return "", dmlErrorf("INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST", []string{"SobjectType"}, "SObject Type Name: bad value for restricted picklist field: %s", target.String)
		}
		parent, supplied := record.GetField("ParentId")
		// An omitted ParentId is rejected like an explicit null (case289_followups
		// OPV4, OPV7 at API 62.0 and 67.0).
		if record.HasExplicitNull("ParentId") || !supplied || parent.Kind == storage.ValueNull {
			return "", dmlErrorf("INVALID_CROSS_REFERENCE_KEY", nil, "Parent ID is invalid: null")
		}
	}
	if objectName == "WorkPlan" {
		for _, field := range []string{"ParentRecordId", "WorkOrderId"} {
			if !e.resolveInsertReference(&record, field, "WorkOrder") {
				return "", missingReferenceError(record, field, idFromStorageValue(record.Fields[field]))
			}
		}
	}
	if objectName == "EmailMessageRelation" && record.ID == "" && record.Fields["RelationType"].String == "ToAddress" {
		targets := object.Definition.Fields["RelationId"].ReferenceTo
		if !e.resolveInsertReference(&record, "RelationId", targets...) ||
			(upsert && e.emailRecipientContactMissing(idFromStorageValue(record.Fields["RelationId"]))) {
			return "", dmlErrorf("INVALID_CROSS_REFERENCE_KEY", nil, "invalid cross reference id")
		}
	}
	if objectName == "EmailMessage" {
		// A logged email can receive its activity from the platform. A caller
		// cannot link an existing task when inserting an EmailMessage.
		activity, _ := record.GetField("ActivityId")
		if input.ordinaryInsert && idFromStorageValue(activity) != "" {
			return "", dmlErrorf("INSUFFICIENT_ACCESS_OR_READONLY", []string{"ActivityId"}, "You cannot edit this field")
		}
		if e.emailMessageMissingCase(record) {
			return "", &emailMessageGroupError{error: dmlErrorf("INVALID_CROSS_REFERENCE_KEY", nil, "invalid cross reference id"), missingCase: true}
		}
	}
	if err := e.validateInsertReferences(object.Definition, record, input.ordinaryInsert || input.upsert && e.Options.ValidateRequestReferences); err != nil {
		return "", err
	}
	// A reference of the wrong type is reported before the enqueue check.
	if input.ordinaryInsert && !upsert && e.Options.SavedQueueInsertAPI != "" {
		if err := e.validateSavedQueueInsert(record); err != nil {
			return "", err
		}
	}
	if input.directContactRelation {
		// Before-insert automation can change the pair or reparent the Contact.
		if err := e.validateDirectAccountContactPair(record); err != nil {
			return "", err
		}
	}
	if e.Options.ValidateSparseObjectPermissions && input.ordinaryInsert && objectName == "ObjectPermissions" &&
		len(input.originalFields) == 3 && len(record.ExplicitNulls) == 0 {
		if err := e.validateSparseObjectPermission(record); err != nil {
			return "", err
		}
	}
	switch objectName {
	case "ContractLineOutcome":
		if err := e.validateContractLineOutcomeFilter(record); err != nil {
			return "", err
		}
	case "WorkPlan":
		e.applyWorkPlanWorkOrder(object.Definition, &record)
	}
	if err := e.validatePaymentInsert(object.Definition.APIName, record); err != nil {
		return "", err
	}
	if err := e.validateCommerceInsert(record); err != nil {
		return "", err
	}
	if err := e.validateWorkOrderLinePricebook(record, input.workOrdersMissingPricebook, input.foreignPricebookInBatch); err != nil {
		return "", err
	}
	if err := e.validateFieldServiceRecord(record, true); err != nil {
		return "", err
	}
	if err := validateMaintenanceWorkRuleInsert(record); err != nil {
		return "", err
	}
	if err := e.validateServiceResourceInsert(record); err != nil {
		return "", err
	}
	if err := e.validateFieldServiceMaintenanceDate(record); err != nil {
		return "", err
	}
	if err := e.validateFieldServiceContractInsert(record); err != nil {
		return "", err
	}
	if err := e.validateReductionOrderInsert(object.Definition, record); err != nil {
		return "", err
	}
	if err := validateAttributeDefinitionPicklist(record); err != nil {
		return "", err
	}
	if err := e.validateActiveOwner(object.Definition, record.System.OwnerID, ""); err != nil {
		return "", err
	}
	if strings.EqualFold(objectName, "ContentDocumentLink") {
		if err := e.validatePrivateFileLinkInsert(record); err != nil {
			return "", err
		}
	}
	if !personContact {
		if err := e.validateContactPersonAccountParent(objectName, record); err != nil {
			return "", err
		}
	}
	record = storage.WithStoredStatusFlags(e.Org, record)
	e.applyCaseClosedDate(&record, nil)
	// A person account's contact is saved by the platform: native runs no
	// Contact validation rule and no Contact.AccountId lookup filter for it
	// (record_save_residuals person rows at API 62.0 and 67.0).
	if !personContact {
		if err := e.validateValidationRules(objectName, object.Definition, record, nil, true); err != nil {
			return "", err
		}
		if err := e.validateLookupFilters(object.Definition, record); err != nil {
			return "", err
		}
	}
	duplicateReport, err := e.checkDuplicateRules(record, false, statementStamp, nil)
	if err != nil {
		return "", err
	}
	if err := e.validateBundlePolicyUnique(record, ""); err != nil {
		return "", err
	}
	if err := e.validateUnique(objectName, object.Definition, record, ""); err != nil {
		return "", err
	}
	if objectName == accountContactRelation && !input.directContactRelation && e.Org.HasFeature("ContactsToMultipleAccounts") {
		if err := validateNewAccountContactPair(object, record); err != nil {
			return "", err
		}
	}
	// The value store write follows normal validation. Flow-created rows can
	// share this engine with the originating Apex statement.
	if objectName == "AssetAttribute" && input.ordinaryInsert && e.Options.IsolatedApexTest && !e.Org.HasFeature("FieldService") {
		definition, found := e.commerceParent(record, "AttributeDefinitionId", "AttributeDefinition")
		active, _ := definition.GetField("IsActive")
		if found && active.Boolean {
			return "", dmlErrorf("ALL_OR_NONE_OPERATION_ROLLED_BACK", nil, "We can’t access the Attribute Value Store object in the database. Ask your Salesforce admin for help.")
		}
	}
	var replacedRelationID storage.ID
	var replacedRelation storage.Record
	if objectName == "EmailMessageRelation" && record.ID == "" {
		match, existing, address := e.findEmailMessageRecipient(object, record)
		if upsert {
			// Native insert-side upsert saves a new recipient row, replacing
			// any matching address-only row (email_relation_upsert/org.tsv).
			replacedRelationID, replacedRelation = match, existing
			if _, supplied := record.GetField("RelationAddress"); !supplied && !record.HasExplicitNull("RelationAddress") && address.Kind == storage.ValueString {
				record.Fields["RelationAddress"] = address
			}
		} else if match != "" {
			e.linkEmailMessageRecipient(object, record, match, existing, statementStamp)
			return match, nil
		}
	}
	_, hasPrivateShares := privateOwnerShareObject(e.Org, object.Definition)
	hasAutomation := !e.DeferAutomation && hasObjectAutomation(object.Definition)
	needsFullRollback := hasPrivateShares || hasAutomation || sobjectInsertNeedsFullRollback(objectName)
	needsPersonRollback := createPersonContact && !needsFullRollback
	var rollback *SaveAttempt
	directRelation := objectName == "Contact" && !personContact && idFromStorageValue(record.Fields["AccountId"]) != "" && e.Org.HasFeature("ContactsToMultipleAccounts")
	if directRelation && e.PendingContactRelations == nil {
		finish := e.beginDMLTransaction(needsFullRollback || !storage.StandardObjectPrepared(e.Org, accountContactRelation), true)
		defer func() { insertErr = finish(insertErr) }()
	} else if objectName == "EmailMessage" && (needsFullRollback || emailMessageHasAddresses(record)) {
		// The message and its generated recipients share a single row boundary.
		snapshot := needsFullRollback || !storage.StandardObjectPrepared(e.Org, "EmailMessageRelation")
		finish := e.beginDMLTransaction(snapshot, needsFullRollback)
		defer func() { insertErr = finish(insertErr) }()
	} else {
		rollback = e.beginRollbackPoint(needsFullRollback)
		if rollback != nil {
			defer rollback.Keep()
		}
	}
	var rollbackSequences map[string]uint64
	if needsPersonRollback {
		rollbackSequences = copySequences(e.IDs.Sequences)
	}
	if record.ID == "" {
		e.recordJournalSequence(objectName)
		id, err := e.nextInsertID(objectName)
		for generatedEmailTask && err == nil {
			if _, _, used := storage.LookupRecordByID(object.Records, id); !used {
				break
			}
			id, err = e.IDs.Next(objectName)
		}
		if err != nil {
			return "", err
		}
		record.ID = id
	}
	if err := storage.ValidateID(record.ID); err != nil {
		return "", err
	}
	if objectName != "EmailMessage" && objectName != "EmailMessageRelation" {
		e.noteDuplicateInsert(statementStamp, duplicateReport, objectName, record.ID)
	}
	if record.HierarchyNameUsesRecordID || customTextNameUsesRecordID(object.Definition, record) {
		if record.Fields == nil {
			record.Fields = make(map[string]storage.Value)
		}
		name := string(record.ID)
		if len(name) > 15 {
			name = name[:15]
		}
		record.Fields["Name"] = storage.StringValue(name)
		delete(record.ExplicitNulls, "Name")
	}
	if object.HasRecordID(record.ID) {
		return "", dmlErrorf("DUPLICATE_VALUE", []string{"Id"}, "dml: duplicate id %s", record.ID)
	}
	object.Definition = liveDefinition
	if _, cloned := storage.EnsureMutableObjectRecords(e.Org, objectName); cloned {
		object = e.Org.Objects[objectName]
	}
	stamp := e.statementTimestamp(statementStamp)
	userID := e.systemUserID()
	if record.System.CreatedDate == "" {
		record.System.CreatedDate = stamp
	}
	if record.System.LastModifiedDate == "" {
		record.System.LastModifiedDate = stamp
	}
	if record.System.SystemModstamp == "" {
		record.System.SystemModstamp = stamp
	}
	if record.System.CreatedByID == "" {
		record.System.CreatedByID = userID
	}
	if record.System.LastModifiedByID == "" {
		record.System.LastModifiedByID = userID
	}
	if record.System.OwnerID == "" {
		record.System.OwnerID = userID
	}
	stampLeadTransferDate(objectName, object.Definition, &record, stamp)
	if object.Records == nil {
		object.SetRecords(make(map[storage.ID]storage.Record))
	}
	if e.IsolationJournal != nil {
		e.IsolationJournal.RecordInsert(objectName, record.ID)
	}
	materializeEmailMessageName(&record)
	if objectName == "User" {
		e.assignPortalRole(&record)
	}
	storedRecord := record.Clone()
	storedRecord.ClearDMLRecordTypeDefaulted()
	storedRecord.ClearDMLNameUnassigned()
	storedRecord.AssignmentRule = nil
	storedRecord.ParentRelationships = nil
	storedRecord.LoadedReferences = nil
	storedRecord.ClearClearedLookupHistory()
	if replacedRelationID != "" {
		if e.IsolationJournal != nil {
			e.IsolationJournal.RecordUpdate(objectName, replacedRelationID, replacedRelation)
		}
		object.DeleteRecord(replacedRelationID)
		e.noteEmailRecipientWrite(object, replacedRelationID, replacedRelation, storage.Record{})
		e.removeUniqueIndexRecord(objectName, object.Definition, replacedRelation)
	}
	object.PutRecord(record.ID, storedRecord)
	if generatedEmailTask || generatedEmailMessage {
		object.IndexInsertedRecord(storedRecord)
	}
	e.Org.Objects[objectName] = object
	if objectName == "EmailMessageRelation" {
		e.noteEmailRecipientWrite(object, record.ID, storage.Record{}, storedRecord)
	}
	if objectName == "EmailMessage" {
		// Recipients reference the provisional message. Publish duplicate
		// reports and roll-ups only after the complete graph exists.
		if err := e.afterInsertEmailMessage(record); err != nil {
			return "", err
		}
	}
	if objectName == "EmailMessage" || objectName == "EmailMessageRelation" {
		e.noteDuplicateInsert(statementStamp, duplicateReport, objectName, record.ID)
	}
	e.RecordCreations.Record(record.ID)
	if e.duplicates.insertMatched {
		e.RecordCreations.MarkDuplicate(record.ID)
		e.duplicates.insertMatched = false
	}
	e.indexInsertedRecord(objectName, object.Definition, record)
	e.rollUp(objectName, storage.Record{}, record, false)
	if err := e.reconcilePrivateOwnerShares(objectName, record.ID); err != nil {
		if rollbackErr := e.restoreRollbackPoint(rollback); rollbackErr != nil {
			return "", rollbackErr
		}
		return "", err
	}
	if directRelation {
		if err := e.insertDirectContactRelation(record, statementStamp); err != nil {
			return "", err
		}
	}
	if err := e.afterInsertSObject(objectName, record); err != nil {
		if rollbackErr := e.restoreRollbackPoint(rollback); rollbackErr != nil {
			return "", rollbackErr
		}
		return "", err
	}
	if createPersonContact {
		if err := e.afterInsertPersonAccount(record); err != nil {
			if needsFullRollback {
				if rollbackErr := e.restoreRollbackPoint(rollback); rollbackErr != nil {
					return "", rollbackErr
				}
			} else {
				e.RecordCreations.Forget(record.ID)
				e.rollbackInsertedRecord(objectName, object.Definition, record, rollbackSequences)
			}
			return "", err
		}
	}
	if input.afterInsert != nil {
		e.syncOrgIDSequences()
		if err := input.afterInsert(e.Org.Objects[objectName].Records[record.ID]); err != nil {
			return "", err
		}
		e.IDs.Sequences = maxSequences(e.IDs.Sequences, e.Org.IDSequences)
	}
	e.markCreatedAutomation(record.ID)
	if !e.DeferAutomation {
		e.ContinueFlowSave(record.ID, input.passedOver)
		if _, err := e.ApplyAutomation(objectName, record.ID, record); err != nil {
			if rollbackErr := e.restoreRollbackPoint(rollback); rollbackErr != nil {
				return "", rollbackErr
			}
			return "", err
		}
	}
	if e.ChangeObserver != nil {
		if replacedRelationID != "" {
			e.ChangeObserver("DELETE", replacedRelation, storage.Record{})
		}
		e.ChangeObserver("CREATE", storage.Record{}, e.Org.Objects[objectName].Records[record.ID])
	}
	return record.ID, nil
}

func trimFormulaLiteral(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 2 {
		quote := value[0]
		if (quote == '\'' || quote == '"') && value[len(value)-1] == quote {
			return value[1 : len(value)-1]
		}
	}
	return value
}

// A new Lead exposes LastTransferDate as a Date. Casting it to Datetime
// recovers its full creation timestamp (g2p_lead_cast/org.tsv:2).
func stampLeadTransferDate(objectName string, definition storage.ObjectDefinition, record *storage.Record, stamp string) {
	if objectName != "Lead" {
		return
	}
	if _, defined := definition.Fields["LastTransferDate"]; !defined {
		return
	}
	if _, set := record.GetField("LastTransferDate"); set || record.HasExplicitNull("LastTransferDate") {
		return
	}
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	instant, err := time.Parse(time.RFC3339, stamp)
	if err != nil {
		return
	}
	instant = instant.UTC()
	secondOfDay := instant.Hour()*3600 + instant.Minute()*60 + instant.Second()
	value := storage.DateValueWithTime(instant.Format(time.DateOnly), int64(secondOfDay))
	record.Fields["LastTransferDate"] = value
	record.MarkInsertDefault("LastTransferDate", value)
}

// feedCommentPostResolves reports whether the comment's post is a live
// inserted post or the saved stock post the isolated query can read.
func (e *Engine) feedCommentPostResolves(record storage.Record) bool {
	post := fieldServiceReference(record, "FeedItemId")
	if _, parent, found := storage.LookupRecordByID(e.Org.Objects["FeedItem"].Records, post); found {
		return !parent.System.IsDeleted
	}
	return storage.SavedPostExists(e.Org, post, e.systemUserID())
}
