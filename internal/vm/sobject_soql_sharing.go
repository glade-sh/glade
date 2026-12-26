package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

func (vm *VM) currentUserCanSeeSharedRecord(objectName string, record storage.Record, userID string) bool {
	if strings.EqualFold(objectName, "User") || strings.EqualFold(record.Object, "User") {
		return storage.IDsEqual(record.ID, storage.ID(userID))
	}
	if strings.EqualFold(objectName, "PermissionSetAssignment") || strings.EqualFold(record.Object, "PermissionSetAssignment") {
		return vm.permissionSetAssignmentVisibleToUser(record, userID)
	}
	if strings.EqualFold(objectName, "CaseShare") {
		// The grantee can read the manual share even when the SOQL
		// projection omits UserOrGroupId.
		share, found := vm.findOrgRecord("CaseShare", record.ID)
		if !found {
			return false
		}
		recipient, _, manual := caseManualShareRecipient(share)
		return manual && recipient.userID == storedRecordIDKey(storage.ID(userID))
	}
	if strings.EqualFold(objectName, "Account") || strings.EqualFold(record.Object, "Account") {
		return storage.IDsEqual(record.ID, storage.ID(vm.currentUserContactAccountID())) ||
			vm.accountShareAccessLevel(record.ID, userID, "AccountAccessLevel", false) != ""
	}
	return vm.currentUserHasPartnerLeadManualRead(objectName, record, userID) || vm.currentUserHasContactShareGrant(objectName, record, userID, false) || vm.currentUserHasHierarchyOwnerRead(objectName, record, userID) ||
		vm.currentUserHasOwnerRuleRead(objectName, record, userID) ||
		vm.currentUserHasCriteriaRuleRead(objectName, record, userID) ||
		vm.currentUserHasDirectCaseManualShare(objectName, record.ID, userID, false) ||
		vm.currentUserHasDirectCustomShare(objectName, record.ID, userID, false)
}

type caseShareRecipient struct {
	caseID storage.ID
	userID storage.ID
}

type caseShareLookup struct {
	// Presence grants read access. A true entry also grants edit access.
	recipients  map[caseShareRecipient]bool
	ruleTargets map[storage.ID][]storage.ID
}

// beginCaseShareLookup scopes the memo to a read-only record pass. Starting a
// new pass after DML, rollback, or fixture edits always reads live shares.
func (vm *VM) beginCaseShareLookup() func() {
	if vm == nil || vm.Org == nil || vm.caseShares != nil || len(vm.Org.Objects["CaseShare"].Records) == 0 {
		return func() {}
	}
	vm.caseShares = &caseShareLookup{}
	return func() { vm.caseShares = nil }
}

// currentUserHasDirectCaseManualShare checks a live manual share for this user.
// Read and Edit affect record access independently of the user's object and field grants.
func (vm *VM) currentUserHasDirectCaseManualShare(objectName string, recordID storage.ID, userID string, edit bool) bool {
	if vm == nil || vm.Org == nil || !strings.EqualFold(objectName, "Case") || recordID == "" || userID == "" {
		return false
	}
	recipient := caseShareRecipient{storedRecordIDKey(recordID), storedRecordIDKey(storage.ID(userID))}
	shares := vm.Org.Objects["CaseShare"].Records
	lookup := vm.caseSharesForPass()
	if lookup == nil {
		for _, share := range shares {
			if subject, canEdit, ok := caseManualShareRecipient(share); ok && subject == recipient && (!edit || canEdit) {
				return true
			}
		}
		return false
	}
	canEdit, granted := lookup.recipients[recipient]
	return granted && (!edit || canEdit)
}

func (vm *VM) caseSharesForPass() *caseShareLookup {
	lookup := vm.caseShares
	if lookup == nil && vm.permissionChecks != nil {
		lookup = &vm.permissionChecks.caseShares
	}
	if lookup == nil || lookup.recipients != nil {
		return lookup
	}
	lookup.recipients = make(map[caseShareRecipient]bool)
	for _, share := range vm.Org.Objects["CaseShare"].Records {
		if subject, canEdit, ok := caseManualShareRecipient(share); ok {
			lookup.recipients[subject] = canEdit || lookup.recipients[subject]
			continue
		}
		if parent, target, ok := caseCriteriaShareRecipient(share); ok {
			if lookup.ruleTargets == nil {
				lookup.ruleTargets = make(map[storage.ID][]storage.ID)
			}
			key := storedRecordIDKey(parent)
			lookup.ruleTargets[key] = append(lookup.ruleTargets[key], target)
		}
	}
	return lookup
}

func caseManualShareRecipient(share storage.Record) (caseShareRecipient, bool, bool) {
	if share.System.IsDeleted || !storage.IsManualShare(share) {
		return caseShareRecipient{}, false, false
	}
	access, _ := share.GetField("CaseAccessLevel")
	edit := strings.EqualFold(access.String, "Edit")
	if !edit && !strings.EqualFold(access.String, "Read") {
		return caseShareRecipient{}, false, false
	}
	parent, _ := share.GetField("CaseId")
	recipient, _ := share.GetField("UserOrGroupId")
	return caseShareRecipient{
		caseID: storedRecordIDKey(storageIDFromValue(parent)),
		userID: storedRecordIDKey(storageIDFromValue(recipient)),
	}, edit, true
}

