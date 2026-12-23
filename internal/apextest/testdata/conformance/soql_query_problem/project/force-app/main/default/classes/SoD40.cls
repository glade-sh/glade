public class SoD40 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE Name = 'a' ORDER BY Name ASC, Nope__c DESC NULLS LAST];
  }
}
