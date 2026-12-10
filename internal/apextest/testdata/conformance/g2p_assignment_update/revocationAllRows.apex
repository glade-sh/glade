User actor = new User(ProfileId=UserInfo.getProfileId(),
    LastName='Probe', Alias='gpactor', Email='actor@example.invalid',
    Username='probe.' + EncodingUtil.convertToHex(Crypto.generateAesKey(128)) + '@example.invalid',
    EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US',
    LocaleSidKey='en_US', TimeZoneSidKey='America/Los_Angeles');
insert actor;
Id target = [SELECT Id FROM PermissionSet WHERE Name='ProbeA'].Id;
PermissionSetAssignment a = new PermissionSetAssignment(AssigneeId=actor.Id, PermissionSetId=target);
insert a;
a = new PermissionSetAssignment(Id=a.Id);
a.IsRevoked = true;
Database.SaveResult updated = Database.update(a,false);
String outcome = updated.isSuccess() ? 'ok' : String.valueOf(updated.getErrors()[0].getStatusCode()) + '|' + updated.getErrors()[0].getMessage();
Integer remaining = [SELECT COUNT() FROM PermissionSetAssignment WHERE Id=:a.Id ALL ROWS];
System.assert(false, 'OBS|' + outcome + '/' + remaining);
