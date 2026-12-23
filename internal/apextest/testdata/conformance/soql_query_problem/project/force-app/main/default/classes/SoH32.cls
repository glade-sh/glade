public class SoH32 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Name FROM Account WHERE Name /* a
 */ = 'a' AND Nope__c = 'c'];
  }
}
