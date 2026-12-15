PermissionSet probe = new PermissionSet(Name='AssignmentReadbackProbe', Label='Assignment Readback Probe');
insert probe;
PermissionSetAssignment a = new PermissionSetAssignment(AssigneeId=UserInfo.getUserId(), PermissionSetId=probe.Id);
insert a;
a = [SELECT Id, IsActive FROM PermissionSetAssignment WHERE Id=:a.Id];
a.ExpirationDate = System.now().addDays(2);
update a;
a = [SELECT IsActive FROM PermissionSetAssignment WHERE Id=:a.Id];
System.assert(false, 'DIRECT_ASSIGNMENT|' + String.valueOf(a.IsActive));
