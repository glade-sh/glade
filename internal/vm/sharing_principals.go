package vm

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// Whom a share or an owner sharing rule stands for: public groups with the
// groups in them, roles, and all users of a kind.
//
// NATIVE sharing_grants internal/apextest/testdata/conformance/sharing_grants/org.tsv istest 50.0,62.0,67.0,68.0

// ownerRuleGrant is an owner rule whose target is the user.
type ownerRuleGrant struct {
	kind, name  string // of the owners
	role, queue storage.ID
	group       *ownerGroup
	level       recordLevel
}

type ownerRuleAnswer struct {
	level recordLevel
	known bool
}

// Only build the membership index for objects an owner rule can open.
func (vm *VM) hasStandardOwnerRule(object string) bool {
	if len(vm.Org.Metadata.SharingRules) == 0 {
		return false
	}
	pass := vm.recordAccess
	if pass != nil && pass.ownerRules != nil {
		return pass.ownerRules[object]
	}
	objects := make(map[string]bool)
	for _, rule := range vm.Org.Metadata.SharingRules {
		if rule.Owner {
			objects[strings.TrimSuffix(rule.Object, ".AccountId")] = true
		}
	}
	if pass != nil {
		pass.ownerRules = objects
	}
	return objects[object]
}

// NATIVE owner_rules_more/org.tsv:106-137. A direct manual Edit share
// authorizes field updates independently of the recipient's role.
func (vm *VM) directStandardEdit(object string, id storage.ID, reader string) bool {
	if id == "" || reader == "" || !vm.privateStandardUpdate(object) && !vm.publicReadAccount(object) || object == "Case" {
		return false
	}
	if _, external, known := vm.externalUserSharingModel(object); external || !known {
		return false
	}
	shares := vm.Org.Objects[object+"Share"].Records
	for _, key := range vm.standardShareIDs(object, id) {
		share := shares[key]
		who, _ := share.GetField("UserOrGroupId")
		level, _ := share.GetField(object + "AccessLevel")
		if storage.IDsEqual(storageIDFromValue(who), storage.ID(reader)) && strings.EqualFold(level.String, "Edit") &&
			storage.IsManualShareOrDefault(share) {
			return true
		}
	}
	return false
}

// Only a grant on this record counts. A parent grant, team role or
// hierarchy position is not itself an owner rule on this record.
func (vm *VM) directOwnerRuleLevel(row storage.Record, reader string) recordLevel {
	if !vm.hasStandardOwnerRule(row.Object) || !vm.ownerRuleApplies(row.Object, row) {
		return recordNone
	}
	grants := vm.recordGrantsOf(row.Object, reader)
	if !grants.internal || len(grants.rules) == 0 {
		return recordNone
	}
	return vm.ownerRuleLevel(grants, row.System.OwnerID).level
}

// NATIVE owner_rules_more/org.tsv:106-137,186-249. User mode checks
// transfer authority separately. A system-mode change to the reader alone
// can succeed with Read even when an ordinary field update cannot.
// Salesforce refuses a partial update that names even the present owner, for a user
// with Edit only, on committed records (capture ShDelTest noRole, see RUN-FACTS.txt of
// implicit_sharing). A record that a test makes does not follow that:
// TestPrivateCaseUserModeTransferNativeConformance.
func (vm *VM) ownerChangeAllowed(row, change storage.Record, reader, mode string, edit bool) bool {
	if change.System.OwnerID == "" || storage.IDsEqual(change.System.OwnerID, row.System.OwnerID) ||
		!strings.EqualFold(strings.TrimSpace(vm.objectSharingModel(row.Object)), "Private") {
		return edit
	}
	if mode == "SYSTEM_MODE" && !edit && len(change.Fields) == 0 && len(change.ExplicitNulls) == 0 {
		if storage.IDsEqual(change.System.OwnerID, storage.ID(reader)) && vm.directOwnerRuleLevel(row, reader) >= recordRead {
			return true
		}
		return vm.userTransferOnQueueObject(row, change.System.OwnerID)
	}
	if mode == "USER_MODE" && edit && (vm.hasPrivateCaseSharing(row.Object) ||
		vm.directOwnerRuleLevel(row, reader) == recordEdit || vm.directStandardEdit(row.Object, row.ID, reader) ||
		vm.directCustomShare(row.Object, row.ID, reader).manualEdit) {
		return vm.currentUserCanWriteRecord(row.Object, row, reader, "transfer")
	}
	return edit
}

