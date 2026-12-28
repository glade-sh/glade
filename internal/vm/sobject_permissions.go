package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// standardPlatformUserObjectPermission follows the owned standard_profile_object_crud
// rows (API 62.0 and 67.0, plain Developer org): the Standard Platform User
// profile has no access to the sales and service objects below and full access to
// Account, Contact, Task and Event. Objects without an owned row stay permitted.
func standardPlatformUserObjectPermission(objectName, method string) bool {
	switch strings.ToLower(strings.TrimSpace(objectName)) {
	case "case", "lead", "campaign", "opportunity", "product2", "contract", "order", "authprovider":
		return false
	}
	return true
}

// standardUserObjectPermission follows the same owned rows for the Standard User
// profile: Campaign and Product2 are read-only, Case cannot be deleted and
// the AuthProvider setup object is not accessible.
func standardUserObjectPermission(objectName, method string) bool {
	switch strings.ToLower(strings.TrimSpace(objectName)) {
	case "authprovider":
		return false
	case "campaign", "product2":
		return method == "isAccessible"
	case "case":
		return method != "isDeletable"
	}
	return true
}

// standardProfileHiddenOptOutField reports the communication opt-out fields
// whose describe permissions require a grant on the captured standard profiles,
// including System Administrator.
func standardProfileHiddenOptOutField(objectName, fieldName string) bool {
	switch strings.ToLower(strings.TrimSpace(objectName)) + "." + strings.ToLower(strings.TrimSpace(fieldName)) {
	case "lead.donotcall", "lead.hasoptedoutofemail", "contact.donotcall":
		return true
	}
	return false
}

// standardUserManagedUserField lists the User fields a Standard User can read
// but neither create nor update: native user_self_update describeAsStandard
// rows (API 62.0 and 67.0) report createable and updateable false for these
// and true for the other probed User fields (Username, Alias, names, Email,
// Phone, Title, locale and time zone keys, CommunityNickname, Department,
// UserRoleId, IsActive).
func standardUserManagedUserField(objectName, fieldName string) bool {
	if !strings.EqualFold(objectName, "User") {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(fieldName)) {
	case "profileid", "managerid", "userpermissionsmarketinguser":
		return true
	}
	return false
}

// minimumAccessObjectPermission is the access of a "Minimum Access - Salesforce"
// user without any grant. These objects have no object permission to grant or
// refuse, or are open to every user.
//
// NATIVE internal/apextest/testdata/conformance/strip_object_access/org.tsv istest 50.0, 57.0, 62.0, 66.0-68.0
func minimumAccessObjectPermission(objectName, method string) bool {
	access := ""
	switch strings.ToLower(strings.TrimSpace(objectName)) {
	case "businesshours", "dashboard", "event", "folder", "holiday", "loginhistory", "period", "processinstance", "queuesobject", "recordtype", "staticresource", "task", "taskstatus", "topic":
		access = "R"
	case "contentversion", "user":
		access = "RCU"
	case "attachment", "contentworkspace", "emailtemplate", "feeditem", "note":
		access = "RCUD"
	case "authsession", "group":
		access = "RD"
	case "collaborationgroup", "contentdocument":
		access = "RUD"
	}
	letter := map[string]string{"isAccessible": "R", "isCreateable": "C", "isUpdateable": "U", "isDeletable": "D"}[method]
	return letter != "" && strings.Contains(access, letter)
}

func (vm *VM) standardPlatformUserFieldPermission(objectName, fieldName, method string) bool {
	if strings.EqualFold(objectName, "Case") {
		if strings.EqualFold(fieldName, "CaseNumber") {
			return false
		}
		return vm.isBaselineReadableField(objectName, fieldName)
	}
	return true
}

func stripInaccessibleKeepsSObjectBaselineWritableUpdateField(objectName, fieldName string) bool {
	return strings.EqualFold(objectName, "Lead") && leadCommunicationOptOutField(fieldName)
}

func leadCommunicationOptOutField(fieldName string) bool {
	switch strings.ToLower(strings.TrimSpace(fieldName)) {
	case "donotcall", "hasoptedoutofemail", "hasoptedoutoffax":
		return true
	default:
		return false
	}
}

