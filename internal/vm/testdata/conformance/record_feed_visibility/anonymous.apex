Savepoint rollbackPoint=Database.setSavepoint();
Account a=new Account(Name='Feed Review'); insert a;
Contact c=new Contact(LastName='Feed Review',AccountId=a.Id); insert c;
Map<String,Integer> checks=new Map<String,Integer>();
for (SObject source : new List<SObject>{a,c}) {
    Id parent=source.Id;
    String obj=String.valueOf(source.getSObjectType());
    List<FeedItem> seeded=new List<FeedItem>{
        new FeedItem(ParentId=parent,Body='review internal',Visibility='InternalUsers'),
        new FeedItem(ParentId=parent,Body='review all',Visibility='AllUsers')
    };
    insert seeded;
    Set<Id> posts=new Set<Id>{seeded[0].Id,seeded[1].Id};
    Id hidden=seeded[0].Id;
    String base=' FROM '+obj+'Feed WHERE ParentId = :parent AND Id IN :posts WITH USER_MODE';
    checks.put(obj+'-id',Database.query('SELECT Id'+base).size());
    checks.put(obj+'-id-parent',Database.query('SELECT Id, ParentId'+base).size());
    checks.put(obj+'-count',Database.countQuery('SELECT COUNT()'+base));
    checks.put(obj+'-internal',Database.countQuery('SELECT COUNT() FROM '+obj+'Feed WHERE Id = :hidden WITH USER_MODE'));
    checks.put(obj+'-child',Database.query('SELECT Id, (SELECT Id FROM Feeds WHERE Id IN :posts) FROM '+obj+' WHERE Id = :parent WITH USER_MODE')[0].getSObjects('Feeds').size());
}
System.debug('FEED_REVIEW|'+JSON.serialize(checks));
Database.rollback(rollbackPoint);
