public class SoD37 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Contact WHERE Name = 'a' AND Nope__c = 'c')];
  }
}
