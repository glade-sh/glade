public class SoF14 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE CreatedDate > 2020-01-01T00:00:00.000+01:00 AND Nope__c = 'c'];
  }
}
