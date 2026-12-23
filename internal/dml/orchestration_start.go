package dml

import "github.com/glade-sh/glade/internal/storage"

// Objects one native background orchestration start writes (rule O2 in
// docs/api68/api68-query-proj-orchestration.md).
const (
	FlowOrchestrationInstanceObject      = "FlowOrchestrationInstance"
	FlowOrchestrationStageInstanceObject = "FlowOrchestrationStageInstance"
	FlowOrchestrationStepInstanceObject  = "FlowOrchestrationStepInstance"
)

// OrchestrationStartRow is one row RecordOrchestrationStart wrote. NewObject
// reports that the write added the object to the org.
type OrchestrationStartRow struct {
	Object    string
	ID        storage.ID
	NewObject bool
}

// OrchestrationLinks selects the relationship fields a start writes from
// its own instance and stage IDs.
type OrchestrationLinks struct {
	StepInstance  bool // FlowOrchestrationStepInstance.OrchestrationInstanceId
	StepStage     bool // FlowOrchestrationStepInstance.StageInstanceId
	StageInstance bool // FlowOrchestrationStageInstance.OrchestrationInstanceId
}

// RecordOrchestrationStart writes the instance, then the stage, then the
// step, so each child can carry the IDs links selects.
func (e *Engine) RecordOrchestrationStart(objects []string, links OrchestrationLinks) ([]OrchestrationStartRow, error) {
	if e == nil || e.Org == nil {
		return nil, nil
	}
	rows := make([]OrchestrationStartRow, 0, len(objects))
	var instanceID, stageID storage.ID
	for _, name := range objects {
		_, existed := e.Org.Objects[name]
		if !existed {
			storage.EnsureStandardObject(e.Org, name)
		}
		storage.EnsureMutableObjectRecords(e.Org, name)
		object := e.Org.Objects[name]
		if object.Records == nil {
			object.SetRecords(make(map[storage.ID]storage.Record))
		}
		// Each start builds a new engine, so skip ids earlier starts hold.
		id, err := e.IDs.NextUnoccupied(name, object.Records)
		if err != nil {
			return rows, err
		}
		if e.IsolationJournal != nil {
			e.IsolationJournal.RecordInsert(name, id)
		}
		fields := make(map[string]storage.Value)
		switch name {
		case FlowOrchestrationInstanceObject:
			instanceID = id
		case FlowOrchestrationStageInstanceObject:
			stageID = id
			if links.StageInstance && instanceID != "" {
				fields["OrchestrationInstanceId"] = storage.IDValue(instanceID)
			}
		case FlowOrchestrationStepInstanceObject:
			if links.StepInstance && instanceID != "" {
				fields["OrchestrationInstanceId"] = storage.IDValue(instanceID)
			}
			if links.StepStage && stageID != "" {
				fields["StageInstanceId"] = storage.IDValue(stageID)
			}
		}
		object.PutRecord(id, storage.Record{ID: id, Object: name, Fields: fields})
		e.Org.Objects[name] = object
		rows = append(rows, OrchestrationStartRow{Object: name, ID: id, NewObject: !existed})
	}
	return rows, nil
}

// DropOrchestrationStartRows removes rows RecordOrchestrationStart wrote,
// then each object one of those writes added once it holds no record.
func DropOrchestrationStartRows(org *storage.OrgState, rows []OrchestrationStartRow) {
	if org == nil {
		return
	}
	added := make(map[string]bool)
	for _, row := range rows {
		added[row.Object] = added[row.Object] || row.NewObject
		if _, ok := org.Objects[row.Object]; !ok {
			continue
		}
		storage.EnsureMutableObjectRecords(org, row.Object)
		object := org.Objects[row.Object]
		object.DeleteRecord(row.ID)
		org.Objects[row.Object] = object
	}
	for name, isNew := range added {
		if object, ok := org.Objects[name]; ok && isNew && len(object.Records) == 0 {
			storage.DeleteObject(org, name)
		}
	}
}
