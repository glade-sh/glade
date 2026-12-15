public with sharing class ChatterRecordFeedController {
    @AuraEnabled
    public static List<Map<String, String>> listPosts(Id recordId) {
        ConnectApi.FeedElementPage feed = ConnectApi.ChatterFeeds.getFeedElementsFromFeed(
            null, ConnectApi.FeedType.Record, String.valueOf(recordId)
        );
        List<Map<String, String>> posts = new List<Map<String, String>>();
        for (ConnectApi.FeedElement element : feed.elements) {
            if (element.body != null && element.body.text != null) {
                posts.add(new Map<String, String>{'id' => element.id, 'text' => element.body.text});
            }
        }
        return posts;
    }

    @AuraEnabled
    public static String postMessage(Id recordId, String message) {
        ConnectApi.TextSegmentInput segment = new ConnectApi.TextSegmentInput();
        segment.text = message;
        ConnectApi.MessageBodyInput body = new ConnectApi.MessageBodyInput();
        body.messageSegments = new List<ConnectApi.MessageSegmentInput>{segment};
        ConnectApi.FeedItemInput input = new ConnectApi.FeedItemInput();
        input.body = body;
        input.subjectId = String.valueOf(recordId);
        input.feedElementType = ConnectApi.FeedElementType.FeedItem;
        ConnectApi.FeedElement posted = ConnectApi.ChatterFeeds.postFeedElement(null, input);
        return posted.id;
    }
}
