public class SoH05 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Contact WHERE Nope__c = 'a') AND Zork__r.Name = 'a'];
  }
}
