package dml

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// recordBatchUpdateFields records explicit filtered writes to this interview's
// own row, including writes that do not change the stored value.
func (frame *flowFrame) recordBatchUpdateFields(source, update storage.Record) {
	if frame == nil || source.ID == "" || !storage.IDsEqual(source.ID, update.ID) || !strings.EqualFold(source.Object, update.Object) {
		return
	}
	if frame.batchUpdatedFields == nil {
		frame.batchUpdatedFields = make(map[string]bool)
	}
	for field := range update.Fields {
		frame.batchUpdatedFields[field] = true
	}
	for field, set := range update.ExplicitNulls {
		if set {
			frame.batchUpdatedFields[field] = true
		}
	}
}

type flowWriteBatch struct {
	actions []*flowActionRound
	pause   func() bool
	creates []FlowCreateRow
	targets *flowSaveCohort
	waiting []*flowCreateRound
	// rounds is set while the interviews of a save take turns. frame and flow
	// belong to the running interview. settle asks the round to save the staged
	// creates when it ends, and settled reports that it saved nothing else.
	rounds, settle bool
	settled        bool
	deferred       bool // The interviews are those of a deferred path.
	round, visits  int
	frame          *flowFrame
	flow           string
	label          string // Of the flow before a delete that runs.
	// deleteRounds is set while the interviews before a delete take turns.
	deleteRounds bool
	// faults are the errors of writes with a fault path, by element and source.
	// faulted are the sources that go on first.
	faults  map[string]map[storage.ID]error
	faulted map[storage.ID]bool
	// deleted are the stored records that $Record was read from before a delete.
	deleted map[storage.ID]storage.Record
}

// CollectFlowTargets groups updates and deletes without later readers by element path.
func (e *Engine) CollectFlowTargets() {
	if e.flowBatch != nil && e.FlowDML != nil {
		e.flowBatch.targets = &flowSaveCohort{recordTriggered: true}
	}
}

// SaveFlowTargets flushes before another flow can observe these writes.
func (e *Engine) SaveFlowTargets() error {
	if e.flowBatch == nil || e.flowBatch.targets == nil || len(e.flowBatch.targets.groups) == 0 {
		return nil
	}
	pending := *e.flowBatch.targets
	*e.flowBatch.targets = flowSaveCohort{recordTriggered: true}
	previous := e.flowDepth
	e.flowDepth = 1
	defer func() { e.flowDepth = previous }()
	return pending.save(e)
}

// Coalesce identical edits of shared targets across interviews.
type flowSaveCohort struct {
	groups          []flowSaveGroup
	independent     bool
	recordTriggered bool
	lastSource      storage.ID
}

type flowSaveKey struct {
	operation, name, object string
	checkAccess             bool
}

type flowSaveGroup struct {
	flowSaveKey
	latest         map[storage.ID]int
	batches        [][]processTarget
	label, version string
	edits          []processTarget
	element        flowQueryKey // Of a flow before a delete.
	fault          bool         // The element has a fault path.
	byFilter       bool         // A delete by filter.
	missing        []storage.ID // Interviews without a record to delete.
	parts          bool         // The batches are parts of one statement, see placePart.
	refused        []processTarget
}

// flowUpdateParts is how many parts one update of a flow can have.
const flowUpdateParts = 12

// placePart adds an edit to the one update that the interviews of a save share.
// The first part takes the records until one comes again with other values. That
// edit, and each later one of a record that is already written, is a part of its
// own, with its own triggers. The thirteenth part is refused.
//
// NATIVE refused_pass/org.tsv note and noteMany, and refused_pass/many.tsv, @IsTest
// at 50.0, 62.0, 67.0 and 68.0. No row has a record that comes for the first time
// after another one has come again: it joins the first part, as in a process.
func (g *flowSaveGroup) placePart(record storage.Record, source storage.ID) {
	target := processTarget{record: record, sources: []storage.ID{source}}
	if _, seen := g.latest[record.ID]; !seen {
		g.latest[record.ID] = 0
		if len(g.batches) == 0 {
			g.batches = append(g.batches, nil)
		}
		g.batches[0] = append(g.batches[0], target)
		return
	}
	for _, batch := range g.batches {
		for i := range batch {
			if batch[i].record.ID == record.ID && sameFlowEdits(batch[i].record, record) {
				batch[i].sources = append(batch[i].sources, source)
				return
			}
		}
	}
	if len(g.batches) == flowUpdateParts {
		g.refused = append(g.refused, target)
		return
	}
	g.batches = append(g.batches, []processTarget{target})
}