// NATIVE transfer_rights/org.tsv:4-9 and owner_rules_more/org.tsv:146-177.
// On a queue-ownable object an internal user can transfer a private
// record between users in system mode without editing its other fields.
func (vm *VM) userTransferOnQueueObject(row storage.Record, newOwner storage.ID) bool {
	if !vm.privateStandardUpdate(row.Object) && !vm.customObject(row.Object) {
		return false
	}
	owner := vm.Org.Objects[row.Object].Definition.Fields["OwnerId"]
	if !slices.Contains(owner.ReferenceTo, "Group") || !slices.Contains(owner.ReferenceTo, "User") {
		return false
	}
	if _, external, known := vm.externalUserSharingModel(row.Object); external || !known {
		return false
	}
	for _, id := range []storage.ID{row.System.OwnerID, newOwner} {
		if user, found := vm.sharingRecord("User", id); !found || user.System.IsDeleted {
			return false
		}
	}
	return true
}

// internalGrant supplements the direct shares of a private record.
func (vm *VM) internalGrant(object string, record storage.Record, userID string, update bool) recordLevel {
	if vm == nil || vm.Org == nil || userID == "" || record.ID == "" {
		return recordNone
	}
	canonical, ok := vm.resolveObjectName(object)
	if !ok || !strings.EqualFold(strings.TrimSpace(vm.Org.Objects[canonical].Definition.SharingModel), "Private") && !vm.publicReadAccount(canonical) {
		return recordNone
	}
	if vm.directStandardEdit(canonical, record.ID, userID) {
		return recordEdit
	}
	if accountChild(canonical) {
		if !vm.recordGrantsOf(canonical, userID).internal {
			return recordNone
		}
	} else if canonical != "Account" && storage.StandardOwnerRules(canonical) {
		var grants *recordGrants
		// A group or role share and a queue owner can grant a read without a rule.
		indirect := len(vm.Org.Objects[canonical+"Share"].Records) != 0 || storedObjectPrefix(record.System.OwnerID) == "00G"
		if vm.hasStandardOwnerRule(canonical) || !update && indirect {
			grants = vm.recordGrantsOf(canonical, userID)
			if !grants.internal {
				return recordNone
			}
		} else if len(vm.Org.Objects["UserRole"].Records) == 0 || vm.currentUserRoleID(userID) == "" {
			return recordNone
		} else if _, external, known := vm.externalUserSharingModel(canonical); external || !known {
			return recordNone
		}
		if (grants == nil || grants.superior) && vm.currentUserCanSeeUserThroughRoleHierarchy(record.System.OwnerID, userID) && vm.ownerRuleApplies(canonical, record) {
			return recordEdit
		}
		if grants == nil {
			return recordNone
		}
		if update {
			level, _ := vm.ownerGrants(grants, canonical, record)
			return level
		}
	} else if canonical != "Account" && !hasSuffixFold(canonical, "__c") || !vm.recordGrantsOf(canonical, userID).internal {
		return recordNone
	}
	level, _ := vm.furtherGrant(canonical, vm.storedRecord(canonical, record), userID)
	return level
}

// publicReadAccount reports that every user can read the Accounts. A share, a team
// or a rule can still give Edit on one.
// NATIVE apextest/testdata/conformance/implicit_sharing/org.tsv ShPublicTest istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) publicReadAccount(object string) bool {
	return object == "Account" && strings.EqualFold(strings.TrimSpace(vm.objectSharingModel("Account")), "Read")
}

func (vm *VM) ownerRuleApplies(object string, row storage.Record) bool {
	if object != "Contact" {
		return true
	}
	account, _ := vm.storedRecord("Contact", row).GetField("AccountId")
	return storageValueIDText(account) != ""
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
		role = vm.parentRoleID(role)
		if role != "" && storage.IDsEqual(role, above) {
			return true
		}
	}
	return false
}

func (vm *VM) parentRoleID(role storage.ID) storage.ID {
	if role == "" {
		return ""
	}
	record, found := vm.sharingRecord("UserRole", role)
	if !found {
		return ""
	}
	parent, _ := record.GetField("ParentRoleId")
	return storedRecordIDKey(storage.ID(storageValueIDText(parent)))
}

