public class SoI11 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT count(Nope__c) FROM Account LIMIT 5];
  }
}
