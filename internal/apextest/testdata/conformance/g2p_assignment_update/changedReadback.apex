User actor = new User(ProfileId=UserInfo.getProfileId(),
    LastName='Probe', Alias='gpactor', Email='actor@example.invalid',
    Username='probe.' + EncodingUtil.convertToHex(Crypto.generateAesKey(128)) + '@example.invalid',
    EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US',
    LocaleSidKey='en_US', TimeZoneSidKey='America/Los_Angeles');
insert actor;
Id target = [SELECT Id FROM PermissionSet WHERE Name='ProbeA'].Id;
PermissionSetAssignment a = new PermissionSetAssignment(AssigneeId=actor.Id, PermissionSetId=target);
insert a;
a = new PermissionSetAssignment(Id=a.Id, AssigneeId=UserInfo.getUserId(), PermissionSetId=target);
a.IsRevoked = true;
Database.SaveResult updated = Database.update(a,false);
String outcome = updated.isSuccess() ? 'ok' : String.valueOf(updated.getErrors()[0].getStatusCode()) + '|' + updated.getErrors()[0].getMessage();
List<PermissionSetAssignment> rows = [SELECT AssigneeId, IsRevoked, PermissionSetId FROM PermissionSetAssignment WHERE Id = :a.Id];
List<String> values = new List<String>{outcome, String.valueOf(rows.size())};
for (PermissionSetAssignment row : rows) {
    values.add(String.valueOf(row.AssigneeId == actor.Id));
    values.add(String.valueOf(row.AssigneeId == UserInfo.getUserId()));
    values.add(String.valueOf(row.PermissionSetId == target));
    values.add(String.valueOf(row.IsRevoked));
}
System.assert(false, 'OBS|' + String.join(values, '/'));
