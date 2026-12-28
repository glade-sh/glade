package vm

import (
	"slices"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// Find type changes in the same walk that checks for new permissions.
func dmlInputTypes(records []storage.Record) (permissions, mixed bool) {
	for i := range records {
		name := records[i].Object
		if i > 0 {
			if name == records[i-1].Object {
				continue
			}
			mixed = mixed || !strings.EqualFold(strings.TrimSpace(name), strings.TrimSpace(records[0].Object))
		}
		permissions = permissions || strings.EqualFold(name, "FieldPermissions") ||
			strings.EqualFold(name, "ObjectPermissions") || strings.EqualFold(name, "PermissionSet")
	}
	return permissions, mixed
}

// In a mixed delete keep a shared cascade context for linked inputs.
func (vm *VM) linkedDeleteInputs(records []storage.Record) bool {
	ids := make(map[storage.ID]string, len(records))
	for _, row := range records {
		key := storage.IDIdentityKey(row.ID)
		if ids[key] != "" {
			return true
		}
		ids[key] = row.Object
	}
	for _, row := range records {
		if vm.hasDeletedAncestor(row.Object, row.ID, row.Object, ids, 0) {
			return true
		}
	}
	return false
}

// hasDeletedAncestor looks up the stored parents of a row: a direct one in the
// list, or a master further up, whose delete cascades to the row
// (TestSummaryRepairs deletedGrandparent). Only mixed lists ask.
func (vm *VM) hasDeletedAncestor(objectName string, rowID storage.ID, from string, ids map[storage.ID]string, depth int) bool {
	object := vm.Org.Objects[objectName]
	_, stored, found := storage.LookupRecordByID(object.Records, rowID)
	if !found {
		return false
	}
	for _, rel := range object.Definition.Relations {
		id := storageIDFromValue(stored.Fields[rel.Field])
		if id == "" {
			continue
		}
		if parent := ids[storage.IDIdentityKey(id)]; parent != "" && parent != from {
			return true
		}
		// A master-detail chain has at most three steps.
		if depth >= 3 || !object.Definition.Fields[rel.Field].MasterDetail {
			continue
		}
		for _, parent := range rel.ParentObjects {
			if name, ok := vm.resolveObjectName(parent); ok && vm.hasDeletedAncestor(name, id, from, ids, depth+1) {
				return true
			}
		}
	}
	return false
}

// The async ledger already owns local deliveries. The test bus also holds
// accepted events in memory. On atomic failure discard new after-commit
// deliveries only. The queue can have drained and refilled between runs.
func (vm *VM) finishSaveRuns(point *dml.SaveAttempt, runs *dml.SaveRuns, replay int64) {
	if point.Open() {
		point.Keep()
		return
	}
	if runs == nil || vm.testContext == nil || replay == vm.eventBusReplaySequence {
		return
	}
	vm.testContext.PlatformEvents = slices.DeleteFunc(vm.testContext.PlatformEvents, func(row storage.Record) bool {
		n, err := strconv.ParseInt(row.Fields["ReplayId"].String, 10, 64)
		return err == nil && n > replay && strings.EqualFold(vm.Org.Objects[row.Object].Definition.Metadata["publishBehavior"], "PublishAfterCommit")
	})
}
