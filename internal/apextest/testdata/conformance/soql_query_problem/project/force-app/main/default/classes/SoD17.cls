public class SoD17 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE Name IN ('a' , 'b') AND Nope__c = 'c'];
  }
}
