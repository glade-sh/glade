package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// flowCustomPermission resolves the captured direct-assignment grant states.
// Missing related metadata and uncaptured assignment states stay unsupported.
func (e *Engine) flowCustomPermission(name string) (bool, bool) {
	if e == nil || e.Org == nil || strings.TrimSpace(name) == "" {
		return false, false
	}
	if e.UserHasCustomPermission != nil && e.UserHasCustomPermission(name) {
		return true, true
	}
	userID := e.systemUserID()
	held := e.userGrants(userID)
	unknown := held.Groups != 0
	for _, source := range held.Sources {
		if source.Grouped {
			continue
		}
		stored, set, found := storage.LookupRecordByID(e.Org.Objects["PermissionSet"].Records, storage.ID(source.ID))
		if !found {
			unknown = true
			continue
		}
		grants := false
		for _, field := range []string{"Permissions", "PermissionSets", "CustomPermissions"} {
			if value, exists := set.GetField(field); exists && value.Kind != storage.ValueNull {
				if !flowPermissionValueWellFormed(value) {
					unknown = true
				} else if flowPermissionValueMatches(value, name) {
					grants = true
				}
			}
		}
		for _, access := range e.Org.Objects["SetupEntityAccess"].Records {
			if access.System.IsDeleted {
				continue
			}
			parent := idFromStorageValue(access.Fields["ParentId"])
			if parent == "" {
				unknown = true
				continue
			}
			if !storage.IDsEqual(parent, stored) {
				continue
			}
			entity := idFromStorageValue(access.Fields["SetupEntityId"])
			if entity == "" {
				unknown = true
				continue
			}
			_, permission, found := storage.LookupRecordByID(e.Org.Objects["CustomPermission"].Records, entity)
			if !found {
				prefix := storage.StandardKeyPrefix("CustomPermission")
				if prefix == "" || strings.HasPrefix(string(entity), prefix) {
					unknown = true
				}
				continue
			}
			if permission.System.IsDeleted {
				continue
			}
			permissionName, exists := permission.GetField("DeveloperName")
			if !exists || permissionName.Kind != storage.ValueString || strings.TrimSpace(permissionName.String) == "" {
				unknown = true
				continue
			}
			if flowPermissionValueMatches(permissionName, name) {
				grants = true
			}
		}
		if grants && !source.Uncaptured {
			return true, true
		}
		unknown = unknown || grants
	}
	return false, !unknown
}

func flowPermissionValueMatches(value storage.Value, name string) bool {
	if value.Kind == storage.ValueString {
		return strings.EqualFold(strings.TrimSpace(value.String), strings.TrimSpace(name))
	}
	if value.Kind == storage.ValueList {
		for _, item := range value.List {
			if flowPermissionValueMatches(item, name) {
				return true
			}
		}
	}
	return false
}

func flowPermissionValueWellFormed(value storage.Value) bool {
	if value.Kind == storage.ValueString {
		return strings.TrimSpace(value.String) != ""
	}
	if value.Kind == storage.ValueList {
		for _, item := range value.List {
			if !flowPermissionValueWellFormed(item) {
				return false
			}
		}
		return true
	}
	return false
}
