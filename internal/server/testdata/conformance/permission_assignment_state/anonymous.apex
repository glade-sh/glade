Id setId = [SELECT Id FROM PermissionSet WHERE Name='DirectAssignmentStateProbe' LIMIT 1].Id;
PermissionSetAssignment a = new PermissionSetAssignment(AssigneeId=UserInfo.getUserId(),PermissionSetId=setId);
insert a;
Boolean visible = Schema.SObjectType.PermissionSetAssignment.fields.getMap().containsKey('IsActive');
String active = 'absent';
if (visible) {
    Id assignmentId = a.Id;
    SObject saved = Database.query('SELECT IsActive FROM PermissionSetAssignment WHERE Id = :assignmentId');
    active = String.valueOf(saved.get('IsActive'));
}
System.assert(false, 'DIRECT_ASSIGNMENT|' + active);
