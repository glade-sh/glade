public class SoB22 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT Nix__c, TYPEOF What WHEN Account THEN Nope__c END FROM Event];
  }
}
