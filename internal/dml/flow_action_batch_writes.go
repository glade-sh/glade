package dml

import (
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

func (c *flowSaveCohort) addDelete(frame *flowFrame, element, object string, source storage.ID, rows []storage.Record, checkAccess bool) {
	c.add("delete", frame.savePath+element, source, rows, checkAccess)
	group := c.group(flowSaveKey{"delete", frame.savePath + element, object, checkAccess})
	group.label, group.version = frame.saveLabel, frame.apiVersion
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
	if frame.beforeDelete {
		group.element = flowQueryKey{frame.savePath, "update", update.Name}
	}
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
	// NATIVE flow_fault_side_effects/org.tsv manytouchbad. A partial
	// parent update runs the surviving triggers before the retry.
	options.independentFlowRows = e.Options.PartialSave && g.operation == "update"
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
		row := resultFromError("", fault)
		if g.operation == "update" && result.TriggerAddError {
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
	for _, group := range c.groups {
		for n, batch := range group.batches {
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
				if e.flowElement = group.element; n > 0 {
					delete(e.flowStatements, group.element)
				}
				err := group.saveRecords(e, batch, rows)
				e.flowElement = element
				if err != nil {
					return err
				}
			} else if _, _, err := e.saveFlowRows(group.operation, rows, group.checkAccess); err != nil {
				return err
			}
		}
	}
	return nil
}
