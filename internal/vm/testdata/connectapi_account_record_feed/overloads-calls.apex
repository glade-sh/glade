Savepoint start = Database.setSavepoint();
try {
    Account account = new Account(Name = 'Owned record feed lookup probe');
    insert account;
    String accountId = String.valueOf(account.Id);
    ConnectApi.FeedElement posted = ConnectApi.ChatterFeeds.postFeedElement(null, accountId, ConnectApi.FeedElementType.FeedItem, 'Public workflow plain post');
    FeedItem stored = [SELECT Id, ParentId, Body FROM FeedItem WHERE ParentId = :account.Id];
    System.debug('GLADE_PUBLIC_FEED=' + 'post|' + (posted instanceof ConnectApi.FeedItem) + '|' + (posted.id == String.valueOf(stored.Id)) + '|' + stored.Body + '|' + posted.body.text);
    ConnectApi.FeedElement read = ConnectApi.ChatterFeeds.getFeedElement('internal', posted.id.substring(0, 15));
    System.debug('GLADE_PUBLIC_FEED=' + 'read|' + (read instanceof ConnectApi.FeedItem) + '|' + (read.id == posted.id) + '|' + (read.parent.id == accountId) + '|' + read.body.text + '|' + read.body.messageSegments[0].text);
    ConnectApi.Comment comment = ConnectApi.ChatterFeeds.postCommentToFeedElement(null, posted.id, 'Public workflow comment');
    ConnectApi.CommentPage page = ConnectApi.ChatterFeeds.getCommentsForFeedElement(null, posted.id);
    System.debug('GLADE_PUBLIC_FEED=' + 'comments|' + page.items.size() + '|' + (page.items[0].id == comment.id) + '|' + page.items[0].body.text);
    delete stored;
    for (String id : new List<String>{null, 'invalid', accountId, '0D50000000000zA', posted.id}) {
        try {
            ConnectApi.ChatterFeeds.getFeedElement(null, id);
            System.debug('GLADE_PUBLIC_FEED=get-error|unexpected');
        } catch (Exception e) {
            System.debug('GLADE_PUBLIC_FEED=get-error|' + e.getTypeName() + '|' + e.getMessage().replace(accountId, '<account-id>'));
        }
    }
    delete account;
    try {
        ConnectApi.ChatterFeeds.postFeedElement(null, accountId, ConnectApi.FeedElementType.FeedItem, 'Must not persist');
        System.debug('GLADE_PUBLIC_FEED=post-error|unexpected');
    } catch (Exception e) {
        System.debug('GLADE_PUBLIC_FEED=post-error|' + e.getTypeName() + '|' + e.getMessage().replace(accountId, '<account-id>'));
    }
} finally {
    Database.rollback(start);
}
