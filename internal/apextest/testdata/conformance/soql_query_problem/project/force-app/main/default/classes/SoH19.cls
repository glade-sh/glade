public class SoH19 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT count(Id), Phone FROM Account WHERE Nope__c = 'a'];
  }
}
