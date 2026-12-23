public class SoF01 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE Name = 'x' AND (NOT (Name = 'a' OR Nope__c = 'c'))];
  }
}
