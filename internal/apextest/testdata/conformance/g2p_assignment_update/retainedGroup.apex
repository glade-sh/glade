User actor = new User(ProfileId=UserInfo.getProfileId(),
    LastName='Probe', Alias='gpactor', Email='actor@example.invalid',
    Username='probe.' + EncodingUtil.convertToHex(Crypto.generateAesKey(128)) + '@example.invalid',
    EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US',
    LocaleSidKey='en_US', TimeZoneSidKey='America/Los_Angeles');
insert actor;
Id target = [SELECT Id FROM PermissionSetGroup WHERE DeveloperName='ProbeGroup'].Id;
PermissionSetAssignment a = new PermissionSetAssignment(AssigneeId=actor.Id, PermissionSetGroupId=target);
insert a;
a.IsRevoked = true;
String outcome;
try { update a; outcome='ok'; } catch (DmlException e) { outcome=String.valueOf(e.getDmlStatusCode(0)) + '|' + e.getDmlMessage(0); }
System.assert(false, 'OBS|' + outcome);
