package dml

import (
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

func (e *Engine) enqueueFlowPaths(objectName string, id storage.ID, rules []storage.FlowRule) {
	for _, rule := range rules {
		for _, path := range rule.Paths {
			// Both deferred kinds use the host's transaction and test-context
			// delivery boundary; a due schedule does not bypass that boundary.
			if strings.EqualFold(path.Kind, "async") || e.flowScheduledPathDue(objectName, id, path) {
				if e.FlowPathEnqueuer == nil {
					if e.FlowHost == nil {
						return
					}
					e.FlowPathEnqueuer = e.FlowHost.NewFlowPathEnqueuer()
				}
				e.FlowPathEnqueuer(objectName, rule, path, id)
			}
		}
	}
}

func (e *Engine) flowScheduledPathDue(objectName string, id storage.ID, path storage.FlowPath) bool {
	if e.Org == nil || !path.IsRecordFieldSchedule() {
		return false
	}
	record, found := e.Org.Objects[objectName].Records[id]
	if !found || record.System.IsDeleted {
		return false
	}
	value, found := record.GetField(strings.TrimSpace(path.RecordField))
	if !found || value.Kind != storage.ValueDateTime {
		return false
	}
	due, err := time.Parse(time.RFC3339Nano, value.String)
	if err != nil {
		return false
	}
	now := time.Now()
	if e.Now != nil {
		now = e.Now()
	}
	return !due.After(now)
}

// RunFlowPath executes a deferred graph against the current saved record.
func (e *Engine) RunFlowPath(objectName string, rule storage.FlowRule, path storage.FlowPath, id storage.ID) error {
	return e.RunFlowPathBatch(objectName, rule, path, []storage.ID{id})
}

// RunFlowPathBatch keeps a deferred path in the batch that enqueued it.
func (e *Engine) RunFlowPathBatch(objectName string, rule storage.FlowRule, path storage.FlowPath, ids []storage.ID) error {
	if e == nil || e.Org == nil || (!strings.EqualFold(path.Kind, "async") && !path.IsRecordFieldSchedule()) {
		return nil
	}
	objectName, ok := storage.ResolveObjectName(*e.Org, objectName)
	if !ok {
		return nil
	}
	// The entry graph has its own connector references.
	rule.StepTargets = path.StepTargets
	rule.Steps = path.Steps
	definition := e.Org.Objects[objectName].Definition
	definition.FlowRules = []storage.FlowRule{rule}
	var saves flowSaveCohort
	// Creates wait for those of the other interviews, as after a save.
	creates := &flowWriteBatch{rounds: !e.EarlierRefusalsOnly, deferred: true}
	var changedRows []storage.Record
	run := func(i int, yield func(struct{}) bool) error {
		id := ids[i]
		_, record, found := storage.LookupRecordByID(e.Org.Objects[objectName].Records, id)
		if !found || record.System.IsDeleted {
			return nil
		}
		record = record.Clone()
		if record.Fields == nil {
			record.Fields = make(map[string]storage.Value)
		}
		if record.ExplicitNulls == nil {
			record.ExplicitNulls = make(map[string]bool)
		}
		f := e.newFlowStepFrame(rule.Name, &record, definition, path.Steps, rule.TextTemplates, rule.Variables)
		if len(ids) > 1 && e.FlowDML != nil {
			f.targetSaves = &saves
			if yield != nil {
				f.pause = func() bool {
					version, running := e.activeFlowAPIVersion, creates.frame
					creates.frame = nil
					resume := yield(struct{}{})
					e.activeFlowAPIVersion, creates.frame = version, running
					return resume
				}
			}
		}
		changed, err := e.applyFlowStepsWithFrame(rule.Name, objectName, &record, definition, path.Steps, f)
		if err != nil {
			return err
		}
		if changed {
			changedRows = append(changedRows, record)
		}
		return nil
	}
	flush := func() error {
		pending := saves
		saves = flowSaveCohort{}
		if err := pending.save(e); err != nil {
			return err
		}
		if e.flowBatch == creates {
			e.saveFlowCreateRounds()
		}
		return nil
	}
	makes := false
	visitFlowRuleCreates(rule, func(storage.FlowRecordCreate) { makes = !e.EarlierRefusalsOnly })
	if len(ids) > 1 && e.FlowDML != nil && (makes || flowNeedsRounds(rule)) {
		if !e.EarlierRefusalsOnly {
			outer := e.flowBatch
			e.flowBatch = creates
			defer func() { e.flowBatch = outer }()
		}
		if err := runFlowRounds(len(ids), run, flush); err != nil {
			return err
		}
	} else {
		for i := range ids {
			if err := run(i, nil); err != nil {
				return err
			}
		}
		if err := flush(); err != nil {
			return err
		}
	}
	if len(changedRows) > 0 {
		if _, err := e.saveFlowUpdates(changedRows, false); err != nil {
			return err
		}
	}
	e.Org.IDSequences = maxSequences(e.Org.IDSequences, e.IDs.Sequences)
	return nil
}
