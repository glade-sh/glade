public class SoD26 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE Id NOT IN (SELECT AccountId FROM Contact) AND Nope__c = 'c'];
  }
}