func (vm *VM) ensureUserProfilePermissionSetAssignment(record storage.Record) {
	if vm == nil || vm.Org == nil || record.ID == "" {
		return
	}
	profileID := storageValueIDText(record.Fields["ProfileId"])
	if profileID == "" {
		return
	}
	permissionSetID := vm.profileOwnedPermissionSetID(profileID)
	if permissionSetID == "" {
		return
	}
	storage.EnsureStandardObject(vm.Org, "PermissionSetAssignment")
	state := vm.Org.Objects["PermissionSetAssignment"]
	for _, existing := range state.Records {
		if storage.IDsEqual(storage.ID(storageValueIDText(existing.Fields["AssigneeId"])), record.ID) &&
			storage.IDsEqual(storage.ID(storageValueIDText(existing.Fields["PermissionSetId"])), storage.ID(permissionSetID)) {
			return
		}
	}
	prefix := state.Definition.KeyPrefix
	if prefix == "" {
		prefix = storage.StandardKeyPrefix("PermissionSetAssignment")
	}
	generator := storage.NewRuntimeIDGenerator(map[string]string{"PermissionSetAssignment": prefix})
	generator.Sequences = copyOrgIDSequences(vm.Org.IDSequences)
	vm.recordIsolationJournalSequence("PermissionSetAssignment")
	id, err := generator.NextUnoccupied("PermissionSetAssignment", state.Records)
	if err != nil {
		return
	}
	if _, cloned := storage.EnsureMutableObjectRecords(vm.Org, "PermissionSetAssignment"); cloned {
		state = vm.Org.Objects["PermissionSetAssignment"]
	}
	if state.Records == nil {
		state.SetRecords(make(map[storage.ID]storage.Record))
	}
	vm.recordIsolationJournalMutation("PermissionSetAssignment", id, storage.Record{}, false)
	state.PutRecord(id, storage.Record{
		ID:     id,
		Object: "PermissionSetAssignment",
		Fields: map[string]storage.Value{
			"AssigneeId":      storage.IDValue(record.ID),
			"PermissionSetId": storage.IDValue(storage.ID(permissionSetID)),
		},
	})
	vm.Org.IDSequences = copyOrgIDSequences(generator.Sequences)
	vm.Org.Objects["PermissionSetAssignment"] = state
}

// Owned RG01-RG03 observations expose both group types immediately after role
// insertion (API 62/67/68, anonymous and named, default Developer org).
func (vm *VM) ensureUserRoleGroup(record storage.Record) {
	if vm == nil || vm.Org == nil || record.ID == "" || !strings.EqualFold(record.Object, "UserRole") {
		return
	}
	for _, group := range storage.RoleGroups(vm.Org, record) {
		vm.ensureUserRoleGroupType(group)
	}
}

func (vm *VM) ensureUserRoleGroupType(group storage.Record) {
	groupType := group.Fields["Type"].String
	storage.EnsureStandardObject(vm.Org, "Group")
	state := vm.Org.Objects["Group"]
	for _, existing := range state.Records {
		if strings.EqualFold(storageValueIDText(existing.Fields["RelatedId"]), string(group.Fields["RelatedId"].ID)) && strings.EqualFold(existing.Fields["Type"].String, groupType) {
			return
		}
	}
	prefix := state.Definition.KeyPrefix
	if prefix == "" {
		prefix = storage.StandardKeyPrefix("Group")
	}
	generator := storage.NewRuntimeIDGenerator(map[string]string{"Group": prefix})
	generator.Sequences = copyOrgIDSequences(vm.Org.IDSequences)
	vm.recordIsolationJournalSequence("Group")
	id, err := generator.NextUnoccupied("Group", state.Records)
	if err != nil {
		return
	}
	if _, cloned := storage.EnsureMutableObjectRecords(vm.Org, "Group"); cloned {
		state = vm.Org.Objects["Group"]
	}
	if state.Records == nil {
		state.SetRecords(make(map[storage.ID]storage.Record))
	}
	group.ID = id
	vm.recordIsolationJournalMutation("Group", id, storage.Record{}, false)
	state.PutRecord(id, group)
	vm.Org.IDSequences = copyOrgIDSequences(generator.Sequences)
	vm.Org.Objects["Group"] = state
}

