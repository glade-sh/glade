public class SoF57 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account a WHERE a.Name = 'x' AND a.Nope__c = 'a'];
  }
}