func (vm *VM) hasPrivateCaseSharing(objectName string) bool {
	return strings.EqualFold(objectName, "Case") && strings.EqualFold(strings.TrimSpace(vm.objectSharingModel(objectName)), "Private")
}

// currentUserHasPartnerLeadManualRead handles the direct Manual Read share
// observed in partner_lead_manual_read/org.tsv:2-3.
func (vm *VM) currentUserHasPartnerLeadManualRead(objectName string, record storage.Record, userID string) bool {
	if !vm.partnerLeadPrivateExternalDefault(objectName) || !storage.IDsEqual(storage.ID(userID), storage.ID(vm.currentUserID())) {
		return false
	}
	return vm.currentUserHasDirectLeadManualRead(record, userID)
}

func (vm *VM) currentUserHasDirectLeadManualRead(record storage.Record, userID string) bool {
	for _, share := range vm.partnerLeadNonOwnerShares() {
		lead, _ := share.GetField("LeadId")
		target, _ := share.GetField("UserOrGroupId")
		level, _ := share.GetField("LeadAccessLevel")
		cause, _ := share.GetField("RowCause")
		if storage.IDsEqual(storage.ID(storageValueIDText(lead)), record.ID) && storage.IDsEqual(storage.ID(storageValueIDText(target)), storage.ID(userID)) &&
			strings.EqualFold(level.String, "Read") && strings.EqualFold(cause.String, "Manual") {
			return true
		}
	}
	return false
}

// userModeUnrestrictedObject reports whether every record of the object is
// visible to the actor, independent of the record.
func (vm *VM) userModeUnrestrictedObject(objectName, userID string) bool {
	return vm == nil || vm.soqlObjectHasPublicReadSharing(objectName) || vm.currentUserBypassesRecordSharing() || vm.currentUserObjectRecordGrant(objectName, "PermissionsViewAllRecords", "PermissionsModifyAllRecords") || userID == ""
}

// generatedShareParentRecord returns the parent record of a row of a custom
// object's generated share table. A share row is visible to exactly the users
// who can see its parent record: owner rows of the user's own records and every
// row of a record shared to the user show, rows of unseen records do not
// (native rows share_mdt_runas_access and share_table_visibility, API 62.0 and
// 67.0). A row whose parent is gone keeps the ordinary policy.
func (vm *VM) generatedShareParentRecord(objectName string, record storage.Record) (string, storage.Record, bool) {
	if vm == nil || vm.Org == nil || !hasSuffixFold(objectName, "__share") {
		return "", storage.Record{}, false
	}
	canonical, ok := vm.resolveObjectName(objectName)
	if !ok {
		return "", storage.Record{}, false
	}
	definition := vm.Org.Objects[canonical].Definition
	if !storage.IsGeneratedShareObject(definition) {
		return "", storage.Record{}, false
	}
	parentObject := definition.Metadata["parentObject"]
	parentID, ok := record.GetField("ParentId")
	if !ok {
		// A projection that omits ParentId (SELECT Id) still hides the row.
		stored, found := vm.findOrgRecord(canonical, record.ID)
		if !found {
			return "", storage.Record{}, false
		}
		if parentID, ok = stored.GetField("ParentId"); !ok {
			return "", storage.Record{}, false
		}
	}
	parent, found := vm.findOrgRecord(parentObject, storage.ID(storageValueIDText(parentID)))
	if !found || parent.System.IsDeleted {
		return "", storage.Record{}, false
	}
	return parentObject, parent, true
}

// shareTableFollowsParent reports whether share rows take the visibility of
// their parent record. The captured rows cover a runAs user. An event trigger
// runs as the Automated Process user even inside a runAs block, and native
// reads every share row there (share_event_trigger_visibility), so the rule
// does not apply to it.
func (vm *VM) shareTableFollowsParent() bool {
	return vm.testContext != nil && vm.testContext.RunAsDepth > 0 && vm.eventSubscriberTriggerDepth == 0
}

func (vm *VM) userModeRecordVisible(objectName string, record storage.Record, userID string) bool {
	return vm.userModeRecordVisibleWithFileLinks(objectName, record, userID, false, nil)
}

func (vm *VM) userModeRecordVisibleWithFileLinks(objectName string, record storage.Record, userID string, allowRecordFileLinks bool, links *contentDocumentLinkLookup) bool {
	if hasSuffixFold(objectName, "__share") && vm.shareTableFollowsParent() {
		if parentObject, parent, ok := vm.generatedShareParentRecord(objectName, record); ok {
			return vm.userModeRecordVisible(parentObject, parent, userID)
		}
	}
	if vm.guestUserReadsOnlySelf(objectName) {
		return storage.IDsEqual(record.ID, storage.ID(userID))
	}
	if canonical, ok := vm.resolveObjectName(objectName); ok {
		if reader := vm.externalReaderOf(canonical, userID); reader.covered {
			return vm.externalReads(reader, canonical, record, userID)
		}
	}
	if vm.publicLeadReadOutsidePartnerPolicy(objectName, record, userID) || vm.userModeUnrestrictedObject(objectName, userID) {
		return true
	}
	return vm.userModeRestrictedRecordVisible(objectName, record, userID, allowRecordFileLinks, links)
}

