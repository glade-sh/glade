public class SoD25 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE NumberOfEmployees = 5 AND Nope__c = 'c'];
  }
}
