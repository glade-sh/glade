@IsTest private class AG6Psa1Test {
 @IsTest static void run() {
  Id me = UserInfo.getUserId();
  Id p = [SELECT Id FROM PermissionSet WHERE Name = 'AG6P'].Id;
  Id q = [SELECT Id FROM PermissionSet WHERE Name = 'AG6Q'].Id;
  Id g = [SELECT Id FROM PermissionSetGroup WHERE DeveloperName = 'AG6G'].Id;
  List<String> z = new List<String>();
  { Savepoint sp = Database.setSavepoint(); z.add('insert{');
  try {
   insert new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p);
   insert new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p);
   z.add('n=' + [SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND (PermissionSetId IN (:p, :q) OR PermissionSetGroupId = :g)]);
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|' + x.getDmlFieldNames(0) + '|row=' + x.getDmlIndex(0) + '|num=' + x.getNumDml()); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('dbinsert{');
  try {
   insert new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p);
   for (Database.SaveResult s : Database.insert(new List<PermissionSetAssignment>{new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p)}, false)) { z.add('r:' + (s.isSuccess() ? 'ok' : s.getErrors()[0].getStatusCode() + '|' + s.getErrors()[0].getMessage() + '|' + s.getErrors()[0].getFields())); }
   z.add('n=' + [SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND (PermissionSetId IN (:p, :q) OR PermissionSetGroupId = :g)]);
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|' + x.getDmlFieldNames(0) + '|row=' + x.getDmlIndex(0) + '|num=' + x.getNumDml()); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('dbinsertAll{');
  try {
   insert new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p);
   for (Database.SaveResult s : Database.insert(new List<PermissionSetAssignment>{new PermissionSetAssignment(AssigneeId=me, PermissionSetId=q), new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p)}, true)) { z.add('r:' + (s.isSuccess() ? 'ok' : s.getErrors()[0].getStatusCode() + '|' + s.getErrors()[0].getMessage() + '|' + s.getErrors()[0].getFields())); }
   z.add('n=' + [SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND (PermissionSetId IN (:p, :q) OR PermissionSetGroupId = :g)]);
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|' + x.getDmlFieldNames(0) + '|row=' + x.getDmlIndex(0) + '|num=' + x.getNumDml()); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('upsert{');
  try {
   insert new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p);
   upsert new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p);
   z.add('n=' + [SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND (PermissionSetId IN (:p, :q) OR PermissionSetGroupId = :g)]);
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|' + x.getDmlFieldNames(0) + '|row=' + x.getDmlIndex(0) + '|num=' + x.getNumDml()); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('dbupsert{');
  try {
   insert new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p);
   for (Database.UpsertResult s : Database.upsert(new List<PermissionSetAssignment>{new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p)}, false)) { z.add('r:' + (s.isSuccess() ? 'ok,created=' + s.isCreated() : s.getErrors()[0].getStatusCode() + '|' + s.getErrors()[0].getMessage() + '|' + s.getErrors()[0].getFields())); }
   z.add('n=' + [SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND (PermissionSetId IN (:p, :q) OR PermissionSetGroupId = :g)]);
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|' + x.getDmlFieldNames(0) + '|row=' + x.getDmlIndex(0) + '|num=' + x.getNumDml()); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('twoPartial{');
  try {
   for (Database.SaveResult s : Database.insert(new List<PermissionSetAssignment>{new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p), new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p)}, false)) { z.add('r:' + (s.isSuccess() ? 'ok' : s.getErrors()[0].getStatusCode() + '|' + s.getErrors()[0].getMessage() + '|' + s.getErrors()[0].getFields())); }
   z.add('n=' + [SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND (PermissionSetId IN (:p, :q) OR PermissionSetGroupId = :g)]);
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|' + x.getDmlFieldNames(0) + '|row=' + x.getDmlIndex(0) + '|num=' + x.getNumDml()); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('twoStmt{');
  try {
   insert new List<PermissionSetAssignment>{new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p), new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p)};
   z.add('n=' + [SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND (PermissionSetId IN (:p, :q) OR PermissionSetGroupId = :g)]);
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|' + x.getDmlFieldNames(0) + '|row=' + x.getDmlIndex(0) + '|num=' + x.getNumDml()); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('twoUpsert{');
  try {
   for (Database.UpsertResult s : Database.upsert(new List<PermissionSetAssignment>{new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p), new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p)}, false)) { z.add('r:' + (s.isSuccess() ? 'ok,created=' + s.isCreated() : s.getErrors()[0].getStatusCode() + '|' + s.getErrors()[0].getMessage() + '|' + s.getErrors()[0].getFields())); }
   z.add('n=' + [SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND (PermissionSetId IN (:p, :q) OR PermissionSetGroupId = :g)]);
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|' + x.getDmlFieldNames(0) + '|row=' + x.getDmlIndex(0) + '|num=' + x.getNumDml()); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('mixed{');
  try {
   insert new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p);
   for (Database.SaveResult s : Database.insert(new List<PermissionSetAssignment>{new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p), new PermissionSetAssignment(AssigneeId=me, PermissionSetId=q), new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p)}, false)) { z.add('r:' + (s.isSuccess() ? 'ok' : s.getErrors()[0].getStatusCode() + '|' + s.getErrors()[0].getMessage() + '|' + s.getErrors()[0].getFields())); }
   z.add('n=' + [SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND (PermissionSetId IN (:p, :q) OR PermissionSetGroupId = :g)]);
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|' + x.getDmlFieldNames(0) + '|row=' + x.getDmlIndex(0) + '|num=' + x.getNumDml()); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  System.assert(false, 'OBS|' + String.join(z, ';'));
 }
}
