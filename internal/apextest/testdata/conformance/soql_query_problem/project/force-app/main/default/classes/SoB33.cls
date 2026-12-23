public class SoB33 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT Id FROM Account WHERE Id IN (SELECT Nope__c FROM Contact) AND Id IN (SELECT Nada__c FROM Contact)];
  }
}
