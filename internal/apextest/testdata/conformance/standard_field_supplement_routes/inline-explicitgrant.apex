PermissionSet grantSet = new PermissionSet(Name='G4SyntheticLeadGrant', Label='G4 Synthetic Lead Grant');
insert grantSet;
Database.SaveResult grant = Database.insert(new FieldPermissions(
    ParentId=grantSet.Id, SObjectType='Lead', Field='Lead.LastTransferDate',
    PermissionsRead=true
), false);
if (!grant.isSuccess()) {
    Database.Error reason = grant.getErrors()[0];
    System.assert(false, 'G4OBS grant=' + reason.getStatusCode() + ': ' + reason.getMessage());
}
insert new PermissionSetAssignment(AssigneeId=UserInfo.getUserId(), PermissionSetId=grantSet.Id);
try {
    List<Lead> rows = [SELECT LastTransferDate FROM Lead LIMIT 1];
} catch (Exception e) {
    System.assert(false, 'G4OBS query=' + e.getTypeName() + ': ' + e.getMessage());
}
System.assert(false, 'G4OBS query=ok');
