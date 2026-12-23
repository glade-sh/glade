public class SoF02 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE NOT (NOT Nope__c = 'c')];
  }
}
