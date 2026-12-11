package vm

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestConnectAPIAccountFeedReadsAndRollsBackRealPosts(t *testing.T) {
	program, err := CompileAnonymous(`
Account target = new Account(Name = 'Workshop');
Account other = new Account(Name = 'Other workshop');
insert new List<Account>{target, other};

ConnectApi.TextSegmentInput text = new ConnectApi.TextSegmentInput();
text.text = 'Packing list ready';
ConnectApi.MessageBodyInput body = new ConnectApi.MessageBodyInput();
body.messageSegments = new List<ConnectApi.MessageSegmentInput>{text};
ConnectApi.FeedItemInput input = new ConnectApi.FeedItemInput();
input.subjectId = target.Id;
input.body = body;
input.feedElementType = ConnectApi.FeedElementType.FeedItem;

ConnectApi.FeedElement posted = ConnectApi.ChatterFeeds.postFeedElement(null, input);
System.assert(posted instanceof ConnectApi.FeedItem);
FeedItem stored = [SELECT Id, ParentId, Body FROM FeedItem WHERE ParentId = :target.Id];
System.assertEquals(stored.Id, Id.valueOf((String) posted.id));
System.assertEquals('Packing list ready', stored.Body);
ConnectApi.FeedElementPage page = ConnectApi.ChatterFeeds.getFeedElementsFromFeed(null, ConnectApi.FeedType.Record, target.Id);
System.assertEquals(1, page.elements.size());
System.assert(page.elements[0] instanceof ConnectApi.FeedItem);
System.assertEquals(posted.id, page.elements[0].id);
System.assertEquals('Packing list ready', page.elements[0].body.text);
System.assertEquals(0, ConnectApi.ChatterFeeds.getFeedElementsFromFeed(null, ConnectApi.FeedType.Record, other.Id).elements.size());

Savepoint checkpoint = Database.setSavepoint();
text.text = 'Discarded draft';
ConnectApi.ChatterFeeds.postFeedElement(null, input);
System.assertEquals(2, ConnectApi.ChatterFeeds.getFeedElementsFromFeed(null, ConnectApi.FeedType.Record, target.Id).elements.size());
Database.rollback(checkpoint);
page = ConnectApi.ChatterFeeds.getFeedElementsFromFeed(null, ConnectApi.FeedType.Record, target.Id);
System.assertEquals(1, page.elements.size());
System.assertEquals(posted.id, page.elements[0].id);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestConnectAPIAccountFeedKeepsRegisteredTestResult(t *testing.T) {
	program, err := CompileAnonymous(`
Account target = new Account(Name = 'Workshop');
insert target;
ConnectApi.FeedElementPage registered = new ConnectApi.FeedElementPage();
ConnectApi.ChatterFeeds.setTestGetFeedElementsFromFeed(null, ConnectApi.FeedType.Record, target.Id, registered);
ConnectApi.FeedElementPage result = ConnectApi.ChatterFeeds.getFeedElementsFromFeed(null, ConnectApi.FeedType.Record, target.Id);
System.assertEquals(registered, result);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	machine.SetTestSeeAllData(true)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestConnectAPIAccountFeedDoesNotInventMissingAccount(t *testing.T) {
	program, err := CompileAnonymous(`
Account removed = new Account(Name = 'Removed workshop');
insert removed;
delete removed;

ConnectApi.TextSegmentInput text = new ConnectApi.TextSegmentInput();
text.text = 'Packing list ready';
ConnectApi.MessageBodyInput body = new ConnectApi.MessageBodyInput();
body.messageSegments = new List<ConnectApi.MessageSegmentInput>{text};
ConnectApi.FeedItemInput input = new ConnectApi.FeedItemInput();
input.subjectId = removed.Id;
input.body = body;
input.feedElementType = ConnectApi.FeedElementType.FeedItem;

Boolean postDenied = false;
try {
	ConnectApi.ChatterFeeds.postFeedElement(null, input);
} catch (ConnectApi.ConnectApiException expected) {
	postDenied = true;
}
System.assert(postDenied, 'A deleted record cannot receive a local post');

Boolean readDenied = false;
try {
	ConnectApi.ChatterFeeds.getFeedElementsFromFeed(null, ConnectApi.FeedType.Record, removed.Id);
} catch (ConnectApi.NotFoundException expected) {
	readDenied = true;
}
System.assert(readDenied, 'A deleted record cannot supply a local feed');
System.assertEquals(0, [SELECT COUNT() FROM FeedItem WHERE ParentId = :removed.Id]);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	storage.EnsureStandardObject(&org, "FeedItem")
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestConnectAPIAccountFeedNativeObservations(t *testing.T) {
	const dir = "testdata/connectapi_account_record_feed"
	captured, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer captured.Close()
	table := csv.NewReader(captured)
	table.Comma = '\t'
	rows, err := table.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	expectedByAPI := make(map[string][]string)
	for _, row := range rows[1:] {
		expectedByAPI[row[1]] = append(expectedByAPI[row[1]], row[0]+"|"+row[3])
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			var got []string
			org := testDataOrg()
			for _, source := range []string{"post.apex", "read.apex"} {
				body, err := os.ReadFile(filepath.Join(dir, source))
				if err != nil {
					t.Fatal(err)
				}
				program, err := CompileAnonymousWithOptions(strings.ReplaceAll(string(body), "@API@", api), CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				machine := New(nil)
				machine.SetOrg(&org)
				result, err := machine.Execute(program)
				if err != nil {
					t.Fatal(err)
				}
				for _, line := range result.Debug {
					if marker, ok := strings.CutPrefix(line, "GLADE_FEED_RESULT="); ok {
						got = append(got, marker)
					}
				}
			}
			want := expectedByAPI[api]
			if len(want) == 0 || !slices.Equal(got, want) {
				t.Errorf("account feed at API %s\nlocal:  %q\nnative: %q", api, got, want)
			}
		})
	}
}

func TestConnectAPIAccountFeedOverloadsNativeObservations(t *testing.T) {
	const dir = "testdata/connectapi_account_record_feed"
	for _, capture := range []string{"calls", "inputs", "record-types"} {
		t.Run(capture, func(t *testing.T) {
			base := filepath.Join(dir, "overloads-"+capture)
			source, err := os.ReadFile(base + ".apex")
			if err != nil {
				t.Fatal(err)
			}
			golden, err := os.ReadFile(base + ".tsv")
			if err != nil {
				t.Fatal(err)
			}
			table := csv.NewReader(strings.NewReader(string(golden)))
			table.Comma = '\t'
			rows, err := table.ReadAll()
			if err != nil {
				t.Fatal(err)
			}
			expected := make(map[string][]string)
			for _, row := range rows[1:] {
				expected[row[0]] = append(expected[row[0]], row[1])
			}
			for version := 50; version <= 68; version++ {
				if capture == "inputs" && version != 50 && version != 68 {
					continue
				}
				api := fmt.Sprintf("%d.0", version)
				t.Run(api, func(t *testing.T) {
					program, err := CompileAnonymousWithOptions(string(source), CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					org := testDataOrg()
					if capture == "record-types" {
						storage.EnsureStandardObject(&org, "Case")
						storage.EnsureStandardObject(&org, "Opportunity")
					}
					machine := New(nil)
					machine.SetOrg(&org)
					result, err := machine.Execute(program)
					if err != nil {
						t.Fatal(err)
					}
					var got []string
					for _, line := range result.Debug {
						if marker, ok := strings.CutPrefix(line, "GLADE_PUBLIC_FEED="); ok {
							got = append(got, marker)
						}
					}
					if want := expected[api]; len(want) == 0 || !slices.Equal(got, want) {
						t.Errorf("Account feed overloads at API %s\nlocal:  %q\nnative: %q", api, got, want)
					}
				})
			}
		})
	}
}

func TestConnectAPIAccountCommentNativeObservations(t *testing.T) {
	const dir = "testdata/connectapi_account_record_comments"
	captured, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer captured.Close()
	table := csv.NewReader(captured)
	table.Comma = '\t'
	rows, err := table.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	expectedByAPI := make(map[string][]string)
	for _, row := range rows[1:] {
		expectedByAPI[row[0]] = append(expectedByAPI[row[0]], row[1]+"|"+row[2])
	}
	source, err := os.ReadFile(filepath.Join(dir, "capture.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(string(source), CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			org := testDataOrg()
			storage.EnsureStandardObject(&org, "FeedItem")
			machine := New(nil)
			machine.SetOrg(&org)
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, line := range result.Debug {
				if marker, ok := strings.CutPrefix(line, "GLADE_ROW|"); ok {
					got = append(got, marker)
				}
			}
			want := expectedByAPI[api]
			if len(want) == 0 || !slices.Equal(got, want) {
				t.Errorf("Account comments at API %s\nlocal:  %q\nnative: %q", api, got, want)
			}
		})
	}
}

func TestConnectAPIAccountFeedHonorsParentVisibility(t *testing.T) {
	org := testDataOrg()
	account := org.Objects["Account"]
	account.Definition.SharingModel = "Private"
	const hiddenID = storage.ID("001" + "000000000zzz")
	account.PutRecord(hiddenID, storage.Record{
		ID:     hiddenID,
		Object: "Account",
		System: storage.SystemFields{OwnerID: storage.DefaultUserID},
	})
	org.Objects["Account"] = account

	machine := New(nil)
	machine.SetOrg(&org)
	machine.SetCurrentUser(storage.Record{ID: "005" + "000000000zzz"})
	program, err := CompileAnonymous(`
String hiddenId = '001' + '000000000zzz';
Boolean denied = false;
try {
	ConnectApi.ChatterFeeds.getFeedElementsFromFeed(null, ConnectApi.FeedType.Record, hiddenId);
} catch (ConnectApi.NotFoundException expected) {
	denied = true;
}

System.assert(denied, 'A private Account feed is hidden from a different user');
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestConnectAPIAccountFeedRestrictedProfileNativeObservations(t *testing.T) {
	const dir = "testdata/connectapi_account_record_feed"
	source, err := os.ReadFile(filepath.Join(dir, "restricted-access.apex"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "restricted-access.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	table := csv.NewReader(strings.NewReader(string(data)))
	table.Comma = '\t'
	rows, err := table.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	expected := make(map[string][]string)
	for _, row := range rows[1:] {
		expected[row[0]] = append(expected[row[0]], row[1]+"|"+row[2])
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			org := testDataOrg()
			storage.EnsureDeterministicPlatformData(&org)
			storage.EnsureStandardObject(&org, "FeedItem")
			const accountID, feedID = storage.ID("001000000000101"), storage.ID("0D5000000000101")
			accounts, posts := org.Objects["Account"], org.Objects["FeedItem"]
			accounts.PutRecord(accountID, storage.Record{
				ID: accountID, Object: "Account", System: storage.SystemFields{OwnerID: storage.DefaultUserID},
			})
			posts.PutRecord(feedID, storage.Record{ID: feedID, Object: "FeedItem", Fields: map[string]storage.Value{
				"ParentId": storage.IDValue(accountID),
			}})
			org.Objects["Account"], org.Objects["FeedItem"] = accounts, posts
			var profileID storage.ID
			for _, profile := range org.Objects["Profile"].Records {
				if profile.Fields["Name"].String == "Minimum Access - Salesforce" {
					profileID = profile.ID
					break
				}
			}
			if profileID == "" {
				t.Fatal("missing minimum-access profile")
			}
			machine := New(nil)
			machine.SetOrg(&org)
			machine.SetCurrentUser(storage.Record{ID: "005000000000101", Fields: map[string]storage.Value{
				"ProfileId": storage.IDValue(profileID),
			}})
			program, err := CompileAnonymousWithOptions(string(source), CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			got := make([]string, 0, len(result.Debug))
			for _, line := range result.Debug {
				if observation, ok := strings.CutPrefix(line, "GLADE_FEED_RESULT="); ok {
					got = append(got, observation)
				}
			}
			if want := expected[api]; len(want) != 4 || !slices.Equal(got, want) {
				t.Errorf("restricted Chatter at API %s\nlocal:  %q\nnative: %q", api, got, want)
			}
			if len(org.Objects["FeedItem"].Records) != 1 || len(org.Objects["FeedComment"].Records) != 0 {
				t.Error("denied operations changed the local feed")
			}
		})
	}
}

func TestConnectAPIRecordFeedHonorsItemVisibility(t *testing.T) {
	org := testDataOrg()
	for _, name := range []string{"Case", "FeedItem", "FeedComment"} {
		storage.EnsureStandardObject(&org, name)
	}
	const actorID, parentID = storage.ID("005000000000101"), storage.ID("500000000000101")
	cases, posts, comments := org.Objects["Case"], org.Objects["FeedItem"], org.Objects["FeedComment"]
	cases.PutRecord(parentID, storage.Record{ID: parentID, Object: "Case",
		System: storage.SystemFields{OwnerID: actorID},
	})
	for _, item := range []struct {
		postID, commentID storage.ID
		visibility        string
	}{
		{"0D5000000000101", "0D7000000000101", "InternalUsers"},
		{"0D5000000000102", "0D7000000000102", "AllUsers"},
	} {
		posts.PutRecord(item.postID, storage.Record{ID: item.postID, Object: "FeedItem", Fields: map[string]storage.Value{
			"ParentId":   storage.IDValue(parentID),
			"Body":       storage.StringValue(item.visibility),
			"Type":       storage.StringValue("TextPost"),
			"Visibility": storage.StringValue(item.visibility),
		}})
		comments.PutRecord(item.commentID, storage.Record{ID: item.commentID, Object: "FeedComment", Fields: map[string]storage.Value{
			"FeedItemId":  storage.IDValue(item.postID),
			"CommentBody": storage.StringValue(item.visibility),
		}})
	}
	org.Objects["Case"], org.Objects["FeedItem"], org.Objects["FeedComment"] = cases, posts, comments
	machine := New(nil)
	machine.SetOrg(&org)
	machine.SetCurrentUser(storage.Record{ID: actorID, Fields: map[string]storage.Value{
		"UserType": storage.StringValue("PowerPartner"),
	}})
	program, err := CompileAnonymous(`
String internalPost = '0D5000000000101';
String publicPost = '0D5000000000102';
ConnectApi.FeedElementPage page =
	ConnectApi.ChatterFeeds.getFeedElementsFromFeed(null, ConnectApi.FeedType.Record, '500000000000101');
System.assertEquals(1, page.elements.size());
System.assertEquals('AllUsers', page.elements[0].body.text);
System.assertEquals('AllUsers', ConnectApi.ChatterFeeds.getFeedElement(null, publicPost).body.text);
System.assertEquals('AllUsers',
	ConnectApi.ChatterFeeds.getCommentsForFeedElement(null, publicPost, false).items[0].body.text);
System.assertEquals('AllUsers', ConnectApi.ChatterFeeds.getComment(null, '0D7000000000102').body.text);

try {
	ConnectApi.ChatterFeeds.getFeedElement(null, internalPost);
	System.assert(false, 'An external user read an internal post');
} catch (ConnectApi.NotFoundException expected) {}
try {
	ConnectApi.ChatterFeeds.getCommentsForFeedElement(null, internalPost, false);
	System.assert(false, 'An external user listed comments on an internal post');
} catch (ConnectApi.NotFoundException expected) {}
try {
	ConnectApi.ChatterFeeds.getComment(null, '0D7000000000101');
	System.assert(false, 'An external user read a comment on an internal post');
} catch (ConnectApi.NotFoundException expected) {}
try {
	ConnectApi.ChatterFeeds.postCommentToFeedElement(null, internalPost, 'External comment');
	System.assert(false, 'An external user commented on an internal post');
} catch (ConnectApi.NotFoundException expected) {}

ConnectApi.TextSegmentInput segment = new ConnectApi.TextSegmentInput();
segment.text = 'External typed comment';
ConnectApi.CommentInput input = new ConnectApi.CommentInput();
input.body = new ConnectApi.MessageBodyInput();
input.body.messageSegments = new List<ConnectApi.MessageSegmentInput>{segment};
try {
	ConnectApi.ChatterFeeds.postCommentToFeedElement(null, internalPost, input, null);
	System.assert(false, 'An external user posted a typed comment on an internal post');
} catch (ConnectApi.NotFoundException expected) {}
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
	if got := len(org.Objects["FeedComment"].Records); got != 2 {
		t.Errorf("external operations left %d comments, want 2", got)
	}
}

func TestConnectAPIRecordFeedRejectsMalformedTextAndMissingTypedParents(t *testing.T) {
	org := testDataOrg()
	storage.EnsureStandardObject(&org, "Case")
	storage.EnsureStandardObject(&org, "FeedItem")
	caseCount, postCount := len(org.Objects["Case"].Records), len(org.Objects["FeedItem"].Records)
	machine := New(nil)
	machine.SetOrg(&org)
	program, err := CompileAnonymous(`
for (String subject : new List<String>{null, '', 'bogus', '001bad'}) {
	try {
		ConnectApi.ChatterFeeds.postFeedElement(null, subject, ConnectApi.FeedElementType.FeedItem, 'Message');
		System.assert(false, 'Accepted invalid subject ' + subject);
	} catch (ConnectApi.ConnectApiException expected) {
		System.assertEquals(subject == null
			? 'Missing required \'subjectId\' parameter.'
			: 'Illegal value for parameter: \'subjectId\': ' + subject, expected.getMessage());
	}
}
try {
	ConnectApi.ChatterFeeds.postFeedElement(null, '999000000000011', ConnectApi.FeedElementType.FeedItem, 'Message');
	System.assert(false, 'Accepted a record ID with an unknown prefix');
} catch (System.NoAccessException expected) {
	System.assertEquals('Insufficient Privileges: You do not have the level of access necessary to perform the operation you requested. Please contact the owner of the record or your administrator if access is necessary.', expected.getMessage());
}

ConnectApi.FeedItemInput input = new ConnectApi.FeedItemInput();
input.feedElementType = ConnectApi.FeedElementType.FeedItem;
input.subjectId = '500000000000101';
ConnectApi.TextSegmentInput segment = new ConnectApi.TextSegmentInput();
segment.text = 'Message';
input.body = new ConnectApi.MessageBodyInput();
input.body.messageSegments = new List<ConnectApi.MessageSegmentInput>{segment};
input.visibility = ConnectApi.FeedItemVisibilityType.InternalUsers;
try {
	ConnectApi.ChatterFeeds.postFeedElement(null, input);
	System.assert(false, 'Posted to a missing Case');
} catch (ConnectApi.ConnectApiException expected) {
	System.assertEquals('You posted to a group that has been deleted or archived.', expected.getMessage());
}
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
	if got := len(org.Objects["Case"].Records); got != caseCount {
		t.Errorf("failed posts left %d Cases, want %d", got, caseCount)
	}
	if got := len(org.Objects["FeedItem"].Records); got != postCount {
		t.Errorf("failed posts left %d FeedItems, want %d", got, postCount)
	}
}

func TestConnectAPIRecordCommentURLUsesRequestAPIVersion(t *testing.T) {
	for _, api := range []string{"62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(fmt.Sprintf(`
Account account = new Account(Name = 'Comment URL probe');
insert account;
FeedItem post = new FeedItem(ParentId = account.Id, Body = 'Post');
insert post;
String postId = String.valueOf(post.Id);
ConnectApi.Comment posted = ConnectApi.ChatterFeeds.postCommentToFeedElement(null, postId, 'Comment');
String expected = '/services/data/v%s/connect/comments/' + String.valueOf(posted.id).substring(0, 15);
System.assertEquals(expected, posted.url, 'posted comment');
ConnectApi.Comment read = ConnectApi.ChatterFeeds.getComment(null, String.valueOf(posted.id));
System.assertEquals(expected, read.url, 'retrieved comment');
ConnectApi.CommentPage page = ConnectApi.ChatterFeeds.getCommentsForFeedElement(null, postId, false);
System.assertEquals(expected, page.items[0].url, 'listed comment');
`, api), CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			org := testDataOrg()
			storage.EnsureStandardObject(&org, "FeedItem")
			machine := New(nil)
			machine.SetOrg(&org)
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