// userModeRestrictedRecordVisible applies the record-dependent policy after
// the caller has resolved object-wide sharing for this principal.
func (vm *VM) userModeRestrictedRecordVisible(objectName string, record storage.Record, userID string, allowRecordFileLinks bool, links *contentDocumentLinkLookup) bool {
	if vm.publicLeadReadOutsidePartnerPolicy(objectName, record, userID) {
		return true
	}
	if canonical, ok := vm.resolveObjectName(objectName); ok {
		if reader := vm.externalReaderOf(canonical, userID); reader.covered {
			return vm.externalReads(reader, canonical, record, userID)
		}
	}
	// Queue owners and a reader who created another user's Lead have no
	// captured Partner row. Preserve their prior public-model visibility.
	if vm.partnerLeadPrivateExternalDefault(objectName) && record.System.OwnerID != "" {
		if !storage.IDsEqual(storage.ID(userID), storage.ID(vm.currentUserID())) || !vm.recordCreatedAndOwnedByAdministrator(record) {
			return true
		}
	}
	if allowed, applicable := vm.contentRecordReadPolicy(objectName, record, userID, allowRecordFileLinks, links); applicable {
		return allowed
	}
	// The masters alone decide who reads a detail: the query returns it when
	// UserRecordAccess has Read, and its creator has no right of his own
	// (user_record_access_detail/org.tsv, portal_detail_access/declared/org.tsv "made").
	if read, _, controlled := vm.controlledDetailAccess(objectName, record, userID); controlled {
		return read
	}
	if allowed, applicable := vm.junctionParentsReadable(objectName, record, userID); applicable {
		return allowed
	}
	return vm.earlierRecordVisible(objectName, record, userID)
}

// earlierRecordVisible is the answer for a record that no rule above decides.
func (vm *VM) earlierRecordVisible(objectName string, record storage.Record, userID string) bool {
	return vm.controlledParentHasSupportedReadSharing(objectName, record, userID) || record.System.OwnerID == "" || storage.IDsEqual(record.System.OwnerID, storage.ID(userID)) || vm.currentUserCanSeeSharedRecord(objectName, record, userID) || vm.currentUserCanReadDirectQueueMember(objectName, record, userID) || vm.leadCreatorReadsFromEmptyQueue(objectName, record, userID) ||
		vm.internalGrant(objectName, record, userID) >= recordRead
}

// Public Lead reads do not depend on the Partner policy when the reader
// owns the Lead, its creator differs from its owner, or two live shares
// exclude the captured zero-or-one non-owner share shape.
func (vm *VM) publicLeadReadOutsidePartnerPolicy(objectName string, record storage.Record, userID string) bool {
	if vm == nil || vm.Org == nil || !strings.EqualFold(objectName, "Lead") || record.System.OwnerID == "" {
		return false
	}
	lead := vm.Org.Objects["Lead"].Definition
	if strings.TrimSpace(lead.ExternalSharingModel) != "" {
		return false
	}
	model := strings.TrimSpace(lead.SharingModel)
	if !strings.EqualFold(model, "ReadWrite") && !strings.EqualFold(model, "ReadWriteTransfer") {
		return false
	}
	return !storage.IDsEqual(record.System.OwnerID, record.System.CreatedByID) ||
		storage.IDsEqual(record.System.OwnerID, storage.ID(userID)) || vm.hasMultipleNonOwnerLeadShares()
}

func (vm *VM) recordCreatedAndOwnedByAdministrator(record storage.Record) bool {
	if !strings.HasPrefix(string(record.System.OwnerID), "005") || !storage.IDsEqual(record.System.OwnerID, record.System.CreatedByID) {
		return false
	}
	_, owner, found := storage.LookupRecordByID(vm.Org.Objects["User"].Records, record.System.OwnerID)
	profile, _ := owner.GetField("ProfileId")
	return found && vm.currentProfileName(storageValueIDText(profile)) == "System Administrator"
}

// Captured Private Lead and custom-object rows give a Standard user read
// access to a queue-owned record when that user is a direct queue member.
func (vm *VM) currentUserCanReadDirectQueueMember(objectName string, record storage.Record, userID string) bool {
	if vm == nil || vm.Org == nil || userID == "" || record.System.OwnerID == "" ||
		!storage.IDsEqual(storage.ID(userID), storage.ID(vm.currentUserID())) ||
		!strings.EqualFold(vm.currentUserInfoField("UserType", ""), "Standard") {
		return false
	}
	canonical, ok := vm.resolveObjectName(objectName)
	if !ok || !strings.EqualFold(strings.TrimSpace(vm.Org.Objects[canonical].Definition.SharingModel), "Private") {
		return false
	}
	_, queue, ok := storage.LookupRecordByID(vm.Org.Objects["Group"].Records, record.System.OwnerID)
	if !ok || queue.System.IsDeleted || !strings.EqualFold(queue.Fields["Type"].String, "Queue") {
		return false
	}
	for _, member := range vm.Org.Objects["GroupMember"].Records {
		if member.System.IsDeleted {
			continue
		}
		groupID, groupOK := member.GetField("GroupId")
		memberID, memberOK := member.GetField("UserOrGroupId")
		if groupOK && memberOK && storage.IDsEqual(storage.ID(storageValueIDText(groupID)), queue.ID) &&
			storage.IDsEqual(storage.ID(storageValueIDText(memberID)), storage.ID(userID)) {
			return true
		}
	}
	return false
}

