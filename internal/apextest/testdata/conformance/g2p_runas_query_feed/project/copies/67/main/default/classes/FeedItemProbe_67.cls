@IsTest private without sharing class FeedItemProbe_67 {
  static String run(String soql) {
    try { List<SObject> r = Database.query(soql); return 'ok rows=' + r.size(); }
    catch (Exception e) { return 'error: ' + e.getMessage(); }
  }
  static User newUser() {
    Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
    User u = new User(Alias = 'capfd', Email = 'capfd@example.com', EmailEncodingKey = 'UTF-8',
      LastName = 'CapFeed', LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US',
      ProfileId = p.Id, TimeZoneSidKey = 'America/Los_Angeles',
      Username = 'capfd' + DateTime.now().getTime() + '@example.com');
    System.runAs(new User(Id = UserInfo.getUserId())) { insert u; }
    return u;
  }
  @IsTest static void feedItemUnfiltered() {
    Account a = new Account(Name = 'capture feed');
    insert a;
    FeedItem f = new FeedItem(ParentId = a.Id, Body = 'capture');
    insert f;
    User u = newUser();
    List<String> o = new List<String>();
    System.runAs(u) {
      o.add('unfiltered:' + run('SELECT Id FROM FeedItem'));
      o.add('ordered:' + run('SELECT Id FROM FeedItem ORDER BY CreatedDate LIMIT 5'));
      o.add('parent:' + run('SELECT Id FROM FeedItem WHERE ParentId = \'' + a.Id + '\''));
      o.add('id:' + run('SELECT Id FROM FeedItem WHERE Id = \'' + f.Id + '\''));
      o.add('bodyOnly:' + run('SELECT Id FROM FeedItem WHERE Body = \'capture\''));
    }
    System.assert(false, 'CAPFEED|' + JSON.serialize(o));
  }
}
