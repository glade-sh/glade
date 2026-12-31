package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

func (e *Engine) applyPermissionSetAssignmentDefaults(objectName string, record *storage.Record) {
	if objectName != "PermissionSetAssignment" || e.Org == nil || record == nil {
		return
	}
	groupID := idFromStorageValue(record.Fields["PermissionSetGroupId"])
	if groupID == "" && idFromStorageValue(record.Fields["PermissionSetId"]) != "" {
		state := record.Clone()
		delete(state.Fields, "IsActive")
		if active, known := storage.PermissionAssignmentState(state, e.Now); known {
			record.Fields["IsActive"] = storage.BooleanValue(active)
		}
	}
	if groupID == "" || idFromStorageValue(record.Fields["PermissionSetId"]) != "" {
		return
	}
	for _, permissionSet := range e.Org.Objects["PermissionSet"].Records {
		if !permissionSet.System.IsDeleted && strings.EqualFold(permissionSet.Fields["Type"].String, "Group") &&
			storage.IDsEqual(idFromStorageValue(permissionSet.Fields["PermissionSetGroupId"]), groupID) {
			record.Fields["PermissionSetId"] = storage.IDValue(permissionSet.ID)
			return
		}
	}
}

func (e *Engine) afterInsertPermissionSetGroup(group storage.Record) error {
	// Captured creation covers unmanaged groups; keep other setup contexts unchanged.
	if !e.localPermissionSetGroup(group) {
		return nil
	}
	name, _ := group.GetField("DeveloperName")
	label, _ := group.GetField("MasterLabel")
	storage.EnsureStandardObject(e.Org, "PermissionSet")
	for _, record := range e.Org.Objects["PermissionSet"].Records {
		if !record.System.IsDeleted && storage.IDsEqual(idFromStorageValue(record.Fields["PermissionSetGroupId"]), group.ID) {
			return nil
		}
	}
	_, err := e.insertPlatformRecord(storage.Record{
		Object: "PermissionSet",
		Fields: map[string]storage.Value{
			"Name":                 name,
			"Label":                label,
			"Type":                 storage.StringValue("Group"),
			"PermissionSetGroupId": storage.IDValue(group.ID),
			"IsCustom":             storage.BooleanValue(true),
			"IsOwnedByProfile":     storage.BooleanValue(false),
		},
	})
	if err == nil {
		e.setPermissionSetGroupStatus(group.ID, "Updated")
	}
	return err
}

func (e *Engine) markPermissionSetGroupComponentChanged(component storage.Record) {
	id := idFromStorageValue(component.Fields["PermissionSetGroupId"])
	_, group, found := storage.LookupRecordByID(e.Org.Objects["PermissionSetGroup"].Records, id)
	if !found || group.Fields["Status"].String != "Updated" && group.Fields["Status"].String != "Outdated" {
		return
	}
	e.setPermissionSetGroupStatus(id, "Outdated")
}

// RecalculatePermissionSetGroups advances the stored status of ordinary local
// groups. Effective permissions are resolved from their components
// (storage.UserGrantsAt).
// The callback charges the native implicit update before any record changes.
func (e *Engine) RecalculatePermissionSetGroups(ids []storage.ID, beforeUpdate func(int) error) error {
	pending := make([]storage.ID, 0, len(ids))
	seen := make(map[storage.ID]bool, len(ids))
	for _, id := range ids {
		storedID, group, found := storage.LookupRecordByID(e.Org.Objects["PermissionSetGroup"].Records, id)
		status := group.Fields["Status"].String
		if !found || seen[storedID] || !e.localPermissionSetGroup(group) || status != "Updated" && status != "Outdated" {
			// Preserve the existing no-op for unobserved argument/state shapes.
			return nil
		}
		seen[storedID] = true
		if status == "Outdated" {
			pending = append(pending, storedID)
		}
	}
	if len(pending) == 0 {
		return nil
	}
	if beforeUpdate != nil {
		if err := beforeUpdate(len(pending)); err != nil {
			return err
		}
	}
	for _, id := range pending {
		e.projectCapturedGroupUserPermissions(id)
		e.releaseRemovedGroupMembers(id)
		e.setPermissionSetGroupStatus(id, "Updated")
	}
	return nil
}

