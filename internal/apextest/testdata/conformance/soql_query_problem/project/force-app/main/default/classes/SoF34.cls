public class SoF34 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Name, count(Id) FROM Account GROUP BY Name ORDER BY count(Id), Nope__c];
  }
}
