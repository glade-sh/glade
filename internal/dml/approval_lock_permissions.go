package dml

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// canEditLockedRecord resolves the effective admin and object grants for
// all callers, including the VM runAs context.
func (e *Engine) canEditLockedRecord(objectName string) bool {
	if e.Org == nil {
		return false
	}
	uid := e.systemUserID()
	_, user, ok := storage.LookupRecordByID(e.Org.Objects["User"].Records, uid)
	if !ok {
		return storage.IDsEqual(uid, storage.DefaultUserID)
	}
	if user.System.IsDeleted {
		return false
	}
	// User rows carry no Modify All Data field; only the profile and permission
	// sets below are captured grants.
	profileID := approvalPermissionID(user, "ProfileId")
	_, profile, ok := storage.LookupRecordByID(e.Org.Objects["Profile"].Records, profileID)
	if ok && profile.System.IsDeleted {
		return false
	}
	if ok && approvalPermissionTrue(profile, "PermissionsModifyAllData") {
		return true
	}
	parents := []storage.ID{profileID}
	for _, ps := range e.Org.Objects["PermissionSet"].Records {
		if !ps.System.IsDeleted && approvalPermissionTrue(ps, "IsOwnedByProfile") && storage.IDsEqual(approvalPermissionID(ps, "ProfileId"), profileID) {
			parents = append(parents, ps.ID)
		}
	}
	for _, source := range e.userGrants(uid).Sources {
		if source.GivesUserPermission(e.Org, "PermissionsModifyAllData") {
			return true
		}
		// NATIVE approval_grant_activity: a mute takes away from its group only.
		if e.approvalObjectModifyAll(storage.ID(source.ID), objectName) && !slices.ContainsFunc(source.Mutes, func(mute string) bool {
			return e.approvalObjectModifyAll(storage.ID(mute), objectName)
		}) {
			return true
		}
	}
	for _, parent := range parents {
		if parent == "" {
			continue
		}
		if !storage.IDsEqual(parent, profileID) {
			_, ps, exists := storage.LookupRecordByID(e.Org.Objects["PermissionSet"].Records, parent)
			if !exists || ps.System.IsDeleted {
				continue
			}
			if approvalPermissionTrue(ps, "PermissionsModifyAllData") {
				return true
			}
		}
		if e.approvalObjectModifyAll(parent, objectName) {
			return true
		}
	}
	return false
}

func (e *Engine) approvalObjectModifyAll(parent storage.ID, objectName string) bool {
	for _, grant := range e.Org.Objects["ObjectPermissions"].Records {
		object, _ := grant.GetField("SObjectType")
		if !grant.System.IsDeleted && strings.EqualFold(object.String, objectName) && storage.IDsEqual(approvalPermissionID(grant, "ParentId"), parent) && approvalPermissionTrue(grant, "PermissionsModifyAllRecords") {
			// No capture shows a deployed profile open a locked record.
			stock := storage.ObjectPermissionViewOf(e.Org, grant).Earlier
			return stock == nil || stock["PermissionsModifyAllRecords"].Boolean
		}
	}
	return false
}

func approvalPermissionTrue(record storage.Record, name string) bool {
	value, ok := record.GetField(name)
	return ok && value.Kind == storage.ValueBoolean && value.Boolean
}
func approvalPermissionID(record storage.Record, name string) storage.ID {
	value, ok := record.GetField(name)
	if !ok {
		return ""
	}
	if value.Kind == storage.ValueID {
		return value.ID
	}
	return storage.ID(value.String)
}

func lockedRecordError() error {
	return dmlErrorf("ENTITY_IS_LOCKED", nil, "This record is locked. If you need to edit it, contact your admin.")
}
