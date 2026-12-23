public class R7Bh {
 public static String esc(Exception p) { return p.getTypeName()+'|'+p.getMessage().replaceAll('[a-zA-Z0-9]{15,18}','ID'); }
 public static User actor(String profileName) {
  User u=new User(Username='r4bh'+Crypto.getRandomLong()+'@example.invalid',Alias='r4bh',Email='r4@example.invalid',LastName='R4',ProfileId=[SELECT Id FROM Profile WHERE Name=:profileName LIMIT 1].Id,TimeZoneSidKey='America/Los_Angeles',LocaleSidKey='en_US',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US');
  System.runAs(new User(Id=UserInfo.getUserId())) { insert u; }
  return u;
 }
 static String show(List<SObject> rows) {
  if(rows.isEmpty()) return 'none';
  SObject a=rows[0]; String v='';
  for(String f:new List<String>{'HasReadAccess','HasEditAccess','HasDeleteAccess','HasTransferAccess','HasAllAccess'}) v+=(Boolean)a.get(f)?'1':'0';
  return v+' '+a.get('MaxAccessLevel');
 }
 public static Map<String,Object> access(Id userId, String name) {
  Id hours=[SELECT Id FROM BusinessHours WHERE Name=:name LIMIT 1].Id;
  Map<String,Object> o=new Map<String,Object>();
  try { o.put('inline',show([SELECT RecordId,HasReadAccess,HasEditAccess,HasDeleteAccess,HasTransferAccess,HasAllAccess,MaxAccessLevel FROM UserRecordAccess WHERE UserId=:userId AND RecordId=:hours])); } catch(Exception p) { o.put('inline',esc(p)); }
  String q='SELECT RecordId,HasReadAccess,HasEditAccess,HasDeleteAccess,HasTransferAccess,HasAllAccess,MaxAccessLevel FROM UserRecordAccess WHERE UserId=\''+userId+'\' AND RecordId=\''+hours+'\'';
  try { o.put('system',show(Database.query(q,AccessLevel.SYSTEM_MODE))); } catch(Exception p) { o.put('system',esc(p)); }
  try { o.put('user',show(Database.query(q,AccessLevel.USER_MODE))); } catch(Exception p) { o.put('user',esc(p)); }
  try { List<UserRecordAccess> two=[SELECT RecordId,HasEditAccess,MaxAccessLevel FROM UserRecordAccess WHERE UserId=:userId AND RecordId=:hours]; o.put('two',two.isEmpty()?'none':two[0].HasEditAccess+' '+two[0].MaxAccessLevel); } catch(Exception p) { o.put('two',esc(p)); }
  return o;
 }
 static String result(Database.SaveResult s) { return s.isSuccess()?'ok':s.getErrors()[0].getStatusCode()+'|'+s.getErrors()[0].getMessage(); }
 static SObject hours(Boolean renamed) {
  SObject b=Database.query('SELECT Id, Name FROM BusinessHours WHERE IsDefault = true LIMIT 1',AccessLevel.SYSTEM_MODE)[0];
  if(renamed) b.put('Name','R4 hours');
  return b;
 }
 public static Map<String,Object> writes() {
  Map<String,Object> o=new Map<String,Object>();
  for(Boolean renamed:new List<Boolean>{false,true}) {
   String k=renamed?'renamed':'same';
   for(String how:new List<String>{'statement','plain','system','user','upsert','upsertSystem','upsertUser'}) {
    Savepoint sp=Database.setSavepoint();
    try {
     SObject b=hours(renamed); String r='ok';
     if(how=='statement') update b;
     else if(how=='plain') r=result(Database.update(b,false));
     else if(how=='system') r=result(Database.update(b,false,AccessLevel.SYSTEM_MODE));
     else if(how=='user') r=result(Database.update(b,false,AccessLevel.USER_MODE));
     else if(how=='upsert') upsert b;
     else if(how=='upsertSystem') upsert as system b;
     else upsert as user b;
     o.put(k+' '+how,r+' '+(String)hours(false).get('Name'));
    } catch(Exception p) { o.put(k+' '+how,esc(p)); }
    Database.rollback(sp);
   }
  }
  return o;
 }
 public static Map<String,Object> removes() {
  Map<String,Object> o=new Map<String,Object>();
  for(String how:new List<String>{'plain','system','user'}) {
   Savepoint sp=Database.setSavepoint();
   try {
    Database.DeleteResult d=how=='plain'?Database.delete(hours(false),false):Database.delete(hours(false),false,how=='user'?AccessLevel.USER_MODE:AccessLevel.SYSTEM_MODE);
    o.put(how,d.isSuccess()?'ok':d.getErrors()[0].getStatusCode()+'|'+d.getErrors()[0].getMessage());
   } catch(Exception p) { o.put(how,esc(p)); }
   Database.rollback(sp);
  }
  return o;
 }
 public static void done(Object o) { System.assert(false,'R7|'+JSON.serialize(o)); }
}
