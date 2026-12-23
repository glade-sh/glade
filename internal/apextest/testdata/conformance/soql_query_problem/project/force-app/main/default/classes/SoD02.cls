public class SoD02 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE (Nope__c = 'a')];
  }
}
