public class HjM06 {
  static Account z() { return null; }
  static void go() {
    System.runAs(z()) { }
  }
}
