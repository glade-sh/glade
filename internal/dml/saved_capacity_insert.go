package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

const (
	workCapacityUsage     = "WorkCapacityUsage"
	workCapacityTerritory = "ServiceTerritoryId"
	// Salesforce truncates the captured message after "Enab"; the remainder
	// is not native evidence.
	workCapacityDisabledMessage = "Your changes can't be saved because the Work Capacity feature is disabled. Enable Work Capacity in Setup."
)

// workCapacityCapturedRows is the row count of every native statement.
const workCapacityCapturedRows = 3

// workCapacityDisabledBatch reports the captured statement composition, in
// an org without Work Capacity: three WorkCapacityUsage rows, the first
// with an explicit null ServiceTerritoryId and each later row referencing a
// live record of the field's reference target. Other row counts, orders and
// omitted-versus-null mixes have no native row and keep the ordinary insert
// path.
func (e *Engine) workCapacityDisabledBatch(records []storage.Record) bool {
	if e.Options.SavedInsertAPI == "" || len(records) != workCapacityCapturedRows || e.Org.HasFeature("WorkCapacity") {
		return false
	}
	for index, record := range records {
		if !strings.EqualFold(record.Object, workCapacityUsage) {
			return false
		}
		if index == 0 {
			if !record.HasExplicitNull(workCapacityTerritory) {
				return false
			}
			continue
		}
		value, _ := record.GetField(workCapacityTerritory)
		id := idFromStorageValue(value)
		if id == "" || !e.liveReferenceTarget(record.Object, workCapacityTerritory, id) {
			return false
		}
	}
	return true
}

// liveReferenceTarget reports whether id names an undeleted record of one of
// the field's declared reference targets.
func (e *Engine) liveReferenceTarget(objectName, fieldName string, id storage.ID) bool {
	return LiveReferenceTarget(e.Org, objectName, fieldName, id)
}

// LiveReferenceTarget reports whether the value of an insert row's lookup
// names an undeleted record of one of the field's declared reference targets.
func LiveReferenceTarget(org *storage.OrgState, objectName, fieldName string, id storage.ID) bool {
	if org == nil || id == "" {
		return false
	}
	object, ok := storage.ResolveObjectName(*org, objectName)
	if !ok {
		return false
	}
	definition := org.Objects[object].Definition
	name, ok := storage.ResolveFieldName(definition, org.Namespace, fieldName)
	if !ok {
		return false
	}
	for _, target := range definition.Fields[name].ReferenceTo {
		resolved, ok := storage.ResolveObjectName(*org, target)
		if !ok {
			continue
		}
		if _, parent, found := storage.LookupRecordByID(org.Objects[resolved].Records, id); found && !parent.System.IsDeleted {
			return true
		}
	}
	return false
}

func (e *Engine) validateSavedWorkCapacityInsert(record storage.Record) error {
	if materializedDMLObject(record.Object) != workCapacityUsage ||
		(!record.HasExplicitNull(workCapacityTerritory) && missingInsertField(record, workCapacityTerritory)) {
		return nil
	}
	if _, measured := storage.SavedDeveloperFieldDetail(record.Object, workCapacityTerritory, e.Options.SavedInsertAPI); measured {
		return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", nil, workCapacityDisabledMessage)
	}
	return nil
}
