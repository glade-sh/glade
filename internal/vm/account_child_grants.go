package vm

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// An Account and its Contacts, Cases and Opportunities give each other access,
// for internal users.
//
// A grant on a child opens its Account for reading, whoever it names: a share, an
// owner rule, a team or the owner of the child, with the roles above him. It
// opens no other child of the Account.
//
// An Account gives its children the level that the grant holds for their kind:
// the role of its owner, a share, the Account team and an owner rule on Accounts.
// It does so also when every user can read the Accounts.
//
// NATIVE apextest/testdata/conformance/implicit_sharing/org.tsv istest 50.0, 62.0, 67.0, 68.0

func accountChild(object string) bool {
	return object == "Contact" || object == "Case" || object == "Opportunity"
}

// reaches reports whether a user or group stands for the reader: the reader
// himself, a user below him, or a group that he is in.
func (vm *VM) reaches(grants *recordGrants, who storage.ID, userID string) groupMembership {
	answer, found := grants.reached[who]
	if !found {
		switch {
		case storage.IDsEqual(who, storage.ID(userID)), vm.currentUserCanSeeUserThroughRoleHierarchy(who, userID):
			answer = member
		case storedObjectPrefix(who) == "00G":
			answer = vm.membership(grants, who, userID, true)
		}
		if grants.reached == nil {
			grants.reached = make(map[storage.ID]groupMembership)
		}
		grants.reached[who] = answer
	}
	return answer
}

// accountsOfChildren marks the Accounts that a grant on a child of this kind
// opens, and those where a grant is not followed.
func (vm *VM) accountsOfChildren(grants *recordGrants, child, userID string) {
	of := vm.recordGrantsOf(child, userID)
	owner := func(who storage.ID) groupMembership {
		answer := vm.reaches(grants, who, userID)
		if answer == member {
			return member
		}
		rules := vm.ownerRuleLevel(of, who)
		switch {
		case rules.level != recordNone:
			return member
		case of.unfollowed || !rules.known:
			return unknownMember
		}
		return answer
	}
	shared := func(who storage.ID) groupMembership { return vm.reaches(grants, who, userID) }
	for _, found := range []struct {
		accounts map[storage.ID]bool
		as       groupMembership
	}{{grants.children, member}, {grants.unfollowedAccounts, unknownMember}} {
		vm.addAccountsOf(found.accounts, child, "", func(who storage.ID) bool { return owner(who) == found.as })
		vm.addAccountsOf(found.accounts, child+"Share", child+"Id", func(who storage.ID) bool { return shared(who) == found.as })
	}
	for record := range of.teams {
		if row, found := vm.sharingRecord(child, record); found && !row.System.IsDeleted {
			account, _ := row.GetField("AccountId")
			if id := storage.ID(storageValueIDText(account)); id != "" {
				grants.children[storedRecordIDKey(id)] = true
			}
		}
	}
}

// childTeams are the levels that the team of an Opportunity or a Case gives the
// reader, as a member or in a role above one.
func (vm *VM) childTeams(grants *recordGrants, child, userID string) map[storage.ID]recordLevel {
	table, parent, user := "OpportunityTeamMember", "OpportunityId", "UserId"
	switch child {
	case "Opportunity":
	case "Case":
		table, parent, user = "CaseTeamMember", "ParentId", "MemberId"
	default:
		return nil
	}
	return vm.teamLevels(table, parent, user, func(who storage.ID) groupMembership { return vm.reaches(grants, who, userID) }, func(row storage.Record) recordLevel {
		if child == "Case" {
			id, _ := row.GetField("TeamRoleId")
			role, _ := vm.sharingRecord("CaseTeamRole", storage.ID(storageValueIDText(id)))
			return teamLevel(teamAccess(role, "AccessLevel", "Read"))
		}
		return teamLevel(teamAccess(row, "OpportunityAccessLevel", "Read"))
	})
}

func teamLevel(access string) recordLevel {
	switch strings.ToLower(access) {
	case "edit", "all":
		return recordEdit
	case "none":
		return recordNone
	}
	return recordRead
}

