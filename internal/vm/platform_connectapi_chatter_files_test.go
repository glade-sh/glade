package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestConnectAPIAccountFeedOwnedFileNativeContract(t *testing.T) {
	baseline := testDataOrg()
	storage.EnsureDeterministicPlatformData(&baseline)
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(`
Account target = new Account(Name = 'Local file post');
insert target;
ContentVersion version = new ContentVersion(
    Title = 'owned-document', PathOnClient = 'owned-document.txt', VersionData = Blob.valueOf('Synthetic file')
);
insert version;
version = [SELECT Id, ContentDocumentId FROM ContentVersion WHERE Id = :version.Id];

ConnectApi.FileIdInput file = new ConnectApi.FileIdInput();
file.id = String.valueOf(version.ContentDocumentId);
ConnectApi.FilesCapabilityInput files = new ConnectApi.FilesCapabilityInput();
files.items = new List<ConnectApi.FileIdInput>{file};
ConnectApi.FeedElementCapabilitiesInput capabilities = new ConnectApi.FeedElementCapabilitiesInput();
capabilities.files = files;
ConnectApi.TextSegmentInput text = new ConnectApi.TextSegmentInput();
text.text = 'Attached local sample.';
ConnectApi.MessageBodyInput body = new ConnectApi.MessageBodyInput();
body.messageSegments = new List<ConnectApi.MessageSegmentInput>{text};
ConnectApi.FeedItemInput input = new ConnectApi.FeedItemInput();
input.subjectId = String.valueOf(target.Id);
input.feedElementType = ConnectApi.FeedElementType.FeedItem;
input.body = body;
input.capabilities = capabilities;

ConnectApi.FeedItem posted = (ConnectApi.FeedItem) ConnectApi.ChatterFeeds.postFeedElement(null, input);
Id postId = (Id) posted.id;
FeedItem stored = [SELECT ParentId, Body, Type, IsRichText FROM FeedItem WHERE Id = :postId];
System.assertEquals(target.Id, stored.ParentId);
System.assertEquals('Attached local sample.', stored.Body);
System.assertEquals('ContentPost', stored.Type);
System.assertEquals(false, stored.IsRichText);
List<FeedAttachment> rows = [SELECT Type, RecordId FROM FeedAttachment WHERE FeedEntityId = :postId];
System.assertEquals(1, rows.size());
System.assertEquals('Content', rows[0].Type);
System.assertEquals(version.Id, rows[0].RecordId);

ConnectApi.FeedElement read = ConnectApi.ChatterFeeds.getFeedElement(null, posted.id);
List<ConnectApi.FeedElement> listed = ConnectApi.ChatterFeeds.getFeedElementsFromFeed(
    null, ConnectApi.FeedType.Record, String.valueOf(target.Id)).elements;
System.assertEquals(1, listed.size());
for (ConnectApi.FeedElement element : new List<ConnectApi.FeedElement>{posted, read, listed[0]}) {
    System.assert(element instanceof ConnectApi.FeedItem);
    System.assertEquals(posted.id, element.id);
    System.assertEquals(1, element.capabilities.files.items.size());
    ConnectApi.Content content = element.capabilities.files.items[0];
    System.assertEquals(version.ContentDocumentId, (Id) content.id);
    System.assertEquals(version.Id, (Id) content.versionId);
    System.assertEquals('owned-document', content.title);
    System.assertEquals('txt', content.fileExtension);
}

Savepoint checkpoint = Database.setSavepoint();
ConnectApi.FeedElement another = ConnectApi.ChatterFeeds.postFeedElement(null, input);
Id anotherId = (Id) another.id;
System.assertEquals(1, [SELECT COUNT() FROM FeedAttachment WHERE FeedEntityId = :anotherId]);
Database.rollback(checkpoint);
System.assertEquals(0, [SELECT COUNT() FROM FeedAttachment WHERE FeedEntityId = :anotherId]);
System.assertEquals(1, [SELECT COUNT() FROM FeedAttachment WHERE FeedEntityId = :postId]);

file.id = String.valueOf(version.Id);
Boolean versionDenied = false;
try {
    ConnectApi.ChatterFeeds.postFeedElement(null, input);
} catch (ConnectApi.ConnectApiException expected) {
    versionDenied = true;
    System.assertEquals(file.id + ' value(s) does not refer to a content document.', expected.getMessage());
}
System.assert(versionDenied);
System.assertEquals(1, [SELECT COUNT() FROM FeedItem WHERE ParentId = :target.Id]);
`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			org := baseline.Clone()
			org.APIVersion = api
			machine.SetOrg(&org)
			machine.SetIsolationJournal(storage.NewIsolationJournal(&org))
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