// flow_followups/org.tsv:63,125 observe one read: a Standard User who created
// a Lead still reads it after assignment moves it to an empty queue. That is
// the whole grant. It needs an omitted sharing model, the reading Standard User
// as creator, and an owner that is a Queue without members. No row covers a
// reader who neither owns nor created the Lead, so those reads are unchanged.
func (vm *VM) leadCreatorReadsFromEmptyQueue(objectName string, record storage.Record, userID string) bool {
	if vm == nil || vm.Org == nil || userID == "" || record.System.OwnerID == "" || !storage.IDsEqual(record.System.CreatedByID, storage.ID(userID)) {
		return false
	}
	canonical, ok := vm.resolveObjectName(objectName)
	if !ok || !strings.EqualFold(canonical, "Lead") || strings.TrimSpace(vm.Org.Objects[canonical].Definition.SharingModel) != "" {
		return false
	}
	if !strings.EqualFold(vm.currentUserInfoField("UserType", ""), "Standard") {
		return false
	}
	_, group, ok := storage.LookupRecordByID(vm.Org.Objects["Group"].Records, record.System.OwnerID)
	if !ok || group.System.IsDeleted || !strings.EqualFold(group.Fields["Type"].String, "Queue") {
		return false
	}
	for _, member := range vm.Org.Objects["GroupMember"].Records {
		if member.System.IsDeleted {
			continue
		}
		if memberGroup, ok := member.GetField("GroupId"); ok && storage.IDsEqual(storage.ID(storageValueIDText(memberGroup)), group.ID) {
			return false
		}
	}
	return true
}

// A controlled detail inherits supported read access from its one live master.
// Native controlledDetail rows cover a private custom master shared by a
// direct owner rule or a direct user share; ordinary lookups do not inherit it.
func (vm *VM) controlledParentHasSupportedReadSharing(objectName string, record storage.Record, userID string) bool {
	if vm == nil || vm.Org == nil {
		return false
	}
	canonical, ok := vm.resolveObjectName(objectName)
	if !ok {
		return false
	}
	definition := vm.Org.Objects[canonical].Definition
	model := strings.TrimSpace(definition.SharingModel)
	if model == "" {
		model = standardObjectDefaultSharingModel(canonical)
	}
	if !strings.EqualFold(model, "ControlledByParent") {
		return false
	}
	masterField, parentObject := "", ""
	if strings.EqualFold(canonical, "Contact") {
		masterField, parentObject = "AccountId", "Account"
	} else {
		for name, field := range definition.Fields {
			if !field.MasterDetail {
				continue
			}
			if masterField != "" || field.Type != storage.FieldReference || len(field.ReferenceTo) != 1 {
				return false
			}
			masterField, parentObject = name, field.ReferenceTo[0]
		}
	}
	if masterField == "" {
		return false
	}
	parentObject, ok = vm.resolveObjectName(parentObject)
	if !ok {
		return false
	}
	// SOQL may have projected the master field out of its result. Sharing uses
	// the stored relationship without adding it to the caller's projection.
	if stored, found := vm.findOrgRecord(canonical, record.ID); found {
		record = stored
	}
	foreignKey, ok := record.GetField(masterField)
	if !ok {
		return false
	}
	_, parent, ok := storage.LookupRecordByID(vm.Org.Objects[parentObject].Records, storage.ID(storageValueIDText(foreignKey)))
	if !ok || parent.System.IsDeleted {
		return false
	}
	if vm.declaredModelHasPublicRead(parentObject, vm.Org.Objects[parentObject].Definition) {
		return true
	}
	// portal_sharing_timing_c4: a portal user reads the Contact on its own
	// Account under a Private external Account model.
	if strings.EqualFold(parentObject, "Account") && vm.currentUserIsCapturedPortalUser() && vm.currentUserCanSeeSharedRecord(parentObject, parent, userID) {
		return true
	}
	parentDefinition := vm.Org.Objects[parentObject].Definition
	// A Contact controlled by a private Account inherits a manual Read or Edit
	// share on that Account, including shares through a group or the recipient's
	// role hierarchy (g2p_runas_filtered_query_visibility/org.tsv accountRevokeRows).
	if strings.EqualFold(canonical, "Contact") && strings.EqualFold(parentDefinition.SharingModel, "Private") &&
		strings.EqualFold(vm.currentUserInfoField("UserType", ""), "Standard") {
		return vm.accountShareAccessLevel(parent.ID, userID, "AccountAccessLevel", true) != ""
	}
	if !hasSuffixFold(parentObject, "__c") || !strings.EqualFold(parentDefinition.SharingModel, "Private") || storage.IsCustomSettingDefinition(parentDefinition) || storage.IsCustomMetadataDefinition(parentDefinition) {
		return false
	}
	return userID != "" && (storage.IDsEqual(parent.System.OwnerID, storage.ID(userID)) ||
		vm.currentUserHasHierarchyOwnerRead(parentObject, parent, userID) ||
		vm.currentUserHasOwnerRuleRead(parentObject, parent, userID) ||
		vm.currentUserHasDirectCustomShare(parentObject, parent.ID, userID, false))
}

