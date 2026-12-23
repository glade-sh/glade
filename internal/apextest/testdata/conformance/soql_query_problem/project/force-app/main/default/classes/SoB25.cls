public class SoB25 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT Id, (SELECT Nope__c, Nada__c FROM Contacts WHERE Nix__c = 'a') FROM Account];
  }
}
