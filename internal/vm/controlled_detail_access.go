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
	if stored, found := vm.sharingRecord(canonical, record.ID); found {
		record = stored
	}
	return vm.detailMasterAccess(canonical, record, userID, depth)
}

func (vm *VM) detailMasterAccess(canonical string, record storage.Record, userID string, depth int) (read, write, ok bool) {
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
		parent, found := vm.sharingRecord(master, storage.ID(storageValueIDText(key)))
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
	return vm.recordRights(master, parent, userID, recordAccessRequest{edit: true, depth: depth})
}

// lookupParentHidden reports a parent that the user is known not to read. It is
// the answer of masterAccess, without the right to edit that a lookup does not
// need. What a query shows of a parent is parentHidden.
func (vm *VM) lookupParentHidden(object string, parent storage.Record, userID string) bool {
	key := masterAccessKey{recordAccessActor{userID, vm.permAssignAll}, object, parent.ID}
	pass := vm.recordAccess
	if pass != nil {
		if hidden, found := pass.hiddenParents[key]; found {
			return hidden
		}
	}
	read, _, known := vm.recordRights(object, parent, userID, recordAccessRequest{edit: true, lookup: true})
	hidden := known && !read
	if pass != nil {
		if pass.hiddenParents == nil {
			pass.hiddenParents = make(map[masterAccessKey]bool)
		}
		pass.hiddenParents[key] = hidden
	}
	return hidden
}

type recordAccessRequest struct {
	// A query needs only read access. A reference may need both rights.
	update         bool // DML only needs the edit decision.
	access         bool // UserRecordAccess ignores query-only restrictions.
	edit           bool
	lookup         bool // Stops once the row is readable. The other answers are then open.
	depth          int
	allowFileLinks bool
	links          *contentDocumentLinkLookup
}

// recordRights decides record sharing, independent of object and field grants.
// A grant that we cannot evaluate leaves known false, so a reference check
// cannot turn an unknown answer into a new refusal.
func (vm *VM) recordRights(object string, row storage.Record, userID string, request recordAccessRequest) (read, edit, known bool) {
	var all bool
	if request.update {
		edit = vm.recordWritePolicy(object, row, userID, "update")
	} else {
		if hasSuffixFold(object, "__share") && vm.shareTableFollowsParent() {
			if name, parent, ok := vm.generatedShareParentRecord(object, row); ok {
				return vm.masterAccess(name, parent, userID, request.depth+1)
			}
		}
		if vm.guestUserReadsOnlySelf(object) {
			return storage.IDsEqual(row.ID, storage.ID(userID)), false, true
		}
		if canonical, ok := vm.resolveObjectName(object); ok {
			object = canonical
			if reader := vm.externalReaderOf(object, userID); reader.covered {
				level, known := vm.externalLevel(reader, object, row, userID)
				read = level >= recordRead && (request.edit || request.access || !vm.externalQueryHides(object, row, userID))
				if known {
					return read, level >= recordEdit, true
				}
				return read || reader.all >= recordRead || vm.declaredModelHasPublicRead(object, vm.Org.Objects[object].Definition) || vm.earlierRecordVisible(object, row, userID), false, false
			}
		}
		if !request.edit && vm.publicLeadReadOutsidePartnerPolicy(object, row, userID) {
			return true, false, true
		}
		all = vm.userModeUnrestrictedObject(object, userID)
		if all && !request.edit {
			return true, false, true
		}
		if vm.recordsHaveNoOwner(object) {
			if read, edit, known = vm.controlledDetailAccessAt(object, row, userID, request.depth); known {
				read = read || all
				return read, read && (edit || vm.currentUserWritesEveryRecord(object)), true
			}
			// Missing or unsupported relationships retain the existing read policy.
			if !all {
				if allowed, applies := vm.junctionParentsReadable(object, row, userID); applies {
					return allowed, false, false
				}
			}
			return all || vm.userModeRestrictedRecordVisible(object, row, userID, request.allowFileLinks, request.links), false, false
		}
		read = all || vm.userModeRestrictedRecordVisible(object, row, userID, request.allowFileLinks, request.links)
		if read && request.lookup {
			return true, false, false
		}
	}
	if request.update && !edit || !request.update && (!read || request.edit) {
		level := vm.internalGrant(object, row, userID, request.update)
		read, edit = read || level >= recordRead, edit || level >= recordEdit
	}
	if request.update {
		return read, edit, true
	}
	if !request.edit {
		return read, false, true
	}
	if _, external, supported := vm.externalUserSharingModel(object); external || !supported || row.System.OwnerID == "" && !all {
		return read, false, false
	}
	edit = edit || vm.recordWritePolicy(object, row, userID, "update") ||
		vm.currentUserAboveCustomOwner(object, row, userID) ||
		object == "Account" && vm.accountShareAccessLevel(row.ID, userID, "AccountAccessLevel", true) == "Edit"
	if !read || !edit {
		level, followed := vm.furtherGrant(object, row, userID)
		read, edit = read || level >= recordRead, edit || level >= recordEdit
		if !followed && !(read && edit) {
			return read, false, false
		}
	}
	return read, read && edit, true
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