// accountTeams are the Accounts that the team of an Account opens for its
// member and for the roles above the member (JgTAccounts team, teamEdit, teamLow).
func (vm *VM) accountTeams(reaches func(storage.ID) groupMembership) map[storage.ID]recordLevel {
	return vm.teamLevels("AccountTeamMember", "AccountId", "UserId", reaches, func(row storage.Record) recordLevel {
		access, _ := row.GetField("AccountAccessLevel")
		if strings.EqualFold(access.String, "Edit") {
			return recordEdit
		}
		return recordRead
	})
}

// teamLevels are the levels of the live rows of a team table that name the
// reader, by the key of their record.
func (vm *VM) teamLevels(table, parentField, userField string, reaches func(storage.ID) groupMembership, levelOf func(storage.Record) recordLevel) map[storage.ID]recordLevel {
	teams := make(map[storage.ID]recordLevel)
	for _, row := range vm.Org.Objects[table].Records {
		who, _ := row.GetField(userField)
		if row.System.IsDeleted || reaches(storage.ID(storageValueIDText(who))) != member {
			continue
		}
		record, _ := row.GetField(parentField)
		key := storedRecordIDKey(storage.ID(storageValueIDText(record)))
		if level := levelOf(row); level != recordNone {
			teams[key] = max(teams[key], level)
		}
	}
	return teams
}

// ownerRuleSource is shared by record access and the share table.
func (vm *VM) ownerRuleSource(rule storage.SharingRuleTarget) (grant ownerRuleGrant, ok bool) {
	if !rule.Owner {
		return grant, false
	}
	grant.kind, grant.name = strings.ToLower(rule.FromKind), rule.FromName
	switch strings.ToLower(rule.Level) {
	case "read":
		grant.level = recordRead
	case "edit":
		grant.level = recordEdit
	default:
		return grant, false
	}
	switch grant.kind {
	case "queue", "group", "role", "roleandsubordinates", "roleandsubordinatesinternal", "allinternalusers":
		return grant, true
	}
	return grant, false
}

func (vm *VM) resolveOwnerSource(grant *ownerRuleGrant) {
	if strings.HasPrefix(grant.kind, "role") {
		grant.role = vm.roleNamed(grant.name)
	}
	if grant.kind == "queue" {
		for _, g := range vm.Org.Objects["Group"].Records {
			if !g.System.IsDeleted && strings.EqualFold(g.Fields["Type"].String, "Queue") && strings.EqualFold(g.Fields["DeveloperName"].String, grant.name) {
				grant.queue = g.ID
				break
			}
		}
	}
	if grant.kind == "group" {
		if id := vm.publicGroupNamed(grant.name); id != "" {
			grant.group = vm.ownerGroup(id)
		}
	}
}

// Resolve a source only when the target reaches this reader.
func (vm *VM) followOwnerRule(grants *recordGrants, rule storage.SharingRuleTarget, object, userID string) (grant ownerRuleGrant, reached, followed bool) {
	model := vm.Org.Objects[object].Definition.SharingModel
	if grants.external {
		model = vm.externalSharingModel(object)
	}
	if !strings.EqualFold(strings.TrimSpace(model), "Private") && !(grants.internal && vm.publicReadAccount(object)) || !storage.StandardOwnerRules(object) && !vm.customObject(object) {
		return grant, false, false
	}
	return vm.followRuleTarget(grants, rule, object, userID)
}

