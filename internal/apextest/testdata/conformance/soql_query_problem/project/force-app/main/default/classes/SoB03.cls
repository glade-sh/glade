public class SoB03 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT Name FROM Account GROUP BY Name, Nix__c ORDER BY Nada__c];
  }
}
