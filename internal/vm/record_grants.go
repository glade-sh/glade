package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// Grants on a master besides ownership, the organization-wide defaults, object
// permissions and shares to the user himself. A detail is hidden, or shown read
// only, only when all of them are known to give the user nothing: a grant that
// is not followed leaves the details to the earlier answer.
//
// Followed, each with native rows (portal_detail_access/granted/org.tsv, APIs
// 50.0, 62.0, 67.0 and 68.0): shares to a public group of the user, a queue of
// the user as the owner, a sharing set that compares a field of the master with
// the Account of the user, and on an Account a role above that of the owner and
// a Contact, Case or Opportunity of the user, which open it for Standard,
// Customer Community Plus and Partner users only.

type recordLevel uint8

const (
	recordNone recordLevel = iota
	recordRead
	recordEdit
)

type groupMembership uint8

const (
	notMember groupMembership = iota
	member
	unknownMember // a group that is not followed
)

// recordGrants holds the grants of one actor on one master object.
type recordGrants struct {
	// unfollowed: a sharing rule or a sharing set may open any record.
	unfollowed bool
	sets       []sharingSetGrant
	shares     map[storage.ID][]indirectShare
	external   bool
	// Accounts of the Contacts, Cases and Opportunities that the user owns,
	// and Accounts that name him in another way that is not followed.
	children, unfollowedAccounts map[storage.ID]bool
	members                      map[storage.ID]groupMembership
}

type sharingSetGrant struct {
	field string // of the record, "Id" for the record itself
	value storage.ID
	level recordLevel
}

type indirectShare struct {
	recipient storage.ID
	level     recordLevel
}

// furtherGrant is the level that these grants give on a record. known is false
// when one of them is not followed.
func (vm *VM) furtherGrant(master string, parent storage.Record, userID string) (level recordLevel, known bool) {
	grants := vm.recordGrantsOf(master, userID)
	known = !grants.unfollowed
	if custom := vm.customObject(master); custom && strings.TrimSpace(vm.Org.Objects[master].Definition.SharingModel) == "" {
		known = false // Salesforce does not deploy such an object.
	}
	add := func(membership groupMembership, granted recordLevel) {
		switch membership {
		case member:
			level = max(level, granted)
		case unknownMember:
			known = false
		}
	}
	if owner := parent.System.OwnerID; owner != "" {
		if storedObjectPrefix(owner) == "00G" {
			add(vm.membership(grants, owner, userID, true), recordEdit)
		} else if vm.currentUserCanSeeUserThroughRoleHierarchy(owner, userID) {
			// A custom object can turn this off, which its metadata does not
			// show: currentUserAboveCustomOwner follows it where the project
			// enables it. No external user has such a role natively.
			switch {
			case grants.external:
				known = false
			case master == "Account":
				level = recordEdit
			default:
				known = known && vm.Org.Objects[master].Definition.Metadata["gladeHierarchyAccess"] == "true"
			}
		}
	}
	for _, share := range grants.shares[storedRecordIDKey(parent.ID)] {
		if storedObjectPrefix(share.recipient) == "00G" {
			add(vm.membership(grants, share.recipient, userID, false), share.level)
		} else if vm.currentUserCanSeeUserThroughRoleHierarchy(share.recipient, userID) {
			known = false
		}
	}
	for _, set := range grants.sets {
		value := parent.ID
		if !strings.EqualFold(set.field, "Id") {
			reference, _ := parent.GetField(set.field)
			value = storage.ID(storageValueIDText(reference))
		}
		if set.value != "" && storage.IDsEqual(value, set.value) {
			level = max(level, set.level)
		}
	}
	if key := storedRecordIDKey(parent.ID); grants.children[key] {
		level = max(level, recordRead)
	} else if grants.unfollowedAccounts[key] {
		known = false
	}
	return level, known
}

func storedObjectPrefix(id storage.ID) string {
	if len(id) < 3 {
		return ""
	}
	return string(id[:3])
}

