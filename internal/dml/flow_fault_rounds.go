package dml

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// An Update Records or Delete Records element with a fault path saves once for all
// interviews of a round, as one without. The rows that nothing refuses are written,
// and each interview then goes on or takes its fault path.
//
// NATIVE flow_fault_path_writes/org.tsv istest 50.0 62.0 67.0 68.0.

// flowStepWrites reports an element that writes to stored records.
func flowStepWrites(step storage.FlowStep) bool {
	return step.Kind == "recordUpdate" || step.Kind == "recordDelete"
}

func flowStepHasFaultPath(step storage.FlowStep) bool {
	return len(step.FaultBranch) != 0 || step.FaultTarget != ""
}

// roundFaults reports that the write of the element can wait for the round and
// its interview learn there whether it failed.
func (b *flowWriteBatch) roundFaults(frame *flowFrame, step storage.FlowStep) bool {
	return b != nil && (b.rounds || b.deleteRounds) && !b.deferred && frame.pause != nil && frame.targetSaves != nil &&
		flowStepWrites(step) && flowStepHasFaultPath(step)
}

func flowWriteName(step storage.FlowStep) string {
	if step.Kind == "recordDelete" {
		return step.RecordDelete.Name
	}
	return step.RecordUpdate.Name
}

// fail keeps the first error of an interview at the element.
func (b *flowWriteBatch) fail(element string, source storage.ID, err error) {
	if b.faults == nil {
		b.faults = make(map[string]map[storage.ID]error)
	}
	if b.faults[element] == nil {
		b.faults[element] = make(map[storage.ID]error)
	}
	if b.faults[element][source] == nil {
		b.faults[element][source] = err
	}
	if b.faulted == nil {
		b.faulted = make(map[storage.ID]bool)
	}
	b.faulted[source] = true
}

// takeFault is the error of the interview's own write.
func (b *flowWriteBatch) takeFault(element string, source storage.ID) error {
	err := b.faults[element][source]
	delete(b.faults[element], source)
	return err
}

// missDelete notes an interview whose Get Records found nothing to delete. The
// element then deletes nothing for the others either (delref_nokid).
func (c *flowSaveCohort) missDelete(frame *flowFrame, element, object string, source storage.ID, checkAccess bool) {
	group := c.group(flowSaveKey{"delete", frame.savePath + element, object, checkAccess})
	group.fault, group.version = true, frame.apiVersion
	group.missing = append(group.missing, source)
}

// saveFaultGroup saves an element with a fault path and keeps the error of each
// interview for it.
func (e *Engine) saveFaultGroup(g *flowSaveGroup) {
	previous, element := e.activeFlowAPIVersion, e.flowElement
	e.activeFlowAPIVersion = g.version
	// The parts of the element share a statement (own_shared).
	e.flowElement = g.element
	if e.flowElement.path == "" {
		e.flowElement = flowQueryKey{path: g.name, kind: g.operation, name: g.name}
	}
	delete(e.flowStatements, e.flowElement)
	defer func() { e.activeFlowAPIVersion, e.flowElement = previous, element }()
	if len(g.missing) > 0 {
		for _, source := range g.sources() {
			e.flowBatch.fail(g.name, source, &flowCoreDeleteCriteriaError{row: true})
		}
		return
	}
	for n, batch := range g.batches {
		e.laterFlowPart = n > 0 && g.parts
		e.saveFaultBatch(g, batch, n == 0)
	}
	e.laterFlowPart = false
	e.refuseFaultParts(g)
}

// refuseFaultParts sends the interviews whose edit would have needed a further part
// down their fault path. Each of them gets the text of every refused edit.
//
// NATIVE refused-pass-fault/org.tsv filter_13, filter_14, record_14 and
// filter_two_kids_14 istest 50.0 62.0 67.0 68.0.
func (e *Engine) refuseFaultParts(g *flowSaveGroup) {
	if len(g.refused) == 0 {
		return
	}
	texts := make([]string, len(g.refused))
	var cause dmlError
	for i, target := range g.refused {
		id := storage.ID18(string(target.record.ID))
		cause = dmlError{code: "DUPLICATE_VALUE", message: fmt.Sprintf("Maximum number of duplicate updates in one batch (%d allowed). Attempt to update Id more than once in this Api call: %s", flowUpdateParts, id[:min(15, len(id))])}
		texts[i] = flowRecordsFaultText("update", []storage.ID{"null"}, cause.code, cause.message)
	}
	fault := &flowElementFault{err: cause, message: strings.Join(texts, flowFaultSeparator), verb: "update", code: cause.code, text: cause.message,
		inTest: e.flowFaultInTest(), current: e.flowFaultCurrentAPI()}
	for _, target := range g.refused {
		for _, source := range target.sources {
			e.flowBatch.fail(g.name, source, fault)
		}
	}
}

