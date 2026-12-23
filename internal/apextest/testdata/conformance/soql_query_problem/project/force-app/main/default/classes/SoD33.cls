public class SoD33 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Name FROM Account GROUP BY Name HAVING count(Id) > 1 AND count(Id) > 2 ORDER BY Nope__c];
  }
}