// junctionParentsReadable is limited to the captured two-private-master
// configuration, where both relationships require master read on writes.
func (vm *VM) junctionParentsReadable(objectName string, record storage.Record, userID string) (bool, bool) {
	if vm == nil || vm.Org == nil {
		return false, false
	}
	canonical, ok := vm.resolveObjectName(objectName)
	if !ok {
		return false, false
	}
	definition := vm.Org.Objects[canonical].Definition
	if !strings.EqualFold(definition.SharingModel, "ControlledByParent") {
		return false, false
	}
	type master struct{ field, object string }
	var masters []master
	for name, field := range definition.Fields {
		if !field.MasterDetail {
			continue
		}
		if !field.WriteRequiresMasterRead || field.Type != storage.FieldReference || len(field.ReferenceTo) != 1 {
			return false, false
		}
		parent, ok := vm.resolveObjectName(field.ReferenceTo[0])
		if !ok {
			return false, false
		}
		parentDef := vm.Org.Objects[parent].Definition
		if !hasSuffixFold(parent, "__c") || !strings.EqualFold(parentDef.SharingModel, "Private") || storage.IsCustomSettingDefinition(parentDef) || storage.IsCustomMetadataDefinition(parentDef) {
			return false, false
		}
		masters = append(masters, master{name, parent})
	}
	if len(masters) != 2 {
		return false, false
	}
	if stored, found := vm.findOrgRecord(canonical, record.ID); found {
		record = stored
	}
	for _, m := range masters {
		foreignKey, ok := record.GetField(m.field)
		if !ok {
			return false, true
		}
		_, parent, ok := storage.LookupRecordByID(vm.Org.Objects[m.object].Records, storage.ID(storageValueIDText(foreignKey)))
		if !ok || parent.System.IsDeleted {
			return false, true
		}
		if vm.userModeUnrestrictedObject(m.object, userID) && userID != "" {
			continue // View All on the master, user_record_access_detail/org.tsv OaParentViewTest oaJunRR
		}
		if userID == "" || !(storage.IDsEqual(parent.System.OwnerID, storage.ID(userID)) || vm.currentUserHasHierarchyOwnerRead(m.object, parent, userID) || vm.currentUserHasOwnerRuleRead(m.object, parent, userID) || vm.currentUserHasDirectCustomShare(m.object, parent.ID, userID, false)) {
			return false, true
		}
	}
	return true, true
}

func (vm *VM) accountShareAccessLevel(accountID storage.ID, userID, accessField string, manualOnly bool) string {
	if vm == nil || vm.Org == nil || accountID == "" || userID == "" {
		return ""
	}
	state, ok := vm.Org.Objects["AccountShare"]
	if !ok {
		return ""
	}
	level := ""
	// A private Contact's separate child grant retains its direct and group
	// recipients. The parent Account grant also reaches the recipient's managers.
	includeHierarchy := !manualOnly || accessField == "AccountAccessLevel"
	for _, share := range state.Records {
		if share.System.IsDeleted {
			continue
		}
		sharedAccount, ok := share.GetField("AccountId")
		if !ok || !storage.IDsEqual(storage.ID(storageValueIDText(sharedAccount)), accountID) {
			continue
		}
		sharedUser, ok := share.GetField("UserOrGroupId")
		if !ok {
			continue
		}
		sharedTarget := storage.ID(storageValueIDText(sharedUser))
		access, hasAccess := share.GetField(accessField)
		if manualOnly && (!storage.IsManualShare(share) || !(strings.EqualFold(access.String, "Read") || strings.EqualFold(access.String, "Edit"))) {
			continue
		}
		if hasAccess && strings.EqualFold(access.String, "None") {
			continue
		}
		if !storage.IDsEqual(sharedTarget, storage.ID(userID)) && !vm.currentUserInSharingGroup(sharedTarget, userID, make(map[storage.ID]bool)) &&
			(!includeHierarchy || !vm.currentUserCanSeeUserThroughRoleHierarchy(sharedTarget, userID)) {
			continue
		}
		if strings.EqualFold(access.String, "Edit") {
			return "Edit"
		}
		level = "Read"
	}
	return level
}

func (vm *VM) currentUserCanSeeAccountShareTarget(targetID storage.ID, userID string) bool {
	if targetID == "" || userID == "" {
		return false
	}
	return vm.currentUserInSharingGroup(targetID, userID, make(map[storage.ID]bool)) ||
		vm.currentUserCanSeeUserThroughRoleHierarchy(targetID, userID)
}

