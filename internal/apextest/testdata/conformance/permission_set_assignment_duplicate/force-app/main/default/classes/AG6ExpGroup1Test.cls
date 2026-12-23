@IsTest private class AG6ExpGroup1Test {
 @IsTest static void run() {
  Id me = UserInfo.getUserId();
  Id p = [SELECT Id FROM PermissionSet WHERE Name = 'AG6P'].Id;
  Id g = [SELECT Id FROM PermissionSetGroup WHERE DeveloperName = 'AG6G'].Id;
  List<String> z = new List<String>();
  { Savepoint sp = Database.setSavepoint(); z.add('past{');
  try {
   SObject a = new PermissionSetAssignment(AssigneeId=me, PermissionSetGroupId=g); a.put('ExpirationDate', Datetime.now().addDays(-2));
   for (Database.SaveResult r : Database.insert(new List<SObject>{a}, false)) { z.add('first=' + (r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode() + '|' + r.getErrors()[0].getMessage() + '|' + r.getErrors()[0].getFields())); }
   z.add('n=' + Database.countQuery('SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND PermissionSetGroupId = :g') + ',all=' + Database.countQuery('SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND PermissionSetGroupId = :g ALL ROWS'));
   for (Database.SaveResult r : Database.insert(new List<SObject>{new PermissionSetAssignment(AssigneeId=me, PermissionSetGroupId=g)}, false)) { z.add('again=' + (r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode() + '|' + r.getErrors()[0].getMessage() + '|' + r.getErrors()[0].getFields())); }
   z.add('n=' + Database.countQuery('SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND PermissionSetGroupId = :g') + ',all=' + Database.countQuery('SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND PermissionSetGroupId = :g ALL ROWS'));
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|row=' + x.getDmlIndex(0)); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('pastPast{');
  try {
   SObject a = new PermissionSetAssignment(AssigneeId=me, PermissionSetGroupId=g); a.put('ExpirationDate', Datetime.now().addDays(-2));
   for (Database.SaveResult r : Database.insert(new List<SObject>{a}, false)) { z.add('first=' + (r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode() + '|' + r.getErrors()[0].getMessage() + '|' + r.getErrors()[0].getFields())); }
   SObject b = new PermissionSetAssignment(AssigneeId=me, PermissionSetGroupId=g); b.put('ExpirationDate', Datetime.now().addDays(-2));
   for (Database.SaveResult r : Database.insert(new List<SObject>{b}, false)) { z.add('again=' + (r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode() + '|' + r.getErrors()[0].getMessage() + '|' + r.getErrors()[0].getFields())); }
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|row=' + x.getDmlIndex(0)); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('updated{');
  try {
   SObject a = new PermissionSetAssignment(AssigneeId=me, PermissionSetGroupId=g); insert a;
   SObject u = new PermissionSetAssignment(Id = a.Id); u.put('ExpirationDate', Datetime.now().addDays(-2));
   for (Database.SaveResult r : Database.update(new List<SObject>{u}, false)) { z.add('expire=' + (r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode() + '|' + r.getErrors()[0].getMessage() + '|' + r.getErrors()[0].getFields())); }
   z.add('n=' + Database.countQuery('SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND PermissionSetGroupId = :g') + ',all=' + Database.countQuery('SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :me AND PermissionSetGroupId = :g ALL ROWS'));
   for (Database.SaveResult r : Database.insert(new List<SObject>{new PermissionSetAssignment(AssigneeId=me, PermissionSetGroupId=g)}, false)) { z.add('again=' + (r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode() + '|' + r.getErrors()[0].getMessage() + '|' + r.getErrors()[0].getFields())); }
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|row=' + x.getDmlIndex(0)); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  { Savepoint sp = Database.setSavepoint(); z.add('activePast{');
  try {
   insert new PermissionSetAssignment(AssigneeId=me, PermissionSetGroupId=g);
   SObject b = new PermissionSetAssignment(AssigneeId=me, PermissionSetGroupId=g); b.put('ExpirationDate', Datetime.now().addDays(-2));
   for (Database.SaveResult r : Database.insert(new List<SObject>{b}, false)) { z.add('again=' + (r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode() + '|' + r.getErrors()[0].getMessage() + '|' + r.getErrors()[0].getFields())); }
  } catch (DmlException x) { z.add('throw:' + x.getDmlStatusCode(0) + '|' + x.getDmlMessage(0) + '|row=' + x.getDmlIndex(0)); }
  catch (Exception x) { z.add('throw:' + x.getTypeName() + '|' + x.getMessage()); }
  z.add('}'); Database.rollback(sp); }
  System.assert(false, 'OBS|' + String.join(z, ';'));
 }
}
