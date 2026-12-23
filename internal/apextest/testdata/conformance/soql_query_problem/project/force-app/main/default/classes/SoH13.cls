public class SoH13 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE Nope__c='a' AND Name IN ('aaaaa','bbbbb','ccccc','ddddd')];
  }
}
