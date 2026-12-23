public class SoF00 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE NOT (Name = 'a' OR Nope__c = 'c')];
  }
}