// refusal names the interviews whose edit would have needed a further part.
func (g *flowSaveGroup) refusal(e *Engine) error {
	if len(g.refused) == 0 {
		return nil
	}
	rule := storage.FlowRule{Label: g.label, TriggerType: "RecordAfterSave"}
	failure := &ProcessFailure{Failed: map[storage.ID]bool{}, RowResults: map[storage.ID]Result{}}
	previous := e.activeFlowAPIVersion
	e.activeFlowAPIVersion = g.version
	defer func() { e.activeFlowAPIVersion = previous }()
	for i, target := range g.refused {
		// The Id has 15 characters (refused_pass_upsert, whose texts are cut at a fixed length).
		id := string(target.record.ID)
		id = id[:min(len(id), 15)]
		cause := dmlError{code: "DUPLICATE_VALUE", message: fmt.Sprintf("Maximum number of duplicate updates in one batch (%d allowed). Attempt to update Id more than once in this Api call: %s", flowUpdateParts, id)}
		row := resultFromError("", flowCoreRecordTriggerError(rule, &flowElementFault{
			err: cause, message: flowRecordsFaultText("update", []storage.ID{target.record.ID}, cause.code, cause.message),
			verb: "update", code: cause.code, text: cause.message, inTest: e.flowFaultInTest(), current: e.flowFaultCurrentAPI(),
		}))
		if i == 0 {
			failure.Result = row
		}
		for _, source := range target.sources {
			if !failure.Failed[source] {
				failure.Failed[source], failure.RowResults[source] = true, row
			}
		}
	}
	return failure
}

func (c *flowSaveCohort) group(key flowSaveKey) *flowSaveGroup {
	for i := range c.groups {
		if c.groups[i].flowSaveKey == key {
			return &c.groups[i]
		}
	}
	c.groups = append(c.groups, flowSaveGroup{flowSaveKey: key, latest: make(map[storage.ID]int)})
	return &c.groups[len(c.groups)-1]
}

func (c *flowSaveCohort) addDelete(frame *flowFrame, element, object string, source storage.ID, rows []storage.Record, checkAccess, byFilter bool) {
	c.add("delete", frame.savePath+element, source, rows, checkAccess)
	group := c.group(flowSaveKey{"delete", frame.savePath + element, object, checkAccess})
	group.label, group.version = frame.saveLabel, frame.apiVersion
	group.fault, group.byFilter = frame.faultRound, byFilter
	if frame.beforeDelete {
		group.element = flowQueryKey{frame.savePath, "delete", element}
	}
}

func (c *flowSaveCohort) add(operation, name string, source storage.ID, rows []storage.Record, checkAccess bool) {
	if len(rows) == 0 {
		return
	}
	key := flowSaveKey{operation, name, rows[0].Object, checkAccess}
	c.addRows(c.group(key), source, rows)
}

func (c *flowSaveCohort) addRows(group *flowSaveGroup, source storage.ID, rows []storage.Record) {
	c.lastSource = source
	if group.operation == "insert" {
		if len(group.batches) == 0 {
			group.batches = append(group.batches, nil)
		}
		for _, row := range rows {
			target := processTarget{record: row}
			if source != "" {
				target.sources = []storage.ID{source}
			}
			group.batches[0] = append(group.batches[0], target)
		}
		return
	}
	for _, row := range rows {
		if group.parts {
			group.placePart(row, source)
			continue
		}
		group.batches = placeProcessTarget(group.batches, group.latest, row, source)
	}
}

// Update Records groups interviews by the values they assign. A source
// without a match still participates in a bulk edit with those values.
// NATIVE flow_save_grouping/org.tsv:2-10 and flow_save_text/org.tsv:2-8.
func (e *Engine) stageFlowUpdates(frame *flowFrame, update storage.FlowRecordUpdate, source storage.Record, definition storage.ObjectDefinition, target string, rows []storage.Record, checkAccess bool) {
	c := frame.targetSaves
	group := c.group(flowSaveKey{"update", frame.savePath + update.Name, target, checkAccess})
	group.label, group.version = frame.saveLabel, frame.apiVersion
	group.fault = frame.faultRound
	if frame.beforeDelete {
		group.element = flowQueryKey{frame.savePath, "update", update.Name}
	}
	// No row has the edits of a flow before a delete. Code saved before API 50
	// keeps the statements of Glade 0.5.4.
	group.parts = c.recordTriggered && !frame.beforeDelete && !e.EarlierRefusalsOnly
	if c.recordTriggered && len(update.InputAssignments) != 0 {
		var edit storage.Record
		if len(rows) > 0 {
			edit = rows[0]
		} else {
			parent := update.InputReference != ""
			var ok bool
			edit, ok = e.flowRecordUpdateRecord(update, "", target, e.Org.Objects[target].Definition, source, definition, frame, parent)
			if !ok {
				return
			}
		}
		group.edits = append(group.edits, processTarget{record: edit, sources: []storage.ID{source.ID}})
	}
	if len(rows) > 0 {
		c.addRows(group, source.ID, rows)
	}
}

