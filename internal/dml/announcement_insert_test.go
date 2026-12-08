package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// nulls_order_group_announcement_lookup captured the accepted source post and
// the wrong-feed-type.tsv error at API 62 and 67.
func TestAnnouncementInsertRequiresAdvancedTextPost(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	storage.EnsureStandardObject(&org, "Announcement")
	storage.EnsureStandardObject(&org, "FeedItem")
	posts := org.Objects["FeedItem"]
	ids := storage.NewRuntimeIDGeneratorForOrg(&org)
	var announcements []storage.Record
	for _, kind := range []string{"TextPost", "AdvancedTextPost"} {
		id, err := ids.Next("FeedItem")
		if err != nil {
			t.Fatal(err)
		}
		posts.PutRecord(id, storage.Record{ID: id, Object: "FeedItem", Fields: map[string]storage.Value{
			"Type": storage.StringValue(kind),
		}})
		announcements = append(announcements, storage.Record{Object: "Announcement", Fields: map[string]storage.Value{
			"FeedItemId":     storage.IDValue(id),
			"ExpirationDate": storage.DateTimeValue("2030-01-02T12:00:00Z"),
		}})
	}
	org.Objects["FeedItem"] = posts
	engine := NewEngine(&org)
	results := engine.Insert(announcements)
	denied := results[0]
	if denied.Success || denied.StatusCode != "INVALID_OPERATION" || len(denied.Fields) != 0 ||
		denied.Error != "Error: You can create an announcement only with the AdvancedTextPost feed item type." {
		t.Errorf("TextPost source: %+v", denied)
	}
	if !results[1].Success {
		t.Errorf("AdvancedTextPost source: %+v", results[1])
	}
}
