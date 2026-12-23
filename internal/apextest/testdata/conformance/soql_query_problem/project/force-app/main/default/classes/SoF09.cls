public class SoF09 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE Id = :(s + 'xx') AND Nope__c = 'c'];
  }
}
