public class DaCollInit {
  public static void run() {
    Map<Id, Zed__c> z = new Map<Id, Zed__c>{ null => new Zed__c(Name='a') };
    Set<Zed__c> s = new Set<Zed__c>();
    Object o = new Map<Id, Zed__c>();
    Object p = new List<Zed__c>{ new Zed__c() };
    Object q = new Zed__c();
    Object r = new Map<String, Object>{ 'a' => new Zed__c(), 'b' => [SELECT Id FROM Zed__c] };
  }
}
