public class SoF08 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE Id = :a.Id AND Name = :s AND Nope__c = 'c'];
  }
}
