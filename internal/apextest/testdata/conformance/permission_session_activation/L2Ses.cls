@IsTest private class L2Ses {
 static User person() {
  String k='l2ses'+Crypto.getRandomLong();
  User u=new User(Alias='l2ses',Email='a@example.com',EmailEncodingKey='UTF-8',LastName='L',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='America/Los_Angeles',Username=k+'@example.com',ProfileId=[SELECT Id FROM Profile WHERE Name='Minimum Access - Salesforce'].Id);
  insert u; return u;
 }
 static String safe(User u) {
  String out;
  System.runAs(u) {
   Schema.DescribeSObjectResult d=SesAlpha__c.SObjectType.getDescribe();
   out='obj='+d.isAccessible()+','+d.isCreateable()+','+d.isUpdateable()+','+d.isDeletable()+' custom='+FeatureManagement.checkPermission('SesCustom');
   try { out+=' query='+Database.query('SELECT Id FROM SesAlpha__c WITH SECURITY_ENFORCED').size(); } catch(Exception e) { out+=' query='+e.getTypeName(); }
  }
  return out;
 }
 static void assignSet(User u,String name) { insert new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name=:name AND NamespacePrefix=null].Id); }
 static void assignGroup(User u,String name) { insert new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetGroupId=[SELECT Id FROM PermissionSetGroup WHERE DeveloperName=:name].Id); }
 @IsTest static void setOn() { User u=person(); System.runAs(new User(Id=UserInfo.getUserId())) { assignSet(u,'SesOn'); } System.assert(false,'SES|'+safe(u)); }
 @IsTest static void setOff() { User u=person(); System.runAs(new User(Id=UserInfo.getUserId())) { assignSet(u,'SesOff'); } System.assert(false,'SES|'+safe(u)); }
 @IsTest static void setBoth() { User u=person(); System.runAs(new User(Id=UserInfo.getUserId())) { assignSet(u,'SesOn'); assignSet(u,'SesOff'); } System.assert(false,'SES|'+safe(u)); }
 @IsTest static void groupOn() { User u=person(); System.runAs(new User(Id=UserInfo.getUserId())) { Test.calculatePermissionSetGroup([SELECT Id FROM PermissionSetGroup WHERE DeveloperName='SesGrpOn'].Id); assignGroup(u,'SesGrpOn'); } System.assert(false,'SES|'+safe(u)); }
 @IsTest static void groupOff() { User u=person(); System.runAs(new User(Id=UserInfo.getUserId())) { Test.calculatePermissionSetGroup([SELECT Id FROM PermissionSetGroup WHERE DeveloperName='SesGrpOff'].Id); assignGroup(u,'SesGrpOff'); } System.assert(false,'SES|'+safe(u)); }
 @IsTest static void groupAct() { User u=person(); System.runAs(new User(Id=UserInfo.getUserId())) { Test.calculatePermissionSetGroup([SELECT Id FROM PermissionSetGroup WHERE DeveloperName='SesGrpAct'].Id); assignGroup(u,'SesGrpAct'); } System.assert(false,'SES|'+safe(u)); }
 @IsTest static void rowsOf() {
  String out='';
  try { for (SObject s:Database.query('SELECT Name,Type,HasActivationRequired FROM PermissionSet WHERE Name IN (\'SesOn\',\'SesOff\') ORDER BY Name')) out+=s.get('Name')+','+s.get('Type')+','+s.get('HasActivationRequired')+';'; } catch(Exception e) { out+=e.getMessage(); }
  try { for (SObject s:Database.query('SELECT DeveloperName,HasActivationRequired FROM PermissionSetGroup WHERE DeveloperName LIKE \'SesGrp%\' ORDER BY DeveloperName')) out+=s.get('DeveloperName')+','+s.get('HasActivationRequired')+';'; } catch(Exception e) { out+=e.getMessage(); }
  System.assert(false,'ROWS|'+out);
 }
 @IsTest static void dmlSet() {
  User u=person();
  System.runAs(new User(Id=UserInfo.getUserId())) {
   PermissionSet p=(PermissionSet)PermissionSet.SObjectType.newSObject(); p.put('Name','SesDml'); p.put('Label','SesDml');
   try { p.put('HasActivationRequired',true); } catch(Exception e) { System.assert(false,'SES|'+e.getMessage()); }
   insert p; insert new ObjectPermissions(ParentId=p.Id,SobjectType='SesAlpha__c',PermissionsRead=true);
   insert new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=p.Id);
  }
  System.assert(false,'SES|'+safe(u));
 }
}
