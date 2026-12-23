public class SoB26 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT Id, (SELECT Id FROM Contacts WHERE Nix__c = 'a' ORDER BY Nada__c) FROM Account ORDER BY Nope__c];
  }
}
