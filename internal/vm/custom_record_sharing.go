package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// The captured grant covers an owner below the reader in the role tree on an
// explicitly enabled private custom object. Unknown org settings fail closed.
func (vm *VM) currentUserHasHierarchyOwnerRead(objectName string, record storage.Record, userID string) bool {
	if vm == nil || vm.Org == nil || record.System.OwnerID == "" || userID == "" {
		return false
	}
	canonical, ok := vm.resolveObjectName(objectName)
	if !ok || !hasSuffixFold(canonical, "__c") {
		return false
	}
	definition := vm.Org.Objects[canonical].Definition
	if !strings.EqualFold(definition.SharingModel, "Private") || definition.Metadata["gladeHierarchyAccess"] != "true" || storage.IsCustomSettingDefinition(definition) || storage.IsCustomMetadataDefinition(definition) {
		return false
	}
	return vm.currentUserCanSeeUserThroughRoleHierarchy(record.System.OwnerID, userID)
}

// The native owner-rule rows cover Read rules between direct members of
// public groups. Resolve the current memberships rather than trusting a share
// row, which can lag behind membership changes in the local DML model.
func (vm *VM) currentUserHasOwnerRuleRead(objectName string, record storage.Record, userID string) bool {
	if vm == nil || vm.Org == nil || record.System.OwnerID == "" || userID == "" {
		return false
	}
	canonical, ok := vm.resolveObjectName(objectName)
	if !ok || !hasSuffixFold(canonical, "__c") {
		return false
	}
	definition := vm.Org.Objects[canonical].Definition
	if !strings.EqualFold(definition.SharingModel, "Private") || storage.IsCustomSettingDefinition(definition) || storage.IsCustomMetadataDefinition(definition) {
		return false
	}
	for _, rule := range definition.OwnerSharingRules {
		if !strings.EqualFold(rule.AccessLevel, "Read") {
			continue
		}
		source, target := vm.publicGroupNamed(rule.SourceGroup), vm.publicGroupNamed(rule.TargetGroup)
		if source == "" || target == "" {
			continue
		}
		if vm.userIsDirectGroupMember(source, record.System.OwnerID) && vm.userIsDirectGroupMember(target, storage.ID(userID)) {
			return true
		}
	}
	return false
}

// Custom share objects associate ParentId with a direct UserOrGroupId grant.
// Only the documented Read/Edit levels and direct-user recipients are handled
// here; group expansion and deletion authority remain separate.
func (vm *VM) currentUserHasDirectCustomShare(objectName string, recordID storage.ID, userID string, edit bool) bool {
	grant := vm.directCustomShare(objectName, recordID, userID)
	return grant.read && (!edit || grant.edit)
}

func (vm *VM) directCustomShare(objectName string, recordID storage.ID, userID string) customShareGrant {
	if vm == nil || vm.Org == nil || recordID == "" || userID == "" {
		return customShareGrant{}
	}
	canonical, ok := vm.resolveObjectName(objectName)
	if !ok || !hasSuffixFold(canonical, "__c") || storage.IsCustomSettingDefinition(vm.Org.Objects[canonical].Definition) {
		return customShareGrant{}
	}
	name, ok := storage.ResolveObjectName(*vm.Org, canonical[:len(canonical)-3]+"__Share")
	if !ok {
		return customShareGrant{}
	}
	shares := vm.Org.Objects[name]
	if vm.recordAccess != nil {
		return vm.recordAccess.customShares(name, shares)[customShareKey{storedRecordIDKey(recordID), storedRecordIDKey(storage.ID(userID))}]
	}
	var grant customShareGrant
	for _, share := range shares.Records {
		parent, recipient, access, ok := customShareRow(share)
		if ok && storage.IDsEqual(parent, recordID) && storage.IDsEqual(recipient, storage.ID(userID)) {
			grant.include(share, access)
			if grant.manualEdit {
				break
			}
		}
	}
	return grant
}

// A criteria rule grants Read to its target group through a Rule row on the
// object's share table, written when a transaction commits. Read the committed
// row, not the rule: a record that matches but has not committed has no row and
// no access, the same as natively inside its own transaction. Case is the one
// captured object. The reader holds the grant as a direct user or a direct
// member of the group.
func (vm *VM) currentUserHasCriteriaRuleRead(objectName string, record storage.Record, userID string) bool {
	if vm == nil || vm.Org == nil || record.ID == "" || userID == "" {
		return false
	}
	if canonical, ok := vm.resolveObjectName(objectName); !ok || canonical != "Case" {
		return false
	}
	user := storage.ID(userID)
	if lookup := vm.caseSharesForPass(); lookup != nil {
		for _, target := range lookup.ruleTargets[storedRecordIDKey(record.ID)] {
			if storage.IDsEqual(target, user) || vm.userIsDirectGroupMember(target, user) {
				return true
			}
		}
		return false
	}
	for _, share := range vm.Org.Objects["CaseShare"].Records {
		parent, target, ok := caseCriteriaShareRecipient(share)
		if ok && storage.IDsEqual(parent, record.ID) &&
			(storage.IDsEqual(target, user) || vm.userIsDirectGroupMember(target, user)) {
			return true
		}
	}
	return false
}

func caseCriteriaShareRecipient(share storage.Record) (storage.ID, storage.ID, bool) {
	if share.System.IsDeleted {
		return "", "", false
	}
	cause, _ := share.GetField("RowCause")
	if cause.String != "Rule" {
		return "", "", false
	}
	access, _ := share.GetField("CaseAccessLevel")
	if !strings.EqualFold(access.String, "Read") && !strings.EqualFold(access.String, "Edit") && !strings.EqualFold(access.String, "All") {
		return "", "", false
	}
	parent, _ := share.GetField("CaseId")
	recipient, _ := share.GetField("UserOrGroupId")
	return storageIDFromValue(parent), storageIDFromValue(recipient), true
}

func (vm *VM) userIsDirectGroupMember(group, user storage.ID) bool {
	_, found := vm.groupMembers().direct[storedRecordIDKey(group)][storedRecordIDKey(user)]
	return found
}
