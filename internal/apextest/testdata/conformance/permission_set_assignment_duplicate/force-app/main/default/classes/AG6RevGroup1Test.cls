@IsTest private class AG6RevGroup1Test {
 @IsTest static void run() {
  Id me = UserInfo.getUserId();
  Id p = [SELECT Id FROM PermissionSet WHERE Name = 'AG6P'].Id;
  Id g = [SELECT Id FROM PermissionSetGroup WHERE DeveloperName = 'AG6G'].Id;
  List<String> z = new List<String>();
  { Savepoint sp = Database.setSavepoint(); z.add('revoked{');
  try {
   SObject a = new PermissionSetAssignment(AssigneeId=me, PermissionSetGroupId=g); insert a;
   SObject u = new PermissionSetAssignment(Id = a.Id); u.put('IsRevoked', true);
   for (Database.SaveResult r : Database.update(new List<SObject>{u}, false)) { z.add('revoke=' + (r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode() + '|' + r.getErrors()[0].getMessage() + '|' + r.getErrors()[0].getFields())); }
   z.add('n=' + Database.countQuery('SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND PermissionSetGroupId = :g') + ',all=' + Database.countQuery('SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND PermissionSetGroupId = :g ALL ROWS'));
   for (Database.SaveResult r : Database.insert(new List<SObject>{new PermissionSetAssignment(AssigneeId=me, PermissionSetGroupId=g)}, false)) { z.add('again=' + (r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode() + '|' + r.getErrors()[0].getMessage() + '|' + r.getErrors()[0].getFields())); }
   z.add('n=' + Database.countQuery('SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND PermissionSetGroupId = :g') + ',all=' + Database.countQuery('SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND PermissionSetGroupId = :g ALL ROWS'));
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|row=' + x.getDmlIndex(0)); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('revokedListTrue{');
  try {
   SObject a = new PermissionSetAssignment(AssigneeId=me, PermissionSetGroupId=g); insert a;
   SObject u = new PermissionSetAssignment(Id = a.Id); u.put('IsRevoked', true);
   for (Database.SaveResult r : Database.update(new List<SObject>{u}, false)) { z.add('revoke=' + (r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode() + '|' + r.getErrors()[0].getMessage() + '|' + r.getErrors()[0].getFields())); }
   try { for (Database.SaveResult r : Database.insert(new List<SObject>{new PermissionSetAssignment(AssigneeId=me, PermissionSetGroupId=g), new PermissionSetAssignment(AssigneeId=me, PermissionSetGroupId=g)}, true)) { z.add('list=' + (r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode() + '|' + r.getErrors()[0].getMessage() + '|' + r.getErrors()[0].getFields())); } } catch (DmlException x) { z.add('list=throw:' + x.getDmlStatusCode(0) + '|row=' + x.getDmlIndex(0) + '|num=' + x.getNumDml()); }
   z.add('n=' + Database.countQuery('SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND PermissionSetGroupId = :g') + ',all=' + Database.countQuery('SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND PermissionSetGroupId = :g ALL ROWS'));
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|row=' + x.getDmlIndex(0)); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('revokedListFalse{');
  try {
   SObject a = new PermissionSetAssignment(AssigneeId=me, PermissionSetGroupId=g); insert a;
   SObject u = new PermissionSetAssignment(Id = a.Id); u.put('IsRevoked', true);
   for (Database.SaveResult r : Database.update(new List<SObject>{u}, false)) { z.add('revoke=' + (r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode() + '|' + r.getErrors()[0].getMessage() + '|' + r.getErrors()[0].getFields())); }
   for (Database.SaveResult r : Database.insert(new List<SObject>{new PermissionSetAssignment(AssigneeId=me, PermissionSetGroupId=g), new PermissionSetAssignment(AssigneeId=me, PermissionSetGroupId=g)}, false)) { z.add('list=' + (r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode() + '|' + r.getErrors()[0].getMessage() + '|' + r.getErrors()[0].getFields())); }
   z.add('n=' + Database.countQuery('SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND PermissionSetGroupId = :g') + ',all=' + Database.countQuery('SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND PermissionSetGroupId = :g ALL ROWS'));
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|row=' + x.getDmlIndex(0)); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  System.assert(false, 'OBS|' + String.join(z, ';'));
 }
}
