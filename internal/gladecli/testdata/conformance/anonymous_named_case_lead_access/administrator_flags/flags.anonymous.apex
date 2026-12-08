User subject = [SELECT Id,IsActive,UserRoleId FROM User WHERE LastName='FirOracleAdministrator' LIMIT 1];
Case sampleCase = new Case(Subject='Fir oracle case');
insert sampleCase;
Lead sampleLead = new Lead(LastName='Fir oracle lead', Company='Fir oracle works');
insert sampleLead;
List<String> values = new List<String>();
for (Id recordId : new List<Id>{sampleCase.Id,sampleLead.Id}) {
    List<UserRecordAccess> found = [SELECT RecordId,HasReadAccess,HasEditAccess,HasDeleteAccess,HasTransferAccess,HasAllAccess,MaxAccessLevel FROM UserRecordAccess WHERE UserId=:subject.Id AND RecordId=:recordId];
    String item = String.valueOf(found.size());
    for (UserRecordAccess row : found) item += '/' + row.HasReadAccess + '/' + row.HasEditAccess + '/' + row.HasDeleteAccess + '/' + row.HasTransferAccess + '/' + row.HasAllAccess + '/' + row.MaxAccessLevel;
    values.add(item);
}
System.assert(false, 'ORACLE ' + subject.IsActive + '/' + (subject.UserRoleId != null) + ' Case,Lead=' + String.join(values,','));
