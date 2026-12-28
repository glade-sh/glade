package dml

import (
	"encoding/json"
	"errors"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// FlowCreateRow is a Create Records row that an after-save Flow interview
// staged for the one insert of its object in the save's batch.
type FlowCreateRow struct {
	Object string
	Record storage.Record
	// Source is the triggering record of the interview that staged the row.
	Source storage.ID
	// Seq is the row's position in the batch's staging order: interview
	// order, then element order within an interview.
	Seq int
	// group is shared by the rows of one record-collection Create Records,
	// which save with one insert even when a later element saves them
	// (saveStagedFlowCreates); 0 for a single row.
	group      int
	updateOnly bool
	fault      func(Result) error
	// A terminal fault connector can stage a second Create Records.
	recovery func(error) (FlowCreateRow, error)
	// wrap is the element's error for a row saved on its own.
	wrap func(error) error
	// flushFault is the staging interview's Flow fault for a row that failed
	// when a later element saved it (saveStagedFlowCreates).
	flushFault func(error) error
}

// flowStagedCreateFailure is the Flow fault of a staged row that failed when
// a later element, possibly of another flow, saved it. It is the staging
// flow's own unhandled fault, named for that flow and its source record:
// no other element's fault connector handles it, and no other flow rewraps it.
type flowStagedCreateFailure struct{ err error }

func (f *flowStagedCreateFailure) Error() string { return f.err.Error() }
func (f *flowStagedCreateFailure) Unwrap() error { return f.err }

func flowStagedCreateFailed(err error) bool {
	var staged *flowStagedCreateFailure
	return errors.As(err, &staged)
}

// Fault is the error the row's interview reports for a failed insert result,
// the same Flow fault as an element that saved the row on its own.
func (r FlowCreateRow) Fault(result Result) error {
	if r.fault == nil {
		return dmlError{code: result.StatusCode, fields: append([]string(nil), result.Fields...), message: result.Error}
	}
	return r.fault(result)
}

// Recover stages the failed interview's fault branch when it ends in
// another Create Records. Other failures retain their original handling.
func (r FlowCreateRow) Recover(result Result) (FlowCreateRow, bool, error) {
	if r.recovery == nil {
		return FlowCreateRow{}, false, nil
	}
	next, err := r.recovery(r.Fault(result))
	return next, true, err
}

// CollectFlowCreates makes the after-save Flow interviews of one save batch
// stage their Create Records rows instead of saving each one. The host saves
// the rows of each object with one insert after the interviews ran. The
// returned function ends the collection and returns the rows grouped by
// object, in the order of each object's first row.
//
// NATIVE-UNCAPTURED: record-triggered Flows are bulkified. Salesforce runs
// the interviews of a save batch (up to 200 records) together and performs
// one DML statement per Create Records element for all of them, so a
// 200-row save whose after-save Flow creates one record each uses 1 DML
// statement and 200 DML rows, and the created object's triggers run once
// for the 200 rows ("Flow Bulkification in Transactions", Salesforce Help).
// No captured row pins the counts. Interviews run one after another here, so
// a row stages when nothing reads its Id and any recovery can be batched
// (flowRuleBatchableCreates). An interview saves its staged
// rows itself before any element that could observe them.
func (e *Engine) CollectFlowCreates() func() [][]FlowCreateRow {
	outer := e.flowBatch
	collected := flowWriteBatch{}
	e.flowBatch = &collected
	return func() [][]FlowCreateRow {
		e.flowBatch = outer
		var batches [][]FlowCreateRow
		index := make(map[string]int)
		for i, row := range collected.creates {
			row.Seq = i
			key := strings.ToLower(row.Object)
			at, found := index[key]
			if !found {
				at = len(batches)
				index[key] = at
				batches = append(batches, nil)
			}
			batches[at] = append(batches[at], row)
		}
		return batches
	}
}

// OrderUpdateFlowCreates applies the source trigger order to update-only
// batches. Keep the interview order if a create-and-update Flow contributes.
func OrderUpdateFlowCreates(batch []FlowCreateRow, ranks map[storage.ID]int) {
	for _, row := range batch {
		if !row.updateOnly {
			return
		}
	}
	sort.SliceStable(batch, func(i, j int) bool { return ranks[batch[i].Source] < ranks[batch[j].Source] })
}

// WithSharedIDSequences runs fn, which saves through the host's DML, with
// this engine and the org drawing Ids from one sequence.
func (e *Engine) WithSharedIDSequences(fn func() error) error {
	e.Org.IDSequences = maxSequences(e.Org.IDSequences, e.IDs.Sequences)
	err := fn()
	e.IDs.Sequences = maxSequences(e.IDs.Sequences, e.Org.IDSequences)
	// Host DML can also claim unique values in another engine.
	e.clearUniqueIndexes()
	return err
}

// beginFlowCreateRule marks the interview of rule as one whose Create Records
// rows may join the save's batch, and names the elements that may stage.
func (e *Engine) beginFlowCreateRule(rule storage.FlowRule) func() {
	previous, previousNames := e.flowCreateRule, e.flowCreateNames
	e.flowCreateRule, e.flowCreateNames = nil, nil
	if e.flowBatch != nil && e.flowDepth == 1 {
		if terminalCreateRecovery(rule) {
			e.flowCreateRule = &rule
			e.flowCreateNames = map[string]bool{flowFrameKey(rule.Steps[0].RecordCreate.Name): true}
		} else if names := e.batchableCreates(rule); len(names) > 0 {
			e.flowCreateRule, e.flowCreateNames = &rule, names
		}
	}
	return func() { e.flowCreateRule, e.flowCreateNames = previous, previousNames }
}

// NATIVE flow_fault_chunks/org.tsv:250-385. After an update, a
// terminal Create Records and its recovery each have one trigger batch.
// Graphs that consume the created Id still need the immediate result.
func terminalCreateRecovery(rule storage.FlowRule) bool {
	if !strings.EqualFold(rule.RecordTriggerType, "Update") || len(rule.Paths) != 0 || len(rule.Branches) != 0 || len(rule.Steps) != 1 {
		return false
	}
	step := rule.Steps[0]
	if step.Kind != "recordCreate" || len(step.FaultBranch) != 1 || step.RecordCreate.InputReference != "" {
		return false
	}
	next := step.FaultBranch[0]
	return next.Kind == "recordCreate" && next.RecordCreate.InputReference == "" && next.FaultTarget == "" && len(next.FaultBranch) == 0 &&
		!strings.HasSuffix(strings.ToLower(next.RecordCreate.ObjectName), "__e") &&
		!strings.HasSuffix(strings.ToLower(step.RecordCreate.ObjectName), "__e")
}

// Save the failed interview's own frame. Only an actual failure evaluates
// the recovery fields, including $Flow.FaultMessage.
func (e *Engine) attachCreateRecovery(step storage.FlowStep, source storage.Record, definition storage.ObjectDefinition, frame *flowFrame) {
	rule := *e.flowCreateRule
	recovery := step.FaultBranch[0].RecordCreate
	version := e.activeFlowAPIVersion
	row := &e.flowBatch.creates[len(e.flowBatch.creates)-1]
	row.recovery = func(cause error) (FlowCreateRow, error) {
		frame.scalars[flowFrameKey("$Flow.FaultMessage")] = storage.StringValue(flowFaultMessage(cause))
		previous, names, api := e.flowCreateRule, e.flowCreateNames, e.activeFlowAPIVersion
		depth := e.flowDepth
		e.flowCreateRule, e.flowCreateNames, e.activeFlowAPIVersion = &rule, map[string]bool{flowFrameKey(recovery.Name): true}, version
		e.flowDepth = 1
		e.recordTriggeredFlow++
		e.flowSourceRecords = append(e.flowSourceRecords, source.ID)
		defer func() {
			e.flowCreateRule, e.flowCreateNames, e.activeFlowAPIVersion = previous, names, api
			e.flowDepth = depth
			e.recordTriggeredFlow--
			e.flowSourceRecords = e.flowSourceRecords[:len(e.flowSourceRecords)-1]
		}()
		finish := e.CollectFlowCreates()
		_, err := e.flowCoreRecordCreateWithFrame(recovery, source, definition, frame)
		batches := finish()
		if err != nil {
			return FlowCreateRow{}, withFlowRowSource(flowCoreRecordTriggerError(rule, err), source.ID)
		}
		if len(batches) != 1 || len(batches[0]) != 1 {
			return FlowCreateRow{}, cause
		}
		return batches[0][0], nil
	}
}

// stageFlowCreate adds a Create Records row to the save's batch. It reports
// false when the row must be saved at once.
func (e *Engine) stageFlowCreate(create storage.FlowRecordCreate, targetName string, record storage.Record) bool {
	return e.stageFlowCreateRows(create, targetName, []storage.Record{record}, false)
}

// stageFlowCreateRows adds the rows of one Create Records element to the
// save's batch; collection marks the rows of a record collection, which
// save together. It reports false when the rows must be saved at once.
func (e *Engine) stageFlowCreateRows(create storage.FlowRecordCreate, targetName string, records []storage.Record, collection bool) bool {
	// A collection spanning multiple statements must keep its own chunk
	// boundaries. Smaller collections can join one bulk save across interviews.
	if collection && len(records) > FlowSaveBatchSize {
		return false
	}
	if held := e.heldCreates; held != nil {
		held.add("insert", e.flowElement.path+create.Name, e.heldSource, records, false)
		held.group(flowSaveKey{"insert", e.flowElement.path + create.Name, targetName, false}).element = e.flowElement
		return true
	}
	if e.flowBatch == nil || e.flowCreateRule == nil || e.flowDepth != 1 || e.recordTriggeredFlow == 0 || e.FlowDML == nil || len(e.flowSourceRecords) == 0 || !e.flowCreateNames[flowFrameKey(create.Name)] {
		return false
	}
	rule := *e.flowCreateRule
	version := e.activeFlowAPIVersion
	wrap := func(cause error) error {
		previous := e.activeFlowAPIVersion
		e.activeFlowAPIVersion = version
		defer func() { e.activeFlowAPIVersion = previous }()
		return e.flowCreateError(invocableFlowActionRecordCreateError(targetName, create.Name, cause), cause)
	}
	source := e.flowSourceRecords[len(e.flowSourceRecords)-1]
	group := 0
	if collection {
		group = len(e.flowBatch.creates) + 1
	}
	for _, record := range records {
		e.appendFlowCreateRow(rule, targetName, record, source, group, wrap)
	}
	return true
}

func (e *Engine) appendFlowCreateRow(rule storage.FlowRule, targetName string, record storage.Record, source storage.ID, group int, wrap func(error) error) {
	e.flowBatch.creates = append(e.flowBatch.creates, FlowCreateRow{
		Object:     targetName,
		Record:     record.Clone(),
		Source:     source,
		updateOnly: strings.EqualFold(rule.RecordTriggerType, "Update"),
		group:      group,
		wrap:       wrap,
		flushFault: func(cause error) error {
			// Report the row as its own interview: its flow, its source record.
			e.flowSourceRecords = append(e.flowSourceRecords, source)
			defer func() { e.flowSourceRecords = e.flowSourceRecords[:len(e.flowSourceRecords)-1] }()
			return &flowStagedCreateFailure{err: withFlowRowSource(flowCoreRecordTriggerError(rule, wrap(cause)), source)}
		},
		fault: func(result Result) error {
			cause := &invocableFlowActionInsertError{cause: dmlError{code: result.StatusCode, fields: append([]string(nil), result.Fields...), message: result.Error}, triggerException: result.TriggerException}
			return withFlowRowSource(flowCoreRecordTriggerError(rule, wrap(cause)), source)
		},
	})
}

// saveStagedFlowCreates saves, one by one, every row staged so far, before
// an element runs that could observe them (a Get Records, an update, an
// action, a subflow). The element then sees the rows the earlier interviews
// and the earlier flows of the save created, as it did when each Create
// Records saved at once: a later flow's Get Records counts an earlier flow's
// created record (NATIVE flow_core/ordering.json F1_001 62.0 67.0 68.0).
func (e *Engine) saveStagedFlowCreates() error {
	if e.flowBatch == nil || len(e.flowBatch.creates) == 0 {
		return nil
	}
	pending := append([]FlowCreateRow(nil), e.flowBatch.creates...)
	e.flowBatch.creates = e.flowBatch.creates[:0]
	for i := 0; i < len(pending); {
		end := i + 1
		for pending[i].group != 0 && end < len(pending) && pending[end].group == pending[i].group {
			end++
		}
		if end == i+1 {
			if _, err := e.insertInvocableFlowRecord(pending[i].Record); err != nil {
				if pending[i].recovery == nil {
					return pending[i].flushFault(err)
				}
				next, recoveryErr := pending[i].recovery(err)
				if recoveryErr != nil {
					return recoveryErr
				}
				if _, err := e.insertInvocableFlowRecord(next.Record); err != nil {
					return next.flushFault(err)
				}
			}
			i = end
			continue
		}
		// A record collection's rows save with one insert, as when its
		// element saved them (NATIVE
		// internal/apextest/testdata/conformance/s043-flowcreate-input/org.tsv:4-5
		// fc_anon anonymous 62.0 67.0: Trigger.new.size() = 2).
		rows := make([]storage.Record, 0, end-i)
		for _, row := range pending[i:end] {
			rows = append(rows, row.Record)
		}
		if failed, err := e.insertInvocableFlowRecords(rows); err != nil {
			return pending[i+failed].flushFault(err)
		}
		i = end
	}
	return nil
}

// SaveStagedFlowCreates saves the rows staged so far before the host re-fires
// the update triggers of a Flow self-update or workflow field update: those
// triggers see the created rows, 1 for a single save and 3 for a bulk of 3
// (NATIVE r6c-probes org.tsv:6-9 p2_anon, p2b_anon 62.0 67.0).
func (e *Engine) SaveStagedFlowCreates() error {
	return e.saveStagedFlowCreates()
}

// flowStepObservesCreates reports a step kind that can read, write or act on
// records, so a staged row of its interview must be saved before it runs.
func flowStepObservesCreates(kind string) bool {
	switch kind {
	case "assignment", "decision", "loop", "reference", "recordCreate":
		return false
	}
	return true
}

// flowRuleObservesCreatesOutsideSteps reports a rule whose rule-level or
// branch-level (non-step) elements can observe staged rows: a Get Records,
// an action, a field update or a delete. Branch selection itself reads only
// the triggering record and global values, which a staged row cannot be.
func flowRuleObservesCreatesOutsideSteps(rule storage.FlowRule) bool {
	if len(rule.RecordLookups) > 0 || len(rule.Actions) > 0 || len(rule.FieldUpdates) > 0 || len(rule.RecordDeletes) > 0 {
		return true
	}
	for _, branch := range rule.Branches {
		if len(branch.RecordLookups) > 0 || len(branch.Actions) > 0 || len(branch.FieldUpdates) > 0 || len(branch.RecordDeletes) > 0 {
			return true
		}
	}
	return false
}

// flowRuleBatchableCreates names the Create Records elements of rule that
// may stage their row: a field-assignment create, in a rule with no fault
// connector,
// whose created Id nothing in the flow reads. The elements around them may
// be anything; an element that could observe a staged row saves it first
// (saveStagedFlowCreates).
func flowRuleBatchableCreates(rule storage.FlowRule) map[string]bool {
	if len(rule.Paths) != 0 {
		return nil
	}
	var reads string
	names := make(map[string]bool)
	// Set when an element of any kind has a fault connector.
	faulted := false
	consider := func(create storage.FlowRecordCreate, fault bool) {
		if fault {
			return
		}
		if input := strings.TrimSpace(create.InputReference); input != "" {
			if !flowInputCreateBatchable(rule, create, input) {
				return
			}
			names[flowFrameKey(create.Name)] = true
			return
		}
		if ref := strings.TrimSpace(create.AssignRecordIDToReference); ref != "" {
			if reads == "" {
				reads = flowRuleReadText(rule)
			}
			if flowTextReads(reads, ref) {
				return
			}
		}
		if create.StoreOutputAutomatically {
			if reads == "" {
				reads = flowRuleReadText(rule)
			}
			if flowTextReads(reads, create.Name) {
				return
			}
		}
		names[flowFrameKey(create.Name)] = true
	}
	var walk func([]storage.FlowStep)
	walk = func(steps []storage.FlowStep) {
		for _, step := range steps {
			if step.Kind == "recordCreate" {
				consider(step.RecordCreate, step.FaultTarget != "" || len(step.FaultBranch) != 0)
			}
			if step.FaultTarget != "" || len(step.FaultBranch) != 0 {
				faulted = true
			}
			walk(step.FaultBranch)
			walk(step.Loop.Steps)
			for _, branch := range step.Branches {
				walk(branch.Steps)
			}
		}
	}
	walk(rule.Steps)
	for _, target := range rule.StepTargets {
		walk(target)
	}
	for _, create := range rule.RecordCreates {
		consider(create, false)
	}
	for _, branch := range rule.Branches {
		walk(branch.Steps)
		for _, create := range branch.RecordCreates {
			consider(create, false)
		}
	}
	// A name used by two elements is not batched: a fault connector on one
	// would otherwise admit the other's row.
	var count func([]storage.FlowStep)
	seen := make(map[string]int)
	count = func(steps []storage.FlowStep) {
		for _, step := range steps {
			if step.Kind == "recordCreate" {
				seen[flowFrameKey(step.RecordCreate.Name)]++
			}
			count(step.FaultBranch)
			count(step.Loop.Steps)
			for _, branch := range step.Branches {
				count(branch.Steps)
			}
		}
	}
	count(rule.Steps)
	for _, target := range rule.StepTargets {
		count(target)
	}
	for _, branch := range rule.Branches {
		count(branch.Steps)
	}
	if faulted {
		// A fault connector routes the interview by the element's own save;
		// a rule with one keeps every create on its own save (NATIVE
		// platform_event_flow_elements/faults R01-R04, R18, R19 62.0 67.0).
		return nil
	}
	for name, n := range seen {
		if n > 1 {
			// Shared connector targets repeat an element only through
			// references, so a repeat here is a second element.
			delete(names, name)
		}
	}
	return names
}

// flowInputCreateBatchable reports a record-variable or record-collection
// Create Records whose rows may stage: nothing in the rule reads the created
// Id, which the variable and the element's output receive. Field assignments
// into a record variable and records added to a collection do not read it.
func flowInputCreateBatchable(rule storage.FlowRule, create storage.FlowRecordCreate, input string) bool {
	var variable *storage.FlowVariable
	for i := range rule.Variables {
		if strings.EqualFold(strings.TrimSpace(rule.Variables[i].Name), input) {
			variable = &rule.Variables[i]
		}
	}
	if variable == nil || !strings.EqualFold(variable.DataType, "SObject") {
		return false
	}
	reads := flowRuleReadText(flowRuleWithoutInputWrites(rule, input))
	if flowTextReads(reads, create.Name) {
		return false
	}
	// A record or a collection that a later element reads receives its Ids
	// from a save of its own.
	if flowTextReads(reads, input) {
		return false
	}
	if variable.IsCollection {
		return true
	}
	// A variable created twice would save its second row with the first Id.
	uses := 0
	visitFlowRuleCreates(rule, func(other storage.FlowRecordCreate) {
		if strings.EqualFold(strings.TrimSpace(other.InputReference), input) {
			uses++
		}
	})
	return uses == 1
}

// visitFlowRuleCreates calls fn for every Create Records element of rule.
func visitFlowRuleCreates(rule storage.FlowRule, fn func(storage.FlowRecordCreate)) {
	var walk func([]storage.FlowStep)
	walk = func(steps []storage.FlowStep) {
		for _, step := range steps {
			if step.Kind == "recordCreate" {
				fn(step.RecordCreate)
			}
			walk(step.FaultBranch)
			walk(step.Loop.Steps)
			for _, branch := range step.Branches {
				walk(branch.Steps)
			}
		}
	}
	walk(rule.Steps)
	for _, target := range rule.StepTargets {
		walk(target)
	}
	for _, create := range rule.RecordCreates {
		fn(create)
	}
	for _, branch := range rule.Branches {
		walk(branch.Steps)
		for _, create := range branch.RecordCreates {
			fn(create)
		}
	}
}

// flowRuleWithoutInputWrites is a copy of rule without the references to
// input that do not read a created Id: Create Records elements saving input
// and assignments into one of its fields.
func flowRuleWithoutInputWrites(rule storage.FlowRule, input string) storage.FlowRule {
	fieldPrefix := strings.ToLower(input) + "."
	stripCreates := func(creates []storage.FlowRecordCreate) []storage.FlowRecordCreate {
		out := append([]storage.FlowRecordCreate(nil), creates...)
		for i := range out {
			if strings.EqualFold(strings.TrimSpace(out[i].InputReference), input) {
				out[i].InputReference = ""
			}
		}
		return out
	}
	var strip func([]storage.FlowStep) []storage.FlowStep
	strip = func(steps []storage.FlowStep) []storage.FlowStep {
		if steps == nil {
			return nil
		}
		out := append([]storage.FlowStep(nil), steps...)
		for i := range out {
			step := &out[i]
			if step.Kind == "recordCreate" && strings.EqualFold(strings.TrimSpace(step.RecordCreate.InputReference), input) {
				step.RecordCreate.InputReference = ""
			}
			if target := strings.ToLower(strings.TrimSpace(step.Assignment.Target)); step.Kind == "assignment" && (strings.HasPrefix(target, fieldPrefix) ||
				strings.EqualFold(target, input) && strings.EqualFold(strings.TrimSpace(step.Assignment.Operator), "Add")) {
				step.Assignment.Target = ""
			}
			step.FaultBranch = strip(step.FaultBranch)
			step.Loop.Steps = strip(step.Loop.Steps)
			if step.Branches != nil {
				branches := append([]storage.FlowBranch(nil), step.Branches...)
				for j := range branches {
					branches[j].Steps = strip(branches[j].Steps)
				}
				step.Branches = branches
			}
		}
		return out
	}
	rule.Steps = strip(rule.Steps)
	if rule.StepTargets != nil {
		targets := make(map[string][]storage.FlowStep, len(rule.StepTargets))
		for name, steps := range rule.StepTargets {
			targets[name] = strip(steps)
		}
		rule.StepTargets = targets
	}
	rule.RecordCreates = stripCreates(rule.RecordCreates)
	if rule.Branches != nil {
		branches := append([]storage.FlowBranch(nil), rule.Branches...)
		for i := range branches {
			branches[i].Steps = strip(branches[i].Steps)
			branches[i].RecordCreates = stripCreates(branches[i].RecordCreates)
		}
		rule.Branches = branches
	}
	return rule
}

// flowRuleReadText is the rule's metadata without its variable declarations
// and element names: what is left can read a variable or an element output.
func flowRuleReadText(rule storage.FlowRule) string {
	// A label or file path can contain the name of a Create Records
	// element. Neither reads the created Id.
	rule.Label, rule.File = "", ""
	rule.Variables = nil
	raw, err := json.Marshal(rule)
	if err != nil {
		return "\x00unreadable"
	}
	var tree any
	if json.Unmarshal(raw, &tree) != nil {
		return "\x00unreadable"
	}
	var b strings.Builder
	var visit func(any)
	visit = func(node any) {
		switch v := node.(type) {
		case map[string]any:
			for key, value := range v {
				if key == "name" || key == "assignRecordIdToReference" {
					continue
				}
				visit(value)
			}
		case []any:
			for _, value := range v {
				visit(value)
			}
		case string:
			b.WriteString(v)
			b.WriteByte(0)
		}
	}
	visit(tree)
	return strings.ToLower(b.String())
}

// flowTextReads reports ref as a whole identifier in text. An unreadable
// rule reads everything.
func flowTextReads(text, ref string) bool {
	if strings.HasPrefix(text, "\x00unreadable") {
		return true
	}
	ref = strings.ToLower(strings.TrimSpace(ref))
	if ref == "" {
		return false
	}
	for at := 0; ; {
		i := strings.Index(text[at:], ref)
		if i < 0 {
			return false
		}
		i += at
		end := i + len(ref)
		if (i == 0 || !flowIdentifierByte(text[i-1])) && (end == len(text) || !flowIdentifierByte(text[end])) {
			return true
		}
		at = i + 1
	}
}

func flowIdentifierByte(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// batchableCreates analyzes a rule once for all interviews of the engine. The
// first step tells two graphs of one name apart, as a path has its own steps.
func (e *Engine) batchableCreates(rule storage.FlowRule) map[string]bool {
	if len(rule.Steps) == 0 {
		return flowRuleBatchableCreates(rule)
	}
	key := flowGraphKey{rule.Name, &rule.Steps[0]}
	names, known := e.batchable[key]
	if !known {
		if e.batchable == nil {
			e.batchable = make(map[flowGraphKey]map[string]bool)
		}
		names = flowRuleBatchableCreates(rule)
		e.batchable[key] = names
	}
	return names
}

type flowGraphKey struct {
	name  string
	first *storage.FlowStep
}
