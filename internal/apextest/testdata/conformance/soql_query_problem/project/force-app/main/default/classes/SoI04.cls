public class SoI04 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id, Name, Phone, Fax, BillingCity FROM Account WHERE
      Name = 'a' AND Nope__c = 'a'];
  }
}
