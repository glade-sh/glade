@IsTest private without sharing class G2pRaFeedTest {
    static String bodies(List<SObject> rows) {
        List<String> out = new List<String>();
        for (SObject r : rows) {
            out.add(String.valueOf(r.get('Body')));
        }
        return String.join(out, ',');
    }

    @IsTest static void observe() {
        G2pRaData.seed();
        System.runAs(new User(Id = UserInfo.getUserId())) {
            insert new List<FeedItem>{
                new FeedItem(ParentId = G2pRaData.rows.get('A hidden'), Body = 'post on A'),
                new FeedItem(ParentId = G2pRaData.rows.get('B owned'), Body = 'post on B'),
                new FeedItem(ParentId = G2pRaData.rows.get('C manual'), Body = 'post on C'),
                new FeedItem(ParentId = G2pRaData.rows.get('F hidden'), Body = 'post on F')
            };
        }
        Set<Id> parents = new Set<Id>(G2pRaData.rows.values());
        Map<String, Object> result = new Map<String, Object>();
        result.put('before', bodies([SELECT Body FROM FeedItem WHERE ParentId IN :parents ORDER BY Body]));
        System.runAs(G2pRaData.actor) {
            result.put('feedItemDefault', bodies([SELECT Body FROM FeedItem WHERE ParentId IN :parents ORDER BY Body]));
            result.put('feedItemSystem', bodies([SELECT Body FROM FeedItem WHERE ParentId IN :parents WITH SYSTEM_MODE ORDER BY Body]));
            result.put('feedItemDynamic', bodies(Database.query('SELECT Body FROM FeedItem WHERE ParentId IN :parents ORDER BY Body', AccessLevel.SYSTEM_MODE)));
            result.put('objectFeedDefault', bodies([SELECT Body FROM G2pRaPriv__Feed ORDER BY Body]));
            result.put('objectFeedSystem', bodies([SELECT Body FROM G2pRaPriv__Feed WITH SYSTEM_MODE ORDER BY Body]));
            result.put('feedCount', [SELECT COUNT() FROM FeedItem WHERE ParentId IN :parents WITH SYSTEM_MODE]);
        }
        G2pRaData.report(result);
    }
}
