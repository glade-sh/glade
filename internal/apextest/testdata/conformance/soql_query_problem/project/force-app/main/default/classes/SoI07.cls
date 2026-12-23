public class SoI07 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id, /* one */ Nope__c FROM Account];
  }
}
