public class SoD05 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE (NOT Nope__c = 'a')];
  }
}
