Savepoint start = Database.setSavepoint();
try {
    Account account = new Account(Name = 'Owned record feed validation probe');
    insert account;
    for (String body : new List<String>{null, '', '   '}) {
        try {
            ConnectApi.ChatterFeeds.postFeedElement(null, String.valueOf(account.Id), ConnectApi.FeedElementType.FeedItem, body);
            System.debug('GLADE_PUBLIC_FEED=body|unexpected');
        } catch (Exception e) {
            System.debug('GLADE_PUBLIC_FEED=body|' + e.getTypeName() + '|' + e.getMessage());
        }
    }
    try {
        ConnectApi.ChatterFeeds.postFeedElement(null, '001bad', ConnectApi.FeedElementType.FeedItem, 'Owned text');
        System.debug('GLADE_PUBLIC_FEED=subject|unexpected');
    } catch (Exception e) {
        System.debug('GLADE_PUBLIC_FEED=subject|' + e.getTypeName() + '|' + e.getMessage());
    }
} finally {
    Database.rollback(start);
}
