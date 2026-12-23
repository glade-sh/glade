public class GridFacets {
 public static String obj(Schema.DescribeSObjectResult o) { return o.isAccessible()+','+o.isCreateable()+','+o.isUpdateable()+','+o.isDeletable(); }
 public static String fld(Schema.DescribeFieldResult f) { return f.isAccessible()+','+f.isCreateable()+','+f.isUpdateable(); }
 public static String typed() {
  return obj(GridParcel__c.SObjectType.getDescribe())+'/'+fld(GridParcel__c.Flag__c.getDescribe())+'/'+fld(GridParcel__c.Note__c.getDescribe())+'/'+fld(GridParcel__c.Score__c.getDescribe())+'/'+fld(GridParcel__c.Name.getDescribe());
 }
 public static User actor(String profileName, String tag) {
  User u=new User(Alias='gwd'+tag.left(4),Email='gwd@example.invalid',EmailEncodingKey='UTF-8',LastName='Widen',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='America/Los_Angeles',Username='gwd-'+tag+'-'+UserInfo.getOrganizationId()+'@example.invalid',ProfileId=[SELECT Id FROM Profile WHERE Name=:profileName].Id);
  insert u;
  return u;
 }
 public static PermissionSetAssignment assign(User u, String setName) {
  PermissionSetAssignment a=new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name=:setName].Id);
  insert a;
  return a;
 }
 public static String futureRow;
 public static String batchRow;
 public static String flowRow;
}
