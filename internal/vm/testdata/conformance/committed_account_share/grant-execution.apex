Id reader = [SELECT Id FROM User WHERE LastName='CommittedShareReader'].Id;
Id grantId = [SELECT Id FROM PermissionSet WHERE Name='CommittedShareExecution'].Id;
if ([SELECT COUNT() FROM PermissionSetAssignment WHERE PermissionSetId=:grantId AND AssigneeId=:reader] == 0) {
    insert new PermissionSetAssignment(AssigneeId=reader, PermissionSetId=grantId);
}
