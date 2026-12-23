public class SoC2 {
  public static void run() {
    Account a; Integer i;
    List<List<SObject>> r = [FIND 'a' RETURNING Account(Nope__c, Nada__c), Contact(Nix__c)];
  }
}
