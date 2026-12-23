public class SoF32 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Name, count(Id) FROM Account GROUP BY ROLLUP(Name, Nope__c)];
  }
}
