package dml

import (
	"encoding/json"
	"errors"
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
	Seq   int
	fault func(Result) error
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
// a row stages only when nothing reads its Id and no fault connector handles
// its element (flowRuleBatchableCreates), and an interview saves its staged
// rows itself before any element that could observe them.
func (e *Engine) CollectFlowCreates() func() [][]FlowCreateRow {
	outer := e.flowCreates
	collected := []FlowCreateRow{}
	e.flowCreates = &collected
	return func() [][]FlowCreateRow {
		e.flowCreates = outer
		var batches [][]FlowCreateRow
		index := make(map[string]int)
		for i, row := range collected {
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
	if e.flowCreates != nil && e.flowDepth == 1 {
		if names := flowRuleBatchableCreates(rule); len(names) > 0 {
			e.flowCreateRule, e.flowCreateNames = &rule, names
		}
	}
	return func() { e.flowCreateRule, e.flowCreateNames = previous, previousNames }
}

// stageFlowCreate adds a Create Records row to the save's batch. It reports
// false when the row must be saved at once.
func (e *Engine) stageFlowCreate(create storage.FlowRecordCreate, targetName string, record storage.Record) bool {
	if e.flowCreates == nil || e.flowCreateRule == nil || e.flowDepth != 1 || e.recordTriggeredFlow == 0 || e.InvocableFlowRecordCreator == nil || len(e.flowSourceRecords) == 0 || !e.flowCreateNames[flowFrameKey(create.Name)] {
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
	*e.flowCreates = append(*e.flowCreates, FlowCreateRow{
		Object: targetName,
		Record: record.Clone(),
		Source: source,
		wrap:   wrap,
		flushFault: func(cause error) error {
			// Report the row as its own interview: its flow, its source record.
			e.flowSourceRecords = append(e.flowSourceRecords, source)
			defer func() { e.flowSourceRecords = e.flowSourceRecords[:len(e.flowSourceRecords)-1] }()
			return &flowStagedCreateFailure{err: flowCoreRecordTriggerError(rule, wrap(cause))}
		},
		fault: func(result Result) error {
			cause := &invocableFlowActionInsertError{cause: dmlError{code: result.StatusCode, fields: append([]string(nil), result.Fields...), message: result.Error}, triggerException: result.TriggerException}
			return flowCoreRecordTriggerError(rule, wrap(cause))
		},
	})
	return true
}

// saveStagedFlowCreates saves, one by one, every row staged so far, before
// an element runs that could observe them (a Get Records, an update, an
// action, a subflow). The element then sees the rows the earlier interviews
// and the earlier flows of the save created, as it did when each Create
// Records saved at once: a later flow's Get Records counts an earlier flow's
// created record (NATIVE flow_core/ordering.json F1_001 62.0 67.0 68.0).
func (e *Engine) saveStagedFlowCreates() error {
	if e.flowCreates == nil || len(*e.flowCreates) == 0 {
		return nil
	}
	pending := append([]FlowCreateRow(nil), (*e.flowCreates)...)
	*e.flowCreates = (*e.flowCreates)[:0]
	for _, row := range pending {
		if _, err := e.insertInvocableFlowRecord(row.Record); err != nil {
			return row.flushFault(err)
		}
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
		if fault || strings.TrimSpace(create.InputReference) != "" {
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

// flowRuleReadText is the rule's metadata without its variable declarations
// and element names: what is left can read a variable or an element output.
func flowRuleReadText(rule storage.FlowRule) string {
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
