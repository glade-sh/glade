package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// Whom a share or an owner sharing rule stands for: public groups with the
// groups in them, roles, and all users of a kind.
//
// NATIVE sharing_grants internal/apextest/testdata/conformance/sharing_grants/org.tsv istest 50.0,62.0,67.0,68.0

// ownerRuleGrant is an owner rule whose target is the user.
type ownerRuleGrant struct {
	kind, name string // of the owners
	level      recordLevel
}

type ownerRuleAnswer struct {
	level recordLevel
	known bool
}

// internalGrant is what groups, roles, rules, teams and the records below an
// Account give an internal user on a record of a Private custom object or a
// Private Account. The other grants are asked before it; a grant that is not
// followed adds nothing.
func (vm *VM) internalGrant(objectName string, record storage.Record, userID string) recordLevel {
	if vm == nil || vm.Org == nil || userID == "" || record.ID == "" {
		return recordNone
	}
	canonical, ok := vm.resolveObjectName(objectName)
	if !ok || canonical != "Account" && !vm.customObject(canonical) || !strings.EqualFold(vm.objectSharingModel(canonical), "Private") {
		return recordNone
	}
	if !vm.recordGrantsOf(canonical, userID).internal {
		return recordNone
	}
	level, _ := vm.furtherGrant(canonical, vm.storedRecord(canonical, record), userID)
	return level
}

func memberIf(is bool) groupMembership {
	if is {
		return member
	}
	return notMember
}

// portalMembership reports the users of all customer portal users and of all
// partner users. Customer Community and guest users are in neither.
func (vm *VM) portalMembership(kind string) groupMembership {
	userType := strings.ToLower(vm.currentUserInfoField("UserType", ""))
	switch strings.ToLower(kind) {
	case "allcustomerportal", "allcustomerportalusers":
		return memberIf(userType == "powercustomersuccess")
	}
	return memberIf(userType == "powerpartner")
}

// roleMembership reports whether a role, alone or with the roles below it,
// stands for the user. The roles above it always have its access.
func (vm *VM) roleMembership(grants *recordGrants, kind string, role storage.ID, userID string) groupMembership {
	own := vm.currentUserRoleID(userID)
	switch {
	case role == "":
		return unknownMember
	case own == "":
		return notMember
	case storage.IDsEqual(own, role):
		return member
	case grants.external:
		// The role of a portal user is below that of the owner of his Account
		// and has three levels of its own: no row.
		return unknownMember
	case vm.roleAbove(own, role):
		return member
	case strings.EqualFold(kind, "Role"):
		return notMember
	}
	return memberIf(vm.roleAbove(role, own))
}

// roleAbove reports whether one role is above another.
func (vm *VM) roleAbove(above, below storage.ID) bool {
	seen := map[storage.ID]bool{}
	for role := storedRecordIDKey(below); role != "" && !seen[role]; {
		seen[role] = true
		_, record, found := storage.LookupRecordByID(vm.Org.Objects["UserRole"].Records, role)
		if !found {
			return false
		}
		parent, _ := record.GetField("ParentRoleId")
		role = storedRecordIDKey(storage.ID(storageValueIDText(parent)))
		if role != "" && storage.IDsEqual(role, above) {
			return true
		}
	}
	return false
}

// accountTeams are the Accounts that the team of an Account opens for its
// member and for the roles above the member (JgTAccounts team, teamEdit, teamLow).
func (vm *VM) accountTeams(reaches func(storage.ID) groupMembership) map[storage.ID]recordLevel {
	teams := make(map[storage.ID]recordLevel)
	for _, row := range vm.Org.Objects["AccountTeamMember"].Records {
		who, _ := row.GetField("UserId")
		if row.System.IsDeleted || reaches(storage.ID(storageValueIDText(who))) != member {
			continue
		}
		account, _ := row.GetField("AccountId")
		access, _ := row.GetField("AccountAccessLevel")
		level := recordRead
		if strings.EqualFold(access.String, "Edit") {
			level = recordEdit
		}
		key := storedRecordIDKey(storage.ID(storageValueIDText(account)))
		teams[key] = max(teams[key], level)
	}
	return teams
}

