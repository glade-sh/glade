Profile standard = [SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1];
UserRole junior = [SELECT Id FROM UserRole WHERE DeveloperName='VisJunior' LIMIT 1];
insert new User(UserRoleId=junior.Id, Alias='g2view', LastName='GateObserver', ProfileId=standard.Id,
    Email='observer@example.invalid', Username='g2observer' + DateTime.now().getTime() + '@example.invalid',
    TimeZoneSidKey='America/Los_Angeles', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
