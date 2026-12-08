@IsTest private class FeedReview {
    static User makeUser(String alias, Id profile, Id role, Id contact) {
        return new User(Alias=alias,Email=alias+'@example.invalid',EmailEncodingKey='UTF-8',
            LastName=alias,LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='GMT',
            ProfileId=profile,UserRoleId=role,ContactId=contact,
            Username=alias+Math.abs(Crypto.getRandomInteger())+'@example.invalid');
    }
    static String countRows(String query, Id parent, Set<Id> posts, Id hidden) {
        try { return String.valueOf(Database.countQuery(query)); }
        catch (Exception e) { return e.getTypeName()+':'+e.getMessage().split('\n')[0]; }
    }
    static String listRows(String query, Id parent, Set<Id> posts, Id hidden) {
        try { return String.valueOf(Database.query(query).size()); }
        catch (Exception e) { return e.getTypeName()+':'+e.getMessage().split('\n')[0]; }
    }
    static String childRows(String query, Id parent, Set<Id> posts, Id hidden) {
        try {
            List<SObject> rows = Database.query(query);
            return rows.isEmpty() ? 'no-parent' : String.valueOf(rows[0].getSObjects('Feeds').size());
        } catch (Exception e) { return e.getTypeName()+':'+e.getMessage().split('\n')[0]; }
    }
    @IsTest static void measure() {
        UserRole role = new UserRole(Name='Feed Review Owner'); insert role;
        Id admin = [SELECT Id FROM Profile WHERE Name='System Administrator' LIMIT 1].Id;
        Id external = [SELECT Id FROM Profile WHERE Name='Customer Community User' LIMIT 1].Id;
        User owner = makeUser('feedadm',admin,role.Id,null); insert owner;
        Account a = new Account(Name='Feed review account');
        Contact c = new Contact(LastName='Feed review contact');
        Map<Id,Set<Id>> postsByParent = new Map<Id,Set<Id>>();
        Map<Id,Id> hiddenByParent = new Map<Id,Id>();
        System.runAs(owner) {
            insert a;
            c.AccountId = a.Id;
            insert c;
            for (Id parent : new List<Id>{a.Id,c.Id}) {
                List<FeedItem> seeded = new List<FeedItem>{
                    new FeedItem(ParentId=parent,Body='review internal',Visibility='InternalUsers'),
                    new FeedItem(ParentId=parent,Body='review all',Visibility='AllUsers')
                };
                insert seeded;
                postsByParent.put(parent,new Set<Id>{seeded[0].Id,seeded[1].Id});
                hiddenByParent.put(parent,seeded[0].Id);
            }
        }
        User reader=makeUser('feedread',external,null,c.Id); insert reader;
        Map<String,String> checks = new Map<String,String>();
        for (User actor : new List<User>{owner,reader}) {
            System.runAs(actor) {
                for (SObject source : new List<SObject>{a,c}) {
                    Id parent=source.Id;
                    Set<Id> posts=postsByParent.get(parent);
                    Id hidden=hiddenByParent.get(parent);
                    String obj=String.valueOf(source.getSObjectType());
                    String key=actor.Alias+'-'+obj;
                    checks.put(key+'-parent',listRows('SELECT Id FROM '+obj+' WHERE Id = :parent WITH USER_MODE',parent,posts,hidden));
                    String base=' FROM '+obj+'Feed WHERE ParentId = :parent AND Id IN :posts WITH USER_MODE';
                    checks.put(key+'-id',listRows('SELECT Id'+base,parent,posts,hidden));
                    checks.put(key+'-id-parent',listRows('SELECT Id, ParentId'+base,parent,posts,hidden));
                    checks.put(key+'-count',countRows('SELECT COUNT()'+base,parent,posts,hidden));
                    checks.put(key+'-internal',countRows('SELECT COUNT() FROM '+obj+'Feed WHERE ParentId = :parent AND Id = :hidden WITH USER_MODE',parent,posts,hidden));
                    checks.put(key+'-child',childRows('SELECT Id, (SELECT Id FROM Feeds WHERE Id IN :posts) FROM '+obj+' WHERE Id = :parent WITH USER_MODE',parent,posts,hidden));
                    checks.put(key+'-child-window',childRows('SELECT Id, (SELECT Id FROM Feeds WHERE Id = :hidden LIMIT 1) FROM '+obj+' WHERE Id = :parent WITH USER_MODE',parent,posts,hidden));
                }
            }
        }
        System.assert(false,'FEED_REVIEW|'+JSON.serialize(checks));
    }
}
