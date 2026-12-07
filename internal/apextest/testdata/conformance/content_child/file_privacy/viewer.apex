Profile viewerProfile = [SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1];
User viewer = new User(Alias='g5view', Email='viewer@example.invalid', EmailEncodingKey='UTF-8',
    LastName='Privacy reader', LanguageLocaleKey='en_US', LocaleSidKey='en_US',
    ProfileId=viewerProfile.Id, TimeZoneSidKey='America/Los_Angeles',
    Username='g5-privacy-' + DateTime.now().getTime() + '@example.invalid');
// @INSERT_VIEWER@
Id viewerId = viewer.Id;
