public with sharing class GridRelayReader {
 public static String read() {
  Schema.DescribeSObjectResult o=GridParcel__c.SObjectType.getDescribe();
  String inline=o.isAccessible()+','+o.isCreateable()+','+o.isUpdateable()+','+o.isDeletable()+'/'+GridParcel__c.Note__c.getDescribe().isAccessible()+','+GridParcel__c.Name.getDescribe().isCreateable();
  return 'inline:'+inline+';back:'+GridFacets.typed();
 }
}
