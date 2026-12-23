public class SoD31 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Name FROM Account WHERE Name = 'a' OR Name = 'b' GROUP BY Name, Nope__c];
  }
}
