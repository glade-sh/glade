@IsTest private class GpUpsert {
 static List<String> FLDS = new List<String>{'Opt_Txt__c', 'Opt_Lkp__c', 'Opt_Pick__c', 'Opt_Mut__c', 'Opt_Ro__c', 'Opt_Gr__c'};
 static Gp__c rec(String f) {
  Gp__c g = new Gp__c(Name = 'g');
  if (f == 'Opt_Lkp__c') { g.put(f, null); } else if (f == 'Opt_Pick__c') { g.put(f, 'A'); } else { g.put(f, 'v'); }
  return g;
 }
 static String ex(Exception e) { return e.getTypeName() + '|' + e.getMessage().replaceAll('[a-zA-Z0-9]{18}', 'ID'); }
 static String sr(Database.SaveResult s) { return s.isSuccess() ? 'ok' : 'failed ' + String.valueOf(s.getErrors()[0].getStatusCode()) + ' ' + String.valueOf(s.getErrors()[0].getFields()); }
 static User me() { return [SELECT Id FROM User WHERE Id = :UserInfo.getUserId()]; }
 static User other() {
  String tag = String.valueOf(System.now().getTime()) + String.valueOf(Math.abs(Crypto.getRandomInteger()));
  User u = new User(Username = 'g' + tag + '@example.com', Email = 'g@example.com', LastName = 'g', Alias = 'g', TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US', ProfileId = [SELECT Id FROM Profile WHERE Name = 'System Administrator'].Id);
  insert u;
  return u;
 }

 @IsTest static void t() {
  Map<String, Object> o = new Map<String, Object>();
  System.runAs(me()) {
   for (String f : FLDS) {
    List<Object> r = new List<Object>();
    try { r.add('scalar ' + Database.upsert(rec(f), true, AccessLevel.USER_MODE).isSuccess()); } catch (Exception e) { r.add('scalar ' + ex(e)); }
    try { r.add('list ' + Database.upsert(new List<Gp__c>{rec(f)}, true, AccessLevel.USER_MODE)[0].isSuccess()); } catch (Exception e) { r.add('list ' + ex(e)); }
    o.put(f, r);
   }
  }
  System.assert(false, 'OBS|' + JSON.serialize(o));
 } }