public class SoF18 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE Name = NULL AND Nope__c = 'c'];
  }
}
