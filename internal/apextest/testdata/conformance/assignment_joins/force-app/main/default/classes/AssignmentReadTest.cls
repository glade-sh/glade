@IsTest private class AssignmentReadTest { @IsTest static void visibility() {
List<String> z = new List<String>();
Set<Id> ids = new Set<Id>();
for (PermissionSet ps : [SELECT Id, Name FROM PermissionSet WHERE Name IN ('ReadLive','ReadFuture','ReadPast','ReadRevoked') ORDER BY Name]) {
 try {
  PermissionSetAssignment a = new PermissionSetAssignment(PermissionSetId=ps.Id, AssigneeId=UserInfo.getUserId());
  if (ps.Name=='ReadPast') a.put('ExpirationDate',Datetime.now().addDays(-2));
  if (ps.Name=='ReadFuture') a.put('ExpirationDate',Datetime.now().addDays(2));
  insert a;
  Id key = a.Id;
  if (ps.Name=='ReadRevoked') {
   PermissionSetAssignment u = new PermissionSetAssignment(Id=key);
   u.put('IsRevoked',true);
   update u;
  }
  ids.add(key);
  Id me=UserInfo.getUserId();
  Integer direct=[SELECT Id FROM PermissionSetAssignment WHERE Id=:key].size();
  Integer semi=[SELECT Id FROM User WHERE Id=:me AND Id IN (SELECT AssigneeId FROM PermissionSetAssignment WHERE Id=:key)].size();
  Integer anti=[SELECT Id FROM User WHERE Id=:me AND Id NOT IN (SELECT AssigneeId FROM PermissionSetAssignment WHERE Id=:key)].size();
  Integer both=[SELECT Id FROM User WHERE Id=:me AND Id IN (SELECT AssigneeId FROM PermissionSetAssignment WHERE Id=:key) ALL ROWS].size();
  z.add(ps.Name+'='+direct+'/'+semi+'/'+anti+'/'+both);
 } catch (Exception ex) { z.add(ps.Name+'='+ex.getTypeName()); }
}
Id who=UserInfo.getUserId();
for (String suffix : new List<String>{'', ' ALL ROWS', ' WITH SYSTEM_MODE', ' WITH USER_MODE'}) {
 try {
  z.add('direct='+Database.query('SELECT Id FROM PermissionSetAssignment WHERE Id IN :ids'+suffix).size());
  z.add('join='+Database.query('SELECT Id FROM User WHERE Id=:who AND Id IN (SELECT AssigneeId FROM PermissionSetAssignment WHERE Id IN :ids AND IsActive=false)'+suffix).size());
 } catch (Exception ex) { z.add('mode='+ex.getTypeName()); }
 try {
  List<User> parents=Database.query('SELECT Id,(SELECT Id FROM PermissionSetAssignments WHERE Id IN :ids) FROM User WHERE Id=:who'+suffix);
  z.add('children='+parents[0].PermissionSetAssignments.size());
 } catch (Exception ex) { z.add('children='+ex.getTypeName()); }
}
System.assert(false,'OBS|'+String.join(z,'|'));
} }
