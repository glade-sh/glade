Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
String un = 'swp' + String.valueOf(Crypto.getRandomInteger()).replace('-','') + '@example.com';
User u = new User(Alias='swp', Email=un, EmailEncodingKey='UTF-8', LastName='SwpStd', LanguageLocaleKey='en_US', LocaleSidKey='en_US', TimeZoneSidKey='America/Los_Angeles', Username=un, ProfileId=p.Id);
PermissionSet ps = [SELECT Id FROM PermissionSet WHERE Name = 'Swp_Access'];
System.runAs(new User(Id = UserInfo.getUserId())) {
  insert u;
  insert new PermissionSetAssignment(AssigneeId=u.Id, PermissionSetId=ps.Id);
}
System.runAs(u) {
  try {
    insert new Gl_Obj__c(Name='sweep', Open__c='o', Secret__c='x');
    observed = 'INS_SECRET_OK';
  } catch (Exception e) {
    observed = 'INS_SECRET_EX ' + e.getTypeName() + ': ' + String.valueOf(e.getMessage()).trim();
  }
}
