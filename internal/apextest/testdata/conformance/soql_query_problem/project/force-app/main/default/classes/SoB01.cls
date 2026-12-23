public class SoB01 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT Name FROM Account WHERE Nada__c = 'a' GROUP BY Name HAVING count(Nope__c) > 1];
  }
}
