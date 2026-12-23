public class Fq35 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT toLabel(No__c) FROM Mrs__r) FROM Account];
  }
}
