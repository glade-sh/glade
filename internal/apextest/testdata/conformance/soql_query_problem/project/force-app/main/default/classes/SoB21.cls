public class SoB21 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT TYPEOF What WHEN Account THEN Nope__c WHEN Contact THEN Nada__c END, Nix__c FROM Event];
  }
}
