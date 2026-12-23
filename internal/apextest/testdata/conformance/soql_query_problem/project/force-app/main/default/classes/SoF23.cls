public class SoF23 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE Name /* c */ = 'a' AND Nope__c = 'c'];
  }
}
