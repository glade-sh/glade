public class SoD42 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT a.Id, a.Nope__c FROM Account a];
  }
}
