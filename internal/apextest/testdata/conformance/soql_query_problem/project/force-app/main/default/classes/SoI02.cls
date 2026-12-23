public class SoI02 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id, Name FROM Account
      WHERE Nope__c = 'a'];
  }
}
