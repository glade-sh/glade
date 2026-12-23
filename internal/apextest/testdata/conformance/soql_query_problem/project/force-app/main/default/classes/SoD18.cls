public class SoD18 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE Name like 'a' and Nope__c = 'c'];
  }
}
