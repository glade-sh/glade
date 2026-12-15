String accountId = '001' + '000000000101';
String feedId = '0D5' + '000000000101';

System.debug('GLADE_FEED_RESULT=readAccess|' + Schema.sObjectType.Account.isAccessible());
try {
    ConnectApi.ChatterFeeds.getFeedElementsFromFeed(null, ConnectApi.FeedType.Record, accountId);
    System.debug('GLADE_FEED_RESULT=read|unexpected');
} catch (Exception e) {
    System.debug('GLADE_FEED_RESULT=read|' + e.getTypeName() + '|' + e.getMessage());
}

ConnectApi.TextSegmentInput segment = new ConnectApi.TextSegmentInput();
segment.text = 'Must not persist';
ConnectApi.MessageBodyInput body = new ConnectApi.MessageBodyInput();
body.messageSegments = new List<ConnectApi.MessageSegmentInput>{segment};
ConnectApi.FeedItemInput input = new ConnectApi.FeedItemInput();
input.body = body;
input.subjectId = accountId;
input.feedElementType = ConnectApi.FeedElementType.FeedItem;
try {
    ConnectApi.ChatterFeeds.postFeedElement(null, input);
    System.debug('GLADE_FEED_RESULT=post|unexpected');
} catch (Exception e) {
    System.debug('GLADE_FEED_RESULT=post|' + e.getTypeName() + '|' + e.getMessage());
}

try {
    ConnectApi.ChatterFeeds.postCommentToFeedElement(null, feedId, 'Must not persist');
    System.debug('GLADE_FEED_RESULT=comment|unexpected');
} catch (Exception e) {
    System.debug('GLADE_FEED_RESULT=comment|' + e.getTypeName() + '|' + e.getMessage());
}
