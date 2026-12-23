public class DaDescribe {
  public static void run() {
    Id a = Schema.SObjectType.Zed__c.getRecordTypeInfosByName().get('x').getRecordTypeId();
    Schema.DescribeSObjectResult r = Zed__c.SObjectType.getDescribe();
    String p = Zed__c.Name.getDescribe().getLabel();
  }
}
