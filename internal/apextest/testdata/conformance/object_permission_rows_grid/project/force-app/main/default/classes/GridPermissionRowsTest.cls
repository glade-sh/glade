@IsTest private class GridPermissionRowsTest {
 static String facets(String label) {
  Schema.DescribeSObjectResult o=GridParcel__c.SObjectType.getDescribe();
  Schema.DescribeFieldResult f=GridParcel__c.Flag__c.getDescribe();
  return label+':'+o.isAccessible()+','+o.isCreateable()+','+o.isUpdateable()+','+f.isAccessible()+','+f.isCreateable()+','+f.isUpdateable();
 }
 @IsTest static void observe() {
  List<String> rows=new List<String>{facets('running')};
  User running=[SELECT Id,ProfileId FROM User WHERE Id=:UserInfo.getUserId()];
  System.runAs(running) { rows.add(facets('running-id')); }
  User actor=new User(Alias='gridobs',Email='gridobs@example.invalid',EmailEncodingKey='UTF-8',LastName='Observer',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='America/Los_Angeles',Username='gridobs-'+UserInfo.getOrganizationId()+'@example.invalid',ProfileId=[SELECT Id FROM Profile WHERE Name='Grid Observer'].Id);
  insert actor;
  System.runAs(actor) { rows.add(facets('profile')); }
  insert new PermissionSetAssignment(AssigneeId=actor.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='GridEmpty'].Id);
  System.runAs(actor) { rows.add(facets('empty')); }
  insert new PermissionSetAssignment(AssigneeId=actor.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='GridObject'].Id);
  System.runAs(actor) { rows.add(facets('object')); }
  insert new PermissionSetAssignment(AssigneeId=actor.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='GridFull'].Id);
  System.runAs(actor) { rows.add(facets('full')); }
  System.assert(false,'PERMISSION_ROWS|'+String.join(rows,';')+'|END');
 }
}
