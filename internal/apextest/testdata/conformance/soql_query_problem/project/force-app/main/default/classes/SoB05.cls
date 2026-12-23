public class SoB05 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT Nix__c, count(Nope__c) FROM Account GROUP BY Nix__c];
  }
}
