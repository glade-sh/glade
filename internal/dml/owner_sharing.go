package dml

import (
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// Native owner-rule captures cover Private custom objects, their Owner row,
// and Read rules whose source public groups contain the owner directly.
// Other sharing models, nested/role membership and membership-change-triggered
// recalculation are separate boundaries; this does not grant recipient access.
func privateOwnerShareObject(org *storage.OrgState, definition storage.ObjectDefinition) (string, bool) {
	if definition.SharingModel != "Private" {
		return "", false
	}
	return generatedShareObject(org, definition)
}

func generatedShareObject(org *storage.OrgState, definition storage.ObjectDefinition) (string, bool) {
	if org == nil || !strings.HasSuffix(strings.ToLower(definition.APIName), "__c") || storage.IsCustomSettingDefinition(definition) || storage.IsCustomMetadataDefinition(definition) {
		return "", false
	}
	name, ok := storage.ResolveObjectName(*org, definition.APIName[:len(definition.APIName)-3]+"__Share")
	if !ok {
		return "", false
	}
	share := org.Objects[name].Definition
	return name, share.Metadata["kind"] == "generatedShare" && strings.EqualFold(share.Metadata["parentObject"], definition.APIName)
}

// ReconcileOwnerShares brings the owner share rows of one record in line
// with its stored owner, as a change of owner through DML does. The host uses
// it when it replays or unwinds a stored owner change outside a DML save.
// The share writes go to journal, so a rollback of the statement or savepoint
// that made them reverts them with the owner.
func ReconcileOwnerShares(org *storage.OrgState, journal *storage.IsolationJournal, objectName string, id storage.ID) error {
	if org == nil {
		return nil
	}
	engine := NewEngine(org)
	engine.IsolationJournal = journal
	err := engine.reconcilePrivateOwnerShares(objectName, id)
	org.IDSequences = maxSequences(org.IDSequences, engine.IDs.Sequences)
	return err
}

func (e *Engine) reconcilePrivateOwnerShares(objectName string, parentID storage.ID) error {
	object := e.Org.Objects[objectName]
	shareName, ok := privateOwnerShareObject(e.Org, object.Definition)
	if !ok {
		return nil
	}
	_, parent, ok := storage.LookupRecordByID(object.Records, parentID)
	if !ok || parent.System.IsDeleted || !strings.HasPrefix(string(parent.System.OwnerID), "005") {
		return nil
	}
	type grant struct {
		cause, access string
		recipient     storage.ID
	}
	wanted := map[string]grant{"Owner": {cause: "Owner", access: "All", recipient: parent.System.OwnerID}}
	managedTargets := make(map[storage.ID]bool)
	// Project each supported direct-group rule independently. The share target
	// is the identity of a Rule row, so rules targeting the same group coalesce.
	for _, rule := range object.Definition.OwnerSharingRules {
		if rule.AccessLevel != "Read" {
			continue
		}
		source := e.directSharingGroup(rule.SourceGroup)
		target := e.directSharingGroup(rule.TargetGroup)
		if source == "" || target == "" {
			continue
		}
		managedTargets[target] = true
		if e.ownerIsDirectGroupMember(source, parent.System.OwnerID) {
			wanted["Rule:"+string(target)] = grant{cause: "Rule", access: "Read", recipient: target}
		}
	}
	share := e.Org.Objects[shareName]
	ids := make([]storage.ID, 0)
	for id, row := range share.Records {
		p, _ := row.GetField("ParentId")
		if !row.System.IsDeleted && storage.IDsEqual(idFromStorageValue(p), parentID) {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	type change struct {
		id             storage.ID
		old            storage.Record
		next           storage.Record
		remove, insert bool
	}
	changes := make([]change, 0)
	for _, id := range ids {
		row := share.Records[id]
		cause, _ := row.GetField("RowCause")
		recipient, _ := row.GetField("UserOrGroupId")
		key := ""
		if cause.String == "Owner" {
			key = "Owner"
		} else if cause.String == "Rule" {
			for target := range managedTargets {
				if storage.IDsEqual(target, idFromStorageValue(recipient)) {
					key = "Rule:" + string(target)
					break
				}
			}
		}
		if key == "" {
			continue
		} // Manual and unrelated managed shares remain untouched.
		desired, keep := wanted[key]
		sameRecipient := storage.IDsEqual(idFromStorageValue(recipient), desired.recipient)
		// A new owner gets a new share row, with its own Id.
		if !keep || (key == "Owner" && !sameRecipient) {
			changes = append(changes, change{id: id, old: row, remove: true})
			continue
		}
		delete(wanted, key)
		access, _ := row.GetField("AccessLevel")
		if sameRecipient && access.String == desired.access {
			continue
		}
		next := row.Clone()
		next.Fields["UserOrGroupId"] = storage.IDValue(desired.recipient)
		next.Fields["AccessLevel"] = storage.StringValue(desired.access)
		changes = append(changes, change{id: id, old: row, next: next})
	}
	keys := make([]string, 0, len(wanted))
	for key := range wanted {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		desired := wanted[key]
		e.recordJournalSequence(shareName)
		var id storage.ID
		for {
			next, err := e.IDs.Next(shareName)
			if err != nil {
				return err
			}
			id = next
			if _, _, exists := storage.LookupRecordByID(share.Records, id); !exists {
				break
			}
		}
		row := storage.Record{Object: shareName, ID: id, Fields: map[string]storage.Value{"ParentId": storage.IDValue(parentID), "UserOrGroupId": storage.IDValue(desired.recipient), "RowCause": storage.StringValue(desired.cause), "AccessLevel": storage.StringValue(desired.access)}}
		changes = append(changes, change{id: id, next: row, insert: true})
	}
	if len(changes) == 0 {
		return nil
	}
	storage.EnsureMutableObjectRecords(e.Org, shareName)
	share = e.Org.Objects[shareName]
	if share.Records == nil {
		share.SetRecords(make(map[storage.ID]storage.Record))
	}
	for _, change := range changes {
		if e.IsolationJournal != nil {
			if change.insert {
				e.IsolationJournal.RecordInsert(shareName, change.id)
			} else {
				e.IsolationJournal.RecordUpdate(shareName, change.id, change.old)
			}
		}
		if change.remove {
			share.DeleteRecord(change.id)
		} else {
			share.PutRecord(change.id, change.next)
		}
	}
	share.Indexes = nil
	e.Org.Objects[shareName] = share
	return nil
}

func (e *Engine) directSharingGroup(developerName string) storage.ID {
	for _, group := range e.Org.Objects["Group"].Records {
		if !group.System.IsDeleted && group.Fields["Type"].String == "Regular" && group.Fields["DeveloperName"].String == developerName {
			return group.ID
		}
	}
	return ""
}

func (e *Engine) ownerIsDirectGroupMember(group, owner storage.ID) bool {
	for _, member := range e.Org.Objects["GroupMember"].Records {
		if member.System.IsDeleted {
			continue
		}
		groupID, _ := member.GetField("GroupId")
		userID, _ := member.GetField("UserOrGroupId")
		if storage.IDsEqual(idFromStorageValue(groupID), group) && storage.IDsEqual(idFromStorageValue(userID), owner) {
			return true
		}
	}
	return false
}

// removeManualSharesOnTransfer revokes manual shares on a change of owner.
// When the org keeps manual shares, the new owner's manual share is still removed.
func (e *Engine) removeManualSharesOnTransfer(definition storage.ObjectDefinition, parentID, ownerID storage.ID) {
	if e.Org == nil {
		return
	}
	var shareName, parentField string
	var ok bool
	if storage.StandardOwnerRules(definition.APIName) {
		shareName, ok = storage.ResolveObjectName(*e.Org, definition.APIName+"Share")
		parentField = definition.APIName + "Id"
	} else {
		shareName, ok = generatedShareObject(e.Org, definition)
		parentField = "ParentId"
	}
	if !ok {
		return
	}
	var ids []storage.ID
	for id, row := range e.Org.Objects[shareName].Records {
		parent, _ := row.GetField(parentField)
		if row.System.IsDeleted || !storage.IDsEqual(idFromStorageValue(parent), parentID) || !storage.IsManualShareOrDefault(row) {
			continue
		}
		if e.Org.Metadata.KeepManualSharesOnTransfer {
			recipient, _ := row.GetField("UserOrGroupId")
			if !storage.IDsEqual(idFromStorageValue(recipient), ownerID) {
				continue
			}
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	storage.EnsureMutableObjectRecords(e.Org, shareName)
	share := e.Org.Objects[shareName]
	for _, id := range ids {
		if e.IsolationJournal != nil {
			e.IsolationJournal.RecordUpdate(shareName, id, share.Records[id])
		}
		share.DeleteRecord(id)
	}
	share.Indexes = nil
	e.Org.Objects[shareName] = share
}
