public class GridFacets {
 public static String obj(Schema.DescribeSObjectResult o) { return o.isAccessible()+','+o.isCreateable()+','+o.isUpdateable()+','+o.isDeletable(); }
 public static String fld(Schema.DescribeFieldResult f) { return f.isAccessible()+','+f.isCreateable()+','+f.isUpdateable(); }
 public static String typed() {
  return obj(GridParcel__c.SObjectType.getDescribe())+'/'+fld(GridParcel__c.Flag__c.getDescribe())+'/'+fld(GridParcel__c.Note__c.getDescribe())+'/'+fld(GridParcel__c.Score__c.getDescribe())+'/'+fld(GridParcel__c.Name.getDescribe());
 }
 public static String dynamic() {
  Schema.DescribeSObjectResult o=Schema.getGlobalDescribe().get('GridParcel__c').getDescribe();
  Map<String,Schema.SObjectField> m=o.fields.getMap();
  return obj(o)+'/'+fld(m.get('Flag__c').getDescribe())+'/'+fld(m.get('Note__c').getDescribe());
 }
 public static User actor(String profileName, String tag) {
  User u=new User(Alias='gax'+tag.left(4),Email='gax@example.invalid',EmailEncodingKey='UTF-8',LastName='Axis',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='America/Los_Angeles',Username='gax-'+tag+'-'+UserInfo.getOrganizationId()+'@example.invalid',ProfileId=[SELECT Id FROM Profile WHERE Name=:profileName].Id);
  insert u;
  return u;
 }
 public static void assign(User u, String setName) {
  insert new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name=:setName].Id);
 }
 public static String last;
}
