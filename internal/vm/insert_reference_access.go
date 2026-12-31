package vm

import (
	"maps"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// A platform event trigger runs as Automated Process. No capture covers its
// access to a parent that someone else owns, and automated_process_user_mode
// has userModeInsert=ok from 65.0 on, so its saves skip the parent checks that
// v0.5.4 did not make. Its junction checks are those of v0.5.4.
func (vm *VM) actingAsAutomatedProcess() bool {
	return strings.EqualFold(vm.currentUserInfoField("UserType", ""), "AutomatedProcess")
}

// Details follow their masters. Shares and supported lookups need a
// visible parent. Leave missing references to DML validation.
// NATIVE job_sharing/org.tsv:296-323 and portal_detail_access/granted/org.tsv.
func (vm *VM) insertReferenceDenied(record storage.Record, userID string, userMode bool) bool {
	// Before 50.0 only the junction check of 0.5.4 is made.
	if userID == "" || record.ID != "" || vm.actingAsAutomatedProcess() || !vm.newRefusals() {
		if userMode {
			allowed, applies := vm.junctionParentsReadable(record.Object, record, userID)
			return applies && !allowed
		}
		return false
	}
	if object, parent, ok := vm.generatedShareParentRecord(record.Object, record); ok {
		read, _, known := vm.masterAccess(object, parent, userID, 0)
		return known && !read
	}
	if _, write, known := vm.controlledDetailAccess(record.Object, record, userID); known {
		if !write {
			return true
		}
	} else if userMode {
		// Keep existing junction errors for missing parents.
		if allowed, applies := vm.junctionParentsReadable(record.Object, record, userID); applies && !allowed {
			return true
		}
	}
	return vm.lookupReferenceDenied(record, storage.Record{}, userID)
}

// A partial update retains omitted masters. Check only new lookup values.
// The second result means junction sharing decides edit access itself.
func (vm *VM) updateReferenceAccess(stored, changes storage.Record, userID string) (bool, bool) {
	if !vm.newRefusals() {
		return vm.earlierJunctionUpdate(stored, changes, userID)
	}
	if vm.lookupReferenceDenied(changes, stored, userID) {
		return false, false
	}
	return vm.updateMasterAccess(stored, changes, userID)
}

// earlierJunctionUpdate is the check of Glade 0.5.4 for an update in user mode:
// a junction needs its stored and its new masters to be readable.
func (vm *VM) earlierJunctionUpdate(stored, changes storage.Record, userID string) (bool, bool) {
	allowed, applies := vm.junctionParentsReadable(changes.Object, stored, userID)
	if !applies {
		return true, false
	}
	if allowed {
		proposed := stored
		proposed.ID = "" // Evaluate the supplied new parents, not a stored projection.
		proposed.Fields = make(map[string]storage.Value, len(stored.Fields)+len(changes.Fields))
		maps.Copy(proposed.Fields, stored.Fields)
		maps.Copy(proposed.Fields, changes.Fields)
		allowed, _ = vm.junctionParentsReadable(changes.Object, proposed, userID)
	}
	return allowed, true
}

// updateMasterAccess is the master part of updateReferenceAccess.
func (vm *VM) updateMasterAccess(stored, changes storage.Record, userID string) (bool, bool) {
	object := changes.Object
	if !vm.recordsHaveNoOwner(object) || !vm.customObject(object) {
		return true, false
	}
	definition := vm.Org.Objects[object].Definition
	proposed := stored
	proposed.ID = "" // Evaluate the supplied new parents, not a stored projection.
	proposed.Fields = maps.Clone(stored.Fields)
	if proposed.Fields == nil {
		proposed.Fields = make(map[string]storage.Value)
	}
	for key, value := range changes.Fields {
		if name, ok := storage.ResolveFieldName(definition, vm.Org.Namespace, key); ok {
			proposed.Fields[name] = value
		}
	}
	for key, clear := range changes.ExplicitNulls {
		if name, ok := storage.ResolveFieldName(definition, vm.Org.Namespace, key); ok && clear {
			delete(proposed.Fields, name)
		}
	}
	if current, applies := vm.junctionMasterAccess(object, stored, userID); applies {
		next, _ := vm.junctionMasterAccess(object, proposed, userID)
		return current && next, true
	}
	if vm.actingAsAutomatedProcess() {
		return true, false
	}
	_, write, known := vm.detailMasterAccess(object, proposed, userID, 0)
	return !known || write, false
}

// NATIVE changed_references/org.tsv:2-9 and guest_reference_insert/org.tsv:44-71,130-157.
// An update needs access to a new lookup target. Keeping the old ID or
// clearing the relationship needs no access to the old parent.
func (vm *VM) lookupReferenceDenied(record, previous storage.Record, userID string) bool {
	if userID == "" || !vm.newRefusals() || vm.actingAsAutomatedProcess() {
		return false
	}
	definition := vm.Org.Objects[record.Object].Definition
	for name, value := range record.Fields {
		// Null, a number, a date or a Boolean names no parent.
		id := storage.ID(storageValueIDText(value))
		if id == "" {
			continue
		}
		key, field, ok := storage.ResolveFieldDefinition(definition, vm.Org.Namespace, name)
		if !ok || field.MasterDetail || field.Type != storage.FieldReference || len(field.ReferenceTo) != 1 {
			continue
		}
		// No capture covers a create through a required lookup; v0.5.4
		// accepted it. An update is refused (user_lookup_update req_hid).
		if field.Required && previous.ID == "" {
			continue
		}
		if previous.ID != "" {
			old, _ := previous.GetField(key)
			if storage.IDsEqual(id, storage.ID(storageValueIDText(old))) {
				continue
			}
		}
		object, ok := vm.resolveObjectName(field.ReferenceTo[0])
		if !ok || storage.IsCustomSettingDefinition(vm.Org.Objects[object].Definition) {
			continue
		}
		if !vm.customObject(object) {
			if object != "Account" || field.Required {
				continue
			}
			if _, external, _ := vm.externalUserSharingModel(object); !external {
				continue
			}
		}
		parent, found := vm.sharingRecord(object, id)
		if !found || parent.System.IsDeleted {
			continue
		}
		if vm.lookupParentHidden(object, parent, userID) && vm.checkLookupVisibility(field.Required) {
			vm.hiddenReference = hiddenReference{field: key, object: object, id: parent.ID}
			return true
		}
	}
	return false
}

// NATIVE guest_reference_insert/org.tsv:44-71,130-157. Only optional
// lookups were measured for external users. A local guest can exist
// without a Site or even a guest profile.
func (vm *VM) checkLookupVisibility(required bool) bool {
	switch strings.ToLower(vm.currentUserInfoField("UserType", "")) {
	case "guest":
		return !required && vm.currentProfileHasUserType(vm.currentUserInfoField("ProfileId", ""), "Guest")
	case "cspliteportal":
		return !required
	case "powercustomersuccess", "powerpartner", "customersuccess", "selfservice":
		return false
	}
	return true
}

// Edit access to a Case does not grant sharing authority.
func (vm *VM) manualCaseShareCreateDenied(record storage.Record, userID string) bool {
	if !strings.EqualFold(record.Object, "CaseShare") {
		return false
	}
	cause, _ := record.GetField("RowCause")
	if cause.String != "" && !strings.EqualFold(cause.String, "Manual") {
		return false
	}
	caseID, _ := record.GetField("CaseId")
	parent, found := vm.findOrgRecord("Case", storage.ID(storageValueIDText(caseID)))
	owned := parent.System.OwnerID != "" && storage.IDsEqual(parent.System.OwnerID, storage.ID(userID))
	return found && !parent.System.IsDeleted && !owned && !vm.currentUserBypassesRecordSharingForWrite() &&
		!vm.currentUserObjectRecordGrant("Case", "PermissionsModifyAllRecords") &&
		!vm.currentUserCanSeeUserThroughRoleHierarchy(parent.System.OwnerID, userID)
}
