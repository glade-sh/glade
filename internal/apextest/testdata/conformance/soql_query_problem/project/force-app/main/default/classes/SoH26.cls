public class SoH26 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Name FROM Account GROUP BY Name HAVING max(Nope__c) > 1 AND Nada__c = 'a'];
  }
}
