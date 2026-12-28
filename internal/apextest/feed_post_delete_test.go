package apextest

import "testing"

// One delete statement takes the posts of every record it deletes, and leaves
// the others (the posts are listed by record once per statement).
func TestDeleteTakesThePostsOfEveryRecord(t *testing.T) {
	runBothTiers(t, map[string]string{"PostDeletes": `@IsTest private class PostDeletes {
    @IsTest static void severalRecords() {
        List<Account> accounts = new List<Account>{new Account(Name = 'a'), new Account(Name = 'b'), new Account(Name = 'kept')};
        insert accounts;
        List<FeedItem> posts = new List<FeedItem>();
        for (Account a : accounts) {
            posts.add(new FeedItem(ParentId = a.Id, Body = a.Name));
            posts.add(new FeedItem(ParentId = a.Id, Body = a.Name));
        }
        insert posts;
        delete new List<Account>{accounts[0], accounts[1]};
        System.assertEquals(2, [SELECT COUNT() FROM FeedItem]);
        System.assertEquals(6, [SELECT Id FROM FeedItem ALL ROWS].size());
        undelete accounts[0];
        System.assertEquals(4, [SELECT COUNT() FROM FeedItem]);
    }
}`})
}
