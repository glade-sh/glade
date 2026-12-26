package vm

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// controlledDetailAccess is the sharing half of UserRecordAccess for a record
// of a custom object whose sharing is controlled by its parent. Such a record
// has no owner and no shares: the user reads it when every master is readable,
// and edits and deletes it when every master is editable, or only readable for
// a relationship that requires read access to the master alone. A master that
// is itself such a detail follows its own masters. The object permissions of
// the masters do not count (user_record_access_detail/org.tsv, APIs 50.0,
// 62.0, 67.0 and 68.0). ok is false for any other object and for a master
// without a native row.
func (vm *VM) controlledDetailAccess(objectName string, record storage.Record, userID string) (read, write, ok bool) {
	return vm.controlledDetailAccessAt(objectName, record, userID, 0)
}

func (vm *VM) controlledDetailAccessAt(objectName string, record storage.Record, userID string, depth int) (read, write, ok bool) {
	// Salesforce allows a detail three levels below its first master.
	if depth > 3 || userID == "" || !vm.customObject(objectName) || !vm.recordsHaveNoOwner(objectName) {
		return false, false, false
	}
	canonical, _ := vm.resolveObjectName(objectName)
	// A query can project the master field out of its result.
	if stored, found := vm.findOrgRecord(canonical, record.ID); found {
		record = stored
	}
	read, write = true, true
	for name, field := range vm.Org.Objects[canonical].Definition.Fields {
		if !field.MasterDetail {
			continue
		}
		if field.Type != storage.FieldReference || len(field.ReferenceTo) != 1 {
			return false, false, false
		}
		master, found := vm.resolveObjectName(field.ReferenceTo[0])
		if !found || !vm.customObject(master) && master != "Account" && !(master == "Contact" && vm.externalReaderOf(master, userID).covered) {
			return false, false, false
		}
		key, found := record.GetField(name)
		if !found {
			return false, false, false
		}
		_, parent, found := storage.LookupRecordByID(vm.Org.Objects[master].Records, storage.ID(storageValueIDText(key)))
		if !found || parent.System.IsDeleted {
			return false, false, false
		}
		masterRead, masterWrite, found := vm.masterAccess(master, parent, userID, depth+1)
		if !found {
			return false, false, false
		}
		read = read && masterRead
		write = write && (masterWrite || field.WriteRequiresMasterRead && masterRead)
		ok = true
	}
	return read && ok, write && ok, ok
}

// masterAccess is the record access of the user to one master. Visibility is
// decided first and nothing else grants it: a master the user cannot see gives
// neither access nor a level to its details, whatever the internal sharing
// model says (portal_detail_access/declared/org.tsv XeCcATest xeWPdE). A pass answers each master once.
func (vm *VM) masterAccess(master string, parent storage.Record, userID string, depth int) (read, write, ok bool) {
	key := masterAccessKey{recordAccessActor{userID, vm.permAssignAll}, master, parent.ID}
	if pass := vm.recordAccess; pass != nil {
		if known, found := pass.masters[key]; found {
			return known.read, known.write, known.ok
		}
		defer func() { pass.masters[key] = masterAccessAnswer{read, write, ok} }()
	}
	if vm.recordsHaveNoOwner(master) {
		// A master that is itself a detail follows its own masters. When their
		// access is not known, neither is that of the details below.
		if read, write, ok = vm.controlledDetailAccessAt(master, parent, userID, depth); !ok {
			return false, false, false
		}
		read = read || vm.userModeUnrestrictedObject(master, userID)
		return read, read && (write || vm.currentUserWritesEveryRecord(master)), true
	}
	if read, write, ok = vm.externalRecordAccess(master, parent, userID); ok {
		return read, write, true
	}
	if _, external, known := vm.externalUserSharingModel(master); external || !known {
		return false, false, false
	}
	if parent.System.OwnerID == "" && !vm.userModeUnrestrictedObject(master, userID) {
		// Salesforce always has an owner here; who reads the details of a
		// private master without one is not known.
		return false, false, false
	}
	read = vm.userModeRecordVisible(master, parent, userID)
	write = vm.currentUserCanWriteRecord(master, parent, userID, "update")
	write = write || vm.currentUserAboveCustomOwner(master, parent, userID) ||
		master == "Account" && vm.accountShareAccessLevel(parent.ID, userID, "AccountAccessLevel", true) == "Edit"
	if !read || !write {
		level, known := vm.furtherGrant(master, parent, userID)
		read, write = read || level >= recordRead, write || level >= recordEdit
		if !known && !(read && write) {
			return false, false, false
		}
	}
	return read, read && write, true
}

