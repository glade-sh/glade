public class HmA06 {
  static void go() {
    Account a; Account a2; Integer n;
    System.runAs(a) { [SELECT Nope__c FROM Account]; }
  }
}
