package dml

import (
	"fmt"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// setupCascades names the rows that go with a setup row. The local definitions do not
// call these a cascade: a profile can be the parent of a right, and a user of a member.
// The share rows of a group stay.
//
// NATIVE deleted_setup_rows/org.tsv del_PermissionSet_children istest 49.0, 50.0, 67.0
// NATIVE deleted_setup_children/org.tsv grp, queue_empty, role_empty, psg_free, ps_member istest 49.0, 50.0, 67.0
var setupCascades = map[string][]deleteRelation{
	"PermissionSet": {
		{childObject: "FieldPermissions", field: "ParentId"}, {childObject: "ObjectPermissions", field: "ParentId"},
		{childObject: "SetupEntityAccess", field: "ParentId"}, {childObject: "PermissionSetTabSetting", field: "ParentId"},
		{childObject: "PermissionSetGroupComponent", field: "PermissionSetId"},
	},
	"PermissionSetGroup": {
		{childObject: "PermissionSetGroupComponent", field: "PermissionSetGroupId"}, {childObject: "PermissionSet", field: "PermissionSetGroupId"},
	},
	"Group": {
		{childObject: "GroupMember", field: "GroupId"}, {childObject: "GroupMember", field: "UserOrGroupId"}, {childObject: "QueueSobject", field: "QueueId"},
	},
	"UserRole": {{childObject: "Group", field: "RelatedId"}},
}

// missingSetupRowDeleteError refuses the delete of a row that storage.KeepsNoDeletedRow
// names and that is not there, or no longer.
//
// NATIVE deleted_setup_rows/org.tsv del_* second delete, istest 49.0, 50.0, 67.0
func missingSetupRowDeleteError(objectName string) error {
	switch objectName {
	case "PermissionSet":
		return dmlErrorf("INSUFFICIENT_ACCESS_OR_READONLY", nil, "insufficient access rights on object id")
	case "QueueSobject":
		return dmlErrorf("INVALID_CROSS_REFERENCE_KEY", nil, "id does not exist")
	}
	return dmlErrorf("INVALID_CROSS_REFERENCE_KEY", nil, "invalid cross reference id")
}

// validateSetupRowUnused refuses the delete of a permission set, a permission set group, a
// queue or a role that is in use. Each captured row has one user, record or role in the
// way. Of several, a permission set and its group name the first, a queue and a role all.
//
// NATIVE deleted_setup_rows/org.tsv del_PermissionSet_children_assigned istest 49.0, 50.0, 67.0
// NATIVE deleted_setup_children/org.tsv psg_assigned, ps_member_assigned, queue_case, role_child, role_user istest 49.0, 50.0, 67.0
func (e *Engine) validateSetupRowUnused(objectName string, id storage.ID) error {
	const dependency = "Cannot complete this operation. "
	switch objectName {
	case "PermissionSet":
		if users := e.assignedUsers("PermissionSetId", id); len(users) != 0 {
			return dmlErrorf("DEPENDENCY_EXISTS", nil, dependency+"This permission set is assigned to one or more users. "+
				"You can only delete permission sets that aren't assigned to users. : %s ", users[0])
		}
		components := e.Org.Objects["PermissionSetGroupComponent"].Records
		for _, component := range e.indexReferences(deleteRelation{childObject: "PermissionSetGroupComponent", field: "PermissionSetId"}, false)[storage.ID(storage.ID18(string(id)))] {
			group := idFromStorageValue(components[component].Fields["PermissionSetGroupId"])
			if len(e.assignedUsers("PermissionSetGroupId", group)) == 0 {
				continue
			}
			return dmlErrorf("DEPENDENCY_EXISTS", nil, dependency+"The permission set is included in one or more permission set groups that are assigned to users. "+
				"You can only delete permission sets that aren't assigned to users. : %s ", e.setupRowText("PermissionSetGroup", group, "DeveloperName"))
		}
	case "PermissionSetGroup":
		if users := e.assignedUsers("PermissionSetGroupId", id); len(users) != 0 {
			return dmlErrorf("DEPENDENCY_EXISTS", nil, dependency+"To delete this Permission Set Group, you need to remove the assigned user first. : %s ", users[0])
		}
	case "Group":
		if owned := e.recordsOfQueue(id); owned != "" {
			return dmlErrorf("DELETE_FAILED", nil, "Your attempt to delete the queue could not be completed because it is used by the following areas:: %s", owned)
		}
	case "UserRole":
		used := e.setupRowLines("Role", deleteRelation{childObject: "UserRole", field: "ParentRoleId"}, id, "Name") +
			e.setupRowLines("User", deleteRelation{childObject: "User", field: "UserRoleId"}, id, "LastName")
		if used != "" {
			return dmlErrorf("DELETE_FAILED", nil, "Your attempt to delete the role %s could not be completed because users are currently assigned to that role "+
				"or at least one role reports to that role.: %s", e.setupRowText("UserRole", id, "Name"), used)
		}
	}
	return nil
}

// assignedUsers lists the last names of the users with an assignment of the permission set
// or group, in the order of the assignments.
func (e *Engine) assignedUsers(field string, id storage.ID) []string {
	relation := deleteRelation{childObject: "PermissionSetAssignment", field: field}
	var names []string
	for _, assignment := range e.indexReferences(relation, false)[storage.ID(storage.ID18(string(id)))] {
		row := e.Org.Objects[relation.childObject].Records[assignment]
		names = append(names, e.setupRowText("User", idFromStorageValue(row.Fields["AssigneeId"]), "LastName"))
	}
	return names
}

// recordsOfQueue lists the records that the queue owns, of the objects it is for.
func (e *Engine) recordsOfQueue(queue storage.ID) string {
	var lines strings.Builder
	var objects []string
	for _, row := range e.Org.Objects["QueueSobject"].Records {
		if !row.System.IsDeleted && storage.IDsEqual(idFromStorageValue(row.Fields["QueueId"]), queue) {
			value, _ := row.GetField("SobjectType")
			objects = append(objects, value.String)
		}
	}
	slices.Sort(objects)
	for _, name := range slices.Compact(objects) {
		object, ok := storage.ResolveObjectName(*e.Org, name)
		if !ok {
			continue
		}
		state := e.Org.Objects[object]
		var owned []storage.ID
		for id, record := range state.Records {
			if !record.System.IsDeleted && storage.IDsEqual(record.System.OwnerID, queue) {
				owned = append(owned, id)
			}
		}
		slices.Sort(owned)
		for _, id := range owned {
			fmt.Fprintf(&lines, "%s: %s\n", state.Definition.Label, e.setupRowText(object, id, storage.NameFieldName(state.Definition)))
		}
	}
	return lines.String()
}

func (e *Engine) setupRowLines(kind string, relation deleteRelation, parent storage.ID, field string) string {
	var lines strings.Builder
	for _, id := range e.indexReferences(relation, false)[storage.ID(storage.ID18(string(parent)))] {
		fmt.Fprintf(&lines, "%s: %s\n", kind, e.setupRowText(relation.childObject, id, field))
	}
	return lines.String()
}

func (e *Engine) setupRowText(object string, id storage.ID, field string) string {
	_, row, _ := storage.LookupRecordByID(e.Org.Objects[object].Records, id)
	value, _ := row.GetField(field)
	return value.String
}
