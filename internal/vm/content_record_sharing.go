package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// Attachment views honor the privacy of legacy child records in either query
// mode. User-mode child queries also apply the usual sharing check.
func (vm *VM) attachmentViewSourceVisible(objectName string, record storage.Record, userID string) bool {
	switch strings.ToLower(objectName) {
	case "note", "attachment":
		if privateLegacyContent(record) {
			return userID != "" && storage.IDsEqual(record.System.OwnerID, storage.ID(userID)) ||
				vm.currentUserBypassesRecordSharing() ||
				vm.currentUserObjectRecordGrant(objectName, "PermissionsViewAllRecords", "PermissionsModifyAllRecords")
		}
	}
	return true
}

func privateLegacyContent(record storage.Record) bool {
	value, ok := record.GetField("IsPrivate")
	return ok && value.Kind == storage.ValueBoolean && value.Boolean
}

// Legacy content and file links inherit read access through a visible record.
// Fetch the stored row because a direct SOQL projection may omit its lookup
// and privacy fields. Keep ordinary sharing for non-private records where the
// parent or link grants no additional access.
func (vm *VM) contentRecordReadPolicy(objectName string, record storage.Record, userID string, allowRecordFileLinks bool, links *contentDocumentLinkLookup) (bool, bool) {
	if parent, found := vm.projectedFeedParent(objectName, record.ID); found {
		return !parent.System.IsDeleted && vm.userModeRecordVisible(parent.Object, parent, userID), true
	}
	switch strings.ToLower(objectName) {
	case "note", "attachment":
		if stored, found := vm.findOrgRecord(objectName, record.ID); found {
			record = stored
		}
		if privateLegacyContent(record) {
			return storage.IDsEqual(record.System.OwnerID, storage.ID(userID)), true
		}
		parentID, _ := record.GetField("ParentId")
		if vm.contentParentReadable(storage.ID(storageValueIDText(parentID)), userID) {
			return true, true
		}
	case "feeditem":
		// An Id projection omits the post's parent and visibility.
		post, found := vm.findOrgRecord(objectName, record.ID)
		if !found || recordFeedIsInternal(post) && vm.currentUserIsExternalFeedReader() {
			return false, true
		}
		parentID := storageIDFromValueOrString(post, "ParentId")
		parentName, _ := vm.sObjectNameForID(string(parentID))
		return !strings.EqualFold(parentName, objectName) && vm.contentParentReadable(parentID, userID), true
	case "contentdocumentlink":
		if stored, found := vm.findOrgRecord(objectName, record.ID); found {
			record = stored
		}
		if vm.contentDocumentLinkGrantsRead(record, userID) {
			return true, true
		}
	case "contentversion":
		if stored, found := vm.findOrgRecord(objectName, record.ID); found {
			record = stored
		}
		if storage.IDsEqual(record.System.OwnerID, storage.ID(userID)) {
			return true, true
		}
		document, _ := record.GetField("ContentDocumentId")
		if vm.contentDocumentHasReadableLink(storage.ID(storageValueIDText(document)), userID, true, links) {
			return true, true
		}
	case "contentdocument":
		if record.System.OwnerID == "" || storage.IDsEqual(record.System.OwnerID, storage.ID(userID)) {
			return true, true
		}
		if vm.contentDocumentHasReadableLink(record.ID, userID, allowRecordFileLinks, links) {
			return true, true
		}
	default:
		if !hasSuffixFold(objectName, "Feed") {
			return false, false
		}
		feedName, ok := storage.ResolveKnownStandardObjectName(objectName)
		if !ok {
			return false, false
		}
		view := vm.Org.Objects[feedName]
		parentName, ok := storage.StandardRecordFeedParent(feedName, view.Definition.Fields["ParentId"])
		if !ok {
			return false, false
		}
		// A projection can omit ParentId for either stored feed rows or
		// rows synthesized from FeedItem.
		parentID, ok := record.GetField("ParentId")
		if !ok {
			_, stored, found := storage.LookupRecordByID(view.Records, record.ID)
			if !found {
				_, stored, _ = storage.LookupRecordByID(vm.Org.Objects["FeedItem"].Records, record.ID)
			}
			parentID, _ = stored.GetField("ParentId")
		}
		readable := vm.contentParentReadable(storage.ID(storageValueIDText(parentID)), userID)
		if parentName == "User" || parentName == "CollaborationGroup" {
			return readable, readable
		}
		return readable, true
	}
	return false, false
}

// G5-26: a record-linked file is queryable when every disjunct restricts
// ContentDocument.Id. An OR branch that only names a title disables the grant
// even for the file named by another branch.
func contentDocumentQueryAllowsRecordLinks(query soql.Query) bool {
	return strings.EqualFold(query.Object, "ContentDocument") && soqlConditionConstrainsID(query.Where)
}

