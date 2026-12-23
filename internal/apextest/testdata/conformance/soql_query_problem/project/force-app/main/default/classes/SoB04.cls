public class SoB04 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT Name, count(Nope__c) FROM Account GROUP BY Name, Nix__c];
  }
}
