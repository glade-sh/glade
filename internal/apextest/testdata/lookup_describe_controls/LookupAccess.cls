@IsTest private class LookupAccess {
 static void observe(String label) {
  Map<String,Schema.SObjectType> types=Schema.getGlobalDescribe();
  for(String k:new List<String>{'PaymentGatewayProvider.ApexAdapterId','Account.Name','Account.NoGateField__c'}) {
   Schema.SObjectType t=types.get(k.substringBefore('.'));
   Schema.SObjectField f=t==null?null:t.getDescribe().fields.getMap().get(k.substringAfter('.'));
   if (f==null){System.debug('ACCESS/'+label+'/'+k+'/null');continue;}
   Schema.DescribeFieldResult d=f.getDescribe();
   System.debug('ACCESS/'+label+'/'+k+'/'+JSON.serialize(new List<Boolean>{t.getDescribe().isAccessible(),t.getDescribe().isCreateable(),t.getDescribe().isUpdateable(),d.isAccessible(),d.isCreateable(),d.isUpdateable(),d.isFilterable(),d.isGroupable(),d.isSortable()}));
  }
 }
 @IsTest static void runAccess() {
  observe('admin');
  for(Profile profile : [SELECT Id,Name FROM Profile WHERE Name IN ('Standard User','Minimum Access - Salesforce')]){
   String u='gate058'+String.valueOf(Crypto.getRandomLong())+'@example.invalid';
   User testUser=new User(Alias='g058',LastName='Control',Email=u,Username=u,ProfileId=profile.Id,TimeZoneSidKey='America/Los_Angeles',LocaleSidKey='en_US',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US');
   insert testUser;
   System.runAs(testUser){observe(profile.Name);}
  }
 }
}