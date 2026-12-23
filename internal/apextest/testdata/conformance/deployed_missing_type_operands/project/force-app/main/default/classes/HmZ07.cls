public class HmZ07 {
  static void go() {
    Zork z; Account a2; Integer n;
    System.runAs(z) { List<Account> l = [SELECT Nope__c FROM Account]; }
  }
}
