User subject=new User(Alias='g2ura', LastName='G2Ura Principal', Email='fixture@example.invalid',
  EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US', LocaleSidKey='en_US',TimeZoneSidKey='America/Los_Angeles',
  Username='g2ura.'+DateTime.now().getTime()+'.'+Crypto.getRandomInteger()+'@example.invalid',
  ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1].Id);
subject.IsActive=false; insert subject;
