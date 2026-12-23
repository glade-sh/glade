public class Rm02 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Nope__c FROM Contacts) FROM Account];
  }
}