// accountGives is the level that the Account of a child gives the reader on it.
// known is false when one of the grants on the Account is not followed.
func (vm *VM) accountGives(grants *recordGrants, child string, row storage.Record, userID string) (level recordLevel, known bool) {
	ref, _ := vm.storedRecord(child, row).GetField("AccountId")
	id := storage.ID(storageValueIDText(ref))
	if id == "" {
		return recordNone, true
	}
	key := storedRecordIDKey(id)
	if answer, found := grants.accounts[key]; found {
		return answer.level, answer.known
	}
	answer := ownerRuleAnswer{known: true}
	if account, found := vm.sharingRecord("Account", id); found && !account.System.IsDeleted {
		if grants.accountShares == nil {
			grants.accountShares = make(map[storage.ID][]indirectShare)
			vm.eachShare("Account", child+"AccessLevel", func(record, recipient storage.ID, level recordLevel) {
				grants.accountShares[record] = append(grants.accountShares[record], indirectShare{recipient, level})
			})
			publicWrite := strings.EqualFold(strings.TrimSpace(vm.objectSharingModel("Account")), "ReadWrite")
			grants.accountTeams = vm.teamLevels("AccountTeamMember", "AccountId", "UserId",
				func(who storage.ID) groupMembership { return vm.reaches(grants, who, userID) },
				func(row storage.Record) recordLevel {
					if publicWrite && teamAccess(row, "AccountAccessLevel", "Read") != "Edit" {
						return recordNone // Such a member gets no share.
					}
					return teamLevel(teamAccess(row, child+"AccessLevel", "None"))
				})
		}
		if owner := account.System.OwnerID; storedObjectPrefix(owner) == "005" && vm.reaches(grants, owner, userID) == member {
			answer.level = vm.accountOwnerLevel(child, owner)
		}
		for _, share := range grants.accountShares[key] {
			switch vm.reaches(grants, share.recipient, userID) {
			case member:
				answer.level = max(answer.level, share.level)
			case unknownMember:
				answer.known = false
			}
		}
		answer.level = max(answer.level, grants.accountTeams[key])
		if grants.viaAccount != nil {
			rules := vm.ownerRuleLevel(grants.viaAccount, account.System.OwnerID)
			answer.level, answer.known = max(answer.level, rules.level), answer.known && rules.known
		}
	}
	if grants.accounts == nil {
		grants.accounts = make(map[storage.ID]ownerRuleAnswer)
	}
	grants.accounts[key] = answer
	return answer.level, answer.known
}

// accountOwnerLevel is what the role of the owner of an Account gives on the
// children of this kind that others own. The roles above him have that level too,
// not their own. An owner without a role edits the Contacts only.
func (vm *VM) accountOwnerLevel(child string, owner storage.ID) recordLevel {
	role, found := vm.sharingRecord("UserRole", vm.storedUserRoleID(owner))
	if !found {
		if child == "Contact" {
			return recordEdit
		}
		return recordNone
	}
	access, _ := role.GetField(child + "AccessForAccountOwner")
	switch strings.ToLower(access.String) {
	case "edit":
		return recordEdit
	case "read":
		return recordRead
	}
	return recordNone
}

// inheritsPrivateStandard reports a reader in a role above the owner of a private
// Account, Contact, Case or Opportunity, or of any Account. He has
// the rights of the owner: he can delete the record and give it to another user.
// NATIVE apextest/testdata/conformance/implicit_sharing/org.tsv ShDelTest boss istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) inheritsPrivateStandard(object string, record storage.Record, userID string) bool {
	object, _ = vm.resolveObjectName(object)
	if !vm.ownedAccountRecord(object) || !vm.ownerRuleApplies(object, record) {
		return false
	}
	owner := vm.storedRecord(object, record).System.OwnerID
	return owner != "" && vm.currentUserCanSeeUserThroughRoleHierarchy(owner, userID)
}

// ownedAccountRecord reports a private Contact, Case or Opportunity, or an Account
// with any declared sharing model, for an internal user.
func (vm *VM) ownedAccountRecord(object string) bool {
	object, _ = vm.resolveObjectName(object)
	model := strings.TrimSpace(vm.objectSharingModel(object))
	switch {
	case object == "Account":
		if !slices.Contains([]string{"private", "read", "readwrite"}, strings.ToLower(model)) {
			return false
		}
	case !accountChild(object) || !strings.EqualFold(model, "Private"):
		return false
	}
	_, external, known := vm.externalUserSharingModel(object)
	return known && !external
}
