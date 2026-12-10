Account main = new Account(Name='Owned Chatter Probe Main @API@');
Account other = new Account(Name='Owned Chatter Probe Other @API@');
insert new List<Account>{main, other};
ConnectApi.FeedItemInput item = new ConnectApi.FeedItemInput();
item.subjectId = main.Id;
item.feedElementType = ConnectApi.FeedElementType.FeedItem;
ConnectApi.TextSegmentInput segment = new ConnectApi.TextSegmentInput();
segment.text = 'Owned plain text @API@';
item.body = new ConnectApi.MessageBodyInput();
item.body.messageSegments = new List<ConnectApi.MessageSegmentInput>{segment};
try {
    ConnectApi.FeedElement element = ConnectApi.ChatterFeeds.postFeedElement(null, item);
    ConnectApi.FeedItem post = (ConnectApi.FeedItem)element;
    FeedItem stored = [SELECT Id, ParentId, Body, Type FROM FeedItem WHERE Id = :post.id];
    System.debug('GLADE_FEED_RESULT=post|OK|isFeedItem='+String.valueOf(element instanceof ConnectApi.FeedItem)+'|parentMatches='+String.valueOf(post.parent.id==main.Id)+'|bodyMatches='+String.valueOf(post.body.text==segment.text)+'|segmentMatches='+String.valueOf(((ConnectApi.TextSegment)post.body.messageSegments[0]).text==segment.text)+'|storedMatches='+String.valueOf(stored.Id==post.id && stored.ParentId==main.Id && stored.Body==segment.text)+'|type='+stored.Type);
} catch (Exception e) { System.debug('GLADE_FEED_RESULT=post|ERR|'+e.getTypeName()+'|'+e.getMessage()); }
item.subjectId=Id.valueOf('001' + '000000000zzz');
try {
    ConnectApi.ChatterFeeds.postFeedElement(null, item);
    System.debug('GLADE_FEED_RESULT=post_missing|OK');
} catch (Exception e) { System.debug('GLADE_FEED_RESULT=post_missing|ERR|'+e.getTypeName()+'|'+e.getMessage()); }
