@IsTest private with sharing class ModeCheck {
 @IsTest static void compareRows() {
   Profile profile = [SELECT Id FROM Profile WHERE Name='Minimum Access - Salesforce' LIMIT 1];
   String addr = 'mode.'+UserInfo.getOrganizationId()+'@example.invalid';
   User actor=new User(ProfileId=profile.Id,LastName='Reader',Alias='reader',Email=addr,Username=addr,TimeZoneSidKey='GMT',LocaleSidKey='en_US',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US');
   insert actor;
   Account hidden=new Account(Name='Hidden');
   insert hidden;
   Account owned=new Account(Name='Owned', OwnerId=actor.Id);
   insert owned;
   Map<String,Object> obs=new Map<String,Object>();
   System.runAs(actor) {
    for (String mode:new List<String>{'Inherited','Shared','System'}) {
     List<Boolean> result=new List<Boolean>();
     for(Account target:new List<Account>{owned,hidden}) {
      try {
       Flow.Interview flow=Flow.Interview.createInterview('Access'+mode,new Map<String,Object>{'targetId'=>String.valueOf(target.Id)});
       flow.start();
       result.add(flow.getVariableValue('outcome')!=null);
      } catch(Exception ex) {obs.put(mode+'Error',ex.getTypeName());}
     }
     obs.put(mode,result);
    }
   }
   System.assert(false,'OBSERVED|compareRows|'+JSON.serialize(obs));
 }
}