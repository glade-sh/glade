package vm

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE restricted_user_routes/org.tsv and more.tsv. Activity edit
// permissions are user permissions, independent of object permission rows.
var activityEditPermission = map[string]string{"task": "PermissionsEditTask", "event": "PermissionsEditEvent"}

func (a *DataAccess) activityWrite(object string) bool {
	flag := activityEditPermission[strings.ToLower(object)]
	if flag == "" || !a.deployed {
		return true
	}
	m := a.machine
	if m.recordHasAnyBooleanPermission("Profile", a.profileID, flag) || m.recordHasAnyBooleanPermission("PermissionSet", a.profileSet, flag) {
		return true
	}
	for _, source := range m.assignedPermissionSources(a.userID, true) {
		if m.recordHasAnyBooleanPermission("PermissionSet", source.ID, flag) && !slices.ContainsFunc(source.Mutes, func(id string) bool { return m.recordHasAnyBooleanPermission("PermissionSet", id, flag) }) {
			return true
		}
	}
	return m.allDataGrantsObject(m.executionUser, a.profileSet, object, "isUpdateable")
}

func (a *DataAccess) standardFieldAllowed(object, field, method string) bool {
	m := a.machine
	needsGrant := false
	if a.deployed {
		if !storage.PermissionableStandardObject(object) && activityEditPermission[strings.ToLower(object)] == "" {
			return true
		}
		def, f, found := m.sObjectFieldDefinition(object, field)
		if !found {
			return true
		}
		if f.CompoundFieldName != "" {
			if parent, ok := def.Fields[f.CompoundFieldName]; ok {
				field = f.CompoundFieldName
				f = parent
			}
		}
		// Object access from a set does not grant optional fields. Components
		// of a compound field use the grant of the parent.
		needsGrant = !f.Required && storage.FieldFlagValue(f.Permissionable, true)
	} else {
		needsGrant = storage.ProfileFieldNeedsGrant(a.profile, object, field, method != "isAccessible")
	}
	if !needsGrant {
		return true
	}
	if method == "isCreateable" {
		method = "isUpdateable"
	}
	return m.explicitFieldGrant(m.executionUser, a.profileID, object, field, method, true)
}
