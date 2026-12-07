package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestContentDocumentLinkIndexChecksDocumentIdentity(t *testing.T) {
	const (
		sharedFile storage.ID = "0690000000000aB"
		otherFile  storage.ID = "0690000000000Ab"
		viewer     storage.ID = "005000000000002"
	)
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "ContentDocumentLink")
	links := org.Objects["ContentDocumentLink"]
	link := storage.Record{
		ID: "06A000000000001",
		Fields: map[string]storage.Value{
			"ContentDocumentId": storage.IDValue(storage.ID(storage.ID18(string(sharedFile)))),
			"LinkedEntityId":    storage.IDValue(viewer),
			"Visibility":        storage.StringValue("AllUsers"),
		},
	}
	links.Records[link.ID] = link
	org.Objects["ContentDocumentLink"] = links
	machine := New(nil)
	machine.SetOrg(&org)

	check := func(t *testing.T) {
		t.Helper()
		var lookup contentDocumentLinkLookup
		if !machine.contentDocumentHasReadableLink(sharedFile, string(viewer), false, &lookup) {
			t.Fatal("the link did not grant access to its document")
		}
		if machine.contentDocumentHasReadableLink(otherFile, string(viewer), false, &lookup) {
			t.Fatal("the link granted access to a case-distinct document")
		}
	}
	t.Run("scan", check)
	t.Run("index", func(t *testing.T) {
		links.Definition.Indexes = []storage.IndexDefinition{{Name: "document", Fields: []string{"ContentDocumentId"}}}
		org.Objects["ContentDocumentLink"] = links
		storage.RebuildObjectIndexes(&org, "ContentDocumentLink")
		candidates, indexed := storage.LookupIndex(org.Objects["ContentDocumentLink"], "ContentDocumentId", storage.IDValue(otherFile))
		if !indexed || len(candidates) != 1 || candidates[0] != link.ID {
			t.Fatal("fixture did not produce a case-folded index candidate")
		}
		check(t)
	})
}

func TestContentDocumentSharingReusesUnindexedLinks(t *testing.T) {
	const (
		viewer storage.ID = "005000000000001"
		owner  storage.ID = "005000000000002"
		shared storage.ID = "069000000000002"
		hidden storage.ID = "069000000000003"
	)
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "ContentDocumentLink")
	links := org.Objects["ContentDocumentLink"]
	for id, document := range map[storage.ID]storage.ID{"06A000000000001": shared, "06A000000000002": hidden} {
		reader := owner
		if document == shared {
			reader = viewer
		}
		links.PutRecord(id, storage.Record{
			ID: id,
			Fields: map[string]storage.Value{
				"ContentDocumentId": storage.IDValue(document),
				"LinkedEntityId":    storage.IDValue(reader),
				"Visibility":        storage.StringValue("AllUsers"),
			},
		})
	}
	org.Objects["ContentDocumentLink"] = links
	machine := New(nil)
	machine.SetOrg(&org)
	var lookup contentDocumentLinkLookup
	visible := func(id, ownerID storage.ID) bool {
		record := storage.Record{ID: id, System: storage.SystemFields{OwnerID: ownerID}}
		return machine.userModeRestrictedRecordVisible("ContentDocument", record, string(viewer), false, &lookup)
	}
	if !visible("069000000000001", viewer) || lookup.byDocument != nil {
		t.Fatal("checking an owned file loaded the link table")
	}
	if !visible(shared, owner) || visible(hidden, owner) {
		t.Fatal("the unindexed lookup did not restrict the grant to the shared document")
	}
	for _, id := range []storage.ID{shared, hidden} {
		if got := lookup.candidates(links, id); len(got) != 1 {
			t.Fatalf("document %s visited %d links, want 1", id, len(got))
		}
	}

	// A later query sees the changed links from the org.
	links.SetRecords(map[storage.ID]storage.Record{})
	org.Objects["ContentDocumentLink"] = links
	lookup = contentDocumentLinkLookup{}
	if visible(shared, owner) {
		t.Fatal("a fresh query used the earlier link lookup")
	}
}

func TestContentDocumentPrivacyReadsStoredVersion(t *testing.T) {
	const (
		documentID storage.ID = "069000000000001"
		versionID  storage.ID = "068000000000001"
	)
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "ContentDocument")
	storage.EnsureStandardObject(&org, "ContentVersion")
	documents := org.Objects["ContentDocument"]
	documents.PutRecord(documentID, storage.Record{
		ID: documentID, Fields: map[string]storage.Value{"LatestPublishedVersionId": storage.IDValue(versionID)},
	})
	org.Objects["ContentDocument"] = documents
	versions := org.Objects["ContentVersion"]
	versions.PutRecord(versionID, storage.Record{
		ID: versionID, Fields: map[string]storage.Value{"SharingPrivacy": storage.StringValue("P")},
	})
	org.Objects["ContentVersion"] = versions
	machine := New(nil)
	machine.SetOrg(&org)
	if !machine.contentDocumentPrivateOnRecords(documentID) {
		t.Fatal("existing file lost the privacy stored on its latest version")
	}
}
