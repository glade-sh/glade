@IsTest private class NcProbeTest {
 @IsTest static void observeNullClear() {
  Map<String,String> output=NcProbe.observe();
  Account seed=[SELECT Id FROM Account WHERE Name='Nc seed'];
  Contact target=new Contact(LastName='Later',AccountId=seed.Id);insert target;
  User runner=new User(Alias='ncrun',Email='ncrun@example.com',EmailEncodingKey='UTF-8',LastName='NcRunner',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='America/Los_Angeles',UserName='ncrun'+Crypto.getRandomInteger()+'@example.com',ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User'].Id);
  Test.startTest();
  NcProbe.later(seed.Id,target.Id);
  System.runAs(runner) {
   try { output.put('runas/null',NcProbe.dynamicNull('NcParentV61',seed.Id)); } catch(Exception e) { output.put('runas/null','EX:'+e.getTypeName()); }
   try { output.put('runas/with',new NcProbe.Shared().run(seed.Id)); } catch(Exception e) { output.put('runas/with','EX:'+e.getTypeName()); }
  }
  Test.stopTest();
  output.put('future/null',String.valueOf([SELECT Description FROM Contact WHERE Id=:target.Id].Description));
  System.assert(false,'OBS|'+JSON.serialize(output));
 }
}
