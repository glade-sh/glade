Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
String un = 'swp' + String.valueOf(Crypto.getRandomInteger()).replace('-','') + '@example.com';
User u = new User(Alias='swp', Email=un, EmailEncodingKey='UTF-8', LastName='SwpStd', LanguageLocaleKey='en_US', LocaleSidKey='en_US', TimeZoneSidKey='America/Los_Angeles', Username=un, ProfileId=p.Id);
PermissionSet ps = [SELECT Id FROM PermissionSet WHERE Name = 'Swp_Access'];
System.runAs(new User(Id = UserInfo.getUserId())) {
  insert u;
  insert new PermissionSetAssignment(AssigneeId=u.Id, PermissionSetId=ps.Id);
  insert new PermissionSetAssignment(AssigneeId=UserInfo.getUserId(), PermissionSetId=ps.Id);
}
// Setup uses only intrinsic fields: this sweep measures sharing, not field grants.
insert new Gl_Obj__c(Name='adm');
insert new Gl_Obj__c(Name='std', OwnerId=u.Id);
System.runAs(u) {
  observed = 'CNT=' + __SWEEP_HELPER__Caller.viaCallee();
}
