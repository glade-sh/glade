public class Hk14 {
  static void go() {
    Zed__c z; Account a; Integer n;
    a.Name = 'x';
    System.runAs(a) { a.Nope = 'x'; }
  }
}
