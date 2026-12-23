public class SoF12 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE CreatedDate = TODAY AND Nope__c = 'c'];
  }
}
