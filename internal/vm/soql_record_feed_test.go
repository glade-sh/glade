package vm

import (
	"encoding/csv"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestRecordFeedProjectsMatchingFeedItems(t *testing.T) {
	org := storage.NewOrgState()
	org.APIVersion = "62.0"
	for _, name := range []string{"Account", "Contact", "FeedItem", "AccountFeed"} {
		storage.EnsureStandardObject(&org, name)
	}
	const source = `
		Account account = new Account(Name = 'Feed parent');
		insert account;
		Contact contact = new Contact(LastName = 'Other feed');
		insert contact;
		FeedItem accountPost = new FeedItem(ParentId = account.Id, Body = 'Account post');
		FeedItem contactPost = new FeedItem(ParentId = contact.Id, Body = 'Contact post');
		insert new List<FeedItem>{accountPost, contactPost};

		List<AccountFeed> posts = Database.query('SELECT Id, ParentId, Body FROM AccountFeed');
		System.assertEquals(1, posts.size());
		System.assertEquals(accountPost.Id, posts[0].Id);
		System.assertEquals(account.Id, posts[0].ParentId);
		System.assertEquals('Account post', posts[0].Body);
	`
	machine := New(nil)
	machine.SetOrg(&org)
	executeRecordFeedProbe(t, machine, source)
	if len(org.Objects["AccountFeed"].Records) != 0 {
		t.Fatal("query stored projected feed items")
	}
}

func TestRecordFeedPrefersImportedRowWithEquivalentID(t *testing.T) {
	org := storage.NewOrgState()
	fixture := storage.NewFixture()
	fixture.Org.APIVersion = "62.0"
	const accountID storage.ID = "001000000000001"
	const importedID storage.ID = "0D5000000000aBc"
	fixture.Objects = []storage.FixtureObject{
		{Name: "Account", Records: []storage.FixtureRecord{{ID: accountID}}},
		{Name: "FeedItem", Records: []storage.FixtureRecord{
			{
				ID: storage.ID(storage.ID18(string(importedID))),
				Fields: map[string]storage.Value{
					"ParentId": storage.IDValue(accountID),
					"Body":     storage.StringValue("Source post"),
				},
			},
			{
				ID: "0D5000000000ABc",
				Fields: map[string]storage.Value{
					"ParentId": storage.IDValue(accountID),
					"Body":     storage.StringValue("Case-distinct post"),
				},
			},
		}},
		{Name: "AccountFeed", Records: []storage.FixtureRecord{{
			ID: importedID,
			Fields: map[string]storage.Value{
				"ParentId": storage.IDValue(accountID),
				"Body":     storage.StringValue("Imported post"),
			},
		}}},
	}
	if err := storage.ApplyFixture(&org, fixture); err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	machine.SetOrg(&org)
	executeRecordFeedProbe(t, machine, `
		List<AccountFeed> inlineRows = [SELECT Id, Body FROM AccountFeed];
		System.assertEquals(2, inlineRows.size());
		System.assertEquals(new Set<String>{'Case-distinct post', 'Imported post'},
			new Set<String>{inlineRows[0].Body, inlineRows[1].Body});

		List<AccountFeed> dynamicRows = Database.query('SELECT Id, Body FROM AccountFeed');
		System.assertEquals(2, dynamicRows.size());
		System.assertEquals(new Set<String>{'Case-distinct post', 'Imported post'},
			new Set<String>{dynamicRows[0].Body, dynamicRows[1].Body});
	`)
}

func TestRecordFeedDeletesProjectedPost(t *testing.T) {
	org := storage.NewOrgState()
	org.APIVersion = "62.0"
	for _, name := range []string{"Account", "FeedItem", "AccountFeed"} {
		storage.EnsureStandardObject(&org, name)
	}
	machine := New(nil)
	machine.SetOrg(&org)
	executeRecordFeedProbe(t, machine, `
		Account account = new Account(Name = 'Feed delete parent');
		insert account;
		System.assertEquals(true, AccountFeed.SObjectType.getDescribe().isDeletable());
		for (Boolean useDatabase : new List<Boolean>{false, true}) {
			FeedItem post = new FeedItem(ParentId = account.Id, Body = 'Feed delete post');
			insert post;
			AccountFeed row = [SELECT Id FROM AccountFeed WHERE Id = :post.Id];
			System.assertEquals(post.Id, row.Id);
			if (useDatabase) {
				Database.DeleteResult result = Database.delete(row, false);
				System.assertEquals(true, result.isSuccess());
				System.assertEquals(post.Id, result.getId());
			} else {
				delete row;
			}
			System.assertEquals(0, [SELECT COUNT() FROM AccountFeed WHERE Id = :post.Id]);
			System.assertEquals(0, [SELECT COUNT() FROM FeedItem WHERE Id = :post.Id]);
		}
	`)
}

func TestRecordFeedUserModeCountIncludesVisiblePosts(t *testing.T) {
	org := storage.NewOrgState()
	org.APIVersion = "62.0"
	storage.EnsureDeterministicPlatformData(&org)
	for _, name := range []string{"Account", "FeedItem", "AccountFeed"} {
		storage.EnsureStandardObject(&org, name)
	}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	executeRecordFeedProbe(t, machine, `
		Profile profile = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
		User reader = new User(ProfileId = profile.Id, Alias = 'feedread', LastName = 'Feed Reader',
			Email = 'feed-reader@example.invalid', Username = 'feed-reader@example.invalid',
			TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US',
			EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
		insert reader;
		System.runAs(reader) {
			Account account = new Account(Name = 'Feed count parent');
			insert account;
			FeedItem post = new FeedItem(ParentId = account.Id, Body = 'Feed count post');
			insert post;

			List<AccountFeed> rows = [SELECT Id, ParentId, Body FROM AccountFeed WHERE ParentId = :account.Id WITH USER_MODE];
			System.assertEquals(1, rows.size());
			System.assertEquals(post.Id, rows[0].Id);
			System.assertEquals(rows.size(), [SELECT COUNT() FROM AccountFeed WHERE ParentId = :account.Id WITH USER_MODE]);
		}
	`)
}

func TestRecordFeedQueryLocatorRefreshesCreationIDs(t *testing.T) {
	org := orgWithImportedRecordFeed(t)
	machine := New(nil)
	machine.SetOrg(&org)
	executeRecordFeedProbe(t, machine, `
		AccountFeed imported = [SELECT Id, ParentId FROM AccountFeed];
		Id importedId = imported.Id;
		Id parentId = imported.ParentId;
		FeedItem post = new FeedItem(ParentId = parentId, Body = 'Projected post');
		insert post;

		Database.QueryLocator importedOnly = Database.getQueryLocator('SELECT Id FROM AccountFeed WHERE Id = :importedId');
		Database.QueryLocator fullFeed = Database.getQueryLocator([SELECT Id, Body FROM AccountFeed WHERE ParentId = :parentId]);
		Database.delete(imported);
		System.assertEquals(0, [SELECT COUNT() FROM AccountFeed WHERE Id = :importedId]);
		System.assertEquals(false, importedOnly.iterator().hasNext());

		post.Body = 'Updated post';
		update post;
		insert new FeedItem(ParentId = parentId, Body = 'Later post');
		Iterator<SObject> remaining = fullFeed.iterator();
		System.assert(remaining.hasNext());
		AccountFeed row = (AccountFeed) remaining.next();
		System.assertEquals(post.Id, row.Id);
		System.assertEquals('Updated post', row.Body);
		System.assertEquals(false, remaining.hasNext());
	`)
}

func TestRecordFeedCursorOmitsDeletedImportedRow(t *testing.T) {
	org := orgWithImportedRecordFeed(t)
	machine := New(nil)
	machine.SetOrg(&org)
	executeRecordFeedProbe(t, machine, `
		AccountFeed imported = [SELECT Id, ParentId FROM AccountFeed];
		Id importedId = imported.Id;
		insert new FeedItem(ParentId = imported.ParentId, Body = 'Unrelated projected post');

		Database.Cursor cursor = Database.getCursor('SELECT Id FROM AccountFeed WHERE Id = :importedId');
		System.assertEquals(1, cursor.getNumRecords());
		Database.delete(imported);
		System.assertEquals(0, [SELECT COUNT() FROM AccountFeed WHERE Id = :importedId]);
		System.assertEquals(0, cursor.fetch(0, 1).size());
	`)
}

func orgWithImportedRecordFeed(t *testing.T) storage.OrgState {
	t.Helper()
	org := storage.NewOrgState()
	fixture := storage.NewFixture()
	fixture.Org.APIVersion = "62.0"
	const accountID storage.ID = "001000000000001"
	fixture.Objects = []storage.FixtureObject{
		{Name: "Account", Records: []storage.FixtureRecord{{ID: accountID}}},
		{Name: "AccountFeed", Records: []storage.FixtureRecord{{
			ID: "0D5000000000aBc",
			Fields: map[string]storage.Value{
				"ParentId": storage.IDValue(accountID),
				"Body":     storage.StringValue("Imported post"),
			},
		}}},
	}
	if err := storage.ApplyFixture(&org, fixture); err != nil {
		t.Fatal(err)
	}
	storage.EnsureStandardObject(&org, "FeedItem")
	return org
}

func executeRecordFeedProbe(t *testing.T, machine *VM, source string) {
	t.Helper()
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: machine.Org.APIVersion})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func BenchmarkRecordFeedLimitWithImportedRows(b *testing.B) {
	const rowsPerObject = 50_000
	const accountID storage.ID = "001000000000001"
	org := storage.NewOrgState()
	org.APIVersion = "62.0"
	for _, name := range []string{"Account", "FeedItem", "AccountFeed"} {
		storage.EnsureStandardObject(&org, name)
	}
	account := org.Objects["Account"]
	account.SetRecords(map[storage.ID]storage.Record{accountID: {ID: accountID, Object: "Account"}})
	org.Objects["Account"] = account
	fields := map[string]storage.Value{"ParentId": storage.IDValue(accountID)}
	for objectIndex, name := range []string{"AccountFeed", "FeedItem"} {
		records := make(map[storage.ID]storage.Record, rowsPerObject)
		for i := range rowsPerObject {
			id := storage.ID(fmt.Sprintf("0D5%012d", objectIndex*rowsPerObject+i))
			records[id] = storage.Record{ID: id, Object: name, Fields: fields}
		}
		object := org.Objects[name]
		object.SetRecords(records)
		org.Objects[name] = object
	}
	machine := New(nil)
	machine.SetOrg(&org)
	program, err := CompileAnonymousWithOptions(`
		List<AccountFeed> rows = Database.query('SELECT Id FROM AccountFeed LIMIT 1');
		System.assertEquals(1, rows.size());
	`, CompileOptions{APIVersion: org.APIVersion})
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := machine.Execute(program); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRecordFeedParentIDWidth(b *testing.B) {
	for _, mixed := range []bool{false, true} {
		b.Run(fmt.Sprintf("mixed=%t", mixed), func(b *testing.B) {
			org := testDataOrg()
			for _, name := range []string{"FeedItem", "AccountFeed"} {
				storage.EnsureStandardObject(&org, name)
			}
			const size = 4000
			posts := make(map[storage.ID]storage.Record, size)
			for i := 0; i < size; i++ {
				id := storage.ID(fmt.Sprintf("001%012d", i))
				org.Objects["Account"].Records[id] = storage.Record{ID: id, Object: "Account"}
				post := storage.ID(fmt.Sprintf("0D5%012d", i))
				if mixed {
					id = storage.ID(storage.ID18(string(id)))
				}
				posts[post] = storage.Record{ID: post, Object: "FeedItem", Fields: map[string]storage.Value{"ParentId": storage.IDValue(id)}}
			}
			feed := org.Objects["FeedItem"]
			feed.SetRecords(posts)
			org.Objects["FeedItem"] = feed
			machine := New(nil)
			machine.SetOrg(&org)
			b.ReportAllocs()
			for b.Loop() {
				if n := len(machine.orgWithRecordFeed(&org, "AccountFeed", nil).Objects["AccountFeed"].Records); n != size {
					b.Fatalf("projected %d rows, want %d", n, size)
				}
			}
		})
	}
}

const sparseFeedPostID storage.ID = "0D5000000000001"

func orgWithSparseRecordFeed(count, parent int) storage.OrgState {
	org := storage.NewOrgState()
	org.APIVersion = "62.0"
	for _, name := range []string{"Account", "FeedItem", "AccountFeed"} {
		storage.EnsureStandardObject(&org, name)
	}
	accounts := make(map[storage.ID]storage.Record, count)
	for i := range count {
		id := storage.ID(fmt.Sprintf("001%012d", i))
		accounts[id] = storage.Record{ID: id, Object: "Account"}
	}
	account := org.Objects["Account"]
	account.SetRecords(accounts)
	org.Objects["Account"] = account
	parentID := storage.ID(storage.ID18(fmt.Sprintf("001%012d", parent)))
	feed := org.Objects["FeedItem"]
	feed.SetRecords(map[storage.ID]storage.Record{
		sparseFeedPostID: {ID: sparseFeedPostID, Object: "FeedItem", Fields: map[string]storage.Value{"ParentId": storage.IDValue(parentID)}},
	})
	org.Objects["FeedItem"] = feed
	return org
}

func TestRecordFeedSparseParentAllocation(t *testing.T) {
	const count = 16_384
	for _, parent := range []int{count - 1, count} {
		org := orgWithSparseRecordFeed(count, parent)
		machine := New(nil)
		machine.SetOrg(&org)
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		result := machine.orgWithRecordFeed(&org, "AccountFeed", nil)
		runtime.ReadMemStats(&after)
		if found := len(result.Objects["AccountFeed"].Records) == 1; found != (parent < count) {
			t.Fatalf("parent %d projected = %t", parent, found)
		}
		// One post needs only a small projection. A full parent index exceeds this budget.
		if used := after.TotalAlloc - before.TotalAlloc; used > 128<<10 {
			t.Errorf("one post with %d parents allocated %d bytes", count, used)
		}
	}
}

func BenchmarkRecordFeedSparseParent(b *testing.B) {
	const count = 100_000
	const query = "SELECT Id FROM AccountFeed LIMIT 1"
	for _, tc := range []struct {
		name   string
		parent int
		want   int
	}{{"mixedWidth", count - 1, 1}, {"stale", count, 0}} {
		org := orgWithSparseRecordFeed(count, tc.parent)
		machine := New(nil)
		machine.SetOrg(&org)
		b.Run(tc.name+"/query", func(b *testing.B) {
			source := fmt.Sprintf("List<AccountFeed> rows = Database.query('%s'); System.assertEquals(%d, rows.size());", query, tc.want)
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: org.APIVersion})
			if err != nil {
				b.Fatal(err)
			}
			// Exclude first-use VM and schema setup from per-query cost.
			if _, err := machine.Execute(program); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				if _, err := machine.Execute(program); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(tc.name+"/page", func(b *testing.B) {
			handle := Object("Database.QueryLocator")
			handle.Fields["Query"] = String(query)
			row := Object("AccountFeed")
			row.Fields["Id"] = String(string(sparseFeedPostID))
			b.ReportAllocs()
			for b.Loop() {
				page, err := machine.databaseQueryHandlePage(handle, []Value{row})
				if err != nil || len(page.Coll.GetList()) != tc.want {
					b.Fatalf("refresh returned %d rows, want %d, err %v", len(page.Coll.GetList()), tc.want, err)
				}
			}
		})
	}
}

// Every stale post forces a complete identity scan in a per-post lookup,
// independent of Go map iteration order. The feed can resolve them together.
func TestRecordFeedParentScanBound(t *testing.T) {
	const parents = 64
	org := orgWithSparseRecordFeed(parents, parents-1)
	// Imported parent keys can have either width or a noncanonical suffix.
	// An exact deleted key must take precedence over its live short form.
	const short storage.ID = "0010000000000Ab"
	const longBase storage.ID = "0010000000000Ac"
	long := storage.ID(storage.ID18(string(longBase)))
	const otherSuffix storage.ID = "0010000000000Ad"
	const deleted storage.ID = "0010000000000Ae"
	account := org.Objects["Account"]
	for _, id := range []storage.ID{short, long, otherSuffix + "ZZZ", deleted} {
		account.PutRecord(id, storage.Record{ID: id, Object: "Account"})
	}
	account.PutRecord(deleted+"DEL", storage.Record{ID: deleted + "DEL", Object: "Account", System: storage.SystemFields{IsDeleted: true}})
	org.Objects["Account"] = account

	feed := org.Objects["FeedItem"]
	want := []storage.ID{sparseFeedPostID}
	cases := []struct {
		parent  storage.ID
		visible bool
	}{
		{storage.ID(storage.ID18(string(short))), true},
		{longBase, true},
		{otherSuffix, true},
		{otherSuffix + "XYZ", true},
		{"0010000000000ab", false}, // First 15 characters are case-sensitive.
		{deleted + "DEL", false},
		{"001000000000064", false},
		{"001000000000065", false},
	}
	for i, tc := range cases {
		id := storage.ID(fmt.Sprintf("0D5%012d", i+2))
		feed.PutRecord(id, storage.Record{ID: id, Object: "FeedItem", Fields: map[string]storage.Value{
			"ParentId": storage.IDValue(tc.parent),
		}})
		if tc.visible {
			want = append(want, id)
		}
	}
	org.Objects["FeedItem"] = feed
	machine := New(nil)
	machine.SetOrg(&org)
	const query = "SELECT Id FROM AccountFeed"
	t.Run("query", func(t *testing.T) {
		before := storage.RecordIdentityScanCount()
		executeRecordFeedProbe(t, machine, `List<AccountFeed> rows = Database.query('`+query+`');`)
		checkRecordFeedParentScans(t, machine.Globals["rows"], want, storage.RecordIdentityScanCount()-before)
	})
	t.Run("locatorRefresh", func(t *testing.T) {
		executeRecordFeedProbe(t, machine, `Database.QueryLocator loc = Database.getQueryLocator('`+query+`');`)
		locator := machine.Globals["loc"]
		before := storage.RecordIdentityScanCount()
		page, err := machine.databaseQueryHandlePage(locator, locator.Fields["Records"].Coll.GetList())
		if err != nil {
			t.Fatal(err)
		}
		checkRecordFeedParentScans(t, page, want, storage.RecordIdentityScanCount()-before)
	})
}

func checkRecordFeedParentScans(t *testing.T, rows Value, want []storage.ID, scans uint64) {
	t.Helper()
	var got []storage.ID
	for _, row := range rows.Coll.GetList() {
		id, ok := sObjectIDFromValue(row.Fields["Id"])
		if !ok {
			t.Fatal("missing feed row Id")
		}
		got = append(got, id)
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("got feed rows %v, want %v", got, want)
	}
	if scans > 1 {
		t.Errorf("used %d identity scans, want at most 1", scans)
	}
}

func TestContactFeedRespectsInternalPostVisibility(t *testing.T) {
	org := storage.NewOrgState()
	org.APIVersion = "62.0"
	storage.EnsureDeterministicPlatformData(&org)
	for _, name := range []string{"Contact", "FeedItem", "ContactFeed"} {
		storage.EnsureStandardObject(&org, name)
	}
	const readerID storage.ID = "005000000000002"
	const parentID storage.ID = "003000000000001"
	contacts := org.Objects["Contact"]
	contacts.PutRecord(parentID, storage.Record{ID: parentID, Object: "Contact", System: storage.SystemFields{OwnerID: readerID}})
	org.Objects["Contact"] = contacts
	posts := org.Objects["FeedItem"]
	for id, visibility := range map[storage.ID]string{"0D5000000000001": "InternalUsers", "0D5000000000002": "AllUsers", "0D5000000000003": "InternalUsers"} {
		posts.PutRecord(id, storage.Record{ID: id, Object: "FeedItem", System: storage.SystemFields{OwnerID: "005000000000001"}, Fields: map[string]storage.Value{
			"ParentId": storage.IDValue(parentID), "Visibility": storage.StringValue(visibility),
		}})
	}
	org.Objects["FeedItem"] = posts
	feed := org.Objects["ContactFeed"]
	importedID := storage.ID(storage.ID18("0D5000000000003"))
	feed.PutRecord(importedID, storage.Record{ID: importedID, Object: "ContactFeed", Fields: map[string]storage.Value{
		"ParentId": storage.IDValue(parentID),
	}})
	org.Objects["ContactFeed"] = feed
	var profileID storage.ID
	for id, profile := range org.Objects["Profile"].Records {
		if profile.Fields["Name"].String == "Standard User" {
			profileID = id
			break
		}
	}
	if profileID == "" {
		t.Fatal("missing Standard User profile for Contact read grant")
	}
	for _, tc := range []struct{ userType, count, first string }{
		{"Standard", "3", "0D5000000000001"},
		{"CspLitePortal", "1", "0D5000000000002"},
	} {
		t.Run(tc.userType, func(t *testing.T) {
			machine := New(nil)
			machine.SetOrg(&org)
			machine.SetCurrentUser(storage.Record{ID: readerID, Fields: map[string]storage.Value{
				"ProfileId": storage.IDValue(profileID), "UserType": storage.StringValue(tc.userType),
			}})
			executeRecordFeedProbe(t, machine, fmt.Sprintf(`
				Id parentId = '%s';
				System.assertEquals(1, [SELECT COUNT() FROM Contact WHERE Id = :parentId WITH USER_MODE]);
				System.assertEquals(%s, [SELECT COUNT() FROM ContactFeed WHERE ParentId = :parentId WITH USER_MODE]);
				List<ContactFeed> rows = [SELECT Id, ParentId FROM ContactFeed WHERE ParentId = :parentId WITH USER_MODE ORDER BY Id LIMIT 1];
				System.assertEquals(1, rows.size());
				System.assertEquals((Id) '%s', rows[0].Id);
			`, parentID, tc.count, tc.first))
		})
	}
}

func TestImportedContactFeedSharingDoesNotDependOnProjection(t *testing.T) {
	_, machine := importedFeedReader(t, "Contact", "Standard")
	executeRecordFeedProbe(t, machine, `
		Id postId = '0D5000000000002';
		List<ContactFeed> withParent = [SELECT Id, ParentId FROM ContactFeed WHERE Id = :postId WITH USER_MODE];
		List<ContactFeed> idOnly = [SELECT Id FROM ContactFeed WHERE Id = :postId WITH USER_MODE];
		System.assertEquals(1, withParent.size());
		System.assertEquals(1, idOnly.size());
		System.assertEquals(withParent[0].Id, idOnly[0].Id);
		System.assertEquals(1, [SELECT COUNT() FROM ContactFeed WHERE Id = :postId WITH USER_MODE]);
		System.assertEquals(1, [SELECT Id FROM contactfeed WHERE Id = :postId WITH USER_MODE].size());
		System.assertEquals(1, [SELECT COUNT() FROM contactfeed WHERE Id = :postId WITH USER_MODE]);
	`)
}

func TestRecordFeedSharingRequiresReadableParent(t *testing.T) {
	org, machine := importedFeedReader(t, "Account", "Standard")
	const readerID storage.ID = "005000000000002"
	const hiddenID storage.ID = "001000000000002"
	const unrelatedOwner storage.ID = "005000000000001"
	accounts := org.Objects["Account"]
	accounts.Definition.SharingModel = "Private"
	accounts.PutRecord(hiddenID, storage.Record{
		ID: hiddenID, Object: "Account", System: storage.SystemFields{OwnerID: unrelatedOwner},
	})
	org.Objects["Account"] = accounts
	for _, seed := range []struct {
		name  string
		id    storage.ID
		owner storage.ID
	}{
		{"AccountFeed", "0D5000000000003", readerID},
		{"AccountFeed", "0D5000000000004", ""},
		{"FeedItem", "0D5000000000005", readerID},
	} {
		object := org.Objects[seed.name]
		object.PutRecord(seed.id, storage.Record{
			ID: seed.id, Object: seed.name, System: storage.SystemFields{OwnerID: seed.owner},
			Fields: map[string]storage.Value{"ParentId": storage.IDValue(hiddenID)},
		})
		org.Objects[seed.name] = object
	}
	executeRecordFeedProbe(t, machine, `
		Id hidden = '001000000000002';
		Id importedOwned = '0D5000000000003';
		Id importedOwnerless = '0D5000000000004';
		Id projectedOwned = '0D5000000000005';
		System.assertEquals(0, [SELECT Id FROM Account WHERE Id = :hidden WITH USER_MODE].size());
		System.assertEquals(0, [SELECT Id FROM AccountFeed WHERE Id = :projectedOwned WITH USER_MODE].size());
		System.assertEquals(0, [SELECT Id FROM AccountFeed WHERE Id = :importedOwned WITH USER_MODE].size());
		System.assertEquals(0, [SELECT Id, ParentId FROM AccountFeed WHERE Id = :importedOwnerless WITH USER_MODE].size());
		System.assertEquals(0, [SELECT COUNT() FROM AccountFeed WHERE ParentId = :hidden WITH USER_MODE]);
		System.assertEquals(1, [SELECT COUNT() FROM AccountFeed WITH USER_MODE]);
	`)
}

func TestRecordFeedVisibilityNativeConformance(t *testing.T) {
	f, err := os.Open("testdata/conformance/record_feed_visibility/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 13 || strings.Join(rows[0], "|") != "source_api|route|reader|parent|id|id_parent|count|internal_count|child" {
		t.Fatal("incomplete native record feed observations")
	}
	for _, row := range rows[1:] {
		for _, source := range []string{"imported", "projected"} {
			t.Run(strings.Join(row[:4], "/")+"/"+source, func(t *testing.T) {
				api, route, readerType, parent := row[0], row[1], row[2], row[3]
				userType := "Standard"
				firstID := "0D5000000000001"
				if readerType == "external" {
					userType = "CspLitePortal"
					firstID = "0D5000000000002"
				}
				org, machine := importedFeedReader(t, parent, userType)
				org.APIVersion = api
				if route == "istest" {
					machine.EnableTestContext()
				}
				feedName := parent + "Feed"
				feed, posts := org.Objects[feedName], org.Objects["FeedItem"]
				const hiddenID storage.ID = "0D5000000000001"
				visible := feed.Records["0D5000000000002"]
				parentID := visible.Fields["ParentId"].ID
				hidden := visible
				hidden.ID = hiddenID
				hidden.Fields = map[string]storage.Value{
					"ParentId": storage.IDValue(parentID), "Visibility": storage.StringValue("InternalUsers"),
				}
				if source == "imported" {
					feed.PutRecord(hiddenID, hidden)
				} else {
					feed.SetRecords(nil)
					visible.Object, hidden.Object = "FeedItem", "FeedItem"
					posts.PutRecord(visible.ID, visible)
					posts.PutRecord(hidden.ID, hidden)
				}
				org.Objects[feedName], org.Objects["FeedItem"] = feed, posts

				executeRecordFeedProbe(t, machine, fmt.Sprintf(`
					Id parentId = '%[3]s';
					System.assertEquals(%[4]s, [SELECT Id FROM %[1]s WHERE ParentId = :parentId WITH USER_MODE].size());
					System.assertEquals(%[5]s, [SELECT Id, ParentId FROM %[1]s WHERE ParentId = :parentId WITH USER_MODE].size());
					System.assertEquals(%[6]s, [SELECT COUNT() FROM %[1]s WHERE ParentId = :parentId WITH USER_MODE]);
					System.assertEquals(%[7]s, [SELECT COUNT() FROM %[1]s WHERE Id = '%[8]s' WITH USER_MODE]);
					%[2]s row = [SELECT Id, (SELECT Id FROM Feeds) FROM %[2]s WHERE Id = :parentId WITH USER_MODE];
					System.assertEquals(%[9]s, row.Feeds.size());
					%[2]s windowed = [SELECT Id, (SELECT Id FROM Feeds ORDER BY Id LIMIT 1) FROM %[2]s WHERE Id = :parentId WITH USER_MODE];
					System.assertEquals(1, windowed.Feeds.size());
					System.assertEquals((Id) '%[10]s', windowed.Feeds[0].Id);
				`, feedName, parent, parentID, row[4], row[5], row[6], row[7], hiddenID, row[8], firstID))
				if len(org.Objects[feedName].Records) != len(feed.Records) {
					t.Fatal("query changed the stored feed")
				}
			})
		}
	}
}

func importedFeedReader(t *testing.T, parent, userType string) (*storage.OrgState, *VM) {
	t.Helper()
	org := storage.NewOrgState()
	org.APIVersion = "62.0"
	storage.EnsureDeterministicPlatformData(&org)
	feedName := parent + "Feed"
	for _, name := range []string{parent, feedName, "FeedItem"} {
		storage.EnsureStandardObject(&org, name)
	}
	parentObject := org.Objects[parent]
	parentID := storage.ID(parentObject.Definition.KeyPrefix + "000000000001")
	const readerID storage.ID = "005000000000002"
	parentObject.PutRecord(parentID, storage.Record{ID: parentID, Object: parent, System: storage.SystemFields{OwnerID: readerID}})
	org.Objects[parent] = parentObject

	feed := org.Objects[feedName]
	const visibleID storage.ID = "0D5000000000002"
	const ownerID storage.ID = "005000000000001"
	feed.PutRecord(visibleID, storage.Record{
		ID: visibleID, Object: feedName, System: storage.SystemFields{OwnerID: ownerID},
		Fields: map[string]storage.Value{"ParentId": storage.IDValue(parentID), "Visibility": storage.StringValue("AllUsers")},
	})
	org.Objects[feedName] = feed

	for id, profile := range org.Objects["Profile"].Records {
		if profile.Fields["Name"].String == "Standard User" {
			machine := New(nil)
			machine.SetOrg(&org)
			machine.SetCurrentUser(storage.Record{ID: readerID, Fields: map[string]storage.Value{
				"ProfileId": storage.IDValue(id), "UserType": storage.StringValue(userType),
			}})
			return &org, machine
		}
	}
	t.Fatal("missing Standard User profile for record feed parent read grant")
	return nil, nil
}
