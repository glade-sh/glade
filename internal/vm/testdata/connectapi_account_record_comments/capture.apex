List<String> rows = new List<String>();
Savepoint probeStart = Database.setSavepoint();
try {
    Account a = new Account(Name = 'Glade feed conformance');
    insert a;
    FeedItem first = new FeedItem(ParentId = a.Id, Body = 'First owned probe');
    FeedItem second = new FeedItem(ParentId = a.Id, Body = 'Second owned probe');
    insert new List<FeedItem>{first, second};
    ConnectApi.Comment posted = ConnectApi.ChatterFeeds.postCommentToFeedElement(null, String.valueOf(first.Id), 'First comment');
    FeedComment stored = [SELECT Id, FeedItemId, CommentBody FROM FeedComment WHERE Id = :posted.id];
    rows.add('post|' + posted.body.text + '|' + (stored.Id == (Id) posted.id) + '|' + (stored.FeedItemId == first.Id) + '|' + stored.CommentBody);
    ConnectApi.Comment read = ConnectApi.ChatterFeeds.getComment(null, String.valueOf(posted.id));
    rows.add('read|' + (read.id == posted.id) + '|' + read.body.text);
    ConnectApi.CommentPage firstPage = ConnectApi.ChatterFeeds.getCommentsForFeedElement(null, String.valueOf(first.Id), false);
    ConnectApi.CommentPage secondPage = ConnectApi.ChatterFeeds.getCommentsForFeedElement(null, String.valueOf(second.Id), false);
    rows.add('isolation|' + firstPage.items.size() + '|' + secondPage.items.size() + '|' + (firstPage.items[0].id == posted.id));
    Savepoint middle = Database.setSavepoint();
    ConnectApi.Comment rolledBack = ConnectApi.ChatterFeeds.postCommentToFeedElement(null, String.valueOf(first.Id), 'Roll back this comment');
    Database.rollback(middle);
    rows.add('rollback|' + [SELECT count() FROM FeedComment WHERE Id = :rolledBack.id]);
    ConnectApi.Comment secondComment = ConnectApi.ChatterFeeds.postCommentToFeedElement(null, String.valueOf(first.Id), 'Second comment');
    ConnectApi.CommentPage both = ConnectApi.ChatterFeeds.getCommentsForFeedElement(null, String.valueOf(first.Id), false);
    rows.add('order|' + both.items[0].body.text + '|' + both.items[1].body.text);
    for (String id : new List<String>{null, 'invalid', '0D70000000000zA'}) {
        try {
            ConnectApi.ChatterFeeds.getComment(null, id);
            rows.add('commentFailure|' + id + '|unexpected');
        } catch (Exception e) {
            rows.add('commentFailure|' + id + '|' + e.getTypeName() + '|' + e.getMessage());
        }
    }
    for (String feedId : new List<String>{null, 'invalid', '0D50000000000zA'}) {
        try {
            ConnectApi.ChatterFeeds.postCommentToFeedElement(null, feedId, 'Cannot be stored');
            rows.add('failure|' + feedId + '|unexpected');
        } catch (Exception e) {
            rows.add('failure|' + feedId + '|' + e.getTypeName() + '|' + e.getMessage());
        }
    }
} finally {
    Database.rollback(probeStart);
}
for (String row : rows) { System.debug('GLADE_ROW|' + row); }
