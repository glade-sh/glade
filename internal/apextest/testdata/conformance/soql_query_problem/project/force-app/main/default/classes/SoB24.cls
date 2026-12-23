public class SoB24 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT Id FROM Account WHERE Nada__c = 'b' AND Id IN (SELECT Nope__c FROM Contact)];
  }
}
