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
  z.add(ps.Name+'='+[SELECT Id FROM PermissionSetAssignment WHERE Id=:key].size()+'/'+[SELECT Id FROM PermissionSetAssignment WHERE Id=:key ALL ROWS].size());
 } catch (Exception ex) { z.add(ps.Name+'='+ex.getTypeName()); }
}
z.add('inline='+[SELECT Id FROM PermissionSetAssignment WHERE Id IN :ids].size()+'/'+[SELECT Id FROM PermissionSetAssignment WHERE Id IN :ids ALL ROWS].size());
z.add('dynamic='+Database.query('SELECT Id FROM PermissionSetAssignment WHERE Id IN :ids').size()+'/'+Database.query('SELECT Id FROM PermissionSetAssignment WHERE Id IN :ids ALL ROWS').size());
System.assert(false,'OBS|'+String.join(z,'|'));
} }
