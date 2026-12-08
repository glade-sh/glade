package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// orgWithRecordFeed projects FeedItem rows into their standard record feed,
// such as AccountFeed. The view has its own schema and the source post's Id.
// See Objects Associated with a Feed in the Salesforce Object Reference.
func (vm *VM) orgWithRecordFeed(org *storage.OrgState, objectName string, sharingQuery *soql.Query) *storage.OrgState {
	if !strings.HasSuffix(objectName, "Feed") {
		return org
	}
	posts := org.Objects["FeedItem"].Records
	if len(posts) == 0 {
		return org
	}
	view := org.Objects[objectName]
	parentName, ok := storage.StandardRecordFeedParent(objectName, view.Definition.Fields["ParentId"])
	if !ok {
		return org
	}
	parents := org.Objects[parentName]
	if len(parents.Records) == 0 {
		return org
	}
	var userID string
	if sharingQuery != nil {
		parentQuery := *sharingQuery
		parentQuery.Object = parentName
		userID = vm.soqlSharingUserID(parentQuery)
	}
	importedIDs := make(map[storage.ID]struct{}, len(view.Records))
	for id := range view.Records {
		if id != "" {
			importedIDs[storage.IDIdentityKey(id)] = struct{}{}
		}
	}
	var records map[storage.ID]storage.Record
	project := func(id storage.ID, post, parent storage.Record) {
		if parent.System.IsDeleted || userID != "" && !vm.userModeRecordVisible(parentName, parent, userID) {
			return
		}
		if records == nil {
			records = make(map[storage.ID]storage.Record, len(view.Records)+1)
			for existingID, existing := range view.Records {
				records[existingID] = existing
			}
		}
		post.Object = objectName
		records[id] = post
	}
	var unresolved map[storage.ID][]storage.ID
	for id, post := range posts {
		if _, imported := importedIDs[storage.IDIdentityKey(id)]; imported {
			continue
		}
		parentID := storageIDFromValueOrString(post, "ParentId")
		if parentID == "" || !strings.HasPrefix(string(parentID), parents.Definition.KeyPrefix) {
			continue
		}
		// Prefer the exact key, then try both standard widths directly.
		parent, found := parents.Records[parentID]
		key := storage.IDIdentityKey(parentID)
		if !found && parentID != key {
			parent, found = parents.Records[key]
		}
		if !found {
			parent, found = parents.Records[storage.ID(storage.ID18(string(key)))]
		}
		if found {
			project(id, post, parent)
			continue
		}
		if unresolved == nil {
			unresolved = make(map[storage.ID][]storage.ID)
		}
		unresolved[key] = append(unresolved[key], id)
	}
	// Imported keys can have a noncanonical suffix. Scan once for the
	// outstanding identities, keeping only the post IDs that need a match.
	if len(unresolved) > 0 {
		for parentID, key := range parents.RecordIdentities() {
			if ids, needed := unresolved[key]; needed {
				parent := parents.Records[parentID]
				for _, id := range ids {
					project(id, posts[id], parent)
				}
				delete(unresolved, key)
				if len(unresolved) == 0 {
					break
				}
			}
		}
	}
	if records == nil {
		return org
	}
	projected := org.CloneObjectsShallow(0)
	view.SetRecords(records)
	view.Indexes = nil
	projected.Objects[objectName] = view
	return &projected
}

// projectedFeedParent resolves the backing post even when the query omitted
// ParentId. Imported rows are independent of the projected FeedItem view.
func (vm *VM) projectedFeedParent(objectName string, id storage.ID) (storage.Record, bool) {
	if !strings.HasSuffix(objectName, "Feed") || vm.Org == nil {
		return storage.Record{}, false
	}
	view := vm.Org.Objects[objectName]
	parentName, ok := storage.StandardRecordFeedParent(objectName, view.Definition.Fields["ParentId"])
	if !ok {
		return storage.Record{}, false
	}
	if _, _, imported := storage.LookupRecordByID(view.Records, id); imported {
		return storage.Record{}, false
	}
	post, found := vm.findOrgRecord("FeedItem", id)
	if !found {
		return storage.Record{}, false
	}
	return vm.findOrgRecord(parentName, storageIDFromValueOrString(post, "ParentId"))
}

// recordFeedDeleteObject resolves a projected row to the stored post that
// owns its Id. Imported rows in the feed table retain their own DML path.
func (vm *VM) recordFeedDeleteObject(objectName string, id storage.ID) string {
	if id == "" || !strings.HasSuffix(objectName, "Feed") || objectWritePermissionDenied(objectName, "isDeletable") {
		return objectName
	}
	feed := vm.Org.Objects["FeedItem"]
	if feed.Definition.KeyPrefix == "" || !strings.HasPrefix(string(id), feed.Definition.KeyPrefix) {
		return objectName
	}
	if _, found := vm.projectedFeedParent(objectName, id); found {
		return "FeedItem"
	}
	return objectName
}
