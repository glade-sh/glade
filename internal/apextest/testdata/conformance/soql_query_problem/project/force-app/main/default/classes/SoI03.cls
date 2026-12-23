public class SoI03 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id, Name FROM Account
      WHERE Name = 'aaaaaaaaaaaaaaa' AND Nope__c = 'a'];
  }
}
