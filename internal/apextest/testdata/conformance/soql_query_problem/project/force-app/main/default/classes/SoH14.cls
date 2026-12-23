public class SoH14 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE BillingCity='aaaaaaaaaaaaaaaaa' AND Nope__c='a' AND BillingCity='aaaaaaaaaaaaaaaaaaaaaa'];
  }
}
