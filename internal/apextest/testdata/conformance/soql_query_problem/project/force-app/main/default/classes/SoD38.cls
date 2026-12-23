public class SoD38 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Contact WHERE Nope__c = 'c')];
  }
}