func soqlConditionConstrainsID(where *soql.Condition) bool {
	if where == nil || where.Not {
		return false
	}
	for i := range where.And {
		if soqlConditionConstrainsID(&where.And[i]) {
			return true
		}
	}
	if len(where.Or) > 0 {
		for i := range where.Or {
			if !soqlConditionConstrainsID(&where.Or[i]) {
				return false
			}
		}
		return true
	}
	return where.Formula == nil && where.Subquery == nil && strings.EqualFold(where.Field, "Id") &&
		(where.Op == "=" || where.Op == "IN")
}

// contentDocumentLinkLookup groups unindexed links once for a read-only query.
// It stays local to the query so DML and fixture changes need no invalidation.
type contentDocumentLinkLookup struct {
	byDocument map[storage.ID][]storage.ID
}

func (lookup *contentDocumentLinkLookup) candidates(links storage.ObjectState, documentID storage.ID) []storage.ID {
	if ids, indexed := storage.LookupIndex(links, "ContentDocumentId", storage.IDValue(documentID)); indexed {
		return ids
	}
	if lookup.byDocument == nil {
		lookup.byDocument = make(map[storage.ID][]storage.ID)
		for id, link := range links.Records {
			document, _ := link.GetField("ContentDocumentId")
			key := storage.IDIndexKey(storage.ID(storageValueIDText(document)))
			if key != "" && !link.System.IsDeleted {
				lookup.byDocument[key] = append(lookup.byDocument[key], id)
			}
		}
	}
	return lookup.byDocument[storage.IDIndexKey(documentID)]
}

func (vm *VM) contentDocumentHasReadableLink(documentID storage.ID, userID string, allowRecordFileLinks bool, lookup *contentDocumentLinkLookup) bool {
	if lookup == nil {
		lookup = &contentDocumentLinkLookup{}
	}
	matches := func(link storage.Record) bool {
		linkedDocument, _ := link.GetField("ContentDocumentId")
		if !storage.IDsEqual(storage.ID(storageValueIDText(linkedDocument)), documentID) {
			return false
		}
		entity, _ := link.GetField("LinkedEntityId")
		directShare := storage.IDsEqual(storage.ID(storageValueIDText(entity)), storage.ID(userID))
		if directShare && userID != "" && allowRecordFileLinks && !link.System.IsDeleted {
			switch vm.currentMethod.APIVersion {
			case "62.0", "67.0", "68.0":
				visibility, _ := link.GetField("Visibility")
				share, _ := link.GetField("ShareType")
				if strings.EqualFold(visibility.String, "SharedUsers") && share.String == "V" &&
					strings.EqualFold(vm.Org.Objects["User"].Definition.SharingModel, "Private") &&
					vm.contentDocumentPrivateOnRecords(documentID) {
					return true
				}
			}
		}
		if !directShare && (!allowRecordFileLinks || vm.contentDocumentPrivateOnRecords(documentID)) {
			return false
		}
		return vm.contentDocumentLinkGrantsRead(link, userID)
	}
	links := vm.Org.Objects["ContentDocumentLink"]
	for _, id := range lookup.candidates(links, documentID) {
		if matches(links.Records[id]) {
			return true
		}
	}
	return false
}

// Private on Records removes the grant inherited from the linked record.
func (vm *VM) contentDocumentPrivateOnRecords(documentID storage.ID) bool {
	_, document, found := storage.LookupRecordByID(vm.Org.Objects["ContentDocument"].Records, documentID)
	if !found {
		return false
	}
	if privacy, ok := document.GetField("SharingPrivacy"); ok {
		return strings.EqualFold(privacy.String, "P")
	}
	// Existing orgs can have the privacy value stored only on the version.
	latest, _ := document.GetField("LatestPublishedVersionId")
	_, version, found := storage.LookupRecordByID(vm.Org.Objects["ContentVersion"].Records, storage.ID(storageValueIDText(latest)))
	privacy, _ := version.GetField("SharingPrivacy")
	return found && strings.EqualFold(privacy.String, "P")
}

func (vm *VM) contentDocumentLinkGrantsRead(link storage.Record, userID string) bool {
	visibility, _ := link.GetField("Visibility")
	if link.System.IsDeleted || !strings.EqualFold(visibility.String, "AllUsers") {
		return false
	}
	parentID, _ := link.GetField("LinkedEntityId")
	return vm.contentParentReadable(storage.ID(storageValueIDText(parentID)), userID)
}

func (vm *VM) contentParentReadable(id storage.ID, userID string) bool {
	objectName, ok := vm.sObjectNameForID(string(id))
	if !ok {
		return false
	}
	switch strings.ToLower(objectName) {
	case "user":
		// A link to an individual User is a share with that user.
		return storage.IDsEqual(id, storage.ID(userID))
	case "note", "attachment", "contentdocument", "contentdocumentlink", "combinedattachment", "noteandattachment":
		// A backing content record cannot stand in for a linked entity.
		return false
	}
	parent, found := vm.findOrgRecord(objectName, id)
	return found && !parent.System.IsDeleted &&
		vm.currentUserObjectPermission(objectName, "isAccessible") &&
		vm.userModeRecordVisible(objectName, parent, userID)
}
