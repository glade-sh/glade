public class SoH15 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE Name IN ('aaaaa','bbbbb','ccccc','ddddd','eeeee') AND Nope__c = 'a'];
  }
}
