public class SoH10 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE Owner.Nope__c = 'a' ORDER BY Nada__c];
  }
}
