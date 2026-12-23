public class SoF61 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Account.Owner.Name, Account.Owner.Nope__c FROM Contact];
  }
}
