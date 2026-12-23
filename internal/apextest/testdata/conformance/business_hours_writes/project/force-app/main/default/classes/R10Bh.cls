public class R10Bh {
 public static String esc(Exception p) { return p.getTypeName()+'|'+p.getMessage().replaceAll('[a-zA-Z0-9]{15,18}','ID'); }
 public static String row(Boolean ok, List<Database.Error> errors) { return (ok?'ok':errors[0].getStatusCode()+'|'+errors[0].getMessage().replaceAll('[a-zA-Z0-9]{15,18}','ID'))+';'; }
 public static User actor(String profileName) {
  User u=new User(Username='r10bh'+Crypto.getRandomLong()+'@example.invalid',Alias='r10bh',Email='r10@example.invalid',LastName='R10',ProfileId=[SELECT Id FROM Profile WHERE Name=:profileName LIMIT 1].Id,TimeZoneSidKey='America/Los_Angeles',LocaleSidKey='en_US',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US');
  System.runAs(new User(Id=UserInfo.getUserId())) { insert u; }
  return u;
 }
 static String one(String how) {
  SObject o=Database.query('SELECT Id, Name FROM BusinessHours WHERE IsDefault = true LIMIT 1',AccessLevel.SYSTEM_MODE)[0]; Id i=o.Id; String r=''; Account a;
  if(how.contains('Mixed')) { a=new Account(Name='R10'); insert a; if(how.startsWith('undelete')) delete a; }
  if(how=='deleteId') { Database.DeleteResult s=Database.delete(i); r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='deleteIdFalse') { Database.DeleteResult s=Database.delete(i,false); r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='deleteIdTrue') { Database.DeleteResult s=Database.delete(i,true); r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='deleteIdSystem') { Database.DeleteResult s=Database.delete(i,false,AccessLevel.SYSTEM_MODE); r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='deleteIdUser') { Database.DeleteResult s=Database.delete(i,false,AccessLevel.USER_MODE); r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='deleteIdSystemAll') { Database.DeleteResult s=Database.delete(i,true,AccessLevel.SYSTEM_MODE); r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='deleteIdUserAll') { Database.DeleteResult s=Database.delete(i,true,AccessLevel.USER_MODE); r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='deleteIds') { for(Database.DeleteResult s:Database.delete(new List<Id>{i})) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='deleteIdsFalse') { for(Database.DeleteResult s:Database.delete(new List<Id>{i},false)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='deleteIdsTrue') { for(Database.DeleteResult s:Database.delete(new List<Id>{i},true)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='deleteIdsSystem') { for(Database.DeleteResult s:Database.delete(new List<Id>{i},false,AccessLevel.SYSTEM_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='deleteIdsUser') { for(Database.DeleteResult s:Database.delete(new List<Id>{i},false,AccessLevel.USER_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='deleteIdsSystemAll') { for(Database.DeleteResult s:Database.delete(new List<Id>{i},true,AccessLevel.SYSTEM_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='deleteIdsUserAll') { for(Database.DeleteResult s:Database.delete(new List<Id>{i},true,AccessLevel.USER_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='deleteMixedIds') { for(Database.DeleteResult s:Database.delete(new List<Id>{a.Id,i})) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='deleteMixedIdsFalse') { for(Database.DeleteResult s:Database.delete(new List<Id>{a.Id,i},false)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='deleteMixedIdsTrue') { for(Database.DeleteResult s:Database.delete(new List<Id>{a.Id,i},true)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='deleteMixedIdsSystem') { for(Database.DeleteResult s:Database.delete(new List<Id>{a.Id,i},false,AccessLevel.SYSTEM_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='deleteMixedIdsUser') { for(Database.DeleteResult s:Database.delete(new List<Id>{a.Id,i},false,AccessLevel.USER_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='deleteMixedIdsSystemAll') { for(Database.DeleteResult s:Database.delete(new List<Id>{a.Id,i},true,AccessLevel.SYSTEM_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='deleteMixedIdsUserAll') { for(Database.DeleteResult s:Database.delete(new List<Id>{a.Id,i},true,AccessLevel.USER_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteId') { Database.UndeleteResult s=Database.undelete(i); r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteIdFalse') { Database.UndeleteResult s=Database.undelete(i,false); r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteIdTrue') { Database.UndeleteResult s=Database.undelete(i,true); r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteIdSystem') { Database.UndeleteResult s=Database.undelete(i,false,AccessLevel.SYSTEM_MODE); r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteIdUser') { Database.UndeleteResult s=Database.undelete(i,false,AccessLevel.USER_MODE); r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteIdSystemAll') { Database.UndeleteResult s=Database.undelete(i,true,AccessLevel.SYSTEM_MODE); r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteIdUserAll') { Database.UndeleteResult s=Database.undelete(i,true,AccessLevel.USER_MODE); r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteIds') { for(Database.UndeleteResult s:Database.undelete(new List<Id>{i})) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteIdsFalse') { for(Database.UndeleteResult s:Database.undelete(new List<Id>{i},false)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteIdsTrue') { for(Database.UndeleteResult s:Database.undelete(new List<Id>{i},true)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteIdsSystem') { for(Database.UndeleteResult s:Database.undelete(new List<Id>{i},false,AccessLevel.SYSTEM_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteIdsUser') { for(Database.UndeleteResult s:Database.undelete(new List<Id>{i},false,AccessLevel.USER_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteIdsSystemAll') { for(Database.UndeleteResult s:Database.undelete(new List<Id>{i},true,AccessLevel.SYSTEM_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteIdsUserAll') { for(Database.UndeleteResult s:Database.undelete(new List<Id>{i},true,AccessLevel.USER_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteObject') { Database.UndeleteResult s=Database.undelete(o); r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteObjectFalse') { Database.UndeleteResult s=Database.undelete(o,false); r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteObjectTrue') { Database.UndeleteResult s=Database.undelete(o,true); r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteObjectSystem') { Database.UndeleteResult s=Database.undelete(o,false,AccessLevel.SYSTEM_MODE); r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteObjectUser') { Database.UndeleteResult s=Database.undelete(o,false,AccessLevel.USER_MODE); r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteObjectSystemAll') { Database.UndeleteResult s=Database.undelete(o,true,AccessLevel.SYSTEM_MODE); r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteObjectUserAll') { Database.UndeleteResult s=Database.undelete(o,true,AccessLevel.USER_MODE); r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteList') { for(Database.UndeleteResult s:Database.undelete(new List<SObject>{o})) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteListFalse') { for(Database.UndeleteResult s:Database.undelete(new List<SObject>{o},false)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteListTrue') { for(Database.UndeleteResult s:Database.undelete(new List<SObject>{o},true)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteListSystem') { for(Database.UndeleteResult s:Database.undelete(new List<SObject>{o},false,AccessLevel.SYSTEM_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteListUser') { for(Database.UndeleteResult s:Database.undelete(new List<SObject>{o},false,AccessLevel.USER_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteListSystemAll') { for(Database.UndeleteResult s:Database.undelete(new List<SObject>{o},true,AccessLevel.SYSTEM_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteListUserAll') { for(Database.UndeleteResult s:Database.undelete(new List<SObject>{o},true,AccessLevel.USER_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteStatement') undelete o;
  if(how=='undeleteMixedIds') { for(Database.UndeleteResult s:Database.undelete(new List<Id>{a.Id,i})) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteMixedIdsFalse') { for(Database.UndeleteResult s:Database.undelete(new List<Id>{a.Id,i},false)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteMixedIdsTrue') { for(Database.UndeleteResult s:Database.undelete(new List<Id>{a.Id,i},true)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteMixedIdsSystem') { for(Database.UndeleteResult s:Database.undelete(new List<Id>{a.Id,i},false,AccessLevel.SYSTEM_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteMixedIdsUser') { for(Database.UndeleteResult s:Database.undelete(new List<Id>{a.Id,i},false,AccessLevel.USER_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteMixedIdsSystemAll') { for(Database.UndeleteResult s:Database.undelete(new List<Id>{a.Id,i},true,AccessLevel.SYSTEM_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteMixedIdsUserAll') { for(Database.UndeleteResult s:Database.undelete(new List<Id>{a.Id,i},true,AccessLevel.USER_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteMixedList') { for(Database.UndeleteResult s:Database.undelete(new List<SObject>{a,o})) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteMixedListFalse') { for(Database.UndeleteResult s:Database.undelete(new List<SObject>{a,o},false)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteMixedListTrue') { for(Database.UndeleteResult s:Database.undelete(new List<SObject>{a,o},true)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteMixedListSystem') { for(Database.UndeleteResult s:Database.undelete(new List<SObject>{a,o},false,AccessLevel.SYSTEM_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteMixedListUser') { for(Database.UndeleteResult s:Database.undelete(new List<SObject>{a,o},false,AccessLevel.USER_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteMixedListSystemAll') { for(Database.UndeleteResult s:Database.undelete(new List<SObject>{a,o},true,AccessLevel.SYSTEM_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  if(how=='undeleteMixedListUserAll') { for(Database.UndeleteResult s:Database.undelete(new List<SObject>{a,o},true,AccessLevel.USER_MODE)) r+=row(s.isSuccess(),s.getErrors()); }
  return r;
 }
 static Map<String,Object> each(List<String> names) {
  Map<String,Object> a=new Map<String,Object>();
  for(String how:names) {
   Savepoint sp=Database.setSavepoint();
   try { a.put(how,one(how)); } catch(Exception p) { a.put(how,esc(p)); }
   Database.rollback(sp);
  }
  return a;
 }
 public static Map<String,Object> removes() { return each(new List<String>{'deleteId','deleteIdFalse','deleteIdTrue','deleteIdSystem','deleteIdUser','deleteIdSystemAll','deleteIdUserAll','deleteIds','deleteIdsFalse','deleteIdsTrue','deleteIdsSystem','deleteIdsUser','deleteIdsSystemAll','deleteIdsUserAll'}); }
 public static Map<String,Object> restoreIds() { return each(new List<String>{'undeleteId','undeleteIdFalse','undeleteIdTrue','undeleteIdSystem','undeleteIdUser','undeleteIdSystemAll','undeleteIdUserAll','undeleteIds','undeleteIdsFalse','undeleteIdsTrue','undeleteIdsSystem','undeleteIdsUser','undeleteIdsSystemAll','undeleteIdsUserAll'}); }
 public static Map<String,Object> restoreObjects() { return each(new List<String>{'undeleteObject','undeleteObjectFalse','undeleteObjectTrue','undeleteObjectSystem','undeleteObjectUser','undeleteObjectSystemAll','undeleteObjectUserAll','undeleteList','undeleteListFalse','undeleteListTrue','undeleteListSystem','undeleteListUser','undeleteListSystemAll','undeleteListUserAll','undeleteStatement'}); }
 public static Map<String,Object> removeMixed() { return each(new List<String>{'deleteMixedIds','deleteMixedIdsFalse','deleteMixedIdsTrue','deleteMixedIdsSystem','deleteMixedIdsUser','deleteMixedIdsSystemAll','deleteMixedIdsUserAll'}); }
 public static Map<String,Object> restoreMixed() { return each(new List<String>{'undeleteMixedIds','undeleteMixedIdsFalse','undeleteMixedIdsTrue','undeleteMixedIdsSystem','undeleteMixedIdsUser','undeleteMixedIdsSystemAll','undeleteMixedIdsUserAll','undeleteMixedList','undeleteMixedListFalse','undeleteMixedListTrue','undeleteMixedListSystem','undeleteMixedListUser','undeleteMixedListSystemAll','undeleteMixedListUserAll'}); }
 public static void done(Object o) { System.assert(false,'R10|'+JSON.serialize(o)); }
}
