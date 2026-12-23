public class SoF51 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT TYPEOF What WHEN Account THEN Name END, Nope__c FROM Event];
  }
}
