public class SoI06 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id, Nope__c // hi
      FROM Account];
  }
}
