package vm

import (
	"fmt"
	"hash/fnv"
	"strings"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// Project managed rows only for queries of a share table. Owner and group
// changes (including rollbacks) then need no writes to any share table.
// NATIVE owner_standard_sharing/org.tsv:690,818,1026,1122,1250.
func (vm *VM) orgWithStandardOwnerShares(org *storage.OrgState, table string) *storage.OrgState {
	if !hasSuffixFold(table, "Share") {
		return org
	}
	table, ok := storage.ResolveObjectName(*org, table)
	if !ok {
		return org
	}
	object := strings.TrimSuffix(table, "Share")
	custom := strings.HasSuffix(object, "__")
	if custom {
		// The engine writes the rows of owners, and those of rules that it follows.
		if object += "c"; !vm.hasStandardOwnerRule(object) || len(org.Objects[object].Definition.OwnerSharingRules) != 0 {
			return org
		}
	} else if !storage.StandardOwnerRules(object) {
		return org
	}
	parents := org.Objects[object]
	// Accounts that every user can read or edit have rows for what gives more, and
	// for rules.
	// NATIVE apextest/testdata/conformance/implicit_sharing/org.tsv ShPublicTest RulR, TeaR istest 50.0, 62.0, 67.0, 68.0
	common := map[string]string{"read": "Read", "readwrite": "Edit"}[strings.ToLower(parents.Definition.SharingModel)]
	public := object == "Account" && common != "" && (vm.hasStandardOwnerRule("Account") || len(org.Objects["AccountTeamMember"].Records) != 0)
	if len(parents.Records) == 0 || !public && !strings.EqualFold(parents.Definition.SharingModel, "Private") {
		return org
	}
	shares := org.Objects[table]
	prefix := shares.Definition.KeyPrefix
	if prefix == "" {
		prefix = storage.StandardKeyPrefix(table)
	}
	if custom && prefix == "" {
		prefix = "02c" // of every share table of a custom object
	}
	parentField, levelField := object+"Id", object+"AccessLevel"
	if custom {
		parentField, levelField = "ParentId", "AccessLevel"
	}
	type shareKey struct {
		parent, recipient storage.ID
		cause             string
	}
	existing := make(map[shareKey]bool)
	var legacy map[storage.ID]bool
	for _, row := range shares.Records {
		if row.System.IsDeleted {
			continue
		}
		cause, present := row.GetField("RowCause")
		parent, _ := row.GetField(parentField)
		if !present && storage.IsManualShare(row) {
			// Older stores kept manual shares without RowCause. Preserve
			// their stored rows until transfer removes the legacy shares.
			if legacy == nil {
				legacy = make(map[storage.ID]bool)
			}
			legacy[storedRecordIDKey(storageIDFromValue(parent))] = true
		}
		recipient, _ := row.GetField("UserOrGroupId")
		existing[shareKey{storedRecordIDKey(storageIDFromValue(parent)), storedRecordIDKey(storageIDFromValue(recipient)), cause.String}] = true
	}
	type projection struct {
		grant     ownerRuleGrant
		recipient storage.ID
		level     string
		children  map[string]string
	}
	var rules []projection
	projected := false
	for _, rule := range org.Metadata.SharingRules {
		if child, ok := strings.CutSuffix(rule.Object, ".AccountId"); ok && object == "Account" && projected {
			// Child entries immediately follow the rule that declares them.
			rules[len(rules)-1].children[child+"AccessLevel"] = rule.Level
			continue
		}
		projected = false
		if !strings.EqualFold(rule.Object, object) {
			continue
		}
		grant, valid := vm.ownerRuleSource(rule)
		if !valid {
			continue
		}
		target := vm.ownerRuleRecipient(rule)
		if target == "" {
			continue
		}
		vm.resolveOwnerSource(&grant)
		var children map[string]string
		if object == "Account" {
			children = map[string]string{"ContactAccessLevel": "None", "CaseAccessLevel": "None", "OpportunityAccessLevel": "None"}
		}
		rules = append(rules, projection{grant, target, rule.Level, children})
		projected = true
	}
	records := shares.CloneRecords()
	if records == nil {
		records = make(map[storage.ID]storage.Record)
	}
	add := func(parent, recipient storage.ID, cause, level string, children map[string]string) {
		if public && cause == "Team" && level == "Read" && common == "Edit" ||
			public && level == common && children["ContactAccessLevel"] == "None" && children["CaseAccessLevel"] == "None" && children["OpportunityAccessLevel"] == "None" {
			return
		}
		key := shareKey{storedRecordIDKey(parent), storedRecordIDKey(recipient), cause}
		if existing[key] {
			return
		}
		existing[key] = true
		id := managedShareID(prefix, string(key.parent), string(key.recipient), cause)
		for i := 1; ; i++ {
			_, short := records[id]
			_, long := records[storage.ID(storage.ID18(string(id)))]
			if !short && !long {
				break
			}
			id = managedShareID(prefix, string(id), fmt.Sprint(i), cause)
		}
		fields := map[string]storage.Value{parentField: storage.IDValue(parent), "UserOrGroupId": storage.IDValue(recipient), "RowCause": storage.StringValue(cause), levelField: storage.StringValue(level)}
		for field, access := range children {
			fields[field] = storage.StringValue(access)
		}
		records[id] = storage.Record{Object: table, ID: id, Fields: fields}
	}
	for _, parent := range parents.Records {
		if parent.System.IsDeleted || parent.System.OwnerID == "" {
			continue
		}
		if !custom && !public && !legacy[storedRecordIDKey(parent.ID)] {
			add(parent.ID, parent.System.OwnerID, "Owner", "All", nil)
		}
		for _, rule := range rules {
			if vm.ownerIn(rule.grant, parent.System.OwnerID) == member {
				add(parent.ID, rule.recipient, "Rule", rule.level, rule.children)
			}
		}
	}
	vm.teamShares(org, object, func(record, recipient storage.ID, level string, children map[string]string) {
		if parent, found := vm.sharingRecord(object, record); found && !parent.System.IsDeleted {
			add(parent.ID, recipient, "Team", level, children)
		}
	})
	if object == "Account" && !public {
		vm.implicitParentShares(org, func(account, recipient storage.ID) {
			if parent, found := vm.sharingRecord("Account", account); found && !parent.System.IsDeleted && !storage.IDsEqual(parent.System.OwnerID, recipient) {
				add(parent.ID, recipient, "ImplicitParent", "Read", map[string]string{"ContactAccessLevel": "None", "CaseAccessLevel": "None", "OpportunityAccessLevel": "None"})
			}
		})
	}
	view := org.CloneObjectsShallow(0)
	shares.SetRecords(records)
	shares.Indexes = nil
	view.Objects[table] = shares
	return &view
}

// teamShares visits the share rows of the team of an Account, an Opportunity or a
// Case.
// NATIVE apextest/testdata/conformance/implicit_sharing/org.tsv ShMoreTest TeaR, OppR, CasR istest 62.0
func (vm *VM) teamShares(org *storage.OrgState, object string, visit func(record, recipient storage.ID, level string, children map[string]string)) {
	table, parent, user := "", object+"Id", "UserId"
	switch object {
	case "Account":
		table = "AccountTeamMember"
	case "Opportunity":
		table = "OpportunityTeamMember"
	case "Case":
		table, parent, user = "CaseTeamMember", "ParentId", "MemberId"
	default:
		return
	}
	for _, row := range org.Objects[table].Records {
		if row.System.IsDeleted {
			continue
		}
		who, _ := row.GetField(user)
		if storedObjectPrefix(storageIDFromValue(who)) != "005" {
			continue
		}
		from := row
		field := object + "AccessLevel"
		if object == "Case" {
			role, _ := row.GetField("TeamRoleId")
			from, _ = vm.sharingRecord("CaseTeamRole", storageIDFromValue(role))
			field = "AccessLevel"
		}
		level := teamAccess(from, field, "Read")
		var children map[string]string
		if object == "Account" {
			children = make(map[string]string)
			for _, child := range []string{"ContactAccessLevel", "CaseAccessLevel", "OpportunityAccessLevel"} {
				children[child] = teamAccess(row, child, "None")
			}
		}
		if level != "None" {
			record, _ := row.GetField(parent)
			visit(storageIDFromValue(record), storageIDFromValue(who), level, children)
		}
	}
}

func teamAccess(row storage.Record, field, missing string) string {
	if access, _ := row.GetField(field); access.String != "" {
		return access.String
	}
	return missing
}

// implicitParentShares visits the Accounts that the shares of their private
// Contacts, Cases and Opportunities open, those of the owners included.
// NATIVE apextest/testdata/conformance/implicit_sharing/org.tsv ShMoreTest ConR, CasR, OppR, OwnR istest 62.0
func (vm *VM) implicitParentShares(org *storage.OrgState, visit func(account, recipient storage.ID)) {
	for _, child := range []string{"Contact", "Case", "Opportunity"} {
		if !strings.EqualFold(strings.TrimSpace(org.Objects[child].Definition.SharingModel), "Private") {
			continue
		}
		for _, share := range vm.orgWithStandardOwnerShares(org, child+"Share").Objects[child+"Share"].Records {
			if share.System.IsDeleted {
				continue
			}
			id, _ := share.GetField(child + "Id")
			row, found := vm.sharingRecord(child, storageIDFromValue(id))
			if !found || row.System.IsDeleted {
				continue
			}
			account, _ := row.GetField("AccountId")
			recipient, _ := share.GetField("UserOrGroupId")
			if account := storageIDFromValue(account); account != "" && recipient.Kind != storage.ValueNull {
				visit(account, storageIDFromValue(recipient))
			}
		}
	}
}

// Keep projected identities stable when an unrelated record changes.
func managedShareID(prefix, parent, target, cause string) storage.ID {
	h := fnv.New64a()
	fmt.Fprintf(h, "%s/%s/%s", parent, target, cause)
	return storage.ID(fmt.Sprintf("%s%012x", prefix, h.Sum64()&0xffffffffffff))
}

func (vm *VM) ownerRuleRecipient(rule storage.SharingRuleTarget) storage.ID {
	switch kind := strings.ToLower(rule.Kind); kind {
	case "group":
		return vm.publicGroupNamed(rule.Name)
	case "role", "roleandsubordinates", "roleandsubordinatesinternal":
		role := vm.roleNamed(rule.Name)
		if role == "" {
			return ""
		}
		for id, group := range vm.Org.Objects["Group"].Records {
			if !group.System.IsDeleted && strings.EqualFold(group.Fields["Type"].String, kind) && storage.IDsEqual(storageIDFromValue(group.Fields["RelatedId"]), role) {
				return id
			}
		}
		// Project roles need not have a stored Group row.
		return managedShareID("00G", string(role), kind, "Role")
	}
	return ""
}

func (vm *VM) orgWithShareJoins(org *storage.OrgState, where *soql.Condition) *storage.OrgState {
	if where == nil {
		return org
	}
	if inner := where.Subquery; inner != nil {
		org = vm.orgWithStandardOwnerShares(org, inner.Object)
	}
	for i := range where.And {
		org = vm.orgWithShareJoins(org, &where.And[i])
	}
	for i := range where.Or {
		org = vm.orgWithShareJoins(org, &where.Or[i])
	}
	return org
}
