package vm

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestConnectAPIAccountFeedMentionNativeObservations(t *testing.T) {
	const dir = "testdata/connectapi_account_feed_mentions"
	source, err := os.ReadFile(filepath.Join(dir, "mentions.apex"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "org.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var capture struct {
			API  string
			Rows []map[string]any
		}
		if err := json.Unmarshal([]byte(line), &capture); err != nil {
			t.Fatal(err)
		}
		t.Run(capture.API, func(t *testing.T) {
			org := testDataOrg()
			storage.EnsureDeterministicPlatformData(&org)
			storage.EnsureStandardObject(&org, "FeedItem")
			machine := New(nil)
			machine.SetOrg(&org)
			program, err := CompileAnonymousWithOptions(string(source), CompileOptions{APIVersion: capture.API})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			var got []map[string]any
			for _, line := range result.Debug {
				if observation, ok := strings.CutPrefix(line, "GLADE_RICH_FEED="); ok {
					var row map[string]any
					if err := json.Unmarshal([]byte(observation), &row); err != nil {
						t.Fatal(err)
					}
					got = append(got, row)
				}
			}
			if len(capture.Rows) != 18 || !reflect.DeepEqual(got, capture.Rows) {
				t.Errorf("account feed mentions at API %s\nlocal:  %v\nnative: %v", capture.API, got, capture.Rows)
			}
			if len(org.Objects["FeedItem"].Records) != 0 {
				t.Error("rollback left FeedItems in the org")
			}
		})
	}
}

func TestConnectAPIAccountFeedMentionSurvivesSQLiteRestart(t *testing.T) {
	run := func(org *storage.OrgState, source string) {
		t.Helper()
		machine := New(nil)
		machine.SetOrg(org)
		program, err := CompileAnonymous(source)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := machine.Execute(program); err != nil {
			t.Fatal(err)
		}
	}

	org := testDataOrg()
	storage.EnsureDeterministicPlatformData(&org)
	run(&org, `
Account target = new Account(Name = 'Mention feed');
Account other = new Account(Name = 'Separate feed');
insert new List<Account>{target, other};

ConnectApi.MentionSegmentInput mention = new ConnectApi.MentionSegmentInput();
mention.id = UserInfo.getUserId();
ConnectApi.MessageBodyInput body = new ConnectApi.MessageBodyInput();
body.messageSegments = new List<ConnectApi.MessageSegmentInput>{mention};
ConnectApi.FeedItemInput input = new ConnectApi.FeedItemInput();
input.subjectId = target.Id;
input.body = body;
ConnectApi.FeedElement posted = ConnectApi.ChatterFeeds.postFeedElement(null, input);

Savepoint checkpoint = Database.setSavepoint();
ConnectApi.ChatterFeeds.postFeedElement(null, input);
System.assertEquals(2, ConnectApi.ChatterFeeds.getFeedElementsFromFeed(null, ConnectApi.FeedType.Record, target.Id).elements.size());
Database.rollback(checkpoint);
ConnectApi.FeedElementPage page = ConnectApi.ChatterFeeds.getFeedElementsFromFeed(null, ConnectApi.FeedType.Record, target.Id);
System.assertEquals(1, page.elements.size());
System.assertEquals(posted.id, page.elements[0].id);
System.assert(page.elements[0].body.messageSegments[0] instanceof ConnectApi.MentionSegment);
`)

	path := filepath.Join(t.TempDir(), "org.db")
	db, err := storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	saveErr := db.Save(org)
	closeErr := db.Close()
	if saveErr != nil {
		t.Fatal(saveErr)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	db, err = storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	reopened, err := db.Load()
	if err != nil {
		t.Fatal(err)
	}
	run(&reopened, `
Account target = [SELECT Id FROM Account WHERE Name = 'Mention feed'];
Account other = [SELECT Id FROM Account WHERE Name = 'Separate feed'];
ConnectApi.FeedElementPage page = ConnectApi.ChatterFeeds.getFeedElementsFromFeed(null, ConnectApi.FeedType.Record, target.Id);
System.assertEquals(1, page.elements.size());
System.assertEquals(0, ConnectApi.ChatterFeeds.getFeedElementsFromFeed(null, ConnectApi.FeedType.Record, other.Id).elements.size());
ConnectApi.FeedElement direct = ConnectApi.ChatterFeeds.getFeedElement(null, page.elements[0].id);
for (ConnectApi.FeedElement item : new List<ConnectApi.FeedElement>{page.elements[0], direct}) {
    System.assertEquals('@' + UserInfo.getName(), item.body.text);
    System.assertEquals(false, item.body.isRichText);
    System.assertEquals(1, item.body.messageSegments.size());
    ConnectApi.MentionSegment mention = (ConnectApi.MentionSegment) item.body.messageSegments[0];
    System.assertEquals(UserInfo.getUserId(), (Id) mention.record.id);
}
`)
}

func TestConnectAPIAccountFeedMentionDoesNotReturnAfterBodyUpdate(t *testing.T) {
	org := testDataOrg()
	storage.EnsureDeterministicPlatformData(&org)
	machine := New(nil)
	machine.SetOrg(&org)
	program, err := CompileAnonymous(`
Account target = new Account(Name = 'Mention edit');
insert target;

ConnectApi.MentionSegmentInput mention = new ConnectApi.MentionSegmentInput();
mention.id = UserInfo.getUserId();
ConnectApi.MessageBodyInput body = new ConnectApi.MessageBodyInput();
body.messageSegments = new List<ConnectApi.MessageSegmentInput>{mention};
ConnectApi.FeedItemInput input = new ConnectApi.FeedItemInput();
input.subjectId = target.Id;
input.body = body;
ConnectApi.FeedElement posted = ConnectApi.ChatterFeeds.postFeedElement(null, input);
Id feedId = (Id) posted.id;
String original = posted.body.text;

update new FeedItem(Id = feedId, Body = original);
update new FeedItem(Id = feedId, IsRichText = false);
Boolean failed = false;
try {
    update new FeedItem(Id = feedId, Body = 'Rejected body', Type = 'UnknownFeedType');
} catch (DmlException expected) {
    failed = true;
}
System.assert(failed);
ConnectApi.FeedElement unchanged = ConnectApi.ChatterFeeds.getFeedElement(null, posted.id);
System.assert(unchanged.body.messageSegments[0] instanceof ConnectApi.MentionSegment);

for (String replacement : new List<String>{'Edited body', null}) {
    Savepoint checkpoint = Database.setSavepoint();
    update new FeedItem(Id = feedId, Body = replacement);
    update new FeedItem(Id = feedId, Body = original);
    ConnectApi.FeedElement revised = ConnectApi.ChatterFeeds.getFeedElement(null, posted.id);
    System.assertEquals(original, revised.body.text);
    System.assert(revised.body.messageSegments[0] instanceof ConnectApi.TextSegment);
    Database.rollback(checkpoint);
    ConnectApi.FeedElement restored = ConnectApi.ChatterFeeds.getFeedElement(null, posted.id);
    System.assert(restored.body.messageSegments[0] instanceof ConnectApi.MentionSegment);
}
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}
