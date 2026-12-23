public class SoD32 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Name FROM Account WHERE Name = 'a' AND Name = 'b' GROUP BY Name HAVING count(Nope__c) > 1 AND count(Id) > 1];
  }
}
