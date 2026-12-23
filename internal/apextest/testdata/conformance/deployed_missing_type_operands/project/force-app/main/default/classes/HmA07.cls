public class HmA07 {
  static void go() {
    Account a; Account a2; Integer n;
    System.runAs(a) { List<Account> l = [SELECT Nope__c FROM Account]; }
  }
}
