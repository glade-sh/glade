public class SoI13 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT max(Name), Phone FROM Account WHERE Nope__c = 'a' LIMIT 5];
  }
}
