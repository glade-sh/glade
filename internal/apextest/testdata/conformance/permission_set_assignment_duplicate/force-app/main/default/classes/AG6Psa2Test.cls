@IsTest private class AG6Psa2Test {
 @IsTest static void run() {
  Id me = UserInfo.getUserId();
  Id p = [SELECT Id FROM PermissionSet WHERE Name = 'AG6P'].Id;
  Id q = [SELECT Id FROM PermissionSet WHERE Name = 'AG6Q'].Id;
  Id g = [SELECT Id FROM PermissionSetGroup WHERE DeveloperName = 'AG6G'].Id;
  List<String> z = new List<String>();
  { Savepoint sp = Database.setSavepoint(); z.add('group{');
  try {
   insert new PermissionSetAssignment(AssigneeId=me, PermissionSetGroupId=g);
   for (Database.SaveResult s : Database.insert(new List<PermissionSetAssignment>{new PermissionSetAssignment(AssigneeId=me, PermissionSetGroupId=g)}, false)) { z.add('r:' + (s.isSuccess() ? 'ok' : s.getErrors()[0].getStatusCode() + '|' + s.getErrors()[0].getMessage() + '|' + s.getErrors()[0].getFields())); }
   z.add('n=' + [SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND (PermissionSetId IN (:p, :q) OR PermissionSetGroupId = :g)]);
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|' + x.getDmlFieldNames(0) + '|row=' + x.getDmlIndex(0) + '|num=' + x.getNumDml()); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('groupTwo{');
  try {
   for (Database.SaveResult s : Database.insert(new List<PermissionSetAssignment>{new PermissionSetAssignment(AssigneeId=me, PermissionSetGroupId=g), new PermissionSetAssignment(AssigneeId=me, PermissionSetGroupId=g)}, false)) { z.add('r:' + (s.isSuccess() ? 'ok' : s.getErrors()[0].getStatusCode() + '|' + s.getErrors()[0].getMessage() + '|' + s.getErrors()[0].getFields())); }
   z.add('n=' + [SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND (PermissionSetId IN (:p, :q) OR PermissionSetGroupId = :g)]);
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|' + x.getDmlFieldNames(0) + '|row=' + x.getDmlIndex(0) + '|num=' + x.getNumDml()); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('setThenGroup{');
  try {
   insert new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p);
   for (Database.SaveResult s : Database.insert(new List<PermissionSetAssignment>{new PermissionSetAssignment(AssigneeId=me, PermissionSetGroupId=g)}, false)) { z.add('r:' + (s.isSuccess() ? 'ok' : s.getErrors()[0].getStatusCode() + '|' + s.getErrors()[0].getMessage() + '|' + s.getErrors()[0].getFields())); }
   z.add('n=' + [SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND (PermissionSetId IN (:p, :q) OR PermissionSetGroupId = :g)]);
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|' + x.getDmlFieldNames(0) + '|row=' + x.getDmlIndex(0) + '|num=' + x.getNumDml()); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('groupThenSet{');
  try {
   insert new PermissionSetAssignment(AssigneeId=me, PermissionSetGroupId=g);
   for (Database.SaveResult s : Database.insert(new List<PermissionSetAssignment>{new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p)}, false)) { z.add('r:' + (s.isSuccess() ? 'ok' : s.getErrors()[0].getStatusCode() + '|' + s.getErrors()[0].getMessage() + '|' + s.getErrors()[0].getFields())); }
   z.add('n=' + [SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND (PermissionSetId IN (:p, :q) OR PermissionSetGroupId = :g)]);
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|' + x.getDmlFieldNames(0) + '|row=' + x.getDmlIndex(0) + '|num=' + x.getNumDml()); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('deleteInsert{');
  try {
   PermissionSetAssignment a = new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p); insert a;
   delete a;
   for (Database.SaveResult s : Database.insert(new List<PermissionSetAssignment>{new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p)}, false)) { z.add('r:' + (s.isSuccess() ? 'ok' : s.getErrors()[0].getStatusCode() + '|' + s.getErrors()[0].getMessage() + '|' + s.getErrors()[0].getFields())); }
   z.add('n=' + [SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND (PermissionSetId IN (:p, :q) OR PermissionSetGroupId = :g)]);
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|' + x.getDmlFieldNames(0) + '|row=' + x.getDmlIndex(0) + '|num=' + x.getNumDml()); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('undelete{');
  try {
   PermissionSetAssignment a = new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p); insert a;
   delete a;
   Database.UndeleteResult u = Database.undelete(a.Id, false); z.add('u:' + (u.isSuccess() ? 'ok' : u.getErrors()[0].getStatusCode() + '|' + u.getErrors()[0].getMessage()));
   z.add('n=' + [SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND (PermissionSetId IN (:p, :q) OR PermissionSetGroupId = :g)]);
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|' + x.getDmlFieldNames(0) + '|row=' + x.getDmlIndex(0) + '|num=' + x.getNumDml()); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('expiry{');
  try {
   insert new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p);
   SObject b = new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p); b.put('ExpirationDate', Datetime.now().addDays(5));
   for (Database.SaveResult s : Database.insert(new List<SObject>{b}, false)) { z.add('r:' + (s.isSuccess() ? 'ok' : s.getErrors()[0].getStatusCode() + '|' + s.getErrors()[0].getMessage() + '|' + s.getErrors()[0].getFields())); }
   z.add('n=' + [SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND (PermissionSetId IN (:p, :q) OR PermissionSetGroupId = :g)]);
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|' + x.getDmlFieldNames(0) + '|row=' + x.getDmlIndex(0) + '|num=' + x.getNumDml()); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('otherUser{');
  try {
   insert new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p);
   User o = new User(Alias='ag6u', LastName='ag6', Email='capture@example.invalid', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US', LocaleSidKey='en_US', TimeZoneSidKey='GMT', ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User'].Id, Username='ag6.' + me + System.now().getTime() + '@example.invalid'); insert o;
   for (Database.SaveResult s : Database.insert(new List<PermissionSetAssignment>{new PermissionSetAssignment(AssigneeId=o.Id, PermissionSetId=p)}, false)) { z.add('r:' + (s.isSuccess() ? 'ok' : s.getErrors()[0].getStatusCode() + '|' + s.getErrors()[0].getMessage() + '|' + s.getErrors()[0].getFields())); }
   z.add('n=' + [SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND (PermissionSetId IN (:p, :q) OR PermissionSetGroupId = :g)]);
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|' + x.getDmlFieldNames(0) + '|row=' + x.getDmlIndex(0) + '|num=' + x.getNumDml()); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('profileSet{');
  try {
   Id pp = [SELECT Id FROM PermissionSet WHERE ProfileId = :UserInfo.getProfileId()].Id;
   for (Database.SaveResult s : Database.insert(new List<PermissionSetAssignment>{new PermissionSetAssignment(AssigneeId=me, PermissionSetId=pp)}, false)) { z.add('r:' + (s.isSuccess() ? 'ok' : s.getErrors()[0].getStatusCode() + '|' + s.getErrors()[0].getMessage() + '|' + s.getErrors()[0].getFields())); }
   z.add('n=' + [SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND (PermissionSetId IN (:p, :q) OR PermissionSetGroupId = :g)]);
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|' + x.getDmlFieldNames(0) + '|row=' + x.getDmlIndex(0) + '|num=' + x.getNumDml()); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  System.assert(false, 'OBS|' + String.join(z, ';'));
 }
}
