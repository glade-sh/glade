Account main = [SELECT Id FROM Account WHERE Name = 'Owned Chatter Probe Main @API@' LIMIT 1];
Account other = [SELECT Id FROM Account WHERE Name = 'Owned Chatter Probe Other @API@' LIMIT 1];
List<String> labels = new List<String>{'read','read_internal','read_empty','read_missing','read_bad','read_null'};
List<String> ids = new List<String>{main.Id,main.Id,other.Id,'001' + '000000000zzz','broken',null};
for (Integer i=0; i<labels.size(); i++) {
    try {
        ConnectApi.FeedElementPage page = ConnectApi.ChatterFeeds.getFeedElementsFromFeed(i==1 ? 'internal' : null, ConnectApi.FeedType.Record, ids[i]);
        Integer matches=0;
        Boolean typeMatches=false;
        Boolean parentMatches=false;
        Boolean storedMatches=false;
        for (ConnectApi.FeedElement element : page.elements) {
            if (element.body != null && element.body.text=='Owned plain text @API@') {
                matches++;
                typeMatches=element instanceof ConnectApi.FeedItem;
                parentMatches=element.parent.id==main.Id;
                storedMatches=[SELECT count() FROM FeedItem WHERE Id = :element.id AND ParentId = :main.Id]==1;
            }
        }
        System.debug('GLADE_FEED_RESULT='+labels[i]+'|OK|elements='+page.elements.size()+'|matches='+matches+'|isFeedItem='+typeMatches+'|parentMatches='+parentMatches+'|storedMatches='+storedMatches);
    } catch (Exception e) { System.debug('GLADE_FEED_RESULT='+labels[i]+'|ERR|'+e.getTypeName()+'|'+e.getMessage()); }
}
