@IsTest private class AG6ExpSet2Test {
 @IsTest static void run() {
  Id me = UserInfo.getUserId();
  Id p = [SELECT Id FROM PermissionSet WHERE Name = 'AG6P'].Id;
  Id g = [SELECT Id FROM PermissionSetGroup WHERE DeveloperName = 'AG6G'].Id;
  List<String> z = new List<String>();
  { Savepoint sp = Database.setSavepoint(); z.add('pastListTrue{');
  try {
   SObject a = new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p); a.put('ExpirationDate', Datetime.now().addDays(-2));
   insert a;
   try { for (Database.SaveResult r : Database.insert(new List<SObject>{new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p), new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p)}, true)) { z.add('list=' + (r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode() + '|' + r.getErrors()[0].getMessage() + '|' + r.getErrors()[0].getFields())); } } catch (DmlException x) { z.add('list=throw:' + x.getDmlStatusCode(0) + '|row=' + x.getDmlIndex(0) + '|num=' + x.getNumDml()); }
   z.add('n=' + Database.countQuery('SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND PermissionSetId = :p') + ',all=' + Database.countQuery('SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND PermissionSetId = :p ALL ROWS'));
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|row=' + x.getDmlIndex(0)); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('pastListFalse{');
  try {
   SObject a = new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p); a.put('ExpirationDate', Datetime.now().addDays(-2));
   insert a;
   for (Database.SaveResult r : Database.insert(new List<SObject>{new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p), new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p)}, false)) { z.add('list=' + (r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode() + '|' + r.getErrors()[0].getMessage() + '|' + r.getErrors()[0].getFields())); }
   z.add('n=' + Database.countQuery('SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND PermissionSetId = :p') + ',all=' + Database.countQuery('SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND PermissionSetId = :p ALL ROWS'));
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|row=' + x.getDmlIndex(0)); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('listTrue{');
  try {
   try { for (Database.SaveResult r : Database.insert(new List<SObject>{new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p), new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p)}, true)) { z.add('list=' + (r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode() + '|' + r.getErrors()[0].getMessage() + '|' + r.getErrors()[0].getFields())); } } catch (DmlException x) { z.add('list=throw:' + x.getDmlStatusCode(0) + '|row=' + x.getDmlIndex(0) + '|num=' + x.getNumDml()); }
   z.add('n=' + Database.countQuery('SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND PermissionSetId = :p') + ',all=' + Database.countQuery('SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND PermissionSetId = :p ALL ROWS'));
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|row=' + x.getDmlIndex(0)); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('listFalse{');
  try {
   for (Database.SaveResult r : Database.insert(new List<SObject>{new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p), new PermissionSetAssignment(AssigneeId=me, PermissionSetId=p)}, false)) { z.add('list=' + (r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode() + '|' + r.getErrors()[0].getMessage() + '|' + r.getErrors()[0].getFields())); }
   z.add('n=' + Database.countQuery('SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND PermissionSetId = :p') + ',all=' + Database.countQuery('SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND PermissionSetId = :p ALL ROWS'));
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|row=' + x.getDmlIndex(0)); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  System.assert(false, 'OBS|' + String.join(z, ';'));
 }
}
