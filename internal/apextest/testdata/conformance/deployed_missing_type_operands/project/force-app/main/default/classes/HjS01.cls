public class HjS01 {
  static Zed__c z;
  static void go() {
    System.runAs(z) { }
  }
}