// followOwnerRule reads an owner rule of a custom object that is Private for the
// reader. A rule works as a share to its target for every record whose owner is in its source; a
// record of a queue is in no source (JgTRules). followed is false when one side
// has no row, reached when the target is the user.
func (vm *VM) followOwnerRule(grants *recordGrants, rule storage.SharingRuleTarget, object, userID string) (grant ownerRuleGrant, reached, followed bool) {
	model := vm.Org.Objects[object].Definition.SharingModel
	if grants.external {
		// The external default is what the rule opens for this reader
		// (external_sharing/org.tsv shape S, XfCcpATest xfRU).
		model = vm.externalSharingModel(object)
	}
	if !rule.Owner || !vm.customObject(object) || !strings.EqualFold(strings.TrimSpace(model), "Private") {
		return grant, false, false
	}
	grant.kind, grant.name = strings.ToLower(rule.FromKind), rule.FromName
	switch strings.ToLower(rule.Level) {
	case "read":
		grant.level = recordRead
	case "edit":
		grant.level = recordEdit
	default:
		return grant, false, false
	}
	switch grant.kind {
	case "group", "role", "roleandsubordinates", "roleandsubordinatesinternal", "allinternalusers":
	default:
		return grant, false, false
	}
	target := unknownMember
	switch kind := strings.ToLower(rule.Kind); kind {
	case "group":
		if id := vm.publicGroupNamed(rule.Name); id != "" {
			target = vm.membership(grants, id, userID, false)
		}
	case "role", "roleandsubordinates", "roleandsubordinatesinternal":
		target = vm.roleMembership(grants, kind, vm.roleNamed(rule.Name), userID)
		if grants.external && kind != "roleandsubordinates" {
			target = notMember // Portal roles have selectors of their own.
		}
	case "allinternalusers":
		target = memberIf(!grants.external)
	case "allcustomerportalusers", "allpartnerusers":
		target = vm.portalMembership(kind)
	}
	return grant, target == member, target != unknownMember
}

func (vm *VM) publicGroupNamed(name string) storage.ID {
	for _, group := range vm.Org.Objects["Group"].Records {
		if !group.System.IsDeleted && strings.EqualFold(group.Fields["DeveloperName"].String, name) && strings.EqualFold(group.Fields["Type"].String, "Regular") {
			return group.ID
		}
	}
	return ""
}

func (vm *VM) roleNamed(name string) storage.ID {
	for _, role := range vm.Org.Objects["UserRole"].Records {
		if !role.System.IsDeleted && strings.EqualFold(role.Fields["DeveloperName"].String, name) {
			return role.ID
		}
	}
	return ""
}

// ownerRuleLevel is what the owner rules that reach the user give on the
// records of an owner.
func (vm *VM) ownerRuleLevel(grants *recordGrants, owner storage.ID) ownerRuleAnswer {
	key := storedRecordIDKey(owner)
	if answer, found := grants.owners[key]; found {
		return answer
	}
	answer := ownerRuleAnswer{known: true}
	if storedObjectPrefix(owner) == "005" {
		for _, rule := range grants.rules {
			switch vm.ownerIn(rule, owner) {
			case member:
				answer.level = max(answer.level, rule.level)
			case unknownMember:
				answer.known = false
			}
		}
	}
	if grants.owners == nil {
		grants.owners = make(map[storage.ID]ownerRuleAnswer)
	}
	grants.owners[key] = answer
	return answer
}

// ownerIn reports whether an owner is in the source of a rule. The source is
// the role itself, or with the roles below it; the roles above are not in it
// (uOther.RR, uOther.SR have no uTop).
func (vm *VM) ownerIn(rule ownerRuleGrant, owner storage.ID) groupMembership {
	switch rule.kind {
	case "allinternalusers":
		_, user, found := storage.LookupRecordByID(vm.Org.Objects["User"].Records, owner)
		if !found {
			return unknownMember
		}
		if contact, _ := user.GetField("ContactId"); storageValueIDText(contact) != "" {
			return notMember // external_sharing/org.tsv shape S, XfCcpATest xfRU mate
		}
		return member
	case "group":
		id := vm.publicGroupNamed(rule.name)
		if id == "" {
			return unknownMember
		}
		return vm.ownerInGroup(id, owner, map[storage.ID]bool{})
	}
	role, own := vm.roleNamed(rule.name), vm.storedUserRoleID(owner)
	switch {
	case role == "":
		return unknownMember
	case own == "":
		return notMember
	case storage.IDsEqual(role, own):
		return member
	}
	return memberIf(rule.kind != "role" && vm.roleAbove(role, own))
}

// ownerInGroup reports a member of a public group or of a group in it. Whether
// the roles above a member are in the source as well has no row.
func (vm *VM) ownerInGroup(id, owner storage.ID, seen map[storage.ID]bool) groupMembership {
	key := storedRecordIDKey(id)
	if seen[key] {
		return notMember
	}
	seen[key] = true
	ownRole, answer := vm.storedUserRoleID(owner), notMember
	for _, row := range vm.Org.Objects["GroupMember"].Records {
		in, _ := row.GetField("GroupId")
		if row.System.IsDeleted || !storage.IDsEqual(storage.ID(storageValueIDText(in)), id) {
			continue
		}
		value, _ := row.GetField("UserOrGroupId")
		of := storage.ID(storageValueIDText(value))
		if storage.IDsEqual(of, owner) {
			return member
		}
		if storedObjectPrefix(of) != "00G" {
			if role := vm.storedUserRoleID(of); ownRole != "" && role != "" && vm.roleAbove(ownRole, role) {
				answer = unknownMember
			}
			continue
		}
		inner := unknownMember
		if _, group, found := storage.LookupRecordByID(vm.Org.Objects["Group"].Records, of); found && strings.EqualFold(group.Fields["Type"].String, "Regular") {
			inner = vm.ownerInGroup(of, owner, seen)
		}
		if inner == member {
			return member
		}
		answer = max(answer, inner)
	}
	return answer
}
