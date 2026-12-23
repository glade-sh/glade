public class SoB02 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT Name FROM Account GROUP BY Name, Nix__c HAVING count(Nope__c) > 1];
  }
}
