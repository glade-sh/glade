package vm

import "testing"

func TestAccountFeedOmittedVisibilityIsInternal(t *testing.T) {
	org, external := importedFeedReader(t, "Account", "CspLitePortal")
	feed := org.Objects["AccountFeed"]
	feed.SetRecords(nil)
	org.Objects["AccountFeed"] = feed

	internal := New(nil)
	internal.SetOrg(org)
	executeRecordFeedProbe(t, internal, `
		Id parent = '001000000000001';
		FeedItem omitted = new FeedItem(ParentId = parent, Body = 'omitted');
		FeedItem visible = new FeedItem(ParentId = parent, Body = 'shared', Visibility = 'AllUsers');
		insert new List<FeedItem>{omitted, visible};
		System.assertEquals(2, [SELECT COUNT() FROM AccountFeed WHERE ParentId = :parent]);
	`)
	executeRecordFeedProbe(t, external, `
		Id parent = '001000000000001';
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Id = :parent WITH USER_MODE]);
		List<AccountFeed> posts = [SELECT Id, Body FROM AccountFeed WHERE ParentId = :parent WITH USER_MODE];
		System.assertEquals(1, posts.size());
		System.assertEquals('shared', posts[0].Body);
	`)
	executeRecordFeedProbe(t, internal, `
		Id parent = '001000000000001';
		System.assertEquals(1, [SELECT COUNT() FROM AccountFeed WHERE ParentId = :parent AND Visibility = 'InternalUsers']);
	`)
}
