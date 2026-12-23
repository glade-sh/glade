public class SoI01 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id, Nope__c
      FROM Account WHERE Name = 'a' AND Name = 'b'];
  }
}