// followRuleTarget is followOwnerRule for any sharing model.
func (vm *VM) followRuleTarget(grants *recordGrants, rule storage.SharingRuleTarget, _, userID string) (grant ownerRuleGrant, reached, followed bool) {
	grant, valid := vm.ownerRuleSource(rule)
	if !valid {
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
	if target == member {
		vm.resolveOwnerSource(&grant)
	}
	return grant, target == member, target != unknownMember
}

func (vm *VM) publicGroupNamed(name string) storage.ID {
	pass := vm.recordAccess
	if pass != nil && pass.publicGroups != nil {
		return pass.publicGroups[strings.ToLower(name)]
	}
	groups := make(map[string]storage.ID)
	for _, group := range vm.Org.Objects["Group"].Records {
		if !group.System.IsDeleted && strings.EqualFold(group.Fields["Type"].String, "Regular") {
			groups[strings.ToLower(group.Fields["DeveloperName"].String)] = group.ID
		}
	}
	if pass != nil {
		pass.publicGroups = groups
	}
	return groups[strings.ToLower(name)]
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
	if storedObjectPrefix(owner) == "005" || storedObjectPrefix(owner) == "00G" {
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
	// NATIVE owner_rules_more/org.tsv:138-145,178-185. The rule must
	// name the owning queue itself.
	if rule.kind == "queue" {
		return memberIf(rule.queue != "" && storage.IDsEqual(rule.queue, owner))
	}
	if storedObjectPrefix(owner) == "00G" {
		return notMember
	}
	switch rule.kind {
	case "allinternalusers":
		user, found := vm.sharingRecord("User", owner)
		if !found {
			return unknownMember
		}
		if contact, _ := user.GetField("ContactId"); storageValueIDText(contact) != "" {
			return notMember // external_sharing/org.tsv shape S, XfCcpATest xfRU mate
		}
		return member
	case "group":
		if rule.group == nil {
			return unknownMember
		}
		if rule.group.users[storedRecordIDKey(owner)] {
			return member
		}
		if rule.group.unknown || rule.group.superiors[storedRecordIDKey(vm.storedUserRoleID(owner))] {
			return unknownMember
		}
		return notMember
	}
	role, own := rule.role, vm.storedUserRoleID(owner)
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

// direct stores each member by its case-sensitive identity. Keep the original
// ID for user and role lookups. The index is shared by all readers in a pass.
type groupMemberIndex struct {
	direct map[storage.ID]map[storage.ID]storage.ID
	owners map[storage.ID]*ownerGroup
}

func (vm *VM) groupMembers() *groupMemberIndex {
	pass := vm.recordAccess
	if pass != nil && pass.groups != nil {
		return pass.groups
	}
	index := &groupMemberIndex{direct: make(map[storage.ID]map[storage.ID]storage.ID), owners: make(map[storage.ID]*ownerGroup)}
	if pass != nil {
		pass.groups = index
		pass.groupMemberScans++
	}
	for _, row := range vm.Org.Objects["GroupMember"].Records {
		if row.System.IsDeleted {
			continue
		}
		group, ok := row.GetField("GroupId")
		if !ok {
			continue
		}
		key := storedRecordIDKey(storage.ID(storageValueIDText(group)))
		if index.direct[key] == nil {
			index.direct[key] = make(map[storage.ID]storage.ID)
		}
		if value, ok := row.GetField("UserOrGroupId"); ok {
			id := storage.ID(storageValueIDText(value))
			index.direct[key][storedRecordIDKey(id)] = id
		}
	}
	return index
}

// Expand each source once, including cycles. A role above a member and
// an unsupported nested group still leave the answer unknown.
type ownerGroup struct {
	users, superiors map[storage.ID]bool
	unknown          bool
}

func (vm *VM) ownerGroup(id storage.ID) *ownerGroup {
	index := vm.groupMembers()
	key := storedRecordIDKey(id)
	if known := index.owners[key]; known != nil {
		return known
	}
	source := &ownerGroup{users: make(map[storage.ID]bool), superiors: make(map[storage.ID]bool)}
	index.owners[key] = source
	seen := make(map[storage.ID]bool)
	var visit func(storage.ID)
	visit = func(group storage.ID) {
		if seen[group] {
			return
		}
		seen[group] = true
		for member, of := range index.direct[group] {
			if storedObjectPrefix(of) == "00G" {
				nested, ok := vm.sharingRecord("Group", of)
				if ok && !nested.System.IsDeleted && strings.EqualFold(nested.Fields["Type"].String, "Queue") {
					continue
				}
				if !ok || nested.System.IsDeleted || !strings.EqualFold(nested.Fields["Type"].String, "Regular") {
					source.unknown = true
					continue
				}
				visit(member)
				continue
			}
			source.users[member] = true
			role := storedRecordIDKey(vm.storedUserRoleID(of))
			for role = vm.parentRoleID(role); role != "" && !source.superiors[role]; role = vm.parentRoleID(role) {
				source.superiors[role] = true
			}
		}
	}
	visit(key)
	return source
}