// releaseRemovedGroupMembers ends the grants of the members that were taken out
// of the group since its last calculation (storage.UserGrantsAt).
//
// NATIVE muted_and_expired_grants/grants-org.tsv allCut, allCutCalc istest 50.0, 62.0
func (e *Engine) releaseRemovedGroupMembers(groupID storage.ID) {
	removed := func(record storage.Record) bool {
		return record.System.IsDeleted && storage.IDsEqual(idFromStorageValue(record.Fields["PermissionSetGroupId"]), groupID) &&
			idFromStorageValue(record.Fields["PermissionSetId"]) != ""
	}
	const object = "PermissionSetGroupComponent"
	var ids []storage.ID
	for id, record := range e.Org.Objects[object].Records {
		if removed(record) {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return
	}
	state := e.Org.Objects[object]
	if mutable, _ := storage.EnsureMutableObjectRecords(e.Org, object); mutable != nil {
		state = *mutable
	}
	for _, id := range ids {
		record := state.Records[id]
		if e.IsolationJournal != nil {
			e.IsolationJournal.RecordUpdate(object, id, record)
		}
		record = record.Clone()
		delete(record.Fields, "PermissionSetId")
		state.PutRecord(id, record)
	}
	e.Org.Objects[object] = state
}

// projectCapturedGroupUserPermissions projects the user-permission fields
// observed in psg_recalculation_union and adjacent captures. Leave groups with a muting component
// or an unavailable member unchanged until those shapes have native rows.
func (e *Engine) projectCapturedGroupUserPermissions(groupID storage.ID) {
	sets := e.Org.Objects["PermissionSet"]
	var aggregateID storage.ID
	var aggregate storage.Record
	for id, record := range sets.Records {
		if !record.System.IsDeleted && strings.EqualFold(record.Fields["Type"].String, "Group") &&
			storage.IDsEqual(idFromStorageValue(record.Fields["PermissionSetGroupId"]), groupID) {
			aggregateID, aggregate = id, record
			break
		}
	}
	if aggregateID == "" {
		return
	}
	fields := []string{"PermissionsApiEnabled", "PermissionsRunReports", "PermissionsViewSetup", "PermissionsExportReport", "PermissionsViewRoles"}
	values := make(map[string]bool, len(fields))
	for _, component := range e.Org.Objects["PermissionSetGroupComponent"].Records {
		if component.System.IsDeleted || !storage.IDsEqual(idFromStorageValue(component.Fields["PermissionSetGroupId"]), groupID) {
			continue
		}
		memberID := idFromStorageValue(component.Fields["PermissionSetId"])
		if _, mute, found := storage.LookupRecordByID(e.Org.Objects["MutingPermissionSet"].Records, memberID); found && !mute.System.IsDeleted {
			return
		}
		_, member, found := storage.LookupRecordByID(sets.Records, memberID)
		if !found || member.System.IsDeleted {
			return
		}
		for _, field := range fields {
			values[field] = values[field] || member.Fields[field].Boolean
		}
	}
	changed := false
	for _, field := range fields {
		if aggregate.Fields[field].Boolean != values[field] {
			changed = true
		}
	}
	if !changed {
		return
	}
	if mutable, _ := storage.EnsureMutableObjectRecords(e.Org, "PermissionSet"); mutable != nil {
		sets = *mutable
	}
	if e.IsolationJournal != nil {
		e.IsolationJournal.RecordUpdate("PermissionSet", aggregateID, aggregate)
	}
	aggregate = aggregate.Clone()
	if aggregate.Fields == nil {
		aggregate.Fields = make(map[string]storage.Value)
	}
	for _, field := range fields {
		aggregate.Fields[field] = storage.BooleanValue(values[field])
	}
	sets.PutRecord(aggregateID, aggregate)
	e.Org.Objects["PermissionSet"] = sets
}

func (e *Engine) localPermissionSetGroup(group storage.Record) bool {
	if e.Org == nil || strings.TrimSpace(e.Org.Namespace) != "" || group.System.IsDeleted {
		return false
	}
	prefix, _ := group.GetField("NamespacePrefix")
	name, named := group.GetField("DeveloperName")
	label, labeled := group.GetField("MasterLabel")
	return strings.TrimSpace(prefix.String) == "" && named && labeled && name.Kind == storage.ValueString && label.Kind == storage.ValueString && strings.TrimSpace(name.String) != "" && strings.TrimSpace(label.String) != ""
}

func (e *Engine) setPermissionSetGroupStatus(id storage.ID, status string) {
	object := e.Org.Objects["PermissionSetGroup"]
	storedID, record, found := storage.LookupRecordByID(object.Records, id)
	if !found || !e.localPermissionSetGroup(record) || record.Fields["Status"].String == status {
		return
	}
	if mutable, _ := storage.EnsureMutableObjectRecords(e.Org, "PermissionSetGroup"); mutable != nil {
		object = *mutable
	}
	if e.IsolationJournal != nil {
		e.IsolationJournal.RecordUpdate("PermissionSetGroup", storedID, record)
	}
	record = record.Clone()
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	record.Fields["Status"] = storage.StringValue(status)
	object.PutRecord(storedID, record)
	e.Org.Objects["PermissionSetGroup"] = object
}

// validatePermissionSetAssignmentInsert applies the checks that org capture
// permset_assignment_invalid_id observes before an assignment is stored.
func (e *Engine) validatePermissionSetAssignmentInsert(objectName string, record storage.Record) error {
	if objectName != "PermissionSetAssignment" || e.Org == nil {
		return nil
	}
	assigneeID := idFromStorageValue(record.Fields["AssigneeId"])
	setID := idFromStorageValue(record.Fields["PermissionSetId"])
	groupID := idFromStorageValue(record.Fields["PermissionSetGroupId"])
	if assigneeID == "" {
		return dmlErrorf("INVALID_CROSS_REFERENCE_KEY", nil, "Invalid assignee ID: {0}.")
	}
	if setID == "" && groupID == "" {
		return dmlErrorf("INVALID_CROSS_REFERENCE_KEY", nil, "We can't save this assignment because there's no permission set ID or permission set group ID.")
	}
	if _, user, found := storage.LookupRecordByID(e.Org.Objects["User"].Records, assigneeID); !found || user.System.IsDeleted {
		return dmlErrorf("INVALID_CROSS_REFERENCE_KEY", nil, "invalid user id")
	}
	if setID == "" {
		return e.validatePermissionSetAssignmentUnique(record)
	}
	if _, set, found := storage.LookupRecordByID(e.Org.Objects["PermissionSet"].Records, setID); found && !set.System.IsDeleted {
		// NATIVE permission_set_assignment_duplicate/org.tsv profileSet 50.0-68.0
		if set.Fields["IsOwnedByProfile"].Boolean {
			return dmlErrorf("INVALID_CROSS_REFERENCE_KEY", nil, "You can't assign or unassign this permission set because it's associated with a profile.")
		}
		return e.validatePermissionSetAssignmentUnique(record)
	}
	prefix := storage.StandardKeyPrefix("PermissionSet")
	if prefix == "" {
		prefix = "0PS"
	}
	if strings.HasPrefix(string(setID), prefix) {
		return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", nil, "Permission set doesn't exist")
	}
	return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"PermissionSetId"}, "Permission Set ID: id value of incorrect type: %s", storage.ID18(string(setID)))
}

