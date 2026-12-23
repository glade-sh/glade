public class SoF07 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE Id = :a.Id AND Nope__c = 'c'];
  }
}
