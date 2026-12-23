public class SoI08 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT /* 'x */ Id, Nope__c FROM Account WHERE Name = '/* a */'];
  }
}