// permissionSetAssignmentTarget identifies what an assignment grants. A group
// assignment is stored against the group's aggregate permission set.
func (e *Engine) permissionSetAssignmentTarget(record storage.Record) (target storage.ID, group bool) {
	groupID := idFromStorageValue(record.Fields["PermissionSetGroupId"])
	if groupID == "" {
		return idFromStorageValue(record.Fields["PermissionSetId"]), false
	}
	return groupID, true
}

func permissionSetAssignmentKey(assignee, target storage.ID) string {
	return storage.ID18(string(assignee)) + "/" + storage.ID18(string(target))
}

// beginPermissionSetAssignmentBatch counts the assignments one statement
// inserts, because equal rows of a statement all fail.
func (e *Engine) beginPermissionSetAssignmentBatch(records []storage.Record) func() {
	previous := e.assignmentBatch
	e.assignmentBatch = nil
	if len(records) > 1 {
		for _, record := range records {
			if record.ID != "" || !strings.EqualFold(record.Object, "PermissionSetAssignment") {
				continue
			}
			target, _ := e.permissionSetAssignmentTarget(record)
			assignee := idFromStorageValue(record.Fields["AssigneeId"])
			if assignee == "" || target == "" {
				continue
			}
			if e.assignmentBatch == nil {
				e.assignmentBatch = make(map[string]int)
			}
			e.assignmentBatch[permissionSetAssignmentKey(assignee, target)]++
		}
	}
	return func() { e.assignmentBatch = previous }
}

// A user holds a permission set or a permission set group once. Every row of a
// statement that repeats a stored or a sibling assignment fails.
// NATIVE permission_set_assignment_duplicate/org.tsv 50.0-68.0
func (e *Engine) validatePermissionSetAssignmentUnique(record storage.Record) error {
	assignee := idFromStorageValue(record.Fields["AssigneeId"])
	target, group := e.permissionSetAssignmentTarget(record)
	duplicate := e.assignmentBatch[permissionSetAssignmentKey(assignee, target)] > 1
	field := "PermissionSetId"
	if group {
		field = "PermissionSetGroupId"
	}
	if !duplicate {
		for _, stored := range e.Org.Objects["PermissionSetAssignment"].Records {
			if !stored.System.IsDeleted && storage.IDsEqual(idFromStorageValue(stored.Fields["AssigneeId"]), assignee) &&
				storage.IDsEqual(idFromStorageValue(stored.Fields[field]), target) &&
				(group || idFromStorageValue(stored.Fields["PermissionSetGroupId"]) == "") {
				duplicate = true
				break
			}
		}
	}
	if !duplicate {
		return nil
	}
	if group {
		defaulted := record.Clone()
		e.applyPermissionSetAssignmentDefaults("PermissionSetAssignment", &defaulted)
		if set := idFromStorageValue(defaulted.Fields["PermissionSetId"]); set != "" {
			target = set
		}
	}
	return dmlErrorf("DUPLICATE_VALUE", []string{"AssigneeId", "PermissionSetId"},
		"Duplicate PermissionSetAssignment.  Assignee: %.15s; Permission Set: %.15s", string(assignee), string(target))
}
