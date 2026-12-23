public class SoB06 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT count(Nope__c), Nix__c FROM Account GROUP BY Name];
  }
}
