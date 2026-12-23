public class SoH12 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id,Name,Phone,Fax,BillingCity,BillingState,Nope__c,Industry,Type,Website,AccountNumber FROM Account];
  }
}
