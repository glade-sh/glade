public class SoH29 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Owner.Nope__c, count(Id) FROM Account GROUP BY Owner.Nope__c];
  }
}
