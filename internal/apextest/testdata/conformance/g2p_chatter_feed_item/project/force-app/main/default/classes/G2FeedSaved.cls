public class G2FeedSaved {
    public static Map<String, Object> observe() {
        Map<String, Object> row = new Map<String, Object>();
        try {
            ConnectApi.FeedItemInput input = new ConnectApi.FeedItemInput();
            input.subjectId = 'me';
            input.feedElementType = ConnectApi.FeedElementType.FeedItem;
            ConnectApi.MessageBodyInput body = new ConnectApi.MessageBodyInput();
            ConnectApi.TextSegmentInput text = new ConnectApi.TextSegmentInput();
            text.text = 'Synthetic message';
            body.messageSegments = new List<ConnectApi.MessageSegmentInput>{text};
            input.body = body;
            String communityId = null;
            ConnectApi.FeedElement posted = ConnectApi.ChatterFeeds.postFeedElement(communityId, input);
            row.put('isFeedItem', posted instanceof ConnectApi.FeedItem);
            try {
                ConnectApi.FeedItem concrete = (ConnectApi.FeedItem)posted;
                row.put('castNonNull', concrete != null);
            } catch (System.TypeException error) {
                row.put('castError', error.getMessage());
            }
            try {
                Date impossible = (Date)(Object)posted;
                row.put('dateCast', true);
            } catch (System.TypeException error) {
                row.put('typeDiagnostic', error.getMessage());
            }
        } catch (Exception error) {
            row.put('error', error.getTypeName());
            row.put('message', error.getMessage());
        }
        return row;
    }
}