func (vm *VM) currentUserInSharingGroup(groupID storage.ID, userID string, visited map[storage.ID]bool) bool {
	if vm == nil || vm.Org == nil || groupID == "" || visited[groupID] {
		return false
	}
	groups, ok := vm.Org.Objects["Group"]
	if !ok {
		return false
	}
	_, group, ok := storage.LookupRecordByID(groups.Records, groupID)
	if !ok || group.System.IsDeleted {
		return false
	}
	typeValue, ok := group.GetField("Type")
	if ok && strings.EqualFold(typeValue.String, "Role") {
		role, found := group.GetField("RelatedId")
		return found && storage.IDsEqual(storage.ID(storageValueIDText(role)), vm.currentUserRoleID(userID)) && storageValueIDText(role) != ""
	}
	if !ok || !strings.EqualFold(typeValue.String, "Regular") {
		return false
	}
	visited[groupID] = true
	members, ok := vm.Org.Objects["GroupMember"]
	if !ok {
		return false
	}
	for _, member := range members.Records {
		if member.System.IsDeleted {
			continue
		}
		memberGroup, ok := member.GetField("GroupId")
		if !ok || !storage.IDsEqual(storage.ID(storageValueIDText(memberGroup)), groupID) {
			continue
		}
		memberTarget, ok := member.GetField("UserOrGroupId")
		if !ok {
			continue
		}
		targetID := storage.ID(storageValueIDText(memberTarget))
		if storage.IDsEqual(targetID, storage.ID(userID)) || vm.currentUserInSharingGroup(targetID, userID, visited) {
			return true
		}
	}
	return false
}

func (vm *VM) currentUserCanSeeUserThroughRoleHierarchy(sharedUserID storage.ID, currentUserID string) bool {
	if vm == nil || vm.Org == nil || sharedUserID == "" || currentUserID == "" {
		return false
	}
	currentRoleID := vm.currentUserRoleID(currentUserID)
	sharedRoleID := vm.storedUserRoleID(sharedUserID)
	if currentRoleID == "" || sharedRoleID == "" {
		return false
	}
	roles, ok := vm.Org.Objects["UserRole"]
	if !ok {
		return false
	}
	visited := make(map[storage.ID]bool)
	for sharedRoleID != "" && !visited[sharedRoleID] {
		visited[sharedRoleID] = true
		_, role, ok := storage.LookupRecordByID(roles.Records, sharedRoleID)
		if !ok {
			return false
		}
		parent, ok := role.GetField("ParentRoleId")
		if !ok {
			return false
		}
		sharedRoleID = storage.ID(storageValueIDText(parent))
		if storage.IDsEqual(sharedRoleID, currentRoleID) {
			return true
		}
	}
	return false
}

func (vm *VM) currentUserRoleID(userID string) storage.ID {
	if vm == nil {
		return ""
	}
	user := vm.executionUser
	if vm.testContext != nil && vm.testContext.CurrentUser.Kind != "" {
		user = vm.testContext.CurrentUser
	}
	if roleID := stringField(user, "UserRoleId"); roleID != "" {
		return storage.ID(roleID)
	}
	return vm.storedUserRoleID(storage.ID(userID))
}

func (vm *VM) storedUserRoleID(userID storage.ID) storage.ID {
	if vm == nil || vm.Org == nil || userID == "" {
		return ""
	}
	users, ok := vm.Org.Objects["User"]
	if !ok {
		return ""
	}
	_, stored, ok := storage.LookupRecordByID(users.Records, userID)
	if !ok {
		return ""
	}
	role, ok := stored.GetField("UserRoleId")
	if !ok {
		return ""
	}
	return storage.ID(storageValueIDText(role))
}

func (vm *VM) permissionSetAssignmentVisibleToUser(record storage.Record, userID string) bool {
	if permissionSetAssignmentRecordVisibleToUser(record, userID) {
		return true
	}
	if vm == nil || vm.Org == nil || record.ID == "" {
		return false
	}
	state, ok := vm.Org.Objects["PermissionSetAssignment"]
	if !ok {
		return false
	}
	_, stored, ok := storage.LookupRecordByID(state.Records, record.ID)
	return ok && permissionSetAssignmentRecordVisibleToUser(stored, userID)
}

func permissionSetAssignmentRecordVisibleToUser(record storage.Record, userID string) bool {
	if userID == "" {
		return false
	}
	assignee, ok := record.GetField("AssigneeId")
	return ok && storage.IDsEqual(storage.ID(storageValueIDText(assignee)), storage.ID(userID))
}

func (vm *VM) currentUserContactAccountID() string {
	if vm == nil || vm.Org == nil {
		return ""
	}
	contactID := strings.TrimSpace(vm.currentUserInfoField("ContactId", ""))
	if contactID == "" {
		return ""
	}
	contacts, ok := vm.Org.Objects["Contact"]
	if !ok {
		return ""
	}
	contact, ok := contacts.Records[storage.ID(contactID)]
	if !ok {
		return ""
	}
	value, ok := contact.GetField("AccountId")
	if !ok || value.Kind != storage.ValueID {
		return ""
	}
	return string(value.ID)
}

func standardObjectDefaultSharingModel(objectName string) string {
	return storage.StandardObjectDefaultSharingModel(objectName)
}

