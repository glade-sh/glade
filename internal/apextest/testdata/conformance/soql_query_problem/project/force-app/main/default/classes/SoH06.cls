public class SoH06 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Nope__c FROM Account WHERE Id IN (SELECT AccountId FROM Contact WHERE Zork__r.Name = 'a')];
  }
}
