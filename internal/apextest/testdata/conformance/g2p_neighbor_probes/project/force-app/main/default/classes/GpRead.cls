@IsTest private class GpRead {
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
   Map<String, Schema.SObjectField> fm = Schema.SObjectType.Gp__c.fields.getMap();
   for (String f : FLDS) {
    List<Object> r = new List<Object>();
    Schema.SObjectField tok = fm.get(f.toLowerCase());
    if (tok == null) { r.add('not in map'); } else { Schema.DescribeFieldResult d = tok.getDescribe(); r.add(d.isAccessible() + '/' + d.isCreateable() + '/' + d.isUpdateable()); }
    for (AccessType a : new List<AccessType>{AccessType.READABLE, AccessType.CREATABLE, AccessType.UPDATABLE}) {
     try { r.add(a.name() + ' ' + String.valueOf(Security.stripInaccessible(a, new List<Gp__c>{rec(f)}).getRemovedFields())); } catch (Exception e) { r.add(a.name() + ' ' + ex(e)); }
    }
    for (String m : new List<String>{'WITH SECURITY_ENFORCED', 'WITH USER_MODE'}) {
     try { Database.query('SELECT ' + f + ' FROM Gp__c ' + m); r.add(m + ' ok'); } catch (Exception e) { r.add(m + ' ' + ex(e)); }
    }
    o.put(f, r);
   }
  }
  System.assert(false, 'OBS|' + JSON.serialize(o));
 } }