func standardObjectDefaultsToPublicRead(objectName string) bool {
	// Preserve the existing Campaign read fallback without deriving a write
	// model for a standard object absent from the captured default table.
	if strings.EqualFold(strings.TrimSpace(objectName), "Campaign") {
		return true
	}
	// group_user_default_read.json GU04 records User Read and Group/GroupMember
	// ReadWrite Developer defaults; GU01..GU03 confirm their query visibility.
	// This read-only fallback does not infer a write model from those queries.
	switch strings.ToLower(strings.TrimSpace(objectName)) {
	case "user", "group", "groupmember":
		return true
	case "product2":
		return true
	case "permissionset":
		// Setup definitions remain queryable by an unassigned Standard User;
		// their creator is not a record-sharing boundary.
		return true
	case "userrole", "profile", "recordtype", "crontrigger", "cronjobdetail", "asyncapexjob", "permissionsetassignment", "permissionsetgroup", "queuesobject":
		// Owned setup query captures establish that internal creator ownership
		// is not a sharing boundary. Query CRUD/FLS checks still apply.
		return true
	}
	switch standardObjectDefaultSharingModel(objectName) {
	case "ReadWrite", "ReadWriteTransfer":
		return true
	default:
		return false
	}
}

// Object record grants are additive and distinct from object CRUD permissions.
func (vm *VM) currentUserObjectRecordGrant(objectName string, fields ...string) (granted bool) {
	if vm == nil || vm.Org == nil {
		return false
	}
	user := vm.executionUser
	if vm.testContext != nil && vm.testContext.CurrentUser.Kind != "" {
		user = vm.testContext.CurrentUser
	}
	if pass := vm.recordAccess; pass != nil {
		key := recordGrantKey{recordAccessActor{stringField(user, "Id"), vm.permAssignAll}, stringField(user, "ProfileId"), objectName, strings.Join(fields, ",")}
		if known, found := pass.grants[key]; found {
			return known
		}
		defer func() { pass.grants[key] = granted }()
	}
	parents := vm.assignedPermissionSetIDs(stringField(user, "Id"))
	profileID := stringField(user, "ProfileId")
	parents = append(parents, profileID, vm.profileOwnedPermissionSetID(profileID))
	if canonical, ok := vm.resolveObjectName(objectName); ok {
		objectName = canonical
	}
	if vm.syntheticGrantParents != nil && !vm.syntheticGrantParents.mayMatch(objectName, parents...) {
		return false
	}
	for _, row := range vm.Org.Objects["ObjectPermissions"].Records {
		parent, _ := row.GetField("ParentId")
		object, _ := row.GetField("SObjectType")
		if !storageStringValueEquals(object, objectName) {
			continue
		}
		view := storage.ObjectPermissionViewOf(vm.Org, row)
		for _, id := range parents {
			if id == "" || !storageIDValueEquals(parent, id) {
				continue
			}
			for _, field := range fields {
				if value, counts := vm.objectPermissionFlag(row, view, objectName, field); counts && value.Kind == storage.ValueBoolean && value.Boolean {
					return true
				}
			}
		}
	}
	return false
}

// crewResourceRecordGrants resolves the actor's explicit rights before the
// ServiceResource CRUD ceiling applies. Group muting affects its own source.
func (vm *VM) crewResourceRecordGrants() (read, edit bool) {
	user := vm.fieldPermissionPrincipal()
	profileID := stringField(user, "ProfileId")
	sources := vm.resolvePermissionSources(stringField(user, "Id"), true, true)
	sources = append(sources, permissionGrantSource{ID: profileID}, permissionGrantSource{ID: vm.profileOwnedPermissionSetID(profileID)})
	for _, source := range sources {
		if _, set, found := storage.LookupRecordByID(vm.Org.Objects["PermissionSet"].Records, storage.ID(source.ID)); found && set.System.IsDeleted {
			continue
		}
		read = read || vm.sourceObjectPermissionField(source, "ServiceResource", "PermissionsRead", true)
		edit = edit || vm.sourceObjectPermissionField(source, "ServiceResource", "PermissionsEdit", true)
		if read && edit {
			break
		}
	}
	return read, edit
}

