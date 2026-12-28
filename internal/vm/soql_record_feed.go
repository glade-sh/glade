package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// orgWithRecordFeed projects FeedItem rows into their standard record feed,
// such as AccountFeed. The view has its own schema and the source post's Id.
// See Objects Associated with a Feed in the Salesforce Object Reference.
func (vm *VM) orgWithRecordFeed(org *storage.OrgState, objectName string, sharing *querySharing) *storage.OrgState {
	if !strings.HasSuffix(objectName, "Feed") {
		return org
	}
	view := org.Objects[objectName]
	parentName, ok := storage.StandardRecordFeedParent(objectName, view.Definition.Fields["ParentId"])
	if !ok {
		return org
	}
	posts := org.Objects["FeedItem"].Records
	parents := org.Objects[parentName]
	hideInternal := vm.currentUserIsExternalFeedReader()
	if (len(posts) == 0 || len(parents.Records) == 0) && (!hideInternal || len(view.Records) == 0) {
		return org
	}

	var userID string
	if sharing != nil {
		userID = sharing.userID(vm, soql.Query{Object: parentName})
	}
	var importedIDs map[storage.ID]storage.ID
	if len(posts) != 0 {
		importedIDs = make(map[storage.ID]storage.ID, len(view.Records))
	}
	var records map[storage.ID]storage.Record
	writableRecords := func() map[storage.ID]storage.Record {
		if records == nil {
			records = make(map[storage.ID]storage.Record, len(view.Records)+1)
			for id, record := range view.Records {
				records[id] = record
			}
		}
		return records
	}
	for id, row := range view.Records {
		if importedIDs != nil && id != "" {
			importedIDs[storage.IDIdentityKey(id)] = id
		}
		if hideInternal && recordFeedIsInternal(row) {
			delete(writableRecords(), id)
		}
	}
	customFeed := strings.HasSuffix(parentName, "__c")
	project := func(id storage.ID, post, parent storage.Record) {
		// A post deleted with its record stays for ALL ROWS, and whoever could
		// see the record still sees it there.
		if parent.System.IsDeleted && !post.System.IsDeleted {
			return
		}
		parent.System.IsDeleted = false
		if userID != "" && !vm.userModeRecordVisible(parentName, parent, userID) {
			return
		}
		if customFeed {
			post = recordFeedCustomPost(post)
		}
		post.Object = objectName
		writableRecords()[id] = post
	}
	var unresolved map[storage.ID][]storage.ID
	for id, post := range posts {
		importedID, imported := importedIDs[storage.IDIdentityKey(id)]
		if hideInternal && recordFeedIsInternal(post) {
			// The imported row can omit the backing post's visibility.
			if imported {
				delete(writableRecords(), importedID)
			}
			continue
		}
		if imported || len(parents.Records) == 0 {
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

// orgWithChildRecordFeeds supplies the same query source for Feeds subqueries,
// so post visibility is resolved before a child filter or LIMIT runs.
func (vm *VM) orgWithChildRecordFeeds(org *storage.OrgState, objectName string, children []soql.ChildQuery) *storage.OrgState {
	for _, child := range children {
		childObject, ok := vm.soqlChildRelationshipObject(objectName, child.Relationship)
		if !ok {
			continue
		}
		org = vm.orgWithStandardOwnerShares(org, childObject)
		org = vm.orgWithShareJoins(org, child.Query.Where)
		org = vm.orgWithRecordFeed(org, childObject, nil)
		org = vm.orgWithChildRecordFeeds(org, childObject, child.Query.ChildQueries)
	}
	return org
}

func recordFeedIsInternal(record storage.Record) bool {
	visibility, _ := record.GetField("Visibility")
	return strings.EqualFold(visibility.String, "InternalUsers")
}

func (vm *VM) currentUserIsExternalFeedReader() bool {
	switch strings.ToLower(vm.currentUserInfoField("UserType", "")) {
	case "cspliteportal", "powercustomersuccess", "customersuccess", "powerpartner", "guest":
		return true
	}
	return vm.profileHasExternalCollaborationLicense(vm.currentUserInfoField("ProfileId", ""))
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
	if id == "" || !strings.HasSuffix(objectName, "Feed") || vm.objectWritePermissionDenied(objectName, "isDeletable") {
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

// recordFeedCustomPost supplies the values a post has in a custom object's feed
// when the stored post omits them.
func recordFeedCustomPost(post storage.Record) storage.Record {
	out := post
	out.Fields = make(map[string]storage.Value, len(post.Fields)+3)
	for name, value := range post.Fields {
		out.Fields[name] = value
	}
	for _, name := range []string{"CommentCount", "LikeCount"} {
		if _, ok := post.GetField(name); !ok {
			out.Fields[name] = storage.IntegerValue(0)
		}
	}
	if _, ok := post.GetField("InsertedById"); !ok {
		if post.System.CreatedByID != "" {
			out.Fields["InsertedById"] = storage.IDValue(post.System.CreatedByID)
		}
	}
	return out
}

// deletedFeedRowVisible judges a feed row deleted with its record, which ALL
// ROWS still returns (custom_feed_object a_rows): whoever could see the record
// sees the row. The second result is false for every other row.
func (vm *VM) deletedFeedRowVisible(row storage.Record, userID string) (bool, bool) {
	if !row.System.IsDeleted || !strings.HasSuffix(row.Object, "Feed") && row.Object != "FeedItem" {
		return false, false
	}
	parentID := storageIDFromValueOrString(row, "ParentId")
	parentName, ok := vm.sObjectNameForID(string(parentID))
	if !ok {
		return false, false
	}
	parent, found := vm.findOrgRecord(parentName, parentID)
	if !found || !parent.System.IsDeleted {
		return false, false
	}
	parent.System.IsDeleted = false
	return vm.userModeRecordVisible(parentName, parent, userID), true
}
