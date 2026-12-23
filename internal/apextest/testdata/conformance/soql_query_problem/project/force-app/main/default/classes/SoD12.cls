public class SoD12 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE Name = 'a' AND (NOT Nope__c = 'c')];
  }
}