func (vm *VM) currentUserCanWriteRecord(objectName string, record storage.Record, userID, operation string) bool {
	if vm == nil || userID == "" {
		return true
	}
	// User records have a distinct authorization rule from record sharing.
	// The captured Standard User can edit itself; a different internal User
	// requires user-management authority even with Modify All Data.
	if (operation == "update" || operation == "upsert") && (strings.EqualFold(objectName, "User") || strings.EqualFold(record.Object, "User")) {
		return storage.IDsEqual(record.ID, storage.ID(userID)) || vm.currentUserHasAnyPermission("PermissionsManageInternalUsers", "PermissionsManageUsers")
	}
	if vm.currentUserBypassesRecordSharingForWrite() || vm.currentUserObjectRecordGrant(objectName, "PermissionsModifyAllRecords") {
		return true
	}
	if _, write, external := vm.externalRecordAccess(objectName, record, userID); external {
		if operation == "update" || operation == "upsert" {
			return write
		}
		canonical, _ := vm.resolveObjectName(objectName)
		if operation == "transfer" && vm.externalReaderOf(canonical, userID).userType == "guest" {
			return false
		}
		return vm.ownsExternally(canonical, record, userID)
	}
	if operation == "update" || operation == "upsert" {
		if allowed, applicable := vm.junctionParentsReadable(objectName, record, userID); applicable {
			return allowed
		}
	}
	// Public read/write grants edits, but does not grant deletion or undeletion.
	if operation == "update" || operation == "upsert" {
		if vm.currentUserHasDirectCustomShare(objectName, record.ID, userID, true) || vm.currentUserHasContactShareGrant(objectName, record, userID, true) {
			return true
		}
		if canonical, ok := vm.resolveObjectName(objectName); ok && vm.Org != nil {
			model := strings.TrimSpace(vm.Org.Objects[canonical].Definition.SharingModel)
			// An external user's default is Private for Case.
			if vm.currentUserHasUndeclaredPrivateExternalDefault(canonical) {
				model = "Private"
			} else if model == "" {
				switch standardObjectDefaultSharingModel(canonical) {
				case "ReadWrite", "ReadWriteTransfer":
					return true
				}
				if vm.leadScratchDefaultEdit(canonical, record) {
					return true
				}
			} else if canonical == "Case" && strings.EqualFold(model, "ReadWriteTransfer") {
				userType := vm.currentUserInfoField("UserType", "")
				if strings.EqualFold(userType, "Standard") ||
					userType == "" && vm.currentProfileName(vm.currentUserInfoField("ProfileId", "")) == "Standard User" {
					return true
				}
			}
			if strings.EqualFold(model, "ReadWrite") || strings.EqualFold(model, "PublicReadWrite") {
				return true
			}
			// Custom objects grant hierarchy access only when enabled for the object.
			hierarchyEnabled := !hasSuffixFold(canonical, "__c") || vm.Org.Objects[canonical].Definition.Metadata["gladeHierarchyAccess"] == "true"
			if strings.EqualFold(model, "Read") && hierarchyEnabled && vm.currentUserCanSeeUserThroughRoleHierarchy(record.System.OwnerID, userID) {
				return true
			}
		}
		if vm.currentUserHasDirectCaseManualShare(objectName, record.ID, userID, true) || vm.internalGrant(objectName, record, userID) == recordEdit {
			return true
		}
	}
	// Read-only sharing and read shares do not grant write authority.
	return record.System.OwnerID == "" || storage.IDsEqual(record.System.OwnerID, storage.ID(userID))
}

// leadHasDeclaredShapeDefaultModel reports a Lead with no declared sharing
// model in a declared scratch shape: the ReadWriteTransfer scratch default,
// which a Standard User reads and edits when another user owns the record
// (external_user_case_lead_sharing default/org.tsv:8-9, APIs 62.0 and 67.0).
// An unknown shape keeps its earlier behavior.
func (vm *VM) leadHasDeclaredShapeDefaultModel(canonical string) bool {
	if vm == nil || vm.Org == nil || !strings.EqualFold(canonical, "Lead") {
		return false
	}
	definition := vm.Org.Objects[canonical].Definition
	// The rows are a Standard User; other user types have no Lead sharing row.
	return strings.TrimSpace(definition.SharingModel) == "" && storage.StandardObjectShapeDeclared(definition) &&
		strings.EqualFold(vm.currentUserInfoField("UserType", ""), "Standard")
}

// leadScratchDefaultEdit is the edit half of the scratch default: the captured
// HasEditAccess row is a Standard User profile user on a Lead owned by a user
// (external_user_case_lead_sharing default/org.tsv:8-9, APIs 62.0 and 67.0).
// Queue-owned Leads and other profiles have no write row.
func (vm *VM) leadScratchDefaultEdit(canonical string, record storage.Record) bool {
	if !vm.leadHasDeclaredShapeDefaultModel(canonical) || !strings.HasPrefix(string(record.System.OwnerID), "005") {
		return false
	}
	user := vm.executionUser
	if vm.testContext != nil && vm.testContext.CurrentUser.Kind != "" {
		user = vm.testContext.CurrentUser
	}
	return vm.currentUserProfileName(user) == "Standard User"
}

// Private Contacts can receive a separate child grant on a manual Account
// share. It authorizes an edit independently of the parent Account's level.
func (vm *VM) currentUserHasContactShareGrant(object string, record storage.Record, userID string, edit bool) bool {
	if vm == nil || vm.Org == nil || !strings.EqualFold(object, "Contact") || userID == "" {
		return false
	}
	account, ok := record.GetField("AccountId")
	if !ok {
		if _, stored, found := storage.LookupRecordByID(vm.Org.Objects["Contact"].Records, record.ID); found {
			account, ok = stored.GetField("AccountId")
		}
	}
	if !ok || storageValueIDText(account) == "" {
		return false
	}
	if strings.EqualFold(vm.objectSharingModel(object), "Private") {
		level := vm.accountShareAccessLevel(storage.ID(storageValueIDText(account)), userID, "ContactAccessLevel", true)
		if level == "Edit" || !edit && level == "Read" {
			return true
		}
	}
	if edit {
		return false
	}
	for _, share := range vm.Org.Objects["ContactShare"].Records {
		if share.System.IsDeleted {
			continue
		}
		parent, _ := share.GetField("ContactId")
		target, _ := share.GetField("UserOrGroupId")
		level, _ := share.GetField("ContactAccessLevel")
		if !storage.IDsEqual(storage.ID(storageValueIDText(parent)), record.ID) || (!strings.EqualFold(level.String, "Read") && !strings.EqualFold(level.String, "Edit") && !strings.EqualFold(level.String, "All")) {
			continue
		}
		recipient := storage.ID(storageValueIDText(target))
		if storage.IDsEqual(recipient, storage.ID(userID)) || vm.currentUserCanSeeAccountShareTarget(recipient, userID) {
			return true
		}
	}
	return false
}
