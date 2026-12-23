public class R8Bh {
 static String esc(Exception p) { return p.getTypeName()+'|'+p.getMessage().replaceAll('[a-zA-Z0-9]{15,18}','ID'); }
 public static User actor(String profileName) {
  User u=new User(Username='r8bh'+Crypto.getRandomLong()+'@example.invalid',Alias='r8bh',Email='r8@example.invalid',LastName='R8',ProfileId=[SELECT Id FROM Profile WHERE Name=:profileName LIMIT 1].Id,TimeZoneSidKey='America/Los_Angeles',LocaleSidKey='en_US',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US');
  System.runAs(new User(Id=UserInfo.getUserId())) { insert u; }
  return u;
 }
 static String saved(List<Database.SaveResult> all) { String r=''; for(Database.SaveResult s:all) r+=(s.isSuccess()?'ok':s.getErrors()[0].getStatusCode()+'|'+s.getErrors()[0].getMessage())+';'; return r; }
 static String gone(List<Database.DeleteResult> all) { String r=''; for(Database.DeleteResult s:all) r+=(s.isSuccess()?'ok':s.getErrors()[0].getStatusCode()+'|'+s.getErrors()[0].getMessage())+';'; return r; }
 static String one(String how, List<Account> a) {
  SObject b=Database.query('SELECT Id, Name FROM BusinessHours WHERE IsDefault = true LIMIT 1',AccessLevel.SYSTEM_MODE)[0];
  SObject n=Schema.getGlobalDescribe().get('BusinessHours').newSObject(); n.put('Name','R8 hours');
  List<SObject> l=new List<SObject>{a[0],b,a[1]};
  if(how=='updatePlain') return saved(Database.update(l,false));
  else if(how=='updateSystem') return saved(Database.update(l,false,AccessLevel.SYSTEM_MODE));
  else if(how=='updateUser') return saved(Database.update(l,false,AccessLevel.USER_MODE));
  else if(how=='updateStatement') update l;
  else if(how=='deletePlain') return gone(Database.delete(l,false));
  else if(how=='deleteSystem') return gone(Database.delete(l,false,AccessLevel.SYSTEM_MODE));
  else if(how=='deleteUser') return gone(Database.delete(l,false,AccessLevel.USER_MODE));
  else if(how=='upsertNew') upsert n;
  else if(how=='upsertNewUser') upsert as user n;
  else if(how=='upsertNewSystem') upsert as system n;
  else if(how=='scalarUser') return saved(new List<Database.SaveResult>{Database.update(b,false,AccessLevel.USER_MODE)});
  else if(how=='scalarDeleteUser') return gone(new List<Database.DeleteResult>{Database.delete(b,false,AccessLevel.USER_MODE)});
  else if(how=='listPlain') return saved(Database.update(new List<SObject>{b},false));
  else if(how=='statement') update b;
  else if(how=='throwUser') return saved(new List<Database.SaveResult>{Database.update(b,true,AccessLevel.USER_MODE)});
  else if(how=='throwInsertUser') return saved(new List<Database.SaveResult>{Database.insert(n,true,AccessLevel.USER_MODE)});
  return 'ok';
 }
 public static Map<String,Object> all() {
  Map<String,Object> o=new Map<String,Object>();
  List<Account> a=new List<Account>{new Account(Name='R8 a'),new Account(Name='R8 b')};
  insert as system a;
  for(String how:new List<String>{'updatePlain','updateSystem','updateUser','updateStatement','deletePlain','deleteSystem','deleteUser','upsertNew','upsertNewUser','upsertNewSystem','scalarUser','scalarDeleteUser','listPlain','statement','throwUser','throwInsertUser'}) {
   Savepoint sp=Database.setSavepoint(); Integer s=Limits.getDmlStatements(), r=Limits.getDmlRows(); String v;
   try { v=one(how,a); } catch(Exception p) { v=esc(p); }
   o.put(how,v+' '+(Limits.getDmlStatements()-s)+'/'+(Limits.getDmlRows()-r));
   Database.rollback(sp);
  }
  return o;
 }
 public static void done(Object o) { System.assert(false,'R8|'+JSON.serialize(o)); }
}
