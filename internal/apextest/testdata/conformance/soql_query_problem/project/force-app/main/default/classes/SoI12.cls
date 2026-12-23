public class SoI12 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT count(Id), Nope__c FROM Account LIMIT 5];
  }
}
