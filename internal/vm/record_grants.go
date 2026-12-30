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
// Followed, each with native rows (portal_detail_access/granted/org.tsv and
// sharing_grants/org.tsv, APIs 50.0, 62.0, 67.0 and 68.0): shares to a public
// group, a role or all users of a kind, a queue of the user as the owner, owner
// rules, a sharing set that compares a field of the master with the Account or
// Contact of the user, and on an Account a role above that of the owner, the
// account team, and a Contact, Case or Opportunity of the user, of his queue or
// of a user below him, which open it for Standard, Customer Community Plus and
// Partner users only.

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
	external   bool
	internal   bool // neither external nor a portal user without a row
	superior   bool // another role is below the role of the user
	sets       []sharingSetGrant
	shares     map[storage.ID][]indirectShare
	viaAccount *recordGrants
	// Accounts of the Contacts, Cases and Opportunities that the user owns,
	// and Accounts that name him in another way that is not followed.
	children, unfollowedAccounts map[storage.ID]bool
	members                      map[storage.ID]groupMembership
	// rules are the owner rules whose target is the user, owners what they give
	// on the records of the owners asked so far.
	rules  []ownerRuleGrant
	owners map[storage.ID]ownerRuleAnswer
	teams  map[storage.ID]recordLevel // see accountTeams and childTeams
	// reached holds the answers of reaches. accounts, accountShares and
	// accountTeams are what an Account gives on its children: see accountGives.
	reached       map[storage.ID]groupMembership
	accounts      map[storage.ID]ownerRuleAnswer
	accountShares map[storage.ID][]indirectShare
	accountTeams  map[storage.ID]recordLevel
}

type sharingSetGrant struct {
	path  []sharingSetStep // empty for the record itself
	value storage.ID
	level recordLevel
}

