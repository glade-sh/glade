public class R5Bh {
 public static String esc(Exception p) { return p.getTypeName()+'|'+p.getMessage().replaceAll('[a-zA-Z0-9]{15,18}','ID'); }
 public static User actor(String profileName) {
  User u=new User(Username='r5bh'+Crypto.getRandomLong()+'@example.invalid',Alias='r5bh',Email='r5@example.invalid',LastName='R5',ProfileId=[SELECT Id FROM Profile WHERE Name=:profileName LIMIT 1].Id,TimeZoneSidKey='America/Los_Angeles',LocaleSidKey='en_US',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US');
  System.runAs(new User(Id=UserInfo.getUserId())) { insert u; }
  return u;
 }
 static String saved(List<Database.SaveResult> all) { String r=''; for(Database.SaveResult s:all) r+=(s.isSuccess()?'ok':s.getErrors()[0].getStatusCode()+'|'+s.getErrors()[0].getMessage())+';'; return r; }
 static String gone(List<Database.DeleteResult> all) { String r=''; for(Database.DeleteResult s:all) r+=(s.isSuccess()?'ok':s.getErrors()[0].getStatusCode()+'|'+s.getErrors()[0].getMessage())+';'; return r; }
 static SObject hours(Boolean fresh) {
  if(!fresh) return Database.query('SELECT Id, Name FROM BusinessHours WHERE IsDefault = true LIMIT 1',AccessLevel.SYSTEM_MODE)[0];
  SObject b=Schema.getGlobalDescribe().get('BusinessHours').newSObject(); b.put('Name','R5 hours'); return b;
 }
 static String one(String how) {
  SObject b=hours(how.startsWith('insert')); List<SObject> l=new List<SObject>{b};
  if(how=='insertStatement') insert b;
  else if(how=='insertStatementSystem') insert as system b;
  else if(how=='insertStatementUser') insert as user b;
  else if(how=='insertPlain') return saved(new List<Database.SaveResult>{Database.insert(b,false)});
  else if(how=='insertSystem') return saved(new List<Database.SaveResult>{Database.insert(b,false,AccessLevel.SYSTEM_MODE)});
  else if(how=='insertUser') return saved(new List<Database.SaveResult>{Database.insert(b,false,AccessLevel.USER_MODE)});
  else if(how=='updateStatementSystem') update as system b;
  else if(how=='updateStatementUser') update as user b;
  else if(how=='updateListStatement') update l;
  else if(how=='updateListPlain') return saved(Database.update(l,false));
  else if(how=='updateListSystem') return saved(Database.update(l,false,AccessLevel.SYSTEM_MODE));
  else if(how=='updateListUser') return saved(Database.update(l,false,AccessLevel.USER_MODE));
  else if(how=='deleteStatement') delete b;
  else if(how=='deleteStatementSystem') delete as system b;
  else if(how=='deleteStatementUser') delete as user b;
  else if(how=='deleteListPlain') return gone(Database.delete(l,false));
  else if(how=='deleteListSystem') return gone(Database.delete(l,false,AccessLevel.SYSTEM_MODE));
  else if(how=='deleteListUser') return gone(Database.delete(l,false,AccessLevel.USER_MODE));
  return 'ok';
 }
 public static Map<String,Object> all() {
  Map<String,Object> o=new Map<String,Object>();
  for(String how:new List<String>{'insertStatement','insertStatementSystem','insertStatementUser','insertPlain','insertSystem','insertUser','updateStatementSystem','updateStatementUser','updateListStatement','updateListPlain','updateListSystem','updateListUser','deleteStatement','deleteStatementSystem','deleteStatementUser','deleteListPlain','deleteListSystem','deleteListUser'}) {
   Savepoint sp=Database.setSavepoint();
   try { o.put(how,one(how)); } catch(Exception p) { o.put(how,esc(p)); }
   Database.rollback(sp);
  }
  return o;
 }
 public static void done(Object o) { System.assert(false,'R5|'+JSON.serialize(o)); }
}
