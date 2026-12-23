public class SoB00 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT Name FROM Account GROUP BY Name HAVING count(Nope__c) > 1 ORDER BY Nada__c];
  }
}