// Attribute a rejected target to the interviews that submitted the edit.
// Record variables and deletes keep their individual target ownership.
func (g *flowSaveGroup) saveRecords(e *Engine, batch []processTarget, rows []storage.Record) error {
	options := Options{flowRecordAccess: g.checkAccess}
	if !e.EarlierRefusalsOnly {
		options.flowRepeatedRows = g.repeated(batch)
	}
	// NATIVE flow_fault_side_effects/org.tsv manytouchbad. A partial
	// parent update runs the surviving triggers before the retry.
	options.independentFlowRows = e.Options.PartialSave && g.operation == "update"
	if g.element.path != "" {
		// Before a delete every write does, also of an atomic delete (NATIVE
		// flow_refused_delete_writes/org.tsv istest 50.0 62.0 67.0 68.0).
		options.independentFlowRows = true
	}
	if g.operation == "update" {
		for _, target := range batch {
			for _, source := range target.sources {
				if storage.IDsEqual(target.record.ID, source) {
					options.guardFlowSource(source)
				}
			}
		}
	}
	rule := storage.FlowRule{Label: g.label, TriggerType: "RecordAfterSave"}
	if g.element.path != "" && g.label == "" && e.flowBatch != nil {
		rule.Label = e.flowBatch.label
	}
	results, offset, err := e.runFlowDML(g.operation, rows, options)
	if err != nil {
		return flowCoreRecordTriggerError(rule, e.flowUpdateThrow(g.operation, flowRecordIDs(rows), err))
	}
	var failure *ProcessFailure
	for i, result := range results {
		if result.Success || result.Error == "" {
			continue
		}
		target := batch[offset+i]
		cause := dmlError{code: result.StatusCode, fields: result.Fields, message: result.Error}
		if result.TriggerException && g.operation == "update" {
			return flowCoreRecordTriggerError(rule, e.flowTriggerException(g.operation, flowRecordIDs(rows), cause))
		}
		if result.TriggerException || result.PlatformFault {
			return cause
		}
		var fault error = cause
		if g.operation == "update" && !result.TriggerAddError {
			previous := e.activeFlowAPIVersion
			e.activeFlowAPIVersion = g.version
			wrapped := e.flowUpdateError(cause, cause, []storage.ID{target.record.ID})
			e.activeFlowAPIVersion = previous
			fault = flowCoreRecordTriggerError(rule, wrapped)
		}
		if g.operation == "delete" && !result.TriggerAddError && g.requested(target.sources) == 1 {
			previous := e.activeFlowAPIVersion
			e.activeFlowAPIVersion = g.version
			wrapped := e.flowDeleteError(cause, cause, g.object, target.record.ID)
			e.activeFlowAPIVersion = previous
			fault = flowCoreRecordTriggerError(rule, wrapped)
		}
		if g.element.path != "" {
			fault = deleteFlowFault(rule, e.heldDeleteFlowFault(g, target, result))
		}
		row := resultFromError("", fault)
		if g.element.path == "" && g.operation == "update" && result.TriggerAddError {
			row = flowRefusedRow(rule, g.operation, row)
		}
		if failure == nil {
			failure = &ProcessFailure{Result: row, Failed: map[storage.ID]bool{}, RowResults: map[storage.ID]Result{}}
		}
		add := func(sources []storage.ID) {
			for _, source := range sources {
				if !failure.Failed[source] {
					failure.Failed[source] = true
					failure.RowResults[source] = row
				}
			}
		}
		add(target.sources)
		// All interviews with the same edit fail, also before a delete (NATIVE
		// flow_refused_delete_writes/org.tsv same_bad_partial istest 50.0 62.0 67.0 68.0).
		if len(g.latest) > 1 {
			for _, edit := range g.edits {
				if sameFlowEdits(target.record, edit.record) {
					add(edit.sources)
				}
			}
		}
	}
	if failure != nil {
		return failure
	}
	return nil
}

