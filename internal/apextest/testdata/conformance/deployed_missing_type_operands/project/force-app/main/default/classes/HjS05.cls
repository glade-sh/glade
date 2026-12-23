public class HjS05 {
  static List<Zed__c> z;
  static void go() {
    System.runAs(z) { }
  }
}
