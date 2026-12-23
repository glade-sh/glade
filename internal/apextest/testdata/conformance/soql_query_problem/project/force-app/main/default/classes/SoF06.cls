public class SoF06 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE Id IN: ids AND Nope__c = 'c'];
  }
}
