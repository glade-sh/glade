public class SoF22 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE Name = 'a' AND Id IN (SELECT AccountId FROM Contact WHERE Name = 'a' OR Name = 'c') AND Nope__c = 'c'];
  }
}