func (e *Engine) saveFaultBatch(g *flowSaveGroup, batch []processTarget, first bool) {
	rows := make([]storage.Record, len(batch))
	options := Options{flowRecordAccess: g.checkAccess, independentFlowRows: true, flowRepeatedRows: g.repeated(batch)}
	if first {
		// The statement is charged with the refused edits too.
		options.flowRepeatedRows += len(g.refused)
	}
	for i, target := range batch {
		rows[i] = target.record
		if g.operation != "update" {
			continue
		}
		for _, source := range target.sources {
			if storage.IDsEqual(target.record.ID, source) {
				options.guardFlowSource(source)
			}
		}
	}
	results, offset, err := e.runFlowDML(g.operation, rows, options)
	var thrown *dmlError
	if err != nil {
		var throw interface{ TriggerThrow() (string, bool) }
		if errors.As(err, &throw) {
			if detail, ok := throw.TriggerThrow(); ok {
				thrown = &dmlError{code: "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", message: detail}
			}
		}
		if thrown == nil {
			for _, target := range batch {
				for _, source := range target.sources {
					e.flowBatch.fail(g.name, source, err)
				}
			}
			return
		}
	}
	for _, result := range results {
		if result.TriggerException {
			thrown = &dmlError{code: result.StatusCode, fields: result.Fields, message: result.Error}
			break
		}
	}
	if thrown != nil {
		// A trigger that throws ends the element for every interview, and the
		// text names each record (own_boom, del_boom).
		var texts []string
		for _, target := range batch {
			for range g.copies(target) {
				texts = append(texts, e.flowRefusedSave(g.operation, []storage.ID{target.record.ID}, *thrown).message)
			}
		}
		for _, target := range batch {
			for _, source := range target.sources {
				fault := e.flowTriggerException(g.operation, []storage.ID{target.record.ID}, *thrown)
				fault.message = strings.Join(texts, flowFaultSeparator)
				e.flowBatch.fail(g.name, source, fault)
			}
		}
		return
	}
	for i, result := range results {
		if result.Success || result.Error == "" {
			continue
		}
		target := batch[offset+i]
		cause := dmlError{code: result.StatusCode, fields: result.Fields, message: result.Error}
		fault := e.flowRefusedSave(g.operation, []storage.ID{target.record.ID}, cause)
		fault.triggerAddError = result.TriggerAddError
		text := fault.message
		for range g.copies(target) - 1 {
			fault.message += flowFaultSeparator + text
		}
		for _, source := range g.asking(target) {
			e.flowBatch.fail(g.name, source, fault)
		}
	}
}

// flowFaultSeparator stands between the texts of one fault (del_sharedbad).
const flowFaultSeparator = "---"

// copies counts how often the element names the record. A filter names it once for
// each interview that finds it, a record variable once.
func (g *flowSaveGroup) copies(target processTarget) int {
	if g.byFilter && len(target.sources) > 1 {
		return len(target.sources)
	}
	return 1
}

// repeated counts the rows that the limits charge beside the records themselves
// (delN_shared, delN_mixed).
func (g *flowSaveGroup) repeated(batch []processTarget) int {
	n := 0
	for _, target := range batch {
		n += g.copies(target) - 1
	}
	return n
}

// asking are the interviews that fail with a target: its own, and those that write
// the same values (same_bad).
func (g *flowSaveGroup) asking(target processTarget) []storage.ID {
	sources := slices.Clone(target.sources)
	if len(g.latest) > 1 {
		for _, edit := range g.edits {
			if sameFlowEdits(target.record, edit.record) {
				sources = append(sources, edit.sources...)
			}
		}
	}
	return sources
}

func (g *flowSaveGroup) sources() []storage.ID {
	sources := slices.Clone(g.missing)
	for _, batch := range g.batches {
		for _, target := range batch {
			sources = append(sources, target.sources...)
		}
	}
	return sources
}
