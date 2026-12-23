public class Rm03 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Id FROM Contacts WHERE Nope__c = null) FROM Account];
  }
}
