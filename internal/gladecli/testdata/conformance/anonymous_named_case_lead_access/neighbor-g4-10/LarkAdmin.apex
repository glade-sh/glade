Id profileId = [SELECT Id FROM Profile WHERE Name = 'System Administrator' LIMIT 1].Id;
User picked = new User(Alias='g4lark', Email='g4lark@example.invalid', LastName='LarkAdmin',
    EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US', LocaleSidKey='en_US', TimeZoneSidKey='America/Los_Angeles',
    ProfileId=profileId, UserName='g4lark.' + DateTime.now().getTime() + '.' + Math.abs(Crypto.getRandomInteger()) + '@example.invalid');
insert picked;
