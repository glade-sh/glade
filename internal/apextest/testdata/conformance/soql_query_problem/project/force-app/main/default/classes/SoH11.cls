public class SoH11 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE Nope__c = 'a' AND Owner.Nada__c = 'b' AND Zork__r.Name = 'a'];
  }
}
