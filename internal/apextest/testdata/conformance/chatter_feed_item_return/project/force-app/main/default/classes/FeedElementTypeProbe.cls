@IsTest
private class FeedElementTypeProbe {
    private static Map<String, Object> observePost() {
        ConnectApi.FeedItemInput input = new ConnectApi.FeedItemInput();
        input.subjectId = 'me';
        input.feedElementType = ConnectApi.FeedElementType.FeedItem;
        ConnectApi.MessageBodyInput body = new ConnectApi.MessageBodyInput();
        ConnectApi.TextSegmentInput segment = new ConnectApi.TextSegmentInput();
        segment.text = 'Synthetic message';
        body.messageSegments = new List<ConnectApi.MessageSegmentInput>{segment};
        input.body = body;

        Map<String, Object> row = new Map<String, Object>();
        ConnectApi.FeedElement result;
        try {
            result = ConnectApi.ChatterFeeds.postFeedElement(null, input);
        } catch (Exception ex) {
            row.put('postException', ex.getTypeName());
            return row;
        }
        row.put('nonNull', result != null);
        row.put('isFeedItem', result instanceof ConnectApi.FeedItem);
        try {
            // The failed conversion names the concrete runtime class.
            Date incompatible = (Date)(Object)result;
        } catch (System.TypeException ex) {
            row.put('typeDiagnostic', ex.getMessage());
        }
        try {
            ConnectApi.FeedItem item = (ConnectApi.FeedItem)result;
            row.put('castNonNull', item != null);
        } catch (System.TypeException ex) {
            row.put('castException', ex.getTypeName());
        }
        return row;
    }

    @IsTest(SeeAllData=true)
    static void post() {
        System.assert(false, 'OBSERVED|post|' + JSON.serialize(observePost()));
    }

    @IsTest
    static void siloed() {
        System.assert(false, 'OBSERVED|siloed|' + JSON.serialize(observePost()));
    }

    @IsTest
    static void construct() {
        ConnectApi.FeedElement value = new ConnectApi.FeedItem();
        Map<String, Object> row = new Map<String, Object>{
            'nonNull' => value != null,
            'isFeedItem' => value instanceof ConnectApi.FeedItem
        };
        System.assert(false, 'OBSERVED|construct|' + JSON.serialize(row));
    }
}