type sharingSetStep struct {
	field  string
	target string // empty on the final field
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
		} else if grants.superior && vm.currentUserCanSeeUserThroughRoleHierarchy(owner, userID) {
			// A custom object can turn this off, which its metadata does not
			// show: currentUserAboveCustomOwner follows it where the project
			// enables it. No external user has such a role natively.
			switch {
			case grants.external:
				known = false
			case master == "Account", accountChild(master) && vm.ownerRuleApplies(master, parent):
				level = recordEdit
			default:
				known = known && vm.Org.Objects[master].Definition.Metadata["gladeHierarchyAccess"] == "true"
			}
		}
	}
	for _, share := range grants.shares[storedRecordIDKey(parent.ID)] {
		if storedObjectPrefix(share.recipient) == "00G" {
			add(vm.membership(grants, share.recipient, userID, false), share.level)
		} else if grants.superior && vm.currentUserCanSeeUserThroughRoleHierarchy(share.recipient, userID) {
			// The roles above a user have his shares (JgTShares low), on a
			// custom object where it grants access that way.
			if !grants.external && (master == "Account" || accountChild(master) || vm.Org.Objects[master].Definition.Metadata["gladeHierarchyAccess"] == "true") {
				level = max(level, share.level)
			} else {
				known = false
			}
		}
	}
	if len(grants.rules) != 0 || grants.viaAccount != nil {
		given, followed := vm.ownerGrants(grants, master, parent)
		level, known = max(level, given), known && followed
	}
	level = max(level, grants.teams[storedRecordIDKey(parent.ID)])
	if grants.internal && accountChild(master) {
		level = max(level, vm.directShares(master, userID)[storedRecordIDKey(parent.ID)])
		if level < recordEdit {
			given, followed := vm.accountGives(grants, master, parent, userID)
			level, known = max(level, given), known && followed
		}
	}
	for _, set := range grants.sets {
		if set.value != "" && storage.IDsEqual(vm.sharingSetValue(parent, set.path), set.value) {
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

// The child setting on an Account rule follows the Account owner, not
// the child owner. Neither a manager nor a rule opens an unlinked Contact.
func (vm *VM) ownerGrants(grants *recordGrants, object string, row storage.Record) (recordLevel, bool) {
	if !vm.ownerRuleApplies(object, row) {
		return recordNone, true
	}
	answer := ownerRuleAnswer{known: true}
	if len(grants.rules) != 0 {
		answer = vm.ownerRuleLevel(grants, row.System.OwnerID)
	}
	if grants.viaAccount != nil {
		ref, _ := vm.storedRecord(object, row).GetField("AccountId")
		if parent, ok := vm.sharingRecord("Account", storage.ID(storageValueIDText(ref))); ok && !parent.System.IsDeleted {
			child := vm.ownerRuleLevel(grants.viaAccount, parent.System.OwnerID)
			answer.level = max(answer.level, child.level)
			answer.known = answer.known && child.known
		}
	}
	return answer.level, answer.known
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
	_, external, known := vm.externalUserSharingModel(master)
	grants.external, grants.internal = external, known && !external
	grants.superior = vm.roleHasSubordinates(vm.currentUserRoleID(userID))
	sets, followed := vm.sharingSetGrants(master)
	grants.sets, grants.unfollowed = sets, !followed
	for _, rule := range vm.Org.Metadata.SharingRules {
		if child, via := strings.CutSuffix(rule.Object, ".AccountId"); via {
			if child == master && rule.Owner && (rule.Level == "Read" || grants.internal && rule.Level == "Edit") {
				follow := vm.followOwnerRule
				if grants.internal {
					follow = vm.followRuleTarget // The Accounts can be public.
				}
				if grant, reached, _ := follow(grants, rule, "Account", userID); reached {
					if grants.viaAccount == nil {
						grants.viaAccount = &recordGrants{}
					}
					grants.viaAccount.rules = append(grants.viaAccount.rules, grant)
				}
			}
			continue
		}
		if object, ok := vm.resolveObjectName(rule.Object); !ok || object != master {
			continue
		}
		if grant, reached, followed := vm.followOwnerRule(grants, rule, master, userID); followed {
			if reached {
				grants.rules = append(grants.rules, grant)
			}
		} else if vm.sharingRuleMayReach(grants, rule, master, userID) {
			grants.unfollowed = true
		}
	}
	if userType := strings.ToLower(vm.currentUserInfoField("UserType", "")); master == "Account" && userType != "cspliteportal" && userType != "guest" {
		grants.children, grants.unfollowedAccounts = make(map[storage.ID]bool), make(map[storage.ID]bool)
		// For an external user, a child opens its Account for its owner, for the
		// roles above him and for the queue that owns it, and a Case for a group
		// that it is shared with (JgTAccounts). Other shares of a child have no
		// row.
		reaches := func(who storage.ID) groupMembership { return vm.reaches(grants, who, userID) }
		for _, child := range []string{"Contact", "Case", "Opportunity"} {
			if grants.internal {
				vm.accountsOfChildren(grants, child, userID)
				continue
			}
			ruled := false
			for _, rule := range vm.Org.Metadata.SharingRules {
				ruled = ruled || strings.EqualFold(rule.Object, child) && vm.sharingRuleMayReach(grants, rule, child, userID)
			}
			shared := func(who storage.ID) bool {
				return child == "Case" && storedObjectPrefix(who) == "00G" && reaches(who) == member
			}
			vm.addAccountsOf(grants.children, child, "", func(who storage.ID) bool { return reaches(who) == member })
			vm.addAccountsOf(grants.children, child+"Share", child+"Id", shared)
			vm.addAccountsOf(grants.unfollowedAccounts, child, "", func(who storage.ID) bool { return ruled || reaches(who) == unknownMember })
			vm.addAccountsOf(grants.unfollowedAccounts, child+"Share", child+"Id", func(who storage.ID) bool { return reaches(who) != notMember && !shared(who) })
		}
		grants.teams = vm.accountTeams(reaches)
	} else if grants.internal && accountChild(master) {
		grants.teams = vm.childTeams(grants, master, userID)
	}
	if pass := vm.recordAccess; pass != nil {
		pass.recordGrants[key] = grants
	}
	return grants
}

// indirectShares collects the live shares of an object that name somebody
// other than the user.
func (vm *VM) indirectShares(object, userID string) map[storage.ID][]indirectShare {
	shares := make(map[storage.ID][]indirectShare)
	vm.eachShare(object, object+"AccessLevel", func(record, recipient storage.ID, level recordLevel) {
		if !storage.IDsEqual(recipient, storage.ID(userID)) {
			shares[record] = append(shares[record], indirectShare{recipient, level})
		}
	})
	return shares
}

// eachShare visits the live Read and Edit shares of an object by the key of
// their record. An owner's own share follows the owner of the record. The level
// field is one of a standard share table; a custom one has its own.
func (vm *VM) eachShare(object, levelField string, visit func(record, recipient storage.ID, level recordLevel)) {
	table, parentField := object+"Share", object+"Id"
	if hasSuffixFold(object, "__c") {
		table, parentField, levelField = object[:len(object)-3]+"__Share", "ParentId", "AccessLevel"
	}
	name, ok := storage.ResolveObjectName(*vm.Org, table)
	if !ok {
		return
	}
	// Glade writes the rows of an owner rule when the record or its owner
	// changes, not when a member leaves the group of the owner. The rule itself
	// answers for them (followOwnerRule).
	// NATIVE ../apextest/testdata/conformance/no_rows_visibility/org.tsv membershipChange isTest 50.0-68.0
	ruled := len(vm.Org.Objects[object].Definition.OwnerSharingRules) != 0
	for _, share := range vm.grantingShares(name, parentField, levelField).rows {
		if ruled && share.rule {
			continue
		}
		visit(share.record, share.recipient, share.level)
	}
}

// directShares are the shares of an object that name the user, by the key of
// their record. The caller must not change the map.
func (vm *VM) directShares(object, userID string) map[storage.ID]recordLevel {
	table, parentField, levelField := object+"Share", object+"Id", object+"AccessLevel"
	if hasSuffixFold(object, "__c") {
		table, parentField, levelField = object[:len(object)-3]+"__Share", "ParentId", "AccessLevel"
	}
	name, ok := storage.ResolveObjectName(*vm.Org, table)
	if !ok {
		return nil
	}
	shares, user := vm.grantingShares(name, parentField, levelField), storage.ID(userID)
	if known, found := shares.direct[user]; found {
		return known
	}
	direct := make(map[storage.ID]recordLevel)
	for _, share := range shares.rows {
		if storage.IDsEqual(share.recipient, user) {
			direct[share.record] = max(direct[share.record], share.level)
		}
	}
	shares.direct[user] = direct
	return direct
}

type grantingShare struct {
	record, recipient storage.ID
	level             recordLevel
	rule              bool
}

type grantingShareRows struct {
	token  storage.RecordsToken
	rows   []grantingShare
	direct map[storage.ID]map[storage.ID]recordLevel // by user, see directShares
}

// grantingShares lists the shares of one table that give access to somebody
// else than the owner. Every record has a share of its owner, so the list is
// kept until the table is written, or for the statement where writes are not
// counted.
func (vm *VM) grantingShares(table, parentField, levelField string) grantingShareRows {
	state := vm.Org.Objects[table]
	token, versioned := state.RecordsToken()
	key := table + "." + levelField
	if known, found := vm.grantingShareRows[key]; found && versioned && known.token == token {
		return known
	}
	pass := vm.recordAccess
	if !versioned && pass != nil {
		if known, found := pass.shareRows[key]; found {
			return known
		}
	}
	var rows []grantingShare
	for _, share := range state.Records {
		if share.System.IsDeleted {
			continue
		}
		cause, _ := share.GetField("RowCause")
		if strings.EqualFold(cause.String, "Owner") {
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
		recipient, _ := share.GetField("UserOrGroupId")
		record, _ := share.GetField(parentField)
		rows = append(rows, grantingShare{storedRecordIDKey(storage.ID(storageValueIDText(record))), storage.ID(storageValueIDText(recipient)), level, strings.EqualFold(cause.String, "Rule")})
	}
	shares := grantingShareRows{token, rows, make(map[storage.ID]map[storage.ID]recordLevel)}
	if versioned {
		if vm.grantingShareRows == nil {
			vm.grantingShareRows = make(map[string]grantingShareRows)
		}
		vm.grantingShareRows[key] = shares
	} else if pass != nil {
		pass.shareRows[key] = shares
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
	group, found := vm.sharingRecord("Group", id)
	if !found || group.System.IsDeleted {
		return unknownMember
	}
	kind, _ := group.GetField("Type")
	bosses := false
	switch strings.ToLower(kind.String) {
	case "role", "roleandsubordinates", "roleandsubordinatesinternal":
		role, _ := group.GetField("RelatedId")
		return vm.roleMembership(grants, kind.String, storage.ID(storageValueIDText(role)), userID)
	case "organization":
		return memberIf(!grants.external)
	case "allcustomerportal", "prmorganization":
		return vm.portalMembership(kind.String)
	case "regular":
		// The roles above a member, unless the group leaves them out.
		include, _ := group.GetField("DoesIncludeBosses")
		bosses = include.Kind != storage.ValueBoolean || include.Boolean
	case "queue":
		if !queue {
			return unknownMember
		}
	default:
		return unknownMember
	}
	regular, answer := strings.EqualFold(kind.String, "Regular"), notMember
	for _, of := range vm.groupMembers().direct[storedRecordIDKey(id)] {
		switch {
		case storage.IDsEqual(of, storage.ID(userID)):
			return member
		case storedObjectPrefix(of) == "00G":
			switch vm.membership(grants, of, userID, false) {
			case member:
				return member
			case unknownMember:
				answer = unknownMember
			case notMember:
				// No row has a group that leaves the roles above its members
				// out, inside a group that includes them.
				if inner, found := vm.sharingRecord("Group", of); bosses && grants.superior && found {
					if include, _ := inner.GetField("DoesIncludeBosses"); include.Kind == storage.ValueBoolean && !include.Boolean {
						answer = unknownMember
					}
				}
			}
		case vm.currentUserCanSeeUserThroughRoleHierarchy(of, userID):
			switch {
			case bosses:
				return member
			case !regular:
				answer = unknownMember // No row has the roles above a member of a queue.
			}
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
		var grant sharingSetGrant
		switch strings.ToLower(set.UserField) {
		case "account":
			grant.value = storage.ID(vm.currentUserContactAccountID())
		case "contact":
			grant.value = storage.ID(strings.TrimSpace(vm.currentUserInfoField("ContactId", "")))
		default:
			return nil, false
		}
		path, ok := vm.sharingSetPath(canonical, set.ObjectField)
		if !ok {
			return nil, false
		}
		grant.path = path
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

// NATIVE sharing_set_paths/org.tsv:2-9. Resolve the fields once per
// access pass. Read the current parent at each hop, even if it is hidden.
func (vm *VM) sharingSetPath(object, fieldPath string) ([]sharingSetStep, bool) {
	if strings.EqualFold(fieldPath, "Id") {
		return nil, true
	}
	fields := strings.Split(fieldPath, ".")
	path := make([]sharingSetStep, len(fields))
	for i, name := range fields {
		def := vm.Org.Objects[object].Definition
		key, field, ok := storage.ResolveFieldDefinition(def, vm.Org.Namespace, name)
		if !ok {
			key, field, ok = storage.ResolveFieldDefinition(def, vm.Org.Namespace, name+"Id")
		}
		if !ok || field.Type != storage.FieldReference {
			return nil, false
		}
		path[i].field = key
		if i+1 < len(fields) {
			if len(field.ReferenceTo) != 1 {
				return nil, false
			}
			object, ok = vm.resolveObjectName(field.ReferenceTo[0])
			if !ok {
				return nil, false
			}
			path[i].target = object
		}
	}
	return path, true
}

func (vm *VM) sharingSetValue(row storage.Record, path []sharingSetStep) storage.ID {
	id := row.ID
	for _, step := range path {
		value, _ := row.GetField(step.field)
		id = storage.ID(storageValueIDText(value))
		if step.target != "" {
			var found bool
			row, found = vm.sharingRecord(step.target, id)
			if !found || row.System.IsDeleted {
				return ""
			}
		}
	}
	return id
}

// sharingRuleMayReach reports a sharing rule that may share a record of the
// object with the user and that no other part of the runtime follows.
func (vm *VM) sharingRuleMayReach(grants *recordGrants, rule storage.SharingRuleTarget, object, userID string) bool {
	if rule.Owner && len(vm.Org.Objects[object].Definition.OwnerSharingRules) != 0 {
		// Loaded whole: currentUserHasOwnerRuleRead, which reads direct members
		// only. A group in a group and a manager of a member are not followed.
		for _, members := range vm.groupMembers().direct {
			for _, who := range members {
				if storedObjectPrefix(who) == "00G" || vm.currentUserCanSeeUserThroughRoleHierarchy(who, userID) {
					return true
				}
			}
		}
		return false
	}
	if rule.Criteria && vm.testContext != nil {
		// Such a rule shares a record when its transaction commits, which a
		// test never does (external_sharing/org.tsv shape S, XfWU__c rule and
		// XfGroupTest site).
		return false
	}
	_, external, _ := vm.externalUserSharingModel(object)
	userType := strings.ToLower(vm.currentUserInfoField("UserType", ""))
	guest := userType == "guest"
	// Customer Community users have no role and are in none of the groups of
	// external users (external_sharing/org.tsv shape S, XfCcATest xfRU).
	roles := external && !guest && userType != "cspliteportal"
	switch strings.ToLower(rule.Kind) {
	case "allinternalusers", "roleandsubordinatesinternal":
		return !external
	case "role":
		return !external && vm.currentUserRoleID(userID) != ""
	case "roleandsubordinates":
		return roles || !external && vm.currentUserRoleID(userID) != ""
	case "allcustomerportalusers", "allpartnerusers", "portalrole", "portalroleandsubordinates", "channelprogramgroup", "channelprogramgroups":
		return roles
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
			child, found := vm.sharingRecord(strings.TrimSuffix(parentField, "Id"), storage.ID(storageValueIDText(id)))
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

func (vm *VM) roleHasSubordinates(role storage.ID) bool {
	if role == "" {
		return false
	}
	for _, other := range vm.Org.Objects["UserRole"].Records {
		if parent, _ := other.GetField("ParentRoleId"); storage.IDsEqual(storage.ID(storageValueIDText(parent)), role) {
			return true
		}
	}
	return false
}