// heldDeleteFlowFault is the error of a write that the interviews of a delete held,
// as if the element had saved it at once.
func (e *Engine) heldDeleteFlowFault(g *flowSaveGroup, target processTarget, result Result) error {
	previous := e.activeFlowAPIVersion
	e.activeFlowAPIVersion = g.version
	defer func() { e.activeFlowAPIVersion = previous }()
	name, id := g.element.name, target.record.ID
	if g.operation == "insert" {
		cause := flowInsertFailure(result)
		return e.flowCreateError(invocableFlowActionRecordCreateError(g.object, name, cause), cause)
	}
	cause := dmlError{code: result.StatusCode, fields: result.Fields, message: result.Error}
	var refused error = cause
	if result.TriggerAddError {
		refused = e.flowRefusedSave(g.operation, []storage.ID{id}, cause)
	}
	failure := dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: flow record %s %s failed: %v", g.operation, name, refused)
	if g.operation == "delete" {
		return e.flowDeleteErrorOf(failure, refused, g.object, id, g.requested(target.sources))
	}
	return e.flowUpdateError(failure, refused, []storage.ID{id})
}

// requested counts the records one interview gave this element. A failed
// delete of one record names it, as an immediate delete does.
func (g *flowSaveGroup) requested(sources []storage.ID) int {
	if len(sources) == 0 {
		return 0
	}
	n := 0
	for _, batch := range g.batches {
		for _, target := range batch {
			if slices.Contains(target.sources, sources[0]) {
				n++
			}
		}
	}
	return n
}

// otherFlowPending reports writes that a different flow has not saved yet.
func (c *flowSaveCohort) otherFlowPending(flow string) bool {
	return slices.ContainsFunc(c.groups, func(g flowSaveGroup) bool { return !strings.HasPrefix(g.name, flow+".") })
}

func (c *flowSaveCohort) save(e *Engine) error {
	// Before a delete the writes of the other interviews go on.
	var refused *ProcessFailure
	for _, group := range c.groups {
		if group.fault {
			e.saveFaultGroup(&group)
			continue
		}
		for n, batch := range group.batches {
			if refused != nil {
				batch = refused.others(batch)
				if len(batch) == 0 {
					continue
				}
			}
			rows := make([]storage.Record, len(batch))
			for i, target := range batch {
				rows[i] = target.record
			}
			if c.independent {
				// Event interviews have separate outcomes. A refused record
				// cannot roll back another event in the delivery.
				if err := e.WithSharedIDSequences(func() error {
					results, err := e.FlowDML(group.operation, rows, Options{independentFlowRows: true})
					for _, row := range results {
						if !row.Success {
							e.traceAutomation("apex.flow.unhandled_fault", map[string]any{"flow": group.name, "error": row.Error})
						}
					}
					return err
				}); err != nil {
					return err
				}
			} else if c.recordTriggered {
				// The parts of a split delete share a statement. Another batch
				// of this part has one of its own.
				element := e.flowElement
				if e.flowElement = group.element; n > 0 && e.sharedCharges == nil {
					delete(e.flowStatements, group.element)
				}
				e.laterFlowPart = n > 0 && group.parts
				err := group.saveRecords(e, batch, rows)
				e.laterFlowPart = false
				e.flowElement = element
				var failure *ProcessFailure
				if group.element.path != "" && errors.As(err, &failure) && len(failure.Failed) > 0 {
					refused = refused.with(failure)
					continue
				}
				if err != nil {
					return err
				}
			} else if _, _, err := e.saveFlowRows(group.operation, rows, group.checkAccess); err != nil {
				return err
			}
		}
		if err := group.refusal(e); err != nil {
			return err
		}
	}
	if refused != nil {
		return refused
	}
	return nil
}

// others are the targets that an interview without a failure asks for.
func (f *ProcessFailure) others(batch []processTarget) []processTarget {
	var left []processTarget
	for _, target := range batch {
		target.sources = slices.DeleteFunc(slices.Clone(target.sources), func(source storage.ID) bool { return f.Failed[source] })
		if len(target.sources) > 0 {
			left = append(left, target)
		}
	}
	return left
}

// with adds the interviews of a later failure. The first error of each stays.
func (f *ProcessFailure) with(later *ProcessFailure) *ProcessFailure {
	if f == nil {
		return later
	}
	for source := range later.Failed {
		if f.Failed[source] {
			continue
		}
		f.Failed[source] = true
		if row, ok := later.RowResults[source]; ok {
			f.RowResults[source] = row
		}
	}
	return f
}
