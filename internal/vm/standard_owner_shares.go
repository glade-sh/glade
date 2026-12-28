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
	if !storage.StandardOwnerRules(object) {
		return org
	}
	parents := org.Objects[object]
	if len(parents.Records) == 0 || !strings.EqualFold(parents.Definition.SharingModel, "Private") {
		return org
	}
	shares := org.Objects[table]
	prefix := shares.Definition.KeyPrefix
	if prefix == "" {
		prefix = storage.StandardKeyPrefix(table)
	}
	parentField, levelField := object+"Id", object+"AccessLevel"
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
		if cause.String != "Owner" && cause.String != "Rule" {
			continue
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
			last := &rules[len(rules)-1]
			if last.children == nil {
				last.children = make(map[string]string)
			}
			last.children[child+"AccessLevel"] = rule.Level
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
		rules = append(rules, projection{grant, target, rule.Level, nil})
		projected = true
	}
	records := shares.CloneRecords()
	if records == nil {
		records = make(map[storage.ID]storage.Record)
	}
	add := func(parent, recipient storage.ID, cause, level string, children map[string]string) {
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
		if !legacy[storedRecordIDKey(parent.ID)] {
			add(parent.ID, parent.System.OwnerID, "Owner", "All", nil)
		}
		for _, rule := range rules {
			if vm.ownerIn(rule.grant, parent.System.OwnerID) == member {
				add(parent.ID, rule.recipient, "Rule", rule.level, rule.children)
			}
		}
	}
	view := org.CloneObjectsShallow(0)
	shares.SetRecords(records)
	shares.Indexes = nil
	view.Objects[table] = shares
	return &view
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