func (vm *VM) recordGrantsOf(master, userID string) *recordGrants {
	key := recordGrantsKey{recordAccessActor{userID, vm.permAssignAll}, master}
	if pass := vm.recordAccess; pass != nil {
		if grants, found := pass.recordGrants[key]; found {
			return grants
		}
	}
	grants := &recordGrants{members: make(map[storage.ID]groupMembership), shares: vm.indirectShares(master, userID)}
	_, grants.external, _ = vm.externalUserSharingModel(master)
	sets, known := vm.sharingSetGrants(master)
	grants.sets, grants.unfollowed = sets, !known
	for _, rule := range vm.Org.Metadata.SharingRules {
		if object, ok := vm.resolveObjectName(rule.Object); ok && object == master && vm.sharingRuleMayReach(grants, rule, master, userID) {
			grants.unfollowed = true
		}
	}
	if userType := strings.ToLower(vm.currentUserInfoField("UserType", "")); master == "Account" && userType != "cspliteportal" && userType != "guest" {
		grants.children, grants.unfollowedAccounts = make(map[storage.ID]bool), make(map[storage.ID]bool)
		own := func(who storage.ID) bool { return storage.IDsEqual(who, storage.ID(userID)) }
		// A record of the user's queue, group or of somebody below him opens its
		// Account as well, and so may a rule on the object: no row covers these.
		known := make(map[storage.ID]bool)
		reaches := func(who storage.ID) bool {
			answer, found := known[who]
			if !found {
				answer = own(who) || storedObjectPrefix(who) == "00G" && vm.membership(grants, who, userID, true) != notMember ||
					vm.currentUserCanSeeUserThroughRoleHierarchy(who, userID)
				known[who] = answer
			}
			return answer
		}
		for _, child := range []string{"Contact", "Case", "Opportunity"} {
			vm.addAccountsOf(grants.children, child, "", own)
			ruled := false
			for _, rule := range vm.Org.Metadata.SharingRules {
				ruled = ruled || strings.EqualFold(rule.Object, child) && vm.sharingRuleMayReach(grants, rule, child, userID)
			}
			vm.addAccountsOf(grants.unfollowedAccounts, child, "", func(who storage.ID) bool { return ruled || reaches(who) })
			vm.addAccountsOf(grants.unfollowedAccounts, child+"Share", child+"Id", reaches)
		}
		vm.addAccountsOf(grants.unfollowedAccounts, "AccountTeamMember", "AccountId", reaches)
	}
	if pass := vm.recordAccess; pass != nil {
		pass.recordGrants[key] = grants
	}
	return grants
}

// indirectShares collects the live shares of an object that name somebody
// other than the user. The owner's own share follows the owner of the record.
func (vm *VM) indirectShares(master, userID string) map[storage.ID][]indirectShare {
	table, parentField, levelField := master+"Share", master+"Id", master+"AccessLevel"
	if hasSuffixFold(master, "__c") {
		table, parentField, levelField = master[:len(master)-3]+"__Share", "ParentId", "AccessLevel"
	}
	name, ok := storage.ResolveObjectName(*vm.Org, table)
	if !ok {
		return nil
	}
	shares := make(map[storage.ID][]indirectShare)
	for _, share := range vm.Org.Objects[name].Records {
		if share.System.IsDeleted {
			continue
		}
		cause, _ := share.GetField("RowCause")
		recipient, _ := share.GetField("UserOrGroupId")
		recipientID := storage.ID(storageValueIDText(recipient))
		if strings.EqualFold(cause.String, "Owner") || storage.IDsEqual(recipientID, storage.ID(userID)) {
			continue
		}
		access, _ := share.GetField(levelField)
		level := recordNone
		switch strings.ToLower(access.String) {
		case "read":
			level = recordRead
		case "edit", "all":
			level = recordEdit
		default:
			continue
		}
		parent, _ := share.GetField(parentField)
		key := storedRecordIDKey(storage.ID(storageValueIDText(parent)))
		shares[key] = append(shares[key], indirectShare{recipientID, level})
	}
	return shares
}

// membership reports whether the user is in a public group, or in a queue that
// owns the record.
func (vm *VM) membership(grants *recordGrants, id storage.ID, userID string, queue bool) groupMembership {
	key := storedRecordIDKey(id)
	if known, found := grants.members[key]; found {
		return known
	}
	grants.members[key] = notMember // ends a cycle of groups
	answer := vm.findMembership(grants, id, userID, queue)
	grants.members[key] = answer
	return answer
}

func (vm *VM) findMembership(grants *recordGrants, id storage.ID, userID string, queue bool) groupMembership {
	_, group, found := storage.LookupRecordByID(vm.Org.Objects["Group"].Records, id)
	if !found || group.System.IsDeleted {
		return unknownMember
	}
	kind, _ := group.GetField("Type")
	switch {
	case strings.EqualFold(kind.String, "Role"):
		// The role itself; the roles above it have the access as well.
		role, _ := group.GetField("RelatedId")
		switch own := vm.currentUserRoleID(userID); {
		case own == "":
			return notMember
		case storage.IDsEqual(own, storage.ID(storageValueIDText(role))):
			return member
		}
		return unknownMember
	case strings.EqualFold(kind.String, "Regular"), queue && strings.EqualFold(kind.String, "Queue"):
	default:
		return unknownMember
	}
	answer := notMember
	for _, row := range vm.Org.Objects["GroupMember"].Records {
		if row.System.IsDeleted {
			continue
		}
		if in, _ := row.GetField("GroupId"); !storage.IDsEqual(storage.ID(storageValueIDText(in)), id) {
			continue
		}
		value, _ := row.GetField("UserOrGroupId")
		of := storage.ID(storageValueIDText(value))
		switch {
		case storage.IDsEqual(of, storage.ID(userID)):
			return member
		case storedObjectPrefix(of) == "00G":
			switch vm.membership(grants, of, userID, false) {
			case member:
				return member
			case unknownMember:
				answer = unknownMember
			}
		case vm.currentUserCanSeeUserThroughRoleHierarchy(of, userID):
			answer = unknownMember // Managers of members can have the access too.
		}
	}
	return answer
}