// undeletableFollowsDeletable reports whether describe isUndeletable tracks the
// profile's delete permission. The owned standard_profile_object_crud rows show
// isUndeletable equal to isDeletable for Standard User and Standard Platform
// User, custom_profile_access for Minimum Access and the deployed profiles.
func (vm *VM) undeletableFollowsDeletable(user Value) bool {
	name := vm.currentUserProfileName(user)
	switch name {
	case "Standard User", "Standard Platform User":
		return true
	case "Minimum Access - Salesforce":
		return vm.grantRuleCaptured()
	}
	return vm.grantBasedProfile(name, stringField(user, "ProfileId"))
}

// Shipped defaults that have no ObjectPermissions row. Explicit profile and
// assigned grants take precedence. NATIVE shipped_profile_access PfObj,
// access_neighbors NbAcc and limited_profile_baseline_access R2Acc.
//
// The rows are of users without View All Data or Modify All Data. A default
// does not take from one who has them: the other rules answer for it, writes
// with View All Data included, as in Glade 0.5.4.
func (vm *VM) projectObjectDefault(profile, profileID, object, method string) (bool, bool) {
	allowed, known := vm.profileObjectDefault(profile, profileID, object, method)
	if known && !allowed && vm.currentUserBypassesRecordSharing() {
		return false, false
	}
	return allowed, known
}

func (vm *VM) profileObjectDefault(profile, profileID, object, method string) (bool, bool) {
	read := method == "isAccessible"
	name := strings.ToLower(object)
	// NATIVE activity_edit_grants and assigned_activity_access. Profiles
	// without built-in activity writes can grant each activity separately.
	if name == "task" || name == "event" {
		if profile == "Minimum Access - Salesforce" || !storage.IsSeededProfile(profile) && vm.profileHasLicense(profileID, "Salesforce") {
			permission := "PermissionsEditTask"
			if name == "event" {
				permission = "PermissionsEditEvent"
			}
			return read || vm.currentUserHasAnyPermission(permission), true
		}
	}
	switch profile {
	case "Minimum Access - Salesforce":
		// NATIVE linked_object_access. Membership is visible without a
		// grant. A standard share table follows its parent's read grant.
		switch name {
		case "group", "groupmember", "queuesobject", "quicktext", "servicecontract":
			if read {
				return true, true
			}
		}
		if read && hasSuffixFold(object, "Share") {
			if parent, ok := vm.resolveObjectName(object[:len(object)-len("Share")]); ok && storage.StandardOwnerRules(parent) {
				return vm.currentUserObjectPermission(parent, method), true
			}
		}
	case "Standard User", "Marketing User", "Contract Manager", "Solution Manager", "Standard Platform User":
		platform := profile == "Standard Platform User"
		switch name {
		case "asset", "campaignmember", "opportunitylineitem", "orderitem", "pricebook2":
			if platform {
				return false, true
			}
		case "pricebookentry", "quicktext", "servicecontract":
			return !platform && read, true
		case "solution":
			if platform {
				return false, true
			}
			if profile == "Solution Manager" {
				return true, true
			}
			fallthrough
		case "idea":
			return read || method == "isCreateable", true
		case "holiday":
			if profile == "Standard User" {
				return read, true
			}
		}
	default:
		switch name {
		case "asset", "contract", "holiday", "profile", "organization":
			if !storage.IsSeededProfile(profile) && vm.profileHasLicense(profileID, "Salesforce") {
				// NATIVE restricted_user_routes/more.tsv d.Asset and d.Contract:
				// RtCus is refused them while its set gives ApiEnabled. The rows
				// of the other three are of users who hold no user permission.
				// Glade does not know which permission opens one, so a user who
				// holds any keeps the answer of Glade 0.5.4.
				if name != "asset" && name != "contract" && vm.currentUserHoldsUserPermission() {
					break
				}
				return read && name == "holiday", true
			}
		}
	}
	return false, false
}

// A deleted line or membership is not independently restorable (PfObj).
func dependentSalesObject(name string) bool {
	switch strings.ToLower(name) {
	case "campaignmember", "opportunitylineitem", "orderitem", "pricebookentry":
		return true
	}
	return false
}
