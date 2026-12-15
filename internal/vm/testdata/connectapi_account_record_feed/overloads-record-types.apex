Savepoint start = Database.setSavepoint();
try {
    Case support = new Case(Subject='Owned Case feed probe', Status='New', Origin='Phone');
    insert support;
    Opportunity sale = new Opportunity(Name='Owned Opportunity feed probe', StageName='Prospecting', CloseDate=Date.today());
    insert sale;
    for (Id parentId : new List<Id>{support.Id, sale.Id}) {
        String target = String.valueOf(parentId);
        String prefix = target.substring(0, 3);
        ConnectApi.FeedElement posted = ConnectApi.ChatterFeeds.postFeedElement(null, target, ConnectApi.FeedElementType.FeedItem, 'Owned plain post');
        ConnectApi.TextSegmentInput segment = new ConnectApi.TextSegmentInput();
        segment.text = 'Owned typed post';
        ConnectApi.MessageBodyInput body = new ConnectApi.MessageBodyInput();
        body.messageSegments = new List<ConnectApi.MessageSegmentInput>{segment};
        ConnectApi.FeedItemInput input = new ConnectApi.FeedItemInput();
        input.subjectId = target;
        input.feedElementType = ConnectApi.FeedElementType.FeedItem;
        input.body = body;
        ConnectApi.FeedElement typed = ConnectApi.ChatterFeeds.postFeedElement(null, input);
        ConnectApi.FeedElement read = ConnectApi.ChatterFeeds.getFeedElement(null, posted.id);
        ConnectApi.FeedElementPage page = ConnectApi.ChatterFeeds.getFeedElementsFromFeed(null, ConnectApi.FeedType.Record, target);
        Map<String,String> texts = new Map<String,String>();
        for (ConnectApi.FeedElement item : page.elements) {
            texts.put(item.id, item.body.text);
        }
        System.debug('GLADE_PUBLIC_FEED=' + 'post|' + prefix + '|' + (posted instanceof ConnectApi.FeedItem) + '|' + (typed instanceof ConnectApi.FeedItem) + '|' + (read.parent.id == target) + '|' + texts.get(posted.id) + '|' + texts.get(typed.id));
        ConnectApi.Comment comment = ConnectApi.ChatterFeeds.postCommentToFeedElement(null, typed.id, 'Owned reply');
        ConnectApi.CommentPage comments = ConnectApi.ChatterFeeds.getCommentsForFeedElement(null, typed.id);
        ConnectApi.Comment lookup = ConnectApi.ChatterFeeds.getComment(null, comment.id);
        System.debug('GLADE_PUBLIC_FEED=' + 'comments|' + prefix + '|' + (comments.items[0].id == comment.id) + '|' + lookup.body.text);
    }
} finally {
    Database.rollback(start);
}