// sharingSetGrants are the mappings of the project's sharing sets for the
// profile of the user. known is false when one has a form without native rows.
func (vm *VM) sharingSetGrants(canonical string) (grants []sharingSetGrant, known bool) {
	if len(vm.Org.Metadata.SharingSets) == 0 {
		return nil, true
	}
	if _, external, _ := vm.externalUserSharingModel(canonical); !external && !strings.EqualFold(vm.currentUserInfoField("UserType", ""), "CustomerSuccess") {
		return nil, true
	}
	profile := vm.currentProfileName(vm.currentUserInfoField("ProfileId", ""))
	for _, set := range vm.Org.Metadata.SharingSets {
		if set.Object == "" {
			return nil, false
		}
		if object, ok := vm.resolveObjectName(set.Object); !ok || object != canonical {
			continue
		}
		covered := false
		for _, name := range set.Profiles {
			covered = covered || strings.EqualFold(strings.TrimSpace(name), profile)
		}
		if !covered {
			continue
		}
		grant := sharingSetGrant{field: set.ObjectField}
		switch strings.ToLower(set.UserField) {
		case "account":
			grant.value = storage.ID(vm.currentUserContactAccountID())
		default:
			return nil, false
		}
		if !strings.EqualFold(grant.field, "Id") {
			fields := vm.Org.Objects[canonical].Definition.Fields
			if _, found := fields[grant.field]; !found {
				grant.field += "Id" // A standard relationship is named without its Id.
			}
			if field, found := fields[grant.field]; !found || field.Type != storage.FieldReference {
				return nil, false
			}
		}
		switch strings.ToLower(set.AccessLevel) {
		case "read":
			grant.level = recordRead
		case "edit":
			grant.level = recordEdit
		default:
			return nil, false
		}
		grants = append(grants, grant)
	}
	return grants, true
}

// sharingRuleMayReach reports a sharing rule that may share a record of the
// object with the user and that no other part of the runtime follows.
func (vm *VM) sharingRuleMayReach(grants *recordGrants, rule storage.SharingRuleTarget, object, userID string) bool {
	if rule.Owner && len(vm.Org.Objects[object].Definition.OwnerSharingRules) != 0 {
		// Loaded whole: currentUserHasOwnerRuleRead, which reads direct members
		// only. A group in a group and a manager of a member are not followed.
		for _, row := range vm.Org.Objects["GroupMember"].Records {
			value, _ := row.GetField("UserOrGroupId")
			who := storage.ID(storageValueIDText(value))
			if !row.System.IsDeleted && (storedObjectPrefix(who) == "00G" || vm.currentUserCanSeeUserThroughRoleHierarchy(who, userID)) {
				return true
			}
		}
		return false
	}
	_, external, _ := vm.externalUserSharingModel(object)
	guest := strings.EqualFold(vm.currentUserInfoField("UserType", ""), "Guest")
	switch strings.ToLower(rule.Kind) {
	case "allinternalusers", "roleandsubordinatesinternal":
		return !external
	case "role":
		return !external && vm.currentUserRoleID(userID) != ""
	case "roleandsubordinates":
		return external && !guest || !external && vm.currentUserRoleID(userID) != ""
	case "allcustomerportalusers", "allpartnerusers", "portalrole", "portalroleandsubordinates", "channelprogramgroup", "channelprogramgroups":
		return external && !guest
	case "guestuser":
		return guest
	case "group":
		if guest {
			return false
		}
		for _, group := range vm.Org.Objects["Group"].Records {
			if !group.System.IsDeleted && strings.EqualFold(group.Fields["DeveloperName"].String, rule.Name) {
				return vm.membership(grants, group.ID, userID, false) != notMember
			}
		}
	}
	return true
}

// addAccountsOf adds the Accounts of the live records of an object that the
// user owns, or, with a parent field, of the rows whose user is the user; counts
// decides about that user.
func (vm *VM) addAccountsOf(accounts map[storage.ID]bool, object, parentField string, counts func(storage.ID) bool) {
	for _, record := range vm.Org.Objects[object].Records {
		who := record.System.OwnerID
		if parentField != "" {
			for _, field := range []string{"UserOrGroupId", "UserId"} {
				if user, found := record.GetField(field); found {
					who = storage.ID(storageValueIDText(user))
				}
			}
		}
		if record.System.IsDeleted || !counts(who) {
			continue
		}
		if parentField != "" && parentField != "AccountId" {
			id, _ := record.GetField(parentField)
			child, found := vm.findOrgRecord(strings.TrimSuffix(parentField, "Id"), storage.ID(storageValueIDText(id)))
			if !found {
				continue
			}
			record = child
		}
		account, _ := record.GetField("AccountId")
		if id := storage.ID(storageValueIDText(account)); id != "" {
			accounts[storedRecordIDKey(id)] = true
		}
	}
}
