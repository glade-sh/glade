public class SoH30 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Owner.Nope__c n, max(Owner.Nada__c) FROM Account GROUP BY Owner.Nope__c];
  }
}
