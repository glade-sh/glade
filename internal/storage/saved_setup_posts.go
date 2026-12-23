package storage

import (
	_ "embed"
	"encoding/json"
)

// The saved test inventory identifies two cases and their four events by
// relative position. The same inventory backs reference checks and SELECT.
//
//go:embed seeddata/plain_developer_setup_posts.json
var savedPostData []byte

type savedPost struct {
	Type                    string
	ParentID                int
	CreatedByID             string
	CommentCount, LikeCount int64
}

var savedPosts = func() map[string][]savedPost {
	var rows map[string][]savedPost
	if err := json.Unmarshal(savedPostData, &rows); err != nil {
		panic(err)
	}
	return rows
}()

// savedRecordFeed builds the stock posts of a catalog-backed feed.
func savedRecordFeed(org *OrgState, name string, user ID) map[ID]Record {
	rows := savedPosts[name]
	if len(rows) == 0 {
		return nil
	}
	view, exists := org.Objects[name]
	posts := org.Objects["FeedItem"]
	if !exists || view.Definition.CompleteFieldSnapshot || posts.Definition.CompleteFieldSnapshot {
		return nil
	}
	parent, ok := StandardRecordFeedParent(name, view.Definition.Fields["ParentId"])
	if !ok {
		return nil
	}
	prefix := posts.Definition.KeyPrefix
	if prefix == "" {
		prefix = StandardKeyPrefix("FeedItem")
	}
	parentPrefix := org.Objects[parent].Definition.KeyPrefix
	if parentPrefix == "" {
		parentPrefix = StandardKeyPrefix(parent)
	}
	if len(prefix) != 3 || len(parentPrefix) != 3 {
		return nil
	}
	out := make(map[ID]Record, len(rows))
	for i, data := range rows {
		id := seededInventoryID(prefix, 70000+i)
		r := Record{ID: id, Object: name, Fields: map[string]Value{
			"Type":         StringValue(data.Type),
			"ParentId":     IDValue(seededInventoryID(parentPrefix, 70000+data.ParentID)),
			"CommentCount": IntegerValue(data.CommentCount),
			"LikeCount":    IntegerValue(data.LikeCount),
		}}
		if data.CreatedByID == "currentUser" {
			r.System.CreatedByID = user
		}
		out[id] = r
	}
	return out
}

// SavedRecordFeedView applies only to an empty, catalog-backed feed. The
// captured selects run before any comment exists, so the stock counters are
// not observed after a reply. A select after a comment keeps the ordinary
// empty feed.
func SavedRecordFeedView(org *OrgState, name string, user ID) *OrgState {
	if comments, ok := org.Objects["FeedComment"]; ok && len(comments.Records) > 0 {
		return org
	}
	if len(org.Objects[name].Records) > 0 || len(org.Objects["FeedItem"].Records) > 0 {
		return org
	}
	rows := savedRecordFeed(org, name, user)
	if len(rows) == 0 {
		return org
	}
	obj := org.Objects[name]
	obj.SetRecords(rows)
	obj.Indexes = nil
	view := org.CloneObjectsShallow(0)
	view.Objects[name] = obj
	return &view
}

// SavedPostExists resolves the synthetic identity against the stock posts
// the isolated query can read, without granting unrelated references. A stock
// post still resolves after the test inserts posts of its own.
//
// NATIVE null_order_setup/org.tsv L4Fc stockAfter istest 50.0-68.0.
func SavedPostExists(org *OrgState, id, user ID) bool {
	if id == "" {
		return false
	}
	for name := range savedPosts {
		if _, _, ok := LookupRecordByID(savedRecordFeed(org, name, user), id); ok {
			return true
		}
	}
	return false
}