// externalUserSharingModel is the sharing model that an external user meets on
// an object (portal_detail_access and external_sharing, APIs 50.0, 62.0, 67.0
// and 68.0): for Customer Community, Customer Community Plus and Partner
// Community users the external model, and for a guest user always Private.
// external is false for an internal user, known is false for an external user
// without a native row.
func (vm *VM) externalUserSharingModel(canonical string) (model string, external, known bool) {
	switch strings.ToLower(vm.currentUserInfoField("UserType", "")) {
	case "cspliteportal", "powercustomersuccess", "powerpartner":
		return vm.externalSharingModel(canonical), true, true
	case "guest":
		return "Private", true, true
	case "customersuccess", "selfservice":
		return "", false, false
	}
	return "", false, true
}

// externalSharingModel is the external organization-wide default of an object.
// Salesforce sets Private when the object declares none, for custom and
// standard objects, at every metadata version and whatever the internal model
// is. An org that turns external sharing models off keeps the internal model of
// its standard objects (external_sharing/org.tsv XfModelsTest, shapes N and F).
func (vm *VM) externalSharingModel(canonical string) string {
	definition := vm.Org.Objects[canonical].Definition
	if model := strings.TrimSpace(definition.ExternalSharingModel); model != "" {
		return model
	}
	if !hasSuffixFold(canonical, "__c") && (vm.Org.Metadata.ExternalSharingModelOff || slices.Contains(vm.Org.Features, project.ExternalSharingModelOffFeature)) {
		return vm.objectSharingModel(canonical)
	}
	return "Private"
}

// guestWithoutOwnerShare reports a guest user on an object that is public
// read/write inside and outside. Such an object has no share table, so the
// guest user has no owner share either and does not see even the records he
// owns (portal_detail_access/declared/org.tsv XeGuATest xeWW, xeWWdE, xeWWdR).
func (vm *VM) guestWithoutOwnerShare(canonical string) bool {
	return strings.EqualFold(vm.currentUserInfoField("UserType", ""), "Guest") &&
		strings.EqualFold(vm.objectSharingModel(canonical), "ReadWrite") && strings.EqualFold(vm.externalSharingModel(canonical), "ReadWrite")
}

func (vm *VM) currentUserWritesEveryRecord(objectName string) bool {
	return vm.currentUserBypassesRecordSharingForWrite() || vm.currentUserObjectRecordGrant(objectName, "PermissionsModifyAllRecords")
}

// currentUserAboveCustomOwner reports a user whose role is above the role of
// the record's owner, on a custom object that grants access that way.
func (vm *VM) currentUserAboveCustomOwner(objectName string, record storage.Record, userID string) bool {
	canonical, ok := vm.resolveObjectName(objectName)
	return ok && record.System.OwnerID != "" && vm.Org.Objects[canonical].Definition.Metadata["gladeHierarchyAccess"] == "true" &&
		vm.currentUserCanSeeUserThroughRoleHierarchy(record.System.OwnerID, userID)
}

// systemModeDetailAccess gives a relationship projection in system mode the
// record rights of a controlled detail without the object permissions of the
// user, the way the projection reads other shared records there.
func (vm *VM) systemModeDetailAccess(objectName string, record storage.Record, mode string, access storage.Record) {
	if !strings.EqualFold(mode, "SYSTEM_MODE") || !access.Fields["HasReadAccess"].Boolean {
		return
	}
	if _, write, ok := vm.controlledDetailAccess(objectName, record, vm.currentUserInfoField("Id", "005-local-user")); ok && write {
		access.Fields["HasEditAccess"] = storage.BooleanValue(true)
		access.Fields["HasDeleteAccess"] = storage.BooleanValue(true)
		access.Fields["MaxAccessLevel"] = storage.StringValue("Delete")
	}
}
