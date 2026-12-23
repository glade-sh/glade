public class HjM09 {
  static Object z() { return null; }
  static void go() {
    System.runAs(z()) { }
  }
}
