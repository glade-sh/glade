public class PackageObject {
  public static Integer three() { return 3; }
  public static List<acme__Item__c> all() { return [SELECT Id, acme__Code__c FROM acme__Item__c]; }
}
